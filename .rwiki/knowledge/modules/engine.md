---
schema: 1
id: modules/engine
kind: module
title: internal/engine — the knowledge engine behind every front end
summary: Loads a project's knowledge entries, checks freshness, ranks and serves them (overview/search/read/sources), explains path policy decisions, and validates, stamps and publishes submissions atomically. Read it before changing any CLI command's semantics, submission validation, or result shapes.
tags:
  - engine
  - submit
  - verify
  - retrieve
  - status
  - publication
scope:
  - internal/engine/**
sources:
  - path: internal/engine/submit.go
    lines: 273-278
    hash: 04100c84c3e6fb72
    anchor: 3fa522c4cd0acbc9
  - path: internal/engine/engine.go
    lines: 1-5
    hash: bbbf80f0b2b9231b
    anchor: 84d81c7ec8dfc604
  - path: internal/engine/engine.go
    lines: 25-39
    hash: bbbf80f0b2b9231b
    anchor: 9b63f5a0ce5243cc
  - path: internal/engine/engine.go
    lines: 52-60
    hash: bbbf80f0b2b9231b
    anchor: 3f33ff888a23740f
  - path: internal/engine/engine.go
    lines: 62-81
    hash: bbbf80f0b2b9231b
    anchor: 3cfa904a6ef22cb5
  - path: internal/engine/engine.go
    lines: 86-90
    hash: bbbf80f0b2b9231b
    anchor: ebbb8a3a982921e8
  - path: internal/engine/engine.go
    lines: 100-132
    hash: bbbf80f0b2b9231b
    anchor: a75c9458f6c488ee
  - path: internal/engine/engine.go
    lines: 134-147
    hash: bbbf80f0b2b9231b
    anchor: 5d21c522d373a9e3
  - path: internal/engine/engine.go
    lines: 92-99
    hash: bbbf80f0b2b9231b
    anchor: 7916b3253babd9dd
  - path: internal/engine/engine.go
    lines: 171-178
    hash: bbbf80f0b2b9231b
    anchor: 4da10befc31bd4c2
  - path: internal/engine/engine.go
    lines: 235-260
    hash: bbbf80f0b2b9231b
    anchor: 673375b75d9126e4
  - path: internal/engine/engine.go
    lines: 262-279
    hash: bbbf80f0b2b9231b
    anchor: 0698661e0609b15e
  - path: internal/engine/engine.go
    lines: 156-212
    hash: bbbf80f0b2b9231b
    anchor: 9db6262b22903e18
  - path: internal/engine/submit.go
    lines: 158-301
    hash: 04100c84c3e6fb72
    anchor: 1f5c11921a924c39
  - path: internal/engine/submit.go
    lines: 326-346
    hash: 04100c84c3e6fb72
    anchor: 91f4ecace8155b69
  - path: internal/engine/submit.go
    lines: 141-155
    hash: 04100c84c3e6fb72
    anchor: d7d2e4278df35e7e
  - path: internal/engine/submit.go
    lines: 191-202
    hash: 04100c84c3e6fb72
    anchor: fb310acd35187f81
  - path: internal/engine/submit.go
    lines: 204-237
    hash: 04100c84c3e6fb72
    anchor: 7adac18013b683e8
  - path: internal/engine/submit.go
    lines: 221-230
    hash: 04100c84c3e6fb72
    anchor: 30e03564be6347ca
  - path: internal/engine/submit.go
    lines: 231-261
    hash: 04100c84c3e6fb72
    anchor: 6f72d06eae4f32d9
  - path: internal/engine/submit.go
    lines: 371-377
    hash: 04100c84c3e6fb72
    anchor: 8a8559aa30852ba5
  - path: internal/engine/submit.go
    lines: 279-284
    hash: 04100c84c3e6fb72
    anchor: ddce661da84ccf41
  - path: internal/engine/submit.go
    lines: 287-291
    hash: 04100c84c3e6fb72
    anchor: a1a5b532ab05809f
  - path: internal/engine/submit.go
    lines: 293-300
    hash: 04100c84c3e6fb72
    anchor: 6a51c06834ad0bd2
  - path: internal/engine/submit.go
    lines: 304-324
    hash: 04100c84c3e6fb72
    anchor: f09c39fecd97d9ac
  - path: internal/engine/submit.go
    lines: 66-119
    hash: 04100c84c3e6fb72
    anchor: ef01b8861c2dafea
  - path: internal/engine/verify.go
    lines: 42-111
    hash: 3cbbedfb3994249a
    anchor: 51a0458bcfa6e4e4
  - path: internal/engine/verify.go
    lines: 76-94
    hash: 3cbbedfb3994249a
    anchor: 396cd74ddb41c895
  - path: internal/engine/plan.go
    lines: 75-90
    hash: 42d4e2ad9e16ae6f
    anchor: 92408872080ae802
  - path: internal/engine/verify.go
    lines: 26-35
    hash: 3cbbedfb3994249a
    anchor: 7df2d871f4bafea9
  - path: internal/engine/status.go
    lines: 11-93
    hash: ba70ba130ed1d113
    anchor: d914a8f588ae880d
  - path: internal/engine/status.go
    lines: 46-78
    hash: ba70ba130ed1d113
    anchor: 3ae25b1143261b90
  - path: internal/engine/plan.go
    lines: 11-63
    hash: 42d4e2ad9e16ae6f
    anchor: 38f4c3e2eea58829
  - path: internal/engine/plan.go
    lines: 93-106
    hash: 42d4e2ad9e16ae6f
    anchor: 3ad460731f3cfad7
  - path: internal/engine/retrieve.go
    lines: 18-27
    hash: 47384876380bc8c1
    anchor: 4928809ec7da1ead
  - path: internal/engine/retrieve.go
    lines: 118-165
    hash: 47384876380bc8c1
    anchor: b446bb31272dce2e
  - path: internal/engine/retrieve.go
    lines: 197-280
    hash: 47384876380bc8c1
    anchor: 63f2c3fc5800aee1
  - path: internal/engine/retrieve.go
    lines: 296-318
    hash: 47384876380bc8c1
    anchor: 8ab2a6228397ad91
  - path: internal/engine/retrieve.go
    lines: 393-479
    hash: 47384876380bc8c1
    anchor: f62c6c099840a62d
  - path: internal/engine/retrieve.go
    lines: 526-569
    hash: 47384876380bc8c1
    anchor: 84d1fbc45e3f9af8
  - path: internal/engine/retrieve.go
    lines: 540-564
    hash: 47384876380bc8c1
    anchor: 36e4f250e33597dc
  - path: internal/engine/retrieve.go
    lines: 598-637
    hash: 47384876380bc8c1
    anchor: 08ad6d8bee22ec9a
  - path: internal/engine/retrieve.go
    lines: 369-391
    hash: 47384876380bc8c1
    anchor: 3f29b6ce9f42c1bd
  - path: internal/generate/run.go
    lines: 329-334
    hash: 8e8fda336e25dd41
    anchor: 61a7d5ac3f79f5b6
  - path: internal/engine/submit.go
    lines: 45-54
    hash: 04100c84c3e6fb72
    anchor: a455a40ca893180b
related:
  - modules/store
  - modules/evidence
  - modules/index
  - modules/plan
  - modules/project
basis: source
managed: true
origin:
  by: agent:sol
  commit: de680af49eaf5115972fe0ca548f0f99e786f0b7
  at: "2026-12-03T14:20:21Z"
scope_state:
  files: 11
  hash: 051137da5446845a
---

## Responsibility

`internal/engine` is RepoWiki's repository knowledge engine: it loads a
project's knowledge entries, evaluates their freshness against current files,
ranks them for queries, exposes path-policy explanations, and validates and
publishes submissions. Every front end — CLI, skills, hooks, generators —
goes through it (`internal/engine/engine.go:1-5`).

## Engine lifecycle

`Engine` holds the project, a confined `fsx.Root`, the `store.Store`, an
`evidence.Checker`, and a lazily loaded snapshot: items, an id map, invalid
file names and the BM25 index (`internal/engine/engine.go:25-39`).

`Open` discovers the project and delegates to `OpenProject`
(`internal/engine/engine.go:52-60`). `OpenProject` opens the root, builds the
store, creates the checker with `Inventory: root.Files`, and — only when the
project is initialised — runs `Store.Recover()` to finish an interrupted
publication (`internal/engine/engine.go:62-81`).

`ExplainPath` delegates directly to `Root.Explain` to evaluate a path against
confinement, symlink rules, security hard limits, and the Universal Ignore
Policy Engine (`internal/engine/engine.go:86-90`).

`load` runs once (`sync.Once`): it requires initialisation, lists entries via
`Store.Files()`, reads every entry strictly through `Store.Read(f.ID)` (so no
direct `os.ReadFile` ever bypasses the pinned `.rwiki` `*os.Root` boundary),
parses each, collects sections, and records unparsable or unsafe files in
`invalid` (`internal/engine/engine.go:100-132`). The BM25 index is separate and lazy:
`searchIndex()` builds it on first use (`internal/engine/engine.go:134-147`),
so `read`, `sources` and `status` never pay for it. `Reset` clears both once
values and the checker, so the next call sees the files as they are now;
publication calls it (`internal/engine/engine.go:92-99`).

`Freshness` caches one check per `Item` (`internal/engine/engine.go:171-178`).

## Errors and codes

`engine.Error{Code, Msg, Hint}` carries a stable code that is part of the CLI
contract (`internal/engine/engine.go:235-260`): `not_initialized`,
`not_found`, `invalid_entry`, `invalid_input`, `validation_failed`,
`conflict`, `busy`, `no_executor`, `budget_exhausted`, `executor_failed`,
`internal`, plus the issue code `source_changed`.
`CodeOf` maps any error to a code, including store errors (`ErrNotFound`,
`ErrBusy`, `ErrConflict`) and `project.ErrNotInitialized`
(`internal/engine/engine.go:262-279`).

`Item(id)` produces a `not_found` error with up to three "did you mean" ids
chosen by edit distance, or a hint pointing at `rwiki overview` when nothing
is close (`internal/engine/engine.go:156-212`).

## Submission

`Submit` is the only write path for entries
(`internal/engine/submit.go:158-301`). Per entry it:

1. normalises fields and derives a default id when absent
   (`internal/engine/submit.go:326-346` and
   `internal/engine/submit.go:141-155`);
2. stamps sources (folds body citations, records hashes/anchors) and only then
   runs `knowledge.ValidateStructure`, because structural rules such as "basis
   source needs a file source" must see citations merged from the body
   (`internal/engine/submit.go:191-202`). Direct API generation can then
   authorize the exact stamped versions before the publication proceeds;
3. rejects when a cited file's hash differs from `ReadHashes` (the hash the
   author read), the id appears twice in one submission, basis is `confirmed`
   without `AllowConfirmed`, or an existing curated entry would be replaced
   without `Force` (`internal/engine/submit.go:204-237`); an identical
   resubmission of a curated entry changes nothing and needs no `--force`;
4. preserves `Managed` from the previous version; a new entry is managed unless
   `--curated` or `--by human` was given, so knowledge a person submits is
   protected exactly as curated knowledge is
   (`internal/engine/submit.go:221-230`);
5. classifies the action as `created`, `updated` or `unchanged` by comparing
   rendered content excluding provenance (`internal/engine/submit.go:231-261`
   and `internal/engine/submit.go:371-377`), keeping the old origin for
   `unchanged`;
6. for a created or updated entry rejects rendered files over 4 MiB
   (`entry_too_large`), and otherwise records the expected physical state
   in `SubmitItem.Written` so generation can recognise its own writes
   (`internal/engine/submit.go`);
7. records a `store.Change`, with an optional `IfMatch` revision check
   (`internal/engine/submit.go:279-284`).

Nothing is published unless every entry is accepted: a rejection returns
`validation_failed` and the caller's result lists the issues
(`internal/engine/submit.go:287-291`). Publishing goes through
`Store.Publish(changes)` as one atomic publication and then `Reset`
(`internal/engine/submit.go:293-300`). `Delete` follows the same pattern with
a curated-entry guard (`internal/engine/submit.go:304-324`).

`ParseSubmission` accepts Markdown (one entry) or JSON (single object, array,
or `{"entries": [...]}`) and gives a hint pointing at `rwiki help entry`
when a Markdown header is malformed (`internal/engine/submit.go:66-119`). JSON
is decoded as exactly one complete value: the shape is chosen from the value
itself, trailing text is rejected, unknown fields are errors, and a `null`
element in an array is rejected rather than skipped silently.

## Verification

`Verify` checks each entry: parses, `ValidateStructure`, and `checker.Resolve`
to validate references without rewriting the entry
(`internal/engine/verify.go:42-111`). Resolution reports only integrity
problems: an unresolvable explicit citation, an unusable line range on a source
that never resolved, a file source now excluded by policy, and a body citation
that resolves but was never recorded as a source. Evidence that resolved once
and has since changed, moved or disappeared is staleness, so verify lists the
entry as stale rather than as an error and a relocated block counts fresh
(`internal/engine/verify.go:76-94`). Missing `related` ids warn only when the
id is not an entry, not in the same submission, and not a planned creation
(`internal/engine/plan.go:75-90`). Stale knowledge is not an integrity error;
only `--strict` turns it into an exit code. `VerifyResult` counts errors and
warnings and lists stale/unknown entries with drift
(`internal/engine/verify.go:26-35`).

## Status and planning

`Status` reports freshness of every entry, what needs attention, entries made
stale by uncommitted changes (the "agent finished but did not commit" case),
plan counts and hook/pending state, and a `Next` suggestion list of `rwiki`
commands (`internal/engine/status.go:11-93`). The uncommitted detection
compares each stale source's path against git's dirty set, filtered to the
project root and excluding `.rwiki/` (`internal/engine/status.go:46-78`).

`Plan` lists project files with sizes and feeds existing entries' kind, scope,
managed flag, staleness and drift into `plan.Build`
(`internal/engine/plan.go:11-63`); `Summary` counts create/refresh/extend
tasks (`internal/engine/plan.go:93-106`). An internal variant skips freshness
hashing when only create tasks are wanted, which is how `related` ids planned
for creation are recognised.

## Retrieval

`retrieve.go` implements the progressive-loading levels with token
budgets (`internal/engine/retrieve.go:18-27`), and additionally returns an
entry in editable form:

- `Overview` puts overview/architecture entries first with summaries, then a
  per-kind catalog of ids and titles until the budget is spent, counting
  omissions (`internal/engine/retrieve.go:118-165`).
- `Search` ranks with the index, filters by kind and path coverage, attaches
  section snippets and stale-source lists, and truncates by limit or budget
  (`internal/engine/retrieve.go:197-280`). A budget cut still returns the first
  hit, with its section snippets dropped, and sets `truncated`, so a caller
  can tell that the budget changed the answer. `coverage` scores a path 3
  (cited), 2 (scope covers), 1 (cites under it)
  (`internal/engine/retrieve.go:296-318`).
- `Read` returns a section plus its subsections, or the whole body, fitting
  whole sections into the budget and naming the next section (with a missing
  section hint pointing at `rwiki read <id> --toc`)
  (`internal/engine/retrieve.go:393-479`).
- `Sources` reports per-source state with optional excerpt and git diff since
  the entry's origin commit (`internal/engine/retrieve.go:526-569`). A file's
  diff is computed once and attached to its first changed source, and a source
  whose excerpt or diff did not fit the budget loses both and is listed in
  `Omitted` (`internal/engine/retrieve.go:540-564`). The diff is produced
  only for a path that is policy-allowed and a single regular file both now
  and at the origin commit, so an untrusted entry cannot pull a directory's
  contents into it (`internal/engine/retrieve.go:598-637`).
- `Editable` returns the entry as its author writes it — header and body
  without the stamps submit computes and without header sources that only
  repeat a body citation — together with its freshness and managed flag, so
  an agent edits that text and resubmits it without resurrecting evidence the
  body no longer cites (`internal/engine/retrieve.go:369-391`).

## Pitfalls

- Call `Reset` after anything that changes the knowledge directory; otherwise
  cached items, index and checker are stale for the rest of the process.
- `Submit` requires `load` to have succeeded; on an uninitialised project it
  returns `not_initialized` rather than creating directories.
- Validation order is load-bearing: stamping must precede structural
  validation.
- `unchanged` submissions do not publish and do not advance the store
  revision; `IfMatch` callers must treat that as success, not as a conflict.
- A search budget never removes the first hit; dropping it would hide that the
  query matched.
- The engine is not safe for concurrent use; the generator serialises access
  with its own mutex (`internal/generate/run.go:329-334`).

## Change checklist

1. Any new result field is CLI-visible unless tagged `json:"-"` (as
   `SubmitItem.Written` is, `internal/engine/submit.go:45-54`); otherwise
   update the `internal/cli` renderers.
2. New validation belongs in `knowledge.ValidateStructure` or `Stamp`/`Resolve`,
   not in a CLI command, so every front end enforces it.
3. Keep `CodeOf` mappings in sync with any new sentinel error.
