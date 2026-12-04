# Implementation plan

The phases of building RepoWiki as an independent project, what was done in
each, the evidence, and what is still open. Status values: **DONE** (verified
in this repository), **NOT RUN** (ready, needs an authorisation or account
action), **UNVERIFIED** (implemented, not exercised where it matters, for
example on a CI runner that has not run yet), **OPEN** (not done).

## Phase 0: discovery and baseline

| Item | Status | Evidence |
|---|---|---|
| Survey of repository-knowledge projects (licenses, maturity, mechanisms) | DONE | [docs/research/OSS_SURVEY.md](docs/research/OSS_SURVEY.md) |
| Survey of coding agents: skills, progressive loading, hooks, headless execution | DONE | [docs/research/AGENT_MECHANISMS.md](docs/research/AGENT_MECHANISMS.md) |
| Review of the baseline implementation, its tests rerun | DONE | [docs/audit/BASELINE_AUDIT.md](docs/audit/BASELINE_AUDIT.md) |
| Provenance and license audit | DONE | [docs/audit/PROVENANCE.md](docs/audit/PROVENANCE.md) |
| Baseline preserved read-only, independent repository | DONE | baseline archived with a SHA-256 manifest outside both trees; the original directory is untouched |
| Defect and gap list | DONE | `BASELINE_AUDIT.md` findings table |

Outcome: the baseline was classified as derived from a proprietary product's
schema, prompts and stage design, so no baseline code, schema, prompt or
stage name was carried over ([ADR 0001](docs/adr/0001-clean-room-rewrite.md)).

## Phase 1: architecture and experiments

| Item | Status | Evidence |
|---|---|---|
| Product goals frozen | DONE | [docs/PRODUCT_VISION.md](docs/PRODUCT_VISION.md) |
| Knowledge model: typed entries, basis, evidence, freshness | DONE | [docs/KNOWLEDGE_MODEL.md](docs/KNOWLEDGE_MODEL.md), `internal/knowledge` |
| Core contracts: CLI, entry format, error and exit codes | DONE | [docs/CLI.md](docs/CLI.md) |
| Storage experiment: SQLite drivers vs. plain files | DONE | `benchmarks/sqlite`, [BENCHMARKS.md](docs/BENCHMARKS.md) section 3, [ADR 0002](docs/adr/0002-files-as-the-knowledge-store.md) |
| Retrieval experiment: BM25F vs. local embeddings vs. hybrid | DONE | `benchmarks/retrieval`, BENCHMARKS section 4, [ADR 0003](docs/adr/0003-in-memory-bm25f-no-embeddings.md) |
| Freshness experiment: citation anchoring replayed on 5 real git histories | DONE | `benchmarks/anchoring`, BENCHMARKS section 5, [ADR 0004](docs/adr/0004-content-hash-freshness.md) |
| Model execution decoupled from the engine | DONE | [ADR 0005](docs/adr/0005-executors-decoupled-from-the-engine.md), `internal/generate` |
| Independent `rwiki` CLI/runtime namespace (ADR-0008) | DONE | [ADR 0008](docs/adr/0008-rwiki-cli-and-runtime-namespace.md), `cmd/rwiki`, `skills/rwiki`, `.rwiki/` |
| Unified Executor Profile architecture (ADR-0009) | DONE | [ADR 0009](docs/adr/0009-unified-executor-profiles.md), `internal/userconfig`, `internal/llm`, `internal/generate` |
| Universal Ignore Policy Engine (ADR-0010) | DONE | [ADR 0010](docs/adr/0010-universal-ignore-policy-engine.md), `internal/fsx`, `rwiki explain-path` |

## Phase 2: core implementation

| Item | Status | Evidence |
|---|---|---|
| Universal Ignore Policy Engine, path confinement, and non-overridable secret limits | DONE | `internal/fsx` (`doublestar/v4`), `internal/secrets`, `internal/fsx/ignore_test.go`, `TestSecurityBoundaries`, `TestExplainPathAndIgnoreInvalidationCLI` |
| Entry parsing, validation, canonical rendering | DONE | `internal/knowledge`, fuzzed (`FuzzParseRender`) |
| Evidence stamping, freshness, drift, and ignore invalidation | DONE | `internal/evidence`, `internal/engine/ignore_invalidation_test.go`, [INCREMENTAL_UPDATE.md](docs/INCREMENTAL_UPDATE.md) |
| Atomic multi-entry publication with crash recovery and locking | DONE | `internal/store`, `internal/atomicfs`, `internal/flock`, multi-process tests |
| Progressive retrieval L1-L4 with budgets | DONE | `overview`, `search`, `read`, `sources`; [PROGRESSIVE_LOADING.md](docs/PROGRESSIVE_LOADING.md) |
| Deterministic planner (modules, decisions, refresh, extend) | DONE | `internal/plan` |
| Unified Direct API executor (`openai-chat` + `openai-responses`, `reasoning_effort`, `reasoning_content`, layered budgets, honest metering) | DONE | `internal/llm`, `internal/generate`; `responses_test.go`, `executor_profiles_test.go` |
| CLI (`rwiki`) with JSON output, `explain-path`, `config`, stable error codes and exit codes | DONE | `cmd/rwiki`, `internal/cli`, `tests/e2e` |

## Phase 3: agent integration

| Item | Status | Evidence |
|---|---|---|
| One `rwiki` skill with progressively loaded references | DONE | `skills/rwiki/` |
| Installer for Codex, Claude Code, Gemini/Antigravity, OpenCode, OMP, Cursor; install, uninstall, status | DONE | `internal/skillinstall`, e2e tests in isolated homes |
| External agent mode: Interactive Skill (`plan`/`submit`) | DONE | dogfooded across rounds on this repository, [EVALUATION.md](docs/EVALUATION.md) section 1 |
| External agent mode: named Agent CLI profiles (`codex`, `omp`, `claude`, custom; auth inheritance without credential copy; JSONL observed usage; process-group cancel; `--model`/`--reasoning-effort` overrides) | DONE (OMP + Codex live) | tested offline with fake CLIs (`executor_profiles_test.go`, `TestModelAndReasoningEffortOverridesCLI`, `TestAgentCancelKillsProcessGroup`); `omp-flash` validated live in E2a (`EVALUATION.md` §3); `codex-cli 0.172.0` (`gpt-6-luna` / `medium`) validated live in E2b-1 & E2b-2 (`EVALUATION.md` §7.4) |
| Works without MCP or a daemon | DONE | every command is a short-lived process |

## Phase 4: continuous maintenance

| Item | Status | Evidence |
|---|---|---|
| Git hooks (`post-commit`, `post-merge`, `post-checkout`, `post-rewrite`), `# >>> rwiki >>>` markers, `rwiki.autoupdate`, foreign hooks preserved, `core.hooksPath`, worktrees | DONE | `internal/hooks`, [GIT_HOOKS.md](docs/GIT_HOOKS.md), e2e git lifecycle tests |
| Lazy mode (journal only) as default; auto mode only when enabled per repository | DONE | [ADR 0006](docs/adr/0006-hooks-record-updates-run-elsewhere.md) |
| Staleness without hooks, including uncommitted changes and ignore-rule invalidation | DONE | freshness computed at query time; `TestStatusReportsUncommittedChanges`, `TestIgnoreRuleInvalidatesCitedKnowledge` |
| Multi-repository workspaces | DONE | `internal/workspace`, `rwiki workspace` |
| Concurrency and crash-recovery tests | DONE | [TEST_STRATEGY.md](docs/TEST_STRATEGY.md) |

## Phase 5: validation and open-source readiness

| Item | Status | Evidence |
|---|---|---|
| Full offline test suite, race detector, cross-compilation, ignore benchmarks | DONE | `go test ./...`, `go test -race ./...`, six `CGO_ENABLED=0` targets, `BenchmarkIgnoreWalk`, `BenchmarkIgnoreEngineExplain` |
| Independent reviews (security, CLI contract, core) and fixes | DONE | fixes with regression tests in commit `2d26677` and `7bca89b` |
| `rwiki` naming migration + Unified Executor Profiles + Universal Ignore Policy Engine | DONE | ADRs 0008–0010, full regression suite, refreshed `.rwiki/knowledge/` |
| Historical A/B, API and External CLI evaluation | HISTORICAL (`83bfae1`, `63f3a0a`) | [EVALUATION.md](docs/EVALUATION.md) §2–7. R1/R2 targeted passes; E2b-2 incremental publish; E2b-1 create rejected; Skill maintenance remains live-incomplete. |
| Contract A–D follow-up to `b640914` | `RC_REMEDIATION_READY_FOR_INDEPENDENT_REVIEW` | `83f7411c`: bounded state publication/recovery, native Git paths, physical fingerprints, and dual-protocol cumulative settlement. [Neon handoff and remaining gates](docs/audit/RC_CONTRACT_REMEDIATION.md). No new paid runs or cache implementation. |
| README, contributing, security policy, changelog, third-party notices (`doublestar/v4` MIT added) | DONE | repository root (README clearly presents Mode A Interactive Skill / Mode B Codex CLI / Mode C Direct API) |
| CI and release workflows, GoReleaser, Homebrew formula generation | DONE / UNVERIFIED | `.github/workflows`, `.goreleaser.yaml`; awaiting Private repo switch before pushing candidate branch |
| Independent RC review & release | `08210ef`: **`RC_FIX_REQUIRED`** | No push, tag or release. A new local candidate requires independent re-review. |

## Owner decisions and gates

1. **Naming (`Q3=B`) — RESOLVED.** Brand stays **RepoWiki** (`github.com/edynasty/RepoWiki`); CLI, Skill, directory, env vars, and hooks migrated to `rwiki` / `.rwiki` / `RWIKI_*` (ADR-0008).
2. **Private CI push (`Q1=C`) — NOT RUN THIS ROUND.** Do not push without confirmed private visibility and Owner authorization. Three-OS GitHub Actions CI and GoReleaser check remain pending.
3. **Historical allocation:** E0–E3 ~$3.0203 uniform zero-cache reference vs $4.25; R1–R3 $0.2649 vs $0.60. Actual bills unverified. E2b used two Codex subscription launches. Reuse historical records; combine any future authorized targeted live checks with the final cache optimization candidate.

## Known limits

Recorded where they belong rather than hidden:

- Freshness detects changed or excluded evidence, not wrong claims: an entry
  that was wrong when written stays fresh ([KNOWLEDGE_MODEL.md](docs/KNOWLEDGE_MODEL.md);
  the A/B task `misleading-fresh-knowledge` measures the effect).
- Renamed files are reported as missing, not followed (BENCHMARKS section 5).
- Search is keyword-based; queries in a language other than the knowledge's
  must be translated by the agent (BENCHMARKS section 4).
- External Agent CLI exclusion prompts are prompt-level guidance only, not an
  OS sandbox ([SECURITY_MODEL.md](docs/SECURITY_MODEL.md)).
- Windows-specific code is cross-compiled locally; its tests run only in the
  Windows CI job, which has not run yet (TEST_STRATEGY, Gaps).
- Cache-aware execution and runtime observability: see the
  [CA-01–CA-17 remediation and independent review handoff](docs/audit/CACHE_REMEDIATION.md).
  The [live pilot](docs/EVALUATION.md#10-minimal-live-evaluation--not-run) requires
  separate authorization. Both stable hot-cache targets remain `NOT RUN`:
  DeepSeek V4.1 Flash ≥99% and GPT-6 Luna ≥98%.

Phase II correctness follow-up: `fb1c6a7` was not accepted. Citation
scope, fact inheritance, reply-context evidence, and A/B reporting must be
reviewed on the replacement candidate by Neon. Historical measurements are
separate from the new offline runs; live R5 and release remain unauthorized.
