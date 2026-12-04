# ADR-0005: The engine never runs a model; executors are pluggable

Status: accepted (2026-12-01)

## Context

RepoWiki must work with whatever agent and model a user already has, in CI
without an agent, and without becoming another agent harness.

## Decision

The engine plans work (`repowiki plan`), validates, stamps and publishes
submissions (`repowiki submit`), and evaluates freshness. Writing knowledge
is done by one of three interchangeable producers:

1. **Agent in the loop**: the user's agent, in its own session, reads
   `plan --json`, investigates, and pipes entries to `submit`. No extra
   configuration, credentials or model calls by RepoWiki.
2. **External agent executor** (`--executor agent:<name>`): RepoWiki runs a
   coding agent CLI headless once per task with its read-only or plan mode,
   and rejects the result if the work tree changed.
3. **Embedded model executor** (`--executor model`): a small OpenAI-compatible
   client with four read-only tools, a bounded tool loop, context compaction,
   retries and per-run budgets, for CI and unattended updates.

All three go through the same validation; nothing an executor returns is
trusted.

## Consequences

- Retrieval, freshness, hooks and verification need no model at all.
- Model and agent settings come only from the user configuration, never from
  a repository.
- Headless agent interfaces differ and change; presets are data
  (`internal/generate/executor.go`) and can be overridden per user.
