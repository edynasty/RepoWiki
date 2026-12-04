---
schema: 1
id: generation-and-llm/llm-loop-sse-usage
kind: module
title: LLM Loop, SSE Parsing & Usage Ledger
summary: 'The transport layer of `internal/llm`: Client.Run drives the tool loop with append-only history and explicit Context Epoch Resets, sse.go parses streaming responses with strict boundary/terminal validation, meter.go reserves and settles per-request token and cache budgets, and cache.go fingerprints prompt prefixes and derives provider cache keys. Read before changing turn sequencing, retry/settlement, cache hints, or token accounting.'
tags:
  - llm
  - tool-loop
  - sse
  - usage-ledger
  - prompt-cache
  - epoch-reset
  - metering
scope:
  - /internal/llm/
sources:
  - path: internal/llm/loop.go
    lines: 249-300
    hash: 96bc33852642d363
    anchor: ab1a5352024f73b5
  - path: docs/CACHE_ARCHITECTURE.md
    lines: 82-94
    hash: a542bfdc1e2c82c2
    anchor: 9bc631f38af3c867
  - path: internal/llm/loop.go
    lines: 112-138
    hash: 96bc33852642d363
    anchor: 8ed92f533c63808c
  - path: internal/llm/loop.go
    lines: 615-633
    hash: 96bc33852642d363
    anchor: 188efe52d99b6f6e
  - path: internal/llm/loop.go
    lines: 414-441
    hash: 96bc33852642d363
    anchor: f85f9c844c944963
  - path: internal/llm/loop.go
    lines: 490-553
    hash: 96bc33852642d363
    anchor: b1bd70516410d4d4
  - path: internal/llm/loop.go
    lines: 636-686
    hash: 96bc33852642d363
    anchor: 789cd3a3eb597983
  - path: internal/llm/loop.go
    lines: 883-927
    hash: 96bc33852642d363
    anchor: 1d3146b697d7810c
  - path: internal/llm/loop.go
    lines: 554-600
    hash: 96bc33852642d363
    anchor: 5492e9f3e61b8acf
  - path: internal/llm/loop.go
    lines: 398-413
    hash: 96bc33852642d363
    anchor: f2b067457e1debc6
  - path: internal/llm/loop.go
    lines: 374-394
    hash: 96bc33852642d363
    anchor: dc24a9be20255873
  - path: internal/llm/loop.go
    lines: 810-843
    hash: 96bc33852642d363
    anchor: a69f47d8e9a80f99
  - path: internal/llm/loop.go
    lines: 729-795
    hash: 96bc33852642d363
    anchor: e28f7a4f473acbae
  - path: internal/llm/loop.go
    lines: 929-953
    hash: 96bc33852642d363
    anchor: fb4013597b5f860b
  - path: internal/llm/loop.go
    lines: 304-350
    hash: 96bc33852642d363
    anchor: 44b72e9a14e3e7fc
  - path: internal/llm/sse.go
    lines: 10-112
    hash: 507d07f631421c37
    anchor: 795b5e3c0430185c
  - path: internal/llm/sse.go
    lines: 158-227
    hash: 507d07f631421c37
    anchor: 065f8e5449e23c7a
  - path: internal/llm/sse.go
    lines: 296-330
    hash: 507d07f631421c37
    anchor: 94de473c35dc1485
  - path: internal/llm/sse.go
    lines: 253-294
    hash: 507d07f631421c37
    anchor: 8b0537e78c079566
  - path: internal/llm/sse_strict_test.go
    lines: 15-79
    hash: 582f0790bb4f3616
    anchor: 72950dfdfac346b9
  - path: internal/llm/response_boundary_test.go
    lines: 19-103
    hash: fc98f4c253af8b12
    anchor: a993f9bf126f8b44
  - path: internal/llm/meter.go
    lines: 186-216
    hash: 888eb2eeba4518f3
    anchor: 0eba15c39d5e6537
  - path: internal/llm/meter.go
    lines: 373-444
    hash: 888eb2eeba4518f3
    anchor: a2bbe0ffb8e06622
  - path: internal/llm/meter.go
    lines: 461-527
    hash: 888eb2eeba4518f3
    anchor: 1252139b3dd20b48
  - path: internal/llm/meter.go
    lines: 804-831
    hash: 888eb2eeba4518f3
    anchor: 1524b2b1c49dbd39
  - path: internal/llm/meter.go
    lines: 700-772
    hash: 888eb2eeba4518f3
    anchor: d214388274d0a89f
  - path: internal/llm/usage_ledger_test.go
    lines: 12-62
    hash: 0d35c10d53826222
    anchor: aba34a76271cbd83
  - path: internal/llm/cache.go
    lines: 17-82
    hash: ce878e9fa64e178c
    anchor: 7698396e4af0fe81
  - path: internal/llm/cache.go
    lines: 84-137
    hash: ce878e9fa64e178c
    anchor: d6cffee8accc0040
  - path: internal/llm/cache.go
    lines: 179-280
    hash: ce878e9fa64e178c
    anchor: 26a553f0fbe66034
  - path: internal/llm/epoch_prefix_test.go
    lines: 105-129
    hash: 0e3f2af44bdce5ea
    anchor: bbd481a3a81e523c
related:
  - modules/llm
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T132541Z-a27620
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T13:29:30Z"
scope_state:
  files: 21
  hash: d3bc14a7749e022d
---

## Responsibility

`Client.Run` (`internal/llm/loop.go:249-300`) runs a model through tool calls until a no-tool answer. Within a Context Epoch, sent history is strictly append-only so KV prefix caching survives; near the context budget an explicit Context Epoch Reset starts a clean epoch instead of mutating sent messages. The SSE parser in `internal/llm/sse.go` turns raw stream bytes into one validated `Response`; the `Meter` in `internal/llm/meter.go` reserves and settles token budgets per attempt; `internal/llm/cache.go` fingerprints prefixes and builds the derived `prompt_cache_key`. The caching contract is documented in `docs/CACHE_ARCHITECTURE.md:82-94`.

```mermaid
flowchart LR
  Run[Client.Run loop] -->|request + PrefixTracker.compare| Complete[Client.Complete retry loop]
  Complete -->|stream bytes| SSE[walkSSE / chatSSE.acceptEvent]
  SSE -->|Response + Usage| Meter[Meter.EndWithScope]
  Run -->|tool batch| Tool[runTool + fitUnsentBatchToContext]
  Tool --> Run
  Complete -->|confirmed| Commit[PrefixTracker.commit + DeliveryConfirmed]
  Run -->|est tokens >= EpochTrigger| Reset[maybeResetEpoch / buildEpochMessages]
  Reset --> Run
```

## The conversation loop

`LoopOptions` (`internal/llm/loop.go:112-138`) sets `MaxSteps` (default 16), `ContextTokens` (default 64000, clamped to config), `EpochTriggerTokens` (default 80% of context), `MaxToolOutput` (default 24000 bytes per result), and optional `MaxTurnToolOutput` to cap new tool-output bytes per turn to reduce `cache_write` spikes. Each step: append a synthetic final-answer user prompt on the last step; build the request via `buildLoopRequest` (`internal/llm/loop.go:615-633`), which keeps tool schemas with `tool_choice:"none"` on the final turn only where `cacheCaps.SupportsToolChoiceNone`, else omits tools.

Stop conditions (`internal/llm/loop.go:414-441`): a tool call on the final request returns `ErrNoAnswer` (no further attempt is made); a native reasoning item with tool calls aborts; `finish_reason:"length"` is treated as an incomplete answer even with text; empty content returns `ErrNoAnswer`.

Tool execution (`internal/llm/loop.go:490-553`): batch bytes are sized from epoch-headroom, each call runs via `runTool` (`internal/llm/loop.go:636-686`) which dispatches `ContextAware` > `Versioned` > `Run`, validates JSON args, clips oversized output with `clipUTF8`, and recomputes visibility state. Results are appended as `tool` messages, then `fitUnsentBatchToContext` (`internal/llm/loop.go:883-927`) clips the *unsent* latest batch only — historical messages are never mutated — clearing `toolVersion`/`toolState` on clipped entries.

Delivery tracking: tool outputs are staged `DeliveryPrepared` (`internal/llm/loop.go:554-600`) and promoted to `DeliveryConfirmed` only when the next `Complete` confirms the request (`internal/llm/loop.go:398-413`); a failed request demotes them to `DeliveryUncertain` (`internal/llm/loop.go:374-394`). `LoopResult.VisibleToolStates` exposes intact states visible at the final answer.

## Context Epoch Reset

`maybeResetEpoch` (`internal/llm/loop.go:810-843`) fires when estimated request tokens exceed the trigger and evictable history exists; `buildEpochMessages` (`internal/llm/loop.go:729-795`) keeps the immutable static prefix, inserts an evidence-grounded epoch summary (`[context epoch N: earlier tool history compacted...` plus up to 16 summarized tool calls), preserves the latest repair directive and the whole protected latest assistant+tool batch (`protectedTailStart`, `internal/llm/loop.go:929-953`), and drops the middle. The reset increments `res.Epoch`/`EpochResets`, records `Meter.RecordEpochReset` and emits a `context.epoch_reset` event (`internal/llm/loop.go:304-350`).

## SSE parsing and strict boundaries

`walkSSE` (`internal/llm/sse.go:10-112`) frames events with hard limits: 1 MiB line, 8 MiB event, 32768 events, 128 choices, 128 tools; violations raise `ProtocolError` codes `response_too_large` / `truncated_sse` / `invalid_sse`. It accepts legacy gateway framing where a complete bare data object precedes another data line without a blank separator. `chatSSE.acceptEvent` (`internal/llm/sse.go:158-227`) enforces terminal semantics: no data after `[DONE]`, exactly one `finish_reason` (`stop` or `tool_calls`), usage only after finish, no duplicate/sparse choice or tool indices, and tool-call IDs immutable per stream. `mergeChatUsage` (`internal/llm/sse.go:296-330`) only ever fills missing usage fields, never revises reported ones (including zero-valued aliases). `parseChatSSEPayload` (`internal/llm/sse.go:253-294`) rejects streams that never finished, have no output, or have tool args that are not valid JSON objects.

`internal/llm/sse_strict_test.go:15-79` covers the full terminal-contract matrix (missing finish, error-after-done, conflicting usage, tool id changes/reuse, size limits) and asserts an incomplete tool batch executes no tool. `internal/llm/response_boundary_test.go:19-103` checks the HTTP boundary: over-sized bodies (including gzip-encoded) fail as `response_too_large` on exactly one attempt, and a stream after an HTTP status/timeout never retries or double-settles.

## Usage ledger

`Meter` (`internal/llm/meter.go:186-216`) is shared across all tasks of a run. `Begin`/`Dispatch` (`internal/llm/meter.go:373-444`) reserve estimated prompt plus allowed completion before sending, classify cold/hot dispatches per `PrefixFamily` (TTL via `SetCacheTTL`), and track first-dispatch-per-task and per-epoch flags. `EndWithScope` (`internal/llm/meter.go:461-527`) settles: missing/partial usage is conservatively settled and flagged (`usageMissing`/`usagePartial`), agent invocations settle as observed/unmeasured, and `RequireReportedUsage` budgets block on uncertain settlement. `Stats` (`internal/llm/meter.go:804-831`) reports token-metering mode, coverage rates, and token-weighted cold/hot/overall cache hit rates (nil, never 0, when unmeasured). Scoped counters for tool calls and epoch resets land in `taskScopes`/`sessionScopes`/`workerScopes` (`internal/llm/meter.go:700-772`). `internal/llm/usage_ledger_test.go:12-62` pins the ledger on mixed provider cache fields (OpenAI, DeepSeek, gateway): only consistent requests count as measured, and coverage rates are computed from reported input tokens.

## Prompt caching and epoch prefix scheme

`cache.go` (`internal/llm/cache.go:17-82`) gates cache wire parameters by capability: `auto` (default) sends hints only to native `https://api.openai.com/v1`; `on` opts any route in; `off` rejects explicit `cache.key`/`retention` rather than ignoring them. `applyCacheParams` derives the wire key as `rwiki-` + truncated sha256 over contract versions, base URL, protocol, model, and operator salt — the config value is a salt, not a raw wire key. `CanonicalToolSpecs` (`internal/llm/cache.go:84-137`) sorts tools by name and canonicalizes parameter JSON so identical tool sets serialize byte-identically across all turns.

`PrefixTracker` (`internal/llm/cache.go:179-280`) fingerprints four static segments (tool schema, system prompt, project context, task prompt) plus per-message history digests. `compare` is read-only; `commit` runs only after a confirmed response, so cancelled, rejected, and retried attempts never pollute prefix history. The epoch scheme: an epoch reset changes only the conversation segment, so `PrefixChangedAt` is `"conversation"` with reason `context_epoch_reset` while the static segment hashes stay identical — asserted by `internal/llm/epoch_prefix_test.go:105-129`, which also proves append-only growth and final-turn tool omission are correctly classified as distinct divergence causes.

## Pitfalls

- Never mutate already-sent messages; only the unsent batch is clip-permitted (`internal/llm/loop.go:883-927`).
- Delivery evidence (`DeliveryConfirmed`) is granted only by an actually confirmed request; a failed `Complete` must not confirm prior tool outputs (`internal/llm/loop.go:374-394`).
- Usage fields may be repeated or filled in later frames but never revised; treat conflicts as `invalid_sse` (`internal/llm/sse.go:296-330`).
- A final-turn answer cut by the output limit is an error, not a result (`internal/llm/loop.go:414-441`).
