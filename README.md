# coolapk-cli

酷安 API 的命令行工具，给人用，也给 AI 用。游客优先，登录可选。

A guest-first, JSON-first CLI for the Coolapk (酷安) API, built for
humans and AI agents. It wraps the reconstructed `coolapkapi` library
(vendored under `coolapkapi/`), which was reverse-engineered from the
official MyGoolApk release binary and verified against the live API.

## Install

```sh
go install github.com/csbxd/coolapk-cli@latest
# or build from source
git clone https://github.com/csbxd/coolapk-cli.git && cd coolapk-cli && go build -o coolapk-cli .
```

## Quick start

```sh
coolapk-cli doctor
coolapk-cli feed --page 1
coolapk-cli hot-search
coolapk-cli search --q HyperOS --type feed
coolapk-cli feed-detail --id 75851854
coolapk-cli replies --id 75851854 --page 1
coolapk-cli topic --name HyperOS
coolapk-cli product --id 5754
```

Output is JSON by default:

```json
{"ok":true,"data":[{"entityType":"feed","id":...}]}
```

## Login (optional)

```sh
coolapk-cli login --uid 123456 --username NAME --token TOKEN
coolapk-cli whoami
```

Or set `COOLAPK_UID`, `COOLAPK_USERNAME`, `COOLAPK_TOKEN` (and
optionally `COOLAPK_CDID`). Writes require a session and `--confirm`.

## AI skill

`skills/coolapk/SKILL.md` is an Agent Skill describing when to use the
CLI, its JSON contract, and safety rules. Install it for Claude Code:

```sh
mkdir -p ~/.claude/skills/coolapk
cp skills/coolapk/SKILL.md ~/.claude/skills/coolapk/
```

## OpenAPI

`internal/cli/openapi.yaml` defines the Coolapk v6 endpoints this CLI
wraps; print it with:

```sh
coolapk-cli openapi
```

## Layout

- `main.go`, `internal/cli/` — the CLI.
- `coolapkapi/` — the reconstructed Coolapk API library (separate Go
  module, replaced locally).
- `skills/coolapk/` — the AI skill.

## License

Apache-2.0. Not affiliated with Coolapk.
