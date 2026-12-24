---
schema: 1
id: generation-and-runtime/llm-client-and-metering
kind: module
title: Direct API Client, Caching, and Metering
summary: Implements RepoWiki's embedded Direct API executor for openai-chat and openai-responses endpoints, covering transport hardening, retry/backoff, capability-gated prompt caching, honest wire usage and 5-scope metering, prefix tracking, and the bounded append-only tool loop with Context Epoch Resets and delivery confirmation. Read before changing HTTP transport, cache headers, usage parsing, budget enforcement, or tool-loop history behavior.
tags:
  - llm
  - openai-chat
  - openai-responses
  - caching
  - metering
  - prefix-tracker
  - tool-loop
  - sse
scope:
  - /internal/llm/
sources:
  - path: internal/llm/client.go
    lines: 35-94
    hash: 434ede4d1c4334eb
    anchor: 54cf7b7c91c6efde
  - path: internal/llm/client.go
    lines: 828-880
    hash: 434ede4d1c4334eb
    anchor: bcb032a53ada757d
  - path: internal/llm/client.go
    lines: 381-432
    hash: 434ede4d1c4334eb
    anchor: 769b992b984237d0
  - path: internal/llm/client.go
    lines: 602-674
    hash: 434ede4d1c4334eb
    anchor: ec44eb7e66d3fcce
  - path: internal/llm/client.go
    lines: 882-960
    hash: 434ede4d1c4334eb
    anchor: bf31061620416b35
  - path: internal/llm/client.go
    lines: 1019-1054
    hash: 434ede4d1c4334eb
    anchor: 439c7be19b7c9824
  - path: internal/llm/sse.go
    lines: 10-28
    hash: 507d07f631421c37
    anchor: 0443f9e2b0cac4e5
  - path: internal/llm/sse.go
    lines: 252-330
    hash: 507d07f631421c37
    anchor: cbc13e880178f9ef
  - path: internal/llm/responses.go
    lines: 8-90
    hash: bffe388a2bb244a5
    anchor: 4fe0bb4bc48b5f38
  - path: internal/llm/responses.go
    lines: 93-185
    hash: bffe388a2bb244a5
    anchor: dedda271d1ec3289
  - path: internal/llm/client.go
    lines: 512-597
    hash: 434ede4d1c4334eb
    anchor: 5b1e78ef652ee2ad
  - path: internal/llm/client.go
    lines: 781-826
    hash: 434ede4d1c4334eb
    anchor: 1b2e21878b562d23
  - path: internal/llm/client.go
    lines: 434-486
    hash: 434ede4d1c4334eb
    anchor: 79d00183deaf2689
  - path: internal/llm/meter.go
    lines: 386-446
    hash: c77b528e2c23b462
    anchor: 21d9f0717e766a17
  - path: internal/llm/client.go
    lines: 174-293
    hash: 434ede4d1c4334eb
    anchor: 8ca94ae51568ec65
  - path: internal/llm/client.go
    lines: 97-138
    hash: 434ede4d1c4334eb
    anchor: f87e5f916e7d8a97
  - path: internal/llm/meter.go
    lines: 19-58
    hash: c77b528e2c23b462
    anchor: 0bcbb17abe95f287
  - path: internal/llm/meter.go
    lines: 804-866
    hash: c77b528e2c23b462
    anchor: 00c98d3c0608ffa4
  - path: internal/llm/client.go
    lines: 695-780
    hash: 434ede4d1c4334eb
    anchor: 018641a453797e1f
  - path: internal/llm/meter.go
    lines: 472-528
    hash: c77b528e2c23b462
    anchor: 2b5a35ea7aaf2708
  - path: internal/llm/meter.go
    lines: 651-717
    hash: c77b528e2c23b462
    anchor: 28d4af7440dc4caa
  - path: internal/llm/cache.go
    lines: 32-83
    hash: ce878e9fa64e178c
    anchor: 438c9f5a53e5a6fe
  - path: internal/llm/client.go
    lines: 296-377
    hash: 434ede4d1c4334eb
    anchor: a4598bde092a630d
  - path: internal/llm/cache.go
    lines: 85-123
    hash: ce878e9fa64e178c
    anchor: 22018dd807cbad3b
  - path: internal/llm/cache.go
    lines: 125-202
    hash: ce878e9fa64e178c
    anchor: cad5d528b7fe620b
  - path: internal/llm/cache.go
    lines: 204-286
    hash: ce878e9fa64e178c
    anchor: 454188bbd59d20b2
  - path: internal/llm/loop.go
    lines: 365-439
    hash: 96bc33852642d363
    anchor: bab6ff6bfc489811
  - path: internal/llm/loop.go
    lines: 112-156
    hash: 96bc33852642d363
    anchor: 9fcb26d9e1fea848
  - path: internal/llm/loop.go
    lines: 255-320
    hash: 96bc33852642d363
    anchor: ae26134f2c3f3986
  - path: internal/llm/loop.go
    lines: 702-770
    hash: 96bc33852642d363
    anchor: 7a11307c81c0be52
  - path: internal/llm/loop.go
    lines: 810-953
    hash: 96bc33852642d363
    anchor: ef1262b6a004123d
  - path: internal/llm/loop.go
    lines: 17-100
    hash: 96bc33852642d363
    anchor: cad28ad93636e5bb
  - path: internal/llm/loop.go
    lines: 636-686
    hash: 96bc33852642d363
    anchor: 789cd3a3eb597983
  - path: internal/llm/loop.go
    lines: 554-599
    hash: 96bc33852642d363
    anchor: 3624ab086730a7ad
related:
  - generation-and-runtime
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:03:34Z"
scope_state:
  files: 21
  hash: d3bc14a7749e022d
---

## Architecture and Runtime Flow

`internal/llm` provides the embedded model executor used when a user configures a Direct API endpoint; it speaks `openai-chat` (`/chat/completions`) and stateless `openai-responses` (`/responses`) wire formats decoupled from vendor names (`internal/llm/client.go:35-94`, `internal/llm/client.go:828-880`). `Client` shares a concurrency-safe `Meter` across tasks and optionally emits sanitized events to `observe.Bus` (`internal/llm/client.go:381-432`).

```mermaid
flowchart LR
    Run["Client.Run (tool loop)"] --> Reset["maybeResetEpoch / buildEpochMessages"]
    Reset --> Compare["PrefixTracker.compare (read-only)"]
    Compare --> Complete["Client.Complete"]
    Complete --> Admit["EstimateRequestTokens + Meter.Dispatch"]
    Admit --> Once["once() HTTP POST + readResponseBody"]
    Once --> Parse["parseChatPayload / parseChatSSEPayload / parseResponsesPayload"]
    Parse --> Usage["apiUsageWithExtras"]
    Usage --> Settle["Meter.EndWithScope / FailWithScope / failUnknownWithScope"]
    Settle --> Commit["PrefixTracker.commit + ToolDelivery"]
    Commit --> Run
```

## Transport, Errors, and Retries

`NewClient` defaults `Protocol` to `openai-chat`, `Timeout` to `5m`, `MaxAttempts` to `4`, and `MaxBackoff` to `60s`, trims trailing `/` from `BaseURL`, and runs `DetectCacheCapabilities` plus `validateCacheConfig`, retaining any invalid setting as `configErr` returned before dispatch (`internal/llm/client.go:381-432`, `internal/llm/client.go:602-674`). The HTTP transport clones `http.DefaultTransport` with `DisableCompression = true` so gateways default to identity encoding, and sets `CheckRedirect` to return `http.ErrUseLastResponse` because Go does not strip custom credential headers across cross-host redirects; 3xx responses surface as non-retryable `StatusError` values (`internal/llm/client.go:381-432`).

`once` posts JSON with `Accept-Encoding: identity` (unless overridden), maps transport failures to a redacted `TransportError`, and maps non-2xx responses to `StatusError` carrying parsed `Retry-After` seconds or HTTP dates (`internal/llm/client.go:882-960`, `internal/llm/client.go:1019-1054`). `readResponseBody` enforces `maxResponseBytes` (`32 << 20`) on both compressed and decompressed streams by reading one extra byte, returning `ProtocolError` codes `response_too_large`, `invalid_gzip`, or `incomplete_response` (`internal/llm/client.go:882-960`). On `openai-chat`, `isSSEPayload` routes event streams to `parseChatSSEPayload`, which enforces `maxSSELineBytes` (`4 MiB`), `maxSSEEventBytes` (`8 MiB`), `maxSSEEvents` (`32768`), `maxSSEChoices`/`maxSSETools` (`128`), and rejects conflicting usage revisions via `mergeChatUsage` (`internal/llm/sse.go:10-28`, `internal/llm/sse.go:252-330`). On `openai-responses`, `responsesBody` translates messages/tools into `input`/`instructions`/`max_output_tokens`, `parseResponsesPayload` extracts text, `function_call` items, and `nativeReasoning`, and SSE responses fail with `unsupported_response_stream` (`internal/llm/client.go:882-960`, `internal/llm/responses.go:8-90`, `internal/llm/responses.go:93-185`).

`Diagnostic` converts errors into publishable `(code, status, message)` tuples without leaking raw URLs, headers, or upstream text (`internal/llm/client.go:512-597`). Only `StatusError` codes `408`, `409`, `429`, and `>=500` plus non-canceled/non-budget transport errors are retryable; `ProtocolError` is never retried (`internal/llm/client.go:512-597`). Between retryable attempts, `Client.Complete` sleeps for exponential jittered `backoff` or `min(RetryAfter, MaxBackoff)` (`internal/llm/client.go:781-826`, `internal/llm/client.go:1019-1054`).

## Admission, Usage Parsing, and 5-Scope Metering

Before every HTTP attempt, `Client.Complete` serializes the request, checks `EstimateRequestTokens(body)` (`len(body)/4 + 1`) against `effectiveContextTokens(req)` (requests may tighten `Config.ContextTokens`, never enlarge it, returning `ErrContextBudget`), merges `RequestScope` from request and context, and reserves prompt plus completion allowance via `Meter.Dispatch` (`internal/llm/client.go:434-486`, `internal/llm/client.go:602-674`, `internal/llm/client.go:1019-1054`, `internal/llm/meter.go:386-446`). `Client.PriceRoute` exposes `cfg.BaseURL` strictly for local exact rate matching and must not be emitted in run telemetry (`internal/llm/client.go:434-486`).

`apiUsageWithExtras` parses native cache fields (`prompt_tokens_details.cached_tokens` or `input_tokens_details.cached_tokens` on Responses, `prompt_cache_hit_tokens`, `prompt_cache_miss_tokens`), write fields (`cache_write_tokens`, `cache_creation_input_tokens`), and gateway read aliases (`cached_tokens`, `cache_read_input_tokens`) (`internal/llm/client.go:174-293`). Conflicts, negatives, counts exceeding `PromptTokens`, or `miss` mismatches set `CacheAnomaly`, leave `CacheMeasured` false, and record wire evidence in `Usage.CacheFields` (`observe.CacheField`) (`internal/llm/client.go:97-138`, `internal/llm/client.go:174-293`). Only on Chat (`!ex.Responses`) when `fullPartition` proves `usageComplete` with `total`, matching positive `details.CachedTokens == hit`, and `hit == PromptTokens - miss` is a zero gateway read alias tolerated as `CompatibilityZero: true`; neither positive aliases nor write counts override native zero (`internal/llm/client.go:174-293`).

`Meter` tracks five scopes—`Request` (`RequestRecord`, capped at `2048`), `Task`, `Session`, `Worker` (`ScopeStats`), and run-wide `Stats`—alongside `PrefixFamily` cold/hot/overlapping-cold dispatch classification (`internal/llm/meter.go:19-58`, `internal/llm/meter.go:386-446`, `internal/llm/meter.go:804-866`). Unmeasured cache telemetry reports `CacheTelemetryUnmeasured` (`partial` when mixed, `measured` when all completed requests measured) with `nil` hit-rate pointers rather than `0`. On success, `EndWithScope` releases the reservation and settles exact usage or calls `settleUnknownLocked` for missing/partial counts (`internal/llm/client.go:695-780`, `internal/llm/meter.go:472-528`). On failure, explicit rejections (`StatusError` `< 500` and `!= 408`) call `FailWithScope` to release the reservation, while `5xx`, `408`, transport, and post-2xx read errors call `failUnknownWithScope`, incrementing `UsageUnknownFailures` and charging conservative estimates; exceeding bounds or setting `Budget.RequireReportedUsage` trips sticky `BudgetUncertain`, causing `Exhausted` and future `Dispatch` calls to refuse admission and clearing `TokenBudgetEnforced` (`internal/llm/client.go:781-826`, `internal/llm/meter.go:651-717`, `internal/llm/meter.go:804-866`).

## Capability-Gated Caching and Prefix Tracking

`DetectCacheCapabilities` enables `prompt_cache_key`, `prompt_cache_retention`, and `tool_choice: "none"` automatically only for `https://api.openai.com/v1` (with no userinfo, query, or fragment) or when explicitly opted in via `cache.enabled: on` / `final_tool_choice: none`; `ValidateCacheConfig` rejects `cache.key` or `cache.retention` on unsupported routes, retention values outside `in_memory`/`24h`, and `final_tool_choice` outside `none`/`omit` (`internal/llm/cache.go:32-83`, `internal/llm/client.go:296-377`). When enabled, `applyCacheParams` hashes `[PromptContractVersion, ToolSchemaVersion, BaseURL, Protocol, Model, CacheIdentity, req.PromptCacheKey, cfg.Cache.Key]` with SHA-256 into `"rwiki-" + hex[:24]`, keeping raw salts off the wire (`internal/llm/cache.go:32-83`). `CanonicalToolSpecs` returns a sorted copy with compacted canonical JSON parameters (`internal/llm/cache.go:85-123`).

`PrefixTracker` persists only SHA-256 digests and byte lengths across turns and sequential `Draft -> Repair` sessions over five segments: `tool_schema`, `system_prompt`, `project_context`, `task_prompt`, and `conversation` (`internal/llm/cache.go:125-202`, `internal/llm/cache.go:204-286`). `compare` is strictly read-only; `Client.Run` invokes `commit` only after `Client.Complete` succeeds, preventing pre-dispatch budget errors, cancellations, or failed attempts from polluting prefix diagnostics (`internal/llm/cache.go:125-202`, `internal/llm/loop.go:365-439`).

## Bounded Tool Loop, Context Epochs, and Delivery Lifecycle

`Client.Run` enforces `MaxSteps` (default `16`), `ContextTokens` (default `64000`, capped by `Config.ContextTokens`), `EpochTriggerTokens` (default 80% of `ContextTokens`), `MaxToolOutput` (`24000` bytes), and optional `MaxTurnToolOutput` (`internal/llm/loop.go:112-156`, `internal/llm/loop.go:255-320`). Within an epoch, sent messages are append-only; `MarshalJSON` emits `"content": null` for tool-only assistant turns (`internal/llm/client.go:35-94`). On the final turn, tools stay attached with `tool_choice: "none"` on supported routes, falling back to omitting tools if schema bytes alone exceed `ContextTokens`; tool calls on the final turn or carrying `nativeReasoning` return errors (`ErrNoAnswer` or `unsupported_responses_reasoning`) (`internal/llm/loop.go:365-439`).

Before dispatch, `maybeResetEpoch` checks whether the serialized request exceeds `epochTrigger`; if evictable history precedes `protectedTailStart`, `buildEpochMessages` starts epoch `N+1` with the byte-identical `StaticMessage`/`ProjectContextMessage` prefix, a deterministic user epoch notice (detailed first, compact fallback), the most recent `RepairMessage` if evicted, and the unmodified protected tail (latest assistant+tool batch plus any trailing user turn), dropping evicted `toolVersion`/`toolState` so stale reads must be re-fetched (`internal/llm/client.go:35-94`, `internal/llm/loop.go:702-770`, `internal/llm/loop.go:810-953`).

Tool batches execute via `runTool` (`ContextAware` > `Versioned` > `Run`) with `WithDeliveryTracking` and `WithToolCallID`, enforcing `validToolCallIDs` on parsed responses and UTF-8-safe clipping (`internal/llm/loop.go:17-100`, `internal/llm/loop.go:636-686`). After running a batch, `fitUnsentBatchToContext` trims only unsent `msgs[batchStart:]` tool payloads (never sent history) and clears their `toolVersion`/`toolState`; clipped entries then recompute state via `RecomputeState` or `StateFromDelivered` (`internal/llm/loop.go:554-599`, `internal/llm/loop.go:810-953`). Although `DeliveryStatus` also declares `DeliveryAdmitted` and `DeliveryDispatched`, `Client.Run` stages `DeliveryPrepared` (with `runTool` passing `DeliveryGenerated` during clip recomputation) and invokes `OnDelivery`/`OnDelivered` only after the next `Complete` succeeds (`DeliveryConfirmed`) or fails (`DeliveryUncertain`, `OnDelivery` only) (`internal/llm/loop.go:17-100`, `internal/llm/loop.go:365-439`, `internal/llm/loop.go:554-599`, `internal/llm/loop.go:636-686`).
