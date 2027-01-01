package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := Run(args, &out, &errBuf)
	return out.String(), code
}

func TestFeedGuestJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v6/main/indexV8" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":[{"entityType":"feed","id":7}]}`))
	}))
	defer srv.Close()
	out, code := runCLI(t, "feed", "--endpoint", srv.URL+"/v6")
	if code != 0 {
		t.Fatalf("code=%d out=%s", code, out)
	}
	var v struct {
		OK   bool            `json:"ok"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &v); err != nil || !v.OK {
		t.Fatalf("bad output: %s err=%v", out, err)
	}
}

func TestWhoamiGuest(t *testing.T) {
	out, code := runCLI(t, "whoami")
	if code != 0 || !strings.Contains(out, `"loggedIn":false`) {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestWriteRequiresConfirm(t *testing.T) {
	_, code := runCLI(t, "like", "--id", "7")
	if code != 4 {
		t.Fatalf("expected exit 4, got %d", code)
	}
}

func TestVersion(t *testing.T) {
	out, code := runCLI(t, "version")
	if code != 0 || !strings.Contains(out, "coolapk-cli") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestOpenAPI(t *testing.T) {
	out, code := runCLI(t, "openapi")
	if code != 0 || !strings.Contains(out, "openapi: 3.1.0") {
		t.Fatalf("code=%d out=%q", code, out[:min(80, len(out))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
