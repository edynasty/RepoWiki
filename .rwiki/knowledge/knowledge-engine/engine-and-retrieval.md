---
schema: 1
id: knowledge-engine/engine-and-retrieval
kind: module
title: Engine Lifecycle and Progressive Retrieval
summary: Owns Engine initialization, lazy entry loading with feature-branch preview overlays, lazy BM25F index construction, freshness caching, stable CLI error codes, budgeted progressive retrieval (overview, search, read, editable, sources), and engine-side plan/related resolution. Read it before changing how projects open, how entries load or cache, how retrieval enforces token budgets, or how error codes map.
tags:
  - engine
  - facade
  - retrieval
  - budget
  - preview-overlay
  - freshness
  - error-codes
  - planning
scope:
  - /internal/engine/
sources:
  - path: internal/engine/engine.go
    lines: 1-5
    hash: a591e76aa0046296
    anchor: 84d81c7ec8dfc604
  - path: internal/engine/engine.go
    lines: 23-57
    hash: a591e76aa0046296
    anchor: 4f4659d9533059df
  - path: internal/engine/engine.go
    lines: 59-88
    hash: a591e76aa0046296
    anchor: 44c5139c24421d3c
  - path: internal/engine/engine.go
    lines: 90-97
    hash: a591e76aa0046296
    anchor: bf34c6f8150440b3
  - path: internal/engine/engine.go
    lines: 99-106
    hash: a591e76aa0046296
    anchor: cd83c771cd080814
  - path: internal/engine/submit.go
    lines: 287-301
    hash: 04100c84c3e6fb72
    anchor: 869c2e2b05951266
  - path: internal/engine/engine.go
    lines: 108-134
    hash: a591e76aa0046296
    anchor: a7d38d1becf77b73
  - path: internal/engine/engine.go
    lines: 135-171
    hash: a591e76aa0046296
    anchor: 3d94cd1cfb587326
  - path: internal/engine/engine.go
    lines: 29-31
    hash: a591e76aa0046296
    anchor: 8f268ef53c60105a
  - path: internal/engine/engine.go
    lines: 173-187
    hash: a591e76aa0046296
    anchor: 206936ed9b066a0e
  - path: internal/engine/engine.go
    lines: 189-210
    hash: a591e76aa0046296
    anchor: c0988bd36e52346b
  - path: internal/engine/engine.go
    lines: 236-289
    hash: a591e76aa0046296
    anchor: 5af058c6dfe8415f
  - path: internal/engine/engine.go
    lines: 212-234
    hash: a591e76aa0046296
    anchor: b41237392456950f
  - path: internal/engine/engine.go
    lines: 291-298
    hash: a591e76aa0046296
    anchor: 92614ba20fb586e8
  - path: internal/engine/engine.go
    lines: 300-316
    hash: a591e76aa0046296
    anchor: 9ffd128c8931520d
  - path: internal/engine/engine.go
    lines: 318-336
    hash: a591e76aa0046296
    anchor: 52d2bb0bf6c6a5be
  - path: internal/engine/retrieve.go
    lines: 21-27
    hash: 1f6fc87a7492c170
    anchor: 3246088e634d771b
  - path: internal/engine/retrieve.go
    lines: 119-125
    hash: 1f6fc87a7492c170
    anchor: 28c6c4061e08a0ab
  - path: internal/engine/retrieve.go
    lines: 208-213
    hash: 1f6fc87a7492c170
    anchor: 5ca3aa8fde49f268
  - path: internal/engine/retrieve.go
    lines: 406-408
    hash: 1f6fc87a7492c170
    anchor: 224902a8b3a673ff
  - path: internal/engine/retrieve.go
    lines: 29-99
    hash: 1f6fc87a7492c170
    anchor: a22cef0c55419722
  - path: internal/engine/retrieve.go
    lines: 101-166
    hash: 1f6fc87a7492c170
    anchor: 544e43e6b598d294
  - path: internal/engine/retrieve.go
    lines: 169-227
    hash: 1f6fc87a7492c170
    anchor: ae2076d64b39e8ae
  - path: internal/engine/retrieve.go
    lines: 297-329
    hash: 1f6fc87a7492c170
    anchor: e801f91a5fc4139d
  - path: internal/engine/retrieve.go
    lines: 228-249
    hash: 1f6fc87a7492c170
    anchor: 812ac21daaacb681
  - path: internal/engine/retrieve.go
    lines: 250-295
    hash: 1f6fc87a7492c170
    anchor: c2e271aebc88c856
  - path: internal/engine/retrieve.go
    lines: 265-290
    hash: 1f6fc87a7492c170
    anchor: 61438a7da9f946fe
  - path: internal/engine/retrieve.go
    lines: 368-372
    hash: 1f6fc87a7492c170
    anchor: 3b9cebca2a73f5ca
  - path: internal/engine/retrieve.go
    lines: 331-366
    hash: 1f6fc87a7492c170
    anchor: 378d3b130b026ba1
  - path: internal/engine/retrieve.go
    lines: 398-452
    hash: 1f6fc87a7492c170
    anchor: c229be8ddfc20383
  - path: internal/engine/retrieve.go
    lines: 454-504
    hash: 1f6fc87a7492c170
    anchor: 768792ad041633d1
  - path: internal/engine/retrieve.go
    lines: 374-396
    hash: 1f6fc87a7492c170
    anchor: 3f29b6ce9f42c1bd
  - path: internal/engine/retrieve.go
    lines: 506-606
    hash: 1f6fc87a7492c170
    anchor: 105637a88b3b6cb8
  - path: internal/engine/retrieve.go
    lines: 554-576
    hash: 1f6fc87a7492c170
    anchor: 3267c16875bd672d
  - path: internal/engine/retrieve.go
    lines: 608-647
    hash: 1f6fc87a7492c170
    anchor: 08ad6d8bee22ec9a
  - path: internal/engine/plan.go
    lines: 12-27
    hash: feecebbc5528a624
    anchor: 32fbec50e7ee3b01
  - path: internal/engine/plan.go
    lines: 29-65
    hash: feecebbc5528a624
    anchor: a76dd518298b6505
  - path: internal/engine/plan.go
    lines: 104-118
    hash: feecebbc5528a624
    anchor: e57e4cf57f760336
  - path: internal/engine/status.go
    lines: 11-33
    hash: ba70ba130ed1d113
    anchor: ab217bc3e8d2020a
  - path: internal/engine/plan.go
    lines: 66-102
    hash: feecebbc5528a624
    anchor: 5760390a62a428b5
  - path: internal/engine/submit.go
    lines: 158-178
    hash: 04100c84c3e6fb72
    anchor: d75c9cfd21891344
  - path: internal/engine/verify.go
    lines: 42-111
    hash: 3cbbedfb3994249a
    anchor: 51a0458bcfa6e4e4
  - path: internal/engine/engine.go
    lines: 137-168
    hash: a591e76aa0046296
    anchor: df2e0f32747864cd
  - path: internal/engine/retrieve.go
    lines: 126-140
    hash: 1f6fc87a7492c170
    anchor: d54a29b54dc852f3
  - path: internal/engine/retrieve.go
    lines: 214-220
    hash: 1f6fc87a7492c170
    anchor: b41dd7cbe1999d94
  - path: internal/engine/retrieve.go
    lines: 613-647
    hash: 1f6fc87a7492c170
    anchor: 0db032ae8aeaf53a
related:
  - knowledge-engine
  - knowledge-engine/knowledge-entry-contract
  - knowledge-engine/evidence-and-freshness
  - knowledge-engine/bm25f-search-index
  - knowledge-engine/discovery-and-planning
  - storage-and-policy/ignore-policy-and-secrets
  - storage-and-policy/transactional-knowledge-store
  - storage-and-policy/project-discovery-and-config
  - generation-and-runtime/observability-and-run-logs
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:11:25Z"
scope_state:
  files: 12
  hash: 4ab0af3a920ee99c
---

## Responsibility

`engine.Engine` is RepoWiki's single façade for CLI commands, skills, hooks, and generators (`internal/engine/engine.go:1-5`). It binds a discovered `project.Project`, a policy-confined `fsx.Root`, a `store.Store`, and an `evidence.Checker` backed by `root.Files`, while caching loaded `Item` records, parsed `knowledge.Section` slices, freshness results, and the BM25F `index.Index` (`internal/engine/engine.go:23-57`). See `knowledge-engine` for the package-wide overview and sibling entries for entry schema, anchoring, indexing, and planning internals.

```mermaid
flowchart LR
  callers["CLI / skills / hooks / generators"] --> eng["engine.Engine"]
  eng -->|"Open / OpenProject"| root["fsx.Root + store.Store"]
  eng -->|"load (sync.Once)"| items["Item[] (canonical + preview overlay)"]
  eng -->|"searchIndex (lazy)"| idx["index.Index (BM25F)"]
  eng -->|"Freshness / FreshnessSources"| chk["evidence.Checker"]
  eng -->|"Overview / Search / Read / Editable / Sources"| ret["Budgeted retrieval"]
  eng -->|"ProjectFiles / Plan / relatedResolver"| pl["plan.Build + observe catalog"]
```

## Lifecycle, Loading, and Caching

`Open(ctx, dir)` discovers the project via `project.Discover` and delegates to `OpenProject(p)` (`internal/engine/engine.go:59-88`). `OpenProject` confines file access through `p.OpenRoot()`, initializes `Store` at `p.StoreDir()` with backups in `filepath.Join(p.StateDir(), "backups")`, and wires `evidence.Checker{Root: root, Inventory: root.Files}`. When `p.Initialized` is true, it calls `e.Store.Recover()` and closes `root` before returning any recovery error. `Close()` releases `e.Root`, and `ExplainPath(rel)` delegates to `e.Root.Explain(rel)` to expose confinement, symlink, security, and ignore-policy decisions (`internal/engine/engine.go:90-97`). `Reset()` clears `loadOnce`, `idxOnce`, `loadErr`, `items`, `byID`, `invalid`, and `idx`, and recreates `checker` so subsequent calls observe newly written files—used by `Submit` after `Store.Publish` succeeds (`internal/engine/engine.go:99-106`, `internal/engine/submit.go:287-301`).

`load()` runs under `sync.Once`: it verifies initialization with `e.P.Require()`, lists and reads canonical entries from `e.Store`, records bad filenames in `e.invalid`, and parses each entry with `knowledge.Parse` and `knowledge.Sections`, capturing read/parse failures on `Item.Err` (`internal/engine/engine.go:108-134`). When `!e.DisablePreviewOverlay && e.P.Git != nil`, it resolves `e.P.EffectiveBranch(context.Background())` and checks `project.PreviewDir(e.P.StateDir(), branch)`; if that overlay store has files, each entry is loaded with `Item.Preview = true`, replacing matching IDs in `items`/`byID` or appending new ones, then re-sorting `items` by `ID` (`internal/engine/engine.go:135-171`). Sync/push callers set `DisablePreviewOverlay` to read only the canonical store (`internal/engine/engine.go:29-31`).

`searchIndex()` builds `index.Build(docs)` under `idxOnce` on first `Search`, skipping items with `it.Err != nil`, so `read`, `sources`, and `status` avoid indexing overhead (`internal/engine/engine.go:173-187`). `Items()` returns the sorted slice; `Item(id)` returns `CodeNotFound` with `suggestHint(e.closestIDs(id))` when missing, or `CodeInvalidEntry` when `it.Err != nil` (`internal/engine/engine.go:189-210`). `closestIDs` computes rune-level Levenshtein `editDistance`, keeps candidates within `len(id)/2+2` or sharing `filepath.Base`, sorts by distance then ID, and returns up to three matches; with none, `suggestHint` recommends `rwiki overview` (`internal/engine/engine.go:236-289`).

Two cached freshness paths separate source checks from inventory scans (`internal/engine/engine.go:212-234`):
- `Freshness(ctx, it)` runs `checker.Check` (including scope drift) once per engine and stores the result in both `it.fresh` and `it.freshSources`.
- `FreshnessSources(it)` returns `it.fresh` if already computed, otherwise caches `checker.CheckSources` without scanning the full repository inventory.

## Error Contract

`Error` carries `Code`, `Msg`, and `Hint` as part of the CLI contract (`internal/engine/engine.go:291-298`). Stable constants are `CodeNotInitialized` (`not_initialized`), `CodeNotFound` (`not_found`), `CodeInvalidEntry` (`invalid_entry`), `CodeInvalidInput` (`invalid_input`), `CodeValidation` (`validation_failed`), `CodeConflict` (`conflict`), `CodeBusy` (`busy`), `CodeNoExecutor` (`no_executor`), `CodeBudget` (`budget_exhausted`), `CodeExecutor` (`executor_failed`), `CodeInternal` (`internal`), and issue code `CodeSourceChanged` (`source_changed`) (`internal/engine/engine.go:300-316`). `CodeOf(err)` returns `""` for `nil`, `ee.Code` for `*Error`, maps `project.ErrNotInitialized`, `store.ErrNotFound`, `store.ErrBusy`, and `store.ErrConflict` to their matching codes, and falls back to `CodeInternal` (`internal/engine/engine.go:318-336`).

## Progressive Budgeted Retrieval

Default token budgets and limits are `DefaultOverviewBudget = 1500`, `DefaultSearchBudget = 2000`, `DefaultReadBudget = 4000`, `DefaultSourcesBudget = 3000`, and `DefaultSearchLimit = 8`; passing `0` picks the default and `< 0` disables capping because checks guard on `budget > 0` (`internal/engine/retrieve.go:21-27`, `internal/engine/retrieve.go:119-125`, `internal/engine/retrieve.go:208-213`, `internal/engine/retrieve.go:406-408`). `Info(ctx)` builds `ProjectInfo` with `EffectiveBranch` and a 12-character `Head` prefix when git is present, while `ref` and `counts` populate `EntryRef` (including `Preview`) and `Counts` (adding `len(e.invalid)` to `Invalid` and `Total`) via `FreshnessSources` (`internal/engine/retrieve.go:29-99`).

- **Overview**: `Overview(ctx, budget)` starts at `used := 120`, places `overview` and `architecture` entries in `Intro` with summaries unconditionally, then groups all other valid entries in `knowledge.Kinds` order inside `Catalog` as `id` and `title` (`index.EstimateTokens(it.ID+it.Entry.Title) + 6`) until the budget is spent, counting skipped entries in `Omitted` (`internal/engine/retrieve.go:101-166`).
- **Search**: `Search(ctx, SearchOptions)` requires a non-empty query, `Path`, or both; cleans `Path` via `fsx.Clean`; and validates every `Kinds` entry (`internal/engine/retrieve.go:169-227`). `coverage(entry, p)` scores path relevance as `3` (exact cited file), `2` (scope glob matches `p` or `p+"/x"`), `1` (cited path or `staticPrefix` of a scope glob sits under `p+"/"`, or `p == "."`), or `0` (`internal/engine/retrieve.go:297-329`). With a query it runs `searchIndex().Search`; with only `Path` it sorts stably by coverage score (`internal/engine/retrieve.go:228-249`). Each hit rounds `Score` to 3 decimals, matches up to `Sections` (default `2`) when querying, and fetches `StaleSources` via `Freshness` only when already `evidence.Stale` (`internal/engine/retrieve.go:250-295`). `SearchHit.Cost` sums entry metadata, section snippets, and 4 tokens per stale source; when a hit exceeds the budget, `Truncated` is set, and the first hit is always returned with `Sections = nil` (`internal/engine/retrieve.go:265-290`).
- **Read & Editable**: `SplitRef("id#anchor")` splits optional section anchors (`internal/engine/retrieve.go:368-372`). `Read(ctx, id, ReadOptions)` selects `FreshnessSources` when `NoDrift` is true or `Freshness` otherwise, builds the `Sections` table of contents, and resolves `Section` by anchor (returning `CodeNotFound` with a `--toc` hint if absent) along with its subsections (`internal/engine/retrieve.go:331-366`, `internal/engine/retrieve.go:398-452`). Because section spans overlap their subsections, `fit` slices each part to stop before the next part's `StartLine`; if the first part alone exceeds the budget, `cutToBudget` truncates by line and appends `"[… truncated; raise --budget to read more]"`, setting `Next` to the next section anchor (`internal/engine/retrieve.go:454-504`). `Editable(ctx, id)` renders `evidence.Editable(it.Entry)` with full `Freshness` state (`internal/engine/retrieve.go:374-396`).
- **Sources**: `Sources(ctx, id, SourcesOptions)` calls `Freshness` (including drift), optionally renders numbered excerpts (`excerpt` shows current relocated lines, recorded lines, or the first 40 lines for whole-file sources with a remaining-lines suffix), and optionally attaches `sourceDiff` once per file to its first `SourceChanged` or `SourceMissing` source (`internal/engine/retrieve.go:506-606`). If adding an excerpt or diff exceeds the budget, both are cleared, `Truncated` is set, `st.Ref` is appended to `Omitted`, and `shown[st.Path]` stays false so only emitted diffs suppress repeats (`internal/engine/retrieve.go:554-576`). `sourceDiff` guards against untrusted entry paths pulling directories (and excluded files) into git diffs: it checks `e.P.Git` and commit existence, calls `e.Root.Check(p)`, prefixes `e.P.RelRoot()`, verifies via `e.Root.Stat(p)` that an existing worktree path is a regular file (allowing `fs.ErrNotExist`), verifies `e.P.Git.TypeAt` at the origin commit is `"blob"` (or `""` only when the file exists locally), and caps `Git.Diff` at 12,000 bytes (`internal/engine/retrieve.go:608-647`).

## Planning Integration and Related Resolution

`ProjectFiles(ctx)` collects policy-allowed paths from `e.Root.Files(ctx)` with `Stat` sizes, skipping files that fail `Stat` (`internal/engine/plan.go:12-27`). `Plan(ctx, includeCurated)` calls `plan(ctx, includeCurated, true)` to evaluate `Freshness` for each valid entry and populate `Drifted` and `Stale` before invoking `plan.Build` with `e.P.Config.Modules` (`internal/engine/plan.go:29-65`). Calling `plan` with `freshness = false` skips hashing cited files because create tasks do not depend on staleness. `Summary(r)` condenses `plan.Result` tasks (`ActionCreate`, `ActionRefresh`, `ActionExtend`) into `PlanSummary` (`Missing`, `Stale`, `Drifted`) for `StatusResult.Plan` (`internal/engine/plan.go:104-118`, `internal/engine/status.go:11-33`).

Both `Submit` and `Verify` construct `relatedResolver` to avoid warning on `related` IDs that are not yet published (`internal/engine/plan.go:66-102`, `internal/engine/submit.go:158-178`, `internal/engine/verify.go:42-111`). `known(id)` checks `e.byID` and the `extra` predicate (same-submission IDs during `Submit`), then lazily populates `planned` once from `e.plan(ctx, true, false)` (`ActionCreate` tasks) plus node IDs from `observe.NewWorktreeStore(...).ReadCatalog()` configured with `e.P.StoreDir()` and `e.P.Config.SyncEnabled()`.

## Pitfalls

- Preview overlay loading silently ignores `pStore.Files()` errors and does not record malformed overlay filenames in `e.invalid`; only per-file read/parse failures on listed overlay files appear on `Item.Err` (`internal/engine/engine.go:137-168`).
- `Reset()` replaces `sync.Once` values and clears cached maps without a mutex, so callers must invoke it between serialized operations rather than concurrently with readers (`internal/engine/engine.go:99-106`).
- `Overview` always includes `overview` and `architecture` entries in `Intro` without enforcing the token budget against them, so oversized intro summaries push `used` past `budget` before `Catalog` budgeting begins (`internal/engine/retrieve.go:126-140`).
- `Search` passes `--path` through `fsx.Clean` and returns `CodeInvalidInput` on rejected paths, while `sourceDiff` returns `""` silently when commit, policy, regular-file, or blob checks fail (`internal/engine/retrieve.go:214-220`, `internal/engine/retrieve.go:613-647`).
