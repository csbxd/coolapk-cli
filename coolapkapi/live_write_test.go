//go:build live

package coolapk_test

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

// TestLiveReversibleWrites exercises write endpoints against the real API
// with operations that are immediately undone. It uses the session from
// LIVE_IDENTITY and never posts to anyone else's thread or sends messages.
func TestLiveReversibleWrites(t *testing.T) {
	raw, _ := os.ReadFile(os.Getenv("LIVE_IDENTITY"))
	var identity struct {
		Device  token.Device    `json:"device"`
		Session coolapk.Session `json:"session"`
	}
	if err := json.Unmarshal(raw, &identity); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	c := coolapk.New()
	c.MinRequestInterval = 150 * time.Millisecond
	c.Device = identity.Device
	c.SetSession(identity.Session)

	// Like then unlike a public feed.
	home, err := c.GetHomeFeedWithCtx(ctx, coolapk.HomeFeedRequest{Page: 1})
	if err != nil {
		t.Fatalf("home feed: %v", err)
	}
	var feedID int
	var arr []map[string]any
	if json.Unmarshal(home.Data, &arr) == nil {
		for _, o := range arr {
			if v, ok := o["id"].(float64); ok && int(v) > 0 {
				feedID = int(v)
				break
			}
		}
	}
	if feedID == 0 {
		t.Fatal("no feed id found")
	}
	if _, err := c.LikeFeedWithCtx(ctx, feedID); err != nil {
		t.Errorf("LikeFeed: %v", err)
	}
	if _, err := c.UnlikeFeedWithCtx(ctx, feedID); err != nil {
		t.Errorf("UnlikeFeed: %v", err)
	}

	// Follow then unfollow a topic.
	if _, err := c.FollowTopicWithCtx(ctx, "HyperOS"); err != nil {
		t.Errorf("FollowTopic: %v", err)
	}
	if _, err := c.UnfollowTopicWithCtx(ctx, "HyperOS"); err != nil {
		t.Errorf("UnfollowTopic: %v", err)
	}

	// Create then delete a collection.
	created, err := c.CreateCollectionWithCtx(ctx, coolapk.CollectionDraft{Title: "验证临时收藏", Description: "live probe, delete me", Public: false})
	if err != nil {
		t.Fatalf("CreateCollection: %v", err)
	}
	var createdObj map[string]any
	if json.Unmarshal(created.Data, &createdObj) != nil {
		t.Fatalf("CreateCollection response not an object: %s", created.Data)
	}
	idStr, _ := createdObj["id"].(string)
	if idStr == "" {
		if f, ok := createdObj["id"].(float64); ok {
			idStr = strconv.FormatInt(int64(f), 10)
		}
	}
	if idStr == "" {
		t.Fatalf("CreateCollection returned no id: %s", created.Data)
	}
	t.Logf("created collection %s, deleting", idStr)
	if _, err := c.DeleteCollectionWithCtx(ctx, idStr); err != nil {
		t.Errorf("DeleteCollection: %v", err)
	}

	// Add then cancel a spam keyword.
	if err := c.AddSpamKeywordWithCtx(ctx, "验证临时屏蔽词xyz"); err != nil {
		t.Errorf("AddSpamKeyword: %v", err)
	}
	if err := c.CancelSpamKeywordWithCtx(ctx, "验证临时屏蔽词xyz"); err != nil {
		t.Errorf("CancelSpamKeyword: %v", err)
	}

	// Create then delete a feed (self-cleaning, clearly marked).
	published, err := c.CreateFeedWithCtx(ctx, coolapk.CreateFeedRequest{
		Message: "【验证】MyGoolApk 复刻库实测帖，验证后立即删除。", TargetType: "tag", TargetID: "HyperOS",
	})
	if err != nil {
		t.Fatalf("CreateFeed: %v", err)
	}
	var pubObj map[string]any
	if json.Unmarshal(published.Data, &pubObj) != nil {
		t.Fatalf("CreateFeed response not an object: %s", published.Data)
	}
	pubID, _ := pubObj["id"].(string)
	if pubID == "" {
		if f, ok := pubObj["id"].(float64); ok {
			pubID = strconv.FormatInt(int64(f), 10)
		}
	}
	if pubID == "" {
		t.Fatalf("CreateFeed returned no id: %s", published.Data)
	}
	t.Logf("published feed %s, deleting immediately", pubID)
	if _, err := c.DeleteFeedWithCtx(ctx, pubID); err != nil {
		t.Errorf("DeleteFeed: %v", err)
	}
}
