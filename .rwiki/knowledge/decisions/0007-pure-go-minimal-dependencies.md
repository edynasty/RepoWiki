---
schema: 1
id: decisions/0007-pure-go-minimal-dependencies
kind: decision
title: 'Decision: 0007-pure-go-minimal-dependencies.md'
summary: Why RepoWiki is pure Go with CGO disabled and only three direct third-party modules (zero transitive deps), what that rules out, and the manifest and file-access code that uphold it.
tags:
  - go
  - dependencies
  - cgo
  - portability
  - confinement
sources:
  - path: docs/adr/0007-pure-go-minimal-dependencies.md
    lines: 1-30
    hash: 54339031b3dd4084
    anchor: e82cde93c15c8ded
  - path: docs/adr/0007-pure-go-minimal-dependencies.md
    lines: 5-9
    hash: 54339031b3dd4084
    anchor: 0a5d6964c91359fb
  - path: docs/adr/0007-pure-go-minimal-dependencies.md
    lines: 11-22
    hash: 54339031b3dd4084
    anchor: 4d01306e16aa1535
  - path: docs/adr/0007-pure-go-minimal-dependencies.md
    lines: "3"
    hash: 54339031b3dd4084
    anchor: aa674997a80d520b
  - path: docs/adr/0007-pure-go-minimal-dependencies.md
    lines: 24-30
    hash: 54339031b3dd4084
    anchor: 4bd58f7599e5b2c7
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: docs/adr/0002-files-as-the-knowledge-store.md
    lines: 34-41
    hash: 83e50fa79f82f903
    anchor: 013d2ad894d646e7
  - path: docs/adr/0003-in-memory-bm25f-no-embeddings.md
    lines: 15-20
    hash: a37015bc2b980f94
    anchor: b2717d35778620fd
  - path: internal/fsx/root.go
    lines: 51-73
    hash: cc182796dd466194
    anchor: ede1b1540621193c
  - path: docs/ARCHITECTURE.md
    lines: 50-56
    hash: b449b8cc88855b15
    anchor: 39e5d8fc8897c63a
  - path: .goreleaser.yaml
    lines: 5-17
    hash: 1688e2e825d784ed
    anchor: 6b061240f01c3bcb
  - path: .github/workflows/ci.yml
    lines: 66-78
    hash: 68017ebdcdd2523d
    anchor: 991fd559841c5bc2
related:
  - overview
  - decisions/0002-files-as-the-knowledge-store
  - decisions/0003-in-memory-bm25f-no-embeddings
  - decisions/0010-universal-ignore-policy-engine
basis: documented
managed: true
origin:
  by: agent:antigravity
  commit: 63f3a0abf926004a8c8204c89a664daf176a6fb9
  at: "2026-12-02T06:14:15Z"
---

## Context

RepoWiki is installed globally and invoked by agents on macOS, Linux and
Windows. A runtime (Node.js, Python, Docker), a daemon or a C toolchain would
raise the cost of adoption and of each invocation
(`docs/adr/0007-pure-go-minimal-dependencies.md:5-9`).

## Decision

Implement RepoWiki in Go with `CGO_ENABLED=0` and only three direct
third-party modules (zero transitive dependencies): `go.yaml.in/yaml/v3` for
entry headers and configuration, `github.com/bmatcuk/doublestar/v4` (MIT) for
complete glob / `**` matching in the Universal Ignore Policy Engine without
requiring an external `rg` binary, and `golang.org/x/sys` (BSD-3-Clause,
linked on Windows only). File confinement uses the standard library's
`os.Root`. No MCP server, no daemon, no database
(`docs/adr/0007-pure-go-minimal-dependencies.md:11-22`). Status: accepted
(2026-12-01; amended 2026-12-02)
(`docs/adr/0007-pure-go-minimal-dependencies.md:3`).

## Consequences

One static binary per platform, `go install` works, and cross-compilation is a
matrix of environment variables. Features that would need heavy dependencies
(embeddings, tree-sitter parsing, SQLite) remain out of scope until an
experiment shows they are needed
(`docs/adr/0007-pure-go-minimal-dependencies.md:24-30`).

## Is the code still following it?

Yes:

- `go.mod` requires exactly `go.yaml.in/yaml/v3`, `golang.org/x/sys`, and
  `github.com/bmatcuk/doublestar/v4` with zero indirect dependencies
  (`go.mod:1-10`). The two ADRs deferring SQLite and embeddings are still
  honoured (`docs/adr/0002-files-as-the-knowledge-store.md:34-41`,
  `docs/adr/0003-in-memory-bm25f-no-embeddings.md:15-20`).
- Confinement uses `os.Root`: `fsx.Open` opens the project directory via
  `os.OpenRoot` and loads the Universal Ignore Policy Engine over it
  (`internal/fsx/root.go:51-73`).
- `docs/ARCHITECTURE.md` enforces the same local-first, zero-telemetry,
  three-dependency architecture (`docs/ARCHITECTURE.md:50-56`).
- `CGO_ENABLED=0` is configured in `.goreleaser.yaml:5-17` and
  `.github/workflows/ci.yml:66-78`.
