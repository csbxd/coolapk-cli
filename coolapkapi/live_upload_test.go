//go:build live

package coolapk_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

func TestLiveUploadToOSS(t *testing.T) {
	raw, _ := os.ReadFile(os.Getenv("LIVE_IDENTITY"))
	var identity struct {
		Device  token.Device    `json:"device"`
		Session coolapk.Session `json:"session"`
	}
	if err := json.Unmarshal(raw, &identity); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := coolapk.New()
	c.Device = identity.Device
	c.SetSession(identity.Session)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	_ = color.RGBA{}
	prep, err := c.PrepareUploadWithCtx(ctx, coolapk.UploadPrepareRequest{
		Bucket: "image", Dir: "feed", FeedType: "feed",
		Files: []coolapk.UploadFile{{Name: "probe.png", Resolution: "1x1", MD5: "x"}},
	})
	if err != nil {
		t.Fatalf("PrepareUpload: %v", err)
	}
	urls, err := coolapk.UploadToOSSWithCtx(ctx, prep, []coolapk.OSSFile{{Data: buf.Bytes(), ContentType: "image/png"}})
	if err != nil {
		t.Fatalf("UploadToOSS: %v", err)
	}
	t.Logf("uploaded: %v", urls)
	if len(urls) != 1 || urls[0] == "" {
		t.Fatal("no url returned")
	}
}
