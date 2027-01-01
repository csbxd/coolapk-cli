package coolapk

import "strings"

// Session is a Coolapk account session. The CDID, IDFV and InstallID fields
// belong to the installation rather than the account.
type Session struct {
	UID          string `json:"uid,omitempty"`
	Username     string `json:"username,omitempty"`
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	UserAvatar   string `json:"user_avatar,omitempty"`
	CDID         string `json:"cdid,omitempty"`
	IDFV         string `json:"idfv,omitempty"`
	InstallID    string `json:"install_id,omitempty"`
}

// IsLoggedIn reports whether the session carries account credentials.
func (s Session) IsLoggedIn() bool {
	return s.UID != "" && s.Token != ""
}

// Cookie returns the session as a cookie string, in uid, username, token
// order, omitting empty parts.
func (s Session) Cookie() string {
	parts := make([]string, 0, 3)
	if s.UID != "" {
		parts = append(parts, "uid="+s.UID)
	}
	if s.Username != "" {
		parts = append(parts, "username="+s.Username)
	}
	if s.Token != "" {
		parts = append(parts, "token="+s.Token)
	}
	return strings.Join(parts, ";")
}

// SetSession replaces the client's session.
func (c *Coolapk) SetSession(s Session) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.session = s
}

// Session returns the client's current session.
func (c *Coolapk) Session() Session {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session
}

// SetCDID records the installation's CDID on the current session.
func (c *Coolapk) SetCDID(cdid string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.session.CDID = cdid
}
