---
schema: 1
id: decisions/0002-files-as-the-knowledge-store
kind: decision
title: 'Decision: 0002-files-as-the-knowledge-store.md'
summary: Why knowledge lives as one Markdown file per entry in .rwiki/knowledge instead of a database, the publication and state-layout consequences, and the code that still implements that choice.
tags:
  - storage
  - markdown
  - sqlite
  - publication
  - architecture
sources:
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 5-14
    hash: 83e50fa79f82f903
    anchor: 35a5fd2fb2bcb105
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 15-32
    hash: 83e50fa79f82f903
    anchor: f80a74075bdeb698
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 34-41
    hash: 83e50fa79f82f903
    anchor: 013d2ad894d646e7
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: "3"
    hash: 83e50fa79f82f903
    anchor: 0da5c91cb01136e1
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 43-55
    hash: 83e50fa79f82f903
    anchor: 8897e8483b49b2e9
  - path: internal/store/store.go
    lines: 1-19
    hash: d033529e18f0cc62
    anchor: cfff2262f1a4f019
  - path: internal/knowledge/entry.go
    lines: 207-228
    hash: edc405c5489ba250
    anchor: 490a2aa3db666b50
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: internal/project/project.go
    lines: 62-68
    hash: 3951a0e2346feef1
    anchor: 6b2c796e46df5b80
  - path: internal/project/config.go
    lines: 258-294
    hash: 80d5f14324632546
    anchor: ece5f25f7e49a5e3
related:
  - modules/store
  - modules/project
  - decisions/0003-in-memory-bm25f-no-embeddings
  - decisions/0008-rwiki-cli-and-runtime-namespace
basis: documented
managed: true
origin:
  by: agent:sol
  commit: 83f7411c3527a7f3f23d5702f0e02f2a67eb109c
  at: "2026-12-02T12:43:51Z"
---

## Context

The baseline stored generated pages in a SQLite database outside the
repository, partitioned by branch and locale, with immutable snapshots and a
"baseline commit" per partition. That design needed its own branch resolution,
lease protocol, snapshot garbage collection and schema migrations, and the
audit found defects in each; knowledge in a private database also cannot be
reviewed in a pull request or shared by a team without extra tooling
(`docs/adr/0002-files-as-the-knowledge-store.md:5-14`). The record compares
SQLite outside the repo, SQLite inside the repo and one Markdown file per
entry, including measured binary sizes and FTS5 support of four drivers
(`docs/adr/0002-files-as-the-knowledge-store.md:15-32`).

## Decision

Store each entry as one Markdown file per entry (YAML header plus Markdown
body), written only through atomic multi-file publications in `internal/store`;
keep no database. Derived data (search index, freshness) is recomputed per
process, and machine-local state (run records, hook journal) lives in the
per-user state home as small JSON files
(`docs/adr/0002-files-as-the-knowledge-store.md:34-41`). Status: accepted
(2026-12-01) (`docs/adr/0002-files-as-the-knowledge-store.md:3`). Note that
ADR-0008 later moved the
runtime directory from `.repowiki/` to `.rwiki/` and the state home variable
from `REPOWIKI_HOME` to `RWIKI_HOME` while keeping the file-store architecture
unchanged.

## Consequences

Branches, worktrees, rebases and merges need no RepoWiki logic because the
checked-out files are the knowledge of that checkout; teams review knowledge
changes like code and conflicts are text conflicts rejected by validation;
there is no CGO, no migrations and no garbage collection beyond individual
files. `store.Recover` discards uncommitted staging, rolls valid committed
batches forward, and quarantines invalid ones. Every command parses all entry files, and
users who do not want knowledge in version control can use
`rwiki init --private` (`docs/adr/0002-files-as-the-knowledge-store.md:43-55`).

## Is the code still following it?

Yes, on every point the tree can show:

- Entries are files: the store owns `.rwiki/knowledge` and writes only
  through pinned-root publications with a manifest commit point under `.rwiki/.txn/` and
  recovery (`internal/store/store.go:1-19`), and the knowledge package defines
  the YAML-header-plus-body format (`internal/knowledge/entry.go:207-228`).
- No database: `go.mod` requires only `yaml/v3`, `doublestar/v4`, and
  `golang.org/x/sys` (`go.mod:1-10`), and no database driver or embedded
  engine is imported.
- Machine-local state is keyed per work tree in the user home, with the state
  directory derived from the absolute root path
  (`internal/project/project.go:62-68`).
- `init --private` still exists and adds `.rwiki` to the repository's local
  exclude file (`internal/project/config.go:258-294`).
