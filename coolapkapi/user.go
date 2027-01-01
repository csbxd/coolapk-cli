package coolapk

import (
	"context"
	"net/url"
)

// GetUserFeedWithCtx fetches a user's feed.
func (c *Coolapk) GetUserFeedWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	q.Set("showAnonymous", "1")
	q.Set("isIncludeTop", "1")
	q.Set("showDoing", "1")
	setIntQuery(q, "page", list.Page)
	setQuery(q, "firstItem", list.FirstItem)
	setQuery(q, "lastItem", list.LastItem)
	return c.requestWithContentType(ctx, "GET", "/user/feedList", q, nil, "")
}

// GetUserArticleFeedWithCtx fetches a user's article feed.
func (c *Coolapk) GetUserArticleFeedWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/htmlFeedList", extra, list)
}

// GetUserQuestionFeedWithCtx fetches a user's question and answer feed.
func (c *Coolapk) GetUserQuestionFeedWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/questionAndAnswerList", extra, list)
}

// GetUserReplyListWithCtx fetches a user's replies.
func (c *Coolapk) GetUserReplyListWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/replyList", extra, list)
}

// GetUserLikeListWithCtx fetches a user's liked feeds.
func (c *Coolapk) GetUserLikeListWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/likeList", extra, list)
}

// GetUserReplyToMeListWithCtx fetches replies to a user's feeds.
func (c *Coolapk) GetUserReplyToMeListWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/replyToMeList", extra, list)
}

// GetFansListWithCtx fetches a user's fans.
func (c *Coolapk) GetFansListWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/fansList", extra, list)
}

// GetFollowListWithCtx fetches a user's follows.
func (c *Coolapk) GetFollowListWithCtx(ctx context.Context, uid string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("uid", uid)
	return c.getList(ctx, "/user/followList", extra, list)
}

// GetUserSpaceWithCtx fetches a user's space.
func (c *Coolapk) GetUserSpaceWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/space", q)
}

// GetUserRatingDataWithCtx fetches a user's rating data.
func (c *Coolapk) GetUserRatingDataWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/userRatingData", q)
}

// GetUserProfileWithCtx fetches a user's profile.
func (c *Coolapk) GetUserProfileWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/profile", q)
}

// GetBlackListWithCtx fetches the blacklist.
func (c *Coolapk) GetBlackListWithCtx(ctx context.Context, list ListRequest) (*RawResponse, error) {
	return c.getList(ctx, "/user/blackList", nil, list)
}

// GetRecentHistoryWithCtx fetches recent visits.
func (c *Coolapk) GetRecentHistoryWithCtx(ctx context.Context, list ListRequest) (*RawResponse, error) {
	return c.getList(ctx, "/user/recentHistoryList", nil, list)
}

// GetHitHistoryWithCtx fetches browse history.
func (c *Coolapk) GetHitHistoryWithCtx(ctx context.Context, list ListRequest) (*RawResponse, error) {
	return c.getList(ctx, "/user/hitHistoryList", nil, list)
}

// DeleteViewHistoryWithCtx deletes one browse-history entry.
func (c *Coolapk) DeleteViewHistoryWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/user/deleteViewHistory", q)
}

// PinRecentVisitWithCtx pins a recent visit.
func (c *Coolapk) PinRecentVisitWithCtx(ctx context.Context, targetType, targetID string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("targetType", targetType)
	q.Set("targetId", targetID)
	return c.getWithQuery(ctx, "/user/addToTopRecentHistory", q)
}

// UnpinRecentVisitWithCtx unpins a recent visit.
func (c *Coolapk) UnpinRecentVisitWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/user/removeFromTopRecentHistory", q)
}

// DeleteRecentVisitWithCtx deletes a recent visit.
func (c *Coolapk) DeleteRecentVisitWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/user/deleteRecentHistory", q)
}

// ClearRecentVisitsWithCtx clears recent visits.
func (c *Coolapk) ClearRecentVisitsWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/user/clearRecentHistory", nil)
}

// FollowUserWithCtx follows a user.
func (c *Coolapk) FollowUserWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/follow", q)
}

// UnfollowUserWithCtx unfollows a user.
func (c *Coolapk) UnfollowUserWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/unfollow", q)
}

// AddToBlackListWithCtx adds a user to the blacklist.
func (c *Coolapk) AddToBlackListWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/addToBlackList", q)
}

// RemoveFromBlackListWithCtx removes a user from the blacklist.
func (c *Coolapk) RemoveFromBlackListWithCtx(ctx context.Context, uid string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("uid", uid)
	return c.getWithQuery(ctx, "/user/removeFromBlackList", q)
}
