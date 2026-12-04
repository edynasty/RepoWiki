---
schema: 1
id: modules/observe
kind: module
title: internal/observe — runtime events, log redaction, reference pricing, run store and live monitor
summary: Provides ordered runtime events, redacted run evidence, reference pricing, rooted run history and a terminal monitor without external services.
tags:
  - observability
  - events
  - redaction
  - pricing
  - monitor
  - logs
scope:
  - internal/observe/**
sources:
  - path: internal/observe/events.go
    lines: 1-12
    hash: 791e1697aa8fcf70
    anchor: 7bc2553d94d18b99
  - path: internal/observe/events.go
    lines: 135-167
    hash: 791e1697aa8fcf70
    anchor: 7fc9b9f19eec8d5a
  - path: internal/observe/bus.go
    lines: 128-225
    hash: f2c3196db633954a
    anchor: a7276a5e44e48082
  - path: internal/observe/redact.go
    lines: 54-177
    hash: a027b13aee43b56a
    anchor: 5c2ad9df0460ac96
  - path: internal/observe/pricing.go
    hash: 1253f40104fe402c
  - path: internal/observe/store.go
    hash: 8a0ee0f0a0ab5fd2
  - path: internal/observe/eventlog.go
    hash: 835329b9ad711ef3
  - path: internal/observe/monitor.go
    hash: d10bd06af60d7c92
related:
  - modules/llm
  - modules/generate
  - modules/cli
  - modules/userconfig
basis: source
managed: true
origin:
  by: agent:release-fix
  commit: 2bb3585c79d18a225c0a868cb1e798017d2ff1e7
  at: "2026-12-04T02:32:47Z"
scope_state:
  files: 11
  hash: d6b658ffe64c2168
---

## Responsibility

`internal/observe` records and renders runtime facts without owning task execution or the budget ledger (`internal/observe/events.go:1-12`).

## Event model and concurrent bus

- Events distinguish HTTP attempts, external invocations and observable turns, linked by IDs (`internal/observe/events.go:135-167`).
- The `Bus` sends ordered sanitized events to bounded queues. An overloaded subscriber gets a gap and terminal record when it drains. A stalled sink cannot hold the run forever (`internal/observe/bus.go:128-225`).

## Redaction and privacy defaults

- Producers pass bounded, typed diagnostics instead of external free text. `SanitizeEvent` enforces strict `SafeLabel` on identifiers, dedicated `SafeExecutorLabel` on executor names, and allowlists runtime metadata and numeric wire evidence for cache conflicts or tolerated aliases. Regex redaction is defense in depth (`internal/observe/redact.go:54-177`).

## Reference pricing and cost basis

- `EstimateCost` matches the exact reported model and configured route to a reference tariff. Cache writes can replace regular input charges or add a surcharge. Unknown prices or incomplete required usage stay unmeasured; `subscription` is explicit, not inferred from a CLI name (`internal/observe/pricing.go`).

## Persistent run store and live terminal monitor

- `Store` manages `<StateDir>/runs/<run-id>/{run.json, events.jsonl, summary.json}` and supports legacy single-file records. The default retains 50 recognized runs without pruning the active run (`generate`, `update`, or `auto-update`); history is scoped to one worktree (`internal/observe/store.go`).
- History reads validate executor labels again without rewriting retained records. A held `run.lock` identifies a particular run only when its holder contains a valid positive decimal PID, run ID, operation and start time (`internal/observe/store.go`).
- `EventWriter` enforces a 32 MiB cap and issues a receipt after drain. `EventLog` reads a pinned regular file incrementally, checks schema, run identity and sequence, and reports gaps and corruption without mutating history (`internal/observe/eventlog.go`).
- The monitor renders TTY progress only for an eligible terminal. Plain, JSON and JSONL output keep escape sequences out of machine-readable output (`internal/observe/monitor.go`).
