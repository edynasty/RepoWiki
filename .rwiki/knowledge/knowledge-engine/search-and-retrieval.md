---
schema: 1
id: knowledge-engine/search-and-retrieval
kind: module
title: Search Index & Progressive-Loading Retrieval
summary: 'How RepoWiki finds and reads back knowledge entries: the in-memory BM25F index in internal/index (tokenizing, per-field weights, section-level matching) and the progressive retrieval API in internal/engine (Overview, Search, Read with token budgets, Sources with path-confined diffs). Read before changing how entries are ranked, budgeted, or returned to agents.'
tags:
  - index
  - bm25f
  - search
  - retrieval
  - token-budget
  - cjk
  - tokenizer
scope:
  - /internal/index/
  - /internal/engine/
sources:
  - path: internal/index/tokenize.go
    lines: 1-24
    hash: b118512b102d0739
    anchor: 831af02eb0800415
  - path: internal/index/tokenize.go
    lines: 34-89
    hash: b118512b102d0739
    anchor: ac4943e96f009008
  - path: internal/index/tokenize.go
    lines: 152-210
    hash: b118512b102d0739
    anchor: e1430ee432f55d25
  - path: internal/index/tokenize.go
    lines: 91-150
    hash: b118512b102d0739
    anchor: a217343ffeb7f709
  - path: internal/index/index.go
    lines: 11-81
    hash: b4e2c3b772278698
    anchor: 0c55332f99ba5131
  - path: internal/index/index.go
    lines: 103-159
    hash: b4e2c3b772278698
    anchor: 90a0a054050fb065
  - path: internal/index/index.go
    lines: 161-226
    hash: b4e2c3b772278698
    anchor: f45fa7b99ab25062
  - path: internal/engine/engine.go
    lines: 24-48
    hash: bbbf80f0b2b9231b
    anchor: 15b0fb6eb45f6406
  - path: internal/engine/engine.go
    lines: 100-145
    hash: bbbf80f0b2b9231b
    anchor: 03e9a889631d1bac
  - path: internal/engine/retrieve.go
    lines: 19-45
    hash: 47384876380bc8c1
    anchor: ea3eabd693cbdb1e
  - path: internal/engine/retrieve.go
    lines: 118-165
    hash: 47384876380bc8c1
    anchor: b446bb31272dce2e
  - path: internal/engine/retrieve.go
    lines: 196-289
    hash: 47384876380bc8c1
    anchor: 3002ff618e3c04cb
  - path: internal/engine/retrieve.go
    lines: 296-344
    hash: 47384876380bc8c1
    anchor: 6992ef6e920a2fcf
  - path: internal/engine/retrieve.go
    lines: 393-494
    hash: 47384876380bc8c1
    anchor: 5562a0614bf3b2f0
  - path: internal/engine/retrieve.go
    lines: 529-596
    hash: 47384876380bc8c1
    anchor: e040eb53dcf50c4e
  - path: internal/engine/retrieve.go
    lines: 598-637
    hash: 47384876380bc8c1
    anchor: 08ad6d8bee22ec9a
related:
  - modules/knowledge
  - modules/evidence
  - architecture
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:02:54Z"
scope_state:
  files: 14
  hash: 4c79995031ce6f69
---

## Responsibility

`internal/index` ranks knowledge entries for a query; `internal/engine` loads entries and exposes
progressive loading (Overview → Search → Read → Sources) with token budgets so each step stays
small. The index is deliberately not persisted: knowledge directories are small, the build takes
milliseconds, and an in-memory index means "nothing to corrupt, migrate or lock between agents"
(`internal/index/tokenize.go:1-24`).

## Tokenizer (internal/index)

`Tokenize` turns text into search terms: lower-cased alnum runs, identifiers additionally split at
`_`, camelCase, acronym ends (`HTTPServer` → HTTP, Server), and letter/digit boundaries
(`internal/index/tokenize.go:34-89`); `splitIdent` does the case/digit-class cutting
(`internal/index/tokenize.go:152-210`). CJK runs (Han/Hiragana/Katakana/Hangul) emit overlapping
character bigrams, a lone character as a unigram, needing no dictionary
(`internal/index/tokenize.go:91-150`). A small English stop-word list (about 24 words) is dropped
(`internal/index/tokenize.go:1-24`, applied in `emitWord` at `internal/index/tokenize.go:91-150`).

Allocation awareness: `eachToken` walks the string once and, when no case folding is needed, emits
substring slices instead of new strings; ASCII — "by far the common case in code knowledge" — takes
a fast path in the loop (`r < utf8.RuneSelf` branch) that never consults the Unicode tables
(`internal/index/tokenize.go:34-89`). `needsSplit` skips identifier splitting for plain
lower-case words (`internal/index/tokenize.go:91-150`).

## BM25F index and section matching

`index.Build` produces an immutable `Index` per invocation, weighting fields: id/title/tags
(3.0/4.0/3.0) > summaries/headings (2.0) > source+scope paths (1.5) > body (1.0), with
k1=1.2, b=0.75 (`internal/index/index.go:11-81`). Query terms are tokenized and deduplicated
(`QueryTerms`, `internal/index/index.go:103-159`); a hit's score is multiplied by
`0.5 + 0.5*matched/total` so entries covering more of the query rank first
(`internal/index/index.go:103-159`). `MatchSections` then locates the up-to-`max` best sections
with a per-line snippet: a section's text includes its subsections, which have entries of their
own, so matching is restricted to the lines the section *owns* (`ownText`) — "keeps a parent
from reporting a subsection's content a second time" (`internal/index/index.go:161-226`). The
section heading line counts double; section score is total/√(line count+1).

## Engine: lazy index and budget discipline

`Engine` caches loaded entries via `loadOnce` and the index via `idxOnce`;
`searchIndex()` builds the BM25F index on first use only — "of the commands that load entries,
only search ranks them, so read, sources and status skip the cost"
(`internal/engine/engine.go:24-48`, `internal/engine/engine.go:100-145`). `Reset` (called after
publishing) clears both so the next call sees current files
(`internal/engine/engine.go:100-145`).

Default budgets, in estimated tokens: Overview 1500, Search 2000 (limit 8 hits), Read 4000,
Sources 3000 (`internal/engine/retrieve.go:19-45`). `EstimateTokens` approximates model token
count: one per CJK character, one per four bytes otherwise, "used only for output budgets"
(`internal/index/tokenize.go:152-210`).

- **Overview** (`*Engine).Overview`): the L1 catalog — overview/architecture entries with
  summaries plus every other entry as id+title grouped by kind, until the budget is spent;
  omitted entries are counted, not listed (`internal/engine/retrieve.go:118-165`).
- **Search**: with a query, ranks via the index; with a `Path`, keeps entries citing or scoping
  that file/dir, scored by `coverage` (3 exact source cite, 2 scope covers it, 1 cites something
  under it; globs compared via their static prefix) — `internal/engine/retrieve.go:196-289` and
  `internal/engine/retrieve.go:296-344`. Hits are cost-ranked: each `SearchHit.Cost()` (id/title/summary
  +16, each section +8, each stale source +4) accumulates against `Budget`; output is cut at the
  budget, but the first hit is always kept (with snippets dropped) and `Truncated` set
  (`internal/engine/retrieve.go:196-289`).
- **Read**: returns whole sections in order; when a section fits no more, `fit` returns with
  `Next` naming the anchor of the first section left out; if even the first section overruns,
  `cutToBudget` cuts it at a line boundary and marks `Truncated`
  (`internal/engine/retrieve.go:393-494`). Overlapping sections contribute only their owned
  lines, mirroring `ownText`.
- **Sources**: lists each evidence source's state; `Show` adds a numbered excerpt at the
  source's *current* line positions (whole-file sources: first 40 lines), `Diff` adds the git
  diff for changed files — computed once per file and attached to its first changed source
  (`internal/engine/retrieve.go:529-596`).

## Diff safety

`sourceDiff` treats the entry's paths as untrusted: the diff is only produced when the path names
a policy-allowed **regular file** on both sides — "a directory, or a path that was a directory at
the commit, would pull every file below it, excluded ones included, into the diff"
(`internal/engine/retrieve.go:598-637`). The git diff is capped at 12000 characters and requires
the entry's `Origin.Commit` to exist.

## Data flow

```mermaid
flowchart LR
  A[Store files] --> B[Engine.load]
  B --> C[searchIndex lazy]
  C --> D[index.Build BM25F]
  D --> E[Overview L1 catalog]
  D --> F[Search + MatchSections]
  F -->|EntryRef + sections| G[Read / fit / cutToBudget]
  G -->|Next cursor| G
  G --> H[Sources excerpt + sourceDiff]
```

## Pitfalls

- The index is rebuilt every invocation; do not hold `*index.Index` across `Engine.Reset`
  (a new `idxOnce` is installed).
- `Read` with a section anchor splits the requested section *and its subsections* so the budget
  can stop between them (`internal/engine/retrieve.go:393-494`).
- A search with an empty query and no path is a client error, not an empty result
  (`internal/engine/retrieve.go:196-289`).
