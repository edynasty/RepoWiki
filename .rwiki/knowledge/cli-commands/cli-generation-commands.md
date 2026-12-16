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
    lines: 74-78
    hash: 32adfc364015a442
    anchor: 603f1d24d77f29fa
  - path: internal/cli/commands_generate.go
    lines: 80-91
    hash: 32adfc364015a442
    anchor: 9f7f5a9fc23b57f0
  - path: internal/cli/commands_generate.go
    lines: 47-72
    hash: 32adfc364015a442
    anchor: d16db199044a898f
  - path: internal/cli/commands_generate.go
    lines: 32-45
    hash: 32adfc364015a442
    anchor: 3a92d990e19c9567
  - path: internal/cli/commands_generate.go
    lines: 93-109
    hash: 32adfc364015a442
    anchor: 388a95400b71bf95
  - path: internal/cli/commands_generate.go
    lines: 84-90
    hash: 32adfc364015a442
    anchor: 89c0e9d0fb4a8a59
  - path: internal/cli/commands_generate.go
    lines: 111-253
    hash: 32adfc364015a442
    anchor: 1db97f7f852e8758
  - path: internal/cli/commands_generate.go
    lines: 112-119
    hash: 32adfc364015a442
    anchor: cbb942f8f059bf27
  - path: internal/cli/commands_generate.go
    lines: 120-144
    hash: 32adfc364015a442
    anchor: d2d52b46bb704071
  - path: internal/cli/commands_generate.go
    lines: 147-192
    hash: 32adfc364015a442
    anchor: 883737a7d2bb2f78
  - path: internal/cli/commands_generate.go
    lines: 149-166
    hash: 32adfc364015a442
    anchor: 050a9524e09fde41
  - path: internal/cli/commands_generate.go
    lines: 168-192
    hash: 32adfc364015a442
    anchor: e58d4c1ff3e81b27
  - path: internal/cli/commands_generate.go
    lines: 193-208
    hash: 32adfc364015a442
    anchor: 862f860a6584b26d
  - path: internal/cli/commands_generate.go
    lines: 209-216
    hash: 32adfc364015a442
    anchor: 904608ef75b9c8d4
  - path: internal/cli/commands_generate.go
    lines: 217-218
    hash: 32adfc364015a442
    anchor: 1d5a291fe07e0e5b
  - path: internal/cli/commands_generate.go
    lines: 227-230
    hash: 32adfc364015a442
    anchor: 01fb2706181aa001
  - path: internal/cli/commands_generate.go
    lines: 234-241
    hash: 32adfc364015a442
    anchor: 3291288b610e56e0
  - path: internal/cli/commands_generate.go
    lines: 300-363
    hash: 32adfc364015a442
    anchor: dde517665725e378
  - path: internal/cli/commands_generate.go
    lines: 306-322
    hash: 32adfc364015a442
    anchor: eb3b96301e165ca2
  - path: docs/CLI.md
    lines: 452-457
    hash: 435a6c8d1220bbd0
    anchor: d7822effa38736f5
  - path: internal/cli/commands_generate.go
    lines: 329-361
    hash: 32adfc364015a442
    anchor: ff7250aa1e708409
  - path: internal/cli/commands_generate.go
    lines: 365-404
    hash: 32adfc364015a442
    anchor: 2ff990164844e4ff
  - path: internal/cli/commands_generate.go
    lines: 290-298
    hash: 32adfc364015a442
    anchor: 205d568434f02c98
  - path: internal/cli/commands_generate.go
    lines: 24-28
    hash: 32adfc364015a442
    anchor: 2cdb0a38109aaa96
  - path: docs/CLI.md
    lines: 182-208
    hash: 435a6c8d1220bbd0
    anchor: 4364d56d275f5815
  - path: docs/CLI.md
    lines: 482-494
    hash: 435a6c8d1220bbd0
    anchor: 60f028a09207e52a
  - path: internal/cli/commands_generate.go
    lines: 47-52
    hash: 32adfc364015a442
    anchor: a04733eeb92b0597
  - path: internal/cli/commands_generate.go
    lines: 255-288
    hash: 32adfc364015a442
    anchor: 1a7dad05ee8aea81
  - path: internal/cli/commands_generate.go
    lines: 406-499
    hash: 32adfc364015a442
    anchor: f5e6bf766c540ec0
  - path: internal/cli/cli.go
    lines: 73-75
    hash: 70779f9d6eb6431e
    anchor: cf46acd2e5c90142
  - path: docs/CLI.md
    lines: 883-893
    hash: 435a6c8d1220bbd0
    anchor: 166cf278a3083e14
  - path: internal/cli/commands_generate.go
    lines: 242-252
    hash: 32adfc364015a442
    anchor: 21dc389e20c35e12
  - path: internal/cli/cli.go
    lines: 27-34
    hash: 70779f9d6eb6431e
    anchor: b0bf9c2184d72e10
  - path: docs/CLI.md
    lines: 78-93
    hash: 435a6c8d1220bbd0
    anchor: 449485619d7b2e6e
  - path: internal/cli/commands_generate.go
    lines: 235-238
    hash: 32adfc364015a442
    anchor: 89b1599fcf70ffcb
  - path: internal/cli/commands_plan.go
    lines: 13-52
    hash: f08fe722e1231e59
    anchor: 22ebf931dc50a8d8
  - path: internal/cli/commands_plan.go
    lines: "15"
    hash: f08fe722e1231e59
    anchor: 460c6ae2ad5ad895
  - path: internal/cli/commands_core.go
    lines: 367-430
    hash: 9f72946013bb8487
    anchor: fdfd6e6248c8ffe4
  - path: internal/cli/commands_plan.go
    lines: 54-64
    hash: f08fe722e1231e59
    anchor: e1f02e4aaf3bd6f3
  - path: internal/cli/commands_generate.go
    lines: 300-361
    hash: 32adfc364015a442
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
  - modules/observe
  - modules/plan
  - modules/userconfig
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261215T083409Z-daddce
  commit: 0a662cc249b0a4404efca8db2062a54163bfb427
  at: "2026-12-15T08:35:52Z"
scope_state:
  files: 14
  hash: 2ae7eb21f242c887
---

## Responsibility

`rwiki generate`, `rwiki update` and `rwiki plan` are the commands that turn the knowledge plan into published entries. `generate` runs every planned task, `update` only `refresh`/`extend` (plus `create` with `--create`), and `plan` is a deterministic read-only preview that calls no executor. All generation logic lives in `internal/generate`; this entry covers the CLI surface in `internal/cli` and the hand-offs into `internal/generate`, `internal/llm` and `internal/observe`.

## Command entry points

- `cmdGenerate` (`internal/cli/commands_generate.go:74-78`) and `cmdUpdate` (`internal/cli/commands_generate.go:80-91`) register the shared flag set via `addRunFlags` (`internal/cli/commands_generate.go:47-72`): `--executor`, `--model`, `--reasoning-effort`, `--max-requests`, `--max-tokens`, `--only`, `--max-tasks`, `--concurrency`, `--output auto|plain|json|jsonl`, `--strategy`, `--dry-run`, `--overview-first`, `--progressive-catalog`, `--catalog-depth`, `--replan-catalog`, `--context-tokens`, `--max-read-lines`, `--max-tool-bytes`. Parsed values land in `runFlags` (`internal/cli/commands_generate.go:32-45`); its zero value inherits all settings.
- Both funnel into `parseRun` (`internal/cli/commands_generate.go:93-109`), which picks the output mode, applies the per-command action filter (`update` restricts to `refresh`/`extend`, `internal/cli/commands_generate.go:84-90`), and calls `runTasks`.

## The run pipeline (runTasks)

Ordered steps in `runTasks` (`internal/cli/commands_generate.go:111-253`):

1. Open the engine and require an initialised project (`internal/cli/commands_generate.go:112-119`).
2. Load user config; build `generate.Options` from the flags; default concurrency to the config value, else 2 (`internal/cli/commands_generate.go:120-144`).
3. Unless `--dry-run`, build an executor via `buildExecutor` (`internal/cli/commands_generate.go:147-192`). Special case: if no executor is resolvable and no `--executor`/`--model`/`--reasoning-effort` was passed, a dry-run pass checks whether the plan is empty; "nothing to do" then succeeds without an executor, otherwise the `no_executor` error surfaces (`internal/cli/commands_generate.go:149-166`).
4. The executor's resolved limits are copied into the options (`o.ContextTokens`, `MaxReadLines`, `MaxToolBytes`, price route) via a type switch over `*generate.ModelExecutor` and `*generate.AgentExecutor` (`internal/cli/commands_generate.go:168-192`).
5. An `observe.Bus` plus `observe.Monitor` are wired to the executor's meter for live output; in `--output jsonl` the monitor writes to stdout, otherwise stderr (`internal/cli/commands_generate.go:193-208`).
6. On `--dry-run` with explicit overrides, `resolveProfileWithOverrides` still runs so unsupported parameters fail before any quota is spent (`internal/cli/commands_generate.go:209-216`).
7. A journal sequence is read, then `generate.Run` executes the plan (`internal/cli/commands_generate.go:217-218`).
8. The bus is drained; a `generate.ErrRunActive` becomes a `busy` engine error describing the active run (`internal/cli/commands_generate.go:227-230`).
9. On success, the run is recorded via `markRunComplete` (feeds `rwiki runs`), then `renderRunOutput` prints the report (`internal/cli/commands_generate.go:234-241`).

## Executor selection: model vs agent

`resolveProfileWithOverrides` (`internal/cli/commands_generate.go:300-363`) freezes the precedence: CLI flags (`--model`, `--reasoning-effort`) > env overrides (`RWIKI_LLM_*`, Direct API only, never applied to agent CLIs) > selected executor profile > global `default_executor`/legacy `model:` block > built-in `codex` recommendation or agent native default. `--executor` accepts named config profiles, `codex`, `agent:<name>` (presets in `generate.AgentNames`), or legacy `model`; unknown executor names fail with a usage error listing the known options, while no executor chosen yields `no_executor` (`internal/cli/commands_generate.go:306-322`, `docs/CLI.md:452-457`). Negative `--context-tokens`/`--max-read-lines`/`--max-tool-bytes` are usage errors; agent-type profiles additionally pass `validateAgent` (`internal/cli/commands_generate.go:329-361`).

`buildExecutor` (`internal/cli/commands_generate.go:365-404`) then branches on profile type: `type: api` constructs `generate.NewModelExecutorFromProfile` with an `llm.NewMeter(budgetFrom(...))`; `type: agent` builds an agent spec via `generate.BuildAgentSpecE` and `generate.NewAgentExecutor` with the worktree fingerprint and API key env vars. Both get a shared `llm.Meter` attached, which is the hand-off into `internal/llm` metering.

## Token budgets

`budgetFrom` (`internal/cli/commands_generate.go:290-298`) resolves the effective budget with precedence: CLI flags (`--max-requests`, `--max-tokens`) > executor profile `budget` > global user-config `budget` > built-in defaults (`defaultMaxRequests = 300`, `defaultMaxTokens = 3_000_000`, `internal/cli/commands_generate.go:24-28`). The Direct API pre-reserves tokens and reports `tokenBudgetEnforced: true` only for a positive, locally enforced cap. External agent CLIs always report `tokenBudgetEnforced: false`: when structured usage is available, the cap is checked between tasks, never mid-task; otherwise token usage is unmeasured. `budgetNote` explains external CLI limits when a token cap is configured (`docs/CLI.md:182-208`, `docs/CLI.md:482-494`). `--max-tokens -1` and `--max-requests -1` mean unlimited (`internal/cli/commands_generate.go:47-52`).

## JSONL progress stream and report rendering

- `renderRunOutput` (`internal/cli/commands_generate.go:255-288`): with `env.JSONL` the command emits a terminal frame after the monitor stream — a `run.completed` event (statuses `noop`, `dry_run`, `complete`, `incomplete`) or a `run.evidence` receipt carrying `generate.Report.Evidence`; with `env.JSON` it writes the whole `generate.Report`; otherwise plain `renderRun`.
- `renderRun` (`internal/cli/commands_generate.go:406-499`) prints the one-line summary (`planned | published, unchanged, rejected, failed, skipped`), requested/observed model and reasoning effort, coverage percentages, the token-usage line selected by `llm.Stats.TokenMetering` (`exact`/`estimated`/`observed`/`unmeasured`), cache/cost lines, `budget note`, run-evidence completeness, per-task failure/rejection reasons, `stopped:` status, and a resume hint when tasks remain.
- During the run, live events come from the `observe.Monitor` subscription (`internal/cli/commands_generate.go:193-208`); `rwiki runs watch` and `rwiki logs --follow` re-stream the persisted `events.jsonl` later (`internal/cli/cli.go:73-75`, `docs/CLI.md:883-893`).

## Exit codes

At the end of `runTasks` (`internal/cli/commands_generate.go:242-252`): dry run → 0; `rep.Stopped == "budget exhausted"` → `exitError{ExitExecutor}`; `rep.Stopped == "interrupted"` → `ExitFailure`; any `failed > 0 || rejected > 0` → `ExitExecutor`. The constants live in `internal/cli/cli.go:27-34` (`ExitOK = 0`, `ExitFailure = 1`, `ExitUsage = 2`, `ExitExecutor = 7`). Engine error codes map to exit codes as documented in `docs/CLI.md:78-93`: `busy` → 6 (another generate/update holds the run lock), `no_executor`/`executor_failed`/`budget_exhausted` → 7. A drained-output failure after a successful run returns `ExitFailure` with a stderr note (`internal/cli/commands_generate.go:235-238`).

## The plan preview command

`cmdPlan` (`internal/cli/commands_plan.go:13-52`) opens the engine and calls `eng.Plan(ctx, *all)` — no executor, no model, fully deterministic. It prints the task count, module coverage percentage, and a numbered list of tasks with their `Action` (create/refresh/extend/…), stale paths or scope globs. `--all` adds `refresh` tasks for curated entries, which are never executed automatically by `generate`/`update` (`internal/cli/commands_plan.go:15`). The hint line points to `rwiki plan --json` and to writing entries and `rwiki submit`-ting them (the submit flow in `cmdSubmit`, `internal/cli/commands_core.go:367-430`) as the human/agent alternative to running `generate`. The same plan is embedded in `rwiki status` via `addStatusExtras` (`internal/cli/commands_plan.go:54-64`).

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

- `--dry-run` with explicit `--executor`/`--model`/`--reasoning-effort` still validates the profile (`internal/cli/commands_generate.go:209-216`); removing that check reintroduces silent quota-wasting failures.
- Agent CLIs never inherit `RWIKI_LLM_*` env overrides. Explicit `--model` and `--reasoning-effort` overrides are applied to the selected profile and validated; unsupported overrides fail with exit 2. For `agy`, the unsupported setting is `profile`, not `--model` or `--reasoning-effort` (`internal/cli/commands_generate.go:300-361`, `docs/CLI.md:458-466`). The report's `observedModel` is only what the CLI/API reported, never inferred (`docs/CLI.md:482-494`).
- The empty-plan no-executor escape (`internal/cli/commands_generate.go:149-166`) means `update` can exit 0 without any executor configured; `generate` with planned creation still requires one.
- JSONL consumers must read the terminal frame plus `stopped`/`failed`/`pending` fields, not only the `error` object: executor runtime failures are folded into the report, and exit 7 signals budget exhaustion even when most tasks published (`docs/CLI.md:506-519`).
