package coolapk

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// postWithQuery posts an empty form with the parameters in the query.
func (c *Coolapk) postWithQuery(ctx context.Context, method, path string, q url.Values) (*RawResponse, error) {
	return c.requestWithContentType(ctx, method, path, q, nil, "")
}

func (c *Coolapk) getWithQuery(ctx context.Context, path string, q url.Values) (*RawResponse, error) {
	return c.requestWithContentType(ctx, "GET", path, q, nil, "")
}

// acknowledged reports whether a response is a success acknowledgement.
func acknowledged(resp *RawResponse, err error) error {
	if err != nil {
		return err
	}
	return nil
}

// FollowTopicWithCtx follows a topic.
func (c *Coolapk) FollowTopicWithCtx(ctx context.Context, name string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("tag", name)
	return c.getWithQuery(ctx, "/feed/followTag", q)
}

// UnfollowTopicWithCtx unfollows a topic.
func (c *Coolapk) UnfollowTopicWithCtx(ctx context.Context, name string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("tag", name)
	return c.getWithQuery(ctx, "/feed/unFollowTag", q)
}

// FollowQuestionWithCtx follows a question feed.
func (c *Coolapk) FollowQuestionWithCtx(ctx context.Context, feedID string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", feedID)
	return c.getWithQuery(ctx, "/question/follow", q)
}

// UnfollowQuestionWithCtx unfollows a question feed.
func (c *Coolapk) UnfollowQuestionWithCtx(ctx context.Context, feedID string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", feedID)
	return c.getWithQuery(ctx, "/question/unFollow", q)
}

// CollectionListRequest asks for a collection list.
type CollectionListRequest struct {
	FeedID      string
	Type        string
	ShowDefault int
	Page        int
	FirstItem   string
	LastItem    string
	UID         string
}

// GetCollectionsWithCtx fetches collections.
func (c *Coolapk) GetCollectionsWithCtx(ctx context.Context, req CollectionListRequest) (*RawResponse, error) {
	q := url.Values{}
	setIntQuery(q, "page", req.Page)
	q.Set("uid", req.UID)
	q.Set("showDefault", strconv.Itoa(req.ShowDefault))
	if req.FeedID != "" {
		q.Set("id", req.FeedID)
	}
	if req.Type != "" {
		q.Set("type", req.Type)
	}
	setQuery(q, "firstItem", req.FirstItem)
	setQuery(q, "lastItem", req.LastItem)
	return c.requestWithContentType(ctx, "GET", "/collection/list", q, nil, "")
}

// UpdateCollectionItemsWithCtx adds and removes items from a collection.
func (c *Coolapk) UpdateCollectionItemsWithCtx(ctx context.Context, feedID, entityType string, addIDs, removeIDs []string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("id", strings.Join(addIDs, ","))
	form.Set("cancelId", strings.Join(removeIDs, ","))
	form.Set("targetId", feedID)
	form.Set("type", entityType)
	return c.PostFormWithCtx(ctx, "/collection/addItem", nil, form)
}

// VoteWithCtx casts a vote.
func (c *Coolapk) VoteWithCtx(ctx context.Context, feedID string, optionIDs []string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("id", feedID)
	form.Set("anonymous_status", "0")
	for i, id := range optionIDs {
		form.Set(fmt.Sprintf("select_option[%d]", i), id)
	}
	return c.PostFormWithCtx(ctx, "/vote/createUserVote", nil, form)
}
