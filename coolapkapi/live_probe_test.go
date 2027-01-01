//go:build live

package coolapk_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
)

// TestLiveGuest probes the real Coolapk API as a guest and reports, for each
// call, whether it succeeded and a snippet of the data shape. It is skipped
// unless run with -tags live. It only reads public data.
func TestLiveGuest(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	c := coolapk.New()
	c.MinRequestInterval = 120 * time.Millisecond
	c.OnResponse = func(info coolapk.ResponseInfo) {
		t.Logf("  -> %s %s HTTP %d status=%d err=%v", info.Method, info.Path, info.StatusCode, info.Status, info.Err)
	}
	report := func(name string, resp *coolapk.RawResponse, err error) {
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return
		}
		snip := resp.Data
		if len(snip) > 160 {
			snip = snip[:160]
		}
		t.Logf("%s: OK data=%s", name, snip)
	}

	r, e := c.GetMainInitWithCtx(ctx)
	report("GetMainInit", r, e)
	r, e = c.GetHotSearchWithCtx(ctx)
	report("GetHotSearch", r, e)
	resp, err := c.GetHomeFeedWithCtx(ctx, coolapk.HomeFeedRequest{Page: 1})
	report("GetHomeFeed", resp, err)
	var feedID int
	if err == nil {
		var arr []map[string]any
		if json.Unmarshal(resp.Data, &arr) == nil {
			for _, o := range arr {
				if id, ok := o["id"]; ok {
					switch v := id.(type) {
					case float64:
						feedID = int(v)
					case string:
						fmt.Sscanf(v, "%d", &feedID)
					}
					if feedID > 0 {
						break
					}
				}
			}
		}
	}
	t.Logf("first feed id = %d", feedID)
	if feedID > 0 {
		r, e := c.GetFeedDetailRawWithCtx(ctx, coolapk.FeedDetailRequest{ID: feedID})
		report("GetFeedDetailRaw", r, e)
		r, e = c.GetFeedRepliesWithCtx(ctx, feedID, "", coolapk.ListRequest{Page: 1}, "lastupdate_desc", false)
		report("GetFeedReplies", r, e)
	}
	r, e = c.SearchWithCtx(ctx, coolapk.SearchRequest{Type: "all", SearchValue: "HyperOS", Page: 1})
	report("Search all", r, e)
	r, e = c.GetSearchSuggestionsWithCtx(ctx, "HyperOS")
	report("SearchSuggestions", r, e)
	r, e = c.GetPageDataListWithCtx(ctx, coolapk.PageDataListRequest{URL: coolapk.HomeTabRankURL, Title: "热榜", Page: 1})
	report("GetPageDataList rank", r, e)
	r, e = c.GetTopicFeedWithCtx(ctx, coolapk.TopicFeedRequest{Tag: "HyperOS", Page: 1})
	report("GetTopicFeed", r, e)
	r, e = c.GetTopicDetailWithCtx(ctx, "HyperOS")
	report("GetTopicDetail", r, e)
	r, e = c.GetProductDetailWithCtx(ctx, "5754")
	report("GetProductDetail", r, e)
	// Guests are expected to be rejected here; the error shape is the check.
	_, e = c.GetSessionInfoWithCtx(ctx, false)
	t.Logf("GetSessionInfo guest (expected rejection): %v", e)
	_, e2 := c.GetFeedAskHistoryListWithCtx(ctx, feedID)
	t.Logf("GetFeedAskHistory guest (expected rejection): %v", e2)
	t.Logf("DeviceInfo: %+v", c.DeviceInfo())
	t.Logf("UserAgent: %s", c.UserAgent())
}
