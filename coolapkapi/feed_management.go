package coolapk

import (
	"context"
	"net/url"
	"strconv"
)

// EditFeedWithCtx edits a feed.
func (c *Coolapk) EditFeedWithCtx(ctx context.Context, editID string, req CreateFeedRequest) (*RawResponse, error) {
	return c.PostFormWithCtx(ctx, "/feed/changeFeed", nil, req.form(editID))
}

// SetFeedPrivateWithCtx sets a feed's visibility.
func (c *Coolapk) SetFeedPrivateWithCtx(ctx context.Context, id string, private bool) (*RawResponse, error) {
	form := url.Values{}
	form.Set("id", id)
	if private {
		form.Set("publish_status", "1")
	} else {
		form.Set("publish_status", "0")
	}
	return c.PostFormWithCtx(ctx, "/feed/updatePublishStatus", nil, form)
}

// SetProfileFeedPinnedWithCtx pins or unpins a feed on a profile.
func (c *Coolapk) SetProfileFeedPinnedWithCtx(ctx context.Context, uid, id string, pinned bool) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	if pinned {
		return c.getWithQuery(ctx, "/feed/addTopToNode", q)
	}
	return c.getWithQuery(ctx, "/feed/cancelTopFromNode", q)
}

// SetFeedReplyPinnedWithCtx pins or unpins a reply.
func (c *Coolapk) SetFeedReplyPinnedWithCtx(ctx context.Context, feedID, replyID string, pinned bool) (*RawResponse, error) {
	q := url.Values{}
	q.Set("fid", feedID)
	q.Set("rid", replyID)
	if pinned {
		return c.getWithQuery(ctx, "/feed/addReplyTopToFeed", q)
	}
	return c.getWithQuery(ctx, "/feed/cancelReplyTopFromFeed", q)
}

// GetFeedEditWithCtx fetches a feed's editable source.
func (c *Coolapk) GetFeedEditWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/feed/changeDetail", q)
}

// GetFeedChangeHistoryWithCtx fetches a feed's change history.
func (c *Coolapk) GetFeedChangeHistoryWithCtx(ctx context.Context, id string, page int) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	setIntQuery(q, "page", page)
	return c.getWithQuery(ctx, "/feed/changeHistoryList", q)
}

// GetFeedChangeVersionWithCtx fetches one change-history version.
func (c *Coolapk) GetFeedChangeVersionWithCtx(ctx context.Context, historyID string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", historyID)
	return c.getWithQuery(ctx, "/feed/changeHistoryDetail", q)
}

// DeleteFeedWithCtx deletes a feed.
func (c *Coolapk) DeleteFeedWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/feed/deleteFeed", q)
}

// DeleteReplyWithCtx deletes a reply.
func (c *Coolapk) DeleteReplyWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/feed/deleteReply", q)
}

// LikeFeedWithCtx likes a feed.
func (c *Coolapk) LikeFeedWithCtx(ctx context.Context, feedID int) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", strconv.Itoa(feedID))
	return c.getWithQuery(ctx, "/feed/like", q)
}

// UnlikeFeedWithCtx unlikes a feed.
func (c *Coolapk) UnlikeFeedWithCtx(ctx context.Context, feedID int) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", strconv.Itoa(feedID))
	return c.getWithQuery(ctx, "/feed/unlike", q)
}

// LikeReplyWithCtx likes a reply.
func (c *Coolapk) LikeReplyWithCtx(ctx context.Context, replyID int) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", strconv.Itoa(replyID))
	return c.getWithQuery(ctx, "/feed/likeReply", q)
}

// UnlikeReplyWithCtx unlikes a reply.
func (c *Coolapk) UnlikeReplyWithCtx(ctx context.Context, replyID int) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", strconv.Itoa(replyID))
	return c.getWithQuery(ctx, "/feed/unlikeReply", q)
}
