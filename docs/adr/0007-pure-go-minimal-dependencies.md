# ADR-0007: Pure Go, CGO-free, minimal dependencies

Status: accepted (2026-12-01; amended 2026-12-02)

## Context

RepoWiki is installed globally and invoked by agents on macOS, Linux and
Windows. A runtime (Node.js, Python, Docker), a daemon or a C toolchain would
raise the cost of adoption and of each invocation.

## Decision

Implement RepoWiki in Go with `CGO_ENABLED=0` and only three direct third-party
modules (zero transitive dependencies):
- `go.yaml.in/yaml/v3` (entry headers and configuration; MIT / Apache-2.0)
- `github.com/bmatcuk/doublestar/v4` (complete glob / `**` pattern matching for
  the Universal Ignore Policy Engine without requiring an external `rg` binary;
  MIT; see [ADR-0010](0010-universal-ignore-policy-engine.md))
- `golang.org/x/sys` (Windows file locking; BSD-3-Clause, linked only on Windows)

File confinement uses the standard library's `os.Root`. No MCP server, no
daemon, no database.

## Consequences

- One static binary per platform; `go install` works; cross-compilation is a
  matrix of environment variables.
- Features that would need heavy dependencies (embeddings, tree-sitter
  parsing, SQLite) are out of scope until an experiment shows they are needed
  ([ADR-0002](0002-files-as-the-knowledge-store.md), [ADR-0003](0003-in-memory-bm25f-no-embeddings.md)).
