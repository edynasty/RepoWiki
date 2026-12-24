---
schema: 1
id: generation-and-runtime
kind: workflow
title: Generation, LLM Client, and Observability
summary: End-to-end runtime workflow spanning per-user executor configuration, locked multi-worker task orchestration, Direct API and Agent CLI execution, append-only tool loops with 5-scope metering, and non-blocking event/run persistence. Read this before changing generation flows, budgets, caching, or runtime telemetry.
tags:
  - generation
  - executors
  - llm
  - metering
  - observability
  - userconfig
  - workflow
scope:
  - /internal/generate/
  - /internal/llm/
  - /internal/observe/
  - /internal/userconfig/
sources:
  - path: internal/userconfig/userconfig.go
    lines: 1-5
    hash: 915ecee1b909c02c
    anchor: 5d0f637c9a214a28
  - path: internal/userconfig/userconfig.go
    lines: 187-247
    hash: 915ecee1b909c02c
    anchor: c5fb32adc67ea037
  - path: internal/userconfig/userconfig.go
    lines: 249-275
    hash: 915ecee1b909c02c
    anchor: 6477949dab16f0ec
  - path: internal/userconfig/userconfig.go
    lines: 59-118
    hash: 915ecee1b909c02c
    anchor: b261880cad971274
  - path: internal/userconfig/userconfig.go
    lines: 311-331
    hash: 915ecee1b909c02c
    anchor: f85fbc8865be0115
  - path: internal/userconfig/userconfig.go
    lines: 334-395
    hash: 915ecee1b909c02c
    anchor: 258a295cd3361b30
  - path: internal/userconfig/userconfig.go
    lines: 499-584
    hash: 915ecee1b909c02c
    anchor: 3761d698481c5ef1
  - path: internal/userconfig/userconfig.go
    lines: 39-48
    hash: 915ecee1b909c02c
    anchor: d481fbbb2f2fb6a1
  - path: internal/userconfig/userconfig.go
    lines: 602-620
    hash: 915ecee1b909c02c
    anchor: 8b1ddaf86f6e385e
  - path: internal/userconfig/userconfig.go
    lines: 632-657
    hash: 915ecee1b909c02c
    anchor: 00da8f367ded45ce
  - path: internal/generate/run.go
    lines: 194-265
    hash: 9aeeaf8793b8d219
    anchor: efdf0974f6095708
  - path: internal/generate/run.go
    lines: 266-350
    hash: 9aeeaf8793b8d219
    anchor: 8e40936f0b8c9546
  - path: internal/generate/scheduler.go
    lines: 33-94
    hash: 1dd39f1624c1844d
    anchor: d02b1b13e0975577
  - path: internal/generate/scheduler.go
    lines: 99-135
    hash: 1dd39f1624c1844d
    anchor: c3a4c3f72c752e96
  - path: internal/generate/scheduler.go
    lines: 137-241
    hash: 1dd39f1624c1844d
    anchor: 7164cdb63e4eb3e9
  - path: internal/generate/run.go
    lines: 1160-1169
    hash: 9aeeaf8793b8d219
    anchor: 53045187c0b6b136
  - path: internal/generate/scheduler.go
    lines: 189-194
    hash: 1dd39f1624c1844d
    anchor: e720db199c644d10
  - path: internal/generate/executor.go
    lines: 27-77
    hash: eb4a903ff90b91c6
    anchor: 40f62d24049a2259
  - path: internal/generate/executor.go
    lines: 105-154
    hash: eb4a903ff90b91c6
    anchor: 368dcfdcf12870f1
  - path: internal/generate/executor.go
    lines: 238-273
    hash: eb4a903ff90b91c6
    anchor: 622a2b7dec0de43e
  - path: internal/generate/executor.go
    lines: 283-317
    hash: eb4a903ff90b91c6
    anchor: 0230859e0699626a
  - path: internal/generate/executor.go
    lines: 353-483
    hash: eb4a903ff90b91c6
    anchor: d34faef83701a801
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
  - path: internal/generate/executor.go
    lines: 1017-1045
    hash: eb4a903ff90b91c6
    anchor: c1af13f9b8c5914e
  - path: internal/generate/executor.go
    lines: 485-512
    hash: eb4a903ff90b91c6
    anchor: ae8cf48325ba4c58
  - path: internal/generate/executor.go
    lines: 633-662
    hash: eb4a903ff90b91c6
    anchor: 13cebc6edde00b3d
  - path: internal/generate/executor.go
    lines: 701-707
    hash: eb4a903ff90b91c6
    anchor: 57bd12206a3b320a
  - path: internal/generate/prompt.go
    lines: 162-172
    hash: e03a3af0c64f4879
    anchor: 7ba0778391232399
  - path: internal/generate/executor.go
    lines: 673-699
    hash: eb4a903ff90b91c6
    anchor: 7093eb4dc70c865f
  - path: internal/generate/executor.go
    lines: 719-738
    hash: eb4a903ff90b91c6
    anchor: ba87cce50f5f628d
  - path: internal/generate/executor.go
    lines: 799-829
    hash: eb4a903ff90b91c6
    anchor: e706199e9a77cc9a
  - path: internal/generate/executor.go
    lines: 927-932
    hash: eb4a903ff90b91c6
    anchor: f5b3f97473124f96
  - path: internal/generate/run.go
    lines: 1287-1371
    hash: 9aeeaf8793b8d219
    anchor: 76e21a85ea748d45
  - path: internal/generate/run.go
    lines: 1131-1251
    hash: 9aeeaf8793b8d219
    anchor: 0b319a2c16f0b637
  - path: internal/generate/run.go
    lines: 1401-1474
    hash: 9aeeaf8793b8d219
    anchor: b364ffc7e2bacd96
  - path: internal/generate/run.go
    lines: 1483-1554
    hash: 9aeeaf8793b8d219
    anchor: 1f71a126be221607
  - path: internal/llm/client.go
    lines: 602-682
    hash: 434ede4d1c4334eb
    anchor: cff967937e30d51d
  - path: internal/llm/client.go
    lines: 697-826
    hash: 434ede4d1c4334eb
    anchor: 3ec0cf8c38302c35
  - path: internal/llm/loop.go
    lines: 255-350
    hash: 96bc33852642d363
    anchor: ab8596337ef16815
  - path: internal/llm/loop.go
    lines: 365-415
    hash: 96bc33852642d363
    anchor: 468da1191362e465
  - path: internal/llm/loop.go
    lines: 535-596
    hash: 96bc33852642d363
    anchor: 3168a5a5dfbc53ff
  - path: internal/llm/meter.go
    lines: 92-143
    hash: c77b528e2c23b462
    anchor: 00b8701a92674d9c
  - path: internal/llm/meter.go
    lines: 148-184
    hash: c77b528e2c23b462
    anchor: c5d17e2fe01a7e0c
  - path: internal/llm/meter.go
    lines: 220-295
    hash: c77b528e2c23b462
    anchor: 39491402a3569613
  - path: internal/llm/meter.go
    lines: 470-540
    hash: c77b528e2c23b462
    anchor: 7912e49fde286e7b
  - path: internal/observe/events.go
    lines: 10-130
    hash: 791e1697aa8fcf70
    anchor: 464ad04634b0680e
  - path: internal/observe/bus.go
    lines: 54-226
    hash: f2c3196db633954a
    anchor: 584e7e8c2d7aed2b
  - path: internal/observe/pricing.go
    lines: 7-166
    hash: 1253f40104fe402c
    anchor: befaab1ce28ab2ed
  - path: internal/observe/store.go
    lines: 102-189
    hash: 9056ba85db2de068
    anchor: bda82ac75770b439
  - path: internal/observe/store.go
    lines: 204-231
    hash: 9056ba85db2de068
    anchor: 837b4b9f4db14463
  - path: internal/observe/monitor.go
    lines: 15-62
    hash: d10bd06af60d7c92
    anchor: efc05dd152ab980f
related:
  - generation-and-runtime/executor-config-and-budgets
  - generation-and-runtime/generation-orchestration
  - generation-and-runtime/llm-client-and-metering
  - generation-and-runtime/observability-and-run-logs
  - architecture
  - storage-and-policy
  - knowledge-engine
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:08:30Z"
scope_state:
  files: 78
  hash: 8f2df7ca1efdaddf
---

## Runtime Flow

Unattended `generate` and `update` runs flow through four packages: `internal/userconfig` loads trusted per-user executor profiles and budgets, `internal/generate` locks the worktree and schedules tasks across executors with validation and repair loops, `internal/llm` handles Direct API calls, append-only tool loops, and shared metering, and `internal/observe` records sanitized events, pricing estimates, and run artifacts.

```mermaid
flowchart LR
  UC["userconfig.Load / ResolveExecutor / ResolveBudget"] --> Run["generate.Run (run.lock)"]
  Run --> Sched["scheduler.runPhaseAffinity (coldPrefixGate)"]
  Sched --> Task["runner.runTask (prepare / Draft / submitAttempt)"]
  Task --> Model["ModelExecutor -> llm.Client.Run"]
  Task --> Agent["AgentExecutor -> Presets / BuildAgentSpecE"]
  Model --> Complete["llm.Client.Complete (admission + retry)"]
  Complete --> Meter["llm.Meter (5-scope accounting)"]
  Agent --> Meter
  Run --> Bus["observe.Bus (4096-event queues)"]
  Complete --> Bus
  Bus --> Store["observe.Store (worktrees/<wt>/runs)"]
  Bus --> Mon["observe.Monitor (auto/plain/json/jsonl)"]
```

## 1. Per-User Executor Config and Budgets

`internal/userconfig` keeps destination endpoints, agent commands, and spending limits strictly out of repositories (`internal/userconfig/userconfig.go:1-5`). `Path` resolves `$RWIKI_CONFIG`, then `$RWIKI_HOME/config.yaml`, else `<UserConfigDir>/rwiki/config.yaml`, and `Load` enforces single-document YAML decoding with `KnownFields(true)` before applying `RWIKI_LLM_*` and `RWIKI_EXECUTOR` overrides (`internal/userconfig/userconfig.go:187-247`). Malformed YAML errors pass through `configYAMLError`, which strips raw scalar values so secrets never leak into diagnostics (`internal/userconfig/userconfig.go:249-275`).

`Config` declares `default_executor`, global `budget`, `concurrency`, route-bound `pricing`, legacy v1 `model`/`agents`, and named `executors` entries of type `api` (`openai-chat` default or `openai-responses`) or `agent` (`preset`, `profile`, `command`, `env`, `billing_mode: subscription`) (`internal/userconfig/userconfig.go:59-118`). `Config.Validate` rejects reserved names (`""`, `"model"`, `"agent:*"`), forbids `base_url`, `api_key_env`, `protocol`, `headers`, and `final_tool_choice` on agent profiles and restricts `cache.key`, `cache.retention`, and `cache.account` to API profiles while allowing `cache.enabled` (`auto`/`on`/`off`) on both, forbids `preset`/`profile`/`command` on API profiles, and validates finite non-negative `pricing` rates plus `replacement`/`surcharge` `cache_write_mode` (`internal/userconfig/userconfig.go:311-331`, `internal/userconfig/userconfig.go:334-395`).

`ResolveExecutor` resolves in order: named `executors:` profile (`SourceProfile`, applying `RWIKI_LLM_*` overrides only to `type: api`), legacy `"model"`, `"agent:<name>"` (`SourceProfile`, `SourceLegacy`, or `SourceAgentNative`), and the built-in unconfigured `"codex"` shorthand (`SourceRecommended`: `gpt-6-luna` / `medium`) (`internal/userconfig/userconfig.go:499-584`, `internal/userconfig/userconfig.go:39-48`). `AllAPIKeyEnvs` collects every referenced `api_key_env` for stripping from external agent subprocesses, and `ResolveBudget` resolves limits per field as `flag > executor > global > default` where `0` inherits and negative values mean unlimited (`internal/userconfig/userconfig.go:602-620`, `internal/userconfig/userconfig.go:632-657`). See `generation-and-runtime/executor-config-and-budgets` for full schema details.

## 2. Task Orchestration and Executors

`generate.Run` defaults `Concurrency` to 2, `Repairs` to 1, and `Strategy` to `prefix-affinity`; configures `observe.NewWorktreeStore(eng.P.Home, filepath.Base(eng.P.StateDir()))` (mirroring portable state when sync is enabled); and, unless `DryRun`, acquires a non-blocking `run.lock` via `flock.TryLockInRoot`, returning `ErrRunActive` if another run holds it (`internal/generate/run.go:194-265`). It writes `ProgressSnapshot`, plans tasks via `eng.Plan`, and optionally expands a multi-level catalog through `PlanProgressiveCatalog` before executing tasks (`internal/generate/run.go:266-350`).

Scheduling in `runPhaseAffinity` partitions tasks by `taskAffinityGroup` (top package/prefix segments, largest group assigned first to the shortest worker queue) (`internal/generate/scheduler.go:33-94`). Workers drain their local queue first and steal from the **tail** of the longest sibling queue to preserve the victim's front prefix locality; under `SchedulePrefixAffinity` with multiple workers, a bounded `coldPrefixGate` (default 15s, no synthetic warmup request) holds sibling workers until `W1`'s first attempt or OMP turn settles, times out, or cancels (`internal/generate/scheduler.go:99-135`, `internal/generate/scheduler.go:137-241`, `internal/generate/run.go:1160-1169`). Staggering applies to embedded `*ModelExecutor` runs and to an external `*AgentExecutor` whose `sharesOMPPrefix()` is true; other external commands are not gated (`internal/generate/scheduler.go:189-194`).

Executors implement `Executor` and `Session` (plus optional `MetaProvider`, `ObserverAware`, and `TextCompleter`) (`internal/generate/executor.go:27-77`):
- **`ModelExecutor`** builds an `llm.Client` (defaulting `ContextTokens` 64000, `MaxOutputTokens` 8192, `MaxSteps` 12), validates cache settings, runs `modelSession.Draft` and `Repair` (capping repair steps at 8), and passes `res.VisibleToolStates("read_file")` into `ReadLog` so `VerifiesReads()` is `true` (`internal/generate/executor.go:105-154`, `internal/generate/executor.go:238-273`).
- **`AgentExecutor`** launches external CLI `Presets` (`codex`/`codex-json`, `claude`, `opencode`, `omp`/`omp-json`, `agy`/`agy-json`, `cursor`), with `agyReadOnlySettings` explicitly denying `mcp(*)`, `command(*)`, and `write_file(*)` in headless `stream-json` mode, the `agy` preset setting `ResumeAGYRepairs: true`, and the `omp` preset setting `OMPCacheMode: llm.CacheModeAuto` while passing the prompt on stdin (its command carries no `{prompt}` or base `--tools`) (`internal/generate/executor.go:283-317`). `BuildAgentSpecE` rejects leading-dash values and unsupported model/effort/profile overrides, appends override flags directly for `omp` and lets a profile's `cache.enabled` override `OMPCacheMode`, and keeps `ResumeAGYRepairs` unless the profile sets `cache.enabled` to `"off"` (`internal/generate/executor.go:353-483`). Each task's `agentSession` owns an `agyConversation` never shared across tasks; with `ResumeAGYRepairs`, `Repair` sends only the repair prompt to the prior conversation using `--conversation <id>` (never `--continue`), fails with `agent_conversation_mismatch` when the conversation is not confirmed, and treats result errors on resume as `agent_session_failed`, while `Draft` resets the conversation and rebuilds the full task prompt (`internal/generate/executor.go:580-585`, `internal/generate/executor.go:664-699`, `internal/generate/executor.go:794-798`, `internal/generate/executor.go:1017-1045`). It isolates `RWIKI_LLM_*`/`REPOWIKI_LLM_*` plus `StripEnv`, writes an `omp` overlay YAML using `agentReadLimits` as `defaultLimit` (an 80-line target under the default 150-line ceiling) with read summarization above the target and compaction thresholds, and bounds output/argv at `maxAgentOutput` (8 MiB) and `maxArgvPrompt` (32 KiB) (`internal/generate/executor.go:485-512`, `internal/generate/executor.go:633-662`, `internal/generate/executor.go:701-707`, `internal/generate/prompt.go:162-172`). On the `omp` preset (non-empty `OMPCacheMode`), draft/repair include `ompReadGuidance` in the static system prefix and pass `PromptCacheKey`; when `sharesOMPPrefix()` is true (`OMPCacheMode` not `off`), `invokeWithOptions` derives `--prompt-cache-key` from SHA-256 of the cache key plus `Spec.Command` (so model/effort/profile changes namespace, while task text, temp paths, and session IDs do not), gives draft/repair the `--no-tools --tools read,grep,glob` allowlist (`--tools` re-enables named tools under `--no-tools`; only draft/repair get it), and `CompleteText` runs with `--no-tools` and its cache key (`internal/generate/executor.go:673-699`, `internal/generate/executor.go:719-738`, `internal/generate/executor.go:799-829`). On `EventAgentTurnCompleted` with a shared prefix, the agent calls exported `llm.SignalAttemptSettled(ctx)`, releasing the cold-start gate on the first model turn without waiting for the full entry (`internal/generate/executor.go:927-932`).

Per task, `runner.prepare` locks the engine, sizes `ReadHints` with `agentReadLimits` for an external `*AgentExecutor`, clears the expected revision for `create` tasks (preventing overwrites of concurrent entries), loads editable content and carried unchanged evidence for updates, sorts selected stale-file diffs by path to canonicalize `Diff` and `UpdateHints`, and snapshots SHA hashes for up to 2000 scope files (`internal/generate/run.go:1287-1371`). `runner.runTask` executes `Draft`, validates via `submitAttempt`, runs targeted or full-entry `Repair` rounds up to `Options.Repairs`, stops on `store.ErrConflict` (`publication_conflict`), and on `engine.CodeSourceChanged` refreshes `snapshot` hashes and clears any `agentSession.agy` conversation so the next repair does not resume stale file context (`internal/generate/run.go:1131-1251`). Inside `submitAttempt`, `VerifiesReads()` runs fail closed if `ReadLog` is nil and invoke `authorizeEvidence` against confirmed active read ranges (raising `CodeSourceUnread` or `engine.CodeSourceChanged`), whereas external agents rely on the pre-task `snapshot` (`internal/generate/run.go:1401-1474`, `internal/generate/run.go:1483-1554`). Subprocess invocation and JSONL stream parsers (`codex-json`, `omp-json`, `agy-json`) are detailed in `generation-and-runtime/generation-orchestration`.

## 3. Direct API Client, Tool Loop, and Metering

`llm.Client.Complete` handles both `openai-chat` and `openai-responses` endpoints through one pre-dispatch gate: it serializes the request, runs `EstimateRequestTokens`, rejects requests exceeding `effectiveContextTokens` with `ErrContextBudget`, merges `RequestScope`, and reserves prompt plus output allowance via `Meter.Dispatch` (emitting `budget.exhausted` on `ErrBudget`) before any HTTP attempt (`internal/llm/client.go:602-682`). On success, it records `ObservedModel`, settles via `EndWithScope`, calls exported `SignalAttemptSettled(ctx)`, and emits `request.completed`, `cache.observed` (with nullable `HitRate` and `measured` vs `unmeasured` status), and `budget.updated`. Explicit HTTP `< 500` rejections (except `408`) call `FailWithScope`; transport or server failures call `failUnknownWithScope` because billing outcome is uncertain. Retries apply exponential backoff honoring `Retry-After` up to `MaxBackoff` (`internal/llm/client.go:697-826`).

`Client.Run` keeps already-sent messages strictly append-only within each Context Epoch (`internal/llm/loop.go:255-350`). When estimated size crosses `epochTrigger` (default 80% of `ContextTokens`), `maybeResetEpoch` creates a new epoch (`RecordEpochReset`, emitting `context.epoch_reset`) rather than mutating history in place. On each turn, `PrefixTracker.compare` inspects prefixes read-only before dispatch, and `tracker.commit` runs only after `Complete` succeeds, promoting prior staged tool outputs to `DeliveryConfirmed` (or `DeliveryUncertain` on failure) (`internal/llm/loop.go:365-415`). After tool execution, `fitUnsentBatchToContext` sizes only the unsent batch, recomputes post-clip visibility state, and stages `DeliveryPrepared` entries (`internal/llm/loop.go:535-596`).

`llm.Meter` tracks five scopes—run (`Stats`), worker, session, task, and bounded `RequestRecord` entries—computing token-weighted hit rates that stay `nil` when unmeasured (`internal/llm/meter.go:92-143`, `internal/llm/meter.go:148-184`). `Stats` separates `exact`, `estimated`, `observed`, and `unmeasured` `TokenMetering`, flags `BudgetUncertain` and `TokenBudgetEnforced`, and counts `ObservedModelRequests` separately from CLI invocations (`internal/llm/meter.go:220-295`). `EndWithScope` marks agent invocations `Observed` or `Unmetered`, routes missing/partial API usage through `settleUnknownLocked`, and flags `CacheAnomaly` if `cached < 0 || cached > prompt` (`internal/llm/meter.go:470-540`). Wire parsing and prompt-cache capability detection live in `generation-and-runtime/llm-client-and-metering`.

## 4. Observability Bus, Pricing, and Run Persistence

`internal/observe` defines schema-versioned (`SchemaVersion = 1`) runtime `Event` records with canonical lifecycle types, `IsRunTerminal`, `UsageSnapshot`, `CacheSnapshot` (nullable `HitRate` and `CacheField` wire evidence), hashes-only `PrefixSnapshot`, and `BudgetSnapshot` (`internal/observe/events.go:10-130`). `Bus` assigns monotonic `Sequence` numbers, stamps defaults, invokes `SanitizeEvent`, and fans out non-blockingly into 4096-event per-sink queues; on backpressure it emits `EventLogGap` and defers terminal events instead of stalling workers, and `Close` drains within a 1-second timeout (`internal/observe/bus.go:54-226`).

`EstimateCost` separates `confirmed_billing`, `reference`, `conservative_estimate`, `subscription`, and `unmeasured` bases. `LookupPrice` matches only an exact configured route plus observed serving model with required currency, source, and effective date, and `EstimateCost` validates `replacement` vs `surcharge` cache-write accounting (`internal/observe/pricing.go:7-166`).

`Store` persists runs under `<home>/worktrees/<worktree>/runs/<run-id>/` using `fsx`-pinned directories and `0600` files (`run.json`, exclusive `events.jsonl`, and atomic `summary.json`), retaining up to `DefaultMaxRuns` (50) finished runs and capping event logs at `DefaultMaxEventsBytes` (32 MiB) (`internal/observe/store.go:102-189`, `internal/observe/store.go:204-231`). `Monitor` renders events in `auto` (TTY dashboard refreshed every 150ms, honoring `NO_COLOR`, `TERM=dumb`, and `CI`), `plain`, `jsonl`, or silent `json` modes (`internal/observe/monitor.go:15-62`). See `generation-and-runtime/observability-and-run-logs` for redaction rules, `EventWriter` caps, and JSONL diagnostics.
