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
    hash: 3ceb4008d1ec6045
    anchor: e5d77f6c0ca0115a
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: README.md
    lines: 190-219
    hash: 3ceb4008d1ec6045
    anchor: e37a70a673ff96c9
  - path: CHANGELOG.md
    lines: 53-71
    hash: f9cb44b170dc18b0
    anchor: 22540903a865dd01
  - path: README.md
    lines: 222-245
    hash: 3ceb4008d1ec6045
    anchor: 0c4737c5fa45f85b
  - path: CHANGELOG.md
    lines: 10-34
    hash: f9cb44b170dc18b0
    anchor: 6ede1a9dd2bc7e5d
  - path: README.md
    lines: 33-47
    hash: 3ceb4008d1ec6045
    anchor: 19f78daa636d6cc7
  - path: docs/KNOWLEDGE_MODEL.md
    hash: cf837e9572312dee
  - path: README.md
    lines: 42-47
    hash: 3ceb4008d1ec6045
    anchor: bb4ec1ce0ad027d8
  - path: CHANGELOG.md
    lines: 62-68
    hash: f9cb44b170dc18b0
    anchor: 158665ba3d846fb6
  - path: README.md
    lines: 48-51
    hash: 3ceb4008d1ec6045
    anchor: abd5c0fc96fa01f8
  - path: CHANGELOG.md
    lines: 69-71
    hash: f9cb44b170dc18b0
    anchor: ea1b40b47cfb6f38
  - path: README.md
    lines: 52-60
    hash: 3ceb4008d1ec6045
    anchor: d72846813cc6f864
  - path: IMPLEMENTATION_PLAN.md
    lines: 39-51
    hash: 03913c4d59d39b14
    anchor: bfe6173c13abfeeb
  - path: README.md
    lines: 77-99
    hash: 3ceb4008d1ec6045
    anchor: f73cef38626970b1
  - path: CHANGELOG.md
    lines: 59-77
    hash: f9cb44b170dc18b0
    anchor: e194ae3805765279
  - path: README.md
    lines: 252-270
    hash: 3ceb4008d1ec6045
    anchor: 8067961166a28b41
  - path: skills/embed.go
    hash: ff1e4f69fa0bb729
  - path: IMPLEMENTATION_PLAN.md
    lines: 52-57
    hash: 03913c4d59d39b14
    anchor: 2194b7043053b793
  - path: docs/BENCHMARKS.md
    lines: 88-135
    hash: 5da706900f6d9516
    anchor: 9f48240b1536efc9
  - path: docs/BENCHMARKS.md
    lines: 184-210
    hash: 5da706900f6d9516
    anchor: a9fea550fc0300fa
  - path: benchmarks/agent-ab/README.md
    lines: 1-46
    hash: f07bb325ec9fc074
    anchor: 6cb94b5a864dc202
  - path: IMPLEMENTATION_PLAN.md
    lines: 52-76
    hash: 03913c4d59d39b14
    anchor: 0ecd01896e056707
  - path: README.md
    lines: 101-185
    hash: 3ceb4008d1ec6045
    anchor: eca73f4096733899
  - path: README.md
    lines: 190-198
    hash: 3ceb4008d1ec6045
    anchor: 933c3281317c2421
  - path: benchmarks/agent-ab/README.md
    lines: 94-114
    hash: f07bb325ec9fc074
    anchor: 07cc7a105813524b
  - path: benchmarks/agent-ab/execute.go
    lines: 46-116
    hash: 6967ebebf34eabf7
    anchor: ad958142e8956400
  - path: benchmarks/agent-ab/run.go
    lines: 358-422
    hash: fed68311f623e31e
    anchor: 1e971b639ea458bd
  - path: benchmarks/agent-ab/main.go
    lines: 213-252
    hash: b3cf50ff867e9228
    anchor: cab667deab90ffb4
  - path: benchmarks/agent-ab/run.go
    lines: 98-138
    hash: fed68311f623e31e
    anchor: a6403b060e567f7e
  - path: benchmarks/agent-ab/run.go
    lines: 424-462
    hash: fed68311f623e31e
    anchor: d0d7bc12f4b4f312
  - path: benchmarks/agent-ab/tar.go
    lines: 24-97
    hash: f83ecc210a94ef32
    anchor: ee2bfcebfb04f8cf
  - path: benchmarks/agent-ab/.gitignore
    hash: f370ad043ec0c98a
  - path: benchmarks/agent-ab/main.go
    lines: 109-167
    hash: b3cf50ff867e9228
    anchor: 14ec5311ba26fcf9
  - path: benchmarks/agent-ab/dryrun.go
    lines: 11-87
    hash: e14790859e83ecaf
    anchor: 54d8b4f967225fa1
  - path: benchmarks/agent-ab/adapters.go
    lines: 84-133
    hash: 9df237303b5b7953
    anchor: a27204d797e7235a
  - path: benchmarks/agent-ab/execute.go
    lines: 189-228
    hash: 6967ebebf34eabf7
    anchor: c946bc95eb390e8b
  - path: benchmarks/agent-ab/execute.go
    lines: 237-289
    hash: 6967ebebf34eabf7
    anchor: 2236a38d6f49d097
  - path: benchmarks/agent-ab/grade.go
    lines: 28-89
    hash: 2a82e8b41c309254
    anchor: a288ab4459874f9f
  - path: benchmarks/agent-ab/run.go
    lines: 640-698
    hash: fed68311f623e31e
    anchor: 5ddbfe364e680626
  - path: benchmarks/agent-ab/report.go
    lines: 107-150
    hash: e4e46f2259e37e81
    anchor: c66b5cf7e735462e
  - path: benchmarks/agent-ab/README.md
    lines: 116-139
    hash: f07bb325ec9fc074
    anchor: c2438d88605fec25
  - path: benchmarks/agent-ab/main_test.go
    lines: 15-90
    hash: f87ecb136874ff41
    anchor: 0255090ea4f347b4
  - path: benchmarks/agent-ab/tar_test.go
    lines: 48-80
    hash: 8c390aa53e44bcdd
    anchor: 46d88a991ded9e44
  - path: benchmarks/agent-ab/tasks.go
    lines: 14-160
    hash: 97ee381dcee23e9b
    anchor: b5d875d2aeba1d02
  - path: benchmarks/anchoring/main.go
    lines: 1-92
    hash: fbb9b05ad00acdd0
    anchor: 1ab6f6d1633c7006
  - path: benchmarks/anchoring/main.go
    lines: 172-201
    hash: fbb9b05ad00acdd0
    anchor: 97c91e02973f9f15
  - path: benchmarks/anchoring/main.go
    lines: 322-400
    hash: fbb9b05ad00acdd0
    anchor: 54c5c088c8cd7d10
  - path: benchmarks/retrieval/eval.py
    lines: 1-37
    hash: d57707447574378c
    anchor: 09ea50b391d9da66
  - path: benchmarks/retrieval/queries.json
    lines: 1-93
    hash: 1b39b07e90c710e2
    anchor: 7130d0143c08fde3
  - path: benchmarks/retrieval/results.json
    lines: 1-56
    hash: 10b363b00a0a4393
    anchor: 035bf59addc24255
  - path: benchmarks/anchoring/results/DB-GPT.json
    lines: 1-26
    hash: ade221f66c649609
    anchor: 990bfc84fb4b39c8
  - path: benchmarks/anchoring/results/ant-design-pro.json
    lines: 1-117
    hash: 34c103bc4f10542c
    anchor: bd9ae6be1250d5fa
  - path: benchmarks/anchoring/results/llama.cpp.json
    lines: 1-117
    hash: 0417bfe3511825c6
    anchor: 1f2d7aca3bf51cb6
  - path: benchmarks/anchoring/results/nifi.json
    lines: 1-117
    hash: accfd6f9888abb77
    anchor: 7b7c5c6589d4b81f
  - path: benchmarks/anchoring/results/sub2api.json
    lines: 1-117
    hash: b42cdad6788525e7
    anchor: bfde9c6877527275
  - path: benchmarks/sqlite/README.md
    lines: 1-15
    hash: 20f9c832f63ec4a8
    anchor: 42db5ebeec8e9712
  - path: benchmarks/sqlite/mattn/common.go
    lines: 11-57
    hash: eaf161db7b543203
    anchor: 4dd3f055c13c93a6
  - path: benchmarks/sqlite/mattn/main.go
    lines: 1-6
    hash: d34658586dbb3827
    anchor: e2cf7b7d071088e1
  - path: benchmarks/sqlite/modernc/main.go
    lines: 1-8
    hash: 8c5403d9230e8ae4
    anchor: 7d231945361436e5
  - path: benchmarks/sqlite/ncruces/main.go
    lines: 1-11
    hash: 8acb18c19cdaa1ff
    anchor: 3c4ad32dfdfe8209
  - path: docs/ARCHITECTURE.md
    hash: a31be9652d9e3349
  - path: docs/CLI.md
    hash: 435a6c8d1220bbd0
related:
  - architecture
  - cli-interface
  - knowledge-engine
  - storage-and-policy
  - generation-and-runtime
  - git-sync-and-hooks
  - skills-workspace-export
  - testing-and-benchmarks
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T124859Z-b86321
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:53:08Z"
scope_state:
  files: 294
  hash: 04778352fc33d6cd
---

## What RepoWiki is

RepoWiki solves a specific agent problem: coding agents start every session from zero, re-read the same files, and cannot share or reuse what an earlier session or a different agent (Codex, Claude Code, OMP, Cursor, CI) learned (`docs/PRODUCT_VISION.md:8-28`). Its answer is a small local tool that keeps **typed, evidence-linked knowledge next to the code** and serves it in small, verified pieces.

Implementation-wise it is a single static Go binary `rwiki` with no runtime dependencies: no database server, no vector store, no daemon, no MCP server (`README.md:15-31`). The module is `github.com/edynasty/RepoWiki`, Go 1.25.0, with only three external requirements: `go.yaml.in/yaml/v3`, `golang.org/x/sys`, and `github.com/bmatcuk/doublestar/v4` (pure-Go glob matching for the ignore engine; `go.mod:1-10`). No telemetry or network access except to a model endpoint or agent CLI the user explicitly configures (`README.md:190-219`). Apache-2.0 licensed; first public release v0.1.0 (`CHANGELOG.md:53-71`), current release v0.3.0 in README (`README.md:222-245`), with v0.3.1 fixes recorded in the changelog (`CHANGELOG.md:10-34`).

## The core loop

Three mechanisms make the knowledge reusable and trustworthy:

- **Typed, evidence-linked entries.** Knowledge lives as Markdown files with a YAML header under `.rwiki/knowledge/<id>.md`. Kinds: `overview`, `architecture`, `module`, `interface`, `workflow`, `invariant`, `decision`, `testing`, `troubleshooting`, `lesson`; each entry declares a **basis** (`source`, `documented`, `confirmed`, `inferred`) and citations of the files it rests on (`README.md:33-47`, `docs/KNOWLEDGE_MODEL.md`).
- **Freshness via content hashes.** Every cited file/line block is hashed at publication; each query compares hashes against the working tree (uncommitted edits included) and reports the entry `fresh`, `stale`, or `unknown` — with no hook, daemon, or index needing to be current. Moved citation blocks are relocated, not flagged stale (`README.md:42-47`, `CHANGELOG.md:62-68`).
- **Progressive loading.** Agents load in budgeted steps: `overview` (L1 catalog) → `search` (ranked, with `--path`) → `read <id>#<section>` (L3) → `sources <id>` (L4 cited evidence), using an in-memory BM25F index built per process — no embeddings, SQLite, or background service (`README.md:48-51`, `CHANGELOG.md:69-71`).

Generation is decoupled from the engine: a deterministic planner (`internal/plan`) discovers modules and emits tasks for missing/stale knowledge, then an executor produces entries and `rwiki submit` publishes them atomically. All three executor modes share the same contract: an interactive Skill (zero model config), Agent CLI profiles (`codex`, `omp`, `claude`, custom), or Direct API profiles (`openai-chat` / `openai-responses`, vendor-decoupled; `README.md:52-60`, `IMPLEMENTATION_PLAN.md:39-51`).

```mermaid
flowchart LR
  agent["Coding agent (any vendor)"] -->|skill: rwiki plan / submit| cli["rwiki CLI"]
  hooks["git hooks (lazy journal)"] -->|record changes only| cli
  cli --> engine["knowledge engine: plan, validate, stamp evidence, BM25F search, freshness, atomic publish"]
  engine <--> kb[".rwiki/knowledge/*.md (Markdown + YAML, committed with code)"]
```

## Install

From source (Go 1.25+, no C toolchain): `git clone https://github.com/edynasty/RepoWiki && cd RepoWiki && go install ./cmd/rwiki`; or a tagged release without cloning: `go install github.com/edynasty/RepoWiki/cmd/rwiki@v0.3.0`. Prebuilt amd64/arm64 binaries for Linux, macOS, Windows exist on GitHub Releases. Then install the skill once per machine and sanity-check: `rwiki skills install` (writes to `~/.agents/skills`, `~/.claude/skills`, …) and `rwiki doctor` (`README.md:77-99`).

## Repository layout

- `cmd/rwiki/` — the CLI entry point; commands live in `internal/cli` (`README.md:77-99`, `CHANGELOG.md:59-77`).
- `internal/` — all engine modules: `knowledge` (entry parse/validate/render), `evidence` (hash stamping, freshness), `store`/`atomicfs`/`flock` (atomic multi-entry publication, crash recovery, locking), `plan` (deterministic planner), `generate`/`llm` (executor loop), `fsx` (Universal Ignore Policy Engine), `hooks`, `workspace`, `skillinstall`, `export`, `observe` (`IMPLEMENTATION_PLAN.md:39-51`).
- `docs/` — `PRODUCT_VISION.md` (the why: principles, users, non-goals), `KNOWLEDGE_MODEL.md`, `ARCHITECTURE.md`, `CLI.md`, `SECURITY_MODEL.md`, ADRs 0001–0010 in `docs/adr/` (`README.md:252-270`).
- `skills/rwiki/` — the one Agent Skill (`SKILL.md` plus references), embedded into the binary via `skills/embed.go` and installed by `rwiki skills install` (`IMPLEMENTATION_PLAN.md:52-57`).
- `benchmarks/` — storage experiments comparing SQLite/FTS5 drivers in `benchmarks/sqlite/` and retrieval quality (BM25F vs. embeddings) in `benchmarks/retrieval/` (`docs/BENCHMARKS.md:88-135`), git-history citation anchoring replay in `benchmarks/anchoring/` (`docs/BENCHMARKS.md:184-210`), and the isolated agent A/B harness in `benchmarks/agent-ab/` (`benchmarks/agent-ab/README.md:1-46`).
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

## Agent A/B benchmark

`benchmarks/agent-ab/` is a Go harness that measures, per task, whether coding agents perform better with RepoWiki knowledge available (`benchmarks/agent-ab/README.md:1-46`). It evaluates 10 YAML tasks across 9 categories in `question` (read-only) and `change` modes (`benchmarks/agent-ab/README.md:94-114`), pairing two conditions under byte-identical prompts:

- **Condition A (control)** — `executeRun` removes `.rwiki/` before `commitFixture` creates a fresh one-commit git repo, shadows `rwiki` from `PATH` via `withoutRwiki`, and clears skill directories (`benchmarks/agent-ab/execute.go:46-116`, `benchmarks/agent-ab/run.go:358-422`).
- **Condition B (treatment)** — retains `.rwiki/`, copies a `rwiki` binary (from `--rwiki-bin` or built from `git archive` via `ensureRwikiBinary` and `extractTar`) onto the run's `PATH`, and runs `rwiki skills install --agent <name>` inside an isolated `HOME`/`XDG_*_HOME` constructed by `buildRunEnv` (`benchmarks/agent-ab/main.go:213-252`, `benchmarks/agent-ab/run.go:98-138`, `benchmarks/agent-ab/run.go:424-462`, `benchmarks/agent-ab/tar.go:24-97`).

`main()` requires `--yes-spend` and a positive `--max-runs` cap covering the planned matrix before invoking agents, and offers `--dry-run` (`printPlannedRuns`) to inspect `argv` and isolated paths without executing anything (`benchmarks/agent-ab/main.go:109-167`, `benchmarks/agent-ab/dryrun.go:11-87`). `newAdapter` supports `omp` and `codex`, while `claude` and `opencode` use `stubAdapter` to fail explicitly until their CLI/JSON output schemas are verified (`benchmarks/agent-ab/adapters.go:84-133`). After each cell runs (`runMatrix`), `gradeAnswer` enforces exit code `0`, clean `git status` for questions, regex/citation checks, and optional `check` commands; `writeRecord` and `writeSummary` write per-run JSON records (with `nil` preserved for unreported `usageRecord` metrics) and `summary.md` under git-ignored `benchmarks/agent-ab/results/` (`benchmarks/agent-ab/execute.go:189-228`, `benchmarks/agent-ab/execute.go:237-289`, `benchmarks/agent-ab/grade.go:28-89`, `benchmarks/agent-ab/run.go:640-698`, `benchmarks/agent-ab/report.go:107-150`, [benchmarks/agent-ab/.gitignore](benchmarks/agent-ab/.gitignore)). Offline verification runs without agent quota via `gofmt -l benchmarks/agent-ab`, `go vet ./benchmarks/agent-ab/...`, `go test -race ./benchmarks/agent-ab/...`, and `--dry-run` (`benchmarks/agent-ab/README.md:116-139`, `benchmarks/agent-ab/main_test.go:15-90`, `benchmarks/agent-ab/tar_test.go:48-80`).

Task loading and validation live in `benchmarks/agent-ab/tasks.go:14-160`: `loadTasks` decodes `.yaml`/`.yml` files with `KnownFields(true)`, rejects duplicate IDs or empty directories, and calls `(*Task).validate`, which enforces path-safe IDs, membership in the 9 `Categories`, `mode` in `{question, change}` (default `question`), neutral prompts (rejecting `"RepoWiki"`, `".repowiki"`, and `"repowiki skill"` — note it does not check `".rwiki"`), valid regexes, `check` iff `mode == "change"`, and repo-relative `must_cite_files`.

## Citation anchoring replay

`benchmarks/anchoring/main.go` replays a git repository's history read-only (`-repo`, `-depth` default `2000` capped at half of first-parent history, `-n` default `200`, `-sizes` default `10,30,80`, `-horizons` default `1,5,20`, `-seed` default `1`, optional `-json`), filtering to 20 source extensions in `sourceExt` and accumulating `change`, `cell`, and `report` stats (`benchmarks/anchoring/main.go:1-92`). For each sampled citation range and k-th modifying commit, `gitTouched` runs `git diff -U0 --no-color --ignore-space-at-eol` to mark ranges with overlapping edits or strictly interior insertions (`benchmarks/anchoring/main.go:172-201`). `run` stamps the base slice via `evidence.Checker.Stamp`, records deleted files in `Missing`, times `evidence.Checker.Check` on the later version, and compares three policies (`file` via `fsx.HashBytes`, `lines`, and `anchor` via `SourceOK`/`SourceInPlace`/`SourceMoved`) to report `moved`, `relocated`, `anchorFalseStale`, `deleted`, and `checkNsPerCitation` (`benchmarks/anchoring/main.go:322-400`).

## Benchmark artifacts

The benchmark directories keep their harnesses, query sets and raw outputs beside the summary tables in docs/BENCHMARKS.md:

- **Retrieval evaluation.** `benchmarks/retrieval/eval.py:1-37` runs every query in queries.json against the binary's `search --json`, a translated BM25 variant for non-English queries, three sentence-transformers models (BAAI/bge-small-en-v1.5, sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2 and intfloat/multilingual-e5-small), and reciprocal-rank fusion (`RRF_K = 60`), reporting hit@1, recall@3, recall@5 and MRR per category and writing results.json. The checked-in query file stores records with `id`, `category`, `query` and `relevant` entry IDs (`benchmarks/retrieval/queries.json:1-93`), and the recorded 28-entry / 48-query run reports overall BM25 hit@1 `0.583` / MRR `0.689` versus translated BM25 hit@1 `0.729` / MRR `0.832` across the `ident`, `task` and `zh` categories (`benchmarks/retrieval/results.json:1-56`).
- **Anchoring results.** Per-repository JSON outputs live under `benchmarks/anchoring/results/`; for example `benchmarks/anchoring/results/DB-GPT.json:1-26` records the repo, base/head commits and dates, `windowCommits`, `sourceFilesAtBase`/`sourceFilesModified`, `filesSampledPerHorizon` and per-cell counters (`n`, `gitTouched`, `fileStale`, `linesStale`, `anchorStale`, `anchorMoved`, `relocated`, `anchorFalseStale`, `deleted`). Four additional outputs — `benchmarks/anchoring/results/ant-design-pro.json:1-117`, `benchmarks/anchoring/results/llama.cpp.json:1-117`, `benchmarks/anchoring/results/nifi.json:1-117` and `benchmarks/anchoring/results/sub2api.json:1-117` — share the schema, spanning 882–2,000 commits and 90–8,282 source files at base; in every cell of all four `anchorFalseStale` is `0` and `anchorStale` ≤ `gitTouched`, while `checkNsPerCitation` spans 52,772.8 ns (ant-design-pro) to 203,573.6 ns (llama.cpp).
- **SQLite driver experiment.** `benchmarks/sqlite/README.md:1-15` documents three independent Go modules (mattn, modernc, ncruces) so RepoWiki itself carries no SQLite dependency; it lists build/run commands for default, `-tags sqlite_fts5`, `CGO_ENABLED=0`, modernc and ncruces builds and states that the shared common.go creates an FTS5 table, inserts 5,000 documents of 400 words and runs 200 two-term BM25 queries. The duplicated `common.go` (`benchmarks/sqlite/mattn/common.go:11-57`) creates both `unicode61` `docs` and `trigram` `tri` FTS5 tables, inserts 5,000 documents in one transaction, then runs 200 `bm25(docs, 10.0, 5.0, 1.0)` queries with `snippet(docs, 2, '[', ']', '…', 8)` and `LIMIT 10`. Each module's `main.go` wires a different driver/DSN: `github.com/mattn/go-sqlite3` with `?_journal_mode=WAL&_busy_timeout=5000` (`benchmarks/sqlite/mattn/main.go:1-6`), `modernc.org/sqlite` with `_pragma=journal_mode(WAL)` / `_pragma=busy_timeout(5000)` (`benchmarks/sqlite/modernc/main.go:1-8`), and `github.com/ncruces/go-sqlite3/driver` plus `embed` with the same pragma DSN (`benchmarks/sqlite/ncruces/main.go:1-11`).

## Where to go next

For the problem statement, principles ("source code is the final authority", "evidence over eloquence", "local-first"), users, and non-goals, read `docs/PRODUCT_VISION.md`; for component boundaries and dependency rules, `docs/ARCHITECTURE.md`; for the full command contract, JSON shapes, and error/exit codes, `docs/CLI.md` (`README.md:252-270`).
