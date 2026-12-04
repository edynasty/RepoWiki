---
schema: 1
id: storage-and-safety/file-store-and-locking
kind: module
title: File-Backed Store and Multi-Process Locking
summary: On-disk layout and serialization of .rwiki knowledge entries, the atomic publication transaction (.txn + manifest.json + rename-in), crash recovery, and the kernel-backed multi-process lock (flock(2)/LockFileEx) that serializes concurrent publishers. Read before changing entry read/write paths, transaction recovery, or lock acquisition.
tags:
  - storage
  - store
  - flock
  - transaction
  - recovery
  - locking
  - windows
  - atomicfs
scope:
  - /internal/store/
  - /internal/flock/
sources:
  - path: internal/store/store.go
    lines: 62-76
    hash: d033529e18f0cc62
    anchor: 964cdce52a796cb7
  - path: internal/store/store.go
    lines: 79-85
    hash: d033529e18f0cc62
    anchor: b89dc0a85eff9210
  - path: internal/store/store.go
    lines: 54-60
    hash: d033529e18f0cc62
    anchor: 01cf3eb280f36fa2
  - path: internal/store/store.go
    lines: "57"
    hash: d033529e18f0cc62
    anchor: 904c9719e02d3b07
  - path: internal/store/store.go
    lines: 465-471
    hash: d033529e18f0cc62
    anchor: f03428816c844e56
  - path: internal/store/store.go
    lines: 1173-1177
    hash: d033529e18f0cc62
    anchor: b75e2b9660c04e31
  - path: internal/store/store.go
    lines: 639-654
    hash: d033529e18f0cc62
    anchor: 1609ebf5adafec80
  - path: internal/store/store.go
    lines: "667"
    hash: d033529e18f0cc62
    anchor: d7a306754706b720
  - path: internal/store/store.go
    lines: 364-400
    hash: d033529e18f0cc62
    anchor: 10a18169b3284471
  - path: internal/store/store.go
    lines: 110-172
    hash: d033529e18f0cc62
    anchor: a0b9325d7beac20e
  - path: internal/store/store.go
    lines: 285-362
    hash: d033529e18f0cc62
    anchor: abd6e2162098b028
  - path: internal/store/store.go
    lines: 486-496
    hash: d033529e18f0cc62
    anchor: 62028f28721b7014
  - path: internal/store/store.go
    lines: 500-523
    hash: d033529e18f0cc62
    anchor: 6cf8e741c2706c31
  - path: internal/store/store.go
    lines: 539-559
    hash: d033529e18f0cc62
    anchor: 1653462cad9f0c84
  - path: internal/store/store.go
    lines: 588-704
    hash: d033529e18f0cc62
    anchor: 4df32bf697215a4f
  - path: internal/store/store.go
    lines: 1157-1171
    hash: d033529e18f0cc62
    anchor: 2027601a597acc3e
  - path: internal/store/store.go
    lines: 626-637
    hash: d033529e18f0cc62
    anchor: 434f585f4f27c8ce
  - path: internal/store/store.go
    lines: 525-534
    hash: d033529e18f0cc62
    anchor: 08ece1691b56861c
  - path: internal/store/store.go
    lines: 668-698
    hash: d033529e18f0cc62
    anchor: 14017a0f46420269
  - path: internal/store/store.go
    lines: 936-1040
    hash: d033529e18f0cc62
    anchor: aa97bed55b24f2de
  - path: internal/store/store.go
    lines: 700-704
    hash: d033529e18f0cc62
    anchor: 08f8e3a333d279c5
  - path: internal/store/store.go
    lines: 1129-1155
    hash: d033529e18f0cc62
    anchor: f3b491b62ba95b0d
  - path: internal/flock/flock.go
    lines: 1-13
    hash: eac3b13c84379030
    anchor: 343d339639b6ea78
  - path: internal/flock/flock.go
    lines: 25-59
    hash: eac3b13c84379030
    anchor: 2f0f257fa299d7b0
  - path: internal/flock/flock.go
    lines: 137-154
    hash: eac3b13c84379030
    anchor: 1f2443ec9d46c4ed
  - path: internal/flock/flock.go
    lines: 76-96
    hash: eac3b13c84379030
    anchor: 9983a8a2d141e8b3
  - path: internal/flock/flock.go
    lines: 89-108
    hash: eac3b13c84379030
    anchor: 201afbfdf526789c
  - path: internal/flock/flock.go
    lines: 111-134
    hash: eac3b13c84379030
    anchor: 8baf0565ec1dbb6c
  - path: internal/flock/flock.go
    lines: 156-171
    hash: eac3b13c84379030
    anchor: a126ac560184966e
  - path: internal/flock/flock_unix.go
    lines: 15-31
    hash: 95037abb823ee84b
    anchor: 55be622320e06976
  - path: internal/flock/flock_unix.go
    lines: 37-49
    hash: 95037abb823ee84b
    anchor: 3dfe79d0e3a481ea
  - path: internal/flock/flock_windows.go
    lines: 41-67
    hash: a3df8b4083fad3c2
    anchor: 50a5310be38a6f8b
  - path: internal/flock/flock_windows.go
    lines: 12-28
    hash: a3df8b4083fad3c2
    anchor: 6a6376c5f3084d03
  - path: internal/store/store.go
    lines: 1011-1040
    hash: d033529e18f0cc62
    anchor: 839fbea8e9cc211c
related:
  - modules/atomicfs
  - modules/fsx
  - modules/knowledge
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:04:00Z"
scope_state:
  files: 10
  hash: 9695908090ad330d
---

## Responsibility

`internal/store` owns the knowledge directory (`.rwiki/knowledge`) and the
in-flight publication directory (`.rwiki/.txn`); `internal/flock` supplies
the exclusive inter-process lock on `.txn/lock`. `Store` (`internal/store/store.go:62-76`)
exposes three directories: `Dir`, `TxnDir`, and optional `BackupDir` with
`KeepBackups` (default 20), plus `LockTimeout` (zero means 10 s). `New` wires
the paths (`internal/store/store.go:79-85`). Entry files are `.md` files with
a YAML front matter parsed by `modules/knowledge`; per-entry size limit is
`MaxEntryBytes = 4 << 20` and manifest limit `maxManifestBytes = 4 << 20`
(`internal/store/store.go:54-60`).

## On-disk layout and serialization

- `knowledge/<path>.md` — one file per entry id, mode `0o644`
  (`internal/store/store.go:57`). On disk an entry is raw bytes (front matter
  included); `PublishedEntryState` computes the expected post-put state,
  substituting mode `0o666` on Windows because the DOS attribute reports the
  writable bit (`internal/store/store.go:465-471`).
- `.txn/<id>/` — one staging directory per publication; `new/<i>` holds the
  encoded puts, and `manifest.json` commits the transaction. `id` is
  UTC-timestamp + 4 random hex bytes (`newTxnID`, `internal/store/store.go:1173-1177`).
- `manifest.json` is JSON: `Created` plus `Puts` (strings `"<index> <id>"`)
  and `Deletes` (`internal/store/store.go:639-654`). A transaction is only
  visible to recovery once the manifest is installed; before that, recovery
  discards the staging directory (`internal/store/store.go:667`).
- Quarantined transactions are renamed to `*.corrupt` and reported by
  `TxnStatus` alongside pending dirs (`internal/store/store.go:364-400`).

## Read paths

All reads run through pinned `*os.Root` handles via `modules/fsx` —
`openProjectRoot` resolves the shared parent of `Dir` and `TxnDir` (`.rwiki`),
refusing symlinked or non-directory layouts (`internal/store/store.go:110-172`).
`Files` walks `knowledge/` depth-first, rejecting symlinks and non-regular
files and reporting them in `invalid` (`internal/store/store.go:285-362`).
`Load` reads the bytes and parses the entry (`internal/store/store.go:486-496`);
`Exists` Lstat-checks the id path with a directory-chain safety check
(`internal/store/store.go:500-523`). `Revision` is a content hash
(`fsx.HashBytes`); `CurrentRevision` returns `""` when absent and the literal
`"unreadable"` for unparseable content so absence-conditional writes fail
closed (`internal/store/store.go:539-559`).

## Publication and recovery (`Publish`)

`Publish` (`internal/store/store.go:588-704`) performs, in order:

1. Validate ids, reject duplicates and parent/child `.md` name conflicts
   within one publication; enforce `MaxEntryBytes` (lines 592-611).
2. Open pinned roots, ensure `.txn`, acquire the publication lock
   (`lockInRoot`, `internal/store/store.go:1157-1171`) which maps
   `flock.ErrTimeout` to `ErrBusy`.
3. Run `recoverInRoot` under the lock to finish or discard any interrupted
   transaction from a crashed publisher.
4. Evaluate conditional `Change.Check` revisions under the lock; mismatch
   fails the whole publication with `ErrConflict`
   (`internal/store/store.go:626-637`; `Change` struct `internal/store/store.go:525-534`).
5. Stage puts via `modules/atomicfs` `WriteFileInRoot` into `.txn/<id>/new/`,
   prepare the full backup set before any knowledge mutation, then write
   `manifest.json` to arm the transaction (`internal/store/store.go:668-698`).
6. `applyInRoot` renames staged files into `knowledge/` (idempotent: a
   missing source means it was already renamed), deletes entries, prunes
   empty dirs, closes handles before `RemoveAll` on the txn dir (required on
   Windows), syncs the parent dirs (`internal/store/store.go:936-1040`).
   A failed apply returns `"publication <id> interrupted (pending recovery)"`
   so a later `Recover` finishes it (`internal/store/store.go:700-704`;
   `Recover` itself is lines 706-725).

`Backups` lists publication-id subdirectories of `BackupDir` newest first;
`applyInRoot` prunes down to `KeepBackups` (`internal/store/store.go:1129-1155`).

## Multi-process lock layer

`flock` is kernel-backed, so the lock is released automatically when the
holder exits or crashes: no stale-lock detection is needed and there is no
window where two processes both believe they hold it (package doc,
`internal/flock/flock.go:1-13`).

- `TryLock`/`Acquire` (`internal/flock/flock.go:25-59`): non-blocking probe
  plus a wait loop with exponential backoff starting at 5 ms capped at 100 ms;
  `AcquireInRoot` (`internal/flock/flock.go:137-154`) is the same loop
  confined to a single regular file name inside a pinned `*os.Root`.
- `TryLockInRoot` refuses symlinks and irregular targets, retries transient
  `ENOENT` on a brand-new `O_CREATE` (macos openat race, up to 8 attempts,
  `internal/flock/flock.go:76-96`), and re-checks `os.SameFile` before and
  after acquisition so the lock target cannot be swapped mid-acquire
  (`internal/flock/flock.go:89-108`).
- `HeldInRoot` probes with a non-blocking shared lock without creating the
  file (`internal/flock/flock.go:111-134`).
- `Unlock` releases but deliberately keeps the lock file: removing it would
  let a waiter lock an unlinked inode while a newcomer locks a fresh one
  (`internal/flock/flock.go:156-171`).

Platform split:

- Unix (`internal/flock/flock_unix.go:15-31`): `flock(2)` with
  `LOCK_EX|LOCK_NB`, retrying `EINTR`; probe is `LOCK_SH|LOCK_NB`
  (`internal/flock/flock_unix.go:37-49`).
- Windows (`internal/flock/flock_windows.go:41-67`): mandatory byte-range
  `LockFileEx` on a sentinel byte at offset `0x7FFFFFFF` (length 1, beyond
  EOF, kernel-released on process death). The comment at
  `internal/flock/flock_windows.go:12-28` explains why: locking byte 0 would
  block read-only observers reading holder metadata written at the start of
  the lock file, and all v0.1.0+ binaries agree on this range — a pre-v0.1.0
  binary locking offset 0 will not mutually exclude a modern one.

## Failure modes to keep in mind

- **Crashed publisher**: staging dirs left in `.txn/` are completed or
  discarded by the next `Publish`/`Recover` under the lock; the kernel lock
  release means no process can hold `.txn/lock` after death. The lock file
  itself always remains on disk — its presence is not a signal of trouble.
- **Interrupted apply**: `applyInRoot` failures are idempotent and resumable;
  the transaction id is returned to the caller so it can be recovered
  (`internal/store/store.go:1011-1040`).
- **Unsafe layouts**: any symlinked or irregular `knowledge/`/`.txn/`
  subtree yields `ErrUnsafe`; `ErrBusy` means another publisher is inside
  the lock and the caller should retry.

## Data flow

```mermaid
flowchart LR
    P[Publish changes] --> V[validate ids / sizes / conflicts]
    V --> L[flock AcquireInRoot .txn/lock]
    L --> R[recoverInRoot: complete or discard old txns]
    R --> C{Change.Check under lock}
    C -->|mismatch| E[ErrConflict]
    C -->|ok| S[stage .txn/id/new + manifest.json]
    S --> A[applyInRoot: rename into knowledge/, delete, RemoveAll txn]
    A --> B[BackupDir + prune KeepBackups]
```
