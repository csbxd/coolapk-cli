package coolapk

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/andybalholm/brotli"
)

// RawResponse is one API response, with its envelope's data field raw.
type RawResponse struct {
	Data   json.RawMessage
	Header http.Header
	Body   []byte
	// StatusCode is the HTTP status; Status and Message come from the
	// envelope when present.
	StatusCode int
	Status     int
	Message    string
}

// Decode unmarshals the data field into v.
func (r *RawResponse) Decode(v any) error {
	if r == nil {
		return fmt.Errorf("coolapk: nil response")
	}
	return unmarshalJSON(r.Data, v)
}

func unmarshalJSON(data []byte, v any) error {
	// UseNumber is not needed here: callers that want numbers decode
	// RawResponse.Data themselves.
	return json.Unmarshal(data, v)
}

// decodedBody wraps a response body, decompressing it as it is read.
type decodedBody struct {
	r io.ReadCloser
}

func (d *decodedBody) Read(p []byte) (int, error) { return d.r.Read(p) }
func (d *decodedBody) Close() error               { return d.r.Close() }

// decodeBody decompresses resp.Body according to Content-Encoding.
func decodeBody(resp *http.Response) (io.ReadCloser, error) {
	switch enc := resp.Header.Get("Content-Encoding"); enc {
	case "", "identity":
		return resp.Body, nil
	case "gzip":
		zr, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		return &decodedBody{r: zr}, nil
	case "deflate":
		zr, err := zlib.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		return &decodedBody{r: zr}, nil
	case "br":
		return &decodedBody{r: io.NopCloser(brotli.NewReader(resp.Body))}, nil
	default:
		return nil, fmt.Errorf("coolapk: unsupported Content-Encoding %q", enc)
	}
}

// allowsMediaRedirect reports whether a redirect to a media host may be
// followed for the given request.
func allowsMediaRedirect(req *http.Request, via []*http.Request) bool {
	if len(via) == 0 {
		return false
	}
	// The live-photo video URL is fetched through a redirect to a signed
	// media URL; allow it when the target carries an auth_key.
	return strings.Contains(req.URL.Query().Get("auth_key"), "") && req.URL.Host != "" && strings.Contains(req.URL.String(), "auth_key")
}

func (c *Coolapk) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

// requestWithContentType performs a request, parsing the envelope and
// reporting the outcome to OnResponse.
func (c *Coolapk) requestWithContentType(ctx context.Context, method, path string, query url.Values, body []byte, contentType string) (*RawResponse, error) {
	return c.requestRawWithContentType(ctx, method, path, query, body, contentType, false)
}

func (c *Coolapk) requestRawWithContentType(ctx context.Context, method, path string, query url.Values, body []byte, contentType string, raw bool) (*RawResponse, error) {
	if err := c.riskBlocked(ctx); err != nil {
		return nil, err
	}
	if err := c.pace(ctx); err != nil {
		return nil, err
	}
	snap := c.identitySnapshot()
	start := time.Now()
	resp, err := c.doRequest(ctx, method, path, query, body, contentType, snap)
	duration := time.Since(start)
	if err != nil {
		c.report(ResponseInfo{Method: method, Path: path, Query: query, Duration: duration, Err: err})
		return nil, err
	}
	defer resp.Body.Close()
	decoded, err := decodeBody(resp)
	if err != nil {
		c.report(ResponseInfo{Method: method, Path: path, Query: query, StatusCode: resp.StatusCode, Duration: duration, Err: err})
		return nil, err
	}
	defer decoded.Close()
	data, err := io.ReadAll(decoded)
	if err != nil {
		c.report(ResponseInfo{Method: method, Path: path, Query: query, StatusCode: resp.StatusCode, Duration: duration, Err: err})
		return nil, err
	}
	if raw {
		out := &RawResponse{Data: data, Header: resp.Header, Body: data, StatusCode: resp.StatusCode}
		c.report(ResponseInfo{Method: method, Path: path, Query: query, StatusCode: resp.StatusCode, Duration: duration})
		return out, nil
	}
	if apiErr := decodeAPIError(resp.StatusCode, data); apiErr != nil {
		c.noteRisk(apiErr)
		c.report(ResponseInfo{Method: method, Path: path, Query: query, StatusCode: resp.StatusCode, Status: apiErr.Status, Message: apiErr.Message, Duration: duration, Err: apiErr})
		return nil, apiErr
	}
	envelopeData, err := parseEnvelope(data)
	if err != nil {
		c.report(ResponseInfo{Method: method, Path: path, Query: query, StatusCode: resp.StatusCode, Duration: duration, Err: err})
		return nil, err
	}
	out := &RawResponse{Data: envelopeData, Header: resp.Header, Body: data, StatusCode: resp.StatusCode}
	var env struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(data, &env)
	out.Status, out.Message = env.Status, env.Message
	c.report(ResponseInfo{Method: method, Path: path, Query: query, StatusCode: resp.StatusCode, Status: out.Status, Message: out.Message, Duration: duration})
	return out, nil
}

func (c *Coolapk) report(info ResponseInfo) {
	if c.OnResponse != nil {
		c.OnResponse(info)
	}
}

// doRequest builds and sends one HTTP request.
func (c *Coolapk) doRequest(ctx context.Context, method, path string, query url.Values, body []byte, contentType string, snap identitySnapshot) (*http.Response, error) {
	u := c.APIEndpoint + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, err
	}
	for k, vs := range snap.device.Headers(time.Now().Unix()) {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	if cookie := snap.session.Cookie(); cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if body != nil && strings.Contains(contentType, "multipart/form-data") {
		req.Header.Set("Upload-Draft-Interop-Version", "6")
		req.Header.Set("Upload-Complete", "?1")
	}
	return c.httpClient().Do(req)
}

// parseParameters converts a map of string parameters into url.Values.
func parseParameters(params map[string]string) url.Values {
	v := url.Values{}
	for k, val := range params {
		v.Set(k, val)
	}
	return v
}

// parameterValues converts a map of string parameters into url.Values,
// skipping empty values.
func parameterValues(params map[string]string) url.Values {
	v := url.Values{}
	for k, val := range params {
		if val != "" {
			v.Set(k, val)
		}
	}
	return v
}

// setQuery sets a query parameter, omitting empty values.
func setQuery(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func setIntQuery(q url.Values, key string, value int) {
	q.Set(key, strconv.Itoa(value))
}
