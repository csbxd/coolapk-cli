package coolapk

import (
	"context"
	"net/url"
	"strconv"
)

// GetProductDetailWithCtx fetches a product's detail.
func (c *Coolapk) GetProductDetailWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/product/detail", q)
}

// GetTopicDetailWithCtx fetches a topic's detail.
func (c *Coolapk) GetTopicDetailWithCtx(ctx context.Context, name string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("tag", name)
	return c.getWithQuery(ctx, "/topic/newTagDetail", q)
}

// GetEventDetailWithCtx fetches an event's detail.
func (c *Coolapk) GetEventDetailWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/event/detail", q)
}

// GetMainInitWithCtx fetches the main initialisation data.
func (c *Coolapk) GetMainInitWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/main/init", nil)
}

// LoadAccountConfigKeyWithCtx loads one account config key.
func (c *Coolapk) LoadAccountConfigKeyWithCtx(ctx context.Context, key string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("key", key)
	return c.getWithQuery(ctx, "/account/loadConfig", q)
}

// GetProductCategoriesWithCtx fetches product categories.
func (c *Coolapk) GetProductCategoriesWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/product/categories", nil)
}

// GetErshouBrandsWithCtx fetches second-hand brands.
func (c *Coolapk) GetErshouBrandsWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/erShou/brandList", nil)
}

// GetCollectionItemListWithCtx fetches a collection's items.
func (c *Coolapk) GetCollectionItemListWithCtx(ctx context.Context, id string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("id", id)
	return c.getList(ctx, "/collection/itemList", extra, list)
}

// GetChannelArticlesWithCtx fetches a channel's articles.
func (c *Coolapk) GetChannelArticlesWithCtx(ctx context.Context, id string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("dyhId", id)
	return c.getList(ctx, "/dyhArticle/list", extra, list)
}

// GetCollectionDetailWithCtx fetches a collection's detail.
func (c *Coolapk) GetCollectionDetailWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/collection/detail", q)
}

// CheckCollectionCountWithCtx checks the collection quota.
func (c *Coolapk) CheckCollectionCountWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/collection/checkCount", nil)
}

// CollectionDraft is a collection to create or update.
type CollectionDraft struct {
	Title       string
	Description string
	Pic         string
	Public      bool
}

// CreateCollectionWithCtx creates a collection.
func (c *Coolapk) CreateCollectionWithCtx(ctx context.Context, draft CollectionDraft) (*RawResponse, error) {
	form := url.Values{}
	form.Set("title", draft.Title)
	form.Set("description", draft.Description)
	form.Set("pic", draft.Pic)
	if draft.Public {
		form.Set("isOpen", "1")
	} else {
		form.Set("isOpen", "0")
	}
	form.Set("sourceId", "0")
	return c.PostFormWithCtx(ctx, "/collection/create", nil, form)
}

// UpdateCollectionWithCtx updates a collection.
func (c *Coolapk) UpdateCollectionWithCtx(ctx context.Context, id string, draft CollectionDraft) (*RawResponse, error) {
	form := url.Values{}
	form.Set("id", id)
	form.Set("title", draft.Title)
	form.Set("description", draft.Description)
	form.Set("pic", draft.Pic)
	if draft.Public {
		form.Set("isOpen", "1")
	} else {
		form.Set("isOpen", "0")
	}
	return c.PostFormWithCtx(ctx, "/collection/update", nil, form)
}

// DeleteCollectionWithCtx deletes a collection.
func (c *Coolapk) DeleteCollectionWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("id", id)
	return c.PostFormWithCtx(ctx, "/collection/delete", nil, form)
}

// RemoveUnusableCollectionItemsWithCtx removes unusable items.
func (c *Coolapk) RemoveUnusableCollectionItemsWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("colId", id)
	return c.getWithQuery(ctx, "/collection/removeUnUseItem", q)
}

// FollowCollectionWithCtx follows a collection.
func (c *Coolapk) FollowCollectionWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/collection/follow", q)
}

// UnfollowCollectionWithCtx unfollows a collection.
func (c *Coolapk) UnfollowCollectionWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/collection/unFollow", q)
}

// ChangeProductFollowWithCtx follows or unfollows a product.
func (c *Coolapk) ChangeProductFollowWithCtx(ctx context.Context, productID string, follow bool) (*RawResponse, error) {
	form := url.Values{}
	form.Set("id", productID)
	if follow {
		form.Set("status", "1")
	} else {
		form.Set("status", "0")
	}
	return c.PostFormWithCtx(ctx, "/product/changeFollowStatus", nil, form)
}

// GetAnswerListWithCtx fetches a question's answers.
func (c *Coolapk) GetAnswerListWithCtx(ctx context.Context, id, sort string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("id", id)
	extra.Set("sort", sort)
	return c.getList(ctx, "/question/answerList", extra, list)
}

// GetVoteCommentListWithCtx fetches a vote's comment list.
func (c *Coolapk) GetVoteCommentListWithCtx(ctx context.Context, id, listType string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("fid", id)
	extra.Set("extra_key", listType)
	return c.getList(ctx, "/vote/commentList", extra, list)
}

// RatingFilter filters a rating list.
type RatingFilter struct {
	Star     int
	Detailed *bool
	Comment  any
}

// RatingCommentAll, RatingWithComment and RatingWithoutComment select the
// comment filter for a rating list.
type RatingCommentAll struct{}
type RatingWithComment struct{}
type RatingWithoutComment struct{}

// ProductRatingsRequest asks for a product's ratings.
type ProductRatingsRequest struct {
	ListRequest
	RatingFilter
	ProductID string
	Owner     bool
}

// TopicRatingsRequest asks for a topic's ratings.
type TopicRatingsRequest struct {
	ListRequest
	TopicID  string
	Star     int
	Detailed *bool
	Comment  any
}

// GetTopicRatingsWithCtx fetches a topic's ratings.
func (c *Coolapk) GetTopicRatingsWithCtx(ctx context.Context, req TopicRatingsRequest) (*RawResponse, error) {
	return c.getNodeRatings(ctx, req.ListRequest, req.TopicID, 3, false, req.Star, req.Detailed, req.Comment)
}

// GetProductRatingsWithCtx fetches a product's ratings.
func (c *Coolapk) GetProductRatingsWithCtx(ctx context.Context, req ProductRatingsRequest) (*RawResponse, error) {
	return c.getNodeRatings(ctx, req.ListRequest, req.ProductID, 7, req.Owner, req.RatingFilter.Star, req.RatingFilter.Detailed, req.RatingFilter.Comment)
}

func (c *Coolapk) getNodeRatings(ctx context.Context, list ListRequest, targetID string, targetType int, owner bool, star int, detailed *bool, comment any) (*RawResponse, error) {
	q := url.Values{}
	q.Set("url", "/feed/nodeRatingList")
	setIntQuery(q, "page", list.Page)
	setQuery(q, "firstItem", list.FirstItem)
	setQuery(q, "lastItem", list.LastItem)
	if star != 0 {
		q.Set("star", strconv.Itoa(star))
	}
	if detailed != nil {
		if *detailed {
			q.Set("v4RatingItem", "1")
		} else {
			q.Set("v4RatingItem", "0")
		}
	}
	switch comment.(type) {
	case *RatingCommentAll:
		q.Set("ratingType", "-1")
	case *RatingWithComment:
		q.Set("ratingType", "1")
	case *RatingWithoutComment:
		q.Set("ratingType", "0")
	}
	q.Set("targetType", strconv.Itoa(targetType))
	q.Set("targetId", targetID)
	if targetType == 3 {
		q.Set("isOwner", "0")
	} else if owner {
		q.Set("isOwner", "1")
	}
	return c.requestWithContentType(ctx, "GET", "/page/dataList", q, nil, "")
}

// GetTopicRatingChartWithCtx fetches a topic's rating chart.
func (c *Coolapk) GetTopicRatingChartWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/topic/ratingChart", q)
}

// GetProductRatingChartWithCtx fetches a product's rating chart.
func (c *Coolapk) GetProductRatingChartWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/product/ratingChart", q)
}
