# ADR-0006: Git hooks record changes; updates run outside git operations

Status: accepted (2026-12-01)

## Context

Updating knowledge needs model calls that take seconds to minutes and may
cost money. Git hooks run synchronously inside commits, merges, checkouts
and rebases, are shared with other tools, and may be committed to the
repository through `core.hooksPath`.

## Decision

- Hooks (`post-commit`, `post-merge`, `post-checkout`, `post-rewrite`) only
  append a deduplicated event to a local journal and exit. This is the
  default, **lazy**, mode: `repowiki status` and `plan` report pending work;
  the agent or user decides when to run `update`.
- **Auto** mode is opt-in per clone: after recording, the hook starts a
  detached `repowiki update` after a delay so that bursts of events coalesce,
  bounded by the user's budgets; one run at a time.
- RepoWiki's block is inserted into existing hooks without replacing them,
  is guarded against recursion, and never fails the git operation. Shared or
  versioned hook directories require `--force`, and auto mode is refused
  there.
- Correctness never depends on hooks ([ADR-0004](0004-content-hash-freshness.md)).

## Consequences

- Git operations stay fast; no model quota is used unless the user enabled
  auto mode and configured an executor.
- Missed hooks (other machines, `--no-verify`, GUI clients) only delay
  scheduling; queries still report stale entries.
