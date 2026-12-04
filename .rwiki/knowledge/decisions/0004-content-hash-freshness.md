---
schema: 1
id: decisions/0004-content-hash-freshness
kind: decision
title: 'Decision: 0004-content-hash-freshness.md'
summary: 'Why freshness is decided from hashed cited content rather than a git baseline: the recorded failure modes, the per-source states and anchor hashing, scope drift, and the code that evaluates it today.'
tags:
  - freshness
  - hashing
  - staleness
  - anchors
  - git
sources:
  - path: docs/adr/0004-content-hash-freshness.md
    lines: 5-12
    hash: 201a110e3b8cc8e1
    anchor: 181657ad920a211e
  - path: docs/adr/0004-content-hash-freshness.md
    lines: 14-23
    hash: 201a110e3b8cc8e1
    anchor: dc8f6c8e09d55ec4
  - path: docs/adr/0004-content-hash-freshness.md
    lines: "3"
    hash: 201a110e3b8cc8e1
    anchor: 0da5c91cb01136e1
  - path: docs/adr/0004-content-hash-freshness.md
    lines: 27-39
    hash: 201a110e3b8cc8e1
    anchor: 9d1f1d9e0c18606f
  - path: docs/adr/0004-content-hash-freshness.md
    lines: 40-41
    hash: 201a110e3b8cc8e1
    anchor: d6c9b83dedad9a46
  - path: internal/evidence/freshness.go
    lines: 17-40
    hash: 02a7b73c9fc28514
    anchor: ffcbb8566e12fa66
  - path: internal/evidence/anchor.go
    lines: 1-15
    hash: b2216e4eff27c0a2
    anchor: 83ed6c15e9e146a2
  - path: internal/knowledge/entry.go
    lines: 200-205
    hash: edc405c5489ba250
    anchor: a3724cf776dde821
  - path: internal/engine/submit.go
    lines: 191-208
    hash: 04100c84c3e6fb72
    anchor: cb881619c3432f33
  - path: internal/knowledge/entry.go
    lines: 163-172
    hash: edc405c5489ba250
    anchor: e3bd1f72584c8885
related:
  - modules/evidence
  - modules/store
  - modules/knowledge
basis: documented
managed: true
origin:
  by: agent:sol
  commit: de680af49eaf5115972fe0ca548f0f99e786f0b7
  at: "2026-12-03T14:20:21Z"
---

## Context

The baseline decided what to regenerate by diffing a stored "baseline commit"
against HEAD plus a work-tree fingerprint. The audit showed the failure modes:
unreachable baselines after a rebase, non-ASCII paths lost in diff parsing,
partial-file hashing, and model output that went stale because sources changed
during generation. A git-diff design also depends on hooks running or on
remembered commits (`docs/adr/0004-content-hash-freshness.md:5-12`).

## Decision

Each file source of an entry records the content hash of the cited file and,
for a line range, an anchor hash of the cited block, normalised for trailing
whitespace and line endings. Freshness is evaluated on every read against the
current files with the states `ok`, `in_place` (file changed, block
unchanged), `moved` (block found elsewhere), `changed` and `missing`. Scope
drift is tracked separately with a membership hash. Git history is used only
to explain changes (`sources --diff`) and to schedule work (hooks), never to
decide freshness (`docs/adr/0004-content-hash-freshness.md:14-23`). Status:
accepted (2026-12-01) (`docs/adr/0004-content-hash-freshness.md:3`).

## Consequences

Freshness is correct across branch switches, rebases, cherry-picks,
uncommitted edits, non-git projects and missed hooks because it depends only
on the bytes on disk; edits elsewhere in a cited file do not make an entry
stale when the cited block is intact, which narrow line ranges exploit:
replaying five public repositories' histories (4,038 checks) anchors reported
44-60% of citations stale after the next change of a cited file, where
whole-file hashing reports 100%, with no false alarms. Renamed files are
reported `missing`, not followed, and freshness says whether the evidence
changed, not whether the entry is complete or correct, so semantic drift
without a cited change is not detected
(`docs/adr/0004-content-hash-freshness.md:27-39`). A generation task re-checks
cited files before publishing and rejects the entry if they changed while it
was being written (`docs/adr/0004-content-hash-freshness.md:40-41`).

## Is the code still following it?

Yes. The evidence package defines exactly the recorded source states and the
three entry states `fresh`, `stale` and `unknown`, the latter meaning no file
source can be checked
(`internal/evidence/freshness.go:17-40`). Anchors are what make the `moved`
and `in_place` states possible: the anchor scan finds a cited block again
after it moved in one pass over the file
(`internal/evidence/anchor.go:1-15`). Scope membership is recorded on the
entry as a file count and hash (`internal/knowledge/entry.go:200-205`).

At publication, externally supplied `ReadHashes` must match the stamped
versions. Direct API generation can also authorize each stamped source
against exact read evidence before publication (`internal/engine/submit.go:191-208`).
RepoWiki computes hashes and anchors instead of trusting model or submitter
values (`internal/knowledge/entry.go:163-172`).
