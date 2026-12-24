---
schema: 1
id: cli-interface/runs-progress-and-logs
kind: interface
title: Run History, Progress, and Log Commands
summary: Read-only CLI contract for `rwiki runs` (`list`, `show`, `watch`), `rwiki progress`, and `rwiki logs`, covering lock-free store opening, pinned-file event tailing, `--output`/`--json` stream framing, filtering, cache/cost rendering, diagnostics, and CJK-aware table formatting. Read this before changing observability commands or scripting live run inspection.
tags:
  - cli
  - runs
  - progress
  - logs
  - observability
  - read-only
  - jsonl
  - streaming
scope:
  - /internal/cli/
sources:
  - path: internal/cli/cli.go
    lines: 59-91
    hash: 6c514156b8b0affe
    anchor: 7ebe40a639d20f04
  - path: internal/cli/cli.go
    lines: 25-47
    hash: 6c514156b8b0affe
    anchor: 5865146a60524b2c
  - path: internal/cli/commands_runs.go
    lines: 75-89
    hash: 3816c26d42f8d71f
    anchor: e2dfca91b744cb7b
  - path: internal/cli/cli.go
    lines: 94-143
    hash: 6c514156b8b0affe
    anchor: dbff716f2f30d4d7
  - path: internal/cli/commands_runs.go
    lines: 95-115
    hash: 3816c26d42f8d71f
    anchor: 6c748b685e7e83e7
  - path: internal/cli/commands_runs.go
    lines: 117-167
    hash: 3816c26d42f8d71f
    anchor: 11fb8c26482e1566
  - path: internal/cli/commands_runs.go
    lines: 169-222
    hash: 3816c26d42f8d71f
    anchor: 4a772b6b7c3cebbf
  - path: internal/cli/commands_runs.go
    lines: 224-256
    hash: 3816c26d42f8d71f
    anchor: 5d02bcbb908d090f
  - path: internal/cli/cli.go
    lines: 251-289
    hash: 6c514156b8b0affe
    anchor: 0ea6d9fc42fe7a35
  - path: internal/cli/commands_runs.go
    lines: 258-301
    hash: 3816c26d42f8d71f
    anchor: 4da6d4815710b46c
  - path: internal/cli/commands_runs.go
    lines: 517-559
    hash: 3816c26d42f8d71f
    anchor: b94f8d558a21e0a3
  - path: internal/cli/commands_runs.go
    lines: 303-376
    hash: 3816c26d42f8d71f
    anchor: 7e22662980fed151
  - path: internal/cli/help.go
    lines: 102-115
    hash: b6750f68d3ca8c30
    anchor: 7c5683631f1afb84
  - path: internal/cli/commands_runs.go
    lines: 434-462
    hash: 3816c26d42f8d71f
    anchor: 95371eab0c693dbf
  - path: internal/cli/commands_runs.go
    lines: 378-432
    hash: 3816c26d42f8d71f
    anchor: 90a02022f8df004c
  - path: internal/cli/cli.go
    lines: 429-453
    hash: 6c514156b8b0affe
    anchor: c7b5b03d03695cbf
  - path: internal/cli/cli.go
    lines: 174-227
    hash: 6c514156b8b0affe
    anchor: 7d25f46bb33b3824
  - path: internal/cli/commands_runs.go
    lines: 23-73
    hash: 3816c26d42f8d71f
    anchor: 87751fbe253a87bc
  - path: internal/cli/commands_runs.go
    lines: 464-515
    hash: 3816c26d42f8d71f
    anchor: e27e6607cb346200
related:
  - cli-interface
  - cli-interface/dispatch-flags-and-help
  - generation-and-runtime/observability-and-run-logs
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:07:31Z"
scope_state:
  files: 17
  hash: 22284fcaaacc744a
---

## Command Surface and Read-Only Store Access

`init()` registers `runs`, `progress`, and `logs` as read-only inspection commands (`internal/cli/cli.go:59-91`), building on the dispatcher, `Env`, and exit-code contract (`internal/cli/cli.go:25-47`, documented in `cli-interface` and `cli-interface/dispatch-flags-and-help`). None of them invokes `engine.Open`: instead, all three call `openRunHistory` (`internal/cli/commands_runs.go:75-89`), which runs `project.Discover(ctx, env.Dir)`, requires an initialized project via `p.Require()`, opens `observe.NewWorktreeStore(p.Home, filepath.Base(p.StateDir()))`, and configures `SetPortableDir(p.StoreDir())` and `SetPortableAuthoritative(p.Config.SyncEnabled())`. Bypassing `engine.Open` guarantees that inspecting history never recovers pending publication transactions or creates state directories.

```mermaid
flowchart LR
  Main["Main (signal.NotifyContext)"] --> Runs["cmdRuns (list/show/watch)"]
  Main --> Prog["cmdProgress"]
  Main --> Logs["cmdLogs"]
  Runs --> Hist["openRunHistory (project.Discover -> observe.NewWorktreeStore)"]
  Prog --> Hist
  Logs --> Hist
  Runs --> Show["st.Resolve -> ReadRunReport / log.Read"]
  Runs --> OpenEv["openRunEvents (st.Lookup + st.OpenEvents)"]
  Logs --> OpenEv
  OpenEv --> Poll["readRunEvents (poll st.ActiveID)"]
  Poll --> Out["observe.NewMonitor / printLogEvent / outputResult"]
  Poll --> Err["observerOutputError (stderr + ExitFailure)"]
  Prog --> Snap["st.ReadProgress + optional st.ReadCatalog"]
```

Interrupt handling is wired in `Main` through `signal.NotifyContext(context.Background(), os.Interrupt)` (`internal/cli/cli.go:94-143`), so Ctrl+C cancels `ctx` and stops polling loops cleanly.

## `rwiki runs` Subcommands

`cmdRuns` defaults to `list` when invoked with no arguments or a leading flag, dispatches `list`, `show`, and `watch`, returns `helpErr()` for `-h`/`--help`, and fails with `usageError` (exit `2`) for unknown subcommands (`internal/cli/commands_runs.go:95-115`).

- **`runs [list] [--limit N]`** (`internal/cli/commands_runs.go:117-167`): defaults `--limit` to `20` and truncates only when `*limit > 0`. Queries `st.List()` and `st.ActiveDescription()`. JSON mode emits `{"active": active, "runs": metas}` with a non-nil slice (`[]` when empty) via `outputResult`. Human mode prints optional `active: ...`, `"No runs recorded for this project."` when empty, or columns `RUN`, `STATUS`, `OP` (`observe.SafeLabel`), `EXECUTOR` (`textColumn(..., 18)`), `TASKS` (`Published+Unchanged/Planned`), `CACHE HIT` (`"unmeasured"` if nil, else `%.1f%%`), and `DURATION` (`%.1fs`).
- **`runs show [latest|<run-id>]`** (`internal/cli/commands_runs.go:169-222`, `internal/cli/commands_runs.go:224-256`): defaults target to `"latest"` and calls `st.Resolve(target)`, mapping `fs.ErrNotExist` to `engine.CodeNotFound` (exit `4`). Loads `generate.ReadRunReport(rec)` (copying `rec.Meta.Evidence` onto `rep.Evidence` when non-nil) and, if `rec.EventsPath != ""`, reads diagnostics via `log.Read(rec.Meta.Status != "running", nil)`. JSON mode returns `{"runId", "meta", "legacy"}` plus optional `"report"` and `"eventsDiagnostics"`. Human mode uses `outputWriter` (`internal/cli/cli.go:251-289`) to run `renderRun(w, rep)` and list per-worker `reqs`, `prompt`, `cached`, `hit`, and `tools` when `rep.Breakdown.Workers` is non-empty (falling back to a one-line `rec.Meta` summary if `rep == nil`), followed by an `events:` line including `[terminal event missing]` when `rec.Meta.Status != "running" && !diag.TerminalSeen`.
- **`runs watch [latest|<run-id>] [--output auto|plain|jsonl] [--interval MS]`** (`internal/cli/commands_runs.go:258-301`): defaults `--output` to `"auto"`, `--interval` to `250`, and target to `"latest"`. Validates `--interval` in `1–60000`, though it clamps the poll duration passed to `readRunEvents` to `max(*intervalMs, 50)` ms (so values `1–49` are accepted and silently polled at `50ms`). Renders events via `observe.NewMonitor` with `MaxConcurrency: max(rec.Meta.Concurrency, 1)`, joins `mon.Close()` with any stream error, calls `warnEventDiagnostics` on `env.Stderr` only when `err == nil`, and finishes via `observerOutputError`.

## `rwiki progress`

`cmdProgress` accepts no flags or follow mode (`internal/cli/commands_runs.go:517-559`). It reads `st.ReadProgress()`. In `--json` mode, it returns `{"progress": snap}` and best-effort calls `st.ReadCatalog()`; when `catErr == nil && cat != nil && len(cat.Nodes) > 0`, it builds `catalog_order` (`map[string]int`) mapping each non-empty `n.ID` to `n.Order` (falling back to 1-based index `i + 1` when `n.Order <= 0`) and attaches `"catalog_order"` if non-empty. Catalog read errors are ignored so progress remains available without a catalog. Human mode prints `"No generation progress recorded yet.\n"` when `snap == nil`, or a single line `run=%s stage=%s active=%v done=%d/%d (%.1f%%) running=%d failed=%d`.

## `rwiki logs`, Filtering, and Ring Buffer

`cmdLogs` exposes `--run` (`"latest"`), `--task`, `--worker`, `--type`, `--follow`, and `--limit` (`0` = all; negative values return a usage error) (`internal/cli/commands_runs.go:303-376`). Note a minor help mismatch: `commandDetails["logs"]` documents `[--limit N]` (`internal/cli/help.go:102-115`), whereas the command registration summary in `init()` omits `--limit` (`internal/cli/cli.go:59-91`).

Filtering happens inside `consume` (`internal/cli/commands_runs.go:303-376`):

- `--task`: exact match against `ev.TaskID`.
- `--worker`: `normalizeWorkerFilter` trims whitespace, prepends `"W"` if the first byte is an ASCII digit (`2` becomes `W2`), and otherwise uppercases (`internal/cli/commands_runs.go:434-462`); comparison uses `strings.EqualFold`.
- `--type`: prefix match via `strings.HasPrefix(ev.Type, *typeFilter)`.

When `env.JSON || *limit > 0`, matching events enter `batch`. Once `*limit > 0 && len(batch) == *limit`, new events overwrite `batch[next]` modulo `len(batch)` as a ring buffer. In non-JSON mode with buffering, `firstDone` flushes entries in chronological order `(next+i)%len(batch)` after the first read pass and clears `batch, collect = nil, false` so followed events stream live. In JSON mode, `slicesRotate(batch, next)` restores chronological order before emitting `{"runId": rec.ID, "events": batch, "diagnostics": diag}` (`internal/cli/commands_runs.go:378-432`). Unlike `cmdRunsList`, an empty `batch` remains `nil` (serializes as `null` in JSON).

## Event Tailing and Stream Framing

`openRunEvents` differs from `cmdRunsShow`: it uses `st.Lookup(target)` rather than `st.Resolve(target)`, then opens `st.OpenEvents(*rec)`, mapping `fs.ErrNotExist` in either step to `engine.CodeNotFound` (`internal/cli/commands_runs.go:378-432`). `readRunEvents` reads from the pinned file handle, recomputing `active := rec.Meta.Status == "running" && st.ActiveID() == rec.ID` before each `log.Read(!active, consume)` call. Sampling `st.ActiveID()` before reading ensures the first pass after a run finishes or changes holder runs with `complete = true` and drains trailing bytes before returning. A `time.Ticker` is allocated only if another poll is needed; `<-ctx.Done()` returns `(diag, nil)`.

Framing rules prevent mixing JSON documents and JSONL streams:

- **`runs watch`**: `flags.outputMode` recovers `--output` even when `flags.Parse` stops early on an error (`internal/cli/cli.go:429-453`). For historical compatibility, `--json` with omitted/`auto`/`jsonl` `--output` clears `env.JSON` and promotes `mode` to `observe.OutputJSONL` (`internal/cli/commands_runs.go:258-301`). `selectOutput` then rejects invalid modes or `--json` combined with `--output plain` before discovery (`internal/cli/cli.go:251-289`), and `mode == observe.OutputJSON` is rejected as a usage error.
- **`logs --follow`**: when both `env.JSON` and `*follow` are set, `env.JSON` is cleared and `env.JSONL` is enabled before checking `parseErr` (`internal/cli/commands_runs.go:303-376`), ensuring parse failures emit JSONL error frames via `report` (`internal/cli/cli.go:174-227`). In JSONL mode, each `observe.Event` is encoded via `json.NewEncoder(&outputWriter{Writer: env.Stdout})`.

When read or write errors occur in observability commands, `observerOutputError` prints the sanitized message to `env.Stderr` via `observe.SanitizeEvent` and returns `exitError{ExitFailure}` (`internal/cli/commands_runs.go:434-462`). Returning `exitError` prevents `report` (`internal/cli/cli.go:174-227`) from appending a fabricated sequence-one `EventRunFailed` frame that would corrupt an already-started stream.

## Rendering Helpers and Diagnostics

- **`renderCacheAndCostLines`** (`internal/cli/commands_runs.go:23-73`): formats `cache:` and `cost:` summary lines for a `*generate.Report` (no-op if nil; `formatOptPct` renders nil pointers as `"n/a"` and values as `"%.2f%%"`). Handles `llm.CacheTelemetryMeasured`/`CacheTelemetryPartial` (with optional `cache_write`, `reasoning`, and `epoch_resets` counters) and `CacheTelemetryUnmeasured`, plus `observe.CostReference`/`CostConservativeEstimate`/`CostConfirmedBilling` (optional `cache_write`), `CostSubscription`, and `CostUnmeasured` (only when `Note != ""`).
- **`warnEventDiagnostics`** (`internal/cli/commands_runs.go:434-462`): writes stderr warnings for corrupt JSONL line numbers (`d.CorruptLines > 0`) and incomplete streams (`d.MissingEvents > 0 || d.Truncated`). `cmdRunsShow` prints diagnostics inline on stdout instead.
- **`printLogEvent` and `textColumn`** (`internal/cli/commands_runs.go:464-515`): `printLogEvent` emits `HH:MM:SS #seq type worker task details` (using `"-"` for empty worker/task and joining `status=`, `tool=`, `dur=`, token usage, `hit=`, and `ev.Message`). `textColumn` truncates at a rune boundary with `"…"` and pads to a fixed cell width, counting `unicode.Han`, `unicode.Hiragana`, `unicode.Katakana`, `unicode.Hangul`, and `0xff01–0xff60` as width 2 and all other runes as width 1 (explicitly not a general grapheme or terminal-width implementation). It formats `EXECUTOR` (width `18`) in `printRunList` and `task` (width `24`) in `printLogEvent`.
