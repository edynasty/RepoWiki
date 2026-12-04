# ADR-0002: Markdown entry files in the work tree as the knowledge store

Status: accepted (2026-12-01)

## Context

The baseline stored generated pages in a SQLite database outside the
repository, partitioned by branch and locale, with immutable snapshots and a
"baseline commit" per partition. That design needed its own branch
resolution, lease protocol, snapshot garbage collection and schema
migrations, and the audit found defects in each. Knowledge in a private
database also cannot be reviewed in a pull request or shared by a team
without extra tooling.

Options considered:

| Option | Branch/worktree isolation | Team sharing | Crash safety | Cost |
|---|---|---|---|---|
| SQLite outside the repo (baseline) | must be built (partitions) | export/import | transactions | CGO or a 9.8 MB pure-Go driver; migrations; GC |
| SQLite inside the repo | via git, but binary diffs/conflicts | poor (binary) | transactions | same |
| One Markdown file per entry in `.repowiki/knowledge/` | free: git versions the files | pull requests, review, blame | needs a multi-file publication protocol | small |

SQLite driver measurements (same FTS5 workload, 5,000 docs, 200 two-term
BM25 queries, Apple M1 Pro; programs in [benchmarks/sqlite/](../../benchmarks/sqlite/)):

| Driver | CGO | Binary | FTS5 | 200 queries |
|---|---|---|---|---|
| mattn/go-sqlite3 (default tags) | required | 7.0 MB | **missing** (`no such module: fts5`) | - |
| mattn/go-sqlite3 `-tags sqlite_fts5` | required | 7.6 MB | yes | 0.90 s |
| mattn/go-sqlite3 with `CGO_ENABLED=0` | - | 3.2 MB | stub: fails at runtime | - |
| modernc.org/sqlite (pure Go) | no | 9.8 MB, 26 modules | yes | 1.57 s |
| ncruces/go-sqlite3 (Wasm) | no | 13.0 MB | **missing** in the default build | - |

## Decision

Store each entry as `<project>/.repowiki/knowledge/<id>.md` (YAML header +
Markdown body), written only through atomic multi-file publications
(`internal/store`). Keep no database. Derived data (search index, freshness)
is recomputed per process ([ADR-0003](0003-in-memory-bm25f-no-embeddings.md)).
Machine-local state (run records, hook journal) lives in
`$REPOWIKI_HOME/worktrees/<name>-<hash>/` as small JSON files.

## Consequences

- Branches, worktrees, rebases and merges need no RepoWiki logic: the
  checked-out files are the knowledge of that checkout.
- Teams review knowledge changes like code; conflicts are text conflicts and
  are rejected by validation until resolved.
- No CGO, no migrations, no garbage collection, nothing to corrupt beyond
  individual files; a crashed publication is rolled forward or back by
  `store.Recover`.
- Cost: every command parses all entry files. Measured in
  [BENCHMARKS.md](../BENCHMARKS.md); acceptable up to thousands of entries.
- Users who do not want knowledge in version control use
  `repowiki init --private`.
