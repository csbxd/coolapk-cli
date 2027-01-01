package coolapk

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/url"
	"strconv"
)

// MessageFeedCard is the card attached to a shared feed message.
type MessageFeedCard struct {
	URL       string `json:"url"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Subtitle  string `json:"sub_title"`
	Picture   string `json:"pic,omitempty"`
	ExtraPic  string `json:"extra_pic"`
	ExtraText string `json:"extra_text"`
}

// MessageRequest sends a private message.
type MessageRequest struct {
	UID         string
	Message     string
	FeedCard    *MessageFeedCard
	ImageObject string
}

// SendMessageWithCtx sends a private message as multipart form data.
func (c *Coolapk) SendMessageWithCtx(ctx context.Context, req MessageRequest) (*RawResponse, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("message", req.Message)
	if req.ImageObject != "" {
		_ = w.WriteField("message_pic", "/"+req.ImageObject)
	}
	if req.FeedCard != nil {
		typ := req.FeedCard.Type
		if typ == "" {
			typ = "feed"
		}
		card := map[string]any{
			"type": typ, "url": req.FeedCard.URL,
			"title": req.FeedCard.Title, "sub_title": req.FeedCard.Subtitle,
			"pic": req.FeedCard.Picture, "extra_pic": req.FeedCard.ExtraPic, "extra_text": req.FeedCard.ExtraText,
		}
		if raw, err := json.Marshal(card); err == nil {
			_ = w.WriteField("message_card", string(raw))
		}
	}
	_ = w.Close()
	q := url.Values{}
	q.Set("uid", req.UID)
	return c.requestWithContentType(ctx, "POST", "/message/send", q, buf.Bytes(), w.FormDataContentType())
}

// ShowMessageImageWithCtx fetches a message image.
func (c *Coolapk) ShowMessageImageWithCtx(ctx context.Context, id, size string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("id", id)
	q.Set("type", size)
	return c.requestRawWithContentType(ctx, "GET", "/message/showImage", q, nil, "", true)
}

// GetMessageListWithCtx fetches the message list.
func (c *Coolapk) GetMessageListWithCtx(ctx context.Context, list ListRequest) (*RawResponse, error) {
	return c.getList(ctx, "/message/list", nil, list)
}

// GetChatHistoryWithCtx fetches a chat thread.
func (c *Coolapk) GetChatHistoryWithCtx(ctx context.Context, ukey string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("ukey", ukey)
	return c.getList(ctx, "/message/chat", extra, list)
}

// MarkChatReadWithCtx marks a chat thread read.
func (c *Coolapk) MarkChatReadWithCtx(ctx context.Context, ukey string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("ukey", ukey)
	return c.getWithQuery(ctx, "/message/read", q)
}

// DeleteChatWithCtx deletes a chat thread.
func (c *Coolapk) DeleteChatWithCtx(ctx context.Context, ukey string) (*RawResponse, error) {
	q := url.Values{}
	q.Set("ukey", ukey)
	return c.getWithQuery(ctx, "/message/deleteChat", q)
}

// NotificationKind identifies a notification list.
type NotificationKind int

const (
	NotificationAll NotificationKind = iota
	NotificationFeedLike
	NotificationFollow
)

// GetNotificationListWithCtx fetches a notification list.
func (c *Coolapk) GetNotificationListWithCtx(ctx context.Context, kind NotificationKind, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	switch kind {
	case NotificationFeedLike:
		extra.Set("type", "feedlike")
	case NotificationFollow:
		extra.Set("type", "follow")
	}
	return c.getList(ctx, "/notificationV18/list", extra, list)
}

// MarkNotificationsReadWithCtx marks all notifications read.
func (c *Coolapk) MarkNotificationsReadWithCtx(ctx context.Context) (*RawResponse, error) {
	q := url.Values{}
	q.Set("type", "all")
	return c.getWithQuery(ctx, "/notification/clearCount", q)
}

// ClearNotificationsWithCtx clears all notifications.
func (c *Coolapk) ClearNotificationsWithCtx(ctx context.Context) (*RawResponse, error) {
	form := url.Values{}
	form.Set("type", "notification")
	return c.PostFormWithCtx(ctx, "/notificationV18/deleteAll", nil, form)
}

// GetServiceNotificationGroupsWithCtx fetches service-notice senders.
func (c *Coolapk) GetServiceNotificationGroupsWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/notificationV18/subGroupList", nil)
}

// GetServiceNotificationsWithCtx fetches one sender's service notices.
func (c *Coolapk) GetServiceNotificationsWithCtx(ctx context.Context, sender string, list ListRequest) (*RawResponse, error) {
	extra := url.Values{}
	extra.Set("noteType", sender)
	return c.getList(ctx, "/notificationV18/subList", extra, list)
}

// GetUnreadCountWithCtx fetches unread counts.
func (c *Coolapk) GetUnreadCountWithCtx(ctx context.Context) (*RawResponse, error) {
	return c.getWithQuery(ctx, "/notification/checkCount", nil)
}

// GetNotificationSettingsWithCtx fetches notification settings.
func (c *Coolapk) GetNotificationSettingsWithCtx(ctx context.Context) (*RawResponse, error) {
	q := url.Values{}
	q.Set("key", "system_config")
	return c.getWithQuery(ctx, "/account/loadConfig", q)
}

// UpdateSystemConfigWithCtx updates the system_config entry.
func (c *Coolapk) UpdateSystemConfigWithCtx(ctx context.Context, config map[string]string) (*RawResponse, error) {
	raw, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	form := url.Values{}
	form.Set("key", "system_config")
	form.Set("value", string(raw))
	return c.PostFormWithCtx(ctx, "/account/updateConfig", nil, form)
}

// SetReplyNotificationSubscriptionWithCtx toggles reply notifications.
func (c *Coolapk) SetReplyNotificationSubscriptionWithCtx(ctx context.Context, enabled bool) (*RawResponse, error) {
	value := "0"
	if enabled {
		value = "1"
	}
	return c.UpdateSystemConfigWithCtx(ctx, map[string]string{"subscribe_reply_notify": value})
}

var _ = strconv.Itoa
