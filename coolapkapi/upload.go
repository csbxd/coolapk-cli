package coolapk

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// UploadFile describes one file to upload in a prepare request.
type UploadFile struct {
	Name       string
	Resolution string
	MD5        string
}

// UploadPrepareRequest prepares an OSS upload.
type UploadPrepareRequest struct {
	Bucket   string
	Dir      string
	FeedType string
	ToUID    string
	Files    []UploadFile
}

// PreparedUploadFile is one prepared object.
type PreparedUploadFile struct {
	UploadFileName string `json:"uploadFileName"`
	FileName       string `json:"fileName"`
	Object         string `json:"object"`
	URL            string `json:"url"`
}

// UploadPrepare is the result of PrepareUploadWithCtx.
type UploadPrepare struct {
	AccessKeyID      string               `json:"accessKeyId"`
	AccessKeySecret  string               `json:"accessKeySecret"`
	SecurityToken    string               `json:"securityToken"`
	Endpoint         string               `json:"endpoint"`
	Bucket           string               `json:"bucket"`
	UploadPrefix     string               `json:"uploadImagePrefix"`
	Files            []PreparedUploadFile `json:"uploadFileList"`
	Callback         string               `json:"callbackUrl"`
	CallbackBody     string               `json:"callbackBody"`
	CallbackHost     string               `json:"callbackHost"`
	CallbackBodyType string               `json:"callbackBodyType"`
}

// OSSFile is one file's bytes to upload.
type OSSFile struct {
	Data        []byte
	ContentType string
}

// PrepareUploadWithCtx asks the server to prepare an OSS upload.
func (c *Coolapk) PrepareUploadWithCtx(ctx context.Context, req UploadPrepareRequest) (*UploadPrepare, error) {
	type fileJSON struct {
		Name       string `json:"name"`
		Resolution string `json:"resolution"`
		MD5        string `json:"md5"`
	}
	list := make([]fileJSON, len(req.Files))
	for i, f := range req.Files {
		list[i] = fileJSON{Name: f.Name, Resolution: f.Resolution, MD5: f.MD5}
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return nil, err
	}
	form := url.Values{}
	form.Set("uploadBucket", req.Bucket)
	form.Set("uploadDir", req.Dir)
	form.Set("is_anonymous", "0")
	form.Set("uploadFileList", string(raw))
	if req.ToUID != "" {
		form.Set("toUid", req.ToUID)
	}
	if req.FeedType != "" {
		form.Set("feed_type", req.FeedType)
	}
	resp, err := c.PostFormWithCtx(ctx, "/upload/ossUploadPrepare", nil, form)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("coolapk: response has no data field")
	}
	var wire struct {
		FileInfo []struct {
			Name           string `json:"name"`
			UploadFileName string `json:"uploadFileName"`
			URL            string `json:"url"`
		} `json:"fileInfo"`
		Info struct {
			AccessKeyID     string `json:"accessKeyId"`
			AccessKeySecret string `json:"accessKeySecret"`
			SecurityToken   string `json:"securityToken"`
			Endpoint        string `json:"endPoint"`
			Bucket          string `json:"bucket"`
			UploadPrefix    string `json:"uploadImagePrefix"`
			CallbackURL     string `json:"callbackUrl"`
		} `json:"uploadPrepareInfo"`
	}
	if err := json.Unmarshal(resp.Data, &wire); err != nil {
		return nil, err
	}
	prep := &UploadPrepare{
		AccessKeyID: wire.Info.AccessKeyID, AccessKeySecret: wire.Info.AccessKeySecret,
		SecurityToken: wire.Info.SecurityToken, Endpoint: wire.Info.Endpoint,
		Bucket: wire.Info.Bucket, Callback: wire.Info.CallbackURL, UploadPrefix: wire.Info.UploadPrefix,
	}
	for _, f := range wire.FileInfo {
		prep.Files = append(prep.Files, PreparedUploadFile{
			UploadFileName: f.UploadFileName, FileName: f.Name, URL: f.URL,
		})
	}
	if prep.AccessKeyID == "" || prep.AccessKeySecret == "" || prep.Endpoint == "" || prep.Bucket == "" {
		return nil, fmt.Errorf("coolapk: ossUploadPrepare returned no STS credentials")
	}
	return prep, nil
}

// ossCallback builds the x-oss-callback header value: a base64 JSON
// object carrying the callback URL, its host, and a body template the
// server fills with the uploaded bucket and object.
func ossCallback(prep *UploadPrepare, bucket, object string) (string, error) {
	callbackURL := prep.Callback
	if callbackURL == "" {
		callbackURL = "https://api.coolapk.com/v6/callback/mobileOssUploadSuccessCallback?checkArticleCoverResolution=0"
	}
	u, err := url.Parse(callbackURL)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("coolapk: invalid OSS callback URL")
	}
	body, err := json.Marshal(map[string]string{
		"callbackUrl":      callbackURL,
		"callbackHost":     u.Host,
		"callbackBody":     fmt.Sprintf(`{"bucket":%s,"object":%s,"hasProcess":${x:var1}}`, strconv.Quote(bucket), strconv.Quote(object)),
		"callbackBodyType": "application/json",
	})
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(body), nil
}

// UploadToOSSWithCtx uploads files to OSS using a preparation.
func UploadToOSSWithCtx(ctx context.Context, prep *UploadPrepare, files []OSSFile) ([]string, error) {
	if prep == nil {
		return nil, fmt.Errorf("coolapk: nil upload preparation")
	}
	if len(files) != len(prep.Files) {
		return nil, fmt.Errorf("coolapk: upload file count %d does not match prepared object count %d", len(files), len(prep.Files))
	}
	if prep.AccessKeyID == "" || prep.AccessKeySecret == "" || prep.Endpoint == "" || prep.Bucket == "" {
		return nil, fmt.Errorf("coolapk: incomplete OSS credentials")
	}
	urls := make([]string, len(files))
	for i, file := range files {
		prepared := prep.Files[i]
		object := prepared.Object
		if object == "" {
			object = prepared.UploadFileName
		}
		if object == "" {
			return nil, fmt.Errorf("coolapk: prepared file %d has no object name", i)
		}
		object = strings.TrimPrefix(object, "/")
		contentType := file.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		date := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
		md5sum := md5.Sum(file.Data)
		contentMD5 := base64.StdEncoding.EncodeToString(md5sum[:])
		host := prep.Bucket + "." + strings.TrimPrefix(prep.Endpoint, "https://")
		host = strings.TrimPrefix(host, "http://")
		reqURL := "https://" + host + "/" + object
		req, err := http.NewRequestWithContext(ctx, "PUT", reqURL, bytes.NewReader(file.Data))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Content-MD5", contentMD5)
		req.Header.Set("Date", date)
		if prep.SecurityToken != "" {
			req.Header.Set("x-oss-security-token", prep.SecurityToken)
		}
		if callback, err := ossCallback(prep, prep.Bucket, object); err == nil {
			req.Header.Set("x-oss-callback", callback)
			req.Header.Set("x-oss-callback-var", base64.StdEncoding.EncodeToString([]byte(`{"x:var1":"false"}`)))
		}
		sign := "PUT\n" + contentMD5 + "\n" + contentType + "\n" + date + "\n" + canonicalOSSHeaders(req.Header) + "/" + prep.Bucket + "/" + object
		mac := hmac.New(sha1.New, []byte(prep.AccessKeySecret))
		mac.Write([]byte(sign))
		req.Header.Set("Authorization", "OSS "+prep.AccessKeyID+":"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("coolapk: OSS upload failed with HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
		if prepared.URL != "" {
			urls[i] = prepared.URL
		} else if prep.UploadPrefix != "" {
			urls[i] = strings.TrimSuffix(prep.UploadPrefix, "/") + "/" + object
		} else {
			urls[i] = reqURL
		}
	}
	return urls, nil
}

func canonicalOSSHeaders(h http.Header) string {
	var keys []string
	for k := range h {
		if strings.HasPrefix(strings.ToLower(k), "x-oss-") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(strings.ToLower(k) + ":" + strings.TrimSpace(h.Get(k)) + "\n")
	}
	return b.String()
}

// UploadCollectionCoverWithCtx uploads a collection cover image.
func (c *Coolapk) UploadCollectionCoverWithCtx(ctx context.Context, data []byte) (string, error) {
	sum := md5.Sum(data)
	var buf bytes.Buffer
	boundary := alamofireBoundary()
	fmt.Fprintf(&buf, "--%s\r\nContent-Disposition: form-data; name=\"picFile\"; filename=\"%s.jpg\"\r\nContent-Type: image/jpeg\r\n\r\n", boundary, hex.EncodeToString(sum[:4]))
	buf.Write(data)
	fmt.Fprintf(&buf, "\r\n--%s--\r\n", boundary)
	q := url.Values{}
	q.Set("fieldName", "picFile")
	q.Set("uploadDir", "collection")
	q.Set("fileMd5", hex.EncodeToString(sum[:]))
	resp, err := c.requestWithContentType(ctx, "POST", "/collection/uploadImage", q, buf.Bytes(), "multipart/form-data; boundary="+boundary)
	if err != nil {
		return "", fmt.Errorf("upload collection cover: %w", err)
	}
	var result string
	if err := json.Unmarshal(resp.Data, &result); err == nil && result != "" {
		return result, nil
	}
	var obj struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(resp.Data, &obj); err == nil && obj.URL != "" {
		return obj.URL, nil
	}
	return "", fmt.Errorf("upload collection cover: missing image URL")
}
