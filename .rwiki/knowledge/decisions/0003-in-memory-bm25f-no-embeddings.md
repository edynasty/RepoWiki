---
schema: 1
id: decisions/0003-in-memory-bm25f-no-embeddings
kind: decision
title: 'Decision: 0003-in-memory-bm25f-no-embeddings.md'
summary: Why retrieval is an in-memory BM25F index rebuilt per invocation with no embeddings and no persistent index, the measured reasoning and accepted limits, and the exact weights and tokenizer that implement it today.
tags:
  - retrieval
  - search
  - bm25f
  - embeddings
  - index
sources:
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 8-15
    hash: a37015bc2b980f94
    anchor: c7cc92b797db9a68
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 17-22
    hash: a37015bc2b980f94
    anchor: 6f970d7dae88845b
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 3-6
    hash: a37015bc2b980f94
    anchor: 61e4ccfc1617e73f
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 24-44
    hash: a37015bc2b980f94
    anchor: 800363db2dc1f97b
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 39-44
    hash: a37015bc2b980f94
    anchor: d1efededb00599af
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 48-55
    hash: a37015bc2b980f94
    anchor: 98d0919de320aaa0
  - path: internal/index/index.go
    lines: 11-22
    hash: b4e2c3b772278698
    anchor: 45fee59d190f5f9f
  - path: internal/index/index.go
    lines: 41-72
    hash: b4e2c3b772278698
    anchor: b27948cb1b2df4e5
  - path: internal/index/tokenize.go
    lines: 1-6
    hash: b118512b102d0739
    anchor: c79d9455a6a4cadc
  - path: internal/index/tokenize.go
    lines: 26-38
    hash: b118512b102d0739
    anchor: ce584daf1987e53d
  - path: go.mod
    lines: 1-8
    hash: f487e24c030ef8bd
    anchor: 413689f8016edbc2
related:
  - modules/index
  - decisions/0002-files-as-the-knowledge-store
basis: documented
managed: true
origin:
  by: agent:omp-RefreshHighLevel
  commit: 2d266770b5059184acfdbbfee15ea29daa430aab
  at: "2026-12-01T13:01:31Z"
---

## Context

Agents look knowledge up by task description, topic, identifier or path. The
options were SQLite FTS5, an embedded inverted index persisted to disk, an
in-memory index built per process, or embeddings with a vector store. The
record notes that knowledge bases are small: a large repository plans tens to
a few hundred entries, and 1,000 entries of 3 KB each is about 3.2 MB of text
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:8-15`).

## Decision

Build a BM25F index in memory on each invocation (`internal/index`) with field
weights title 4, id 3, tags 3, summary 2, headings 2, paths 1.5 and body 1,
identifier splitting (camelCase, snake_case, digits) and CJK character
bigrams. Do not persist the index and do not use embeddings
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:17-22`). Status: accepted
(2026-12-01), confirmed by the retrieval-quality experiment in BENCHMARKS §4,
and to be revisited if a re-run on other projects shows same-language misses
that rephrasing does not fix
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:3-6`).

## Rationale and consequences

Loading and indexing 1,000 entries costs roughly 0.1-0.2 s and a warm query a
few milliseconds; with no persistent index there is nothing to migrate,
invalidate, lock or repair when several agents and git operations touch the
project; embeddings would add a model dependency and model-version-dependent
results, while titles, summaries, tags, scope paths and `search --path` narrow
the vocabulary gap structurally, and agents reformulate queries cheaply
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:24-44`). The experiment (28
entries, 48 queries) found local embedding models and BM25+embedding hybrids
no better than BM25F for same-language queries (recall@5 0.84 vs at most 0.86
on paraphrased questions, 0.95 vs at most 0.93 on identifiers); only
cross-language queries needed them (Chinese against English 0.00 vs 0.71-0.79),
and an agent translating its query reached 0.86 with BM25F alone
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:39-44`). Cold query cost
grows linearly and a persistent index would be needed above roughly 10,000
entries; paraphrase-only queries with no shared terms can miss, and queries
must be in the language the knowledge is written in
(`docs/adr/0003-in-memory-bm25f-no-embeddings.md:48-55`).

## Is the code still following it?

Yes, and the implementation matches the record's numbers exactly. The weight
constants are `wID = 3.0`, `wTitle = 4.0`, `wTags = 3.0`, `wSummary = 2.0`,
`wHeadings = 2.0`, `wPaths = 1.5`, `wBody = 1.0`, with `k1 = 1.2` and
`b = 0.75` (`internal/index/index.go:11-22`), and `Build` adds each entry
field at its weight, including id (slashes replaced by spaces), headings,
source paths and scope (`internal/index/index.go:41-72`). The package doc
states the index is in-memory and built on each invocation, and explains that
having no persistent index means nothing to corrupt, migrate or lock between
agents (`internal/index/tokenize.go:1-6`).

The tokenizer implements the promised splitting: lower-cased letter/digit
runs, identifiers additionally split at camelCase, snake_case and
letter/digit boundaries, and CJK runs emitted as overlapping character
bigrams with a single character kept as a unigram
(`internal/index/tokenize.go:26-38`). No embedding model, vector store or
persistent index file appears in the dependency list either (`go.mod:1-8`).
