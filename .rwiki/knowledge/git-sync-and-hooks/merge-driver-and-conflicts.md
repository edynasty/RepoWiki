---
schema: 1
id: git-sync-and-hooks/merge-driver-and-conflicts
kind: workflow
title: Merge Driver and Conflict Resolution
summary: 'Implements RepoWiki''s merge=rwiki Git custom merge driver, .gitattributes setup, force-regeneration queue (force-regenerate.json), and post-conflict resolver for .rwiki/ artifacts. Read this before changing how catalog.json, manifest.json, AI-managed entries (managed: true), or human-authored entries (managed: false) merge or are staged after Git conflicts.'
tags:
  - merge-driver
  - git-merge
  - conflicts
  - force-regenerate
  - frontmatter
  - gitattributes
  - resolution
scope:
  - /internal/merge/
sources:
  - path: internal/merge/setup.go
    lines: 16-54
    hash: 7acf85e4405f1cfd
    anchor: e1d522258427ca95
  - path: internal/merge/setup.go
    lines: 56-85
    hash: 7acf85e4405f1cfd
    anchor: 6c2964d250933c5c
  - path: internal/merge/setup.go
    lines: 138-187
    hash: 7acf85e4405f1cfd
    anchor: 6d3c2f3cfea393d6
  - path: internal/merge/setup.go
    lines: 87-136
    hash: 7acf85e4405f1cfd
    anchor: efeab3e6399de0d3
  - path: internal/merge/driver.go
    lines: 18-44
    hash: c6a39e3a9f0ace2e
    anchor: c58e6d37dd5b0268
  - path: internal/merge/driver.go
    lines: 114-149
    hash: c6a39e3a9f0ace2e
    anchor: ad6c4b60eae7567f
  - path: internal/merge/driver.go
    lines: 151-177
    hash: c6a39e3a9f0ace2e
    anchor: ba128b5be4180b1a
  - path: internal/merge/driver.go
    lines: 93-112
    hash: c6a39e3a9f0ace2e
    anchor: d273c07c148c3ebb
  - path: internal/merge/driver.go
    lines: 46-59
    hash: c6a39e3a9f0ace2e
    anchor: 87b8cade5482d4ed
  - path: internal/merge/driver.go
    lines: 61-91
    hash: c6a39e3a9f0ace2e
    anchor: c9c5cab3e35509e1
  - path: internal/merge/force_queue.go
    lines: 16-48
    hash: d6a0526276adca55
    anchor: 9b36509713fd4802
  - path: internal/merge/force_queue.go
    lines: 50-68
    hash: d6a0526276adca55
    anchor: 32cf0bb362594bcf
  - path: internal/merge/force_queue.go
    lines: 70-95
    hash: d6a0526276adca55
    anchor: 747b243a70e72269
  - path: internal/merge/force_queue.go
    lines: 97-126
    hash: d6a0526276adca55
    anchor: 8098116b9a5e22ab
  - path: internal/merge/resolve.go
    lines: 17-35
    hash: f0cc4ba5c63ed566
    anchor: 800a41e469885760
  - path: internal/merge/resolve.go
    lines: 44-113
    hash: f0cc4ba5c63ed566
    anchor: bfc9f02f24d672f0
  - path: internal/merge/resolve.go
    lines: 136-168
    hash: f0cc4ba5c63ed566
    anchor: a28329d056623d00
  - path: internal/merge/resolve.go
    lines: 170-191
    hash: f0cc4ba5c63ed566
    anchor: 29e5ac7f8b3544b4
  - path: internal/merge/resolve.go
    lines: 193-211
    hash: f0cc4ba5c63ed566
    anchor: 7638ed39f97d3d19
  - path: internal/merge/resolve.go
    lines: 115-134
    hash: f0cc4ba5c63ed566
    anchor: e8c86b5e589a1547
  - path: internal/merge/merge_test.go
    lines: 25-72
    hash: a92eb6fe5f8d110b
    anchor: 205c2fda35d9604b
  - path: internal/merge/merge_test.go
    lines: 74-141
    hash: a92eb6fe5f8d110b
    anchor: b978d44c6bb48aa2
related:
  - git-sync-and-hooks
  - git-sync-and-hooks/git-plumbing-and-worktrees
  - git-sync-and-hooks/wiki-sync-and-manifest
  - storage-and-policy/atomic-io-and-file-locking
  - cli-interface
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:09:36Z"
scope_state:
  files: 5
  hash: 9d1d22210a7e0944
---

## Overview and Flow

Package `merge` handles both merge-time invocation by Git (`merge=rwiki`) and post-conflict recovery when conflicts already exist in the Git index under `.rwiki/`. For surrounding `gitx` plumbing, hook triggers, and `sync` config, see `git-sync-and-hooks`; for `MergeCatalogThreeWay` and `Manifest` formats, see `git-sync-and-hooks/wiki-sync-and-manifest`.

```mermaid
flowchart TD
  Git["Git merge (merge=rwiki)"] -->|"rwiki merge-driver %O %A %B %P"| Driver["RunMergeDriver"]
  Driver -->|".rwiki/catalog.json"| Cat["mergeCatalogFiles -> wikisync.MergeCatalogThreeWay"]
  Driver -->|".rwiki/manifest.json"| Man["mergeManifestFiles (newer GeneratedAt)"]
  Driver -->|".rwiki/knowledge/**/*.md"| Know["mergeKnowledgeFiles"]
  Driver -->|"default / parse fallback"| GMF["runGitMergeFile (git merge-file)"]
  Cat -->|"error"| GMF
  Man -->|"error"| GMF
  Know -->|"both IsManagedMarkdown"| Queue["AddForceRegenerate (force-regenerate.json)"]
  Know -->|"either false"| GMF

  Index["Unmerged .rwiki index stages 1/2/3"] --> Resolve["ResolveConflicts"]
  Resolve -->|"catalog/manifest/both managed"| Stage["atomicfs.WriteFile + git add --"]
  Stage -->|"managed entry"| Queue
  Resolve -->|"unmanaged or failed"| Manual["ManualConflict (ManualRequired)"]
  Manual --> Apply["ApplyManualResolution (Lstat symlink check + git add --)"]
```

## Driver Installation and Status Inspection

`SetupMergeDriver` configures repository-local Git keys `merge.rwiki.name` and `merge.rwiki.driver` (`<binary> merge-driver %O %A %B %P`, POSIX single-quoted by `quoteDriverBinary` when the path contains spaces, quotes, or backslashes) and manages a `# >>> rwiki >>>` / `# <<< rwiki <<<` block in `.gitattributes` assigning `merge=rwiki` to `.rwiki/knowledge/**/*.md`, `.rwiki/catalog.json`, and `.rwiki/manifest.json` (`internal/merge/setup.go:16-54`, `internal/merge/setup.go:56-85`). Passing `uninstall = true` unsets both local config keys (ignoring missing-key errors) and calls `removeGitattributesBlock`, which deletes `.gitattributes` if only whitespace remains; `upsertGitattributesBlock` replaces an existing marker block in place or appends it with `atomicfs.WriteFile` (`internal/merge/setup.go:138-187`).

`InspectStatus` returns a `Status` struct reporting `MergeDriverInstalled` (whether local `merge.rwiki.driver` contains `"merge-driver"`), `GitattributesConfigured`, `CurrentBranch`, `MergeInProgress`, `ForceRegenerate`, sorted `ConflictedMetadata`/`ConflictedManaged`/`ConflictedUnmanaged`, and `DirtyWikiFiles` (`internal/merge/setup.go:87-136`). Because `SetupMergeDriver` calls `InspectStatus(ctx, repo, "")`, its returned `Status.ForceRegenerate` is always empty.

## Custom Merge Driver Contract (`RunMergeDriver`)

`RunMergeDriver(ctx, repoRoot, stateDir, basePath, oursPath, theirsPath, relPath)` writes the merged result in place to `oursPath` and returns a process exit code (`0` for clean merge, non-zero when conflict markers remain) (`internal/merge/driver.go:18-44`). After normalizing slashes, trimming whitespace, and stripping a leading `./`, it dispatches:

1. **`.rwiki/catalog.json`** (exact match or `/.rwiki/catalog.json` suffix) -> `mergeCatalogFiles`: parses `oursPath` and `theirsPath` as `*observe.CatalogPlan` via `parseCatalogFile` (whitespace-only files return `os.ErrNotExist`), loads `basePath` best-effort (`nil` on error), calls `wikisync.MergeCatalogThreeWay`, and writes indented JSON with a trailing newline via `atomicfs.WriteFile` (`0o644`). Parse or merge errors fall back to `runGitMergeFile` (`internal/merge/driver.go:114-149`, `internal/merge/driver.go:151-177`).
2. **`.rwiki/manifest.json`** (exact match or `/.rwiki/manifest.json` suffix) -> `mergeManifestFiles`: reads both manifests with `wikisync.ReadManifest`, selects `theirsM` only if `theirsM.GeneratedAt.After(oursM.GeneratedAt)` (ties keep `oursM`), and writes with `wikisync.WriteManifest`. Any read error or `nil` manifest falls back to `runGitMergeFile` (`internal/merge/driver.go:114-149`).
3. **`.rwiki/knowledge/**/*.md`** (`isKnowledgeMarkdown`: `.md` suffix plus prefix `.rwiki/knowledge/` or substring `/.rwiki/knowledge/`) -> `mergeKnowledgeFiles`: reads both files; when both pass `IsManagedMarkdown`, leaves `oursPath` intact with zero conflict markers, queues `AddForceRegenerate(stateDir, id, "merge_conflict")` when `EntryIDFromRelPath` and `stateDir` are non-empty (ignoring queue write errors), and returns `0`. Otherwise it delegates to `runGitMergeFile` (`internal/merge/driver.go:93-112`).
4. **All other paths** -> `runGitMergeFile`: executes `git merge-file <ours> <base> <theirs>`, returning `*exec.ExitError.ExitCode()` with a `nil` error when conflicts remain, or `(1, err)` for other execution failures (`internal/merge/driver.go:151-177`).

Note that `repoRoot` is accepted in `RunMergeDriver`'s signature for contract symmetry but unused in the body (`internal/merge/driver.go:18-44`).

## Frontmatter Detection and Entry ID Extraction

- `EntryIDFromRelPath` normalizes `relPath`, finds the first `.rwiki/knowledge/` marker, requires a `.md` suffix, and returns the stripped relative ID (preserving nested `/` segments), or `""` otherwise (`internal/merge/driver.go:46-59`).
- `IsManagedMarkdown` normalizes `\r\n` to `\n`, requires a leading `---\n`, and slices up to `\n---`. If no closing delimiter exists, it inspects up to 16,384 bytes after `---\n`. `parseManagedFromHeader` scans trimmed lines for prefix `managed:`, strips surrounding `'` or `"`, and compares case-insensitively to `"true"` (`internal/merge/driver.go:61-91`). Missing or unparseable frontmatter returns `false`, protecting human-authored entries from silent overwrite.

## Force-Regeneration Queue (`force-regenerate.json`)

When two AI-managed entries conflict, the driver avoids conflict markers by keeping `ours` and recording the entry ID in `StateDir()/force-regenerate.json` so subsequent regeneration rebuilds the entry against the merged code tree (`internal/merge/force_queue.go:16-48`):

- `ForceQueue` persists `Entries []ForceEntry`, each carrying `ID`, optional `Reason`, and UTC `RecordedAt`.
- `LoadForceQueue` returns an empty `&ForceQueue{}, nil` when `stateDir` is blank, the file is missing (`fs.ErrNotExist`), or JSON unmarshaling fails; other read errors propagate (`internal/merge/force_queue.go:16-48`).
- `ForceRegenerateIDs` returns sorted, deduplicated, non-empty entry IDs (or `nil` if empty/errored) (`internal/merge/force_queue.go:50-68`).
- `AddForceRegenerate` upserts by exact `ID` (updating `Reason` and `RecordedAt` when present, otherwise appending) and writes via `saveForceQueue` (`0o700` directory, `0o600` file, `atomicfs.WriteFile`). Blank `stateDir` or `id` is a no-op (`internal/merge/force_queue.go:70-95`, `internal/merge/force_queue.go:97-126`).
- `RemoveForceRegenerate` drops matching trimmed IDs and saves the remaining slice (`internal/merge/force_queue.go:97-126`).

Both mutators ignore errors from `LoadForceQueue` and perform read-modify-write without file locking.

## Post-Conflict Resolution (`ResolveConflicts` and `ApplyManualResolution`)

When conflicts are already recorded in the index (for example, when the merge driver was not installed), `ResolveConflicts(ctx, repo, stateDir)` inspects `repo.UnmergedPaths(ctx, ".rwiki")` using index stages `1` (base), `2` (ours), and `3` (theirs), returning `ResolveResult{Resolved, ForceRegenerate, ManualRequired, NeedsUpdate}` (`internal/merge/resolve.go:17-35`, `internal/merge/resolve.go:44-113`):

1. **`.rwiki/catalog.json`**: `resolveCatalogConflict` reads stage `2` and `3` blobs plus optional stage `1`, runs `wikisync.MergeCatalogThreeWay`, and writes via `atomicfs.WriteFile` (`0o644`), then stages with `git add --`. Resolution errors fall back to `ManualRequired` (`internal/merge/resolve.go:44-113`, `internal/merge/resolve.go:136-168`).
2. **`.rwiki/manifest.json`**: `resolveManifestConflict` unmarshals stages `2` and `3` as `wikisync.Manifest`, picks `theirsM` iff `theirsM.GeneratedAt.After(oursM.GeneratedAt)`, writes via `wikisync.WriteManifest`, and stages with `git add --` (`internal/merge/resolve.go:44-113`, `internal/merge/resolve.go:170-191`).
3. **Knowledge Markdown**: if both stage `2` and `3` blobs exist and pass `IsManagedMarkdown`, writes `oursBlob` atomically, stages with `git add --`, appends to `Resolved` and `ForceRegenerate`, queues `AddForceRegenerate(stateDir, id, "merge_conflict")` (ignoring queue write errors), and sets `NeedsUpdate = true`. Otherwise (including `managed: false` or missing stage blobs such as modify/delete conflicts) it appends a `ManualConflict` (`internal/merge/resolve.go:44-113`).
4. **Other unmerged paths**: appended directly to `ManualRequired`.

`buildManualConflict` captures `Path`, `EntryID`, best-effort `Base`/`Ours`/`Theirs` stage blobs, and working-tree `Current` contents (`internal/merge/resolve.go:193-211`). After the loop, `ResolveConflicts` loads `ForceRegenerateIDs(stateDir)` only when `len(res.ForceRegenerate) == 0` and sets `NeedsUpdate = true` whenever `ForceRegenerate` is non-empty (`internal/merge/resolve.go:44-113`).

For human-authored conflicts resolved by a user or agent, `ApplyManualResolution(ctx, repo, relPath, content)` cleans and normalizes `relPath`, rejects anything outside `.rwiki/knowledge/*.md` or containing `..` traversal, calls `os.Lstat` to refuse writing through an existing symbolic link (`os.ModeSymlink`), creates parent directories (`0o755`), writes atomically with `atomicfs.WriteFile` (`0o644`), and stages with `git add --` (`internal/merge/resolve.go:115-134`).

## Pitfalls and Tests

- **Suffix check asymmetry**: `driver.go` requires exact `.rwiki/...` or `/.rwiki/...` boundary for `catalog.json` and `manifest.json`, whereas `resolve.go` and `setup.go` use `strings.HasSuffix(rel, ".rwiki/...")` without the leading-slash check (`internal/merge/driver.go:18-44`, `internal/merge/resolve.go:44-113`, `internal/merge/setup.go:87-136`).
- **Frontmatter parsing is line-based**: `parseManagedFromHeader` does not strip trailing YAML comments (`managed: true # comment` evaluates `false`) (`internal/merge/driver.go:61-91`).
- **Symlink check scope**: `ApplyManualResolution` calls `os.Lstat` on the target file itself, not ancestor directories (`internal/merge/resolve.go:115-134`).
- **Force-queue merging in `ResolveResult`**: resolving any new managed conflict prevents pre-existing IDs in `force-regenerate.json` from being appended to `res.ForceRegenerate` (`internal/merge/resolve.go:44-113`).
- **Tests**: `TestMergeDriverManagedEnqueuesForceRegenerate` and `TestMergeDriverUnmanagedPreservesConflict` verify `RunMergeDriver` queuing vs. conflict-marker preservation (`internal/merge/merge_test.go:25-72`). `TestSetupMergeDriverAndResolveConflicts` tests `SetupMergeDriver` install/uninstall and real diverging-branch conflicts via `ResolveConflicts` (`internal/merge/merge_test.go:74-141`). `ApplyManualResolution` and the `catalog.json`/`manifest.json` merge paths are not directly covered in `merge_test.go`.
