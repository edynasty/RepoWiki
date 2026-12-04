# RepoWiki Release Candidate Independent Review Dossier

**Prepared:** 2026-12-02  
**Preserved History Baselines:** `a132738` (initial RC) → `83bfae1` (`rwiki` namespace, Unified Executor Profiles, Universal Ignore Policy Engine) → `ed9f638` (E0–E3 live evidence) → `4830304` (F1–F6 convergence) → `63f3a0a` (frozen pre-regression candidate: `--model`/`--reasoning-effort`, Codex Luna default, observed telemetry — evaluated live in R1–R3 & E2b)  
**Audit disposition of `08210ef`, `2045c5d`, & `10c701c`:** `08210ef` was marked `RC_FIX_REQUIRED`. Independent reviewer Neon audited `2045c5da3861e5b6b646ace5f9d10609bb2bfc60`, closed **RC-01, RC-04, RC-05, RC-06**, marked **RC-02** and **RC-03** `PARTIALLY_FIXED`, identified **NEW-01–NEW-05**, and returned `RC_FIX_REQUIRED`. GPT-6.2 Sol then independently audited `10c701ce9ab7cbd4fff31de4edbd5914f098985a`, identified **FINAL-01–FINAL-04**, and returned `RC_FIX_REQUIRED`.
**Current remediation candidate:** `RC_REMEDIATION_READY_FOR_INDEPENDENT_REVIEW` on `fix/rc-independent-audit`. The independent `RC_FIX_REQUIRED` verdict at `b640914` still stands for that historical candidate. Production fixes and permanent tests are in `83f7411c`; see the [A–D handoff for Neon](RC_CONTRACT_REMEDIATION.md) for the original findings, red/green evidence, and repeatable offline commands. `main` remains `08210ef`. No final sign-off or release approval has been granted.

> [!IMPORTANT]
> This dossier assembles all 12 independent audit areas for the **independent
> review Agent**. It does **not** self-declare final RC acceptance. Live
> regressions R1–R3 and Codex CLI E2b-1/E2b-2 executed on frozen candidate
> **`63f3a0a`** (isolated `4830304` fixtures). Two tiny deterministic fixes
> surfaced by those runs (`knowledge.IsEntryIDLink` from E2b-1 and 7 leftover
> `"rwiki"` CLI hint strings from R1) were added post-Phase-D and are
> **offline-verified (`-race`) only** — never silently inheriting a live PASS
> claim. External CI (`3-OS GitHub Actions`, native Linux/Windows tests,
> `goreleaser check`) remains **PENDING** Owner's Private-repo switch and push
> authorization.

**Phase II follow-up:** The `fb1c6a7` independent verdict remains
`CACHE_PHASE_II_REVISE_REQUIRED` for that revision. Its S12 publication and
partial-run A/B summary cannot be used as acceptance evidence. For the
evidence contract and evaluation scope, see [Security model](../SECURITY_MODEL.md)
and [Evaluation](../EVALUATION.md). Neon is the independent reviewer for the
replacement; no live R5 or release is authorized here.

---

## 1. Codex CLI Real-World Compatibility Evidence (`codex-cli 0.172.0`)

Historical CLI observations on **`63f3a0a`** only: two authorized launches with read-only flags and no credential copying. The RepoWiki launch limit does not bound Codex's internal provider requests.

- **E2b-1 (Generation, zero-config `--executor codex` → `gpt-6-luna` / `medium`, `modules/plan`):**
  - Codex CLI inherited auth cleanly, ran read-only (work tree 100% clean), executed 1 inner turn / 3 tool calls (`52,401` prompt / `34,176` cached = 65.2% / `1,474` completion, `45.2s`), reported `tokenMetering: observed`, `tokenBudgetEnforced: false`, `budgetNote`, `profileSource: recommended`, `requestedModel: gpt-6-luna`, `requestedReasoningEffort: medium`, and omitted `observedModel` honestly (since `codex-cli 0.172.0` JSONL does not emit a `model` field).
  - Attempt 1 draft was rejected by deterministic validation strictly because the model wrote Markdown cross-links to sibling knowledge entries (`[modules/fsx](modules/fsx)`, `[modules/knowledge](modules/knowledge)`), and `--max-requests 1` halted cleanly without unauthorized retries.
  - Deterministic parser fix (`knowledge.IsEntryIDLink` + `evidence.Checker` + prompt guidance) landed post-Phase-D and passed offline `-race` tests (`TestResolveIgnoresNewlyCreatedBareProseMentions`); not re-run live.
- **E2b-2 (Incremental Update, `--executor codex --model gpt-6-luna --reasoning-effort medium`, `modules/export`):**
  - Controlled commit adding `Options.SkipPrune` to `internal/export/export.go` made ONLY `modules/export` stale (`modules/evidence` stayed fresh via line-anchor relocation); `rwiki update --dry-run` planned 1 task (`refresh modules/export`).
  - Published on **Attempt 1 (`exit 0`, `53.8s`)**: 1 CLI spawn, 1 observed inner turn, 3 observed tool calls, `82,688` prompt (`64,896` cached = 78.5%) / `1,911` completion tokens.
  - `git status --porcelain` showed ONLY `M .rwiki/knowledge/modules/export.md` (0 source edits, 29 other entries untouched); `rwiki verify --strict` passed **`30 entries: 0 errors, 0 warnings, 0 stale, 0 unknown`**.
- **Timeout & process-group cancellation:** Verified offline with `-race` (`TestAgentTimeoutKillsProcessGroup`, `TestAgentCancelKillsProcessGroup` in `internal/generate/run_unix_test.go`).

---

## 2. GPT-6 Luna Model Identification & Quality Assessment

- **Requested model and catalog ID:** **`gpt-6-luna`**, effort **`medium`**; the server model was unreported in both historical runs. The local CLI catalog is not proof of the serving model.
- **Recommended default:** a configuration choice, not a demonstrated quality or price comparison. Creation was rejected, follow-on parser fix is offline-only, and the incremental fixture published.
- **Factual source-vs-knowledge audit (E2b-2):** Line-by-line comparison of `git diff .rwiki/knowledge/modules/export.md` against the `Options.SkipPrune` source diff confirmed accurate `summary`, `Options{Dir, Format, Force, SkipPrune}` (`export.go:57-65`), `prune` skip guard (`export.go:61-64`, `:173-176`), updated Pitfalls and Change checklist, and accurately shifted citations across the entire file in 53.8 s / 1,911 output tokens.

---

## 3. CLI `--model` & `--reasoning-effort` Override Verification

- **Frozen 5-level precedence** (`internal/userconfig/userconfig.go`, `internal/cli/commands_generate.go`):
  1. CLI `--model` / `--reasoning-effort`
  2. Applicable env overrides (`RWIKI_LLM_MODEL` / `RWIKI_LLM_REASONING_EFFORT` — strictly scoped to `type: api`; NEVER leaking into `type: agent`)
  3. Selected Executor Profile (`executors.<name>`)
  4. Global default / legacy `model:`
  5. Built-in recommended `codex` default (`gpt-6-luna` / `medium`, only when `executors.codex` is unconfigured) or Agent CLI native default (`codex-native` / `agent:<preset>`)
- **Offline `-race` evidence:** `TestCodexRecommendedDefaultNativeInheritanceAndPrecedence` (`internal/userconfig`), `TestBuildAgentSpecCapabilitiesAndNoSilentIgnore`, `TestParseCodexAndOMPTelemetry`, `TestDirectAPIObservedModelDistinctFromRequested` (`internal/generate`), and `TestModelAndReasoningEffortOverridesCLI` (`tests/e2e`) verify:
  - User-configured `executors.codex` always overrides the recommended default; `codex-native` and `agent:codex` omit `-m` and `model_reasoning_effort` to inherit `~/.codex/config.toml` natively.
  - Unsupported overrides (`agy`/`cursor` `--model`/`--reasoning-effort`, `claude`/`opencode` `--reasoning-effort`, custom `command:` overrides, leading `-` flag injection, unknown executor names) fail loudly (exit 2) — zero silent ignoring or fallback.
  - Reports explicitly separate `profileSource`, `requestedModel`, `requestedReasoningEffort`, `observedModel`, and CLI invocations (`requests`) vs `observedModelRequests`.

---

## 4. F1–F6 Historical Evidence and Scope

Full root-cause, fix-location, and raw metrics table in [EVALUATION.md](../EVALUATION.md) §6–7:

| ID | Summary | Historical Live Run (`63f3a0a`) | Offline `-race` Tests | Evidence Boundary |
|---|---|---|---|---|
| **F1** | Direct API HTTP compression (`DisableCompression`, default `Accept-Encoding: identity`, bounded gzip decode), `"stream": false`, `CachedTokens` + `ObservedModel` | **PASS (R1):** 13/13 HTTP 200 on `/v1/responses` with **zero custom headers**, `176,384` cached tokens | `TestHTTPCompressionNegotiationAndEdgeCases`, `TestDirectAPIObservedModelDistinctFromRequested` | **VERIFIED LIVE + OFFLINE** |
| **F2** | Line-oriented fence-aware `ExtractEntry` parser | **PASS (R1):** Published `decisions/0008` Attempt 1 with 2 inline `=== BEGIN RWIKI ENTRY ===` quotes in body | `TestExtractEntry` (20 cases) | **VERIFIED LIVE + OFFLINE** |
| **F3** | Scope-focused citation briefs, bounded tool loops, partial generation accounting | **R2:** `modules/export` published with 22 citations (vs 65 rejected in E1a), 7 HTTP attempts, 48.2s | `TestPartialGenerationAccountingAndResume`; see RC-06 for compaction/read tests | Targeted live result only, not full generation or validation of the new deduplication |
| **F4** | Mask inline code spans before link scan, skip template placeholders & bare dotfiles, non-retroactive `Checker.Resolve`, + post-Phase-D `IsEntryIDLink` | **PASS (R2)** for `%s.md` / `<id>.md` / `` `[Title](id.md)` ``; post-Phase-D `IsEntryIDLink` **offline-verified only** | `TestCitationsEdges`, `TestResolveIgnoresNewlyCreatedBareProseMentions` | **VERIFIED LIVE (R2) + OFFLINE (incl. E2b-1 fix)** |
| **F5** | Skill policy: eager retrieval, restrained generation | R3 passed its task, −64.1% tokens vs old B and +28.0% vs old A; no Skill body read or `rwiki` call observed | `TestSkillMaintenancePolicyContract` | **`SKILL_MAINTENANCE_LIVE_VALIDATION_INCOMPLETE`** |
| **F6** | Task 08 Go method regex, command-position parsing and summary totals | R3 exercised summary rendering; no Skill or `rwiki` invocation was observed | `TestTask08ReadRegexVariants`, `TestExtractRwikiCallCommandPosition`, `TestReportDeltaPercentagePoints`, `TestQuestionModeCleanWorktreeEnforcement` | Supplementary regrade and scoped tests do not establish exact invocation counts or OS isolation |

---

## 5. Skill Maintenance Cost Comparison (Old vs New Task 04)

- **Old A (`83bfae1`):** PASS, `381,008` total (`27,609` uncached in / `347,008` cached / `6,391` out), `20` req, `36` tools, `87.6s`, `$0.0173` fitted (`$0.0264` cons.).
- **Old B (`83bfae1`):** PASS, `1,357,384` tokens. Unsolicited updates were observed; +976,376 is the total B−A token difference, not the measured cost of maintenance.
- **New B (`63f3a0a`/`4830304`):** PASS, **`487,866`** tokens. The Skill was installed, but neither reading its body nor `rwiki` calls were observed. Different fixture/runner versions and missing post-run freshness evidence preclude a causal claim. See [EVALUATION.md](../EVALUATION.md) §7.3.

---

## 6. Dual-Protocol Direct API Validation (`openai-chat` & `openai-responses`)

Historical generation or refresh evidence for both protocols on the operator gateway (`https://<operator-gateway>/v1`, host withheld) with `combo/deepseek-v4.1-flash` (`reasoning_effort: medium`), not live evidence on the remediation commit:
- **`openai-responses`:** E1-resp + E1b-resp (`83bfae1`) + **R1 (`63f3a0a`, default headers, 13 req, 0 fail, Attempt 1 publish, 75.0% exact observed cache)**.
- **`openai-chat`:** E1a + E1b-chat (`83bfae1`) + **R2 (`63f3a0a`, 7 req, 0 fail, Attempt 1 publish, 22 citations, 81.5% exact observed cache)**.
- **Estimated pre-request token reservation:** E1a stopped at 3,483,326 reported tokens against a 3,500,000 threshold. Reservations do not cap actual billed tokens or provider charges.

---

## 7. Complete Cost, Request & Subscription Quota Ledger

All figures strictly separate HTTP API requests, external CLI spawns, observed inner model requests, tool calls, standardized reference estimates, unverified upstream invoices, and Codex subscription quota ([EVALUATION.md](../EVALUATION.md) §5 & §7.5):

- **E0–E3 (`83bfae1`, `$4.25` authorized):** 221 HTTP attempts and 24 formal OMP launches. `$2.0850` historical mixed reference; **~`$3.0203`** uniform zero-cache including approximate probe usage.
- **R1–R3 (`63f3a0a`, `$0.60` authorized):** 20 HTTP attempts and 1 OMP launch: `$0.0554` fitted, `$0.0766` conservative at observed cache split, **`$0.2649` uniform zero-cache**. Cumulative API/OMP uniform estimate **~`$3.2852`**. Earlier `$0.1431` was mixed, not zero cache.
- **E2b-1 + E2b-2 (`63f3a0a`, Codex subscription):** **2 of 2** authorized Codex CLI spawns (`135,089` prompt / `99,072` cached / `3,385` completion tokens; subscription quota, not priced at API rates).
- **Upstream billing statements:** **UNVERIFIED / NOT RETURNED BY API**.

---

## 8. Security & Universal Ignore Policy Engine Verification

Full threat model in [SECURITY_MODEL.md](../SECURITY_MODEL.md) and [ADR-0010](../adr/0010-universal-ignore-policy-engine.md):
- **Phase 1 non-overridable hard limits (`internal/fsx`):** `os.Root` confinement, per-segment symlink refusal, internal dirs (`.git`, `.hg`, `.svn`, `.jj`, `.rwiki`, `.repowiki`), and default secrets (`.env*`, `*.pem`, `*.key`, `id_rsa*`, etc.) cannot be bypassed by `!` negations, `include`, or `ignore_files`.
- **10-tier pure-Go ignore engine (`doublestar/v4`, no `rg` dependency):** `.gitignore` (root, nested, Monorepo), Git global/local excludes (incl. worktrees), `.ignore`, `.rgignore`, `.repowikiignore`, `.rwikiignore`, opt-in `ignore_files`, and `rwiki explain-path <path>`. Immediate citation invalidation on ignore changes verified both offline (`TestIgnoreRuleInvalidatesCitedKnowledge`, `TestExplainPathAndIgnoreInvalidationCLI`) and live (E1b-chat).
- **Untrusted project config boundary:** `.rwiki/config.yaml` (`KnownFields(true)`) cannot configure executors, commands, URLs, API keys, or auto-update consent.
- **Credential & env isolation:** Production `rwiki` never reads, copies, or edits `~/.codex/auth.json` or `~/.codex/config.toml`; strips `RWIKI_LLM_*`, `REPOWIKI_LLM_*`, and all `api_key_env` vars from agent subprocesses; `RWIKI_LLM_*` never leaks into `type: agent` profiles; external CLI prompt exclusion summaries are explicitly documented as guidance only (not an OS sandbox).

---

## 9. Code Provenance & License Audit

- **Clean-room independence:** [BASELINE_AUDIT.md](BASELINE_AUDIT.md), [PROVENANCE.md](PROVENANCE.md) (incl. 2026-12-02 addendum), [OSS_SURVEY.md](../research/OSS_SURVEY.md), [ADR-0001](../adr/0001-clean-room-rewrite.md).
- **Collision separation (`he-yufeng/RepoWiki`):** [ADR-0008](../adr/0008-rwiki-cli-and-runtime-namespace.md) — runtime surface unified on `rwiki` / `.rwiki/` / `RWIKI_*` / `skills/rwiki` (including 7 remaining human hint strings cleaned up post-R1).
- **Dependencies (`go list -m all`, Apache-2.0 compatible, zero transitive runtime deps):**
  1. `github.com/bmatcuk/doublestar/v4 v4.10.7` — MIT (`THIRD_PARTY_NOTICES.md`)
  2. `go.yaml.in/yaml/v3 v3.0.4` — MIT / Apache-2.0 (`THIRD_PARTY_NOTICES.md`)
  3. `golang.org/x/sys v0.47.0` — BSD-3-Clause, Windows-only (`THIRD_PARTY_NOTICES.md`)
  - Test-only transitive `gopkg.in/check.v1` (BSD-2-Clause, not linked into `rwiki`). Zero GPL/LGPL/AGPL/MPL/non-commercial deps.

---

## 10. Historical Offline Verification (`08210ef`)

Historical audit inputs only (`go1.26.5 darwin/arm64`, `CGO_ENABLED=0`); the remediation verification is separate.

| Check | Result |
|---|---|
| `gofmt -l .` | **PASS** (0 unformatted files) |
| `go vet ./...` (host + `GOOS=linux` + `GOOS=windows`) | **PASS** |
| `go build ./...` | **PASS** |
| `go test -count=1 ./...` & `go test -count=1 -race ./...` | **PASS** (all 21 test packages, 0 data races) |
| Benchmark smoke (`go test -run '^$' -bench . -benchtime 1x ./tests/bench/`) | **PASS** |
| Reproducible build (2× `CGO_ENABLED=0` `darwin/arm64`) | **PASS** (byte-identical `7,653,986` bytes, SHA-256 `31b0997dcba92bd5d29a6e2ce9c7f05e94e9d41c1d22f946abc050d0845caaf9`) |
| 6-target `CGO_ENABLED=0` cross-compile (`linux`/`darwin`/`windows` × `amd64`/`arm64`) | **PASS** (compilation only, not target-OS runtime; hashes in [OPEN_SOURCE_READINESS.md](../OPEN_SOURCE_READINESS.md)) |
| Isolated `GOBIN=... CGO_ENABLED=0 go install ./cmd/rwiki` | **PASS** (`11,118,146` bytes, `rwiki dev`) |
| `rwiki verify --strict` & `rwiki doctor` | **PASS** (`31 entries: 0 errors, 0 warnings, 0 stale, 0 unknown`) |

---

## 11. Known Residual Issues & Scope Limits

1. **Post-Phase-D deterministic fixes not re-run live:** `knowledge.IsEntryIDLink` (fixing E2b-1's sibling entry Markdown link rejection) and 7 `"rwiki"` hint strings (from R1) were verified offline with `-race` rather than spending a 3rd Codex CLI invocation or extra API spend.
2. **Codex CLI observed model field:** `codex-cli 0.172.0` JSONL does not emit a `model` field; RepoWiki honestly leaves `observedModel` empty while recording `requestedModel` and `requestedReasoningEffort`.
3. **Single-run R3 caveat:** `SKILL_MAINTENANCE_LIVE_VALIDATION_INCOMPLETE`; observed token differences do not establish that the maintenance policy was used or caused the result.
4. **Documented architectural limits:** Freshness checks content hashes rather than semantic truth (Task 09); renamed files report missing rather than tracked across git renames; BM25F search is lexical (agents translate cross-language queries); external CLI prompt exclusion is guidance only (not OS sandbox).

---

## 12. Unverified Items & External Blockers

- **3-OS GitHub Actions CI (`.github/workflows/ci.yml`, native Linux & Windows test runners):** **PENDING** — `edynasty/RepoWiki` is still `PUBLIC`; awaiting Owner Private-repo switch and push authorization.
- **`goreleaser check` & remote `go install ...@latest`:** **PENDING** — `goreleaser` not installed locally; no branch pushed and no `v0.1.0` tag created.
- **Independent RC acceptance:** Reserved exclusively for the independent review Agent.

## 13. RC-01–06 Remediation and Regression Matrix

The `08210ef` findings remain open for the independent reviewer to close.
Each old-version failure below is from a deterministic fixture, not a paid
run or a test against user files. This candidate does not attest to a
leak, a provider identity, or native behavior on an untested OS.

| Finding | Root cause | Fix location | `08210ef` baseline regression | Candidate regression | Residual boundary |
|---|---|---|---|---|---|
| RC-01 | Auto constructed partial `runFlags`; executor resolution dereferenced uninitialized override pointers. | `internal/cli/commands_generate.go`, `commands_hooks.go`: parsed value flags and shared executor resolution. | `TestRCAutoUpdateExecutors`: API and agent hooks panic instead of recording completion. | Real Git hook lifecycle with mock API and Agent CLI: unconfigured and invalid executors fail with a journal result and unlock; a valid profile inherits defaults and publishes. Lazy journals only. CLI override and Codex native inheritance are covered by `TestModelAndReasoningEffortOverridesCLI`. | Windows installed-shell-hook lifecycle not exercised here. |
| RC-02 | Rule files could be read before the project path and secret checks used by source reads. | `internal/fsx/ignore.go`, `policy.go`: bounded, rooted project/ancestor loads, shared hard limits, and a separate loader for Git-designated excludes. | `TestIgnoreFileLoadingEnforcesHardLimits`: synthetic restricted files appeared as active rule sources. | `TestIgnoreFileLoading*`, `TestIgnoreRuleFile*`: restricted names, invalid paths, links, case/path guards, FIFO, oversize and legitimate Git/ancestor rules. Denied rule text cannot enter rule attribution or the summary through these loaders. | Filename policy is not generic secret detection; the external CLI runs under its own OS permissions. No evidence of actual disclosure. |
| RC-03 | The fingerprint included default Git hooks but omitted Git's effective hooks path. | `internal/gitx/gitx.go`, `internal/generate/run.go`: use Git path resolution; compare config and both hook locations, including content, mode and absence. Fail closed on unreadable or unverifiable input. | `TestWorkTreeFingerprintTracksEffectiveHooksDir`: external hook content changed without changing the fingerprint. | `TestWorkTreeFingerprint*`, `TestAgentHiddenWritesFailTheTask/modifyeffectivehook`: cover scope and effective path changes, create/change/delete/mode, link and read refusals, and refusal to publish after an actual mock CLI write. The write is not restored. | Point-in-time change detection, not sandboxing; ignored paths, index-hidden changes and restored-before-check writes are not generally covered. |
| RC-04 | Checking the destination root did not confine child writes or pruning; legacy file names alone authorized deletion. | `internal/export/export.go`, `root.go`: rooted directory and atomic output operations; validate parent identity and distinguish eligible unchanged outputs by recorded digest. | `TestExportConfinesOutput`: linked children accepted. `TestExportPrunesOnlyUnchangedOutputs`: edited and linked-parent files removed. | `TestExportConfinesOutput`, `TestExportPrunesOnlyUnchangedOutputs`, `TestExportDoesNotPruneUnsafeManifestPaths`, `TestExportDetectsReplacedDirectory`: linked roots/children, manifest paths, replacement and prune behavior. Windows junction test cross-compiled only. | Destinations must be dedicated. Check and mutation are separate operations; there is no guarantee against a competing local writer. Export never recursively deletes old directories. |
| RC-05 | A failed preset/config resolution was ignored or left an empty command that diagnostics indexed. | `internal/userconfig/userconfig.go`, `internal/cli/user_config.go`, `commands_generate.go`, `commands_doctor.go`, `commands_hooks.go`: shared validation and safe, non-executing diagnostics. | `TestRCInvalidConfigDiagnostics/shadowed-preset`: `config show` panics indexing an empty command. | `TestRCInvalidConfigDiagnostics`: invalid YAML/fields/profiles/protocol/overrides/env and legacy input return stable text/JSON errors without printing the fixture key or changing config. `doctor` retains independent checks. Missing config remains valid. | Static validation is not credential, provider, or executable health verification. |
| RC-06 | A task's prior read was treated as present in the model's current request even after compaction or truncation. | `internal/llm/{loop,client}.go`, `internal/generate/tools.go`: versions belong to fully visible tool results, not to historical evidence. | `TestReadDedupObeysCompaction`: original result elided; reread returned a reminder instead of the source. | `TestReadDedupObeysCompaction`: elision → re-read → source-backed validation and publication; visible repeat still dedups. `TestDuplicateReadDeduplication` and `TestRepeat*` cover overlap, changed content, truncation, same-turn duplicates, repair and a fresh session. | A repeat still rechecks source content. No session reuse, cross-task result cache, or provider cache hit-rate claim. |

### Related-path review

- CLI: checked explicit and internal executor selection, `generate`/`update`,
  hook install and detached Auto, and every production call to
  `userconfig.Load`. `config show` and `doctor` no longer resolve unusable
  commands by indexing failed results; neither starts an executor.
- File boundaries: checked standard, optional, nested, ancestor and
  Git-designated ignore loads, and both export formats, directory creation,
  marker replacement and pruning. Config `include` and negation do not give
  access to a ruled-out ignore file. The local export marker is not proof of
  ownership.
- State and errors: checked the effective and default hooks paths and both
  snapshot observations, plus continued model transcripts, compaction,
  output limits, and independent per-task evidence. The scope does not
  redesign billing, the historical A/B harness, or knowledge links.

### NEW-01–NEW-05 Final RC Security Boundary Closure (on top of `2045c5d`)

Neon closed **RC-01, RC-04, RC-05, RC-06** at `2045c5d` and returned `RC_FIX_REQUIRED` on **RC-02 (NEW-01)**, **RC-03 (NEW-03)**, plus **NEW-02, NEW-04, NEW-05**. All five follow-up items are remediated below and remain open for Neon's independent re-verification:

| Finding | Root cause | Fix location | Independent offline regression | Residual boundary |
|---|---|---|---|---|
| **NEW-01** (RC-02) | `readTrustedGitIgnoreFile` passed Unix absolute paths with a leading `/` directly into `hardLimit` / `matchedSecretPattern`, failing `**/` multi-segment secret globs (`**/.aws/credentials`, `**/.ssh/id_rsa`, `**/.kube/config`, `**/.docker/config.json`, `**/.gnupg/secring.gpg`, `**/credentials.json`). | `internal/fsx/policy.go` (`normalizeSecurityPath` across Unix `/`, Windows drive/extended-length/UNC, backslashes, ADS, trailing dots/spaces), `internal/fsx/ignore.go` (checks both raw and `EvalSymlinks`-resolved paths before open; canonical-only `info/exclude` exemption). | `TestGitDesignatedIgnoreEnforcesMultiSegmentSecretPaths` (all 6 secret classes via both `core.excludesFile` and symlinked `info/exclude`, secret-named symlinks, `info/exclude` -> `.git/config`/`.rwiki`), `TestSecurityPathNormalizationCrossPlatform`. | Filename-pattern boundary, not content secret scanning of arbitrary files; Windows native paths remain a 3-OS CI gate. |
| **NEW-02** | `project.Discover`/`LoadConfig`/`SaveConfig` and `workspace.Find`/`Load`/`Save` checked or opened `.rwiki/config.yaml` / `.rwiki/workspace.yaml` without verifying `.rwiki` itself is a real directory, allowing a symlinked `.rwiki` to leak or mutate external files; YAML parse errors could echo untrusted scalar values. | `internal/project/{project,config}.go`, `internal/workspace/workspace.go`, `internal/cli/commands_workspace.go`, `internal/store/store.go`: `os.Lstat` + `os.OpenRoot` + `os.SameFile` real-directory confinement for `.rwiki`, pre-open regular/size guards, sanitized YAML parse errors. | `TestInitAndConfigRefuseLinks`, `TestWorkspaceRefusesLinkedOrNonDirRwiki`, `TestRCRwikiSymlinkAndNonDirConfinement` (`status`, `doctor`, `explain-path`, `init`, `workspace status/init` in text & `--json`, sentinel immutability, zero secret/outside echo). | Windows NTFS junction native execution remains a 3-OS CI gate (guarded via `!info.IsDir()` / `ModeIrregular`). |
| **NEW-03** (RC-03) | `containsPath` appended `filepath.Separator` unconditionally (`"/" + "/"` → `"//"`), failing to match `/` containing work trees and mis-handling Windows drive/UNC roots; `gitx.HooksDir` used `strings.TrimSpace` rather than exact CRLF line trimming. | `internal/generate/run.go` (`containsPath` using `filepath.Abs`/`EvalSymlinks`/`filepath.Rel` + `pathContains` for Unix/Windows/UNC + `isFilesystemRoot` + Darwin `SameFile` ancestor walk), `internal/gitx/gitx.go` (`trimGitPathLine`). | `TestTrimGitPathLine`, `TestContainsPathEdgeCases` (30+ Unix/Windows/UNC/root cases), `TestWorkTreeFingerprintRefusesHooksDirContainingWorkTree` (incl. `/`), `TestWorkTreeFingerprintFailsClosedOnUnreadableDirAndGlobalSwitch`. | Post-run change detection, not an OS sandbox; native Windows drive/UNC runtime tests remain a 3-OS CI gate. |
| **NEW-04** | `fsx.Root.open` / `ReadFile` / `ReadText` / `ReadDir` checked `f.Stat()` only after `r.root.Open`, allowing a FIFO at an allowed path to block indefinitely in `openat`; `noLinks` checked `ModeSymlink` rather than verifying parent segments are real directories (`IsDir` & no `ModeIrregular`). | `internal/fsx/root.go`, `internal/fsx/open_unix.go` (`O_NONBLOCK` / `O_DIRECTORY|O_NONBLOCK`), `internal/fsx/open_other.go`, `internal/fsx/ignore.go`, `internal/generate/run.go` (`hashInternalState` non-regular guard). | `TestRootRefusesFIFOWithoutBlocking` (bounded 1.5s deterministic timeout + cleanup across `ReadFile`/`ReadText`/`HashFile`/`ReadDir`/`Files`/nested/parent), `TestRootRefusesUnixSocketWithoutBlocking`, `TestOpenIgnoresFIFOIgnoreFileWithoutBlocking`, `TestRootRejectsDirectoryAndNonDirIntermediate`. | Native Linux & Windows CI verification (incl. Windows junctions) remains a 3-OS CI gate. |
| **NEW-05** | (1) `ReadLog` panicked on `nil` receiver (`Tools(root, nil, nil)`) and `submit` needed explicit fail-closed guard on `nil` `ReadLog`; (2) `compact()` only protected `len(msgs)-2`, eliding earlier responses in a latest multi-tool batch before the model saw them, without bounding huge multi-tool batches; (3) `workspace.ErrNoWorkspace` still referenced `repowiki workspace init`. | `internal/generate/tools.go` (nil-safe `ReadLog`), `internal/generate/run.go` (fail-closed `VerifiesReads() && log == nil`), `internal/llm/loop.go` (`protectedTailStart`, deterministic per-batch byte budgeting, UTF-8 safe `clipUTF8`, `ErrContextBudget`), `internal/workspace/workspace.go` (`rwiki workspace init`). | `TestNilReadLogSafeAndFailsClosed`, `TestCompactProtectsEntireLatestToolBatch` (Chat + Responses), `TestMultiToolBatchBoundedAndTruncatedNotDeduplicated`, `TestPathologicalMultiToolBatchReturnsContextBudgetError`, `TestDualProtocolCompactionMultiBatchRepairAndIsolation`, `TestWorkspaceErrNoWorkspaceHint`. | Intentionally solves correctness only; full cache-aware compaction/epoch/session-reuse remains for the dedicated cache optimization phase. |

### FINAL-01–FINAL-04 Final Invariant Closure & Contract Tests (on top of `10c701c`)

GPT-6.2 Sol's independent audit of `10c701ce9ab7cbd4fff31de4edbd5914f098985a` returned `RC_FIX_REQUIRED` with four call-chain findings (**FINAL-01–FINAL-04**). All four are remediated from complete production call chains and guarded by four permanent behavioral **Contract Tests (A–D)**, awaiting independent re-verification by GPT-6.2 Sol XHigh:

| Finding | Complete Call Chain | Root Cause | Fix Location | Permanent Contract Test | Residual Boundary |
|---|---|---|---|---|---|
| **FINAL-01** (P1) | `project.Discover`/`LoadConfig`/`SaveConfig`/`Init` → `workspace.Find`/`Load`/`Save` → `engine.Open`/`Engine.load`/`Submit`/`Delete` → `store.Store` (`Files`, `Read`, `Load`, `Exists`, `CurrentRevision`, `TxnStatus`, `Publish`, `Recover`, `apply`, `backup`, `pruneEmptyDirs`, `lock`) → `cli.doctorProject` / `rwiki verify,status,search,read,doctor` | `Engine.load` bypassed `Store.Read` with direct `os.ReadFile`; `Store` publish/recover/delete/backup/lock performed check-then-act by raw pathname without pinned `*os.Root` or `O_NONBLOCK`/4 MiB bounds; `cli.doctorProject` called `os.ReadDir(TxnDir)` directly; `project`/`workspace` duplicated root/write helpers without `O_NONBLOCK`. (Static link refusal already passed; no proven real-world leak/hang.) | Shared `*os.Root` helpers in `internal/fsx/root.go` (`OpenRealDir`, `EnsureRealDir`, `ReadRegularInRoot`), `internal/atomicfs/atomicfs.go` (`WriteFileInRoot`, `SyncRoot`), `internal/flock/flock.go` (`TryLockInRoot`, `AcquireInRoot`); full pinned-root rewrite of `internal/store/store.go`; `internal/engine/engine.go` (`Engine.load` strictly via `Store.Read`); `internal/cli/commands_doctor.go` (`Store.TxnStatus`); deduplicated `internal/project/config.go` & `internal/workspace/workspace.go`. | **Contract A (Knowledge State Boundary):** `TestContractAKnowledgeStateBoundary` (`internal/store/store_boundary_test.go`), `TestContractAKnowledgeStateBoundaryNonRegularUnix` (`internal/store/store_boundary_unix_test.go`), `TestContractAEngineLoadUsesSafeStoreBoundary` (`internal/engine/knowledge_boundary_test.go`), `TestRCRwikiSymlinkAndNonDirConfinement` (`tests/e2e/rc_rwiki_symlink_test.go`). | Guards malicious repo content and normal RepoWiki concurrency; cannot override OS-level same-UID permissions against a competing external local writer. Windows native junction/handle tests remain a 3-OS CI gate. |
| **FINAL-02** (P2) | `gitx.Repo.GlobalExcludesFile` (`git config --path --null --get core.excludesFile`) → `project.resolveGitGlobalIgnore` → `fsx.buildIgnoreEngine` (`readGitGlobalIgnoreFile`/`readGitLocalExcludeFile`) → `fsx.Policy.ExplainPath`/`Root.Explain` → `rwiki explain-path` | `GlobalExcludesFile` stripped whitespace via `strings.TrimSpace` (dropping legal trailing spaces & Unix trailing CR), did not resolve relative `core.excludesFile` against `r.Top`, and conflated unset vs explicitly empty `""` (which disables XDG fallback in Git); intentional security refusals were not explicitly attributed. | `internal/gitx/gitx.go` (`gitError` preserving `*exec.ExitError`, `configGetPath` using `git config --path --null --get`, `GlobalExcludesFile` returning `(path, configured)` with `r.Top` relative resolution), `internal/project/project.go`, `internal/fsx/ignore.go` & `policy.go` (`RefusedIgnoreSource` sanitized refusal reporting + `gitRelPrefix` for monorepo `core.excludesFile`). | **Contract B (Git Path Semantics):** `TestContractBGitExcludesDifferential` (`internal/project/git_excludes_diff_test.go` — live differential tests vs `git check-ignore` covering relative, `../sibling`, spaces, trailing spaces, Unix trailing CR, unset vs `""` + XDG, linked worktree + `info/exclude`, symlink OK vs intentional secret refusal with sanitized `RefusedSources`), `TestTrimGitPathLine` & `TestGitPathSemanticsPreservesSpecialChars` (`internal/gitx/hooks_path_test.go`). | Intentional security divergence: symlinked `core.excludesFile` pointing to Phase 1 secret/internal targets or non-regular/oversized files is refused with sanitized `RefusedSources` metadata (never leaking target path/content). Native Windows path runtime remains a 3-OS CI gate. |
| **FINAL-03** (P2) | `gitx.Repo.HooksDir` (`configGetPath` + `rev-parse --git-path hooks`) → `generate.WorkTreeFingerprint` → `hashGitMetadata` / `hashHooksDir` / `hashGitFile` / `hashTreePath` / `hashInternalState` | `trimGitPathLine` stripped `\r` unconditionally on Unix (corrupting legal Unix trailing-CR directory names); `WorkTreeFingerprint` hashed hook/git/work-tree files with CRLF-normalizing `fsx.HashBytes` instead of raw bytes, missing LF ↔ CRLF mutations. | `internal/gitx/gitx.go` (`HooksDir` NUL-terminated `configGetPath` + platform-aware `trimGitPathLine(out, runtime.GOOS == "windows")`), `internal/generate/run.go` (`hashRawBytes` raw SHA-256 across `hashHooksDir`, `hashGitFile`, `hashTreePath`, non-git `WorkTreeFingerprint`, and `hashInternalState` with `\r` check on tracked writes, preserving `fsx.HashBytes` unchanged for knowledge freshness). | **Contract C (Fingerprint Fidelity):** `TestContractCFingerprintFidelityRawBytesAndSpecialPaths` (`internal/generate/run_rc03_test.go` — LF→CRLF & CRLF→LF hook mutations, trailing-space & Unix trailing-CR hooks dirs), plus existing `TestWorkTreeFingerprint*` & `TestContainsPathEdgeCases`. | Point-in-time post-run change detection, not an OS sandbox; ignored paths and write-then-revert within one external invocation remain outside scope. Native Linux/Windows runtime remains a 3-OS CI gate. |
| **FINAL-04** (P2) | `NewModelExecutorFromProfile` → `llm.NewClient` → `(*llm.Client).Run` (initial / tool loop / compaction / multi-tool batch / repair / final no-tool) → `(*llm.Client).Complete` (unified admission gate + `Meter.Begin` + retry) → `(*llm.Client).once` (single HTTP dispatch for `openai-chat` & `openai-responses`) | `Client.Complete` had no context-budget admission check; `llm.Config`/`Request` lacked `ContextTokens`; compaction & batch budgeting used message-only estimates ignoring tool schemas, `reasoning_content`, protocol JSON framing, and final no-tool prompts (allowing Sol's `context_tokens: 280` case to send 347/351/294-token requests). | `internal/llm/client.go` (`Config.ContextTokens`, `Request.ContextTokens`, `effectiveContextTokens` non-enlarging cap, `EstimateRequest`, pre-dispatch admission gate in `Complete` before `Meter.Begin`, non-retryable `ErrContextBudget`), `internal/llm/loop.go` (`compactForRequest`, exact wire `minNextBatchTokens` & `fitBatchToContext` preserving UTF-8/pairing/RC-06 `toolVersion=""`, clean final rollback), `internal/generate/executor.go` (wiring `ContextTokens` into `llm.Config`). | **Contract D (Request Admission):** `TestContractDUnifiedRequestAdmission` (`internal/llm/admission_test.go`), `TestContractDModelExecutorRequestAdmission` (`internal/generate/admission_test.go` — reproducing Sol's `context_tokens: 280` dual-protocol 0-HTTP case, over-budget repair/final/schema/reasoning rejection, retry accounting, compaction, JSON-escaped multi-tool wire shrink, and legal-budget publication). | Client-estimated wire-JSON token contract (`len(wireBody)/4 + 1`), not exact vendor tokenizer accounting. Current compaction still elides older tool outputs in place (Append-only History remains a cache-phase goal). |

#### Correspondence to Earlier Findings

| Earlier Finding | Disposition / Linked Consolidation |
|---|---|
| `RC-01`, `RC-04`, `RC-05`, `RC-06` | Previously closed independently at `2045c5d` (regression-verified offline here; no regressions introduced). |
| `RC-02` / `NEW-01` | Completed with `FINAL-02` + path security compatibility + Contract B. |
| `RC-03` / `NEW-03` | Completed with `FINAL-03` + raw-byte fidelity + Contract C. |
| `NEW-02` | Completed with `FINAL-01` (unified pinned `*os.Root` `.rwiki` boundary across project/workspace/engine/store/doctor) + Contract A. |
| `NEW-04` | Completed with `FINAL-01` (non-blocking `O_NONBLOCK` / non-regular refusal across `fsx`, `project`, `workspace`, `store`) + Contract A. |
| `NEW-05` | Completed with `FINAL-04` (unified request admission + wire-exact compaction/batch bounding preserving all RC-06 invariants) + Contract D. |

## 14. Remediation Verification at `b640914` (Historical)

Darwin/arm64, Go 1.26.5 (`CGO_ENABLED=0` cross-builds). The FINAL-01–FINAL-04 consolidation candidate passed `gofmt -l .`, host and `GOOS=linux`/`GOOS=windows` `go vet ./...`, `go build ./...`, `go test -count=1 ./...`, and `go test -count=1 -race ./...` across all test packages — including all four permanent Contract Tests (**Contract A–D**), native Git differential tests, `store` publish/recover/concurrency tests, CLI E2E, dual-protocol (`openai-chat` + `openai-responses`) Mock Server admission tests (including Sol's `context_tokens: 280` reproducer), RC-01–RC-06 regressions, and NEW-01–NEW-05 regressions — using isolated temporary fixtures and synthetic sentinels only (zero real credentials read, zero paid model calls). Six-target `CGO_ENABLED=0` cross-compilation, 2× `darwin/arm64` byte-identical reproducible builds, and isolated `GOBIN` `go install ./cmd/rwiki` are recorded in [OPEN_SOURCE_READINESS.md](../OPEN_SOURCE_READINESS.md). Self-hosted `.rwiki/knowledge/` verification (`rwiki verify --strict --json`) passed **31/31 fresh, 0 errors, 0 warnings, 0 stale, 0 unknown**; isolated `rwiki doctor --json` reported zero failed checks. Native Linux/Windows runtime tests (including Windows junctions and handle semantics) and `goreleaser check` remain external 3-OS CI gates.

## 15. Frozen Cache-Aware Execution Handoff Contract

Start **Cache-aware Execution, Parallel Scheduling & Runtime Observability** only after Neon independently signs off on the new [A–D remediation](RC_CONTRACT_REMEDIATION.md). This candidate adds no cache scheduler, Append-only History epoch, session reuse, or provider cache routing. Future optimization must preserve the ten original correctness and security invariants and all four contracts, including conservative cumulative settlement when reported usage is incomplete:

| # | Domain | Mandatory Correctness / Security Invariant (Non-Negotiable Redline) | Permitted Cache-Optimization Space |
|---:|---|---|---|
| **1** | **Append-only History (Future Cache-Phase Goal)** | **Honest baseline caveat:** current `internal/llm/loop.go` elides older tool messages **in place** to stay under `context_tokens` and therefore does **not** yet satisfy Append-only History. Do not describe current compaction as append-only. Within any live session, `assistant.tool_calls` and `tool` response ID pairing/ordering must remain strictly valid on both `openai-chat` and `openai-responses`. | The cache phase may replace in-place elision with explicit append-only history epochs, stabilized static prefixes (system prompt + deterministic tool schemas), and explicit checkpoint resets that clear `visibleVersions` on epoch boundary. |
| **2** | **Task-local Evidence Read History** | `ReadLog` is strictly task-local, recording only files and latest hashes actually read via `fsx.Root` in that task; it serves `unreadSources` and `Submit(ReadHashes)` only and **must never be shared across tasks as read-evidence authorization** or used as a dedup cache. Missing `ReadLog` on read-verifying executors must fail closed. | May reuse an underlying read-only file-content/hash cache only if every task maintains its own `ReadLog`, verifies current source version on read, and validates `ReadHashes` independently at publish time. |
| **3** | **Model-visible Context** | A `toolVersion` may be non-empty and authorize deduplication **only** while the corresponding complete (non-truncated, non-range-capped, non-elided, non-reminder) tool output is genuinely present in the exact request sent to the model. | May canonicalize semantically identical tool arguments (e.g. deterministic JSON key ordering), but must never treat overlapping line ranges or differing parameters as equivalent. |
| **4** | **Context Compaction** | Any tool output elided, collapsed, or removed from the model-visible window immediately invalidates its visible version so a subsequent call returns full source rather than a reminder. The entire latest `assistant tool_calls + all tool responses` batch is protected from pre-view elision and deterministically bounded to exact wire `context_tokens`. | May add cache-aware compaction thresholds, structured summaries, or explicit epoch transitions (automatically clearing visible versions on reset). |
| **5** | **Read Deduplication** | Every repeat read must still verify the current on-disk source hash (source change invalidates dedup, re-reads, and updates `ReadLog`); reminder messages never yield a reusable `toolVersion`; parallel calls in one turn evaluate against a pre-batch frozen visibility snapshot. | May use fast-path metadata + content-hash checks to reduce I/O without skipping source-change detection. |
| **6** | **Session Isolation** | Concurrent tasks, fresh sessions, and post-repair retries must never cross-contaminate transcripts, `ReadLog`, or visible-version state; repair continuations must inherit the actual current session transcript visibility. | May share identical read-only static prefixes (system prompt, tools, shared repo overview) across tasks in a batch to maximize cross-task hot-cache prefix hits. |
| **7** | **Executor Configuration Isolation** | Preserve the `runFlags{}` inherit contract, 5-level override precedence, loud errors on unsupported overrides (zero silent fallback), isolation of `RWIKI_LLM_*` from `type: agent`, zero copying/editing of external CLI credentials/configs, and full API-key env stripping from agent subprocesses. | May add cache observability fields (cache hit ratio, prefix hash, cached/uncached token breakdown) to reports and telemetry. |
| **8** | **Budget Enforcement** | Direct API must retain pre-request reservation (prompt + completion) preventing concurrent overrun; keep `max_requests`/`max_tokens` and `MeteringExact`/`Observed`/`Unmeasured` semantics strictly honest; no hidden retries bypassing caps. | Concurrency scheduler may add reservation-aware throttling, priority queues, and prefix-affinity grouping. |
| **9** | **Concurrency Safety** | Preserve lock ordering and `-race`-clean invariants across `Engine`, `Store`, `RunWrites`, `Meter`, and `Client`; preserve `RunWrites` + `Submit` atomicity and conditional `IfMatch` publication against concurrent overwrites. | Parallel scheduler may exploit module dependency topology and prefix-affinity worker assignment. |
| **10** | **Filesystem Security Boundaries** | Phase 1 non-overridable hard limits (including unified `normalizeSecurityPath` on Git excludes, `.rwiki` real-directory `os.OpenRoot` confinement, pre-open non-regular/FIFO blocking guards, `os.Root` export confinement, and fail-closed `WorkTreeFingerprint` with root guards) **must never be skipped** by any caching layer. | May cache compiled policy or directory listings within a single read-only run only without reusing unverified fingerprints across external changes or bypassing `Lstat`/`SameFile` guards. |
| **11** | **Knowledge State Boundary (Contract A)** | Every `.rwiki` read, write, publish, backup, delete, quarantine, doctor check, and recovery MUST flow through pinned `*os.Root` helpers (`Store` / `fsx` / `atomicfs` / `flock`); `Engine` and CLI must never bypass `Store` with raw `os.ReadFile`/`os.ReadDir`. | Cache/observability state belongs only in derived `$RWIKI_HOME` worktree state dirs, never by relaxing `.rwiki` confinement. |
| **12** | **Git Path Semantics (Contract B)** | Git-configured paths (`core.excludesFile`, `core.hooksPath`) MUST preserve native Git NUL-terminated path fidelity (relative to work-tree root, trailing spaces, Unix trailing CR, empty-string XDG disable); intentional security refusals MUST emit sanitized `RefusedSources` without silent dropping or leaking restricted targets/content. | Any policy cache must key on effective Git config and never normalize away legal path characters before opening files. |
| **13** | **Fingerprint Fidelity (Contract C)** | `WorkTreeFingerprint` MUST hash exact raw file bytes (`hashRawBytes`) plus mode/type/path identity (isolated from CRLF-normalizing `fsx.HashBytes` knowledge freshness) and fail closed on unverifiable hooks/metadata. | Never substitute LF-normalized knowledge hashes or cached pre-run fingerprints for physical post-run integrity checks. |
| **14** | **Unified Request Admission (Contract D)** | **Every** model HTTP request (initial, direct, tool loop, post-compaction, repair, final no-tool, retry) on both `openai-chat` and `openai-responses` MUST pass `(*llm.Client).Complete` context admission (`context_tokens`) and cumulative `Meter` reservation BEFORE dispatch; rejected requests send 0 HTTP calls, charge 0 `Meter` usage, and leak no prompt/source text. | Cache/session reuse and scheduler layers must run strictly *above* `Client.Complete` and may never bypass or weaken unified context or cumulative budget admission. |

**Mandatory Cache-Phase Acceptance Rules:**
- Cross-task `ReadLog` sharing as evidence authorization is **forbidden**.
- Removed, elided, byte-truncated, range-capped, or reminder outputs **must never** authorize read deduplication.
- Reusing underlying file content **must** verify the current source version on disk.
- Every knowledge task **must** run evidence validation and atomic `IfMatch` publication independently.
- No cache optimization may bypass Phase 1 security path checks, `os.Root`/`Lstat`/`SameFile` boundaries, Contract A–D regression gates, unified pre-dispatch context admission, or cumulative `Meter` budget controls.
- Append-only History remains an **unfulfilled future cache-phase goal** until explicit epoch/checkpoint history replaces in-place compaction elision.

**Preserved Research Targets (Unachieved / Unclaimed in This Candidate):**
- DeepSeek V4.1 Flash hot-cache hit rate: **≥ 99%** (not implemented or claimed here).
- GPT-6 Luna hot-cache hit rate: **≥ 98%** (not implemented or claimed here).
- Historical live baselines preserved verbatim (original A/B `9/10` vs `9/10`; fixed-regex regrade `10/10` vs `9/10`; R3 observed no Skill body read and no `rwiki` call; Codex first creation pending live re-verification; Codex incremental update passed; serving model unreported; R1–R3 zero-cache reference `$0.2649`; cumulative API/OMP zero-cache reference `~$3.2852`; upstream invoices unverified). Combine any future authorized live checks with the final cache optimization candidate.

---

## 15. Cache-aware Execution & Runtime Observability Candidate Handoff (`feat/cache-aware-execution`)

- **Base Commit**: `4823ab0c235f8b33faa332511af7f9e81823499c` (`fix/rc-independent-audit`, independently accepted by Neon).
- **Development Branch / Worktree**: `feat/cache-aware-execution` (`<workspace>/RepoWiki-cache-aware`; the absolute local checkout path is withheld).
- **Independent Reviewer Assigned**: **GPT-6.2 Sol (High / XHigh)**.
- **Candidate Status**: `CACHE_OPTIMIZATION_READY_FOR_REVIEW`.
- **Single-Source-of-Truth References**:
  - [CACHE_ARCHITECTURE.md](../CACHE_ARCHITECTURE.md): Phase 0 harness/provider survey, `4823ab0` root-cause audit, prompt layering, append-only Context Epoch Reset, strategy A–E comparison, prefix-affinity scheduler.
  - [RUNTIME_OBSERVABILITY.md](../RUNTIME_OBSERVABILITY.md): Unified event schema, 5-scope token-weighted cold/hot cache & reference-cost metering, live terminal monitor, persistent redacted logs, read-only `runs`/`logs` CLI, external CLI streaming observability.
  - [EVALUATION.md §9–§10](../EVALUATION.md): Offline Mock Cache Lab C1–C12 evidence and Phase 6 minimal live-evaluation proposal (`NOT RUN` — zero paid calls executed without Owner authorization).
- **Frozen Invariants Preserved**: All 10+4 RC/Contract A–D invariants verified green under `-race` and cross-platform checks (task-local `ReadLog`, strict per-task `IfMatch` & validation isolation, unified `Client.Complete` context/budget admission, append-only history per epoch + clean RC-06 re-read on epoch reset, zero raw prompt/source/secret persistence in default logs).

The preceding handoff describes the historical candidate `fa6cd035`, not an
acceptance of it. For the audit remediation on this branch and instructions for
Neon's independent re-review, see [Cache remediation](CACHE_REMEDIATION.md).

## 16. Local v0.1.0 release repair handoff

The frozen `2bb3585` candidate remains `RELEASE_CANDIDATE_REVISE_REQUIRED`.
This descendant is ready for independent re-review, not release sign-off.

| Finding | Repair and offline evidence |
| --- | --- |
| FR-01 Chat publication and tool execution | Require a valid selected-choice finish and `[DONE]`. Reject conflicting frames and incomplete tool batches. The CLI loopback regression confirms that an otherwise publishable update with `[DONE]` but no finish cannot replace the original entry. The tool-loop negative control executes no callback. |
| FR-02 Response limits and replay | Check wire and inflated byte limits and bound SSE line, event size and event count. Loopback disconnect, read timeout and cancellation after 2xx each dispatch and settle once. A normal 503 still retries. |
| FR-03 Responses | Retain the Responses JSON contract and reject unexpected SSE without retry. JSON generation is covered by the existing end-to-end regression. |
| FR-04 Cache telemetry | Check both top-level read aliases and preserve numeric evidence for conflicts. Only Chat with a complete corroborating OpenAI/DeepSeek partition can treat zero read aliases as placeholders. Responses and write aliases do not inherit that exception. Meter admission and settlement are unchanged. |
| FR-05 Public tree and history | The identified gateway and home-directory literals have been removed from the current tree. The frozen history is unchanged and must not be pushed as the public history. |

Scoped Go vet and race regressions, six offline cross-builds, a byte-identical
Darwin/arm64 rebuild, and an isolated `go install ./cmd/rwiki` passed.
`rwiki verify --strict` reported 32/32 fresh with zero errors or warnings;
`doctor` passed in the isolated environment after Skill installation.
No requests were sent to a live model. GoReleaser, native Linux/Windows CI,
and versioned remote installation were not exercised. R5b remains historical
adapter evidence, and the cancelled cache hit-rate release gate stays closed.
