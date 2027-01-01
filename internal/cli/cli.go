// Package cli implements the coolapk command-line interface: a
// guest-first, JSON-first client for the Coolapk API, built on the
// reconstructed coolapkapi library. Login is optional; write commands
// require a session and an explicit --confirm flag.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
)

// Version is set at build time.
var Version = "0.1.0"

// ExitError carries a process exit code.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string { return e.Err.Error() }

// Run executes the CLI and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	cmd := args[0]
	rest := args[1:]
	var err error
	switch cmd {
	case "feed", "search", "hot-search", "topic", "product", "feed-detail", "replies", "user", "page", "ratings", "main-init", "suggestions", "doctor", "whoami", "login", "logout", "version", "openapi":
		err = runRead(cmd, rest, stdout, stderr)
	case "like", "unlike", "follow-topic", "unfollow-topic", "reply", "publish", "vote", "collection-create", "collection-delete", "spam-add", "spam-cancel":
		err = runWrite(cmd, rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", cmd)
		usage(stderr)
		return 2
	}
	if err != nil {
		var ee *ExitError
		if errors.As(err, &ee) {
			fmt.Fprintln(stderr, "error:", ee.Err)
			return ee.Code
		}
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}

func usage(w io.Writer) {
	fmt.Fprint(w, `coolapk-cli — Coolapk API CLI for humans and AI agents.

Usage: coolapk-cli <command> [flags]

Read (guest OK):
  feed            --kind recommend|hot|follow|topic [--topic NAME] [--page N]
  search          --q KEYWORD [--type all|product|feed|feedTopic|user|ershou|ask|dyh] [--page N]
  hot-search
  topic           --name NAME
  product         --id ID
  feed-detail     --id ID [--reply-id ID]
  replies         --id ID [--feed-type T] [--list-type T] [--page N]
  user            --uid UID [--kind feed|articles|qa|replies|likes|collections]
  page            --url URL --title TITLE [--page N]
  ratings         --id ID --kind topic|product [--page N] [--star N] [--detailed] [--comment all|with|without]
  main-init
  suggestions     --q KEYWORD
  doctor          connectivity + session check
  whoami          show current session (never prints the token)

Account:
  login           --uid UID --username NAME --token TOKEN [--cdid CDID]
  logout

Write (login required, --confirm required):
  like --id ID | unlike --id ID
  follow-topic --name NAME | unfollow-topic --name NAME
  reply --id ID --message TEXT [--pic URLS]
  publish --message TEXT [--topic NAME]
  vote --id ID --options ID,ID
  collection-create --title T [--description D] | collection-delete --id ID
  spam-add --kind word|node|user --value V | spam-cancel --kind word|node|user --value V

Global flags: --endpoint URL --config PATH --pretty --text
Output is JSON by default: {"ok":true,"data":...} or {"ok":false,"error":"..."}.
`)
}

// configFile is the on-disk configuration.
type configFile struct {
	Endpoint string         `json:"endpoint,omitempty"`
	Session  coolapk.Session `json:"session,omitempty"`
}

func configPath(flagPath string) string {
	if flagPath != "" {
		return flagPath
	}
	if v := os.Getenv("COOLAPK_CONFIG"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	if home == "" {
		return "coolapk-cli.json"
	}
	return home + "/.config/coolapk-cli/config.json"
}

func loadConfig(path string) configFile {
	var cfg configFile
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	if v := os.Getenv("COOLAPK_API_ENDPOINT"); v != "" {
		cfg.Endpoint = v
	}
	// Environment session overrides the file, field by field.
	env := coolapk.Session{
		UID: os.Getenv("COOLAPK_UID"), Username: os.Getenv("COOLAPK_USERNAME"),
		Token: os.Getenv("COOLAPK_TOKEN"), CDID: os.Getenv("COOLAPK_CDID"),
	}
	if env.IsLoggedIn() {
		cfg.Session = env
	}
	return cfg
}

func saveConfig(path string, cfg configFile) error {
	if err := os.MkdirAll(dirOf(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func dirOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			if i == 0 {
				return "/"
			}
			return path[:i]
		}
	}
	return "."
}

// newClient builds a client from flags and config.
func newClient(opts *options) *coolapk.Coolapk {
	cfg := loadConfig(opts.configPath)
	c := coolapk.New()
	if opts.endpoint != "" {
		c.APIEndpoint = opts.endpoint
	} else if cfg.Endpoint != "" {
		c.APIEndpoint = cfg.Endpoint
	}
	if cfg.Session.IsLoggedIn() {
		c.SetSession(cfg.Session)
	}
	return c
}

type options struct {
	configPath string
	endpoint   string
	pretty     bool
	text       bool
	confirm    bool
}

func (o *options) parse(args []string) ([]string, error) {
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--config" && i+1 < len(args):
			o.configPath = args[i+1]
			i++
		case strings.HasPrefix(a, "--config="):
			o.configPath = strings.TrimPrefix(a, "--config=")
		case a == "--endpoint" && i+1 < len(args):
			o.endpoint = args[i+1]
			i++
		case strings.HasPrefix(a, "--endpoint="):
			o.endpoint = strings.TrimPrefix(a, "--endpoint=")
		case a == "--pretty":
			o.pretty = true
		case a == "--text":
			o.text = true
		case a == "--confirm":
			o.confirm = true
		default:
			rest = append(rest, a)
		}
	}
	return rest, nil
}

func (o *options) writeJSON(stdout io.Writer, v any) {
	if o.text {
		fmt.Fprintln(stdout, renderText(v))
		return
	}
	var data []byte
	var err error
	if o.pretty {
		data, err = json.MarshalIndent(v, "", "  ")
	} else {
		data, err = json.Marshal(v)
	}
	if err != nil {
		fmt.Fprintln(stdout, `{"ok":false,"error":"encode output"}`)
		return
	}
	fmt.Fprintln(stdout, string(data))
}

func okData(resp *coolapk.RawResponse) map[string]any {
	return map[string]any{"ok": true, "data": json.RawMessage(resp.Data)}
}

func renderText(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func contextWithTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 60*time.Second)
}

func requireSession(c *coolapk.Coolapk) error {
	if !c.Session().IsLoggedIn() {
		return &ExitError{Code: 3, Err: errors.New("login required: run 'coolapk-cli login --uid ... --username ... --token ...' or set COOLAPK_* env vars")}
	}
	return nil
}

func requireConfirm(o *options) error {
	if !o.confirm {
		return &ExitError{Code: 4, Err: errors.New("write command requires --confirm")}
	}
	return nil
}
