---
schema: 1
id: git-hooks-incremental
kind: workflow
title: Git Hooks & Incremental Maintenance Workflow
summary: 'End-to-end flow of `rwiki hooks install`: shell blocks in git''s post-* hooks, the per-work-tree event journal, the cross-platform detached auto updater, and how journal events plus content-hash evidence drive `rwiki status`/`update` for staleness-driven incremental refresh. Read before changing how hook installation, the journal format, or incremental update behavior.'
tags:
  - git-hooks
  - incremental-update
  - journal
  - staleness
  - auto-update
  - rebase
scope:
  - /internal/hooks/
sources:
  - path: internal/hooks/hooks.go
    lines: 28-43
    hash: b9f0812105b4041f
    anchor: f1a5c91838697beb
  - path: internal/hooks/hooks.go
    lines: 306-388
    hash: b9f0812105b4041f
    anchor: c10578c4fcae6114
  - path: internal/hooks/hooks.go
    lines: 288-301
    hash: b9f0812105b4041f
    anchor: 0784cb3bdf4a306e
  - path: internal/hooks/hooks.go
    lines: 200-265
    hash: b9f0812105b4041f
    anchor: 674ca5024429c038
  - path: internal/hooks/hooks.go
    lines: 462-525
    hash: b9f0812105b4041f
    anchor: e547ca0b86d0bd32
  - path: internal/hooks/hooks.go
    lines: 393-425
    hash: b9f0812105b4041f
    anchor: e525e154270e8ef2
  - path: internal/hooks/hooks.go
    lines: 57-67
    hash: b9f0812105b4041f
    anchor: 1ee952ca0bc08b84
  - path: internal/hooks/hooks.go
    lines: 86-93
    hash: b9f0812105b4041f
    anchor: cd1d74f6927f4eab
  - path: internal/hooks/hooks.go
    lines: 132-168
    hash: b9f0812105b4041f
    anchor: 1e82066352faa02f
  - path: internal/hooks/journal.go
    lines: 419-446
    hash: ea0cb5b8eaa4fec4
    anchor: c3ba1ddf636ec9d2
  - path: internal/hooks/hooks.go
    lines: 427-444
    hash: b9f0812105b4041f
    anchor: df2d8f7040d4db2e
  - path: internal/hooks/hooks.go
    lines: 527-545
    hash: b9f0812105b4041f
    anchor: 56b720952a93e4b9
  - path: internal/cli/commands_hooks.go
    lines: 347-385
    hash: 2980891cf37bc931
    anchor: b0afdf7664c23942
  - path: docs/GIT_HOOKS.md
    lines: 13-31
    hash: d3fef817c7725552
    anchor: 09ec0385bc12bd6f
  - path: internal/cli/commands_hooks.go
    lines: 298-345
    hash: 2980891cf37bc931
    anchor: 921aa0642ed97806
  - path: internal/cli/commands_hooks.go
    lines: 42-95
    hash: 2980891cf37bc931
    anchor: e6dfdc6da2ba6885
  - path: internal/cli/commands_hooks.go
    lines: 119-187
    hash: 2980891cf37bc931
    anchor: 57d8a8712fe4c185
  - path: internal/cli/commands_hooks.go
    lines: 411-439
    hash: 2980891cf37bc931
    anchor: 18ad4442003f3f5c
  - path: internal/cli/commands_hooks.go
    lines: 444-504
    hash: 2980891cf37bc931
    anchor: f75bea57cd9997b4
  - path: internal/cli/commands_hooks.go
    lines: 510-551
    hash: 2980891cf37bc931
    anchor: 02fd6518a46dc5c5
  - path: internal/cli/commands_hooks.go
    lines: 27-40
    hash: 2980891cf37bc931
    anchor: 04a9fc169271ae11
  - path: internal/cli/commands_hooks.go
    lines: 552-591
    hash: 2980891cf37bc931
    anchor: 1b6a655e526b6266
  - path: internal/cli/commands_hooks.go
    lines: 593-668
    hash: 2980891cf37bc931
    anchor: 0ec87b7890089714
  - path: internal/cli/commands_hooks.go
    lines: 670-729
    hash: 2980891cf37bc931
    anchor: e437d1bb5cd1d970
  - path: internal/cli/commands_hooks.go
    lines: 760-828
    hash: 2980891cf37bc931
    anchor: 1588ae4cb636a086
  - path: internal/cli/commands_hooks.go
    lines: 730-756
    hash: 2980891cf37bc931
    anchor: 77b91cb6be3a062d
  - path: docs/GIT_HOOKS.md
    lines: 136-148
    hash: d3fef817c7725552
    anchor: 3d81e569b2d70156
  - path: internal/hooks/journal.go
    lines: 20-31
    hash: ea0cb5b8eaa4fec4
    anchor: 9eb262e4d424be38
  - path: internal/hooks/journal.go
    lines: 33-58
    hash: ea0cb5b8eaa4fec4
    anchor: dce750673f46c13f
  - path: internal/hooks/journal.go
    lines: 66-81
    hash: ea0cb5b8eaa4fec4
    anchor: 540625efa52a79b3
  - path: internal/hooks/journal.go
    lines: 247-276
    hash: ea0cb5b8eaa4fec4
    anchor: 731e10fcade6ca75
  - path: internal/hooks/journal.go
    lines: 345-349
    hash: ea0cb5b8eaa4fec4
    anchor: e1dd376b263a825b
  - path: internal/hooks/journal.go
    lines: 86-148
    hash: ea0cb5b8eaa4fec4
    anchor: 95395e52fcec2c83
  - path: internal/hooks/journal.go
    lines: 151-169
    hash: ea0cb5b8eaa4fec4
    anchor: 12304e9ab855dad0
  - path: internal/hooks/journal.go
    lines: 216-232
    hash: ea0cb5b8eaa4fec4
    anchor: 4449306e9efcf2d7
  - path: internal/hooks/journal.go
    lines: 180-198
    hash: ea0cb5b8eaa4fec4
    anchor: aa5630b1c36a84d3
  - path: internal/hooks/journal.go
    lines: 364-388
    hash: ea0cb5b8eaa4fec4
    anchor: 13c64e013d56e95d
  - path: internal/hooks/detach_unix.go
    lines: 1-14
    hash: 58a1d4457fce3e6b
    anchor: 3cf892284b0be3c7
  - path: internal/hooks/detach_windows.go
    lines: 1-15
    hash: 788a463f76b6fe10
    anchor: bfa6679e905d592a
  - path: docs/INCREMENTAL_UPDATE.md
    lines: 33-57
    hash: 6ee6ee0b11ff24fb
    anchor: 74bd93c2bd448f3f
  - path: internal/hooks/journal.go
    lines: 391-417
    hash: ea0cb5b8eaa4fec4
    anchor: 39e8eda17cea639e
  - path: internal/cli/commands_hooks.go
    lines: 241-258
    hash: 2980891cf37bc931
    anchor: fdcac92377948301
  - path: internal/cli/commands_hooks.go
    lines: 853-858
    hash: 2980891cf37bc931
    anchor: 004a7607ecaea94c
  - path: internal/hooks/journal.go
    lines: 234-245
    hash: ea0cb5b8eaa4fec4
    anchor: 4fbe47e4f5f5448d
  - path: internal/hooks/journal.go
    lines: 298-315
    hash: ea0cb5b8eaa4fec4
    anchor: 13635218f4997a27
  - path: internal/hooks/journal.go
    lines: 317-334
    hash: ea0cb5b8eaa4fec4
    anchor: 3a1514245911d69c
  - path: internal/cli/commands_hooks.go
    lines: 191-208
    hash: 2980891cf37bc931
    anchor: 8c208976759f809d
  - path: internal/hooks/hooks.go
    lines: 45-55
    hash: b9f0812105b4041f
    anchor: 6caf30d7865cb4ef
related:
  - modules/hooks
  - modules/gitx
  - modules/evidence
  - modules/plan
  - modules/generate
  - modules/fsx
  - modules/cli
  - modules/engine
  - modules/project
  - modules/merge
  - modules/observe
  - modules/sync
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:13:39Z"
scope_state:
  files: 6
  hash: 538aa3e162926411
---

## Install: the marked block in every hook

`rwiki hooks install` adds a marked shell block to one file per event in `hooks.Events` = `post-commit`, `post-merge`, `post-checkout`, `post-rewrite` (`internal/hooks/hooks.go:28-43`), all of which git runs after the operation completed, so a hook can never abort a commit. `Install` (`internal/hooks/hooks.go:306-388`) resolves the hooks directory via `git rev-parse --git-path hooks` (`gitx.HooksDir`), so `core.hooksPath` and linked worktrees are honoured. For each event file it merges the project roots (relative to the work-tree top, sorted) and writes the block with `atomicfs.WriteFile` + `chmod 0755`. When `InstallOptions.SetBranches` is true (`internal/hooks/hooks.go:288-301`), `Install` also records or clears the repository-local branch allowlist via `SetBranches` (`internal/hooks/hooks.go:200-265`).

Preservation rules: missing or whitespace-only files get `#!/bin/sh` plus the block; an existing shell script gets the block inserted right after the interpreter line so a later `exit`/`exec` cannot skip it; comment-only content is kept byte-for-byte with `#!/bin/sh` prepended; an existing block is replaced in place via `replaceBlock` (`internal/hooks/hooks.go:462-525`). `Uninstall` (`internal/hooks/hooks.go:393-425`) removes only the marker-delimited block, deletes a file only when nothing but shell interpreter lines remains (`hasUserText`, `internal/hooks/hooks.go:462-525`), and clears `rwiki.autoupdate` via `SetAutoUpdate(ctx, repo, false)` (leaving `rwiki.hooks.branches` unchanged).

Re-install on drift: the block itself is inert data; the authority for auto mode is the repository-local git config key `rwiki.autoupdate` (`AutoUpdateKey`), alongside the optional local branch allowlist key `rwiki.hooks.branches` (`BranchesKey`, `internal/hooks/hooks.go:57-67`), maintained at install/uninstall (`rwiki.autoupdate`) and install (`rwiki.hooks.branches`). `Inspect` populates `State.Branches` (`internal/hooks/hooks.go:86-93`) via `ConfiguredBranches` and downgrades a committed `--mode auto` block to lazy when `rwiki.autoupdate` is missing (`internal/hooks/hooks.go:132-168`), so a reset config or a committed hook file can never turn auto on by itself. `ParseBranches`, `ConfiguredBranches`, `SetBranches`, and `MatchBranch` (`internal/hooks/hooks.go:200-265`) manage the comma-separated branch names or `path.Match` globs; an empty list allows every branch (including detached HEAD), while a non-empty list matches detached HEAD (`""`) only when `"HEAD"` is explicitly included. When a hook file loses executability or a work tree's block does not list its project, `Summary.Line` tells the maintainer exactly what to run: "incomplete: run 'rwiki hooks install' again" or "not recording this project: run 'rwiki hooks install' here" (`internal/hooks/journal.go:419-446`).

## Record-only design: lazy vs auto

The rendered block (`internal/hooks/hooks.go:427-444`) checks `RWIKI_HOOK_ACTIVE`, resolves the binary recorded at install (`hooks.Binary`, `internal/hooks/hooks.go:527-545` — the `rwiki` on PATH when it is this executable, else the running one, with a `command -v rwiki` fallback), and runs `rwiki hook <event> --mode lazy --project … -- "$@" < /dev/null > /dev/null 2>&1 || :` — silent, stdin-free, exit-ignoring, so it works under `set -e` and can never break a commit. In lazy mode nothing calls a model: the command only journals that something happened. Auto mode additionally spawns a bounded, detached `rwiki update` (debounce default 5 s, override `RWIKI_AUTO_DELAY`); recursion is prevented because the spawned updater inherits `RWIKI_HOOK_ACTIVE=1`, and `RWIKI_HOOK_DISABLE=1` disables recording for a single command. No-op invocations (file checkouts, `post-commit` inside an in-progress rebase — the rebase is reported once by `post-rewrite`) are dropped by `describeEvent` (`internal/cli/commands_hooks.go:347-385`) before journalling; the recording path has a 10 s budget and anything it cannot record is simply lost (`docs/GIT_HOOKS.md:13-31`).

In `cmdHookEvent` (`internal/cli/commands_hooks.go:298-345`), three additional guards run around `Journal.Record`: (1) if `hooks.ConfiguredBranches` returns a non-empty allowlist and `hooks.MatchBranch(ev.Branch, allowed)` is false, the event is ignored without recording or spawning; (2) for each project, a `post-commit` where `repo.CommitOnlyTouchesWiki(ctx, ev.Head, p.RelRoot())` is true is skipped so committing updated `.rwiki/` files never loops; (3) when `evCopy.Head` is non-empty, `repo.SourceTreeHash` populates `evCopy.SourceTree` before `j.Record(evCopy)`.

Manual triggers, branch flag, and GUI-client spawning: `rwiki hooks install` accepts `--branches` (default sentinel `"__unset__"`, empty string clears the filter; passing it to other subcommands fails usage validation) and forwards parsed patterns plus `SetBranches` to `hooks.Install` (`internal/cli/commands_hooks.go:42-95`). `rwiki hooks trigger` (`internal/cli/commands_hooks.go:119-187`) requires an initialized project with `hooks.AutoUpdateConfigured` and a configured `default_executor`, records a `manual-trigger` event (`detail: "manual-<HHMMSS.mmm>"`), and—when no updater holds `auto.lock`—starts the detached updater via `spawnAutoWithDelay` with a `"500ms"` delay override (unless `RWIKI_AUTO_DELAY` is set). Both `spawnAuto` and `spawnAutoWithDelay` (`internal/cli/commands_hooks.go:411-439`) strip git location variables via `autoEnviron` (adding `RWIKI_HOOK_ACTIVE=1`) and call `augmentEnvPath` (`internal/cli/commands_hooks.go:444-504`) to append existing user bin directories (`~/.local/bin`, `~/go/bin`, `~/.bun/bin`, `~/.cargo/bin`, `/opt/homebrew/bin`, `/usr/local/bin`) to `PATH` so GUI Git clients find agent CLIs. `autoUpdate` (`internal/cli/commands_hooks.go:510-551`) holds `auto.lock`, immediately prunes leftover detached worktrees under the state directory's `auto-worktrees` subdirectory via `PruneDetachedWorktrees`, and waits `RWIKI_AUTO_DELAY` (`defaultAutoDelay` = 5 s, `internal/cli/commands_hooks.go:27-40`). Across up to 5 rounds (`internal/cli/commands_hooks.go:552-591`), it inspects `Journal.Pending`, calls `runAutoOnce` (`internal/cli/commands_hooks.go:593-668`) with the latest pending event as `triggerEv`, saves `AutoResult` via `Journal.SaveAuto`, and stops when `res.Error != ""` (setup/executor failure) or `j.LastSeq() == lastSeen`; if a task-level failure occurs (`res.OK == false` with `res.Error == ""`) while a newer git event arrived, it continues into the next coalesced round (still capped at 5). After releasing `auto.lock`, if `ok && j.LastSeq() > lastSeen && lastSeen > 0`, it spawns a follow-up `spawnAuto`.

`runAutoOnce` (`internal/cli/commands_hooks.go:593-668`) initializes `res.TriggerEvent`, `res.Head`, and `res.Branch` from `triggerEv`, delegates each attempt to `runAutoAttempt` (`internal/cli/commands_hooks.go:670-729`), waits up to 40 rounds of 15 s on `generate.ErrRunActive`, fills `res.Head`/`res.Branch` from snapshot values when still empty, and calls `Journal.MarkUpdated` with `snapHead` (falling back to `res.Head`) and `"auto"` on success (`rep.Failed == 0 && rep.Rejected == 0 && rep.Stopped == ""`). `runAutoAttempt` extracts `pinnedHead` and `pinnedBranch` from `triggerEv`, opens an engine via `openAutoEngineForCommit` (`internal/cli/commands_hooks.go:760-828`, wrapped by `openAutoEngine`), loads `syncCfg` (`wikisync.LoadEffectiveConfig`) and `forceIDs` (`merge.ForceRegenerateIDs`), and skips cleanly with an empty report if `len(forceIDs) == 0` and `manifest.json` already tracks a commit that exists and has `head` as an ancestor (`IsAncestor`). It checks `observe.NewStore` (configured with portable store dir and `SetPortableAuthoritative(eng.P.Config.SyncEnabled())`) for a complete saved catalog matching `eng.P.Config.Language` (`hasSavedCatalog`), then runs `generate.Run` (`internal/cli/commands_hooks.go:730-756`) for `plan.ActionRefresh` and `plan.ActionExtend` — plus `plan.ActionCreate` with `ProgressiveCatalog`, `EvolveCatalog`, and `CreateOnlyEvolved: true` when `hasSavedCatalog && syncCfg.AutoEvolve` — passing `ForceIDs: forceIDs`. On a clean run (`err == nil`, `Failed == 0`, `Rejected == 0`, `Stopped == ""`), it removes published/unchanged IDs via `merge.RemoveForceRegenerate`, calls `wikisync.RefreshManifest` when `rep.Published > 0 || len(forceIDs) > 0`, and auto-pushes via `wikisync.Push` (using `engine.Open` on `root`) when `rep.Published > 0`, `syncCfg.Role == wikisync.RolePublisher`, `syncCfg.AutoPush` is true, `syncCfg.Mode != wikisync.ModeLocal`, `hooks.MatchBranch(branch, syncCfg.HookBranches)` holds, and mode is `ModeGitBranch` or (`ModeInRepo && AutoCommitInRepo`).

To prevent concurrent developer edits or branch switches right after `git merge` from hijacking an update or triggering false `agent_tree_modified` failures, `openAutoEngineForCommit` (`internal/cli/commands_hooks.go:760-828`) pins `head` to `pinnedHead` when non-empty and `CommitExists` succeeds (preserving `pinnedBranch`, or falling back to current branch if empty), else reads current `head` and `branch` from `mainProj.Git`. It checks out a temporary detached git worktree at `head` in a `tree` directory under a `wt-*` slot inside `auto-worktrees` via `AddDetachedWorktree`, and calls `engine.OpenProject` on a `project.Project` pinned to that worktree (honouring `mainProj.RelRoot()`) with `StateDirOverride`, `StoreDirOverride`, `CacheKeyRoot`, and `BranchOverride` pointing to the canonical project; its `cleanup` closure closes the engine and removes the worktree via `RemoveWorktree` and `os.RemoveAll`. If `HEAD` is unborn or worktree setup fails, it falls back to `engine.OpenProject(mainProj)` on the main worktree.

```mermaid
flowchart LR
  GitHook["Git post-* hook"] -->|"cmdHookEvent, describeEvent"| Filter["Branch filter & wiki-only skip"]
  Filter -->|"SourceTreeHash"| Record["Journal.Record (events.jsonl)"]
  Trigger["rwiki hooks trigger (cmdHooks)"] -->|"manual-trigger"| Record
  Record -->|"AutoUpdateConfigured, not autoRunning"| Spawn["spawnAutoWithDelay and hooks.Spawn"]
  Spawn -->|"detached auto-update"| AutoLoop["autoUpdate (auto.lock, PruneDetachedWorktrees, up to 5 rounds)"]
  AutoLoop -->|"Journal.Pending"| RunOnce["runAutoOnce (wait on ErrRunActive)"]
  RunOnce -->|"runAutoAttempt (triggerEv)"| OpenEng["openAutoEngineForCommit (pinned commit or HEAD)"]
  OpenEng -->|"manifest ancestor check"| Gen["generate.Run (refresh/extend, optional evolve, ForceIDs)"]
  Gen -->|"clean run"| SyncOut["RemoveForceRegenerate, RefreshManifest, optional Push"]
  Gen --> RunOnce
  AutoLoop -->|"Journal.SaveAuto"| AutoOut["auto.json and auto-history.jsonl"]
  RunOnce -->|"if OK: Journal.MarkUpdated"| Mark["updated.json"]
  Mark --> Status["Summarize and Summary.Line"]
  AutoOut --> Status
```

## Event journal

Per work tree, kept in the state directory, never in the repository (`docs/GIT_HOOKS.md:136-148`):

| File | Content |
|---|---|
| `events.jsonl` | one JSON `Event` per line: `seq`, `time`, `event`, `head`, `prev`, `branch`, `sourceTree`, `detail` (`amend`/`rebase` for `post-rewrite`, `squash` for `post-merge`), `internal/hooks/journal.go:20-31` |
| `updated.json` | last `Mark` covered by a complete update: `seq`, `head`, `time`, `by` (`update`, `generate`, `auto`), `internal/hooks/journal.go:33-58` |
| `auto.json` | last `AutoResult` outcome: `time`, `ok`, `run`, `published`, `failed`, `stopped`, `error`, `triggerEvent`, `head`, `branch`, `durationSeconds`, `executor`, `model`, `failedTasks`, `internal/hooks/journal.go:33-58` |
| `auto-history.jsonl` | JSONL history of up to 100 `AutoResult` entries (`maxAutoHistory`), maintained under `events.lock` by `SaveAuto`, `internal/hooks/journal.go:66-81`, `internal/hooks/journal.go:247-276` |
| `auto.lock`, `auto.log` | lock of the running auto updater and its output log, `internal/hooks/journal.go:345-349` |

`Record` appends under a 3 s `flock` on `events.lock`, dedupes an event identical to the last (same event, head, prev, detail — several hooks can fire for one operation), and compacts the file past 256 KiB (`compactAt`) keeping 500 lines (`keepLines`) but never dropping an event no update has covered (`internal/hooks/journal.go:66-81`, `internal/hooks/journal.go:86-148`). Reads skip torn or foreign JSON lines, so a crash mid-append cannot poison the journal (`internal/hooks/journal.go:151-169`). `MarkUpdated` moves the mark only forward, so a slow update finishing after a newer one cannot hide events (`internal/hooks/journal.go:216-232`). `Pending` returns events newer than the mark — the gap between "something happened" and "an update covered it" (`internal/hooks/journal.go:180-198`).

## Cross-platform detach

`Spawn` (`internal/hooks/journal.go:364-388`) redirects the detached updater's output to `auto.log` (truncated when over 1 MB) and `Release`s the process so git returns immediately. The platform-specific `detach` call is the whole difference: Unix sets `Setsid: true` — new session, no controlling terminal, so closing the terminal cannot kill the updater (`internal/hooks/detach_unix.go:1-14`); Windows sets `CREATE_NEW_PROCESS_GROUP | 0x00000008` — own process group and detached from the console (`internal/hooks/detach_windows.go:1-15`). No stale-lock cleanup is needed: flock on `auto.lock` is released when the process dies.

## How events feed `status` / `update`

Hooks are a trigger, not the source of truth. Freshness is computed from file contents on every query: each source's `hash`/`anchor` is checked, yielding `changed`, `missing`, `in_place`, `moved` states, and any `changed`/`missing` source makes the entry `stale` (`docs/INCREMENTAL_UPDATE.md:33-57`). `Summarize` combines hook state (`Mode`, `Complete`, `Covers`, `Branches`) with the journal's last event, last mark, and last auto result for `rwiki status` (`internal/hooks/journal.go:391-417`). The journal narrows the work — pending events tell you *when* something happened — but the staleness decision itself comes from the evidence check, which is why a hook that never ran, or a non-git clone, still produces correct freshness; `update` then executes `refresh`/`extend` tasks for stale managed entries and stamps a new `MarkUpdated` covering the events pending at start.

`rwiki status` wires journal counts and `Summarize` through `statusHooks` (`internal/cli/commands_hooks.go:241-258`), and manual `update`/`generate` runs record completion via `markRunComplete` only when not `--dry-run`, `--only`, `--max-tasks`, failed, rejected, or stopped (`internal/cli/commands_hooks.go:853-858`). For richer hook inspection, `rwiki hooks` (`install`, `uninstall`, `status`, `trigger`) also emits `events` via `Journal.Events(50)` (`internal/hooks/journal.go:234-245`), `autoHistory` via `Journal.AutoHistory(30)` (falling back to `auto.json` if `auto-history.jsonl` is absent, `internal/hooks/journal.go:298-315`), `logTail` via `Journal.LogTail(80, 24<<10)` (`internal/hooks/journal.go:317-334`), `autoRunning`, `autoUpdateConfigured`, and `stateDir` (`internal/cli/commands_hooks.go:191-208`); `install`, `uninstall`, and `status` also include `branches` (`st.Branches`), whereas `trigger` emits its own response map without `branches` (`internal/cli/commands_hooks.go:119-187`).

## Failure behavior

- Hook block failure, filtered branches, and wiki-only commits: block failures are silent (`|| :`), and non-matching branch events or wiki-only `post-commit` events return `nil` without journalling or spawning (`internal/cli/commands_hooks.go:298-345`); a missed event only delays an update, never corrupts knowledge.
- `Install` refusals, checked up front so no partial installation occurs: non-shell foreign hooks (`ErrForeignHook`, with the exact manual line to add), a work-tree-internal hooks directory without `--force` (`ErrSharedHooksDir`), and auto mode outside the repository's own common-dir hooks directory, even with `--force` (`ErrAutoSharedHooksDir`), `internal/hooks/hooks.go:45-55`, `internal/hooks/hooks.go:306-388`.
- Journal contention: flock timeout after 3 s; the event is lost, freshness unaffected.
- Auto updater failures and killed runs: returned errors and task failures are written to `auto.json` (`ok: false`, `error` or `failedTasks`) and surfaced on the status line (`internal/cli/commands_hooks.go:552-591`, `internal/cli/commands_hooks.go:593-668`). `auto.lock` needs no stale-lock cleanup because flock releases on process exit, while any detached worktree left in `auto-worktrees` under the state directory after a killed run is pruned by the next `autoUpdate` once it acquires `auto.lock` (`internal/cli/commands_hooks.go:510-551`); if `HEAD` is unborn or worktree setup fails, `openAutoEngineForCommit` falls back to the main worktree (`internal/cli/commands_hooks.go:760-828`).
- Task failures, flag refusals, and `trigger` refusals: `runAutoOnce` records failing/rejected task summaries in `AutoResult.FailedTasks` and elapsed `DurationSeconds` in both `auto.json` and `auto-history.jsonl` (`internal/hooks/journal.go:33-58`, `internal/hooks/journal.go:247-276`, `internal/cli/commands_hooks.go:593-668`); on a task-level failure (`res.OK == false`, `res.Error == ""`), `autoUpdate` still continues up to 5 rounds if newer git events arrive (skipping follow-up `spawnAuto` after unlock when `ok` is false), whereas a non-empty `res.Error` stops the loop immediately (`internal/cli/commands_hooks.go:552-591`). Passing `--mode`, `--branches`, or `--force` to `hooks uninstall|status|trigger` fails usage validation (`internal/cli/commands_hooks.go:42-95`). `rwiki hooks trigger` fails up front with `CodeInvalidInput` if auto-update is not enabled and `CodeNoExecutor` if `default_executor` is unset (`internal/cli/commands_hooks.go:119-187`).

## After a rebase: keeping citations fresh

1. A `git rebase` fires `post-rewrite` once (interim `post-commit` events are dropped); the event lands in `events.jsonl` with `detail: rebase` and the new HEAD (`internal/hooks/journal.go:20-31`).
2. Run `rwiki status`: journal shows last event vs last mark; stale entries are listed because their anchors no longer match or their hashes differ — a rebase that rewrote cited lines is exactly what the evidence check detects.
3. Run `rwiki update` (or let auto mode do it: the detached updater covers the pending events and writes the new mark). `in_place`/`moved` sources stay fresh, so only genuinely rewritten citations are regenerated; `verify` confirms no `stale`/`unknown` remain.
4. If the rebase happened with `RWIKI_HOOK_DISABLE=1` or hooks are uninstalled, steps 2–3 are identical: the journal is advisory, and content-hash evidence alone drives the refresh.
