---
schema: 1
id: architecture
kind: architecture
title: Architecture
summary: Layered pure-Go architecture of RepoWiki (rwiki CLI), data flow across retrieval, ignore policy, publication, unified executor profiles, cache-aware execution, runtime observability, package dependency direction, and cross-cutting security invariants.
tags:
  - architecture
  - data-flow
  - boundaries
  - executors
  - cache
  - observability
  - security
sources:
  - path: cmd/rwiki/main.go
    lines: 10-12
    hash: 644d79d79743438d
    anchor: a7df2ecbef5cc842
  - path: internal/cli/cli.go
    lines: 84-135
    hash: 9b638dab210ffc8b
    anchor: 60a116c17c46260b
  - path: internal/cli/cli.go
    lines: 56-84
    hash: 9b638dab210ffc8b
    anchor: 173c5c4daf262f66
  - path: internal/cli/cli.go
    lines: 164-209
    hash: 9b638dab210ffc8b
    anchor: e347e534f0c60b4a
  - path: internal/project/project.go
    lines: 154-216
    hash: 3951a0e2346feef1
    anchor: 1ac1b2416d3e6fca
  - path: internal/project/project.go
    lines: 84-152
    hash: 3951a0e2346feef1
    anchor: 2ee033a2650ae43a
  - path: internal/fsx/root.go
    lines: 51-73
    hash: 147e4a3d2a8adf99
    anchor: 1d198ad866b0d659
  - path: internal/evidence/freshness.go
    lines: 132-158
    hash: 02a7b73c9fc28514
    anchor: 05a4eeeaf04eb48e
  - path: internal/engine/retrieve.go
    lines: 396-480
    hash: 47384876380bc8c1
    anchor: 819f1716a763a00b
  - path: internal/engine/submit.go
    lines: 63-118
    hash: 04100c84c3e6fb72
    anchor: 8ab4368ffe42bb47
  - path: internal/store/store.go
    lines: 588-805
    hash: d033529e18f0cc62
    anchor: de77301f1b831bb6
  - path: internal/fsx/ignore.go
    lines: 21-69
    hash: 8350b835e97a07b7
    anchor: 32e8abef151ed90d
  - path: internal/fsx/policy.go
    lines: 75-135
    hash: 9b2c1ad43a228ecf
    anchor: fe0dc8bb29deda0a
  - path: internal/fsx/root.go
    lines: 141-196
    hash: 147e4a3d2a8adf99
    anchor: bd7a53396b20ed98
  - path: internal/plan/plan.go
    lines: 79-168
    hash: 48c98a3a40a8e8f9
    anchor: dd0324f8c1c349b3
  - path: internal/generate/scheduler.go
    lines: 137-260
    hash: 2df3b04ddeb13fe8
    anchor: 3972280246231ccc
  - path: internal/generate/executor.go
    lines: 522-763
    hash: 33e70a78709c947f
    anchor: 7ce32bdb03651c00
  - path: internal/llm/client.go
    lines: 602-826
    hash: 8836795506ff1c9d
    anchor: 281f76d0592fd39c
  - path: docs/ARCHITECTURE.md
    lines: 225-258
    hash: a31be9652d9e3349
    anchor: 74bc828bb6fc2715
  - path: internal/fsx/root.go
    lines: 55-76
    hash: 147e4a3d2a8adf99
    anchor: 02f94b7793a12d32
  - path: internal/fsx/policy.go
    lines: 111-135
    hash: 9b2c1ad43a228ecf
    anchor: 4553347853695c69
  - path: internal/store/store.go
    lines: 114-175
    hash: d033529e18f0cc62
    anchor: f19c768f05c2b1e0
  - path: internal/llm/meter.go
    hash: 888eb2eeba4518f3
  - path: internal/observe/redact.go
    lines: 97-177
    hash: a027b13aee43b56a
    anchor: 0eb0a7d68da531c8
  - path: docs/ARCHITECTURE.md
    lines: 216-225
    hash: a31be9652d9e3349
    anchor: b1ded9d61657fe42
related:
  - overview
  - testing
  - modules/cli
  - modules/engine
  - modules/fsx
  - modules/generate
  - modules/llm
  - modules/observe
  - decisions/0008-rwiki-cli-and-runtime-namespace
  - decisions/0009-unified-executor-profiles
  - decisions/0010-universal-ignore-policy-engine
basis: source
managed: true
origin:
  by: agent:release-fix
  commit: 2bb3585c79d18a225c0a868cb1e798017d2ff1e7
  at: "2026-12-04T02:32:47Z"
---

## Layering and entry points

Every command enters `cmd/rwiki/main.go:10-12`, which delegates straight to
`cli.Main` (`internal/cli/cli.go:84-135`). `cli.Main` parses global flags
(`-C`, `--json`, `--version`), dispatches to the command table including
read-only `runs` and `logs` (`internal/cli/cli.go:56-84`), and translates
returned errors into exit codes and structured JSON errors
(`internal/cli/cli.go:164-209`).

The core engine (`internal/engine`) opens a discovered project
(`internal/project/project.go:154-216`) with a confined `fsx.Root` configured
by `Project.Policy()` (`internal/project/project.go:84-152`,
`internal/fsx/root.go:51-73`), owns the `store.Store`, lazily loads and
indexes entries into an in-memory BM25F index, checks freshness on demand, and
runs deterministic planning. It never imports `internal/llm`, `internal/generate`,
or `internal/observe`.

## Core data flows

- **Retrieval (`overview`, `search`, `read`, `sources`).** Every query loads
  entries from `.rwiki/knowledge/`, builds an in-memory BM25F index, evaluates
  freshness against current working-tree hashes (`internal/evidence/freshness.go:132-158`),
  and fits results within token budgets (`internal/engine/retrieve.go:396-480`).
- **Submission and atomic publication.** `ParseSubmission` decodes Markdown or
  JSON (`internal/engine/submit.go:63-118`); `Engine.Submit` normalises,
  validates schema/citations/secrets, stamps hashes, and delegates atomic
  manifest-backed pinned-root replacement and crash recovery to
  `internal/store/store.go:588-805`.
- **Universal Ignore Policy Engine.** `Project.Policy()` loads 10 ordered
  ignore tiers behind non-overridable Phase 1 security hard limits (`outside`,
  `symlink`, `internal`, `secret`) (`internal/fsx/ignore.go:21-69`,
  `internal/fsx/policy.go:75-135`). `rwiki explain-path` exposes `Root.Explain`
  (`internal/fsx/root.go:141-196`).
- **Cache-aware Execution & Runtime Observability (`generate`, `update`, `runs`, `logs`).**
  `internal/plan` discovers modules and produces phased tasks (`internal/plan/plan.go:79-168`).
  `internal/generate` freezes a task-independent `ProjectContext` once per run,
  schedules parallel workers via module/prefix-affinity queues with tail work-stealing
  and bounded cold-start staggering (`internal/generate/scheduler.go:137-260`).
  Task sessions, evidence and `IfMatch` stay isolated. External CLIs retain
  native execution and authentication; RepoWiki observes supported JSONL
  instead of inferring an inner HTTP ledger (`internal/generate/executor.go:522-763`).
  `internal/llm` keeps trusted rules separate from project data, uses an
  append-only context with explicit epoch resets, and admits each HTTP
  attempt through the same context and budget gates (`internal/llm/client.go:602-826`).
  `internal/observe` records redacted `schema_version=1` events to
  `<StateDir>/runs/<run-id>/{run.json, events.jsonl, summary.json}` and drives the
  live terminal monitor (`docs/ARCHITECTURE.md:225-258`).

## Dependency direction

The package dependency graph is strictly acyclic and one-way (`docs/ARCHITECTURE.md:225-258`):

```text
cli -> engine, generate, observe, hooks, skillinstall, workspace, export, userconfig
generate -> engine, plan, llm, observe, knowledge, evidence, fsx, userconfig, store, flock
llm -> observe
userconfig -> observe, yaml/v3
observe -> atomicfs, flock, fsx
engine -> store, index, evidence, knowledge, plan, project, fsx, secrets
```

## Cross-cutting concerns

- **Path confinement and hard limits.** `fsx.Root` opens the root with `os.Root`,
  validates real-directory parents and regular-file targets, and enforces
  case-insensitive internal and secret exclusions before ignore rules
  (`internal/fsx/root.go:55-76`, `internal/fsx/policy.go:111-135`).
- **Atomic publication and recovery.** `store.Store` pins `.rwiki`, `knowledge/`,
  and `.txn/` via `*os.Root`, serialises writers with in-root `flock`, commits via
  `.rwiki/.txn/<id>/manifest.json`, and never locks readers (`internal/store/store.go:114-175`).
- **Budgets, cache telemetry and log redaction.** `llm.Meter` enforces Contract D
  pre-admission and conservative settlement for Direct API calls and separates
  `unmeasured` vs explicit `0%` cache telemetry (`internal/llm/meter.go`).
  Runtime evidence retains safe diagnostic fields and omits external error
  bodies, raw prompts and tool results (`internal/observe/redact.go:97-177`).
- **Untrusted repository boundary.** `.rwiki/config.yaml` is decoded with
  `KnownFields(true)` and cannot configure executors, commands, model URLs,
  API keys, or auto-update consent (`docs/ARCHITECTURE.md:216-225`).
