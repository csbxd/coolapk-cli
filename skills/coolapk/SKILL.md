---
name: coolapk
description: Browse and use the Coolapk (酷安) community API via the coolapk-cli command-line tool. Use when the user asks about Coolapk posts, topics, products, users, hot lists, search, or wants to publish, reply, like, follow, or manage collections/notifications. Guest browsing needs no login; writes need a session.
---

# Coolapk CLI

`coolapk-cli` is a guest-first, JSON-first CLI for the Coolapk API. It
speaks as an iOS client. Login is optional: most reads work anonymously.

## When to use

- Find posts, topics, products, users, hot searches, ratings, or
  comments on Coolapk.
- Read a feed detail, its replies, a user's posts, or a page list.
- Publish, reply, like, follow, vote, or manage collections — only when
  the user explicitly asks and a session is configured.

## Commands

```sh
coolapk-cli feed [--kind recommend|hot|follow|topic] [--topic NAME] [--page N]
coolapk-cli search --q KEYWORD [--type all|product|feed|feedTopic|user|ershou|ask|dyh]
coolapk-cli hot-search
coolapk-cli topic --name NAME
coolapk-cli product --id ID
coolapk-cli feed-detail --id ID [--reply-id ID]
coolapk-cli replies --id ID [--page N]
coolapk-cli user --uid UID [--kind feed|articles|qa|replies|likes|collections]
coolapk-cli page --url URL --title TITLE [--page N]
coolapk-cli ratings --id ID --kind topic|product [--page N]
coolapk-cli suggestions --q KEYWORD
coolapk-cli main-init
coolapk-cli doctor            # connectivity + session check
coolapk-cli whoami            # never prints the token
coolapk-cli login --uid UID --username NAME --token TOKEN [--cdid CDID]
coolapk-cli logout
```

Writes (require a session **and** `--confirm`):

```sh
coolapk-cli like --id ID --confirm
coolapk-cli reply --id ID --message TEXT --confirm
coolapk-cli publish --message TEXT [--topic NAME] --confirm
coolapk-cli follow-topic --name NAME --confirm
coolapk-cli vote --id ID --options ID,ID --confirm
```

## Output contract

Default output is one JSON object per invocation:

```json
{"ok": true, "data": <raw Coolapk envelope data>}
{"ok": false, "error": "<message>"}
```

Exit codes: `0` success, `1` API/transport error, `2` usage error,
`3` login required, `4` write needs `--confirm`. Use `--pretty` for
indented JSON and `--text` for a compact single line.

## Session

Set via `coolapk-cli login` (validates with `checkLoginInfo` and saves
the rotated session to `~/.config/coolapk-cli/config.json`), or via
environment variables `COOLAPK_UID`, `COOLAPK_USERNAME`, `COOLAPK_TOKEN`,
`COOLAPK_CDID`, `COOLAPK_API_ENDPOINT`. Never print or commit tokens.

## Safety rules

- Reads are safe by default; writes always need `--confirm` and a
  session. Never publish, reply, vote, or send messages on the user's
  behalf without an explicit request.
- Do not invent IDs: fetch a feed/topic/user first, then act on the
  IDs it returns.
- `data` is the raw Coolapk envelope payload (usually an array of
  entity objects or a detail object). Summarise it for the user; do
  not dump entire pages unless asked.
- If a command returns `status -1` / "登录信息有误", the session is
  invalid — tell the user to re-login instead of retrying blindly.
