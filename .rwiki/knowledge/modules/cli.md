---
schema: 1
id: modules/cli
kind: module
title: internal/cli — the rwiki command line
summary: Parses arguments, maps engine results to human, JSON, and live JSONL/dashboard output, resolves executor profiles and path diagnostics, implements read-only runs/logs inspection, and owns the exit-code contract for `rwiki`.
tags:
  - cli
  - commands
  - flags
  - exit-codes
  - json
  - observability
scope:
  - internal/cli/**
sources:
  - path: internal/cli/cli.go
    lines: 1-5
    hash: 9b638dab210ffc8b
    anchor: f4ea433cd603e42e
  - path: internal/cli/cli.go
    lines: 56-84
    hash: 9b638dab210ffc8b
    anchor: 173c5c4daf262f66
  - path: internal/cli/cli.go
    lines: 84-135
    hash: 9b638dab210ffc8b
    anchor: 60a116c17c46260b
  - path: internal/cli/cli.go
    lines: 160-231
    hash: 9b638dab210ffc8b
    anchor: cb14b90db331d408
  - path: internal/cli/cli.go
    lines: 225-347
    hash: 9b638dab210ffc8b
    anchor: 4a3feca4a8a2f48b
  - path: internal/cli/cli.go
    lines: 23-33
    hash: 9b638dab210ffc8b
    anchor: d1d6e6644ea978ac
  - path: internal/cli/cli.go
    lines: 209-225
    hash: 9b638dab210ffc8b
    anchor: 9ba5b2c45720d53b
  - path: internal/cli/commands_core.go
    lines: 56-489
    hash: 9f72946013bb8487
    anchor: 13344bd76394ead8
  - path: internal/cli/commands_generate.go
    lines: 78-247
    hash: 1326e9a352eadd84
    anchor: d1fe677582d8e306
  - path: internal/cli/commands_runs.go
    lines: 92-252
    hash: df5a6b227490b911
    anchor: 69243760d871144a
  - path: internal/cli/commands_runs.go
    lines: 494-512
    hash: df5a6b227490b911
    anchor: f00579f81eefc5ce
  - path: internal/cli/commands_runs.go
    lines: 255-429
    hash: df5a6b227490b911
    anchor: 55d7c49500231945
  - path: internal/cli/help.go
    lines: 20-115
    hash: b6750f68d3ca8c30
    anchor: 0fd9bd23e6d8f9a6
related:
  - modules/engine
  - modules/hooks
  - modules/generate
  - modules/observe
  - modules/export
basis: source
managed: true
origin:
  by: agent:sol
  commit: 2a4123c0437f4afc200f1f9f07eb459ab8cd3ba7
  at: "2026-12-03T02:16:02Z"
scope_state:
  files: 14
  hash: 2ae7eb21f242c887
---

## Responsibility

`internal/cli` implements the `rwiki` command line (RepoWiki): argument
parsing, human/JSON/JSONL/TTY renderings of engine and runtime results, and the
exit-code contract (`internal/cli/cli.go:1-5`). Knowledge commands open the
engine; monitoring uses its own read-only discovery and does not recover transactions.

## Command registry and dispatch

Commands are registered in `init` (`internal/cli/cli.go:56-84`), including
`generate`, `update`, read-only `runs` and `logs`, `explain-path`, `config`,
and hidden `hook`. `Main` (`internal/cli/cli.go:84-135`) installs a
SIGINT-cancelled context, parses global flags (`--json`, `-C`/`--dir`, `-h`,
`--version`), accepts `--json` after the command via `extractBool`, and routes
errors through the selected output framing (`internal/cli/cli.go:160-231`).

## Flags parser and exit codes

`flags` (`internal/cli/cli.go:225-347`) supports bool, string, int and
comma-separated list flags anywhere among positionals with `--` termination and
`-h`/`--help` returning `helpError`. Exit codes (`internal/cli/cli.go:23-33`)
are fixed: 0 ok, 1 failure/validation/verify errors, 2 usage, 3 not
initialised, 4 not found, 5 `verify --strict` stale, 6 busy, 7 executor failed
or budget exhausted.

## Core commands and output

`output(env, v, human)` writes indented JSON when `--json` else calls the human
renderer (`internal/cli/cli.go:209-225`). `commands_core.go` renders `status`,
`overview`, `search`, `read` (including `--toc` and `--editable`), `sources`
(`--show`, `--diff`), `submit` (file or `-` stdin capped at 4 MiB), and `verify`
(`internal/cli/commands_core.go:56-489`).

## Generation, live monitoring and read-only `runs` / `logs`

- `generate` and `update` select output framing before opening project state.
  `auto` uses a TTY dashboard or plain progress; `json` prints one report;
  `jsonl` streams redacted events, including terminal no-op, dry-run or error
  frames. Conflicting format flags are rejected (`internal/cli/commands_generate.go:78-247`).
- `runs list` and `runs show` inspect known history; the latter reports usage
  coverage, cost basis and log diagnostics. They do not recover `.rwiki`,
  acquire a write lock or launch anything (`internal/cli/commands_runs.go:92-252`).
  List tables clip long executor labels without splitting UTF-8; JSON keeps
  the complete valid label (`internal/cli/commands_runs.go:494-512`).
- `runs watch` and `logs --follow` pin the selected run, not whichever
  happens to be latest on the next tick; after it ends they drain the remaining
  bytes (`internal/cli/commands_runs.go:255-429`).
- `commands_plan.go`, `commands_hooks.go`, `commands_doctor.go`,
  `commands_workspace.go`, `commands_skills.go`, `user_config.go`: planning,
  lazy/auto hooks, doctor/export/`explain-path`, workspaces, skills, and shared
  config loading.
- `help.go`: `help <command|topic>` and `commandDetails` including `runs`,
  `logs`, `explain-path`, and `config` (`internal/cli/help.go:20-115`).

## Pitfalls

- `extractBool` allocates a fresh backing slice (`args[:0:0]`) to avoid
  mutating callers' args.
- Dispatch-time usage errors must continue going through `report` so `--json`
  callers always get a machine-readable error document.
- `--output jsonl` must never mix human prose or ANSI escapes into stdout; even
  no-op runs emit a single `run.completed` (`status: noop`) JSONL record.
