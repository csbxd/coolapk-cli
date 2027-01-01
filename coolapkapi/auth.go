package coolapk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// GetSessionInfoWithCtx asks the server to check the session, passing
// checkInit=1 for a cold boot.
func (c *Coolapk) GetSessionInfoWithCtx(ctx context.Context, coldBoot bool) (*RawResponse, error) {
	q := url.Values{}
	checkInit := "0"
	if coldBoot {
		checkInit = "1"
	}
	q.Set("checkInit", checkInit)
	return c.requestWithContentType(ctx, "GET", "/account/checkLoginInfo", q, nil, "")
}

// CheckLoginInfoWithCtx validates the current session and returns it.
func (c *Coolapk) CheckLoginInfoWithCtx(ctx context.Context) (Session, error) {
	resp, err := c.GetSessionInfoWithCtx(ctx, false)
	if err != nil {
		return Session{}, err
	}
	return c.ApplyLoginResponse(resp)
}

// loginData is the shape of a checkLoginInfo data object.
type loginData struct {
	UID          string `json:"uid"`
	Username     string `json:"username"`
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
	UserAvatar   string `json:"user_avatar"`
	CDID         string `json:"cdid"`
	IDFV         string `json:"idfv"`
	InstallID    string `json:"install_id"`
}

// ApplyLoginResponse applies a checkLoginInfo response to the client and
// returns the resulting session. A refreshToken in the response becomes
// the effective token.
func (c *Coolapk) ApplyLoginResponse(resp *RawResponse) (Session, error) {
	if resp == nil {
		return Session{}, fmt.Errorf("coolapk: nil login response")
	}
	if len(resp.Data) == 0 {
		return Session{}, fmt.Errorf("coolapk: response has no data field")
	}
	var data loginData
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return Session{}, err
	}
	if data.Token == "" && data.RefreshToken == "" {
		return Session{}, fmt.Errorf("coolapk: checkLoginInfo returned no token")
	}
	s := c.Session()
	if data.UID != "" {
		s.UID = data.UID
	}
	if data.Username != "" {
		s.Username = data.Username
	}
	if data.RefreshToken != "" {
		s.Token = data.RefreshToken
	} else if data.Token != "" {
		s.Token = data.Token
	}
	if data.UserAvatar != "" {
		s.UserAvatar = data.UserAvatar
	}
	if data.CDID != "" {
		s.CDID = data.CDID
	}
	if data.IDFV != "" {
		s.IDFV = data.IDFV
	}
	if data.InstallID != "" {
		s.InstallID = data.InstallID
	}
	c.SetSession(s)
	return s, nil
}

// EnsureCDIDWithCtx makes sure the session carries a CDID, fetching one
// from the device service when it does not. A failed fetch is not fatal:
// the device keeps a random ID and later writes may be rejected, as the
// app's own device page states. Login must not be blocked by the CDID
// service being unavailable.
func (c *Coolapk) EnsureCDIDWithCtx(ctx context.Context) (string, error) {
	s := c.Session()
	if !s.IsLoggedIn() {
		return "", fmt.Errorf("coolapk: CDID requires a logged-in session")
	}
	if s.CDID != "" {
		return s.CDID, nil
	}
	cdid, err := FetchCDID(ctx, s)
	if err != nil {
		return "", nil
	}
	c.SetCDID(cdid)
	return cdid, nil
}

var _ = strconv.Itoa
