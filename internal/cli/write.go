package cli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
)

func runWrite(cmd string, args []string, stdout, stderr io.Writer) error {
	o := &options{}
	rest, _ := o.parse(args)
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	id := fs.String("id", "", "")
	_ = fs.String("uid", "", "")
	name := fs.String("name", "", "")
	message := fs.String("message", "", "")
	pic := fs.String("pic", "", "")
	options := fs.String("options", "", "")
	title := fs.String("title", "", "")
	description := fs.String("description", "", "")
	kind := fs.String("kind", "", "")
	value := fs.String("value", "", "")
	_ = fs.Parse(rest)

	if err := requireConfirm(o); err != nil {
		return err
	}
	c := newClient(o)
	if err := requireSession(c); err != nil {
		return err
	}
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
	case "like":
		n, err := strconv.Atoi(*id)
		if err != nil {
			return fmt.Errorf("--id must be an integer")
		}
		return do(c.LikeFeedWithCtx(ctx, n))
	case "unlike":
		n, err := strconv.Atoi(*id)
		if err != nil {
			return fmt.Errorf("--id must be an integer")
		}
		return do(c.UnlikeFeedWithCtx(ctx, n))
	case "follow-topic":
		if *name == "" {
			return fmt.Errorf("--name is required")
		}
		return do(c.FollowTopicWithCtx(ctx, *name))
	case "unfollow-topic":
		if *name == "" {
			return fmt.Errorf("--name is required")
		}
		return do(c.UnfollowTopicWithCtx(ctx, *name))
	case "reply":
		n, err := strconv.Atoi(*id)
		if err != nil {
			return fmt.Errorf("--id must be an integer")
		}
		return do(c.ReplyFeedWithCtx(ctx, n, coolapk.ReplyRequest{Message: *message, Pic: *pic}))
	case "publish":
		if *message == "" {
			return fmt.Errorf("--message is required")
		}
		req := coolapk.CreateFeedRequest{Message: *message}
		if *name != "" {
			req.TargetType, req.TargetID = "tag", *name
		}
		return do(c.CreateFeedWithCtx(ctx, req))
	case "vote":
		if *id == "" || *options == "" {
			return fmt.Errorf("--id and --options are required")
		}
		return do(c.VoteWithCtx(ctx, *id, strings.Split(*options, ",")))
	case "collection-create":
		if *title == "" {
			return fmt.Errorf("--title is required")
		}
		return do(c.CreateCollectionWithCtx(ctx, coolapk.CollectionDraft{Title: *title, Description: *description}))
	case "collection-delete":
		if *id == "" {
			return fmt.Errorf("--id is required")
		}
		return do(c.DeleteCollectionWithCtx(ctx, *id))
	case "spam-add", "spam-cancel":
		if *kind == "" || *value == "" {
			return fmt.Errorf("--kind and --value are required")
		}
		var err error
		switch *kind {
		case "word":
			if cmd == "spam-add" {
				err = c.AddSpamKeywordWithCtx(ctx, *value)
			} else {
				err = c.CancelSpamKeywordWithCtx(ctx, *value)
			}
		case "node":
			if cmd == "spam-add" {
				err = c.AddSpamNodeWithCtx(ctx, *value, *value)
			} else {
				err = c.CancelSpamNodeWithCtx(ctx, *value, *value)
			}
		case "user":
			if cmd == "spam-add" {
				err = c.AddSpamUserWithCtx(ctx, *value)
			} else {
				err = c.CancelSpamUserWithCtx(ctx, *value)
			}
		default:
			return fmt.Errorf("--kind must be word|node|user")
		}
		if err != nil {
			return err
		}
		o.writeJSON(stdout, map[string]any{"ok": true})
		return nil
	}
	return fmt.Errorf("unknown write command %q", cmd)
}

var _ = fmt.Sprintf
