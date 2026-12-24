---
schema: 1
id: knowledge-engine/publishing-and-verification
kind: workflow
title: 'Publish Path: Validation, Stamping & Atomic Submit'
summary: 'End-to-end lifecycle of a knowledge submission: SubmitOptions gates, Checker.Stamp evidence stamping, structural validation, atomic store.Publish, and post-publish engine Reset; plus the read-only Checker.Resolve verify pass, --strict staleness failure, stable engine.Error codes, did-you-mean id suggestions, and ignore-engine citation invalidation.'
tags:
  - publish
  - verify
  - stamp
  - atomic
  - error-codes
  - invalidation
scope:
  - /internal/engine/
sources:
  - path: internal/engine/submit.go
    lines: 56-62
    hash: 04100c84c3e6fb72
    anchor: cfb0ed8cb14234f8
  - path: internal/engine/submit.go
    lines: 326-346
    hash: 04100c84c3e6fb72
    anchor: 91f4ecace8155b69
  - path: internal/engine/submit.go
    lines: 140-155
    hash: 04100c84c3e6fb72
    anchor: 6820909b464f828f
  - path: internal/evidence/freshness.go
    lines: 263-317
    hash: 10bc75a2115ff912
    anchor: bbf87a3f29227ba6
  - path: internal/knowledge/validate.go
    lines: 95-141
    hash: b1578991a8234719
    anchor: 1142ca1a7fa5e443
  - path: internal/knowledge/validate.go
    lines: 21-48
    hash: b1578991a8234719
    anchor: 136ac9db67b9991e
  - path: internal/engine/submit.go
    lines: 196-242
    hash: 04100c84c3e6fb72
    anchor: dd02a3ebfb5ccfd2
  - path: internal/engine/submit.go
    lines: 262-277
    hash: 04100c84c3e6fb72
    anchor: 3427516fc760254f
  - path: internal/engine/submit.go
    lines: 250-261
    hash: 04100c84c3e6fb72
    anchor: 76f897dbd85ad51c
  - path: internal/store/store.go
    lines: 630-637
    hash: d033529e18f0cc62
    anchor: ef37c8126df3cbf7
  - path: internal/store/store.go
    lines: 586-643
    hash: d033529e18f0cc62
    anchor: 10e26c744b8f6551
  - path: internal/engine/submit.go
    lines: 287-301
    hash: 04100c84c3e6fb72
    anchor: 869c2e2b05951266
  - path: internal/engine/engine.go
    lines: 99-106
    hash: a591e76aa0046296
    anchor: cd83c771cd080814
  - path: internal/evidence/freshness.go
    lines: 319-365
    hash: 10bc75a2115ff912
    anchor: a6212c19335e719b
  - path: internal/engine/verify.go
    lines: 89-108
    hash: 3cbbedfb3994249a
    anchor: 24630a9a2f0fe28a
  - path: internal/engine/verify.go
    lines: 37-41
    hash: 3cbbedfb3994249a
    anchor: 66539ca2e72c09a0
  - path: internal/cli/commands_core.go
    lines: 458-490
    hash: ab433d1fc8edbf8b
    anchor: 48531d0731a58a57
  - path: internal/cli/cli.go
    lines: "32"
    hash: 6c514156b8b0affe
    anchor: 0b027c6b067df46a
  - path: internal/engine/engine.go
    lines: 291-336
    hash: a591e76aa0046296
    anchor: 900f354741254909
  - path: internal/engine/engine.go
    lines: 197-210
    hash: a591e76aa0046296
    anchor: 406fb5b4488a386f
  - path: internal/engine/engine.go
    lines: 236-268
    hash: a591e76aa0046296
    anchor: a0912a67f576d64f
  - path: internal/engine/engine.go
    lines: 270-289
    hash: a591e76aa0046296
    anchor: 18391fc0a0512f6d
  - path: internal/engine/ignore_invalidation_test.go
    lines: 16-114
    hash: d72c6ad28e1e89a3
    anchor: d065d96a0b534ffb
  - path: internal/evidence/freshness.go
    lines: 285-294
    hash: 10bc75a2115ff912
    anchor: 7d352dab21d373fc
  - path: internal/evidence/freshness.go
    lines: 345-351
    hash: 10bc75a2115ff912
    anchor: 3beba62f40e13924
  - path: internal/engine/submit.go
    lines: 64-138
    hash: 04100c84c3e6fb72
    anchor: 4ec2d31679b1f861
  - path: internal/engine/submit.go
    lines: 16-43
    hash: 04100c84c3e6fb72
    anchor: d76cd24290305101
  - path: internal/engine/plan.go
    lines: 67-102
    hash: feecebbc5528a624
    anchor: 02ac2f8d78b66280
  - path: internal/engine/engine.go
    lines: 108-171
    hash: a591e76aa0046296
    anchor: 016fbb608978558f
  - path: internal/engine/status.go
    lines: 35-93
    hash: ba70ba130ed1d113
    anchor: f3af210c5090c8dc
  - path: internal/engine/plan.go
    lines: 12-65
    hash: feecebbc5528a624
    anchor: 06fc0447e022c7bd
  - path: internal/engine/plan.go
    lines: 104-118
    hash: feecebbc5528a624
    anchor: e57e4cf57f760336
  - path: internal/engine/engine.go
    lines: 212-234
    hash: a591e76aa0046296
    anchor: b41237392456950f
  - path: internal/engine/retrieve.go
    lines: 119-166
    hash: 1f6fc87a7492c170
    anchor: b446bb31272dce2e
  - path: internal/engine/retrieve.go
    lines: 198-281
    hash: 1f6fc87a7492c170
    anchor: 63f2c3fc5800aee1
  - path: internal/engine/retrieve.go
    lines: 300-319
    hash: 1f6fc87a7492c170
    anchor: 82a22ccd4271adb3
  - path: internal/engine/retrieve.go
    lines: 386-452
    hash: 1f6fc87a7492c170
    anchor: 2816ede5692be9eb
  - path: internal/engine/retrieve.go
    lines: 539-579
    hash: 1f6fc87a7492c170
    anchor: 3102ab29d5224110
  - path: internal/engine/retrieve.go
    lines: 608-647
    hash: 1f6fc87a7492c170
    anchor: 08ad6d8bee22ec9a
  - path: internal/engine/engine_test.go
    lines: 463-508
    hash: 5e325516f4dd74fb
    anchor: 51f71985c502f0e3
  - path: internal/engine/knowledge_boundary_test.go
    lines: 13-83
    hash: 925c3a49a9737cd7
    anchor: 8ebe14ebb1205459
  - path: internal/engine/preview_overlay_test.go
    lines: 15-88
    hash: e8c4eca39ad9c613
    anchor: 61f510a3e0170872
  - path: internal/engine/search_read_test.go
    lines: 411-435
    hash: c1b52e9e8da13723
    anchor: 1766df2fc446e519
  - path: internal/engine/status_plan_test.go
    lines: 17-43
    hash: 4e520ccd211c066d
    anchor: c3412b6298b9c9b1
related:
  - knowledge-engine/engine-and-retrieval
  - storage-and-policy/transactional-knowledge-store
  - knowledge-engine/evidence-and-freshness
  - knowledge-engine/knowledge-entry-contract
  - storage-and-policy/ignore-policy-and-secrets
  - knowledge-engine/discovery-and-planning
  - knowledge-engine/bm25f-search-index
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:01:11Z"
scope_state:
  files: 12
  hash: 4ab0af3a920ee99c
---

## Responsibility

One workflow owns how an `Editable`-form entry becomes a canonical `.rwiki/knowledge/<id>.md` file, and how published entries are re-checked. The engine is the single funnel every front end (CLI, hooks, generators) publishes through; a submission is all-or-nothing — nothing is written unless every entry is accepted (`internal/engine/submit.go:56-62`).

## Submit lifecycle (`Engine.Submit`)

1. **Normalize.** `normalize` trims fields, lowercases `kind`/`basis` (default `inferred`), dedupes `tags`/`related`/`scope`, and clears submitter-supplied `Hash`, `Anchor`, `ScopeState` and `Origin` on every source — provenance is engine-computed, never trusted from the submitter (`internal/engine/submit.go:326-346`). Missing ids derive from kind+title via `DefaultID` (`internal/engine/submit.go:140-155`).
2. **Stamp.** `Checker.Stamp` runs *before* structural validation because it folds body citations into the header sources, which rules like "basis source needs a file source" must see. It records each source's content hash and an anchor for line ranges, and the current scope membership; unstampable sources produce issues and are left unchanged. Excluded or out-of-project paths are hard errors (`source_excluded`) (`internal/evidence/freshness.go:263-317`).
3. **Validate.** Stamped issues plus `knowledge.ValidateStructure` (id, kind, title/summary limits, body size/fences, basis rules, source shape) are collected into `knowledge.Issues`; any error rejects the item (`internal/knowledge/validate.go:95-141`, issue codes at `internal/knowledge/validate.go:21-48`). Engine-level gates follow: `ReadHashes` mismatch → `source_changed` ("read it again"), duplicate id in one submission, `basis: confirmed` without `AllowConfirmed`, and replacing a curated (`managed: false`) entry without `Force` → `conflict` (`internal/engine/submit.go:196-242`).
4. **Render and gate.** `knowledge.Render` produces canonical bytes; a rendered entry over `store.MaxEntryBytes` is rejected as `entry_too_large` (`internal/engine/submit.go:262-277`). Unchanged resubmissions keep the previous `Origin` and produce no change (`internal/engine/submit.go:250-261`).
5. **Publish.** Each `IfMatch` revision becomes `store.Change.Check`. `Store.Publish` is a crash-safe multi-file transaction: exclusive lock in the txn dir, recovery of any interrupted publication, IfMatch revision check (`internal/store/store.go:630-637`), then content writes, manifest commit and per-file atomic renames inside a pinned `*os.Root` — a crash never leaves a half-written entry (`internal/store/store.go:586-643`). A rejected entry or `DryRun` returns `validation_failed` with nothing written (`internal/engine/submit.go:287-301`).
6. **Reset.** On success `Submit` and `Delete` call `e.Reset()`, which drops loaded items, the id map, the search index, and rebuilds a fresh `evidence.Checker` over the current file inventory, so the next call sees the just-published state rather than the pre-publish cache (`internal/engine/engine.go:99-106`).

```mermaid
flowchart LR
  A["entries + SubmitOptions"] --> B["normalize + DefaultID"]
  B --> C["Checker.Stamp (hash, anchor, scope state, citation fold)"]
  C --> D["knowledge.ValidateStructure + engine gates"]
  D -->|any error| E["validation_failed, nothing written"]
  D --> F["knowledge.Render + MaxEntryBytes"]
  F --> G["Store.Publish (lock, IfMatch, manifest, atomic renames)"]
  G --> H["Engine.Reset()"]
  H --> I["SubmitResult{Published, Publication}"]
```

## Verify: read-only resolution and `--strict`

`Engine.Verify` never rewrites entries: it runs `Checker.Resolve`, which reports integrity problems only — a source now off-limits by policy (`source_excluded`), a never-resolved source whose recorded line range is unusable, and body citations that resolve but were never recorded (`internal/evidence/freshness.go:319-365`). Evidence that resolved once (has a hash) and since changed or vanished is *staleness*, listed in `VerifyResult.Stale`/`Unknown`, not an error (`internal/engine/verify.go:89-108`, `internal/engine/verify.go:37-41`). The CLI `verify` command exits 1 on errors; with `--strict`, any stale entry also fails with exit code 5 (`ExitStale`) (`internal/cli/commands_core.go:458-490`, `internal/cli/cli.go:32`).

## Stable error codes

`engine.Error` carries a `Code`, `Msg` and `Hint`; the codes (`not_initialized`, `not_found`, `invalid_entry`, `invalid_input`, `validation_failed`, `conflict`, `busy`, `no_executor`, `budget_exhausted`, `executor_failed`, `internal`, `source_changed`) are part of the CLI contract, and `CodeOf` maps arbitrary errors — including `project.ErrNotInitialized` and `store.ErrNotFound`/`ErrBusy`/`ErrConflict` — onto them (`internal/engine/engine.go:291-336`).

## Unknown-id suggestions

`Item(id)` for a missing id returns `not_found` plus a "did you mean" hint from `closestIDs`: every entry id within edit distance `len(id)/2+2` (or sharing the same base path segment) is ranked by Levenshtein distance then lexicographically, top 3 shown (`internal/engine/engine.go:197-210`, `internal/engine/engine.go:236-268`, distance implementation at `internal/engine/engine.go:270-289`).

## Ignore-engine invalidation

Requirement: once a previously valid cited file becomes excluded by `.rwikiignore`/`.repowikiignore` (or gitignore), citations to it are invalidated. The test drives the full loop: after writing the ignore rule and reopening the engine, `ExplainPath` reports the file excluded via the `rwikiignore` tier; `Status` flips the entry to stale; `Verify` raises `source_excluded` errors; `Plan` schedules a refresh task; and resubmitting the entry citing the excluded file is refused by `Submit` (`internal/engine/ignore_invalidation_test.go:16-114`). The mechanism is shared: `Checker.file` surfaces `fsx.ErrExcluded`/`fsx.ErrOutside` from the policy-checked root, and both `Stamp` and `Resolve` map it to `source_excluded` (`internal/evidence/freshness.go:285-294`, `internal/evidence/freshness.go:345-351`).

## Submission parsing, authorization, and related resolution

- `ParseSubmission` accepts a Markdown entry file or exactly one complete JSON value (single object, array, or `{"entries":[...]}` wrapper), using `decodeJSON` (`DisallowUnknownFields`) to reject unknown fields and `requireEntries` to reject `null` elements (`internal/engine/submit.go:64-138`).
- `SubmitOptions` adds `AuthorizeSources` (invoked after structural validation passes on stamped entries) to validate executor source authorization, alongside `By`, `Run`, `Curated`, `Force`, `AllowConfirmed`, `DryRun`, `IfMatch`, and `ReadHashes` (`internal/engine/submit.go:16-43`). New entries submitted with `By: "human"` are stored as curated (`managed: false`) just like `Curated: true`, while updates keep the existing entry's `Managed` flag (`internal/engine/submit.go:196-242`).
- Both `Submit` and `Verify` resolve `related` warnings through `relatedResolver.known`, which suppresses warnings for existing entries, entries in the same submission, `plan.ActionCreate` tasks computed without freshness hashing, and node ids read from the progressive catalog (`observe.WorktreeStore.ReadCatalog`) (`internal/engine/plan.go:67-102`).

## Loading boundary and feature-branch preview overlay

`Engine.load` reads every canonical entry through `e.Store.Files()` and `e.Store.Read(f.ID)` rather than direct filesystem reads. When `DisablePreviewOverlay` is false and `e.P.Git` is non-nil, it also overlays branch-local preview entries from `project.PreviewDir(e.P.StateDir(), branch)` onto `e.items`/`e.byID`, marks them `Preview: true`, and re-sorts `e.items` by id (`internal/engine/engine.go:108-171`).

## Status, planning, and freshness caching

- `Engine.Status` returns `Next: ["rwiki init"]` if uninitialized; otherwise it tallies counts, collects dirty non-`.rwiki/` paths from `Git.Status` (stripped of `e.P.RelRoot()`), reports invalid file names (`id_invalid`) and parse failures (`parse_failed`), flags stale entries whose stale source file is dirty in `Uncommitted`, lists `Unknown` entries, and suggests `rwiki generate`, `rwiki update`, or `rwiki verify` (`internal/engine/status.go:35-93`).
- `Engine.ProjectFiles` lists policy-allowed paths and sizes from `e.Root`, `Engine.Plan` builds `plan.Result` with freshness checking enabled (internal `plan` skips hashing when `freshness` is false), and `Summary` aggregates `ActionCreate`, `ActionRefresh`, and `ActionExtend` counts into `PlanSummary` (`internal/engine/plan.go:12-65`, `internal/engine/plan.go:104-118`).
- `Engine.Freshness` caches the full `checker.Check` result (including scope drift), while `Engine.FreshnessSources` calls `checker.CheckSources` without scanning the full repository inventory for drift (`internal/engine/engine.go:212-234`).

## Retrieval, editable round-trip, and safe diffs

- `Engine.Overview` always emits `overview` and `architecture` entries with summaries in `Intro`, then adds remaining entries as id/title `CatalogGroup` items ordered by `knowledge.Kinds` within the token budget, counting skipped items in `Omitted` (`internal/engine/retrieve.go:119-166`).
- `Engine.Search` requires a query or path, validates `fsx.Clean(o.Path)` and `o.Kinds`, queries the lazy BM25F index (or ranks by `coverage`: `3` direct citation, `2` scope match, `1` descendant citation or static scope prefix), attaches matching section snippets and `StaleSources`, and always returns at least the first hit while clearing its snippets and setting `Truncated: true` if over budget (`internal/engine/retrieve.go:198-281`, `internal/engine/retrieve.go:300-319`).
- `Engine.Editable` renders the entry stripped of engine stamps (`evidence.Editable`) for round-trip edits; `Engine.Read` supports `NoDrift` (uses `FreshnessSources`), optional `Section` scoping with subsections, and budget truncation returning the `Next` anchor (`internal/engine/retrieve.go:386-452`).
- `Engine.Sources` returns source statuses with optional line-numbered excerpts (omitted for `SourceMissing`/`SourceExcluded`) and git diffs attached at most once per changed/missing file, recording budget-dropped refs in `Omitted` (`internal/engine/retrieve.go:539-579`). `sourceDiff` verifies that `en.Origin.Commit` exists, `e.Root.Check(p)` passes, the work-tree path (if present) is a regular file, and the origin commit entry is `"blob"` (or absent if the file exists locally) so directories cannot pull excluded files into `Git.Diff` (`internal/engine/retrieve.go:608-647`).

## Engine test coverage

- `TestParseSubmission` verifies Markdown, single-object, array, spaced/wrapped `{"entries":[...]}` decoding, trailing-text rejection, unknown-field rejection, and `null`-element rejection (`internal/engine/engine_test.go:463-508`).
- `TestContractAEngineLoadUsesStoreReadBoundary` verifies that `Engine.load` rejects oversized (`>4MiB`) files via `Store.Read` and classifies symlinked entries pointing outside `e.Store.Dir` as invalid without leaking sentinel content (`internal/engine/knowledge_boundary_test.go:13-83`).
- `TestFeatureBranchPreviewOverlayComposesOverMainWiki` verifies that feature-branch preview entries override matching ids and add new entries with `Preview: true` while `main` remains isolated (`internal/engine/preview_overlay_test.go:15-88`).
- `TestBodyCitationIssuesNameTheLine` verifies unstampable inline citations report `field: "body"` with the body line number rather than a synthetic source index (`internal/engine/search_read_test.go:411-435`).
- `TestResetClearsFreshnessCache` verifies cached `Item` freshness stays stable until `Reset` rebuilds the checker (`internal/engine/status_plan_test.go:17-43`).
