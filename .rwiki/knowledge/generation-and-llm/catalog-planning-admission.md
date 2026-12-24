---
schema: 1
id: generation-and-llm/catalog-planning-admission
kind: workflow
title: Catalog Planning & Admission
summary: 'How a target repository becomes a generation plan: progressive LLM catalog planning in internal/generate/catalog.go, hint/outline assembly in outline.go, and the admission gates (ignore policy, read-file byte caps, context-token budget, revision/TOCTOU evidence) that decide which files and requests may enter the knowledge store, with outcomes recorded for later incremental diffing.'
tags:
  - catalog
  - planning
  - admission
  - hints
  - freshness
  - llm
  - incremental
scope:
  - /internal/generate/
sources:
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 34-55
    hash: 83e50fa79f82f903
    anchor: 4612737129f39d57
  - path: docs/adr/0004-content-hash-freshness.md
    lines: 14-39
    hash: 201a110e3b8cc8e1
    anchor: 6220c6c313100308
  - path: internal/generate/catalog.go
    lines: 56-132
    hash: 25e25842ac2202a0
    anchor: 501730702a7972fd
  - path: internal/generate/catalog.go
    lines: 19-50
    hash: 25e25842ac2202a0
    anchor: 48028d1daef52ea3
  - path: internal/generate/catalog.go
    lines: 1139-1221
    hash: 25e25842ac2202a0
    anchor: c547d75351e1e55d
  - path: internal/generate/catalog.go
    lines: 1223-1276
    hash: 25e25842ac2202a0
    anchor: a5680c3ed2b27627
  - path: internal/generate/catalog.go
    lines: 1098-1117
    hash: 25e25842ac2202a0
    anchor: 9242bcb38576e04e
  - path: internal/generate/catalog.go
    lines: 1074-1096
    hash: 25e25842ac2202a0
    anchor: 6416b7b4b46b2956
  - path: internal/generate/catalog.go
    lines: 133-151
    hash: 25e25842ac2202a0
    anchor: 4b657479b41a19b7
  - path: internal/generate/catalog.go
    lines: 1039-1072
    hash: 25e25842ac2202a0
    anchor: 50682294bbd7a8e7
  - path: internal/generate/catalog.go
    lines: 158-277
    hash: 25e25842ac2202a0
    anchor: 413d44ed506166ca
  - path: internal/generate/catalog.go
    lines: 1325-1396
    hash: 25e25842ac2202a0
    anchor: 101221d36a90bfe3
  - path: internal/generate/catalog.go
    lines: 1412-1435
    hash: 25e25842ac2202a0
    anchor: 7561e01e085bb48d
  - path: internal/generate/catalog.go
    lines: 1289-1323
    hash: 25e25842ac2202a0
    anchor: 05907670bce833b1
  - path: internal/generate/catalog.go
    lines: 1465-1507
    hash: 25e25842ac2202a0
    anchor: 17560162016676f6
  - path: internal/generate/catalog.go
    lines: 1437-1463
    hash: 25e25842ac2202a0
    anchor: 27aab9b09d2708ea
  - path: internal/generate/catalog.go
    lines: 303-365
    hash: 25e25842ac2202a0
    anchor: 64254c361db52b2b
  - path: internal/generate/run.go
    lines: 282-290
    hash: 9aeeaf8793b8d219
    anchor: b0e80f9c28fad2f6
  - path: internal/generate/run.go
    lines: 297-328
    hash: 9aeeaf8793b8d219
    anchor: e2181a04849a28d0
  - path: internal/generate/run.go
    lines: 375-393
    hash: 9aeeaf8793b8d219
    anchor: 84a4986660332476
  - path: internal/generate/catalog.go
    lines: 367-381
    hash: 25e25842ac2202a0
    anchor: 228c43a827e273f7
  - path: internal/generate/catalog.go
    lines: 385-462
    hash: 25e25842ac2202a0
    anchor: 9a21d30e64db166d
  - path: internal/generate/run.go
    lines: 413-421
    hash: 9aeeaf8793b8d219
    anchor: c96b22740c837ec9
  - path: internal/generate/catalog.go
    lines: 561-833
    hash: 25e25842ac2202a0
    anchor: 4e766c2b3227960b
  - path: internal/generate/catalog.go
    lines: 466-530
    hash: 25e25842ac2202a0
    anchor: 5e45b1c394dcddae
  - path: internal/generate/run.go
    lines: 422-501
    hash: 9aeeaf8793b8d219
    anchor: e3983bbba4276637
  - path: internal/generate/run.go
    lines: 502-544
    hash: 9aeeaf8793b8d219
    anchor: 879778c74552a4b8
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    hash: 83e50fa79f82f903
  - path: internal/generate/run.go
    lines: 549-601
    hash: 9aeeaf8793b8d219
    anchor: 59e031fcac38a8e9
  - path: internal/generate/run.go
    lines: 1282-1368
    hash: 9aeeaf8793b8d219
    anchor: c9b5fdc699dba190
  - path: internal/generate/run.go
    lines: 1292-1300
    hash: 9aeeaf8793b8d219
    anchor: aa08fdbaa04e76af
  - path: internal/generate/prompt.go
    lines: 162-168
    hash: e03a3af0c64f4879
    anchor: 2fc5ab76e2768255
  - path: internal/generate/outline.go
    lines: 26-40
    hash: f2ac49ece0f3e37c
    anchor: 88ad9dad733ea29a
  - path: internal/generate/outline.go
    lines: 112-189
    hash: f2ac49ece0f3e37c
    anchor: e36269d5818d964a
  - path: internal/generate/outline.go
    lines: 42-53
    hash: f2ac49ece0f3e37c
    anchor: bed9163fca0e3400
  - path: internal/generate/outline.go
    lines: 120-165
    hash: f2ac49ece0f3e37c
    anchor: 993cdf24e710eb26
  - path: internal/generate/outline.go
    lines: 55-106
    hash: f2ac49ece0f3e37c
    anchor: 0c507ba897dc34c3
  - path: internal/generate/run.go
    lines: 1318-1344
    hash: 9aeeaf8793b8d219
    anchor: f922c3341af9a126
  - path: internal/generate/outline.go
    lines: 418-470
    hash: f2ac49ece0f3e37c
    anchor: cb4fb35357f9ea93
  - path: internal/generate/run.go
    lines: 1346-1352
    hash: 9aeeaf8793b8d219
    anchor: 305900765b2b0dee
  - path: docs/adr/0004-content-hash-freshness.md
    hash: 201a110e3b8cc8e1
  - path: internal/generate/run.go
    lines: 1353-1370
    hash: 9aeeaf8793b8d219
    anchor: cfc9079a53189b94
  - path: internal/generate/run.go
    lines: 1401-1474
    hash: 9aeeaf8793b8d219
    anchor: b364ffc7e2bacd96
  - path: internal/generate/run.go
    lines: 1516-1543
    hash: 9aeeaf8793b8d219
    anchor: 1fb629bf9a88467e
  - path: internal/generate/outline.go
    lines: 773-859
    hash: f2ac49ece0f3e37c
    anchor: 5917508fdb5cb2b8
  - path: internal/generate/run.go
    lines: 1235-1249
    hash: 9aeeaf8793b8d219
    anchor: 5e618d914514ae8c
  - path: internal/generate/admission_test.go
    lines: 24-90
    hash: eff604a9fab6d881
    anchor: d38e7d928a65b0ac
  - path: internal/generate/outline.go
    lines: 169-188
    hash: f2ac49ece0f3e37c
    anchor: a9963fb86e05e74d
related:
  - modules/generate
  - modules/plan
  - modules/evidence
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:01:32Z"
scope_state:
  files: 41
  hash: 7568c3cd228ecfad
---

## Catalog discovery & structuring

`PlanProgressiveCatalog` (`internal/generate/catalog.go:56-132`) builds a Qoder-style multi-level wiki catalog from a target repo in one Level-0 call plus iterative expansions, driven by `CatalogPlanOptions` (`internal/generate/catalog.go:19-50`): depth is capped at 4, concurrency at 4, entries default to `defaultCatalogMaxEntries`, and optional `CustomPrompt` instructions are forwarded to the system prompt.

1. **Digests, not source dumps.** `buildRepoDigest` buckets non-test files by top-2-level directory, sorts by total bytes, shows the top 65 buckets plus up to 3 root README/manifest excerpts capped by `trimLines` (`internal/generate/catalog.go:1139-1221`). Child expansions get a narrower `buildScopeDigest` over the parent's scope globs (`internal/generate/catalog.go:1223-1276`).
2. **Level 0.** `buildLevel0Prompt` asks for 4–9 top-level chapters and seeds it with up to 30 modules from the baseline `plan.Result` (`internal/generate/catalog.go:1098-1117`). The system prompt enforces strict-JSON output matching the schema requested by the task from the supplied digest only (no tools), kebab-case slugs, fixed kind vocabulary, real file paths only, and optional `customPrompt` guidance (`internal/generate/catalog.go:1074-1096`). If the model omits `overview`, a synthetic root node is prepended with a localized title (`internal/generate/catalog.go:133-151`).
3. **Progressive expansion.** For each level 1..maxDepth, expandable parents are gated by `shouldExpandNode` scope thresholds: level 1 needs ≥6 code files or ≥2 subdirs, level 2 needs ≥18 files and ≥2 subdirs, deeper levels ≥45 (`internal/generate/catalog.go:1039-1072`). Parents expand concurrently; each child prompt carries the parent's scope digest, the existing ID list, and a per-parent child cap of `min(6, remaining)` (`internal/generate/catalog.go:158-277`). Expansion stops early when no node is added at a level.
4. **Sanitization.** `sanitizeCatalogNode` slugifies (falling back to `section-N`), prefixes the ID with the parent's, deduplicates with `-2`…`-49` suffixes, validates against `knowledge.ValidID`, normalizes the kind (overview/architecture forced for those IDs, else default `module`), forces `Expandable` false when the scope is empty, and validates reads via `validateReadFiles` (`internal/generate/catalog.go:1325-1396`). `sanitizeScopes` turns raw prefixes into globs (`/`-suffixed), deduplicates, and drops anything `fsx.CompileGlob` rejects — this is the handoff point to the ignore-policy/compilation layer (`internal/generate/catalog.go:1412-1435`). `parseCatalogNodes` tolerates markdown fences, a `{"nodes": [...]}` envelope, or a bare array (`internal/generate/catalog.go:1289-1323`).
5. **Read-file fallback.** When a node gets fewer than two valid read files, `fallbackReadFiles` scores scope-matching files — README 100, manifest 80, code 40 minus 3 per path depth, SQL 5 — skips tests and files over `maxCatalogReadBytes`, and returns up to 8 (`internal/generate/catalog.go:1465-1507`). `validateReadFiles` keeps only paths present in the project file index, caps at 10 (`internal/generate/catalog.go:1437-1463`).

## From catalog entry to generation unit

`CatalogToTasks` (`internal/generate/catalog.go:303-365`) converts persisted `observe.CatalogNode`s into `plan.Task` items: IDs already present in `existing` (built from `eng.Items()` as `existingSet` in `internal/generate/run.go:282-290`) are skipped so incremental runs only create new entries; phases order overview=0, L0=1, L1=2, L2+=3. When a node omits `Uses`, `CatalogToTasks` derives fallback dependencies: `architecture` gets all level-0 chapters other than `overview` and `architecture`, parents with children get their direct child IDs, and other child nodes get their `ParentID`.

When `ProgressiveCatalog` is enabled and `!DryRun`, `obsStore.ReadCatalog()` reloads a complete saved `CatalogPlan` of matching language instead of re-planning unless `ReplanCatalog` applies; otherwise, when `!o.CreateOnlyEvolved` and `(o.Operation != "update" || o.Actions[plan.ActionCreate] || o.EvolveCatalog)`, `PlanProgressiveCatalog` runs with `eng.P.PromptCacheRoot()` and `CustomPrompt` folded into `buildPromptCacheKey` (`internal/generate/run.go:297-328`) and writes incremental and final snapshots via `obsStore.WriteCatalog` (`internal/generate/run.go:375-393`).

When a saved catalog is reused (`!o.ReplanCatalog`) and the executor implements `TextCompleter`, `DetectCatalogDrift` compares covering nodes (`isCatalogCoveringNode`: non-empty scope, excluding `overview` and `architecture`, `internal/generate/catalog.go:367-381`) against non-test code files and baseline modules (`isModuleCoveredByScopes`) without calling an LLM, returning `UncoveredFiles`, `UncoveredPercent`, `UncoveredModules`, and `ObsoleteNodes` (`internal/generate/catalog.go:385-462`, `internal/generate/run.go:413-421`). Incremental evolution then runs through `EvolveProgressiveCatalog` (`internal/generate/catalog.go:561-833`), driven by `CatalogEvolutionOptions` and returning `CatalogEvolutionResult` (`internal/generate/catalog.go:466-530`), which requests a minimal JSON patch (`add`, `update_scope`, `remove`) to safely drop verified obsolete leaves, merge updated scopes/reads/briefs on existing non-overview nodes, mount new nodes (with optional 1-level child expansion), renumber `Order`, recompute `overview.Uses`, and flag `OverviewDirty` when top-level non-overview IDs change:

- If `effectiveOnly` targets a baseline module absent from `catalogMeta` and uncovered per `FindCatalogCoveringNode` (`internal/generate/catalog.go:466-530`), `run` mounts only `TargetModules` with `AllowRemovals: false`, persists the patched catalog, and remaps `effectiveOnly` to the added/updated semantic IDs (`internal/generate/run.go:422-501`).
- Otherwise, when `drift.HasChanges()` and `(o.EvolveCatalog || (o.Operation == "update" && o.Actions[plan.ActionCreate] && !o.NoEvolveCatalog))`, `run` evolves the catalog with `AllowRemovals: true`, persists non-empty patches, records `evolvedAdded`/`evolvedUpdated`/`evolvedRemoved`, and sets `evolvedRefreshOverview` when `evRes.OverviewDirty && existingSet["overview"]` (`internal/generate/run.go:502-544`).

`skipExisting` skips every ID in `existingSet` only when `len(effectiveOnly) == 0 && !o.ReplanCatalog`, and even then lets `evolvedUpdated` nodes and (when `evolvedRefreshOverview`) `overview` through (`internal/generate/run.go:549-601`). Existing IDs emitted by `CatalogToTasks` become `plan.ActionExtend` if in `evolvedUpdated` or `plan.ActionRefresh` otherwise; non-existing IDs are filtered out when `o.CreateOnlyEvolved && !evolvedAdded[id]`; and baseline `ActionRefresh`/`ActionExtend` tasks are preserved unless already seen or in `evolvedRemoved` (`internal/generate/run.go:549-601`). This file-per-entry persistence is exactly the "files as the store" decision of [ADR-0002](docs/adr/0002-files-as-the-knowledge-store.md), which rejects the SQLite baseline in favor of `.repowiki/knowledge/<id>.md` entries published atomically.

## Outline assembly for each task

`runner.prepare` (`internal/generate/run.go:1282-1368`) builds the per-task request (including `PromptCacheKey`, `CustomPrompt`, `ContextTokens`, `MaxReadLines`, and `MaxToolBytes`):

- `ReadHints: buildReadHints(e.Root, t.Read, readWindow)` — `readWindow` is `maxReadLines` for the embedded executor, or the target from `agentReadLimits(r.o.MaxReadLines)` (at most 80) for an external `AgentExecutor` (`internal/generate/run.go:1292-1300`, `internal/generate/prompt.go:162-168`); hints summarize each recommended file's line count and, for Go files longer than `readWindow`, top-level symbol spans (`SymbolSpan`, `FileHint`, `internal/generate/outline.go:26-40`).
- `IgnoreSummary: e.Root.Policy.PromptSummary()` — the repository ignore policy is handed to the model as a prompt summary so it knows which paths are excluded; hint paths additionally pass `root.Check` (confinement + ignore) and unreadable/excluded files are simply omitted (`internal/generate/outline.go:112-189`).
- Hint rendering is bounded by `maxReadHintsBytes` total and by `outlineFileLimit`, which aligns outline reading with `read_file`'s byte cap so hints never advertise files `read_file` refuses (`internal/generate/outline.go:42-53`, `internal/generate/outline.go:120-165`). `buildReadHints` reserves the path budget of later files before spending bytes on an earlier file's symbols, and `sanitizeHintPath` escapes control characters in untrusted filenames before they enter the prompt (`internal/generate/outline.go:55-106`).
- For refresh/extend tasks, `prepare` captures the entry revision, loads the editable entry into `req.Current`, builds `carriedEvidence` from the previous verified entry, and when `t.Stale` is non-empty fetches source diffs (`Budget: 6000`), sorts the selected sources by path so citation order does not change the hints (canonicalizing only the diffs already selected within the budget), and calls `buildUpdateHints`, which maps unified-diff hunks to minimal enclosing Go symbol ranges or line spans so the update reads only the affected code (`internal/generate/run.go:1318-1344`, `internal/generate/outline.go:418-470`).
- `req.Related` resolves each ID in `t.Uses` from published entries via `e.Item(id)`, falling back to `r.catalogMeta[id]` (`Title` and `Brief`) when the sibling entry does not yet exist (`internal/generate/run.go:1346-1352`).
- A hash snapshot of every file in `t.Read` plus the task's scope (up to 2000 paths, via `e.Root.HashFile`) is taken at prepare time (`internal/generate/run.go:1353-1370`). At submit time (`submitAttempt`), read-verifying executors pass `AuthorizeSources` (invoking `authorizeEvidence` against the `ReadLog` and `carriedEvidence`, failing closed if `ReadLog` is nil), while external executors pass the prepare-time `snapshot` as `ReadHashes` to `r.eng.Submit` (`internal/generate/run.go:1401-1474`, `internal/generate/run.go:1516-1543`). This is the content-hash freshness mechanism of [ADR-0004](docs/adr/0004-content-hash-freshness.md): each source records a file hash and, for ranges, an anchor hash, and freshness is evaluated on every read (`ok` / `in_place` / `moved` / `changed` / `missing`) rather than against a git baseline.

## Admission outcomes and the evidence carried forward

`carriedEvidence` (`internal/generate/outline.go:773-859`) decides which citations from a prior entry survive into a refresh: `Allows` authorizes a source only when its stamped hash and anchor match the prepare-time snapshot **and** every occurrence sits in a body block that is unchanged with clean sibling dependencies; `moved` sources are deliberately never auto-inherited, only surfaced as re-read hints, and `Hashes()` lets `engine.Submit` enforce TOCTOU consistency on all carried paths, even those outside `t.Scope`/`t.Read`. On a repair retry after an issue with code `engine.CodeSourceChanged`, `runTask` clears the agent conversation (`agent.agy = agyConversation{}`) and refreshes the snapshot hashes from disk, because the previous conversation may contain superseded file contents (`internal/generate/run.go:1235-1249`).

The LLM request admission gate is separate from file admission: every `Client.Complete` passes a context-token estimate (`EstimateRequestTokens` vs `effectiveContextTokens`) and a cumulative Meter reservation **before any HTTP dispatch**; over-budget requests fail with `ErrContextBudget` and the meter is not charged. `admission_test.go` verifies the end-to-end contract: with a 280-token `ContextTokens` profile the task ends `StatusFailed` with zero HTTP calls, no meter charge, and no entry published; a legal budget publishes cleanly (`internal/generate/admission_test.go:24-90`).

```mermaid
flowchart LR
  subgraph catalog["Catalog planning & evolution (catalog.go)"]
    D1[buildRepoDigest / buildScopeDigest] --> L0[Level-0 prompt + parseCatalogNodes]
    L0 --> S1[sanitizeCatalogNode + validateReadFiles]
    S1 --> EXP{shouldExpandNode?}
    EXP -- expandable --> L1[buildChildLevelPrompt workers]
    L1 --> S1
    EXP -- leaf or cap --> CT[CatalogToTasks skip existing + fallback Uses]
    SAV[saved catalog.json] --> DR[DetectCatalogDrift]
    DR -- drift or uncovered only --> EV[EvolveProgressiveCatalog]
    EV --> CT
  end
  subgraph prepare["Task prepare (run.go / outline.go)"]
    CT --> PR[runner.prepare]
    PR --> RH[buildReadHints ignore Check + byte caps]
    PR --> ST[diff buildUpdateHints if t.Stale]
    PR --> CE[buildCarriedEvidence hash+anchor]
    PR --> SNAP[scope hash snapshot]
  end
  subgraph admit[Admission]
    PR --> EST[EstimateRequestTokens vs ContextTokens]
    EST -- exceed --> REJ[ErrContextBudget no HTTP no meter no publish]
    EST -- pass --> SUB[engine.Submit TOCTOU re-check + publish]
  end
```

## Pitfalls

- L0 catalog failure is fatal (`level 0 catalog returned no valid nodes`, `internal/generate/catalog.go:56-132`); child-level expansion failures are silently dropped and the level terminates when nothing is added (`internal/generate/catalog.go:158-277`).
- `CatalogToTasks` skips `existing` IDs on normal incremental runs; existing nodes only regenerate when entries were deleted, when `effectiveOnly` or `ReplanCatalog` clears `skipExisting` (switching them to `plan.ActionRefresh`), or when catalog evolution puts them in `evolvedUpdated` (switched to `plan.ActionExtend`) or sets `evolvedRefreshOverview` for `overview`. `Operation == "update"` skips planning a missing catalog unless `plan.ActionCreate` or `EvolveCatalog` is set, and `CreateOnlyEvolved` always skips planning a missing catalog (`internal/generate/run.go:297-328`, `internal/generate/run.go:549-601`).
- Hint byte budgets degrade in order symbols → line counts → bare path before a file is dropped entirely, and `buildReadHints` returns nil when no file was annotated (no readable file exceeds `readWindow`), so `ReadHints` can be nil even when `t.Read` is non-empty (`internal/generate/outline.go:169-188`).
