---
schema: 1
id: knowledge-engine/freshness-and-evidence
kind: module
title: Evidence Stamping & Freshness Detection
summary: Pins each knowledge entry's evidence to the working tree via content hashes and block anchors; re-cite it before changing how entries are stamped, checked for staleness, or edited and resubmitted.
tags:
  - evidence
  - freshness
  - anchor
  - hash
  - scope
  - drift
  - verify
  - citation
scope:
  - /internal/evidence/
sources:
  - path: internal/evidence/anchor.go
    lines: 1-3
    hash: b2216e4eff27c0a2
    anchor: 7098d408cb8f3aa7
  - path: internal/evidence/anchor.go
    lines: 19-21
    hash: b2216e4eff27c0a2
    anchor: faf80634380311be
  - path: internal/evidence/anchor.go
    lines: 23-30
    hash: b2216e4eff27c0a2
    anchor: 53832a9d5ec1d8b4
  - path: internal/evidence/anchor.go
    lines: 53-59
    hash: b2216e4eff27c0a2
    anchor: c449de6b8365ba66
  - path: internal/evidence/anchor.go
    lines: 63-69
    hash: b2216e4eff27c0a2
    anchor: f7f13c5ca20b30f1
  - path: internal/evidence/anchor.go
    lines: "61"
    hash: b2216e4eff27c0a2
    anchor: 1efef3381ef8c40d
  - path: internal/evidence/anchor.go
    lines: 71-99
    hash: b2216e4eff27c0a2
    anchor: aada33d3f311696d
  - path: internal/evidence/freshness.go
    lines: 82-90
    hash: 02a7b73c9fc28514
    anchor: f1a642beca876b01
  - path: internal/evidence/freshness.go
    lines: 80-81
    hash: 02a7b73c9fc28514
    anchor: ebd22e76ab110e87
  - path: internal/evidence/freshness.go
    lines: 99-122
    hash: 02a7b73c9fc28514
    anchor: b7c439cf8245c118
  - path: internal/evidence/freshness.go
    lines: 139-164
    hash: 02a7b73c9fc28514
    anchor: 7622f9c2c1b762da
  - path: internal/evidence/freshness.go
    lines: 166-209
    hash: 02a7b73c9fc28514
    anchor: bcc53afb3330b1eb
  - path: internal/evidence/freshness.go
    lines: 191-206
    hash: 02a7b73c9fc28514
    anchor: 6fb27eec35bc7b7b
  - path: internal/evidence/freshness.go
    lines: 169-179
    hash: 02a7b73c9fc28514
    anchor: aae76db049dc2a71
  - path: internal/evidence/freshness.go
    lines: 182-184
    hash: 02a7b73c9fc28514
    anchor: 47b657f2c955b7a8
  - path: internal/evidence/freshness.go
    lines: 17-30
    hash: 02a7b73c9fc28514
    anchor: f209a01fb6f0bb3e
  - path: internal/evidence/freshness.go
    lines: 157-159
    hash: 02a7b73c9fc28514
    anchor: 936d0de1756c44b4
  - path: internal/evidence/freshness.go
    lines: 68-78
    hash: 02a7b73c9fc28514
    anchor: a76852b63adc3bd4
  - path: internal/evidence/evidence_test.go
    lines: 144-182
    hash: 5a50e2afb7b413d1
    anchor: 8f5b1a88aa84f7c2
  - path: internal/evidence/evidence_test.go
    lines: 58-103
    hash: 5a50e2afb7b413d1
    anchor: 45df479ccb1dfca2
  - path: internal/evidence/evidence_test.go
    lines: 99-102
    hash: 5a50e2afb7b413d1
    anchor: 62c227434363b3eb
  - path: internal/evidence/freshness.go
    lines: 219-243
    hash: 02a7b73c9fc28514
    anchor: 6153947431f9266f
  - path: internal/evidence/freshness.go
    lines: 245-254
    hash: 02a7b73c9fc28514
    anchor: 2fc656fde0c90c77
  - path: internal/evidence/freshness.go
    lines: 53-59
    hash: 02a7b73c9fc28514
    anchor: c03694df74a203e6
  - path: internal/evidence/freshness.go
    lines: 256-310
    hash: 02a7b73c9fc28514
    anchor: bbf87a3f29227ba6
  - path: internal/evidence/freshness.go
    lines: 404-467
    hash: 02a7b73c9fc28514
    anchor: e56f580a7859fd33
  - path: internal/evidence/freshness.go
    lines: 290-308
    hash: 02a7b73c9fc28514
    anchor: 6d02fabd31c7b56b
  - path: internal/evidence/freshness.go
    lines: 312-397
    hash: 02a7b73c9fc28514
    anchor: 41cac162413c687c
  - path: internal/evidence/freshness.go
    lines: 312-325
    hash: 02a7b73c9fc28514
    anchor: 406ae00399137375
  - path: internal/evidence/freshness.go
    lines: 469-511
    hash: 02a7b73c9fc28514
    anchor: e58cc0853a97ba14
  - path: internal/evidence/freshness.go
    lines: 478-501
    hash: 02a7b73c9fc28514
    anchor: d833cd4eec7b4f17
  - path: internal/evidence/freshness.go
    lines: 469-474
    hash: 02a7b73c9fc28514
    anchor: 0abcfc372ff4d223
  - path: internal/evidence/evidence_test.go
    lines: 105-122
    hash: 5a50e2afb7b413d1
    anchor: 7627f019ad8bb527
  - path: internal/evidence/evidence_test.go
    lines: 184-204
    hash: 5a50e2afb7b413d1
    anchor: a9a57a36d03f1f5d
  - path: internal/evidence/freshness.go
    lines: 290-301
    hash: 02a7b73c9fc28514
    anchor: 4b9dd14988fa0187
related:
  - knowledge-engine
  - storage-and-safety
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:03:35Z"
scope_state:
  files: 4
  hash: d1eacedfb37fb8a3
---

## Responsibility

The `evidence` package computes and checks the source versions that knowledge entries rest on. Because freshness is decided per source by content hashes (not git state), it works without git hooks, across branches, and for uncommitted edits, as the package doc states (`internal/evidence/anchor.go:1-3`). The module pins evidence when an entry is submitted (`Checker.Stamp`), evaluates it against the current tree (`Checker.Check`), validates integrity for verify (`Checker.Resolve`), and produces the author-facing editable form (`Editable`).

## Anchors: finding cited blocks after they move

`internal/evidence/anchor.go` turns a cited line range into an identity that survives relocation. Each line is normalised with `normLine` (trailing spaces, tabs and CR dropped, so whitespace-only edits don't count, `internal/evidence/anchor.go:19-21`), hashed with FNV-1a (`lineHash`, `internal/evidence/anchor.go:23-30`), and a block's lines are combined by a polynomial rolling hash `h = h*rollBase + x` with `rollBase = 1000003` (`blockHash`, `internal/evidence/anchor.go:53-59`). `fileLines.anchor` computes the anchor for 1-based inclusive lines `[from, to]` (`internal/evidence/anchor.go:63-69`); `formatAnchor` renders it as 16 hex digits (`internal/evidence/anchor.go:61-61`).

`fileLines.locate` recovers a moved block in a single pass: it precomputes `rollBase^(n-1)`, slides the rolling hash across the file, matches against the recorded anchor plus the recorded length, and keeps the occurrence nearest the recorded start line (`internal/evidence/anchor.go:71-99`). This is what makes a block that was moved or had lines added elsewhere report *moved* (fresh) rather than *changed* (stale).

## Checker: per-source states

`Checker` (`internal/evidence/freshness.go:82-90`) holds an `fsx.Root`, an optional `Inventory` function for scope checks, and caches file reads for its lifetime — one per command (`internal/evidence/freshness.go:80-81`). `file` reads via `Root.ReadFile`, records the whole-file SHA via `fsx.HashBytes`, and only keeps normalised text for files under `maxLineBytes` (8 MiB) that pass `fsx.IsText` (`internal/evidence/freshness.go:99-122`).

`Checker.Check` (`internal/evidence/freshness.go:139-164`) walks the entry's sources, classifying each through `checkSource` (`internal/evidence/freshness.go:166-209`):

- **ok** — recorded hash equals current hash;
- **in_place** — hash differs but the recorded anchor still matches the recorded lines (the file changed elsewhere);
- **moved** — anchor differs at the recorded lines but `locate` finds the same block of the same length elsewhere; `Current` carries the new lines (`internal/evidence/freshness.go:191-206`);
- **changed / missing** — unrelocatable content change, or the file is gone/unreadable;
- **excluded** — the file now fails with `fsx.ErrExcluded`/`fsx.ErrOutside` (ignore or security policy), so a newly ignored citation is *stale*, not unknown (`internal/evidence/freshness.go:169-179`);
- **unhashed** — no recorded hash to compare, which counts as "unknown" for the overall state (`internal/evidence/freshness.go:182-184`).

Overall `Freshness.State` is `Fresh`, `Stale`, or `Unknown` (`internal/evidence/freshness.go:17-30`): `moved` and `in_place` keep the entry `Fresh`; `changed`/`missing`/`excluded` force `Stale`; and if no file source was actually checkable (no sources, or some unhashed), the state degrades to `Unknown` (`internal/evidence/freshness.go:157-159`). `Freshness.StaleSources` lists the refs in changed/missing/excluded state — exactly the rule that ties ignore-rule changes to staleness: when an ignore rule newly excludes a cited file, `SourceExcluded` makes the entry `Stale` and `StaleSources` returns that ref (`internal/evidence/freshness.go:68-78`; covered by the excluded-with-hash and unhashed cases in `internal/evidence/evidence_test.go:144-182`).

The test ladder `TestFreshnessStates` (`internal/evidence/evidence_test.go:58-103`) verifies the whole transition chain in an uncommitted tree: append a line → `in_place`, prepend lines → `moved`, change a cited line → `changed`/`Stale`, delete the file → `missing`, and finally that `StaleSources` returns exactly one ref for the missing source, formatted as its path with the recorded line range (`internal/evidence/evidence_test.go:99-102`).

## Scope drift without staleness

`ScopeState` snapshots the files matching the entry's scope globs as a count plus a truncated SHA-256 over the sorted member list (`ScopeMembers`, `internal/evidence/freshness.go:219-243`). `drift` compares the recorded snapshot with the current one; when the set changed it fills `Freshness.Drift` with `FilesBefore`/`FilesNow` (`internal/evidence/freshness.go:245-254`). `Drift` deliberately does **not** mark the entry stale — cited evidence decides staleness; drift only signals the entry may no longer cover its area (`internal/evidence/freshness.go:53-59`).

## Stamp: pinning at submit time

`Checker.Stamp` (`internal/evidence/freshness.go:256-310`) first calls `mergeCitations` to fold resolvable body citations into `e.Sources` (deduped by path+lines; explicit citations that don't resolve are errors, bare spans that don't resolve are prose; a bare mention of a file that also has a ranged citation is skipped, `internal/evidence/freshness.go:404-467`). It then writes `Hash` for every path source and an `Anchor` for ranged text sources, reporting `knowledge.Issue`s for excluded files, missing files, non-text files cited with lines, and out-of-range lines — leaving those sources unpinned rather than guessing. Finally it records `e.ScopeState` and warns when a scope matches no files (`internal/evidence/freshness.go:290-308`).

## Resolve: integrity-only verify

`Checker.Resolve` (`internal/evidence/freshness.go:312-397`) validates without rewriting, for the verify path. It reports only integrity problems: a source now excluded by policy; a never-resolved source (no recorded hash) whose line range can't be used; and a body citation that resolves to a file but was never recorded (warning, "resubmit the entry to track it"). Evidence that resolved once (has a hash) and later changed, moved, or disappeared is *staleness*, not an error — `Check` reports it and `--strict` decides whether that fails (`internal/evidence/freshness.go:312-325`).

## Editable: the form that flows back through submit

`Editable` (`internal/evidence/freshness.go:469-511`) returns the entry as its author writes it: it clears `Origin` and `ScopeState`, strips `Hash`/`Anchor` from every source, and drops header sources that merely repeat a body citation (ranged sources, explicit links, and unambiguous bare spans are the "cited" set, `internal/evidence/freshness.go:478-501`). Since `Stamp` folds body citations back in, editing the body is editing the evidence: a citation removed or re-ranged in the body cannot survive as a stale header source (`internal/evidence/freshness.go:469-474`).

## Data flow

```mermaid
flowchart LR
  A[knowledge.Entry] -->|Stamp: mergeCitations| B[Checker file cache: fsx.HashBytes + anchor.go]
  B --> C[Sources with Hash/Anchor + ScopeState]
  C -->|Check| D{ok / in_place / moved / changed / missing / excluded / unhashed}
  D --> E[Freshness: State + StaleSources + Drift]
  A -->|Resolve| F[issues: policy + unresolved only]
  E -->|Editable| G[author form, resubmit -> Stamp]
```

## Pitfalls

- Whitespace-only changes are *in_place*, not changes, because of `normLine`; a test locks this in (`internal/evidence/evidence_test.go:105-122`).
- A source recorded by an older version without an anchor cannot be relocated after a change, so it counts as `changed`/`Stale` (`internal/evidence/evidence_test.go:184-204`).
- Files over `maxLineBytes` or binary files are still hashed but have no text: ranged citations on them fail to anchor and are reported, not silently accepted (`internal/evidence/freshness.go:99-122`, `internal/evidence/freshness.go:290-301`).
- The Checker's cache is per-instance; reusing one across commands or mutating the tree mid-run gives stale reads (`internal/evidence/freshness.go:80-81`).
