# ADR-0004: Freshness from cited content, not from a git baseline

Status: accepted (2026-12-01)

## Context

The baseline decided what to regenerate by diffing a stored "baseline
commit" against `HEAD` plus a work-tree fingerprint. The audit showed the
failure modes: unreachable baselines after a rebase, non-ASCII paths lost in
diff parsing, partial-file hashing, and model output that went stale because
sources changed during generation. A git-diff design also depends on hooks
running or on remembered commits.

## Decision

Each file source of an entry records the content hash of the cited file and,
for a line range, an anchor hash of the cited block (normalised for
trailing whitespace and line endings). Freshness is evaluated on every read
against the current files: `ok`, `in_place` (file changed, block unchanged),
`moved` (block found elsewhere), `changed`, `missing`. Scope drift
(files added to or removed from an entry's scope) is tracked separately with
a membership hash. Git history is used only to explain changes
(`sources --diff`) and to schedule work (hooks), never to decide freshness.

## Consequences

- Correct across branch switches, rebases, cherry-picks, uncommitted edits,
  non-git projects and missed hooks, because it only depends on the bytes on
  disk.
- Edits elsewhere in a cited file do not make an entry stale when the cited
  block is intact; citing narrow line ranges reduces false staleness.
  Replaying five public repositories' histories (4,038 checks, BENCHMARKS
  §5): after the next change of a cited file, anchors reported 44-60% of
  citations stale (only ones git shows as touched or whose file was
  deleted or renamed) where whole-file hashing reports 100%, with no false
  alarms.
- Renamed files are reported `missing`, not followed.
- Freshness says whether the evidence changed, not whether the entry is
  complete or correct; semantic drift without a cited change is not detected.
- A generation task re-checks cited files before publishing and rejects the
  entry if they changed while it was being written.
