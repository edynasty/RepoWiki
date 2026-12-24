---
schema: 1
id: generation-and-llm/runtime-observability
kind: module
title: 'Runtime Observability: Events, Progress & Redaction'
summary: 'The internal/observe package: versioned Event records, the non-blocking ordered Bus, secret redaction, the durable redacted JSONL run journal with gap/truncation diagnostics, live terminal Monitor output modes, progress snapshots, and reference-cost pricing. Read before changing event shapes, the runs/ storage layout, redaction rules, or cost reporting.'
tags:
  - observability
  - events
  - bus
  - redaction
  - journal
  - pricing
  - monitor
  - progress
scope:
  - /internal/observe/
sources:
  - path: internal/observe/events.go
    lines: 1-6
    hash: 791e1697aa8fcf70
    anchor: 0b9029f5193668e2
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 1-5
    hash: 55a483d73bb5ebde
    anchor: b2ec508920faa0a6
  - path: internal/observe/events.go
    lines: 13-68
    hash: 791e1697aa8fcf70
    anchor: fcbcffed43ae4d89
  - path: internal/observe/events.go
    lines: 66-68
    hash: 791e1697aa8fcf70
    anchor: 22be5030a97cfad0
  - path: internal/observe/events.go
    lines: 135-150
    hash: 791e1697aa8fcf70
    anchor: f848871dc5d2bba6
  - path: internal/observe/events.go
    lines: 84-96
    hash: 791e1697aa8fcf70
    anchor: 73e3703d06d3b6d0
  - path: internal/observe/bus.go
    lines: 35-59
    hash: f2c3196db633954a
    anchor: c414deb381822825
  - path: internal/observe/bus.go
    lines: 130-150
    hash: f2c3196db633954a
    anchor: fa2f429687833afe
  - path: internal/observe/bus.go
    lines: 100-128
    hash: f2c3196db633954a
    anchor: a248a58c5be233d6
  - path: internal/observe/bus.go
    lines: 90-98
    hash: f2c3196db633954a
    anchor: 0be6d65e9174e4d9
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 19-23
    hash: 55a483d73bb5ebde
    anchor: 29833fb18be397a5
  - path: internal/generate/run.go
    lines: 776-785
    hash: 7952ba17a366a72f
    anchor: 6abaedc8d601fdbc
  - path: internal/generate/run.go
    lines: 873-899
    hash: 7952ba17a366a72f
    anchor: ea504709aa3bfddf
  - path: internal/generate/run.go
    lines: "884"
    hash: 7952ba17a366a72f
    anchor: 1e4a860639901593
  - path: internal/generate/executor.go
    lines: 891-922
    hash: 78cfa0488731a5a7
    anchor: 11cc5cd1306bbb77
  - path: internal/generate/scheduler.go
    lines: 194-235
    hash: 2df3b04ddeb13fe8
    anchor: beb5ee38eaebf71b
  - path: internal/generate/agent_output.go
    lines: 316-320
    hash: 310bdd62a5f338d5
    anchor: e6ef7ef3e5c3885b
  - path: internal/generate/agent_output.go
    lines: 428-489
    hash: 310bdd62a5f338d5
    anchor: afe1ea25ab0f42e7
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 11-17
    hash: 55a483d73bb5ebde
    anchor: 94068f3157a393ae
  - path: internal/observe/redact.go
    lines: 97-150
    hash: a027b13aee43b56a
    anchor: 04344369cd5a2e80
  - path: internal/observe/redact.go
    lines: 54-95
    hash: a027b13aee43b56a
    anchor: 90b94137fbfdc4e7
  - path: internal/observe/redact.go
    lines: 16-52
    hash: a027b13aee43b56a
    anchor: 665b569c1e367023
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 101-104
    hash: 55a483d73bb5ebde
    anchor: 5a71765644cb4c42
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 92-108
    hash: 55a483d73bb5ebde
    anchor: 75273311139b0df5
  - path: internal/observe/eventlog.go
    lines: 16-53
    hash: 835329b9ad711ef3
    anchor: ad10f60d1745815a
  - path: internal/observe/eventlog.go
    lines: 55-78
    hash: 835329b9ad711ef3
    anchor: 37ec37b800c9e3e1
  - path: internal/observe/eventlog.go
    lines: 100-126
    hash: 835329b9ad711ef3
    anchor: 6a9396112c4629ec
  - path: internal/observe/eventlog.go
    lines: 80-197
    hash: 835329b9ad711ef3
    anchor: f41f5b12b30619b9
  - path: internal/observe/progress.go
    lines: 16-82
    hash: f385bd7480d46d04
    anchor: 0ec8fd6aed4ee05e
  - path: internal/observe/progress.go
    lines: 140-187
    hash: f385bd7480d46d04
    anchor: 2523c356976077d0
  - path: internal/observe/progress.go
    lines: 189-229
    hash: f385bd7480d46d04
    anchor: 991735b0f00d81a4
  - path: internal/observe/progress.go
    lines: 84-112
    hash: f385bd7480d46d04
    anchor: 23b20cddeace5454
  - path: internal/observe/progress.go
    lines: 114-138
    hash: f385bd7480d46d04
    anchor: 7e736a918d28de31
  - path: internal/observe/progress.go
    lines: 231-262
    hash: f385bd7480d46d04
    anchor: 8948bfd3f3fa2439
  - path: internal/observe/progress.go
    lines: 307-339
    hash: f385bd7480d46d04
    anchor: 8b150912baf83f5e
  - path: internal/observe/monitor.go
    lines: 14-74
    hash: d10bd06af60d7c92
    anchor: 4832f5152840b66f
  - path: internal/observe/monitor.go
    lines: 124-165
    hash: d10bd06af60d7c92
    anchor: a00527afa1277738
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 75-85
    hash: 55a483d73bb5ebde
    anchor: 4f500a2666501c7a
  - path: internal/observe/monitor.go
    lines: 363-382
    hash: d10bd06af60d7c92
    anchor: 2cdc9349be02650f
  - path: internal/observe/monitor.go
    lines: 394-413
    hash: d10bd06af60d7c92
    anchor: 6cbd8999cf65db35
  - path: internal/observe/monitor.go
    lines: 417-421
    hash: d10bd06af60d7c92
    anchor: ae63f892742a61bb
  - path: internal/observe/pricing.go
    lines: 5-18
    hash: 1253f40104fe402c
    anchor: 34945cd3b89bdbdd
  - path: docs/RUNTIME_OBSERVABILITY.md
    lines: 56-65
    hash: 55a483d73bb5ebde
    anchor: 72379b1d0994864e
  - path: internal/observe/pricing.go
    lines: 70-74
    hash: 1253f40104fe402c
    anchor: dabe391b06f354fc
  - path: internal/observe/pricing.go
    lines: 100-121
    hash: 1253f40104fe402c
    anchor: eefc96092d9060db
  - path: internal/observe/pricing.go
    lines: 112-149
    hash: 1253f40104fe402c
    anchor: f2201ee68bb7bb7a
  - path: internal/observe/eventlog.go
    lines: 27-53
    hash: 835329b9ad711ef3
    anchor: 17a79b3cb000602e
  - path: internal/observe/redact.go
    lines: 128-150
    hash: a027b13aee43b56a
    anchor: 3b62feeb73fd9cc9
  - path: internal/observe/monitor.go
    lines: 52-61
    hash: d10bd06af60d7c92
    anchor: bcc99c2b3808cf2c
related:
  - modules/generate
  - modules/llm
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T05:58:07Z"
scope_state:
  files: 13
  hash: f232191a68459167
---

## Responsibility

`internal/observe` is RepoWiki's stdlib-only observability plane. It defines one versioned `Event` schema, a bounded non-blocking publish/subscribe bus, secret redaction, a durable per-run JSONL event journal, live terminal progress rendering, caller-facing progress snapshots, and token-to-cost reference pricing. Its package contract at `internal/observe/events.go:1-6` states it never starts a daemon, never writes raw prompts/source/secrets by default, and never blocks model execution. `docs/RUNTIME_OBSERVABILITY.md:1-5` names this package the single source of truth for the event model, metering, monitor, and persistent redacted logs.

## Event taxonomy and the bus

All events carry `SchemaVersion = 1`, a strictly monotonic `sequence` assigned atomically by the bus, UTC timestamps, and sanitized labels. The canonical types are declared at `internal/observe/events.go:13-68`: lifecycle (`run.started`, `run.completed`, `run.failed`, `run.interrupted`, plus `log.gap`, `log.truncated`, `run.evidence`), workers, tasks, sessions, HTTP/tool, external-agent (`agent.invocation.*`, `agent.turn.*`, `agent.usage.observed` with separate `invocation_id`/`turn_id`), cache/context (`cache.observed`, `context.compacted`, `context.epoch_reset`), and validation/publication/budget events. `IsRunTerminal` marks the three terminal run types (`internal/observe/events.go:66-68`). `Event` with its usage/cache/budget snapshots lives at `internal/observe/events.go:135-150`; `CacheSnapshot.HitRate` is a pointer so an unmeasured rate is never rendered as 0% (`internal/observe/events.go:84-96`).

`Bus.Emit` stamps defaults, assigns the sequence number, sanitizes via `SanitizeEvent`, and enqueues to per-subscriber bounded queues of 4096 drained on dedicated goroutines in strict sequence order (`internal/observe/bus.go:35-59`, `internal/observe/bus.go:130-150`). A full queue retains the queued prefix, then the drain goroutine delivers one `log.gap` event carrying `dropped_events`, and always delivers the preserved terminal run event (`internal/observe/bus.go:100-128`); a stalled observer therefore cannot hold up execution. `Bus.Record` hands the durable `EventWriter` to the bus and returns an `EvidenceReceipt` channel that no other subscriber can delay (`internal/observe/bus.go:90-98`). The receipt is deliberately separate from the execution result: a gap, truncation, or drain timeout is not evidence that publication failed, and vice versa (`docs/RUNTIME_OBSERVABILITY.md:19-23`).

Which layers emit which events: the executor in `internal/generate/run.go` emits `run.started` (`internal/generate/run.go:776-785`) and the terminal run event (`internal/generate/run.go:873-899`; terminal at `internal/generate/run.go:884`), and agent dispatch in `internal/generate/executor.go:891-922` emits `agent.invocation.started` and `budget.exhausted`. The scheduler in `internal/generate/scheduler.go:194-235` emits `task.queued`, `worker.started`/`idle`/`stopped`, and `task.skipped` on stop or budget exhaustion. The external-agent stream parser in `internal/generate/agent_output.go` emits `session.*`, `agent.turn.*`, `agent.usage.observed`, and `tool.completed` (`internal/generate/agent_output.go:316-320`, `internal/generate/agent_output.go:428-489`). Request and tool HTTP metering events come from the `internal/llm` metering layer; see `docs/RUNTIME_OBSERVABILITY.md:11-17` for the full taxonomy.

## Redaction pipeline

Before anything is persisted or displayed, `SanitizeEvent` clips control and format characters, runs `RedactText` over the message (512-byte cap), validates every string label through `SafeLabel` (or `SafeExecutorLabel`), allowlists at most 8 fixed cache-field names on `Cache` snapshots, and rebuilds `Meta` from a fixed allowlist of int/bool/string keys (`internal/observe/redact.go:97-150`; label rules at `internal/observe/redact.go:54-95`). `RedactText` applies regex patterns covering `Authorization`/`Bearer` headers, header-style API keys, OpenAI/Anthropic/GitHub/Slack/Google/AWS token prefixes, JWTs, and PEM private-key blocks, replacing matches with `[REDACTED]` (`internal/observe/redact.go:16-52`). Native session IDs become `SessionLabel` hashes (SHA-256, 12-hex prefix) so runs stay correlatable without leaking IDs. Historical labels are re-checked on read and invalid ones omitted, without rewriting old files (`docs/RUNTIME_OBSERVABILITY.md:101-104`).

## Durable run journal and crash recovery

Each run records `<RWIKI_HOME>/worktrees/<project>-<hash>/runs/<run-id>/` containing atomic `run.json`, append-only `events.jsonl` (0600, 32 MiB cap), and atomic `summary.json`; rotation retains the newest 50 finished runs by start time and never deletes an active or unrecognized run; the store refuses links and special files in that tree (`docs/RUNTIME_OBSERVABILITY.md:92-108`). `EventWriter.Handle` appends sanitized JSON lines, enforces the 4 MiB `maxEventRecord` and `maxBytes` caps by emitting a `log.truncated` marker, and stops accepting writes after a terminal event or write error (`internal/observe/eventlog.go:16-53`). `Close` joins `Sync`/`Close` errors, and `finish` produces an `EvidenceReceipt` whose `Events` field is `incomplete` whenever records were dropped, the stream truncated, the terminal event missing, or a write failed (`internal/observe/eventlog.go:55-78`).

Recovery reads pin-then-validate: `Store.OpenEvents` re-`Lstat`s, refuses non-regular files, opens read-only under the safe-FS root, and re-checks `os.SameFile` to guard against swapped files; legacy flat-file runs return `fs.ErrNotExist` so callers fall back (`internal/observe/eventlog.go:100-126`). `EventLog.Read` streams over a section reader bounded by `DefaultMaxEventsBytes`, accepts only complete, parseable, in-run, in-sequence records, and reports `JSONLDiagnostics` distinguishing corrupt lines (up to 20 line numbers), missing-event counts (from both sequence gaps and `log.gap` `dropped_events`), truncation, and whether a terminal event was seen (`internal/observe/eventlog.go:80-197`). The caller performs one final read after the run exits to catch the tail.

## Progress reporting and the live monitor

`ProgressSnapshot` with per-task `ProgressTask` is what callers watch: it carries stage (`idle` through `failed`), counts, percent, token totals, and the active/PID/finished state (`internal/observe/progress.go:16-82`). `Recompute` derives aggregates from task statuses and `Store.WriteProgress` persists it atomically as `progress.json` in the worktree state directory outside the repo tree (`internal/observe/progress.go:140-187`). `Store.ReadProgress` reads it without locks and, when `Active` is set with no matching `ActiveID`, clears `Active`, transitions in-flight stages (`initializing`, `catalog_planning`, `generating`) to `paused`, and resets `running` tasks to `pending` (`internal/observe/progress.go:189-229`). `CatalogPlan` (including `CatalogVersion` and `CatalogNode` entries) persists the hierarchical catalog so pause/resume and single-entry generation reuse the same tree without re-discovery (`internal/observe/progress.go:84-112`); `CatalogDrift` and `CatalogDrift.HasChanges` summarize uncovered modules and obsolete nodes against the current source tree (`internal/observe/progress.go:114-138`). `Store.WriteCatalog` persists `catalog.json` in the state directory (auto-incrementing `CatalogVersion` when unset) and mirrors it to `<portableDir>/catalog.json` when configured (`internal/observe/progress.go:231-262`), while `Store.ReadCatalog` consults the portable copy and hydrates the local cache when `portableAuth` is true, local is absent, or the portable copy is newer (`internal/observe/progress.go:307-339`).

`Monitor` implements `Sink` and renders four `--output` modes: `auto` (default) detects a TTY via `IsTTY` — character device plus no `CI`/`NO_COLOR`/`TERM=dumb` — and renders an in-place dashboard refreshed every 150 ms, degrading to `plain` in pipes/CI with zero ANSI; `plain` is deterministic line-by-line stderr plus a stdout summary; `json` stays silent until the final report; `jsonl` streams redacted events in real time (`internal/observe/monitor.go:14-74`, `internal/observe/monitor.go:124-165`; documented at `docs/RUNTIME_OBSERVABILITY.md:75-85`). Counters use signed deltas so resumed or replayed sequences stay consistent (`addUsage` at `internal/observe/monitor.go:363-382`). Plain-mode lines are limited to run start, task results, epoch resets, budget exhaustion, and observation-incomplete warnings (`internal/observe/monitor.go:394-413`). `FormatDashboard` returns the current frame as plain text for the ANSI wrapper (`internal/observe/monitor.go:417-421`).

```mermaid
flowchart LR
  EX["Executor/scheduler<br/>run.go, scheduler.go, agent_output.go"] --> EM["Bus.Emit<br/>sequence + SanitizeEvent"]
  EM --> MO["Monitor sink<br/>auto/plain/json/jsonl"]
  EM --> EW["EventWriter<br/>runs/id/events.jsonl"]
  EW --> RC["Bus.Record → EvidenceReceipt"]
  EW --> RL["EventLog.Read (pin, SameFile)"]
  RL --> DG["JSONLDiagnostics<br/>gaps / truncation / terminal"]
  PR["Store.WriteProgress → progress.json"]
```

## Pricing contract

`EstimateCost` converts `CostInput` token counts into a `CostSummary` and strictly separates cost provenance via `Basis`: `confirmed_billing` is reserved for provider-confirmed data; `reference` comes from user-configured per-1M rates; `conservative_estimate` applies to local reservation settlement or unreported cache reads; `subscription` requires the Agent CLI profile's `billing_mode: subscription`; and `unmeasured` applies whenever the inputs cannot support a defensible total (`internal/observe/pricing.go:5-18`, `docs/RUNTIME_OBSERVABILITY.md:56-65`). A rate is only usable when `LookupPrice` finds an exact observed-model entry whose `route`, `provider`, `currency`, `price_source`, and `effective_date` are all set — aliases and unmatched routes never inherit rates (`internal/observe/pricing.go:70-74`). Inconsistent token partitions, missing cache-write telemetry, unknown cache-write modes, and cache writes exceeding eligible input all degrade to `unmeasured` with a `Note` rather than producing a number (`internal/observe/pricing.go:100-121`). `cache_write_mode` distinguishes `replacement` (writes displace uncached input) from `surcharge` (additive); net savings always include the write charge, and these totals are reference estimates, not invoices (`internal/observe/pricing.go:112-149`).

## Pitfalls

- Events past a subscriber's 4096 queue are summarized into one `log.gap`; the journal is then `incomplete` — never treat a complete publication as a complete log (`docs/RUNTIME_OBSERVABILITY.md:19-23`).
- `EventWriter` silently drops any event after `lastErr`, truncation, or a terminal event; the only signal is the `EvidenceReceipt` fields (`internal/observe/eventlog.go:27-53`).
- `SanitizeEvent` allowlists `Meta` keys — new metadata that must reach the journal or monitor dashboards needs an entry in that switch, or it is dropped on write and again on read (`internal/observe/redact.go:128-150`).
- The monitor's `Cost` option reads the executor's ledger rather than an independent estimate (`internal/observe/monitor.go:52-61`).
