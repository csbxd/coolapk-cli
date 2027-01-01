package coolapk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ReplyRequest posts a reply.
type ReplyRequest struct {
	Message         string
	Pic             string
	ReplyAndForward bool
}

// ReplyFeedWithCtx replies to a feed.
func (c *Coolapk) ReplyFeedWithCtx(ctx context.Context, id int, req ReplyRequest) (*RawResponse, error) {
	return c.replyWithCtx(ctx, id, req, "feed")
}

// ReplyReplyWithCtx replies to a reply.
func (c *Coolapk) ReplyReplyWithCtx(ctx context.Context, id int, req ReplyRequest) (*RawResponse, error) {
	return c.replyWithCtx(ctx, id, req, "reply")
}

func (c *Coolapk) replyWithCtx(ctx context.Context, id int, req ReplyRequest, kind string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("message", req.Message)
	if req.ReplyAndForward {
		form.Set("replyAndForward", "1")
	} else {
		form.Set("replyAndForward", "0")
	}
	if req.Pic != "" {
		form.Set("pic", req.Pic)
	}
	form.Set("id", strconv.Itoa(id))
	form.Set("type", kind)
	return c.PostFormWithCtx(ctx, "/feed/reply", nil, form)
}

// ProductReview is a product review attached to a feed.
type ProductReview struct {
	Stars int
	Items []int
	Good  string
	Bad   string
	Owner bool
}

// FeedArticleBlock is one block of an article feed.
type FeedArticleBlock struct {
	Type        string `json:"type"`
	Message     string `json:"message,omitempty"`
	URL         string `json:"url,omitempty"`
	Description string `json:"description,omitempty"`
}

// FeedArticle is an article feed body.
type FeedArticle struct {
	Title  string             `json:"title,omitempty"`
	Cover  string             `json:"cover,omitempty"`
	Blocks []FeedArticleBlock `json:"blocks,omitempty"`
}

// CreateFeedRequest creates or edits a feed.
type CreateFeedRequest struct {
	OriginalType  int
	VideoURL      string
	VideoInfo     string
	ExtraPic      string
	ExtraInfo     string
	Message       string
	BigCover      bool
	ExtraTitle    string
	ExtraURL      string
	PublishStatus int
	TargetType    string
	TargetID      string
	SubTabID      string
	SubTabData    string
	SubCategory   string
	Review        *ProductReview
	Article       *FeedArticle
	Type          string
	QuestionID    string
	Pic           string
}

// form converts the request into the createFeed form.
func (r CreateFeedRequest) form(id string) url.Values {
	v := url.Values{}
	if id != "" {
		v.Set("id", id)
	}
	v.Set("message", r.Message)
	v.Set("type", "1")
	v.Set("status", "1")
	v.Set("publish_status", strconv.Itoa(r.PublishStatus))
	v.Set("original_type", strconv.Itoa(r.OriginalType))
	if r.VideoURL != "" {
		v.Set("media_type", "2")
		v.Set("media_url", r.VideoURL)
		v.Set("media_info", r.VideoInfo)
	}
	if r.ExtraPic != "" {
		v.Set("extra_pic", r.ExtraPic)
	}
	if r.ExtraInfo != "" {
		v.Set("extra_info", r.ExtraInfo)
	}
	if r.SubTabID != "" {
		v.Set("tsubid", r.SubTabID)
	}
	if r.SubTabData != "" {
		v.Set("tsubdata", r.SubTabData)
	}
	if r.SubCategory != "" {
		v.Set("tsubdata[category]", r.SubCategory)
	}
	if r.Article != nil {
		v.Set("is_html_article", "1")
		if r.Article.Title != "" {
			v.Set("message_title", r.Article.Title)
		}
		if r.Article.Cover != "" {
			v.Set("message_cover", r.Article.Cover)
		}
		if raw, err := json.Marshal(r.Article.Blocks); err == nil {
			v.Set("message", string(raw))
		}
	} else if r.BigCover {
		v.Set("is_html_article", "1")
	}
	if r.Pic != "" {
		v.Set("pic", r.Pic)
	}
	if r.Review != nil {
		v.Set("rating_score_1", strconv.Itoa(r.Review.Stars))
		for i, item := range r.Review.Items {
			v.Set(fmt.Sprintf("v4_score_item_%d", i+1), strconv.Itoa(item))
		}
		if r.Review.Good != "" {
			v.Set("comment_good", r.Review.Good)
		}
		if r.Review.Bad != "" {
			v.Set("comment_bad", r.Review.Bad)
		}
		if r.Review.Owner {
			v.Set("buy_status", "1")
		} else {
			v.Set("buy_status", "0")
		}
	}
	if r.ExtraTitle != "" {
		v.Set("extra_title", r.ExtraTitle)
	}
	if r.ExtraURL != "" {
		v.Set("extra_url", r.ExtraURL)
	}
	if r.TargetType != "" {
		v.Set("targetType", r.TargetType)
	}
	if r.TargetID != "" {
		v.Set("targetId", r.TargetID)
	}
	if r.QuestionID != "" {
		v.Set("fid", r.QuestionID)
	}
	if r.Type != "" {
		v.Set("type", r.Type)
	}
	return v
}

// CreateFeedWithCtx creates a feed.
func (c *Coolapk) CreateFeedWithCtx(ctx context.Context, req CreateFeedRequest) (*RawResponse, error) {
	return c.PostFormWithCtx(ctx, "/feed/createFeed", nil, req.form(""))
}

// SearchFeedTagsWithCtx searches feed tags.
func (c *Coolapk) SearchFeedTagsWithCtx(ctx context.Context, keyword string, page int, firstItem, lastItem string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("q", keyword)
	setIntQuery(q, "page", page)
	setQuery(q, "firstItem", firstItem)
	setQuery(q, "lastItem", lastItem)
	return c.requestWithContentType(ctx, "GET", "/feed/searchTag", q, nil, "")
}

// CreateVoteOpinionWithCtx posts a vote opinion.
func (c *Coolapk) CreateVoteOpinionWithCtx(ctx context.Context, feedID, message string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("type", "voteComment")
	form.Set("fid", feedID)
	form.Set("extra_key", "")
	form.Set("productId", "0")
	form.Set("is_ks_doc", "0")
	form.Set("message", message)
	return c.PostFormWithCtx(ctx, "/feed/createFeed", nil, form)
}

var _ = strings.TrimSpace
