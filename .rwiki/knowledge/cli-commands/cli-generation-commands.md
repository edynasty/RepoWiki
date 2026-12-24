---
schema: 1
id: cli-commands/cli-generation-commands
kind: workflow
title: Generation & Plan Command Flows
summary: 'Walks through rwiki generate / update / plan: how runFlags feed executor resolution (model vs agent profiles), token/request budgets via internal/llm, the JSONL progress stream, and exit codes including ExitExecutor on budget exhaustion. Read before changing run flags, executor precedence, or CLI exit-code semantics.'
tags:
  - cli
  - generate
  - update
  - plan
  - executor
  - budget
  - jsonl
  - exit-codes
scope:
  - /internal/cli/
sources:
  - path: internal/cli/commands_generate.go
    lines: 88-92
    hash: 884ced665ec308f6
    anchor: 603f1d24d77f29fa
  - path: internal/cli/commands_generate.go
    lines: 94-106
    hash: 884ced665ec308f6
    anchor: 6d8fd3520e2616fc
  - path: internal/cli/commands_generate.go
    lines: 55-86
    hash: 884ced665ec308f6
    anchor: 0f7ced81cfcef89d
  - path: internal/cli/commands_generate.go
    lines: 34-51
    hash: 884ced665ec308f6
    anchor: 07894fca25bfc55a
  - path: internal/cli/commands_generate.go
    lines: 108-124
    hash: 884ced665ec308f6
    anchor: 388a95400b71bf95
  - path: internal/cli/commands_generate.go
    lines: 98-105
    hash: 884ced665ec308f6
    anchor: cf319d7e11c42e5f
  - path: internal/cli/commands_generate.go
    lines: 126-293
    hash: 884ced665ec308f6
    anchor: 7148614b05ac611a
  - path: internal/cli/commands_generate.go
    lines: 127-134
    hash: 884ced665ec308f6
    anchor: cbb942f8f059bf27
  - path: internal/cli/commands_generate.go
    lines: 740-767
    hash: 884ced665ec308f6
    anchor: 6091578e19e76d1e
  - path: internal/cli/commands_generate.go
    lines: "53"
    hash: 884ced665ec308f6
    anchor: 57957d0b22bee5b9
  - path: internal/cli/commands_generate.go
    lines: 150-153
    hash: 884ced665ec308f6
    anchor: 3c774f31f0dd8a8e
  - path: internal/cli/commands_generate.go
    lines: 135-170
    hash: 884ced665ec308f6
    anchor: 12a0cc6398fd6d82
  - path: internal/cli/commands_generate.go
    lines: 173-218
    hash: 884ced665ec308f6
    anchor: 883737a7d2bb2f78
  - path: internal/cli/commands_generate.go
    lines: 175-192
    hash: 884ced665ec308f6
    anchor: 050a9524e09fde41
  - path: internal/cli/commands_generate.go
    lines: 194-218
    hash: 884ced665ec308f6
    anchor: e58d4c1ff3e81b27
  - path: internal/cli/commands_generate.go
    lines: 219-234
    hash: 884ced665ec308f6
    anchor: 862f860a6584b26d
  - path: internal/cli/commands_generate.go
    lines: 235-242
    hash: 884ced665ec308f6
    anchor: 904608ef75b9c8d4
  - path: internal/cli/commands_generate.go
    lines: 243-244
    hash: 884ced665ec308f6
    anchor: 1d5a291fe07e0e5b
  - path: internal/cli/commands_generate.go
    lines: 246-256
    hash: 884ced665ec308f6
    anchor: 37b373fadfed4335
  - path: internal/cli/commands_generate.go
    lines: 260-273
    hash: 884ced665ec308f6
    anchor: 67bd68b7079270cf
  - path: internal/cli/commands_generate.go
    lines: 274-281
    hash: 884ced665ec308f6
    anchor: 3291288b610e56e0
  - path: internal/cli/commands_generate.go
    lines: 348-411
    hash: 884ced665ec308f6
    anchor: dde517665725e378
  - path: internal/cli/commands_generate.go
    lines: 354-370
    hash: 884ced665ec308f6
    anchor: eb3b96301e165ca2
  - path: docs/CLI.md
    lines: 452-457
    hash: 435a6c8d1220bbd0
    anchor: d7822effa38736f5
  - path: internal/cli/commands_generate.go
    lines: 377-409
    hash: 884ced665ec308f6
    anchor: ff7250aa1e708409
  - path: internal/cli/commands_generate.go
    lines: 413-452
    hash: 884ced665ec308f6
    anchor: d3c991f10eee87e8
  - path: internal/cli/commands_generate.go
    lines: 330-346
    hash: 884ced665ec308f6
    anchor: a71f41cb7263614c
  - path: internal/cli/commands_generate.go
    lines: 26-30
    hash: 884ced665ec308f6
    anchor: 2cdb0a38109aaa96
  - path: docs/CLI.md
    lines: 190-208
    hash: 435a6c8d1220bbd0
    anchor: 2e9490fada1ba171
  - path: docs/CLI.md
    lines: 482-494
    hash: 435a6c8d1220bbd0
    anchor: 60f028a09207e52a
  - path: internal/cli/commands_generate.go
    lines: 55-60
    hash: 884ced665ec308f6
    anchor: a04733eeb92b0597
  - path: internal/cli/commands_generate.go
    lines: 295-328
    hash: 884ced665ec308f6
    anchor: 1a7dad05ee8aea81
  - path: internal/cli/commands_generate.go
    lines: 454-547
    hash: 884ced665ec308f6
    anchor: f5e6bf766c540ec0
  - path: internal/cli/cli.go
    lines: 73-75
    hash: 6c514156b8b0affe
    anchor: cf46acd2e5c90142
  - path: docs/CLI.md
    lines: 883-893
    hash: 435a6c8d1220bbd0
    anchor: 166cf278a3083e14
  - path: internal/cli/commands_generate.go
    lines: 282-292
    hash: 884ced665ec308f6
    anchor: 21dc389e20c35e12
  - path: internal/cli/cli.go
    lines: 27-34
    hash: 6c514156b8b0affe
    anchor: b0bf9c2184d72e10
  - path: docs/CLI.md
    lines: 78-93
    hash: 435a6c8d1220bbd0
    anchor: 449485619d7b2e6e
  - path: internal/cli/commands_generate.go
    lines: 275-278
    hash: 884ced665ec308f6
    anchor: 89b1599fcf70ffcb
  - path: internal/cli/commands_plan.go
    lines: 23-77
    hash: a3e423a86ba9b377
    anchor: addf6b1401d97b7c
  - path: internal/cli/commands_plan.go
    lines: 17-21
    hash: a3e423a86ba9b377
    anchor: ed66c8d0515a7de3
  - path: internal/cli/commands_plan.go
    lines: 38-48
    hash: a3e423a86ba9b377
    anchor: 69860353f88164a2
  - path: internal/cli/commands_plan.go
    lines: 66-69
    hash: a3e423a86ba9b377
    anchor: 7609e1dca4f84e42
  - path: internal/cli/commands_plan.go
    lines: "25"
    hash: a3e423a86ba9b377
    anchor: 460c6ae2ad5ad895
  - path: internal/cli/commands_core.go
    lines: 367-430
    hash: ab433d1fc8edbf8b
    anchor: 43ecd4d4803588f8
  - path: internal/cli/commands_plan.go
    lines: 81-89
    hash: a3e423a86ba9b377
    anchor: 05af6c23c8705da4
  - path: internal/cli/commands_generate.go
    lines: 348-409
    hash: 884ced665ec308f6
    anchor: 58456f851f0228e5
  - path: docs/CLI.md
    lines: 458-466
    hash: 435a6c8d1220bbd0
    anchor: 6d1789b78b8ee8fe
  - path: docs/CLI.md
    lines: 506-519
    hash: 435a6c8d1220bbd0
    anchor: 9c9bd3eff8c11a8a
related:
  - modules/generate
  - modules/llm
  - modules/merge
  - modules/observe
  - modules/plan
  - modules/sync
  - modules/userconfig
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:12:52Z"
scope_state:
  files: 17
  hash: 22284fcaaacc744a
---

## Responsibility

`rwiki generate`, `rwiki update` and `rwiki plan` are the commands that turn the knowledge plan into published entries. `generate` runs every planned task, `update` only `refresh`/`extend` (plus `create` with `--create` or `--evolve-catalog`), and `plan` is a deterministic read-only preview that calls no executor. All generation logic lives in `internal/generate`; this entry covers the CLI surface in `internal/cli` and the hand-offs into `internal/generate`, `internal/llm` and `internal/observe`.

## Command entry points

- `cmdGenerate` (`internal/cli/commands_generate.go:88-92`) and `cmdUpdate` (`internal/cli/commands_generate.go:94-106`) register the shared flag set via `addRunFlags` (`internal/cli/commands_generate.go:55-86`): `--executor`, `--model`, `--reasoning-effort`, `--max-requests`, `--max-tokens`, `--only`, `--max-tasks`, `--concurrency`, `--output auto|plain|json|jsonl`, `--strategy`, `--dry-run`, `--overview-first`, `--progressive-catalog`, `--catalog-depth`, `--replan-catalog`, `--evolve-catalog`, `--no-evolve-catalog`, `--context-tokens`, `--max-read-lines`, `--max-tool-bytes`, `--prompt`, `--prompt-file`. Parsed values land in `runFlags` (`internal/cli/commands_generate.go:34-51`); its zero value inherits all settings.
- Both funnel into `parseRun` (`internal/cli/commands_generate.go:108-124`), which picks the output mode, applies the per-command action filter (`update` restricts to `refresh`/`extend`, adding `plan.ActionCreate` when `--create` or `--evolve-catalog` is set, `internal/cli/commands_generate.go:98-105`), and calls `runTasks`.

## The run pipeline (runTasks)

Ordered steps in `runTasks` (`internal/cli/commands_generate.go:126-293`):

1. Open the engine and require an initialised project (`internal/cli/commands_generate.go:127-134`).
2. Load user config; validate `--strategy`; resolve any `--prompt` or `--prompt-file` via `resolveCustomPrompt` (`internal/cli/commands_generate.go:740-767`, mutually exclusive after trimming, rejecting directories and inputs over `maxCustomPromptBytes` = 16 KiB at `internal/cli/commands_generate.go:53`); when `op == "update"` and `--only` is empty, load `forceIDs` via `merge.ForceRegenerateIDs(eng.P.StateDir())` (`internal/cli/commands_generate.go:150-153`); build `generate.Options` from the flags (populating `EvolveCatalog`, `NoEvolveCatalog`, `ForceIDs`, and `CustomPrompt`); default concurrency to the config value, else 2 (`internal/cli/commands_generate.go:135-170`).
3. Unless `--dry-run`, build an executor via `buildExecutor` (`internal/cli/commands_generate.go:173-218`). Special case: if no executor is resolvable and no `--executor`/`--model`/`--reasoning-effort` was passed, a dry-run pass checks whether the plan is empty; "nothing to do" then succeeds without an executor, otherwise the `no_executor` error surfaces (`internal/cli/commands_generate.go:175-192`).
4. The executor's resolved limits are copied into the options (`o.ContextTokens`, `MaxReadLines`, `MaxToolBytes`, price route) via a type switch over `*generate.ModelExecutor` and `*generate.AgentExecutor` (`internal/cli/commands_generate.go:194-218`).
5. An `observe.Bus` plus `observe.Monitor` are wired to the executor's meter for live output; in `--output jsonl` the monitor writes to stdout, otherwise stderr (`internal/cli/commands_generate.go:219-234`).
6. On `--dry-run` with explicit overrides, `resolveProfileWithOverrides` still runs so unsupported parameters fail before any quota is spent (`internal/cli/commands_generate.go:235-242`).
7. A journal sequence is read, then `generate.Run` executes the plan (`internal/cli/commands_generate.go:243-244`).
8. The bus is drained; a `generate.ErrRunActive` becomes a `busy` engine error describing the active run (`internal/cli/commands_generate.go:246-256`).
9. When `!rep.DryRun && (rep.Published > 0 || rep.Unchanged > 0)`, clear `generate.StatusPublished` and `generate.StatusUnchanged` task IDs from the force-regenerate queue via `merge.RemoveForceRegenerate(eng.P.StateDir(), doneIDs)` and, if `rep.Published > 0`, refresh the sync manifest via `wikisync.RefreshManifest(ctx, eng)`; errors from both calls are ignored (`internal/cli/commands_generate.go:260-273`).
10. On success, the run is recorded via `markRunComplete` (feeds `rwiki runs`), then `renderRunOutput` prints the report (`internal/cli/commands_generate.go:274-281`).

## Executor selection: model vs agent

`resolveProfileWithOverrides` (`internal/cli/commands_generate.go:348-411`) freezes the precedence: CLI flags (`--model`, `--reasoning-effort`) > env overrides (`RWIKI_LLM_*`, Direct API only, never applied to agent CLIs) > selected executor profile > global `default_executor`/legacy `model:` block > built-in `codex` recommendation or agent native default. `--executor` accepts named config profiles, `codex`, `agent:<name>` (presets in `generate.AgentNames`), or legacy `model`; unknown executor names fail with a usage error listing the known options, while no executor chosen yields `no_executor` (`internal/cli/commands_generate.go:354-370`, `docs/CLI.md:452-457`). Negative `--context-tokens`/`--max-read-lines`/`--max-tool-bytes` are usage errors; agent-type profiles additionally pass `validateAgent` (`internal/cli/commands_generate.go:377-409`).

`buildExecutor` (`internal/cli/commands_generate.go:413-452`) then branches on profile type: `type: api` constructs `generate.NewModelExecutorFromProfile` with an `llm.NewMeter(budgetFrom(...))`; `type: agent` builds an agent spec via `generate.BuildAgentSpecE` and `generate.NewAgentExecutor` with the worktree fingerprint and API key env vars. Both get a shared `llm.Meter` attached, which is the hand-off into `internal/llm` metering.

## Token budgets

`budgetFrom` (`internal/cli/commands_generate.go:330-346`), called from `buildExecutor` (`internal/cli/commands_generate.go:413-452`) with `resolved.Profile.Type`, resolves the effective budget with precedence: CLI flags (`--max-requests`, `--max-tokens`) > executor profile `budget` > global user-config `budget` > built-in defaults (`internal/cli/commands_generate.go:26-30`). `defaultMaxRequests` is `300` for all executors, while the built-in default token cap depends on `execType`: Direct API (`userconfig.ExecutorAPI`) defaults to `defaultMaxTokens = 3_000_000`, whereas external agent CLIs (`userconfig.ExecutorAgent`) set `defTokens = 0`—imposing no token cap unless `max_tokens` is explicitly configured—because agent CLIs report cumulative multi-turn input tokens (often mostly cached prompt reads), leaving `defaultMaxRequests` to bound runaway runs (`internal/cli/commands_generate.go:330-346`). The Direct API pre-reserves tokens and reports `tokenBudgetEnforced: true` only for a positive, locally enforced cap. External agent CLIs always report `tokenBudgetEnforced: false`: when structured usage is available, the cap is checked between tasks, never mid-task; otherwise token usage is unmeasured. `budgetNote` explains external CLI limits when a token cap is configured (`docs/CLI.md:190-208`, `docs/CLI.md:482-494`). `--max-tokens -1` and `--max-requests -1` mean unlimited (`internal/cli/commands_generate.go:55-60`).

## JSONL progress stream and report rendering

- `renderRunOutput` (`internal/cli/commands_generate.go:295-328`): with `env.JSONL` the command emits a terminal frame after the monitor stream — a `run.completed` event (statuses `noop`, `dry_run`, `complete`, `incomplete`) or a `run.evidence` receipt carrying `generate.Report.Evidence`; with `env.JSON` it writes the whole `generate.Report`; otherwise plain `renderRun`.
- `renderRun` (`internal/cli/commands_generate.go:454-547`) prints the one-line summary (`planned | published, unchanged, rejected, failed, skipped`), requested/observed model and reasoning effort, coverage percentages, the token-usage line selected by `llm.Stats.TokenMetering` (`exact`/`estimated`/`observed`/`unmeasured`), cache/cost lines, `budget note`, run-evidence completeness, per-task failure/rejection reasons, `stopped:` status, and a resume hint when tasks remain.
- During the run, live events come from the `observe.Monitor` subscription (`internal/cli/commands_generate.go:219-234`); `rwiki runs watch` and `rwiki logs --follow` re-stream the persisted `events.jsonl` later (`internal/cli/cli.go:73-75`, `docs/CLI.md:883-893`).

## Exit codes

At the end of `runTasks` (`internal/cli/commands_generate.go:282-292`): dry run → 0; `rep.Stopped == "budget exhausted"` → `exitError{ExitExecutor}`; `rep.Stopped == "interrupted"` → `ExitFailure`; any `failed > 0 || rejected > 0` → `ExitExecutor`. The constants live in `internal/cli/cli.go:27-34` (`ExitOK = 0`, `ExitFailure = 1`, `ExitUsage = 2`, `ExitExecutor = 7`). Engine error codes map to exit codes as documented in `docs/CLI.md:78-93`: `busy` → 6 (another generate/update holds the run lock), `no_executor`/`executor_failed`/`budget_exhausted` → 7. A drained-output failure after a successful run returns `ExitFailure` with a stderr note (`internal/cli/commands_generate.go:275-278`).

## The plan preview command

`cmdPlan` (`internal/cli/commands_plan.go:23-77`) opens the engine and calls `eng.Plan(ctx, *all)` — no executor, no model, fully deterministic. It wraps `*plan.Result` in `planCommandOutput` (`internal/cli/commands_plan.go:17-21`), adding optional `has_progressive_catalog` and `catalog_drift` fields. Using `observe.NewWorktreeStore` (with `SetPortableDir` and `SetPortableAuthoritative(eng.P.Config.SyncEnabled())`), it reads the saved catalog via `st.ReadCatalog()`; when complete and non-empty, it sets `HasProgressiveCatalog = true` and, if `eng.ProjectFiles(ctx)` succeeds, computes `generate.DetectCatalogDrift(cat, files, res)` into `CatalogDrift` (`internal/cli/commands_plan.go:38-48`). It prints the task count, module coverage percentage, a numbered list of tasks with their `Action` (create/refresh/extend/…), stale paths or scope globs, and—when `CatalogDrift.HasChanges()` is true—a `progressive catalog drift:` line reporting uncovered module and obsolete chapter counts with the `rwiki update --create --progressive-catalog --evolve-catalog` command (`internal/cli/commands_plan.go:66-69`). `--all` adds `refresh` tasks for curated entries, which are never executed automatically by `generate`/`update` (`internal/cli/commands_plan.go:25`). The hint line points to `rwiki plan --json` and to writing entries and `rwiki submit`-ting them (the submit flow in `cmdSubmit`, `internal/cli/commands_core.go:367-430`) as the human/agent alternative to running `generate`. The same plan is embedded in `rwiki status` via `addStatusExtras` (`internal/cli/commands_plan.go:81-89`).

## Flow overview

```mermaid
flowchart LR
  G[cmdGenerate / cmdUpdate] --> P[parseRun / runFlags]
  P --> R[runTasks]
  P2[cmdPlan --all] --> E[engine.Plan preview, no executor]
  R --> X[buildExecutor]
  X --> Y[resolveProfileWithOverrides]
  X --> M1[generate.ModelExecutor, type api]
  X --> M2[generate.AgentExecutor, type agent]
  M1 --> LL[internal/llm Meter + budgetFrom]
  M2 --> LL
  R --> O[observe.Bus + Monitor jsonl]
  R --> RUN[generate.Run Options]
  RUN --> OUT[renderRunOutput / renderRun]
  OUT --> EC[exit codes: 0, 1, 7]
```

## Pitfalls

- `--dry-run` with explicit `--executor`/`--model`/`--reasoning-effort` still validates the profile (`internal/cli/commands_generate.go:235-242`); removing that check reintroduces silent quota-wasting failures.
- Agent CLIs never inherit `RWIKI_LLM_*` env overrides. Explicit `--model` and `--reasoning-effort` overrides are applied to the selected profile and validated; unsupported overrides fail with exit 2. For `agy`, the unsupported setting is `profile`, not `--model` or `--reasoning-effort` (`internal/cli/commands_generate.go:348-409`, `docs/CLI.md:458-466`). The report's `observedModel` is only what the CLI/API reported, never inferred (`docs/CLI.md:482-494`).
- The empty-plan no-executor escape (`internal/cli/commands_generate.go:175-192`) means `update` can exit 0 without any executor configured; `generate` with planned creation still requires one.
- JSONL consumers must read the terminal frame plus `stopped`/`failed`/`pending` fields, not only the `error` object: executor runtime failures are folded into the report, and exit 7 signals budget exhaustion even when most tasks published (`docs/CLI.md:506-519`).
