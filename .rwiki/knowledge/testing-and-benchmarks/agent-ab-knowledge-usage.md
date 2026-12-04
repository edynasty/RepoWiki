---
schema: 1
id: testing-and-benchmarks/agent-ab-knowledge-usage
kind: workflow
title: Agent A/B Knowledge-Usage Benchmark
summary: Experiment that measures whether a coding agent performs better when RepoWiki knowledge is available. Run it (or extend its task set/adapters) when changing knowledge entry content, the rwiki CLI, skill installation, or agent adapters; read it before touching anything under benchmarks/agent-ab/ or before interpreting results/summary.md output.
tags:
  - benchmark
  - ab-test
  - agent
  - knowledge
  - isolation
  - grading
scope:
  - /benchmarks/agent-ab/
sources:
  - path: benchmarks/agent-ab/run.go
    lines: 407-462
    hash: fed68311f623e31e
    anchor: d259ecc0bfa63db1
  - path: benchmarks/agent-ab/README.md
    lines: 1-41
    hash: f07bb325ec9fc074
    anchor: 673bba77f196bf95
  - path: benchmarks/agent-ab/tasks.go
    lines: 115-159
    hash: 97ee381dcee23e9b
    anchor: 393559025053838f
  - path: benchmarks/agent-ab/run.go
    lines: 479-495
    hash: fed68311f623e31e
    anchor: c78b03cac675f1f8
  - path: benchmarks/agent-ab/execute.go
    lines: 87-113
    hash: 6967ebebf34eabf7
    anchor: f1ce5629dc92719d
  - path: benchmarks/agent-ab/execute.go
    lines: 125-141
    hash: 6967ebebf34eabf7
    anchor: b1ba00004366328b
  - path: benchmarks/agent-ab/run.go
    lines: 358-380
    hash: fed68311f623e31e
    anchor: b746d1bf7532919a
  - path: benchmarks/agent-ab/run.go
    lines: 382-403
    hash: fed68311f623e31e
    anchor: 2bfc6d787ce4fccc
  - path: benchmarks/agent-ab/run.go
    lines: 16-64
    hash: fed68311f623e31e
    anchor: 22a9376233a6faa7
  - path: benchmarks/agent-ab/run.go
    lines: 98-138
    hash: fed68311f623e31e
    anchor: a6403b060e567f7e
  - path: benchmarks/agent-ab/run.go
    lines: 196-236
    hash: fed68311f623e31e
    anchor: 3047b2e340386535
  - path: benchmarks/agent-ab/execute.go
    lines: 44-57
    hash: 6967ebebf34eabf7
    anchor: 89f7675acce3a7ca
  - path: benchmarks/agent-ab/adapters.go
    lines: 101-131
    hash: 9df237303b5b7953
    anchor: cfc864e32ed901be
  - path: benchmarks/agent-ab/adapters.go
    lines: 177-195
    hash: 9df237303b5b7953
    anchor: 6867dac04f88f3de
  - path: benchmarks/agent-ab/run.go
    lines: 511-534
    hash: fed68311f623e31e
    anchor: 16d878d96f53291f
  - path: benchmarks/agent-ab/README.md
    lines: 48-76
    hash: f07bb325ec9fc074
    anchor: 436cc03b50dc17b2
  - path: benchmarks/agent-ab/run.go
    lines: 536-581
    hash: fed68311f623e31e
    anchor: d91d8064d301cb16
  - path: benchmarks/agent-ab/README.md
    lines: 94-107
    hash: f07bb325ec9fc074
    anchor: cbbeee6fdfb9245b
  - path: benchmarks/agent-ab/tasks.go
    lines: 14-57
    hash: 97ee381dcee23e9b
    anchor: 74b8a7a1f3c47159
  - path: benchmarks/agent-ab/tasks/03-bug-localization-home-xdg.yaml
    lines: 1-47
    hash: 9da0ba69441c123e
    anchor: 5abe9514c82a27fe
  - path: benchmarks/agent-ab/tasks/04-cross-module-min-score.yaml
    lines: 10-66
    hash: 4311c4c61b616739
    anchor: e6efa4053e3cd57b
  - path: benchmarks/agent-ab/grade.go
    lines: 28-89
    hash: 2a82e8b41c309254
    anchor: a288ab4459874f9f
  - path: benchmarks/agent-ab/execute.go
    lines: 189-214
    hash: 6967ebebf34eabf7
    anchor: 1446f4c5b2501c0a
  - path: benchmarks/agent-ab/execute.go
    lines: 213-223
    hash: 6967ebebf34eabf7
    anchor: 13a6a66267a6e8c9
  - path: benchmarks/agent-ab/main.go
    lines: 38-107
    hash: b3cf50ff867e9228
    anchor: 409d48f95844b29b
  - path: benchmarks/agent-ab/main.go
    lines: 109-129
    hash: b3cf50ff867e9228
    anchor: f4d5c1095114106b
  - path: benchmarks/agent-ab/dryrun.go
    lines: 9-40
    hash: e14790859e83ecaf
    anchor: 704b8d5e48f57cb8
  - path: benchmarks/agent-ab/main.go
    lines: 213-252
    hash: b3cf50ff867e9228
    anchor: cab667deab90ffb4
  - path: benchmarks/agent-ab/run.go
    lines: 599-638
    hash: fed68311f623e31e
    anchor: 7d443344fa0b01a0
  - path: benchmarks/agent-ab/run.go
    lines: 640-698
    hash: fed68311f623e31e
    anchor: 5ddbfe364e680626
  - path: benchmarks/agent-ab/execute.go
    lines: 176-187
    hash: 6967ebebf34eabf7
    anchor: 74b1c6c66d692c0d
  - path: benchmarks/agent-ab/adapters.go
    lines: 197-245
    hash: 9df237303b5b7953
    anchor: 801fab9f213e2c6c
  - path: benchmarks/agent-ab/README.md
    lines: 84-92
    hash: f07bb325ec9fc074
    anchor: 8ee46f7ce44900b6
  - path: benchmarks/agent-ab/report.go
    lines: 107-144
    hash: e4e46f2259e37e81
    anchor: 41999b23166a2bb8
  - path: benchmarks/agent-ab/README.md
    lines: 116-139
    hash: f07bb325ec9fc074
    anchor: c2438d88605fec25
  - path: benchmarks/agent-ab/README.md
    lines: 131-139
    hash: f07bb325ec9fc074
    anchor: 97b03c924084b779
  - path: benchmarks/agent-ab/tasks.go
    lines: 68-113
    hash: 97ee381dcee23e9b
    anchor: 6ec851f09f7e9e1b
related:
  - testing-and-benchmarks/go-test-suite
  - config-workspaces-skill/skill-installation
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:11:44Z"
scope_state:
  files: 23
  hash: ded3547c9fb7a601
---

## Purpose

The harness runs a matrix of pinned-commit fixtures through a coding agent under two conditions and grades the answers deterministically, to measure whether repository knowledge (`.rwiki/` + the `rwiki` CLI + installed skill) improves agent performance `benchmarks/agent-ab/README.md:1-41`. The prompt is byte-identical in both conditions and never mentions RepoWiki; task validation rejects any prompt containing `RepoWiki`, `.repowiki`, or `repowiki skill` so discovery of the knowledge base is itself part of condition B `benchmarks/agent-ab/tasks.go:115-159`.

## Conditions

Condition A is the source-only negative control: `.rwiki/` is removed *before* the fixture's initial commit (so git history cannot leak it back), `rwiki` is absent from PATH, and no skill is installed. Condition B keeps `.rwiki/`, copies the built `rwiki` binary onto the run PATH, and runs `rwiki skills install --agent <name>` inside the isolated HOME; the run fails if no `SKILL.md` ends up under the isolated home `benchmarks/agent-ab/run.go:407-462` `benchmarks/agent-ab/run.go:479-495`.

## Per-run isolation

`executeRun` gives each matrix cell a fresh temp tree and runs 11 numbered steps: fixture copy via `git archive <commit>` + tar extraction, task setup, condition transform, a fresh one-commit git repo, condition tooling, auth, argv, agent execution, JSON parse, clean-worktree/check, and grading `benchmarks/agent-ab/execute.go:87-113` `benchmarks/agent-ab/execute.go:125-141`. Setup (`applySetup`) runs bash `setup.commands` and `git apply --whitespace=nowarn` of `setup.patch` against the prepared workspace `benchmarks/agent-ab/run.go:358-380`, then `commitFixture` creates a fresh one-commit git repo authored by `AB Harness` `benchmarks/agent-ab/run.go:382-403`, so the injected state becomes the baseline checkout.

Environment: `buildRunEnv` replaces `HOME`, `XDG_*_HOME`, `TMPDIR`, `PWD`, `CODEX_HOME`, `RWIKI_HOME`, `RWIKI_CONFIG`, `OMP_PROFILE`, `CLAUDE_CONFIG_DIR` (plus Windows equivalents) with run-local values `benchmarks/agent-ab/run.go:16-64` `benchmarks/agent-ab/run.go:98-138`, and passes every other variable through unchanged — provider API keys are inherited, and credential values are never written to result files. In condition A, `withoutRwiki` shadows every PATH directory that contains a `rwiki` executable with a symlink farm of that directory's other binaries, so `omp`/`codex`/`go` stay usable while the knowledge CLI does not `benchmarks/agent-ab/run.go:196-236` `benchmarks/agent-ab/execute.go:44-57`.

Authentication is per-adapter credential passthrough into the sandbox, benchmark-only: `omp` copies `~/.omp/agent/config.yml` and `models.yml` (0600) and round-trips `omp auth export` → 0600 temp file → `omp auth import` under the isolated HOME; `codex` copies `~/.codex/auth.json` and `config.toml` into an isolated `CODEX_HOME`; `claude` and `opencode` are explicit stubs that fail with a reason instead of silently falling back `benchmarks/agent-ab/adapters.go:101-131` `benchmarks/agent-ab/adapters.go:177-195` `benchmarks/agent-ab/run.go:511-534`. Verified status per the README table: `omp` verified live (JSON events, skill discovery, usage parsing); `codex` partially verified (`--json` event names and `turn.completed.usage` keys unverified); `claude`/`opencode` unverified stubs `benchmarks/agent-ab/README.md:48-76`. Auth command stdout that carries credentials is redirected to a redacted temp file `benchmarks/agent-ab/run.go:536-581`.

```mermaid
flowchart LR
  M[main: flags, safety gates] -->|dry-run| D[printPlannedRuns: argv/env/paths, no agent]
  M -->|yes-spend| RM[runMatrix: task x condition x rep x agent]
  RM --> E[executeRun]
  E --> C[copyFixture: git archive commit]
  C --> S[applySetup: bash cmds + git apply patch]
  S --> T{condition}
  T -->|A| A1[rm .rwiki; shadow rwiki off PATH]
  T -->|B| B1[rwiki on PATH; skills install into isolated HOME]
  A1 & B1 --> CF[commitFixture: fresh git init, 1 commit]
  CF --> AU[applyAuth per adapter]
  AU --> AG[agent CLI in isolated env]
  AG --> P[adapter.Parse: answer + usage]
  P --> CK[question: clean git status / change: check cmd]
  CK --> G[gradeAnswer: deterministic rules]
  G --> W[writeRecord JSON + summary.md]
```

## Tasks and grading

Ten YAML task files in `benchmarks/agent-ab/tasks/` cover 9 categories: 8 question tasks (`01-understanding-status`, `02-architecture-storage-ranking`, `03-bug-localization-home-xdg`, `05-long-horizon-publication`, `06-stale-knowledge-weights`, `08-multi-agent-read-call-path`, `09-misleading-fresh-knowledge`, `10-cross-project-isolation`) and 2 change tasks (`04-cross-module-min-score`, `07-incremental-update-unlimited-limit`) `benchmarks/agent-ab/README.md:94-107`. Each file defines `id`, `category`, `mode`, `prompt`, `setup.commands` (bash), `setup.patch` (unified diff applied with `git apply`), and the grading key `benchmarks/agent-ab/tasks.go:14-57`. Setup runs before the fixture commit so injected bugs/patches/stale entries are part of the baseline checkout, e.g. `03-bug-localization-home-xdg.yaml` patches a one-line `Home()` regression into `internal/project` `benchmarks/agent-ab/tasks/03-bug-localization-home-xdg.yaml:1-47`, and `04-cross-module-min-score.yaml` injects `TestABMinScore` whose check command runs the test and greps `rwiki search --help` for `--min-score` `benchmarks/agent-ab/tasks/04-cross-module-min-score.yaml:10-66`.

Grading is model-free (`gradeAnswer`): the agent must exit 0, every `must_mention` regex must match, no `must_not_mention` regex may match, every `must_cite_files` path must appear in the answer, a change task's `check` command must exit 0, and question tasks must leave a clean `git status --porcelain` `benchmarks/agent-ab/grade.go:28-89` `benchmarks/agent-ab/execute.go:189-214`. Any runtime, isolation, or parse error force-fails the run via a synthetic `agent_error` rule `benchmarks/agent-ab/execute.go:213-223`.

## Safety gates, results, summary

Real runs refuse to start without `--yes-spend`; `--max-runs` must be given (>0) and cover the planned matrix (tasks × conditions × reps × agents); `--dry-run` prints argv, isolated paths, env, and auth steps for every planned cell without building the fixture or calling an agent `benchmarks/agent-ab/main.go:38-107` `benchmarks/agent-ab/main.go:109-129` `benchmarks/agent-ab/dryrun.go:9-40`. Without `--rwiki-bin`, the harness builds `./cmd/rwiki` from the fixture commit itself `benchmarks/agent-ab/main.go:213-252`.

Each run writes `<task>-<condition>-<rep>[-<agent>].json` (git-ignored `results/<UTC timestamp>/`) with fields in `runRecord`: fixture commit, timestamps, wall seconds, agent exit code, argv, env summary, isolation report (`.rwiki` present? CLI on PATH? skill files), auth steps, skill-install output, full answer, `usage.{input,output,cached,total}_tokens`, `requests`, `tool_calls`, `files_read`, `rwiki_calls`, `skill_reads`, grade rules, and check result `benchmarks/agent-ab/run.go:599-638` `benchmarks/agent-ab/run.go:640-698`. Unreported metrics stay JSON `null`, never zero `benchmarks/agent-ab/execute.go:176-187`. `files_read` is populated only from read-tool calls that expose a path; shell command text is never parsed into file paths; `rwiki_calls` records `rwiki` invocations detected in command position inside bash commands, and `skill_reads` records `skill://`/`SKILL.md` reads — observational telemetry for whether the agent actually discovered the knowledge `benchmarks/agent-ab/adapters.go:197-245` `benchmarks/agent-ab/README.md:84-92`.

`summary.md` renders, per agent and category (plus ALL): pass rates for A and B with Δ in percentage points, and medians of total tokens, model requests, and wall seconds per condition with deltas; medians use only runs that reported the metric, pass rate counts every attempt `benchmarks/agent-ab/report.go:107-144` `benchmarks/agent-ab/README.md:116-139`.

## Offline verification (no agent runs, no quota)

`gofmt -l benchmarks/agent-ab`, `go vet ./benchmarks/agent-ab/...`, `go build -o /dev/null ./benchmarks/agent-ab/`, `go test -race ./benchmarks/agent-ab/...`, and a `--dry-run` invocation of the binary `benchmarks/agent-ab/README.md:131-139`.

## Pitfalls

- Stale fixture: `--commit` defaults to `HEAD`; run `rwiki verify --strict` inside a fixture copy and pick a commit whose entries are fresh, or condition B tests stale knowledge `benchmarks/agent-ab/README.md:48-76`.
- Task YAML decoding is strict (`KnownFields(true)`); a typo in a grading field fails the whole load rather than silently weakening the answer key `benchmarks/agent-ab/tasks.go:68-113`.
- Condition B requires a built `rwiki` binary; passing none makes the harness build one from the fixture commit, which is a setup step, not an agent run.
