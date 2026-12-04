---
schema: 1
id: decisions/0005-executors-decoupled-from-the-engine
kind: decision
title: 'Decision: 0005-executors-decoupled-from-the-engine.md'
summary: Why the engine plans, validates, stamps and publishes but never runs a model, the three interchangeable producers and their shared validation, and where the current code keeps that boundary.
tags:
  - executors
  - model
  - agents
  - engine
  - boundaries
sources:
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: 5-8
    hash: 4a1f804037497dd7
    anchor: af89d8f189d7e168
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: 10-24
    hash: 4a1f804037497dd7
    anchor: 5aaf42397c8da506
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: "3"
    hash: 4a1f804037497dd7
    anchor: 0da5c91cb01136e1
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: 26-34
    hash: 4a1f804037497dd7
    anchor: c7faa6bd7edb0bec
  - path: internal/engine/engine.go
    lines: 1-23
    hash: bbbf80f0b2b9231b
    anchor: 53e97982cfad4421
  - path: internal/generate/run.go
    lines: 850-921
    hash: 8e8fda336e25dd41
    anchor: 1f71a126be221607
  - path: internal/generate/run.go
    lines: 768-841
    hash: 8e8fda336e25dd41
    anchor: b364ffc7e2bacd96
  - path: internal/generate/tools.go
    lines: 833-844
    hash: 4f9592052c43043a
    anchor: 11e7a95baa278017
  - path: internal/generate/executor.go
    lines: 522-766
    hash: 33e70a78709c947f
    anchor: 7b57da26dd5954e8
  - path: internal/generate/run.go
    lines: 898-921
    hash: 8e8fda336e25dd41
    anchor: a1be5a050e361588
related:
  - modules/llm
  - modules/generate
  - decisions/0009-unified-executor-profiles
basis: documented
managed: true
origin:
  by: agent:sol
  commit: de680af49eaf5115972fe0ca548f0f99e786f0b7
  at: "2026-12-03T14:20:21Z"
---

## Context

RepoWiki must work with whatever agent and model a user already has, in CI
without an agent, and without becoming another agent harness
(`docs/adr/0005-executors-decoupled-from-the-engine.md:5-8`).

## Decision

The engine plans work (`rwiki plan`), validates, stamps and publishes
submissions (`rwiki submit`), and evaluates freshness. Writing knowledge is
done by one of three interchangeable producers: an agent in the loop (the
user's own session reading `plan --json` and submitting entries); an external
agent executor run headless once per task and rejected if the work tree
changed; or the Direct API model executor. All three go through the same
validation, stamping, citation checking and atomic publication. The engine
package never imports an LLM client or spawns an agent
(`docs/adr/0005-executors-decoupled-from-the-engine.md:10-24`). Status:
accepted (2026-12-01) (`docs/adr/0005-executors-decoupled-from-the-engine.md:3`).
ADR-0009 and the cache-aware execution architecture build on this boundary
without moving any model or scheduler logic into `internal/engine`.

## Consequences

Any coding agent works on day one with no model configuration; users with
subscriptions run their existing CLI without a second API key; CI can run
`verify`, `plan` and `status` with zero credentials; and model quirks stay in
the small executor packages (`docs/adr/0005-executors-decoupled-from-the-engine.md:26-34`).

## Is the code still following it?

Yes:

- `internal/engine` does not import `internal/llm`, `internal/generate`, or
  `internal/observe` (`internal/engine/engine.go:1-23`).
- `internal/generate` wraps the producer paths behind one `Executor` interface
  (`ModelExecutor` for Direct API and `AgentExecutor` for headless CLIs) and
  sends each parsed draft through `engine.Submit` with per-task `IfMatch`.
  Direct API uses an authorization check on stamped sources; the external
  CLI uses initial file snapshots (`internal/generate/run.go:850-921`).
- Direct API requires current reply-context coverage for new claims, or
  verified inheritance for unchanged cited content. A whole-file source needs
  complete coverage; search output is not source-read evidence
  (`internal/generate/run.go:768-841`, `internal/generate/tools.go:833-844`).
- External agent presets run read-only, disable project rules/skills/context
  where supported, inherit user auth without reading or copying credentials,
  strip `RWIKI_LLM_*`, `REPOWIKI_LLM_*`, and configured API key vars from the
  subprocess environment, cap argv prompts at 32 KiB, parse bounded streaming
  output, and reject worktree changes except the run's own verified sibling
  publications (`internal/generate/executor.go:522-766`, `internal/generate/run.go:898-921`).
