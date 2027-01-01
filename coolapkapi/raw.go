package coolapk

import (
	"context"
	"crypto/rand"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"strings"
)

// GetRawWithCtx performs a raw GET, returning the response body without
// envelope parsing.
func (c *Coolapk) GetRawWithCtx(ctx context.Context, path string, query url.Values) (*RawResponse, error) {
	return c.requestRawWithContentType(ctx, "GET", path, query, nil, "", true)
}

// PostFormWithCtx posts url-encoded form parameters.
func (c *Coolapk) PostFormWithCtx(ctx context.Context, path string, query url.Values, form url.Values) (*RawResponse, error) {
	return c.requestWithContentType(ctx, "POST", path, query, []byte(form.Encode()), "application/x-www-form-urlencoded")
}

// PostMultipartWithCtx posts a multipart form built from fields and files.
func (c *Coolapk) PostMultipartWithCtx(ctx context.Context, path string, query url.Values, fields map[string]string, files map[string][]byte) (*RawResponse, error) {
	var buf strings.Builder
	boundary := alamofireBoundary()
	buf.WriteString("--" + boundary + "\r\n")
	for name, value := range fields {
		fmt.Fprintf(&buf, "Content-Disposition: form-data; name=%q\r\n\r\n%s\r\n", name, value)
		buf.WriteString("--" + boundary + "\r\n")
	}
	for name, data := range files {
		fmt.Fprintf(&buf, "Content-Disposition: form-data; name=%q; filename=%q\r\nContent-Type: application/octet-stream\r\n\r\n", name, name)
		buf.WriteString(string(data))
		buf.WriteString("\r\n--" + boundary + "--\r\n")
	}
	return c.requestWithContentType(ctx, "POST", path, query, []byte(buf.String()), "multipart/form-data; boundary="+boundary)
}

// alamofireBoundary returns an Alamofire-style multipart boundary.
func alamofireBoundary() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("alamofire.boundary.%08x%08x", b[0:4], b[4:8])
}

var _ = multipart.NewWriter
var _ = textproto.MIMEHeader{}
