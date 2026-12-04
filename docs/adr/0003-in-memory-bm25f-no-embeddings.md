# ADR-0003: In-memory BM25F per invocation; no embeddings, no persistent index

Status: accepted (2026-12-01); confirmed by the retrieval-quality experiment
in [BENCHMARKS.md §4](../BENCHMARKS.md#4-retrieval-quality-bm25f-against-embeddings).
Revisit if a re-run on other projects shows same-language misses that
rephrasing does not fix.

## Context

Agents look knowledge up by task description, topic, identifier or path.
Options: SQLite FTS5, an embedded inverted index persisted to disk, an
in-memory index built per process, or embeddings with a vector store.

Knowledge bases are small: a large repository plans tens to a few hundred
entries; 1,000 entries of 3 KB each is about 3.2 MB of text.

## Decision

Build a BM25F index in memory on each invocation (`internal/index`), with
field weights (title 4, id 3, tags 3, summary 2, headings 2, paths 1.5,
body 1), identifier splitting (camelCase, snake_case, digits) and CJK
character bigrams. Do not persist the index and do not use embeddings.

## Rationale

- Measured cost (see [BENCHMARKS.md](../BENCHMARKS.md)): loading and indexing
  1,000 entries takes roughly 0.1-0.2 s, a warm query a few milliseconds:
  within one agent tool call's noise and comparable to a SQLite FTS5 query
  in our driver experiment.
- No persistent index means nothing to migrate, invalidate, lock or repair
  when several agents and git operations touch the same project.
- Embeddings need a model (network or a large local runtime), make results
  depend on the embedding model version, and cannot be recomputed cheaply
  per process. The vocabulary gap they close is narrowed here by structure:
  entries carry titles, summaries, tags, scope paths and cited paths, and
  agents can also search by path (`search --path`).
- Coding agents reformulate queries cheaply and can fall back to their own
  source search; retrieval misses are not fatal.
- Measured retrieval quality (28 entries, 48 queries; BENCHMARKS §4): for
  same-language queries, local embedding models and BM25+embedding hybrids
  were no better than BM25F (recall@5 0.84 vs at most 0.86 on paraphrased
  task questions; 0.95 vs at most 0.93 on identifiers). Only cross-language
  queries needed them (Chinese against English: 0.00 vs 0.71-0.79), and an
  agent translating its query reached 0.86 with BM25F alone.

## Consequences

- Cold query cost grows linearly with total knowledge size; above roughly
  10,000 entries a persistent index would be needed.
- Paraphrase-only queries with no shared terms can miss; the skill tells
  agents to rephrase, to search by identifiers and paths and to browse
  `overview`.
- Queries must be in the language the knowledge is written in. `overview`
  and `status` print that language, and the skill tells agents to translate
  their search terms.
