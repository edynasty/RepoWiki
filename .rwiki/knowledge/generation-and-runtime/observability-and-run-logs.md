---
schema: 1
id: generation-and-runtime/observability-and-run-logs
kind: module
title: Observability Bus, Events, and Logs
summary: Implements RepoWiki's runtime observability contract, secret redaction and label allowlists, non-blocking bounded event bus, pinned JSONL event writer and reader, worktree-scoped run store, reference pricing estimator, and live terminal monitor. Read before changing event schemas, redaction rules, run log persistence, cost labeling, or terminal progress rendering.
tags:
  - observability
  - events
  - event-bus
  - redaction
  - eventlog
  - pricing
  - monitoring
  - storage
scope:
  - /internal/observe/
sources:
  - path: internal/observe/events.go
    lines: 1-66
    hash: 791e1697aa8fcf70
    anchor: 14227a5bdaef4d03
  - path: internal/observe/events.go
    lines: 68-131
    hash: 791e1697aa8fcf70
    anchor: a8ab4ecfc6ba39ec
  - path: internal/observe/events.go
    lines: 133-172
    hash: 791e1697aa8fcf70
    anchor: 2ca5a4aaf658eb60
  - path: internal/observe/redact.go
    lines: 11-53
    hash: a027b13aee43b56a
    anchor: ed2d4a414e1e3860
  - path: internal/observe/redact.go
    lines: 55-93
    hash: a027b13aee43b56a
    anchor: 7880ae34725e2345
  - path: internal/observe/redact.go
    lines: 95-124
    hash: a027b13aee43b56a
    anchor: c825eaaa83ca7748
  - path: internal/observe/redact.go
    lines: 125-188
    hash: a027b13aee43b56a
    anchor: c8fbad2344bd29a0
  - path: internal/observe/bus.go
    lines: 9-59
    hash: f2c3196db633954a
    anchor: 8d97b91734bd6605
  - path: internal/observe/bus.go
    lines: 61-125
    hash: f2c3196db633954a
    anchor: ffc266f57522a990
  - path: internal/observe/bus.go
    lines: 127-191
    hash: f2c3196db633954a
    anchor: ec849b5a599a4b90
  - path: internal/observe/bus.go
    lines: 194-226
    hash: f2c3196db633954a
    anchor: 0c60122e85cd22fd
  - path: internal/observe/eventlog.go
    lines: 16-77
    hash: 835329b9ad711ef3
    anchor: ff8c3c4dcdeb6ae4
  - path: internal/observe/eventlog.go
    lines: 79-128
    hash: 835329b9ad711ef3
    anchor: 95e5bdb53cfc528d
  - path: internal/observe/eventlog.go
    lines: 130-197
    hash: 835329b9ad711ef3
    anchor: da3c2e3bee54788a
  - path: internal/observe/store.go
    lines: 20-74
    hash: 9056ba85db2de068
    anchor: 8fb865208805091f
  - path: internal/observe/store.go
    lines: 76-154
    hash: 9056ba85db2de068
    anchor: 0655e7a5f8a0b062
  - path: internal/observe/store.go
    lines: 156-235
    hash: 9056ba85db2de068
    anchor: 2dddbc6ee5baf398
  - path: internal/observe/store.go
    lines: 237-278
    hash: 9056ba85db2de068
    anchor: 478a577abd33c554
  - path: internal/observe/store.go
    lines: 280-324
    hash: 9056ba85db2de068
    anchor: 278641ad11903e32
  - path: internal/observe/store.go
    lines: 326-393
    hash: 9056ba85db2de068
    anchor: 538dbb3db38f511b
  - path: internal/observe/store.go
    lines: 395-443
    hash: 9056ba85db2de068
    anchor: 1498f954cf3cc306
  - path: internal/observe/store.go
    lines: 445-505
    hash: 9056ba85db2de068
    anchor: 4cd61f1dfa2ed8da
  - path: internal/observe/pricing.go
    lines: 5-75
    hash: 1253f40104fe402c
    anchor: 5a69fbeb7ecd04f6
  - path: internal/observe/pricing.go
    lines: 77-121
    hash: 1253f40104fe402c
    anchor: ce9d995084fc293d
  - path: internal/observe/pricing.go
    lines: 122-170
    hash: 1253f40104fe402c
    anchor: 3077d4d64348fd88
  - path: internal/observe/monitor.go
    lines: 15-62
    hash: d10bd06af60d7c92
    anchor: efc05dd152ab980f
  - path: internal/observe/monitor.go
    lines: 124-190
    hash: d10bd06af60d7c92
    anchor: 00271835f88ffc0c
  - path: internal/observe/monitor.go
    lines: 394-413
    hash: d10bd06af60d7c92
    anchor: 6cbd8999cf65db35
  - path: internal/observe/monitor.go
    lines: 299-382
    hash: d10bd06af60d7c92
    anchor: 8d2624d6cc60d98f
  - path: internal/observe/monitor.go
    lines: 423-490
    hash: d10bd06af60d7c92
    anchor: 25de361daa73ef23
  - path: internal/observe/monitor.go
    lines: 491-564
    hash: d10bd06af60d7c92
    anchor: af4b00a7f0373b74
related:
  - generation-and-runtime
  - generation-and-runtime/generation-orchestration
  - generation-and-runtime/llm-client-and-metering
  - storage-and-policy
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:09:05Z"
scope_state:
  files: 13
  hash: f232191a68459167
---

## Responsibility and Boundary

`internal/observe` defines RepoWiki's runtime telemetry pipeline without external third-party dependencies, daemons, or raw prompt/source/secret capture by default (`internal/observe/events.go:1-66`). While the event, redaction, bus, pricing, and monitor files use only the Go standard library, persistence in `eventlog.go` and `store.go` delegates pinned directory traversal, atomic writes, and lock probing to `internal/fsx`, `internal/atomicfs`, and `internal/flock` (see `storage-and-policy`). For end-to-end orchestration and metering callers, see `generation-and-runtime`.

```mermaid
flowchart LR
  Emit["Bus.Emit (seq + defaults)"] --> San["SanitizeEvent (redact + allowlist)"]
  San --> Q["Per-sink chan Event (4096)"]
  Q --> EW["EventWriter (events.jsonl, 32 MiB cap)"]
  Q --> Mon["Monitor (auto/plain/json/jsonl)"]
  EW --> Fin["finish -> EvidenceReceipt"]
  Store["Store (worktrees/<wt>/runs/<id>)"] --> Init["InitRun / WriteSummary / rotate"]
  Store --> Open["OpenEvents (fsx.OpenRootReadOnly)"]
  Open --> Log["EventLog.Read (JSONLDiagnostics)"]
  Cost["EstimateCost (CostBasis)"] --> Mon
```

## Event Contract

`SchemaVersion` is `1`, and `events.go` defines canonical event type constants covering run lifecycle (`run.started`, `run.completed`, `run.failed`, `run.interrupted`), log integrity (`log.gap`, `log.truncated`, `run.evidence`), agent invocations/turns/usage, workers, tasks, sessions, HTTP requests, tools, cache/context (`cache.observed`, `context.compacted`, `context.epoch_reset`), validation/publication, and budgets (`budget.updated`, `budget.exhausted`) (`internal/observe/events.go:1-66`). `IsRunTerminal` matches only `EventRunCompleted`, `EventRunFailed`, and `EventRunInterrupted`.

Snapshot structs separate measured facts from estimates (`internal/observe/events.go:68-131`):
- `UsageSnapshot`: sanitized token counts (`InputTokens`, `CachedInputTokens`, `UncachedInputTokens`, `CacheReadTokens`, `CacheWriteTokens`, `OutputTokens`, `ReasoningTokens`, `TotalTokens`), `TokenMetering`, and `Estimated`.
- `CacheSnapshot`: `Telemetry` (`measured`, `partial`, `unmeasured`), `ColdStart`, `PrefixFamily`, nullable `HitRate *float64` (never `0` to mean unknown), token counts, `Anomaly`, and `Fields []CacheField` carrying numeric wire evidence labeled with fixed protocol field names rather than provider-supplied text.
- `PrefixSnapshot`: hashes and version identifiers only (`PromptVersion`, `ToolSchemaVersion`, `SystemPromptHash`, `ToolSchemaHash`, `ProjectContextHash`, `TaskPromptHash`, `ConversationPrefixHash`), `PrefixTokenEstimate` (byte/4 estimate over complete logical segments, not provider tokens), `LongestCommonPrefix`, `PrefixChangedAt`, and `PrefixChangeReason`. No raw prompts or source code are stored.
- `BudgetSnapshot`: `MaxRequests`/`UsedRequests`/nullable `RemainingRequests`, `MaxTokens`/`UsedTokens`/nullable `RemainingTokens`, `BudgetUncertain`, and `Enforced`.

`Event` carries `SchemaVersion`, `Sequence`, `Timestamp`, `Type`, correlation IDs (`RunID`, `TaskID`, `WorkerID`, `SessionID`, `RequestID`, `InvocationID`, `TurnID`, `Epoch`), executor/model metadata, outcome fields, optional snapshots, allowlisted `Meta`, `Evidence *EvidenceReceipt`, and `Plan []PlannedTask` (`internal/observe/events.go:133-172`).

## Redaction and Labeling

`RedactText` replaces matches across 11 `secretPatterns`—`Authorization`/`Bearer` headers, header-style API key/token/password/secret assignments, vendor token prefixes (`sk-`, `ghp_`/`gho_`/`ghu_`/`ghs_`/`ghr_`, `github_pat_`, `xox[baprs]-`, `AIza`, `AKIA`), three-segment JWTs, and PEM private key blocks—with `[REDACTED]` (`internal/observe/redact.go:11-53`).

Identifier sanitizers reject rather than rewrite bad values (`internal/observe/redact.go:55-93`):
- `SafeLabel` drops values over 128 bytes, changed by `RedactText`, containing `"://"`, or containing runes outside letters, digits, and `-_.:/[]`.
- `SafeExecutorLabel` permits display labels such as `"deepseek (openai-chat:combo/deepseek-v4.1-flash)"` (adding space and parentheses) while still rejecting empty or untrimmed strings, lengths over 128 bytes, `"://"`, control/format (`Cf`) runes, and credential-shaped values.
- `SessionLabel` hashes non-empty native session IDs up to 512 bytes with SHA-256 to `agent-session-<24 hex chars>`.

`SanitizeEvent` strips control/`Cf` runes from `Message`, runs `RedactText`, and clips UTF-8-safely to `maxMessageBytes` (512 bytes plus `…` via `clipUTF8`). It sanitizes identifier fields with `SafeLabel`, `Executor` with `SafeExecutorLabel`, and keeps at most 8 allowlisted protocol names in `Cache.Fields` (`internal/observe/redact.go:95-124`). It rebuilds `Meta` keeping only allowlisted keys with strict type/value checks: numeric counts (`int`/`float64`), booleans, `SafeLabel`-clean strings, `repair_mode` (`targeted_section` or `full_entry`), up to 16 `issue_codes`, properly shaped `native_session_id` hashes, and `stopped` (`budget exhausted` or `interrupted`) (`internal/observe/redact.go:125-188`). Producers must supply program-authored `Message` strings, never external diagnostics.

## Non-Blocking Event Bus

`NewBus(defaults)` creates a concurrency-safe dispatcher with a 4096-event bounded channel per subscriber (`internal/observe/bus.go:9-59`). `SetDefaults` updates non-empty fields on `BusDefaults` under mutex. `Subscribe` attaches a `Sink` (or `SinkFunc`) on its own drain goroutine unless the bus is closed or sealed. `Record(w *EventWriter)` returns a buffered `<-chan EvidenceReceipt` produced by calling `w.finish(dropped)` on that writer's own drain goroutine so slow sibling subscribers cannot delay the receipt; if attaching fails, it finishes the writer immediately (`internal/observe/bus.go:61-125`).

`Emit(ev)` returns immediately on nil, closed, or sealed buses (`internal/observe/bus.go:127-191`). It sets `b.sealed = IsRunTerminal(ev.Type)`, increments `b.seq` monotonically, stamps `SchemaVersion`, UTC `Timestamp` (if zero), and missing defaults, invokes `SanitizeEvent`, and enqueues non-blockingly per subscriber. On backpressure—or once a subscriber has already dropped an event or deferred a terminal event—non-terminal events increment `sub.dropped` and atomic `b.dropped` (preserving the first dropped event's sequence/timestamp in `sub.gap` as `EventLogGap` with `Status: "incomplete"`), while a terminal event is held in `sub.terminal`. When `sub.ch` closes, the drain goroutine delivers `sub.gap` (with `Meta["dropped_events"]`) followed by `sub.terminal`. Because `b.sealed` flips on the first terminal event, any subsequent emits are dropped silently.

`Close()` seals the bus, closes every subscriber channel, and waits up to 1 second across all drain goroutines (`internal/observe/bus.go:194-226`). Concurrent callers wait on `b.closeDone` and return the same `b.drained` boolean; a timeout returns `false` while leaving each sink responsible for its eventual close.

## Event Persistence and Diagnostics

`EventWriter` protects file writes with a mutex, skips events once closed, truncated, or errored, and re-runs `SanitizeEvent` before marshaling (`internal/observe/eventlog.go:16-77`). Limits are `maxEventRecord` (4 MiB) per record and `w.maxBytes` per file with a 256-byte `markerReserve`. Exceeding either sets `truncated = true` and emits a single `EventLogTruncated` record (`Status: "truncated"`) if it still fits within `w.maxBytes`. `Close` calls `f.Sync()` and `f.Close()`, joining errors into `lastErr`. `finish(dropped)` returns an `EvidenceReceipt` marked `"incomplete"` if `dropped != 0`, `Truncated`, `!terminal`, or `err != nil`, setting `EventError` to `"events_write_failed"` on I/O failure or `"terminal_event_missing"` when neither terminal nor truncated.

`Store.OpenEvents` rejects legacy single-file runs (`fs.ErrNotExist`), verifies `events.jsonl` is a regular file via `Lstat` (otherwise `fsx.ErrUnsafePath`), opens it via `fsx.OpenRootReadOnly`, and confirms `os.SameFile(info, opened)` plus `IsRegular()` (`internal/observe/eventlog.go:79-128`). `EventLog.Read(final, consume)` reads through `io.NewSectionReader` bounded to `DefaultMaxEventsBytes-offset+1` so the sentinel byte flags overflow without decoding beyond 32 MiB (`internal/observe/eventlog.go:130-197`). Trailing incomplete lines stop without advancing unless `final` is true, and blank lines are skipped. Valid records must fit `maxEventRecord`, parse cleanly, match `SchemaVersion` and `RunID`, advance `Sequence > max(previous, gapThrough)`, and have a non-empty `SafeLabel`-valid `Type`. Invalid lines increment `CorruptLines` and record up to 20 line numbers in `CorruptLineNumbers`. Valid records count sequence jumps in `MissingEvents`, treat `EventLogGap` as `dropped_events` missing events (overflow-checked `gapThrough`), update `TerminalSeen`/`Truncated`/`ValidLines`, and pass `SanitizeEvent(ev)` to `consume`.

## Worktree Run Store

`Store` enforces `DefaultMaxRuns` (50), `DefaultMaxEventsBytes` (32 MiB), `maxRunRecord` (16 MiB for `summary.json`), and `maxMetaRecord` (64 KiB for `run.json`), tracking recording status separately from task outcomes in `EvidenceReceipt` (`complete`, `incomplete`, `unavailable`) (`internal/observe/store.go:20-74`). `NewWorktreeStore(home, worktree)` scopes `RunsDir` to `<home>/worktrees/<worktree>/runs` (callers pass the worktree key, such as `<project>-<hash>` from the state directory; see `generation-and-runtime`). `OpenState` and `openRuns` traverse real directories only with `0700` creation permissions via `fsx` (`internal/observe/store.go:76-154`).

`validRunID` rejects empty strings, `"latest"`, leading/trailing dots, non-`SafeLabel` values, and `/ \ : [ ]`. `InitRun` creates `<runs>/<run-id>` (`0700`), writes `run.json` (`Status: "running"`, `PID`) atomically via `atomicfs.WriteFileInRoot` (`0600`), opens `events.jsonl` exclusively (`O_CREATE|O_EXCL|O_WRONLY`, `0600`), and clamps `MaxEventsBytes` into `(0, 32 MiB]` (`internal/observe/store.go:156-235`). `WriteSummary` attempts both `summary.json` and final `run.json` even if one fails—setting `RecordsError` to `"summary_write_failed"` or `"run_meta_write_failed"` (note: if both fail, the second overwrites `RecordsError` while `errors.Join` returns both errors)—and calls `rotate` only when both succeed.

`ActiveID`/`ActiveDescription` inspect `flock.HeldInRoot(state, "run.lock")` without acquiring a lock or creating state, parsing `"pid <pid> run <id> <op> started <RFC3339>\n"` strictly for `generate`, `update`, or `auto-update` (`internal/observe/store.go:237-278`). The OS lock, not PID probing, proves liveness. `rotate` keeps `MaxRuns` finished runs (never deleting the current run), removes legacy `<id>.json` files, and removes run directories only when every entry is a regular file named `summary.json`, `run.json`, or `events.jsonl` (`internal/observe/store.go:280-324`). `List` sorts newest `Started` first (preferring non-legacy directories on ID ties), and `Lookup`/`Resolve` accept `""` or `"latest"` and bound summary reads to `maxRunRecord` (`internal/observe/store.go:326-393`, `internal/observe/store.go:395-443`). `loadRunMeta` prefers terminal `run.json` (or active `running`), falls back to `summary.json` (`final_run_meta_missing`), marks stale `running` directories as `interrupted` (`Events: "incomplete"`), and flags unreadable non-legacy run directories as `unknown` (`invalid_run_record`) (`internal/observe/store.go:445-505`).

## Reference Pricing Basis Separation

`pricing.go` never presents reference rates as confirmed billing. It defines five `CostBasis` constants—`confirmed_billing`, `reference`, `conservative_estimate`, `subscription`, and `unmeasured`—plus `WriteReplacement` (`"replacement"`) and `WriteSurcharge` (`"surcharge"`) cache-write rules (`internal/observe/pricing.go:5-75`). `LookupPrice` requires an exact `model` key and matching `Route`, plus non-empty `Provider`, `Currency`, `PriceSource`, and `EffectiveDate`, never inferring a serving model from a requested alias.

`EstimateCost` returns `subscription` for subscription-backed CLIs and `unmeasured` when metering is empty/`unmeasured`, no rate matches, token partitions are inconsistent (`< 0`, `CachedTokens > PromptTokens`, `ReasoningTokens > OutputTokens`), cache-write usage/mode is unavailable or unknown, or `WriteReplacement` exceeds eligible uncached input (`internal/observe/pricing.go:77-121`). When `CacheMeasured` is false, prompt tokens are priced as uncached; when `ReasoningPerM == 0`, reasoning tokens stay inside `OutputTokens`. Costs—including `BaselineNoCacheCost` and `NetCacheSavings`—are rounded to 6 decimal places, with `TokenMetering == "estimated"` labeled `conservative_estimate` and all other priced runs labeled `reference` (`internal/observe/pricing.go:122-170`).

## Live Terminal Monitoring

`Monitor` supports `auto`, `plain`, `json`, and `jsonl` modes (`ValidOutputMode`), and `IsTTY` enables ANSI styling only on `*os.File` character devices when `NO_COLOR` and `CI` are unset and `TERM != "dumb"` (`internal/observe/monitor.go:15-62`). `NewMonitor` defaults `RefreshInterval` to 150 ms; `applyEvent` bypasses aggregation in `jsonl` mode to emit one JSON event per line, stays silent during execution in `json` mode while tracking state, redraws in place with ANSI cursor-up/clear (`\x1b[%dA\r\x1b[J`) in TTY `auto` mode on important lifecycle events or refresh intervals, and writes ANSI-free lines otherwise (`internal/observe/monitor.go:124-190`, `internal/observe/monitor.go:394-413`).

`applyLocked` updates budgets monotonically, skips `agent_stream_turn` inner completions for attempt totals, separates `agent_invocation` counts from HTTP attempts, replaces live `EventAgentUsage` snapshots per `InvocationID` (subtracting prior deltas before adding updates) until completion/failure, flags `missing` on `EventLogGap`/`EventLogTruncated`, and sums `measuredInputTokens`/`measuredCacheTokens` separately (`internal/observe/monitor.go:299-382`). `FormatDashboard` prints `unmeasured` when unmeasured, appends `"(measured subset)"` whenever coverage is partial or failures/gaps occurred, pulls cost solely from the caller-supplied `MonitorOptions.Cost` ledger callback, and displays `Budget Remaining` preferring nullable remaining fields (`internal/observe/monitor.go:423-490`, `internal/observe/monitor.go:491-564`).
