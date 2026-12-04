---
schema: 1
id: modules/llm
kind: module
title: internal/llm — cache-aware Direct API client, 5-scope meter and append-only tool loop
summary: 'RepoWiki''s embedded Direct API executor: Chat Completions JSON and forced SSE, Responses JSON, capability-gated cache parameters, deterministic tool schemas, append-only history with explicit Context Epoch Resets, and a five-scope budget and cache meter.'
tags:
  - llm
  - executor
  - protocols
  - sse
  - cache
  - epoch
  - budget
  - tool-calling
scope:
  - internal/llm/**
sources:
  - path: internal/llm/client.go
    lines: 1-12
    hash: 8836795506ff1c9d
    anchor: 0121654c9b97be27
  - path: internal/llm/client.go
    lines: 845-961
    hash: 8836795506ff1c9d
    anchor: 0a2411a5636cf106
  - path: internal/llm/sse.go
    hash: 507d07f631421c37
  - path: internal/llm/responses.go
    lines: 10-89
    hash: bffe388a2bb244a5
    anchor: 6163379d34287cef
  - path: internal/llm/cache.go
    lines: 32-82
    hash: ce878e9fa64e178c
    anchor: 3d44fa019c61a5b3
  - path: internal/llm/client.go
    lines: 174-293
    hash: 8836795506ff1c9d
    anchor: 8ca94ae51568ec65
  - path: internal/llm/client.go
    lines: 602-826
    hash: 8836795506ff1c9d
    anchor: 281f76d0592fd39c
  - path: internal/llm/cache.go
    lines: 87-122
    hash: ce878e9fa64e178c
    anchor: 013e3410a87be3fe
  - path: internal/llm/cache.go
    lines: 131-286
    hash: ce878e9fa64e178c
    anchor: 5adfdabe88744db3
  - path: internal/llm/meter.go
    hash: 888eb2eeba4518f3
  - path: internal/llm/loop.go
    lines: 250-592
    hash: dfda4e3f4a26ed8c
    anchor: 2a61f8f62ade70f1
  - path: internal/llm/loop.go
    lines: 30-72
    hash: dfda4e3f4a26ed8c
    anchor: bcc255d332f0fcb2
  - path: internal/llm/loop.go
    lines: 732-835
    hash: dfda4e3f4a26ed8c
    anchor: 6b1af4d028312d69
  - path: internal/llm/loop.go
    lines: 135-151
    hash: dfda4e3f4a26ed8c
    anchor: 94b365c006a46ced
  - path: internal/llm/loop.go
    lines: 422-436
    hash: dfda4e3f4a26ed8c
    anchor: 67cd18c58d50f5fb
  - path: internal/llm/loop.go
    lines: 879-919
    hash: dfda4e3f4a26ed8c
    anchor: 5530a67ff8281f28
related:
  - modules/generate
  - modules/observe
  - modules/userconfig
  - decisions/0005-executors-decoupled-from-the-engine
basis: source
managed: true
origin:
  by: agent:release-fix
  commit: 2bb3585c79d18a225c0a868cb1e798017d2ff1e7
  at: "2026-12-04T02:32:47Z"
scope_state:
  files: 21
  hash: d3bc14a7749e022d
---

## Responsibility

`internal/llm` is RepoWiki's optional embedded Direct API model executor: an
OpenAI-compatible `/chat/completions` and `/responses` client, a run-wide
Contract D budget & cache meter, and an append-only bounded tool loop. It runs
only when the user configures an executor and invokes generation
(`internal/llm/client.go:1-12`).

## Dual-protocol client, native SSE fallback, cache telemetry and capability gating

- `chatBody` through `readResponseBody` (`internal/llm/client.go:845-961`) and `responsesBody`
  (`internal/llm/responses.go:10-89`) implement the two protocols, both sending
  explicit `"stream": false`. Chat can carry `reasoning_content` into another
  tool round. Responses stops on unsupported native reasoning/tool continuation
  instead of replaying or retrying it.
- A gateway may return SSE to a non-streaming Chat request. RepoWiki aggregates
  reasoning and parallel tool fragments, requires both a successful choice
  finish and `[DONE]`, and rejects incomplete tools, conflicting usage frames,
  or invalid terminal data (`internal/llm/sse.go`). A read failure after HTTP
  2xx does not dispatch again. Responses continues to require JSON.
- `DetectCacheCapabilities` and validation (`internal/llm/cache.go:32-82`)
  treat the native OpenAI route and explicit opt-in separately from protocol.
  An explicit salt cannot replace other routing dimensions, and a derived
  key is a cache hint, not access control.
- `apiUsageWithExtras` (`internal/llm/client.go:174-293`) reconciles aliases.
  On Chat only, a complete, self-consistent OpenAI and DeepSeek input partition
  can corroborate zero `cached_tokens` and `cache_read_input_tokens` aliases.
  Wire evidence is preserved for conflicts and tolerated zeros; conflicting
  reads stay unmeasured and write counts are validated independently.
- `Client.Complete` (`internal/llm/client.go:602-826`) applies one serialized
  context check and a cumulative reservation before each HTTP attempt,
  including retries. It reports typed diagnostics, not provider bodies.

## Deterministic prefix diagnostics and canonical tool schemas

- `CanonicalToolSpecs` (`internal/llm/cache.go:87-122`) sorts tool specs by
  name and normalizes parameter JSON without rounding numbers.
- `PrefixTracker` (`internal/llm/cache.go:131-286`) splits read-only `compare`
  from `commit` so state advances only after a confirmed response across both
  `openai-chat` and `openai-responses` (pre-dispatch cancels, context/budget
  rejections, and failed retries never pollute prefix history). Normal append
  is not divergence; the common-prefix length is a client byte-based estimate
  over complete segments, not provider tokens, and persists across Draft -> Repair
  runs via `LoopOptions.PrefixTracker`.

## 5-scope budget and token-weighted cache meter

`Meter` (`internal/llm/meter.go`) separates conservative budget settlement
from reported measurements. One attempt settles once across request, task,
session, worker and run. Dispatch cohorts are local: a dispatch before a
usable response for its prefix family can be overlapping cold; external
turns do not have an inferred HTTP cohort. Partial cache telemetry includes
coverage and a labeled measured-subset rate, not a full-run hit rate.

## Append-only tool loop and explicit Context Epoch Reset

`Client.Run` (`internal/llm/loop.go:250-592`):
- On supported routes the final step keeps canonical tools with
  `tool_choice: none`, unless they would not fit. Generic routes omit tools
  by default; a final attempt to call tools is rejected.
- Maintains strict **append-only history** within each Context Epoch (already-sent
  messages are never mutated in place).
- Tracks tool output delivery through `DeliveryPrepared` -> `DeliveryConfirmed`
  / `DeliveryUncertain` (`internal/llm/loop.go:30-72`), promoting prepared
  outputs to confirmed evidence only after the subsequent `Client.Complete`
  succeeds.
- When estimated wire size passes `EpochTriggerTokens` (default `80%` of
  `ContextTokens`), `maybeResetEpoch` and `buildEpochMessages`
  (`internal/llm/loop.go:732-835`) advance the epoch, keep the explicit static prefix (`StaticMessage` / `ProjectContextMessage`),
  emit a clean legal user epoch notice without fabricating synthetic assistant
  turns or mutating existing user messages, preserve the active repair directive,
  and retain the latest complete request/tool batch. Dropped results lose their
  visible versions and `toolState` tokens, and `ContextAware` / `RecomputeState` /
  `OnDelivery` keep post-clip visibility exact. No extra summary request is made.
- A successful reply exposes only the intact tool states in its actual request;
  confirmed delivery in an earlier request does not survive eviction unless
  the result remains in the protected tail (`internal/llm/loop.go:135-151`,
  `internal/llm/loop.go:422-436`). Unsent batch clipping and final admission
  estimate the same request shape (`internal/llm/loop.go:879-919`).
