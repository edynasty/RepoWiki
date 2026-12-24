---
schema: 1
id: git-sync-and-hooks/wiki-sync-and-manifest
kind: workflow
title: Wiki Sync, Config, and Manifests
summary: Documents RepoWiki's three sync modes (local, in-repo, git-branch), target types, machine-local roles, config layering across .rwiki/config.yaml and sync-local.json, target safety validation, migration checks, sync operations (status, pull, push, test, config, migrate-check, history, preview), manifest provenance, and three-way catalog.json merging. Read before changing sync configuration, remote transport, or Wiki reconciliation rules.
tags:
  - sync
  - config
  - manifest
  - catalog-merge
  - git-branch
  - validation
  - baseline
scope:
  - /internal/sync/
sources:
  - path: internal/sync/config.go
    lines: 24-105
    hash: 3322e4b50b0793bc
    anchor: 478df0e8e4b3991a
  - path: internal/sync/config.go
    lines: 132-218
    hash: 3322e4b50b0793bc
    anchor: 881bad369397fa17
  - path: internal/sync/config.go
    lines: 223-295
    hash: 3322e4b50b0793bc
    anchor: 0d8df003a630537f
  - path: internal/sync/config.go
    lines: 492-559
    hash: 3322e4b50b0793bc
    anchor: f423b65c4977758e
  - path: internal/sync/config.go
    lines: 297-339
    hash: 3322e4b50b0793bc
    anchor: 4e58a45122137744
  - path: internal/sync/config.go
    lines: 342-389
    hash: 3322e4b50b0793bc
    anchor: 6434f84fc4d96926
  - path: internal/sync/config.go
    lines: 391-443
    hash: 3322e4b50b0793bc
    anchor: d64591f80d2abc6a
  - path: internal/sync/config.go
    lines: 447-490
    hash: 3322e4b50b0793bc
    anchor: 88a8f3e42280e4ca
  - path: internal/sync/transport.go
    lines: 26-44
    hash: 4294c0a209ca80a3
    anchor: fdea4ab3b219d604
  - path: internal/sync/transport.go
    lines: 120-149
    hash: 4294c0a209ca80a3
    anchor: 788235f615f6bd64
  - path: internal/sync/status.go
    lines: 26-79
    hash: 131fd65be9dd8897
    anchor: 817254fcf33aa547
  - path: internal/sync/status.go
    lines: 110-165
    hash: 131fd65be9dd8897
    anchor: f323186af93dd833
  - path: internal/sync/status.go
    lines: 166-238
    hash: 131fd65be9dd8897
    anchor: 2345faa28a49a7a6
  - path: internal/sync/status.go
    lines: 241-310
    hash: 131fd65be9dd8897
    anchor: 918f2c860790f0a1
  - path: internal/sync/status.go
    lines: 313-356
    hash: 131fd65be9dd8897
    anchor: 5c274a2d4d1bfb48
  - path: internal/sync/status.go
    lines: 359-430
    hash: 131fd65be9dd8897
    anchor: 9515935ece4492e1
  - path: internal/sync/transport.go
    lines: 151-262
    hash: 4294c0a209ca80a3
    anchor: a38ac9f18c65706c
  - path: internal/sync/transport.go
    lines: 264-335
    hash: 4294c0a209ca80a3
    anchor: 6e60dfa1d305d187
  - path: internal/sync/transport.go
    lines: 336-435
    hash: 4294c0a209ca80a3
    anchor: f8dbe05ac63c7b20
  - path: internal/sync/transport.go
    lines: 671-707
    hash: 4294c0a209ca80a3
    anchor: b0aa0794f758ea24
  - path: internal/sync/transport.go
    lines: 438-515
    hash: 4294c0a209ca80a3
    anchor: 68593516a49b9da1
  - path: internal/sync/transport.go
    lines: 516-595
    hash: 4294c0a209ca80a3
    anchor: 0aaf0120d77022c2
  - path: internal/sync/transport.go
    lines: 596-670
    hash: 4294c0a209ca80a3
    anchor: ab1f6fa90967adb8
  - path: internal/sync/config.go
    lines: 573-592
    hash: 3322e4b50b0793bc
    anchor: 7f1b271364817df1
  - path: internal/sync/transport.go
    lines: 728-878
    hash: 4294c0a209ca80a3
    anchor: 2cf3f5a0964f7868
  - path: internal/sync/manifest.go
    lines: 18-77
    hash: 09ec58b50f79acf4
    anchor: 6566373cf91707b9
  - path: internal/sync/manifest.go
    lines: 81-129
    hash: 09ec58b50f79acf4
    anchor: 0dc25898556523df
  - path: internal/sync/catalog_merge.go
    lines: 27-105
    hash: 59bd5f655efd5b1e
    anchor: 4d153e16bbbae893
  - path: internal/sync/catalog_merge.go
    lines: 106-190
    hash: 59bd5f655efd5b1e
    anchor: 63da4622326c8697
  - path: internal/sync/catalog_merge.go
    lines: 192-265
    hash: 59bd5f655efd5b1e
    anchor: f4ef96c5ceb40213
related:
  - git-sync-and-hooks
  - git-sync-and-hooks/git-plumbing-and-worktrees
  - git-sync-and-hooks/git-hooks-and-event-journal
  - git-sync-and-hooks/merge-driver-and-conflicts
  - cli-interface
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:10:37Z"
scope_state:
  files: 8
  hash: 743300f939923159
---

## Architecture and State Flow

`internal/sync` separates team-shared topology from machine-local authorization, validates remote targets before mutating or cloning, tracks code provenance in `manifest.json`, and reconciles `knowledge/**/*.md` and `catalog.json` against a per-target `SyncBaseline`.

```mermaid
flowchart LR
  Shared[".rwiki/config.yaml"] --> Load["LoadEffectiveConfig"]
  Local["StateDir()/sync-local.json"] --> Load
  HookCfg["rwiki.hooks.branches"] --> Load
  Load --> Norm["normalizeEffectiveConfig / ValidateConfig"]
  Norm --> Save["SaveEffectiveConfig"]
  Save --> Shared
  Save --> Local
  Save --> HookCfg
  Save --> Excl["CommonDir/info/exclude"]
  Norm --> Ops["Push / Pull / InspectStatus / TestConnection / History"]
  Ops --> Target["in-repo branch or git-branch target"]
  Ops --> Manifest["RefreshManifest (manifest.json)"]
  Ops --> Merge["MergeCatalogThreeWay (catalog.json)"]
  Ops --> Base["SyncBaseline (sync-baseline.json)"]
```

## Modes, Targets, Roles, and Configuration

Three storage modes, two `git-branch` target types, and three per-machine roles are defined as constants (`internal/sync/config.go:24-105`):

- **Modes**: `local` (`ModeLocal`), `in-repo` (`ModeInRepo`), and `git-branch` (`ModeGitBranch`).
- **Target types** (for `git-branch`): `same-repo-branch` (`TargetSameRepoBranch`, default branch `rwiki-docs`, default remote `origin`) and `external-repo` (`TargetExternalRepo`).
- **Roles**: `reader` (`RoleReader`), `maintainer` (`RoleMaintainer`), and `publisher` (`RolePublisher`).

`LoadEffectiveConfig` merges defaults, `.rwiki/config.yaml` (`Sync`), machine-local `StateDir()/sync-local.json` (`LocalConfig`), and local `rwiki.hooks.branches` via `hooks.ConfiguredBranches` (`internal/sync/config.go:132-218`):

- `ModeOverride` applies when resolved `Mode` is still `local`; `TargetTypeOverride`, `RemoteOverride`, `RemoteURLOverride`, `BranchOverride`, and `SourceBranchOverride` apply only when `p.Config == nil || p.Config.Sync == nil` (for example, on a fresh clone before the first pull).
- Hook branches prefer `hooks.ConfiguredBranches`, fall back to `HookBranchesOverride` when `.rwiki/config.yaml` sets none, and finally default to `[SourceBranch]`.
- `EffectiveConfig` initializes `AutoEvolve: true`, then assigns `cfg.AutoEvolve = lc.AutoEvolve` unconditionally, so a missing `sync-local.json` yields `AutoEvolve: false`.

`SaveEffectiveConfig` normalizes and validates the configuration before persisting to four locations (`internal/sync/config.go:223-295`):

1. `.rwiki/config.yaml` (when `p.Initialized` is true): stores only `Mode`, `SourceBranch`, and `HookBranches` for `local` mode, or full topology fields for `in-repo` and `git-branch`.
2. `StateDir()/sync-local.json`: written atomically (`0o600` in a `0o700` dir) with role, auto flags, `ExcludeLocally`, and topology overrides.
3. Local Git config `rwiki.hooks.branches`: updated via `hooks.SetBranches`.
4. `<CommonDir>/info/exclude`: `upsertExcludeBlock` writes the `# >>> rwiki-exclude >>>` / `# <<< rwiki-exclude <<<` marker block when `ModeGitBranch && ExcludeLocally`; otherwise `removeExcludeBlock` strips it (`internal/sync/config.go:492-559`).

`normalizeEffectiveConfig` defaults empty `Branch` to `main` for `external-repo` or `rwiki-docs` otherwise, falls back invalid `Role` to `maintainer`, normalizes `HookBranches` via `hooks.ParseBranches`, and enforces `reader` guardrails by forcing `AutoUpdate`, `AutoPush`, `AutoCheckRemote`, and `AutoCommitInRepo` to `false` (`internal/sync/config.go:297-339`). `RoleMaintainer` and `RolePublisher` are not differentiated inside `internal/sync`.

## Target Safety Validation and Migration Checks

`ValidateConfig` checks mode and role and delegates `git-branch` validation to `ValidateTarget` (`internal/sync/config.go:342-389`):

- Rejects invalid branch names via `validateBranchName` (empty, leading `-` or `/`, trailing `/` or `.lock`, `..`, `@{`, whitespace, control, or glob characters).
- In `same-repo-branch` mode (or empty `TargetType`), checks `validateRemoteName` (`^[A-Za-z0-9._-]+$`, no leading `-`) and refuses code branches: `main`, `master`, `dev`, `develop`, `head`, `release/*` (case-insensitive), the currently checked-out branch (`p.Git.Branch`), and the repository default branch (`p.Git.DefaultBranch`).
- In `external-repo` mode, calls `ValidateRemoteURL`, which rejects empty strings, leading `-`, `\r`, `\n`, `\x00`, `ext::`, and `file://`, allowing only SCP-style `user@host:path` (`scpURLRe`) or `https`, `http`, and `ssh` URLs with a non-empty host (`internal/sync/config.go:391-443`).

`resolveRemoteURL` re-validates `RemoteURL` for `external-repo` or reads `repo.RemoteURLByName` for `same-repo-branch` (`internal/sync/config.go:492-559`). `CheckMigration` (`migrate-check`) performs read-only pre-switch diagnostics: it marks non-Git directories safe only for `local`, collects tracked `.rwiki/` paths and dirty Wiki changes, warns on tracked files when switching to `git-branch`, and returns `SuggestedCommands` (`rwiki sync push` and `git rm -r --cached .rwiki`) without ever deleting or untracking files (`internal/sync/config.go:447-490`).

## Workflow Operations

All remote-writing operations operate under `StateDir()/sync.lock` (15 s timeout via `acquireSyncLock`) and track reconciled state per `remoteURL::branch` in `StateDir()/sync-baseline.json` (`SyncBaseline`) (`internal/sync/transport.go:26-44`, `internal/sync/transport.go:120-149`).

| Operation | Entry Point | Behavior |
|---|---|---|
| `config` | `LoadEffectiveConfig`, `SaveEffectiveConfig` | Resolves, validates, and persists shared/local config, hook branches, and exclude block (`internal/sync/config.go:132-218`, `internal/sync/config.go:223-295`). |
| `migrate-check` | `CheckMigration` | Reports tracked/dirty `.rwiki/` files and safe migration commands (`internal/sync/config.go:447-490`). |
| `status` | `InspectStatus` | Populates `StatusReport` with branch/remote metadata, local `merge.rwiki.driver` check, tracked `.rwiki/` count, unmerged conflicts, `force-regenerate.json` IDs, and preview entries (`internal/sync/status.go:26-79`, `internal/sync/status.go:110-165`). Compares manifest commit/tree hash, `SyncBaseline` (in `git-branch`) or `p.Git.Status`, branch divergence, and `SourceTreeHash`-gated `BehindCommits` (`internal/sync/status.go:166-238`). Checks catalog drift or pending plan tasks, optionally runs `ls-remote` when `CheckRemote` is true, and assigns status in precedence: `conflict` > `updating` > `local` (`outdated`/`local_only`) > `remote_ahead` > `branch_diverged` > `outdated` > `local_modified` > `synced` (`internal/sync/status.go:241-310`). |
| `test` | `TestConnection` | Validates config and verifies remote reachability via `ls-remote --heads` for `in-repo` and `git-branch`, reporting `BranchExists` (`internal/sync/status.go:313-356`). |
| `history` | `History` | Returns up to 100 commits (invalid limits default to 20) from a shallow bare clone in `git-branch` mode or `git log -- <wikiPath>` otherwise (`internal/sync/status.go:359-430`). |
| `preview` | `ListPreviewEntries`, `CleanPreview` | Lists or removes the per-branch local preview overlay (`internal/sync/status.go:359-430`). |
| `push` | `Push` | `in-repo` (`pushInRepo`) aborts on merge/rebase in progress or staged non-Wiki paths (only `.rwiki/` and `.gitattributes` allowed), refreshes `manifest.json`, stages `existingWikiPaths`, commits, and pushes with `-u <remote> <branch>` fallback (`internal/sync/transport.go:151-262`). `git-branch` (`pushGitBranch`) validates target, sets `eng.DisablePreviewOverlay = true`, refreshes manifest, shallow-clones `cfg.Branch` (or initializes an orphan branch after verifying `ls-remote`), reconciles, retries once on non-fast-forward via `fetch` + `reset --hard FETCH_HEAD`, never force-pushes, and mirrors back remote-only files and `SyncBaseline` (`internal/sync/transport.go:264-335`, `internal/sync/transport.go:336-435`). |
| `pull` | `Pull`, `PullIntoProject` | `in-repo` (`pullInRepo`) runs `git pull --ff-only` and refreshes the catalog (`internal/sync/transport.go:671-707`). `git-branch` shallow-clones `cfg.Branch`, invalidates baseline if `TargetKey` differs, detects conflicts on unmanaged dual-side edits or unmanaged edits to remotely deleted files unless `opts.Force` (`internal/sync/transport.go:438-515`, `internal/sync/transport.go:516-595`), materializes missing `.rwiki/config.yaml` and `.rwiki/.gitignore` on fresh clones, writes knowledge atomically, merges `catalog.json` when baseline exists and `!opts.Force`, writes `manifest.json`, ensures the exclude block, and saves `SyncBaseline` (`internal/sync/transport.go:596-670`). |

During `git-branch` pushes, `reconcileForPush` resolves dual-side edits cleanly (local wins) only when both files pass `isManagedMarkdownBytes`—checking YAML frontmatter up to `\n---` or 16,384 bytes for `managed: true` (`internal/sync/config.go:573-592`). Otherwise it aborts with `Conflicts`. Remote-only additions or edits are placed in `mirrorBack`, `catalog.json` is three-way merged, `config.yaml`, `manifest.json`, and `GenerateWikiREADME` output are written to the temp clone, and `mirrorBackAndSaveBaseline` persists the reconciled state locally (`internal/sync/transport.go:728-878`). Note that `scanKnowledgeDir` skips symlinks, hidden files/directories, and non-`.md` files.

## Manifest Provenance Tracking

`manifest.json` (`ManifestSchemaVersion = 1`) stores `ManifestSource{Branch, Commit, Tree}`, `Language`, `GeneratedAt`, `Pages`, and `CatalogVersion`. `ReadManifest` returns `(nil, nil)` on `fs.ErrNotExist`; `WriteManifest` fills default schema version and UTC timestamp and writes atomically (`0o644`) (`internal/sync/manifest.go:18-77`).

`RefreshManifest` returns `(nil, nil)` when the project is uninitialized; otherwise it resets the engine, counts valid entries (`it.Err == nil && it.Entry != nil`), captures `EffectiveBranch`, `Head`, and `SourceTreeHash` (deterministic hash excluding `.rwiki/` and `.gitattributes` so Wiki-only commits never trigger redundant updates), reads `CatalogVersion` from `observe.WorktreeStore` (treating `0` with non-empty `Nodes` as `1`), and writes `manifest.json` (`internal/sync/manifest.go:81-129`).

## Three-Way Catalog Merging

`MergeCatalogThreeWay(base, ours, theirs)` merges `observe.CatalogPlan` snapshots without conflict markers (`internal/sync/catalog_merge.go:27-105`, `internal/sync/catalog_merge.go:106-190`):

- **Nil handling**: two nils return an error; one nil clones and normalizes the other.
- **Edit-beats-delete & deduplication**: candidate IDs are collected deterministically (`ours` order, then new IDs from `theirs`). Nodes deleted by one side stay deleted if untouched on the other, but are kept if the surviving side differs from `base`. Newly added nodes on either side are included.
- **Concurrent edits**: `catalogNodeEqual` compares scalar fields plus sorted `Scope`, `Read`, and `Uses` (excluding `Order`). When both sides diverge (or `base` lacks the node), `mergeNodePair` picks scalars from `theirs` only if `theirs.Updated.After(ours.Updated)` (ties go to `ours`), backfills empty `Title`/`Kind`/`Brief` from the other side, ORs `Expandable`, and unions trimmed non-empty `Scope`, `Read`, and `Uses` values.
- **Plan metadata**: `SchemaVersion`, `MaxDepth`, and `BuiltDepth` take `max`; `Complete` is ORed; `CatalogVersion` increments to `max(ours, theirs) + 1`; `Language`, `Commit`, and `Updated` follow the newer plan with fallback to non-empty values or `time.Now().UTC()`.

`normalizeCatalogNodes` deduplicates trimmed non-empty IDs (first wins), clears `ParentID` and sets `Level = 0` for self-references, missing parents, or cycles (`hasParentCycle`), recomputes `Level` from the parent chain (capped at 10 steps), stably sorts by `Order` (non-positive treated as `1_000_000 + i`, tie-broken by `ID`), and renormalizes `Order` monotonically `1..N` (`internal/sync/catalog_merge.go:192-265`).

See `git-sync-and-hooks/merge-driver-and-conflicts` for how `merge=rwiki` invokes `MergeCatalogThreeWay` and `ReadManifest`/`WriteManifest` during Git merges, and `cli-interface` for CLI flags.
