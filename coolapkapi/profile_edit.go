package coolapk

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/url"
	"strconv"
	"time"
)

// ChangeProfileBioWithCtx changes the profile bio.
func (c *Coolapk) ChangeProfileBioWithCtx(ctx context.Context, bio string) (*RawResponse, error) {
	return c.changeProfile(ctx, "bio", bio)
}

// ChangeProfileGenderWithCtx changes the profile gender.
func (c *Coolapk) ChangeProfileGenderWithCtx(ctx context.Context, gender int) (*RawResponse, error) {
	return c.changeProfile(ctx, "sex", strconv.Itoa(gender))
}

// ChangeProfileBirthdayWithCtx changes the profile birthday.
func (c *Coolapk) ChangeProfileBirthdayWithCtx(ctx context.Context, birthday time.Time) (*RawResponse, error) {
	return c.changeProfile(ctx, "birthday", birthday.Format("2006-01-02"))
}

// ChangeProfileRegionWithCtx changes the profile region.
func (c *Coolapk) ChangeProfileRegionWithCtx(ctx context.Context, province, city string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("province", province)
	form.Set("city", city)
	return c.PostFormWithCtx(ctx, "/account/changeProfile", nil, form)
}

func (c *Coolapk) changeProfile(ctx context.Context, key, value string) (*RawResponse, error) {
	form := url.Values{}
	form.Set(key, value)
	return c.PostFormWithCtx(ctx, "/account/changeProfile", nil, form)
}

// ChangeAvatarWithCtx uploads a new avatar and returns the response.
func (c *Coolapk) ChangeAvatarWithCtx(ctx context.Context, data []byte) (*RawResponse, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("picFile", "avatar.jpg")
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	_ = w.Close()
	return c.requestWithContentType(ctx, "POST", "/account/changeAvatar", nil, buf.Bytes(), w.FormDataContentType())
}

// ChangeAvatarCoverWithCtx changes the profile cover by URL.
func (c *Coolapk) ChangeAvatarCoverWithCtx(ctx context.Context, coverURL string) (*RawResponse, error) {
	form := url.Values{}
	form.Set("cover", coverURL)
	return c.PostFormWithCtx(ctx, "/account/changeAvatarCover", nil, form)
}

var _ = fmt.Sprintf
