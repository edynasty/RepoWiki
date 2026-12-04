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
    lines: 26-79
    hash: 659a4fdf8fdfbb37
    anchor: da714ac0881b42ca
  - path: internal/generate/executor.go
    lines: 607-675
    hash: 659a4fdf8fdfbb37
    anchor: e2344b261c08d05b
  - path: internal/generate/catalog.go
    lines: 55-120
    hash: 613b54824ba11d9c
    anchor: 6c12d043481c2f3a
  - path: internal/generate/prompt.go
    lines: 109-263
    hash: f953c655d7e1208e
    anchor: cb0dff8c5eafeae9
  - path: internal/generate/tools.go
    lines: 541-600
    hash: d3667a4978302c24
    anchor: e507345734717cc4
  - path: internal/llm/client.go
    lines: 511-564
    hash: 8836795506ff1c9d
    anchor: 63ec2455c195ca74
  - path: internal/llm/loop.go
    lines: 111-168
    hash: 96bc33852642d363
    anchor: e2566bf243728b79
  - path: internal/llm/loop.go
    lines: 249-268
    hash: 96bc33852642d363
    anchor: 9bcc06477f71df99
  - path: internal/observe/pricing.go
    lines: 1-98
    hash: 1253f40104fe402c
    anchor: 5463294b10a7bbaa
  - path: internal/observe/redact.go
    lines: 11-95
    hash: a027b13aee43b56a
    anchor: 2f491854b7927c47
  - path: internal/observe/store.go
    lines: 20-73
    hash: 8a0ee0f0a0ab5fd2
    anchor: d8f90f04b014931d
  - path: docs/AGENT_INTEGRATION.md
    lines: 1-83
    hash: df431bb70c1f78c7
    anchor: 9033473327a65b8d
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 1-83
    hash: 55a483d73bb5ebde
    anchor: aaedd1c5fb5c9600
  - path: docs/AGENT_INTEGRATION.md
    lines: 1-15
    hash: df431bb70c1f78c7
    anchor: d085ad35efbc2c11
  - path: docs/AGENT_INTEGRATION.md
    lines: 11-15
    hash: df431bb70c1f78c7
    anchor: 12ab1b4313e35f54
  - path: docs/AGENT_INTEGRATION.md
    lines: 57-87
    hash: df431bb70c1f78c7
    anchor: c2b80df791c8a4d4
  - path: internal/generate/executor.go
    lines: 26-39
    hash: 659a4fdf8fdfbb37
    anchor: 0bf322a27d57ad1f
  - path: internal/generate/executor.go
    lines: 49-69
    hash: 659a4fdf8fdfbb37
    anchor: 7ca2e60ed7dc836f
  - path: internal/generate/executor.go
    lines: 85-95
    hash: 659a4fdf8fdfbb37
    anchor: e58166afbcc5a5a9
  - path: internal/generate/executor.go
    lines: 451-477
    hash: 659a4fdf8fdfbb37
    anchor: d531d57991d541c0
  - path: internal/generate/executor.go
    lines: 581-605
    hash: 659a4fdf8fdfbb37
    anchor: 46acb5fe225622b3
  - path: internal/generate/executor.go
    lines: 607-629
    hash: 659a4fdf8fdfbb37
    anchor: 8fc03377c98f62a5
  - path: internal/generate/executor.go
    lines: 659-675
    hash: 659a4fdf8fdfbb37
    anchor: 7f543fadcb163d8b
  - path: internal/generate/executor.go
    lines: 307-448
    hash: 659a4fdf8fdfbb37
    anchor: 56d9bd38dddde2e3
  - path: internal/generate/run.go
    lines: 176-300
    hash: a8ab681ac1207485
    anchor: 6178799d1a4a9a59
  - path: internal/generate/catalog.go
    lines: 55-300
    hash: 613b54824ba11d9c
    anchor: ebba5033687ae511
  - path: internal/generate/catalog.go
    lines: 306-343
    hash: 613b54824ba11d9c
    anchor: c5d40c6e5a7de7ae
  - path: internal/generate/run.go
    lines: 56-107
    hash: a8ab681ac1207485
    anchor: ac73fdee47f7281f
  - path: internal/generate/run.go
    lines: 907-1024
    hash: a8ab681ac1207485
    anchor: adffe19669458ffa
  - path: internal/generate/prompt.go
    lines: 109-114
    hash: f953c655d7e1208e
    anchor: 348d044062b789f8
  - path: internal/generate/prompt.go
    lines: 116-133
    hash: f953c655d7e1208e
    anchor: 8879d5fe56ae10f8
  - path: internal/generate/prompt.go
    lines: 146-176
    hash: f953c655d7e1208e
    anchor: 7850d0611b9b35d7
  - path: internal/generate/prompt.go
    lines: 187-255
    hash: f953c655d7e1208e
    anchor: 9e9e52c6d87fdb1a
  - path: internal/generate/prompt.go
    lines: 258-263
    hash: f953c655d7e1208e
    anchor: bc849a1b250e0c22
  - path: internal/generate/prompt.go
    lines: 281-309
    hash: f953c655d7e1208e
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
    lines: 1164-1237
    hash: a8ab681ac1207485
    anchor: b364ffc7e2bacd96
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
    hash: 8836795506ff1c9d
    anchor: 8c0270cd7f2f42ed
  - path: internal/llm/client.go
    lines: 521-532
    hash: 8836795506ff1c9d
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
    hash: 8836795506ff1c9d
    anchor: 281f76d0592fd39c
  - path: internal/observe/bus.go
    lines: 35-128
    hash: f2c3196db633954a
    anchor: cc5d2b1746ef6ef2
  - path: internal/observe/store.go
    lines: 36-64
    hash: 8a0ee0f0a0ab5fd2
    anchor: ab08987377049f8d
  - path: internal/observe/progress.go
    lines: 14-83
    hash: e61817b8186afc9b
    anchor: dd6cd5bfaba087de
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
    lines: 14-90
    hash: b629bdfe98c4685d
    anchor: b673979c3f483609
related:
  - architecture
  - modules/engine
  - modules/plan
  - modules/store
  - modules/knowledge
  - modules/fsx
  - modules/evidence
  - modules/atomicfs
  - modules/flock
  - modules/hooks
  - modules/userconfig
  - modules/gitx
basis: source
managed: true
origin:
  by: agent
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T14:01:55Z"
scope_state:
  files: 72
  hash: a9c4f9e7a0e567a0
---

## Responsibility

This entry covers `internal/generate` (task execution, executors, prompts, tool loop, catalog planning), `internal/llm` (OpenAI-compatible HTTP client, tool loop, SSE parsing, metering, responses protocol), and `internal/observe` (runtime event bus, progress files, redacted JSONL logs, run records, reference pricing). All three execution modes from `docs/AGENT_INTEGRATION.md:1-15` — interactive skill, agent CLI executor, direct API executor — share the same contract: plan → draft → validate → publish.

## Execution modes and executor profiles

`docs/AGENT_INTEGRATION.md:11-15` defines who spends the model budget in each mode; `docs/AGENT_INTEGRATION.md:57-87` lists the agent CLI presets (codex, omp, claude, opencode, agy, cursor, custom command).

The unified `Executor` interface is `internal/generate/executor.go:26-39`: `Name`, `By` (publish author), `Begin` (starts a `Session` with `Draft`/`Repair`), `Meter`, and `VerifiesReads` — the flag that says whether RepoWiki can observe the executor's own file reads (embedded model executor: yes; external agent CLI: no, only the work-tree fingerprint applies). `MetaProvider` and `ObserverAware` are optional interfaces (`internal/generate/executor.go:49-69`); `TextCompleter` provides single-shot completions for catalog planning.

- `ModelExecutor` (`internal/generate/executor.go:85-95`) targets direct API endpoints (`openai-chat` / `openai-responses`) via `userconfig.ExecutorProfile`; `NewModelExecutorFromProfile` wires the client, loop options, cache identity, and input limits.
- `AgentExecutor` (`internal/generate/executor.go:451-477`) runs one headless CLI invocation per task; `StripEnv` removes model-credential variables, `Fingerprint` verifies read-only behavior, and the omp overlay caps per-read lines and enables compaction (`buildOmpOverlayYAML`, `internal/generate/executor.go:581-605`).
- `AgentSession.Draft`/`Repair` (`internal/generate/executor.go:607-629`) place the static prompt prefix in the cached system prompt for omp (`invokeWithPrefix` with `AgentStaticPrefix`); repair appends the previous draft and `RepairPrompt`.
- `AgentExecutor.CompleteText` (`internal/generate/executor.go:659-675`) disables tools/LSP/MCP for catalog planning.

Preset override logic: `ResolveAgent` and `BuildAgentSpecE` (`internal/generate/executor.go:307-448`) map `type: agent` profiles to concrete `userconfig.Agent` commands; unsupported model/effort/profile overrides fail loudly rather than being silently ignored.

## Catalog planning and task scheduling

`Run` (`internal/generate/run.go:176-300`) plans via `eng.Plan`, writes a `ProgressSnapshot` to `progress.json`, and optionally drives `PlanProgressiveCatalog` when `ProgressiveCatalog` is enabled. `PlanProgressiveCatalog` (`internal/generate/catalog.go:55-300`) builds a Qoder-style multi-level catalog by calling `TextCompleter.CompleteText` at Level 0, then expanding expandable parents to Levels 1..MaxDepth; each level streams into `progress.json` and persists `catalog.json` for Pause/Resume. `CatalogToTasks` (`internal/generate/catalog.go:306-343`) converts catalog nodes into `plan.Task`s; `scopeStats`, `buildRepoDigest`, `buildScopeDigest`, `buildLevel0Prompt`, `buildChildLevelPrompt`, `parseCatalogNodes`, `sanitizeCatalogNode`, and `fallbackReadFiles` handle scope statistics, digest rendering, and LLM output validation.

Task scheduling: `Options` (`internal/generate/run.go:56-107`) exposes `Concurrency`, `Strategy` (`prefix-affinity`, `independent`, `module-group`), `ColdStartStaggerTimeout`, `MaxReadLines`, `MaxToolBytes`, `ContextTokens`, and `Progress`. `runTask` (`internal/generate/run.go:907-1024`) allocates a session ID, affinity group, emits lifecycle events, prepares the request, calls `Draft`, and on rejection loops through up to `Repairs` correction rounds before marking the task rejected.

## Prompt construction and input limits

The embedded executor's prompt layers are `internal/generate/prompt.go:109-114` (`SystemPrompt`), `ProjectContextPrompt` (`internal/generate/prompt.go:116-133` — task-independent JSON metadata), `AgentStaticPrefix` (`internal/generate/prompt.go:146-176` — the byte-identical cross-task prefix placed in the cached system prompt), `TaskPrompt` (`internal/generate/prompt.go:187-255` — per-task id, scope, read hints, stale sources, diffs, related entries, and the current entry body), and `RepairPrompt` (`internal/generate/prompt.go:258-263`). `ExtractEntry` (`internal/generate/prompt.go:281-309`) uses a fence-aware line parser to recover the entry from a model reply, preferring standalone `=== BEGIN RWIKI ENTRY ===` markers and falling back to unmarked YAML front-matter blocks.

Input limits: `MaxReadLines` bounds per-read line counts; `MaxToolBytes` caps one tool result (default 24000) and `MaxTurnToolOutput` caps cumulative per-turn tool output; `ContextTokens` (default 64000) drives context-epoch resets. `LoopOptions` (`internal/llm/loop.go:111-138`) exposes all of these; `NewModelExecutorFromProfile` wires `prof.MaxReadLines` and `prof.MaxToolBytes` into the loop.

## Tool-calling agent loop

The embedded executor exposes four read-only tools via `Tools`/`ToolsWithOptions` (`internal/generate/tools.go:541-680`): `list_files` (glob up to 400 paths), `read_file` (with versioned evidence tracking and read-range deduplication), `search_code` (regex search with capped results), and `read_knowledge` (fetch existing entries by id). All file access goes through `fsx.Root`, which confines paths to the project and applies exclusion policy; the tools cannot write, execute, or reach the network.

`ReadLog` (`internal/generate/tools.go:94-141`) records per-call read provenance with hash, line ranges, delivery epoch, and `DeliveryStatus` (from `internal/llm/loop.go:14-26`). Only `DeliveryConfirmed` of a complete `read_file` output advances the TOCTOU hash and grants citation authority; partial or truncated reads do not. `parseVerifiedReadRanges` (`internal/generate/tools.go:384-422`) extracts exact 1-based line numbers from a read's wire output, dropping partial tail lines when truncated. `authorizeEvidence` (`internal/generate/run.go:1164-1237`) is called on the stamped entry at publication time so a successful check cannot publish a different file version observed later.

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

`agentStreamParser` (`internal/generate/agent_output.go:14-90`) incrementally parses `codex-json` and `omp-json` JSONL streams from agent CLI stdout, distinguishing per-turn delta usage from cumulative snapshots to avoid double-counting, and recording `agent.turn.*` and `agent.usage.observed` events onto the bus in real time. `maxAgentStream` caps the total stream size at 4× the 8 MiB `maxAgentOutput` bound.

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
