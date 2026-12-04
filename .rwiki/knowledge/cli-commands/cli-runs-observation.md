---
schema: 1
id: cli-commands/cli-runs-observation
kind: interface
title: Run History & Observation Commands
summary: The read-only `rwiki runs` (list/show/watch), `rwiki logs`, and `rwiki progress` commands that inspect persisted generation runs. Read this before changing output shapes, flags, or how these commands read `observe.Store` state.
tags:
  - cli
  - runs
  - logs
  - progress
  - observation
  - read-only
  - jsonl
  - cache
  - cost
scope:
  - /internal/cli/
sources:
  - path: internal/observe/store.go
    lines: 20-25
    hash: 8a0ee0f0a0ab5fd2
    anchor: 0d7b640ee7c99f4f
  - path: docs/CLI.md
    lines: 886-895
    hash: c9bfc775684c079e
    anchor: 53f591c4639acd3b
  - path: internal/cli/help.go
    lines: 102-108
    hash: b6750f68d3ca8c30
    anchor: 70bc264c3b8e18d3
  - path: internal/cli/help.go
    lines: 109-115
    hash: b6750f68d3ca8c30
    anchor: a8d10ea615845fb3
  - path: internal/observe/store.go
    lines: 36-64
    hash: 8a0ee0f0a0ab5fd2
    anchor: ab08987377049f8d
  - path: internal/observe/store.go
    lines: 66-74
    hash: 8a0ee0f0a0ab5fd2
    anchor: 13c737b08d278421
  - path: internal/cli/commands_runs.go
    lines: 75-86
    hash: d3bb0a83be9be7d5
    anchor: 45a982a89be07cf8
  - path: internal/cli/commands_runs.go
    lines: 92-112
    hash: d3bb0a83be9be7d5
    anchor: 6c748b685e7e83e7
related:
  - modules/cli
  - modules/observe
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T105555Z-2af228
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:11:23Z"
scope_state:
  files: 14
  hash: 2ae7eb21f242c887
---

## Responsibility

`internal/cli/commands_runs.go` implements the inspection half of the CLI: it reads back what `generate`/`update` runs persisted under the user state directory and never re-triggers generation. `help.go` states the contract explicitly: the `runs` family is "strictly read-only inspection of recorded generate/update runs … (never starts a model, agent CLI, or spends quota)" (`internal/cli/help.go:102-108`), and `logs` is a "read-only query over redacted structured runtime events (events.jsonl)" where "raw prompts, source code, tool outputs and API keys are never stored in default logs" (`internal/cli/help.go:109-115`). `docs/CLI.md:886-895` repeats both guarantees.

## What a run record persists

All reads go through `observe.Store`, scoped to one worktree at `<stateHome>/worktrees/<worktree>/runs/<run-id>/` containing a summary plus an optional `events.jsonl`; legacy single-file `<run-id>.json` records are also listed. Retention is `DefaultMaxRuns = 50`, `events.jsonl` is capped at `DefaultMaxEventsBytes` = 32 MiB, and per-record size limits are 16 MiB / 64 KiB (`internal/observe/store.go:20-25`, `:84-92`). The persisted metadata is `observe.RunMeta` (`internal/observe/store.go:36-64`): status, pid, operation/executor, requested vs observed model, concurrency, task counters (`planned/published/unchanged/rejected/failed/skipped`), duration, `CacheHitRate *float64`, `Cost *CostSummary`, an `EvidenceReceipt` for recording health, and a `Legacy` flag. `RunRecord` wraps it with `Dir`, `SummaryPath`, `EventsPath` and raw `SummaryBytes` (`internal/observe/store.go:66-74`).

Opening history deliberately bypasses the knowledge engine — the comment at `internal/cli/commands_runs.go:75-86` notes that opening the engine can recover pending publication transactions and create state directories; `openRunHistory` instead discovers the project and returns `observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir))`.

## Command shapes and flags

Dispatch: `cmdRuns` maps the subcommand token `list|show|watch` (`internal/cli/commands_runs.go:92-112`).

- **`runs list [--limit N]`** (default 20, `:114-140`): JSON mode emits `{"active": <string>, "runs": [RunMeta]}`; plain mode prints an `active:` line then a table of RUN, STATUS, OP, EXECUTOR, TASKS (`published+unchanged/planned`), CACHE HIT (or `unmeasured`), DURATION seconds via `printRunList` (`:142-164`).
- **`runs show [latest|<run-id>]`** (`:166-253`): resolves through `st.Resolve`, mapping `fs.ErrNotExist` to `engine.CodeNotFound`. JSON shape is `{runId, meta, legacy}` plus optional `report` (`generate.ReadRunReport`, with `rep.Evidence` overwritten from meta) and `eventsDiagnostics` when `EventsPath` is set. Plain mode renders the report, a per-worker breakdown line (`reqs= prompt= cached= hit= tools=`), and an events line reporting valid lines, corrupt line numbers, `[truncated at size cap]`, missing events, and `[terminal event missing]` when status is not `running`.
- **`runs watch [latest|<run-id>]`** (`:255-298`): `--output auto|plain|jsonl` (default auto) and `--interval` in ms (default 250, clamped 1–60000; `--output json` is rejected because watch is a stream). A historical global `--json` with no explicit mode is downgraded to JSONL streaming (`:261-265`). Tailing uses `observe.NewMonitor` with `MaxConcurrency` from the run's meta, and a poll floor of 50 ms.

## `logs` and event stream semantics

`cmdLogs` (`:300-373`) filters with `--run` (default `latest`), `--task`, `--worker` (numeric input gets a `W` prefix; matching is case-insensitive — `normalizeWorkerFilter`, `:450-459`), `--type` (event-type prefix), `--follow`, and `--limit N` (last N matching events, held in a ring buffer rotated by `slicesRotate`, `:375-379`). JSON mode buffers into `{"runId", "events", "diagnostics"}`; JSONL mode (`--json` + `--follow` auto-switches, `:309-311`) emits one redacted `observe.Event` per line. Plain rows come from `printLogEvent` (`:461-492`): `HH:MM:SS #seq type worker task` plus `status=`, `tool=`, `dur=`, token counts, cache hit rate, and message. `textColumn` (`:497-512`) pads CJK characters as two cells.

The tailing loop `readRunEvents` (`:402-429`) pins the `events.jsonl` file, then samples `st.ActiveID()` before each pass so the first pass after the writer releases its holder drains final bytes; it stops when not following, when the run is no longer active, or when a terminal event is seen. `openRunEvents` (`:381-398`) is the shared lookup and surfaces "run X has no events.jsonl" as `CodeNotFound`. Diagnostics warnings (corrupt lines, truncated/missing events) go to stderr via `warnEventDiagnostics` (`:431-438`). `observerOutputError` (`:440-448`) routes post-stream errors to stderr rather than emitting a fabricated sequence-1 JSONL failure frame.

## `progress`

`cmdProgress` (`:514-539`) prints a live snapshot from `st.ReadProgress()` without scanning the repository: `run= stage= active= done=x/y (pct) running= failed=`, or `{"progress": <snap>}` in JSON mode; a nil snapshot prints "No generation progress recorded yet."

## Output-shape note: JSON vs JSONL

`json` is a single snapshot document (list/show/progress/logs-without-follow) written by `outputResult`; `jsonl` is an append-only event stream (watch, logs `--follow`, `--json`) of redacted `observe.Event` objects terminated by a terminal frame — the reason watch rejects `--output json` and `observerOutputError` avoids fake stream frames.

```mermaid
flowchart LR
  A["rwiki runs/logs/progress"] --> B["openRunHistory (observe.NewWorktreeStore)"]
  B --> C["Store.List / Resolve / Lookup / ReadProgress"]
  B --> D["openRunEvents → st.OpenEvents"]
  D --> E["readRunEvents poll loop (ActiveID sample)"]
  E --> F["Monitor / printLogEvent / outputResult"]
```
