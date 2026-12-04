---
schema: 1
id: cli-commands/cli-hooks-workspace-diagnose
kind: interface
title: Hooks, Workspace, Skills & Doctor Commands
summary: Command reference for rwiki hooks (install/uninstall/status plus the hook event runner and detached auto-updater), rwiki workspace (init/add/remove/ status/search), rwiki skills (install/uninstall/status), and rwiki doctor (diagnostic checks and their exit codes). Read it before changing any of these command families or their flags, output shapes, or exit behavior.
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
  - path: internal/cli/commands_hooks.go
    lines: 21-34
    hash: 0e4709ca32af27c2
    anchor: 04a9fc169271ae11
  - path: internal/cli/commands_hooks.go
    lines: 36-136
    hash: 0e4709ca32af27c2
    anchor: f5629a844a15c2a2
  - path: internal/cli/commands_hooks.go
    lines: 161-228
    hash: 0e4709ca32af27c2
    anchor: 978a762f06d941ec
  - path: internal/cli/commands_hooks.go
    lines: 232-268
    hash: 0e4709ca32af27c2
    anchor: 42b0aea678432853
  - path: internal/cli/commands_hooks.go
    lines: 294-314
    hash: 0e4709ca32af27c2
    anchor: 776f6fe975cb821a
  - path: internal/cli/commands_hooks.go
    lines: 320-388
    hash: 0e4709ca32af27c2
    anchor: 3cc2e92e9d21a377
  - path: internal/cli/commands_hooks.go
    lines: 390-451
    hash: 0e4709ca32af27c2
    anchor: 87d6e43fab260aea
  - path: internal/cli/commands_workspace.go
    lines: 23-94
    hash: 68b1b9b67634a302
    anchor: 58bed2f42b45e689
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
  - path: internal/cli/commands_doctor.go
    lines: 61-109
    hash: dda7f40c5abb7f87
    anchor: 0b948bf59d42c67e
  - path: internal/cli/commands_doctor.go
    lines: 153-205
    hash: dda7f40c5abb7f87
    anchor: 3ab2f4b91748a9e4
  - path: internal/cli/commands_doctor.go
    lines: 207-276
    hash: dda7f40c5abb7f87
    anchor: 0d45814163784acf
  - path: internal/cli/cli.go
    lines: 25-35
    hash: 70779f9d6eb6431e
    anchor: dba7b9d39ebc235e
  - path: internal/cli/commands_hooks.go
    lines: 49-52
    hash: 0e4709ca32af27c2
    anchor: 0e3a15fcc4176385
  - path: internal/cli/commands_hooks.go
    lines: 66-75
    hash: 0e4709ca32af27c2
    anchor: e31aafe921bbf8ba
  - path: internal/cli/commands_hooks.go
    lines: 77-91
    hash: 0e4709ca32af27c2
    anchor: ac672cf5f4f232b6
  - path: internal/cli/commands_hooks.go
    lines: 103-135
    hash: 0e4709ca32af27c2
    anchor: f42cf98d70c56f41
  - path: internal/cli/commands_hooks.go
    lines: 204-227
    hash: 0e4709ca32af27c2
    anchor: ab84f2a3357c9942
  - path: internal/cli/commands_hooks.go
    lines: 474-481
    hash: 0e4709ca32af27c2
    anchor: 44e74f8c99e35afd
  - path: internal/cli/commands_workspace.go
    lines: 23-39
    hash: 68b1b9b67634a302
    anchor: 9adee5e4a8ec51c8
  - path: internal/cli/commands_workspace.go
    lines: 41-94
    hash: 68b1b9b67634a302
    anchor: 2d54837465597554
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
    lines: 189-197
    hash: dda7f40c5abb7f87
    anchor: 91fb1cc8a6ea440b
  - path: internal/cli/commands_doctor.go
    lines: 198-204
    hash: dda7f40c5abb7f87
    anchor: c1658f1e28f4b585
  - path: internal/cli/commands_hooks.go
    lines: 173-177
    hash: 0e4709ca32af27c2
    anchor: 8fa596b7122e2b6f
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
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:00:08Z"
scope_state:
  files: 14
  hash: 2ae7eb21f242c887
---

## `rwiki hooks`

`cmdHooks` handles the subcommands `install`, `uninstall`, and `status`
(`internal/cli/commands_hooks.go:36-136`). Flags: `--mode` is `lazy` (default,
record changes only) or `auto` (also start a bounded background update after
git changes); `--force` permits installing into a hooks directory inside the
work tree (`core.hooksPath`) and only applies in lazy mode. Installation
requires a git repository — without one it returns `CodeInvalidInput` with a
hint that freshness is still checked on query (`internal/cli/commands_hooks.go:49-52`).
Auto mode additionally requires a `default_executor` in the user config,
otherwise `CodeNoExecutor` (`internal/cli/commands_hooks.go:66-75`). Conflicts
installing into a shared or foreign-managed hooks directory map to
`CodeConflict` with hints to use `--force` (lazy) or call `rwiki hook <event>`
from your hook manager (`internal/cli/commands_hooks.go:77-91`).

The hook mechanism itself lives in `modules/hooks`; the git-hook file layout,
modes, and journal are documented in that entry — this command is only the
entry point. All three subcommands print a summary block: hooks directory,
per-event install state (`installed (lazy|auto)`, `NOT EXECUTABLE` flag,
`other hook content kept`), the `Summarize` line, and the count of pending
journal events (`internal/cli/commands_hooks.go:103-135`).

Environment of the hook machinery: `RWIKI_HOOK_ACTIVE` prevents recursion,
`RWIKI_HOOK_DISABLE` turns hooks off for one command, `RWIKI_AUTO_DELAY`
overrides the updater's 5 s debounce (`internal/cli/commands_hooks.go:21-34`).

## `rwiki hook <event>` (hook runner)

`cmdHookEvent` is what the installed hook file invokes: `rwiki hook
<event> [--project rel] [--mode m] -- <git args>`
(`internal/cli/commands_hooks.go:161-228`). It is deliberately fast, silent,
and never fails the git operation. `describeEvent` converts the call into a
journal event: `post-checkout` (branch checkouts only, file checkouts skip),
`post-commit` (suppressed while `rebase-merge`/`rebase-apply` exist, since
`post-rewrite` reports those commits), `post-merge` (detail `squash` when
argument is `1`), and `post-rewrite` (`internal/cli/commands_hooks.go:232-268`).
Events are recorded per discovered project via the journal
(`hooks.Journal.Record`). Automatic updates are only spawned when the
repository's *local* git config has auto-update configured
(`hooks.AutoUpdateConfigured`) and no updater currently holds the lock — a
committed hook file can therefore never authorize model-quota spending
(`internal/cli/commands_hooks.go:204-227`).

`spawnAuto` detaches `rwiki hook auto-update --project <root>` in a clean
environment (git location variables stripped, `RWIKI_HOOK_ACTIVE=1`)
(`internal/cli/commands_hooks.go:294-314`). `autoUpdate` requires exactly one
project, re-checks the local-config authorization, takes the auto lock, then
coalesces: sleep the delay, drain pending events with up to 5 rounds of
`runAutoOnce`, and spawn a successor if events arrived while holding the lock
(`internal/cli/commands_hooks.go:320-388`). `runAutoOnce` runs
`generate.Run` with actions `refresh` + `extend`, waits up to 40 × 15 s for a
concurrent manual run, and on success marks the journal via
`Journal.MarkUpdated` (`internal/cli/commands_hooks.go:390-451`). Manual full
runs likewise mark completion through `markRunComplete`, but only when the
run was complete — partial (`--only`, `--max-tasks`), dry-run, failed, or
rejected runs do not (`internal/cli/commands_hooks.go:474-481`).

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
    GIT["git post-commit / post-merge / post-checkout / post-rewrite"] --> HR["rwiki hook <event>"]
    HR --> J["hooks.Journal.Record"]
    J -->|"local git config: auto enabled"| SA["spawnAuto → detached 'hook auto-update'"]
    SA --> AU["autoUpdate (flock, 5s coalesce, ≤5 rounds)"]
    AU --> GR["generate.Run (refresh+extend)"]
    GR --> MU["Journal.MarkUpdated"]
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
  (`internal/cli/commands_hooks.go:173-177`, `:204-207`).
- `workspace add`/`remove` only edit *generated* declarations in the root
  project config; user-authored module/exclude entries are never touched
  (`internal/cli/commands_workspace.go:179-184`).
- Doctor exits 1 on `fail` but not on `warn`; scripts should not conflate
  the two (`internal/cli/commands_doctor.go:198-204`).
- Skills errors in `--json` mode surface inside the JSON document and still
  exit 1; plain mode surfaces them as an engine error instead
  (`internal/cli/commands_skills.go:74-79`).
