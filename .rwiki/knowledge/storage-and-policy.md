---
schema: 1
id: storage-and-policy
kind: module
title: Storage, Security, and Ignore Policy
summary: Umbrella layer governing project discovery, strict .rwiki/config.yaml loading, os.Root-confined file access, the two-phase Universal Ignore Policy Engine, credential scanning, atomic file replacement, OS-backed locks, and transactional knowledge storage. Read it before modifying how RepoWiki locates repositories, filters or reads source files, enforces security boundaries, or publishes and recovers knowledge entries.
tags:
  - storage
  - security
  - ignore-policy
  - os-root
  - transactions
  - atomic-io
  - flock
  - secrets
scope:
  - /internal/store/
  - /internal/fsx/
  - /internal/project/
  - /internal/atomicfs/
  - /internal/flock/
  - /internal/secrets/
sources:
  - path: internal/project/project.go
    lines: 220-285
    hash: 473a5bb93a2ae273
    anchor: 6fb76a5f86d6223a
  - path: internal/project/config.go
    lines: 92-138
    hash: 5903826a6a769478
    anchor: f4229495a6902ea1
  - path: internal/project/project.go
    lines: 295-314
    hash: 473a5bb93a2ae273
    anchor: 952d71e6fc48dde0
  - path: internal/project/project.go
    lines: 101-137
    hash: 473a5bb93a2ae273
    anchor: 95743b953359a19d
  - path: internal/project/project.go
    lines: 28-54
    hash: 473a5bb93a2ae273
    anchor: 46293d2b9ddc3970
  - path: internal/project/config.go
    lines: 20-78
    hash: 5903826a6a769478
    anchor: ae2d96a625859702
  - path: internal/project/config.go
    lines: 140-218
    hash: 5903826a6a769478
    anchor: 539f876061f9421a
  - path: internal/project/config.go
    lines: 230-307
    hash: 5903826a6a769478
    anchor: 93e5c3505416f3b2
  - path: internal/project/project.go
    lines: 150-219
    hash: 473a5bb93a2ae273
    anchor: c0c1815bac2b9ed2
  - path: internal/fsx/root.go
    lines: 43-101
    hash: d2bd094928bb8662
    anchor: 597d109722e4ac5f
  - path: internal/fsx/root.go
    lines: 540-588
    hash: d2bd094928bb8662
    anchor: 8f4f798356e09d7e
  - path: internal/fsx/root.go
    lines: 650-712
    hash: d2bd094928bb8662
    anchor: c2e33f6ccf93491a
  - path: internal/fsx/policy.go
    lines: 10-76
    hash: 743c2ea4cf96bba5
    anchor: 0777638c28ee2b54
  - path: internal/fsx/policy.go
    lines: 113-180
    hash: 743c2ea4cf96bba5
    anchor: cbd8df6861a27ce4
  - path: internal/fsx/root.go
    lines: 129-185
    hash: d2bd094928bb8662
    anchor: 9949af542e4ff715
  - path: internal/fsx/policy.go
    lines: 290-364
    hash: 743c2ea4cf96bba5
    anchor: a8aa59559206cd62
  - path: internal/fsx/ignore.go
    lines: 1001-1056
    hash: 56c9e6e39ad1ba08
    anchor: 3ea25095161e45c6
  - path: internal/fsx/ignore.go
    lines: 22-105
    hash: 56c9e6e39ad1ba08
    anchor: 2dea4e8121f681d9
  - path: internal/fsx/ignore.go
    lines: 206-278
    hash: 56c9e6e39ad1ba08
    anchor: 0866fbdc7a46448a
  - path: internal/fsx/ignore.go
    lines: 505-547
    hash: 56c9e6e39ad1ba08
    anchor: 0a488ea246ee2ce2
  - path: internal/fsx/ignore.go
    lines: 564-632
    hash: 56c9e6e39ad1ba08
    anchor: 837eb9a0d36ca890
  - path: internal/fsx/ignore.go
    lines: 828-938
    hash: 56c9e6e39ad1ba08
    anchor: 446f484b8ed8a0a4
  - path: internal/store/store.go
    lines: 63-93
    hash: d033529e18f0cc62
    anchor: a7f4c9aca7da397c
  - path: internal/store/store.go
    lines: 114-173
    hash: d033529e18f0cc62
    anchor: b9a89cfda6efbb12
  - path: internal/store/store.go
    lines: 588-655
    hash: d033529e18f0cc62
    anchor: f075c5326733f5bb
  - path: internal/store/store.go
    lines: 656-725
    hash: d033529e18f0cc62
    anchor: b8e2a14ab4631db8
  - path: internal/store/store.go
    lines: 1000-1046
    hash: d033529e18f0cc62
    anchor: af96d1542b30b4fc
  - path: internal/store/store.go
    lines: 727-802
    hash: d033529e18f0cc62
    anchor: 8201894a663d9adf
  - path: internal/store/store.go
    lines: 1056-1126
    hash: d033529e18f0cc62
    anchor: 03026feca0a7ede0
  - path: internal/atomicfs/atomicfs.go
    lines: 55-145
    hash: 319e007d26deef6a
    anchor: 34ebcca3bd248051
  - path: internal/flock/flock.go
    lines: 61-171
    hash: eac3b13c84379030
    anchor: e8bffa2c90ad51d6
  - path: internal/secrets/secrets.go
    lines: 13-109
    hash: 2412c2a84c2775dc
    anchor: 66a29321b39598ce
related:
  - architecture
  - storage-and-policy/project-discovery-and-config
  - storage-and-policy/ignore-policy-and-secrets
  - storage-and-policy/transactional-knowledge-store
  - storage-and-policy/atomic-io-and-file-locking
  - knowledge-engine/knowledge-entry-contract
  - git-sync-and-hooks/git-plumbing-and-worktrees
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:03:08Z"
scope_state:
  files: 32
  hash: adf09cc9cdacc7f6
---

## Responsibility and Module Boundaries

Six packages form RepoWiki's trusted boundary for repository access and durable knowledge persistence. `internal/project` resolves project roots, per-user state directories, and untrusted `.rwiki/config.yaml` files; `internal/fsx` confines every read, directory walk, and ignore decision through `os.Root` and a two-phase ignore engine; `internal/store` owns atomic multi-file publications and crash recovery under `.rwiki/knowledge/` and `.rwiki/.txn/`; `internal/atomicfs` and `internal/flock` supply crash-safe leaf replacement and kernel-released exclusive locks; and `internal/secrets` scans text for leaked credentials before content enters entries or prompts.

```mermaid
flowchart TD
    PROJ["internal/project (Discover, LoadConfig, Project.Policy)"]
    FSX["internal/fsx (Root, os.Root, Policy, ignoreEngine)"]
    STORE["internal/store (Store, Publish, Recover, applyInRoot)"]
    ATOMIC["internal/atomicfs (WriteFileInRoot, SyncRoot)"]
    FLOCK["internal/flock (AcquireInRoot, TryLockInRoot, HeldInRoot)"]
    SEC["internal/secrets (Scan, looksRandom, redact)"]
    GITX["internal/gitx (external collaborator)"]
    KNOW["internal/knowledge (external collaborator)"]

    PROJ -->|OpenRealDir, ReadRegularInRoot, Open| FSX
    PROJ -->|Find, TrackedFiles, GlobalExcludesFile| GITX
    PROJ -->|Init, SaveConfig| ATOMIC
    STORE -->|OpenRealDir, ReadRegularStateInRoot, HashBytes| FSX
    STORE -->|WriteFileInRoot, SyncRoot| ATOMIC
    STORE -->|AcquireInRoot| FLOCK
    STORE -->|ValidID, FileName, Parse| KNOW
    SEC -.->|content scan before prompt or entry publish| FSX
```

Detailed package-level contracts live in the linked child entries under `related`.

## Project Discovery, Configuration, and State Keying

`Discover` (`internal/project/project.go:220-285`) resolves and symlink-evaluates the starting directory, locates an enclosing Git work tree via `gitx.Find`, and walks upward—bounded by `git.Top` when present—to pick the nearest ancestor passing `hasProjectConfig` (`internal/project/config.go:92-138`), allowing multiple projects inside a monorepo. Outside Git, the starting directory becomes an uninitialized root; if a discovered root falls outside `git.Top`, `Project.Git` is cleared.

`Home` (`internal/project/project.go:295-314`) resolves per-user state storage from `$RWIKI_HOME`, `%LocalAppData%\rwiki` on Windows, `$XDG_STATE_HOME/rwiki`, or `~/.local/state/rwiki`. `Project.StateDir` (`internal/project/project.go:101-137`) keys derived state by a sanitized directory basename plus the first 6 bytes of SHA-256 over `Project.Root`; `PreviewDir` and `PreviewKnowledgeDir` isolate branch previews beneath `previews/` using a truncated slug and 4-byte SHA-256 suffix. For detached worktrees, `Project` accepts `StateDirOverride`, `StoreDirOverride`, `CacheKeyRoot`, and `BranchOverride` (`internal/project/project.go:28-54`).

`Config` and `SyncConfig` (`internal/project/config.go:20-78`) treat `.rwiki/config.yaml` as untrusted repository content capped at `maxConfigBytes` (1 MiB) and format `ConfigVersion` 1. `LoadConfig` (`internal/project/config.go:140-218`) reads through `fsx.OpenRealDir` and `fsx.ReadRegularInRoot`, decodes with `yaml.Decoder.KnownFields(true)`, requires exactly one YAML document, rejects future versions, compiles `Exclude`, `Include`, and `Modules` globs, and validates `IgnoreFiles` via `fsx.Clean`. Parse failures pass through `sanitizeConfigYAMLError` (`internal/project/config.go:92-138`) to retain line numbers and unknown field names without echoing scalar values. `SaveConfig` (`internal/project/config.go:140-218`) writes via `atomicfs.WriteFileInRoot`; `Project.Init` (`internal/project/config.go:230-307`) idempotently creates `.rwiki/{config.yaml,knowledge/,.gitignore}` through pinned handles and, with `InitOptions.Private`, appends the project `.rwiki/` path to `<git-common-dir>/info/exclude`.

`Project.Policy` (`internal/project/project.go:150-219`) populates `fsx.IgnoreOptions` from `Config` and Git metadata. `resolveGitGlobalIgnore` respects `GIT_CONFIG_GLOBAL=/dev/null` and sets `GitGlobalConfigError` rather than falling back when Git's path lookup fails. `Project.OpenRoot` passes that policy to `fsx.Open` so discovery, reads, and citation checks share identical rules.

## Confinement and Universal Ignore Policy Engine

`internal/fsx` is the sole gateway to repository files. `Open` opens the target directory via `os.OpenRoot`, attaches a loaded `Policy` if absent, and defaults `MaxReadBytes` to `DefaultMaxReadBytes` (256 KiB); `Clean` rejects NUL bytes, backslashes, leading slashes, absolute or drive-prefixed paths, `..` traversal, and Windows alias forms (`internal/fsx/root.go:43-101`). `OpenRealDir`, `OpenRootReadOnly`, and `OpenRootDirReadOnly` (`internal/fsx/root.go:540-588`) open handles without following links or blocking on Unix FIFOs/devices. `ReadRegularStateInRoot` (`internal/fsx/root.go:650-712`) checks every parent directory and the leaf via `Lstat`, opens non-blockingly, re-verifies `IsRegular` and `os.SameFile`, and reads bounded by `maxBytes`.

Policy evaluation runs in two phases (`internal/fsx/policy.go:10-76`, `internal/fsx/policy.go:113-180`):

- **Phase 1 (non-overridable hard limits):** `Root.Explain` checks `Clean` (`outside`) and walks every path segment with `Lstat` for symlinks or irregular reparse points (`symlink`) (`internal/fsx/root.go:129-185`). `normalizeSecurityPath` strips platform prefixes, Windows trailing dots/spaces, and alternate data streams before `hardLimit` checks `isInternalSegment` (`internal`: `.git`, `.hg`, `.svn`, `.jj`, `.rwiki`, `.repowiki`) and `DefaultSecretPatterns` minus `secretAllow` (`secret`) (`internal/fsx/policy.go:290-364`, `internal/fsx/ignore.go:1001-1056`). Neither ignore negations nor `include` rules can override Phase 1.
- **Phase 2 (10-tier layered ignore rules):** `IgnoreTier` orders `TierGenerated` (1) through `TierConfig` (10), with `isGitOnlyTier` distinguishing Git tiers (`git_global`, `git_local`, `gitignore`) from RepoWiki tiers (`ignore_file`, `dot_ignore`, `rgignore`, `repowikiignore`, `rwikiignore`, `configured`) (`internal/fsx/ignore.go:22-105`). `buildIgnoreEngine` collects tracked paths, Git global/local excludes, optional `ignore_files`, monorepo ancestor files, nested ignore files, and config rules (`internal/fsx/ignore.go:206-278`), recording sanitized rejections in `RefusedSources` (`RefusedIgnoreSource`). Project-controlled rule files go through `readConfinedIgnoreFile` (`internal/fsx/ignore.go:505-547`) under full Phase 1 limits, `os.Root`, and a 2 MiB cap; Git-designated files use `readTrustedGitIgnoreFile` (`internal/fsx/ignore.go:564-632`), exempting only canonical `<resolved-git-common-dir>/info/exclude` from the internal-metadata check while still enforcing secret, regular-file, `os.SameFile`, and 2 MiB checks. `evaluate` and `evalSingle` (`internal/fsx/ignore.go:828-938`) check ancestor directories first, evaluate `nonGitRules` for Git-tracked files (keeping RepoWiki tiers effective even on tracked files), honor higher-tier negations (`higherTierInclude`), and apply last-match-wins precedence. `shouldPruneDir` avoids pruning directories containing tracked files or potential higher-tier negations, and `PromptSummary` formats bounded guidance (`internal/fsx/ignore.go:1001-1056`).

## Transactional Knowledge Store, Atomic I/O, and Locking

`Store` (`internal/store/store.go:63-93`) manages `Dir` (`.rwiki/knowledge`), `TxnDir` (`.rwiki/.txn`), optional `BackupDir` (`KeepBackups` defaulting to 20), and `LockTimeout` (defaulting to 10s), exposing sentinels `ErrNotFound`, `ErrBusy`, and `ErrUnsafe` (plus `ErrConflict` for conditional writes) and 4 MiB limits (`MaxEntryBytes`, `maxManifestBytes`). `openProjectRoot` (`internal/store/store.go:114-173`) requires `Dir` and `TxnDir` to share a verified real `.rwiki` `*os.Root` and immediately refuses symlinked or non-directory `knowledge/` or `.txn/`.

In `Publish` (`internal/store/store.go:588-655`, `internal/store/store.go:656-725`):
1. Validate unique IDs, `knowledge.ValidID`, `MaxEntryBytes`, and absence of parent-entry/child-directory collisions.
2. Acquire `.txn/lock` via `flock.AcquireInRoot`, then run `recoverInRoot` before checking optimistic `Change.Check` revisions (`ErrConflict`).
3. Marshal and bound `manifest.json` (`maxManifestBytes`), stage puts under `.txn/<id>/new/<n>` via `atomicfs.WriteFileInRoot`, and validate via `checkManifestInRoot`.
4. Capture pre-image backups (`prepareBackups`) before commit; any failure discards only this writer's backup set and staging directory.
5. Atomically write `manifest.json` as the commit point via `atomicfs.WriteFileInRoot`.
6. Execute `applyInRoot` (`internal/store/store.go:1000-1046`): re-verify parent chains, replace targets via confined `projectRoot.Rename` (replacing a leaf link itself rather than following it), remove deleted files and empty parent directories, close handles inside `.txn/<id>` (required on Windows), remove the transaction directory, sync `txnRoot`, and prune backups.

`Recover` (`internal/store/store.go:656-725`) locks `.txn/lock` and runs `recoverInRoot` (`internal/store/store.go:727-802`), which discards uncommitted staging directories lacking `manifest.json`, rolls valid committed manifests forward (preparing backups for legacy transactions lacking them), and renames invalid or unbackable (`fsx.ErrTooLarge`) manifests to `*.corrupt`. `backupRegularInRoot` and `pruneBackups` (`internal/store/store.go:1056-1126`) ignore missing or unsafe targets, keep the first backup per publication ID, and retain the newest timestamp-sorted backups.

Supporting primitives enforce durability and concurrency without stale-lock files:
- `internal/atomicfs` (`internal/atomicfs/atomicfs.go:55-145`): `WriteFileInRoot` rejects symlink/non-regular existing targets, allocates `.tmp-<base>-<hex>` with up to 10 `O_EXCL` attempts, executes `Sync`, `Close`, and `Chmod`, re-checks the target via `Lstat`, replaces the leaf, and calls `SyncRoot` (a no-op on Windows where directory handles cannot be fsynced).
- `internal/flock` (`internal/flock/flock.go:61-171`): `TryLockInRoot` rejects non-regular targets, retries transient macOS `ENOENT` up to 8 times during concurrent `O_CREAT`, verifies `os.SameFile` both before and after acquiring the OS lock (`flock` on Unix, `LockFileEx` on Windows), and leaves the lock file in place on `Unlock` so waiters never split across inodes. `HeldInRoot` performs a nonblocking read-only shared probe, and `AcquireInRoot` retries with 5 ms to 100 ms exponential backoff.

## Content Credential Scanning

`internal/secrets` (`internal/secrets/secrets.go:13-109`) complements path-based exclusions by scanning text line by line in `Scan`, returning `Finding` values (`Rule`, `Line`, `Redacted`). Eleven compiled rules catch private key headers, AWS access keys, GitHub/GitLab/Slack tokens, OpenAI-style keys, Google API keys, Stripe live keys, JWTs, URL credentials, and assigned secrets. The `url-credentials` and `assigned-secret` rules require `looksRandom` to filter placeholders: length >= 12, at least one letter and one digit, and Shannon entropy >= 3.3. `redact` masks values to `****` (length <= 4) or the first 4 characters plus 8 asterisks.

## Pitfalls

- `internal/store` guarantees atomic single-file renames and crash recovery, not multi-file snapshot isolation for concurrent readers (`internal/store/store.go:114-173`, `internal/store/store.go:656-725`).
- In Git repositories, `.gitignore`, `git_global`, and `git_local` do not exclude Git-tracked files from RepoWiki; use `.rwikiignore`, `.repowikiignore`, or `.rwiki/config.yaml` `exclude` instead (`internal/fsx/ignore.go:828-938`).
- Never bypass `os.Root` or `Lstat`/`os.SameFile` checks when reading `.rwiki/` or ignore files; a symlink inside the project root defeats name-based policy checks (`internal/fsx/root.go:650-712`, `internal/fsx/ignore.go:505-547`).
- Removing a lock file after `Unlock` breaks mutual exclusion across waiters (`internal/flock/flock.go:61-171`).
