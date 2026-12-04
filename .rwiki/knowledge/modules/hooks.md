---
schema: 1
id: modules/hooks
kind: module
title: internal/hooks — git hook blocks and the event journal
summary: Installs and inspects RepoWiki's marked block in git hooks, and keeps the per-work-tree event journal hooks write plus the auto-updater's state. Read it before changing hook installation, journal compaction, or auto mode.
tags:
  - hooks
  - git
  - journal
  - auto-update
  - flock
scope:
  - internal/hooks/**
sources:
  - path: internal/generate/run.go
    lines: 1000-1145
    hash: d9b26118622c164d
    anchor: 475b3850ab66f255
  - path: internal/hooks/hooks.go
    lines: 1-8
    hash: c0e79ca8b714eac3
    anchor: 5ccd02c543318ec3
  - path: internal/hooks/hooks.go
    lines: 27-29
    hash: c0e79ca8b714eac3
    anchor: 86cf4eda30e1c6b4
  - path: internal/hooks/hooks.go
    lines: 31-37
    hash: c0e79ca8b714eac3
    anchor: 1f024990dc213a8b
  - path: internal/hooks/hooks.go
    lines: 39-42
    hash: c0e79ca8b714eac3
    anchor: e879ddcd918a6754
  - path: internal/hooks/hooks.go
    lines: 124-156
    hash: c0e79ca8b714eac3
    anchor: 4c464256f6681572
  - path: internal/hooks/hooks.go
    lines: 129-149
    hash: c0e79ca8b714eac3
    anchor: a2cfa415f8857897
  - path: internal/hooks/hooks.go
    lines: 89-101
    hash: c0e79ca8b714eac3
    anchor: 0ac05670aca3318e
  - path: internal/hooks/hooks.go
    lines: 104-111
    hash: c0e79ca8b714eac3
    anchor: dfccfce99c773d83
  - path: internal/hooks/hooks.go
    lines: 114-121
    hash: c0e79ca8b714eac3
    anchor: b8546b6bc0faf3dd
  - path: internal/hooks/hooks.go
    lines: 56-61
    hash: c0e79ca8b714eac3
    anchor: b3d85bece9762df0
  - path: internal/hooks/hooks.go
    lines: 158-186
    hash: c0e79ca8b714eac3
    anchor: 1499a85a0ff432e0
  - path: internal/hooks/hooks.go
    lines: 297-299
    hash: c0e79ca8b714eac3
    anchor: f1672a2c4d46ac72
  - path: internal/hooks/hooks.go
    lines: 334-336
    hash: c0e79ca8b714eac3
    anchor: 5e58d06a11e3f99b
  - path: internal/hooks/hooks.go
    lines: 237-243
    hash: c0e79ca8b714eac3
    anchor: ad921ebd53908b86
  - path: internal/cli/commands_hooks.go
    lines: 321-339
    hash: 0e4709ca32af27c2
    anchor: 7056cd667c397d13
  - path: internal/hooks/hooks.go
    lines: 224-301
    hash: c0e79ca8b714eac3
    anchor: 2eb598c8e5520113
  - path: internal/hooks/hooks.go
    lines: 225-227
    hash: c0e79ca8b714eac3
    anchor: 76955549e9d80f53
  - path: internal/hooks/hooks.go
    lines: 232-236
    hash: c0e79ca8b714eac3
    anchor: 738f7085fab523a8
  - path: internal/cli/commands_hooks.go
    lines: 81-91
    hash: 0e4709ca32af27c2
    anchor: 5254e8c62575f7dc
  - path: internal/hooks/hooks.go
    lines: 244-250
    hash: c0e79ca8b714eac3
    anchor: c8fb9af4b4f0dad2
  - path: internal/hooks/hooks.go
    lines: 247-248
    hash: c0e79ca8b714eac3
    anchor: a56c9ec59733e5bd
  - path: internal/hooks/hooks.go
    lines: 268-287
    hash: c0e79ca8b714eac3
    anchor: 7eab382ea01e3392
  - path: internal/hooks/hooks.go
    lines: 288-295
    hash: c0e79ca8b714eac3
    anchor: 1d2f0ac438785191
  - path: internal/hooks/hooks.go
    lines: 306-338
    hash: c0e79ca8b714eac3
    anchor: e525e154270e8ef2
  - path: internal/hooks/hooks.go
    lines: 399-422
    hash: c0e79ca8b714eac3
    anchor: 4c1e256d983c5991
  - path: internal/hooks/journal.go
    lines: 52-56
    hash: 3d8265de469fe3b2
    anchor: 5491e2cfd8fc4d15
  - path: internal/hooks/journal.go
    lines: 58-65
    hash: 3d8265de469fe3b2
    anchor: 98a05e96caaaf89d
  - path: internal/hooks/journal.go
    lines: 241-245
    hash: 3d8265de469fe3b2
    anchor: e1dd376b263a825b
  - path: internal/hooks/journal.go
    lines: 73-122
    hash: 3d8265de469fe3b2
    anchor: 43119ba6678d358a
  - path: internal/hooks/journal.go
    lines: 69-71
    hash: 3d8265de469fe3b2
    anchor: 7d20e61c7f0db34b
  - path: internal/hooks/journal.go
    lines: 89-94
    hash: 3d8265de469fe3b2
    anchor: 2d8391546f5e3803
  - path: internal/hooks/journal.go
    lines: 95-98
    hash: 3d8265de469fe3b2
    anchor: ebb1c4fd96ae747c
  - path: internal/hooks/journal.go
    lines: 106-120
    hash: 3d8265de469fe3b2
    anchor: b07f42f4e5913a2a
  - path: internal/hooks/journal.go
    lines: 124-138
    hash: 3d8265de469fe3b2
    anchor: c95ef520215857c4
  - path: internal/hooks/journal.go
    lines: 140-159
    hash: 3d8265de469fe3b2
    anchor: 6fc12ede1a18a9c7
  - path: internal/hooks/journal.go
    lines: 170-188
    hash: 3d8265de469fe3b2
    anchor: aa5630b1c36a84d3
  - path: internal/hooks/journal.go
    lines: 206-222
    hash: 3d8265de469fe3b2
    anchor: 4449306e9efcf2d7
  - path: internal/hooks/journal.go
    lines: 260-284
    hash: 3d8265de469fe3b2
    anchor: 13c64e013d56e95d
  - path: internal/hooks/journal.go
    lines: 286-341
    hash: 3d8265de469fe3b2
    anchor: cc422a4c25f316f9
  - path: internal/hooks/hooks.go
    lines: 343-357
    hash: c0e79ca8b714eac3
    anchor: ef26566547b00f00
  - path: internal/hooks/hooks.go
    lines: 440-458
    hash: c0e79ca8b714eac3
    anchor: 56b720952a93e4b9
  - path: internal/cli/commands_hooks.go
    lines: 37-137
    hash: 0e4709ca32af27c2
    anchor: 852aea94b15a6f1f
  - path: internal/cli/commands_hooks.go
    lines: 23-33
    hash: 0e4709ca32af27c2
    anchor: 2b911d477bca08e9
  - path: internal/cli/commands_hooks.go
    lines: 162-216
    hash: 0e4709ca32af27c2
    anchor: 33ecc986ffd8a9cb
  - path: internal/cli/commands_hooks.go
    lines: 320-452
    hash: 0e4709ca32af27c2
    anchor: 0433df5050423e51
  - path: internal/hooks/hooks.go
    lines: 359-372
    hash: c0e79ca8b714eac3
    anchor: a19ff7b0f3a3d529
related:
  - modules/gitx
  - modules/cli
basis: source
managed: true
origin:
  by: agent:neon
  commit: 529e8dfee99b08ed41467e4c360eb02cc965cf0b
  at: "2026-12-03T06:37:54Z"
scope_state:
  files: 5
  hash: c2d46f3af0ac7566
---

## Responsibility

`internal/hooks` manages RepoWiki's git hook blocks and the advisory event
journal they write. Hooks are triggers, not the source of truth: freshness is
computed from file contents at query time, so a hook that never ran is still
detected. A hook only records that something happened and, in auto mode,
starts a detached bounded update (`internal/hooks/hooks.go:1-8`).

## Hook files

`Events` is the fixed set of hooks RepoWiki installs: `post-commit`,
`post-merge`, `post-checkout`, `post-rewrite`
(`internal/hooks/hooks.go:27-29`). All run after the operation completed and
cannot abort it. Modes are `lazy` (record only) and `auto` (also start a
detached `rwiki update`) (`internal/hooks/hooks.go:31-37`).

The block is delimited by `# >>> rwiki >>>` and `# <<< rwiki <<<`
(`internal/hooks/hooks.go:39-42`). `Inspect` reads each event's file, detects
the block, parses its mode and projects, and records whether the file has
other content and whether git would execute it
(`internal/hooks/hooks.go:124-156`). It also computes `InWorkTree`
(the hooks dir is inside the work tree but not inside `.git`) and reads the
repository's local git config: a block whose recorded mode is `auto` reports
`lazy` unless the local config authorises auto
(`internal/hooks/hooks.go:129-149`).

`State.Mode()` returns the common mode, `"mixed"` when hooks disagree, `""`
when none is installed (`internal/hooks/hooks.go:89-101`). `Complete()`
requires every event installed and executable
(`internal/hooks/hooks.go:104-111`); `Covers(rel)` requires some installed
hook to list the project (`internal/hooks/hooks.go:114-121`).

## Auto-update authorization

Whether an auto update may spend model quota is decided by
`rwiki.autoupdate` in the repository's **local** git config, never by the
hook file: local config is not committed, so repository content cannot turn
auto updates on, and a user-wide setting cannot enable them everywhere
(`internal/hooks/hooks.go:56-61`, `internal/hooks/hooks.go:158-186`). `Install`
records `auto` (or unsets it for `lazy`) after writing the blocks
(`internal/hooks/hooks.go:297-299`), and `Uninstall` clears it
(`internal/hooks/hooks.go:334-336`). A shared hooks directory is therefore not
enough for auto mode: `Install` refuses `auto` unless the hooks dir is the
repository's own `.git/hooks`, even with `--force`
(`internal/hooks/hooks.go:237-243`), and the hidden `hook auto-update`
command re-checks the local config before running
(`internal/cli/commands_hooks.go:321-339`).

## Installation rules

`Install` (`internal/hooks/hooks.go:224-301`) enforces several safety rules:

1. Unknown mode is an error naming the two valid modes
   (`internal/hooks/hooks.go:225-227`).
2. A hooks dir inside the work tree (shared through version control or owned
   by a hook manager) is refused unless `--force`
   (`internal/hooks/hooks.go:232-236`).
3. Auto mode is refused unless the dir is the repository's own hooks dir
   (`internal/hooks/hooks.go:237-243`); the CLI turns both refusals into
   `conflict` errors with hints (`internal/cli/commands_hooks.go:81-91`).
4. Every file is checked before any is changed, so a refusal leaves no partial
   installation (`internal/hooks/hooks.go:244-250`).
5. A non-shell existing hook is refused with the exact `rwiki hook ...` line
   to add by hand (`internal/hooks/hooks.go:247-248`).
6. The block goes right after the interpreter line, so an `exit`/`exec` later
   in the file cannot skip it; a shebang-plus-comments file keeps its text and
   gains a `#!/bin/sh` line (`internal/hooks/hooks.go:268-287`).
7. Files are written through `atomicfs` and then `chmod 0755`, because
   atomicfs honours the mode for new files only
   (`internal/hooks/hooks.go:288-295`).

`Uninstall` removes only the block. A file left with nothing but interpreter
lines is deleted; anything the user wrote, comments included, is kept and
rewritten with its original permissions (`internal/hooks/hooks.go:306-338`);
`hasUserText` draws that line, unlike `hasContent`, which ignores comments
(`internal/hooks/hooks.go:399-422`).

## Event journal

`Journal{Dir}` lives in the project's local state directory, never in the
repository, and is advisory (`internal/hooks/journal.go:52-56`). Files:
`events.jsonl`, `updated.json`, `auto.json` plus lock and log paths
(`internal/hooks/journal.go:58-65`, `internal/hooks/journal.go:241-245`).

`Record` (`internal/hooks/journal.go:73-122`):
- takes an flock with a 3-second timeout (`internal/hooks/journal.go:69-71`);
- de-duplicates an event identical to the last one (same kind, head, previous
  head and detail), which happens when several hooks fire for one operation
  or an operation is retried (`internal/hooks/journal.go:89-94`);
- assigns `Seq` from the last event, or from the last mark when the journal is
  empty (`internal/hooks/journal.go:95-98`);
- appends one JSON line and compacts when the file exceeds 256 KiB
  (`internal/hooks/journal.go:106-120`).

`compact` keeps the newest 500 events but never drops an event no update has
covered (`start` walks back while `events[start-1].Seq > mark`)
(`internal/hooks/journal.go:124-138`). `read` skips torn or foreign lines
(`internal/hooks/journal.go:140-159`).

`Pending` returns events after the last mark (`internal/hooks/journal.go:170-188`).
`MarkUpdated` only moves forward: a slow run finishing after a newer one
cannot hide events (`internal/hooks/journal.go:206-222`).

`Spawn` starts the detached updater in its own session (Unix `Setsid`, Windows
new process group plus detached flag in `detach_unix.go`/`detach_windows.go`),
with output appended to `auto.log`, and rotates the log when it exceeds 1 MiB
(`internal/hooks/journal.go:260-284`).

`Summarize` and `Summary.Line` produce the one-line hook status shown by
`rwiki status`, including incomplete/not-covering hints and the last auto
result (`internal/hooks/journal.go:286-341`).

## Hook block snippet

`renderBlock` generates a shell snippet that must work under `set -e`, never
read the hook's stdin, never print and never fail
(`internal/hooks/hooks.go:343-357`). It guards on `RWIKI_HOOK_ACTIVE` to
prevent recursion, falls back to `rwiki` on PATH when the recorded binary is
gone, and ends with `|| :`. `Binary()` prefers the `rwiki` found on PATH
when it is the same file as the running executable, since that path survives
package-manager upgrades (`internal/hooks/hooks.go:440-458`).

## How it is used

`cli.cmdHooks` maps install/uninstall/status onto this package, resolves the
project-relative root, requires a configured default executor
(`cfg.EffectiveDefault()`) for auto mode, and translates
`ErrForeignHook`/`ErrSharedHooksDir`/`ErrAutoSharedHooksDir` into `conflict`
errors (`internal/cli/commands_hooks.go:37-137`). The hidden `hook` command
honours `RWIKI_HOOK_DISABLE`, records events and, for auto mode, spawns the
updater; the `--mode` argument embedded in a hook file is advisory and the
local git config decides (`internal/cli/commands_hooks.go:23-33`,
`internal/cli/commands_hooks.go:162-216`). Child processes get git's location
variables stripped so the updater resolves the right work tree. Auto updates
coalesce bursts with a delay (5s default, overridable by `RWIKI_AUTO_DELAY`),
run at most five rounds, and record the result. Auto releases its lock on
error and marks pending events covered only on success
(`internal/cli/commands_hooks.go:320-452`).

## Pitfalls

- The installed snippet must remain POSIX-shell safe; it is appended to
  arbitrary hooks that may run under `sh` with `set -e`.
- Never delete a hook file that has user text: `Uninstall` deletes only when
  `hasUserText(rest)` is false, which keeps comments too.
- Auto mode is per repository: a hook file or hook-manager config that asks for
  `auto` is ignored unless the repo-local `rwiki.autoupdate` says `auto`.
  Git config and the effective hook path affect the change fingerprint. This
  is not a sandbox. Sibling-publication exemptions match the expected
  knowledge file's raw bytes and mode (`internal/generate/run.go`).
- Journal compaction must keep uncovered events; a naive truncate loses the
  pending signal and auto updates stop firing.
- `parseBlock` reads the mode and quoted projects back out of the rendered
  shell text (`internal/hooks/hooks.go:359-372`); changing the snippet format
  requires changing both sides, or `Inspect` silently reports the wrong
  projects.

## Change checklist

1. Adding an event requires adding it to `Events` and to `describeEvent` in
   `internal/cli/commands_hooks.go`.
2. Keep `renderBlock` and `parseBlock` in sync; test round-trip in
   `internal/hooks` tests.
3. Auto mode must stay restricted to the repository's own hooks dir, must write
   and clear `rwiki.autoupdate`, and must never run without a configured
   executor.
