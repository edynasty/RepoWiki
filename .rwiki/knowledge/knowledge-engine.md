---
schema: 1
id: knowledge-engine
kind: module
title: 'Knowledge Engine: Entries, Search & Freshness'
summary: 'The engine is RepoWiki''s single gateway: it loads entries, evaluates their freshness against the working tree, ranks them with an in-memory BM25F index under token budgets, and publishes submissions only after validation and evidence stamping. Read it before changing entry schema, retrieval output, staleness semantics, or the update plan.'
tags:
  - engine
  - knowledge
  - search
  - bm25
  - freshness
  - publish
  - evidence
  - plan
  - staleness
scope:
  - /internal/engine/
  - /internal/knowledge/
  - /internal/evidence/
  - /internal/index/
  - /internal/plan/
sources:
  - path: internal/engine/engine.go
    lines: 1-5
    hash: a591e76aa0046296
    anchor: 84d81c7ec8dfc604
  - path: internal/engine/engine.go
    lines: 24-57
    hash: a591e76aa0046296
    anchor: a7c6f308a9ccf0fa
  - path: internal/engine/engine.go
    lines: 70-88
    hash: a591e76aa0046296
    anchor: 9dcf44a195d650c9
  - path: internal/engine/engine.go
    lines: 108-187
    hash: a591e76aa0046296
    anchor: 7d8055632a230594
  - path: internal/engine/engine.go
    lines: 212-234
    hash: a591e76aa0046296
    anchor: b41237392456950f
  - path: internal/engine/engine.go
    lines: 101-106
    hash: a591e76aa0046296
    anchor: d35d9085a6b234a9
  - path: internal/knowledge/entry.go
    lines: 23-37
    hash: edc405c5489ba250
    anchor: 7793e7faeb89bfdf
  - path: internal/knowledge/entry.go
    lines: 207-228
    hash: edc405c5489ba250
    anchor: 490a2aa3db666b50
  - path: internal/knowledge/entry.go
    lines: 324-344
    hash: edc405c5489ba250
    anchor: 02845388b40ad194
  - path: internal/knowledge/entry.go
    lines: 233-321
    hash: edc405c5489ba250
    anchor: 7b7d46e3b10c69f2
  - path: internal/knowledge/validate.go
    lines: 65-100
    hash: b1578991a8234719
    anchor: 217b66a5cfa3a2de
  - path: internal/index/tokenize.go
    lines: 1-6
    hash: b118512b102d0739
    anchor: c79d9455a6a4cadc
  - path: internal/index/index.go
    lines: 11-24
    hash: b4e2c3b772278698
    anchor: d38157bd83f2764a
  - path: internal/index/index.go
    lines: 116-159
    hash: b4e2c3b772278698
    anchor: 9786834d04246328
  - path: internal/index/tokenize.go
    lines: 26-108
    hash: b118512b102d0739
    anchor: 3153182cf629b4bd
  - path: internal/index/index.go
    lines: 161-226
    hash: b4e2c3b772278698
    anchor: f45fa7b99ab25062
  - path: internal/engine/retrieve.go
    lines: 21-27
    hash: 1f6fc87a7492c170
    anchor: 3246088e634d771b
  - path: internal/engine/retrieve.go
    lines: 198-214
    hash: 1f6fc87a7492c170
    anchor: 595838d6621872f9
  - path: internal/engine/retrieve.go
    lines: 401-453
    hash: 1f6fc87a7492c170
    anchor: a813d8e7be85000d
  - path: internal/engine/retrieve.go
    lines: 250-289
    hash: 1f6fc87a7492c170
    anchor: ff527d930a7255c9
  - path: internal/engine/retrieve.go
    lines: 116-166
    hash: 1f6fc87a7492c170
    anchor: 923b68341b5d9129
  - path: internal/engine/retrieve.go
    lines: 30-46
    hash: 1f6fc87a7492c170
    anchor: 9c040156cb49382d
  - path: internal/engine/retrieve.go
    lines: 79-99
    hash: 1f6fc87a7492c170
    anchor: 80f9c2e5aa28c8b3
  - path: internal/engine/retrieve.go
    lines: 339-366
    hash: 1f6fc87a7492c170
    anchor: adb7e1a5f9d89fca
  - path: internal/engine/retrieve.go
    lines: 398-504
    hash: 1f6fc87a7492c170
    anchor: c3cb836d3dd8b36b
  - path: internal/engine/retrieve.go
    lines: 506-579
    hash: 1f6fc87a7492c170
    anchor: a20309bd4b27332e
  - path: internal/engine/retrieve.go
    lines: 374-396
    hash: 1f6fc87a7492c170
    anchor: 3f29b6ce9f42c1bd
  - path: internal/evidence/freshness.go
    lines: 476-518
    hash: 10bc75a2115ff912
    anchor: e58cc0853a97ba14
  - path: internal/engine/submit.go
    lines: 157-301
    hash: 04100c84c3e6fb72
    anchor: 6be2217c779d205d
  - path: internal/evidence/freshness.go
    lines: 267-317
    hash: 10bc75a2115ff912
    anchor: e8c5bafa36666441
  - path: internal/evidence/freshness.go
    lines: 416-474
    hash: 10bc75a2115ff912
    anchor: 09589354c599b1e1
  - path: internal/engine/submit.go
    lines: 187-247
    hash: 04100c84c3e6fb72
    anchor: 520e6dca3c103ccb
  - path: internal/engine/submit.go
    lines: 217-230
    hash: 04100c84c3e6fb72
    anchor: 012bb58f3faf7a98
  - path: internal/engine/submit.go
    lines: 248-300
    hash: 04100c84c3e6fb72
    anchor: 6829b98572e6727a
  - path: internal/engine/submit.go
    lines: 64-138
    hash: 04100c84c3e6fb72
    anchor: 4ec2d31679b1f861
  - path: internal/engine/verify.go
    lines: 37-111
    hash: 3cbbedfb3994249a
    anchor: 5cd2ff5d11273d84
  - path: internal/evidence/anchor.go
    lines: 1-17
    hash: b2216e4eff27c0a2
    anchor: 78eab9ee6d605f5b
  - path: internal/evidence/anchor.go
    lines: 32-99
    hash: b2216e4eff27c0a2
    anchor: 83b88d381bb84b34
  - path: internal/evidence/freshness.go
    lines: 22-59
    hash: 10bc75a2115ff912
    anchor: 30958cfb259c8a88
  - path: internal/evidence/freshness.go
    lines: 139-216
    hash: 10bc75a2115ff912
    anchor: 7be8f91826929278
  - path: internal/evidence/freshness.go
    lines: 227-261
    hash: 10bc75a2115ff912
    anchor: 5182ddbab54e653f
  - path: internal/plan/plan.go
    lines: 42-76
    hash: 6fc6fa99b3456999
    anchor: e2cc07e39f8c851b
  - path: internal/plan/plan.go
    lines: 79-182
    hash: 6fc6fa99b3456999
    anchor: ceebac09c0ae6a31
  - path: internal/plan/plan.go
    lines: 205-236
    hash: 6fc6fa99b3456999
    anchor: ce2ed6e5ac041887
  - path: internal/plan/plan.go
    lines: 400-431
    hash: 6fc6fa99b3456999
    anchor: 8adeb2e2a4464ece
  - path: internal/plan/plan.go
    lines: 161-178
    hash: 6fc6fa99b3456999
    anchor: 55d9c4021ec4b157
  - path: internal/engine/retrieve.go
    lines: 70-99
    hash: 1f6fc87a7492c170
    anchor: 6c96fe92f30564bd
  - path: internal/plan/layout.go
    lines: 22-78
    hash: 877b410714d97757
    anchor: ed8ec336ecaa05ed
  - path: internal/engine/submit.go
    lines: 191-195
    hash: 04100c84c3e6fb72
    anchor: 0286ae31df4557c4
  - path: internal/evidence/freshness.go
    lines: 99-122
    hash: 10bc75a2115ff912
    anchor: b7c439cf8245c118
  - path: internal/engine/retrieve.go
    lines: 437-439
    hash: 1f6fc87a7492c170
    anchor: 9fd9d78aa2cb3848
related:
  - modules/engine
  - modules/store
  - modules/fsx
  - modules/knowledge
  - modules/evidence
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T050821Z-ab472a
  commit: 0de7839b6b4d882402f51b0d8d205e513d95de43
  at: "2026-12-23T05:12:11Z"
scope_state:
  files: 27
  hash: a9ae19ea5acdaeb0
---

## Responsibility

Every front end (CLI, skills, hooks, generators) goes through `engine.Engine`
(`internal/engine/engine.go:1-5`). An engine is one open project: it wraps
`project.Project`, a policy-checked file root (`fsx.Root`), the atomic
knowledge store (`modules/store`, opened at `p.StoreDir()` with backups under
`p.StateDir()`), and one `evidence.Checker` bound to the root's file
inventory (`internal/engine/engine.go:24-57`,
`internal/engine/engine.go:70-88`). `Engine.DisablePreviewOverlay` disables
overlaying feature-branch local preview entries over the canonical store (used
by sync/push operations), and `Item.Preview` flags items loaded from that
overlay (`internal/engine/engine.go:24-57`). Entries load lazily once per
engine into `Item`s (id, file, parsed `Entry`, sections, `Preview`, and two
cached freshness states: `fresh` and `freshSources`); when
`!e.DisablePreviewOverlay && e.P.Git != nil`, `load` composes entries from
`project.PreviewDir(e.P.StateDir(), branch)` for `e.P.EffectiveBranch` on top
of canonical entries (replacing matching IDs, appending new ones, ignoring
`pStore.Files()` errors while storing per-file read/parse errors on `Item.Err`,
and re-sorting by ID). The BM25F index builds on first `Search` only, so
`read`, `sources`, `status` skip ranking cost
(`internal/engine/engine.go:108-187`). `Engine.Freshness` evaluates full
freshness including scope drift and populates both caches, while
`Engine.FreshnessSources` evaluates cited sources without scanning the full
repository inventory when `Drift` is not reported
(`internal/engine/engine.go:212-234`). After publishing, `Reset` drops the
cache so the next call sees the new files (`internal/engine/engine.go:101-106`).

```mermaid
flowchart LR
  cli[CLI / agents] --> eng[engine.Engine]
  eng -->|parse| know[knowledge.Entry]
  eng -->|rank| idx[index.Index BM25F]
  eng -->|freshness| ev[evidence.Checker + anchor hashes]
  eng -->|publish atomically| st[store.Store]
  eng -->|planned tasks| pl[plan.Build]
  know -->|citations, limits| val[knowledge.ValidateStructure]
  ev -->|reads via policy root| fsx[fsx.Root]
```

## Entry schema and section model

`knowledge.Entry` is a YAML header plus Markdown body; one closed set of 10
`Kind`s and one closed set of 4 `Basis`es — unknown values are validation
errors, and `basis` never upgrades silently (`internal/knowledge/entry.go:23-37`,
`66-83`). Header fields include `Scope` (path globs the entry owns, driving
coverage and drift detection), `Sources` (exactly one of `Path`/`URL`/`Note`;
`Hash` and `Anchor` are written by RepoWiki, never trusted from a submitter),
`Managed` (rewritable when stale vs curated-only-flag), `Origin` and
`ScopeState` stamps (`internal/knowledge/entry.go:207-228`). IDs are
lowercase `a-z0-9` segments joined by `-_.`, file name is `id.md`
(`internal/knowledge/entry.go:324-344`). `Parse` splits the `---` header
strictly (YAML `KnownFields`), normalizes CRLF, and renumbers YAML error
lines to file lines; `Render` fixes field order so a rewrite of an unchanged
entry is byte-identical (`internal/knowledge/entry.go:233-321`). Structural
rules live in `knowledge.ValidateStructure` with limits: title ≤120, summary
≤600, 16 tags, body warns at 24 KB / hard limit 128 KB, 64 sources —
entries are read piecemeal by agents, so size defeats progressive loading
(`internal/knowledge/validate.go:65-100`).

## BM25F indexing and tokenization

The index is in-memory and rebuilt per invocation: knowledge directories are
small, and a persistent index would mean corruption, migration and locking
(`internal/index/tokenize.go:1-6`). `index.Build` applies field weights —
title 4.0, id/tags 3.0, summary/headings 2.0, cited paths 1.5, body 1.0,
with k1=1.2, b=0.75 (`internal/index/index.go:11-24`). `Search` scores
standard BM25F and multiplies by `0.5 + 0.5*matched/query-terms` to prefer
entries covering more of the query (`internal/index/index.go:116-159`).
`Tokenize` lower-cases runs of letters/digits, splits identifiers at
camelCase/snake/digit boundaries (`parseHTTPRequest` → `parse`, `http`,
`request`), and turns CJK runs into overlapping character bigrams — no
dictionary needed, matches any 2+ char substring
(`internal/index/tokenize.go:26-108`). `MatchSections` returns up to N best
sections with a ≤160-char snippet from the best-matching line, using
`ownText` so a parent section never double-reports its subsections
(`internal/index/index.go:161-226`).

## Bounded retrieval and progressive loading

All output is token-budgeted with `index.EstimateTokens`. Defaults: overview
budget 1500; search budget 2000 / limit 8 / 2 sections; read 4000; sources 3000
(`internal/engine/retrieve.go:21-27`, `internal/engine/retrieve.go:198-214`,
`internal/engine/retrieve.go:401-453`). `Search` accumulates cost per hit
(`SearchHit.Cost`), always returns at least the first hit even when it cannot
fit (snippets dropped, `truncated` set), and stops at the limit
(`internal/engine/retrieve.go:250-289`). `Overview` prints
overview/architecture summaries first, then an id+title catalog by kind until
the budget is spent, counting `Omitted` (`internal/engine/retrieve.go:116-166`);
`EntryRef` carries `Preview` (`json:"preview,omitempty"`) populated from
`it.Preview`, and `ref` and `counts` use `FreshnessSources` so listing and
status summaries skip full-repo drift scans (`internal/engine/retrieve.go:30-46`,
`internal/engine/retrieve.go:79-99`). `Read` returns the whole entry or one
section anchor along with per-source `ReadResult.Sources` statuses and optional
`Drift`, and `ReadOptions.NoDrift` selects `FreshnessSources` to skip the
inventory drift scan (`internal/engine/retrieve.go:339-366`,
`internal/engine/retrieve.go:401-453`). When content does not fit the budget,
whole sections are returned in order and `Next` names the first section left
out; if even the first section does not fit it is cut at line granularity with
a truncation marker (`internal/engine/retrieve.go:398-504`). `Sources` shows
excerpts/diffs of cited sources, attaching a file's git diff once to its first
changed source, and lists `Omitted` refs that did not fit the budget
(`internal/engine/retrieve.go:506-579`). `Editable` returns the entry in
author form: stamps removed, header sources that only repeat a body citation
dropped, so editing the body edits the evidence
(`internal/engine/retrieve.go:374-396`, `internal/evidence/freshness.go:476-518`).

## Publish path: validation, stamping, atomic submit

`Engine.Submit` processes entries as one all-or-nothing publication
(`internal/engine/submit.go:157-301`). Per entry: `Checker.Stamp` runs first
and folds body citations into `Sources` (deduped by path+lines; a bare
mention is not folded when the file already has ranged evidence), records the
current hash, an anchor for ranged citations, and `ScopeState`; unresolvable
explicit citations or files excluded by policy are errors
(`internal/evidence/freshness.go:267-317`, `internal/evidence/freshness.go:416-474`).
Then structural validation, optional `AuthorizeSources`, a read-hash guard (a
cited file that changed after the author read it is rejected as
`source_changed`), duplicate id, `basis: confirmed` without `--confirmed`, and
the curated guard: replacing an unmanaged entry needs `--force` unless
identical (`internal/engine/submit.go:187-247`). New entries are managed by
default, except human-authored/`--curated` ones; refreshes keep the previous
management decision (`internal/engine/submit.go:217-230`). Anything over
`store.MaxEntryBytes` rejects the whole submission; accepted changes publish
atomically via `Store.Publish` (each carrying an optional `IfMatch` revision
check), then the engine resets. `DryRun` validates and stamps without
publishing (`internal/engine/submit.go:248-300`). Submissions parse as
Markdown or strict JSON — unknown fields and trailing text are errors
(`internal/engine/submit.go:64-138`). `Verify` is stateless: parse +
structure + reference resolution only; evidence that resolved once and since
changed is reported as staleness, not an integrity error
(`internal/engine/verify.go:37-111`).

## Stale/drift detection

Freshness needs no git: each file source carries a content hash and a block
anchor, so uncommitted edits and other branches are judged correctly
(`internal/evidence/anchor.go:1-17`). Anchors combine FNV-1a line hashes with
a polynomial rolling hash, and `locate` finds a moved block's new position in
one pass, preferring the occurrence nearest the recorded start
(`internal/evidence/anchor.go:32-99`). `Checker.CheckSources` evaluates each
source without scanning the repository inventory: same hash → `ok`; block text
unchanged but file changed elsewhere → `in_place` (fresh); block relocated →
`moved` (fresh, `Current` lines reported); content changed → `changed`; file
gone/unreadable → `missing`; file now excluded by ignore/security policy →
`excluded` (ignore-rule changes thus invalidate citations and make entries
stale); no recorded hash → `unhashed` (`internal/evidence/freshness.go:22-59`,
`internal/evidence/freshness.go:139-216`). An entry is `stale` on
changed/missing/excluded, `unknown` when no file source is checkable, and
`Checker.Check` additionally computes drift (scope membership count + 16-hex
hash of matched files), which is reported separately — it signals possible
coverage loss but never staleness by itself
(`internal/evidence/freshness.go:22-59`, `internal/evidence/freshness.go:139-216`,
`internal/evidence/freshness.go:227-261`).

## Incremental update planning

`plan.Build` is deterministic, model-free, and drives `rwiki update`.
Inputs: the file inventory plus each existing entry as `Existing` (scope,
managed, stale sources, drifted flag, cited files)
(`internal/plan/plan.go:42-76`). Task actions: `create` for undiscovered
modules (ranked "read first" files via `rankFiles`, 12 max), architecture
(phase 2, built on module entries), overview (phase 3), testing and one
`decision` per ADR (phase 4, ids disambiguated by nearest parent dir)
(`internal/plan/plan.go:79-182`, `internal/plan/plan.go:205-236`). A module
is treated as already covered when every non-test code file inside it matches
`existingScopes` collected from entries satisfying `isCoveringEntry` (non-empty
`Scope` and ID neither `overview` nor `architecture`), falling back to probing
`m.Dir + "/x.go"` (or `"x.go"` when `m.Dir == ""`) only when the module has no
non-test code files (`internal/plan/plan.go:79-182`,
`internal/plan/plan.go:400-431`). Existing managed entries get `refresh` tasks
(phase 0) when stale, or `extend` tasks when scope drifted
(`internal/plan/plan.go:161-178`). Curated entries are planned only when
`IncludeCurated` and are never auto-executed. Each task brief names the exact
commands to use — `rwiki read <id> --editable` plus `rwiki sources <id>
--diff` for refresh, uncited scope files for extend — and `Coverage`
reports what percent of non-test code files fall under covering entries' scopes
(`isCoveringEntry`), which `status`-style output surfaces alongside
fresh/stale/unknown counts (`internal/plan/plan.go:400-431`,
`internal/engine/retrieve.go:70-99`). Module discovery classifies code by
extension/manifest/test heuristics and skips non-module directories such as
docs, examples and benchmarks
(`internal/plan/layout.go:22-78`).

## Pitfalls

- `Stamp` must run before structural validation: rules like "basis source
  needs a file source" only see the folded citations afterward
  (`internal/engine/submit.go:191-195`).
- Ranged citations over files >8 MiB cannot get anchors, so relocation
  cannot be detected and they read as `changed`
  (`internal/evidence/freshness.go:99-122`).
- `Read` section matching is by anchor; a missing section is a
  `not_found` error whose hint points to `--toc`
  (`internal/engine/retrieve.go:437-439`).
