package coolapk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// LivePhotoVideoURL resolves a live photo cover to its video URL, following
// the server's redirect.
func (c *Coolapk) LivePhotoVideoURL(ctx context.Context, cover string) (string, error) {
	picURL := cover
	if !strings.HasPrefix(picURL, "http") {
		picURL = "https://image.coolapk.com/" + strings.TrimPrefix(picURL, "/")
	}
	q := url.Values{}
	q.Set("picUrl", picURL)
	client := c.httpClient()
	client = &http.Client{Transport: client.Transport, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	u := c.APIEndpoint + "/livePhoto/showVideo?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", err
	}
	for k, vs := range c.identitySnapshot().device.Headers(0) {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", fmt.Errorf("coolapk: live photo response has no video redirect")
	}
	if _, err := url.Parse(loc); err != nil {
		return "", fmt.Errorf("coolapk: invalid live photo video location")
	}
	return loc, nil
}
