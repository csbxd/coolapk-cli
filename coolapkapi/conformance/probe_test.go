//go:build live

package conformance

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"testing"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
)

// TestRecordTranscript runs a fixed guest scenario against the live API
// and records a normalized transcript (method, path, sorted query,
// HTTP status, envelope status, error class) to $TRANSCRIPT_OUT.
// Compare it against the oracle transcript captured from the original
// release APK on a phone with scripts/diff_transcripts.py.
func TestRecordTranscript(t *testing.T) {
	out := os.Getenv("TRANSCRIPT_OUT")
	if out == "" {
		t.Skip("TRANSCRIPT_OUT not set")
	}
	type entry struct {
		Method     string `json:"method"`
		Path       string `json:"path"`
		Query      string `json:"query,omitempty"`
		HTTPStatus int    `json:"httpStatus"`
		Status     int    `json:"status"`
		ErrClass   string `json:"errClass,omitempty"`
	}
	var entries []entry
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	c := coolapk.New()
	c.MinRequestInterval = 120 * time.Millisecond
	c.OnResponse = func(info coolapk.ResponseInfo) {
		keys := make([]string, 0, len(info.Query))
		for k := range info.Query {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var q []string
		for _, k := range keys {
			q = append(q, k+"="+info.Query.Get(k))
		}
		class := ""
		if info.Err != nil {
			class = "error"
		}
		entries = append(entries, entry{Method: info.Method, Path: info.Path, Query: join(q, "&"), HTTPStatus: info.StatusCode, Status: info.Status, ErrClass: class})
	}
	_, _ = c.GetMainInitWithCtx(ctx)
	_, _ = c.GetHotSearchWithCtx(ctx)
	_, _ = c.GetHomeFeedWithCtx(ctx, coolapk.HomeFeedRequest{Page: 1})
	_, _ = c.GetPageDataListWithCtx(ctx, coolapk.PageDataListRequest{URL: coolapk.HomeTabRankURL, Title: "热榜", Page: 1})
	_, _ = c.GetTopicFeedWithCtx(ctx, coolapk.TopicFeedRequest{Tag: "HyperOS", Page: 1})
	_, _ = c.SearchWithCtx(ctx, coolapk.SearchRequest{Type: "all", SearchValue: "HyperOS", Page: 1})
	_, _ = c.GetSearchSuggestionsWithCtx(ctx, "HyperOS")
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("recorded %d requests to %s", len(entries), out)
}

func join(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}
