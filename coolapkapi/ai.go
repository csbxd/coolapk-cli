package coolapk

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// FeedAskRequest asks the AI assistant about a feed.
type FeedAskRequest struct {
	FeedID       int
	Model        string
	Prompt       string
	AIAccessKey  string
	StreamOutput *bool
}

// FeedAskEvent is one event from a feed-ask stream.
type FeedAskEvent struct {
	EntityType string
	Text       string
}

// FeedAskResult is the final answer of a feed-ask request.
type FeedAskResult struct {
	Text string
}

// FeedAskEntityID identifies an AI history item.
type FeedAskEntityID string

func (id FeedAskEntityID) String() string { return string(id) }

// FeedAskHistoryItem is one entry of the AI history for a feed.
type FeedAskHistoryItem struct {
	EntityType string          `json:"entityType"`
	Content    string          `json:"content"`
	EntityID   FeedAskEntityID `json:"entityId"`
}

func (i *FeedAskHistoryItem) UnmarshalJSON(data []byte) error {
	var raw struct {
		EntityType string          `json:"entityType"`
		Content    string          `json:"content"`
		EntityID   json.RawMessage `json:"entityId"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	i.EntityType, i.Content = raw.EntityType, raw.Content
	var s string
	if err := json.Unmarshal(raw.EntityID, &s); err == nil {
		i.EntityID = FeedAskEntityID(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(raw.EntityID, &n); err == nil {
		i.EntityID = FeedAskEntityID(n.String())
	}
	return nil
}

// GetFeedAskHistoryListWithCtx fetches the AI history for a feed.
func (c *Coolapk) GetFeedAskHistoryListWithCtx(ctx context.Context, feedID int) ([]FeedAskHistoryItem, error) {
	q := url.Values{}
	q.Set("feed_id", strconv.Itoa(feedID))
	resp, err := c.getWithQuery(ctx, "/ai/feedAskHistoryList", q)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("coolapk: response has no data field")
	}
	var items []FeedAskHistoryItem
	if err := json.Unmarshal(resp.Data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

type feedAskEventJSON struct {
	Data struct {
		EntityType string `json:"entityType"`
		Text       string `json:"text"`
	} `json:"data"`
}

// FeedAskWithCtx asks the AI assistant, reporting stream events to onEvent.
func (c *Coolapk) FeedAskWithCtx(ctx context.Context, req FeedAskRequest, onEvent func(FeedAskEvent)) (FeedAskResult, error) {
	form := url.Values{}
	form.Set("feed_id", strconv.Itoa(req.FeedID))
	form.Set("model", req.Model)
	form.Set("incremental_output", "1")
	stream := "0"
	if req.StreamOutput != nil {
		if *req.StreamOutput {
			stream = "1"
		}
	} else {
		stream = "1"
	}
	_ = stream
	form.Set("is_retry", "0")
	form.Set("aiAccessKey", req.AIAccessKey)
	form.Set("prompt", req.Prompt)

	u := c.APIEndpoint + "/ai/feedAsk?stream_output=" + stream
	httpReq, err := http.NewRequestWithContext(ctx, "POST", u, strings.NewReader(form.Encode()))
	if err != nil {
		return FeedAskResult{}, err
	}
	for k, vs := range c.identitySnapshot().device.Headers(0) {
		for _, v := range vs {
			httpReq.Header.Set(k, v)
		}
	}
	if cookie := c.identitySnapshot().session.Cookie(); cookie != "" {
		httpReq.Header.Set("Cookie", cookie)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient().Do(httpReq)
	if err != nil {
		return FeedAskResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return FeedAskResult{}, &APIError{StatusCode: resp.StatusCode, Message: resp.Status}
	}
	var final string
	var streamText strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	seen := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		line = strings.TrimPrefix(line, "data:")
		var ev feedAskEventJSON
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		seen = true
		event := FeedAskEvent{EntityType: ev.Data.EntityType, Text: ev.Data.Text}
		if onEvent != nil {
			onEvent(event)
		}
		switch ev.Data.EntityType {
		case "ai_prompt_answer":
			if ev.Data.Text != "" {
				final = ev.Data.Text
			}
		case "ai_prompt_answer_stream":
			streamText.WriteString(ev.Data.Text)
		}
	}
	if err := scanner.Err(); err != nil {
		return FeedAskResult{}, err
	}
	if !seen {
		return FeedAskResult{}, fmt.Errorf("coolapk: unexpected empty AI response")
	}
	if final == "" {
		final = streamText.String()
	}
	if final == "" {
		return FeedAskResult{}, fmt.Errorf("coolapk: AI stream returned no answer")
	}
	return FeedAskResult{Text: final}, nil
}
