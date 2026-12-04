# ADR-0001: Clean-room rewrite instead of refactoring the baseline

Status: accepted (2026-12-01)

## Context

The pre-independence implementation (about 8,500 lines of Go) worked and had
tests, but its own documentation stated it was reverse-engineered from a
proprietary product: its database schema, stage names, prompt output tags,
parameter values, export layout and error codes mirrored that product. The
baseline audit also found P0 defects (symlink escape through `Grep`, secret
files readable by the model, export path traversal, an invalid tool-call wire
format) and P1 consistency defects (non-atomic snapshot/baseline publication,
racy leases, source drift during generation, branch confusion).

Renaming identifiers would have hidden the origin of the contracts without
removing it, and most defects sat in the storage and orchestration model
itself.

## Decision

Reimplement RepoWiki from its own product requirements, without reusing
baseline code, prompts, schemas or vocabulary. Keep the baseline only as an
archived, read-only reference for the audit.

## Consequences

- Every data contract (entry format, CLI, error codes, file layout) is
  RepoWiki's own and documented in this repository.
- The audit findings became design inputs; their disposition is recorded in
  [docs/audit/BASELINE_AUDIT.md](../audit/BASELINE_AUDIT.md).
- Provenance evidence: [docs/audit/PROVENANCE.md](../audit/PROVENANCE.md)
  (16 shared lines out of 5,000, all generic).
