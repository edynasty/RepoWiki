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
  - path: docs/CLI.md
    lines: 74-93
    hash: 435a6c8d1220bbd0
    anchor: e36ecf5f08efb93c
  - path: docs/CLI.md
    lines: 1-93
    hash: 435a6c8d1220bbd0
    anchor: 02f76bf0580edb4d
  - path: cmd/rwiki/main.go
    lines: 1-12
    hash: 644d79d79743438d
    anchor: 543b6fa4546f2906
  - path: internal/cli/cli.go
    lines: 93-143
    hash: 6c514156b8b0affe
    anchor: adf3aedd21176a5a
  - path: internal/cli/cli.go
    lines: 38-47
    hash: 6c514156b8b0affe
    anchor: 63e0ffbc2aa379e5
  - path: internal/cli/cli.go
    lines: 59-91
    hash: 6c514156b8b0affe
    anchor: 7ebe40a639d20f04
  - path: internal/cli/cli.go
    lines: "135"
    hash: 6c514156b8b0affe
    anchor: 0a8359af886494ba
  - path: internal/cli/cli.go
    lines: 495-513
    hash: 6c514156b8b0affe
    anchor: 838325aaef7596f9
  - path: internal/cli/cli.go
    lines: 25-35
    hash: 6c514156b8b0affe
    anchor: dba7b9d39ebc235e
  - path: internal/cli/cli.go
    lines: 161-227
    hash: 6c514156b8b0affe
    anchor: 0182e59aa6f9614e
  - path: internal/cli/cli.go
    lines: 198-210
    hash: 6c514156b8b0affe
    anchor: 85d7f2addc2bad20
  - path: internal/cli/cli.go
    lines: 216-219
    hash: 6c514156b8b0affe
    anchor: 9ba854d7c22ab3fc
  - path: internal/cli/cli.go
    lines: 212-215
    hash: 6c514156b8b0affe
    anchor: 5f57ba31d2f92ad3
  - path: docs/CLI.md
    lines: 44-72
    hash: 435a6c8d1220bbd0
    anchor: 58a58a212d0110fa
  - path: internal/cli/cli.go
    lines: 269-289
    hash: 6c514156b8b0affe
    anchor: b1f84507580c91d4
  - path: internal/cli/cli.go
    lines: 251-267
    hash: 6c514156b8b0affe
    anchor: 89e6fdb7c688a492
  - path: internal/cli/cli.go
    lines: 429-453
    hash: 6c514156b8b0affe
    anchor: c7b5b03d03695cbf
  - path: internal/cli/cli.go
    lines: 307-427
    hash: 6c514156b8b0affe
    anchor: 9a3596e1f7e7a0d9
  - path: internal/cli/cli.go
    lines: 353-427
    hash: 6c514156b8b0affe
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
    lines: 55-86
    hash: 884ced665ec308f6
    anchor: 0f7ced81cfcef89d
  - path: internal/cli/commands_generate.go
    lines: 34-51
    hash: 884ced665ec308f6
    anchor: 07894fca25bfc55a
  - path: internal/cli/commands_generate.go
    lines: 88-92
    hash: 884ced665ec308f6
    anchor: 603f1d24d77f29fa
  - path: internal/cli/commands_generate.go
    lines: 94-106
    hash: 884ced665ec308f6
    anchor: 6d8fd3520e2616fc
  - path: internal/cli/commands_generate.go
    lines: 150-218
    hash: 884ced665ec308f6
    anchor: 4092f44adc1f2550
  - path: internal/cli/commands_generate.go
    lines: 354-411
    hash: 884ced665ec308f6
    anchor: f69b513945711a10
  - path: internal/cli/commands_generate.go
    lines: 413-452
    hash: 884ced665ec308f6
    anchor: d3c991f10eee87e8
  - path: internal/cli/commands_generate.go
    lines: 235-242
    hash: 884ced665ec308f6
    anchor: 904608ef75b9c8d4
  - path: internal/cli/commands_generate.go
    lines: 150-164
    hash: 884ced665ec308f6
    anchor: dd73471a67a887a6
  - path: internal/cli/commands_generate.go
    lines: 260-273
    hash: 884ced665ec308f6
    anchor: 67bd68b7079270cf
  - path: internal/cli/commands_generate.go
    lines: 740-767
    hash: 884ced665ec308f6
    anchor: 6091578e19e76d1e
  - path: internal/cli/commands_generate.go
    lines: "53"
    hash: 884ced665ec308f6
    anchor: 57957d0b22bee5b9
  - path: internal/cli/commands_generate.go
    lines: 330-346
    hash: 884ced665ec308f6
    anchor: a71f41cb7263614c
  - path: internal/cli/commands_generate.go
    lines: 27-30
    hash: 884ced665ec308f6
    anchor: b33597c24c5ad4b4
  - path: internal/cli/commands_generate.go
    lines: 348-353
    hash: 884ced665ec308f6
    anchor: eb74e254a4aa3528
  - path: docs/CLI.md
    lines: 78-87
    hash: 435a6c8d1220bbd0
    anchor: c83dab0635e6bb25
  - path: docs/CLI.md
    lines: 95-109
    hash: 435a6c8d1220bbd0
    anchor: d9b84661d66bede8
  - path: internal/cli/cli.go
    lines: 183-186
    hash: 6c514156b8b0affe
    anchor: e2a66b662f46492d
  - path: internal/cli/cli.go
    lines: 127-129
    hash: 6c514156b8b0affe
    anchor: f0aac6d87fa5d025
  - path: docs/CLI.md
    lines: 25-29
    hash: 435a6c8d1220bbd0
    anchor: c88db757b81c949a
related:
  - architecture
  - modules/cli
basis: documented
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T054640Z-9531ed
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T05:47:46Z"
scope_state:
  files: 18
  hash: e976f048fa4d9cdb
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
(`internal/cli/cli.go:93-143`) builds one `Env` (`internal/cli/cli.go:38-47`)
holding the three streams, `Dir` (working directory, `-C` overrides it), and
`JSON`/`JSONL` output-mode booleans. Global flags (`--json`, `-C DIR`,
`-C=DIR`, `--dir=DIR`, `-h`, `--version`) are consumed only **before** the
command name; everything else is dispatched through the `commands` table
(`internal/cli/cli.go:59-91`), 27 visible commands plus the hidden
`merge-driver` and `hook`.
`--json` is additionally accepted anywhere after the command via
`extractBool` (`internal/cli/cli.go:135`); `--json=false` is not supported.
Each `command` entry carries its `args` synopsis string, which is what
`rwiki help` and `f.helpErr()` print (`internal/cli/cli.go:495-513`).

## The exit-code table

```
0 ExitOK  1 ExitFailure  2 ExitUsage  3 ExitNotInitialized
4 ExitNotFound  5 ExitStale  6 ExitBusy  7 ExitExecutor
```
(`internal/cli/cli.go:25-35`). `report`
(`internal/cli/cli.go:161-227`) is the single place that maps errors to
codes: `usage` errors → 2; engine codes `not_initialized` → 3,
`not_found` → 4, `busy` → 6, and `no_executor`/`executor_failed`/
`budget_exhausted` → 7 (`internal/cli/cli.go:198-210`); every other engine
code → 1. Commands can override via `exitError{code}` (plain exit with no
message, used e.g. by `verify --strict` for 5/`ExitStale` and by
`renderRunOutput` for run results). `helpError` always exits 0.

In JSON mode, errors print one document on stdout —
`{"error": {"code", "message", "hint"}}` (`internal/cli/cli.go:216-219`) —
while the human message and hint still go to stderr. In JSONL mode the
failure is a single `run_failed` event
(`internal/cli/cli.go:212-215`). `docs/CLI.md:44-72` documents the same
conventions and the stable error-code set.

## Output-mode framing

`selectOutput` (`internal/cli/cli.go:269-289`) fixes framing **before**
project discovery or executor resolution: `--output` accepts
`auto|plain|json|jsonl`, and an explicit mode plus global `--json` must
agree or it is a usage error, so stdout never mixes document and stream
formats. JSON output is two-space indented, HTML-escaping off
(`writeJSON`); JSONL keeps per-line escaping. `outputWriter`
(`internal/cli/cli.go:251-267`) captures the first write failure (including
short writes) from human renderers so broken pipes surface as `ExitFailure`.
On a usage error, `flags.outputMode` (`internal/cli/cli.go:429-453`) rescans
the raw arguments for `--output` so the requested framing is honored even
when `Parse` stopped early.

## Flag parsing rules

The custom `flags` parser (`internal/cli/cli.go:307-427`) accepts flags
anywhere among positionals: `--name value` ≡ `--name=value`; booleans
accept `--flag` or `--flag=false`; list flags (`List`, comma-split) may be
repeated; `--` ends flag parsing and the rest is positional; a lone `-` is
positional (used by `submit` for stdin); unknown flags, missing values, and
positional count bounds (`posMin`/`posMax`) are usage errors (exit 2)
(`internal/cli/cli.go:353-427`).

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

`addRunFlags` (`internal/cli/commands_generate.go:55-86`, populating
`runFlags` at `internal/cli/commands_generate.go:34-51`) is the single
registration of the run flags shared by `generate` (`cmdGenerate`,
`internal/cli/commands_generate.go:88-92`) and `update` (`cmdUpdate`,
`internal/cli/commands_generate.go:94-106`, which adds `--create` and also
enables `plan.ActionCreate` when `--evolve-catalog` is set):
`--executor`, `--model`, `--reasoning-effort`, `--max-requests`,
`--max-tokens`, `--only`, `--max-tasks`, `--concurrency` (falls back to
`cfg.Concurrency` or `2` when `<= 0` in `runTasks` at
`internal/cli/commands_generate.go:150-218`), `--output` (default `"auto"`),
`--strategy`, `--dry-run`, catalog flags (`--overview-first`,
`--progressive-catalog`, `--catalog-depth` default `3`, `--replan-catalog`,
`--evolve-catalog`, `--no-evolve-catalog`),
context/tool caps (`--context-tokens`, `--max-read-lines`, `--max-tool-bytes`),
and operator prompt flags (`--prompt`, `--prompt-file`).

In `resolveProfileWithOverrides` (`internal/cli/commands_generate.go:354-411`),
negative `--context-tokens`, `--max-read-lines`, or `--max-tool-bytes` values
fail as usage errors (exit 2), while positive values override the resolved
profile fields before `ValidateModelOptions()`; `buildExecutor`
(`internal/cli/commands_generate.go:413-452`) forwards them to the executor,
and `runTasks` (`internal/cli/commands_generate.go:150-218`) inherits the
executor's values whenever those CLI flags are `<= 0` (on `--dry-run`,
`resolveProfileWithOverrides` runs only if `--executor`, `--model`, or
`--reasoning-effort` is set, `internal/cli/commands_generate.go:235-242`).
When running `update` without `--only`, `runTasks` loads
`merge.ForceRegenerateIDs` from the state directory into
`generate.Options.ForceIDs` (`internal/cli/commands_generate.go:150-164`); on
non-dry runs it clears published and unchanged task IDs via
`merge.RemoveForceRegenerate` and, when `rep.Published > 0`, calls
`wikisync.RefreshManifest`, ignoring errors from both
(`internal/cli/commands_generate.go:260-273`).
`resolveCustomPrompt` (`internal/cli/commands_generate.go:740-767`) enforces
mutually exclusive `--prompt` and `--prompt-file`, rejects directories and
prompts exceeding `maxCustomPromptBytes` (`16 << 10`,
`internal/cli/commands_generate.go:53`) as usage errors (exit 2), and
surfaces stat/read errors as exit 1.

Budget precedence is fixed in `budgetFrom`
(`internal/cli/commands_generate.go:330-346`, called by `buildExecutor` with
`resolved.Profile.Type` at `internal/cli/commands_generate.go:413-452`): CLI
flags (`--max-requests`, `--max-tokens`) > per-executor config budget > global
config budget > built-in defaults (`defaultMaxRequests` = 300, and
`defaultMaxTokens` = 3,000,000 for Direct API executors,
`internal/cli/commands_generate.go:27-30`; for `userconfig.ExecutorAgent`,
`budgetFrom` sets the built-in token default `defTokens` to `0` so the 3M
Direct-API token cap is not imposed unless `max_tokens` is explicitly
configured, leaving `defaultMaxRequests` = 300 invocations to bound runs).
Executor resolution follows the 5-tier precedence in
`resolveProfileWithOverrides` (`internal/cli/commands_generate.go:348-353`,
`internal/cli/commands_generate.go:354-411`): CLI flags > `RWIKI_LLM_*` env
overrides (Direct API only) > selected executor profile > global
`default_executor` or legacy `model:` block > built-in `'codex'` or agent CLI
native default.

## Consequences / pitfalls

- Adding an exit code requires: a new `Exit*` constant, a `report` mapping
  or command-level `exitError`, a row in `docs/CLI.md:78-87`, and a stable
  error code in `docs/CLI.md:95-109` if it carries one.
- Commands that print a result document then fail (e.g. `verify --strict`)
  must return an `exitError` so stdout carries only that document
  (`internal/cli/cli.go:183-186`).
- `help` with no topic and a bare `rwiki` invocation deliberately stay
  human text even under `--json` (`internal/cli/cli.go:127-129`,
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
