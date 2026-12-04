---
schema: 1
id: cli-commands/cli-contracts
kind: decision
title: 'CLI Contracts: Flags, Output & Exit Codes'
summary: 'The cross-cutting contract every CLI command chapter points back to: the exit-code table 0-7 defined in cli.go and pinned by docs/CLI.md, global flags (--json, -C) and the shared Env struct, the flags-anywhere parser, JSON/JSONL output-mode selection, user-config validation, and the shared token-budget flags of generate/update. Read before changing any command''s flags, output format, error codes, or run budgets.'
tags:
  - cli
  - exit-codes
  - flags
  - output
  - json
  - jsonl
  - budgets
  - env
scope:
  - /cmd/rwiki/
  - /internal/cli/
sources:
  - path: internal/cli/cli.go
    lines: 25-35
    hash: 70779f9d6eb6431e
    anchor: dba7b9d39ebc235e
  - path: docs/CLI.md
    lines: 1-93
    hash: c9bfc775684c079e
    anchor: 02f76bf0580edb4d
  - path: docs/CLI.md
    lines: 74-93
    hash: c9bfc775684c079e
    anchor: e36ecf5f08efb93c
  - path: cmd/rwiki/main.go
    lines: 1-12
    hash: 644d79d79743438d
    anchor: 543b6fa4546f2906
  - path: internal/cli/cli.go
    lines: 89-139
    hash: 70779f9d6eb6431e
    anchor: adf3aedd21176a5a
  - path: internal/cli/cli.go
    lines: 38-47
    hash: 70779f9d6eb6431e
    anchor: 63e0ffbc2aa379e5
  - path: internal/cli/cli.go
    lines: 59-87
    hash: 70779f9d6eb6431e
    anchor: 9ca59ce8f079a1da
  - path: internal/cli/cli.go
    lines: "131"
    hash: 70779f9d6eb6431e
    anchor: 0a8359af886494ba
  - path: internal/cli/cli.go
    lines: 491-509
    hash: 70779f9d6eb6431e
    anchor: 838325aaef7596f9
  - path: internal/cli/cli.go
    lines: 157-223
    hash: 70779f9d6eb6431e
    anchor: 0182e59aa6f9614e
  - path: internal/cli/cli.go
    lines: 194-206
    hash: 70779f9d6eb6431e
    anchor: 85d7f2addc2bad20
  - path: internal/cli/cli.go
    lines: 212-215
    hash: 70779f9d6eb6431e
    anchor: 9ba854d7c22ab3fc
  - path: internal/cli/cli.go
    lines: 208-211
    hash: 70779f9d6eb6431e
    anchor: 5f57ba31d2f92ad3
  - path: docs/CLI.md
    lines: 44-72
    hash: c9bfc775684c079e
    anchor: 58a58a212d0110fa
  - path: internal/cli/cli.go
    lines: 265-285
    hash: 70779f9d6eb6431e
    anchor: b1f84507580c91d4
  - path: internal/cli/cli.go
    lines: 247-263
    hash: 70779f9d6eb6431e
    anchor: 89e6fdb7c688a492
  - path: internal/cli/cli.go
    lines: 425-449
    hash: 70779f9d6eb6431e
    anchor: c7b5b03d03695cbf
  - path: internal/cli/cli.go
    lines: 303-423
    hash: 70779f9d6eb6431e
    anchor: 9a3596e1f7e7a0d9
  - path: internal/cli/cli.go
    lines: 349-423
    hash: 70779f9d6eb6431e
    anchor: 815934de9cf2ef3f
  - path: internal/cli/user_config.go
    lines: 12-51
    hash: cc22d1b80895cc95
    anchor: 755a63586083a902
  - path: internal/cli/user_config.go
    lines: 53-66
    hash: cc22d1b80895cc95
    anchor: 9101f36c063ce16c
  - path: internal/cli/commands_generate.go
    lines: 47-72
    hash: 32adfc364015a442
    anchor: d16db199044a898f
  - path: internal/cli/commands_generate.go
    lines: 290-298
    hash: 32adfc364015a442
    anchor: 205d568434f02c98
  - path: internal/cli/commands_generate.go
    lines: 300-305
    hash: 32adfc364015a442
    anchor: eb74e254a4aa3528
  - path: docs/CLI.md
    lines: 78-87
    hash: c9bfc775684c079e
    anchor: c83dab0635e6bb25
  - path: docs/CLI.md
    lines: 95-109
    hash: c9bfc775684c079e
    anchor: d9b84661d66bede8
  - path: internal/cli/cli.go
    lines: 179-182
    hash: 70779f9d6eb6431e
    anchor: e2a66b662f46492d
  - path: internal/cli/cli.go
    lines: 123-125
    hash: 70779f9d6eb6431e
    anchor: f0aac6d87fa5d025
  - path: docs/CLI.md
    lines: 25-29
    hash: c9bfc775684c079e
    anchor: c88db757b81c949a
related:
  - architecture
  - modules/cli
basis: documented
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:01:51Z"
scope_state:
  files: 15
  hash: 65c8d13799bc16f3
---

## Decision

The CLI treats its exit codes, machine-readable output framing, and flag
parsing rules as a stable contract for scripting agents. The full code
table (0-7) and the error-code table are defined once as `Exit*` constants in
`internal/cli/cli.go` and pinned by the contract document
`docs/CLI.md:74-93`; `docs/CLI.md:1-93` also pins the global-flag and
flag-parsing rules. Changing any of these without updating the table and
`report` breaks agents that script on codes.

## Context

`cmd/rwiki/main.go:1-12` is a two-line entry: `os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))`. `Main`
(`internal/cli/cli.go:89-139`) builds one `Env` (`internal/cli/cli.go:38-47`)
holding the three streams, `Dir` (working directory, `-C` overrides it), and
`JSON`/`JSONL` output-mode booleans. Global flags (`--json`, `-C DIR`,
`-C=DIR`, `--dir=DIR`, `-h`, `--version`) are consumed only **before** the
command name; everything else is dispatched through the `commands` table
(`internal/cli/cli.go:59-87`), 25 visible commands plus the hidden `hook`.
`--json` is additionally accepted anywhere after the command via
`extractBool` (`internal/cli/cli.go:131`); `--json=false` is not supported.
Each `command` entry carries its `args` synopsis string, which is what
`rwiki help` and `f.helpErr()` print (`internal/cli/cli.go:491-509`).

## The exit-code table

```
0 ExitOK  1 ExitFailure  2 ExitUsage  3 ExitNotInitialized
4 ExitNotFound  5 ExitStale  6 ExitBusy  7 ExitExecutor
```
(`internal/cli/cli.go:25-35`). `report`
(`internal/cli/cli.go:157-223`) is the single place that maps errors to
codes: `usage` errors → 2; engine codes `not_initialized` → 3,
`not_found` → 4, `busy` → 6, and `no_executor`/`executor_failed`/
`budget_exhausted` → 7 (`internal/cli/cli.go:194-206`); every other engine
code → 1. Commands can override via `exitError{code}` (plain exit with no
message, used e.g. by `verify --strict` for 5/`ExitStale` and by
`renderRunOutput` for run results). `helpError` always exits 0.

In JSON mode, errors print one document on stdout —
`{"error": {"code", "message", "hint"}}` (`internal/cli/cli.go:212-215`) —
while the human message and hint still go to stderr. In JSONL mode the
failure is a single `run_failed` event
(`internal/cli/cli.go:208-211`). `docs/CLI.md:44-72` documents the same
conventions and the stable error-code set.

## Output-mode framing

`selectOutput` (`internal/cli/cli.go:265-285`) fixes framing **before**
project discovery or executor resolution: `--output` accepts
`auto|plain|json|jsonl`, and an explicit mode plus global `--json` must
agree or it is a usage error, so stdout never mixes document and stream
formats. JSON output is two-space indented, HTML-escaping off
(`writeJSON`); JSONL keeps per-line escaping. `outputWriter`
(`internal/cli/cli.go:247-263`) captures the first write failure (including
short writes) from human renderers so broken pipes surface as `ExitFailure`.
On a usage error, `flags.outputMode` (`internal/cli/cli.go:425-449`) rescans
the raw arguments for `--output` so the requested framing is honored even
when `Parse` stopped early.

## Flag parsing rules

The custom `flags` parser (`internal/cli/cli.go:303-423`) accepts flags
anywhere among positionals: `--name value` ≡ `--name=value`; booleans
accept `--flag` or `--flag=false`; list flags (`List`, comma-split) may be
repeated; `--` ends flag parsing and the rest is positional; a lone `-` is
positional (used by `submit` for stdin); unknown flags, missing values, and
positional count bounds (`posMin`/`posMax`) are usage errors (exit 2)
(`internal/cli/cli.go:349-423`).

## User-config flag loading

`loadUserConfig` (`internal/cli/user_config.go:12-51`) validates the user
configuration **before** any model/agent starts, so `config show`,
`doctor`, Auto, and manual execution agree: executor presets are checked via
`validateAgent` (`internal/cli/user_config.go:53-66`, including codex's
closed `reasoning_effort` value set) and the effective default executor is
resolved and checked (API executors need `base_url` + `model`). All
failures are `invalid_input` engine errors with a `rwiki config path`
hint — exit 1, never a silent fallback.

## Shared token-budget flags

`addRunFlags` (`internal/cli/commands_generate.go:47-72`) is the single
registration of the run flags shared by `generate` and `update`:
`--executor`, `--model`, `--reasoning-effort`, `--max-requests`,
`--max-tokens`, `--only`, `--max-tasks`, `--concurrency` (default 2),
`--output`, `--strategy`, `--dry-run`, plus context caps. Budget
precedence is fixed in `budgetFrom`
(`internal/cli/commands_generate.go:290-298`): CLI flags > per-executor
config budget > global config budget > built-in defaults; the same order
applies to executor resolution
(`internal/cli/commands_generate.go:300-305`).

## Consequences / pitfalls

- Adding an exit code requires: a new `Exit*` constant, a `report` mapping
  or command-level `exitError`, a row in `docs/CLI.md:78-87`, and a stable
  error code in `docs/CLI.md:95-109` if it carries one.
- Commands that print a result document then fail (e.g. `verify --strict`)
  must return an `exitError` so stdout carries only that document
  (`internal/cli/cli.go:179-182`).
- `help` with no topic and a bare `rwiki` invocation deliberately stay
  human text even under `--json` (`internal/cli/cli.go:123-125`,
  `docs/CLI.md:25-29`).

```mermaid
flowchart LR
  M["cmd/rwiki/main.go"] --> MAIN["cli.Main"]
  MAIN --> G{"global flags<br/>(--json, -C, -h, --version)"}
  G --> TBL["commands dispatch table"]
  TBL --> RUN["c.run(ctx, *Env, rest)"]
  RUN -->|nil| OK["exit 0 ExitOK"]
  RUN -->|error| REP["report(env, err)"]
  REP -->|"usage→2, not_initialized→3,<br/>not_found→4, busy→6, executor/budget→7,<br/>other→1, exitError passthrough"| EXIT["exit code"]
  REP --> JSON["JSON/JSONL error document on stdout + stderr hint"]
```
