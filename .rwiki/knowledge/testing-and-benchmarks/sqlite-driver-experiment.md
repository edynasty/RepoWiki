---
schema: 1
id: testing-and-benchmarks/sqlite-driver-experiment
kind: decision
title: SQLite Driver Comparison (Design Evidence)
summary: The three-module Go experiment in benchmarks/sqlite/ that measured which SQLite driver can ship FTS5; the evidence behind ADR-0002 (files as the knowledge store) and docs/BENCHMARKS.md section 3's rejection of a persistent SQLite index.
tags:
  - sqlite
  - fts5
  - driver
  - benchmark
  - adr-0002
  - storage
scope:
  - /benchmarks/sqlite/
sources:
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 15-39
    hash: 83e50fa79f82f903
    anchor: 7d4753aade4fb201
  - path: docs/BENCHMARKS.md
    lines: 88-113
    hash: 5da706900f6d9516
    anchor: 2ef2905652c3634d
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 1-3
    hash: 83e50fa79f82f903
    anchor: d439a237763ea177
  - path: benchmarks/sqlite/mattn/go.mod
    lines: 1-5
    hash: 7a6c300fd5e71938
    anchor: 4389e589ea9f8456
  - path: benchmarks/sqlite/README.md
    lines: 3-6
    hash: 20f9c832f63ec4a8
    anchor: 9ec2a9ba8634e70d
  - path: benchmarks/sqlite/mattn/common.go
    lines: 11-57
    hash: eaf161db7b543203
    anchor: 4dd3f055c13c93a6
  - path: benchmarks/sqlite/mattn/main.go
    lines: 1-6
    hash: d34658586dbb3827
    anchor: e2cf7b7d071088e1
  - path: benchmarks/sqlite/modernc/main.go
    lines: 1-8
    hash: 8c5403d9230e8ae4
    anchor: 7d231945361436e5
  - path: benchmarks/sqlite/ncruces/main.go
    lines: 1-11
    hash: 8acb18c19cdaa1ff
    anchor: 3c4ad32dfdfe8209
  - path: benchmarks/sqlite/README.md
    lines: 9-15
    hash: 20f9c832f63ec4a8
    anchor: 0010bfffbe74e492
  - path: docs/BENCHMARKS.md
    lines: 96-102
    hash: 5da706900f6d9516
    anchor: c504900442afe549
  - path: benchmarks/sqlite/mattn/common.go
    lines: 24-29
    hash: eaf161db7b543203
    anchor: f99020f6311a2bd5
  - path: benchmarks/sqlite/mattn/common.go
    lines: 12-15
    hash: eaf161db7b543203
    anchor: d35dfcabccd4a1eb
  - path: docs/BENCHMARKS.md
    lines: 104-113
    hash: 5da706900f6d9516
    anchor: 8b61be2483f0c301
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 34-41
    hash: 83e50fa79f82f903
    anchor: 013d2ad894d646e7
  - path: docs/BENCHMARKS.md
    lines: 111-112
    hash: 5da706900f6d9516
    anchor: 19cef518d3a39ab5
related:
  - architecture
basis: documented
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:07:14Z"
scope_state:
  files: 14
  hash: bdaf8edfb7519c84
---

## Decision

The experiment records *why* RepoWiki chose **not** to build a persistent
SQLite knowledge index. ADR-0002 ("Markdown entry files in the work tree
as the knowledge store", accepted 2026-12-01,
`docs/adr/0002-files-as-the-knowledge-store.md:1-3`) rests on these
measurements, and section 3 of `docs/BENCHMARKS.md` (lines 88-113)
re-states the same driver table plus the per-query cost argument.

## Experiment design

Each of `benchmarks/sqlite/mattn/`, `modernc/` and `ncruces/` is its own
Go module — `benchmarks/sqlite/mattn/go.mod:1-5` declares `module
exp/mattn` requiring `github.com/mattn/go-sqlite3 v1.14.53`. That
separation is deliberate: the main RepoWiki module depends on no SQLite
driver, as `benchmarks/sqlite/README.md:3-6` states.

All three modules contain an identical `common.go`. `run(driver string)`
(`benchmarks/sqlite/mattn/common.go:11-57`) does four things:

1. creates `docs USING fts5(title, summary, body, tokenize='unicode61')`
   and prints whether it failed (lines 23-27; on failure the benchmark
   early-returns, which is how a missing FTS5 module shows up in the
   output);
2. probes the `trigram` tokenizer (lines 28-29);
3. inserts 5,000 documents of 400 words in one transaction (lines 31-43);
4. runs 200 two-term `docs MATCH ?` queries ranked by
   `bm25(docs, 10.0, 5.0, 1.0)` with a snippet, LIMIT 10 (lines 45-56).

The three `main.go` files differ only in driver import and DSN:
`benchmarks/sqlite/mattn/main.go:1-6` (mattn, driver name `sqlite3`, WAL
via `?_journal_mode=WAL&_busy_timeout=5000`),
`benchmarks/sqlite/modernc/main.go:1-8` (pure-Go `modernc.org/sqlite`,
driver `sqlite`), `benchmarks/sqlite/ncruces/main.go:1-11` (Wasm
`github.com/ncruces/go-sqlite3` plus its `embed` package, driver `sqlite3`).

## Build matrix and findings

`benchmarks/sqlite/README.md:9-15` documents the matrix; the results in
`docs/BENCHMARKS.md:96-102` (Apple M1 Pro) are:

- **mattn, default tags**: 7.0 MB, CGO required, FTS5 **missing**
  (`no such module: fts5`), so the query phase is skipped.
- **mattn with `-tags sqlite_fts5`**: FTS5 works, 7.6 MB, 0.90 s for the
  200 queries — the fastest working configuration.
- **mattn with `CGO_ENABLED=0`**: 3.2 MB but a **runtime stub**; the
  build succeeds and the failure only appears at `sql.Open`.
- **modernc default**: pure Go, FTS5 works, 1.57 s for 200 queries, but
  9.8 MB and 26 transitive modules.
- **ncruces default**: Wasm build, 13.0 MB, FTS5 **missing** in the
  default build — same early-return path as mattn-default.

No configuration is clean: getting FTS5 means either CGO or a ~10 MB
pure-Go driver stack, and the two no-CGO options drop FTS5 entirely or
add the module bloat.

## Reproduction

Run the commands in `benchmarks/sqlite/README.md:9-15`, e.g.:

```bash
cd benchmarks/sqlite/mattn   && go build -tags sqlite_fts5 -o bin-fts5 . && ./bin-fts5
cd benchmarks/sqlite/modernc && go build -o bin-default . && ./bin-default
```

Each binary prints the SQLite version, the FTS5 create result, the
trigram result, the 5,000-document insert time and the 200-query time
(`benchmarks/sqlite/mattn/common.go:24-29`). The database is written to
the OS temp dir (`benchmarks/sqlite/mattn/common.go:12-15`,
`rwexp-<driver>.db`); binary sizes are read from the `go build` output.

## Tie-back to the decision

`docs/BENCHMARKS.md:104-113` turns the numbers into the argument: a
persistent FTS5 index answers queries in 4.5-7.9 ms each, versus ~4 ms
for RepoWiki's per-process in-memory index (`modules/index`, ADR-0003)
once built (~0.13 s for 1,000 entries). The only saving is that build
time, at the cost of a CGO or ~10 MB pure-Go dependency, index
maintenance on every publish, branch switch and merge, and a second copy
of the knowledge that can drift from the files. ADR-0002's decision
(`docs/adr/0002-files-as-the-knowledge-store.md:34-41`) is therefore:
store each entry as `<project>/.repowiki/knowledge/<id>.md`, write only
through atomic multi-file publications in `modules/store`, keep no
database, and recompute derived data per process. The documented crossover
where a persistent index would start to pay is above ~10,000 entries —
an estimate from linear `LoadIndex` growth, not a measurement
(`docs/BENCHMARKS.md:111-112`).

```mermaid
flowchart LR
  A["benchmarks/sqlite/mattn"] --> W["common.go run(driver): FTS5 table + 5,000 docs + 200 BM25 queries"]
  B["benchmarks/sqlite/modernc"] --> W
  C["benchmarks/sqlite/ncruces"] --> W
  W --> T["BENCHMARKS.md section 3 driver table"]
  T --> ADR["ADR-0002: Markdown files as the knowledge store"]
  ADR --> S["modules/store: atomic multi-file publications"]
  ADR --> I["modules/index: per-process in-memory index"]
```
