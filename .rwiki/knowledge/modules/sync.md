---
schema: 1
id: modules/sync
kind: module
title: internal/sync
summary: Manages RepoWiki synchronization across local, in-repo, and dedicated git-branch modes, combining team-shared config with machine-local authority, 3-way knowledge and catalog reconciliation, manifest provenance, and status reporting. Read it before changing push/pull conflict rules, remote URL safety checks, manifest hashing, or sync status diagnostics.
tags:
  - sync
  - git
  - manifest
  - catalog
  - merge
  - status
  - config
  - three-way
scope:
  - /internal/sync/
sources:
  - path: internal/sync/config.go
    lines: 25-94
    hash: 3322e4b50b0793bc
    anchor: 303169e6fd3a3fb4
  - path: internal/sync/config.go
    lines: 131-194
    hash: 3322e4b50b0793bc
    anchor: f0ff2a7b44a74e18
  - path: internal/sync/config.go
    lines: 195-218
    hash: 3322e4b50b0793bc
    anchor: 155c08729287f088
  - path: internal/sync/config.go
    lines: 220-295
    hash: 3322e4b50b0793bc
    anchor: 7304a92153ce44aa
  - path: internal/sync/config.go
    lines: 297-339
    hash: 3322e4b50b0793bc
    anchor: 4e58a45122137744
  - path: internal/sync/config.go
    lines: 341-389
    hash: 3322e4b50b0793bc
    anchor: ee40317f2a14bca7
  - path: internal/sync/config.go
    lines: 415-490
    hash: 3322e4b50b0793bc
    anchor: fb1ad5c3db8ada7e
  - path: internal/sync/config.go
    lines: 492-559
    hash: 3322e4b50b0793bc
    anchor: f423b65c4977758e
  - path: internal/sync/config.go
    lines: 573-592
    hash: 3322e4b50b0793bc
    anchor: 7f1b271364817df1
  - path: internal/sync/manifest.go
    lines: 18-79
    hash: 09ec58b50f79acf4
    anchor: 0dfb1c5da1647028
  - path: internal/sync/manifest.go
    lines: 81-129
    hash: 09ec58b50f79acf4
    anchor: 0dc25898556523df
  - path: internal/sync/catalog_merge.go
    lines: 27-99
    hash: 59bd5f655efd5b1e
    anchor: eb1f71a6bff76b11
  - path: internal/sync/catalog_merge.go
    lines: 101-145
    hash: 59bd5f655efd5b1e
    anchor: c2945fe082491190
  - path: internal/sync/catalog_merge.go
    lines: 160-191
    hash: 59bd5f655efd5b1e
    anchor: dced56a2b806b303
  - path: internal/sync/catalog_merge.go
    lines: 193-257
    hash: 59bd5f655efd5b1e
    anchor: cc78698350daadc3
  - path: internal/sync/transport.go
    lines: 26-92
    hash: 4294c0a209ca80a3
    anchor: 127b240e14627c88
  - path: internal/sync/transport.go
    lines: 128-149
    hash: 4294c0a209ca80a3
    anchor: 45ef3d2219dc3917
  - path: internal/sync/transport.go
    lines: 151-211
    hash: 4294c0a209ca80a3
    anchor: b86f5db7bfe8db38
  - path: internal/sync/transport.go
    lines: 213-261
    hash: 4294c0a209ca80a3
    anchor: f9104dd9140bfbb2
  - path: internal/sync/transport.go
    lines: 263-330
    hash: 4294c0a209ca80a3
    anchor: a0223523fc3f0af0
  - path: internal/sync/transport.go
    lines: 331-405
    hash: 4294c0a209ca80a3
    anchor: 81d3f92408350734
  - path: internal/sync/transport.go
    lines: 440-515
    hash: 4294c0a209ca80a3
    anchor: e507ddff9f419c1a
  - path: internal/sync/transport.go
    lines: 516-590
    hash: 4294c0a209ca80a3
    anchor: 9c38ac00f7c0fb98
  - path: internal/sync/transport.go
    lines: 591-668
    hash: 4294c0a209ca80a3
    anchor: e4376dfc84aed9f8
  - path: internal/sync/transport.go
    lines: 670-707
    hash: 4294c0a209ca80a3
    anchor: 6fa6b09f93a421c1
  - path: internal/sync/transport.go
    lines: 727-801
    hash: 4294c0a209ca80a3
    anchor: 34d4fb458ae80976
  - path: internal/sync/transport.go
    lines: 803-878
    hash: 4294c0a209ca80a3
    anchor: ad57f4f2b01d482e
  - path: README.md
    hash: 3ceb4008d1ec6045
  - path: internal/sync/transport.go
    lines: 880-930
    hash: 4294c0a209ca80a3
    anchor: 0b4084f85acf0bee
  - path: internal/sync/transport.go
    lines: 949-995
    hash: 4294c0a209ca80a3
    anchor: 9f4844788e2ea34e
  - path: internal/sync/transport.go
    lines: 1061-1102
    hash: 4294c0a209ca80a3
    anchor: 4219969b3b6a4144
  - path: internal/sync/status.go
    lines: 27-106
    hash: 131fd65be9dd8897
    anchor: 1ee62816da648ee4
  - path: internal/sync/status.go
    lines: 108-183
    hash: 131fd65be9dd8897
    anchor: de36d23201a51e3c
  - path: internal/sync/status.go
    lines: 185-259
    hash: 131fd65be9dd8897
    anchor: 56219408c33f2726
  - path: internal/sync/status.go
    lines: 260-310
    hash: 131fd65be9dd8897
    anchor: f5d8ffbd79494658
  - path: internal/sync/status.go
    lines: 313-356
    hash: 131fd65be9dd8897
    anchor: 5c274a2d4d1bfb48
  - path: internal/sync/status.go
    lines: 359-403
    hash: 131fd65be9dd8897
    anchor: b81a87c59ce8eb8f
  - path: internal/sync/status.go
    lines: 405-430
    hash: 131fd65be9dd8897
    anchor: b9ef285dc3d849ff
  - path: internal/sync/status.go
    lines: 468-526
    hash: 131fd65be9dd8897
    anchor: f4d1ea903562f7e6
  - path: internal/sync/status.go
    lines: 528-596
    hash: 131fd65be9dd8897
    anchor: 20832401aa3cb880
  - path: internal/sync/config.go
    lines: 131-218
    hash: 3322e4b50b0793bc
    anchor: 12dc9f88e70a83a0
related:
  - modules/atomicfs
  - modules/engine
  - modules/fsx
  - modules/generate
  - modules/gitx
  - modules/hooks
  - modules/observe
  - modules/plan
  - modules/project
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:18:36Z"
scope_state:
  files: 8
  hash: 743300f939923159
---

## Responsibility

`internal/sync` synchronizes a project's `.rwiki/` knowledge store with Git remotes while separating team-shared topology from machine-local authorization. It supports three modes (`local`, `in-repo`, `git-branch`), two `git-branch` targets (`same-repo-branch` and `external-repo`), and three per-machine roles (`reader`, `maintainer`, `publisher`). It owns effective configuration resolution and validation, `manifest.json` provenance generation, 3-way Markdown and catalog merging, locked push/pull transport with non-destructive conflict aborts, connectivity/history queries, preview-overlay inspection, and overall sync status computation.

```mermaid
flowchart LR
  Config["config.go (EffectiveConfig / Validation)"]
  Status["status.go (InspectStatus / Test / History)"]
  Manifest["manifest.go (RefreshManifest)"]
  Transport["transport.go (Push / Pull / Reconcile)"]
  Merge["catalog_merge.go (MergeCatalogThreeWay)"]
  Store[".rwiki/ + StateDir (sync-local.json, sync-baseline.json, sync.lock)"]
  Remote["Git Remote (code branch or dedicated Wiki branch)"]

  Config --> Transport
  Config --> Status
  Manifest --> Transport
  Manifest --> Status
  Merge --> Transport
  Transport --> Store
  Transport --> Remote
  Status --> Store
  Status --> Remote
```

## Key Files and Symbols

- **Configuration and safety guards** (`internal/sync/config.go:25-94`): Defines mode, target, role, default branch (`rwiki-docs`), default remote (`origin`), `sync-local.json`, and `# >>> rwiki-exclude >>>` / `# <<< rwiki-exclude <<<` markers alongside `LocalConfig`, `EffectiveConfig`, and `MigrationCheck`.
  - `LoadEffectiveConfig` (`internal/sync/config.go:131-194`, `internal/sync/config.go:195-218`) merges `.rwiki/config.yaml`, `StateDir()/sync-local.json`, Git defaults, and local hook branch config.
  - `SaveEffectiveConfig` (`internal/sync/config.go:220-295`) normalizes, validates, persists shared and local configs, updates hook branches, and toggles the `.git/info/exclude` block for `git-branch` mode.
  - `normalizeEffectiveConfig` (`internal/sync/config.go:297-339`) trims inputs, supplies defaults, parses hook branches, and enforces `reader` guardrails.
  - `ValidateConfig` and `ValidateTarget` (`internal/sync/config.go:341-389`) validate mode/role/branch/remote names and reject code branches (`main`, `master`, `dev`, `develop`, `head`, `release/*`, current branch, default branch) in `same-repo-branch` mode.
  - `ValidateRemoteURL` and `CheckMigration` (`internal/sync/config.go:415-490`) allow `https`, `http`, `ssh`, and SCP-style remotes (rejecting leading `-`, control chars, `ext::`, `file://`) and report tracked/dirty `.rwiki/` files before switching modes without modifying files.
  - `resolveRemoteURL`, `upsertExcludeBlock`, and `removeExcludeBlock` (`internal/sync/config.go:492-559`) resolve the effective URL and atomically manage the marked exclude block; `isManagedMarkdownBytes` (`internal/sync/config.go:573-592`) parses YAML frontmatter for `managed: true`.
- **Manifest provenance** (`internal/sync/manifest.go:18-79`, `internal/sync/manifest.go:81-129`): Defines `ManifestSchemaVersion` (`1`), `ManifestFileName` (`manifest.json`), `ManifestSource` (`Branch`, `Commit`, `Tree`), and `Manifest`, plus `ManifestPath`, `ReadManifest`, `WriteManifest`, and `RefreshManifest`. `RefreshManifest` resets and scans valid engine entries, records `SourceTreeHash` (excluding `.rwiki/` and `.gitattributes` per struct comment), reads `CatalogVersion` (defaulting to `1` when nodes exist with version `0`), and writes atomically.
- **3-way catalog merge** (`internal/sync/catalog_merge.go:27-99`, `internal/sync/catalog_merge.go:101-145`): `MergeCatalogThreeWay` merges `base`, `ours`, and `theirs` `CatalogPlan` snapshots. Deletions persist unless the other side modified the node; additions from either side are included; concurrent edits take scalars from the newer `Updated` plan (ties favor `ours`) and bump `CatalogVersion`. `catalogNodeEqual` and `mergeNodePair` (`internal/sync/catalog_merge.go:160-191`) compare sorted slice fields and union `Scope`, `Read`, and `Uses` while ORing `Expandable`. `normalizeCatalogNodes` (`internal/sync/catalog_merge.go:193-257`) deduplicates IDs, promotes dangling/self/cyclic `ParentID` links to root, recomputes `Level` (max depth loop 10), and reassigns monotonic `Order`.
- **Push/pull transport** (`internal/sync/transport.go:26-92`): Defines `sync-baseline.json`, `sync.lock`, `BaselineFile`, `SyncBaseline`, `PushOptions`, `PushResult`, `PullOptions`, and `PullResult`.
  - `Push` (`internal/sync/transport.go:128-149`) dispatches by mode. `pushInRepo` (`internal/sync/transport.go:151-211`, `internal/sync/transport.go:213-261`) acquires `sync.lock`, refuses during merge/rebase or when non-Wiki files are staged, refreshes `manifest.json`, commits existing Wiki paths (`docs(wiki): update RepoWiki knowledge` by default), and falls back to `git push -u <remote> <branch>` if plain `git push` fails.
  - `pushGitBranch` (`internal/sync/transport.go:263-330`, `internal/sync/transport.go:331-405`) validates target safety, acquires `sync.lock`, temporarily sets `DisablePreviewOverlay = true`, shallow-clones (`--depth 1 --single-branch`) or initializes an orphan branch after checking `ls-remote`, copies Git identity (defaulting to `RepoWiki Sync` / `repowiki@local`), reconciles, commits, and retries once after non-fast-forward rejection via `fetch --depth 1` and `reset --hard FETCH_HEAD`.
  - `Pull` and `PullIntoProject` (`internal/sync/transport.go:440-515`, `internal/sync/transport.go:516-590`, `internal/sync/transport.go:591-668`) shallow-clone the Wiki branch, perform 3-way Markdown diffing (respecting `--force`), materialize `config.yaml` (or call `p.Init`) and `.rwiki/.gitignore` on fresh clones, apply writes/deletes atomically, 3-way merge `catalog.json` as portable-authoritative, copy `manifest.json`, apply `.git/info/exclude`, and save `sync-baseline.json`. `pullInRepo` (`internal/sync/transport.go:670-707`) runs `git pull --ff-only` and refreshes the catalog cache.
  - `reconcileForPush` (`internal/sync/transport.go:727-801`) and `mirrorBackAndSaveBaseline` (`internal/sync/transport.go:803-878`) implement baseline-aware push reconciliation, rewrite the temporary Wiki branch (`knowledge/`, `config.yaml`, `catalog.json`, `manifest.json`, `README.md`), mirror remote-preserved files and merged catalogs locally, and save the baseline. `GenerateWikiREADME` (`internal/sync/transport.go:880-930`) emits a catalog-ordered index linking `knowledge/<id>.md`. `scanKnowledgeDir` (`internal/sync/transport.go:949-995`) skips symlinks, dotfiles/dotdirs, and non-`.md` files and records SHA-256 plus `managed`. Helpers `isNonFastForwardErr`, `isWikiPath`, and `existingWikiPaths` (`internal/sync/transport.go:1061-1102`) recognize rejection text and `.rwiki/` plus `.gitattributes`.
- **Status, tests, history, and previews** (`internal/sync/status.go:27-106`): Defines status constants (`synced`, `outdated`, `updating`, `branch_diverged`, `local_modified`, `remote_ahead`, `conflict`, `uninitialized`, `local_only`), `StatusOptions`, `StatusReport`, `TestResult`, `HistoryCommit`, and `HistoryResult`.
  - `InspectStatus` (`internal/sync/status.go:108-183`, `internal/sync/status.go:185-259`, `internal/sync/status.go:260-310`) aggregates Git branch/remote/merge-driver/conflict state, manifest and baseline comparisons, `eng.Plan(ctx, false)` and catalog drift, optional `ls-remote` checks (`CheckRemote`), and computes `Status` with strict precedence.
  - `TestConnection` (`internal/sync/status.go:313-356`) validates config and probes reachability via `ls-remote`. `History` (`internal/sync/status.go:359-403`) caps `limit` to 20 when `<= 0` or `> 100`, using a bare shallow clone in `git-branch` mode or `git log -- .rwiki` otherwise.
  - `ListPreviewEntries` and `CleanPreview` (`internal/sync/status.go:405-430`) inspect or remove branch preview overlays. `computeAffectedEntries` (`internal/sync/status.go:468-526`) matches changed non-Wiki files against entry `SourcePaths()` and `Scope`. `detectLocalModifiedSinceBaseline`, `readForceRegenerateIDs`, and `isUpdaterRunning` (`internal/sync/status.go:528-596`) diff local Markdown against the baseline, read `force-regenerate.json`, and check `AutoLockPath()` plus active observe runs.

## Neighbor Interactions

`internal/sync` coordinates `modules/project` (config, paths, initialization, preview dirs), `modules/engine` (`Items`, `Plan`, `ProjectFiles`, `Reset`, `DisablePreviewOverlay`), `modules/gitx` (`Repo` commands and `RunInDir`), `modules/observe` (`CatalogPlan` and portable/worktree stores), `modules/hooks` (branch matching, `ConfiguredBranches`, `SetBranches`, `Journal.AutoLockPath`), `modules/generate` (`DetectCatalogDrift`), `modules/plan` (`ActionCreate`, `ActionRefresh`, `ActionExtend`), `modules/fsx` (`MatchAny`), and `modules/atomicfs` (`WriteFile`). It also uses `internal/flock` directly for `sync.lock` (15 s timeout) and updater lock probing.

## Important Mechanisms and Pitfalls

- **AutoEvolve default is shadowed**: `LoadEffectiveConfig` initializes `AutoEvolve` to `true` (`internal/sync/config.go:131-194`), but then unconditionally assigns `cfg.AutoEvolve = lc.AutoEvolve` (`internal/sync/config.go:195-218`), so missing `sync-local.json` or omitted `autoEvolve` evaluates to `false`.
- **Override precedence and reader clamping**: Local `*Override` fields apply only when shared `p.Config.Sync == nil`, except `ModeOverride` still applies when `cfg.Mode == ModeLocal` and `HookBranchesOverride` applies when no hook or shared branches are set (`internal/sync/config.go:131-218`). `normalizeEffectiveConfig` clears `AutoUpdate`, `AutoPush`, `AutoCheckRemote`, and `AutoCommitInRepo` for `reader`, leaving `AutoPull` and `AutoEvolve` unchanged (`internal/sync/config.go:297-339`).
- **Conflict semantics favor manual edits**: Concurrent edits on both sides overwrite only when both files are `managed: true` on push; manual edits abort push/pull with `Conflicts` unless `PullOptions.Force` is set (`internal/sync/transport.go:516-590`, `internal/sync/transport.go:727-801`). Switching remote URL or branch invalidates `sync-baseline.json` via `targetKeyOf` (`remoteURL::branch`).
- **Never force-pushes; best-effort metadata writes**: `pushGitBranch` retries once on non-fast-forward without `--force` (`internal/sync/transport.go:331-405`). Several secondary errors (refreshing manifest, writing `config.yaml`/`catalog.json`/`manifest.json`/`README.md`, and saving baseline on pull) are ignored, and `History` returns an empty commit slice on clone/log errors (`internal/sync/status.go:359-403`).
- **Subdirectory `relRoot` asymmetry**: `isWikiPath` and `existingWikiPaths` honor `p.RelRoot()` (`internal/sync/transport.go:1061-1102`), whereas `InspectStatus` counts `TrackedWikiFiles` using the literal prefix `.rwiki/` and queries `UnmergedPaths(ctx, ".rwiki")` (`internal/sync/status.go:108-183`).
- **Localized diagnostic strings**: User-facing `Message` and `Warnings` fields in `config.go`, `transport.go`, and `status.go` are Chinese strings, while validation errors in `ValidateConfig`/`ValidateTarget`/`ValidateRemoteURL` are English.
