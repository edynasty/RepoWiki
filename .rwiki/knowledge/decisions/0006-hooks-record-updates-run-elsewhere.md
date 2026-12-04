---
schema: 1
id: decisions/0006-hooks-record-updates-run-elsewhere
kind: decision
title: 'Decision: 0006-hooks-record-updates-run-elsewhere.md'
summary: Why git hooks only journal events and never update knowledge inline, how lazy and auto modes differ, the guard rules for shared or versioned hook directories, and the code that implements them.
tags:
  - git-hooks
  - journal
  - auto-update
  - lazy-mode
  - safety
sources:
  - path: docs/adr/0006-hooks-record-updates-run-elsewhere.md
    lines: 5-10
    hash: e4d4de705dace373
    anchor: c83d1cb81a1dbb75
  - path: docs/adr/0006-hooks-record-updates-run-elsewhere.md
    lines: 12-25
    hash: e4d4de705dace373
    anchor: 28713d5d0c8d5baa
  - path: docs/adr/0006-hooks-record-updates-run-elsewhere.md
    lines: "3"
    hash: e4d4de705dace373
    anchor: 0da5c91cb01136e1
  - path: docs/adr/0006-hooks-record-updates-run-elsewhere.md
    lines: 27-32
    hash: e4d4de705dace373
    anchor: e4134f7ed4eab554
  - path: internal/hooks/hooks.go
    lines: "29"
    hash: c0e79ca8b714eac3
    anchor: d85c6e52713f09a6
  - path: internal/hooks/hooks.go
    lines: 32-37
    hash: c0e79ca8b714eac3
    anchor: 30354871311e9f80
  - path: internal/hooks/hooks.go
    lines: 56-61
    hash: c0e79ca8b714eac3
    anchor: b3d85bece9762df0
  - path: internal/hooks/hooks.go
    lines: 39-42
    hash: c0e79ca8b714eac3
    anchor: e879ddcd918a6754
  - path: internal/hooks/hooks.go
    lines: 343-355
    hash: c0e79ca8b714eac3
    anchor: af28ecb900a0e1cf
  - path: internal/hooks/hooks.go
    lines: 47-54
    hash: c0e79ca8b714eac3
    anchor: 1c876b71e6445e37
  - path: internal/hooks/journal.go
    lines: 32-60
    hash: 3d8265de469fe3b2
    anchor: 26d27e6d9b29e452
related:
  - modules/hooks
  - modules/gitx
basis: documented
managed: true
origin:
  by: agent:antigravity
  commit: a1327381a236f31f66f20fd471d9723d9cede516
  at: "2026-12-02T02:42:49Z"
---

## Context

Updating knowledge needs model calls that take seconds to minutes and may
cost money. Git hooks run synchronously inside commits, merges, checkouts and
rebases, are shared with other tools, and may be committed to the repository
through `core.hooksPath` (`docs/adr/0006-hooks-record-updates-run-elsewhere.md:5-10`).

## Decision

Hooks (`post-commit`, `post-merge`, `post-checkout`, `post-rewrite`) only
append a deduplicated event to a local journal and exit. That is the default,
lazy, mode: `status` and `plan` report pending work and the agent or user
decides when to run `update`. Auto mode is opt-in per clone: after recording,
the hook starts a detached `rwiki update` after a delay so bursts coalesce,
bounded by the user's budgets and one run at a time. RepoWiki's block is
inserted into existing hooks without replacing them, guarded against
recursion, and never fails the git operation; shared or versioned hook
directories require `--force`, and auto mode runs only from the repository's
own hooks directory. Correctness never depends on hooks
(`docs/adr/0006-hooks-record-updates-run-elsewhere.md:12-25`). Status:
accepted (2026-12-01)
(`docs/adr/0006-hooks-record-updates-run-elsewhere.md:3`).

## Consequences

Git operations stay fast and no model quota is used unless auto mode was
enabled with a configured executor; missed hooks (other machines,
`--no-verify`, GUI clients) only delay scheduling, because queries still
report stale entries (`docs/adr/0006-hooks-record-updates-run-elsewhere.md:27-32`).

## Is the code still following it?

Yes:

- The event set is the four post-operation hooks
  (`internal/hooks/hooks.go:29`), and `ModeAuto` is a separate opt-in mode
  next to `ModeLazy` (`internal/hooks/hooks.go:32-37`).
- Auto mode is authorised exclusively by the repository-local git config key
  `rwiki.autoupdate` (`internal/hooks/hooks.go:56-61`), never by committed
  hook text or `.rwiki/config.yaml`.
- Install preserves foreign hook content and wraps RepoWiki's snippet between
  `# >>> rwiki >>>` and `# <<< rwiki <<<` markers guarded by
  `RWIKI_HOOK_ACTIVE`; the rendered block records the change and returns at
  once without blocking git (`internal/hooks/hooks.go:39-42`,
  `internal/hooks/hooks.go:343-355`).
- Shared or versioned hook directories inside the work tree require `--force`,
  and auto mode is refused outside `<common git dir>/hooks`
  (`internal/hooks/hooks.go:47-54`).
- The advisory journal (`events.jsonl`, `updated.json`) lives in the local
  state home, never in the repository, while freshness is always computed from
  source file contents (`internal/hooks/journal.go:32-60`).
