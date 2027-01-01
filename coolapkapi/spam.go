package coolapk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// FlexString unmarshals from either a JSON string or a JSON number.
type FlexString string

func (f *FlexString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexString(n.String())
		return nil
	}
	return fmt.Errorf("coolapk: invalid flex string %s", string(data))
}

// SpamNode is a blocked topic/product.
type SpamNode struct {
	TargetFullID FlexString `json:"target_full_id"`
	Title        string     `json:"title"`
	Logo         string     `json:"logo"`
}

// SpamUser is a blocked user.
type SpamUser struct {
	UID  FlexString `json:"uid"`
	Name string     `json:"name"`
	Logo string     `json:"logo"`
}

// SpamKeyword is a blocked keyword.
type SpamKeyword struct {
	Title string `json:"title"`
}

// SpamWordConfig is the account's spam-word configuration.
type SpamWordConfig struct {
	MaxCount int           `json:"max_count"`
	Nodes    []SpamNode    `json:"nodes"`
	Users    []SpamUser    `json:"users"`
	Keywords []SpamKeyword `json:"keywords"`
}

// GetSpamWordConfigWithCtx fetches the spam-word configuration. The server
// returns it as a JSON-encoded string inside the data object, plus a
// separate maximum-count field.
func (c *Coolapk) GetSpamWordConfigWithCtx(ctx context.Context) (SpamWordConfig, error) {
	resp, err := c.getWithQuery(ctx, "/user/spamWordList", nil)
	if err != nil {
		return SpamWordConfig{}, err
	}
	if len(resp.Data) == 0 {
		return SpamWordConfig{}, fmt.Errorf("coolapk: response has no data field")
	}
	var wire struct {
		Config   string `json:"spam_word_config"`
		MaxCount int    `json:"spam_word_config_max_count"`
	}
	if err := json.Unmarshal(resp.Data, &wire); err != nil {
		return SpamWordConfig{}, err
	}
	config := SpamWordConfig{MaxCount: wire.MaxCount}
	if wire.Config == "" {
		return config, nil
	}
	var inner struct {
		Nodes    []flexNode `json:"node"`
		Keywords []flexWord `json:"custom"`
		Users    []flexUser `json:"user"`
	}
	if err := json.Unmarshal([]byte(wire.Config), &inner); err != nil {
		return SpamWordConfig{}, err
	}
	for _, n := range inner.Nodes {
		config.Nodes = append(config.Nodes, SpamNode{TargetFullID: n.ID, Title: n.Title, Logo: n.Logo})
	}
	for _, u := range inner.Users {
		config.Users = append(config.Users, SpamUser{UID: u.UID, Name: u.Name, Logo: u.Logo})
	}
	for _, k := range inner.Keywords {
		config.Keywords = append(config.Keywords, SpamKeyword{Title: k.Title})
	}
	return config, nil
}

type flexNode struct {
	ID    FlexString `json:"target_full_id"`
	Title string     `json:"title"`
	Logo  string     `json:"logo"`
}

func (n *flexNode) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for _, key := range []string{"target_full_id", "targetFullId", "id", "targetId"} {
		if v, ok := raw[key]; ok {
			var fs FlexString
			if err := json.Unmarshal(v, &fs); err == nil {
				n.ID = fs
				break
			}
		}
	}
	_ = json.Unmarshal(raw["title"], &n.Title)
	_ = json.Unmarshal(raw["logo"], &n.Logo)
	return nil
}

type flexUser struct {
	UID  FlexString `json:"uid"`
	Name string     `json:"name"`
	Logo string     `json:"logo"`
}

func (u *flexUser) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if v, ok := raw["uid"]; ok {
		_ = json.Unmarshal(v, &u.UID)
	}
	for _, key := range []string{"name", "username"} {
		if v, ok := raw[key]; ok {
			_ = json.Unmarshal(v, &u.Name)
			break
		}
	}
	_ = json.Unmarshal(raw["logo"], &u.Logo)
	return nil
}

type flexWord struct {
	Title string `json:"title"`
}

// updateSpamWordConfig posts a single add/cancel change to the
// spam_word_config entry, in the nested kind/action shape the server
// accepts: {"<kind>": {"add"|"cancel": "<value>"}}.
func (c *Coolapk) updateSpamWordConfig(ctx context.Context, kind, action, value string) error {
	raw, err := json.Marshal(map[string]map[string]string{kind: {action: value}})
	if err != nil {
		return err
	}
	form := url.Values{}
	form.Set("key", "spam_word_config")
	form.Set("value", string(raw))
	_, err = c.PostFormWithCtx(ctx, "/account/updateConfig", nil, form)
	return err
}

// AddSpamNodeWithCtx updates one spam rule.
func (c *Coolapk) AddSpamNodeWithCtx(ctx context.Context, id, title string) error {
	return c.updateSpamWordConfig(ctx, "node", "add", id)
}

// CancelSpamNodeWithCtx updates one spam rule.
func (c *Coolapk) CancelSpamNodeWithCtx(ctx context.Context, id, title string) error {
	return c.updateSpamWordConfig(ctx, "node", "cancel", id)
}

// AddSpamUserWithCtx updates one spam rule.
func (c *Coolapk) AddSpamUserWithCtx(ctx context.Context, id string) error {
	return c.updateSpamWordConfig(ctx, "user", "add", id)
}

// CancelSpamUserWithCtx updates one spam rule.
func (c *Coolapk) CancelSpamUserWithCtx(ctx context.Context, id string) error {
	return c.updateSpamWordConfig(ctx, "user", "cancel", id)
}

// AddSpamKeywordWithCtx updates one spam rule.
func (c *Coolapk) AddSpamKeywordWithCtx(ctx context.Context, id string) error {
	return c.updateSpamWordConfig(ctx, "word", "add", id)
}

// CancelSpamKeywordWithCtx updates one spam rule.
func (c *Coolapk) CancelSpamKeywordWithCtx(ctx context.Context, id string) error {
	return c.updateSpamWordConfig(ctx, "word", "cancel", id)
}

var _ = strconv.Itoa
