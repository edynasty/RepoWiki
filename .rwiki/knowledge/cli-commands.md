---
schema: 1
id: cli-commands
kind: interface
title: CLI Reference & Command Surface
summary: 'The full `rwiki` command surface: command table, flag syntax, exit codes, JSON shapes, and which internal package each command dispatches into. Read it before changing any command''s flags, output, or error handling — docs/CLI.md is the normative contract this surface implements.'
tags:
  - cli
  - commands
  - exit-codes
  - json
  - executor
  - flags
  - hooks
scope:
  - /cmd/rwiki/
  - /internal/cli/
sources:
  - path: cmd/rwiki/main.go
    lines: 1-12
    hash: 644d79d79743438d
    anchor: 543b6fa4546f2906
  - path: docs/CLI.md
    lines: 74-108
    hash: c9bfc775684c079e
    anchor: c01ec5342c532c3b
  - path: internal/cli/commands_hooks.go
    lines: 96-136
    hash: 0e4709ca32af27c2
    anchor: 6e6d1df2f56458a0
  - path: internal/cli/commands_workspace.go
    lines: 23-94
    hash: 68b1b9b67634a302
    anchor: 58bed2f42b45e689
  - path: internal/cli/cli.go
    lines: 59-87
    hash: 70779f9d6eb6431e
    anchor: 9ca59ce8f079a1da
  - path: internal/cli/cli.go
    lines: 89-139
    hash: 70779f9d6eb6431e
    anchor: adf3aedd21176a5a
  - path: internal/cli/cli.go
    lines: 100-122
    hash: 70779f9d6eb6431e
    anchor: f057b21b9f269a27
  - path: internal/cli/cli.go
    lines: 130-132
    hash: 70779f9d6eb6431e
    anchor: 86af97307c1a8f63
  - path: internal/cli/cli.go
    lines: 321-347
    hash: 70779f9d6eb6431e
    anchor: f7cc5856e8440a81
  - path: internal/cli/cli.go
    lines: 349-423
    hash: 70779f9d6eb6431e
    anchor: 815934de9cf2ef3f
  - path: internal/cli/commands_core.go
    lines: 382-383
    hash: 9f72946013bb8487
    anchor: f5e3befdfaf84f36
  - path: internal/cli/cli.go
    lines: "489"
    hash: 70779f9d6eb6431e
    anchor: 3f6e003e1fceb858
  - path: internal/cli/cli.go
    lines: 170-178
    hash: 70779f9d6eb6431e
    anchor: 8fca4b3f34267d58
  - path: internal/cli/cli.go
    lines: 427-449
    hash: 70779f9d6eb6431e
    anchor: 2f30c43ea8f6541f
  - path: internal/cli/cli.go
    lines: 225-263
    hash: 70779f9d6eb6431e
    anchor: 873a3cceed8a8c4d
  - path: internal/cli/cli.go
    lines: 170-223
    hash: 70779f9d6eb6431e
    anchor: 7d25f46bb33b3824
  - path: internal/cli/cli.go
    lines: "168"
    hash: 70779f9d6eb6431e
    anchor: ab0b622e273b7dd9
  - path: internal/cli/commands_core.go
    lines: 17-54
    hash: 9f72946013bb8487
    anchor: e7f24220e832e2d4
  - path: internal/cli/commands_plan.go
    lines: 54-64
    hash: f08fe722e1231e59
    anchor: e1f02e4aaf3bd6f3
  - path: internal/cli/commands_hooks.go
    lines: 139-156
    hash: 0e4709ca32af27c2
    anchor: fdcac92377948301
  - path: internal/cli/commands_plan.go
    lines: 13-52
    hash: f08fe722e1231e59
    anchor: 22ebf931dc50a8d8
  - path: internal/cli/commands_core.go
    lines: 367-433
    hash: 9f72946013bb8487
    anchor: 876a366b5b5d9825
  - path: internal/cli/commands_doctor.go
    lines: 291-337
    hash: dda7f40c5abb7f87
    anchor: cf041b1b7c838187
  - path: internal/cli/commands_generate.go
    lines: 32-72
    hash: 32adfc364015a442
    anchor: 6d8290513a355d39
  - path: internal/cli/commands_generate.go
    lines: 501-577
    hash: 32adfc364015a442
    anchor: e277696113544d3a
  - path: internal/cli/commands_runs.go
    lines: 92-112
    hash: d3bb0a83be9be7d5
    anchor: 6c748b685e7e83e7
  - path: internal/cli/commands_hooks.go
    lines: 36-91
    hash: 0e4709ca32af27c2
    anchor: 513ae4f7f1ca8562
  - path: internal/cli/commands_skills.go
    lines: 15-51
    hash: 8d00b2b689b1a2d5
    anchor: 81891a3830f6ec8a
  - path: internal/cli/commands_doctor.go
    lines: 69-103
    hash: dda7f40c5abb7f87
    anchor: 68321b9951f5896d
  - path: internal/cli/commands_doctor.go
    lines: 25-59
    hash: dda7f40c5abb7f87
    anchor: 3900e083a73a1a1a
  - path: internal/cli/commands_core.go
    lines: 491-499
    hash: 9f72946013bb8487
    anchor: ba095af7be3204bd
related:
  - modules/engine
  - modules/generate
  - modules/hooks
  - modules/observe
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T105555Z-2af228
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:01:49Z"
scope_state:
  files: 15
  hash: 65c8d13799bc16f3
---

## Entry point & command table

`cmd/rwiki/main.go:1-12` is the whole binary: it calls `cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)` and exits with its return code. All behavior lives in `internal/cli`, dispatched through the table built in `init` (`internal/cli/cli.go:59-87`): `init status overview search read sources plan submit delete verify generate update runs progress logs hooks skills workspace export config explain-path doctor version help`, plus the hidden `hook` (invoked by installed git hooks).

`Main` (`internal/cli/cli.go:89-139`) reads only global flags before the command name — `--json`, `-C DIR` / `-C=DIR` / `--dir=DIR` (`env.Dir`, like `git -C`), `-h`/`--help`, `--version` (`internal/cli/cli.go:100-122`); an unknown global flag is a usage error routed through the same formatter as commands. `--json` is also accepted anywhere after the command via `extractBool` (`internal/cli/cli.go:130-132`). No command prints the command list and exits 0.

Per-command flags are parsed by the custom `flags` type: accessors `Bool`/`String`/`Int`/`List` (`internal/cli/cli.go:321-347`) and `Parse` (`internal/cli/cli.go:349-423`), which accepts flags anywhere among positionals, `--name value` ≡ `--name=value`, comma-split repeatable lists, `--` to end parsing, and `-` as a positional (`submit` reads stdin, `internal/cli/commands_core.go:382-383`). `-h`/`--help` returns a `helpError` that `report` prints to stdout and exits 0 (`internal/cli/cli.go:489`, `internal/cli/cli.go:170-178`). `f.outputMode(args, ...)` resolves the `--output auto|plain|json|jsonl` selector for run commands (`internal/cli/cli.go:427-449`).

## Output & error contract

- Human output (default) goes to stdout; `--json` emits one two-space-indented JSON document per invocation via `output`/`writeOutput` (`internal/cli/cli.go:225-263`), optional keys omitted when empty.
- Errors in JSON mode emit `{"error":{"code","message","hint"}}` on stdout **and** the message/hint on stderr; in JSONL mode they emit a single `run.failed`-shaped event. `report` (`internal/cli/cli.go:170-223`) maps engine codes to exit codes: `not_initialized`→3, `not_found`→4, `busy`→6, `no_executor`/`executor_failed`/`budget_exhausted`→7, `usage`→2, everything else 1. Commands can override via `exitError{code}` (`internal/cli/cli.go:168`).
- `report` also sanitizes messages through `observe.SanitizeEvent`, so secret-looking values never reach output.

Exit constants and their meanings are the CLI contract documented in `docs/CLI.md:74-108`; stable error codes (`not_initialized`, `conflict`, `busy`, `internal`, …) come from `internal/engine` and are listed in `docs/CLI.md`.

## Core knowledge commands

These open an engine via `openEngine` (project discovery + `.rwiki/config.yaml` requirement) and dispatch into `internal/engine`:

- **init** (`internal/cli/commands_core.go:17-54`): `--language`, `--private` (adds `.rwiki/` to `.git/info/exclude`); initialises at the git work-tree top unless already inside a project.
- **status** (`:56-113`): freshness counts, plan summary, uncommitted changes making entries stale, hook/pending-event lines (`addStatusExtras`, `internal/cli/commands_plan.go:54-64`; `statusHooks`, `internal/cli/commands_hooks.go:139-156`).
- **overview / search / read / sources** (`:140-181`, `:190-238`, `:240-312`, `:314-365`): the L1–L4 progressive-load levels, each with `--budget N` in estimated tokens (defaults 1500/2000/4000, `-1` unlimited; over-budget content is truncated with a `rerun with --budget -1` note, `:360-362`). `read <id>#section`, `--toc`, `--section`, and `--editable` (whole entry file, never combined with section/toc/budget, `:254-256`). `sources` shows state per ref (`fresh|changed|missing|moved`) plus `--show`/`--diff` excerpts.
- **plan** (`internal/cli/commands_plan.go:13-52`): lists create/refresh/extend/extend-scope tasks with changed files; `--all` includes curated refreshes (never auto-executed). This is the briefs command agents consume before writing entries.
- **submit** (`internal/cli/commands_core.go:367-433`): one or more files or `-` (stdin, capped 4 MiB); `--by WHO` (default `agent`), `--curated`, `--force`, `--confirmed` (admit `basis: confirmed`), `--dry-run`, `--run ID`. Relative paths resolve against `-C`. On rejection it prints the result document (per-entry issues), then fails via `exitError{ExitFailure}` in JSON mode (`:428-431`).
- **delete / verify** (`:435-455`, `:457-489`): `delete` takes ids plus `--force` for curated entries; `verify` reports issues, `--strict` exits 5 on stale, exits 1 on errors (CI-friendly).
- **explain-path** (`internal/cli/commands_doctor.go:291-337`): per-path ALLOW/DENY verdict with the matched ignore rule (pattern, source, tier, base dir), git-tracked marker, and hard-limit flags; single path emits a bare object, multiple emit `{"paths":[...]}`.

## Generation commands (run / update)

`generate` and `update` share `runFlags` + `addRunFlags` (`internal/cli/commands_generate.go:32-72`): executor profiles (`--executor <profile|codex|agent:<name>|model>`, `--model`, `--reasoning-effort`), budgets (`--max-requests`, `--max-tokens`), task selection (`--only`, `--max-tasks`, `--concurrency` default 2), scheduling (`--strategy prefix-affinity|module-group|independent`, `--overview-first`, `--progressive-catalog`, `--catalog-depth`, `--replan-catalog`), caps (`--context-tokens`, `--max-read-lines`, `--max-tool-bytes`), and `--dry-run`/`--output`. `update` restricts actions to refresh+extend, plus create only with `--create` (`:80-91`); both funnel through `parseRun` → `runTasks` (`:93-109`, `:111-253`).

`runTasks` dispatches into `internal/generate` (`generate.Run`) with an `internal/observe` Bus+Monitor for live output: mode `auto` = TTY dashboard / plain when piped; `jsonl` streams events to stdout; progress lines otherwise go to stderr while the final report (and `--json`) goes to stdout (`:189-208`). Key error paths:
- `generate.ErrRunActive` → `busy` (exit 6) with a hint that rerunning resumes the interrupted run (`:227-230`).
- `rep.Stopped == "budget exhausted"`, `Failed>0`, or `Rejected>0` → exit 7 (`:242-251`).
- No executor configured **and** nothing to do: a plain `update` on a current project succeeds by probing a dry run; explicit `--executor/--model/--reasoning-effort` still validate and can fail (`:148-165`, `:209-216`).

Executor selection is `resolveProfileWithOverrides` (`:306-363`): named profile from user config → built-in `codex` recommendation → `agent:<name>` preset (`generate.AgentNames`) → legacy `model`; unresolvable selection is `no_executor` (exit 7) with a hint listing configured profiles and agent presets. `buildExecutor` (`:365-404`) produces either `generate.ModelExecutor` (Direct API, budget meter via `llm.NewMeter`) or `generate.AgentExecutor` (external coding CLI, with work-tree fingerprint guard so a run that mutates the tree fails as `executor_failed`).

`config` (`internal/cli/commands_generate.go:501-577`): `show` (default) / `path` / `init`; `init` refuses an existing file with `conflict`. Output shows default executor, named profiles, legacy model block (API key never printed — only `apiKeySet`), budget, and available agent presets.

## Run history & observation (read-only)

`runs` dispatches subcommands `list|show|watch` (`internal/cli/commands_runs.go:92-112`) against `internal/observe` history in the project's state dir:
- `runs list [--limit N]` prints a table: run id, status, op, executor, published/planned, cache-hit rate, duration; JSON emits `{active, runs:[meta]}` (`:114-164`).
- `runs show [latest|RUN_ID]` re-renders the run report plus per-worker request/cache/tool breakdowns and event-log diagnostics (corrupt lines, missing events, terminal-event check) (`:166-253`).
- `runs watch` tails a live run with `--output auto|plain|jsonl` (`--output json` is rejected, `--json` implies jsonl) and `--interval` 1–60000 ms (`:255-298`).
- `logs [--run ID] [--task ID] [--worker W] [--type PREFIX] [--follow] [--limit N]` filters redacted events; `--follow` (or `--json --follow`) switches the stream to JSONL, `--limit N` keeps only the last N of a window before following (`:300-373`).
- `progress` (`:516-539`) is a live progressive-catalog/generation snapshot.

## Hooks, skills, workspace, doctor

- **hooks** (`internal/cli/commands_hooks.go:36-91`): `install|uninstall|status [--mode lazy|auto] [--force]`. Needs a git repository, else `invalid_input` with a hint. Auto mode requires a `default_executor` in user config and spawns detached `rwiki update` runs after commits/merges/checkouts/rebases; lazy mode only records events to `hooks.Journal` (pending count surfaced in `status`/`hooks status`). Shared or foreign hooks directories produce `conflict` with `--force` or `rwiki hook <event>` alternatives (`:80-91`, `:96-136`). The installed hook runs the hidden `hook <event>` command (`cmdHookEvent`, `:161-228`), which must be fast, silent, and never fail the git operation.
- **skills** (`internal/cli/commands_skills.go:15-51`): `install|uninstall|status` of the RepoWiki skill for coding agents; `--agent auto|all|claude,codex,opencode,omp,cursor,agy,gemini`, `--project`, `--force`. Conflicts are reported inside the result document's `error` key with non-zero exit, not as thrown errors.
- **workspace** (`internal/cli/commands_workspace.go:23-94`): `init|add|remove|status|search` over a `.rwiki/workspace`-style file (`workspace.Workspace`); `init` scans N levels (default `--depth 2`) for git repos, errors `conflict` if already a workspace, and `--knowledge` also initialises a root-level project whose entries may cite any member.
- **doctor** (`internal/cli/commands_doctor.go:69-103`): emits a `check` list (area/status ok|warn|fail|info/detail/hint): version+arch, git availability, `RWIKI_HOME` writability, user-config/executor state; exit reflects findings.
- **export** (`internal/cli/commands_doctor.go:25-59`): `--to DIR` (required), `--format markdown|json`, `--force`; a non-empty target dir that is not a previous export is `conflict`.

## Pitfalls

- Flags are only parsed where a command calls `f.Parse`; a stray positional on `version` is a usage error, not ignored (`internal/cli/commands_core.go:491-499`).
- `--json=false` is not supported anywhere; `--json` after the command is accepted as a bare flag only.
- In `runs watch`, passing `--output json` is a usage error, and `--json` silently downgrades to jsonl streaming.
- `submit` in JSON mode returns the printed result document **and** exit code 1 on rejection — consumers must check the exit code, not the presence of JSON.
- Generation exit code 7 covers three distinct causes (`no_executor`, `executor_failed`, `budget_exhausted`); the run report's `Stopped` field and `runs show` distinguish them.

```mermaid
flowchart LR
  args["rwiki [--json] [-C DIR] <cmd>"] --> main["cli.Main\ninternal/cli/cli.go:89"]
  main --> core["core commands\ninit/status/overview/search/read/\nsources/plan/submit/delete/verify/\nexplain-path"]
  main --> gen["generate / update\ninternal/cli/commands_generate.go"]
  main --> obs["runs / progress / logs"]
  main --> hook["hooks / skills / workspace /\ndoctor / config / export"]
  core --> eng["internal/engine"]
  eng --> store["internal/store + knowledge"]
  gen --> g["internal/generate\nExecutor + observe.Bus"]
  g --> store
  obs --> o["internal/observe\nrun history, event logs"]
  hook --> h["internal/hooks\nJournal + git hooks"]
```
