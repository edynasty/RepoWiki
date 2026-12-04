---
schema: 1
id: modules/store
kind: module
title: internal/store — the knowledge directory and crash-safe multi-file publication
summary: 'Owns .rwiki/knowledge: refuses linked directories and entry files, lists and reads entries, and publishes changes through a locked, journaled transaction that either applies the whole set or is rolled forward on the next run. Read it before changing how entries are written, recovered or backed up, or when a publication is interrupted.'
tags:
  - storage
  - publication
  - transactions
  - recovery
  - locking
  - security
scope:
  - internal/store/**
sources:
  - path: internal/store/store.go
    lines: 1056-1100
    hash: d033529e18f0cc62
    anchor: 1cef73a08ca41aa7
  - path: internal/store/store.go
    lines: 807-934
    hash: d033529e18f0cc62
    anchor: eb12cce108e5b049
  - path: internal/store/store.go
    lines: 588-645
    hash: d033529e18f0cc62
    anchor: 64a0ed5c9c2e6773
  - path: internal/store/store.go
    lines: 1-19
    hash: d033529e18f0cc62
    anchor: cfff2262f1a4f019
  - path: internal/store/store.go
    lines: 63-87
    hash: d033529e18f0cc62
    anchor: d1f8897f71fc081e
  - path: internal/store/store.go
    lines: 114-206
    hash: d033529e18f0cc62
    anchor: 159d1ca6f307074b
  - path: internal/store/store.go
    lines: 285-364
    hash: d033529e18f0cc62
    anchor: d6bbc528654313d8
  - path: internal/store/store.go
    lines: 366-401
    hash: d033529e18f0cc62
    anchor: af7b3a5021732d3d
  - path: internal/store/store.go
    lines: 410-498
    hash: d033529e18f0cc62
    anchor: 88267ea4a44e14ac
  - path: internal/store/store.go
    lines: 410-484
    hash: d033529e18f0cc62
    anchor: cd194ccebc368264
  - path: internal/store/store.go
    lines: 500-524
    hash: d033529e18f0cc62
    anchor: 09907bd1ba5215f8
  - path: internal/store/store.go
    lines: 526-538
    hash: d033529e18f0cc62
    anchor: 2a126ca8b61472a2
  - path: internal/store/store.go
    lines: 588-706
    hash: d033529e18f0cc62
    anchor: f433aabd9da1d8b1
  - path: internal/store/store.go
    lines: 561-578
    hash: d033529e18f0cc62
    anchor: 7733924841b06140
  - path: internal/store/store.go
    lines: 625-645
    hash: d033529e18f0cc62
    anchor: 5dbbc911ecb6766e
  - path: internal/store/store.go
    lines: 936-1045
    hash: d033529e18f0cc62
    anchor: df84c9c2781e8f94
  - path: internal/store/store.go
    lines: 708-726
    hash: d033529e18f0cc62
    anchor: 60f7e0f1ed9000db
  - path: internal/store/store.go
    lines: 727-805
    hash: d033529e18f0cc62
    anchor: 7ef5a98094383904
  - path: internal/store/store.go
    lines: 47-61
    hash: d033529e18f0cc62
    anchor: ec256cb06a8615c6
  - path: internal/store/store.go
    lines: 1158-1171
    hash: d033529e18f0cc62
    anchor: ee56108e9665c0a8
  - path: internal/store/store.go
    lines: 79-87
    hash: d033529e18f0cc62
    anchor: 4ebd568fc43ee681
  - path: internal/store/store.go
    lines: 1056-1156
    hash: d033529e18f0cc62
    anchor: 19f0948a8c16df86
  - path: internal/store/store.go
    lines: 526-578
    hash: d033529e18f0cc62
    anchor: 1903fcef824e121b
  - path: internal/store/store.go
    lines: 1047-1054
    hash: d033529e18f0cc62
    anchor: 3f6bfecd226da112
related:
  - modules/knowledge
  - modules/engine
basis: source
managed: true
origin:
  by: agent:sol
  commit: 83f7411c3527a7f3f23d5702f0e02f2a67eb109c
  at: "2026-12-02T12:43:51Z"
scope_state:
  files: 6
  hash: 7da1ec2c9ad396b2
---

## Responsibility

`internal/store` owns the knowledge directory: one Markdown file per entry,
written only through pinned-root atomic multi-file publications that survive crashes
(`internal/store/store.go:1-19`). A `Store` is configured with the knowledge
directory, the transaction directory, an optional backup directory and the
backup count; `New` derives the first two from the project directory
(`internal/store/store.go:63-87`).

The knowledge directory lives inside the repository, so its layout is
untrusted: `.rwiki`, `knowledge/` and `.txn/` are pinned through `*os.Root`
(`openProjectRoot` via `fsx.OpenRealDir`/`EnsureRealDir`) and refused as
symbolic links or non-directories, because a link would point reads, locks,
publications, or recovery outside the repository
(`internal/store/store.go:114-206`). `ErrUnsafe` reports that refusal; `Files`,
`Read`, `TxnStatus`, `Publish` and `Recover` all operate strictly inside pinned
root handles (closing inner handles before rename/remove for Windows safety).

## Reading

`Files` walks `knowledge/` inside a pinned `*os.Root` (`walkKnowledge`),
skipping hidden directories and non-Markdown files, and returns entries whose
relative path is a valid id. Paths that are not valid ids, linked directories,
and anything that is not a regular file (a symbolic link or FIFO named like an
entry) are returned separately in `invalid` instead of being silently dropped
(`internal/store/store.go:285-364`). `TxnStatus` inspects `.txn/` inside a
pinned root for `rwiki doctor` so symlinked or non-directory `.txn` fails closed
(`internal/store/store.go:366-401`).

`Read` and `Load` validate the id and return `ErrNotFound` for missing
entries, with `Load` parsing the header and body
(`internal/store/store.go:410-498`). `Read` opens `knowledge/` through
`openProjectRoot`, delegates to `fsx.ReadRegularInRoot` (per-segment real-dir
verification, regular-file & 4 MiB size check before open, Unix `O_NONBLOCK`,
and post-open `f.Stat()`/`os.SameFile`), and maps unsafe paths to `ErrUnsafe`
(`internal/store/store.go:410-484`). `Exists` checks inside the pinned root via
`Lstat`, so a link named like the entry counts as existing and `Read` reports it
as `ErrUnsafe` (`internal/store/store.go:500-524`).

## The publication protocol

`Publish` applies a list of `Change` values; a change with nil data deletes
its id (`internal/store/store.go:526-538`). The steps, as documented and
implemented (`internal/store/store.go:1-19`,
`internal/store/store.go:588-706`):

1. Validate every id, reject duplicate ids within one publication, and pin
   `.rwiki`, `knowledge/`, and `.txn/` via `openProjectRoot(true)`.
2. Take the in-root publication lock (`lockInRoot` via `flock.AcquireInRoot`)
   and recover any interrupted transaction (`recoverInRoot`).
3. Evaluate conditional changes inside the pinned root (`currentRevisionInRoot`):
   a `Check` revision must match the current file revision (an empty revision
   means "must not exist"), otherwise the whole publication fails with
   `ErrConflict`. This runs under the lock, so concurrent writers cannot
   interleave (`internal/store/store.go:561-578`,
   `internal/store/store.go:625-645`).
4. Stage each new file under `.txn/<id>/new/<n>` and validate the complete
   batch. Rendered entries, staged files, and backups share the 4 MiB limit.
   Prepare every required backup before atomically writing the manifest.
5. After that commit point, rename staged files over targets, delete the
   requested entries, sync each directory when supported, and remove the
   transaction directory (`internal/store/store.go`).

`applyInRoot` is idempotent: a put whose staged file is already gone is skipped,
and the first backup of a publication wins, so replaying a transaction is safe
(`internal/store/store.go:936-1045`). It verifies real-directory parent chains
inside the pinned root before writing or deleting (the file itself may be a
link: `rename` replaces the link, never its target). An oversized existing
file that cannot be backed up is left intact; a maintainer can move it out
of the knowledge directory before retrying (`internal/store/store.go`).

## Recovery

`Recover` pins the layout and takes the in-root lock before processing leftover
transaction directories (`internal/store/store.go:708-726`). A directory
without a manifest was never committed and is discarded via `txnRoot.RemoveAll`.
A manifest that is not a regular file, exceeds 4 MiB, does not parse, or fails
`checkManifestInRoot` is storage damage or a planted transaction (`.txn` is
inside the repository): the directory is renamed inside `txnRoot` with a
`.corrupt` suffix and the knowledge files are left untouched, because applying
part of it could be wrong (`internal/store/store.go:727-805`).
`checkManifestInRoot` validates the untrusted names inside the pinned roots
before anything is applied: each put must select a decimal `new/<n>` regular
file and a valid id, each delete a valid id, and neither may lead through a
linked or non-directory component. Oversized staged files and legacy
transactions whose required backup cannot fit are quarantined. Recovery
does not undo changes already applied by a legacy writer
(`internal/store/store.go`). Valid committed work is rolled forward.

## Locking and backups

The lock is an in-root OS file lock on `.txn/lock` (`flock.AcquireInRoot`,
refusing symlink/non-regular targets) with a 10 second default wait
(`LockTimeout` overrides it, mainly for tests); a timeout returns `ErrBusy`
(`"another rwiki process is publishing knowledge; retry"`)
(`internal/store/store.go:47-61`, `internal/store/store.go:1158-1171`). The kernel
releases it when the holder dies, so a crashed publisher never blocks the
next one.

When a backup directory is configured, the previous version of every replaced
or deleted regular-file entry is copied into `<backup>/<publication-id>/...`
through pinned backup `*os.Root` handles, and only the newest 20 publications
are kept, relying on ids that start with a sortable timestamp
(`internal/store/store.go:79-87`, `internal/store/store.go:1056-1156`).

## Pitfalls and change checklist

- The manifest is the commit point. Without it recovery discards the staging
  directory. A process interrupted before commit can leave backup copies.
- Deterministic batch validation and backup failures leave entries untouched.
  Concurrent readers may still see a mixture during committed replay.
- `Check` revisions are content hashes of the whole file; a concurrent edit
  between reading and submitting surfaces as `ErrConflict`, not a silent
  overwrite (`internal/store/store.go:526-578`). An entry that exists but
  cannot be read yields the revision `"unreadable"`, so a change conditioned
  on absence fails rather than overwriting it
  (`internal/store/store.go:561-578`).
- Never follow a link into the knowledge directory. Reads reject linked
  components, publications and recovery operate strictly inside pinned
  `*os.Root` handles, and backups skip non-regular files; adding an
  `os.Stat`/`os.ReadFile`/`os.Rename` by raw pathname reopens the hole
  (`internal/store/store.go:114-206`, `internal/store/store.go:410-484`).
- Backups are copies, not hard links; a large publication duplicates data.
- Deleting the last entry in a directory prunes empty directories up to (not
  including) the knowledge root (`internal/store/store.go:1047-1054`).
- `.corrupt` transaction directories are left in place deliberately; they are
  reported by `rwiki doctor` via `Store.TxnStatus`, not cleaned automatically
  (`internal/store/store.go:366-401`, `internal/store/store.go:727-805`).
