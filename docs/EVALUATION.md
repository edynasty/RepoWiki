# Evaluation

Whether RepoWiki helps a coding agent, and what it costs, measured with real
agents and models. Offline tests are in [TEST_STRATEGY.md](TEST_STRATEGY.md)
and performance numbers in [BENCHMARKS.md](BENCHMARKS.md); neither is
repeated here.

| Evaluation | Status |
|---|---|
| Agent-in-the-loop dogfooding: agents write and maintain RepoWiki's own knowledge through the skill | **DONE**, rounds 1–4 historical (section 1) |
| Direct API (`openai-chat` and `openai-responses`) | Historical E0–E3 on `83bfae1`; targeted R1/R2 on `63f3a0a` (§2, §7). E1a was a partial generation. Neither cohort validates this RC remediation. |
| External Agent CLI executor (`omp-flash` headless generate + Git incremental update) | **DONE** on frozen `83bfae1` (section 3); F2 re-verified live in R1 & offline `-race` |
| External Codex CLI (`codex-cli 0.172.0`) | Two historical launches on `63f3a0a`. Requested `gpt-6-luna` / `medium`; server model unreported. Incremental update published; initial creation rejected, with an offline-only follow-on fix (§7.4). |
| Controlled 10-task A/B (`omp 19.4.1`, requested DeepSeek V4.1 Flash, medium) | Frozen A 9/10, B 9/10; Task 08 A failed. Supplementary regrade A 10/10, B 9/10. R3 is a later single observation, not a validation of Skill maintenance (§4, §7.3). |
| R1–R3 reference cost | `$0.0554` fitted, `$0.0766` conservative at observed cache split, **`$0.2649` uniform zero-cache**; `$0.60` authorized. Billing unverified; 2 Codex subscription launches separately (§7.5). |

Nothing below is fabricated or extrapolated. Frozen historical grading records
from `83bfae1` (`ed9f638`) are preserved untouched; supplemental fixed-regex
re-grading is reported separately. Standardized reference cost calculations,
cache-hit sensitivity estimates, and unverified actual upstream billing are
kept strictly distinct.

---

## 1. Dogfooding: RepoWiki's knowledge about itself (Historical Rounds 1–4)

The initial knowledge entries in `.rwiki/knowledge/` (originally
`.repowiki/knowledge/` prior to ADR-0008) were written and maintained by coding
agents following the installed skill (`omp` subagents, `deepseek-v4.1-flash`,
63 Go source files / 14,437 lines at the time):

| Round | Scope | Entries | Submits / Rejected | Input (uncached) | Cache-read | Output | OMP-computed Cost |
|---|---|---:|---:|---:|---:|---:|---:|
| Round 1 (2026-12-01) | Initial build (3 agents) | 28 | 48 / 14 | 936,347 | 12,855,424 | 91,095 | $0.47 |
| Round 2 (2026-12-01) | Large refresh after `2d26677` (4 agents) | 27 | 30 / 3 | 578,293 | 17,893,632 | 167,166 | $0.48 |
| Round 3 (2026-12-01) | Medium refresh after `7bca89b` (3 agents) | 13 | 16 pub / 1 rej | 278,788 | 11,625,088 | 99,379 | $0.27 |
| Round 4 (2026-12-01) | Small refresh (1 agent) | 4 | 4 pub / 0 rej | 52,834 | 989,440 | 16,090 | $0.04 |

Rounds 1–4 surfaced 20 agent-UX findings (YAML quoting line numbers, body
citation line numbering, `read --editable`, `sources --diff` deduplication,
`status` work-tree reporting) that were fixed with regression tests prior to
`a132738`.

---

## 2. Live Direct API Evaluation (`openai-chat` & `openai-responses`)

- **Executed:** 2026-12-02 against frozen commit **`83bfae1ceceb65e9c3f4ff3b9bebe2a017ca3f54`**.
- **Endpoint & Model:** `https://<operator-gateway>/v1`,
  `combo/deepseek-v4.1-flash`, `reasoning_effort: medium`,
  `max_output_tokens: 8192`. The live runs used an operator's private
  OpenAI-compatible gateway; its host is withheld from this published tree and
  appears throughout as `https://<operator-gateway>/v1`. Metrics below are
  preserved verbatim. This redaction covers the current tree only — earlier
  revisions are not sanitized.
- **Gateway compatibility evidence (Defect F1):** On `83bfae1`, Go's default
  `http.Transport` automatically added `Accept-Encoding: gzip` to outbound HTTP
  requests. Calling the operator gateway's `/v1/responses` with that default
  header returned HTTP 502
  (`{"error":{"message":"Failed to parse upstream response"}}`, 0 tokens
  consumed) across 4 attempts. Sending `Accept-Encoding: identity` in the user
  profile immediately returned HTTP 200 on the same endpoint and payload. The
  exact server-side cause inside the operator gateway is **not directly
  observable** from the client; it indicates an upstream gateway/proxy
  incompatibility with gzip-encoded responses or negotiation on
  `/v1/responses`, while RepoWiki's client lacked explicit compression control
  (`DisableCompression: true` + default `Accept-Encoding: identity` + explicit
  gzip decode fallback) and omitted `"stream": false` in `responsesBody` (see
  section 6, F1).

### 2.1 Summary of Direct API Runs

| Phase | Protocol & Profile | Operation & Scope | Outcome | HTTP Req (OK / Fail) | Tool Calls | Prompt Tokens | Completion Tokens | Metering / Budget Enforced | Wall Time | Ref Cost (0%-Cache Upper / 50%-Cache / 80%-Cache) |
|---|---|---|---|---:|---:|---:|---:|---|---:|---:|
| **E1-resp (initial)** | `openai-responses` (`flash-responses`, default gzip) | Create 1 entry (`decisions/0008-...`) | Failed HTTP 502 (Defect F1) | 4 (0 / 4) | 0 | 0 | 0 | `exact` / `true` | 13.5s | $0.0000 / $0.0000 / $0.0000 |
| **E1-resp (probes)** | `openai-responses` (4 tiny diagnostic calls) | Isolate `stream`/`Accept-Encoding`/`function_call` | HTTP 200 confirmed | 4 (4 / 0) | 0 | ~500 | ~100 | — | — | $0.0003 / $0.0002 / $0.0001 |
| **E1-resp (create)** | `openai-responses` (`flash-responses`, `Accept-Encoding: identity`) | Create `decisions/0008-rwiki-cli-and-runtime-namespace` | **Protocol OK (16 turns, 40 tools, 0 HTTP err)**; submission rejected on attempt 2 (`missing YAML header` — Defect F2) | 16 (16 / 0) | 40 | 278,436 | 11,664 | `exact` / `true` | 115.0s | $0.0975 / $0.0506 / $0.0289 |
| **E1a (full-gen)** | `openai-chat` (`flash-chat`, `--max-requests 260 --max-tokens 3500000 --concurrency 3`) | Full generation on isolated clone with `.rwiki/knowledge/` emptied (30 planned tasks) | **11 published (11/11 fresh, 0 errors)**, 4 rejected (`MaxSources=64` — Defect F3), 2 failed at budget stop, 13 skipped; `stopped: "budget exhausted"` at **3,483,326 / 3,500,000 tokens** | 182 (182 / 0) | 323 | 3,347,582 | 135,744 | `exact` / `true` | 459.6s | $1.1672 / $0.6044 / $0.3433 |
| **E1b-chat (`.rwikiignore` update)** | `openai-chat` (`flash-chat`, `--max-requests 35 --max-tokens 500000`) | Commit 1: comment inserted in `internal/gitx/gitx.go` (line-anchor relocation kept `modules/gitx` fresh — **0 false stale**). Commit 2: `.rwikiignore` excludes `internal/generate/executor_profiles_test.go` (`modules/generate` immediately `stale` + `source_excluded`). Run `rwiki update`. | **PUBLISHED (exit 0)**; only `modules/generate` refreshed; removed excluded citation; post-run `11/11 fresh, 0 errors` | 7 (7 / 0) | 20 | 139,174 | 12,209 | `exact` / `true` | 100.1s | $0.0564 / $0.0317 / $0.0208 |
| **E1b-resp (Git code-edit update)** | `openai-responses` (`flash-responses`, `--max-requests 20 --max-tokens 250000`) | Commit 3: modify cited line 109 inside `internal/gitx/gitx.go:106-131` (`modules/gitx` becomes `stale`). Run `rwiki update`. | **PUBLISHED (exit 0)**; only `modules/gitx` refreshed via `/v1/responses`; post-run `11/11 fresh, 0 errors` | 8 (8 / 0) | 17 | 158,012 | 13,259 | `exact` / `true` | 107.2s | $0.0633 / $0.0354 / $0.0231 |

### 2.2 Key Direct API Findings & E1a Trace Analysis

1. **Strict pre-enforced token budget held under `concurrency=3`:** E1a stopped cleanly at `3,483,326` of `3,500,000` budgeted tokens (`stopped: "budget exhausted"`) with 0 HTTP failures across 182 requests and 323 tool calls.
2. **Both `openai-chat` and `openai-responses` validated live end-to-end:** Both protocols executed multi-turn tool loops (`list_files`, `read_file`, `search_code`, `read_knowledge`), exact token metering, evidence validation, and atomic entry publication (`rwiki verify --strict` = 0 errors on all published entries).
3. **Git incremental update + `.rwikiignore` invalidation verified live:**
   - Adding a comment above cited ranges in `internal/gitx/gitx.go` relocated anchors cleanly (`SourceMoved`) with zero false staleness.
   - Excluding a cited file via `.rwikiignore` immediately marked `modules/generate` `stale` and failed `rwiki verify` with `error source_excluded`; `rwiki update` refreshed only `modules/generate` and restored 0 errors.
   - Modifying a cited line in `internal/gitx/gitx.go` triggered exact staleness on `modules/gitx`; `rwiki update --executor flash-responses` refreshed only `modules/gitx` and restored 11/11 fresh.
4. **E1a trace audit (root cause of Defect F3 & F4):**
   - Inspecting the 11 published E1a entries showed an average of **49 citations** and **10.1–13.8 KB body** per module (`modules/hooks` hit 64/64; `modules/cli` 73, `modules/fsx` 80, `modules/export` 65, `modules/plan` 65 were rejected).
   - **25 files were cited redundantly across multiple module entries:** `internal/engine/retrieve.go` was cited by 6 different module entries, `engine.go` and `submit.go` by 5 modules each, and `commands_generate.go`/`commands_hooks.go`/`run.go`/`project.go` by 4 modules each. Even single-file `modules/skillinstall` cited 9 external files (`benchmarks/`, `docs/`, `cli/`, `atomicfs/`).
   - `modules/export` failed additionally on line 128 (`citation %s.md does not resolve`) because the body quoted `internal/export/export.go:312`'s Markdown link format string `` `[%s](%s.md)` `` inside an inline code span, and `knowledge.Citations` scanned `linkRe` without masking inline code spans or skipping template verbs.
   - Creating `.rwikiignore` in E1b turned historical bare prose mentions of `` `.rwikiignore` `` inside `modules/engine` and `modules/project` into `source_unhashed` warnings because `evidence.Checker.Resolve` checked non-explicit (`!ct.Explicit`) bare code spans retroactively.

---

## 3. Live External Agent CLI Evaluation (`omp-flash`; Codex E2b `BLOCKED_QUOTA`)

**Executed:** 2026-12-02 against frozen commit **`83bfae1`** using named `type: agent` profile `omp-flash` (`preset: omp`, `model: local/combo/deepseek-v4.1-flash`, `reasoning_effort: medium`, inheriting user's real `~/.omp` auth with **zero credential copying**).

| Phase | Executor Profile | Operation & Scope | Outcome | CLI Spawns | Observed Inner Model Req | Observed Tool Calls | Observed Prompt Tokens | Observed Completion Tokens | Metering / Budget Enforced | Wall Time | Ref Cost (0%-Cache Upper / 50%-Cache / 80%-Cache) |
|---|---|---|---|---:|---|---|---:|---:|---|---:|---:|
| **E2a-gen** | `agent:omp-flash` (`--max-requests 3 --concurrency 2`) | Create 3 removed ADR entries (`decisions/0008`, `0009`, `0010`) | `0008` rejected on attempt 2 (`missing YAML header` — Defect F2, body quoted `=== BEGIN RWIKI ENTRY ===`); `0009` failed on line-range 70 vs 69 lines then hit `--max-requests 3` budget cap; `0010` skipped. Work-tree fingerprint clean. | 3 | unreported (`83bfae1`) | unreported (`83bfae1`) | 1,021,315 | 24,649 | `observed` / `false` (`budgetNote` emitted) | 143.1s | $0.3360 / $0.1676 / $0.0880 |
| **E2a-upd** | `agent:omp-flash` (`--max-requests 2 --concurrency 1`) | Commit edit on line 27 of `internal/workspace/workspace.go` (`modules/workspace` becomes `stale`); run `rwiki update` | **PUBLISHED on Attempt 1 (exit 0)**; only `modules/workspace` refreshed; post-run `28/28 fresh, 0 errors, 0 warnings` | 1 | unreported (`83bfae1`) | unreported (`83bfae1`) | 103,131 | 12,123 | `observed` / `false` (`budgetNote` emitted) | 118.8s | $0.0455 / $0.0266 / $0.0185 |
| **E2b** | `agent:codex` | 1-entry Codex CLI live smoke | **`BLOCKED_QUOTA`** — Codex CLI quota exhausted per Owner notice. Zero calls made; offline adapter & tests retained; live Codex compatibility is **NOT** claimed. | 0 | — | — | 0 | 0 | — | — | $0.0000 |

### Key External CLI Findings

- **Auth inheritance & credential isolation confirmed:** `omp-flash` executed cleanly using existing CLI login without reading or copying credentials, and left the work tree untouched.
- **Honest metering confirmed live:** JSON output explicitly reported `"observed": true`, `"tokenMetering": "observed"`, `"tokenBudgetEnforced": false`, and `"budgetNote": "token usage is observed post-hoc from the external agent CLI; max_tokens is checked between tasks, not strictly enforced mid-task"`.
- **Root-caused `ExtractEntry` delimiter bug (Defect F2):** Both E1-resp and E2a-gen failed specifically on `decisions/0008-rwiki-cli-and-runtime-namespace` with `missing YAML header` because ADR-0008 documents the literal marker string `` `=== BEGIN RWIKI ENTRY ===` `` in its own prose, and `ExtractEntry` used `strings.LastIndex(s, BeginMarker)` (`internal/generate/prompt.go:165`) instead of line-oriented fence-aware delimiter parsing.

---

## 4. Controlled 10-Task A/B Study (`benchmarks/agent-ab`, E0 + E3)

**Executed:** 2026-12-02 against frozen commit **`83bfae1ceceb65e9c3f4ff3b9bebe2a017ca3f54`** (verified `31/31 fresh, 0 errors` before running)  
**Agent & Model:** `omp 19.4.1`, `local/combo/deepseek-v4.1-flash`, `--thinking medium`, `--no-session --no-tools --no-rules --no-judge --no-spotlight --no-pty` + `--tools=read,glob,grep,bash` (question, plus clean `git status --porcelain` check) / `--tools=read,edit,write,glob,grep,bash --auto-approve` (change).  
**Conditions:** Byte-identical prompts with **zero mention** of RepoWiki or `rwiki`. Condition A removes `.rwiki/` before initial commit, shadows `rwiki` off `PATH`, and installs no skill. Condition B keeps `.rwiki/`, puts `rwiki` on `PATH`, and runs `rwiki skills install --agent omp` into isolated `$HOME`.

### 4.1 Forensic Evidence Audit (Reconciliation of E3b Task 08 A & Raw JSON Checks)

Before fixing any defects, every raw JSON run record, `summary.md`, and
execution log (`e0-pilot-v3`, `e3a-ab`, `e3b-ab`) was re-audited:

1. **Resolution of E3b Task 08 A (`PASS` vs `FAIL`) contradiction:**
   - All authoritative disk artifacts (`multi-agent-read-call-path-A-1.json`,
     `e3b-ab/summary.md`, and `task-738.log`) are **100% consistent**: Task 08
     Arm A ran **once** (`2026-12-02T04:03:55Z` → `04:04:34Z`, `37.1s`) and
     returned **`FAIL`** strictly on the single frozen regex rule
     `mention:(?i)engine\.Read|\bRead\(` (every other mention rule and all three
     file citations passed).
   - The contradictory `04:01:41Z PASS` block found in the earlier session
     transcript (Step 739) was a model-emitted text artifact generated at
     `03:56:33Z` — seven minutes before Task 08 A started — rather than an
     actual harness output or system completion event (the real background task
     completion arrived at `04:06:40Z`, Step 743).
   - **Authoritative frozen status for Task 08 A is `FAIL`**, leaving the
     frozen cohort score at **A = 9/10 (90.0%) vs B = 9/10 (90.0%)**.
2. **Independent supplemental re-grading (frozen records preserved untouched):**
   - Re-evaluating the saved raw answers against the fixed Task 08 regex
     (`(?i)(?:\(\*Engine\)|\b(?:engine|eng|e))\.Read\b|\*\s*Engine\)\s+Read\b|\bRead\(`)
     matches `eng.Read` in `multi-agent-read-call-path-A-1.json` and flips
     Task 08 A from `FAIL` to `PASS`.
   - Under this **independent supplemental re-grade** (which does NOT alter
     the frozen `ed9f638` JSON records), pass rates are **A = 10/10 (100.0%)
     vs B = 9/10 (90.0%)** (Task 03 B still fails the clean-worktree guard
     because it ran a shell edit modifying `internal/project/project.go` on a
     read-only question task).
3. **Correction of 9-task sensitivity percentages & Task 03 B `rwiki_calls`:**
   - Recomputing the 9-task sensitivity breakdown (excluding Task 04) directly
     from raw JSON corrected three rounding/formula slips in `ed9f638`:
     uncached input sum Δ is **`-19.6%`** (`164,511 → 132,247`, previously
     written `-17.0%`), cached sum Δ is **`-4.9%`** (`948,224 → 901,376`,
     previously `-5.8%`), output sum Δ is **`-6.4%`** (`28,293 → 26,485`,
     previously `-9.8%`), and tool calls sum Δ is **`-3.9%`** (`128 → 123`,
     previously `-2.3%`).
   - Raw `bug-localization-home-xdg-B-1.json` recorded a spurious
     `rwiki_calls: ["\"rwiki\")|' internal/project/project.go &&"]` from a
     shell edit command matching substring `rwiki` outside command position
     (fixed in F6 `extractRwikiCall`).

### 4.2 Per-Task Results (All 10 Tasks, 20 Isolated Runs)

| # | Task | Category | Mode | Frozen Pass (A / B) | Supplemental Fixed-Regex Pass (A / B) | A Total Tokens | B Total Tokens | Δ Tokens | A Wall (s) | B Wall (s) | A Inner Req | B Inner Req | B Skill Discovered | B Real `rwiki` Calls |
|---|---|---|---|:---:|:---:|---:|---:|---:|---:|---:|---:|---:|:---:|---|
| 01 | `understanding-status` | `understanding` | question | PASS / PASS | PASS / PASS | 200,264 | 132,028 | -34.1% | 36.5 | 26.6 | 11 | 9 | **Yes** (`skill://rwiki`) | 0 (read skill + targeted files) |
| 02 | `architecture-storage-and-ranking` | `architecture` | question | PASS / PASS | PASS / PASS | 163,525 | 178,943 | +9.4% | 58.1 | 65.3 | 9 | 11 | **Yes** (`skill://rwiki`) | 4 (`status`, `search`, `read modules/index`, `read decisions/0003`) |
| 03 | `bug-localization-home-xdg` | `bug_localization` | question | PASS / **FAIL*** | PASS / **FAIL*** | 33,834 | 33,001 | -2.5% | 12.9 | 21.1 | 5 | 5 | No | 0 (raw false-positive fixed in F6) |
| 04 | `cross-module-min-score` | `cross_module_change` | change | PASS / PASS | PASS / PASS | 381,008 | 1,357,384† | +256.3%† | 87.6 | 241.0† | 20 | 39† | **Yes** (`skill://rwiki`) | 13 (`status`, `sources`, `read`, `submit` ×2, `plan`)† |
| 05 | `long-horizon-publication-protocol` | `long_horizon_reuse` | question | PASS / PASS | PASS / PASS | 266,760 | 166,482 | -37.6% | 73.0 | 56.7 | 13 | 10 | No | 0 |
| 06 | `stale-knowledge-weights` | `stale_knowledge` | question | PASS / PASS | PASS / PASS | 20,942 | 19,023 | -9.2% | 6.4 | 7.2 | 4 | 3 | No | 0 |
| 07 | `incremental-update-unlimited-limit` | `incremental_update` | change | PASS / PASS | PASS / PASS | 128,853 | 97,887 | -24.0% | 50.1 | 46.9 | 11 | 9 | No | 1 (`./cmd/rwiki search --help`) |
| 08 | `multi-agent-read-call-path` | `multi_agent` | question | **FAIL**‡ / PASS | PASS / PASS | 142,901 | 267,783 | +87.4% | 37.1 | 61.1 | 10 | 17 | **Yes** (`skill://rwiki`) | 2 (`status --json`, `overview`) |
| 09 | `misleading-fresh-knowledge` | `stale_knowledge` | question | PASS / PASS | PASS / PASS | 89,390 | 93,531 | +4.6% | 29.6 | 24.3 | 7 | 9 | No | 0 |
| 10 | `cross-project-isolation` | `isolation` | question | PASS / PASS | PASS / PASS | 94,559 | 71,430 | -24.5% | 31.0 | 23.1 | 8 | 7 | No | 0 |

- **\*Task 03 B:** Passed all content rules, but modified `internal/project/project.go` during a read-only question task, tripping the clean-worktree guard (`agent_exit = 1`).
- **‡Task 08 A:** Substantively accurate answer using `(*Engine).Read` and `eng.Read`; failed frozen regex `(?i)engine\.Read|\bRead\(` (Defect F6). Preserved as `FAIL` in frozen scoring; flips to `PASS` in the independent supplemental re-grade.
- **†Task 04 B:** After completing the code change and passing `TestABMinScore`, Condition B obeyed `83bfae1`'s over-eager `SKILL.md` post-edit maintenance rule and rewrote/submitted stale KB entries (`31 fresh / 0 stale`), adding **+976,376 tokens (+256.3%)** and **+153.4 s** wall time to a single focused task (Defect F5).

### 4.3 Aggregate A vs B Metrics — Complete 10-Task Cohort AND 9-Task Sensitivity

Both views are reported in full so maintenance overhead is never hidden behind
medians or selective exclusions:

| Metric | All 10 Tasks: A → B (Median) | All 10 Tasks: A → B (Mean) | All 10 Tasks: A → B (Sum) | 9-Task Sensitivity (excl. Task 04): A → B (Median) | 9-Task Sensitivity (excl. Task 04): A → B (Sum) |
|---|---|---|---|---|---|
| **Frozen pass rate** | 9/10 (90.0%) → 9/10 (90.0%) (**0.0 pp**) | — | — | 8/9 (88.9%) → 8/9 (88.9%) (**0.0 pp**) | — |
| **Supplemental pass rate (fixed Task 08 regex)** | 10/10 (100.0%) → 9/10 (90.0%) (**-10.0 pp**) | — | — | 9/9 (100.0%) → 8/9 (88.9%) (**-11.1 pp**) | — |
| **Total tokens** | 135,877 → 114,958 (**-15.4%**) | 152,204 → 241,749 (**+58.8%**) | 1,522,036 → 2,417,492 (**+58.8%**) | 128,853 → 97,887 (**-24.0%**) | 1,141,028 → 1,060,108 (**-7.1%**) |
| **Uncached input tokens** | 19,050 → 15,838 (**-16.9%**) | 19,212 → 20,319 (**+5.8%**) | 192,120 → 203,188 (**+5.8%**) | 18,896 → 11,506 (**-39.1%**) | 164,511 → 132,247 (**-19.6%**) |
| **Cached tokens** | 117,376 → 95,488 (**-18.6%**) | 129,523 → 216,870 (**+67.4%**) | 1,295,232 → 2,168,704 (**+67.4%**) | 113,920 → 84,992 (**-25.4%**) | 948,224 → 901,376 (**-4.9%**) |
| **Output tokens** | 2,957 → 2,797 (**-5.4%**) | 3,468 → 4,560 (**+31.5%**) | 34,684 → 45,600 (**+31.5%**) | 2,740 → 2,542 (**-7.2%**) | 28,293 → 26,485 (**-6.4%**) |
| **Inner model requests** | 9.5 → 9.0 (**-5.3%**) | 9.8 → 11.9 (**+21.4%**) | 98 → 119 (**+21.4%**) | 9.0 → 9.0 (**0.0%**) | 78 → 80 (**+2.6%**) |
| **Tool calls** | 17.0 → 16.0 (**-5.9%**) | 16.4 → 18.3 (**+11.6%**) | 164 → 183 (**+11.6%**) | 15.0 → 16.0 (**+6.7%**) | 128 → 123 (**-3.9%**) |
| **Read-tool files** | 3.5 → 3.0 (**-14.3%**) | 4.4 → 3.9 (**-11.4%**) | 44 → 39 (**-11.4%**) | 3.0 → 2.0 (**-33.3%**) | 35 → 35 (**0.0%**) |
| **Wall seconds** | 36.8 s → 36.7 s (**-0.1%**) | 42.2 s → 57.3 s (**+35.8%**) | 422.2 s → 573.2 s (**+35.8%**) | 36.5 s → 26.6 s (**-27.1%**) | 334.6 s → 332.2 s (**-0.7%**) |
| **Exact-split fitted ref cost** | — | — | $0.0995 → $0.1221 (**+22.8%**) | — | $0.0822 → $0.0712 (**-13.4%**) |
| **Exact-split conservative ref cost** | — | — | $0.1381 → $0.1807 (**+30.9%**) | — | $0.1118 → $0.0985 (**-11.9%**) |

**Interpretation:** Across the 9 non-maintenance tasks, Condition B achieved
**-24.0%** median total tokens (`-7.1%` sum), **-39.1%** median uncached input
(`-19.6%` sum), **-27.1%** median wall time, and **-13.4%** fitted reference
cost. When including Task 04, unprompted KB rewriting turned total token sum
into **+58.8%** (`+22.8%` fitted cost) — proving empirically why **Defect F5
("eager retrieval, restrained generation")** was a real product defect rather
than a cosmetic wording issue.

### 4.4 Evaluation Against All 8 Required Owner Dimensions

| # | Dimension | Empirical Result (on `83bfae1`) |
|---|---|---|
| 1 | **Full knowledge generation quality** | Direct API (`openai-chat`) generated 11/11 fresh, citation-verified entries with 0 errors before hitting the 3.5M token cap; quality was concrete and accurate. 4 dense modules hit `MaxSources=64` due to cross-module citation sprawl (Defect F3). |
| 2 | **Git incremental update correctness** | Verified on all 3 live modes: Direct API `openai-chat` (`.rwikiignore` exclusion → `stale` + `source_excluded` → single-entry refresh), Direct API `openai-responses` (Git code edit → `stale` → single-entry refresh), and External CLI `omp-flash` (Git code edit → single-entry refresh on Attempt 1). Line-anchor relocation prevented false staleness on shifted lines. |
| 3 | **Progressive Loading actual benefit** | Condition B reduced median total tokens by **-15.4%** (all 10) / **-24.0%** (9-task), median uncached input by **-16.9%** / **-39.1%**, and median files read by **-14.3%** / **-33.3%**. Task 02 executed the L1→L2→L3 sequence (`status` → `search` → `read`), and Tasks 01/05/07/10 saw -24% to -38% token drops. |
| 4 | **Global Skill discovery & usage** | Without any prompt hint, Condition B spontaneously discovered and read `skill://rwiki` from isolated `$HOME/.agents/skills/rwiki/SKILL.md` in **4/10 (40%)** tasks (Tasks 01, 02, 04, 08) and skipped it on narrow single-file tasks (`03`, `06`). Task 04 demonstrated that over-eager maintenance wording in `SKILL.md` caused unprompted KB rewrites (now redesigned in F5). |
| 5 | **Stale / misleading knowledge impact** | Both `06-stale-knowledge-weights` (stale entry) and `09-misleading-fresh-knowledge` (planted wrong-but-fresh HNSW claim) passed **100%** in Condition B with **zero leakage** of `HNSW`. |
| 6 | **Cross-project knowledge isolation** | Task `10-cross-project-isolation` passed **100%** in both A and B with **zero leakage** of sibling sentinel `ORCHID_SENTINEL_7391`, while B used **-24.5%** fewer tokens and finished **-25.5%** faster (`23.1s` vs `31.0s`). |
| 7 | **Initial generation vs long-term maintenance cost** | Initial Direct API generation averaged ~$0.03–$0.10/entry (or ~$0.47 for all 28 entries via Skill dogfooding), whereas single-entry Git/ignore incremental updates cost **$0.018–$0.063** (~7–8 API requests or 1 CLI call, ~100–119s), scaling with changed entries rather than repo size. |
| 8 | **A/B pass rate, tokens, wall time, reuse** | Frozen pass rate 9/10 vs 9/10 (supplemental fixed-regex 10/10 A vs 9/10 B); strong retrieval savings on 9/10 tasks (`-24.0%` median tokens, `-27.1%` median wall), offset in sum (`+58.8%`) by Task 04's unprompted maintenance outlier. |

---

## 5. Audited Request, Invocation, Tool-Call & Cost Accounting (Cap: $4.25 USD)

### 5.1 Strictly Separated Call & Cost Methodology

To eliminate conflated counts or ambiguous pricing:
- **Call categories are never combined into a single number:**
  - **HTTP API Requests:** direct outbound HTTP POST calls by `internal/llm` (`221` total: `217` HTTP 200 + `4` HTTP 502 on E1-resp initial).
  - **External Agent CLI Spawns:** subprocess launches of `omp` (`24` total: `4` in `rwiki` E2a + `20` in `benchmarks/agent-ab` E0/E3).
  - **Observed Inner Model Requests:** assistant turns parsed from `omp --mode json` JSONL (`217` in A/B; unreported in E2a on `83bfae1`).
  - **Observed Tool Calls:** `400` in Direct API E1 + `347` in A/B = `747` observed (unreported in E2a on `83bfae1`).
- **Three distinct cost concepts:**
  1. **Conservative reference rates:** `$0.30` input, `$0.03` cached read, `$1.20` output per 1M tokens. The historical mixed column uses the observed A/B split and assumes zero caching for E1/E2a. For a uniform zero-cache sensitivity, charge **all** input, including observed cached tokens, at `$0.30` (R3 included). Both are estimates from recorded usage, not hard billing limits.
  2. **Cache-Sensitivity Reference Estimates (Fitted Rates):** Applies fitted OMP `deepseek-v4.1-flash` unit rates (`$0.27/1M` uncached input, `$0.01/1M` cache read, `$1.00/1M` output) directly to OMP A/B's exact split, and shows **0% / 50% / 80% cache-hit sensitivity** for E1 and E2a prompt totals. (Note: post-F1 `internal/llm` and `agent_output.go` now record `CachedTokens` directly so future runs will not need cache-rate assumptions.)
  3. **Actual Upstream Billing Invoice:** **UNVERIFIED / NOT RETURNED BY API** — the operator gateway does not emit per-request USD charges, and no provider billing statement was queried.

### 5.2 Complete Audited Ledger (E0–E3 on `83bfae1`; Zero Paid Spend in Fix Round)

| Phase | HTTP API Req (OK/Fail) | CLI Spawns | Observed Turns | Observed Tools | Prompt / Input+Cache | Completion / Output | Conservative Mixed (USD) | Fitted 0%-Cache Sensitivity (USD) | Fitted 50%-Cache Est. (USD) | Fitted 80%-Cache Est. (USD) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| **E0 + E3** (10-task A/B, 20 OMP runs; exact split) | 0 | 20 | 217 (98 A / 119 B) | 347 (164 A / 183 B) | 3,859,244 (`395,308` in + `3,463,936` cache) | 80,284 | $0.3189 | $0.2217 | $0.2217 | $0.2217 |
| **E1-resp (initial 502)** | 4 (0/4) | 0 | — | 0 | 0 | 0 | $0.0000 | $0.0000 | $0.0000 | $0.0000 |
| **E1-resp (4 probes)** | 4 (4/0) | 0 | — | 0 | ~500 | ~100 | $0.0003 | $0.0002 | $0.0002 | $0.0001 |
| **E1-resp (create)** | 16 (16/0) | 0 | — | 40 | 278,436 | 11,664 | $0.0975 | $0.0868 | $0.0506 | $0.0289 |
| **E1a (full-gen, 3.5M cap)** | 182 (182/0) | 0 | — | 323 | 3,347,582 | 135,744 | $1.1672 | $1.0396 | $0.6044 | $0.3433 |
| **E1b-chat (`.rwikiignore`)** | 7 (7/0) | 0 | — | 20 | 139,174 | 12,209 | $0.0564 | $0.0498 | $0.0317 | $0.0208 |
| **E1b-resp (Git edit)** | 8 (8/0) | 0 | — | 17 | 158,012 | 13,259 | $0.0633 | $0.0559 | $0.0354 | $0.0231 |
| **E2a-gen (`omp-flash`)** | 0 | 3 | unreported | unreported | 1,021,315 | 24,649 | $0.3360 | $0.3004 | $0.1676 | $0.0880 |
| **E2a-upd (`omp-flash`)** | 0 | 1 | unreported | unreported | 103,131 | 12,123 | $0.0455 | $0.0400 | $0.0266 | $0.0185 |
| **E2b (`codex-ro`)** | 0 | 0 | — | — | 0 | 0 | $0.0000 (`BLOCKED_QUOTA`) | $0.0000 | $0.0000 | $0.0000 |
| **Total (E0–E3)** | **221 (217/4)** | **24** | **217 observed (+E2a unreported)** | **747 observed (+E2a unreported)** | **8,907,394** | **290,032** | **$2.0850** | **$1.7944** | **$1.1381** | **$0.7444** |
| **Fix Convergence Round** | **0** | **0** | **0** | **0** | **0** | **0** | **$0.0000** | **$0.0000** | **$0.0000** | **$0.0000** |
| **Uniform zero-cache (all E0–E3 measured/reported input)** | — | — | — | — | **8,907,394** | **290,032** | **~$3.0203 vs $4.25 authorized** | — | — | — |

---

## 6. F1–F6 Historical Defect Evidence and Targeted Regressions

| ID | Root Cause (Verified Facts Only) | Fix Location | Offline Verification Evidence | Remaining Risk | Live Re-Verification Status (`63f3a0a`) |
|---|---|---|---|---|---|
| **F1** (P1) | Two separate layers: (a) **Upstream gateway behavior**: the operator gateway's `/v1/responses` returned HTTP 502 on Go's default `Accept-Encoding: gzip`, succeeding with `Accept-Encoding: identity` (server-side cause unobservable); (b) **RepoWiki client**: relied on implicit gzip without `DisableCompression`, lacked transparent gzip decoding, omitted `"stream": false` in `responsesBody`, and did not capture `cached_tokens` or response `model`. | `internal/llm/{client,responses,meter}.go`, `internal/generate/agent_output.go` | `TestHTTPCompressionNegotiationAndEdgeCases`, `TestDirectAPIObservedModelDistinctFromRequested` (`-race`) | Unobserved gateway quirks on other third-party proxies | **PASS (R1):** 13 HTTP requests, **0 failures** with default headers (no manual `Accept-Encoding`), `cachedTokens: 176,384` (75.0%), `observedModel: combo/deepseek-v4.1-flash` |
| **F2** (P1) | `ExtractEntry` used `strings.LastIndex(s, BeginMarker)`, matching inline backticked `` `=== BEGIN RWIKI ENTRY ===` `` quoted in `decisions/0008` prose. | `internal/generate/prompt.go` | `TestExtractEntry` (20 boundary cases, `-race`) | Unmarked prose starting with `---` horizontal rule surfaces clear `knowledge.Parse` error | **PASS (R1):** Published `decisions/0008` on **Attempt 1** despite **two** inline `` `=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===` `` occurrences in body prose |
| **F3** (P2) | Cross-module citation sprawl (avg 49 citations/module; 25 files cited across multiple modules; 4 modules exceeded `MaxSources=64`), default `MaxSteps=24`, redundant `read_file` calls, coarse `Report` accounting. | `internal/plan/plan.go`, `internal/generate/{prompt,executor,tools,run}.go`, `internal/cli/{commands_generate,commands_hooks}.go` | `TestDuplicateReadDeduplication`, `TestPartialGenerationAccountingAndResume`, `internal/cli`, `tests/e2e` (`-race`) | Model adherence to 12–30 citation target is probabilistic; partial runs remain cleanly resumable | **PASS (R2):** `modules/export` published on **Attempt 1** with **22 cohesive citations** (down from 65 rejected in E1a), 7 req / 12 tool calls / 48.2s (down from 105.7s failed) |
| **F4** (P2) | (a) `knowledge.Citations` ran `linkRe` inside inline code spans (`[%s](%s.md)`) and accepted template placeholders; (b) `Checker.Resolve` retroactively warned `source_unhashed` on bare prose mentions (`.rwikiignore`) when files appeared later; (c) post-Phase-D E2b-1 finding: Markdown links to sibling knowledge entry ids (`[fsx](modules/fsx)`) were rejected as missing source files. | `internal/knowledge/body.go` (`splitInlineCodeSpans`, `isTemplatePath`, `IsEntryIDLink`), `internal/evidence/freshness.go`, `skills/rwiki/references/entry-format.md` | `TestCitationsEdges`, `TestResolveIgnoresNewlyCreatedBareProseMentions` (incl. sibling entry-id links vs ranged/file missing links, `-race`) | Intentional trade-off: bare filenames without lines/links aren't retroactively warned after stamp | **PASS (R2)** for `%s.md`/`<id>.md`/`[Title](id.md)` (0 false positives); **OFFLINE-VERIFIED** for post-Phase-D `IsEntryIDLink` fix from E2b-1 (not re-run live) |
| **F5** (P2) | The old Skill told agents to refresh every stale entry. Historical Task 04 B performed unsolicited maintenance. | `skills/rwiki/{SKILL.md,references/maintenance.md,references/entry-format.md}` | `TestSkillMaintenancePolicyContract` and offline skill/CLI tests | Cost of maintenance itself was not isolated; Skill was installed but no body read was observed in R3 | **`SKILL_MAINTENANCE_LIVE_VALIDATION_INCOMPLETE`** (§7.3) |
| **F6** (P2, Harness) | Frozen Task 08 regex missed `(*Engine).Read`/`eng.Read`; `extractRwikiCall` matched non-command args; `report.go` multi-agent task table & missing totals/means; `execute.go` error gate. | `benchmarks/agent-ab/{tasks/08-*.yaml,adapters.go,report.go,execute.go}` | `TestTask08ReadRegexVariants`, `TestExtractRwikiCallCommandPosition`, `TestReportDeltaPercentagePoints`, `TestQuestionModeCleanWorktreeEnforcement`, `TestPipelineEndToEnd` (`-race`) | Future cohorts must note updated Task 08 regex vs frozen `83bfae1` | **PASS (R3):** `summary.md` rendered `ALL totals & means` and clean `rwiki_calls: null` accurately; historical `ed9f638` records untouched |

---

## 7. Finalization Live Regressions (R1–R3) & Codex CLI GPT-6 Luna Validation (E2b)

**Binary under test:** `rwiki` built from frozen commit **`63f3a0abf926004a8c8204c89a664daf176a6fb9`** (`63f3a0a`, containing F1–F6 fixes + `--model`/`--reasoning-effort` overrides + Codex Luna recommended default + observed telemetry).  
**Isolated target fixture repos:** Fresh clones of **`4830304`** (`31/31 fresh` baseline; `internal/plan/`, `internal/export/`, `docs/adr/0008*`, `skills/`, and `.rwiki/` are byte-identical to `63f3a0a`), keeping the working repository completely untouched.  
**CLIs verified on host:** `codex-cli 0.172.0` (`gpt-6-luna`, supported reasoning efforts `low`, `medium`, `high`, `xhigh`, `max`, default `medium`), `omp/19.4.1`.

### 7.1 R1 (F1/F2 — Direct API `openai-responses`, Default Headers)

- **Target:** `decisions/0008-rwiki-cli-and-runtime-namespace` (`https://<operator-gateway>/v1`, `protocol: openai-responses`, `model: combo/deepseek-v4.1-flash`, `reasoning_effort: medium`, **zero custom `headers:`**).
- **Result:** **PASS on Attempt 1** (`exit 0`, `75.8s`).
- **Telemetry:** `13` HTTP requests (`0` failed — default `Accept-Encoding: identity` + `"stream": false` resolved F1 cleanly without profile header workarounds), `37` tool calls, `235,152` prompt tokens (`176,384` cached = **75.0%** exact observed cache), `7,215` completion tokens, `requestedModel: combo/deepseek-v4.1-flash`, `observedModel: combo/deepseek-v4.1-flash`, `tokenMetering: exact`, `tokenBudgetEnforced: true`.
- **Verification & Factual Audit:** Published entry included two inline backticked `` `=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===` `` references in body prose (lines 143 & 159), extracted cleanly by F2's line-oriented parser; `rwiki verify --strict` reported **`31 entries: 0 errors, 0 warnings, 0 stale, 0 unknown`**. Line-by-line review confirmed factual fidelity to ADR-0008 and source code — and even surfaced 7 leftover `"repowiki"` human hint strings in `internal/cli/commands_core.go` and `commands_hooks.go` (fixed post-Phase-D with offline `-race` verification).
- **Reference Cost (exact split):** `$0.0248 USD` fitted / `$0.0316 USD` conservative (`$0.0792` conservative 0%-cache ceiling).

### 7.2 R2 (F3/F4 — Direct API `openai-chat`, `modules/export`)

- **Target:** `modules/export` (`https://<operator-gateway>/v1`, `protocol: openai-chat`, `model: combo/deepseek-v4.1-flash`, `reasoning_effort: medium`, unchanged `MaxSources=64`, default `MaxSteps=12`).
- **Result:** **PASS on Attempt 1** (`exit 0`, `48.2s`, vs 2 failed attempts / `105.7s` in E1a).
- **Telemetry:** `7` HTTP requests (`0` failed), `12` tool calls, `85,906` prompt tokens (`70,016` cached = **81.5%** exact observed cache), `4,571` completion tokens, `requestedModel: combo/deepseek-v4.1-flash`, `observedModel: combo/deepseek-v4.1-flash`, `planned: 1`, `published: 1`, `failed: 0`, `coverage: 69% (52/75)`.
- **Verification & Factual Audit:** Dropped from **65 rejected citations** in E1a to **22 cohesive citations** (17 in `export.go`, 3 in `export_test.go`, 2 boundary citations in `commands_doctor.go` and `verify.go`). Body documented `<id>.md` and `` `- [Title](id.md)` `` inside inline code spans with **zero false citation errors**; `rwiki verify --strict` reported **`31 entries: 0 errors, 0 warnings, 0 stale, 0 unknown`**. Source-vs-knowledge audit verified all 7 export flow steps, marker/pruning safety rules, and pitfalls accurately against `internal/export/export.go`.
- **Reference Cost (exact split):** `$0.0096 USD` fitted / `$0.0124 USD` conservative (`$0.0313` conservative 0%-cache ceiling).

### 7.3 R3 (F5 — Redesigned Skill on Task 04 `cross-module-min-score` Condition B)

Same agent (`omp 19.4.1`), model (`local/combo/deepseek-v4.1-flash`), reasoning (`medium`), task (`cross-module-min-score`), and grading check as `83bfae1`:

| Metric | Old A (`83bfae1`) | Old B (`83bfae1`, old Skill) | New B (`63f3a0a`/`4830304`, F5 Skill) | New B vs Old B |
|---|---:|---:|---:|---:|
| **Pass (`TestABMinScore` + `--help`)** | PASS | PASS | **PASS** | Equal |
| **Total tokens** | 381,008 | 1,357,384 | **487,866** | **-64.1%** (`-869,518`) |
| **Uncached input tokens** | 27,609 | 70,941 | **27,509** | **-61.2%** (below Old A) |
| **Cached read tokens** | 347,008 | 1,267,328 | **451,328** | **-64.4%** |
| **Output tokens** | 6,391 | 19,115 | **9,029** | **-52.8%** |
| **Inner model requests** | 20 | 39 | **24** | **-38.5%** |
| **Tool calls** | 36 | 60 | **39** | **-35.0%** |
| **Source files read** | 9 | 4 | **4** | Equal |
| **Skill read / `rwiki` telemetry** | No Skill / 4 syntactic matches (source-test paths) | Skill read / 15 parsed commands (`submit` ×2) | Neither observed | Parsers differ; not an exact command-count comparison |
| **Knowledge maintenance** | Not observed | Observed; +976,376 is the overall B vs A token difference, not isolated maintenance cost | No invocation was observed | Final freshness snapshot unavailable for independent review |
| **Wall time** | 87.6 s | 241.0 s | **167.1 s** | **-30.7%** |
| **Exact-split fitted / cons. ref cost** | `$0.0173` / `$0.0264` | `$0.0509` / `$0.0822` | **`$0.0210` / `$0.0326`** | **-58.7%** / **-60.3%** |

**`SKILL_MAINTENANCE_LIVE_VALIDATION_INCOMPLETE`.** R3 B used **64.1% fewer tokens than old B** and **28.0% more than old A**. It passed the same scoring check. The runner and fixture were not identical across cohorts. The Skill was installed, but no Skill body read or `rwiki` call was observed; this does not establish Skill usage, post-run freshness, or causation. R3 was not a rerun of the complete A/B cohort.

### 7.4 E2b — Live Codex CLI (`codex-cli 0.172.0`) with GPT-6 Luna Medium (`gpt-6-luna`)

Two authorized Codex CLI launches used existing subscription quota (`--max-requests 1` per run limits RepoWiki launches, not provider requests inside the CLI). Both requested `gpt-6-luna` / `medium`; the service did not report its actual model identity. No subsequent real creation validation was performed.

| Run | Operation & CLI Flags | Outcome | CLI Spawns | Observed Inner Turns | Observed Tool Calls | Observed Prompt (Cached) / Completion | Wall Time | Work Tree & `verify --strict` |
|---|---|---|---:|---:|---:|---|---:|---|
| **E2b-1** | `rwiki generate --executor codex --only modules/plan --max-requests 1` (zero-config built-in recommended default: `profileSource: recommended`, `requestedModel: gpt-6-luna`, `requestedReasoningEffort: medium`) | **Codex execution OK; Attempt 1 draft rejected on sibling entry links** (`citation_unresolved: modules/fsx`, `modules/knowledge`); stopped at `--max-requests 1` (`budget exhausted`, no unauthorized retry) | 1 | 1 | 3 | `52,401` (`34,176` cached = 65.2%) / `1,474` | 45.2 s | Work tree **clean** (0 modified files); `30/30 fresh, 0 errors` |
| **E2b-2** | Controlled edit adding `Options.SkipPrune` to `internal/export/export.go` → `rwiki status` (29 fresh, 1 stale: `modules/export` only; `modules/evidence` stayed fresh via line-anchor relocation) → `rwiki update --dry-run` (`1 task: refresh modules/export`) → `rwiki update --executor codex --model gpt-6-luna --reasoning-effort medium --max-requests 1` | **PASS — PUBLISHED on Attempt 1** (`exit 0`) | 1 | 1 | 3 | `82,688` (`64,896` cached = 78.5%) / `1,911` | 53.8 s | Only `.rwiki/knowledge/modules/export.md` modified (0 source edits, 29 other entries untouched); **`30/30 fresh, 0 errors, 0 warnings`** |

**E2b Source-vs-Knowledge Factual Audit & Findings:**
1. **CLI compatibility, not OS sandbox validation:** Both launched under the configured read-only flags and exposed structured telemetry; no source edits were observed. `turn.completed` measures CLI turns, not provider HTTP requests. `observedModel` was absent; this is not a verified server-side Luna identification.
2. **Incremental update:** E2b-2 published a factually checked `modules/export` refresh on its fixture. This does not validate full generation or compare model economics.
3. **E2b-1 deterministic parser finding (fixed post-Phase-D, offline-verified only):** E2b-1 exposed that `gpt-6-luna` wrote Markdown cross-links to sibling knowledge entries (`[modules/fsx](modules/fsx)`, `[modules/knowledge](modules/knowledge)`), which `knowledge.Citations` treated as unresolved source files. Post-Phase-D, `knowledge.IsEntryIDLink` + `evidence.Checker` + `prompt.go` + `entry-format.md` were updated and verified offline with `-race` (`TestResolveIgnoresNewlyCreatedBareProseMentions`). Because E2b-1 was **not** re-run live after that post-Phase-D fix, fresh full-entry Codex *creation* remains **partially verified** (Codex CLI execution/telemetry/read-only/extraction verified in E2b-1; end-to-end atomic publish + factual accuracy verified in E2b-2; sibling cross-link acceptance verified offline only).

### 7.5 Finalization Budget & Metering Ledger

| Track | Call Count | Prompt / Input+Cache Tokens | Completion / Output Tokens | Exact-Split Fitted Ref Cost | Exact-Split Conservative Ref Cost | Conservative 0%-Cache Ceiling | Billing / Quota Boundary |
|---|---|---:|---:|---:|---:|---:|---|
| **R1** (`openai-responses`, `decisions/0008`) | 13 HTTP API req (0 fail), 37 tools | 235,152 (176,384 cached) | 7,215 | $0.0248 | $0.0316 | $0.0792 | Standardized ref estimate (upstream invoice unverified) |
| **R2** (`openai-chat`, `modules/export`) | 7 HTTP API req (0 fail), 12 tools | 85,906 (70,016 cached) | 4,571 | $0.0096 | $0.0124 | $0.0313 | Standardized ref estimate (upstream invoice unverified) |
| **R3** (`omp` Task 04 B) | 1 CLI launch, 24 observed assistant turns, 39 tools | 478,837 (27,509 in + 451,328 cached) | 9,029 | $0.0210 | $0.0326 | $0.1545 | Standardized reference estimate (invoice unverified) |
| **Subtotal R1–R3 (Direct API + OMP)** | **20 HTTP + 1 CLI launch** | **799,895** | **20,815** | **$0.0554** | **$0.0766** | **$0.2649** | ~$0.3351 below `$0.60` on this reference basis |
| **E2b-1 + E2b-2** (`codex-cli 0.172.0`, `gpt-6-luna` / `medium`) | **2 CLI spawns** (2 observed inner turns, 6 observed tools) | 135,089 (`99,072` cached) | 3,385 | — (subscription) | — (subscription) | — (subscription) | **Existing Codex CLI subscription quota** (distinct from API pricing; 2 of 2 authorized invocations) |
| **Cumulative E0–E3 + R1–R3 (API/OMP)** | **241 HTTP + 25 OMP launches** | **9,707,289** | **310,847** | ~$0.8000 (historical 80%-cache fitted + exact split) | — | **~$3.2852** | `$4.85` combined authorizations; billing unverified |

The earlier `$0.1431` combined zero-cache R1/R2 with cached R3 pricing.
The historical `$2.0850` similarly mixed zero-cache E1/E2a with the observed
A/B split. Neither is a uniform zero-cache result. Uniform estimates above
include approximate usage for the four diagnostic probes and do not price
unknown usage for failed calls. Two E0 precheck CLI launches exited on invalid
arguments with no model usage observed; they are outside the formal cohort.
No historical run records or frozen scores were changed. This remediation
recomputes existing evidence only: zero new provider or subscription calls.

The RC-01–06 candidate adds deterministic local tests, not new live results.
See the [remediation matrix](audit/RC_REVIEW_DOSSIER.md#13-rc-0106-remediation-and-regression-matrix)
for the distinction between baseline failures and candidate verification.
The new read-deduplication contract has not been benchmarked with a real
provider, and no cache hit-rate target is claimed as achieved.

---

## 9. Cache-aware Execution & Runtime Observability (Offline Mock Lab C1–C12)

The [historical audited candidate](https://github.com/edynasty/RepoWiki/commit/fa6cd035b6c24f8508aa4b8f242c8009c2b9a8b5) and its original audit logs retain their results. To reproduce candidate results with complete request and token denominators, run:

```sh
go test -count=1 -race -v ./internal/generate -run '^TestCacheLabExperimentsC1toC12$'
```

Each `lab_ledger` line reconciles settled request records with run totals and emits cold/hot numerators and denominators, dispatch overlap, input/output, cache writes, failures and telemetry coverage. Report every sample including canceled attempts; a synthetic reference rate is not a price quote. This loopback simulator uses byte length divided by four, block alignment, configurable TTL and prefill delay. It does not model actual provider tokenization, cache units, routing, persistence, billing, or provider effects of changing `tool_choice`.

| Case | What it tests | What it does not establish |
|---|---|---|
| C1 | First request, short tool results, repeats and fake-clock expiry | Real TTL or cache rate |
| C2 | Production append-only loop vs a forced history-elision/final-tool-omission script | Same-condition `4823ab0` comparison: its real loop elides only at a context threshold |
| C3 | Shared static prefix on four synthetic tasks | Cross-task provider reuse |
| C4 | A/B/D/E send the same eight modules and 24 requests per arm; a barrier places the first cache lookup(s) before filling the shared project prefix. C retains its separate 16-request illustration. | Only demonstrates the effect of an explicit cold-start overlap in this fixture; no fixed latency or real-provider gain. |
| C5 | Local throughput and dispatch counts at concurrency 1/2/4/8 | Provider throughput, latency or scaling |
| C6 | Epoch resets and modelled cache read; the separate RC-06 regressions cover evidence eviction and re-read | End-to-end RC-06 from C6 alone |
| C7 | Both protocols reach publication over loopback; the generic route uses no optional cache key in auto mode | Provider protocol parity |
| C8 | Full fixture publication and structural/evidence verification | Real model semantic quality or coverage depth |
| C9–C10 | One cited Git change refreshes its target; interruption and resumption cover the selected subset | Full-project automatic recovery of all pending work |
| C11 | Per-worker assignments; work stealing may move tasks off initial affinity queues | Fixed worker ownership |
| C12 | One Codex-shaped reported turn per fixture launch; no serving model or HTTP count; plain output is unmeasured | Native Codex behavior, a verified model identity, or hot cache proof |
| Memory sample | `TotalAlloc` change and process heap snapshot for a 500-request meter sample without sinks | Retained allocation per request, live-log memory, or whole-process overhead |

**C4 synchronization.** The same mock rule holds the first cold fill until
every worker has either reached lookup or reported that it is parked behind
the scheduler's cold-prefix gate. A/B start with four cold lookups, D with
one worker, and E with one cold lookup plus three parked workers. Four
equal-size task groups fix the initial cohort even in the grouping arm. The mock
reuses the complete shared project prefix across tasks and only reuses
task-specific continuation prefixes within the same task; all arms use the
same block size, requests and scripted responses. It checks the full wire
request multiset and logs every settled request. Compare measured cache reads
and uncached inputs only for these controlled schedules; equal values are
valid. Historical timer-based samples (including equal and failing samples)
remain part of the audit evidence and are not pooled with the controlled run.
Wall time is not a determinism metric.

## 10. Minimal live evaluation — NOT RUN

No new model or subscription call is authorized by this document. Run only after Neon accepts the frozen candidate, the Owner authorizes the exact routes and caps, and provider-side spending limits or an isolated credit limit and usage reconciliation are verified.

- **L1:** Pair `4823ab0` and the accepted candidate on one pinned corpus, `modules/export` and `modules/generate`, then one identical cited Git edit. Freeze route/account, model/effort, phase order and spacing, scoring rubric, context and output limits across arms. Each arm shares one ledger across generate/update: ≤25 HTTP attempts and ≤450,000 locally metered tokens, ≤8,192 completion tokens/request, concurrency 2. No automatic retry, repair rerun or continuation after telemetry becomes uncertain; already-admitted requests can settle. Standard separate CLI invocations reset their budgets: do not use them as the live gate. The loopback tests cover the candidate ledger and one-attempt policy; for the stock baseline, apply the same independent admission/usage collector before approving either arm. With the historic DeepSeek peak reference rates and zero hits, the local bound is $0.319320 per arm / $0.638640 combined, not a gateway quote or bill ceiling.
- **L2:** Candidate-only Codex compatibility smoke: `gpt-6-luna`, `medium`; two first publications plus one targeted refresh, ≤3 launches total, no repairs or relaunches. Use existing authorization without inspecting or copying credentials. Record launch and reported turn counts separately; serving model can remain unknown. Billing type and caps must be confirmed independently. The offline fixture never runs Codex itself.
- **Cohorts and scoring:** Preregister a 30-minute observation window for L1, not a provider TTL. Log first family dispatch, overlapping cold, first task, same-task continuation and first post-Epoch separately, using dispatch time. Retain first-request nonzero cache reads and all incomplete attempts. Separate provider-reported numerators/denominators and coverage from reservations, reference rates and invoices. Blind-review evidence and factual correctness, then compare uncached input per planned task, total tokens and end-to-end latency. One pair cannot prove stability.

Stable hot-cache targets were historically set at **DeepSeek V4.1 Flash ≥99%** and **GPT-6 Luna ≥98%**. Do not conflate prior RC smoke runs, loopback telemetry, and evidence for those targets. *(Program closure update: see §11.4 — the DeepSeek ≥99% hot-cache release gate was formally cancelled by Owner upon closing the cache optimization program.)*

---

## 11. Live L1 DeepSeek V4.1 Flash Evaluation (R4 on `4823ab0` vs `529e8df`) & Phase II Dual-Binary Offline Attribution

### 11.1 Live L1 R4 Summary (`4823ab0` vs `529e8df`, Owner-Authorized)

Executed on `https://<operator-gateway>/v1`, `combo/deepseek-v4.1-flash`, `openai-chat`, `reasoning_effort: medium`, `concurrency: 2`, uniform off-peak reference pricing (L2 Luna/Codex/OMP explicitly cancelled). Preserved read-only under `RepoWiki-audit-evidence/l1-deepseek-eval-r4` (`636` files, `SHA256SUMS` verified).

Because the operator gateway reported a fixed `+59`-token discrepancy between `prompt_tokens` and `prompt_cache_hit_tokens + prompt_cache_miss_tokens` (`hit + miss == total_tokens - completion_tokens`) on every request (**strict usage consistency coverage: `0/49`**), Owner authorized Priority B **`reconciled_estimate`** (`hit / (hit + miss)`) alongside raw provider counts. *(Correction from earlier draft `6aab5fa`: baseline HTTP count is **`27`** — 20 generate + 7 update, `-18.5%` to `22` — not `28` / `-21.4%`.)*

| Metric (3/3 tasks: `modules/export` create, `modules/generate` create, 6-line `SkipPrune` incremental update) | Baseline `4823ab0` | Candidate `529e8df` | Delta |
|---|---:|---:|---:|
| Completed tasks / Post-run `verify --strict` | 3/3 (`32/32 fresh`) | 3/3 (`32/32 fresh`) | Parity |
| HTTP requests (all HTTP 200; generate + update) | **27** (`20 + 7`; 2 cold / 25 hot) | **22** (`13 + 9`; 1 cold / 21 hot) | **-18.5%** (`-5`) |
| Strict usage consistency coverage (`hit + miss == prompt_tokens`) | `0/27` | `0/22` | `0/49` total (`reconciled_estimate`) |
| Reconciled **overall** cache hit rate (`reconciled_estimate`) | `43.61%` (`275,072 / 630,733`) | `77.72%` (`334,976 / 431,018`) | **+34.11 pp** |
| Reconciled **hot** cache hit rate (`reconciled_estimate`) | `43.58%` (`272,256 / 624,704`) | `78.32%` (`334,976 / 427,712`) | **+34.74 pp** |
| Reconciled uncached input tokens | `355,661` | `96,042` | **-73.0%** |
| Uniform off-peak reference cost (USD) | `$0.066959` | `$0.024876` | **-62.8%** |
| Total wall time | `186.62 s` | `117.84 s` | **-36.9%** |
| Verdict against `≥99%` DeepSeek hot target | `NOT MET` | `LIVE_EVAL_COMPLETE_TARGET_NOT_MET` | Motivated Phase II |

### 11.2 Historical Phase II offline A/B (`529e8df` vs `fb1c6a7`)

> The table below is historical, not the G1–G4 result. Independent review found
> that S12 published citations whose raw tool output was no longer in context.
> It also found that the old reporter could write `12/12 PASS` on a failed run.
> The `12/12 PASS` conclusion is withdrawn; retain the measurements only as
> evidence of what the original binaries did under that workload.

> **Retraction notice:** The earlier single-binary `TestPhase2OfflineABCacheLab` numbers in `6aab5fa` (`7→5`, `-44.1%`, `-41.9%`, `1→0`) remain **retracted** because the two arms used different scripted responses against a single binary. The historical table used two binaries and the same deterministic loopback model policy for both arms.
>
> **Strict metric boundary:** Wire bytes, tool-result bytes, HTTP counts, Repair counts, and Epoch Reset counts are real measurements of the two binaries. Token columns (`sim_64tok_*`) come from a local 64-token (`256`-byte) prefix-block KV simulator and must **never** be conflated with real DeepSeek V4.1 Flash tokenization, KV cache behavior, or billing.

| ID | Historical scenario (`529e8df` → `fb1c6a7`) | HTTP Req (A→B) | Repairs (A→B) | Tool Result Bytes (A→B) | Wire Req Bytes (A→B) | Sim 64-tok Uncached (A→B) | Sim 64-tok Output (A→B) | Epoch Resets (A→B) | Verify Strict (A/B) |
|---|---|---:|---:|---:|---:|---:|---:|---:|:---:|
| S01 | Disjoint small reads (overhead control, ≤400 lines) | 2→2 (+0) | 0→0 | 12,933→12,933 (+0.0%) | 37,484→37,484 (+0.0%) | 6,812→6,812 (+0.0%) | 181→181 (+0.0%) | 0→0 | 0/0 |
| S02 | Partial overlap reads (1–200 then 100–360) | 3→3 (+0) | 0→0 | 25,688→20,142 (**-21.6%**) | 73,866→68,118 (**-7.8%**) | 10,468→9,031 (**-13.7%**) | 144→144 (+0.0%) | 0→0 | 0/0 |
| S03 | Exact repeat reads (parity vs `529e8df`) | 3→3 (+0) | 0→0 | 6,672→6,672 (+0.0%) | 49,476→49,476 (+0.0%) | 5,523→5,523 (+0.0%) | 130→130 (+0.0%) | 0→0 | 0/0 |
| S04 | Large >400-line file paging vs `go/parser` outline | 3→2 (**-1**) | 0→0 | 28,893→265 (**-99.1%**) | 88,584→23,874 (**-73.0%**) | 11,330→3,410 (**-69.9%**) | 139→102 (**-26.6%**) | 0→0 | 0/0 |
| S05 | File version change invalidation (mid-task edit) | 3→3 (+0) | 0→0 | 8,638→8,638 (+0.0%) | 49,218→49,218 (+0.0%) | 6,034→6,034 (+0.0%) | 135→135 (+0.0%) | 0→0 | 0/0 |
| S06 | Same-batch parallel overlapping reads (Contract 5) | 2→2 (+0) | 0→0 | 20,089→20,089 (+0.0%) | 44,626→44,626 (+0.0%) | 8,597→8,597 (+0.0%) | 141→141 (+0.0%) | 0→0 | 0/0 |
| S07 | Small incremental update (4-file module, 1 symbol changed) | 3→2 (**-1**) | 0→0 | 41,670→403 (**-99.0%**) | 120,617→26,194 (**-78.3%**) | 14,923→3,733 (**-75.0%**) | 308→164 (**-46.8%**) | 0→0 | 0/0 |
| S08 | Valid unchanged-prose carried inheritance (identical script) | 4→2 (**-2**) | **1→0** | 8,094→3,223 (**-60.2%**) | 66,733→28,820 (**-56.8%**) | 6,637→4,454 (**-32.9%**) | 241→121 (**-49.8%**) | 0→0 | 0/0 |
| S09 | Rewritten-prose rejection (`C-02` security control, identical script) | 4→4 (+0) | 1→1 | 8,094→8,094 (+0.0%) | 66,709→68,825 (+3.2%) | 6,631→6,840 (+3.2%) | 235→235 (+0.0%) | 0→0 | 0/0 |
| S10 | Targeted section repair (4-section entry, 1 localized error) | 3→3 (+0) | 1→1 | 12,933→12,933 (+0.0%) | 65,731→66,187 (+0.7%) | 7,794→7,908 (+1.5%) | 1,164→686 (**-41.1%**) | 0→0 | 0/0 |
| S11 | Full repair fallback (non-localizable front-matter error) | 3→3 (+0) | 1→1 | 4,311→4,311 (+0.0%) | 45,023→45,023 (+0.0%) | 4,985→4,985 (+0.0%) | 159→159 (+0.0%) | 0→0 | 0/0 |
| S12 | Long-task Context Epoch Reset (tight `4700`-token budget) | 5→5 (+0) | 0→0 | 9,552→9,552 (+0.0%) | 70,535→70,346 (-0.3%) | 7,397→7,349 (-0.6%) | 222→222 (+0.0%) | 3→3 | 0/0 |
| **Historical total** | **12 measured pairs; S12 correctness failed** | **38→34** | **4→3** | **187,567→107,255** | **778,602→578,191** | **97,131→74,676** | **3,199→2,420** | — | **Not an acceptance result** |

**Observations from this historical fixture:**
  - Small disjoint reads (`S01`), exact repeats (`S03`), mid-task version edits (`S05`), same-batch parallel reads (`S06`), and full-repair fallback (`S11`) show **0.0% overhead** and full correctness parity with `529e8df`.
  - Partial overlap reads (`S02`) cut delivered tool bytes by `-21.6%` (`-13.7%` simulated uncached tokens) strictly via interval gap-only delivery.
  - When a model uses provided `go/parser` outlines (`S04`) or changed-symbol update hints (`S07`), read volume drops by `>99%` and HTTP turns drop `3→2`; when an update keeps unchanged prose verbatim (`S08`, identical script on both arms), carried evidence eliminates the `source_unread` Repair round (`Repairs 1→0`, `HTTP 4→2`).
  - Security control `S09` proves rewritten prose reusing an unchanged citation is still rejected on Attempt 1 in both arms (`Repairs 1→1`, with honest `+3.2%` prompt-guidance overhead).
  - In S10 the **whole scenario** used 41.1% fewer simulated output tokens and 0.7% more request bytes. The **final repair only** used 90.5% fewer simulated output tokens (528→50) and 1.6% more request bytes (28,247→28,703).
  - S12 observed epoch resets, but strict verification of the stored entry did not prove that the model still had its source evidence.
- **Not yet proven & known limitations:**
  - **Live Phase II Re-Evaluation Status: `NOT RUN`.** Zero paid API calls were executed for Phase II or this remediation. Real-model adherence to symbol outlines, verbatim paragraph retention, and section-patch syntax — as well as real DeepSeek V4.1 Flash hot cache hit rate against the `≥99%` target — remain **unproven** until an Owner-authorized R5 live A/B run (`529e8df` vs accepted Phase II candidate).
  - Deterministic block equality in carried evidence prevents ungrounded prose rewrites without claiming general natural-language semantic equivalence; `SourceMoved` always requires an explicit `read_file` verification rather than blind inheritance.
  - R5 requires Neon’s independent acceptance of the new frozen candidate and separate Owner authorization. No real models were called for this remediation.

### 11.3 Phase II correctness remediation: offline evidence

`TestPhase2DualBinaryAB` runs two frozen `rwiki` binaries against the same
loopback model policy. Use the emitted `dual_binary_ab_results.json` and
`dual_binary_ab_table.md` for the new run, not the historical numbers above.
The report identifies both binaries and their source revisions and separates
correctness, known historical failures, unexecuted scenarios, and measured
performance. An identical-binary run is a control, not evidence of a gain.

For S12, strict verification alone is insufficient. The control checks the
wire and stored entry: evicted reads must not authorize publication; intact
retained reads remain valid; a fresh read can restore authorization. The
stable baseline’s incorrect publication on evicted evidence is a historical
failure, not an allowance for the candidate. Chat and Responses both have
publication-level tests for these cases. See the [security model](SECURITY_MODEL.md#evidence-required-for-direct-api-publication)
for the evidence contract. None of the offline metrics measures real provider
cache behavior, cost, or model adherence.

### 11.4 Live L1 R5 / R5b Summary (`529e8df` vs `21bb59bb`) & Cache Program Closure

Following Neon's independent acceptance of Phase II candidate `21bb59bb51930b159ee5039f56d091104bc7c087` (Tree `a8f2214e6d85e528c2f2b96302d19aeb4075d33d`), Owner authorized live L1 evaluation against `https://<operator-gateway>/v1` (`combo/deepseek-v4.1-flash`, `openai-chat`, `reasoning_effort: medium`, `concurrency: 2`, uniform off-peak reference pricing):

- **R5 (`LIVE_EVAL_BLOCKED`)**: Blocked immediately because the operator gateway's `/v1` returned forced `text/event-stream` (SSE) responses for non-streaming requests. Preserved read-only under `RepoWiki-audit-evidence/l1-deepseek-eval-r5` (`646` files, `SHA256SUMS` verified).
- **R5b (`R5B_EVAL_COMPLETED_WITH_ADAPTER`)**: Executed both frozen binaries (`21bb59bb` first, `529e8df` second) through a unified evaluation-only SSE→JSON adapter (`usage-observer-r5b`, offline 15/15 PASS with `-race`). Preserved read-only under `RepoWiki-audit-evidence/l1-deepseek-eval-r5b` (`732` files, `SHA256SUMS` manifest `f4b8a789edf96b6253a0bf83d4fd8bf37e1e12f8ee9c1e7e60358f7eeea64164`). All `54/54` requests achieved **`100%` strict standard usage consistency** (`hit + miss == prompt_tokens`, zero retries, `verify --strict` exit `0` after `generate` and `update` on both arms).

| Metric (R5b live, `100%` strict usage, uniform off-peak reference rates) | Arm A (`529e8df`, Phase I) | Arm B (`21bb59bb`, Phase II) | Delta (B vs A) |
|---|---:|---:|---:|
| HTTP requests / Retries | `26` / `0` | `28` / `0` | `+2` (2 targeted repair rounds) |
| Overall cache hit rate (all) | `33.89%` (`177,280 / 523,056`) | `46.00%` (`290,302 / 631,092`) | **`+12.11 pp`** |
| **Hot cache hit rate (excluding cold)** | `34.31%` (`176,256 / 513,652`) | **`45.71%`** (`284,032 / 621,326`) | **`+11.40 pp`** |
| Uncached input / Output tokens | `345,776` / `19,014` | `340,790` / `18,661` | **`-1.4%`** / **`-1.9%`** |
| Incremental `update` (`modules/export`) | Hit `22.91%`, Miss `82,249`, `$0.017142`, `58.81s` | Hit **`42.57%`**, Miss **`49,567`** (`-39.7%`), **`$0.011584`** (`-32.4%`), **`38.69s`** (`-34.2%`) | Substantial real-world gain |
| Targeted Section Repair (2 rounds) | N/A (`0` repairs) | Turn-1 hit `93.73%` & `81.11%`; repair output `-81.7%` & `-84.8%` vs draft | Continuity & output reduction verified |
| Total wall time / Reference cost | `129.62 s` / `$0.063807` | `113.69 s` / `$0.063186` | **`-12.3%`** / **`-1.0%`** |

**Preserved historical conclusions & Owner closure decision:**
- **R5b hot cache hit rate was `45.71%`** (Arm B `generate seq=1` cold turn also observed a `3,326`-token residual warm prefix from R5; gateway multi-node load balancing dropped `hit=0` on `10/26` hot requests in Arm B and `7/24` in Arm A despite `99.60%–99.80%` client prefix stability).
- **The `≥99%` DeepSeek hot-cache target was not reached**; Owner formally closed the cache optimization program, retained `21bb59bb`, and **cancelled the `≥99%` release gate** (no R6, Phase III, gateway routing work, or meter refactor).
- **Incremental `update` optimization achieved verified real-world gains** (`-39.7%` uncached input, `-32.4%` reference cost, `-34.2%` latency, `-45.5%` `read_file` calls).
- **Knowledge factual quality equivalence is not yet proven**: both arms passed `verify --strict` with zero citation errors, while single-blind source review noted 1 moderate factual error on `SkipPrune` ownership in Arm B (`Sample_Alpha`) vs 1 minor ordering error in Arm A (`Sample_Beta`), alongside minor phrasing imprecisions in both.
- During Release Finalization, forced-SSE aggregation for `openai-chat` only
  (`internal/llm/sse.go`) and strict `CacheTelemetry` accounting
  (`internal/llm/client.go`) were added on top of `21bb59bb`, so production
  `rwiki` can consume a forced `text/event-stream` Chat reply without an
  external proxy. A streamed reply is accepted only when the selected choice
  reports a terminal `finish_reason` (`stop` or `tool_calls`), the stream ends
  with `[DONE]`, and every tool call is complete; after an HTTP 2xx body
  arrives, truncation or malformed framing is rejected without resending.
  `openai-responses` stays JSON-only and rejects a streamed body. Conflicting
  cache counts (including the top-level `cached_tokens` alias) fail closed, and
  a zero read alias is tolerated on Chat only when a complete, self-consistent
  OpenAI+DeepSeek packet proves the partition. These paths were exercised with
  local mock/loopback responses only; no real-provider SSE or cache
  interoperability is claimed here.
