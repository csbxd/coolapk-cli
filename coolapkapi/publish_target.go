package coolapk

import (
	"context"
	"net/url"
	"strconv"
)

// LoadFeedShareURLWithCtx resolves a share URL.
func (c *Coolapk) LoadFeedShareURLWithCtx(ctx context.Context, link string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("url", link)
	return c.postWithQuery(ctx, "POST", "/feed/loadShareUrl", q)
}

// GetPublishVideoInfoWithCtx fetches publish video info.
func (c *Coolapk) GetPublishVideoInfoWithCtx(ctx context.Context, link string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("url", link)
	return c.getWithQuery(ctx, "/player/getInfo", q)
}

// GetRecentFeedTargetsWithCtx fetches recent publish targets.
func (c *Coolapk) GetRecentFeedTargetsWithCtx(ctx context.Context, page int) (*RawResponse, error) {
	q := url.Values{}
	setIntQuery(q, "page", page)
	return c.getWithQuery(ctx, "/member/recentFeedTargetList", q)
}

// CheckTopicPublishLimitWithCtx checks whether a topic allows publishing.
func (c *Coolapk) CheckTopicPublishLimitWithCtx(ctx context.Context, param string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("tags", param)
	q.Set("feedType", "feed")
	return c.getWithQuery(ctx, "/topic/checkPublishLimit", q)
}

// CheckSubTabPublishLimitWithCtx checks whether a sub-tab allows publishing.
func (c *Coolapk) CheckSubTabPublishLimitWithCtx(ctx context.Context, kind, targetID, sectionID, sectionTitle string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("targetType", kind)
	q.Set("targetId", targetID)
	q.Set("subTabId", sectionID)
	q.Set("subTabTitle", sectionTitle)
	return c.getWithQuery(ctx, "/feed/checkSubTabPublishLimit", q)
}

// ResolveFeedVideoWithCtx resolves a feed video's playback URL.
func (c *Coolapk) ResolveFeedVideoWithCtx(ctx context.Context, streamParams string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("params", streamParams)
	return c.PostFormWithCtx(ctx, "/player/getUrl", nil, form)
}

var _ = strconv.Itoa
