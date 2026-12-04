# Incremental update

RepoWiki keeps knowledge current without a watcher, daemon or database. Freshness
is a function of the recorded evidence and the current files; the planner turns
that into work; `generate`/`update` execute the work; publication is atomic and
resumable. Hooks are an optional optimisation, never the source of truth.

## Evidence recorded at submission

`rwiki submit` normalises the entry and stamps every file source
(`evidence.Checker.Stamp`, `internal/evidence/freshness.go`):

- `hash` — content hash of the whole file: the first 64 bits of SHA-256 over
  the bytes with CRLF converted to LF, hex encoded (`fsx.HashBytes`,
  `internal/fsx/root.go`). Byte-for-byte stable across platforms and
  clones; a hash supplied by the submitter is discarded and recomputed.
- `anchor` — for a line-range source, a hash of the cited block. Lines are
  normalised by dropping trailing spaces, tabs and `\r` (`normLine`,
  `internal/evidence/anchor.go`), hashed with FNV-1a, and combined with a
  polynomial rolling hash (`rollBase = 1000003`) into a 16-hex-digit value
  (`internal/evidence/anchor.go`). Trailing-whitespace edits and
  line-ending conversions therefore do not change the anchor.
- `scope_state` — for an entry with `scope` globs, the number of matching
  project files and a 16-hex-digit hash of their sorted paths
  (`ScopeState`, `internal/evidence/freshness.go`).

Body citations are folded into `sources` at stamp time, so a `path:12-40` code
span becomes tracked evidence even if it was not listed in the header
(`mergeCitations`, `internal/evidence/freshness.go`). File paths are
cleaned, checked against the policy, and line ranges must be inside the file;
entries cannot be stamped against a file the submitter is not allowed to read.

## Freshness algorithm

For each source (`checkSource`, `internal/evidence/freshness.go`), on
every query:

1. Read through the confined root. Errors map to `excluded` (outside the root
   or excluded by policy), `missing` (not found, unreadable, directory).
2. No recorded hash → `unhashed`.
3. Hash equal → `ok`.
4. Otherwise, if there is no line range, no anchor, or the file is not text →
   `changed`.
5. If the anchor still matches at the recorded lines → `in_place` (the file
   changed elsewhere).
6. Otherwise search the file for the same-length block with that anchor, in
   one rolling-hash pass, choosing the occurrence nearest the recorded start
   (`locate`, `internal/evidence/anchor.go`) → `moved`, with the new
   range.
7. Otherwise → `changed`.

Entry state (`Check`, `internal/evidence/freshness.go`): any `changed`,
`missing`, or `excluded` (`SourceExcluded`) source makes the entry `stale`
and appears in `StaleSources()` (`staleSources`). Otherwise, if there is no
file source at all, or any source is `unhashed`, the state is `unknown`.
Otherwise it is `fresh`. `in_place` and `moved` are fresh: the cited text is
unchanged. URL/note sources are `external` and never change the state. When a
previously cited file becomes excluded by an ignore rule or security hard
limit, marking the entry `stale` schedules a `refresh` task while
`rwiki verify` simultaneously reports a `source_excluded` integrity error
(exit 1), so newly ignored files immediately invalidate citations.

Freshness is computed in memory per process, so there is no cache to
invalidate. The same files give the same answer on every machine and in every
branch; this is why hooks are not required.

## Drift

`scope_state` detects that files were added to or removed from an entry's
scope (`drift`, `internal/evidence/freshness.go`). Drift does not make
an entry stale: cited evidence decides that. Where it is visible differs by
command:

- `read` and `sources` carry a `drift` object (`filesBefore`, `filesNow`) for
  an entry whose scope membership changed;
- `status` reports only the aggregate count (`plan.drifted`); stale entries
  listed there carry their own `drift`;
- `verify` lists an entry only when it is stale or unknown, and includes
  `drift` on those rows, so a fresh drifted entry is not listed there;
- `plan --all` schedules an `extend` task for it, with `files` (the current
  count) and the uncited in-scope files in `read`; the previous count is not
  repeated in the task.

Drift drives `extend` tasks. The inventory is walked through the confined
`fsx.Root` and its Universal Ignore Policy Engine (`Project.OpenRoot`,
`internal/project/project.go`, `internal/fsx/ignore.go`), which combines
security hard limits, Git tracked status, Git global/local excludes,
`.gitignore`, opt-in `.rwiki/config.yaml` `ignore_files`, `.ignore`,
`.rgignore`, `.repowikiignore`, `.rwikiignore`, and project `exclude`/`include`
consistently across Git and non-Git directories.

## What makes `plan` produce tasks

`plan.Build` (`internal/plan/plan.go`) takes the policy-allowed files,
the existing entries (id, kind, scope, managed, stale sources, drifted) and
the module configuration:

| Action | Condition | Execution |
|---|---|---|
| `create` | a planned entry does not exist: one `module` per discovered module (unless a module entry already covers that directory), plus `architecture`, `overview`, `testing` when test files exist, and `decisions/<slug>` for detected ADR files | generate/update with `--create` |
| `refresh` | a managed entry is stale | generate/update |
| `extend` | a managed entry's scope drifted | generate/update |
| `refresh` (curated) | a curated entry is stale | only listed, with `plan --all`; never executed |
| `extend` (curated) | a curated entry's scope drifted | only listed, with `plan --all`; never executed |

Tasks are ordered by phase: refresh/extend (0), modules (1), architecture (2),
overview/testing (3), decisions (4). Architecture and overview tasks list the
module entries in `uses`, so later entries build on earlier ones instead of
re-reading every file. `coverage` reports how many code files module entries'
scopes cover.

`generate` plans with `includeCurated = false` (`generate.Run` calls
`eng.Plan(ctx, false)`), so curated entries never become tasks no matter which
CLI flags are used. That is the guarantee behind `managed: false`.

## `generate` versus `update`

Same runner, different task filter:

- `generate`: all actions (create, refresh, extend).
- `update`: refresh and extend; add create with `--create` (new modules).
- both: `--only IDS`, `--max-tasks N`, `--concurrency N` (default 2 or the
  user configuration), `--dry-run`.

Phases run in order; tasks within a phase run concurrently up to the limit, so
module entries can be written in parallel before architecture needs them.
Concurrency is bounded by the executor being safe for parallel use (the run
lock is held once for the whole run, and the engine is serialised around
submissions).

## Managed versus curated entries

A new entry is managed unless submitted with `--curated`. A refresh keeps the
existing managed flag; `--force` is required to replace or delete a curated
entry. Managed entries may be rewritten automatically; curated entries are
only flagged (`status`, `verify`, `plan --all`) so a person decides what to
change. `submit` refuses `basis: confirmed` without `--confirmed`, so a
generated entry cannot claim human confirmation.

## Uncommitted changes

Freshness reads the work tree, not HEAD. Editing a cited file therefore makes
the entry stale immediately, before any commit. `status` lists such entries in
`uncommitted` when a stale source path has uncommitted changes, alongside the
dirty file count; after the commit the entry stays stale (the recorded hash
still differs) until it is refreshed. This is the "agent finished but did not
commit" case: the knowledge is already marked stale and `rwiki update` can
run on it.

An entry submitted while its cited files have uncommitted changes records the
work-tree hashes of those files, while `origin.commit` is the HEAD of that
moment. Freshness compares hashes and stays exact; `sources --diff` diffs the
current files against `origin.commit`, so it can include uncommitted changes
the entry already describes. Submitting after the commit keeps the diff
exact.

## Branches, rebases, renames

- State is content-based. The per-work-tree state directory is keyed by the
  absolute project root (`Project.StateDir`, `internal/project/project.go`),
  not by branch or commit, so switching branches recomputes freshness from
  whatever the checked-out files contain. An entry written on one branch may
  be stale on another; it is reported, never silently rewritten.
- Rebase and amend mostly preserve file contents, so entries stay fresh; the
  rolling-hash anchor relocates cited blocks that moved. `origin.commit` is
  only used for `sources --diff`; if the commit no longer exists, the diff is
  omitted (`CommitExists`, `internal/gitx/gitx.go`). Hooks journal rebases as
  `post-rewrite` (see `docs/GIT_HOOKS.md`).
- Renaming a cited file makes the old path `missing` (stale) and, if the new
  path falls in the entry's scope, shows up as scope drift (extend). RepoWiki
  does not follow renames; the entry must be resubmitted with the new path.

## Run lock and resume

`generate`/`update` take an exclusive `run.lock` in the project's state
directory for the whole run (`flock`, safe against crashes) and write a line
naming pid, run id, operation and start time. A second invocation fails fast:

```
{"error": {"code": "busy", "message": "another generate or update is running
 for this project: pid ... run ...", "hint": "wait for it to finish; an
 interrupted run is resumed by running the command again"}}
```

exit code 6. The lock file is not deleted on unlock, so the message may name
the last holder; the lock itself is authoritative. The auto updater does not
skip a manual run: it waits (up to 40 × 15 s) for the lock, because its event
will still be pending.

**The knowledge base is its own checkpoint.** Every task publishes one entry
atomically; a failed, interrupted or budget-stopped run leaves published
entries in place, and re-running the same command plans only what is still
missing or stale. There is no run-resume file state to corrupt.

## Publishing and source changes while writing

Publication protocol (`internal/store/store.go`):

1. Under the writer lock, validate the whole batch before changing entries.
   Stage the new files under `.rwiki/.txn/<id>/` and prepare any required
   backups. A rendered entry, staged entry, or backup is limited to 4 MiB.
   An existing oversized file that cannot be backed up must be saved or
   moved by a maintainer before submitting its replacement.
2. Write `manifest.json` atomically as the commit point; rename the staged
   files over their targets, then remove deleted files and the transaction.

On a later open, `Recover` rolls a valid manifest forward and discards a
transaction without one. Invalid staged data and legacy batches that cannot
take a required oversized backup are quarantined, not replayed; this does
not undo changes a legacy writer already applied. `doctor` reports pending
and quarantined (`*.corrupt`) transactions.

Reads are per entry, not one snapshot of the whole set. A reader opens
`.rwiki/knowledge/` and reads each entry file whole (an entry is never
half-written), and a process that starts after a publication sees all of its
entries. Concurrent readers have no shared read lock: while a publication is
in progress, one reader can see the previous version of one entry and the new
version of another. Do not promise a consistent multi-entry snapshot to
readers across a concurrent write; `verify` and `status` are point-in-time
reports for that reason.

Two protections keep concurrent agents honest:

- **Revision check** (`IfMatch`): a generation task records the entry revision
  it started from; publishing fails with `conflict` if another process changed
  the entry meanwhile. The task fails with "changed by someone else".
- **Read-hash check** (`ReadHashes`): the Direct API executor records the hash
  of every file it read; the Agent CLI executor snapshots the task's read list
  and scope (up to 2000 files). A cited source whose hash differs at submission
  is rejected with `source_changed` — the entry would otherwise claim freshness
  for content its author never saw. The runner refreshes the snapshot and
  asks for one repair, and re-reading the file makes the retry valid.

## Budgets and stopping

A run stops scheduling for two reasons:

- `budget exhausted`: the request or token budget is spent (composable per
  field: CLI flag > executor profile `budget` > global user-config `budget` >
  built-in defaults of 300 requests and 3,000,000 tokens per run; `0`
  inherits, `-1` unlimited). Direct API runs pre-reserve tokens before each
  request. Incomplete usage consumes at least the reservation; if it cannot
  bound the settlement, further requests stop with `tokenBudgetEnforced: false`.
  External Agent CLIs report `tokenBudgetEnforced: false` with
  `observed` post-hoc JSONL usage checked between tasks (`codex`, `omp`) or
  `unmeasured` (`claude`, `opencode`, `agy`, `cursor`) and emit `budgetNote`
  when `max_tokens` cannot be strictly enforced mid-task. The exit code is 7
  and published entries are kept.
- `interrupted`: the process was cancelled (exit 1; SIGINT context).

Failures are per task: a failed task does not stop other tasks unless it is a
budget or interrupt condition. Reports are written to
`<state dir>/runs/<run id>.json` (last 50 kept, under `$RWIKI_HOME`, default
`~/.local/state/rwiki`) for audit, and `status` shows the latest auto-update
outcome.

Manual complete runs mark the hook journal as covered up to the event
sequence they started with (`markRunComplete`,
`internal/cli/commands_hooks.go`); partial runs (`--only`,
`--max-tasks`), failed, dry, or stopped runs do not, so the pending event count
stays honest.
