# RepoWiki Runtime Observability & Metering

This document is the single source of truth for RepoWiki's unified runtime event model, token/cache/cost metering, real-time terminal monitor, persistent redacted logs, read-only monitoring CLI, and external agent CLI streaming observability.

---

## 1. Unified Runtime Event Model (`internal/observe`)

All runtime events share a versioned schema (`schema_version: 1`), strictly monotonic `sequence` numbers assigned atomically by `observe.Bus`, UTC timestamps, and sanitized metadata:

- **Lifecycle events**: `run.started`, `run.completed`, `run.failed`, `run.interrupted`
- **Worker events**: `worker.started`, `worker.idle`, `worker.stopped`
- **Task & session events**: `task.queued`, `task.started`, `task.completed`, `task.failed`, `task.rejected`, `task.skipped`, `session.started`, `session.reused`, `session.completed`
- **HTTP & tool events**: `request.started`, `request.completed`, `request.failed` share a `request_id`; `tool.started`, `tool.completed`, `tool.failed` identify tool activity.
- **External Agent events**: `agent.invocation.*`, `agent.turn.*`, and `agent.usage.observed` have a separate `invocation_id`; reported turn boundaries can be correlated by `turn_id`. Usage observations replace the previous invocation snapshot rather than adding another charge.
- **Cache & context events**: `cache.observed`, `context.compacted`, `context.epoch_reset`
- **Validation, publication & budget events**: `validation.started`, `validation.completed`, `publication.completed`, `budget.updated`, `budget.exhausted`

### Concurrency & Non-Blocking Guarantees

- `observe.Bus` dispatches events to per-subscriber bounded queues (`4096` events) drained on dedicated goroutines in strict `sequence` order.
- A full subscriber queue retains the queued prefix, then records `log.gap` with the dropped count and preserves the run terminal event. Terminal output and the file recorder drain independently; a stalled observer cannot hold up execution or cancellation indefinitely.
- The final `evidence` receipt is separate from the execution result. JSONL generation emits it as `run.evidence` after the terminal event. A gap, truncation, drain timeout, or write failure is not evidence of failed knowledge publication; successful publication is not evidence of a complete log.

---

## 2. Token, Cache & Cost Metering (`internal/llm/meter.go`, `internal/observe/pricing.go`)

### 2.1 Scoped Accounting

`llm.Meter` accounts tokens and cache metrics simultaneously at **5 scopes**:
1. **Request** (`RequestRecord`, bounded to 2,048 records per run)
2. **Task** (`ScopeStats` keyed by `task_id`)
3. **Session** (`ScopeStats` keyed by `session_id`)
4. **Worker** (`ScopeStats` keyed by `worker_id`)
5. **Run** (`llm.Stats`)

Tracked token dimensions: `PromptTokens` (Input), `CachedTokens` / `CacheReadTokens`, `UncachedInputTokens`, `CacheWriteTokens`, `CompletionTokens` (Output), `ReasoningTokens`, and `Total()`.

### 2.2 Token-Weighted Cache Hit Rates & Frozen Cold/Hot Rule

Run-level and scope-level cache hit rates are strictly **token-weighted** (never a naive arithmetic mean of per-request percentages):

```text
Cache Hit Rate = SUM(Measured Cached Input Tokens) / SUM(Measured Input Tokens) * 100%
```

- **Cold vs hot are local dispatch cohorts**, not provider cache state. An embedded attempt is cold if its prefix family has not yet received a usable response, or the local observation window has elapsed. Overlapping cold dispatches stay cold regardless of completion order. Production uses the run as its window; a test can provide a clock and a shorter window. First task and epoch attempts are tracked separately. The bounded startup gate releases on settlement, failure, cancellation, or timeout; it never sends artificial warmup calls. Native CLI turns have no known HTTP dispatch cohort.
- **Honest telemetry distinction**:
  - Absent cache fields -> `CacheTelemetry: "unmeasured"`, hit rate pointer is `nil` (omitted in JSON, rendered as `unmeasured` — **never `0%`**).
  - A consistent reported zero with reported input is measured, not missing; contradictory read counts are unmeasured.
  - Mixed responses report request coverage and input-token coverage (measured input divided by reported input). The measured-subset rate is labeled separately; the full-run rate is absent if coverage or settlement is incomplete. Reservation estimates do not enter the cache denominator.
  - Per-attempt `cache.anomaly` identifies conflicts. `cache.fields` retains the conflicting counts and the narrowly accepted Chat zero aliases (`compatibility_zero: true`), using fixed field names and numeric values rather than provider text.
- **Contract D preservation**: Every Direct API request still passes unified `Client.Complete` context admission and `Meter.Begin`/`End`/`Fail`/`failUnknown`/`settleUnknown`/`BudgetUncertain` settlement before any HTTP dispatch.

### 2.3 Reference Pricing & Cost Basis Separation

`observe.EstimateCost` separates cost provenance via `CostSummary.Basis`:
- `confirmed_billing`: Reserved exclusively for provider-confirmed billing data.
- `reference`: Calculated from user-configured `pricing:` rates (per 1M tokens) keyed by exact reported model and matched to the actual configured API base URL or `agent:<profile>`. Each row needs `route`, `provider`, `currency`, `price_source`, and `effective_date`. Aliases and unmatched routes do not inherit a rate.
- `conservative_estimate`: Uses local reservation settlement or undiscounted input where cache reads are unreported.
- `subscription`: Requires `billing_mode: subscription` on the Agent CLI profile; not inferred from Codex, authentication, or output format.
- `unmeasured`: Used when the rate or usage needed for a defensible total is unavailable.

Configure `cache_write_mode: replacement` when writes replace uncached input, or `surcharge` when the write charge is additive. Missing required write telemetry leaves the cost unmeasured. Net savings include the write charge; these values are not provider invoices.

Client prefix diagnostics compare complete canonical tool and message segments.
Normal append does not set `prefix_changed_at`. `longest_common_prefix` is
matched segment bytes divided by four, not a provider-token count or cache hit
prediction. Changes to request options such as `tool_choice` are outside this
diagnostic; a provider's renderer may still invalidate its cache on those changes.

---

## 3. Real-Time Terminal Monitor (`internal/observe/monitor.go`)

Supported on `rwiki generate` and `rwiki update` via `--output`:

| Mode | Behavior | ANSI Escape Codes |
|---|---|---|
| `auto` (default) | Detects TTY (`ModeCharDevice` + not `CI`/`NO_COLOR`/`TERM=dumb`); renders live in-place dashboard on TTY, automatically degrades to `plain` in pipes/CI | TTY only; **zero ANSI** in pipes/CI |
| `plain` | Deterministic line-by-line progress on `stderr` + summary on `stdout` | **Zero ANSI** |
| `json` | Silent during run; single machine-readable JSON report on `stdout` | **Zero ANSI** |
| `jsonl` | Real-time redacted `Event` JSON lines on `stdout` | **Zero ANSI** |

---

## 4. Persistent Run Logs, Redaction & Diagnostics (`internal/observe/store.go`)

Each `generate` / `update` with tasks to execute records its run under the existing user state directory:

```text
<RWIKI_HOME>/worktrees/<project>-<hash>/runs/
└── <run-id>/
    ├── run.json       # atomic live/final RunMeta (0600)
    ├── events.jsonl   # append-only redacted event stream (0600, 32 MiB cap)
    └── summary.json   # atomic final generate.Report (0600)
```

- **Backward compatibility**: `Store.List()`, `Store.Resolve()`, and `generate.LastRun()` seamlessly read both modern `<run-id>/` directories and legacy `<run-id>.json` records.
- **Default privacy & redaction (`internal/observe/redact.go`)**:
  - Never persists API keys, `Authorization`/`Bearer` headers, Codex credentials, raw prompts, repository source code, full tool outputs, or hidden `reasoning_content`.
  - Provider response bodies, external Agent stderr, and raw validation feedback do not enter new run diagnostics. Logs retain program-authored messages, typed errors, HTTP status, bounded labels, and allowlisted metadata. Native session IDs are hashed for correlation. This does not retroactively rewrite older run files.
  - Historical executor labels are checked again when read. Invalid labels are omitted from the view; the original records are not changed.
- **Operational safety**:
- The run store refuses links and special files inside the user-state path. New directories and files are created with `0700` and `0600` respectively, and summary and metadata are each written atomically.
- Rotation retains the newest 50 recognized finished runs by start time; unknown content and an active run are not candidates for deletion.
- Event reads and writes are bounded at 32 MiB per log and 4 MiB per record. History diagnostics distinguish corrupt records, sequence gaps, truncation, and whether a terminal event was seen. Failed final metadata writes are reported even if the summary succeeded.

---

## 5. Read-Only Monitoring CLI (`rwiki runs` & `rwiki logs`)

All monitoring commands are strictly **read-only**: they discover the project and inspect its existing run state without opening the knowledge engine, taking its write lock, recovering transactions, or creating missing state. They do not load an executor or invoke a model.

`runs list` clips long executor labels at a UTF-8 boundary with an ellipsis; JSON keeps the complete valid label. If an OS lock is held but its holder record is invalid, the CLI reports `run active` without associating it with a run ID.

```bash
rwiki runs list [--limit N] [--json]
rwiki runs show [latest|<run-id>] [--json]
rwiki runs watch [latest|<run-id>] [--output auto|plain|jsonl] [--interval MS]

rwiki logs [--run latest|<run-id>] [--task <id>] [--worker <1|W1>] [--type <prefix>] [--follow] [--limit N] [--json]
```

---

## 6. External Agent CLI Streaming Observability (`internal/generate/agent_output.go`)

- **`codex-json` (`codex exec --json`)** and **`omp-json` (`omp -p --mode json`)** are parsed during execution. Structured stdout is bounded at 32 MiB; each line, the retained answer, plain stdout, and the optional output file are capped at 8 MiB. Stderr is discarded. Malformed or over-limit output fails the invocation and marks any observed usage incomplete, without publishing a partial answer.
- Per-turn deltas and cumulative snapshots are reconciled within a native session. Observed turns and tokens are not necessarily complete; an invocation, a reported turn, and an HTTP attempt are different units. Plain output offers no reported turns or cache telemetry.
