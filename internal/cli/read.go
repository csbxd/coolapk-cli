package cli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
)

func runRead(cmd string, args []string, stdout, stderr io.Writer) error {
	o := &options{}
	rest, _ := o.parse(args)
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	page := fs.Int("page", 1, "page number")
	firstItem := fs.String("first-item", "", "cursor first item")
	lastItem := fs.String("last-item", "", "cursor last item")
	kind := fs.String("kind", "", "kind")
	topicName := fs.String("topic", "", "topic name (alias of --name)")
	q := fs.String("q", "", "search keyword")
	typ := fs.String("type", "all", "search type")
	name := fs.String("name", "", "topic name")
	id := fs.String("id", "", "numeric id")
	uid := fs.String("uid", "", "user id")
	url := fs.String("url", "", "page url")
	title := fs.String("title", "", "page title")
	feedType := fs.String("feed-type", "", "feed type")
	listType := fs.String("list-type", "lastupdate_desc", "reply list type")
	replyID := fs.String("reply-id", "", "reply id to address")
	star := fs.Int("star", 0, "star filter")
	detailed := fs.Bool("detailed", false, "detailed ratings only")
	comment := fs.String("comment", "", "comment filter: all|with|without")
	_ = fs.Parse(rest)

	c := newClient(o)
	ctx, cancel := contextWithTimeout()
	defer cancel()

	do := func(resp *coolapk.RawResponse, err error) error {
		if err != nil {
			return err
		}
		o.writeJSON(stdout, okData(resp))
		return nil
	}

	switch cmd {
	case "feed":
		switch *kind {
		case "hot":
			return do(c.GetPageDataListWithCtx(ctx, coolapk.PageDataListRequest{URL: coolapk.HomeTabRankURL, Title: "热榜", Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
		case "follow":
			return do(c.GetPageDataListWithCtx(ctx, coolapk.PageDataListRequest{URL: coolapk.HomeTabFollowFeedURL, Title: "关注", Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
		case "topic":
			tag := *name
			if tag == "" {
				tag = *topicName
			}
			if tag == "" {
				return fmt.Errorf("--name (or --topic) is required")
			}
			return do(c.GetTopicFeedWithCtx(ctx, coolapk.TopicFeedRequest{Tag: tag, Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
		default:
			return do(c.GetHomeFeedWithCtx(ctx, coolapk.HomeFeedRequest{Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
		}
	case "search":
		if *q == "" {
			return fmt.Errorf("--q is required")
		}
		return do(c.SearchWithCtx(ctx, coolapk.SearchRequest{Type: *typ, SearchValue: *q, Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
	case "hot-search":
		return do(c.GetHotSearchWithCtx(ctx))
	case "topic":
		if *name == "" {
			return fmt.Errorf("--name is required")
		}
		return do(c.GetTopicDetailWithCtx(ctx, *name))
	case "product":
		if *id == "" {
			return fmt.Errorf("--id is required")
		}
		return do(c.GetProductDetailWithCtx(ctx, *id))
	case "feed-detail":
		n, err := strconv.Atoi(*id)
		if err != nil || n <= 0 {
			return fmt.Errorf("--id must be a positive integer")
		}
		req := coolapk.FeedDetailRequest{ID: n}
		if *replyID != "" {
			req.ReplyID, _ = strconv.Atoi(*replyID)
		}
		return do(c.GetFeedDetailRawWithCtx(ctx, req))
	case "replies":
		n, err := strconv.Atoi(*id)
		if err != nil || n <= 0 {
			return fmt.Errorf("--id must be a positive integer")
		}
		return do(c.GetFeedRepliesWithCtx(ctx, n, *feedType, coolapk.ListRequest{Page: *page, FirstItem: *firstItem, LastItem: *lastItem}, *listType, false))
	case "user":
		if *uid == "" {
			return fmt.Errorf("--uid is required")
		}
		list := coolapk.ListRequest{Page: *page, FirstItem: *firstItem, LastItem: *lastItem}
		switch *kind {
		case "articles":
			return do(c.GetUserArticleFeedWithCtx(ctx, *uid, list))
		case "qa":
			return do(c.GetUserQuestionFeedWithCtx(ctx, *uid, list))
		case "replies":
			return do(c.GetUserReplyListWithCtx(ctx, *uid, list))
		case "likes":
			return do(c.GetUserLikeListWithCtx(ctx, *uid, list))
		case "collections":
			return do(c.GetCollectionsWithCtx(ctx, coolapk.CollectionListRequest{UID: *uid, Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
		default:
			return do(c.GetUserFeedWithCtx(ctx, *uid, list))
		}
	case "page":
		if *url == "" {
			return fmt.Errorf("--url is required")
		}
		return do(c.GetPageDataListWithCtx(ctx, coolapk.PageDataListRequest{URL: *url, Title: *title, Page: *page, FirstItem: *firstItem, LastItem: *lastItem}))
	case "ratings":
		if *id == "" {
			return fmt.Errorf("--id is required")
		}
		var det *bool
		if *detailed {
			b := true
			det = &b
		}
		var cm any
		switch *comment {
		case "all":
			cm = new(coolapk.RatingCommentAll)
		case "with":
			cm = new(coolapk.RatingWithComment)
		case "without":
			cm = new(coolapk.RatingWithoutComment)
		}
		if *kind == "product" {
			return do(c.GetProductRatingsWithCtx(ctx, coolapk.ProductRatingsRequest{
				ListRequest: coolapk.ListRequest{Page: *page, FirstItem: *firstItem, LastItem: *lastItem},
				RatingFilter: coolapk.RatingFilter{Star: *star, Detailed: det, Comment: cm},
				ProductID: *id,
			}))
		}
		return do(c.GetTopicRatingsWithCtx(ctx, coolapk.TopicRatingsRequest{
			ListRequest: coolapk.ListRequest{Page: *page, FirstItem: *firstItem, LastItem: *lastItem},
			TopicID: *id, Star: *star, Detailed: det, Comment: cm,
		}))
	case "main-init":
		return do(c.GetMainInitWithCtx(ctx))
	case "suggestions":
		if *q == "" {
			return fmt.Errorf("--q is required")
		}
		return do(c.GetSearchSuggestionsWithCtx(ctx, *q))
	case "doctor":
		_, err := c.GetMainInitWithCtx(ctx)
		o.writeJSON(stdout, map[string]any{
			"ok": true, "endpoint": c.APIEndpoint,
			"loggedIn": c.Session().IsLoggedIn(), "uid": c.Session().UID,
			"mainInit": err == nil, "error": errString(err),
		})
		return nil
	case "whoami":
		s := c.Session()
		o.writeJSON(stdout, map[string]any{
			"ok": true, "loggedIn": s.IsLoggedIn(), "uid": s.UID,
			"username": s.Username, "hasCDID": s.CDID != "", "endpoint": c.APIEndpoint,
		})
		return nil
	case "login":
		return doLogin(o, fs, stdout)
	case "logout":
		path := configPath(o.configPath)
		cfg := loadConfig(path)
		cfg.Session = coolapk.Session{}
		if err := saveConfig(path, cfg); err != nil {
			return err
		}
		o.writeJSON(stdout, map[string]any{"ok": true, "loggedIn": false})
		return nil
	case "version":
		fmt.Fprintf(stdout, "coolapk-cli %s\n", Version)
		return nil
	case "openapi":
		return printOpenAPI(stdout)
	}
	return fmt.Errorf("unknown read command %q", cmd)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func doLogin(o *options, fs *flag.FlagSet, stdout io.Writer) error {
	uid := fs.String("uid", "", "")
	username := fs.String("username", "", "")
	token := fs.String("token", "", "")
	cdid := fs.String("cdid", "", "")
	_ = fs.Parse(fs.Args())
	if *uid == "" || *token == "" {
		return fmt.Errorf("--uid and --token are required")
	}
	c := newClient(o)
	c.SetSession(coolapk.Session{UID: *uid, Username: *username, Token: *token, CDID: *cdid})
	ctx, cancel := contextWithTimeout()
	defer cancel()
	sess, err := c.CheckLoginInfoWithCtx(ctx)
	if err != nil {
		return err
	}
	cfg := loadConfig(o.configPath)
	cfg.Session = sess
	if err := saveConfig(o.configPath, cfg); err != nil {
		return err
	}
	o.writeJSON(stdout, map[string]any{
		"ok": true, "loggedIn": true, "uid": sess.UID, "username": sess.Username, "hasCDID": sess.CDID != "",
	})
	return nil
}

var _ = strings.TrimSpace
