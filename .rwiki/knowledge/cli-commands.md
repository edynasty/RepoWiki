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
  - path: internal/cli/cli.go
    lines: 59-91
    hash: 6c514156b8b0affe
    anchor: 7ebe40a639d20f04
  - path: internal/cli/cli.go
    lines: 93-143
    hash: 6c514156b8b0affe
    anchor: adf3aedd21176a5a
  - path: internal/cli/cli.go
    lines: 325-351
    hash: 6c514156b8b0affe
    anchor: f7cc5856e8440a81
  - path: internal/cli/cli.go
    lines: 353-427
    hash: 6c514156b8b0affe
    anchor: 815934de9cf2ef3f
  - path: internal/cli/commands_core.go
    lines: 383-384
    hash: ab433d1fc8edbf8b
    anchor: f5e3befdfaf84f36
  - path: internal/cli/cli.go
    lines: "493"
    hash: 6c514156b8b0affe
    anchor: 3f6e003e1fceb858
  - path: internal/cli/cli.go
    lines: 170-227
    hash: 6c514156b8b0affe
    anchor: 7a4c5e2b7b740799
  - path: internal/cli/cli.go
    lines: 431-453
    hash: 6c514156b8b0affe
    anchor: 2f30c43ea8f6541f
  - path: internal/cli/cli.go
    lines: 292-306
    hash: 6c514156b8b0affe
    anchor: 6f4be5280975eb04
  - path: internal/cli/cli.go
    lines: 229-267
    hash: 6c514156b8b0affe
    anchor: 873a3cceed8a8c4d
  - path: docs/CLI.md
    lines: 74-108
    hash: 435a6c8d1220bbd0
    anchor: c01ec5342c532c3b
  - path: internal/cli/commands_core.go
    lines: 17-54
    hash: ab433d1fc8edbf8b
    anchor: e7f24220e832e2d4
  - path: internal/cli/commands_plan.go
    lines: 79-89
    hash: a3e423a86ba9b377
    anchor: e1f02e4aaf3bd6f3
  - path: internal/cli/commands_hooks.go
    lines: 241-258
    hash: 2980891cf37bc931
    anchor: fdcac92377948301
  - path: internal/cli/commands_plan.go
    lines: 23-77
    hash: a3e423a86ba9b377
    anchor: addf6b1401d97b7c
  - path: internal/cli/commands_plan.go
    lines: 17-21
    hash: a3e423a86ba9b377
    anchor: ed66c8d0515a7de3
  - path: internal/cli/commands_core.go
    lines: 368-434
    hash: ab433d1fc8edbf8b
    anchor: 876a366b5b5d9825
  - path: internal/cli/commands_doctor.go
    lines: 291-337
    hash: dda7f40c5abb7f87
    anchor: cf041b1b7c838187
  - path: internal/cli/commands_generate.go
    lines: 34-86
    hash: 884ced665ec308f6
    anchor: dfa45c00c3693878
  - path: internal/cli/commands_generate.go
    lines: 740-767
    hash: 884ced665ec308f6
    anchor: 6091578e19e76d1e
  - path: internal/cli/commands_generate.go
    lines: 94-106
    hash: 884ced665ec308f6
    anchor: 6d8fd3520e2616fc
  - path: internal/cli/commands_generate.go
    lines: 108-124
    hash: 884ced665ec308f6
    anchor: 388a95400b71bf95
  - path: internal/cli/commands_generate.go
    lines: 150-163
    hash: 884ced665ec308f6
    anchor: eca17c0f915e3959
  - path: internal/cli/commands_generate.go
    lines: 260-273
    hash: 884ced665ec308f6
    anchor: 67bd68b7079270cf
  - path: internal/cli/commands_generate.go
    lines: 354-411
    hash: 884ced665ec308f6
    anchor: f69b513945711a10
  - path: internal/cli/commands_generate.go
    lines: 413-452
    hash: 884ced665ec308f6
    anchor: d3c991f10eee87e8
  - path: internal/cli/commands_generate.go
    lines: 549-625
    hash: 884ced665ec308f6
    anchor: e277696113544d3a
  - path: internal/cli/commands_runs.go
    lines: 92-112
    hash: 3816c26d42f8d71f
    anchor: 8dc73e1ede65be3e
  - path: internal/cli/commands_runs.go
    lines: 516-539
    hash: 3816c26d42f8d71f
    anchor: 8361a8e85ff9efe7
  - path: internal/cli/commands_hooks.go
    lines: 42-110
    hash: 2980891cf37bc931
    anchor: 7f14b0c188bbaf0d
  - path: internal/cli/commands_hooks.go
    lines: 111-189
    hash: 2980891cf37bc931
    anchor: 0c640d7faefdbb9b
  - path: internal/cli/commands_hooks.go
    lines: 191-238
    hash: 2980891cf37bc931
    anchor: e717ad0343de4e91
  - path: internal/cli/commands_hooks.go
    lines: 418-483
    hash: 2980891cf37bc931
    anchor: 70011570ee07f1c7
  - path: internal/cli/commands_hooks.go
    lines: 510-591
    hash: 2980891cf37bc931
    anchor: 03065f7acbaefecb
  - path: internal/cli/commands_hooks.go
    lines: 593-668
    hash: 2980891cf37bc931
    anchor: 0ec87b7890089714
  - path: internal/cli/commands_hooks.go
    lines: 670-756
    hash: 2980891cf37bc931
    anchor: 92727df885dadefd
  - path: internal/cli/commands_hooks.go
    lines: 760-828
    hash: 2980891cf37bc931
    anchor: 1588ae4cb636a086
  - path: internal/cli/commands_hooks.go
    lines: 263-345
    hash: 2980891cf37bc931
    anchor: 812ac3138001f378
  - path: internal/cli/commands_skills.go
    lines: 15-51
    hash: 8d00b2b689b1a2d5
    anchor: 81891a3830f6ec8a
  - path: internal/cli/commands_workspace.go
    lines: 23-94
    hash: 68b1b9b67634a302
    anchor: 58bed2f42b45e689
  - path: internal/cli/commands_doctor.go
    lines: 69-103
    hash: dda7f40c5abb7f87
    anchor: 68321b9951f5896d
  - path: internal/cli/commands_doctor.go
    lines: 25-59
    hash: dda7f40c5abb7f87
    anchor: 3900e083a73a1a1a
  - path: internal/cli/commands_core.go
    lines: 492-500
    hash: ab433d1fc8edbf8b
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
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:00:46Z"
scope_state:
  files: 18
  hash: e976f048fa4d9cdb
---

## Entry point & command table

`cmd/rwiki/main.go:1-12` is the whole binary: it calls `cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)` and exits with its return code. All behavior lives in `internal/cli`, dispatched through the table built in `init` (`internal/cli/cli.go:59-91`): `init status overview search read sources plan submit delete verify generate update runs progress logs hooks sync git merge-resolve skills workspace export config explain-path doctor version help`, plus the hidden `hook` (invoked by installed git hooks) and hidden `merge-driver` (invoked by git for `merge=rwiki`).

`Main` (`internal/cli/cli.go:93-143`) reads only global flags before the command name — `--json`, `-C DIR` / `-C=DIR` / `--dir=DIR` (`env.Dir`, like `git -C`), `-h`/`--help`, `--version` (`:104-126`); an unknown global flag is a usage error routed through the same formatter as commands. `--json` is also accepted anywhere after the command via `extractBool` (`:134-136`). No command prints the command list and exits 0.

Per-command flags are parsed by the custom `flags` type: accessors `Bool`/`String`/`Int`/`List` (`internal/cli/cli.go:325-351`) and `Parse` (`internal/cli/cli.go:353-427`), which accepts flags anywhere among positionals, `--name value` ≡ `--name=value`, comma-split repeatable lists, `--` to end parsing, and `-` as a positional (`submit` reads stdin, `internal/cli/commands_core.go:383-384`). `-h`/`--help` returns a `helpError` that `report` prints to stdout and exits 0 (`internal/cli/cli.go:493`, `internal/cli/cli.go:170-227`). `f.outputMode(args, ...)` resolves the `--output auto|plain|json|jsonl` selector for run commands (`internal/cli/cli.go:431-453`).

## Output & error contract

- Human output (default) goes to stdout; `--json` emits one two-space-indented JSON document per invocation via `output`/`writeJSON` (`internal/cli/cli.go:292-306`) and `writeOutput` (`internal/cli/cli.go:229-267`), optional keys omitted when empty.
- Errors in JSON mode emit `{"error":{"code","message","hint"}}` on stdout **and** the message/hint on stderr; in JSONL mode they emit a single `run.failed`-shaped event. `report` (`internal/cli/cli.go:170-227`) maps engine codes to exit codes: `not_initialized`→3, `not_found`→4, `busy`→6, `no_executor`/`executor_failed`/`budget_exhausted`→7, `usage`→2, everything else 1. Commands can override via `exitError{code}` (`:170-172`).
- `report` also sanitizes messages through `observe.SanitizeEvent`, so secret-looking values never reach output.

Exit constants and their meanings are the CLI contract documented in `docs/CLI.md:74-108`; stable error codes (`not_initialized`, `conflict`, `busy`, `internal`, …) come from `internal/engine` and are listed in `docs/CLI.md`.

## Core knowledge commands

These open an engine via `openEngine` (project discovery + `.rwiki/config.yaml` requirement) and dispatch into `internal/engine`:

- **init** (`internal/cli/commands_core.go:17-54`): `--language`, `--private` (adds `.rwiki/` to `.git/info/exclude`); initialises at the git work-tree top unless already inside a project.
- **status** (`:56-113`): freshness counts, plan summary, uncommitted changes making entries stale, hook/pending-event lines (`addStatusExtras`, `internal/cli/commands_plan.go:79-89`; `statusHooks`, `internal/cli/commands_hooks.go:241-258`).
- **overview / search / read / sources** (`:140-181`, `:190-238`, `:240-313`, `:315-366`): the L1–L4 progressive-load levels, each with `--budget N` in estimated tokens (defaults 1500/2000/4000, `-1` unlimited; over-budget content is truncated with a `rerun with --budget -1` note, `:361-363`). `read <id>#section`, `--toc`, `--section`, `--no-drift`, and `--editable` (whole entry file, never combined with section/toc/budget, `:255-257`). `sources` shows state per ref (`fresh|changed|missing|moved`) plus `--show`/`--diff` excerpts.
- **plan** (`internal/cli/commands_plan.go:23-77`): lists create/refresh/extend/extend-scope tasks with changed files; `--all` includes curated refreshes (never auto-executed). Wraps `*plan.Result` in `planCommandOutput` (`internal/cli/commands_plan.go:17-21`) with optional `has_progressive_catalog` and `catalog_drift` fields; when a complete saved progressive catalog exists, it calls `generate.DetectCatalogDrift` and prints a drift line recommending `rwiki update --create --progressive-catalog --evolve-catalog`. This is the briefs command agents consume before writing entries.
- **submit** (`internal/cli/commands_core.go:368-434`): one or more files or `-` (stdin, capped 4 MiB); `--by WHO` (default `agent`), `--curated`, `--force`, `--confirmed` (admit `basis: confirmed`), `--dry-run`, `--run ID`. Relative paths resolve against `-C`. On rejection it prints the result document (per-entry issues), then fails via `exitError{ExitFailure}` in JSON mode (`:429-432`).
- **delete / verify** (`:436-456`, `:458-490`): `delete` takes ids plus `--force` for curated entries; `verify` reports issues, `--strict` exits 5 on stale, exits 1 on errors (CI-friendly).
- **explain-path** (`internal/cli/commands_doctor.go:291-337`): per-path ALLOW/DENY verdict with the matched ignore rule (pattern, source, tier, base dir), git-tracked marker, and hard-limit flags; single path emits a bare object, multiple emit `{"paths":[...]}`.

## Generation commands (run / update)

`generate` and `update` share `runFlags` + `addRunFlags` (`internal/cli/commands_generate.go:34-86`): executor profiles (`--executor <profile|codex|agent:<name>|model>`, `--model`, `--reasoning-effort`), budgets (`--max-requests`, `--max-tokens`), task selection (`--only`, `--max-tasks`, `--concurrency` default 2), scheduling (`--strategy prefix-affinity|module-group|independent`, `--overview-first`, `--progressive-catalog`, `--catalog-depth` default 3, `--replan-catalog`, `--evolve-catalog`, `--no-evolve-catalog`), caps (`--context-tokens`, `--max-read-lines`, `--max-tool-bytes`), custom instructions (`--prompt`, `--prompt-file`, mutually exclusive and capped at `maxCustomPromptBytes` = 16 KiB via `resolveCustomPrompt`, `internal/cli/commands_generate.go:740-767`), and `--dry-run`/`--output`. `update` restricts actions to refresh+extend, plus create when `--create` or `--evolve-catalog` is set (`internal/cli/commands_generate.go:94-106`); both funnel through `parseRun` → `runTasks` (`internal/cli/commands_generate.go:108-124`, `:126-293`).

`runTasks` loads `merge.ForceRegenerateIDs(eng.P.StateDir())` when `op == "update"` and `rf.only` is empty, passing `EvolveCatalog`, `NoEvolveCatalog`, and `ForceIDs` into `generate.Options` (`internal/cli/commands_generate.go:150-163`), then dispatches into `internal/generate` (`generate.Run`) with an `internal/observe` Bus+Monitor for live output: mode `auto` = TTY dashboard / plain when piped; `jsonl` streams events to stdout; progress lines otherwise go to stderr while the final report (and `--json`) goes to stdout (`:219-234`). On non-dry runs it clears completed (`StatusPublished`/`StatusUnchanged`) task IDs via `merge.RemoveForceRegenerate` and calls `wikisync.RefreshManifest` when `rep.Published > 0` (`internal/cli/commands_generate.go:260-273`). Key error paths:
- `generate.ErrRunActive` → `busy` (exit 6) with a hint that rerunning resumes the interrupted run (`:253-256`).
- `rep.Stopped == "budget exhausted"`, `Failed>0`, or `Rejected>0` → exit 7 (`rep.Stopped == "interrupted"` exits 1, `:282-291`).
- No executor configured **and** nothing to do: a plain `update` on a current project succeeds by probing a dry run; explicit `--executor/--model/--reasoning-effort` still validate and can fail (`:174-192`, `:236-243`).

Executor selection is `resolveProfileWithOverrides` (`internal/cli/commands_generate.go:354-411`): named profile from user config → built-in `codex` recommendation → `agent:<name>` preset (`generate.AgentNames`) → legacy `model`, also validating non-negative `--context-tokens`/`--max-read-lines`/`--max-tool-bytes` overrides (`:377-394`); unresolvable selection is `no_executor` (exit 7) with a hint listing configured profiles and agent presets. `buildExecutor` (`internal/cli/commands_generate.go:413-452`) produces either `generate.ModelExecutor` (Direct API, budget meter via `llm.NewMeter`) or `generate.AgentExecutor` (external coding CLI, with work-tree fingerprint guard so a run that mutates the tree fails as `executor_failed` and carrying `ContextTokens`/`MaxReadLines`/`MaxToolBytes` onto the executor).

`config` (`internal/cli/commands_generate.go:549-625`): `show` (default) / `path` / `init`; `init` refuses an existing file with `conflict`. Output shows default executor, named profiles, legacy model block (API key never printed — only `apiKeySet`), budget, and available agent presets.

## Run history & observation (read-only)

`runs` dispatches subcommands `list|show|watch` (`internal/cli/commands_runs.go:92-112`) against `internal/observe` history in the project's state dir:
- `runs list [--limit N]` prints a table: run id, status, op, executor, published/planned, cache-hit rate, duration; JSON emits `{active, runs:[meta]}` (`:114-164`).
- `runs show [latest|RUN_ID]` re-renders the run report plus per-worker request/cache/tool breakdowns and event-log diagnostics (corrupt lines, missing events, terminal-event check) (`:166-253`).
- `runs watch` tails a live run with `--output auto|plain|jsonl` (`--output json` is rejected, `--json` implies jsonl) and `--interval` 1–60000 ms (`:255-298`).
- `logs [--run ID] [--task ID] [--worker W] [--type PREFIX] [--follow] [--limit N]` filters redacted events; `--follow` (or `--json --follow`) switches the stream to JSONL, `--limit N` keeps only the last N of a window before following (`:300-373`).
- `progress` (`internal/cli/commands_runs.go:516-539`) is a live progressive-catalog/generation snapshot.

## Hooks, sync, skills, workspace, doctor

- **hooks** (`internal/cli/commands_hooks.go:42-110`, `internal/cli/commands_hooks.go:111-189`, `internal/cli/commands_hooks.go:191-238`): `install|uninstall|status|trigger [--mode lazy|auto] [--branches B] [--force]` (`--mode`, `--branches`, and `--force` apply to `install` only; `--branches` parses comma-separated names or globs via `hooks.ParseBranches`, empty clears the filter). Needs a git repository, else `invalid_input` with a hint. Auto mode requires a `default_executor` in user config and spawns detached `rwiki hook auto-update` runs (`spawnAutoWithDelay`, `internal/cli/commands_hooks.go:418-483`) after commits/merges/checkouts/rebases, augmenting `PATH` (`augmentEnvPath`) with existing user and Homebrew bin directories so GUI Git clients find agent CLIs; `autoUpdate` / `runAutoOnce` (`internal/cli/commands_hooks.go:510-591`, `internal/cli/commands_hooks.go:593-668`) prune leftover detached worktrees under `<StateDir>/auto-worktrees`, coalesce up to 5 rounds (stopping when `res.Error != ""` or `j.LastSeq() == lastSeen`, while retrying newer events after task-level failures), wait on `generate.ErrRunActive`, forward the latest pending event as `triggerEv`, and record `hooks.AutoResult` (trigger event, head, branch, executor, model, duration, and failed tasks). Each attempt runs `runAutoAttempt` (`internal/cli/commands_hooks.go:670-756`) via `openAutoEngineForCommit` (`internal/cli/commands_hooks.go:760-828`, wrapped by `openAutoEngine`), which pins a temporary detached git worktree to `triggerEv.Head` when available (falling back to current `HEAD`, or the main worktree if `HEAD` is unborn or worktree creation fails) with `StateDirOverride`/`StoreDirOverride`/`CacheKeyRoot`/`BranchOverride` targeting the canonical project so concurrent edits or branch switches cannot cause `agent_tree_modified` failures or hijack an in-flight update. `runAutoAttempt` skips cleanly when `manifest.json` already tracks a descendant commit (and `forceIDs` is empty), enables `ProgressiveCatalog` and `EvolveCatalog` (with `CreateOnlyEvolved: true` and `plan.ActionCreate` when `syncCfg.AutoEvolve` is set) if a complete matching-language catalog exists, passes `merge.ForceRegenerateIDs`, and on clean success clears completed `forceIDs`, refreshes the sync manifest, and runs `wikisync.Push` when `syncCfg.Role == wikisync.RolePublisher`, `syncCfg.AutoPush`, `syncCfg.Mode != wikisync.ModeLocal`, the branch matches `syncCfg.HookBranches`, and mode is `ModeGitBranch` or (`ModeInRepo && AutoCommitInRepo`). Lazy mode only records events to `hooks.Journal` (pending count surfaced in `status`/`hooks status`). `trigger` requires `hooks.AutoUpdateConfigured` and a `default_executor`, records a `manual-trigger` event, and starts a detached updater with a `500ms` delay override if none is running; JSON responses include `autoRunning`, `autoUpdateConfigured`, `stateDir`, `events`, `autoHistory`, and `logTail` (and `branches` on `install`/`uninstall`/`status`). Shared or foreign hooks directories produce `conflict` with `--force` or `rwiki hook <event>` alternatives (`:96-110`). The installed hook runs the hidden `hook <event>` command (`cmdHookEvent`, `internal/cli/commands_hooks.go:263-345`), which enforces branch filtering (`hooks.ConfiguredBranches`/`hooks.MatchBranch`), skips `post-commit` events where `repo.CommitOnlyTouchesWiki` is true, records `SourceTree` via `repo.SourceTreeHash`, and must stay fast, silent, and never fail the git operation.
- **sync / git / merge-resolve / merge-driver** (registered in `internal/cli/cli.go:59-91`): `sync [status|pull|push|test|config|migrate-check|history|preview] [--dry-run]` (`cmdSync`), `git setup-merge|status [--uninstall]` (`cmdGit`), `merge-resolve [--apply-path P --file F]` (`cmdMergeResolve`), and hidden `merge-driver <base> <ours> <theirs> <path>` (`cmdMergeDriver`, run by git for `merge=rwiki`).
- **skills** (`internal/cli/commands_skills.go:15-51`): `install|uninstall|status` of the RepoWiki skill for coding agents; `--agent auto|all|claude,codex,opencode,omp,cursor,agy,gemini`, `--project`, `--force`. Conflicts are reported inside the result document's `error` key with non-zero exit, not as thrown errors.
- **workspace** (`internal/cli/commands_workspace.go:23-94`): `init|add|remove|status|search` over a `.rwiki/workspace`-style file (`workspace.Workspace`); `init` scans N levels (default `--depth 2`) for git repos, errors `conflict` if already a workspace, and `--knowledge` also initialises a root-level project whose entries may cite any member.
- **doctor** (`internal/cli/commands_doctor.go:69-103`): emits a `check` list (area/status ok|warn|fail|info/detail/hint): version+arch, git availability, `RWIKI_HOME` writability, user-config/executor state; exit reflects findings.
- **export** (`internal/cli/commands_doctor.go:25-59`): `--to DIR` (required), `--format markdown|json`, `--force`; a non-empty target dir that is not a previous export is `conflict`.

## Pitfalls

- Flags are only parsed where a command calls `f.Parse`; a stray positional on `version` is a usage error, not ignored (`internal/cli/commands_core.go:492-500`).
- `--json=false` is not supported anywhere; `--json` after the command is accepted as a bare flag only.
- In `runs watch`, passing `--output json` is a usage error, and `--json` silently downgrades to jsonl streaming.
- `submit` in JSON mode returns the printed result document **and** exit code 1 on rejection — consumers must check the exit code, not the presence of JSON.
- Generation exit code 7 covers three distinct causes (`no_executor`, `executor_failed`, `budget_exhausted`); the run report's `Stopped` field and `runs show` distinguish them.

```mermaid
flowchart LR
  args["rwiki [--json] [-C DIR] <cmd>"] --> main["cli.Main\ninternal/cli/cli.go:94"]
  main --> core["core commands\ninit/status/overview/search/read/\nsources/plan/submit/delete/verify/\nexplain-path"]
  main --> gen["generate / update\ninternal/cli/commands_generate.go"]
  main --> obs["runs / progress / logs"]
  main --> hook["hooks / sync / git / merge-resolve /\nskills / workspace / doctor / config / export"]
  core --> eng["internal/engine"]
  eng --> store["internal/store + knowledge"]
  gen --> g["internal/generate\nExecutor + observe.Bus"]
  g --> store
  obs --> o["internal/observe\nrun history, event logs"]
  hook --> h["internal/hooks\nJournal + git hooks"]
```
