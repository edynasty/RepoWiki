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
    lines: 256-310
    hash: 02a7b73c9fc28514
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
    lines: 91-98
    hash: bbbf80f0b2b9231b
    anchor: cd83c771cd080814
  - path: internal/evidence/freshness.go
    lines: 312-358
    hash: 02a7b73c9fc28514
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
    lines: 457-489
    hash: 9f72946013bb8487
    anchor: 48531d0731a58a57
  - path: internal/cli/cli.go
    lines: "32"
    hash: 70779f9d6eb6431e
    anchor: 0b027c6b067df46a
  - path: internal/engine/engine.go
    lines: 234-279
    hash: bbbf80f0b2b9231b
    anchor: 900f354741254909
  - path: internal/engine/engine.go
    lines: 155-211
    hash: bbbf80f0b2b9231b
    anchor: e249562691af6f18
  - path: internal/engine/engine.go
    lines: 213-232
    hash: bbbf80f0b2b9231b
    anchor: 18391fc0a0512f6d
  - path: internal/engine/ignore_invalidation_test.go
    lines: 16-114
    hash: d72c6ad28e1e89a3
    anchor: d065d96a0b534ffb
  - path: internal/evidence/freshness.go
    lines: 278-287
    hash: 02a7b73c9fc28514
    anchor: 7d352dab21d373fc
  - path: internal/evidence/freshness.go
    lines: 338-344
    hash: 02a7b73c9fc28514
    anchor: 3beba62f40e13924
related:
  - modules/engine
  - modules/store
  - modules/evidence
  - modules/knowledge
  - modules/fsx
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:06:30Z"
scope_state:
  files: 11
  hash: 051137da5446845a
---

## Responsibility

One workflow owns how an `Editable`-form entry becomes a canonical `.rwiki/knowledge/<id>.md` file, and how published entries are re-checked. The engine is the single funnel every front end (CLI, hooks, generators) publishes through; a submission is all-or-nothing — nothing is written unless every entry is accepted (`internal/engine/submit.go:56-62`).

## Submit lifecycle (`Engine.Submit`)

1. **Normalize.** `normalize` trims fields, lowercases `kind`/`basis` (default `inferred`), dedupes `tags`/`related`/`scope`, and clears submitter-supplied `Hash`, `Anchor`, `ScopeState` and `Origin` on every source — provenance is engine-computed, never trusted from the submitter (`internal/engine/submit.go:326-346`). Missing ids derive from kind+title via `DefaultID` (`internal/engine/submit.go:140-155`).
2. **Stamp.** `Checker.Stamp` runs *before* structural validation because it folds body citations into the header sources, which rules like "basis source needs a file source" must see. It records each source's content hash and an anchor for line ranges, and the current scope membership; unstampable sources produce issues and are left unchanged. Excluded or out-of-project paths are hard errors (`source_excluded`) (`internal/evidence/freshness.go:256-310`).
3. **Validate.** Stamped issues plus `knowledge.ValidateStructure` (id, kind, title/summary limits, body size/fences, basis rules, source shape) are collected into `knowledge.Issues`; any error rejects the item (`internal/knowledge/validate.go:95-141`, issue codes at `internal/knowledge/validate.go:21-48`). Engine-level gates follow: `ReadHashes` mismatch → `source_changed` ("read it again"), duplicate id in one submission, `basis: confirmed` without `AllowConfirmed`, and replacing a curated (`managed: false`) entry without `Force` → `conflict` (`internal/engine/submit.go:196-242`).
4. **Render and gate.** `knowledge.Render` produces canonical bytes; a rendered entry over `store.MaxEntryBytes` is rejected as `entry_too_large` (`internal/engine/submit.go:262-277`). Unchanged resubmissions keep the previous `Origin` and produce no change (`internal/engine/submit.go:250-261`).
5. **Publish.** Each `IfMatch` revision becomes `store.Change.Check`. `Store.Publish` is a crash-safe multi-file transaction: exclusive lock in the txn dir, recovery of any interrupted publication, IfMatch revision check (`internal/store/store.go:630-637`), then content writes, manifest commit and per-file atomic renames inside a pinned `*os.Root` — a crash never leaves a half-written entry (`internal/store/store.go:586-643`). A rejected entry or `DryRun` returns `validation_failed` with nothing written (`internal/engine/submit.go:287-301`).
6. **Reset.** On success `Submit` and `Delete` call `e.Reset()`, which drops loaded items, the id map, the search index, and rebuilds a fresh `evidence.Checker` over the current file inventory, so the next call sees the just-published state rather than the pre-publish cache (`internal/engine/engine.go:91-98`).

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

`Engine.Verify` never rewrites entries: it runs `Checker.Resolve`, which reports integrity problems only — a source now off-limits by policy (`source_excluded`), a never-resolved source whose recorded line range is unusable, and body citations that resolve but were never recorded (`internal/evidence/freshness.go:312-358`). Evidence that resolved once (has a hash) and since changed or vanished is *staleness*, listed in `VerifyResult.Stale`/`Unknown`, not an error (`internal/engine/verify.go:89-108`, `internal/engine/verify.go:37-41`). The CLI `verify` command exits 1 on errors; with `--strict`, any stale entry also fails with exit code 5 (`ExitStale`) (`internal/cli/commands_core.go:457-489`, `internal/cli/cli.go:32`).

## Stable error codes

`engine.Error` carries a `Code`, `Msg` and `Hint`; the codes (`not_initialized`, `not_found`, `invalid_entry`, `invalid_input`, `validation_failed`, `conflict`, `busy`, `no_executor`, `budget_exhausted`, `executor_failed`, `internal`, `source_changed`) are part of the CLI contract, and `CodeOf` maps arbitrary errors — including `project.ErrNotInitialized` and `store.ErrNotFound`/`ErrBusy`/`ErrConflict` — onto them (`internal/engine/engine.go:234-279`).

## Unknown-id suggestions

`Item(id)` for a missing id returns `not_found` plus a "did you mean" hint from `closestIDs`: every entry id within edit distance `len(id)/2+2` (or sharing the same base path segment) is ranked by Levenshtein distance then lexicographically, top 3 shown (`internal/engine/engine.go:155-211`, distance implementation at `internal/engine/engine.go:213-232`).

## Ignore-engine invalidation

Requirement: once a previously valid cited file becomes excluded by `.rwikiignore`/`.repowikiignore` (or gitignore), citations to it are invalidated. The test drives the full loop: after writing the ignore rule and reopening the engine, `ExplainPath` reports the file excluded via the `rwikiignore` tier; `Status` flips the entry to stale; `Verify` raises `source_excluded` errors; `Plan` schedules a refresh task; and resubmitting the entry citing the excluded file is refused by `Submit` (`internal/engine/ignore_invalidation_test.go:16-114`). The mechanism is shared: `Checker.file` surfaces `fsx.ErrExcluded`/`fsx.ErrOutside` from the policy-checked root, and both `Stamp` and `Resolve` map it to `source_excluded` (`internal/evidence/freshness.go:278-287`, `internal/evidence/freshness.go:338-344`).
