---
schema: 1
id: generation-and-llm/run-scheduler-repair
kind: workflow
title: 'Run Lifecycle: Scheduler, Repair & Cost Accounting'
summary: 'End-to-end lifecycle of a RepoWiki generate/update run: run.lock exclusive entry, phase-ordered affinity scheduling with work-stealing and cold-prefix staggering, the per-task draft → validate → repair loop (full-entry or targeted section patch), Unix/Windows agent process supervision, and per-model cost accounting. Read before changing task dispatch, repair feedback, process lifecycle, or run records.'
tags:
  - generation
  - scheduler
  - repair
  - cost
  - process-supervision
  - run-records
scope:
  - /internal/generate/
sources:
  - path: internal/generate/run.go
    lines: 176-210
    hash: a8ab681ac1207485
    anchor: 32dc246e011bdc68
  - path: internal/generate/run.go
    lines: 172-173
    hash: a8ab681ac1207485
    anchor: 1b4de2c038da3214
  - path: internal/generate/run.go
    lines: 1377-1381
    hash: a8ab681ac1207485
    anchor: 196dbb7c1d692441
  - path: internal/generate/run.go
    lines: 232-260
    hash: a8ab681ac1207485
    anchor: 7adc69b98bb0ac40
  - path: internal/generate/run.go
    lines: 383-425
    hash: a8ab681ac1207485
    anchor: ad346b8bf6af626d
  - path: internal/generate/run.go
    lines: 735-754
    hash: a8ab681ac1207485
    anchor: c0f5ec54fe831cc2
  - path: internal/generate/run.go
    lines: 447-476
    hash: a8ab681ac1207485
    anchor: 1fb9bcc657ba315c
  - path: internal/generate/run.go
    lines: 537-588
    hash: a8ab681ac1207485
    anchor: 724ba4e71b6cb34e
  - path: internal/generate/scheduler.go
    lines: 137-156
    hash: 2df3b04ddeb13fe8
    anchor: 6e8e1ed0a34f7656
  - path: internal/generate/scheduler.go
    lines: 30-93
    hash: 2df3b04ddeb13fe8
    anchor: d6b1fdf5b3593bfb
  - path: internal/generate/scheduler.go
    lines: 153-192
    hash: 2df3b04ddeb13fe8
    anchor: e78a97283c1d4673
  - path: internal/generate/scheduler.go
    lines: 95-132
    hash: 2df3b04ddeb13fe8
    anchor: bbdc1578e48cb699
  - path: internal/generate/scheduler.go
    lines: 188-210
    hash: 2df3b04ddeb13fe8
    anchor: 2014242bae44d599
  - path: internal/generate/scheduler.go
    lines: 212-235
    hash: 2df3b04ddeb13fe8
    anchor: 1b42b8c52ce2bf85
  - path: internal/generate/scheduler.go
    lines: 241-288
    hash: 2df3b04ddeb13fe8
    anchor: ae4c45e16f2ac7a4
  - path: internal/generate/run.go
    lines: 1060-1134
    hash: a8ab681ac1207485
    anchor: 1cb508b9d066651c
  - path: internal/generate/run.go
    lines: 907-944
    hash: a8ab681ac1207485
    anchor: 69458942874a453f
  - path: internal/generate/run.go
    lines: 1246-1317
    hash: a8ab681ac1207485
    anchor: 1f71a126be221607
  - path: internal/generate/run.go
    lines: 1152-1170
    hash: a8ab681ac1207485
    anchor: ab9d877eb5855a8c
  - path: internal/generate/run.go
    lines: 1319-1335
    hash: a8ab681ac1207485
    anchor: d189853cd65f8f78
  - path: internal/generate/run.go
    lines: 945-1024
    hash: a8ab681ac1207485
    anchor: a1f3c6a65aac8afb
  - path: internal/generate/run.go
    lines: 1026-1040
    hash: a8ab681ac1207485
    anchor: fa915cc4e7192901
  - path: internal/generate/repair.go
    lines: 108-158
    hash: 45c65f0ff3377be4
    anchor: 9ae6abe968b2b251
  - path: internal/generate/repair.go
    lines: 185-206
    hash: 45c65f0ff3377be4
    anchor: fdfa88194400de0d
  - path: internal/generate/repair.go
    lines: 248-312
    hash: 45c65f0ff3377be4
    anchor: 676ddec16acc0eae
  - path: internal/generate/repair.go
    lines: 339-412
    hash: 45c65f0ff3377be4
    anchor: 2995b142c32f6b15
  - path: internal/generate/repair.go
    lines: 484-550
    hash: 45c65f0ff3377be4
    anchor: 24dc0ffd098fefdc
  - path: internal/generate/proc_unix.go
    lines: 10-20
    hash: 9854c1c6f0d1f69f
    anchor: a88580678523db3a
  - path: internal/generate/proc_windows.go
    lines: 1-8
    hash: 0302d5f7d836bdc1
    anchor: 438134a6f4ec8dbe
  - path: internal/generate/executor.go
    lines: 809-812
    hash: 659a4fdf8fdfbb37
    anchor: c38085022219d436
  - path: internal/generate/executor.go
    lines: 919-948
    hash: 659a4fdf8fdfbb37
    anchor: 212ed50605267f75
  - path: internal/generate/run.go
    lines: 1419-1466
    hash: a8ab681ac1207485
    anchor: 27ad076f5e89d941
  - path: internal/generate/run_cost.go
    lines: 10-39
    hash: 42d36d9f6f982e91
    anchor: ccb2f2aa7eba920d
  - path: internal/generate/run_cost.go
    lines: 40-79
    hash: 42d36d9f6f982e91
    anchor: 23bced825f4dded0
  - path: internal/generate/run.go
    lines: 601-621
    hash: a8ab681ac1207485
    anchor: cc28459bf5a7889e
  - path: internal/generate/run.go
    lines: 624-733
    hash: a8ab681ac1207485
    anchor: 8a7ed061255648b1
  - path: internal/generate/run.go
    lines: 1377-1405
    hash: a8ab681ac1207485
    anchor: 58a5b8cea4c3c087
  - path: internal/generate/run_test.go
    hash: d8caf4ead525e3e6
  - path: internal/generate/scheduler_stream_test.go
    hash: 65fd0ad4e7b8ada3
related:
  - modules/generate
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:01:23Z"
scope_state:
  files: 39
  hash: 9ca1b675947a36f7
---

## Flow overview

`Run(ctx, eng, o)` (`internal/generate/run.go:176-210`) is the single entry for generate and update. It normalizes options (concurrency defaults to 2, repairs to 1, strategy to prefix-affinity), then, unless dry-run, takes the project's `run.lock` via `flock.TryLockInRoot`; a held lock returns `ErrRunActive` (`internal/generate/run.go:172-173`). The holder line is rewritten on entry and truncated on exit (`internal/generate/run.go:1377-1381`). A `ProgressSnapshot` is written (stage `initializing`), then `eng.Plan` produces the task list; a plan error marks the snapshot `failed` on disk before returning (`internal/generate/run.go:232-260`).

Optional progressive catalog planning streams catalog levels into progress records and persists `catalog.json`; existing entries become refresh tasks so publication hits the current revision instead of a create-conflict (`internal/generate/run.go:383-425`). `selectTasks` filters by `Only`/`Actions`/`MaxTasks` (`internal/generate/run.go:735-754`); an empty task list ends the run as completed.

The run record is opened with `obsStore.InitRun` and an evidence recorder (`internal/generate/run.go:447-476`). Tasks are grouped by phase and executed in ascending phase order — later entries build on earlier ones — with each phase handed to `runPhaseAffinity`; tasks left undone are recorded as `skipped` (`internal/generate/run.go:537-588`).

## Scheduling

`runPhaseAffinity` starts `min(Concurrency, len(tasks))` workers (`internal/generate/scheduler.go:137-156`). `buildAffinityQueues` groups tasks by `taskAffinityGroup` — the task ID's first two path segments, cut at `-`/`_` — and bin-packs whole groups across worker queues largest-first (`internal/generate/scheduler.go:30-93`). Each worker pops from its own queue first and otherwise steals from the *tail* of the longest sibling queue, preserving that worker's front-of-queue prefix locality (`internal/generate/scheduler.go:153-192`).

Cold-prefix staggering applies only to the embedded `ModelExecutor` with the prefix-affinity strategy and >1 worker: siblings wait on `coldPrefixGate` until W1's first HTTP attempt settles or the bounded timeout (default 15 s) expires, so one shared static prefix is not N cold misses (`internal/generate/scheduler.go:95-132`, `internal/generate/scheduler.go:188-210`).

Both strategies stop dispatch when `Meter().Exhausted()` (reason `budget exhausted`) or `ctx` cancels (`interrupted`); remaining tasks are recorded as `skipped` rather than failed (`internal/generate/scheduler.go:212-235`, `internal/generate/scheduler.go:241-288`). The `independent` strategy is a flat FIFO channel (`internal/generate/scheduler.go:241-288`).

## Per-task loop and repair

`runTask` builds the request under the engine lock (`prepare` captures the entry revision for `IfMatch`, carries verified unchanged citations for refresh/extend, and hashes up to 2000 scope files into a change snapshot; create tasks use an empty revision so they never clobber a concurrently created entry), begins a session, and calls `Draft` (`internal/generate/run.go:1060-1134`, `internal/generate/run.go:907-944`).

Each attempt runs `submitAttempt`: an entry is parsed from the reply markers, identity (`ID`, `Kind`, `Scope`) is forced to the task, and for embedded executors every cited source must be confirmed visible in this task's `ReadLog` — a missing read log fails closed (`internal/generate/run.go:1246-1317`, `internal/generate/run.go:1152-1170`). Publication goes through `eng.Submit` under both `engMu` and the `RunWrites` lock, which tracks expected physical bytes so the work-tree fingerprint sees publications atomically (`internal/generate/run.go:1319-1335`).

Outcomes: publication conflict → `failed`/`publication_conflict` (someone else edited the entry mid-run); draft-format or validation errors consume one repair round by default, and exhausting `Repairs` yields `rejected`; transport/agent errors yield `failed` and may stop the whole run (`internal/generate/run.go:945-1024`). `fail` maps `llm.ErrBudget` → stop reason `budget exhausted` and `context.Canceled` → `interrupted` (`internal/generate/run.go:1026-1040`).

Targeted repair: when every blocking error localizes to a proper subset of uniquely headed body sections (source/citation errors mapped via `line N:` prefixes or body citations), `planTargetedRepair` offers the model a section-patch reply bound to the draft's 16-hex `draftDigest`; structural, front-matter, secret, size, or conflict errors always fall back to full-entry repair (`internal/generate/repair.go:108-158`, `internal/generate/repair.go:185-206`). `applySectionPatch` validates the patch strictly — digest match, planned-section whitelist, unique headings, no overlapping or heading-injecting splices, closed fences — and splices bottom-up, returning `errDraftFormat` with no silent fallback (`internal/generate/repair.go:248-312`, `internal/generate/repair.go:339-412`). Truncated or malformed patch blocks are detected by `findSectionPatchBlock`/`findSectionPatchEnd`, including fail-closed on a second sentinel before the section's end marker (`internal/generate/repair.go:484-550`).

## Process supervision (agent CLIs)

Agent invocations run in a child process with platform-specific supervision. Unix: `Setpgid` puts the agent in its own process group and `cmd.Cancel` SIGKILLs the whole group, so cancellation also kills tools the agent spawned (`internal/generate/proc_unix.go:10-20`). Windows: `setProcessGroup` is a no-op; cancellation kills only the agent process (`internal/generate/proc_windows.go:1-8`). `WaitDelay` is 10 s so a stalled stdout reader cannot hang `cmd.Wait` (`internal/generate/executor.go:809-812`). Optional per-invocation `TimeoutSeconds` replaces ctx cancellation with a deadline; after any run (timeout, cancellation, success) a work-tree fingerprint is verified under a fresh 15 s uncancelled context so a cancelled parent cannot mask a dirty tree — mismatches fail with `agent_tree_modified`; failure codes include `agent_start`, `agent_fingerprint_after`, `agent_timeout`, `agent_canceled`, `agent_exit`, and structured-stream problems (`internal/generate/executor.go:919-948`). `WorkTreeFingerprint` covers git HEAD, every uncommitted path with content, config/hooks, and RepoWiki state; an error is a task failure, never a silent pass (`internal/generate/run.go:1419-1466`).

## Cost accounting

`EstimateRunCost` prices settled request records, never assuming the last observed model covered all attempts (`internal/generate/run_cost.go:10-39`). Subscription runs are reported unmeasured; incomplete request/token coverage, a missing route rate, or inconsistent token partitions return `unknown` with a note; otherwise inputs are aggregated per model before pricing (to avoid per-attempt rounding drift), yielding a `reference` total across models, annotated "not confirmed billing" (`internal/generate/run_cost.go:40-79`). The run wires the result into `Report.Cost` and adds an honest `BudgetNote` when token metering cannot be enforced mid-task (`internal/generate/run.go:601-621`).

## Termination, failure modes, on-disk artifacts

After phases finish, statuses are tallied (`Planned == Published + Unchanged + Rejected + Failed + Skipped`), pending work is recomputed on an uncancelled 15 s context so interrupted runs still report accurate resume state, and the terminal event, evidence receipt, final progress stage, and run summary are written (`internal/generate/run.go:624-733`).

- **In-flight run:** `run.lock` holder line (`pid … run <id> … started …`), `progress.json` with `active: true` and per-task status, `runs/<run-id>/` event records.
- **Interrupted:** stop reason `interrupted`; final progress stage `paused` ("已暂停，可继续…"); a later run resumes via the recomputed pending list.
- **Failed:** stop reason `budget exhausted` or task failures; stage `failed`.
- Retrieval of the most recent outcome: `LastRun` resolves the store's `latest` record and `ReadRunReport` validates it (`internal/generate/run.go:1377-1405`).

Behavior is pinned by `internal/generate/run_test.go` (e.g. `TestOneRunAtATime`, `TestBudgetStopsAndRerunResumes`, `TestConcurrentEditWins`, `TestRejectedEntryIsRepairedOnce`, `TestSourceChangedWhileWritingIsNotPublished`, `TestAgentFailures`) and `internal/generate/scheduler_stream_test.go` (`TestAffinityQueuePartitioningAndDeterminism`, `TestColdPrefixGateUnblocksOnSignalAndContextCancel`, agent JSONL stream and ledger tests).

```mermaid
flowchart LR
  A["Run\n(run.go:176)"] --> L{"run.lock\nflock"}
  L -- "held" --> FA["ErrRunActive"]
  L --> P["eng.Plan + catalog"]
  P --> PH["phase loop\n(run.go:576-581)"]
  PH --> SA["runPhaseAffinity\n(scheduler.go:137)"]
  SA --> W["workers W1..Wn\nsteal from queue tails"]
  W --> RT["runTask: Draft\n(run.go:907)"]
  RT --> SA2["submitAttempt + validation\n(run.go:1246)"]
  SA2 -- "issues, attempts left" --> RP["repair: full or\nsection patch (repair.go)"]
  RP --> SA2
  SA2 -- "pass" --> SUB["eng.Submit publish"]
  SA2 -- "attempts exhausted" --> REJ["rejected / failed"]
  SUB --> SUM["WriteSummary\nruns/<id> (run.go:703)"]
```
