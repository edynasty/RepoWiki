---
schema: 1
id: modules/merge
kind: module
title: internal/merge
summary: Installs and runs RepoWiki's custom Git merge driver, resolves pre-existing .rwiki/ merge conflicts (three-way catalog merge, newer-timestamp manifest selection, ours-wins for AI-managed entries with queued regeneration), applies confirmed manual resolutions for human-authored entries, and persists force-regenerate.json. Read it before changing merge rules, .gitattributes management, or conflict status reporting.
tags:
  - merge
  - git
  - conflicts
  - gitattributes
  - force-regenerate
  - frontmatter
scope:
  - /internal/merge/
sources:
  - path: internal/merge/driver.go
    lines: 18-37
    hash: c6a39e3a9f0ace2e
    anchor: 5e1327fc1bf75ff1
  - path: internal/merge/setup.go
    lines: 56-136
    hash: 7acf85e4405f1cfd
    anchor: d7082ea804918d14
  - path: internal/merge/resolve.go
    lines: 37-134
    hash: f0cc4ba5c63ed566
    anchor: 230da6695688f9c4
  - path: internal/merge/force_queue.go
    lines: 16-126
    hash: d6a0526276adca55
    anchor: 3163ed4717bf25b2
  - path: internal/merge/driver.go
    lines: 18-59
    hash: c6a39e3a9f0ace2e
    anchor: 8a49a7dbe712a062
  - path: internal/merge/driver.go
    lines: 61-91
    hash: c6a39e3a9f0ace2e
    anchor: c9c5cab3e35509e1
  - path: internal/merge/driver.go
    lines: 93-149
    hash: c6a39e3a9f0ace2e
    anchor: 0cd16257fc6ca275
  - path: internal/merge/driver.go
    lines: 151-177
    hash: c6a39e3a9f0ace2e
    anchor: ba128b5be4180b1a
  - path: internal/merge/setup.go
    lines: 16-35
    hash: 7acf85e4405f1cfd
    anchor: eaa825a46c52f649
  - path: internal/merge/setup.go
    lines: 37-85
    hash: 7acf85e4405f1cfd
    anchor: cc429c4e07e3b3a0
  - path: internal/merge/setup.go
    lines: 87-187
    hash: 7acf85e4405f1cfd
    anchor: af889c93a07224a4
  - path: internal/merge/resolve.go
    lines: 17-113
    hash: f0cc4ba5c63ed566
    anchor: 022860bd2da27177
  - path: internal/merge/resolve.go
    lines: 115-168
    hash: f0cc4ba5c63ed566
    anchor: 29bc00038f57b2ae
  - path: internal/merge/resolve.go
    lines: 170-211
    hash: f0cc4ba5c63ed566
    anchor: 6f8aabe84ac0fa74
  - path: internal/merge/force_queue.go
    lines: 16-29
    hash: d6a0526276adca55
    anchor: 9f956daa13bdce9f
  - path: internal/merge/force_queue.go
    lines: 31-95
    hash: d6a0526276adca55
    anchor: f8cd551da25ecd18
  - path: internal/merge/force_queue.go
    lines: 97-126
    hash: d6a0526276adca55
    anchor: 8098116b9a5e22ab
  - path: internal/merge/driver.go
    lines: 93-112
    hash: c6a39e3a9f0ace2e
    anchor: d273c07c148c3ebb
  - path: internal/merge/driver.go
    lines: 114-133
    hash: c6a39e3a9f0ace2e
    anchor: e4fb7ed1452997a5
  - path: internal/merge/driver.go
    lines: 151-164
    hash: c6a39e3a9f0ace2e
    anchor: ffa3191b7bbdfd2d
  - path: internal/merge/driver.go
    lines: 135-149
    hash: c6a39e3a9f0ace2e
    anchor: 91b0603b33a07163
  - path: internal/merge/resolve.go
    lines: 37-113
    hash: f0cc4ba5c63ed566
    anchor: e3245834e919b558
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
  - path: internal/merge/setup.go
    lines: 16-85
    hash: 7acf85e4405f1cfd
    anchor: 8f635061d0b9d260
  - path: internal/merge/setup.go
    lines: 45-54
    hash: 7acf85e4405f1cfd
    anchor: 9ac2c307ccc70d67
  - path: internal/merge/setup.go
    lines: 37-43
    hash: 7acf85e4405f1cfd
    anchor: 8c517830fcfb1473
  - path: internal/merge/setup.go
    lines: 161-187
    hash: 7acf85e4405f1cfd
    anchor: 2ce60bbf18dd78c5
  - path: internal/merge/force_queue.go
    lines: 117-126
    hash: d6a0526276adca55
    anchor: 7248d301c8e1cdae
  - path: internal/merge/force_queue.go
    lines: 31-48
    hash: d6a0526276adca55
    anchor: 77509a6bffdd67b0
  - path: internal/merge/force_queue.go
    lines: 70-115
    hash: d6a0526276adca55
    anchor: f7e9a72f237c0010
  - path: internal/merge/force_queue.go
    lines: 70-126
    hash: d6a0526276adca55
    anchor: 379763d571f52c4b
  - path: internal/merge/driver.go
    lines: 106-108
    hash: c6a39e3a9f0ace2e
    anchor: d3187bffe26e0534
  - path: internal/merge/resolve.go
    lines: 90-93
    hash: f0cc4ba5c63ed566
    anchor: b7fd03bc72699f11
  - path: internal/merge/driver.go
    lines: 28-31
    hash: c6a39e3a9f0ace2e
    anchor: d9a2af1863f0809e
  - path: internal/merge/resolve.go
    lines: 59-77
    hash: f0cc4ba5c63ed566
    anchor: 93c3776c86cdb9ed
  - path: internal/merge/setup.go
    lines: 108-110
    hash: 7acf85e4405f1cfd
    anchor: 168371609d415ac4
  - path: internal/merge/setup.go
    lines: 105-121
    hash: 7acf85e4405f1cfd
    anchor: db0fbc8476000ef1
  - path: internal/merge/resolve.go
    lines: 101-103
    hash: f0cc4ba5c63ed566
    anchor: e535510b2b234c7e
  - path: internal/merge/resolve.go
    lines: 106-112
    hash: f0cc4ba5c63ed566
    anchor: 5dce427a1be12460
  - path: internal/merge/setup.go
    lines: 71-85
    hash: 7acf85e4405f1cfd
    anchor: a6179407e1cd94ad
  - path: internal/merge/setup.go
    lines: 99-103
    hash: 7acf85e4405f1cfd
    anchor: 5a52c086f23f0fcc
  - path: internal/merge/setup.go
    lines: 138-187
    hash: 7acf85e4405f1cfd
    anchor: 6d3c2f3cfea393d6
  - path: internal/merge/driver.go
    lines: 39-44
    hash: c6a39e3a9f0ace2e
    anchor: 5c66c49003348df0
  - path: internal/merge/setup.go
    lines: 123-130
    hash: 7acf85e4405f1cfd
    anchor: f4e00457522facba
  - path: internal/merge/driver.go
    lines: 166-177
    hash: c6a39e3a9f0ace2e
    anchor: b2d466c3651e2dee
related:
  - modules/atomicfs
  - modules/cli
  - modules/gitx
  - modules/observe
  - modules/sync
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:18:07Z"
scope_state:
  files: 5
  hash: 9d1d22210a7e0944
---

## Responsibility

Package `merge` owns Git merge integration for `.rwiki/` artifacts across four
files: custom merge-driver execution (`internal/merge/driver.go:18-37`),
local Git config and `.gitattributes` installation plus conflict inspection
(`internal/merge/setup.go:56-136`), post-conflict resolution and guarded manual
write-back (`internal/merge/resolve.go:37-134`), and persistence of the
`force-regenerate.json` queue (`internal/merge/force_queue.go:16-126`).
AI-managed knowledge files are kept conflict-free by retaining `ours` and
queuing the entry ID for regeneration against the merged tree, while
unmanaged files fall back to standard conflict markers or `ManualRequired`
payloads so human-authored content is never silently discarded.

## Key Files and Symbols

| File | Key Types and Functions | Citation |
|---|---|---|
| `driver.go` | `RunMergeDriver`, `isKnowledgeMarkdown`, `EntryIDFromRelPath` | `internal/merge/driver.go:18-59` |
| `driver.go` | `IsManagedMarkdown`, `parseManagedFromHeader` | `internal/merge/driver.go:61-91` |
| `driver.go` | `mergeKnowledgeFiles`, `mergeCatalogFiles`, `mergeManifestFiles` | `internal/merge/driver.go:93-149` |
| `driver.go` | `parseCatalogFile`, `runGitMergeFile` | `internal/merge/driver.go:151-177` |
| `setup.go` | `attrBeginMarker`, `attrEndMarker`, `driverNameKey`, `driverCmdKey`, `Status` | `internal/merge/setup.go:16-35` |
| `setup.go` | `renderGitattributesBlock`, `quoteDriverBinary`, `SetupMergeDriver` | `internal/merge/setup.go:37-85` |
| `setup.go` | `InspectStatus`, `upsertGitattributesBlock`, `removeGitattributesBlock` | `internal/merge/setup.go:87-187` |
| `resolve.go` | `ManualConflict`, `ResolveResult`, `ResolveConflicts` | `internal/merge/resolve.go:17-113` |
| `resolve.go` | `ApplyManualResolution`, `resolveCatalogConflict` | `internal/merge/resolve.go:115-168` |
| `resolve.go` | `resolveManifestConflict`, `buildManualConflict` | `internal/merge/resolve.go:170-211` |
| `force_queue.go` | `forceQueueFile`, `ForceEntry`, `ForceQueue` | `internal/merge/force_queue.go:16-29` |
| `force_queue.go` | `LoadForceQueue`, `ForceRegenerateIDs`, `AddForceRegenerate` | `internal/merge/force_queue.go:31-95` |
| `force_queue.go` | `RemoveForceRegenerate`, `saveForceQueue` | `internal/merge/force_queue.go:97-126` |

## Data Flow and Module Interactions

The module relies on `modules/atomicfs` for atomic writes, `modules/gitx` for
repository commands and index-stage blobs, `modules/observe` for the
`CatalogPlan` schema, and `modules/sync` (imported as `wikisync`) for
`MergeCatalogThreeWay`, `Manifest`, `ReadManifest`, and `WriteManifest`. CLI
entry points referenced in doc comments (`rwiki merge-driver`,
`rwiki merge-resolve`) live in `modules/cli`.

```mermaid
flowchart TD
  CLI["modules/cli (merge-driver / merge-resolve)"]
  Setup["SetupMergeDriver / InspectStatus"]
  Driver["RunMergeDriver"]
  Resolve["ResolveConflicts / ApplyManualResolution"]
  Queue["force-regenerate.json (Add/Load/Remove)"]
  Sync["modules/sync (MergeCatalogThreeWay / Manifest)"]
  Gitx["modules/gitx (Repo / index stages 1-3)"]
  GitFile["git merge-file"]
  Atomic["modules/atomicfs (WriteFile)"]

  CLI --> Setup
  CLI --> Driver
  CLI --> Resolve
  Setup --> Gitx
  Setup --> Atomic
  Setup --> Queue
  Driver --> Sync
  Driver --> GitFile
  Driver --> Queue
  Driver --> Atomic
  Resolve --> Gitx
  Resolve --> Sync
  Resolve --> Queue
  Resolve --> Atomic
```

### Merge Driver Dispatch

`RunMergeDriver` normalizes `relPath` (trimming whitespace and leading `./`,
converting slashes) and routes `.rwiki/catalog.json`, `.rwiki/manifest.json`,
knowledge Markdown under `.rwiki/knowledge/`, or defaults to
`runGitMergeFile` (`internal/merge/driver.go:18-37`).

- **Managed Markdown**: `IsManagedMarkdown` normalizes CRLF, checks for a
  leading `---\n`, and scans up to `\n---` (or the first 16,384 bytes if
  unclosed) for a `managed:` line whose trimmed, unquoted value matches
  `"true"` case-insensitively (`internal/merge/driver.go:61-91`). When both
  `ours` and `theirs` are managed, `mergeKnowledgeFiles` leaves `oursPath`
  unchanged, records `EntryIDFromRelPath` in `force-regenerate.json` with
  reason `"merge_conflict"`, and returns exit code `0`
  (`internal/merge/driver.go:93-112`).
- **Catalog and manifest**: `mergeCatalogFiles` parses `ours` and `theirs`
  (treating missing, blank, or invalid JSON as errors) and `base` best-effort,
  calls `wikisync.MergeCatalogThreeWay`, and writes indented JSON atomically;
  on parse or merge failure it falls back to `git merge-file`
  (`internal/merge/driver.go:114-133`, `internal/merge/driver.go:151-164`).
  `mergeManifestFiles` picks `theirs` only when
  `theirsM.GeneratedAt.After(oursM.GeneratedAt)` (ties keep `ours`) and falls
  back to `git merge-file` if either read fails or returns `nil`
  (`internal/merge/driver.go:135-149`).

### Pre-Existing Conflict Resolution

`ResolveConflicts` inspects `repo.UnmergedPaths(ctx, ".rwiki")` using index
stages `1` (base), `2` (ours), and `3` (theirs)
(`internal/merge/resolve.go:37-113`). Unlike `RunMergeDriver`, failures in
`resolveCatalogConflict` (`internal/merge/resolve.go:136-168`),
`resolveManifestConflict` (`internal/merge/resolve.go:170-191`), unmanaged
knowledge files, or any other unmerged `.rwiki/` file are returned as
`ManualConflict` entries with best-effort `Base`, `Ours`, `Theirs`, and
working-tree `Current` contents (`internal/merge/resolve.go:193-211`).
Automatically resolved files are staged via `git add -- <rel>`.

`ApplyManualResolution` writes user-confirmed content for unmanaged entries
and stages it, rejecting paths outside `.rwiki/knowledge/*.md`, paths starting
with `..` or containing `/../`, and target symlinks checked via `os.Lstat`
(`internal/merge/resolve.go:115-134`).

## Configuration and Persistence

`SetupMergeDriver` writes or removes two local Git config keys and a marked
block in root `.gitattributes` (`internal/merge/setup.go:16-85`):

- `merge.rwiki.name`: `"RepoWiki managed knowledge merge driver"`
- `merge.rwiki.driver`: `<quotedBinary> merge-driver %O %A %B %P`
  (`quoteDriverBinary` defaults blank paths to `"rwiki"` and single-quotes
  paths containing spaces, tabs, `'`, `"`, or `\`)
  (`internal/merge/setup.go:45-54`)
- `.gitattributes` block delimited by `# >>> rwiki >>>` and
  `# <<< rwiki <<<`, binding `merge=rwiki` to `.rwiki/knowledge/**/*.md`,
  `.rwiki/catalog.json`, and `.rwiki/manifest.json`
  (`internal/merge/setup.go:37-43`)

Removing the block deletes `.gitattributes` when only whitespace remains
(`internal/merge/setup.go:161-187`).

The force-regeneration queue is stored in `<stateDir>/force-regenerate.json`
with directory mode `0o700` and file mode `0o600`, holding `ForceEntry` items
(`id`, `reason`, `recordedAt` in UTC) (`internal/merge/force_queue.go:16-29`,
`internal/merge/force_queue.go:117-126`). `LoadForceQueue` treats empty
`stateDir`, `fs.ErrNotExist`, and invalid JSON as an empty queue
(`internal/merge/force_queue.go:31-48`).

## Error Handling and Pitfalls

- **Non-nil-safe queue updates on I/O errors**: Both `AddForceRegenerate` and
  `RemoveForceRegenerate` ignore the error from `LoadForceQueue`
  (`q, _ := LoadForceQueue(stateDir)`). On a non-`ErrNotExist` read error, `q`
  is `nil` and dereferencing `q.Entries` will panic
  (`internal/merge/force_queue.go:70-115`).
- **No locking on `force-regenerate.json`**: Read-modify-write calls do not
  acquire a file lock, so concurrent merge-driver invocations sharing
  `stateDir` can overwrite each other's queued IDs
  (`internal/merge/force_queue.go:70-126`).
- **Heuristic frontmatter parsing**: `IsManagedMarkdown` uses line prefix
  matching instead of a YAML parser. Nested `managed: true` lines match,
  inline comments like `managed: true # note` evaluate `false`, and an
  unclosed header scans 16,384 bytes of the file
  (`internal/merge/driver.go:61-91`).
- **Ignored queue write errors and unused parameter**: `RunMergeDriver` accepts
  `repoRoot` without using it (`internal/merge/driver.go:18-37`), and both
  `mergeKnowledgeFiles` and `ResolveConflicts` discard errors returned by
  `AddForceRegenerate` (`internal/merge/driver.go:106-108`,
  `internal/merge/resolve.go:90-93`).
- **Inconsistent path matching and status omission**: `RunMergeDriver` checks
  exact `.rwiki/catalog.json` or `/.rwiki/catalog.json`
  (`internal/merge/driver.go:28-31`), whereas `ResolveConflicts` and
  `InspectStatus` use `strings.HasSuffix(..., ".rwiki/catalog.json")` (and
  similarly for `manifest.json`), which also matches suffixes such as
  `foo.rwiki/catalog.json` (`internal/merge/resolve.go:59-77`,
  `internal/merge/setup.go:108-110`). `InspectStatus` omits unmerged `.rwiki/`
  files outside metadata and knowledge Markdown, while `ResolveConflicts`
  returns them in `ManualRequired` (`internal/merge/setup.go:105-121`,
  `internal/merge/resolve.go:101-103`).
- **Partial `ForceRegenerate` reporting**: `ResolveConflicts` backfills
  `res.ForceRegenerate` from `ForceRegenerateIDs(stateDir)` only when no new
  managed conflicts occurred during the call, so pre-existing queued IDs are
  omitted when a new managed conflict is resolved
  (`internal/merge/resolve.go:106-112`). `SetupMergeDriver` passes `""` as
  `stateDir` to `InspectStatus`, so its returned `Status.ForceRegenerate` is
  always empty (`internal/merge/setup.go:71-85`).
- **Unclosed `.gitattributes` markers**: If `# >>> rwiki >>>` exists without
  `# <<< rwiki <<<`, `upsertGitattributesBlock` appends a duplicate block,
  `removeGitattributesBlock` becomes a no-op, and `InspectStatus` still
  reports `GitattributesConfigured: true` as long as `"merge=rwiki"` appears
  anywhere in `.gitattributes` (`internal/merge/setup.go:99-103`,
  `internal/merge/setup.go:138-187`).
- **Root-only `.gitattributes` rules**: `renderGitattributesBlock` targets
  root `.rwiki/...` paths even though `driver.go`, `resolve.go`, and
  `InspectStatus` also match nested `/.rwiki/...` paths
  (`internal/merge/setup.go:37-43`, `internal/merge/driver.go:39-44`,
  `internal/merge/setup.go:123-130`).
- **Exit-code contract for `git merge-file`**: `runGitMergeFile` passes
  through `exec.ExitError.ExitCode()` (conflict count or error status) and
  returns `(1, err)` if starting `git` fails
  (`internal/merge/driver.go:166-177`).
