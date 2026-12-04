---
schema: 1
id: testing
kind: testing
title: Testing
summary: Go's standard testing package, colocated unit tests per package (including ignore engine, Responses API, cache-aware execution, Context Epoch Resets, runtime observability, and Mock Cache Lab C1-C12), process-level e2e suites against real git repos, benchmarks, and the 10-task agent-ab harness.
tags:
  - testing
  - ci
  - e2e
  - benchmarks
  - cache-lab
  - observability
scope:
  - '**/*_test.go'
  - /tests/
  - /internal/testenv/
  - /.github/workflows/
sources:
  - path: go.mod
    lines: 1-10
    hash: efe628a25faa9dba
    anchor: baa09cbc0828cafc
  - path: CONTRIBUTING.md
    lines: 53-59
    hash: 59c98e43cde93de0
    anchor: 6b1c113ed7848c91
  - path: CONTRIBUTING.md
    lines: 53-55
    hash: 59c98e43cde93de0
    anchor: fa1deddc8e278afe
  - path: internal/testenv/testenv.go
    lines: 59-63
    hash: c2217f6efe857971
    anchor: 00df1e57289fca25
  - path: tests/e2e/e2e_test.go
    lines: 80-84
    hash: 329a19280e5c3e80
    anchor: 74eba06088b12ccf
  - path: internal/fsx/fsx_test.go
    hash: e499bc5f05dba949
  - path: internal/userconfig/userconfig_test.go
    hash: 794e95cd4b1ddee7
  - path: internal/evidence/evidence_test.go
    hash: 5a50e2afb7b413d1
  - path: skills/embed_test.go
    hash: e5081c963687bf28
  - path: internal/flock/flock_test.go
    hash: 1ffe10371145c820
  - path: docs/audit/CACHE_REMEDIATION.md
    hash: 1a078c01d2809b2e
  - path: tests/bench/bench_test.go
    hash: fa787c96530ebb79
  - path: benchmarks/agent-ab/main_test.go
    hash: 16099561d2a6905c
  - path: internal/testenv/testenv.go
    lines: 17-29
    hash: c2217f6efe857971
    anchor: 0945d44d93581465
  - path: internal/llm/client_test.go
    lines: 19-43
    hash: 533dceaaab406541
    anchor: efdfc5902a115fc0
  - path: internal/llm/responses_test.go
    hash: f4caceb32f0d0215
  - path: internal/generate/cache_lab_test.go
    hash: 1cc3100e73296aab
  - path: internal/generate/cache_lab_c4_test.go
    hash: 1e45bb4bebff2b09
  - path: internal/store/multiproc_test.go
    lines: 18-27
    hash: bb1931383d87d968
    anchor: 8598d28f3d73f8d4
  - path: .github/workflows/ci.yml
    lines: 10-78
    hash: 68017ebdcdd2523d
    anchor: 8b52ed5f84be1892
related:
  - architecture
  - overview
  - modules/store
  - modules/generate
  - modules/engine
  - modules/fsx
  - modules/observe
basis: source
managed: true
origin:
  by: agent:neon
  commit: 409fcd46b66e42cbb6c43867da3752ff6bd8a3e9
  at: "2026-12-04T04:16:03Z"
scope_state:
  files: 101
  hash: c8119bc544aeb834
---

## Approach and conventions

Tests use only the standard `testing` package — there is no third-party test
framework in `go.mod:1-10`. Every test is deterministic and offline: no
network, no paid model endpoint, no wall-clock sleeps for synchronisation, no
state outside `t.TempDir()`, and no dependence on the developer's `~/.agents`,
git config, global RepoWiki home or branch names; tests use `internal/testenv`
(`CONTRIBUTING.md:53-59`). Model endpoints use `httptest` servers and agent
executors use fake executables (`CONTRIBUTING.md:53-55`).

Tests requiring git skip when absent (`internal/testenv/testenv.go:59-63`,
`tests/e2e/e2e_test.go:80-84`).

## Layout

| Location | What it covers |
|---|---|
| `internal/<pkg>/*_test.go` | unit tests colocated with packages |
| `internal/observe/` | bounded ordered event delivery, terminal receipts, rooted log caps and rotation, route-bound pricing, and TTY/plain output |
| `internal/fsx/fsx_test.go`, `ignore_test.go` | path cleaning, symlink refusal, Windows aliases, 10-tier ignore precedence, `!` negations, Monorepo/worktree rules, non-overridable security hard limits, `BenchmarkIgnoreEngineExplain` |
| `internal/llm/client_test.go`, `responses_test.go`, `cache_meter_test.go`, `epoch_prefix_test.go` | Chat Completions and Responses API wire formats, HTTP compression negotiation, DeepSeek/Anthropic/OpenAI cache & reasoning fields, missing vs explicit-zero telemetry, token-weighted cold/hot cache rates, capability-gated cache params, prompt/tool determinism, final-turn `tool_choice: "none"`, append-only history, and explicit Context Epoch Reset |
| `internal/userconfig/userconfig_test.go`, `cache_pricing_test.go` | named `executors:` profiles, `default_executor`, `cache:` and `pricing:` validation, recommended Codex Luna default vs native inheritance, `RWIKI_LLM_*` isolation, legacy fallbacks, layered budget resolution, `AllAPIKeyEnvs` |
| `internal/engine/` | submission lifecycle (`engine_test.go`), retrieval (`search_read_test.go`), status/verify/plan (`status_plan_test.go`), and ignore-rule citation invalidation (`ignore_invalidation_test.go`) |
| `internal/generate/` | embedded and external lifecycle, trusted prompt roles, shared-budget pilot fixtures, scheduler and JSONL ledger, offline Mock Cache Lab, and process-group cancellation |
| `internal/evidence/evidence_test.go`, `git_test.go` | freshness states, non-retroactive bare prose resolution, anchors, scope drift, branch/worktree behaviour, and fuzz anchoring |
| `skills/embed_test.go`, `internal/skillinstall/` | embedded `rwiki` Skill maintenance policy contract and manifest-safe skill installation |
| `internal/store/multiproc_test.go`, `internal/flock/flock_test.go` | multi-process atomic publication and OS lock release on process crash |
| `tests/e2e/` | `rwiki` subprocesses: flags and exit codes, evidence and publication, worktree and hooks, output framing, payload-safe logging, and strictly read-only history |
| Contract A–H | Rooted knowledge, Git path fidelity, raw fingerprints, wire admission, trusted prompt roles, observable accounting, durable run evidence and read-only observation. See `docs/audit/CACHE_REMEDIATION.md` for regression entry points. |
| `tests/bench/bench_test.go` | cold load/index, search, status, plan, and `BenchmarkIgnoreWalk` over 1k/5k files |
| `benchmarks/agent-ab/main_test.go` | offline end-to-end verification of the 10-task A/B harness |

## Test helpers and fakes

- `internal/testenv.Isolate(t)` points `RWIKI_HOME` and `RWIKI_CONFIG` at
  `t.TempDir()`, neutralises `GIT_CONFIG_GLOBAL`, and clears `RWIKI_LLM_*` and
  `RWIKI_EXECUTOR` (`internal/testenv/testenv.go:17-29`).
- **Fake model servers & Mock Cache Lab.** `internal/llm/client_test.go:19-43`
  and `internal/llm/responses_test.go` validate `/chat/completions` and
  `/responses` wire shapes via `httptest`; `internal/generate/cache_lab_test.go`
  simulates cache/prefill, not actual provider throughput or tokenization.
  C4 synchronizes the initial cold lookups and cache fill and logs each
  settled request (`internal/generate/cache_lab_c4_test.go`).
- **Fake agents.** `tests/e2e/e2e_test.go` builds the real `rwiki` binary and
  re-executes the test binary for the stand-in agent.
- **Multi-process storage.** `internal/store/multiproc_test.go:18-27` spawns
  concurrent child publishers while checking readers never observe partial files.

## Commands and CI

```bash
gofmt -l .
go vet ./...
go build ./...
go test -count=1 ./...
go test -count=1 -race ./...
go test -run '^$' -bench . -benchmem ./tests/bench/
```

CI executes `gofmt`, `go vet`, `go build`, `go test`, `go test -race`
(Linux/macOS), a 1x benchmark smoke run on Linux, and a 6-target
`CGO_ENABLED=0` cross-compile matrix for `cmd/rwiki`
(`.github/workflows/ci.yml:10-78`).
