package coolapk

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

// DefaultAPIEndpoint is the Coolapk API base the client uses unless
// APIEndpoint is set otherwise.
const DefaultAPIEndpoint = "https://api.coolapk.com/v6"

// LoginURL is the account login page the app opens in its web view.
const LoginURL = "https://account.coolapk.com/auth/login?type=mobile"

// DefaultAIModel is the model name the AI feed-ask endpoint is asked for.
const DefaultAIModel = "deepseek-r1"

// HomeTabFollowURL is the V15 follow page, whose header carries the tab
// selector used to pick the feed page.
const HomeTabFollowURL = "/page?url=V15_HOME_TAB_FOLLOW"

// HomeTabFollowFeedURL is the V9 follow feed page, which holds the posts.
const HomeTabFollowFeedURL = "/page?url=V9_HOME_TAB_FOLLOW"

// HomeTabRankURL is the hot-rank page.
const HomeTabRankURL = "/page?url=V9_HOME_TAB_RANKING"

// TopicTagListURL returns the page URL for a topic tag list.
func TopicTagListURL(kind, order string) string {
	q := url.Values{}
	q.Set("type", kind)
	q.Set("orderBy", order)
	return "/page?url=" + "/topic/tagList?" + q.Encode()
}

// UserPicturesPageURL returns the page URL listing a user's pictures.
func UserPicturesPageURL(uid string) string {
	return "/feed/userCoolPictureFeedList?fragmentTemplate=flex&uid=" + uid
}

// UserReviewsPageURL returns the page URL listing a user's product reviews.
func UserReviewsPageURL(uid string) string {
	return "/feed/nodeRatingList?uid=" + uid + "&targetType=all&parseRatingToFeed=1"
}

// UserSecondhandPageURL returns the page URL listing a user's second-hand
// listings.
func UserSecondhandPageURL(uid string) string {
	return "/feed/userErshouList?fragmentTemplate=flex&ershouStatus=userAll&uid=" + uid
}

// ResponseInfo describes one request the client made, delivered to
// OnResponse after the response (or error) is known.
type ResponseInfo struct {
	Method     string
	Path       string
	Query      url.Values
	StatusCode int
	Status     int
	Error      int
	Message    string
	Duration   time.Duration
	Err        error
}

// Coolapk is a client for the Coolapk API, speaking as an iOS client.
type Coolapk struct {
	// APIEndpoint is the base URL every path is appended to.
	APIEndpoint string
	// HTTPClient performs the requests; nil uses http.DefaultClient.
	HTTPClient *http.Client
	// Device is the iPhone identity the client presents.
	Device token.Device
	// MinRequestInterval spaces requests out like a person's taps.
	MinRequestInterval time.Duration
	// OnResponse, if set, is called after each request.
	OnResponse func(ResponseInfo)

	mu         sync.RWMutex
	session    Session
	gate       *requestGate
	riskMu     sync.Mutex
	riskUntil  time.Time
	riskReason string
	// firstLaunch records whether this client has made a request yet, for
	// the home feed's firstLaunch parameter.
	firstLaunch bool
	installTime int64
}

// New returns a client with the default endpoint and a mock device.
func New() *Coolapk {
	c := &Coolapk{
		APIEndpoint: DefaultAPIEndpoint,
		Device:      token.NewMockDevice(),
		gate:        newRequestGate(),
		firstLaunch: true,
		installTime: time.Now().UnixMilli(),
	}
	return c
}

type identitySnapshot struct {
	session Session
	device  token.Device
}

// requestGate returns the client's pacing gate, creating it if needed.
func (c *Coolapk) requestGate() *requestGate {
	c.mu.RLock()
	g := c.gate
	c.mu.RUnlock()
	if g != nil {
		return g
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gate == nil {
		c.gate = newRequestGate()
	}
	return c.gate
}

// identitySnapshot returns the session and device as of now.
func (c *Coolapk) identitySnapshot() identitySnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return identitySnapshot{session: c.session, device: c.Device}
}

// WithSession returns a copy of the client using the given session, sharing
// the pacing gate and other settings with the original.
func (c *Coolapk) WithSession(s Session) *Coolapk {
	c.mu.RLock()
	clone := &Coolapk{
		APIEndpoint:        c.APIEndpoint,
		HTTPClient:         c.HTTPClient,
		Device:             c.Device,
		MinRequestInterval: c.MinRequestInterval,
		OnResponse:         c.OnResponse,
		session:            s,
		gate:               c.gate,
		firstLaunch:        c.firstLaunch,
		installTime:        c.installTime,
	}
	c.mu.RUnlock()
	return clone
}

// WithUrgent marks a context as urgent, so its request jumps the pacing
// queue ahead of ordinary requests.
func WithUrgent(ctx context.Context) context.Context {
	return context.WithValue(ctx, urgentKey{}, true)
}

type urgentKey struct{}

func isUrgent(ctx context.Context) bool {
	v, _ := ctx.Value(urgentKey{}).(bool)
	return v
}
