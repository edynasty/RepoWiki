# Test strategy

What is tested, at which layer, and what is not. Every claim here is about
tests that exist in this repository; anything not covered is listed under
[Gaps](#gaps) rather than implied.

## Principles

- Tests check behaviour a user or an agent can observe: CLI output and exit
  codes, files on disk, freshness states, what a model or agent receives.
  Wiring, defaults and source text are not asserted.
- No test reaches the network or a real model. Model behaviour is played by a
  local `httptest` server that speaks both the OpenAI Chat Completions
  (`/chat/completions`) and OpenAI Responses API (`/responses`) wire formats;
  coding agents are played by small scripts that behave like a headless
  agent CLI (they read the prompt and write or print an entry).
- Every test builds its own temporary project, home directory and git
  configuration (`internal/testenv`): no test reads the developer's
  `~/.gitconfig`, installed skills or hooks.
- Offline results, results with fake models, and results with real models
  are reported separately. Real-model results live only in
  [EVALUATION.md](EVALUATION.md), and only for runs that actually happened.

## Layers

`go test ./...` runs all of them except fuzzing beyond the seed corpus. At
the time of writing there are 280 top-level `Test`, `Fuzz` and `Benchmark`
functions (`grep -c '^func \(Test\|Fuzz\|Benchmark\)'` over `*_test.go`).

| Layer | Where | What it establishes |
|---|---|---|
| Unit | `internal/*/..._test.go`, incl. `internal/fsx/ignore_test.go`, `internal/userconfig/userconfig_test.go`, `internal/engine/ignore_invalidation_test.go`, `internal/hooks/hooks_test.go`, `internal/skillinstall/skillinstall_test.go`, `internal/export/export_test.go` | Each package's contract in isolation: path confinement and the Universal Ignore Policy Engine (`fsx/fsx_test.go`, `fsx/ignore_test.go`: gitignore/ripgrep syntax, 10-tier precedence, optional `ignore_files`, Git-tracked vs RepoWiki exclusion, non-overridable Phase 1 security hard limits, Monorepo parent inheritance), named `api`/`agent` executor profiles, validation, legacy compatibility and budget layering (`userconfig/userconfig_test.go`), immediate citation invalidation when ignore rules change (`engine/ignore_invalidation_test.go`: `stale`, `source_excluded`, refresh plan, submit rejection), entry parsing/rendering/validation (`knowledge`), freshness states, anchors and scope drift (`evidence`), BM25F ranking and section search (`index`), atomic publication and locking (`store`, `atomicfs`, `flock`), task planning (`plan`), git plumbing incl. non-ASCII paths, merges and worktrees (`gitx`), hook installation/local-config authority (`hooks`), skill manifest safety (`skillinstall`), export pruning (`export`), secret detection (`secrets`), project discovery and init (`project`), engine operations (`engine`). |
| Model client | `internal/llm/client_test.go`, `internal/llm/responses_test.go` | Wire format of multi-turn tool calls for both `openai-chat` (`/chat/completions`, incl. `reasoning_effort` and `reasoning_content` preservation across tool turns) and `openai-responses` (`/responses`, stateless tool loop and `incomplete`/`max_output_tokens` truncation rejection), usage accounting per real HTTP request, honest token metering modes (`exact`, `estimated`, `observed`, `unmeasured`, and `tokenBudgetEnforced`), retry and `Retry-After` semantics, budget checks before sending, truncated (`finish_reason: length`) answers rejected, step limit, transcript compaction. |
| Generation | `internal/generate/run_test.go`, `run_unix_test.go`, `executor_profiles_test.go` | Direct API (`openai-chat` and `openai-responses`) and Agent CLI executors end to end against fakes: Codex and OMP command building (`-m`, `-c model_reasoning_effort=...`, `-p`; `--model`, `--thinking`, `--profile`) and JSONL usage parsing (`codex-json`, `omp-json`), observed post-hoc metering + subprocess env isolation (stripping `RWIKI_LLM_*` and `api_key_env`), publish only validated entries, one repair round for a rejected entry, sources edited while an entry is written are not published, budgets stop a run and a rerun resumes, one run at a time, agent failures (non-zero exit, output without an entry, agents that modify the work tree, timeout and cancellation killing the agent's whole process group: `TestAgentTimeoutKillsProcessGroup`, `TestAgentCancelKillsProcessGroup`). |
| CLI end to end | `tests/e2e/e2e_test.go`, `cli_contract_test.go`, `hooks_contract_test.go`, `export_contract_test.go`, `skills_contract_test.go`, `workspace_contract_test.go` | The built `rwiki` binary driven as a user or agent would: quick-start lifecycle (init, plan, submit, overview, search, read, sources, verify, export), the error contract (JSON errors, exit codes, root discovery from subdirectories), `rwiki explain-path` diagnostics and immediate ignore-rule invalidation (`TestExplainPathAndIgnoreInvalidationCLI`), named executor profile config/selection and honest unmeasured metering (`TestNamedExecutorProfilesCLI`), plain non-git directories, git lifecycle (commits, branch switches, amend/rebase via `post-rewrite`, renames, linked worktrees), hook installation policy (`core.hooksPath`, `rwiki.autoupdate` per-repo authority, shared and versioned hook directories, restoring the user's hook byte for byte), interrupted generation resuming, security boundaries, skills install/uninstall, workspaces, doctor. |
| Concurrency | `internal/store/multiproc_test.go`, `TestConcurrentReadersSeeWholeEntries`, `TestOneRunAtATime`, `TestConcurrentEditWins` | Several OS processes publishing at once never lose or interleave entries; readers never see a half-written entry; a second generate is refused while one runs; a person's concurrent edit wins over a model's write. Run under `-race` in CI. |
| Crash recovery | `internal/store/store_test.go`, `internal/atomicfs`, `internal/flock` | A publication interrupted after its transaction record was written is completed on the next open, an uncommitted one is discarded, a corrupt record is kept for inspection; single-file writes never leave partial content or temp files; a lock held by a process that dies is released. |
| Property / fuzz | `FuzzClean`, `FuzzCompileGlob` (`fsx`), `FuzzParseRender` (`knowledge`), `FuzzAnchorSurvivesInsertions` (`evidence`) | No cleaned path escapes the root; glob compilation never panics; any entry file that parses renders to a canonical form that round-trips; a cited block is always found again with identical text after lines are inserted around it. The seed corpus runs in every `go test`; longer runs are manual (below). |
| Security regression | `TestSecurityBoundaries`, `fsx` and `secrets` tests | Symlinks out of the project, `..` and absolute paths, excluded and secret files (as header sources and as body citations, plus Phase 1 hard-limit resistance against `!` negations and `include`), secrets pasted into bodies, ids that would traverse out of the knowledge directory: all refused with a stable reason code. |
| Benchmarks | `tests/bench/bench_test.go` (incl. `BenchmarkIgnoreWalk`), `internal/fsx/ignore_test.go` (`BenchmarkIgnoreEngineExplain`), `benchmarks/` | Index build, search, freshness, ignore-engine tree walks (`BenchmarkIgnoreWalk`), single-path ignore rule attribution (`BenchmarkIgnoreEngineExplain`), and CLI costs at 100 and 1,000 entries; SQLite driver comparison; retrieval quality (BM25F vs embeddings); citation anchoring replayed on real git histories. Results and decisions: [BENCHMARKS.md](BENCHMARKS.md). |

## Running

```bash
gofmt -l .                      # must print nothing
go vet ./...
go test ./...                   # everything above, about 1-2 minutes
go test -race ./...             # not on Windows
go test -run '^$' -bench . -benchtime 3x ./tests/bench/
go test -run '^$' -bench BenchmarkIgnoreEngineExplain ./internal/fsx/

# Longer fuzzing (manual; failures are written to testdata/fuzz/ and then
# run as regression cases by plain go test):
go test -run '^$' -fuzz FuzzParseRender -fuzztime 60s ./internal/knowledge/
go test -run '^$' -fuzz FuzzAnchorSurvivesInsertions -fuzztime 60s ./internal/evidence/
go test -run '^$' -fuzz FuzzClean -fuzztime 60s ./internal/fsx/
```

CI ([.github/workflows/ci.yml](../.github/workflows/ci.yml)) runs gofmt, vet,
build and tests on Linux, macOS and Windows, the race detector on Linux and
macOS, a one-iteration benchmark smoke test on Linux, and cross-compiles
`CGO_ENABLED=0` binaries for six targets.

Fuzzing has found one real defect so far: an entry body containing `\r\r\n`
rendered differently after a second round trip (fixed in `knowledge.Parse`;
the input is kept in `internal/knowledge/testdata/fuzz/`).

## Agent-level evaluation

Whether RepoWiki makes an agent better at real tasks cannot be shown by the
tests above. [EVALUATION.md](EVALUATION.md) reports the agent-in-the-loop
runs that happened and the design of the controlled study (agent reading
source directly vs. the same agent with RepoWiki). Its harness,
`benchmarks/agent-ab`, is itself tested offline: `go test
./benchmarks/agent-ab/` drives the whole pipeline (fixture, A/B isolation,
setup patches, grading, result files) with stand-in agent CLIs. Real runs
need model sessions, which are not started without the owner's
authorisation.

## Gaps

Known and deliberate; each is a candidate for future work, not a hidden
assumption.

- `internal/workspace` has no package-level unit tests; it is covered through
  the CLI end-to-end tests (`TestWorkspace`, `TestWorkspaceMembershipSyncsRootPolicy`).
- Windows: Windows-specific code (`flock_windows.go`, `proc_windows.go`,
  `detach_windows.go`) is compiled by the cross-compile job and tested only
  by the Windows CI job, which has not run yet (the repository has not been
  pushed). **UNVERIFIED** until the first CI run.
- External executors: this RC uses scripted stand-ins. Historical OMP and
  Codex observations apply only to their recorded commits and workflows;
  Codex initial creation was rejected, and other presets were not run live.
- Direct API: both protocols have deterministic local HTTP tests and
  historical targeted live results. This RC has not been re-run against a
  real provider. See [EVALUATION.md](EVALUATION.md) for versioned evidence.
- Hook timing in large repositories (the "hooks exit in milliseconds"
  property) is measured on small test repositories only.
