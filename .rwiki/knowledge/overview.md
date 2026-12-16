---
schema: 1
id: overview
kind: overview
title: RepoWiki Overview & Quick Start
summary: 'RepoWiki is a local-first, agent-native repository knowledge engine: one static Go binary (rwiki, module github.com/edynasty/RepoWiki) that stores typed, evidence-linked Markdown knowledge entries in .rwiki/knowledge/, serves them to coding agents via a CLI and one Agent Skill with progressive loading and content-hash freshness. Read this first to install it, run the quick start, and understand the repository layout.'
tags:
  - cli
  - agent-skill
  - knowledge-base
  - progressive-loading
  - bm25f
  - freshness
  - go-binary
scope:
  - cmd/**
  - internal/**
  - docs/**
  - skills/**
  - tests/**
  - benchmarks/**
sources:
  - path: docs/PRODUCT_VISION.md
    lines: 8-28
    hash: 38e342874fba083a
    anchor: c79b2397c9de0194
  - path: README.md
    lines: 15-31
    hash: 1520dce62885b8fb
    anchor: e5d77f6c0ca0115a
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: README.md
    lines: 190-219
    hash: 1520dce62885b8fb
    anchor: e37a70a673ff96c9
  - path: CHANGELOG.md
    lines: 28-46
    hash: ef35fd18d241d152
    anchor: 22540903a865dd01
  - path: README.md
    lines: 33-47
    hash: 1520dce62885b8fb
    anchor: 19f78daa636d6cc7
  - path: docs/KNOWLEDGE_MODEL.md
    hash: cf837e9572312dee
  - path: README.md
    lines: 42-47
    hash: 1520dce62885b8fb
    anchor: bb4ec1ce0ad027d8
  - path: CHANGELOG.md
    lines: 37-43
    hash: ef35fd18d241d152
    anchor: 158665ba3d846fb6
  - path: README.md
    lines: 48-51
    hash: 1520dce62885b8fb
    anchor: abd5c0fc96fa01f8
  - path: CHANGELOG.md
    lines: 44-46
    hash: ef35fd18d241d152
    anchor: ea1b40b47cfb6f38
  - path: README.md
    lines: 52-60
    hash: 1520dce62885b8fb
    anchor: d72846813cc6f864
  - path: IMPLEMENTATION_PLAN.md
    lines: 39-51
    hash: 03913c4d59d39b14
    anchor: bfe6173c13abfeeb
  - path: README.md
    lines: 77-99
    hash: 1520dce62885b8fb
    anchor: bfd8fbc5d2d0e71b
  - path: CHANGELOG.md
    lines: 51-52
    hash: ef35fd18d241d152
    anchor: f5f8fc880a2473d4
  - path: README.md
    lines: 247-270
    hash: 1520dce62885b8fb
    anchor: 3393d45c6db76097
  - path: skills/embed.go
    hash: ff1e4f69fa0bb729
  - path: IMPLEMENTATION_PLAN.md
    lines: 52-57
    hash: 03913c4d59d39b14
    anchor: 2194b7043053b793
  - path: IMPLEMENTATION_PLAN.md
    lines: 52-76
    hash: 03913c4d59d39b14
    anchor: 0ecd01896e056707
  - path: README.md
    lines: 101-185
    hash: 1520dce62885b8fb
    anchor: eca73f4096733899
  - path: README.md
    lines: 190-198
    hash: 1520dce62885b8fb
    anchor: 933c3281317c2421
  - path: docs/ARCHITECTURE.md
    hash: a31be9652d9e3349
  - path: docs/CLI.md
    hash: 435a6c8d1220bbd0
related:
  - architecture
  - modules/cli
  - modules/store
  - modules/generate
  - modules/knowledge
  - testing
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261215T083409Z-daddce
  commit: 0a662cc249b0a4404efca8db2062a54163bfb427
  at: "2026-12-15T08:34:57Z"
scope_state:
  files: 269
  hash: 01db309535d983f5
---

## What RepoWiki is

RepoWiki solves a specific agent problem: coding agents start every session from zero, re-read the same files, and cannot share or reuse what an earlier session or a different agent (Codex, Claude Code, OMP, Cursor, CI) learned (`docs/PRODUCT_VISION.md:8-28`). Its answer is a small local tool that keeps **typed, evidence-linked knowledge next to the code** and serves it in small, verified pieces.

Implementation-wise it is a single static Go binary `rwiki` with no runtime dependencies: no database server, no vector store, no daemon, no MCP server (`README.md:15-31`). The module is `github.com/edynasty/RepoWiki`, Go 1.25.0, with only three external requirements: `go.yaml.in/yaml/v3`, `golang.org/x/sys`, and `github.com/bmatcuk/doublestar/v4` (pure-Go glob matching for the ignore engine; `go.mod:1-10`). No telemetry or network access except to a model endpoint or agent CLI the user explicitly configures (`README.md:190-219`). Apache-2.0 licensed; first public release v0.1.0 (`CHANGELOG.md:28-46`).

## The core loop

Three mechanisms make the knowledge reusable and trustworthy:

- **Typed, evidence-linked entries.** Knowledge lives as Markdown files with a YAML header under `.rwiki/knowledge/<id>.md`. Kinds: `overview`, `architecture`, `module`, `interface`, `workflow`, `invariant`, `decision`, `testing`, `troubleshooting`, `lesson`; each entry declares a **basis** (`source`, `documented`, `confirmed`, `inferred`) and citations of the files it rests on (`README.md:33-47`, `docs/KNOWLEDGE_MODEL.md`).
- **Freshness via content hashes.** Every cited file/line block is hashed at publication; each query compares hashes against the working tree (uncommitted edits included) and reports the entry `fresh`, `stale`, or `unknown` — with no hook, daemon, or index needing to be current. Moved citation blocks are relocated, not flagged stale (`README.md:42-47`, `CHANGELOG.md:37-43`).
- **Progressive loading.** Agents load in budgeted steps: `overview` (L1 catalog) → `search` (ranked, with `--path`) → `read <id>#<section>` (L3) → `sources <id>` (L4 cited evidence), using an in-memory BM25F index built per process — no embeddings, SQLite, or background service (`README.md:48-51`, `CHANGELOG.md:44-46`).

Generation is decoupled from the engine: a deterministic planner (`internal/plan`) discovers modules and emits tasks for missing/stale knowledge, then an executor produces entries and `rwiki submit` publishes them atomically. All three executor modes share the same contract: an interactive Skill (zero model config), Agent CLI profiles (`codex`, `omp`, `claude`, custom), or Direct API profiles (`openai-chat` / `openai-responses`, vendor-decoupled; `README.md:52-60`, `IMPLEMENTATION_PLAN.md:39-51`).

```mermaid
flowchart LR
  agent["Coding agent (any vendor)"] -->|skill: rwiki plan / submit| cli["rwiki CLI"]
  hooks["git hooks (lazy journal)"] -->|record changes only| cli
  cli --> engine["knowledge engine: plan, validate, stamp evidence, BM25F search, freshness, atomic publish"]
  engine <--> kb[".rwiki/knowledge/*.md (Markdown + YAML, committed with code)"]
```

## Install

From source (Go 1.25+, no C toolchain): `git clone https://github.com/edynasty/RepoWiki && cd RepoWiki && go install ./cmd/rwiki`; or a tagged release without cloning: `go install github.com/edynasty/RepoWiki/cmd/rwiki@v0.1.0`. Prebuilt amd64/arm64 binaries for Linux, macOS, Windows exist on GitHub Releases. Then install the skill once per machine and sanity-check: `rwiki skills install` (writes to `~/.agents/skills`, `~/.claude/skills`, …) and `rwiki doctor` (`README.md:77-99`).

## Repository layout

- `cmd/rwiki/` — the CLI entry point; commands live in `internal/cli` (`README.md:77-99`, `CHANGELOG.md:51-52`).
- `internal/` — all engine modules: `knowledge` (entry parse/validate/render), `evidence` (hash stamping, freshness), `store`/`atomicfs`/`flock` (atomic multi-entry publication, crash recovery, locking), `plan` (deterministic planner), `generate`/`llm` (executor loop), `fsx` (Universal Ignore Policy Engine), `hooks`, `workspace`, `skillinstall`, `export`, `observe` (`IMPLEMENTATION_PLAN.md:39-51`).
- `docs/` — `PRODUCT_VISION.md` (the why: principles, users, non-goals), `KNOWLEDGE_MODEL.md`, `ARCHITECTURE.md`, `CLI.md`, `SECURITY_MODEL.md`, ADRs 0001–0010 in `docs/adr/` (`README.md:247-270`).
- `skills/rwiki/` — the one Agent Skill (`SKILL.md` plus references), embedded into the binary via `skills/embed.go` and installed by `rwiki skills install` (`IMPLEMENTATION_PLAN.md:52-57`).
- `benchmarks/` — storage (SQLite vs. files), retrieval (BM25F vs. embeddings), anchoring, and agent A/B experiments that motivated ADRs 0002–0004.
- `tests/e2e/` + `tests/bench/` — offline CLI contract, git lifecycle, crash-recovery, and performance tests (`IMPLEMENTATION_PLAN.md:52-76`).

## Quick start

```bash
cd your-project
rwiki init                # creates .rwiki/ (config + knowledge/)
rwiki plan                # what knowledge this project needs
rwiki generate --executor <profile>   # or have your agent run it via the skill (Mode A)
rwiki overview            # L1: summary + catalog
rwiki search "how does publishing survive a crash"
rwiki read modules/store#publication
rwiki sources modules/store --show
rwiki status              # fresh / stale / drifted, incl. uncommitted edits
```

Then **commit `.rwiki/config.yaml` and `.rwiki/knowledge/` with the code**: they are reviewable plain Markdown, shared by every teammate and agent, and since indexes are rebuilt in memory on every call there is no cache to commit or corrupt. Machine-local state (hook journal, run logs) lives under `$RWIKI_HOME` or `$XDG_STATE_HOME/rwiki`; `rwiki init --private` keeps `.rwiki/` out of git instead. Maintenance commands: `rwiki hooks install` (optional lazy journaling), `rwiki update` (refresh only stale entries; `--dry-run` needs no executor), `rwiki verify --strict` as a CI gate (`README.md:101-185`, `README.md:190-198`).

## Where to go next

For the problem statement, principles ("source code is the final authority", "evidence over eloquence", "local-first"), users, and non-goals, read `docs/PRODUCT_VISION.md`; for component boundaries and dependency rules, `docs/ARCHITECTURE.md`; for the full command contract, JSON shapes, and error/exit codes, `docs/CLI.md` (`README.md:247-270`).
