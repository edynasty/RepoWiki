---
schema: 1
id: storage-and-safety
kind: module
title: File Storage, Ignore Policies & Filesystem Safety
summary: 'The persistence and safety substrate: a crash-safe, multi-process-locked knowledge store (.rwiki/knowledge + .rwiki/.txn), the layered universal ignore-policy engine with non-overridable security hard limits, symlink-confined *os.Root access, git plumbing for excludes and file lists, atomic file writes with platform variants, and secret redaction. Read before touching publication, ignore behavior, or any code that opens repo paths.'
tags:
  - storage
  - publish
  - ignore-policy
  - atomicfs
  - flock
  - symlink
  - secrets
  - export
scope:
  - /internal/store/
  - /internal/fsx/
  - /internal/gitx/
  - /internal/atomicfs/
  - /internal/flock/
  - /internal/secrets/
  - /internal/export/
sources:
  - path: internal/store/store.go
    lines: 63-85
    hash: d033529e18f0cc62
    anchor: 732244c0c2752485
  - path: internal/store/store.go
    lines: 498-559
    hash: d033529e18f0cc62
    anchor: 4a714cdeaa31dcf6
  - path: internal/store/store.go
    lines: 588-611
    hash: d033529e18f0cc62
    anchor: 580db9b4f65686ee
  - path: internal/store/store.go
    lines: 1129-1171
    hash: d033529e18f0cc62
    anchor: f6bf5b7fe39b86c2
  - path: internal/store/store.go
    lines: 639-704
    hash: d033529e18f0cc62
    anchor: 5608083e03799e0d
  - path: internal/store/store.go
    lines: 706-725
    hash: d033529e18f0cc62
    anchor: 7269c0c5ba20e5c9
  - path: internal/store/store.go
    lines: 366-400
    hash: d033529e18f0cc62
    anchor: e2c66ce6d709a808
  - path: internal/store/store.go
    lines: 285-302
    hash: d033529e18f0cc62
    anchor: beb1adae733a88b9
  - path: internal/flock/flock.go
    lines: 1-5
    hash: eac3b13c84379030
    anchor: 9b98371b33c69c0e
  - path: internal/flock/flock.go
    lines: 41-59
    hash: eac3b13c84379030
    anchor: 14e4f098eaa2d7fa
  - path: internal/flock/flock.go
    lines: 61-96
    hash: eac3b13c84379030
    anchor: 3941742e6bd8b526
  - path: internal/flock/flock.go
    lines: 97-134
    hash: eac3b13c84379030
    anchor: 0a71a8221032dd51
  - path: internal/flock/flock_unix.go
    lines: 11-49
    hash: 95037abb823ee84b
    anchor: b9e02e4b7e8f775a
  - path: internal/flock/flock_windows.go
    lines: 12-89
    hash: a3df8b4083fad3c2
    anchor: d233a8825819bda3
  - path: internal/flock/flock_test.go
    lines: 82-141
    hash: 1ffe10371145c820
    anchor: a2c586a22b06ead6
  - path: internal/fsx/policy.go
    lines: 8-70
    hash: 743c2ea4cf96bba5
    anchor: 87ae08453eab0110
  - path: internal/fsx/policy.go
    lines: 72-128
    hash: 743c2ea4cf96bba5
    anchor: a42e5f59b42a6e60
  - path: internal/fsx/ignore.go
    lines: 19-105
    hash: 56c9e6e39ad1ba08
    anchor: 0394d870570c968c
  - path: internal/fsx/ignore.go
    lines: 245-295
    hash: 56c9e6e39ad1ba08
    anchor: 5083f295c4861367
  - path: internal/fsx/ignore.go
    lines: 828-888
    hash: 56c9e6e39ad1ba08
    anchor: 492129e3d5f2c5bd
  - path: internal/fsx/policy.go
    lines: 130-178
    hash: 743c2ea4cf96bba5
    anchor: b46231753b6d9169
  - path: internal/fsx/ignore_test.go
    lines: 618-676
    hash: 5631fe49e1ae2669
    anchor: b06c1d283e235600
  - path: internal/fsx/ignore_special_unix_test.go
    lines: 1-35
    hash: 812af994d31a60f6
    anchor: 72a07aad7593e739
  - path: internal/fsx/root.go
    lines: 52-74
    hash: d2bd094928bb8662
    anchor: ede1b1540621193c
  - path: internal/fsx/root.go
    lines: 79-126
    hash: d2bd094928bb8662
    anchor: 41863b644139c2c5
  - path: internal/fsx/root.go
    lines: 285-329
    hash: d2bd094928bb8662
    anchor: 722fa3c0755202ab
  - path: internal/fsx/root.go
    lines: 331-393
    hash: d2bd094928bb8662
    anchor: c394a96f304c6469
  - path: internal/fsx/open_unix.go
    lines: 10-28
    hash: 9d35df51b0686b3f
    anchor: 1e236361f1077380
  - path: internal/fsx/open_other.go
    lines: 1-17
    hash: e69a393b1804058f
    anchor: 0ebc29dcfd4268fc
  - path: internal/fsx/glob.go
    lines: 10-74
    hash: 2140c8e4ea2d429e
    anchor: 72ba8f0f43727e1a
  - path: internal/fsx/glob.go
    lines: 76-177
    hash: 2140c8e4ea2d429e
    anchor: 44bccc49c68bc82a
  - path: internal/fsx/fsx_test.go
    lines: 691-731
    hash: e499bc5f05dba949
    anchor: b9aa1bcab7fa4df9
  - path: internal/fsx/root_special_unix_test.go
    lines: 44-185
    hash: 8417e751c7929037
    anchor: 49e51e63f3c1ec81
  - path: internal/gitx/gitx.go
    lines: 55-105
    hash: da8cfa617f7e98fc
    anchor: a12917cdbd339c0b
  - path: internal/gitx/gitx.go
    lines: 279-318
    hash: da8cfa617f7e98fc
    anchor: 17b2017159d024d1
  - path: internal/gitx/gitx.go
    lines: 336-358
    hash: da8cfa617f7e98fc
    anchor: 4b1209aa69133072
  - path: internal/gitx/worktree.go
    lines: 11-79
    hash: 7da8c118b8f107fe
    anchor: 0e6419f2ce8ba7cf
  - path: internal/gitx/gitx_test.go
    lines: 381-420
    hash: 1c8698cc8d7dd16d
    anchor: 1531c83aeb4a4858
  - path: internal/gitx/gitx_unit_test.go
    lines: 8-71
    hash: d25ac8a1f65e4ef4
    anchor: ad37046a0b999e46
  - path: internal/gitx/hooks_path_test.go
    lines: 12-117
    hash: 4f84a9dffbc6faec
    anchor: 8a7c79daaf5e134e
  - path: internal/atomicfs/atomicfs.go
    lines: 17-53
    hash: 319e007d26deef6a
    anchor: 388fc573828ddb03
  - path: internal/atomicfs/atomicfs.go
    lines: 77-124
    hash: 319e007d26deef6a
    anchor: c1f7f062441c7797
  - path: internal/atomicfs/atomicfs_unix.go
    lines: 7-22
    hash: 1a9c4b985e16efad
    anchor: aad65e80318f21fd
  - path: internal/atomicfs/atomicfs_windows.go
    lines: 17-59
    hash: 4d9f7e12d97c73fa
    anchor: a25d3fb8d6f775dc
  - path: internal/store/store.go
    lines: 464-471
    hash: d033529e18f0cc62
    anchor: 50ce687428951097
  - path: internal/atomicfs/atomicfs_windows_test.go
    lines: 36-104
    hash: cfc9d420b9ae7dc7
    anchor: 9a9f92f612c2e420
  - path: internal/atomicfs/atomicfs_test.go
    lines: 345-456
    hash: 17bcdbc16c6e78f7
    anchor: ed8d87c1444c3a01
  - path: internal/atomicfs/atomicfs_unix_test.go
    lines: 1-7
    hash: dcfb363627220fc0
    anchor: 5b2b9c485e313260
  - path: internal/export/root.go
    lines: 45-116
    hash: fbef69db739f7fd8
    anchor: 237fdfa72125cab7
  - path: internal/export/root.go
    lines: 305-373
    hash: fbef69db739f7fd8
    anchor: 19362210ba0d649a
  - path: internal/export/export.go
    lines: 78-150
    hash: 4457eff518177d45
    anchor: c95929143d11fe38
  - path: internal/export/export.go
    lines: 151-217
    hash: 4457eff518177d45
    anchor: 570bacdb33222e7c
  - path: internal/export/confinement_test.go
    lines: 72-144
    hash: f45b8b72f3bbb7f3
    anchor: b287404ac4a4c91a
  - path: internal/export/root_test.go
    lines: 9-53
    hash: a30ab60246d3d69c
    anchor: 5754435c945de5f9
  - path: internal/export/junction_windows_test.go
    lines: 14-28
    hash: 7155fbed9e5c254c
    anchor: 24470424575f2f2b
  - path: internal/export/export_test.go
    lines: 41-129
    hash: 66e0db9d07fc08df
    anchor: 5000b7a10079e937
  - path: internal/fsx/root.go
    lines: 103-126
    hash: d2bd094928bb8662
    anchor: 995d740b7e665a2e
  - path: internal/atomicfs/atomicfs_windows.go
    lines: 44-59
    hash: 4d9f7e12d97c73fa
    anchor: 524b4c45b14e789f
related:
  - modules/store
  - modules/fsx
  - modules/flock
  - modules/atomicfs
  - modules/gitx
  - modules/export
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:14:46Z"
scope_state:
  files: 43
  hash: 1059f21d98d3a813
---

## Responsibility

This layer makes knowledge entries durable and safe on a shared disk. `internal/store` publishes entries into `.rwiki/knowledge` through staged, lock-protected transactions in `.rwiki/.txn`, with backups of replaced entries. `internal/fsx` confines all repository reads to a pinned `*os.Root`, enforces the layered ignore policy, and refuses symlink traversal. `internal/flock` gives crash-proof inter-process locking; `internal/atomicfs` makes single-file replacements visible atomically; `internal/gitx` supplies git plumbing (excludes, tracked-file lists, hooks dir); `internal/secrets` and `internal/export` keep credentials out of entries and out of export output.

## Store: transactions and recovery

A `Store` is bound to a project directory: `Dir = .rwiki/knowledge`, `TxnDir = .rwiki/.txn`, optional `BackupDir`, `KeepBackups` (default 20), and `LockTimeout` (default 10s) (`internal/store/store.go:63-85`). `Change` items carry one revision check each: `Check` non-nil means the entry must currently have that revision (`""` = must not exist), evaluated under the publication lock, or the whole publication fails with `ErrConflict` (`internal/store/store.go:498-559`). `CurrentRevision` returns `""` for missing entries and the string `"unreadable"` when the file cannot be read, so a conditional delete of a missing entry still succeeds (`internal/store/store.go:498-559`).

`Publish` validates every id, enforces `MaxEntryBytes` per entry, and rejects a change whose parent directory would be named like another entry's file (`X.md` conflicts with `X/Y`) as `ErrUnsafe` (`internal/store/store.go:588-611`). It then pins the `.rwiki` root, acquires the lock inside the pinned `.txn` root via `flock.AcquireInRoot` (`ErrBusy` on timeout; `internal/store/store.go:1129-1171`), runs `recoverInRoot` to finish or discard in-flight publications, checks all revision conditions, encodes a JSON manifest (bounded by `maxManifestBytes`), stages new files into `.txn/<id>/new/` with `atomicfs.WriteFileInRoot`, prepares the complete backup set **before** touching any knowledge file, installs `manifest.json` last, and applies (`internal/store/store.go:639-704`). A failure mid-`applyInRoot` is not fatal: it returns the txn id marked "pending recovery" (`internal/store/store.go:639-704`).

`Recover` takes the same lock and completes or discards pending txns (`internal/store/store.go:706-725`). `TxnStatus` classifies `.txn` children: `*.corrupt` names are quarantined, remaining real subdirectories are pending (`internal/store/store.go:366-400`). `Files` walks the knowledge tree through pinned roots and returns files plus invalid names, both sorted (`internal/store/store.go:285-302`). `Exists` uses `Lstat`, so a symbolic link named like an entry exists but is reported unsafe on read (`internal/store/store.go:498-559`). `Backups` lists publication backup directories, newest first (`internal/store/store.go:1129-1171`).

## Multi-process locking

`internal/flock` wraps kernel locks: `flock` on Unix, `LockFileEx` on Windows, so the kernel releases a lock when its holder crashes — there is no stale-lock detection and no window where two processes both believe they hold it (`internal/flock/flock.go:1-5`). `Acquire` polls `TryLock` with exponential backoff capped at 100ms until the deadline (`internal/flock/flock.go:41-59`). The root-scoped variant `TryLockInRoot` locks only a single regular filename inside an already-pinned `*os.Root`, refuses symlinks and irregular targets, retries a macOS `ENOENT` race on concurrent creation 8 times, and re-validates the target with `os.SameFile` before granting the lock (`internal/flock/flock.go:61-96`).

`TryLockInRoot` also re-checks `root.Lstat` and `os.SameFile` after `tryLock` succeeds, unlocking and closing the file if the path changed during acquisition, and `HeldInRoot` probes lock state with a read-only nonblocking shared check without creating the file (`internal/flock/flock.go:97-134`). Build-tagged backends implement these primitives: Unix opens with `O_NONBLOCK` and retries `EINTR` around `syscall.Flock` (`LOCK_EX|LOCK_NB`, `LOCK_SH|LOCK_NB`, `LOCK_UN`) (`internal/flock/flock_unix.go:11-49`), whereas Windows applies mandatory `LockFileEx`/`UnlockFileEx` byte-range locking on sentinel byte `0x7FFFFFFF` (`windowsLockOffsetLow`) beyond EOF so read-only observers can still read lock-holder metadata at byte 0 (`internal/flock/flock_windows.go:12-89`). `TestLockReleasedOnHolderDeath` verifies cross-process exclusivity, `HeldInRoot` and metadata reads while held, and kernel lock release when a child process is killed (`internal/flock/flock_test.go:82-141`).

## Ignore policy: tiers and hard limits

`Policy` decides which repository paths may be read; enforcement is in code on every read, listing, and citation, not by prompts (`internal/fsx/policy.go:8-70`). `Policy.Excluded` returns one of the reason codes `secret`, `internal`, `generated`, `ignored`, `configured`, `symlink` (`internal/fsx/policy.go:8-70`). Two built-in pattern lists gate it: `DefaultSecretPatterns` (credentials, keys, cloud provider config) which projects may only **add** to, never remove, and matches case-insensitively so `.ENV` cannot open `.env`; `secretAllow` re-admits templates like `.env.example` (`internal/fsx/policy.go:8-70`). `DefaultGeneratedDirs` covers dependency/build/cache directories (`internal/fsx/policy.go:8-70`). `LoadIgnore` compiles the engine into a clone, so callers can share base configs safely, and exposes `ActiveIgnoreSources` / `RefusedIgnoreSources` for diagnostics (`internal/fsx/policy.go:72-128`).

`buildIgnoreEngine` layers ten tiers from lowest to highest precedence (`internal/fsx/ignore.go:19-105`): generated dirs, git global excludes (`core.excludesFile`), git local `.git/info/exclude`, `.gitignore` (parent repo + project + nested), project-configured `ignore_files` (opt-in, e.g. `.cursorignore`), `.ignore`, `.rgignore`, `.repowikiignore`, `.rwikiignore`, and `.rwiki/config.yaml` exclude/include. Tracked files and ancestor directories are precomputed into maps (`tracked`, `trackedDirs`) and non-Git rules into `nonGitRules` so Git-only tiers apply only to untracked files while RepoWiki tiers apply even to tracked ones (`internal/fsx/ignore.go:206-222, 64-69, 473-478`). Git global/local files are trusted as user configuration but their resolved targets are classified; refusals are recorded as sanitized `RefusedIgnoreSource{Tier, Reason}` — never file content or secret targets (`internal/fsx/ignore.go:245-295`). Project-controlled rule files go through the same hard limits as ordinary reads (`readConfinedIgnoreFile`), so an ignore file cannot smuggle internal or credential content into explain-path output (`internal/fsx/ignore.go:245-295`). The hard limits (outside root, symlink, internal metadata, built-in secrets) run before every tier and can never be overridden by any negation or include pattern (`internal/fsx/ignore.go:19-105`, `internal/fsx/policy.go:72-128`). `Policy.Excluded` checks empty/`.` paths and `hardLimit` directly and, when an `ignoreEngine` is loaded, runs `evaluate` with `wantNote = false` plus the case-insensitive `Policy.Exclude` fallback without allocating a full `PathExplanation`, delegating to `ExplainPath` only when no engine is loaded (`internal/fsx/policy.go:72-128`, `internal/fsx/ignore.go:828-888`). `ExplainPath` runs `evaluate` with `wantNote = true` (caching ancestor directory checks in `dirCache` via `evalDirCached` keyed by directory and tracked state) and returns the full `PathExplanation` (allowed, reason, matched rule + source + line, active/refused sources, git-tracked flag) backing the `explain-path` CLI diagnostic (`internal/fsx/policy.go:130-178`, `internal/fsx/ignore.go:19-105`, `internal/fsx/ignore.go:828-888`).

Ignore tests verify cross-platform `hardLimit` and `IsSecretPath` normalization across Unix, Windows drive, extended-length `\\?\`, UNC, trailing dot/space, ADS `:stream`, `..`, and case-folded secret/internal paths while allowing global git ignore files and `.env.example` (`internal/fsx/ignore_test.go:618-676`). On Unix (`darwin || linux`), `TestIgnoreRuleFileRefusesSpecialFileBeforeOpen` confirms a FIFO placed at `.cursorignore` is refused before open without blocking or becoming an active source (`internal/fsx/ignore_special_unix_test.go:1-35`).

## Confined root access

`Root.Open` resolves the directory through `EvalSymlinks` and pins it with `os.OpenRoot`, loading ignore files when the policy has none (`internal/fsx/root.go:52-74`). `Clean` rejects NUL, backslash, absolute paths, drive-letter prefixes, and `..` escapes; under the Windows build tag it additionally rejects alternate data streams (`a.txt:x`), trailing dots/spaces (`.env.` opens `.env`), and 8.3 short names (`GIT~1` can be `.git`) (`internal/fsx/root.go:79-126`). Every accessor (`Stat`, `ReadFile`, `ReadDir`) re-checks the mode after opening: non-regular files, symlinks, and directories that changed while opening (`os.SameFile` mismatch) are refused; `ReadFile` enforces a byte limit (`ErrTooLarge`) and `ReadText` additionally requires `IsText` (`internal/fsx/root.go:285-329`). `ReadDir` prunes excluded children and treats hard-limit-excluded directories as errors rather than skippable entries (`internal/fsx/root.go:331-393`).

On Unix, `openRootNoBlock`, `openRootDirNoBlock`, and `openFileNoBlock` open targets with `O_NONBLOCK` (and `O_DIRECTORY` for directories) so a FIFO or blocking device swapped in between `Lstat` and `openat` fails or returns immediately without hanging the caller (`internal/fsx/open_unix.go:10-28`). Non-Unix builds (`!unix`) implement those three helpers by calling `root.Open` and `os.Open` directly (`internal/fsx/open_other.go:1-17`).

Path pattern matching lives in `internal/fsx/glob.go`: `Glob` compiles slash-separated patterns to `*regexp.Regexp` and caches them in `globCache` (`sync.Map`) through `CompileGlob`, `MustGlob`, `Glob.String`, `Glob.Match`, and `MatchAny` (which skips invalid patterns) (`internal/fsx/glob.go:10-74`). `globToRegexp` rejects empty strings, backslashes, empty normalized paths, unterminated character classes, and nested/unmatched/unterminated `{...}` alternatives; it translates `*`, segment-spanning `**` (including `a/**` matching `a`), `?`, `[!abc]` negation, trailing `/` directory globs, and leading `/` root anchors (`internal/fsx/glob.go:76-177`). Root tests also verify that unexpected directories and non-directory intermediate segments are rejected before opening (`internal/fsx/fsx_test.go:691-731`), and on `darwin || linux` that FIFOs and Unix domain sockets fail without blocking across `ReadFile`, `ReadText`, `HashFile`, `ReadDir`, `Files`, and intermediate parents, including `Open` with a FIFO `.gitignore` (`internal/fsx/root_special_unix_test.go:44-185`).

## Git plumbing

`Repo` captures the work tree (`Top`), its git dir, and the shared `CommonDir` (which differs for linked worktrees); `Find` obtains all three in one `git rev-parse` call (`internal/gitx/gitx.go:55-105`). `HooksDir` honors `core.hooksPath` and resolves any `..` parent through symlinks but deliberately leaves the final component unresolved so a hook-file fingerprint can refuse a symlinked hook (`internal/gitx/gitx.go:279-318`). `ListFiles` runs `ls-files -z --cached --others --exclude-standard --deduplicate` (deleted tracked files may be listed; callers check existence) while `TrackedFiles` runs bare `ls-files -z --cached` for the ignore engine's tracking semantics (`internal/gitx/gitx.go:336-358`).

`Repo.AddDetachedWorktree` checks out a commit into an isolated detached worktree (`git worktree add --detach --quiet`) with `core.hooksPath` pointed at a temporary empty directory so neither RepoWiki nor third-party `post-checkout` hooks run on internal snapshots, then resolves symlinks on `wt.Top`; `Repo.RemoveWorktree` and `Repo.PruneDetachedWorktrees` clean up worktrees using `context.WithoutCancel` timeouts, falling back to `os.RemoveAll` and `git worktree prune` (`internal/gitx/worktree.go:11-79`).

Git plumbing tests verify linked-worktree discovery (`LinkedWorktree`, shared `CommonDir`, `GitDir` under `CommonDir`) and command-naming `Run` errors with `GIT_CONFIG_GLOBAL`/`GIT_CONFIG_SYSTEM` isolated to `os.DevNull` (`internal/gitx/gitx_test.go:381-420`), NUL-delimited parsing in `splitZ` and `parseNameStatus` including renames, copies, truncated records, and empty segments (`internal/gitx/gitx_unit_test.go:8-71`), and `trimGitPathLine` / `HooksDir` handling of trailing spaces, legal Unix trailing CRs, CRLF/LF trimming, and empty `core.hooksPath` resolving to `repo.Top` (`internal/gitx/hooks_path_test.go:12-117`).

## Atomic writes and platform variants

`atomicfs.WriteFile` creates a `.tmp-<name>-*` sibling, writes, `Sync`s the file, chmods, atomically replaces the target, then `SyncDir`s the containing directory (`internal/atomicfs/atomicfs.go:17-53`). The root variant `WriteFileInRoot` only writes a single leaf name inside a pinned root, refuses symlink/irregular existing targets via `Lstat`, allocates the temp name with `O_EXCL` plus random suffix, and renames within the root (`internal/atomicfs/atomicfs.go:77-124`). Platform differences live in build-tagged files: Unix `replaceFile` is a plain `os.Rename` and `syncDir` fsyncs the directory handle (`internal/atomicfs/atomicfs_unix.go:7-22`); Windows uses `root.Rename` (POSIX-semantic `NtSetInformationFile` rename with replace-if-exists) and retries with bounded backoff **only when contention is positively identified** (never for permanent ACL denials), with a 12-attempt cap and a 2-attempt zero-sleep recheck window for cleared sharing conflicts; `SyncDir` on Windows only verifies the directory exists and claims no durability guarantee (`internal/atomicfs/atomicfs_windows.go:17-59`). Entry file modes account for this too: `PublishedEntryState` reports `0o666` on Windows instead of Unix rwx bits, since Windows reports the DOS writable attribute (`internal/store/store.go:464-471`).

On Windows, `TestWindowsContentionClassificationAndACLDenial` verifies that `classifyContention` separates an active non-`FILE_SHARE_DELETE` reader (`contentionConfirmed`) and a cleared probe (`contentionProbeCleared`) from read-only attributes and permanent source/destination NTFS `DELETE` ACL denials (`contentionNone`) (`internal/atomicfs/atomicfs_windows_test.go:36-104`). `TestCrossProcessAtomicReplaceUnderConcurrentReaders` spawns the test binary as a reader in both `root` and `raw` modes across a `ready`/`stop` handshake while alternating `WriteFile` and `WriteFileInRoot` and confirming no leftover `.tmp-` files remain (`internal/atomicfs/atomicfs_test.go:345-456`), with `!windows` builds stubbing `isRawReaderSharingViolation` to `false` (`internal/atomicfs/atomicfs_unix_test.go:1-7`).

## Secret redaction and export safety

`secrets.Scan` is deliberately biased toward flagging — a false positive costs a rewrite, a false negative leaks a key. It matches twelve regex rules (private-key blocks, AWS/GitHub/GitLab/Slack/OpenAI/Google/Stripe tokens, JWT, URL-embedded credentials, `password=`/`api_key=`-style assignments); the last three classes also require the captured value to pass `looksRandom` (mixed letters/digits, entropy ≥ 3.3) so placeholders like `your-password-here` are skipped, and findings are redacted to their first four characters (`internal/secrets/secrets.go:1-66, 68-109`).

Export output is written through a confined `exportRoot`: symlink targets and non-directories are refused up front; a missing target is created through the deepest existing ancestor and re-verified with `EvalSymlinks` plus `os.SameFile` against the visible path so a concurrent directory swap is detected (`internal/export/root.go:45-116`). Each `writeFile` pins the parent directory, writes to a temp file inside it, syncs, then renames only if the destination is unchanged since the pre-check ("destination changed during export"), and refuses non-regular targets (`internal/export/root.go:305-373`).

`Export` writes a snapshot as `FormatMarkdown` (`<id>.md` pages rendered by `renderPage` with a freshness note after front matter, plus `"index.md"` from `renderIndex`) or `FormatJSON` (`"knowledge.json"`), alongside a `"rwiki-export.json"` marker (`MarkerName`) recording `Owned` SHA-256 digests (`stampFile`). It refuses destinations inside `.rwiki`, refuses non-empty directories without a valid marker unless `Options.Force` is set (`ErrNotEmpty`), omits entries with `eng.Verify` errors while listing them in `Invalid`, attaches `eng.Freshness`, and prunes obsolete owned outputs via `target.prune` (`internal/export/export.go:78-150`, `internal/export/export.go:151-217`).

Export tests verify that pruning ignores user edits, legacy markers lacking digests, symlinked parents, and unsafe manifest paths (`internal/export/confinement_test.go:72-144`), that `checkOutputName`, mid-export directory replacement detection (`pinDir`/`checkPinned`), and Windows NTFS junction targets are rejected (`internal/export/root_test.go:9-53`, `internal/export/junction_windows_test.go:14-28`), and that user files survive re-export and `Options.Force` into markerless directories while entries with mismatched header ids or invalid filenames are skipped and reported in `res.Invalid` (`internal/export/export_test.go:41-129`).

## Publication flow

```mermaid
flowchart TD
  C[[]Change] --> P[Store.Publish]
  P --> L[lockInRoot: flock on .txn/lock]
  L --> R[recoverInRoot: finish/discard pending txns]
  R --> CK[check Check revisions → ErrConflict]
  CK --> ST[stage new/ files via atomicfs.WriteFileInRoot]
  ST --> BK[prepare full backup set]
  BK --> MF[install manifest.json atomically]
  MF --> AP[applyInRoot: rename into .rwiki/knowledge]
  AP --> CR[crash mid-apply → txn stays pending]
  CR -.next Publish or Recover.-> R
```

## Pitfalls

- Revision strings: `""` means "must not exist", `"unreadable"` is a literal marker, never a real revision — condition a delete only against `""` (`internal/store/store.go:498-559`).
- Do not add a retry loop around `Store.Publish` without re-reading the revision; `ErrConflict` means concurrent writer state, not a transient error (`internal/store/store.go:498-559`).
- `Root.Clean`'s Windows alias checks are gated by the `windowsNames` variable (a variable, not just the build tag, so tests exercise them everywhere); keep it that way if extending path validation (`internal/fsx/root.go:103-126`).
- Git-only ignore tiers must keep applying to untracked files only; RepoWiki tiers apply even to tracked files — mixing that up silently changes exclusion of committed files (`internal/fsx/ignore.go:19-105`).
- On Windows, `atomicfs.SyncDir` guarantees nothing about directory-entry durability; code must not rely on post-rename durability there (`internal/atomicfs/atomicfs_windows.go:44-59`).
- Ignore-file refusals must stay content-free: only tier + sanitized reason may be recorded in `RefusedIgnoreSource` (`internal/fsx/ignore.go:19-105`).
- On Windows, `flock` locks sentinel byte `0x7FFFFFFF` (`windowsLockOffsetLow`) rather than byte 0 so mandatory `LockFileEx` locking never blocks read-only observers from reading lock metadata; any lock user targeting another byte offset will not mutually exclude RepoWiki (`internal/flock/flock_windows.go:12-89`).
- `Export` never prunes files without matching `Owned` size/SHA-256 records in the prior rwiki-export.json marker, leaving legacy markers, manually edited pages, and unowned files intact (`internal/export/confinement_test.go:72-144`).
- `AddDetachedWorktree` suppresses `post-checkout` hooks by setting `core.hooksPath` to an empty temp directory; any new internal checkout helper must preserve this so snapshot operations do not trigger hooks (`internal/gitx/worktree.go:11-79`).
