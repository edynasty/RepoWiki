---
schema: 1
id: cli-commands/cli-hooks-workspace-diagnose
kind: interface
title: Hooks, Workspace, Skills & Doctor Commands
summary: Command reference for rwiki hooks (install/uninstall/status/trigger plus the hook event runner and detached auto-updater), rwiki workspace (init/add/remove/ status/search), rwiki skills (install/uninstall/status), and rwiki doctor (diagnostic checks and their exit codes). Read it before changing any of these command families or their flags, output shapes, or exit behavior.
tags:
  - cli
  - hooks
  - workspace
  - skills
  - doctor
  - diagnostics
  - auto-update
scope:
  - /internal/cli/
sources:
  - path: internal/cli/commands_workspace.go
    lines: 23-94
    hash: 68b1b9b67634a302
    anchor: 58bed2f42b45e689
  - path: internal/cli/commands_doctor.go
    lines: 61-109
    hash: dda7f40c5abb7f87
    anchor: 0b948bf59d42c67e
  - path: internal/cli/commands_doctor.go
    lines: 153-205
    hash: dda7f40c5abb7f87
    anchor: 3ab2f4b91748a9e4
  - path: internal/cli/commands_hooks.go
    lines: 69-190
    hash: 2980891cf37bc931
    anchor: c096d21585e47589
  - path: internal/cli/commands_hooks.go
    lines: 42-68
    hash: 2980891cf37bc931
    anchor: 7786acdfb93f8430
  - path: internal/cli/commands_hooks.go
    lines: 56-59
    hash: 2980891cf37bc931
    anchor: 0e3a15fcc4176385
  - path: internal/cli/commands_hooks.go
    lines: 74-83
    hash: 2980891cf37bc931
    anchor: e31aafe921bbf8ba
  - path: internal/cli/commands_hooks.go
    lines: 84-95
    hash: 2980891cf37bc931
    anchor: 4b0b3f9cccc9d976
  - path: internal/cli/commands_hooks.go
    lines: 96-110
    hash: 2980891cf37bc931
    anchor: ac672cf5f4f232b6
  - path: internal/cli/commands_hooks.go
    lines: 119-160
    hash: 2980891cf37bc931
    anchor: 9272fab8c1d8ace8
  - path: internal/cli/commands_hooks.go
    lines: 161-187
    hash: 2980891cf37bc931
    anchor: 187944f121c61e0d
  - path: internal/cli/commands_hooks.go
    lines: 191-238
    hash: 2980891cf37bc931
    anchor: e717ad0343de4e91
  - path: internal/cli/commands_hooks.go
    lines: 27-40
    hash: 2980891cf37bc931
    anchor: 04a9fc169271ae11
  - path: internal/cli/commands_hooks.go
    lines: 263-345
    hash: 2980891cf37bc931
    anchor: 812ac3138001f378
  - path: internal/cli/commands_hooks.go
    lines: 349-385
    hash: 2980891cf37bc931
    anchor: 42b0aea678432853
  - path: internal/cli/commands_hooks.go
    lines: 306-310
    hash: 2980891cf37bc931
    anchor: 9a609c0e1f78a01a
  - path: internal/cli/commands_hooks.go
    lines: 311-344
    hash: 2980891cf37bc931
    anchor: 00e45e45ae206938
  - path: internal/cli/commands_hooks.go
    lines: 411-439
    hash: 2980891cf37bc931
    anchor: 18ad4442003f3f5c
  - path: internal/cli/commands_hooks.go
    lines: 441-504
    hash: 2980891cf37bc931
    anchor: 3f887f12779a0a63
  - path: internal/cli/commands_hooks.go
    lines: 510-545
    hash: 2980891cf37bc931
    anchor: 76f83b86460f690b
  - path: internal/cli/commands_hooks.go
    lines: 546-591
    hash: 2980891cf37bc931
    anchor: 2c58edfacbca6c98
  - path: internal/cli/commands_hooks.go
    lines: 593-634
    hash: 2980891cf37bc931
    anchor: 0d40b62fcf4d1c76
  - path: internal/cli/commands_hooks.go
    lines: 635-668
    hash: 2980891cf37bc931
    anchor: 16998861b33aa6ee
  - path: internal/cli/commands_hooks.go
    lines: 670-694
    hash: 2980891cf37bc931
    anchor: ce9e04c8ca569610
  - path: internal/cli/commands_hooks.go
    lines: 696-729
    hash: 2980891cf37bc931
    anchor: 36d2f74278437d73
  - path: internal/cli/commands_hooks.go
    lines: 730-755
    hash: 2980891cf37bc931
    anchor: 368ec7914c82c3f7
  - path: internal/cli/commands_hooks.go
    lines: 758-828
    hash: 2980891cf37bc931
    anchor: cf3c178ce2fe68e8
  - path: internal/cli/commands_hooks.go
    lines: 851-858
    hash: 2980891cf37bc931
    anchor: 44e74f8c99e35afd
  - path: internal/cli/commands_workspace.go
    lines: 23-39
    hash: 68b1b9b67634a302
    anchor: 9adee5e4a8ec51c8
  - path: internal/cli/commands_workspace.go
    lines: 41-94
    hash: 68b1b9b67634a302
    anchor: 2d54837465597554
  - path: internal/cli/commands_workspace.go
    lines: 96-127
    hash: 68b1b9b67634a302
    anchor: c7ca0b7dba518910
  - path: internal/cli/commands_workspace.go
    lines: 179-223
    hash: 68b1b9b67634a302
    anchor: d714002db106a3b6
  - path: internal/cli/commands_workspace.go
    lines: 285-346
    hash: 68b1b9b67634a302
    anchor: cc598a39e0ca40d7
  - path: internal/cli/commands_workspace.go
    lines: 354-432
    hash: 68b1b9b67634a302
    anchor: 0b02234917e4f4ff
  - path: internal/cli/commands_skills.go
    lines: 15-81
    hash: 8d00b2b689b1a2d5
    anchor: 21c83f0e3d334b66
  - path: internal/cli/commands_skills.go
    lines: 74-79
    hash: 8d00b2b689b1a2d5
    anchor: 0a7b52f9e087174d
  - path: internal/cli/commands_doctor.go
    lines: 61-67
    hash: dda7f40c5abb7f87
    anchor: 206e1c2f08b19d2a
  - path: internal/cli/commands_doctor.go
    lines: 69-151
    hash: dda7f40c5abb7f87
    anchor: 312a0a46a9958b48
  - path: internal/cli/commands_doctor.go
    lines: 207-276
    hash: dda7f40c5abb7f87
    anchor: 0d45814163784acf
  - path: internal/cli/commands_doctor.go
    lines: 189-197
    hash: dda7f40c5abb7f87
    anchor: 91fb1cc8a6ea440b
  - path: internal/cli/commands_doctor.go
    lines: 198-204
    hash: dda7f40c5abb7f87
    anchor: c1658f1e28f4b585
  - path: internal/cli/cli.go
    lines: 25-35
    hash: 6c514156b8b0affe
    anchor: dba7b9d39ebc235e
  - path: internal/cli/commands_hooks.go
    lines: 275-279
    hash: 2980891cf37bc931
    anchor: 8fa596b7122e2b6f
  - path: internal/cli/commands_hooks.go
    lines: 311-314
    hash: 2980891cf37bc931
    anchor: e56ec5f42b08b9d2
  - path: internal/cli/commands_workspace.go
    lines: 179-184
    hash: 68b1b9b67634a302
    anchor: ae51c67fdda122d9
related:
  - modules/hooks
  - modules/workspace
  - modules/skillinstall
  - modules/cli
  - modules/store
  - cli-commands
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:14:21Z"
scope_state:
  files: 17
  hash: 22284fcaaacc744a
---

## `rwiki hooks`

`cmdHooks` handles the subcommands `install`, `uninstall`, `status`, and
`trigger` (`internal/cli/commands_hooks.go:69-190`). Flags: `--mode` is `lazy`
(default, record changes only) or `auto` (also start a bounded background update
after git changes); `--branches` (default sentinel `"__unset__"`) sets a
comma-separated allowlist of branch names or globs such as
`main,master,release/*` (passing an empty string clears the filter); `--force`
permits installing into a hooks directory inside the work tree
(`core.hooksPath`) and only applies in lazy mode; passing `--mode`,
`--branches`, or `--force` to non-`install` subcommands fails with a usage error
(`internal/cli/commands_hooks.go:42-68`). Installation requires a git repository
— without one it returns `CodeInvalidInput` with a hint that freshness is still
checked on query (`internal/cli/commands_hooks.go:56-59`). Auto mode
additionally requires a `default_executor` in the user config, otherwise
`CodeNoExecutor` (`internal/cli/commands_hooks.go:74-83`). When `--branches` is
explicitly passed, `hooks.ParseBranches` parses it and passes `Branches` and
`SetBranches: true` to `hooks.Install` (`internal/cli/commands_hooks.go:84-95`).
Conflicts installing into a shared or foreign-managed hooks directory map to
`CodeConflict` with hints to use `--force` (lazy) or call `rwiki hook <event>`
from your hook manager (`internal/cli/commands_hooks.go:96-110`).

`trigger` requires an initialized project, local auto-update authorization
(`hooks.AutoUpdateConfigured`, otherwise `CodeInvalidInput`), and a configured
`default_executor` (otherwise `CodeNoExecutor`); it records a `manual-trigger`
event in `hooks.Journal` and, if `autoRunning` is false, spawns a detached
updater with a `500ms` delay (`spawnAutoWithDelay`)
(`internal/cli/commands_hooks.go:119-160`). It returns early with a JSON payload
(`action: "trigger"`, `triggered`, `alreadyRunning`, `event`, `hooks`,
`summary`, `pendingEvents`, `autoRunning`, `autoUpdateConfigured`, `stateDir`,
`events`, `autoHistory`, `logTail`) and a one-line status message
(`internal/cli/commands_hooks.go:161-187`).

The hook mechanism itself lives in `modules/hooks`; the git-hook file layout,
modes, and journal are documented in that entry — this command is only the
entry point. `install`, `uninstall`, and `status` print a summary block: hooks
directory, per-event install state (`installed (lazy|auto)`, `NOT EXECUTABLE`
flag, `other hook content kept`), the `Summarize` line, the count of pending
journal events, and install-mode guidance (`install` only); their JSON output
also includes `branches` (`st.Branches`), `autoRunning`, `autoUpdateConfigured`,
`stateDir`, up to 50 `events`, up to 30 `autoHistory` entries, and `logTail`
(80 lines / 24 KiB) (`internal/cli/commands_hooks.go:191-238`).

Environment of the hook machinery: `RWIKI_HOOK_ACTIVE` prevents recursion,
`RWIKI_HOOK_DISABLE` turns hooks off for one command, `RWIKI_AUTO_DELAY`
overrides the updater's 5 s debounce (`internal/cli/commands_hooks.go:27-40`).

## `rwiki hook <event>` (hook runner)

`cmdHookEvent` is what the installed hook file invokes: `rwiki hook
<event> [--project rel] [--mode m] -- <git args>`
(`internal/cli/commands_hooks.go:263-345`). It is deliberately fast, silent,
and never fails the git operation. `describeEvent` converts the call into a
journal event: `post-checkout` (branch checkouts only, file checkouts skip),
`post-commit` (suppressed while `rebase-merge`/`rebase-apply` exist, since
`post-rewrite` reports those commits), `post-merge` (detail `squash` when
argument is `1`), and `post-rewrite` (`internal/cli/commands_hooks.go:349-385`).
If `hooks.ConfiguredBranches` returns a non-empty allowlist and
`hooks.MatchBranch` rejects `ev.Branch`, the event is dropped before touching
any project journal (`internal/cli/commands_hooks.go:306-310`). Per discovered
project, wiki-only `post-commit` events (`repo.CommitOnlyTouchesWiki`) are
skipped so committing `.rwiki/` updates never loops; otherwise a copy of the
event is tagged with `SourceTree` via `repo.SourceTreeHash` when `Head` is
non-empty and recorded via `hooks.Journal.Record`. Automatic updates are only
spawned when the repository's *local* git config has auto-update configured
(`hooks.AutoUpdateConfigured`) and no updater currently holds the lock — a
committed hook file can therefore never authorize model-quota spending
(`internal/cli/commands_hooks.go:311-344`).

`spawnAuto` delegates to `spawnAutoWithDelay`, which detaches `rwiki hook
auto-update --project <root>` via `hooks.Spawn` in a cleaned environment
(`autoEnviron` strips git location variables and sets `RWIKI_HOOK_ACTIVE=1`)
with an optional `RWIKI_AUTO_DELAY` override when unset
(`internal/cli/commands_hooks.go:411-439`). `augmentEnvPath` (via
`commonUserBinDirs` and `augmentPath`) appends existing user bin directories
(`~/.local/bin`, `~/go/bin`, `~/.bun/bin`, `~/.cargo/bin`, `/opt/homebrew/bin`,
`/usr/local/bin`) to `PATH` so GUI git clients still resolve agent CLIs
(`internal/cli/commands_hooks.go:441-504`). `autoUpdate` requires exactly one
`--project`, verifies project initialization and local-config authorization,
takes the exclusive auto lock (`flock.TryLock`), and prunes any leftover
detached worktrees under `<StateDir>/auto-worktrees` via
`PruneDetachedWorktrees` (`internal/cli/commands_hooks.go:510-545`). It then
coalesces pending events over up to 5 rounds: sleeping the delay, passing the
latest pending event to `runAutoOnce`, and saving each `AutoResult` with
`Journal.SaveAuto`; the loop stops on fatal setup/executor errors
(`res.Error != ""`) or when no newer events arrived (`j.LastSeq() == lastSeen`),
allowing a task-level failure with newer commits to continue into the next
round, and spawns a successor via `spawnAuto` if the last round succeeded
(`res.OK`) and newer events arrived before unlocking
(`internal/cli/commands_hooks.go:546-591`). `runAutoOnce` records trigger
metadata (`TriggerEvent`, `Head`, `Branch`, `Executor`) and passes `triggerEv`
to `runAutoAttempt` — waiting up to 40 × 15 s and retrying on
`generate.ErrRunActive` while backfilling `Head` and `Branch` from the
returned snapshot (`internal/cli/commands_hooks.go:593-634`) — then records
`Run`, `Published`, `Failed`, `Stopped`, `Executor`, `Model`, `FailedTasks`,
and `DurationSeconds`, and on `res.OK` marks the journal via
`Journal.MarkUpdated` using the snapshot `Head` (`snapHead`, falling back to
`res.Head`) (`internal/cli/commands_hooks.go:635-668`).

`runAutoAttempt` extracts trimmed `pinnedHead`/`pinnedBranch` from `triggerEv`,
opens an engine with `openAutoEngineForCommit`, loads `syncCfg`
(`wikisync.LoadEffectiveConfig`) and `forceIDs` (`merge.ForceRegenerateIDs`),
and — when `head` is non-empty and `len(forceIDs) == 0` — skips cleanly with an
empty `auto-update` report if `manifest.json` already tracks a different
existing commit that descends from `head` (`IsAncestor`)
(`internal/cli/commands_hooks.go:670-694`). Otherwise it builds the executor via
`buildExecutor`, checks whether a complete same-language catalog exists in
`observe.NewStore` (configured with portable dir and
`SetPortableAuthoritative(eng.P.Config.SyncEnabled())`), sets actions to
`refresh` + `extend` (adding `create` when `hasSavedCatalog &&
syncCfg.AutoEvolve`), and runs `generate.Run` (`Operation: "auto-update"`) with
`ProgressiveCatalog`, `EvolveCatalog`, `CreateOnlyEvolved: true`, `ForceIDs`,
`PriceOverrides`, and executor `PriceRoute`/`Subscription`
(`internal/cli/commands_hooks.go:696-729`). When `generate.Run` finishes with no
error, zero failures/rejections, and empty `Stopped`, it removes published or
unchanged IDs via `merge.RemoveForceRegenerate` (when `len(forceIDs) > 0`),
refreshes the manifest via `wikisync.RefreshManifest` (when `rep.Published > 0
|| len(forceIDs) > 0`), and calls `wikisync.Push` on a newly opened main engine
when `rep.Published > 0`, `Role == RolePublisher`, `AutoPush` is enabled,
`Mode != ModeLocal`, `hooks.MatchBranch(branch, syncCfg.HookBranches)` matches,
and mode is `ModeGitBranch` or (`ModeInRepo` with `AutoCommitInRepo`); errors
from those three post-run steps are ignored
(`internal/cli/commands_hooks.go:730-755`).

`openAutoEngine` delegates to `openAutoEngineForCommit` with empty pin values.
`openAutoEngineForCommit` pins the temporary detached git worktree to
`pinnedHead` (when non-empty and `CommitExists` succeeds, using `pinnedBranch`
or falling back to `mainProj.Git.Branch`), otherwise current `HEAD`, so branch
switches right after `git merge` cannot hijack an in-flight update. It creates
the worktree under `<StateDir>/auto-worktrees/wt-*/tree` (via
`AddDetachedWorktree`) with `StateDirOverride`, `StoreDirOverride`,
`CacheKeyRoot`, and `BranchOverride` targeting the canonical project —
isolating it from concurrent main-worktree edits or commits that would
otherwise cause `agent_tree_modified` failures — cleaning up the worktree on
return and falling back to `engine.OpenProject(mainProj)` if `HEAD` is unborn or
worktree setup fails (`internal/cli/commands_hooks.go:758-828`). Manual full
runs likewise mark completion through `markRunComplete`, but only when the run
was complete — partial (`--only`, `--max-tasks`), dry-run, failed, or rejected
runs do not (`internal/cli/commands_hooks.go:851-858`).

## `rwiki workspace`

Subcommands are `init`, `add`, `remove`, `status`, and `search`
(`internal/cli/commands_workspace.go:23-39`). `workspace init` flags:
`--depth` (default 2, git-repo scan depth), `--name`, and `--knowledge` (also
create a project at the workspace root for cross-member knowledge)
(`internal/cli/commands_workspace.go:41-94`). Initializing into an existing
workspace fails with `CodeConflict`. With `--knowledge`, `initWorkspaceProject`
creates the root project, declares one module glob per member, and excludes
top-level directories that are not members
(`internal/cli/commands_workspace.go:96-127`). `add`/`remove` save the
workspace file then call `syncRootConfig`, which keeps only the generated
module/exclude declarations of the root project's read policy in step with
membership: adding a member widens its top-level directory, removing the last
member of a directory re-excludes it (`internal/cli/commands_workspace.go:179-223`).
`status` opens every member plus an initialised root project (a member
directory inside another project is reported uninitialised, not that
project) and prints per member: initialized, knowledge counts, stale entries,
dirty file count, or the open error (`internal/cli/commands_workspace.go:285-346`).
`search` takes a query plus flags `--kind`, `--limit` (default 8), `--budget`
(estimated tokens, default 2000, `-1` unlimited), `--member`; it searches every
member knowledge base, ranks hits by BM25 across bases, trims to the limit and
budget (each hit costs its tokens plus 8), and prints each hit with a ready
`rwiki -C <member> read <id>` command; uninitialised members are listed as
skipped (`internal/cli/commands_workspace.go:354-432`).

## `rwiki skills`

`cmdSkills` handles `install`, `uninstall`, `status`
(`internal/cli/commands_skills.go:15-81`). Flags: `--agent` selects targets —
`auto` (default for install/uninstall: shared directory plus detected agents),
`all` (default for status), or a list among `claude, codex, opencode, omp,
cursor, agy, gemini`; `--project` installs into the project's
`.agents/skills` and `.claude/skills` instead of user directories; `--force`
replaces or removes directories RepoWiki did not install or that were edited.
Output lists each target's state (`missing/ok/outdated/foreign/modified`,
detected agents, edit marker). On an operational error, `--json` mode returns
exit code 1 with the error embedded in the output document; plain mode returns
a `CodeConflict` engine error (`internal/cli/commands_skills.go:74-79`).
Target detection and directory layout live in `modules/skillinstall`.

## `rwiki doctor`

`cmdDoctor` collects `check` rows — each with `area`, `status`
(`ok`/`warn`/`fail`/`info`), `detail`, and optional `hint`
(`internal/cli/commands_doctor.go:61-67`). The global checks
(`internal/cli/commands_doctor.go:69-151`):

| area | status | condition |
|---|---|---|
| `rwiki` | info | version, OS/arch, always |
| `git` | ok / warn | `git --version` found / not found |
| `state` | ok / fail | `RWIKI_HOME` (or default) resolves / missing, with "set RWIKI_HOME" hint |
| `config` | ok / info / fail | user config has a default executor / no default (info; names profiles, notes agent sessions need none) / unreadable file |
| `executor` | ok / fail | API executor: fail when model or API key unconfigured; agent executor: fail when the resolved command is missing on PATH |
| `model` | ok / fail | legacy top-level endpoint/model config (fail when empty) |
| `agents` | ok / info | supported agent CLIs found on PATH |
| `skills` | ok / warn | global skill install state; warn on outdated/foreign/modified or missing `agents` skill |

Project-scoped checks (`doctorProject`, `internal/cli/commands_doctor.go:207-276`):

| area | status | condition |
|---|---|---|
| `project` | fail / info / ok | engine cannot open / not initialised (hint `rwiki init`) / open, noting git vs linked worktree and state dir |
| `store` | fail / warn | transaction journal error (hint: inspect `.rwiki/.txn`); warn lists damaged publication records or publications in progress |
| `knowledge` | fail / warn / ok | `verify` errors / stale entries / clean; prints checked/errors/warnings/stale/unknown counts, hint `rwiki verify; rwiki update` |
| `ignore` | info | active ignore sources |
| `run` | info | an active generate/update run description |
| `hooks` | ok / warn / info | hook summary incomplete/not covering, or auto updater last run not ok; info shows `core.hooksPath` |

Output prints each check as `STATUS AREA detail` plus hints for non-ok rows
(`internal/cli/commands_doctor.go:189-197`). **Exit code: 0 when no check has
status `fail`; 1 (`ExitFailure`) otherwise** — `warn` and `info` statuses do
not fail doctor (`internal/cli/commands_doctor.go:198-204`). Exit code values
are defined in `internal/cli/cli.go:25-35` (`ExitOK`=0, `ExitFailure`=1).

## Data flow

```mermaid
flowchart LR
  subgraph hooks
    GIT["git post-commit / post-merge / post-checkout / post-rewrite"] --> HR["rwiki hook <event> (branch filter, skip wiki-only)"]
    HT["rwiki hooks trigger"] --> J["hooks.Journal.Record"]
    HR --> J
    J -->|"local git config: auto enabled"| SA["spawnAuto / spawnAutoWithDelay → detached 'hook auto-update'"]
    SA --> AU["autoUpdate (flock, prune worktrees, coalesce ≤5 rounds)"]
    AU --> RA["runAutoOnce → runAutoAttempt → openAutoEngineForCommit (detached worktree)"]
    RA --> GR["generate.Run (refresh+extend, optional create)"]
    GR --> MU["RefreshManifest + conditional Push + MarkUpdated + SaveAuto"]
  end
  subgraph workspace
    WI["rwiki workspace init/add/remove"] --> W["workspace file + Save()"]
    W --> SRC["syncRootConfig (root project read policy)"]
    WS["rwiki workspace status / search"] --> OM["openMembers → engine.Open per member"]
    OM --> SS["Status / Search per member, merged + budget-trimmed"]
  end
  D["rwiki doctor"] --> DPC["global checks + doctorProject"]
  DPC -->|any fail| EX["exit 1 (ExitFailure)"]
```

## Pitfalls

- The `--mode` argument to `rwiki hook` is advisory only: local git config,
  not the hook file, decides whether quota may be spent
  (`internal/cli/commands_hooks.go:275-279`, `internal/cli/commands_hooks.go:311-314`).
- `workspace add`/`remove` only edit *generated* declarations in the root
  project config; user-authored module/exclude entries are never touched
  (`internal/cli/commands_workspace.go:179-184`).
- Doctor exits 1 on `fail` but not on `warn`; scripts should not conflate
  the two (`internal/cli/commands_doctor.go:198-204`).
- Skills errors in `--json` mode surface inside the JSON document and still
  exit 1; plain mode surfaces them as an engine error instead
  (`internal/cli/commands_skills.go:74-79`).
