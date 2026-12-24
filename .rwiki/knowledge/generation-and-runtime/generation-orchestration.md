---
schema: 1
id: generation-and-runtime/generation-orchestration
kind: workflow
title: Task Orchestration and Executors
summary: Details generate.Run lock and phase orchestration, affinity scheduling with tail work-stealing and coldPrefixGate, ModelExecutor and AgentExecutor contracts, read-only enforcement (ReadLog vs work-tree fingerprinting), external CLI presets and isolation, agentStreamParser JSONL accounting, and progressive multi-level catalog planning. Read before changing task execution, agent presets, stream parsers, or catalog expansion.
tags:
  - generation
  - orchestration
  - executors
  - agents
  - streaming
  - catalog
  - read-only
scope:
  - /internal/generate/
sources:
  - path: internal/generate/executor.go
    lines: 27-80
    hash: eb4a903ff90b91c6
    anchor: da714ac0881b42ca
  - path: internal/generate/executor.go
    lines: 86-154
    hash: eb4a903ff90b91c6
    anchor: c74723ee4c0df5f7
  - path: internal/generate/executor.go
    lines: 200-273
    hash: eb4a903ff90b91c6
    anchor: 6ae51b895540b21e
  - path: internal/generate/executor.go
    lines: 486-578
    hash: eb4a903ff90b91c6
    anchor: 0ff77e369ac6b3a5
  - path: internal/generate/executor.go
    lines: 701-738
    hash: eb4a903ff90b91c6
    anchor: b2c2d6f4e0accfc6
  - path: internal/generate/executor.go
    lines: 580-585
    hash: eb4a903ff90b91c6
    anchor: 792dddb921973dd6
  - path: internal/generate/executor.go
    lines: 633-699
    hash: eb4a903ff90b91c6
    anchor: 91ccdb6d3d94d1e1
  - path: internal/generate/executor.go
    lines: 794-830
    hash: eb4a903ff90b91c6
    anchor: 6ca9dfe4ab3d4fb0
  - path: internal/generate/run.go
    lines: 194-360
    hash: 9aeeaf8793b8d219
    anchor: 15c10010723fbcc4
  - path: internal/generate/run.go
    lines: 698-820
    hash: 9aeeaf8793b8d219
    anchor: 50c6eb0416d57393
  - path: internal/generate/scheduler.go
    lines: 33-94
    hash: 1dd39f1624c1844d
    anchor: d02b1b13e0975577
  - path: internal/generate/scheduler.go
    lines: 137-241
    hash: 1dd39f1624c1844d
    anchor: 7164cdb63e4eb3e9
  - path: internal/generate/scheduler.go
    lines: 99-135
    hash: 1dd39f1624c1844d
    anchor: c3a4c3f72c752e96
  - path: internal/generate/executor.go
    lines: 885-990
    hash: eb4a903ff90b91c6
    anchor: 8c4e46d79e5a642a
  - path: internal/generate/run.go
    lines: 1287-1371
    hash: 9aeeaf8793b8d219
    anchor: 76e21a85ea748d45
  - path: internal/generate/run.go
    lines: 1180-1251
    hash: 9aeeaf8793b8d219
    anchor: 770354932c0e5718
  - path: internal/generate/run.go
    lines: 1401-1474
    hash: 9aeeaf8793b8d219
    anchor: b364ffc7e2bacd96
  - path: internal/generate/run.go
    lines: 1483-1554
    hash: 9aeeaf8793b8d219
    anchor: 1f71a126be221607
  - path: internal/generate/run.go
    lines: 1534-1572
    hash: 9aeeaf8793b8d219
    anchor: e1f41920911d43ba
  - path: internal/generate/executor.go
    lines: 740-772
    hash: eb4a903ff90b91c6
    anchor: 6e1e79675655f429
  - path: internal/generate/executor.go
    lines: 991-1069
    hash: eb4a903ff90b91c6
    anchor: a3573855c70c124d
  - path: internal/generate/executor.go
    lines: 297-317
    hash: eb4a903ff90b91c6
    anchor: 8683ca76d56228fc
  - path: internal/generate/executor.go
    lines: 277-283
    hash: eb4a903ff90b91c6
    anchor: 0769c2fcdda4c39f
  - path: internal/generate/executor.go
    lines: 322-335
    hash: eb4a903ff90b91c6
    anchor: 3630af6e483f22b6
  - path: internal/generate/executor.go
    lines: 353-483
    hash: eb4a903ff90b91c6
    anchor: d34faef83701a801
  - path: internal/generate/executor.go
    lines: 858-884
    hash: eb4a903ff90b91c6
    anchor: b64de267990ae3df
  - path: internal/generate/executor.go
    lines: 1071-1086
    hash: eb4a903ff90b91c6
    anchor: 22f717491a8cd7b8
  - path: internal/generate/executor.go
    lines: 1099-1138
    hash: eb4a903ff90b91c6
    anchor: 82b28b53852a8be2
  - path: internal/generate/agent_output.go
    lines: 55-191
    hash: b01cabb04a2f16ea
    anchor: 9df8c0a98dfbc5a7
  - path: internal/generate/agent_output.go
    lines: 195-243
    hash: b01cabb04a2f16ea
    anchor: 33fdedc54bccb79b
  - path: internal/generate/agent_output.go
    lines: 253-267
    hash: b01cabb04a2f16ea
    anchor: 9631b832f3be7ed3
  - path: internal/generate/agent_output.go
    lines: 854-872
    hash: b01cabb04a2f16ea
    anchor: 42097d58a0f979fb
  - path: internal/generate/agent_output.go
    lines: 271-291
    hash: b01cabb04a2f16ea
    anchor: 94644bdb2bde4b6e
  - path: internal/generate/agent_output.go
    lines: 342-490
    hash: b01cabb04a2f16ea
    anchor: bac46b0745fb3722
  - path: internal/generate/agent_output.go
    lines: 502-626
    hash: b01cabb04a2f16ea
    anchor: 009aa4778bdc9de3
  - path: internal/generate/agent_output.go
    lines: 632-674
    hash: b01cabb04a2f16ea
    anchor: dc79c0e902892e11
  - path: internal/generate/agent_output.go
    lines: 676-730
    hash: b01cabb04a2f16ea
    anchor: d268cbfa3cdae9b1
  - path: internal/generate/agent_output.go
    lines: 754-815
    hash: b01cabb04a2f16ea
    anchor: f34918f61dc9e3a6
  - path: internal/generate/agent_output.go
    lines: 817-852
    hash: b01cabb04a2f16ea
    anchor: fb0e5cd71e4f6db1
  - path: internal/generate/agent_output.go
    lines: 293-340
    hash: b01cabb04a2f16ea
    anchor: efbcb7c012d56f2b
  - path: internal/generate/catalog.go
    lines: 26-100
    hash: 25e25842ac2202a0
    anchor: cd228ea131afdf6e
  - path: internal/generate/catalog.go
    lines: 1139-1221
    hash: 25e25842ac2202a0
    anchor: c547d75351e1e55d
  - path: internal/generate/catalog.go
    lines: 101-130
    hash: 25e25842ac2202a0
    anchor: c5ab2bf6ce8da72d
  - path: internal/generate/catalog.go
    lines: 1289-1396
    hash: 25e25842ac2202a0
    anchor: dc1d3d58abe3775b
  - path: internal/generate/catalog.go
    lines: 131-155
    hash: 25e25842ac2202a0
    anchor: 56f0a362eefd2293
  - path: internal/generate/catalog.go
    lines: 1465-1507
    hash: 25e25842ac2202a0
    anchor: 17560162016676f6
  - path: internal/generate/catalog.go
    lines: 156-280
    hash: 25e25842ac2202a0
    anchor: fca6705e608cc367
  - path: internal/generate/catalog.go
    lines: 1039-1068
    hash: 25e25842ac2202a0
    anchor: 6228368d62c4b9e4
  - path: internal/generate/catalog.go
    lines: 1223-1276
    hash: 25e25842ac2202a0
    anchor: a5680c3ed2b27627
  - path: internal/generate/run.go
    lines: 320-395
    hash: 9aeeaf8793b8d219
    anchor: 38783c15bef9a71d
  - path: internal/generate/catalog.go
    lines: 281-365
    hash: 25e25842ac2202a0
    anchor: 66d9a6bf258bf752
related:
  - generation-and-runtime
  - generation-and-runtime/executor-config-and-budgets
  - generation-and-runtime/llm-client-and-metering
  - generation-and-runtime/observability-and-run-logs
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:04:42Z"
scope_state:
  files: 41
  hash: 7568c3cd228ecfad
---

## Architecture Overview

`internal/generate` orchestrates locked, phased wiki generation over pluggable `Executor` implementations (`ModelExecutor` for Direct API endpoints and `AgentExecutor` for headless agent CLIs), while enforcing read-only access, metering, and live catalog planning.

```mermaid
flowchart LR
  Run["generate.Run (run.lock)"] --> Cat["PlanProgressiveCatalog (L0..MaxDepth)"]
  Cat --> Tasks["CatalogToTasks / selectTasks"]
  Tasks --> Phase["runPhaseAffinity (buildAffinityQueues)"]
  Phase --> Gate["coldPrefixGate (W1 stagger)"]
  Gate --> Task["runner.runTask (prepare / Draft / Repair)"]
  Task --> Model["ModelExecutor (ReadLog + authorizeEvidence)"]
  Task --> Agent["AgentExecutor (Presets + Fingerprint)"]
  Agent --> Parser["agentStreamParser (codex/omp/agy JSONL)"]
  Model --> Meter["llm.Meter"]
  Parser --> Meter
  Task --> Submit["runner.submitAttempt (eng.Submit + RunWrites)"]
```

## Executor Interfaces and Implementations

`Executor` defines `Name`, `By`, `Begin(req, log) Session`, `Meter`, and `VerifiesReads`, while `Session` defines `Draft` and `Repair`; optional capabilities are exposed through `MetaProvider` (`Meta() ExecutorMeta`), `ObserverAware` (`SetObserver(*observe.Bus)`), and `TextCompleter` (`CompleteText(ctx, systemPrompt, userPrompt, cacheKey)`) (`internal/generate/executor.go:27-80`). Failures wrap `ErrExecutor`.

- **`ModelExecutor`** (`internal/generate/executor.go:86-154`): Built via `NewModelExecutorFromProfile`, defaulting `ContextTokens` to 64000, `MaxOutputTokens` to 8192, and `MaxSteps` to 12, and scaling `MaxToolOutput`/`MaxTurnToolOutput` from `MaxToolBytes` (`1x`/`2x`). It calls `llm.ValidateCacheConfig`, reports `VerifiesReads() == true`, implements `CompleteText` as a single tool-free completion, and caps `modelSession.Repair` at `min(o.MaxSteps, 8)` (`internal/generate/executor.go:200-273`).
- **`AgentExecutor`** (`internal/generate/executor.go:486-578`): Runs a separate headless CLI process for each draft and repair, reports `VerifiesReads() == false`, records `ObservedModel` under `obsMu`, and supports `CompleteText` with `noTools: true` (`internal/generate/executor.go:701-738`). `agentSession` (`internal/generate/executor.go:580-585`) keeps a private `agy` conversation, reset by `Draft`; its `run` selects split system-prefix + task prompt for `omp-json` (adding `ompReadGuidance` and a cache key when `OMPCacheMode` is set) or combined `AgentPrompt` (`internal/generate/executor.go:633-699`). When `Spec.ResumeAGYRepairs` is set, later repair turns reuse the conversation with a repair-only prompt and `--conversation <id>` instead of resending the task and previous reply (`internal/generate/executor.go:633-699`, `internal/generate/executor.go:794-830`). `sharesOMPPrefix()` is true when `OMPCacheMode` is non-empty and not `off` (`internal/generate/executor.go:633-699`).

## Run Orchestration and Scheduling

1. **Lock and setup**: `Run` defaults `Concurrency` to 2, `Repairs` to 1 (negative clamped to 0), and `Strategy` to `prefix-affinity`. Unless `DryRun`, it acquires a non-blocking `flock.TryLockInRoot` on `run.lock` (returning `ErrRunActive` if held), writes `ProgressSnapshot`, runs `eng.Plan`, and optionally plans or evolves a progressive catalog (`internal/generate/run.go:194-360`).
2. **Phase execution**: `Run` initializes `coldPrefixGate`, wires `ObserverAware` to `observe.Bus`, groups selected tasks by ascending `Phase`, and runs each phase through `r.runPhaseAffinity` (`internal/generate/run.go:698-820`).
3. **Affinity queues and work-stealing**: `taskAffinityGroup` groups IDs by the first two `/` segments (splitting the second on `-` or `_`, falling back to `Kind` or ID); `buildAffinityQueues` assigns largest groups first (alphabetical tie-break) to the shortest worker queue (`internal/generate/scheduler.go:33-94`). Under `SchedulePrefixAffinity` or `ScheduleModuleGroup`, idle workers steal from the **tail** of the longest sibling queue to preserve front prefix locality (`internal/generate/scheduler.go:137-241`). `ScheduleIndependent` uses a flat channel.
4. **Cold-prefix staggering**: When the executor shares a prefix—an embedded `*ModelExecutor`, or an `*AgentExecutor` with `sharesOMPPrefix()`—and runs with `SchedulePrefixAffinity` and `nWorkers > 1`, `coldPrefixGate` (default 15s, no synthetic warmup) holds sibling workers until `W1` settles its first attempt via `llm.WithAttemptSettled` or finishes (`internal/generate/scheduler.go:99-135`, `internal/generate/scheduler.go:137-241`). Shared-prefix OMP agents call `llm.SignalAttemptSettled(ctx)` when an `EventAgentTurnCompleted` event arrives (`internal/generate/executor.go:885-990`).
5. **Task lifecycle and repairs**: `prepare` locks the engine, clears `rev` for `plan.ActionCreate` (preventing overwrites of concurrently created entries), loads `Editable` and carried unchanged evidence for updates, computes the external-agent read-hint window via `agentReadLimits`, sorts stale source diffs by path before concatenating them, and snapshots SHA hashes for up to 2000 `Read` and scope files (`internal/generate/run.go:1287-1371`). `runTask` executes `Draft`, validates via `submitAttempt`, runs targeted (`planTargetedRepair`) or full-entry `Repair` rounds up to `o.Repairs`, stops on `store.ErrConflict` (`publication_conflict`), and refreshes `snapshot` hashes whenever `engine.CodeSourceChanged` occurs; that condition also clears an `*agentSession`'s stored `agy` conversation so repairs cannot rely on superseded file contents (`internal/generate/run.go:1180-1251`).

## Read-Only Enforcement

- **Embedded models (`ReadLog`)**: `modelSession.run` updates `log.setActiveReadStates(res.VisibleToolStates("read_file"))` (`internal/generate/executor.go:200-273`). Inside `submitAttempt`, `VerifiesReads()` fails closed when `ReadLog` is nil and attaches `authorizeEvidence`, which checks every non-carried resolved source against `log.missingActiveRanges` (whole-file citations require lines `1..total`), returning `CodeSourceUnread` or `engine.CodeSourceChanged` if `log.hasOtherReadVersion` or `carried.changedVersion` matches (`internal/generate/run.go:1401-1474`, `internal/generate/run.go:1483-1554`).
- **External agents (work-tree fingerprinting)**: `submitAttempt` passes `snapshot` as `ReadHashes` while `RunWrites` records initial and published `store.EntryState` under `r.writes.mu` so sibling publications do not trigger false failures (`internal/generate/run.go:1534-1572`). `invokeWithOptions` fingerprints the tree before execution (`agent_fingerprint_before`) and again afterward under `context.WithoutCancel` with a 15s timeout (skipped when `opts.noTools`), returning `agent_tree_modified` on any mismatch even after cancellation or timeout (`internal/generate/executor.go:740-772`, `internal/generate/executor.go:991-1069`).

## Agent Presets, Isolation, and Invocation

`Presets` defines read-only headless commands for six CLIs (`internal/generate/executor.go:297-317`):

| Preset | Format | Key read-only / isolation flags |
|---|---|---|
| `codex` | `codex-json` | `exec --sandbox read-only --ephemeral --skip-git-repo-check --ignore-rules --color never --json -C {dir} -o {out} -` |
| `claude` | text | `-p --permission-mode plan --output-format text` |
| `opencode` | text | `run --agent plan --pure --dir {dir} {prompt}` |
| `omp` | `omp-json` | `-p --mode json --no-session --no-tools --no-extensions --no-lsp --no-prewalk --no-rules --no-skills --no-context-files --cwd {dir}`; stdin prompts; `OMPCacheMode: llm.CacheModeAuto` |
| `agy` | `agy-json` | `--mode plan --input-format stream-json --output-format stream-json --disable-slash-commands --settings <agyReadOnlySettings>`; `ResumeAGYRepairs: true` |
| `cursor` | text | `-p --mode ask --output-format text --workspace {dir} {prompt}` |

The `omp` preset omits `{prompt}` so prompts arrive on stdin at every size; draft/repair invocations inject `--tools read,grep,glob` (not `CompleteText`). The `agy` preset also sets `ResumeAGYRepairs: true`.

In `agy >= 1.6.3` headless `stream-json` mode, `ask` rules abort the turn immediately; `agyReadOnlySettings` explicitly denies `mcp(*)`, `command(*)`, and `write_file(*)` so the model falls back to built-in read-only tools (`internal/generate/executor.go:277-283`).

`ResolveAgent` checks `cfg.Executors`, legacy `cfg.Agents`, then `Presets` (`internal/generate/executor.go:322-335`). `BuildAgentSpecE` rejects leading-dash overrides and unsupported flags instead of silently dropping them: `codex` supports model/effort/profile (`-m`, `-c model_reasoning_effort=...`, `-p`), `omp` supports `--model`/`--thinking`/`--profile` and applies a profile `Cache.Enabled` value to `OMPCacheMode`, `claude` and `opencode` support `--model` only, `agy` supports `--model`/`--effort`, and custom commands, legacy agents, and `cursor` reject overrides; `ResumeAGYRepairs` is disabled when `Cache.Enabled` is `"off"` (`internal/generate/executor.go:353-483`).

`invokeWithOptions` handles prompt sizing, overlays, subprocess execution, and settlement:
- **Prompt and prefix delivery**: Prompts using `{prompt}` that exceed `maxArgvPrompt` (32 KiB) write `@<tmp>/prompt.md` (`0600`) when `supportsPromptFile()`, else fail with `agent_prompt_limit` (`internal/generate/executor.go:740-772`). The built-in `omp` and `agy` presets omit `{prompt}` and receive stdin; `agy-json` encodes it as `{"event":"user","message":{"content":prompt}}\n` via `encodeAGYStreamInput` (`internal/generate/executor.go:858-884`, `internal/generate/executor.go:1071-1086`). When `supportsSystemPromptFile()` (`omp-json`), it writes the system prefix and passes `--append-system-prompt`, always adds missing `--no-extensions`, `--no-skills`, `--no-rules`, `--no-context-files`, `--no-lsp`, and `--no-prewalk`, adds `--no-tools` plus `--thinking=off` for `noTools`, and otherwise injects `--no-tools --tools read,grep,glob` when `OMPCacheMode != ""` or tool flags are absent plus `--config <tmp>/omp-overlay.yml` (`internal/generate/executor.go:794-830`). Overlay generation fails with `agent_temp_dir` if unwritable and sets `readLineNumbers: true`, `read.defaultLimit` from `agentReadLimits(MaxReadLines)`, `read.summarize.enabled: true` with `minTotalLines: target+1`, `unfoldUntil: 0`, and compaction thresholds at 80%/50%/60% of `ContextTokens` when set (`internal/generate/executor.go:633-699`, `internal/generate/executor.go:794-830`). When `sharesOMPPrefix()` and a cache key is present, it adds `--prompt-cache-key` derived from SHA-256 of the cache key and command arguments; a resumed `agy` conversation adds `--conversation <id>` and never `--continue` (`internal/generate/executor.go:794-830`).
- **Environment isolation**: `environment()` inherits user CLI authentication, strips `RWIKI_LLM_*`, `REPOWIKI_LLM_*`, and `StripEnv`, sets `RWIKI_AGENT=1`, `OPENVIKING_MEMORY_ENABLED=false`, and `OPENVIKING_BYPASS_SESSION=1` (unless overridden by `Spec.Env`), then applies `Spec.Env` (`internal/generate/executor.go:1099-1138`).
- **Limits and error codes**: `cmd.Stderr` is discarded, `WaitDelay` is 10s, default timeout is 0 (no per-task timeout), and `maxAgentOutput` is 8 MiB (applied to plain stdout and `{out}` reads via `fsx.OpenRealDir`/`ReadRegularInRoot`) (`internal/generate/executor.go:701-738`, `internal/generate/executor.go:858-884`, `internal/generate/executor.go:991-1069`). Budget dispatch counts 1 invocation via `meter.Dispatch(&scope, 0, 0)`, then records post-hoc usage and observed turn/tool counts (`internal/generate/executor.go:885-990`). Failure codes include `agent_prompt_limit`, `agent_temp_dir`, `agent_prompt_encode`, `agent_start`, `agent_fingerprint_before`, `agent_fingerprint_after`, `agent_tree_modified`, `agent_timeout`, `agent_canceled`, `agent_exit`, `agent_session_failed`, `agent_conversation_mismatch`, `agent_stdout_limit`, and `agent_output_file`; on a resumed `agy` repair, a result error fails the invocation even if text is present, a missing or mismatched conversation confirmation fails with `agent_conversation_mismatch`, and any conversation ID in the error is replaced with `observe.SessionLabel` (`internal/generate/executor.go:991-1069`).

## Incremental JSONL Stream Parsing

`agentStreamParser` streams `codex-json`, `omp-json`, and `agy-json` output while capping retained bytes at `maxAgentStream` (`4 * maxAgentOutput`, 32 MiB; excess is drained and sets `agent_stream_limit`) and individual lines/answers at `maxAgentOutput` (8 MiB; `agent_line_limit`, `agent_answer_limit`). Malformed lines set `agent_invalid_jsonl`; `exec.ErrWaitDelay` sets `agent_stdout_timeout` (`internal/generate/agent_output.go:55-191`). For `agy-json`, it also carries resume state (`agyPrior`, `agyInitID`, `agyCompleted`) consumed by `feedAGYLine` (`internal/generate/agent_output.go:55-191`).

- **Multi-session tracking and dedup**: `setSession` swaps per-session usage in `sessions` keyed by native thread/session/conversation ID; `Result()` sums across all sessions, propagates `UsagePartial`, and clears `ObservedModel` when `mixedModels` is set (`internal/generate/agent_output.go:195-243`). `duplicate(kind, id)` keys `activeSession + "\x00" + kind + "\x00" + id` (`internal/generate/agent_output.go:253-267`).
- **Deltas vs cumulative snapshots**: `addTurnUsage` adds per-turn deltas (marking `UsagePartial` if `rsn > out`) (`internal/generate/agent_output.go:854-872`), while `snapshot` acts as a high-water mark that ignores regressions (`in < PromptTokens || out < CompletionTokens`) and flags `UsagePartial` on invalid or decreasing measured cache counts (`internal/generate/agent_output.go:271-291`).
- **Format specifics**:
  - `codex-json`: Parses `thread.started`, `turn.started`/`completed`/`failed`, `thread.completed`/`session.completed`, and `item.completed` (`agent_message` text, non-`reasoning` items as tool calls); adds non-cumulative `turn.completed.usage`, snapshots `total_usage` or cumulative usage (`internal/generate/agent_output.go:342-490`).
  - `omp-json`: Normalizes `input` by adding `cacheRead + cacheWrite`, replays `agent_end.messages` only when `ObservedModelRequests == 0`, and snapshots `agent_end.message` only if `Cumulative || !usageKnown` (`internal/generate/agent_output.go:502-626`).
  - `agy-json`: Normalizes `input_tokens` by adding `cache_read_tokens`, buffers `text_delta` per `step_index`, counts `tool` steps on `DONE`, records `agent_response` on `DONE`/`ERROR`/`FAILED`, and snapshots `result.usage`. Conversation-resume accounting is stateful: `agyConversation` is private per `agentSession`, `feedAGYLine` rejects any ID differing from the resumed conversation with `agent_conversation_mismatch`, tracks `agyInitID`/`agyCompleted`, and `saveAGYConversation` persists the conversation only after a single-session success with measured usage; for multi-turn results, `agySnapshot` subtracts prior-process usage and flags `UsagePartial` when reconciliation is invalid (`internal/generate/agent_output.go:632-674`, `internal/generate/agent_output.go:676-730`, `internal/generate/agent_output.go:754-815`, `internal/generate/agent_output.go:817-852`).
- **Observed usage telemetry**: `snapshotAgentEvent` labels reported usage `llm.MeteringObserved` with `Estimated: r.UsagePartial` and sets `llm.CacheTelemetryMeasured` (with `HitRate`) only when `CacheMeasured && !UsagePartial` (`internal/generate/agent_output.go:293-340`).

## Progressive Multi-Level Catalog Planning

`PlanProgressiveCatalog` builds a multi-level wiki tree via `TextCompleter`, clamping `MaxDepth` (default 3, max 4), `MaxEntries` (default 48), `Concurrency` (default 3, max 4), and `Language` (default `"en"`) (`internal/generate/catalog.go:26-100`).

1. **Repo digest and Level 0**: `buildRepoDigest` summarizes up to 65 top-2-level directory buckets plus root README and up to 2 manifests (`internal/generate/catalog.go:1139-1221`). Using `cacheKey + ":catalog"`, Level 0 calls `CompleteText`, parses JSON via `parseCatalogNodes` (strips code fences; accepts `{"nodes": [...]}` or bare arrays), and sanitizes up to 12 entries via `sanitizeCatalogNode` (`internal/generate/catalog.go:101-130`, `internal/generate/catalog.go:1289-1396`). If no `overview` node exists, one is prepended at order 0 using `fallbackReadFiles` (`internal/generate/catalog.go:131-155`, `internal/generate/catalog.go:1465-1507`).
2. **Bounded concurrent expansion**: For each `level` from 1 to `maxDepth`, it stops at `maxEntries`, picks `level-1` expandable non-`overview` parents meeting `shouldExpandNode` thresholds (L1: `codeFiles >= 6 || subdirs >= 2`; L2: `>= 18 && subdirs >= 2`; L3+: `>= 45 && subdirs >= 2`), and expands them concurrently using a semaphore of size `conc` (`internal/generate/catalog.go:156-280`, `internal/generate/catalog.go:1039-1068`). Each worker builds a `buildScopeDigest` (max 75 dirs), caps children at `min(6, remaining)`, clears `Expandable` at `level >= maxDepth`, and stops early if `addedAtLevel == 0` (`internal/generate/catalog.go:1223-1276`).
3. **Live updates and task mapping**: `onUpdate` fires before and after Level 0, before each expansion wave, and after each parent finishes; `generate.Run` persists `ProgressSnapshot` and incomplete `catalog.json` snapshots on every callback (`internal/generate/run.go:320-395`). Finally, `overview.Uses` is recomputed from sibling Level 0 IDs, and `CatalogToTasks` maps `overview` to Phase 0, L0 to Phase 1, L1 to Phase 2, and L2+ to Phase 3 (`internal/generate/catalog.go:281-365`).
