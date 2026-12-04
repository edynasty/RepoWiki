---
schema: 1
id: decisions/0010-universal-ignore-policy-engine
kind: decision
title: 'Decision: 0010-universal-ignore-policy-engine.md'
summary: Pure-Go Universal Ignore Policy Engine backed by doublestar/v4 with 10-tier precedence, non-overridable security hard limits, Git tracking semantics, citation invalidation, and explain-path diagnostics.
tags:
  - ignore
  - security
  - gitignore
  - doublestar
  - explain-path
sources:
  - path: docs/adr/0010-universal-ignore-policy-engine.md
    lines: 5-18
    hash: 9a4d134976e4c325
    anchor: f6c5f436e2534e40
  - path: docs/adr/0010-universal-ignore-policy-engine.md
    lines: 20-84
    hash: 9a4d134976e4c325
    anchor: ce8c721073f894b5
  - path: docs/adr/0010-universal-ignore-policy-engine.md
    lines: "3"
    hash: 9a4d134976e4c325
    anchor: 0da2511cb00e3522
  - path: docs/adr/0010-universal-ignore-policy-engine.md
    lines: 86-96
    hash: 9a4d134976e4c325
    anchor: bdd8bc87d7ea35d3
  - path: internal/fsx/ignore.go
    lines: 13-65
    hash: 5a0bf3eec342229c
    anchor: db7ed0c50ad3fb54
  - path: internal/fsx/root.go
    lines: 51-73
    hash: cc182796dd466194
    anchor: ede1b1540621193c
  - path: internal/evidence/freshness.go
    lines: 68-78
    hash: 7ebbae774c8c92a1
    anchor: a76852b63adc3bd4
  - path: internal/evidence/freshness.go
    lines: 132-158
    hash: 7ebbae774c8c92a1
    anchor: 0a8f6b74d4e7c8c9
related:
  - modules/fsx
  - modules/evidence
  - modules/project
  - decisions/0007-pure-go-minimal-dependencies
basis: documented
managed: true
origin:
  by: agent:omp
  commit: 08210ef29aaa6b7323351fae7333a4b62013991a
  at: "2026-12-02T07:21:15Z"
---

## Context

The earlier glob helper combined with `git ls-files` could not faithfully
handle nested `.gitignore`, Git global/local excludes, `.ignore`, `.rgignore`,
`.repowikiignore`, `.rwikiignore`, or opt-in tool ignore files across Git and
non-Git repositories, conflated Git tracking with RepoWiki knowledge exclusion,
and marked newly excluded citations `unknown` instead of `stale`
(`docs/adr/0010-universal-ignore-policy-engine.md:5-18`).

## Decision

Implement a pure-Go Universal Ignore Policy Engine in `internal/fsx` using
`github.com/bmatcuk/doublestar/v4` (MIT, zero transitive dependencies, no `rg`
binary required) with two-phase evaluation: non-overridable Phase 1 security
hard limits (`outside`, `symlink`, `internal`, `secret`) followed by 10
ordered ignore tiers (`generated` → `git_global` → `git_local` → `gitignore` →
`ignore_file` → `dot_ignore` → `rgignore` → `repowikiignore` → `rwikiignore` →
`configured`). Git-layer tiers skip Git-tracked files, while RepoWiki/tool
tiers apply to tracked and untracked files alike. All scanning, reading,
search, verification, and generation share this single policy; newly excluded
citations become `stale` (and fail `verify`); external CLI prompts label
exclusion summaries as guidance only (never an OS sandbox); and
`rwiki explain-path` diagnoses every path decision
(`docs/adr/0010-universal-ignore-policy-engine.md:20-84`). Status: accepted
(2026-12-02) (`docs/adr/0010-universal-ignore-policy-engine.md:3`).

## Consequences

Projects get zero-config compatibility with Git and ripgrep ignore files,
opt-in loading of `.cursorignore` / `.aiderignore` / etc. via
`.rwiki/config.yaml`, conservative directory pruning preserving `!` negations,
and inspectable exclusion diagnostics across macOS, Linux, Windows, Monorepos,
and Git worktrees (`docs/adr/0010-universal-ignore-policy-engine.md:86-96`).

## Is the code still following it?

Yes:

- `internal/fsx/ignore.go` implements the 10 `IgnoreTier` levels with
  `github.com/bmatcuk/doublestar/v4` and distinguishes Git-only tiers via
  `isGitOnlyTier()` (`internal/fsx/ignore.go:13-65`).
- `internal/fsx/root.go` automatically loads the ignore policy on `Open` and
  exposes `Root.Explain` (`internal/fsx/root.go:51-73`).
- `internal/evidence/freshness.go` classifies `SourceExcluded` as `Stale` and
  includes it in `StaleSources()` (`internal/evidence/freshness.go:68-78`,
  `internal/evidence/freshness.go:132-158`).
