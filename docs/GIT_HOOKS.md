# Git hooks

Hooks are a trigger, not the source of truth. Freshness is computed from file
contents on every query (see `docs/INCREMENTAL_UPDATE.md`), so a hook that
never ran, a change made without git, or a clone where hooks were not
installed still produces correct freshness. Hooks only make updates timely:
lazy mode journals that something happened; auto mode can start a bounded
update in the background after git operations.

Install, inspect and remove with `rwiki hooks install|uninstall|status`;
the CLI contract is in `docs/CLI.md`.

## Events

Four hooks, all run after the operation completed, so they cannot abort it
(`hooks.Events`, `internal/hooks/hooks.go`):

| Event | When git runs it | What RepoWiki records |
|---|---|---|
| `post-commit` | after a commit | new HEAD and branch |
| `post-merge` | after a merge or pull | new HEAD, `detail: squash` for a squash merge |
| `post-checkout` | after a branch switch | previous and new HEAD (file checkouts are ignored) |
| `post-rewrite` | after `commit --amend`, rebase | new HEAD, `detail: amend` or `rebase` |

No-op invocations are dropped before journalling
(`describeEvent`, `internal/cli/commands_hooks.go`): a file checkout
(`post-checkout` with flag `0` or identical heads), a `post-commit` fired
inside an in-progress rebase (`rebase-merge`/`rebase-apply` exists — the
rebase is reported once by `post-rewrite`), and unknown events. The recording
path has a 10 s budget; anything it cannot record is lost, and freshness
does not depend on it.

## The installed block

`Install` writes a marked block (`renderBlock`,
`internal/hooks/hooks.go`):

```sh
# >>> rwiki >>>
# Added by 'rwiki hooks install'; 'rwiki hooks uninstall' removes it.
# Records the change for RepoWiki and returns at once; it never blocks git.
if [ -z "${RWIKI_HOOK_ACTIVE:-}" ]; then
  rw='/usr/local/bin/rwiki'
  [ -x "$rw" ] || rw=$(command -v rwiki 2>/dev/null) || rw=
  if [ -n "$rw" ]; then RWIKI_HOOK_ACTIVE=1 "$rw" hook post-commit --mode lazy --project '.' -- "$@" </dev/null >/dev/null 2>&1 || :; fi
fi
# <<< rwiki <<<
```

Properties, each deliberate:

- It works under `set -e`, never prints, never reads the hook's stdin
  (another part of the file may need it), and ignores its own exit status
  (`|| :`), so it cannot break a commit.
- It runs the absolute executable path recorded at install
  (`hooks.Binary()`: the `rwiki` on PATH when it is this executable, else
  the running executable) and falls back to `command -v rwiki`, skipping
  silently when neither exists.
- The block's markers are the only thing `uninstall` removes;
  `parseBlock` reads back mode and projects for `status`.
- Every event's file carries the project roots (relative to the work-tree top,
  `"."` at the top). Installing from another project in the same repository
  merges the project list (sorted), so one hook set serves several projects.

### Insertion and preservation

`Install` (`internal/hooks/hooks.go`) treats each hook file:

- missing, or holding only whitespace → write `#!/bin/sh` followed by the
  block;
- existing shell script without a RepoWiki block → insert the block right
  after the first line (the interpreter line), so a later `exit`/`exec` cannot
  skip it;
- comment-only content without a shell interpreter line (a shebang and
  comments, no commands) → keep every existing byte and add a `#!/bin/sh`
  line ahead of it, then the block;
- existing block → replace only the block, keeping everything else and its
  position.

Files are written atomically and made executable (`0755`). The file's own
content is preserved byte for byte: a user's `post-commit` keeps its commands
and comments before or after the block, and uninstall restores the exact
remaining text. A pre-existing comment-only hook (`#!/bin/sh` plus a comment)
survives install and uninstall unchanged; only a file holding nothing but
shell interpreter lines is ever deleted (`hasUserText`,
`internal/hooks/hooks.go`).

### Foreign hooks

An existing non-empty hook file whose first line is not a POSIX shell
interpreter (`sh`, `bash`, `dash`, `zsh`, `ksh`, `ash`, optionally via `env`)
is refused with `conflict` (exit 1) and a message showing the exact line to
add manually; no file is changed. Every hook is checked before any is
written, so a refusal leaves no partial installation. This protects Python,
Node, Perl and binary hooks that RepoWiki cannot safely edit. Verified with a
`#!/usr/bin/env python3` hook: no hook file was created or modified and the
message printed the manual command.

## `core.hooksPath` and work trees

`Inspect` asks git for the hooks directory (`git rev-parse --git-path hooks`,
`gitx.HooksDir`), so `core.hooksPath` and linked worktrees are honoured.

- A hooks directory **inside the work tree** (typically a committed
  `.githooks/` or a hook manager's directory) is refused without `--force`,
  because it is shared through version control or owned by another tool:
  `the hooks directory is inside the work tree (...): it is shared through
  version control or managed by a hook tool`.
- With `--force`, the lazy block may be added there.
- **Auto mode is allowed only in the repository's own hooks directory**
  (`$GIT_COMMON_DIR/hooks`, the default `git rev-parse --git-path hooks`
  result when `core.hooksPath` is unset). Any other directory — a `--force`
  one inside the work tree or a global/user-level `core.hooksPath` outside it
  — is shared with other repositories, so installing auto there is refused
  even with `--force`: `auto mode is allowed only in the repository's own
  hooks directory (...)`. Verified for a `.githooks` directory, a shared
  directory outside the work tree and a user-level hooks directory.
- In a linked worktree, `--git-path hooks` resolves to the repository's common
  hooks directory (`<main>/.git/hooks`), so installing from any worktree
  installs for the whole repository and counts as the repository's own
  directory. The block records the project root relative to that worktree's
  top; install from another worktree adds its project to the same block.
  Verified: `hooks status` in a linked worktree reports the common directory.

## Recursion and off switch

- `RWIKI_HOOK_ACTIVE` is set for everything a hook starts (the block and
  the detached updater). The block does nothing when it is already set, so a
  `git commit` performed by an auto update cannot trigger itself.
- `RWIKI_HOOK_DISABLE` turns recording off for one command
  (`RWIKI_HOOK_DISABLE=1 git rebase ...`): `cmdHookEvent` returns
  immediately after checking it, before any journalling or spawning.
- `RWIKI_AUTO_DELAY` overrides the auto updater's debounce delay (a Go
  duration; default 5 s, used by tests and impatient users).

## Journal

The journal is per work tree, in the state directory (`$RWIKI_HOME/worktrees/
<name>-<hash>/`), never in the repository (`internal/hooks/journal.go`):

| File | Content |
|---|---|
| `events.jsonl` | one JSON event per line: `seq`, `time`, `event`, `head`, `prev`, `branch`, `detail` |
| `events.lock` | short flock taken while appending |
| `updated.json` | last mark covered by a complete update: `seq`, `head`, `time`, `by` (`update`, `generate`, `auto`) |
| `auto.json` | last automatic update result: ok, run, published, failed, stopped, error |
| `auto.lock` | held by the running automatic updater |
| `auto.log` | detached updater output |

- **Dedupe:** a record identical to the last one (same hook event, head,
  previous head and detail) is not appended, so retries and a hook firing
  twice for the same result leave one line. The count is journal *hook
  events*, not distinct Git operations: one operation can fire different
  hooks (an amend produces both `post-commit` and `post-rewrite`), and each
  distinct event is recorded. Verified: invoking the recorded hook twice
  left one journal line, while `git commit --amend` added a `post-commit` and
  a `post-rewrite` line.
- **Sequence:** `seq` continues from the last event or from the last mark; it
  is the measure of "what has been covered".
- **Pending** = events with `seq` greater than the mark. `status` shows
  `recorded changes since the last update: N`.
- **Compaction:** past 256 KB the journal keeps uncovered events plus the
  newest 500 lines, so covered history is dropped but nothing still pending
  is.
- Torn or foreign lines are skipped; a corrupt journal cannot break git.

`MarkUpdated` only moves forward, so a slow run finishing after a newer one
cannot hide events. Manual complete runs mark the journal
(`markRunComplete`): partial runs (`--only`, `--max-tasks`), dry runs, runs
with failures or `stopped` do not.

## Lazy mode versus auto mode

Both modes install the same block; the mode string is recorded in it and read
by `status`.

**Lazy** records events only. After a commit/merge/checkout/rebase, agents
that need current knowledge run `rwiki update` (or read and resubmit
entries). `status` shows the pending count and the last event.

**Auto** additionally starts `rwiki hook auto-update --project <root>` as a
detached process after recording an event. `hooks install --mode auto` refuses
to install when the user has no default executor (`no_executor` with a hint
naming the configuration file), because every update would spend quota, and
refuses any hooks directory that is not the repository's own (see
`core.hooksPath` above).

The authoritative mode is **not** the string in the hook block. It lives
outside the work tree, in the repository-local git configuration:

```
git config --local rwiki.autoupdate auto
```

`hooks install` writes that key for auto mode and clears it for lazy mode;
`hooks uninstall` clears it. Local git config is never committed, so a hook
file, a hook manager or a cloned repository cannot start auto updates: the
runtime hook (`cmdHookEvent`) ignores the `--mode` argument it receives and
consults `hooks.AutoUpdateConfigured`; the hidden `hook auto-update` entry
point re-checks the same key before doing any work. Installing the block took
auto updates only on machines where the user ran `rwiki hooks install --mode auto`,
and `rwiki hooks status` reports the effective mode. An auto block installed by an
older version (whose local config is absent) behaves as lazy until
`rwiki hooks install --mode auto` is run again.

`spawnAuto` (`internal/cli/commands_hooks.go`) starts the current
binary in its own session with `RWIKI_HOOK_ACTIVE=1`, working directory at
the project root, stdout and stderr appended to `auto.log` (removed first if
larger than 1 MB); the process is released immediately, so git returns. On
Unix the child gets `setsid` (no controlling terminal); on Windows it is
created with `CREATE_NEW_PROCESS_GROUP | DETACHED_PROCESS` and no console
(`internal/hooks/detach_*.go`, `internal/hooks/journal.go`). Git
exports location variables (`GIT_DIR`, `GIT_INDEX_FILE`, `GIT_PREFIX`, ...)
to hooks; `spawnAuto` removes them with `gitx.StripLocation`, so the updater
resolves the repository from its working directory exactly like a shell
would, and the top-level `.gitignore` applies.

The detached updater (`autoUpdate`, `internal/cli/commands_hooks.go`):

1. Takes `auto.lock`; if another updater holds it, exits silently — that
   updater will see the new event.
2. Waits `defaultAutoDelay` (5 s) so a burst of git operations coalesces.
3. Runs at most five rounds: read pending events; if none, stop; remember the
   newest `seq`; run one bounded update (`Actions: refresh + extend`, the user
   configuration's default executor, budget and concurrency); save `auto.json`
   and print one line; stop if the update failed or no newer event arrived.
4. If it held the lock while a newer event arrived and started no updater, it
   spawns another.

The update waits rather than skips when a manual run is active: `generate.Run`
returns `ErrRunActive`, and the auto updater retries every 15 s up to 40
times. On success it marks the journal covered with `by: "auto"`. Its output
in `auto.log` is one line per round:

```
auto update: ok=true published=2 failed=0 stopped="" error=""
```

`status` and `hooks status` show the last auto outcome, and a failed auto
update is called out (`last auto update ... FAILED: ...`). A scratch
`git commit` cycle with a recorded hook produced exactly one pending event
and did not require a model.

## Uninstall semantics

`Uninstall` (`internal/hooks/hooks.go`) removes only the marked block
from every hook file it finds it in, and clears the local `rwiki.autoupdate`
key:

- remaining content holds anything other than shell interpreter lines —
  including comments — → the file is rewritten with that content and its
  previous mode;
- remaining content is only blank lines and `#!/bin/sh` interpreter lines →
  the file is deleted.

Verified: a user hook `#!/bin/sh` + `echo user-hook-ran` kept its echo line
after uninstall, and a pre-existing comment-only `#!/bin/sh` + comment hook
came back byte for byte; the other three hooks, which only held RepoWiki's
block, were deleted. Uninstall does not touch files without a RepoWiki block,
does not delete the hooks directory, and does not consult `--force`.

## Windows notes

- Git for Windows runs hook files regardless of permission bits, so
  `isExecutable` reports true on Windows; the chmod is best effort.
- Hooks are shell scripts: Git for Windows must provide a POSIX shell
  (`sh.exe`), which its standard installation does. Block content uses LF
  line endings and `sh` syntax only.
- The detached updater uses `DETACHED_PROCESS` instead of `setsid`; directory
  fsync is skipped on Windows (`atomicfs.SyncDir`).
- Locking uses `LockFileEx` instead of `flock`
  (`internal/flock/flock_windows.go`); both are released by the kernel when a
  process dies, so there is no stale-lock cleanup.
