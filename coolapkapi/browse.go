package coolapk

import (
	"context"
	"net/url"
	"strconv"
)

// HomeFeedRequest asks for the home feed.
type HomeFeedRequest struct {
	Page      int
	FirstItem string
	LastItem  string
}

// GetHomeFeedWithCtx fetches the home (recommend) feed.
func (c *Coolapk) GetHomeFeedWithCtx(ctx context.Context, req HomeFeedRequest) (*RawResponse, error) {
	q := url.Values{}
	setIntQuery(q, "page", req.Page)
	firstLaunch := "0"
	if c.firstLaunch {
		firstLaunch = "1"
	}
	q.Set("firstLaunch", firstLaunch)
	if c.installTime != 0 {
		q.Set("installTime", strconv.FormatInt(c.installTime, 10))
	}
	setQuery(q, "firstItem", req.FirstItem)
	setQuery(q, "lastItem", req.LastItem)
	q.Set("ids", "")
	c.firstLaunch = false
	return c.requestWithContentType(ctx, "GET", "/main/indexV8", q, nil, "")
}

// PageDataListRequest asks for a server page's data list.
type PageDataListRequest struct {
	URL       string
	Title     string
	Page      int
	FirstItem string
	LastItem  string
}

// GetPageDataListWithCtx fetches a server page's data list.
func (c *Coolapk) GetPageDataListWithCtx(ctx context.Context, req PageDataListRequest) (*RawResponse, error) {
	q := url.Values{}
	q.Set("url", req.URL)
	q.Set("title", req.Title)
	setIntQuery(q, "page", req.Page)
	setQuery(q, "firstItem", req.FirstItem)
	setQuery(q, "lastItem", req.LastItem)
	return c.requestWithContentType(ctx, "GET", "/page/dataList", q, nil, "")
}

// FeedDetailRequest asks for one feed's detail.
type FeedDetailRequest struct {
	ID      int
	FromAPI string
	ReplyID int
}

// GetFeedDetailRawWithCtx fetches a feed's detail as a raw response.
func (c *Coolapk) GetFeedDetailRawWithCtx(ctx context.Context, req FeedDetailRequest) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", strconv.Itoa(req.ID))
	if req.ReplyID != 0 {
		q.Set("rid", strconv.Itoa(req.ReplyID))
	}
	q.Set("fromApi", req.FromAPI)
	return c.requestWithContentType(ctx, "POST", "/feed/detail", q, nil, "")
}

// GetFeedRepliesWithCtx fetches a feed's replies.
func (c *Coolapk) GetFeedRepliesWithCtx(ctx context.Context, id int, feedType string, list ListRequest, listType string, authorOnly bool) (*RawResponse, error) {
	if listType == "" {
		listType = "lastupdate_desc"
	}
	q := url.Values{}
	q.Set("id", strconv.Itoa(id))
	q.Set("feedType", feedType)
	q.Set("discussMode", "1")
	q.Set("listType", listType)
	q.Set("blockStatus", "1")
	if authorOnly {
		q.Set("fromFeedAuthor", "1")
	} else {
		q.Set("fromFeedAuthor", "0")
	}
	setIntQuery(q, "page", list.Page)
	setQuery(q, "firstItem", list.FirstItem)
	setQuery(q, "lastItem", list.LastItem)
	return c.requestWithContentType(ctx, "GET", "/feed/replyList", q, nil, "")
}

// GetChildRepliesWithCtx fetches the replies to one reply.
func (c *Coolapk) GetChildRepliesWithCtx(ctx context.Context, id int, list ListRequest) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", strconv.Itoa(id))
	q.Set("feedType", "feed_reply")
	q.Set("discussMode", "1")
	q.Set("listType", "1")
	q.Set("blockStatus", "1")
	q.Set("fromFeedAuthor", "0")
	setIntQuery(q, "page", list.Page)
	setQuery(q, "firstItem", list.FirstItem)
	setQuery(q, "lastItem", list.LastItem)
	return c.requestWithContentType(ctx, "GET", "/feed/replyList", q, nil, "")
}

// TopicFeedRequest asks for a topic's feed.
type TopicFeedRequest struct {
	Tag       string
	Page      int
	FirstItem string
	LastItem  string
}

// GetTopicFeedWithCtx fetches a topic's feed.
func (c *Coolapk) GetTopicFeedWithCtx(ctx context.Context, req TopicFeedRequest) (*RawResponse, error) {
	q := url.Values{}
	q.Set("tag", req.Tag)
	setIntQuery(q, "page", req.Page)
	setQuery(q, "firstItem", req.FirstItem)
	setQuery(q, "lastItem", req.LastItem)
	return c.requestWithContentType(ctx, "GET", "/topic/tagFeedList", q, nil, "")
}

// SearchRequest asks for a search.
type SearchRequest struct {
	Type        string
	FeedType    string
	Sort        string
	SearchValue string
	Page        int
	CityCode    string
	Strict      bool
	PageType    string
	PageParam   string
	FirstItem   string
	LastItem    string
}

// SearchWithCtx searches.
func (c *Coolapk) SearchWithCtx(ctx context.Context, req SearchRequest) (*RawResponse, error) {
	q := url.Values{}
	q.Set("type", req.Type)
	if req.FeedType != "" {
		q.Set("feedType", req.FeedType)
	}
	if req.Type == "feed" {
		sort := req.Sort
		if req.FeedType == "feedArticle" {
			sort = ""
		} else if sort == "" {
			sort = "none"
			if req.PageType == "product_phone" {
				sort = "default"
			}
		}
		q.Set("sort", sort)
		if req.FeedType == "feedArticle" || req.Strict {
			q.Set("isStrict", "1")
		} else {
			q.Set("isStrict", "0")
		}
	} else if req.Sort != "" {
		q.Set("sort", req.Sort)
	}
	q.Set("searchValue", req.SearchValue)
	setIntQuery(q, "page", req.Page)
	if req.CityCode != "" {
		q.Set("city_code", req.CityCode)
	}
	if req.PageType != "" {
		q.Set("pageType", req.PageType)
	}
	if req.PageParam != "" {
		q.Set("pageParam", req.PageParam)
	}
	if req.Type == "ershou" {
		q.Set("status", "1")
		q.Set("deal_type", "0")
		q.Set("is_link", "0")
		q.Set("ershou_type", "0")
		q.Set("product_id", "0")
		q.Set("tags", "0")
	}
	setQuery(q, "firstItem", req.FirstItem)
	setQuery(q, "lastItem", req.LastItem)
	return c.requestWithContentType(ctx, "GET", "/search", q, nil, "")
}

// GetHotSearchWithCtx fetches the hot-search list.
func (c *Coolapk) GetHotSearchWithCtx(ctx context.Context) (*RawResponse, error) {
	q := url.Values{}
	q.Set("refresh", "0")
	q.Set("returnType", "all")
	q.Set("type", "hotSearch")
	return c.requestWithContentType(ctx, "GET", "/search", q, nil, "")
}

// GetSearchSuggestionsWithCtx fetches search suggestions.
func (c *Coolapk) GetSearchSuggestionsWithCtx(ctx context.Context, keyword string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("searchValue", keyword)
	return c.requestWithContentType(ctx, "GET", "/search/suggestSearchWordsNew", q, nil, "")
}

// GetReplyDetailWithCtx fetches one reply's detail.
func (c *Coolapk) GetReplyDetailWithCtx(ctx context.Context, id string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	return c.getWithQuery(ctx, "/feed/replyDetail", q)
}
