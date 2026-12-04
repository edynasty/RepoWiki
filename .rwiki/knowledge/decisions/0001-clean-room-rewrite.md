---
schema: 1
id: decisions/0001-clean-room-rewrite
kind: decision
title: 'Decision: 0001-clean-room-rewrite.md'
summary: 'Why RepoWiki was reimplemented from its own requirements instead of refactoring the reverse-engineered baseline: the record''s context, decision and consequences, its accepted status, and what the current tree does and does not let a reader verify about it.'
tags:
  - provenance
  - rewrite
  - audit
  - contracts
sources:
  - path: docs/adr/0001-clean-room-rewrite.md
    lines: 1-33
    hash: ab4a3c1d80e8a539
    anchor: e42b2f2c50dfaee9
  - path: docs/adr/0001-clean-room-rewrite.md
    lines: 5-18
    hash: ab4a3c1d80e8a539
    anchor: 8091336204efd174
  - path: docs/adr/0001-clean-room-rewrite.md
    lines: 20-24
    hash: ab4a3c1d80e8a539
    anchor: ae8e1309ea7b712c
  - path: docs/adr/0001-clean-room-rewrite.md
    lines: "3"
    hash: ab4a3c1d80e8a539
    anchor: 0da5c91cb01136e1
  - path: docs/audit/BASELINE_AUDIT.md
    hash: 00ce513656b6e14d
  - path: docs/adr/0001-clean-room-rewrite.md
    lines: 26-33
    hash: ab4a3c1d80e8a539
    anchor: 2efe22602fcbe6eb
  - path: docs/KNOWLEDGE_MODEL.md
    hash: cf837e9572312dee
  - path: internal/knowledge/entry.go
    lines: 1-5
    hash: edc405c5489ba250
    anchor: ea5e5e104d2ee459
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: docs/audit/PROVENANCE.md
    lines: 25-40
    hash: 42090c442e6537ec
    anchor: a98ff03ec4b989bd
  - path: docs/audit/PROVENANCE.md
    lines: 124-141
    hash: 42090c442e6537ec
    anchor: e87c21c9201331d0
related:
  - overview
  - architecture
  - decisions/0008-rwiki-cli-and-runtime-namespace
basis: documented
managed: true
origin:
  by: agent:release-fix
  commit: 2bb3585c79d18a225c0a868cb1e798017d2ff1e7
  at: "2026-12-04T02:32:47Z"
---

## Context

The record states that the pre-independence implementation (about 8,500 lines
of Go) worked and had tests, but its own documentation said it was
reverse-engineered from a proprietary product: database schema, stage names,
prompt output tags, parameter values, export layout and error codes mirrored
that product. The baseline audit also found P0 defects (symlink escape through
`Grep`, secret files readable by the model, export path traversal, an invalid
tool-call wire format) and P1 consistency defects (non-atomic
snapshot/baseline publication, racy leases, source drift during generation,
branch confusion). Renaming identifiers would have hidden the origin of the
contracts without removing it, and most defects sat in the storage and
orchestration model itself
(`docs/adr/0001-clean-room-rewrite.md:5-18`).

## Decision

Reimplement RepoWiki from its own product requirements, without reusing
baseline code, prompts, schemas or vocabulary, keeping the baseline only as an
archived, read-only reference for the audit
(`docs/adr/0001-clean-room-rewrite.md:20-24`). Status: accepted (2026-12-01)
(`docs/adr/0001-clean-room-rewrite.md:3`).

## Consequences

The record lists three: every data contract (entry format, CLI, error codes,
file layout) is RepoWiki's own and documented in this repository; the audit
findings became design inputs, with their disposition in
`docs/audit/BASELINE_AUDIT.md`; and provenance evidence is
`docs/audit/PROVENANCE.md`, which reports 16 shared lines out of 5,000, all
generic (`docs/adr/0001-clean-room-rewrite.md:26-33`).

## Is the code still following it?

Partly verifiable, partly only attested. The code does present its formats as
its own: the knowledge package documents the entry format as RepoWiki's own
and points at `docs/KNOWLEDGE_MODEL.md`
(`internal/knowledge/entry.go:1-5`), and the build depends on three direct
third-party modules with zero transitive dependencies (`go.mod:1-10`). The
provenance document restates the clean-room rule, lists what was and was not
carried over (`docs/audit/PROVENANCE.md:25-40`), and records the subsequent
`rwiki` runtime namespace separation and `doublestar/v4` MIT audit
(`docs/audit/PROVENANCE.md:124-141`).

What no code can show is the negative claim that no baseline line was reused;
that rests on the record and the provenance audit. Treat this entry as the
recorded intent, not as a property that a reviewer can re-derive from the
source.
