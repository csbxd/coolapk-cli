package coolapk

import (
	"context"
	"net/url"
	"strconv"
)

// ListRequest paginates a list endpoint.
type ListRequest struct {
	Page      int
	FirstItem string
	LastItem  string
}

// getList fetches a list endpoint, adding page and cursor parameters.
func (c *Coolapk) getList(ctx context.Context, path string, extra url.Values, list ListRequest) (*RawResponse, error) {
	q := url.Values{}
	for k, vs := range extra {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	if list.Page != 0 {
		q.Set("page", strconv.Itoa(list.Page))
	}
	if list.FirstItem != "" {
		q.Set("firstItem", list.FirstItem)
	}
	if list.LastItem != "" {
		q.Set("lastItem", list.LastItem)
	}
	return c.requestWithContentType(ctx, "GET", path, q, nil, "")
}
