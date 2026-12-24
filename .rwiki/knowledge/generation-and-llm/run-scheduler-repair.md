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
    lines: 194-230
    hash: 9aeeaf8793b8d219
    anchor: 7f9e440de02a82d8
  - path: internal/generate/run.go
    lines: 190-191
    hash: 9aeeaf8793b8d219
    anchor: 1b4de2c038da3214
  - path: internal/generate/run.go
    lines: 1645-1649
    hash: 9aeeaf8793b8d219
    anchor: 196dbb7c1d692441
  - path: internal/generate/run.go
    lines: 252-280
    hash: 9aeeaf8793b8d219
    anchor: 7adc69b98bb0ac40
  - path: internal/generate/run.go
    lines: 297-328
    hash: 9aeeaf8793b8d219
    anchor: e2181a04849a28d0
  - path: internal/generate/run.go
    lines: 329-404
    hash: 9aeeaf8793b8d219
    anchor: 5bca48d265e805d7
  - path: internal/generate/run.go
    lines: 413-501
    hash: 9aeeaf8793b8d219
    anchor: ce787884a0c1a740
  - path: internal/generate/run.go
    lines: 502-547
    hash: 9aeeaf8793b8d219
    anchor: ca5d61159cac7411
  - path: internal/generate/run.go
    lines: 549-599
    hash: 9aeeaf8793b8d219
    anchor: 4bd1439e72491e54
  - path: internal/generate/run.go
    lines: 603-645
    hash: 9aeeaf8793b8d219
    anchor: 4560abf748f4c3ab
  - path: internal/generate/run.go
    lines: 958-977
    hash: 9aeeaf8793b8d219
    anchor: c0f5ec54fe831cc2
  - path: internal/generate/run.go
    lines: 646-667
    hash: 9aeeaf8793b8d219
    anchor: e122cc963e9bbf61
  - path: internal/generate/run.go
    lines: 759-810
    hash: 9aeeaf8793b8d219
    anchor: 7c36d459ff1c4a0c
  - path: internal/generate/scheduler.go
    lines: 137-156
    hash: 1dd39f1624c1844d
    anchor: 6e8e1ed0a34f7656
  - path: internal/generate/scheduler.go
    lines: 30-93
    hash: 1dd39f1624c1844d
    anchor: d6b1fdf5b3593bfb
  - path: internal/generate/scheduler.go
    lines: 158-187
    hash: 1dd39f1624c1844d
    anchor: c03c5abb52a498c7
  - path: internal/generate/scheduler.go
    lines: 95-132
    hash: 1dd39f1624c1844d
    anchor: bbdc1578e48cb699
  - path: internal/generate/scheduler.go
    lines: 188-212
    hash: 1dd39f1624c1844d
    anchor: 77489a34d70269ff
  - path: internal/generate/executor.go
    lines: 633-635
    hash: eb4a903ff90b91c6
    anchor: 4287d81e27b4949c
  - path: internal/generate/executor.go
    lines: 927-943
    hash: eb4a903ff90b91c6
    anchor: f5f98df78f7646bb
  - path: internal/generate/scheduler.go
    lines: 214-237
    hash: 1dd39f1624c1844d
    anchor: 1b42b8c52ce2bf85
  - path: internal/generate/scheduler.go
    lines: 243-290
    hash: 1dd39f1624c1844d
    anchor: ae4c45e16f2ac7a4
  - path: internal/generate/run.go
    lines: 1287-1371
    hash: 9aeeaf8793b8d219
    anchor: 76e21a85ea748d45
  - path: internal/generate/run.go
    lines: 1131-1171
    hash: 9aeeaf8793b8d219
    anchor: 3c2d7c629c0a1fa6
  - path: internal/generate/run.go
    lines: 1483-1554
    hash: 9aeeaf8793b8d219
    anchor: 1f71a126be221607
  - path: internal/generate/run.go
    lines: 1401-1474
    hash: 9aeeaf8793b8d219
    anchor: b364ffc7e2bacd96
  - path: internal/generate/run.go
    lines: 1531-1572
    hash: 9aeeaf8793b8d219
    anchor: 4eef63403e46dcaf
  - path: internal/generate/run.go
    lines: 1173-1251
    hash: 9aeeaf8793b8d219
    anchor: e322ba873b26f840
  - path: internal/generate/run.go
    lines: 1253-1267
    hash: 9aeeaf8793b8d219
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
    lines: 853-887
    hash: eb4a903ff90b91c6
    anchor: 2513aed7442e004b
  - path: internal/generate/executor.go
    lines: 993-1045
    hash: eb4a903ff90b91c6
    anchor: 1e75938ab23d6382
  - path: internal/generate/executor.go
    lines: 311-315
    hash: eb4a903ff90b91c6
    anchor: 244c94af1d54f568
  - path: internal/generate/executor.go
    lines: 476-482
    hash: eb4a903ff90b91c6
    anchor: f31ffb425f5333c8
  - path: internal/generate/executor.go
    lines: 580-585
    hash: eb4a903ff90b91c6
    anchor: 792dddb921973dd6
  - path: internal/generate/executor.go
    lines: 664-699
    hash: eb4a903ff90b91c6
    anchor: f1e8a60043503105
  - path: internal/generate/executor.go
    lines: 794-798
    hash: eb4a903ff90b91c6
    anchor: a9d783f0e1adde87
  - path: internal/generate/run.go
    lines: 1675-1734
    hash: 9aeeaf8793b8d219
    anchor: 723fb2affc9791d2
  - path: internal/generate/run.go
    lines: 1791-1803
    hash: 9aeeaf8793b8d219
    anchor: b268c7dd71a65aef
  - path: internal/generate/run_cost.go
    lines: 10-39
    hash: 42d36d9f6f982e91
    anchor: ccb2f2aa7eba920d
  - path: internal/generate/run_cost.go
    lines: 40-79
    hash: 42d36d9f6f982e91
    anchor: 23bced825f4dded0
  - path: internal/generate/run.go
    lines: 823-843
    hash: 9aeeaf8793b8d219
    anchor: 2d194d4bac53a58c
  - path: internal/generate/run.go
    lines: 844-898
    hash: 9aeeaf8793b8d219
    anchor: 6212a4aa6b377c30
  - path: internal/generate/run.go
    lines: 899-955
    hash: 9aeeaf8793b8d219
    anchor: 7e9485128ef9868e
  - path: internal/generate/run.go
    lines: 1653-1673
    hash: 9aeeaf8793b8d219
    anchor: eecf48849e3d96e8
  - path: internal/generate/run_test.go
    lines: 231-285
    hash: c2a74e6b28a1c85d
    anchor: 4b2a3d74ca08d52f
  - path: internal/generate/run_test.go
    lines: 296-373
    hash: c2a74e6b28a1c85d
    anchor: 1b9972e162f86c35
  - path: internal/generate/run_test.go
    lines: 561-588
    hash: c2a74e6b28a1c85d
    anchor: 5c5e1f5c5189c9d0
  - path: internal/generate/run_test.go
    lines: 818-845
    hash: c2a74e6b28a1c85d
    anchor: d903b4dffa882f8d
  - path: internal/generate/scheduler_stream_test.go
    lines: 14-48
    hash: e6b5267d56653a86
    anchor: 64a4d9e39f925718
  - path: internal/generate/scheduler_stream_test.go
    lines: 50-124
    hash: e6b5267d56653a86
    anchor: 52643b5a299a6391
  - path: internal/generate/scheduler_stream_test.go
    lines: 126-190
    hash: e6b5267d56653a86
    anchor: 4807dc65647c2429
related:
  - generation-and-runtime/generation-orchestration
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:01:32Z"
scope_state:
  files: 41
  hash: 7568c3cd228ecfad
---

## Flow overview

`Run(ctx, eng, o)` (`internal/generate/run.go:194-230`) is the single entry for generate and update. It normalizes options (concurrency defaults to 2, repairs to 1, strategy to prefix-affinity), configures the portable store dir and sync authority (`SetPortableDir`, `SetPortableAuthoritative`) on `obsStore`, then, unless dry-run, takes the project's `run.lock` via `flock.TryLockInRoot`; a held lock returns `ErrRunActive` (`internal/generate/run.go:190-191`). The holder line is rewritten on entry and truncated on exit (`internal/generate/run.go:1645-1649`). A `ProgressSnapshot` is written (stage `initializing`), then `eng.Plan` produces the task list; a plan error marks the snapshot `failed` on disk before returning (`internal/generate/run.go:252-280`).

Optional progressive catalog planning (`ProgressiveCatalog`, `ReplanCatalog`) streams catalog levels into progress records and persists `catalog.json` (marking progress `paused` on context cancellation); initial planning is skipped when `CreateOnlyEvolved` is set and also triggers when `EvolveCatalog` is set (`internal/generate/run.go:297-328`, `internal/generate/run.go:329-404`). When a saved catalog already exists and `!ReplanCatalog`, `DetectCatalogDrift` drives incremental evolution: with `effectiveOnly` (copied from `o.Only`), uncovered baseline modules not in the catalog (per `FindCatalogCoveringNode`) are semantically mounted via `EvolveProgressiveCatalog` with `AllowRemovals: false` and `effectiveOnly` is remapped to the added/updated chapter IDs (`internal/generate/run.go:413-501`); without `effectiveOnly`, structural drift triggers `EvolveProgressiveCatalog` with `AllowRemovals: true` when `EvolveCatalog` is set or during `update` with `ActionCreate` unless `NoEvolveCatalog` is set, marking `overview` for refresh when `OverviewDirty && existingSet["overview"]` and pausing progress on cancellation (`internal/generate/run.go:502-547`). Existing entries become `ActionExtend` when scope-updated by evolution or `ActionRefresh` otherwise so publication hits the current revision instead of a create-conflict; `CreateOnlyEvolved` filters out non-existing entries not added by evolution; and baseline refresh/extend tasks are preserved unless removed by evolution (`internal/generate/run.go:549-599`). `ForceIDs` appends `ActionRefresh` tasks (phase `1`) for named existing entries even when source hashes did not change, and `OverviewFirst` promotes `overview` to phase `0` (`internal/generate/run.go:603-645`). `selectTasks` filters using `effectiveOnly` alongside `Actions`/`MaxTasks` (`internal/generate/run.go:958-977`); a dry-run or empty task list returns early, with non-dry-run empty lists marking progress `completed` (`internal/generate/run.go:646-667`).

The `runner` computes deterministic `projectContext` and `promptCacheKey` (incorporating `eng.P.PromptCacheRoot()` and `CustomPrompt`), attaches any `ObserverAware` executor, emits `EventRunStarted`, sets progress stage to `generating`, and executes phases in ascending order — later entries build on earlier ones — via `runPhaseAffinity`; tasks left undone are recorded as `skipped` and updated in progress (`internal/generate/run.go:759-810`).

## Scheduling

`runPhaseAffinity` starts `min(Concurrency, len(tasks))` workers (`internal/generate/scheduler.go:137-156`). `buildAffinityQueues` groups tasks by `taskAffinityGroup` — the task ID's first two path segments, cut at `-`/`_` — and bin-packs whole groups across worker queues largest-first (`internal/generate/scheduler.go:30-93`). Each worker pops from its own queue first and otherwise steals from the *tail* of the longest sibling queue, preserving that worker's front-of-queue prefix locality (`internal/generate/scheduler.go:158-187`).

Cold-prefix staggering applies to executors with a shared static prefix — the embedded `ModelExecutor`, or an `AgentExecutor` whose `sharesOMPPrefix` is true (a non-empty OMP cache mode other than `off`) — with the prefix-affinity strategy, >1 worker, and a cold gate. Siblings wait on `coldPrefixGate` until W1's first HTTP attempt settles (for OMP, the stream's `EventAgentTurnCompleted` calls `llm.SignalAttemptSettled`) or the bounded timeout (default 15 s) expires, so one shared static prefix is not N cold misses; other external commands own their routing (`internal/generate/scheduler.go:95-132`, `internal/generate/scheduler.go:188-212`, `internal/generate/executor.go:633-635`, `internal/generate/executor.go:927-943`).

Both strategies stop dispatch when `Meter().Exhausted()` (reason `budget exhausted`) or `ctx` cancels (`interrupted`); remaining tasks are recorded as `skipped` rather than failed (`internal/generate/scheduler.go:214-237`, `internal/generate/scheduler.go:243-290`). The `independent` strategy is a flat FIFO channel (`internal/generate/scheduler.go:243-290`).

## Per-task loop and repair

`runTask` builds the request under the engine lock (`prepare` forwards `CustomPrompt`, `ContextTokens`, `MaxReadLines`, and `MaxToolBytes`, derives the read-hint window with `agentReadLimits` for an `AgentExecutor`, captures the entry revision for `IfMatch`, carries verified unchanged citations for refresh/extend, and hashes up to 2000 scope files into a change snapshot; create tasks use an empty revision so they never clobber a concurrently created entry), begins a session, attaches `RequestScope` and W1's cold-gate callback, and calls `Draft` (`internal/generate/run.go:1287-1371`, `internal/generate/run.go:1131-1171`).

Each attempt runs `submitAttempt`: an entry is parsed from the reply markers (or patched via `applySectionPatch`), identity (`ID`, `Kind`, `Scope`) is forced to the task, and for embedded executors every cited source must be authorized against `ReadLog` (or carried unchanged from the prior entry) by `authorizeEvidence` — a missing read log fails closed (`internal/generate/run.go:1483-1554`, `internal/generate/run.go:1401-1474`). Publication goes through `eng.Submit` under both `engMu` and the `RunWrites` lock, which tracks expected physical bytes so the work-tree fingerprint sees publications atomically (`internal/generate/run.go:1531-1572`).

Outcomes: publication conflict → `failed`/`publication_conflict` (someone else edited the entry mid-run); draft-format or validation errors consume one repair round by default, refreshing `snapshot` hashes on `CodeSourceChanged` and clearing an `agentSession`'s agy conversation so stale reads are not reused; exhausting `Repairs` yields `rejected`; transport/agent errors yield `failed` and may stop the whole run (`internal/generate/run.go:1173-1251`). `fail` maps `llm.ErrBudget` → stop reason `budget exhausted` and `context.Canceled` → `interrupted` (`internal/generate/run.go:1253-1267`).

Targeted repair: when every blocking error localizes to a proper subset of uniquely headed body sections (source/citation errors mapped via `line N:` prefixes or body citations), `planTargetedRepair` offers the model a section-patch reply bound to the draft's 16-hex `draftDigest`; structural, front-matter, secret, size, or conflict errors always fall back to full-entry repair (`internal/generate/repair.go:108-158`, `internal/generate/repair.go:185-206`). `applySectionPatch` validates the patch strictly — digest match, planned-section whitelist, unique headings, no overlapping or heading-injecting splices, closed fences — and splices bottom-up, returning `errDraftFormat` with no silent fallback (`internal/generate/repair.go:248-312`, `internal/generate/repair.go:339-412`). Truncated or malformed patch blocks are detected by `findSectionPatchBlock`/`findSectionPatchEnd`, including fail-closed on a second sentinel before the section's end marker (`internal/generate/repair.go:484-550`).

## Process supervision (agent CLIs)

Agent invocations run in a child process with platform-specific supervision. Unix: `Setpgid` puts the agent in its own process group and `cmd.Cancel` SIGKILLs the whole group, so cancellation also kills tools the agent spawned (`internal/generate/proc_unix.go:10-20`). Windows: `setProcessGroup` is a no-op; cancellation kills only the agent process (`internal/generate/proc_windows.go:1-8`). `WaitDelay` is 10 s so a stalled stdout reader cannot hang `cmd.Wait`, and optional per-invocation `TimeoutSeconds` replaces ctx cancellation with a deadline (`internal/generate/executor.go:853-887`). After any run (timeout, cancellation, success) a work-tree fingerprint is verified under a fresh 15 s uncancelled context so a cancelled parent cannot mask a dirty tree — mismatches fail with `agent_tree_modified`; failure codes include `agent_start`, `agent_fingerprint_after`, `agent_timeout`, `agent_canceled`, `agent_exit` (appending `parsed.ResultError` when present), `agent_session_failed` (zero exit with `parsed.ResultError` when text is blank or a repair conversation is being resumed), `agent_conversation_mismatch` (the stream reports a different conversation or a resumed agy run does not confirm completion), and structured-stream problems (`internal/generate/executor.go:993-1045`).

AGY repair conversations are opt-in: the `agy` preset sets `ResumeAGYRepairs`, and `BuildAgentSpecE` keeps it only when the profile's cache setting is not `off` (`internal/generate/executor.go:311-315`, `internal/generate/executor.go:476-482`). Each `agentSession` owns its own `agyConversation` (never shared between tasks on the same worker); `Draft` resets it, and `run` sends only `RepairPrompt(issues)` once a conversation ID exists (otherwise it builds a full prompt and appends the previous reply and repair text) (`internal/generate/executor.go:580-585`, `internal/generate/executor.go:664-699`). `invokeWithOptions` resumes via `--conversation <id>` (never `--continue`) and requires the stream parser to confirm and save that conversation (`internal/generate/executor.go:794-798`, `internal/generate/executor.go:993-1045`).

`WorkTreeFingerprint` covers git HEAD, every uncommitted path with content, config/hooks, and RepoWiki state (or all policy-allowed files in non-git projects); an error is a task failure, never a silent pass (`internal/generate/run.go:1675-1734`). Its internal-state check delegates to `hashProjectInternalState`, which hashes the worktree's `.rwiki` directory (`Dir()`) and, when running from a detached worktree whose `StoreDir()` differs, also hashes the canonical store directory where `RunWrites` tracks sibling publications (`internal/generate/run.go:1791-1803`).

## Cost accounting

`EstimateRunCost` prices settled request records, never assuming the last observed model covered all attempts (`internal/generate/run_cost.go:10-39`). Subscription runs are reported unmeasured; incomplete request/token coverage, a missing route rate, or inconsistent token partitions return `unknown` with a note; otherwise inputs are aggregated per model before pricing (to avoid per-attempt rounding drift), yielding a `reference` total across models, annotated "not confirmed billing" (`internal/generate/run_cost.go:40-79`). The run wires the result into `Report.Cost` and adds an honest `BudgetNote` when token metering cannot be enforced mid-task or provider usage is uncertain/estimated (`internal/generate/run.go:823-843`).

## Termination, failure modes, on-disk artifacts

After phases finish, statuses are tallied (`Planned == Published + Unchanged + Rejected + Failed + Skipped`), pending work is recomputed on an uncancelled 15 s context so interrupted runs still report accurate resume state, and the terminal event is emitted (`internal/generate/run.go:844-898`). Then the evidence receipt is drained, the final progress stage is written, and the run summary is persisted (`internal/generate/run.go:899-955`).

- **In-flight run:** `run.lock` holder line (`pid … run <id> … started …`), `progress.json` with `active: true` and per-task status, `runs/<run-id>/` event records.
- **Interrupted:** stop reason `interrupted`; final progress stage `paused` ("已暂停，可继续生成剩余页面"); a later run resumes via the recomputed pending list.
- **Failed:** stop reason `budget exhausted` or task failures; stage `failed`.
- Retrieval of the most recent outcome: `LastRun` resolves the store's `latest` record and `ReadRunReport` validates it (`internal/generate/run.go:1653-1673`).

Behavior is pinned by `internal/generate/run_test.go:231-285` (`TestRejectedEntryIsRepairedOnce`, `TestSourceChangedWhileWritingIsNotPublished`), `internal/generate/run_test.go:296-373` (`TestConcurrentEditWins`, `TestBudgetStopsAndRerunResumes`, `TestOneRunAtATime`), `internal/generate/run_test.go:561-588` (`TestAgentFailures`), `internal/generate/run_test.go:818-845` (`TestOmpSupportsPromptFileForLargePrompts`), and `internal/generate/scheduler_stream_test.go:14-48`, `internal/generate/scheduler_stream_test.go:50-124`, `internal/generate/scheduler_stream_test.go:126-190` (`TestAffinityQueuePartitioningAndDeterminism`, `TestColdPrefixGateUnblocksOnSignalAndContextCancel`, agent JSONL stream and ledger tests covering `codex-json`, `omp-json`, and `agy-json`).

```mermaid
flowchart LR
  A["Run\n(run.go:194)"] --> L{"run.lock\nflock"}
  L -- "held" --> FA["ErrRunActive"]
  L --> P["eng.Plan + catalog"]
  P --> PH["phase loop\n(run.go:798-803)"]
  PH --> SA["runPhaseAffinity\n(scheduler.go:137)"]
  SA --> W["workers W1..Wn\nsteal from queue tails"]
  W --> RT["runTask: Draft\n(run.go:1131)"]
  RT --> SA2["submitAttempt + validation\n(run.go:1483)"]
  SA2 -- "issues, attempts left" --> RP["repair: full or\nsection patch (repair.go)"]
  RP --> SA2
  SA2 -- "pass" --> SUB["eng.Submit publish"]
  SA2 -- "attempts exhausted" --> REJ["rejected / failed"]
  SUB --> SUM["WriteSummary\nruns/<id> (run.go:926)"]
```
