---
schema: 1
id: testing-and-benchmarks/sqlite-driver-benchmarks
kind: testing
title: SQLite FTS5 Driver Benchmarks
summary: Documents the three standalone SQLite FTS5 experiment modules under benchmarks/sqlite/ (exp/mattn, exp/modernc, exp/ncruces), their identical run(driver) workload, driver and build-tag trade-offs, and how those measurements support ADR-0002 and docs/BENCHMARKS.md section 3. Read before re-evaluating SQLite/FTS5 as a persistent knowledge store or search index.
tags:
  - testing
  - benchmarks
  - sqlite
  - fts5
  - bm25
  - cgo
  - wasm
scope:
  - /benchmarks/sqlite/
sources:
  - path: benchmarks/sqlite/README.md
    lines: 1-15
    hash: 20f9c832f63ec4a8
    anchor: 42db5ebeec8e9712
  - path: benchmarks/sqlite/mattn/go.mod
    lines: 1-5
    hash: 7a6c300fd5e71938
    anchor: 4389e589ea9f8456
  - path: benchmarks/sqlite/modernc/go.mod
    lines: 1-17
    hash: f4e86f18b4106232
    anchor: 5e584f57a7e9bd4e
  - path: benchmarks/sqlite/ncruces/go.mod
    lines: 1-11
    hash: 06a81f48ff0bd989
    anchor: 303bf38cfc9fb386
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: benchmarks/sqlite/mattn/common.go
    lines: 11-29
    hash: eaf161db7b543203
    anchor: 5667be9588fa3a80
  - path: benchmarks/sqlite/modernc/common.go
    lines: 1-57
    hash: eaf161db7b543203
    anchor: 928f6f3ad906dc80
  - path: benchmarks/sqlite/ncruces/common.go
    lines: 1-57
    hash: eaf161db7b543203
    anchor: 928f6f3ad906dc80
  - path: benchmarks/sqlite/mattn/common.go
    lines: 11-22
    hash: eaf161db7b543203
    anchor: 74099cb4b748fb77
  - path: benchmarks/sqlite/mattn/common.go
    lines: 23-29
    hash: eaf161db7b543203
    anchor: eabfeb3de185b0a3
  - path: benchmarks/sqlite/mattn/common.go
    lines: 30-43
    hash: eaf161db7b543203
    anchor: d20d3f561747980d
  - path: benchmarks/sqlite/mattn/common.go
    lines: 44-57
    hash: eaf161db7b543203
    anchor: c48b830cb3f34f81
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
  - path: docs/BENCHMARKS.md
    lines: 88-112
    hash: 5da706900f6d9516
    anchor: cb7b6bba7225e0b8
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 5-33
    hash: 83e50fa79f82f903
    anchor: 2ebc9c23e49a8ef4
  - path: docs/BENCHMARKS.md
    lines: 7-10
    hash: 5da706900f6d9516
    anchor: 23f57efc82493c7a
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 34-55
    hash: 83e50fa79f82f903
    anchor: 4612737129f39d57
related:
  - testing-and-benchmarks
  - architecture
  - knowledge-engine/bm25f-search-index
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T061529Z-02d487
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:17:06Z"
scope_state:
  files: 14
  hash: bdaf8edfb7519c84
---

## Purpose and module isolation

`benchmarks/sqlite/` is a standalone driver comparison harness—not part of the product test suite—that supplies empirical evidence for ADR-0002 and `docs/BENCHMARKS.md` section 3 (`benchmarks/sqlite/README.md:1-15`). It lives alongside the broader test and benchmark layers covered in `testing-and-benchmarks`.

Each driver directory defines its own Go module targeting `go 1.26.5` (`exp/mattn`, `exp/modernc`, `exp/ncruces`) so the core `github.com/edynasty/RepoWiki` module carries zero SQLite, CGO, or Wasm dependencies (`benchmarks/sqlite/mattn/go.mod:1-5`, `benchmarks/sqlite/modernc/go.mod:1-17`, `benchmarks/sqlite/ncruces/go.mod:1-11`). The root module targets `go 1.25.0` and requires only `go.yaml.in/yaml/v3 v3.0.4`, `golang.org/x/sys v0.47.0`, and `github.com/bmatcuk/doublestar/v4 v4.10.7` (`go.mod:1-10`).

```mermaid
flowchart LR
  Root["RepoWiki root module (go.mod: no SQLite deps)"]
  subgraph Exp["benchmarks/sqlite/ (isolated Go 1.26.5 modules)"]
    M["exp/mattn: main.go (sqlite3)"]
    MO["exp/modernc: main.go (sqlite)"]
    N["exp/ncruces: main.go (sqlite3 + embed Wasm)"]
    C["Identical common.go: run(driver)"]
    M -->|"dsn(p) + run"| C
    MO -->|"dsn(p) + run"| C
    N -->|"dsn(p) + run"| C
  end
  C --> Evidence["docs/BENCHMARKS.md sec. 3 & ADR-0002"]
  Root -.->|"excludes"| Exp
```

## Shared workload

`common.go` is identical in all three modules (`benchmarks/sqlite/mattn/common.go:11-29`, `benchmarks/sqlite/modernc/common.go:1-57`, `benchmarks/sqlite/ncruces/common.go:1-57`). Its `run(driver string)` function executes four sequential phases:

1. **Setup and cleanup** (`benchmarks/sqlite/mattn/common.go:11-22`): creates `path` at `os.TempDir() + "/rwexp-" + driver + ".db"`, removes any existing database, `-wal`, and `-shm` files, opens the connection with `sql.Open(driver, dsn(path))` (panicking on error and deferring `db.Close()`), and reads `select sqlite_version()`.
2. **FTS5 tokenizer probes** (`benchmarks/sqlite/mattn/common.go:23-29`): runs `CREATE VIRTUAL TABLE docs USING fts5(title, summary, body, tokenize='unicode61')`, prints `driver`, `"sqlite"`, `ver`, `"fts5 err:"`, and `err`, and returns early on error so drivers lacking FTS5 stop immediately. When `docs` succeeds, it also probes `CREATE VIRTUAL TABLE tri USING fts5(body, tokenize='trigram')` and prints `"trigram err:"`, `terr` without returning early on error.
3. **Transactional insert** (`benchmarks/sqlite/mattn/common.go:30-43`): builds a 22-word vocabulary with `strings.Fields` (`storage`, `snapshot`, `freshness`, `invalidation`, `retrieval`, `search`, `knowledge`, `entry`, `module`, `workflow`, `agent`, `skill`, `hook`, `commit`, `branch`, `worktree`, `evidence`, `source`, `citation`, `budget`, `token`, `request`). Inside a single `db.Begin()` / `tx.Commit()` transaction with prepared statement `INSERT INTO docs(title, summary, body) VALUES (?, ?, ?)`, it inserts 5,000 synthetic rows. Each row sets `title` to `Entry <i> <words[i%len(words)]>`, `summary` to `summary <words[(i+3)%len(words)]>`, and `body` to 400 space-separated words picked deterministically via `words[(i*7+j*13)%len(words)]`, then prints `"insert 5000 docs:"` with elapsed time rounded to milliseconds.
4. **BM25 and snippet queries** (`benchmarks/sqlite/mattn/common.go:44-57`): executes 200 queries selecting `rowid`, `bm25(docs, 10.0, 5.0, 1.0)`, and `snippet(docs, 2, '[', ']', '…', 8)` where `docs MATCH ?` ordered by `bm25(docs, 10.0, 5.0, 1.0)` with `LIMIT 10`, binding `words[k%len(words)] + " " + words[(k+5)%len(words)]`. Query errors panic; rows are counted via `rows.Next()` without scanning columns, closed per iteration, and reported as `"200 queries:"`, duration rounded to milliseconds, and `"rows"`, `n`.

Observed harness caveats: errors from `db.QueryRow(...).Scan`, `db.Begin`, `tx.Prepare`, `st.Exec`, `tx.Commit`, and `rows.Err()` are unchecked; `st.Close()` is not called before `tx.Commit()`; and `insert 5000 docs` duration and trigram probe results are printed to stdout but omitted from the summary tables in `docs/BENCHMARKS.md` and ADR-0002.

## Driver matrix and build variants

Each module's `main.go` selects its blank imports, `sql.Open` driver name, and `dsn(p string)` string configuring WAL journal mode and a 5,000 ms busy timeout (`benchmarks/sqlite/mattn/main.go:1-6`, `benchmarks/sqlite/modernc/main.go:1-8`, `benchmarks/sqlite/ncruces/main.go:1-11`). Recorded binary sizes, FTS5 availability, and query timings come from `docs/BENCHMARKS.md:88-112` and `docs/adr/0002-files-as-the-knowledge-store.md:5-33`.

| Module / Driver | Direct dependency | Indirects in `go.mod` | Driver name & `dsn(p)` | Build variant | CGO / runtime | Binary | FTS5 | 200 queries |
|---|---|---|---|---|---|---:|---|---:|
| `exp/mattn` | `github.com/mattn/go-sqlite3 v1.14.53` | 0 | `"sqlite3"`, `p + "?_journal_mode=WAL&_busy_timeout=5000"` | default tags | CGO required | 7.0 MB | missing (`no such module: fts5`) | - |
| `exp/mattn` | `github.com/mattn/go-sqlite3 v1.14.53` | 0 | `"sqlite3"`, `p + "?_journal_mode=WAL&_busy_timeout=5000"` | `-tags sqlite_fts5` | CGO required | 7.6 MB | yes | 0.90 s |
| `exp/mattn` | `github.com/mattn/go-sqlite3 v1.14.53` | 0 | `"sqlite3"`, `p + "?_journal_mode=WAL&_busy_timeout=5000"` | `CGO_ENABLED=0` | stub only | 3.2 MB | fails at runtime | - |
| `exp/modernc` | `modernc.org/sqlite v1.64.0` | 9 | `"sqlite"`, `"file:" + p + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"` | default | no CGO (pure Go) | 9.8 MB | yes | 1.57 s |
| `exp/ncruces` | `github.com/ncruces/go-sqlite3 v0.38.2` | 3 | `"sqlite3"`, `"file:" + p + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"` | default | no CGO (Wasm) | 13.0 MB | missing | - |

Dependency details (`benchmarks/sqlite/mattn/go.mod:1-5`, `benchmarks/sqlite/modernc/go.mod:1-17`, `benchmarks/sqlite/ncruces/go.mod:1-11`):

- `exp/mattn` imports only `_ "github.com/mattn/go-sqlite3"` and has no indirect Go module dependencies.
- `exp/modernc` imports `_ "modernc.org/sqlite"` and pulls 9 indirect modules in `go.mod` (`dustin/go-humanize`, `google/uuid`, `mattn/go-isatty`, `ncruces/go-strftime`, `remyoudompheng/bigfft`, `golang.org/x/sys`, `modernc.org/libc`, `modernc.org/mathutil`, and `modernc.org/memory`). Note: `docs/BENCHMARKS.md:88-112` and `docs/adr/0002-files-as-the-knowledge-store.md:5-33` report `"26 modules"` for the recorded experiment build, whereas `benchmarks/sqlite/modernc/go.mod:1-17` currently lists 1 direct plus 9 indirect requires.
- `exp/ncruces` imports both `_ "github.com/ncruces/go-sqlite3/driver"` and `_ "github.com/ncruces/go-sqlite3/embed"` (`benchmarks/sqlite/ncruces/main.go:1-11`), pulling `github.com/ncruces/go-sqlite3-wasm/v6 v6.7.35401`, `github.com/ncruces/julianday v1.0.0`, and `golang.org/x/sys v0.50.0` as indirect dependencies.

## Running the experiment

Commands from `benchmarks/sqlite/README.md:1-15`:

```bash
cd mattn   && go build -o bin-default . && ./bin-default            # FTS5 missing
cd mattn   && go build -tags sqlite_fts5 -o bin-fts5 . && ./bin-fts5
cd mattn   && CGO_ENABLED=0 go build -o bin-nocgo . && ./bin-nocgo  # runtime stub
cd modernc && go build -o bin-default . && ./bin-default
cd ncruces && go build -o bin-default . && ./bin-default            # FTS5 missing
```

Recorded timings were measured on Apple M1 Pro (10 cores), macOS (`darwin/arm64`), APFS SSD, Go 1.26.5 on 2026-12-01; Linux and Windows timings were not measured (`docs/BENCHMARKS.md:7-10`). Because both `exp/mattn` and `exp/ncruces` pass driver name `"sqlite3"`, they share the same temporary database filename `rwexp-sqlite3.db` and delete each other's previous DB, `-wal`, and `-shm` files on startup (`benchmarks/sqlite/mattn/main.go:1-6`, `benchmarks/sqlite/ncruces/main.go:1-11`, `benchmarks/sqlite/mattn/common.go:11-29`).

## Implications for storage and search

The two FTS5-enabled builds average 4.5 ms (`mattn` `-tags sqlite_fts5`, 0.90 s / 200 queries) and 7.9 ms (`modernc`, 1.57 s / 200 queries) per query on an already populated database (`docs/BENCHMARKS.md:88-112`). By comparison, RepoWiki's recorded in-memory BM25F index (see `knowledge-engine/bm25f-search-index`) answers in roughly 4 ms per query once built and takes about 0.13 s to build for 1,000 entries (`docs/BENCHMARKS.md:88-112`).

Adopting a persistent SQLite FTS5 index would save that per-command build time at the cost of CGO (or a ~10 MB pure-Go dependency), index maintenance on every publish, branch switch, and merge, and a second copy of knowledge that can diverge from the files (`docs/BENCHMARKS.md:88-112`). Combined with the baseline SQLite defects noted in ADR-0002—custom branch/locale partitioning, lease protocol, snapshot GC, schema migrations, and binary diffs unsuitable for code review—these trade-offs back ADR-0002's accepted decision to store entries as plain Markdown files and recompute derived indexes per process (`docs/adr/0002-files-as-the-knowledge-store.md:5-33`, `docs/adr/0002-files-as-the-knowledge-store.md:34-55`). ADR-0003 records the companion no-embeddings decision, and `docs/BENCHMARKS.md:88-112` estimates (without measuring) that a persistent index would only pay off above roughly 10,000 entries.
