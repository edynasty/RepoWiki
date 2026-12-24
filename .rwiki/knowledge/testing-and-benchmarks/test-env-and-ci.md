---
schema: 1
id: testing-and-benchmarks/test-env-and-ci
kind: testing
title: Test Environment and CI Pipeline
summary: Documents the internal/testenv isolation helpers, the GitHub Actions CI and release workflows under .github/workflows/, and the offline test-layer architecture and known gaps from docs/TEST_STRATEGY.md. Read before writing tests that touch git or RepoWiki state, editing CI jobs, or interpreting platform verification coverage.
tags:
  - testenv
  - isolation
  - ci
  - github-actions
  - cross-compile
  - release
  - test-strategy
  - gaps
scope:
  - /internal/testenv/
  - /.github/workflows/
sources:
  - path: internal/testenv/testenv.go
    lines: 1-29
    hash: c2217f6efe857971
    anchor: 61defc061d5b511e
  - path: internal/testenv/testenv.go
    lines: 17-29
    hash: c2217f6efe857971
    anchor: 0945d44d93581465
  - path: internal/testenv/testenv.go
    lines: 31-43
    hash: c2217f6efe857971
    anchor: 59cbba5f7499cb88
  - path: internal/testenv/testenv.go
    lines: 45-57
    hash: c2217f6efe857971
    anchor: 6d8d7cdcd251ef30
  - path: internal/testenv/testenv.go
    lines: 59-74
    hash: c2217f6efe857971
    anchor: e6f83c99e7aa3609
  - path: internal/testenv/testenv.go
    lines: 76-85
    hash: c2217f6efe857971
    anchor: 4fb3db48073e2619
  - path: internal/testenv/testenv.go
    lines: 87-106
    hash: c2217f6efe857971
    anchor: e2fc50083f7261fe
  - path: internal/testenv/testenv.go
    lines: 59-85
    hash: c2217f6efe857971
    anchor: 779ce58e1120bb99
  - path: .github/workflows/ci.yml
    lines: 1-20
    hash: 68017ebdcdd2523d
    anchor: e603b7a11a8136f5
  - path: .github/workflows/ci.yml
    lines: 22-53
    hash: 68017ebdcdd2523d
    anchor: 9a29c09775888d71
  - path: .github/workflows/ci.yml
    lines: 55-78
    hash: 68017ebdcdd2523d
    anchor: 71c469a8ab6c5715
  - path: go.mod
    hash: efe628a25faa9dba
  - path: .github/workflows/release.yml
    lines: 1-34
    hash: d47053593cf36e94
    anchor: a14a524450de7b9d
  - path: docs/TEST_STRATEGY.md
    lines: 7-22
    hash: d700339141c9fdb3
    anchor: 5b6ec7d499314a11
  - path: docs/TEST_STRATEGY.md
    lines: 24-40
    hash: d700339141c9fdb3
    anchor: d6ba1288a4179b30
  - path: docs/TEST_STRATEGY.md
    lines: 42-66
    hash: d700339141c9fdb3
    anchor: 053126693fca6eed
  - path: docs/EVALUATION.md
    hash: 084e91ed9dc90d6c
  - path: docs/TEST_STRATEGY.md
    lines: 68-78
    hash: d700339141c9fdb3
    anchor: d6d332589066cf97
  - path: docs/TEST_STRATEGY.md
    lines: 80-98
    hash: d700339141c9fdb3
    anchor: 84e3d309dde1e24c
related:
  - testing-and-benchmarks
  - skills-workspace-export/multi-repo-workspaces
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T061529Z-02d487
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:17:48Z"
scope_state:
  files: 4
  hash: 1fd5e197179325dc
---

## Package internal/testenv

`internal/testenv` builds throwaway git or plain directories, redirects
RepoWiki user state to a temporary home, and opens an `engine.Engine` for tests
(`internal/testenv/testenv.go:1-29`). It has six exported helpers, all taking
`testing.TB` and calling `t.Helper()`:

| Helper | Behavior | Source |
|---|---|---|
| `Isolate(t)` | Allocates `t.TempDir()`, sets `RWIKI_HOME` to it, sets `RWIKI_CONFIG` to `<home>/config.yaml`, sets `GIT_CONFIG_GLOBAL` to `os.DevNull`, clears `RWIKI_LLM_BASE_URL`, `RWIKI_LLM_MODEL`, `RWIKI_LLM_API_KEY`, `RWIKI_LLM_PROTOCOL`, `RWIKI_LLM_REASONING_EFFORT`, and `RWIKI_EXECUTOR` to `""`, and returns `home`. | `internal/testenv/testenv.go:17-29` |
| `Write(t, dir, files)` | Converts slash-separated keys with `filepath.FromSlash`, creates parent directories with mode `0o755`, and writes file contents with mode `0o644`. | `internal/testenv/testenv.go:31-43` |
| `Git(t, dir, args...)` | Runs `git` in `dir` with `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_SYSTEM` set to `os.DevNull` and author/committer identity fixed to `test <test@example.com>`; fails via `t.Fatalf` with combined output on error and returns trimmed stdout. | `internal/testenv/testenv.go:45-57` |
| `GitProject(t, files)` | Skips via `t.Skip("git not available")` if `git` is missing from `PATH`, resolves symlinks on `t.TempDir()` via `filepath.EvalSymlinks` when successful, runs `git init -q -b main`, writes `files`, stages with `git add -A`, and commits `"initial"`. | `internal/testenv/testenv.go:59-74` |
| `PlainProject(t, files)` | Creates a symlink-resolved `t.TempDir()` and calls `Write`, with no version control. | `internal/testenv/testenv.go:76-85` |
| `Open(t, dir)` | Calls `project.Discover(context.Background(), dir)`, initializes via `p.Init(project.InitOptions{})` if `!p.Initialized`, opens with `engine.OpenProject(p)`, and registers `t.Cleanup(func() { e.Close() })`. | `internal/testenv/testenv.go:87-106` |

## Isolation Boundaries and Pitfalls

- `Isolate` does not clear `HOME`, `XDG_CONFIG_HOME`, or `GIT_CONFIG_SYSTEM`,
  and does not export `GIT_AUTHOR_*` or `GIT_COMMITTER_*` into the test process
  (`internal/testenv/testenv.go:17-29`). Those git variables are appended only
  by `Git` on each subprocess invocation (`internal/testenv/testenv.go:45-57`).
  Tests that spawn `git` or the `rwiki` binary directly must set any extra
  isolation themselves (see `testing-and-benchmarks` for the E2E harness).
- `Open` does not call `Isolate`, so tests that need an isolated `RWIKI_HOME`
  and `RWIKI_CONFIG` must call `Isolate(t)` beforehand
  (`internal/testenv/testenv.go:87-106`).
- `GitProject` skips when `git` is absent rather than failing
  (`internal/testenv/testenv.go:59-74`).
- `GitProject` and `PlainProject` resolve symlinks on `t.TempDir()` so path
  confinement checks compare canonical paths
  (`internal/testenv/testenv.go:59-85`).

## CI and Release Workflows

```mermaid
flowchart LR
  Push["push / pull_request"] --> Test["test (ubuntu, macos, windows)"]
  Push --> Cross["cross-compile (ubuntu-latest)"]
  Test --> Core["gofmt, go vet, go build, go test"]
  Core --> Race["go test -race (non-Windows)"]
  Core --> Smoke["benchtime 1x ./tests/bench/ (Linux)"]
  Cross --> Bins["dist-cross/rwiki_<os>_<arch>[.exe] (6 targets)"]
  Tag["push tags v*"] --> Rel["release.yml: goreleaser v2"]
```

`.github/workflows/ci.yml` runs on every `push` and `pull_request` with
`permissions: contents: read` (`.github/workflows/ci.yml:1-20`). It defines two
independent jobs:

- **`test` matrix** (`fail-fast: false`, `defaults.run.shell: bash`) across
  `ubuntu-latest`, `macos-latest`, and `windows-latest`
  (`.github/workflows/ci.yml:1-20`). Each runner checks out with
  `actions/checkout@v4`, installs Go via `actions/setup-go@v5` with
  `go-version-file: go.mod` and `cache: true`, and runs:
  1. `gofmt -l .` (exits 1 and prints offending files if non-empty).
  2. `go vet ./...`.
  3. `go build ./...`.
  4. `go test ./...`.
  5. `go test -race ./...` when `runner.os != 'Windows'`.
  6. `go test -run '^$' -bench . -benchtime 1x ./tests/bench/` when
     `runner.os == 'Linux'` (`.github/workflows/ci.yml:22-53`).
- **`cross-compile`** on `ubuntu-latest` uses the same checkout and Go setup
  actions, then builds `./cmd/rwiki` with `CGO_ENABLED=0` and
  `-trimpath -buildvcs=false` for six targets (`linux/amd64`, `linux/arm64`,
  `darwin/amd64`, `darwin/arm64`, `windows/amd64`, `windows/arm64`), writing
  `dist-cross/rwiki_<goos>_<goarch>` (plus `.exe` on Windows) without
  uploading artifacts (`.github/workflows/ci.yml:55-78`).

The sibling workflow `.github/workflows/release.yml` triggers only on pushed
`v*` tags with `permissions: contents: write`. Its `goreleaser` job on
`ubuntu-latest` checks out full history (`fetch-depth: 0`), sets up Go from
`go.mod`, and runs `goreleaser/goreleaser-action@v6` (`version: '~> v2'`,
`args: release --clean`) with `GITHUB_TOKEN`; a commented placeholder notes
optional `HOMEBREW_TAP_GITHUB_TOKEN` support (`.github/workflows/release.yml:1-34`).

## Offline Test-Layer Architecture

`docs/TEST_STRATEGY.md` defines three core principles: assert only observable
behavior (CLI output, exit codes, files, freshness states, model/agent inputs),
never hit the network or a real model, and keep offline, fake-model, and
real-model results separate (`docs/TEST_STRATEGY.md:7-22`). All layers below
run under `go test ./...` (280 top-level `Test`, `Fuzz`, and `Benchmark`
functions at the time `docs/TEST_STRATEGY.md` was written)
(`docs/TEST_STRATEGY.md:24-40`):

- **Unit**: per-package `*_test.go` contracts covering path confinement and
  ignore-policy precedence, executor profiles and budget layering, immediate
  ignore-rule invalidation, entry parsing/validation, evidence anchoring and
  drift, BM25F indexing, atomic store/locking, planning, git plumbing, hooks,
  skills, export, secrets, project discovery, and engine operations.
- **Model client (`httptest` wire tests)**: local HTTP fakes for both
  `openai-chat` (`/chat/completions`) and `openai-responses` (`/responses`)
  multi-turn tool loops, reasoning preservation, truncation rejection, retries,
  metering modes, compaction, and budget checks.
- **Generation (fake agent CLIs)**: end-to-end runs against scripted stand-ins
  for Codex/OMP command construction, JSONL usage parsing, subprocess env
  stripping (`RWIKI_LLM_*` and `api_key_env`), single-round repair, concurrent
  source-edit rejection, resume, and process-group kill on timeout/cancel.
- **CLI end to end**: drives the built `rwiki` binary over lifecycle, error
  contracts, `explain-path`, named executor profiles, plain and git repos,
  hooks authority, resume, security boundaries, skills, workspaces, and doctor.
- **Concurrency**: multi-process store publishing, whole-entry concurrent
  readers, single active generation run, and human-edit-wins checks under
  `-race` in CI.
- **Crash recovery**: committed vs. uncommitted vs. corrupt transaction records,
  atomic single-file writes, and stale lock release.
- **Property / fuzz**: `FuzzClean`, `FuzzCompileGlob`, `FuzzParseRender`, and
  `FuzzAnchorSurvivesInsertions`. Seed corpora run in every `go test`; fuzzing
  found a `\r\r\n` round-trip defect fixed in `knowledge.Parse` and retained
  under `internal/knowledge/testdata/fuzz/` (`docs/TEST_STRATEGY.md:42-66`).
- **Security regressions**: rejects symlink escapes, `..`/absolute paths,
  excluded/secret files, hard-limit negation attempts, pasted secrets, and
  traversing entry IDs with stable reason codes.
- **Benchmarks**: engine micro-benchmarks (`tests/bench/`), ignore-engine
  explain benchmark, and offline suites under `benchmarks/`.

`docs/TEST_STRATEGY.md` also documents offline validation of the
`benchmarks/agent-ab` harness with stand-in agent CLIs; real-model runs live in
`docs/EVALUATION.md` and require owner authorization
(`docs/TEST_STRATEGY.md:68-78`). See `testing-and-benchmarks` for E2E harness
mechanics, benchmark suite details, and local `go test` / `-fuzz` commands.

## Known Gaps

Explicitly listed as unverified or partial in `docs/TEST_STRATEGY.md:80-98`:

- **`internal/workspace`** has no package-level unit tests; coverage comes only
  from CLI E2E tests (`TestWorkspace`, `TestWorkspaceMembershipSyncsRootPolicy`)
  (see `skills-workspace-export/multi-repo-workspaces`).
- **Windows runtime**: `flock_windows.go`, `proc_windows.go`, and
  `detach_windows.go` are compiled by `cross-compile`, but the Windows CI job
  had not run yet because the repository had not been pushed; marked
  **UNVERIFIED** until the first CI run.
- **External executors**: the RC described in `docs/TEST_STRATEGY.md` uses
  scripted stand-ins; historical OMP and Codex observations apply only to
  their recorded commits (Codex initial creation was rejected, and other
  presets were not run live).
- **Direct API providers**: both protocols have local HTTP wire tests and
  historical live runs, but that RC was not re-run against a live provider.
- **Large-repo hook timing**: the "hooks exit in milliseconds" property is
  measured only on small test repositories.
