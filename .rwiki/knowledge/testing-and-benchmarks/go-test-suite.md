---
schema: 1
id: testing-and-benchmarks/go-test-suite
kind: testing
title: 'Go Test Suite: E2E Contracts & Performance Benchmarks'
summary: 'How /tests/ verifies RepoWiki: tests/e2e drives the real repowiki binary as separate processes against scratch git repos with an isolated home and a fake agent executor (no model, no external network), covering lifecycle, error JSON, git hooks, security boundaries, skills, workspaces and doctor; tests/bench measures size-scaling costs and records them in docs/BENCHMARKS.md. Read before changing CLI contracts, publication, hooks or performance-critical engine paths.'
tags:
  - testing
  - e2e
  - bench
  - harness
  - contract
scope:
  - /tests/
sources:
  - path: tests/e2e/e2e_test.go
    lines: 1-64
    hash: 329a19280e5c3e80
    anchor: b61ab1e034e3ea3f
  - path: tests/e2e/e2e_test.go
    lines: 23-44
    hash: 329a19280e5c3e80
    anchor: cf2716ec070a7c1d
  - path: tests/e2e/e2e_test.go
    lines: 46-74
    hash: 329a19280e5c3e80
    anchor: 5f4cb231ef7a49ca
  - path: tests/e2e/e2e_test.go
    lines: 84-101
    hash: 329a19280e5c3e80
    anchor: 45602b77c7665a91
  - path: tests/e2e/e2e_test.go
    lines: 104-113
    hash: 329a19280e5c3e80
    anchor: 87aa65f7d8607bdd
  - path: tests/e2e/e2e_test.go
    lines: 115-223
    hash: 329a19280e5c3e80
    anchor: 14ba16859c2b2fe6
  - path: tests/e2e/e2e_test.go
    lines: 297-373
    hash: 329a19280e5c3e80
    anchor: 04e61cc4a957e2d4
  - path: tests/e2e/e2e_test.go
    lines: 375-420
    hash: 329a19280e5c3e80
    anchor: ba5adc832b32049f
  - path: tests/e2e/e2e_test.go
    lines: 422-460
    hash: 329a19280e5c3e80
    anchor: f93578341c595e2a
  - path: tests/e2e/e2e_test.go
    lines: 462-492
    hash: 329a19280e5c3e80
    anchor: ad915a170ee2c9b5
  - path: tests/e2e/e2e_test.go
    lines: 621-653
    hash: 329a19280e5c3e80
    anchor: 771d9152a9bac29b
  - path: tests/e2e/e2e_test.go
    lines: 655-697
    hash: 329a19280e5c3e80
    anchor: ab68039ea23f430a
  - path: tests/e2e/e2e_test.go
    lines: 699-765
    hash: 329a19280e5c3e80
    anchor: 458852c7a185e32e
  - path: tests/e2e/e2e_test.go
    lines: 767-847
    hash: 329a19280e5c3e80
    anchor: 0ce87d0e1a6844e9
  - path: tests/e2e/e2e_test.go
    lines: 849-891
    hash: 329a19280e5c3e80
    anchor: cf4427c96580242d
  - path: tests/e2e/e2e_test.go
    lines: 893-934
    hash: 329a19280e5c3e80
    anchor: 29f165493ec0c4fb
  - path: tests/e2e/e2e_test.go
    lines: 936-950
    hash: 329a19280e5c3e80
    anchor: 4b5591fca8f03edd
  - path: tests/e2e/cli_contract_test.go
    lines: 1-53
    hash: 2c270961cab318fc
    anchor: b402bc3cc304c6e5
  - path: tests/e2e/sse_publication_test.go
    lines: 16-83
    hash: 276b9e823701cfb7
    anchor: c1fa206ebd27b54d
  - path: tests/e2e/cache_contract_test.go
    lines: 31-88
    hash: 89577e4e993ef9da
    anchor: 2e7591b4981ab734
  - path: tests/e2e/cache_contract_test.go
    lines: 237-293
    hash: 89577e4e993ef9da
    anchor: 80bf814206f84b5e
  - path: tests/e2e/hooks_contract_test.go
    lines: 14-42
    hash: 0bf2ae5a756ff833
    anchor: 6000f293526ef401
  - path: tests/e2e/observability_test.go
    lines: 17-52
    hash: 6f94bbeb22133d44
    anchor: 97204413a54ad8a3
  - path: tests/e2e/rc_config_auto_test.go
    lines: 20-53
    hash: 11a69ae9effa225f
    anchor: b97cb7b99c73d46e
  - path: tests/e2e/rc_rwiki_symlink_test.go
    lines: 14-40
    hash: 9911441808b33fee
    anchor: d5e070a088e8822e
  - path: tests/e2e/skills_contract_test.go
    lines: 12-31
    hash: ef9e1ab706d6d315
    anchor: e9818ef9e7cdca00
  - path: tests/e2e/workspace_contract_test.go
    lines: 10-45
    hash: fbbdbd288eeb14da
    anchor: c391a4c8a3a440ca
  - path: tests/e2e/export_contract_test.go
    lines: 9-31
    hash: a7095e535bf9e24d
    anchor: 936c32188187ba8a
  - path: tests/bench/bench_test.go
    lines: "105"
    hash: fa787c96530ebb79
    anchor: 3c893a61a57a76c4
  - path: tests/bench/bench_test.go
    lines: 107-123
    hash: fa787c96530ebb79
    anchor: ea765e6fba83944d
  - path: tests/bench/bench_test.go
    lines: 125-165
    hash: fa787c96530ebb79
    anchor: 1da90e53a37b1947
  - path: tests/bench/bench_test.go
    lines: 167-203
    hash: fa787c96530ebb79
    anchor: 24d34c406ea56708
  - path: tests/bench/bench_test.go
    lines: 205-255
    hash: fa787c96530ebb79
    anchor: edba119abed8ce4b
  - path: tests/bench/bench_test.go
    lines: "5"
    hash: fa787c96530ebb79
    anchor: 122e5801f876415d
  - path: tests/e2e/e2e_test.go
    lines: "528"
    hash: 329a19280e5c3e80
    anchor: 0549919c53c2755d
  - path: tests/e2e/e2e_test.go
    lines: "658"
    hash: 329a19280e5c3e80
    anchor: 0549919c53c2755d
  - path: tests/e2e/e2e_test.go
    lines: 676-681
    hash: 329a19280e5c3e80
    anchor: 7511cb5c487b330d
  - path: docs/BENCHMARKS.md
    lines: 1-10
    hash: 5da706900f6d9516
    anchor: 2dcce04cd5484d9e
  - path: docs/BENCHMARKS.md
    lines: 14-28
    hash: 5da706900f6d9516
    anchor: f09cf44882314adb
  - path: docs/BENCHMARKS.md
    lines: 40-45
    hash: 5da706900f6d9516
    anchor: 06579805555dab40
  - path: docs/BENCHMARKS.md
    lines: 65-86
    hash: 5da706900f6d9516
    anchor: 353f745ffc6fce71
  - path: docs/BENCHMARKS.md
    lines: 256-275
    hash: 5da706900f6d9516
    anchor: 6811febb6e504f10
related:
  - architecture
  - modules/hooks
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:09:09Z"
scope_state:
  files: 12
  hash: a0da64a846275041
---

## Harness

`tests/e2e/e2e_test.go:1-64` — package docs: the binary is driven the way users and agents use it: separate processes, real git repositories and hooks, an isolated RepoWiki home, and a fake coding agent (the test binary itself) as executor; no model or network. `TestMain` builds `github.com/edynasty/RepoWiki/cmd/rwiki` to a temp binary and, if started with `RWIKI_E2E_AGENT` set, acts as the fake agent (`tests/e2e/e2e_test.go:23-44`). `fakeAgent` parses the entry id/kind from the task prompt and answers with an entry citing lines 1–3 of the prompt's first "Read first" file; modes: `ok`, `slow:<id>` (sleeps 60 s for that task), `unsafe-diagnostic` (prints `auditPayload` to stderr, exit 17) (`tests/e2e/e2e_test.go:46-74`).

One harness per test: `newH` gives a scratch `RWIKI_HOME` and scratch `HOME`/`USERPROFILE`/`XDG_CONFIG_HOME`, clears all `RWIKI_LLM_*`/`RWIKI_EXECUTOR`/`RWIKI_HOOK_*` vars, and pins git author/committer with global/system config disabled; it skips when git is missing (`tests/e2e/e2e_test.go:84-101`). `agent(mode)` writes a `config.yaml` whose `fake` agent executor runs the test binary with `{prompt}` (`tests/e2e/e2e_test.go:104-113`).

Run helpers: `run`/`runIn` capture stdout/stderr/exit code with stdin support; `ok` fails on non-zero exit; `json` adds `--json` and decodes stdout; `git` runs real git; `repo` builds a committed repo with two 260-function modules (`internal/alpha`, `internal/beta`); `entry(...)` renders a minimal valid entry; JSON shapes `status`, `runReport`, `errorOut` mirror CLI output (`tests/e2e/e2e_test.go:115-223`).

```mermaid
flowchart TD
  TM["TestMain: go build cmd/rwiki"] --> BIN["repowiki binary (separate process)"]
  TB["same test binary, RWIKI_E2E_AGENT set = fake agent"] -->|executor config| BIN
  T["lifecycle + contract tests"] -->|run / runIn / ok / json| BIN
  BIN --> GIT["scratch git repos (h.repo, real hooks)"]
  BIN --> HOME["isolated RWIKI_HOME + HOME"]
  H["httptest loopback servers"] -->|api executor| BIN
  B["tests/bench"] --> ENG["engine / knowledge / project in-process"]
```

## Lifecycle tests

- `TestQuickStartLifecycle` (`tests/e2e/e2e_test.go:297-373`) — the README flow: `init` (creates `.rwiki/config.yaml`), `plan` yields `overview`, `architecture`, `modules/alpha`, `modules/beta`; `generate` publishes every task with one request each; then the four progressive-loading commands: `overview --budget`, `search --path` (path citation ranked first, fresh), `read modules/alpha#purpose` (content holds the anchor), `sources`.
- Uncommitted edit of cited lines: no hook needed — `status` reports the entry stale and uncommitted, `search` shows `stale`, `verify --strict` exits 5; `update` refreshes only that entry, a second `update` does zero work; `export` writes `modules/alpha.md` but refuses export into `.rwiki` (`tests/e2e/e2e_test.go:375-420`).
- `TestErrorContract` (`tests/e2e/e2e_test.go:422-460`) — exit codes: 3 `not_initialized`, 2 `usage`, 4 `not_found`, 7 `no_executor` for `generate` without executor, 2 for unknown commands; commands work from subdirectories (root discovery).
- `TestPlainDirectory` (`tests/e2e/e2e_test.go:462-492`) — without git: init, stdin `submit`, search; moving a cited block stays fresh, changing it goes stale.
- `TestGitLifecycle` (`tests/e2e/e2e_test.go:525-560, 564-619`) — hooks install next to a user `post-commit` (both run; commit under 5 s; journal gets `post-commit`); a branch that changes the cited function is stale on that branch and fresh back on main (`post-checkout` journaled); `--amend` triggers `post-rewrite`; a rename leaves the source `missing`/stale; a linked worktree gets its own state directory (≥ 2 under `worktrees/`); uninstall restores the user hook byte-for-byte and removes `post-merge`.
- `TestHooksPathPolicy` (`tests/e2e/e2e_test.go:621-653`) — `core.hooksPath` outside the work tree is used as-is; inside (versioned) it requires `--force`, never allows auto mode, and a refused install leaves no files.
- `TestInterruptedGenerateResumes` (`tests/e2e/e2e_test.go:655-697`) — `slow:architecture` agent, SIGKILL during `generate`; concurrent `generate` is refused with exit 6 (run lock held); rerun reuses what was published (requests = total − already published) and releases the lock.
- `TestConcurrentReadersSeeWholeEntries` (`tests/e2e/e2e_test.go:699-765`) — one writer swaps two entry versions while 4 reader goroutines run 15 `--json read` commands each; every read returns exactly one whole version, then `verify --strict` passes.
- `TestSecurityBoundaries` (`tests/e2e/e2e_test.go:767-847`) — planning never asks agents to read `.env`, keys, `private/`, or symlinks; submitted entries citing those are refused with a reason ("excluded by policy (secret)", "excluded by policy", "outside the project", "excluded by policy (symlink)"); body citations go through the same policy; a secret pasted into a body is `secret_detected`; entry ids cannot traverse out of the knowledge directory.
- `TestSkillsLifecycle` (`tests/e2e/e2e_test.go:849-891`) — refuses to overwrite a foreign skill; installs to `$HOME/.agents/skills/rwiki` (codex) with ≥ 4 reference files; reinstall is a no-op; an edited copy blocks `uninstall` without `--force`; `--project` installs into `.claude/skills`.
- `TestWorkspace` (`tests/e2e/e2e_test.go:893-934`) — member discovery, per-member `initialized` in `workspace status`, cross-member search (finds `core` from `desktop`), and a member path escaping the root is refused.
- `TestDoctor` (`tests/e2e/e2e_test.go:936-950`) — no check has status `fail` on a healthy project.

## Per-area contract files

All in `tests/e2e/`, same package, sharing the `h` harness; they pin specific CLI/cache/security contracts:

- `tests/e2e/cli_contract_test.go:1-53` — JSON dispatch errors in `--json` mode (exit 2, `usage`), config path/init JSON (repeat `init` → exit 1 `conflict`), `-C`-relative submit inputs.
- `tests/e2e/sse_publication_test.go:16-83` — a loopback OpenAI-chat SSE executor: an entry is published only with `finish_reason` stop and `[DONE]`; an incomplete update leaves the published entry byte-identical and exits non-zero.
- `tests/e2e/cache_contract_test.go:31-88` — across HTTP 400 / chat / responses / malformed / agent diagnostics, the external payload (`AUDIT_PRIVATE_PAYLOAD_71`, ANSI escape) never reaches stdout, stderr, or the persisted `summary.json`/`events.jsonl`/`run.json`; later tests cover observation isolation and the auto-update lifecycle under a gated server (`tests/e2e/cache_contract_test.go:237-293`).
- `tests/e2e/hooks_contract_test.go:14-42` — auto mode is per repository: a `core.hooksPath` directory shared by two repos refuses auto install, and a hook file's auto argument never starts updates in a repo whose local git config doesn't enable them.
- `tests/e2e/observability_test.go:17-52` — output modes, run persistence, API-key redaction and the read-only CLI, against a loopback API executor reporting usage/cache tokens.
- `tests/e2e/rc_config_auto_test.go:20-53` — the `RC` auto-update path with both executor kinds: agent (fake binary) and api (loopback profile with `reasoning_effort`).
- `tests/e2e/rc_rwiki_symlink_test.go:14-40` — a symlinked (or non-directory) `.rwiki` is refused across CLI, workspace discovery and store access without reading external sentinel files.
- `tests/e2e/skills_contract_test.go:12-31` — uninstall removes only RepoWiki-installed files, keeping user-added files and ignoring traversing manifest names.
- `tests/e2e/workspace_contract_test.go:10-45` — `workspace add/remove` syncs the root project's modules/exclude policy.
- `tests/e2e/export_contract_test.go:9-31` — `export` prunes only its own previous output, even with `--force` into a foreign directory.

## Benchmarks

`tests/bench/bench_test.go:1-28, 31-95` — synthetic plain-directory project: N Go files (60 lines, 50 packages) and M ~3.2 KB entries whose bodies cite three files each, built through `project.Discover`, `p.Init` and `engine.OpenProject` plus `e.Submit`; sizes are 1,000 files/100 entries and 5,000/1,000 (`tests/bench/bench_test.go:105`). Benchmarks:

- `BenchmarkLoadIndex` — cold parse of every entry file + BM25 index build, per process (`tests/bench/bench_test.go:107-123`);
- `BenchmarkSearch` — one ranked query on a loaded index including hit freshness; `BenchmarkColdSearch` — open + load + index + rank + freshness (`tests/bench/bench_test.go:125-165`);
- `BenchmarkStatus` — freshness of every entry from a cold engine; `BenchmarkPlan` — module discovery and task planning over the file tree (`tests/bench/bench_test.go:167-203`);
- `BenchmarkIgnoreWalk` — tree walk through the universal ignore policy (root + nested `.gitignore`, `.rwikiignore`, negations); `BenchmarkKnowledgeSize` — on-disk KiB of `.rwiki/knowledge/` (`tests/bench/bench_test.go:205-255`).

Run with the command in the file header: `go test -run '^$' -bench . -benchmem ./tests/bench/` (`tests/bench/bench_test.go:5`).

## Running the suite and reading the numbers

- E2E: `go test ./tests/e2e/` — `TestMain` builds the binary once; tests needing git skip without it; hook-script, SIGKILL and symlink tests skip on Windows (`tests/e2e/e2e_test.go:528`, `tests/e2e/e2e_test.go:658`, `tests/e2e/e2e_test.go:676-681`). The only network in the suite is `httptest` loopback servers in the cache/SSE/observability/rc-config tests.
- Numbers are recorded in `docs/BENCHMARKS.md`: the environment for every figure is stated up front (M1 Pro, Go, `CGO_ENABLED=0`, date — Linux/Windows unverified) (`docs/BENCHMARKS.md:1-10`); the engine table with per-benchmark meanings and both sizes is `docs/BENCHMARKS.md:14-28`, plus allocation notes for `ColdSearch` and the explicit warning that file-heavy benchmarks vary up to ~2x between runs (`Status`: 305–673 ms at 1,000 entries) — compare orders of magnitude, not digits (`docs/BENCHMARKS.md:40-45`); CLI end-to-end times on the same project follow (`docs/BENCHMARKS.md:65-86`). Reproduction commands, including `-benchtime` and pprof variants, are in "Reproducing" (`docs/BENCHMARKS.md:256-275`).
