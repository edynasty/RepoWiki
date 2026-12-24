---
schema: 1
id: generation-and-llm
kind: module
title: Generation Pipeline, LLM Executors & Observability
summary: 'How knowledge entries are (re)generated: task planning and progressive catalog, the embedded tool-calling agent loop with context epochs, the unified executor profiles (interactive skill, agent CLI, direct API), and runtime observability (event bus, progress, pricing, redaction). Read it before changing generation, executor selection, prompt caching, or runtime metering.'
tags:
  - generation
  - executor
  - llm
  - tool-loop
  - observability
  - pricing
  - catalog
  - sse
  - redaction
scope:
  - /internal/generate/
  - /internal/llm/
  - /internal/observe/
sources:
  - path: internal/generate/executor.go
    lines: 27-80
    hash: eb4a903ff90b91c6
    anchor: da714ac0881b42ca
  - path: docs/AGENT_INTEGRATION.md
    lines: 1-15
    hash: b9f12cd4706c2894
    anchor: d085ad35efbc2c11
  - path: docs/AGENT_INTEGRATION.md
    lines: 11-15
    hash: b9f12cd4706c2894
    anchor: 12ab1b4313e35f54
  - path: docs/AGENT_INTEGRATION.md
    lines: 57-87
    hash: b9f12cd4706c2894
    anchor: 29a046ae250307ea
  - path: internal/generate/executor.go
    lines: 27-40
    hash: eb4a903ff90b91c6
    anchor: 0bf322a27d57ad1f
  - path: internal/generate/executor.go
    lines: 50-77
    hash: eb4a903ff90b91c6
    anchor: afec8ac22a7cd618
  - path: internal/generate/executor.go
    lines: 86-96
    hash: eb4a903ff90b91c6
    anchor: e58166afbcc5a5a9
  - path: internal/generate/executor.go
    lines: 485-512
    hash: eb4a903ff90b91c6
    anchor: ae8cf48325ba4c58
  - path: internal/generate/executor.go
    lines: 637-662
    hash: eb4a903ff90b91c6
    anchor: 788f45c61b87b71c
  - path: internal/generate/executor.go
    lines: 633-635
    hash: eb4a903ff90b91c6
    anchor: 4287d81e27b4949c
  - path: internal/generate/executor.go
    lines: 799-829
    hash: eb4a903ff90b91c6
    anchor: e706199e9a77cc9a
  - path: internal/generate/executor.go
    lines: 664-699
    hash: eb4a903ff90b91c6
    anchor: f1e8a60043503105
  - path: internal/generate/executor.go
    lines: 794-798
    hash: eb4a903ff90b91c6
    anchor: a9d783f0e1adde87
  - path: internal/generate/executor.go
    lines: 721-738
    hash: eb4a903ff90b91c6
    anchor: e35761030fd19e99
  - path: internal/generate/executor.go
    lines: 277-317
    hash: eb4a903ff90b91c6
    anchor: d09cc989bb7e1ce6
  - path: internal/generate/executor.go
    lines: 319-483
    hash: eb4a903ff90b91c6
    anchor: ab3b90d94359b8bc
  - path: internal/generate/executor.go
    lines: 870-880
    hash: eb4a903ff90b91c6
    anchor: e9f352dac5515d6b
  - path: internal/generate/executor.go
    lines: 1017-1045
    hash: eb4a903ff90b91c6
    anchor: c1af13f9b8c5914e
  - path: internal/generate/run.go
    lines: 1687-1734
    hash: 9aeeaf8793b8d219
    anchor: 80a934633e2f5c27
  - path: internal/generate/run.go
    lines: 1791-1803
    hash: 9aeeaf8793b8d219
    anchor: b268c7dd71a65aef
  - path: internal/generate/run.go
    lines: 194-315
    hash: 9aeeaf8793b8d219
    anchor: 9c95a5eb3dba6b6b
  - path: internal/generate/run.go
    lines: 759-771
    hash: 9aeeaf8793b8d219
    anchor: 811780f6d34f2edb
  - path: internal/generate/catalog.go
    lines: 56-301
    hash: 25e25842ac2202a0
    anchor: d29d3c1b1b902b22
  - path: internal/generate/run.go
    lines: 315-404
    hash: 9aeeaf8793b8d219
    anchor: b14bb0587ae4e096
  - path: internal/generate/run.go
    lines: 406-641
    hash: 9aeeaf8793b8d219
    anchor: e20fbbb5449aea42
  - path: internal/generate/catalog.go
    lines: 307-365
    hash: 25e25842ac2202a0
    anchor: a71c42c6ebc36ac7
  - path: internal/generate/run.go
    lines: 56-125
    hash: 9aeeaf8793b8d219
    anchor: 9f392d78d7bbf748
  - path: internal/generate/run.go
    lines: 1131-1251
    hash: 9aeeaf8793b8d219
    anchor: 0b319a2c16f0b637
  - path: internal/generate/prompt.go
    lines: 114-130
    hash: e03a3af0c64f4879
    anchor: d2e674d2f1c1c053
  - path: internal/generate/executor.go
    lines: 238-249
    hash: eb4a903ff90b91c6
    anchor: f69fa077c0723e54
  - path: internal/generate/prompt.go
    lines: 132-149
    hash: e03a3af0c64f4879
    anchor: 8879d5fe56ae10f8
  - path: internal/generate/prompt.go
    lines: 162-168
    hash: e03a3af0c64f4879
    anchor: 2fc5ab76e2768255
  - path: internal/generate/prompt.go
    lines: 162-222
    hash: e03a3af0c64f4879
    anchor: a08aff4c432268de
  - path: internal/generate/prompt.go
    lines: 225-296
    hash: e03a3af0c64f4879
    anchor: 16ea09d02e729b1c
  - path: internal/generate/run.go
    lines: 1292-1300
    hash: 9aeeaf8793b8d219
    anchor: aa08fdbaa04e76af
  - path: internal/generate/run.go
    lines: 1330-1343
    hash: 9aeeaf8793b8d219
    anchor: cac0ee96a7e32e97
  - path: internal/generate/prompt.go
    lines: 300-305
    hash: e03a3af0c64f4879
    anchor: be13387a3e7d980d
  - path: internal/generate/prompt.go
    lines: 323-351
    hash: e03a3af0c64f4879
    anchor: 614aff157a7ead15
  - path: internal/llm/loop.go
    lines: 111-138
    hash: 96bc33852642d363
    anchor: f57d58c7d78cca29
  - path: internal/generate/tools.go
    lines: 541-680
    hash: d3667a4978302c24
    anchor: 4bcfdc4ee032c4b5
  - path: internal/generate/tools.go
    lines: 94-141
    hash: d3667a4978302c24
    anchor: 8327503482ff9297
  - path: internal/llm/loop.go
    lines: 14-26
    hash: 96bc33852642d363
    anchor: 49b0d0d70624572f
  - path: internal/generate/tools.go
    lines: 384-422
    hash: d3667a4978302c24
    anchor: ae2ffd23b37cbd5c
  - path: internal/generate/run.go
    lines: 1399-1474
    hash: 9aeeaf8793b8d219
    anchor: afaa1f3a3ee91054
  - path: internal/llm/loop.go
    lines: 249-600
    hash: 96bc33852642d363
    anchor: ee6231b88731b7bd
  - path: internal/llm/loop.go
    lines: 152-156
    hash: 96bc33852642d363
    anchor: 09a6292727da2869
  - path: internal/llm/client.go
    lines: 395-432
    hash: 434ede4d1c4334eb
    anchor: 8c0270cd7f2f42ed
  - path: internal/llm/client.go
    lines: 521-532
    hash: 434ede4d1c4334eb
    anchor: 3620248c4a621bc4
  - path: internal/llm/sse.go
    lines: 1-112
    hash: 507d07f631421c37
    anchor: 912573af18c4a65b
  - path: internal/llm/responses.go
    lines: 8-90
    hash: bffe388a2bb244a5
    anchor: 4fe0bb4bc48b5f38
  - path: internal/llm/client.go
    lines: 602-826
    hash: 434ede4d1c4334eb
    anchor: cbde23892314e3dc
  - path: internal/observe/bus.go
    lines: 35-128
    hash: f2c3196db633954a
    anchor: cc5d2b1746ef6ef2
  - path: internal/observe/store.go
    lines: 36-64
    hash: 9056ba85db2de068
    anchor: ab08987377049f8d
  - path: internal/observe/progress.go
    lines: 14-83
    hash: f385bd7480d46d04
    anchor: 6edfb072b5bd2d60
  - path: internal/observe/pricing.go
    lines: 79-165
    hash: 1253f40104fe402c
    anchor: 21c8b6c1d934a770
  - path: internal/observe/pricing.go
    lines: 71-74
    hash: 1253f40104fe402c
    anchor: 97a4b40b3fa07364
  - path: internal/observe/redact.go
    lines: 36-52
    hash: a027b13aee43b56a
    anchor: 23d02ff9b46a2f13
  - path: internal/observe/redact.go
    lines: 54-66
    hash: a027b13aee43b56a
    anchor: 00157454caced5a7
  - path: internal/observe/redact.go
    lines: 88-95
    hash: a027b13aee43b56a
    anchor: c2bb66409c274569
  - path: internal/generate/agent_output.go
    lines: 53-98
    hash: b01cabb04a2f16ea
    anchor: 14efd141f4a441f0
  - path: internal/generate/agent_output.go
    lines: 632-852
    hash: b01cabb04a2f16ea
    anchor: e6c41ca59ea05a1f
related:
  - architecture
  - cli-interface
  - knowledge-engine
  - knowledge-engine/engine-and-retrieval
  - knowledge-engine/discovery-and-planning
  - knowledge-engine/knowledge-entry-contract
  - knowledge-engine/evidence-and-freshness
  - storage-and-policy/project-discovery-and-config
  - storage-and-policy/ignore-policy-and-secrets
  - storage-and-policy/transactional-knowledge-store
  - storage-and-policy/atomic-io-and-file-locking
  - git-sync-and-hooks/git-hooks-and-event-journal
  - generation-and-runtime/executor-config-and-budgets
  - generation-and-runtime/llm-client-and-metering
  - generation-and-runtime/observability-and-run-logs
  - skills-workspace-export/rwiki-skill-and-install
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T124859Z-b86321
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T13:12:32Z"
scope_state:
  files: 75
  hash: 7d7aae74b7fbc87e
---

## Responsibility

This entry covers `internal/generate` (task execution, executors, prompts, tool loop, catalog planning), `internal/llm` (OpenAI-compatible HTTP client, tool loop, SSE parsing, metering, responses protocol), and `internal/observe` (runtime event bus, progress files, redacted JSONL logs, run records, reference pricing). All three execution modes from `docs/AGENT_INTEGRATION.md:1-15` — interactive skill, agent CLI executor, direct API executor — share the same contract: plan → draft → validate → publish.

## Execution modes and executor profiles

`docs/AGENT_INTEGRATION.md:11-15` defines who spends the model budget in each mode; `docs/AGENT_INTEGRATION.md:57-87` lists the agent CLI presets (codex, omp, claude, opencode, agy, cursor, custom command).

The unified `Executor` interface is `internal/generate/executor.go:27-40`: `Name`, `By` (publish author), `Begin` (starts a `Session` with `Draft`/`Repair`), `Meter`, and `VerifiesReads` — the flag that says whether RepoWiki can observe the executor's own file reads (embedded model executor: yes; external agent CLI: no, only the work-tree fingerprint applies). `MetaProvider`, `ObserverAware`, and `TextCompleter` are optional interfaces (`internal/generate/executor.go:50-77`); `TextCompleter` provides single-shot completions for catalog planning.

- `ModelExecutor` (`internal/generate/executor.go:86-96`) targets direct API endpoints (`openai-chat` / `openai-responses`) via `userconfig.ExecutorProfile`; `NewModelExecutorFromProfile` wires the client, loop options, cache identity, and input limits.
- `AgentExecutor` (`internal/generate/executor.go:485-512`) runs a separate headless CLI process for each draft and repair; `StripEnv` removes model-credential variables, `Fingerprint` verifies read-only behavior, and for entry calls the omp overlay sets `read.defaultLimit` to the read target and enables summarization for larger files (`minTotalLines: target+1`, `unfoldUntil: 0`) plus compaction (`buildOmpOverlayYAML`, `internal/generate/executor.go:637-662`); explicit line ranges still return source text. The overlay and `--tools read,grep,glob` are applied via `invokeWithOptions` only for entries (not `CompleteText`), and `sharesOMPPrefix()` gates a deterministic `--prompt-cache-key` (`internal/generate/executor.go:633-635`, `internal/generate/executor.go:799-829`).
- `AgentSession.Draft`/`Repair` (`internal/generate/executor.go:664-699`) delegate to `run`: omp gets `agentStaticPrefix` as a system prefix plus `TaskPrompt`; when `OMPCacheMode` is set, `run` includes `ompReadGuidance` and passes `req.PromptCacheKey`; other agents get `AgentPrompt`; full-prompt repairs append the previous draft and `RepairPrompt`. With `ResumeAGYRepairs`, `Draft` resets a per-session `agyConversation`, and a repair with a saved conversation ID sends only `RepairPrompt` using `--conversation` instead of resending the draft (`internal/generate/executor.go:794-798`).
- `AgentExecutor.CompleteText` (`internal/generate/executor.go:721-738`) runs catalog planning with `noTools` and passes `cacheKey` when OMP prompt files are supported; `invokeWithOptions` disables tools/extensions/skills/rules/context files/LSP/prewalk, sets `--thinking=off` when `--thinking` is absent, and skips the entry read overlay (`internal/generate/executor.go:799-829`).

Preset override logic: `agyReadOnlySettings` and `Presets` (`internal/generate/executor.go:277-317`), `ResolveAgent` and `BuildAgentSpecE` (`internal/generate/executor.go:319-483`) map `type: agent` profiles to concrete `userconfig.Agent` commands; unsupported model/effort/profile overrides fail loudly rather than being silently ignored. The `agy` preset runs `--input-format stream-json --output-format stream-json --disable-slash-commands --settings` with `agyReadOnlySettings` denying `mcp(*)`, `command(*)`, and `write_file(*)` (so headless `agy >= 1.6.3` returns recoverable tool errors instead of aborting on `ask`-governed tools; `OutputFormat: "agy-json"`), supports `--model` and `--effort` overrides (rejecting `cliProfile`), and encodes prompts onto stdin via `encodeAGYStreamInput` (`internal/generate/executor.go:870-880`). It also sets `ResumeAGYRepairs: true`, which `BuildAgentSpecE` keeps only when `prof.Cache.Enabled` is not `off`. The `omp` preset omits `{prompt}` (stdin at every prompt size), adds `--tools read,grep,glob` only for entries, and sets `OMPCacheMode: llm.CacheModeAuto`; `prof.Cache.Enabled` overrides that mode, and `sharesOMPPrefix()` is false when it is empty or `llm.CacheModeOff` (`internal/generate/executor.go:277-317`, `internal/generate/executor.go:319-483`, `internal/generate/executor.go:633-635`, `internal/generate/executor.go:799-829`). In `invokeWithOptions` (`internal/generate/executor.go:1017-1045`), a non-empty `parsed.ResultError` is appended to `agent_exit` messages on a non-zero exit code; on zero exit it fails with `agent_session_failed` when `parsed.Text` is blank or a repair conversation is being resumed. `agent_conversation_mismatch` stream errors fail immediately, and a resumed agy repair must confirm `agyCompleted` or fail with the same code before the conversation is saved.

Read-only verification for external agents uses `WorkTreeFingerprint` (`internal/generate/run.go:1687-1734`), which hashes `HEAD`, uncommitted `Status` paths (excluding `.rwiki`/`.repowiki`), `hashGitMetadata`, and internal `.rwiki` state (or all `eng.Root.Files` plus internal `.rwiki` state for non-git projects). Internal state is hashed by `hashProjectInternalState` (`internal/generate/run.go:1791-1803`), which covers `eng.P.Dir()` and, when running from a detached worktree backed by a separate canonical `eng.P.StoreDir()`, hashes both the worktree `.rwiki` directory (with `writes == nil`) and the canonical store directory (with `RunWrites` expectations).

## Catalog planning and task scheduling

`Run` (`internal/generate/run.go:194-315`) configures `obsStore` with `SetPortableDir(eng.P.StoreDir())` and `SetPortableAuthoritative(eng.P.Config.SyncEnabled())`, plans via `eng.Plan`, writes a `ProgressSnapshot` (populating `Branch` via `eng.P.EffectiveBranch(ctx)`) to `progress.json`, and optionally drives `PlanProgressiveCatalog` when `ProgressiveCatalog` is enabled (reusing an existing complete `catalog.json` for the same language unless `ReplanCatalog` is set, skipping initial planning when `CreateOnlyEvolved` is true, and passing `eng.P.PromptCacheRoot()` and `CustomPrompt` into `buildPromptCacheKey` and catalog planning; `r.promptCacheKey` in `internal/generate/run.go:759-771` also keys on `eng.P.PromptCacheRoot()` and `r.projectContext` built from `activeCatalog`). `PlanProgressiveCatalog` (`internal/generate/catalog.go:56-301`) builds a Qoder-style multi-level catalog by calling `TextCompleter.CompleteText` at Level 0, then expanding expandable parents to Levels 1..MaxDepth; each level streams into `progress.json` and persists `catalog.json` for Pause/Resume (`internal/generate/run.go:315-404`).

When a saved progressive catalog already exists and `ReplanCatalog` is false (`internal/generate/run.go:406-641`), `Run` runs `DetectCatalogDrift` and supports two incremental updates via `EvolveProgressiveCatalog`: single-entry semantic mounting when `effectiveOnly` names an uncovered `plan.Module` (checked via `FindCatalogCoveringNode`, `AllowRemovals: false`, remapping `effectiveOnly` to added/updated IDs), and structural catalog evolution when `effectiveOnly` is empty, `drift.HasChanges()` is true, and either `EvolveCatalog` is set or `update` runs with `plan.ActionCreate` and `!o.NoEvolveCatalog` (`AllowRemovals: true`, tracking `evolvedAdded`, `evolvedUpdated`, `evolvedRemoved`, and `evolvedRefreshOverview`). It then converts `cat` via `CatalogToTasks` — skipping existing entries unless `effectiveOnly`, `ReplanCatalog`, `evolvedUpdated`, or `evolvedRefreshOverview` applies, marking existing entries `ActionExtend` (when `evolvedUpdated`) or `ActionRefresh`, filtering new creates to `evolvedAdded` under `CreateOnlyEvolved`, preserving baseline refresh/extend tasks unless in `evolvedRemoved` — and finally appends any existing entries listed in `ForceIDs` as `ActionRefresh`. `CatalogToTasks` (`internal/generate/catalog.go:307-365`) converts catalog nodes into `plan.Task`s (assigning `overview` to Phase 0, L0 to Phase 1, L1 to Phase 2, and L2+ to Phase 3; omitting `Scope` for `overview` and sanitizing others via `sanitizeScopes`; and defaulting `Uses` from `l0Chapters` for `architecture`, `childrenByParent`, or `ParentID`); `scopeStats`, `buildRepoDigest`, `buildScopeDigest`, `buildLevel0Prompt`, `buildChildLevelPrompt`, `parseCatalogNodes`, `sanitizeCatalogNode`, and `fallbackReadFiles` handle scope statistics, digest rendering, and LLM output validation.

Task scheduling: `Options` (`internal/generate/run.go:56-125`) exposes `Concurrency`, `Strategy` (`prefix-affinity`, `independent`, `module-group`), `ColdStartStaggerTimeout`, `ProgressiveCatalog`, `CatalogMaxDepth`, `ReplanCatalog`, `EvolveCatalog`, `CreateOnlyEvolved`, `ForceIDs`, `NoEvolveCatalog`, `MaxReadLines`, `MaxToolBytes`, `ContextTokens`, `CustomPrompt`, and `Progress`. `runTask` (`internal/generate/run.go:1131-1251`) allocates a session ID, affinity group, emits lifecycle events, prepares the request, calls `Draft`, and on rejection loops through up to `Repairs` correction rounds (`full_entry` or `targeted_section`) before marking the task rejected. On `CodeSourceChanged`, it clears the session's saved agy conversation and refreshes the snapshot hashes before `Repair`.

## Prompt construction and input limits

Prompt layers: `SystemPrompt` and `SystemPromptWithCustom` (`internal/generate/prompt.go:114-130`, used by `modelSession.Draft` in `internal/generate/executor.go:238-249`) hold the embedded executor's static instructions and optional operator `CustomPrompt`; `ProjectContextPrompt` (`internal/generate/prompt.go:132-149`) renders task-independent JSON metadata. For external agents, `agentReadLimits` (`internal/generate/prompt.go:162-168`) returns a normal target of at most 80 lines and a ceiling of `MaxReadLines` (default 150); `agentStaticPrefix`/`AgentStaticPrefix` and `AgentPrompt` (`internal/generate/prompt.go:162-222`) build the byte-identical cross-task prefix containing the read-only built-in tool rule (disallowing `mcp_*` and shell commands), read-window guidance from `agentReadLimits` plus the optional `ompReadGuidance` constant, `ContextTokens` guidance, Rules 1–8 (including Mermaid diagram and strict citation/`related` guardrails), entry format, output contract, optional `CustomPrompt`, and `ProjectContextPrompt`. `TaskPrompt` (`internal/generate/prompt.go:225-296`) renders per-task id, scope, read/update/moved hints, stale sources, diffs, related entries (exact IDs for YAML `related` and summaries), and the current entry body; `prepare` builds external-agent `ReadHints` with the target window (`internal/generate/run.go:1292-1300`) and sorts selected stale source diffs by path before concatenating them (`internal/generate/run.go:1330-1343`). `RepairPrompt` (`internal/generate/prompt.go:300-305`) handles full-entry and targeted section-patch rejections (the patch path tells the model to prefer the patch and verify only affected ranges). `ExtractEntry` (`internal/generate/prompt.go:323-351`) uses a fence-aware line parser to recover the entry from a model reply, preferring standalone `=== BEGIN RWIKI ENTRY ===` markers and falling back to unmarked YAML front-matter blocks.

Input limits: `MaxReadLines` bounds embedded per-read line counts and acts as the external-agent prompt ceiling; external read requests target at most 80 lines or the lower ceiling (`internal/generate/prompt.go:162-222`). `MaxToolBytes` caps one tool result (default 24000) and `MaxTurnToolOutput` caps cumulative per-turn tool output; `ContextTokens` (default 64000) drives context-epoch resets. `LoopOptions` (`internal/llm/loop.go:111-138`) exposes all of these; `NewModelExecutorFromProfile` wires `prof.MaxReadLines` and `prof.MaxToolBytes` into the loop.

## Tool-calling agent loop

The embedded executor exposes four read-only tools via `Tools`/`ToolsWithOptions` (`internal/generate/tools.go:541-680`): `list_files` (glob up to 400 paths), `read_file` (with versioned evidence tracking and read-range deduplication), `search_code` (regex search with capped results), and `read_knowledge` (fetch existing entries by id). All file access goes through `fsx.Root`, which confines paths to the project and applies exclusion policy; the tools cannot write, execute, or reach the network.

`ReadLog` (`internal/generate/tools.go:94-141`) records per-call read provenance with hash, line ranges, delivery epoch, and `DeliveryStatus` (from `internal/llm/loop.go:14-26`). Only `DeliveryConfirmed` of a complete `read_file` output advances the TOCTOU hash and grants citation authority; partial or truncated reads do not. `parseVerifiedReadRanges` (`internal/generate/tools.go:384-422`) extracts exact 1-based line numbers from a read's wire output, dropping partial tail lines when truncated. `authorizeEvidence` (`internal/generate/run.go:1399-1474`) is called on the stamped entry at publication time so a successful check cannot publish a different file version observed later.

The tool loop itself is `Client.Run` (`internal/llm/loop.go:249-600`): within each context epoch, sent messages are strictly append-only to preserve the KV prefix cache; when the request approaches the context budget an epoch reset evicts older turns while preserving the immutable static prefix and the latest protected tool batch. `LoopResult.VisibleToolStates` (`internal/llm/loop.go:152-156`) exposes which tool results the model actually saw in the final request.

## LLM client: SSE, responses protocol, retry, and usage

`llm.NewClient` (`internal/llm/client.go:395-432`) configures the HTTP client: no redirect following (3xx surfaces as non-retryable `StatusError`), gzip disabled by default, and cache-capability detection. `retryable` (`internal/llm/client.go:521-532`) retries 408/409/429/5xx and network errors; `ProtocolError` (malformed JSON, invalid gzip, SSE framing errors) is non-retryable.

SSE parsing (`internal/llm/sse.go:1-112`): `walkSSE` handles standard SSE framing plus legacy gateway framing where a bare JSON data line can precede the next `data:` line without a blank separator. Capped at 4 MiB per line, 8 MiB per event, 32768 events, 128 choices, and 128 tool calls. `isSSEPayload` detects SSE from the `Content-Type` header or a `data:`/`event:` prefix in the first 4096 bytes.

Responses protocol: `responsesBody` (`internal/llm/responses.go:8-90`) maps the shared transcript into `/responses` wire format (instructions, input messages, function_call / function_call_output tool events, tools, `tool_choice`, `max_output_tokens`, temperature, reasoning effort, cache params). `parseResponsesPayload` extracts the assistant message, finish reason, usage, and observed model. `Client.Complete` (`internal/llm/client.go:602-826`) unifies the chat-completions and responses paths behind a single `Request`/`Response` shape.

## Observability: event bus, progress, pricing, redaction

`observe.Bus` (`internal/observe/bus.go:35-128`) is a concurrency-safe, non-blocking ordered dispatcher: every `Emit` atomically assigns a strictly increasing `Sequence` number, sanitizes the event, and dispatches to bounded per-subscriber queues (default 4096 events) on dedicated drain goroutines. A stalled observer cannot hold model execution. `Bus.Record` hands a writer to the bus and returns an `EvidenceReceipt` (complete/incomplete/unavailable) independently of the run outcome.

`WorktreeStore` (`internal/observe/store.go`) persists run records (meta, summary, events JSONL) under `DefaultMaxRuns=50` with a 32 MiB event budget. `RunMeta` (`internal/observe/store.go:36-64`) captures executor, profile source, requested/observed model, protocol, cache hit rate, cost, and evidence receipt.

Progress: `ProgressSnapshot` (`internal/observe/progress.go:14-83`) is written to `progress.json` at every stage transition (`StageInitializing`, `StageCatalogPlanning`, `StageGenerating`, `StageCompleted`, `StagePaused`, `StageFailed`) and per-task status update; `CatalogNode` and `CatalogPlan` support multi-level catalog persistence in `catalog.json`.

Pricing: `EstimateCost` (`internal/observe/pricing.go:79-165`) computes a `CostSummary` with explicit `Basis` (`confirmed_billing`, `reference`, `conservative_estimate`, `subscription`, `unmeasured`); reference rates match on exact route + observed model (`LookupPrice`, `internal/observe/pricing.go:71-74`) and never inherit across aliases. Subscription CLI runs are labelled as quota, not API billing.

Redaction: `RedactText` (`internal/observe/redact.go:36-52`) scrubs bearer tokens, API-key header values, vendor token prefixes (OpenAI, Anthropic, GitHub, Slack, Google, AWS), JWTs, and PEM private keys before any event or log line is written. `SafeLabel` (`internal/observe/redact.go:54-66`) limits identifiers to short printable labels and omits credential-shaped values; `SessionLabel` (`internal/observe/redact.go:88-95`) hashes session IDs before logging.

## External agent CLI streaming

`agentStreamParser` (`internal/generate/agent_output.go:53-98`, `160-195`) incrementally parses `codex-json`, `omp-json`, and `agy-json` JSONL streams from agent CLI stdout, distinguishing per-turn delta usage from cumulative snapshots to avoid double-counting, and recording `agent.turn.*` and `agent.usage.observed` events onto the bus in real time. `maxAgentStream` caps the total stream size at 4× the 8 MiB `maxAgentOutput` bound. For `agy`, `feedAGYLine` (`internal/generate/agent_output.go:632-852`) captures `ResultError` from `result.error` or non-`SUCCESS` status, rejects conversation-ID mismatches (`agent_conversation_mismatch`), and marks `agyCompleted` only when the result status is `SUCCESS` and its conversation matches the `init` session. When `ResumeAGYRepairs` is enabled, a per-session `agyConversation` stores the opaque conversation ID and cumulative usage baseline; `saveAGYConversation` retains it only after a complete, single-session, valid-UUID run with known measured usage, and `agySnapshot` subtracts that baseline from multi-turn cumulative results before emitting live usage.

```mermaid
flowchart TD
    A[Plan: eng.Plan] --> B[Catalog: PlanProgressiveCatalog]
    B --> C[Scheduler: runTask per task]
    C --> D{Executor type}
    D -->|ModelExecutor| E[Client.Run tool loop]
    E -->|read_file| F[fsx.Root + ReadLog]
    F -->|DeliveryConfirmed| G[authorizeEvidence]
    D -->|AgentExecutor| H[headless CLI invocation]
    H --> I[agentStreamParser JSONL]
    G --> J[Store: atomic publish]
    I --> J
    J --> K[observe.Bus: events + progress.json + JSONL log]
    K --> L[RunRecord + EvidenceReceipt]
```

## Extension points and pitfalls

- To add a new agent CLI preset, add an entry to `Presets` in `internal/generate/executor.go` and handle its override flags in `BuildAgentSpecE`; unsupported flags must return an error, not a silent default.
- To add a new executor profile type, implement `Executor` plus optional `MetaProvider`, `ObserverAware`, and `TextCompleter`; `Run` picks up the capabilities via interface assertions.
- Context-epoch resets in `Client.Run` evict older turns; tools that rely on prior reads must use `Versioned`/`ContextAware` delivery callbacks so clipped or evicted results are re-fetched rather than assumed visible.
- `ReadLog` only grants citation authority on `DeliveryConfirmed` of a complete `read_file` call; `search_code` and `list_files` results are localization summaries, not evidence.
- SSE parsing rejects responses exceeding the per-line/event caps; gateways that misframe SSE will surface `ProtocolError` and will not be retried.
