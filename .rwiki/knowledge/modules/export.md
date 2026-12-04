---
schema: 1
id: modules/export
kind: module
title: internal/export — knowledge snapshots for publishing
summary: Writes a point-in-time snapshot of the knowledge base as Markdown pages plus an index, or one JSON file, stamped with each entry's freshness. Read it before changing export layout, the export marker, or the target-directory safety checks.
tags:
  - export
  - publishing
  - markdown
  - json
  - snapshot
scope:
  - internal/export/**
sources:
  - path: internal/export/export.go
    lines: 1-5
    hash: 4457eff518177d45
    anchor: 016d48043f400dc3
  - path: internal/export/root.go
    hash: fbef69db739f7fd8
  - path: internal/cli/commands_doctor.go
    lines: 24-58
    hash: 062f6bbf5438827e
    anchor: 3900e083a73a1a1a
related:
  - modules/engine
  - modules/evidence
basis: source
managed: true
origin:
  by: agent:omp
  commit: 08210ef29aaa6b7323351fae7333a4b62013991a
  at: "2026-12-02T07:21:15Z"
scope_state:
  files: 6
  hash: fd75f75c6978aa81
---

## Responsibility

`internal/export` turns the live knowledge base into derived output for a
static site, a wiki or another tool. Exports are not a second source of truth:
the entry files under `.rwiki/knowledge` stay authoritative, and every export
records the freshness each entry had when it was taken
(`internal/export/export.go:1-5`).

## Inputs and outputs

`Export` writes one `<id>.md` per valid entry plus `index.md`, or one
`knowledge.json` in JSON mode. `Result` lists the files and any invalid
entries. Stale entries can still be exported. Both formats write
`rwiki-export.json` with output names and digests (`internal/export/export.go`).

## Destination and pruning

An explicitly selected target alias is resolved and rejected if it leads
into project state. A non-empty destination without a valid marker
requires `--force`. Directory and file mutations use opened roots; linked
children and non-regular output files are refused. The parent identity is
checked again before file replacement or removal. Atomicity is per file
(`internal/export/export.go`, `internal/export/root.go`).

Pruning considers only obsolete recognized output paths whose regular file
still matches the previous marker's size and digest. Legacy name-only
markers do not authorize deletion. Digests are not authentication; use a
destination that is not shared with untrusted writers (`internal/export/root.go`).

## CLI and page rendering

`rwiki export --to DIR` resolves a relative target against the invocation
directory and reports a non-empty, unrecognized destination as `conflict`
(`internal/cli/commands_doctor.go:24-58`). Markdown output retains the YAML
front matter and adds a freshness note; the index groups by kind and ID
(`internal/export/export.go`).
