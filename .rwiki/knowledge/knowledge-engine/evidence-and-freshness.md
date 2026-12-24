---
schema: 1
id: knowledge-engine/evidence-and-freshness
kind: module
title: Evidence Anchoring, Freshness, and Drift
summary: Computes content-hash anchors, checks entry freshness and scope drift without git, folds body citations during publish, verifies reference integrity, and strips computed metadata for editing. Read it before modifying source hashing, block relocation, staleness rules, drift checks, or citation folding.
tags:
  - evidence
  - anchor
  - freshness
  - staleness
  - drift
  - fnv-1a
  - rolling-hash
  - stamp
  - resolve
  - editable
  - scope
scope:
  - /internal/evidence/
sources:
  - path: internal/evidence/anchor.go
    lines: 1-30
    hash: b2216e4eff27c0a2
    anchor: d8e3a0f345972589
  - path: internal/evidence/anchor.go
    lines: 32-69
    hash: b2216e4eff27c0a2
    anchor: ae6d95750d98c288
  - path: internal/evidence/anchor.go
    lines: 71-100
    hash: b2216e4eff27c0a2
    anchor: b1476374ce21c00f
  - path: internal/evidence/freshness.go
    lines: 80-128
    hash: 10bc75a2115ff912
    anchor: 99513e34807e7f39
  - path: internal/evidence/freshness.go
    lines: 130-171
    hash: 10bc75a2115ff912
    anchor: afe2913a04f859f1
  - path: internal/evidence/freshness.go
    lines: 218-261
    hash: 10bc75a2115ff912
    anchor: f37c87b11168569c
  - path: internal/evidence/freshness.go
    lines: 17-51
    hash: 10bc75a2115ff912
    anchor: c68d043d96dece56
  - path: internal/evidence/freshness.go
    lines: 173-216
    hash: 10bc75a2115ff912
    anchor: bcc53afb3330b1eb
  - path: internal/evidence/freshness.go
    lines: 53-78
    hash: 10bc75a2115ff912
    anchor: cb15ebfa31b564ee
  - path: internal/evidence/freshness.go
    lines: 263-317
    hash: 10bc75a2115ff912
    anchor: bbf87a3f29227ba6
  - path: internal/evidence/freshness.go
    lines: 406-474
    hash: 10bc75a2115ff912
    anchor: fe721d5914d8025e
  - path: internal/evidence/freshness.go
    lines: 520-532
    hash: 10bc75a2115ff912
    anchor: b7efbacb41ecb405
  - path: internal/evidence/freshness.go
    lines: 319-365
    hash: 10bc75a2115ff912
    anchor: a6212c19335e719b
  - path: internal/evidence/freshness.go
    lines: 366-404
    hash: 10bc75a2115ff912
    anchor: 02e7db7c8c223f93
  - path: internal/evidence/evidence_test.go
    lines: 584-649
    hash: 5a50e2afb7b413d1
    anchor: 1760b65daccd7a88
  - path: internal/evidence/freshness.go
    lines: 476-518
    hash: 10bc75a2115ff912
    anchor: e58cc0853a97ba14
related:
  - knowledge-engine
  - knowledge-engine/knowledge-entry-contract
  - knowledge-engine/engine-and-retrieval
  - storage-and-policy/ignore-policy-and-secrets
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:12:18Z"
scope_state:
  files: 4
  hash: d1eacedfb37fb8a3
---

## Responsibility

Package `evidence` computes and verifies the file versions behind knowledge entries using content hashes and block anchors, so freshness works without git hooks, across branches, and on uncommitted edits (`internal/evidence/anchor.go:1-30`). It relies on policy-checked reads via `fsx.Root` and data/citation types from `knowledge` (see `knowledge-engine`, `knowledge-engine/knowledge-entry-contract`, and `storage-and-policy/ignore-policy-and-secrets`). For how `engine.Engine` exposes these operations, see `knowledge-engine/engine-and-retrieval`.

```mermaid
flowchart LR
  Body["Entry body + declared sources"] --> Stamp["Checker.Stamp / mergeCitations"]
  Stamp --> File["Checker.file (hash + <=8 MiB text)"]
  File --> Anchor["fileLines.anchor (FNV-1a + rolling hash)"]
  Stamp --> Scope["Checker.ScopeState (SHA-256 over ScopeMembers)"]
  Entry["Stamped entry"] --> Check["Checker.Check / CheckSources"]
  Check --> File
  Check --> Locate["fileLines.locate (single-pass nearest)"]
  Check --> Drift["drift (FilesBefore / FilesNow)"]
  Entry --> Resolve["Checker.Resolve (non-mutating)"]
  Entry --> Edit["Editable (strip stamps + redundant sources)"]
```

## Line Hashing and Block Anchoring

Text splitting and block fingerprinting live in `anchor.go`:

- `normLine` strips trailing spaces, tabs, and carriage returns with `strings.TrimRight(s, " \t\r")`, keeping editor whitespace tweaks and CRLF conversions from invalidating anchors (`internal/evidence/anchor.go:1-30`).
- `lineHash` computes a 64-bit FNV-1a hash per line byte using `fnvOffset = 14695981039346656037` and `fnvPrime = 1099511628211` (`internal/evidence/anchor.go:1-30`).
- `splitLines` drops at most one trailing `"\n"`, returns an empty `fileLines` for `""`, and populates normalized `lines` alongside parallel `hashes` (`internal/evidence/anchor.go:32-69`).
- `blockHash` combines a slice of line hashes via a polynomial rolling hash with `rollBase = 1000003` (`h = h*rollBase + x`); `formatAnchor` renders the 64-bit value as a 16-hex-character lowercase string (`%016x`) (`internal/evidence/anchor.go:32-69`).
- `fileLines.anchor(from, to)` uses 1-based inclusive indices, rejecting `from < 1`, `to > len(f.lines)`, or `to < from` (`internal/evidence/anchor.go:32-69`).
- `fileLines.locate(anchor, n, near)` finds a moved `n`-line block in one pass: it returns `(0, false)` if `n <= 0 || n > len(f.hashes)`, precomputes `pow = rollBase^(n-1)`, hashes the first `n` lines, and slides forward using `h = (h-f.hashes[start]*pow)*rollBase + f.hashes[start+n]`. Among all windows matching `anchor`, it returns the 1-based start minimizing `|start+1 - near|` (ties keep the earlier start because it updates only when `dist < bestDist`) (`internal/evidence/anchor.go:71-100`).

## Checker Caching and Inventory

`Checker` is designed to be instantiated once per command invocation and caches state in unexported fields: `files map[string]*fileState`, `inv []string`, and `invOK bool` (`internal/evidence/freshness.go:80-128`).

- `Checker.file(path)` reads via `Root.ReadFile(path, 0)` once per path and stores either `err` or `hash` (from `fsx.HashBytes(data)`). Only when `len(data) <= maxLineBytes` (`8 << 20`, 8 MiB) and `fsx.IsText(data)` is true does it store `text = string(fsx.Normalize(data))` (`internal/evidence/freshness.go:80-128`). Oversized or binary files still receive full-file hashes.
- `Checker.SourceHash(path)` exposes that cached `(hash, err)` snapshot for callers needing consistency with freshness checks (`internal/evidence/freshness.go:80-128`).
- `fileState.split()` lazily invokes `splitLines(st.text)` once per cached file (`internal/evidence/freshness.go:130-171`).
- `Checker.inventory(ctx)` lazily runs `Inventory(ctx)` once when non-nil, caches the result, and sets `invOK = true` (`internal/evidence/freshness.go:218-261`).

## Freshness State Model and Drift

Entry-level `State` values are part of the CLI contract, distinct from per-source states recorded in `SourceStatus` (`internal/evidence/freshness.go:17-51`):

- **Entry states**: `Fresh` (`"fresh"`), `Stale` (`"stale"`), `Unknown` (`"unknown"`).
- **Per-source states**: `SourceOK` (`"ok"`), `SourceMoved` (`"moved"`), `SourceInPlace` (`"in_place"`), `SourceChanged` (`"changed"`), `SourceMissing` (`"missing"`), `SourceExcluded` (`"excluded"`), `SourceUnhashed` (`"unhashed"`), `SourceExternal` (`"external"`).

`CheckSources` iterates `e.Sources` without touching `Inventory`, avoiding full-repository scans whenever drift is omitted (`internal/evidence/freshness.go:130-171`):

- Entries with `s.Path == ""` (URL or note) record `SourceExternal` and do not increment the file-source counter.
- For each file source, `checkSource` evaluates in order: read errors (`fsx.ErrExcluded` or `fsx.ErrOutside` → `SourceExcluded`; `fs.ErrNotExist` or any other read error → `SourceMissing`); empty `s.Hash` → `SourceUnhashed`; matching `st.hash` → `SourceOK` (`Current = s.Lines`); zero `s.Lines`, empty `s.Anchor`, or empty `st.text` → `SourceChanged`; unchanged anchor at `[From, To]` → `SourceInPlace` (`Current = s.Lines`); successful `locate(s.Anchor, n, s.Lines.From)` → `SourceMoved` (`Current = {start, start+n-1}`); otherwise `SourceChanged` (`internal/evidence/freshness.go:173-216`).
- Any `SourceChanged`, `SourceMissing`, or `SourceExcluded` sets entry state to `Stale` (taking precedence over `Unknown`). Only when not stale and either zero file sources exist or at least one is `SourceUnhashed` does the entry become `Unknown`. `Freshness.StaleSources()` returns refs matching those same three stale source states (`internal/evidence/freshness.go:53-78`, `internal/evidence/freshness.go:130-171`).

`Check(ctx, e)` wraps `CheckSources(e)` and attaches `Drift` when `drift(ctx, e)` returns non-nil (`internal/evidence/freshness.go:130-171`). `ScopeMembers(files, scope)` returns sorted paths matching `fsx.MatchAny(scope, f)`. `ScopeState(ctx, scope)` returns `nil` when `scope` is empty or `Inventory` is nil; otherwise it hashes each sorted member followed by a NUL byte with SHA-256 and stores `Files` plus the first 16 hex characters (`internal/evidence/freshness.go:218-261`). When `e.ScopeState`, `e.Scope`, and `Inventory` are present and the current hash differs, `drift` returns `&Drift{FilesBefore: e.ScopeState.Files, FilesNow: now.Files}` without changing `Freshness.State` (`internal/evidence/freshness.go:53-78`, `internal/evidence/freshness.go:218-261`).

## Stamping, Resolution, and Editable Form

- **`Stamp` and `mergeCitations`**: `Stamp` calls `mergeCitations` to merge declared `e.Sources` with `knowledge.Citations(e.Body)`, deduplicating file sources by `citationScope{path, lines}` and returning a `bodyLine` map so failures on folded citations point at `field: "body"` with the body line number (`internal/evidence/freshness.go:263-317`, `internal/evidence/freshness.go:406-474`). Unclean paths or `"."` fail with `knowledge.CodeCitation` when explicit; unresolved explicit paths also fail via `shortErr`, except missing unranged links satisfying `knowledge.IsEntryIDLink(p)` (`internal/evidence/freshness.go:406-474`, `internal/evidence/freshness.go:520-532`). Bare unranged code spans are skipped when the same file has ranged citations in either declared sources or the body. `Stamp` then clears `Hash`/`Anchor` on non-path sources, stamps file hashes and ranged anchors (reporting `knowledge.CodeSourceExcluded`, `knowledge.CodeSourceMissing`, or `knowledge.CodeSourceLines` while leaving those sources unstamped), sets `e.ScopeState`, and emits a `knowledge.CodeScopeEmpty` warning when `Files == 0` (`internal/evidence/freshness.go:263-317`).
- **`Resolve`**: Performs non-mutating integrity checks for verification. On declared sources it errors only on policy exclusion (`knowledge.CodeSourceExcluded`) or invalid line ranges for unhashed sources (`knowledge.CodeSourceLines`); disappeared files and already-hashed sources are left to freshness checking (`internal/evidence/freshness.go:319-365`). On body citations it skips already-recorded `citationScope` keys, skips non-explicit bare code spans (preventing newly created files from retroactively triggering warnings against prose mentions, as verified by `TestResolveIgnoresNewlyCreatedBareProseMentions`), skips missing unranged `knowledge.IsEntryIDLink` cross-links, errors with `knowledge.CodeCitation` on other unresolved or non-relative explicit citations, and emits deduplicated `source_unhashed` (`knowledge.CodeUnhashed`) warnings for explicit citations that resolve but are not recorded (`internal/evidence/freshness.go:366-404`, `internal/evidence/evidence_test.go:584-649`).
- **`Editable`**: Copies `*e`, clears `Origin` and `ScopeState`, collects `ranged` paths from existing `e.Sources` and body citations, marks `cited` for explicit or ranged body citations plus bare unranged mentions only when `!ranged[p]`, then rebuilds `Sources` with empty `Hash`/`Anchor` while dropping file sources already covered by `cited`. Removing or re-ranging a body citation therefore updates the evidence on resubmission rather than keeping a stale header source (`internal/evidence/freshness.go:476-518`).

## Pitfalls and Edge Cases

- **Excluded means `stale`, despite an outdated doc comment**: The doc comment on `Unknown` mentions excluded sources (`internal/evidence/freshness.go:17-51`), but `CheckSources` and `StaleSources` both treat `SourceExcluded` as `Stale` (`internal/evidence/freshness.go:53-78`, `internal/evidence/freshness.go:130-171`).
- **Inventory errors are silenced and cached**: `inventory` discards the error from `c.Inventory(ctx)` and sets `invOK = true`, so a failed inventory scan looks like an empty file list for the remainder of that `Checker` (`internal/evidence/freshness.go:218-261`).
- **8 MiB and binary limits**: Files larger than `maxLineBytes` or failing `fsx.IsText` leave `st.text == ""`; whole-file hashing works, but ranged anchors fail `Stamp`/unhashed `Resolve` with `knowledge.CodeSourceLines` and become `SourceChanged` on any hash mismatch (`internal/evidence/freshness.go:80-128`, `internal/evidence/freshness.go:173-216`, `internal/evidence/freshness.go:263-317`).
- **Unreadable paths map to `missing`**: Errors other than `fsx.ErrExcluded`, `fsx.ErrOutside`, and `fs.ErrNotExist` (such as directories or permission failures) default to `SourceMissing` during checks (`internal/evidence/freshness.go:173-216`).
- **Multiple external sources survive deduplication**: `mergeCitations` skips duplicates only when `s.Path != ""`, so multiple URL or note entries are preserved (`internal/evidence/freshness.go:406-474`).
- **Shallow copy in `Editable`**: `Editable` rebuilds `c.Sources` and clears `Origin`/`ScopeState`, but reuses the underlying slice arrays of other header fields (`internal/evidence/freshness.go:476-518`).
