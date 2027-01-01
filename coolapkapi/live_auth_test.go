//go:build live

package coolapk_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

// TestLiveAuth verifies logged-in behaviour against the real API using the
// session stored in the LIVE_IDENTITY identity.json file (never printed).
// It performs reads only, plus an upload preparation (no file is sent).
func TestLiveAuth(t *testing.T) {
	path := os.Getenv("LIVE_IDENTITY")
	if path == "" {
		t.Skip("LIVE_IDENTITY not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var identity struct {
		Device  token.Device    `json:"device"`
		Session coolapk.Session `json:"session"`
	}
	if err := json.Unmarshal(raw, &identity); err != nil {
		t.Fatal(err)
	}
	if !identity.Session.IsLoggedIn() {
		t.Fatal("identity has no logged-in session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	c := coolapk.New()
	c.MinRequestInterval = 120 * time.Millisecond
	c.Device = identity.Device
	c.SetSession(identity.Session)
	c.OnResponse = func(info coolapk.ResponseInfo) {
		t.Logf("  -> %s %s HTTP %d status=%d err=%v", info.Method, info.Path, info.StatusCode, info.Status, info.Err)
	}
	check := func(name string, resp *coolapk.RawResponse, err error) {
		if err != nil {
			t.Errorf("%s: %v", name, err)
			return
		}
		snip := resp.Data
		if len(snip) > 120 {
			snip = snip[:120]
		}
		t.Logf("%s: OK %s", name, snip)
	}

	sess, err := c.CheckLoginInfoWithCtx(ctx)
	if err != nil {
		t.Errorf("CheckLoginInfo: %v", err)
	} else {
		t.Logf("CheckLoginInfo: uid=%s username=%s loggedIn=%v tokenRotated=%v cdid=%v",
			sess.UID, sess.Username, sess.IsLoggedIn(), sess.Token != identity.Session.Token, sess.CDID != "")
	}
	r, err := c.GetSessionInfoWithCtx(ctx, true)
	check("GetSessionInfo cold", r, err)
	r, err = c.GetUnreadCountWithCtx(ctx)
	check("GetUnreadCount", r, err)
	for _, kind := range []coolapk.NotificationKind{coolapk.NotificationAll, coolapk.NotificationFeedLike, coolapk.NotificationFollow} {
		r, err = c.GetNotificationListWithCtx(ctx, kind, coolapk.ListRequest{Page: 1})
		check("GetNotificationList", r, err)
	}
	r, err = c.GetMessageListWithCtx(ctx, coolapk.ListRequest{Page: 1})
	check("GetMessageList", r, err)
	r, err = c.GetCollectionsWithCtx(ctx, coolapk.CollectionListRequest{Type: "feed", ShowDefault: 1, Page: 1})
	check("GetCollections", r, err)
	r, err = c.GetUserProfileWithCtx(ctx, identity.Session.UID)
	check("GetUserProfile own", r, err)
	r, err = c.GetUserFeedWithCtx(ctx, identity.Session.UID, coolapk.ListRequest{Page: 1})
	check("GetUserFeed own", r, err)
	cfg, err := c.GetSpamWordConfigWithCtx(ctx)
	if err != nil {
		t.Errorf("GetSpamWordConfig: %v", err)
	} else {
		t.Logf("GetSpamWordConfig: max=%d nodes=%d users=%d keywords=%d", cfg.MaxCount, len(cfg.Nodes), len(cfg.Users), len(cfg.Keywords))
	}
	r, err = c.GetNotificationSettingsWithCtx(ctx)
	check("GetNotificationSettings", r, err)
	id, err := c.EnsureCDIDWithCtx(ctx)
	t.Logf("EnsureCDID: %q err=%v", id, err)
	if err != nil {
		t.Errorf("EnsureCDID: %v", err)
	}
	prep, err := c.PrepareUploadWithCtx(ctx, coolapk.UploadPrepareRequest{
		Bucket: "image", Dir: "feed", FeedType: "feed",
		Files: []coolapk.UploadFile{{Name: "probe.png", Resolution: "1x1", MD5: "d41d8cd98f00b204e9800998ecf8427e"}},
	})
	if err != nil {
		t.Errorf("PrepareUpload: %v", err)
	} else {
		t.Logf("PrepareUpload: endpoint=%s bucket=%s files=%d accessKey=%v", prep.Endpoint, prep.Bucket, len(prep.Files), prep.AccessKeyID != "")
		if len(prep.Files) > 0 {
			t.Logf("  prepared file: %+v", prep.Files[0])
		}
	}
}
