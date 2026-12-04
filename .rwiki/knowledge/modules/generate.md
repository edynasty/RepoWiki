---
schema: 1
id: modules/generate
kind: module
title: internal/generate — running knowledge tasks with an executor
summary: Plans isolated knowledge tasks, shares a stable project data prefix, schedules parallel workers with bounded cold-start staggering, and validates and publishes entries atomically with redacted run evidence.
tags:
  - generate
  - executor
  - scheduler
  - agent
  - prompts
  - budget
  - repair
scope:
  - internal/generate/**
sources:
  - path: internal/generate/run.go
    lines: 1-6
    hash: 8e8fda336e25dd41
    anchor: ea4783a467ae7a98
  - path: internal/generate/run.go
    lines: 156-425
    hash: 8e8fda336e25dd41
    anchor: 9d2435ec645a0e7e
  - path: internal/generate/run.go
    lines: 944-973
    hash: 8e8fda336e25dd41
    anchor: 93e9da7870ba118a
  - path: internal/generate/scheduler.go
    lines: 137-260
    hash: 2df3b04ddeb13fe8
    anchor: 3972280246231ccc
  - path: internal/generate/run.go
    lines: 998-1009
    hash: 8e8fda336e25dd41
    anchor: 604b8cd843e5fddb
  - path: internal/generate/run.go
    lines: 518-631
    hash: 8e8fda336e25dd41
    anchor: f16907991e22d2fc
  - path: internal/generate/outline.go
    lines: 116-187
    hash: f1de558f55735159
    anchor: a4faa01e8c0f7f9f
  - path: internal/generate/outline.go
    lines: 423-640
    hash: f1de558f55735159
    anchor: 026894411d150efc
  - path: internal/generate/outline.go
    lines: 887-992
    hash: f1de558f55735159
    anchor: 3cf651f86211fa83
  - path: internal/generate/run.go
    lines: 667-738
    hash: 8e8fda336e25dd41
    anchor: d7ffe04e8fab69e6
  - path: internal/generate/repair.go
    lines: 248-412
    hash: 45c65f0ff3377be4
    anchor: f88f54baeaa7b1a0
  - path: internal/generate/run.go
    lines: 850-921
    hash: 8e8fda336e25dd41
    anchor: 1f71a126be221607
  - path: internal/generate/outline.go
    lines: 813-870
    hash: f1de558f55735159
    anchor: bd3f4d4bb6d54472
  - path: internal/generate/run.go
    lines: 768-841
    hash: 8e8fda336e25dd41
    anchor: b364ffc7e2bacd96
  - path: internal/generate/fact_evidence.go
    lines: 32-112
    hash: e4622c070aaf390a
    anchor: 08fa93f76f331076
  - path: internal/generate/executor.go
    lines: 78-235
    hash: 33e70a78709c947f
    anchor: 1f5393c4d01a8cf5
  - path: internal/generate/executor.go
    lines: 526-767
    hash: 33e70a78709c947f
    anchor: ad58917f5e800a39
  - path: internal/generate/agent_output.go
    hash: b629bdfe98c4685d
  - path: internal/generate/prompt.go
    lines: 102-160
    hash: 3eb88fef91704874
    anchor: 696b69ba4288640f
  - path: internal/generate/prompt.go
    lines: 240-415
    hash: 3eb88fef91704874
    anchor: 6f1a728529e461af
  - path: internal/generate/tools.go
    lines: 528-876
    hash: 4f9592052c43043a
    anchor: d6fc0d1d329e6ada
  - path: internal/generate/executor.go
    lines: 224-236
    hash: 33e70a78709c947f
    anchor: 39d22daded97cd53
  - path: internal/generate/run.go
    lines: 1011-1070
    hash: 8e8fda336e25dd41
    anchor: 194385bc1cf20eec
related:
  - modules/engine
  - modules/plan
  - modules/llm
  - modules/observe
  - modules/userconfig
basis: source
managed: true
origin:
  by: agent:sol
  commit: e1fcb9ab02cdbc83e10ee2ad32371258af793e3c
  at: "2026-12-03T14:30:27Z"
scope_state:
  files: 36
  hash: 7fd76af1e8184b73
---

## Responsibility

`internal/generate` executes knowledge tasks through an `Executor` (embedded
Direct API or external coding agent CLI) and publishes validated entries
atomically; the knowledge base itself serves as the resumption checkpoint
(`internal/generate/run.go:1-6`).

## Run lifecycle and cache-aware parallel scheduler

`Run` (`internal/generate/run.go:156-425`):
1. Acquires `run.lock` unless `DryRun`, computes the plan and selects tasks.
2. Initializes an `observe.Bus` and persistent `<StateDir>/runs/<run-id>/`
   store (`run.json`, `events.jsonl`, `summary.json`) via `observe.NewWorktreeStore`,
   and wires `ObserverAware` executors.
3. Freezes deterministic, task-independent `projectContext` (sorted module
   catalog via `buildStableProjectContext`, capped at 48 modules, zero volatile
   IDs/timestamps) and `promptCacheKey` (`buildPromptCacheKey`) once per run
   (`internal/generate/run.go:944-973`).
4. Runs task phases in ascending order via `runPhaseAffinity`
   (`internal/generate/scheduler.go:137-260`):
   - `SchedulePrefixAffinity` (default): partitions tasks by `taskAffinityGroup`
     into balanced worker queues (`W1..WN`), uses tail work-stealing when a
     worker drains its queue. The bounded `coldPrefixGate` releases siblings
     after the first HTTP attempt settles, on a task fallback, or at the
     deadline. It does not observe provider cache writes.
   - `ScheduleModuleGroup` and `ScheduleIndependent` remain selectable for
     controlled comparisons.
5. Collects `llm.Stats`, `ScopeBreakdown` (Task/Session/Worker/Request), and
   `observe.CostSummary` (subscription only when explicitly declared), updates
   `Pending`/`Coverage`, and records run completion and evidence health
   separately. `LastRun` reads current and legacy summaries through
   `ReadRunReport`, which rejects mismatched run IDs and validates the
   historical executor label (`internal/generate/run.go:998-1009`).

## Task isolation: draft, submit, repair

`runTask` (`internal/generate/run.go:518-631`) creates a fresh task-local
`ReadLog`, unique `SessionID`, `llm.RequestScope` context, and isolated
`Session` per task (`Draft`, `submit`, and up to `Repairs` `Repair` rounds).
`prepare` captures revision, editable entry, diff, bounded stdlib Go symbol outlines
aligned with `read_file` readability (`internal/generate/outline.go:116-187`),
git-diff changed-symbol hints (`internal/generate/outline.go:423-640`),
unchanged-prose carried evidence (`SourceOK`/`SourceInPlace` only; `SourceMoved`
is a re-read hint, `internal/generate/outline.go:887-992`), related summaries,
`IgnoreSummary`, `ProjectContext`, and file-hash snapshots
(`internal/generate/run.go:667-738`). `submitAttempt` enforces digest-bound,
planned-section-whitelisted targeted section repair with a strict finite-state
parser and safe outer-fence unwrapping (`internal/generate/repair.go:248-412`),
lossless pre-normalization and task identity binding. It calls `Submit` under
the publication lock with `IfMatch` and, for Direct API generation, an evidence
gate on the stamped sources (`internal/generate/run.go:850-921`). Each new
citation needs intact lines from the exact version in the request that produced
the reply. An unchanged cited block can inherit verified evidence only when
its sibling sources still match and the citation occurrence is not new
(`internal/generate/outline.go:813-870`). Changed titles, summaries, and
uncited claims need fresh evidence (`internal/generate/run.go:768-841`,
`internal/generate/fact_evidence.go:32-112`).

## Executors and live JSONL streaming

- `ModelExecutor` (`internal/generate/executor.go:78-235`) builds a trusted
  system message followed by separate project data and task user messages.
  It persists `llm.PrefixTracker` across Draft -> Repair, marks static prefix layers structurally, retains the session epoch, and marks the active directive during repair.
- `AgentExecutor` uses native CLI authentication and strips configured API
  key variables. It checks the raw worktree fingerprint before and after
  invocation. `os/exec` owns the stdout pump and bounded wait; structured
  output goes into a bounded parser, raw stderr is not persisted, and
  unsuccessful invocations still settle observed usage (`internal/generate/executor.go:526-767`).
- The parser reconciles reported turn deltas and effective per-session
  cumulative snapshots; an outer launch, a reported turn and HTTP attempts
  are distinct metrics. Truncation or invalid framing marks evidence
  incomplete, not zero (`internal/generate/agent_output.go`).

## Layered prompts, tools and work-tree fingerprint

- `prompt.go` (`internal/generate/prompt.go:102-160`) separates `SystemPrompt`,
  `ProjectContextPrompt` and task input. `AgentPrompt` places stable rules and
  project data ahead of the task in the native prompt. `ExtractEntry` uses a line-oriented fence-aware
  parser (`internal/generate/prompt.go:240-415`).
- `Tools` (`internal/generate/tools.go:528-876`) exposes confined read-only
  tools. `read_file` reads only missing ranges where possible. Historical
  delivery, `search_code`, and epoch summaries do not give publication
  authority; the reply request determines which exact lines are still visible
  (`internal/generate/executor.go:224-236`).
- `WorkTreeFingerprint` (`internal/generate/run.go:1011-1070`) detects raw-byte
  worktree changes; it is not an OS sandbox.

## Pitfalls

- `Engine` is not concurrency-safe; every engine call must stay under `engMu`.
- Never share `ReadLog` across tasks or let one task's repair contaminate another.
- Publication and `RunWrites.expect` updates must hold `r.writes.mu` together.
