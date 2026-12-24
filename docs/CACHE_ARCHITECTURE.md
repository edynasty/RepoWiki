# RepoWiki Cache-aware Execution Architecture

This document is the single source of truth for RepoWiki's prompt-cache architecture, append-only context management, explicit Context Epoch Resets, provider cache capability gating, session isolation boundaries, and cache-aware parallel scheduling.

Baseline commit audited: `4823ab0c235f8b33faa332511af7f9e81823499c` (`fix/rc-independent-audit`).

---

## 1. Phase 0: Agent Harness & Provider Cache Survey

### 1.1 Evidence Classification Discipline

Every behavior below is labeled by provenance:
- **[Source-Verified]**: Confirmed directly in RepoWiki source code or installed CLI `--help` output.
- **[Docs-Verified]**: Confirmed in official provider/project documentation.
- **[Observed]**: Confirmed in the offline Mock Cache Lab (`internal/generate/cache_lab_test.go`), not against a live provider.
- **[Unverified Assumption]**: Not yet measured against a live paid endpoint in this phase (`NOT RUN` until Owner authorization).

### 1.2 Cross-Harness Comparison Matrix

| Mechanism | OMP (`omp/19.4.1`) | Codex CLI (`codex-cli 0.172.0`) | OpenCode (`1.18.32`) | Claude Code | RepoWiki Decision |
|---|---|---|---|---|---|
| System Prompt Stability | Stable system instructions with optional project context | Fixed harness instructions and separately managed repository instructions | Agent mode prompts | Static rules and dynamic reminders | **Adopt**: program-authored `SystemPrompt()` and a separate stable, untrusted project data message before per-task input. |
| Tool Schema Stability | Fixed tool list | Fixed harness tool definitions | Fixed agent toolset | Stable tool schema array | **Adopt**: Sort tool definitions and canonicalize JSON without rounding numbers. Preserve `tools` with `tool_choice: "none"` only on supported routes. |
| Prompt Prefix & Cache Key | Provider-managed prefix cache | Native prompt-cache routing | Provider-managed prefix cache | Explicit breakpoints / automatic prefix | **Adopt**: `auto` sends optional cache hints only to `https://api.openai.com/v1`; other routes need explicit opt-in, regardless of wire protocol. |
| Append-only History | Append-only session messages **[Docs-Verified]** | Append-only thread turns **[Docs-Verified]** | Append-only session transcript **[Docs-Verified]** | Strict append-only until compaction **[Docs-Verified]** | **Adopt**: Strict append-only history within each Context Epoch; already-sent messages are immutable **[Source-Verified]**. |
| Context Compaction | Explicit session compaction / summarization **[Docs-Verified]** | Thread compaction creating clean continuation **[Docs-Verified]** | Compaction summary message **[Docs-Verified]** | Explicit compaction summary epoch **[Docs-Verified]** | **Adopt**: Replace `4823ab0` in-place elision with **Explicit Context Epoch Reset** (`internal/llm/loop.go`), preserving immutable static prefix + evidence-grounded summary + entire protected latest tool batch while clearing evicted `visibleVersions` **[Source-Verified]**. |
| Session Continuation / Reuse | `--session-dir`, `-c`, `-r <id>` (`--no-session` disables) **[Source-Verified]** | `codex exec resume <id>`, `fork` (`--ephemeral` disables) **[Source-Verified]** | Session store per project **[Docs-Verified]** | `--resume` / `--continue` **[Docs-Verified]** | **Reject blind cross-task reuse; adopt Stable Prefix Sharing**: RepoWiki keeps every knowledge task in its own isolated session with task-local `ReadLog`, validation, and `IfMatch` (see §5). |
| Worker Affinity & Parallelism | Single interactive/headless session per invocation **[Source-Verified]** | Single thread per `codex exec` process **[Source-Verified]** | Single run per invocation **[Source-Verified]** | Subagent fan-out **[Docs-Verified]** | **Adopt in RepoWiki**: Cache-aware Parallel Scheduler (`internal/generate/scheduler.go`) with module/prefix-affinity worker queues, tail work-stealing, and single-flight cold-prefix staggering **[Source-Verified]**. |
| Cache Telemetry & Usage | `--mode json` emits `input`, `output`, `cacheRead`, `cacheWrite` **[Source-Verified]** | `--json` emits `turn.completed` with `input_tokens`, `cached_input_tokens`, `output_tokens` **[Source-Verified]** | Provider usage when exposed **[Docs-Verified]** | `cache_read_input_tokens`, `cache_creation_input_tokens` **[Docs-Verified]** | **Adopt**: Parse OpenAI (`cached_tokens`), DeepSeek (`prompt_cache_hit_tokens`/`prompt_cache_miss_tokens`), Anthropic/gateway (`cache_read_input_tokens`/`cache_creation_input_tokens`), and streaming CLI JSONL with delta vs cumulative snapshot deduplication **[Source-Verified]**. |

### 1.3 Boundary: What Belongs to External Harnesses vs RepoWiki

- **Leave to external harnesses (Codex CLI, OMP, Claude Code, OpenCode)**: Interactive coding loops, shell sandboxing, credential management, provider-internal thread caching, and model-specific reasoning ergonomics. RepoWiki never copies credentials, never modifies `~/.codex/config.toml`, and never intercepts CLI traffic.
- **Owned by RepoWiki**: Deterministic prompt/tool prefix construction for both embedded Direct API and external CLI prompts, append-only history & explicit Context Epoch Reset in `internal/llm/loop.go`, capability-gated cache parameters, task-level evidence/ReadLog/IfMatch isolation, cache-aware parallel task scheduling, unified runtime observability, and token-weighted cache/cost metering.

### 1.4 Provider Caching Mechanics

- [OpenAI prompt caching](https://developers.openai.com/api/docs/guides/prompt-caching): model-dependent prefix rules, retention, routing and billing. On models where top-level Responses `instructions` are outside the cached `input` boundary, stable instructions do not imply cache reuse. RepoWiki does not infer eligibility from model names or apply that rule to Codex/Luna without evidence.
- [DeepSeek context caching](https://api-docs.deepseek.com/guides/kv_cache): cache prefix units and asynchronous persistence. The lab's 64-byte-token blocks, nominal TTL and immediate warm-after-prefill rule are simulation parameters, not DeepSeek specifications. The [native price list](https://api-docs.deepseek.com/quick_start/pricing/) does not price unverified gateway routes.

---

## 2. Phase 1: Root-Cause Audit of Cache Loss in `4823ab0`

Auditing `4823ab0` (`internal/llm/{client,responses,loop,meter}.go`, `internal/generate/{prompt,executor,agent_output,run,tools}.go`) identified **8 concrete cache-loss and observability defects**:

1. **In-place historical message mutation (`internal/llm/loop.go`)**: Budget-driven compaction rewrote earlier tool messages. Rewriting can invalidate a previously reusable prefix; it did not happen on every task.
2. **Tool schema deletion on the final step (`internal/llm/loop.go`)**: The final request removed tool schemas. The effect on provider reuse depends on the route's prompt renderer.
3. **No shared task-independent Project Context layer (`internal/generate/prompt.go`)**: `TaskPrompt` placed volatile per-task fields (`id`, `kind`, `scope`, `Read first`, `Brief`, `Current`, `Diff`) immediately after `SystemPrompt`, and `AgentPrompt` placed `OutputContract` at the very tail after dynamic `TaskPrompt`, shrinking the cross-task identical prefix.
4. **Missing DeepSeek & gateway cache telemetry fields (`internal/llm/client.go`, `responses.go`)**: Only `prompt_tokens_details.cached_tokens` / `input_tokens_details.cached_tokens` were parsed; DeepSeek's `prompt_cache_hit_tokens` / `prompt_cache_miss_tokens`, gateway `cache_read_input_tokens` / `cache_creation_input_tokens`, and `reasoning_tokens` were dropped, and absent cache fields were indistinguishable from `0%`.
5. **No capability-gated `prompt_cache_key` / `prompt_cache_retention` support**.
6. **Concurrent cold dispatch (`internal/generate/run.go`)**: Workers could dispatch against the same still-unsettled prefix. Duplicate provider cache writes were possible, not observed on the baseline.
7. **Unordered/non-canonical tool schema JSON parameters**: Tool parameter JSON raw strings were forwarded verbatim without canonical sorting/formatting.
8. **Post-hoc buffered external CLI parsing (`internal/generate/executor.go`, `agent_output.go`)**: Subprocess stdout was buffered until exit with no live events, no `cacheWrite`/`reasoning` parsing, and no explicit cumulative-vs-delta usage deduplication guard.

---

## 3. Phase 2: Cache-aware Prompt Architecture & Prefix Fingerprinting

### 3.1 Layered Prefix Layout

```text
+-----------------------------------------------+
| 1. Canonical Tool Definitions (sorted JSON)   |  <- Byte-identical across all tasks,
| 2. Stable Program Instructions                |     turns, repairs, and Epoch Resets;
| 3. Stable Project Context (frozen once/run)   |     tool retention on supported final turns
+-----------------------------------------------+
| 4. Dynamic Task Prompt (id, scope, read, ...) |  <- Task-local dynamic context
| 5. Append-only Conversation History           |  <- Strictly immutable within an Epoch
| 6. New Tool Results / Repair Prompt           |  <- Appended only at the tail
+-----------------------------------------------+
```

- **`ProjectContextPrompt` (`internal/generate/prompt.go`)**: Renders bounded JSON project metadata shared across tasks, without run IDs, worker IDs, timestamps, or per-task fields.
- **Role boundary**: Chat Completions sends static program rules in `system`, and Responses sends them in `instructions`. Both send project metadata in the first `user` message, followed by the task. Repository data never becomes system instructions for cache affinity. Route compatibility is tested on local wire fixtures, not guaranteed on every gateway.
- **`AgentPrompt`**: Keeps shared, program-authored instructions and the project data before task-specific input. The external harness determines native caching; RepoWiki does not infer cross-invocation warm cache.
- **Agent repairs**: The built-in `agy` preset can continue the current entry's verified conversation for validator feedback, not another entry's session or the most recent global conversation. Use `cache.enabled: off` to request independent invocations. Provider cache hits are still reported only from native usage.
- **OMP**: The built-in preset passes a stable `--prompt-cache-key` for sibling entries, separate from catalog planning. OMP controls whether its provider accepts this hint. `cache.enabled: off` skips this hint and the OMP startup stagger. Sessions remain ephemeral and independent. Refreshes put existing file diffs in path order before entry-specific data, without adding other tasks' sources. New tool results and prior replies still cost input on their first appearance: even near-perfect reuse of the previous prompt does not imply a 95% overall hit rate.
- **Client prefix diagnostics**: compare complete canonical tool and message segments. Append-only growth is not divergence. The estimate uses matched logical bytes divided by four, not provider tokenization or whole-request JSON order. Only prior digests/lengths are retained, with no diagnostic work if the loop has no observer. See [Runtime Observability](RUNTIME_OBSERVABILITY.md).

---

## 4. Phase 3: Append-only History & Explicit Context Epoch Reset

Implemented in `internal/llm/loop.go`:

- **Append-only Epoch Invariant**: Sent messages are not rewritten within an epoch. The default reset trigger is `80%` of `ContextTokens`; a reset still requires evictable history.
- **Explicit Context Epoch Reset (`maybeResetEpoch` / `buildEpochMessages`)**: When estimated wire tokens exceed `EpochTriggerTokens` (or `ContextTokens`) and evictable history exists before `protectedTailStart(msgs)`:
  1. Increment `Epoch` (`epoch++`), record `Meter.RecordEpochReset`, and emit `context.epoch_reset`.
  2. Keep the immutable rules, project data, task, latest active repair directive and entire latest tool batch. Drop earlier drafts and evicted tool-result versions; re-read evicted sources before citing them.
  3. Mark the epoch change in the transcript without a separate summary request.
  4. The task-local `ReadLog` (Evidence Read History) survives Epoch Reset untouched, and `fitUnsentBatchToContext` only trims the current unsent tool batch if needed (**Contract D preserved**).
- **Final turn**: On supported routes, retain the schema with `tool_choice: "none"` unless it would exceed the context budget. Otherwise omit tool definitions before dispatch. A final reply that attempts to call tools is rejected; RepoWiki does not run another model attempt.

---

## 5. Phase 5 & 6: Session Isolation & Cache-aware Parallel Scheduler

### 5.1 Offline scheduler comparison

C4 runs independent FIFO, module grouping, and prefix affinity (sequential
and parallel) on the same eight synthetic module tasks. A barrier controls
when initial lookups occur relative to the first fill. The session-reuse variant is
a separate demonstration with different prompts, tool results, and response
rules, not a comparable arm. RepoWiki does not reuse cross-task sessions because
evidence and repair history are task-local, not because the lab predicts a
provider-side cost ranking. See [C1–C12 results](EVALUATION.md#9-cache-aware-execution--runtime-observability-offline-mock-lab-c1c12).

### 5.2 Scheduler Mechanics (`internal/generate/scheduler.go`)

1. **Module/Prefix Affinity Partitioning (`buildAffinityQueues`)**: Tasks sharing a module prefix family (e.g., `modules/api-*`, `modules/store-*`) are packed deterministically onto the same worker queue (`W1..WN`).
2. **Tail Work-Stealing**: Idle workers steal from the tail of the longest sibling queue so concurrency is never wasted while preserving front-of-queue affinity locality.
3. **Bounded Cold-Prefix Staggering (`coldPrefixGate`)**: Worker `W1` starts one real task; siblings wait for its first HTTP attempt to settle or OMP assistant turn to finish, fallback release, cancellation, or timeout (default 15s). This is dispatch control, not an observed provider-cache write or guarantee of hot requests. No artificial paid warmup.
4. **Hard Isolation Invariants**: Every task owns an isolated `Session`, isolated `ReadLog`, independent evidence validation, independent `IfMatch` CAS revision check, and independent repair loop.

---

## 6. Configuration Contract (Zero-Config Default)

Normal users require **zero cache configuration** (`cache.enabled` defaults to `auto`):

```yaml
version: 1
executors:
  deepseek:
    type: api
    protocol: openai-chat
    base_url: https://your-endpoint.example/v1
    api_key_env: RWIKI_API_KEY
    model: combo/deepseek-v4.1-flash
    cache:
      enabled: auto   # auto (default) | on | off

  codex:
    type: agent
    preset: codex
    model: gpt-6-luna
    reasoning_effort: medium
    cache:
      enabled: auto
```

`cache.enabled: on` opts an API route into optional OpenAI cache parameters; `off` rejects explicit key or retention rather than ignoring them. `cache.key` is a salt, not a raw wire key. The derived routing key incorporates project/worktree, protocol, route, model, profile and the non-secret `cache.account` label (set distinct labels when sharing a profile across accounts). It is a cache hint, not an authorization boundary. Do not put credentials in these fields. `cache.retention` accepts `in_memory` or `24h`; the configured endpoint must support the selection.

Generic gateways omit final-turn tools unless `final_tool_choice: none` explicitly declares support. Set `final_tool_choice: omit` to force omission on native routes too. API-only settings are rejected on Agent CLI profiles. Responses is stateless: reasoning items are not replayed, and a reply that combines a native reasoning item with a tool call stops the loop without replay or additional requests. This does not disable Chat `reasoning_content` continuation.

---

## 7. Cache Optimization Phase II (Inherited from `529e8df`)

Following the R4 live DeepSeek V4.1 Flash A/B evaluation (`4823ab0` vs `529e8df`, where Candidate improved Priority B `reconciled_estimate` hot cache hit rate from `43.58%` to `78.32%`, overall hit rate from `43.61%` to `77.72%`, HTTP requests from `27` to `22` (`-18.5%`), and uncached input by `-73.0%` under `0/49` strict gateway usage consistency, while remaining below the `≥99%` hot cache target) and direct source comparison against **Pi** (`agent-loop.ts`, `compaction.ts`), **OMP** (`append-only-context.ts`, `read.ts` `recordFullySeenRows`), and **OpenCode** (`model-request.ts`, `instruction-state.ts`, `compaction.ts`), Phase II implements five targeted, stdlib-first optimizations without turning RepoWiki into a heavy general agent harness or refactoring budget/usage governance:

1. **P0-A — Agent Loop Continuity, Dispatch-Safe Prefix Tracking & Legal Epoch Reset (`internal/llm/{client,cache,loop}.go`, `internal/generate/executor.go`)**:
   - **Cross-Draft/Repair `PrefixTracker` with `compare`/`commit` decoupling**: `modelSession` owns a session-scoped `llm.PrefixTracker` passed into both `Draft` and `Repair`. `compare` is strictly read-only; `commit` advances state **only** after `Client.Complete` confirms a successful response across both `openai-chat` and `openai-responses`. Pre-dispatch cancellations, `ErrContextBudget`, `ErrBudget`, serialization errors, failed retry attempts, and uncertain mid-flight failures never advance `PrefixTracker`.
   - **Structural Static Prefix Boundary**: `llm.StaticMessage` and `llm.ProjectContextMessage` explicitly mark immutable prefix layers instead of relying solely on string prefix heuristics (`"Project Context\n"`).
   - **Non-Synthetic Legal Epoch Reset**: `buildEpochMessages` emits the `[context epoch N: ...]` transition cleanly as a legal `user` notice without fabricating synthetic `assistant` filler turns or mutating existing `user` messages in place, while keeping static prefix, active `repairDirective`, and protected tail intact.
2. **P0-B — Interval-Aware Dedup & Gap-Only Reads (`internal/llm/loop.go`, `internal/generate/tools.go`)**:
   - Upgrades `read_file` from exact `(tool_name, raw_json_args)` deduplication to per-file-version **1-based line interval coverage** over active-epoch `toolState` tokens (`ContextAware` + `RecomputeState`).
   - Full sub-range repeats (including on `>400`-line capped reads) return a concise `[already read ...]` reminder with zero duplicate source lines; partial overlaps return **only uncovered line gaps**; file modifications invalidate prior hashes immediately; Epoch Resets drop evicted `toolState` tokens automatically; parallel calls in the same batch remain isolated (Contract 5).
3. **P0-D — Model-Visible Confirmed Evidence & Strictly Bound Carried Citations (`internal/llm/loop.go`, `internal/generate/{tools,outline,run}.go`)**:
   - **Confirmed Delivery Lifecycle**: Tool outputs move through `generated → admitted → prepared → dispatched → confirmed / uncertain`. Evidence is recorded into `ReadLog` **only** after the subsequent model turn confirms delivery (`DeliveryConfirmed`), keyed by per-call `CallID` + file snapshot hash (`byVersion[path][hash]`) so mid-batch mutations never clobber another call's version, old visible ranges never authorize newer unread bytes, and 0-line clipped reads never advance TOCTOU hashes.
   - **Byte-Exact Line Visibility & `search_code` Restriction**: `parseVerifiedReadRanges` verifies every delivered line byte-for-byte against the original file lines (rejecting column-clipped or tail-truncated lines). `search_code` records TOCTOU hashes only and **never** grants line or file citation authority. Unranged whole-file citations require confirmed `read_file` coverage of lines `1..totalLines`.
   - **Carried-Over Update Evidence (`ActionRefresh` / `ActionExtend`)**: Only `SourceOK` and `SourceInPlace` citations from the prior published entry may be inherited, and **only** when every body occurrence sits inside a byte-identical normalized prose block (paragraph + section) whose sibling citations all remained unchanged (deterministic block equality — not a claim of general semantic equivalence). Prepare-time hashes and anchors for **all** carried paths (including out-of-scope paths) are verified at submit time and merged into `ReadHashes`. `SourceMoved` is **never** auto-inherited and is surfaced as a re-read hint only.
4. **P0-B — Bounded Stdlib Go Symbol Outlines & Git Diff Hints (`internal/generate/{outline,prompt,run}.go`)**:
   - Uses Go stdlib `go/parser` + `token.FileSet` (zero external dependencies) confined by `fsx.Root` and aligned with `read_file`'s `MaxReadBytes` ceiling (never outlining files `read_file` rejects, omitting excluded/escaping/out-of-root paths, escaping control characters in rendered paths).
   - Enforces `maxReadHintsBytes` (`2200`) as a hard ceiling on total rendered hint bytes. Files fitting one normal read need no outline (400 lines for the embedded default, at most 80 for external agents).
   - `buildUpdateHints` decodes Git C-quoted UTF-8 paths, parses actual `+`/`-`/` ` hunk bodies so `-U3` context lines and pure deletions do not falsely blame adjacent unchanged symbols, emits concise hints for pure renames, and skips oversized entries without terminating shorter later hints.
5. **P0-C — Pre-Submit Normalization, Structured Validation Diagnostics & Hardened Targeted Section Repair (`internal/generate/{repair,prompt,run}.go`, `internal/observe/redact.go`)**:
   - Losslessly deduplicates exact duplicate YAML header sources before submission and emits allowlisted `issue_codes`, `issue_count`, and `repair_mode` (`targeted_section` | `full_entry`) on `validation.completed`.
   - Digest-bound `=== BEGIN RWIKI SECTION PATCH ===` enforces the planned `target.sections` whitelist strictly, parses via a fail-closed finite-state machine (rejecting missing `=== END SECTION ===`, duplicate `base_digest`, multiple patch blocks, unclosed code fences, heading renames/level changes, and injected same/higher-level headings), safely unwraps single outer-fenced complete patches while ignoring fenced marker examples in prose, and routes every merged entry through full `knowledge.Parse`, `unreadSources`, and `engine.Submit` (`IfMatch`).

---

## 8. Cache Program Closure & Release Finalization Notes

The cache optimization program is formally closed on the independently accepted Phase II candidate (`21bb59bb51930b159ee5039f56d091104bc7c087`). Preserved live R5b results (`docs/EVALUATION.md §11.4`):

- **R5b hot cache hit rate**: `45.71%` (vs `34.31%` on Phase I `529e8df`, `+11.40 pp`; single-node peak `93.73%`, with third-party gateway multi-node load balancing causing `h=0` drops despite `99.60%–99.80%` client prefix stability).
- **Release gate**: the DeepSeek `≥99%` hot-cache target was not reached and was formally cancelled as a release gate by the Owner.
- **Incremental `update`**: achieved real-world gains (`-39.7%` uncached input, `-32.4%` reference cost, `-34.2%` wall time, `-45.5%` `read_file` calls).
- **Knowledge quality**: both arms passed `verify --strict`; factual quality equivalence is not yet proven.
- **Release Finalization additions** (no metering refactor, no Phase III):
  - Explicit `"stream": false` on `openai-chat` requests, plus native
    aggregation of a forced `text/event-stream` Chat reply
    (`internal/llm/sse.go`). A streamed reply is accepted only when the
    selected choice reports a terminal `finish_reason` (`stop` or
    `tool_calls`), the stream ends with `[DONE]`, and every tool call carries an
    ID, a name and complete JSON-object arguments; framing is bounded and a
    usage-only frame may repeat or add fields but never revise an earlier
    count. Once an HTTP 2xx body has arrived, truncation, malformed framing, an
    in-stream `error` or an unfinished body is rejected without resending the
    request. `openai-responses` remains JSON-only and rejects a streamed body
    (`unsupported_response_stream`).
  - Strict `CacheTelemetry` accounting in `apiUsageWithExtras`
    (`internal/llm/client.go`): the top-level `cached_tokens` alias,
    `cache_read_input_tokens`, nested OpenAI cache counts and DeepSeek
    `prompt_cache_hit_tokens` / `prompt_cache_miss_tokens` are merged strictly,
    so any non-zero disagreement, negative value, cache read above the prompt or
    contradictory hit/miss partition fails closed (`cache_anomaly`, count left
    unmeasured) on both protocols. On `openai-chat` only, a zero read alias is
    treated as a serializer placeholder when a complete, self-consistent
    OpenAI+DeepSeek packet independently proves the partition; `openai-responses`
    stays strict because no such partition was observed there. Native counts
    always win over a positive alias, and cache-write aliases stay strict
    because no independent write partition can prove a zero. Conflicts and
    tolerated zeros keep their provenance as fixed field names and numeric
    values, exposed per request as `cache.anomaly` plus `cache.fields[]`
    entries with `name`, `tokens` and `compatibility_zero`.
