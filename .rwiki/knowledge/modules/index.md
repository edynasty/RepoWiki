---
schema: 1
id: modules/index
kind: module
title: internal/index — BM25F search and tokenizer
summary: In-memory BM25F index and tokenizer that rank knowledge entries for `rwiki search` and section snippets for `rwiki read`; read it before changing result ranking, field weights, or how queries are split into terms.
tags:
  - search
  - bm25
  - tokenizer
  - ranking
  - cjk
scope:
  - internal/index/**
sources:
  - path: internal/index/tokenize.go
    lines: 1-5
    hash: b118512b102d0739
    anchor: 653b47181c7b4437
  - path: internal/index/index.go
    lines: 27-30
    hash: b4e2c3b772278698
    anchor: 4e188489bc7aea4e
  - path: internal/index/index.go
    lines: 39-43
    hash: b4e2c3b772278698
    anchor: 73b6070549bd79d8
  - path: internal/index/index.go
    lines: 46-81
    hash: b4e2c3b772278698
    anchor: d2e78073dfbf9558
  - path: internal/index/index.go
    lines: 118-159
    hash: b4e2c3b772278698
    anchor: 25a7ca288e0e618f
  - path: internal/index/index.go
    lines: 163-211
    hash: b4e2c3b772278698
    anchor: df180ba9adaa1b40
  - path: internal/index/tokenize.go
    lines: 198-210
    hash: b118512b102d0739
    anchor: e07c26dcaeb230aa
  - path: internal/index/index.go
    lines: 11-25
    hash: b4e2c3b772278698
    anchor: a3862ab77d6c2c83
  - path: internal/index/index.go
    lines: 148-150
    hash: b4e2c3b772278698
    anchor: 4f9417428d19e20a
  - path: internal/index/index.go
    lines: 214-226
    hash: b4e2c3b772278698
    anchor: ec19b1ec8e6f18eb
  - path: internal/index/index.go
    lines: 163-175
    hash: b4e2c3b772278698
    anchor: 2387b117d0ee5793
  - path: internal/index/index.go
    lines: 200-205
    hash: b4e2c3b772278698
    anchor: 497ca26003bd5252
  - path: internal/index/tokenize.go
    lines: 26-38
    hash: b118512b102d0739
    anchor: ce584daf1987e53d
  - path: internal/index/tokenize.go
    lines: 40-89
    hash: b118512b102d0739
    anchor: 18dc7661e7f78252
  - path: internal/index/tokenize.go
    lines: 40-44
    hash: b118512b102d0739
    anchor: dcb2f45b9333daec
  - path: internal/index/tokenize.go
    lines: 91-108
    hash: b118512b102d0739
    anchor: a3b36b23e258cd76
  - path: internal/index/tokenize.go
    lines: 133-150
    hash: b118512b102d0739
    anchor: d8b1c4b57b264510
  - path: internal/index/tokenize.go
    lines: 152-196
    hash: b118512b102d0739
    anchor: 873decce36db2c9c
  - path: internal/index/tokenize.go
    lines: 110-131
    hash: b118512b102d0739
    anchor: 626773f98bd19b55
  - path: internal/index/tokenize.go
    lines: 14-19
    hash: b118512b102d0739
    anchor: a57f9f04c80bbb93
  - path: internal/index/index.go
    lines: 104-114
    hash: b4e2c3b772278698
    anchor: 8f2e9004ab323426
  - path: internal/engine/engine.go
    lines: 100-132
    hash: bbbf80f0b2b9231b
    anchor: a75c9458f6c488ee
  - path: internal/engine/engine.go
    lines: 134-147
    hash: bbbf80f0b2b9231b
    anchor: 5d21c522d373a9e3
  - path: internal/engine/retrieve.go
    lines: 197-280
    hash: 47384876380bc8c1
    anchor: 63f2c3fc5800aee1
  - path: internal/engine/retrieve.go
    lines: 282-289
    hash: 47384876380bc8c1
    anchor: 3f49b4d1b8a4e7b4
  - path: internal/engine/retrieve.go
    lines: 264-280
    hash: 47384876380bc8c1
    anchor: 17b47e063f6716b7
  - path: internal/engine/retrieve.go
    lines: 444-494
    hash: 47384876380bc8c1
    anchor: 768792ad041633d1
  - path: internal/engine/retrieve.go
    lines: 555-561
    hash: 47384876380bc8c1
    anchor: ebf34e215a40e3b7
  - path: internal/engine/retrieve.go
    lines: 236-248
    hash: 47384876380bc8c1
    anchor: 62326029f1806c7a
  - path: internal/index/index.go
    lines: 228-237
    hash: b4e2c3b772278698
    anchor: 6a940d32fab94a8e
  - path: internal/engine/retrieve.go
    lines: 18-27
    hash: 47384876380bc8c1
    anchor: 4928809ec7da1ead
related:
  - modules/engine
  - modules/knowledge
basis: source
managed: true
origin:
  by: agent:antigravity
  commit: 10c701ce9ab7cbd4fff31de4edbd5914f098985a
  at: "2026-12-02T10:48:11Z"
scope_state:
  files: 3
  hash: 7253767c31b52df8
---

## Responsibility

`internal/index` turns the loaded knowledge entries into a searchable
structure and resolves a query string into ranked entries and section
snippets. It is deliberately stateless across processes: the package builds
a fresh in-memory BM25F index from the entry files on each invocation, because
knowledge directories are small and a persistent index would be something to
corrupt, migrate or lock between agents (`internal/index/tokenize.go:1-5`).
The engine owns loading and caching; this package only indexes what it is
handed.

## Key types and entry points

- `Doc` is one indexed entry plus its parsed sections
  (`internal/index/index.go:27-30`).
- `Index` is immutable after `Build` and holds per-document term frequencies,
  a document-frequency map and the average field-weighted length
  (`internal/index/index.go:39-43`).
- `Build` sums field-weighted term counts and fills `df` (document frequency)
  from each document's term set (`internal/index/index.go:46-81`).
- `Search` computes per-term IDF with the BM25 formula, applies
  document-length normalisation and a coverage multiplier, then sorts
  stably by score and finally by entry id (`internal/index/index.go:118-159`).
- `MatchSections` scores each section's own lines and returns up to `max`
  snippets, each with the best-matching line
  (`internal/index/index.go:163-211`).
- `EstimateTokens` gives the CLI's token budgeting (CJK runes count 1,
  other bytes 1 per 4) (`internal/index/tokenize.go:198-210`).

`Search` accepts a `keep func(*Doc) bool` predicate so callers can filter by
kind and by path coverage before ranking
(`internal/index/index.go:118-159`).

## Ranking: BM25F field weights

Fields are weighted so that names of a topic outrank prose about it
(`internal/index/index.go:11-25`): id 3.0, title 4.0, tags 3.0, summary 2.0,
headings 2.0, source paths + scope 1.5, body 1.0, with `k1 = 1.2` and
`b = 0.75`. `Build` adds each field's weighted tokens into one `tf` map and
accumulates the same weight into `length`, so BM25's length normalisation is
by weighted length, not raw token count
(`internal/index/index.go:46-81`).

`Search` then computes `idf = log(1 + (N - df + 0.5)/(df + 0.5))` and
`score += idf * tf * (k1+1) / (tf + k1*(1-b+b*len/avgLen))` per matched term
(`internal/index/index.go:118-159`). A final multiplier
`0.5 + 0.5*matched/len(terms)` prefers entries covering more query terms
(`internal/index/index.go:148-150`).

## Section matching

`MatchSections` avoids double-counting subsections: `ownText` truncates a
section's text at the next section's start line
(`internal/index/index.go:214-226`). Without that, a parent section's
`Text` (which includes its subsections) would report a subsection's matching
content again, making every ancestor match too
(`internal/index/index.go:163-175`). A section's score is its weighted
term count divided by `sqrt(lines+1)`, so long sections that mention a term
once do not beat short focused ones (`internal/index/index.go:200-205`).

## Tokenizer

`Tokenize` produces three kinds of terms (`internal/index/tokenize.go:26-38`):
lower-cased letter/digit runs with `_` treated as a word character; additional
identifier fragments from camelCase, snake_case and letter/digit splits;
and CJK runs as overlapping character bigrams (single characters stay
unigrams).

`eachToken` (`internal/index/tokenize.go:40-89`) has an ASCII fast path that
never consults Unicode tables when no case folding is needed, so terms are
substrings and indexing allocates little
(`internal/index/tokenize.go:40-44`). `emitWord` emits the folded word,
then calls `splitIdent` only when `needsSplit` says the word could actually
split, skipping plain lowercase prose
(`internal/index/tokenize.go:91-108` and `internal/index/tokenize.go:133-150`).
`splitIdent` cuts at `_`, lower→upper transitions, acronym ends
("HTTPServer" → HTTP, Server) and letter/digit boundaries
(`internal/index/tokenize.go:152-196`). `emitCJK` emits overlapping bigrams
("abc" → "ab", "bc") so any two-character substring matches, with a unigram
fallback (`internal/index/tokenize.go:110-131`).

`stopWords` drops a fixed English list before emitting
(`internal/index/tokenize.go:14-19`); `QueryTerms` keeps the order but drops
duplicates (`internal/index/index.go:104-114`).

## How it is used

`engine.load` reads entries via `Store.Read` and parses them (`internal/engine/engine.go:100-132`), and
`engine.searchIndex` builds `index.Build(docs)` lazily on first use
(`internal/engine/engine.go:134-147`), so commands that do not rank entries —
`read`, `sources`, `status` — never pay for the index. `engine.Search` calls
`Index.Search` with a predicate built from `--kind` and `--path`, and
`MatchSections` for each hit (`internal/engine/retrieve.go:197-280`);
`SearchHit.Cost` prices each hit with `EstimateTokens`
(`internal/engine/retrieve.go:282-289`), and a budget cut sets `truncated`
rather than hiding that the answer was shortened
(`internal/engine/retrieve.go:264-280`).
`EstimateTokens` is used throughout the engine's budget fitting for `Read`
(`internal/engine/retrieve.go:444-494`) and `Sources`
(`internal/engine/retrieve.go:555-561`), so a change to its cost model
changes every CLI budget default.

## Pitfalls

- The index is built per command; do not cache it in the store or on disk.
  Freshness changes between commands and a stale index would silently rank
  changed entries.
- `Index.Search` returns `nil` for an empty query; callers that need the
  path-only behaviour build `Hit` values themselves
  (`internal/engine/retrieve.go:236-248`), so keep `Search`'s empty-query
  behaviour intact.
- Adding a field to `Doc` means adding an `add(...)` call in `Build`; a field
  absent there is simply unsearchable (for example scope paths come through
  `SourcePaths()` plus `Scope`).
- `clip` walks back over UTF-8 continuation bytes before cutting
  (`internal/index/index.go:228-237`); do not replace it with a byte slice
  cut, which would split a multi-byte rune.

## Change checklist

1. Re-run the package tests in `internal/index` (build, ranking, tokenizer,
   CJK).
2. If field weights or `k1`/`b` change, check the engine's retrieval tests.
3. If `EstimateTokens` changes, recheck CLI budget defaults noted in
   `internal/engine/retrieve.go:18-27`.
