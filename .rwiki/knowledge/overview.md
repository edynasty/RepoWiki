---
schema: 1
id: overview
kind: overview
title: Project overview
summary: RepoWiki is a local-first, single-binary Go tool (rwiki) that keeps typed, evidence-linked knowledge about a repository in .rwiki/knowledge and serves it to coding agents in small, budgeted, freshness-checked pieces. Start here for purpose, users, layout and the build/test commands.
tags:
  - overview
  - getting-started
  - build
  - test
  - layout
sources:
  - path: docs/PRODUCT_VISION.md
    lines: 30-54
    hash: 38e342874fba083a
    anchor: 294f1b6c2f203eaf
  - path: skills/rwiki/SKILL.md
    lines: 7-12
    hash: 19581d539119f9db
    anchor: 209613be88be175f
  - path: internal/knowledge/entry.go
    lines: 25-64
    hash: edc405c5489ba250
    anchor: 3cd45f4aee3db659
  - path: docs/PRODUCT_VISION.md
    lines: 56-65
    hash: 38e342874fba083a
    anchor: dd1d8dda18977c3c
  - path: docs/PRODUCT_VISION.md
    lines: 67-75
    hash: 38e342874fba083a
    anchor: 05f7fc4166b66387
  - path: docs/ARCHITECTURE.md
    lines: 48-56
    hash: a31be9652d9e3349
    anchor: db574e397413a50d
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: .goreleaser.yaml
    lines: 5-22
    hash: 1688e2e825d784ed
    anchor: 34ba0ad870b1cab8
  - path: .github/workflows/ci.yml
    lines: 55-78
    hash: 68017ebdcdd2523d
    anchor: 71c469a8ab6c5715
  - path: internal/llm/client.go
    lines: 1-12
    hash: 8836795506ff1c9d
    anchor: 0121654c9b97be27
  - path: cmd/rwiki/main.go
    lines: 10-12
    hash: 644d79d79743438d
    anchor: a7df2ecbef5cc842
  - path: internal/cli/cli.go
    lines: 56-135
    hash: 9b638dab210ffc8b
    anchor: d5ac78ba359c10ae
  - path: internal/cli/cli.go
    lines: 164-209
    hash: 9b638dab210ffc8b
    anchor: e347e534f0c60b4a
  - path: internal/cli/help.go
    lines: 116-143
    hash: b6750f68d3ca8c30
    anchor: bab8ae67300825c9
  - path: CONTRIBUTING.md
    lines: 34-44
    hash: 59c98e43cde93de0
    anchor: d32dca6f068ca013
  - path: docs/EVALUATION.md
    lines: 8-21
    hash: 084e91ed9dc90d6c
    anchor: 74f3045231719e48
  - path: docs/EVALUATION.md
    lines: 488-523
    hash: 084e91ed9dc90d6c
    anchor: 913ca642e920e9f0
related:
  - architecture
  - testing
  - modules/cli
  - modules/engine
  - modules/observe
  - decisions/0008-rwiki-cli-and-runtime-namespace
basis: source
managed: true
origin:
  by: agent:release-fix
  commit: 2bb3585c79d18a225c0a868cb1e798017d2ff1e7
  at: "2026-12-04T02:34:36Z"
---

## What it is

RepoWiki is an agent-native repository knowledge engine: a small, local tool
that keeps typed, evidence-linked knowledge about a repository next to the
code and serves it to agents in small, verified pieces
(`docs/PRODUCT_VISION.md:30-54`). Knowledge lives as Markdown entries under
`.rwiki/knowledge/`, each with a stable id, a declared basis and citations
of the files it rests on; every query reports whether those citations are
still `fresh` (`skills/rwiki/SKILL.md:7-12`).

The unit of work is an entry of one of ten kinds (overview, architecture,
module, interface, workflow, invariant, decision, testing, troubleshooting,
lesson), written through `rwiki submit`, which validates and publishes it
atomically (`internal/knowledge/entry.go:25-64`). Source code remains the
final authority; knowledge says where to look and what must stay true
(`docs/PRODUCT_VISION.md:56-65`).

## Who it is for

| User | Scenario |
|---|---|
| A developer with a coding agent | install the `rwiki` skill once, then the agent runs `rwiki overview`/`search`/`read` before exploring and refreshes stale entries after a change (`docs/PRODUCT_VISION.md:67-75`) |
| A team | commit `.rwiki/knowledge/`, review knowledge in pull requests, share one verified map |
| CI / unattended | `rwiki verify --strict` gates stale knowledge; `rwiki update --executor <profile>` refreshes it under budgets with `rwiki runs`/`logs` observability |
| Multi-repository products | `rwiki workspace` groups repositories that keep separate knowledge bases |

The primary interface is the `rwiki` CLI plus one Agent Skill (`rwiki`);
agents need no MCP server or SDK (`docs/ARCHITECTURE.md:48-56`).

## Technology stack

Go 1.25, standard library first. The module declares exactly three direct
third-party dependencies with zero transitive dependencies:
`go.yaml.in/yaml/v3` (entry headers and configuration),
`github.com/bmatcuk/doublestar/v4` (Universal Ignore Policy Engine globs), and
`golang.org/x/sys` (Windows file locking) (`go.mod:1-10`). Builds use
`CGO_ENABLED=0` and target linux, darwin and windows on amd64 and arm64
(`.goreleaser.yaml:5-22`, `.github/workflows/ci.yml:55-78`). There is no
runtime service, database or embedded model: retrieval, planning, ignore
policy, validation, freshness and runtime observability are pure Go code, and a
model is called only if the user configures an executor profile and runs
generation (`internal/llm/client.go:1-12`).

## Top-level layout

| Path | What is there |
|---|---|
| `cmd/rwiki/` | the `main` package; it only calls `cli.Main` (`cmd/rwiki/main.go:10-12`) |
| `internal/cli/` | command registry (including read-only `runs` and `logs`), flags, human/JSON/JSONL output, exit codes (`internal/cli/cli.go:56-135`, `internal/cli/cli.go:164-209`) |
| `internal/engine/` | the knowledge engine every front end uses |
| `internal/knowledge/`, `internal/evidence/`, `internal/index/` | entry contract, freshness/anchors, BM25F ranking |
| `internal/plan/`, `internal/generate/`, `internal/llm/`, `internal/observe/` | deterministic task planning, prefix-affinity parallel scheduling, cache-aware `openai-chat`/`openai-responses` client with append-only Context Epoch Resets, and runtime observability/metering |
| `internal/store/`, `internal/atomicfs/`, `internal/flock/` | knowledge directory and crash-safe publication |
| `internal/project/`, `internal/fsx/`, `internal/gitx/` | discovery, Universal Ignore Policy Engine + confined file access, git plumbing |
| `internal/hooks/`, `internal/workspace/`, `internal/export/`, `internal/skillinstall/`, `internal/userconfig/`, `internal/secrets/` | integrations, named executor profiles, and cross-cutting services |
| `skills/rwiki/` | the Agent Skill (`SKILL.md` plus references) installed for coding agents |
| `docs/` | product, architecture, cache architecture, runtime observability, CLI, knowledge model, evaluation plan, and ADRs 0001–0010 under `docs/adr/` |
| `tests/e2e/`, `tests/bench/`, `benchmarks/` | end-to-end and benchmark suites; retrieval and SQLite benchmarks; the 10-task agent A/B harness (`benchmarks/agent-ab`) |
| `.github/workflows/` | CI (`ci.yml`) and release (`release.yml`) |

## Build and run

```bash
go build ./cmd/rwiki                      # or: go build -o /tmp/rwiki ./cmd/rwiki
./rwiki init                              # create .rwiki/ in the current project
./rwiki status                            # knowledge health
./rwiki overview                          # L1: summary and catalog
./rwiki search "publish store"            # L2: ranked entries and sections
./rwiki read architecture                 # L3: one entry or section
./rwiki sources modules/store --diff      # L4: cited evidence and diffs
./rwiki explain-path internal/fsx/root.go # diagnose ignore & security policy
./rwiki runs list                         # inspect recent runs (read-only)
./rwiki logs --run latest                 # view redacted runtime events (read-only)
./rwiki verify --strict                   # CI gate (fails on errors or stale)
./rwiki doctor                            # checks binary, skill, executor, ignore
```

Every command supports `--json` and maps errors to stable codes and exit
statuses (`internal/cli/cli.go:164-209`, `internal/cli/help.go:116-143`).
For isolated manual runs without touching user config, set `RWIKI_HOME`,
`RWIKI_CONFIG`, and `HOME` to a temp directory (`CONTRIBUTING.md:34-44`).

## Project status

Pre-release. Historical Direct API, OMP and A/B results belong to their
frozen evaluation baselines (`docs/EVALUATION.md:8-21`). R5 was blocked by
forced SSE; R5b used an evaluation-only adapter and reported 45.71% hot cache
hit rate for Phase II. The Owner closed the cache program without restoring the
99% release gate. R5b does not validate the release candidate's native Chat
SSE path (`docs/EVALUATION.md:488-523`).
