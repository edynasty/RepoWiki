---
schema: 1
id: cli-interface
kind: interface
title: CLI Command Surface and Contracts
summary: Defines the rwiki command dispatcher, global and per-command flag parsing, human/JSON/JSONL output framing, stable exit-code and error contracts, the 29 registered commands (including hidden hook and merge-driver entries), and embedded topic help. Read this before adding commands, changing flags, or scripting rwiki from agents and CI.
tags:
  - cli
  - interface
  - flags
  - exit-codes
  - json
  - jsonl
  - help
  - dispatcher
scope:
  - /internal/cli/
sources:
  - path: internal/cli/cli.go
    lines: 94-143
    hash: 6c514156b8b0affe
    anchor: dbff716f2f30d4d7
  - path: internal/cli/cli.go
    lines: 38-47
    hash: 6c514156b8b0affe
    anchor: 63e0ffbc2aa379e5
  - path: internal/cli/cli.go
    lines: 59-91
    hash: 6c514156b8b0affe
    anchor: 7ebe40a639d20f04
  - path: internal/cli/cli.go
    lines: 124-127
    hash: 6c514156b8b0affe
    anchor: a02b2d8561360502
  - path: internal/cli/cli.go
    lines: 145-160
    hash: 6c514156b8b0affe
    anchor: 4097cd42337d8e39
  - path: internal/cli/cli.go
    lines: 118-142
    hash: 6c514156b8b0affe
    anchor: 9dc8e1551e9e2869
  - path: internal/cli/cli.go
    lines: 100-123
    hash: 6c514156b8b0affe
    anchor: 027e41f98a2ef028
  - path: internal/cli/cli.go
    lines: "135"
    hash: 6c514156b8b0affe
    anchor: 0a8359af886494ba
  - path: internal/cli/cli.go
    lines: 470-482
    hash: 6c514156b8b0affe
    anchor: 71f6108065c870bb
  - path: internal/cli/cli.go
    lines: 105-113
    hash: 6c514156b8b0affe
    anchor: 09515671416ea565
  - path: internal/cli/commands_core.go
    lines: 388-395
    hash: ab433d1fc8edbf8b
    anchor: c70cc9646dec67b7
  - path: internal/cli/cli.go
    lines: 304-351
    hash: 6c514156b8b0affe
    anchor: 3ba9f0916737ccb0
  - path: internal/cli/cli.go
    lines: 353-427
    hash: 6c514156b8b0affe
    anchor: 815934de9cf2ef3f
  - path: internal/cli/cli.go
    lines: 175-182
    hash: 6c514156b8b0affe
    anchor: 79ee9d11c16da323
  - path: internal/cli/cli.go
    lines: 488-513
    hash: 6c514156b8b0affe
    anchor: 1028099c45a9e793
  - path: internal/cli/cli.go
    lines: 431-453
    hash: 6c514156b8b0affe
    anchor: 2f30c43ea8f6541f
  - path: internal/cli/cli.go
    lines: 270-289
    hash: 6c514156b8b0affe
    anchor: 5543ed9a1e7cb82c
  - path: internal/cli/cli.go
    lines: 229-268
    hash: 6c514156b8b0affe
    anchor: c3fdcb68a013b54c
  - path: internal/cli/cli.go
    lines: 25-35
    hash: 6c514156b8b0affe
    anchor: dba7b9d39ebc235e
  - path: internal/cli/commands_core.go
    lines: 484-488
    hash: ab433d1fc8edbf8b
    anchor: da23e97fd3bd60d5
  - path: internal/cli/cli.go
    lines: 174-227
    hash: 6c514156b8b0affe
    anchor: 7d25f46bb33b3824
  - path: internal/cli/commands_core.go
    lines: 428-431
    hash: ab433d1fc8edbf8b
    anchor: 0f3366a3c5162cc9
  - path: internal/cli/commands_runs.go
    lines: 443-451
    hash: 3816c26d42f8d71f
    anchor: 4bb28fc147320208
  - path: internal/cli/commands_core.go
    lines: 17-54
    hash: ab433d1fc8edbf8b
    anchor: e7f24220e832e2d4
  - path: internal/cli/commands_core.go
    lines: 240-313
    hash: ab433d1fc8edbf8b
    anchor: 71373d8f1ce64399
  - path: internal/cli/commands_core.go
    lines: 368-434
    hash: ab433d1fc8edbf8b
    anchor: 876a366b5b5d9825
  - path: internal/cli/commands_core.go
    lines: 458-490
    hash: ab433d1fc8edbf8b
    anchor: 48531d0731a58a57
  - path: internal/cli/cli.go
    lines: "70"
    hash: 6c514156b8b0affe
    anchor: 5e90ff800dad9916
  - path: internal/cli/cli.go
    lines: "71"
    hash: 6c514156b8b0affe
    anchor: f235361189a3f9b9
  - path: internal/cli/commands_runs.go
    lines: 75-116
    hash: 3816c26d42f8d71f
    anchor: 86c3bbfd7d21e660
  - path: internal/cli/commands_runs.go
    lines: 403-432
    hash: 3816c26d42f8d71f
    anchor: bfbbc616f54b1ba4
  - path: internal/cli/commands_runs.go
    lines: 517-559
    hash: 3816c26d42f8d71f
    anchor: b94f8d558a21e0a3
  - path: internal/cli/cli.go
    lines: "74"
    hash: 6c514156b8b0affe
    anchor: a30c6b44ad08191c
  - path: docs/CLI.md
    lines: 887-896
    hash: 435a6c8d1220bbd0
    anchor: c228efa67ce7e279
  - path: internal/cli/cli.go
    lines: "83"
    hash: 6c514156b8b0affe
    anchor: 7145582e940fecb6
  - path: internal/cli/cli.go
    lines: "84"
    hash: 6c514156b8b0affe
    anchor: ae1f45a9d053832c
  - path: internal/cli/cli.go
    lines: "85"
    hash: 6c514156b8b0affe
    anchor: f1f4d14365975ad4
  - path: internal/cli/commands_core.go
    lines: 492-500
    hash: ab433d1fc8edbf8b
    anchor: ba095af7be3204bd
  - path: internal/cli/help.go
    lines: 117-143
    hash: b6750f68d3ca8c30
    anchor: 18f10292191d0102
  - path: internal/cli/commands_hooks.go
    lines: 42-68
    hash: 2980891cf37bc931
    anchor: 7786acdfb93f8430
  - path: internal/cli/commands_hooks.go
    lines: 27-39
    hash: 2980891cf37bc931
    anchor: 6d41032c6525d02d
  - path: internal/cli/commands_sync.go
    lines: 20-45
    hash: d8172f52e7dfca7f
    anchor: 5bf2e619aff65be2
  - path: internal/cli/commands_sync.go
    lines: 526-570
    hash: d8172f52e7dfca7f
    anchor: 68995aaeeb515c2d
  - path: internal/cli/commands_sync.go
    lines: 460-490
    hash: d8172f52e7dfca7f
    anchor: 20298ae4e277d61a
  - path: internal/cli/commands_merge.go
    lines: 105-162
    hash: d6ec3c767f1dd377
    anchor: 991fc780c1986080
  - path: internal/cli/commands_merge.go
    lines: 41-103
    hash: d6ec3c767f1dd377
    anchor: f0187f1147e8102e
  - path: internal/cli/cli.go
    lines: "80"
    hash: 6c514156b8b0affe
    anchor: 6e23c31be4fc3471
  - path: internal/cli/cli.go
    lines: "81"
    hash: 6c514156b8b0affe
    anchor: 618f40d6fcfdd5a2
  - path: internal/cli/cli.go
    lines: "82"
    hash: 6c514156b8b0affe
    anchor: 8c4418fc7f17119f
  - path: internal/cli/cli.go
    lines: "79"
    hash: 6c514156b8b0affe
    anchor: 323ba4e02486d4d4
  - path: internal/cli/cli.go
    lines: "88"
    hash: 6c514156b8b0affe
    anchor: 0dafd8eae22a04c8
  - path: internal/cli/cli.go
    lines: 145-156
    hash: 6c514156b8b0affe
    anchor: a771b6e9e731430f
  - path: internal/cli/commands_merge.go
    lines: 17-39
    hash: d6ec3c767f1dd377
    anchor: 37457c38113daae4
  - path: internal/cli/commands_hooks.go
    lines: 255-335
    hash: 2980891cf37bc931
    anchor: bda04f82ce39a11f
  - path: internal/cli/help.go
    lines: 11-21
    hash: b6750f68d3ca8c30
    anchor: 024a3ed2cd31d833
  - path: internal/cli/cli.go
    lines: 495-513
    hash: 6c514156b8b0affe
    anchor: 838325aaef7596f9
  - path: internal/cli/cli.go
    lines: 210-220
    hash: 6c514156b8b0affe
    anchor: 19c4e2bbe62117d7
  - path: internal/cli/commands_runs.go
    lines: 75-89
    hash: 3816c26d42f8d71f
    anchor: e2dfca91b744cb7b
  - path: internal/cli/commands_runs.go
    lines: 517-531
    hash: 3816c26d42f8d71f
    anchor: 53f6578b18f79453
  - path: docs/CLI.md
    lines: 864-879
    hash: 435a6c8d1220bbd0
    anchor: 2e285c63429eb9a5
related:
  - architecture
  - cli-interface/dispatch-flags-and-help
  - cli-interface/knowledge-lifecycle-commands
  - cli-interface/generation-and-config-cli
  - cli-interface/runs-progress-and-logs
  - cli-interface/git-hooks-sync-and-merge
  - cli-interface/ecosystem-and-diagnostics
  - knowledge-engine
  - generation-and-runtime
  - git-sync-and-hooks
  - skills-workspace-export
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:02:49Z"
scope_state:
  files: 17
  hash: 22284fcaaacc744a
---

## Dispatcher and Invocation Flow

`Main(args, stdin, stdout, stderr)` in `internal/cli/cli.go:94-143` is the process entry point for `rwiki`. It binds an interrupt-canceling context, initializes `Env` (`Stdin`, `Stdout`, `Stderr`, `Dir`, `JSON`, `JSONL`, `internal/cli/cli.go:38-47`), consumes global flags before the command name, looks up the command in the `commands` slice registered in `init()` (`internal/cli/cli.go:59-91`), strips trailing `--json` via `extractBool`, invokes `c.run`, and routes any error through `report`.

```mermaid
flowchart LR
  Args["argv + Env"] --> Main["Main (global flags)"]
  Main --> Dispatch["commands[] (29 entries)"]
  Dispatch --> Extract["extractBool --json"]
  Extract --> Handler["cmd* handler"]
  Handler --> Parse["flags.Parse / selectOutput"]
  Parse --> Engine["engine.Open / project.Discover"]
  Parse --> Obs["openRunHistory (observe.NewWorktreeStore)"]
  Parse --> Help["cmdHelp -> skills.Reference"]
  Handler --> Out["output / writeOutput (JSON or JSONL)"]
  Handler --> Err["report (Exit* + SanitizeEvent)"]
```

With no command, `Main` prints the non-hidden command list via `printUsage` and returns `ExitOK` (`internal/cli/cli.go:124-127`, `internal/cli/cli.go:145-160`). An unknown global flag or unknown command produces a `usageError` routed through `report`, preserving JSON error formatting when `--json` was already parsed (`internal/cli/cli.go:118-142`).

## Global Flags and Flag Parsing Rules

Global flags accepted before `<command>` (`internal/cli/cli.go:100-123`):

- `--json`: switches output to machine-readable JSON; also accepted after `<command>` as bare `--json` only (not `--json=false`) and stops at `--` via `extractBool` (`internal/cli/cli.go:135`, `internal/cli/cli.go:470-482`).
- `-C DIR`, `-C=DIR`, `--dir=DIR`: overrides `Env.Dir` for project discovery and relative file arguments such as `submit` inputs (`internal/cli/cli.go:105-113`, `internal/cli/commands_core.go:388-395`). Missing `-C` value is a usage error.
- `-h`, `--help`: rewrites args to `help`.
- `--version`: rewrites args to `version`.

Per-command parsing uses the custom `flags` type (`Bool`, `String`, `Int`, `List`, `internal/cli/cli.go:304-351`) and `flags.Parse` (`internal/cli/cli.go:353-427`):

- Flags may appear anywhere among positional arguments.
- `--name value` and `--name=value` are equivalent; `strings.TrimLeft(a, "-")` strips leading dashes.
- Boolean flags accept `--flag` or `--flag=true|false` via `strconv.ParseBool`.
- List flags split on commas, trim whitespace, drop empty items, and may be repeated.
- `--` terminates flag parsing; standalone `-` is preserved as a positional argument (used by `submit` for stdin).
- `-h`/`--help` returns `helpError`, which `report` prints to stdout (or emits as `{"type":"help","text":...}` in JSONL mode) with exit code `0` (`internal/cli/cli.go:175-182`, `internal/cli/cli.go:488-513`).
- Unknown flags, missing flag values, invalid integers, or out-of-bounds positional counts return `usageError` (exit `2`).

For commands supporting streaming output, `flags.outputMode` recovers `--output` even when `Parse` stops early on an error (`internal/cli/cli.go:431-453`), and `selectOutput` rejects invalid modes or conflicts between global `--json` and `--output plain|jsonl` before project discovery runs (`internal/cli/cli.go:270-289`). See `cli-interface/dispatch-flags-and-help` for deeper mechanics.

## Output Framing, Errors, and Exit Codes

Structured output is written by `writeOutput` and `outputResult` using `outputWriter`, which records the first write error and turns short writes into `io.ErrShortWrite` (`internal/cli/cli.go:229-268`). JSON mode emits a single two-space-indented document with HTML escaping disabled; JSONL mode emits unindented lines.

Exit codes are fixed constants in `internal/cli/cli.go:25-35`:

| Code | Constant | Trigger in `report` / commands |
|---|---|---|
| `0` | `ExitOK` | success, `--help`, `version`, empty invocation |
| `1` | `ExitFailure` | unmapped engine errors (`invalid_input`, `invalid_entry`, `validation_failed`, `conflict`, `internal`), rejected `submit` in JSON mode, `verify` errors, failing `doctor` checks, write failures |
| `2` | `ExitUsage` | `usageError` (bad flags, unknown command, missing/extra args, `--json` framing conflict) |
| `3` | `ExitNotInitialized` | `engine.CodeNotInitialized` (default hint `run: rwiki init`) |
| `4` | `ExitNotFound` | `engine.CodeNotFound` |
| `5` | `ExitStale` | returned directly via `exitError{ExitStale}` by `verify --strict` (`internal/cli/commands_core.go:484-488`) |
| `6` | `ExitBusy` | `engine.CodeBusy` |
| `7` | `ExitExecutor` | `engine.CodeNoExecutor`, `engine.CodeExecutor`, `engine.CodeBudget`, or executor failure reports |

`report` (`internal/cli/cli.go:174-227`) sanitizes messages through `observe.SanitizeEvent` before printing:

- In JSON mode: writes `{"error": {"code": ..., "message": ..., "hint": ...}}` to stdout, plus `rwiki: <message>` (and optional `hint: ...`) to stderr.
- In JSONL mode: writes a redacted `observe.EventRunFailed` event (`schema_version`, `sequence: 1`, `status: "failed"`, `error_code`, `message`) to stdout, plus the stderr line.
- `exitError` suppresses extra error output when a command has already emitted its structured result (for example, `submit` rejections with `--json` at `internal/cli/commands_core.go:428-431` or `verify --strict` at `internal/cli/commands_core.go:484-488`).
- After streaming begins in `runs watch` or `logs --follow`, `observerOutputError` prints the sanitized error to stderr and returns `exitError{ExitFailure}` rather than injecting a synthetic failure frame into the stream (`internal/cli/commands_runs.go:443-451`).

## Command Surface

`init()` registers 29 commands (`internal/cli/cli.go:59-91`), grouped below by responsibility. Consult the linked child entries for full per-command flag contracts.

### Core Knowledge Lifecycle (`cli-interface/knowledge-lifecycle-commands`)

| Command | Summary and key contract |
|---|---|
| `init` | `[--language TAG] [--private]`; initializes at `p.Git.Top` when not inside an existing project (`internal/cli/commands_core.go:17-54`). |
| `status` | Knowledge freshness, uncommitted drift, plan summary, hooks summary, pending events, and next steps. |
| `overview` | L1 summary and kind-grouped catalog (`--budget N`). |
| `search` | L2 BM25 search (`<query>`, `--kind`, `--path`, `--limit`, `--budget`). |
| `read` | L3 entry/section reader (`<id>[#section]`, `--section`, `--toc`, `--budget`, `--no-drift`, `--editable`; `--editable` rejects section/`--toc`/`--budget`, `internal/cli/commands_core.go:240-313`). |
| `sources` | L4 evidence state, excerpts (`--show`), git diffs (`--diff`), and `--budget`. |
| `plan` | `[--all]`; deterministic missing, stale, and drifted task plan. |
| `submit` | `<file\|->...` (4 MiB stdin cap; `-C`-relative paths), `--by`, `--curated`, `--force`, `--confirmed`, `--dry-run`, `--run`; atomic batch validation (`internal/cli/commands_core.go:368-434`). |
| `delete` | `<id>... [--force]`; removes entries (curated entries require `--force`). |
| `verify` | `[<id>...] [--strict]`; integrity errors exit `1`, staleness exits `5` only with `--strict` (`internal/cli/commands_core.go:458-490`). |

### Generation, Monitoring, Config, and Diagnostics

See `cli-interface/generation-and-config-cli`, `cli-interface/runs-progress-and-logs`, and `cli-interface/ecosystem-and-diagnostics`.

| Command | Summary and key contract |
|---|---|
| `generate` | Runs planned tasks with `--executor`, `--model`, `--reasoning-effort`, `--max-requests`, `--max-tokens`, `--only`, `--max-tasks`, `--concurrency`, `--output auto\|plain\|json\|jsonl`, `--dry-run` (`internal/cli/cli.go:70`). |
| `update` | Same execution surface as `generate` plus `--create` for missing planned entries (`internal/cli/cli.go:71`). |
| `runs` | Read-only `list`, `show`, `watch [latest\|RUN_ID]`; opens `observe.NewWorktreeStore` via `openRunHistory` instead of `engine.Open` so no transaction recovery or state writes occur (`internal/cli/commands_runs.go:75-116`, `internal/cli/commands_runs.go:403-432`). |
| `progress` | Read-only live progressive catalog/generation snapshot; `--json` attaches `catalog_order` when a catalog exists (`internal/cli/commands_runs.go:517-559`). |
| `logs` | Read-only redacted `events.jsonl` reader (`--run`, `--task`, `--worker`, `--type`, `--follow`; `internal/cli/cli.go:74`, `docs/CLI.md:887-896`). |
| `config` | `[show\|path\|init]` for per-user executor profiles, budgets, and agent CLIs (`internal/cli/cli.go:83`). |
| `explain-path` | `<path>...`; evaluates ignore-policy tiers, hard limits, and matched rules (`internal/cli/cli.go:84`). |
| `doctor` | Checks installation, git, state writability, config, executors, skills, project, store, verification, ignore rules, active runs, and hooks (`internal/cli/cli.go:85`). |
| `version` | Prints `rwiki <Version>` or `{"version": ...}`; rejects stray args (`internal/cli/commands_core.go:492-500`). |
| `help` | `[command\|topic]`; see Embedded Help below (`internal/cli/help.go:117-143`). |

### Git Integration, Sync, and Ecosystem Commands

See `cli-interface/git-hooks-sync-and-merge` and `cli-interface/ecosystem-and-diagnostics`.

| Command | Summary and key contract |
|---|---|
| `hooks` | `install\|uninstall\|status\|trigger` with `--mode lazy\|auto`, `--branches`, `--force` (`internal/cli/commands_hooks.go:42-68`). Uses `RWIKI_HOOK_ACTIVE`, `RWIKI_HOOK_DISABLE`, and `RWIKI_AUTO_DELAY` (`internal/cli/commands_hooks.go:27-39`). |
| `sync` | Subcommands `status`, `pull`, `push`, `test`, `config`, `migrate-check`, `history`, `preview`; omitting a subcommand (or passing flags directly) runs `cmdSyncOrchestrate` (`internal/cli/commands_sync.go:20-45`, `internal/cli/commands_sync.go:526-570`). `preview` isolates writes via `StoreDirOverride` and `DisablePreviewOverlay` (`internal/cli/commands_sync.go:460-490`). |
| `git` | `setup-merge [--uninstall]` and `status` for `merge=rwiki` setup and conflict inspection (`internal/cli/commands_merge.go:105-162`). |
| `merge-resolve` | Auto-resolves AI-managed conflicts, queues force regeneration, or applies a manual resolution with `--apply-path P --file F` (`internal/cli/commands_merge.go:41-103`). |
| `skills` | `install\|uninstall\|status [--agent A] [--project]` (`internal/cli/cli.go:80`). |
| `workspace` | `init\|add\|remove\|status\|search ...` for multi-repository workspaces (`internal/cli/cli.go:81`). |
| `export` | `--to DIR [--format markdown\|json]` snapshot export (`internal/cli/cli.go:82`). |

## Hidden Commands

Two entries set `hidden: true` so `printUsage` omits them, though `Main` still dispatches them directly (`internal/cli/cli.go:79`, `internal/cli/cli.go:88`, `internal/cli/cli.go:145-156`):

- `merge-driver <base> <ours> <theirs> <path>`: invoked by Git for `merge=rwiki`; delegates to `merge.RunMergeDriver` and maps non-zero results through `exitError` (`internal/cli/commands_merge.go:17-39`).
- `hook <event> [args]`: invoked by installed Git hooks; accepts `--mode` (advisory only—local Git config controls auto-updates) and `--project` flags, handles `auto-update` specially, honors `RWIKI_HOOK_DISABLE`, and swallows operational errors after best-effort logging so Git operations are not blocked (`internal/cli/commands_hooks.go:255-335`).

## Embedded Help and Topic Guides

`cmdHelp` (`internal/cli/help.go:117-143`) serves three modes:

1. No arguments (or `-h`/`--help`): prints `printUsage` plus the topic list `entry`, `retrieval`, `evidence`, `maintenance`, `generation`.
2. Topic name: looks up `helpTopics` (`internal/cli/help.go:11-21`) mapping `entry` → `entry-format`, `retrieval` → `retrieval`, `evidence` → `evidence`, `maintenance` → `maintenance`, `generation` → `generation`, and writes `skills.Reference(ref)` directly to stdout.
3. Command name: dispatches `c.run(ctx, env, []string{"--help"})`, causing `flags.helpErr` to combine the command's registry line, optional `commandDetails` prose, sorted flag help, and `--json` (`internal/cli/cli.go:495-513`).

## Stability Guarantees and Deliberate Omissions

- The `Exit*` constants (`0`–`7`), JSON error object keys (`code`, `message`, `hint`), and JSONL `EventRunFailed` framing form the stable CLI contract (`internal/cli/cli.go:25-35`, `internal/cli/cli.go:210-220`).
- Read-only observability commands (`runs`, `progress`, `logs`) never call `engine.Open`, never trigger transaction recovery, and never invoke an executor (`internal/cli/commands_runs.go:75-89`, `internal/cli/commands_runs.go:517-531`).
- RepoWiki intentionally omits standalone `diff` (handled by `sources --diff`), `lint` (handled by `verify --strict`), `import` (handled by batch `submit`), and any daemon/persistent-index command (`docs/CLI.md:864-879`).
