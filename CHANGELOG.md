# Changelog

All notable changes to RepoWiki are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project
intends to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
RepoWiki is pre-1.0: minor versions may change behavior and on-disk formats.

## [Unreleased]

## [0.4.3] - 2026-12-27

### Fixed

- **Allow incremental catalog evolution beyond the initial 48-entry cap (`internal/generate/catalog.go`)**: `EvolveProgressiveCatalog` previously reused `defaultCatalogMaxEntries` (`48`) as a hard ceiling on total nodes, silently dropping all `patch.Add` chapters whenever an existing catalog was already at 48/48 chapters. When `opts.MaxEntries` is unset, evolution now reserves post-removal headroom (`max(48, len(nodes) + max(12, len(targetMods)*4))`) so new modules can always be mounted; if an explicit `MaxEntries` cap or invalid nodes reject all proposed additions with no other patch changes, evolution now returns an explicit error instead of succeeding silently.
- **Imply `--progressive-catalog` when `--evolve-catalog` or `--replan-catalog` is set (`internal/generate/run.go`, `internal/cli/commands_generate.go`)**: running `rwiki update --create --evolve-catalog` directly without repeating `--progressive-catalog` now enters the progressive catalog evolution flow instead of falling back to baseline `modules/*` tasks.
- **Surface catalog evolution failures and empty-patch no-ops (`internal/generate/run.go`, `internal/cli/commands_generate.go`, `internal/cli/commands_hooks.go`)**: added `Report.CatalogNote`, preserved evolution warnings in `progress.json` instead of overwriting them with completion/up-to-date messages, and printed them in CLI run output and background `auto.log`.

## [0.4.2] - 2026-12-27

### Fixed

- **Preserve `AutoEvolve: true` default when `sync-local.json` is absent (`internal/sync/config.go`)**: changed `LocalConfig.AutoEvolve` from `bool` to `*bool` (`omitempty`), matching `ExcludeLocally`, so repositories using `rwiki hooks install --mode auto` without a saved `sync-local.json` no longer overwrite the intended `AutoEvolve: true` default with `false`. Both `rwiki hook auto-update` and `rwiki sync` now automatically evolve saved progressive catalogs when new modules appear, while explicit `--auto-evolve=false` opt-out remains respected.
- **Surface catalog evolution errors in run progress (`internal/generate/run.go`)**: log evolution failures to `progress.json` and progress callbacks instead of silently swallowing them while continuing to refresh existing entries.

## [0.4.1] - 2026-12-24

### Added

- **`rwiki sync status --fast` (`internal/sync/status.go`, `internal/cli/commands_sync.go`)**: skips the full-repository `Plan` and module-drift scan for fast UI status checks while still evaluating source-branch freshness via `FreshnessSources`.

### Fixed

- **Raised `MaxSources` from `64` to `128` (`internal/knowledge/validate.go`, `internal/plan/plan.go`, `skills/rwiki/references/entry-format.md`)**: dense `overview` and module entries no longer fail validation with `source_invalid` when exceeding 64 folded citations (recommended target remains 12–30).

### Performance

- **Single-pass file sizing and per-`Engine` inventory cache (`internal/fsx/root.go`, `internal/engine/engine.go`, `internal/engine/plan.go`)**: added `fsx.Root.FilesWithSize` and cached policy-allowed project files per `Engine` until `Reset()`, eliminating redundant per-file `Root.Stat` (`noLinks`) calls and duplicate scans (`rwiki sync status --fast` dropped from ~27s to <1s and full `sync status` to ~2.5s on a ~8k-file monorepo).

## [0.4.0] - 2026-12-24

### Added

- **Incremental catalog evolution and semantic mounting**: added progressive multi-level catalog evolution, single-entry semantic mounting, and catalog-aware context (`internal/generate/catalog.go`, commit `07c318b`).
- **Dual-mode generic Git Wiki sync (`rwiki sync`)**: added `git-branch` and `in-repo` synchronization workflows, branch-scoped Git hooks, custom `rwiki` merge driver (`.gitattributes`), and branch preview support (commit `0de7839`).
- **OMP prefix cache optimization & input-window tuning**: built-in `omp` preset shares `--prompt-cache-key` across sibling entry tasks, unblocks cold-start sibling workers on the first `EventAgentTurnCompleted` (`llm.SignalAttemptSettled`), runs catalog planning with `--no-tools`, lowers the default read target window to `min(80, max_read_lines)` with `read.summarize` enabled for bare reads, and sorts refresh diffs before task identity.
- **AGY same-entry repair continuation**: built-in `agy` preset resumes single-entry repairs via explicit `--conversation <id>` (sending only repair feedback) with cumulative usage delta accounting and fail-closed invalidation on source drift, incomplete usage, or mismatched session IDs.

### Fixed

- Allow nested `kind:architecture` chapters to cover module scopes (commit `753adde`).
- Harden `agy` 1.6.3 headless read-only permissions and error reporting (commit `6193b20`).

### Documentation

- Refreshed RepoWiki's self-hosted `.rwiki/knowledge/` catalog (77 fresh entries) and sync config, and updated `docs/AGENT_INTEGRATION.md` and `docs/CACHE_ARCHITECTURE.md`.

## [0.3.1] - 2026-12-16

### Fixed

- **Detached git worktree isolation for `rwiki hook auto-update`**: background hook updates now check out the target `HEAD` into a temporary detached linked worktree (`internal/gitx/worktree.go`, `internal/cli/commands_hooks.go`) while continuing to read/publish `.rwiki/knowledge/` and run state in the canonical project. Concurrent developer edits, formatting, or follow-up commits in the main worktree no longer trigger false `agent_tree_modified` failures, while unauthorized agent writes inside either tree remain strictly detected.
- **No 3M default token cap for external Agent CLIs (`internal/cli/commands_generate.go`)**: `budgetFrom` no longer imposes the 3,000,000-token Direct API safety ceiling on `type: agent` executors (whose cumulative multi-turn `input_tokens` include prompt-cache reads) unless `max_tokens` is explicitly configured; `max_requests` (default 300) and Direct API's 3M default remain unchanged.
- **Coalesced catch-up after task-level hook failures (`internal/cli/commands_hooks.go`)**: `autoUpdate` now continues to process newer git hook events recorded during a round that encountered task failures (capped at 5 rounds), stopping immediately only when no newer event arrived or on fatal config/executor errors.
- **CI / Windows test hygiene**: `gofmt` fixes in `internal/engine/retrieve.go` and `internal/generate/agent_output.go`, and skip POSIX shell stub `TestOmpSupportsPromptFileForLargePrompts` on Windows.

## [0.3.0] - 2026-12-16

### Added

- **Antigravity (`agy`) streaming JSONL executor (`agy-json`)**: built-in `agy` preset now uses `--input-format stream-json --output-format stream-json` with stdin prompt encoding (`encodeAGYStreamInput`) and incremental parsing of step deltas, model info, thinking tokens, and prompt cache usage in `agentStreamParser`.
- **Custom generation instructions (`--prompt` / `--prompt-file`)**: operator guidance (up to 16 KiB) for `generate` and `update`, propagated into both progressive catalog planning (`PlanProgressiveCatalog`) and entry writing (`SystemPromptWithCustom`) and hashed into `promptCacheKey`.
- **Hook trigger history and manual trigger (`rwiki hooks trigger`)**: persistent bounded auto-update run history (`Journal.AutoHistory`), `auto.log` tail reader (`Journal.LogTail`), richer hook trigger attribution, and an explicit `rwiki hooks trigger` command for UIs and operators.
- **Fast interactive reads (`rwiki read --no-drift`)**: verifies entry freshness against cited sources (`Checker.CheckSources` / `Engine.FreshnessSources`) without performing a full-repository scope drift scan on every read.
- **Zero-click GitHub Pages static wiki publisher & GitHub Wiki Actions workflow**: added `scripts/publish-github-pages.mjs` (renders `.rwiki/knowledge/` into a self-contained static Wiki with collapsible tree navigation, `Cmd/Ctrl+K` search, dark/light theme, Mermaid, and line-level GitHub citations, pushes `gh-pages`, and enables GitHub Pages via `gh api`) and `.github/workflows/sync-wiki.yml`.

### Changed

- **Faster repository scanning and ignore policy evaluation (`internal/fsx`)**: cached ancestor directory evaluations in `ignoreEngine.evalDirCached`, skipped unused explanation notes on hot paths, and reused the active parent `*os.Root` handle in `Root.Files` across sorted candidates.
- **Reliable detached hook execution (`internal/cli/commands_hooks.go`)**: augmented `PATH` with common user bin directories when spawning detached auto-update subprocesses so agent CLIs remain discoverable under minimal Git hook environments.
- Refreshed RepoWiki's self-hosted `.rwiki/knowledge/` entries (`overview`, `cli-commands/cli-generation-commands`, `generation-and-llm/unified-executor-profiles`).

## [0.2.0] - 2026-12-04

### Added

- Progressive multi-level catalog planning (`internal/generate/catalog.go`) with `--replan-catalog` support and catalog-ordered task scheduling.
- Live runtime progress snapshots (`rwiki progress --json`) including full `catalog_order` for UI clients such as `paseo-plugin-repowiki`.
- Context window and per-read line caps (`ContextTokens`, `MaxReadLines`) for tool-calling loops and OMP agent overlays (`readLineNumbers: true`, `read.summarize.enabled: false`).

### Changed

- Default per-task executor timeout changed to no timeout (`0`) so long-running local/agent generation runs are cancelled explicitly rather than timing out prematurely.
- Refreshed RepoWiki's own `.rwiki/knowledge/` catalog (40 fresh entries) and linked the GitHub Wiki and Paseo plugin from `README.md`.

### Fixed

- Close `fsx.Root` handles in `input_limits_test.go` via `t.Cleanup` to prevent Windows `TempDir` cleanup failures.
- Preserve `--only` refresh semantics alongside `--replan-catalog`.

## [0.1.0] - 2026-12-04

First public release of RepoWiki.

### Added

- Independent CLI and runtime namespace `rwiki` (`cmd/rwiki`, `.rwiki/`,
  `RWIKI_*`, `skills/rwiki`, `# >>> rwiki >>>` hooks) preserving the RepoWiki
  project name while avoiding ecosystem collisions (ADR-0008).
- Typed, evidence-linked knowledge entries stored as Markdown with a YAML
  header under `.rwiki/knowledge/<id>.md`, validated and stamped before
  publication.
- Freshness computed from source contents at query time: every citation
  records a content hash and line-anchored text, so an entry is reported
  `fresh`, `stale` (including citations invalidated by ignore rules) or
  `unknown` without hooks, a database or a daemon.
- In-memory BM25F index over ids, titles, tags, summaries, headings, cited
  paths and bodies, built per process; no embeddings, SQLite or background
  service.
- Progressive-loading CLI: `overview` (catalog), `search` (ranked summaries
  and sections, with `--path`), `read` (one entry or section, or with
  `--editable` the entry file ready to edit and resubmit), `sources` (cited
  evidence, freshness and one diff per changed file), `explain-path` (ignore
  and security policy diagnostics), plus `status`, `plan`, `verify`, `submit`,
  `delete`, `export`, `config` and `init`.
- Deterministic planner that discovers modules and emits tasks (brief plus
  files to read first) for missing, stale and drifted knowledge.
- Unified Executor Profile configuration (`executors:` + `default_executor` +
  `--executor <profile>`) supporting Interactive Skill, Agent CLI executors
  (`codex` with read-only sandbox/JSONL usage/inherited auth, `omp`, `claude`,
  custom CLIs), and Direct API executors (`openai-chat` and `openai-responses`
  protocols decoupled from vendor), with layered budgets and honest metering
  (`exact`/`estimated` pre-enforced vs `observed`/`unmeasured` external CLI
  usage) (ADR-0009).
- Universal Ignore Policy Engine (`github.com/bmatcuk/doublestar/v4`, pure Go,
  no `rg` dependency) with automatic discovery of `.gitignore` (root, nested,
  Monorepo ancestors), Git local/global excludes (including worktrees),
  `.ignore`, `.rgignore`, `.repowikiignore`, `.rwikiignore`, and opt-in
  `ignore_files:` (`.cursorignore`, `.aiderignore`, `.geminiignore`,
  `.dockerignore`, etc.), non-overridable security hard limits, Git tracked vs
  knowledge exclusion semantics, and immediate citation invalidation
  (ADR-0010).
- Git hooks that either journal changes for lazy updates or, when enabled
  per repository (`rwiki.autoupdate`), start a detached bounded update;
  foreign hook content is preserved.
- Multi-repository workspaces with member discovery, aggregate status and
  cross-member search.
- One Agent Skill (`rwiki`) installed for Codex, Claude Code,
  Gemini/Antigravity, OpenCode, OMP and Cursor.
- Knowledge export (`rwiki-export.json`) for publishing or other tools.
- Linux, macOS and Windows builds for amd64 and arm64, with `CGO_ENABLED=0`,
  `-trimpath`, stripped binaries and checksums.

### Security

- No telemetry, analytics or update checks. RepoWiki makes no network request
  unless the user runs generation against a configured model endpoint or
  agent CLI.
- Repository-local `.rwiki/config.yaml` rejects unknown fields and cannot
  specify external commands, model URLs, API keys, or auto-update consent.
- Production `rwiki` never reads or copies external agent credentials and
  strips `RWIKI_LLM_*` and configured `api_key_env` variables from agent
  subprocesses.
- Path confinement, symlink rejection, internal metadata exclusion (`.git`,
  `.rwiki`, `.repowiki`), and secret-file exclusion cannot be overridden by
  any ignore negation or project config.

### Cache-aware execution & runtime observability (`feat/cache-aware-execution`)

- Keep program rules separate from repository data. Optional cache controls and
  final-turn tool retention depend on the model route, not just the protocol.
- Keep sent messages unchanged within an epoch. When context resets, retain
  the active repair instruction and latest tool batch; evicted evidence can be
  read again.
- Schedule isolated tasks with worker affinity, work-stealing and bounded
  startup staggering (`--strategy`).
- Distinguish HTTP attempts, external CLI invocations and reported turns.
  Report cache coverage and exact-route reference costs separately from actual
  billing; missing usage is not a zero cache hit.
- Inspect redacted run history with read-only `rwiki runs` and `rwiki logs`.
  Live output supports TTY, plain, JSON and JSONL; evidence gaps and write
  failures are distinct from knowledge publication failures.

### Fixed

- Direct API client sends explicit `"stream": false` on `openai-chat`
  requests (matching `openai-responses`) and natively aggregates forced
  `text/event-stream` (SSE) Chat Completions responses (`internal/llm/sse.go`).
  A streamed Chat reply is accepted only when the selected choice reports a
  terminal `finish_reason` (`stop` or `tool_calls`), the stream ends with
  `[DONE]`, and every tool call has an ID, a name and complete JSON-object
  arguments; `reasoning_content`, parallel/fragmented `tool_calls` and trailing
  `usage` are preserved. Framing is bounded per line, event and count, and a
  usage-only frame may repeat or add fields but never revise an earlier count.
  Once an HTTP 2xx body has arrived, truncated streams (`truncated_sse`),
  malformed or inconsistent frames (`invalid_sse`), in-stream errors
  (`provider_error`) and bodies that do not finish (`incomplete_response`) are
  rejected without resending the request. `openai-responses` remains JSON-only
  and rejects a streamed body (`unsupported_response_stream`).
- `CacheTelemetry` (`apiUsageWithExtras`) models the top-level
  `cached_tokens` gateway alias alongside `cache_read_input_tokens`, DeepSeek
  (`prompt_cache_hit_tokens`/`prompt_cache_miss_tokens`) and nested OpenAI
  fields on both protocols, and fails closed (`cache_anomaly`, not measured) on
  any non-zero disagreement, negative value, cache read above the prompt, or
  contradictory hit/miss partition. On `openai-chat`, a zero read alias is
  treated as a serializer placeholder only when a complete, self-consistent
  OpenAI+DeepSeek packet independently proves the partition; `openai-responses`
  stays strict because no such partition has been observed there. Native counts
  always win over a positive alias, and cache-write aliases stay strict (no
  independent write partition can prove a zero). Each conflict or tolerated
  zero keeps its provenance as fixed field names and numeric values, exposed
  per request as `cache.anomaly` plus `cache.fields[]` entries with `name`,
  `tokens` and `compatibility_zero`.
- Automatic updates inherit the configured executor when no overrides are
  supplied. Invalid configuration is reported by `config show` and `doctor`
  instead of crashing; `doctor` still reports independent checks.
- Project and Git-designated ignore rule files obey unified normalized
  security-path checks (Unix absolute, Windows drive/UNC, raw and resolved
  paths) before reading. The external executor detects changes to the effective
  Git hooks and fast-rejects hooks directories that contain the work tree or
  name a filesystem/volume root.
- `.rwiki` real-directory confinement (`os.OpenRoot`, `Lstat`, `O_NONBLOCK`,
  `SameFile`, and 4 MiB entry/manifest bounds) and sanitized YAML parse errors
  are enforced uniformly across project discovery/config, workspace
  discovery/config, `engine.load` (via `Store.Read`), `rwiki doctor` (via
  `Store.TxnStatus`), and the entire `store.Store` read, publish, backup,
  delete, quarantine, and recovery lifecycle (reusing shared helpers in `fsx`,
  `atomicfs`, and `flock`).
- Git-configured `core.excludesFile` and `core.hooksPath` use NUL-terminated
  `git config --path --null --get` with work-tree-relative resolution,
  platform-aware line trimming (preserving legal trailing spaces and Unix CRs),
  explicit empty-string vs unset semantics for XDG fallback, sanitized
  `RefusedSources` reporting for intentional security refusals, and raw-byte
  SHA-256 (`hashRawBytes`) in `WorkTreeFingerprint` so LF ↔ CRLF hook mutations
  are always detected.
- Direct API generation enforces a unified pre-dispatch request admission gate
  in `(*llm.Client).Complete` for both `openai-chat` and `openai-responses`
  (initial, direct, tool-loop, post-compaction, repair, final no-tool, and
  retry requests), rejecting over-budget requests before HTTP dispatch or
  `Meter` charging, aligning compaction and multi-tool wire shrinking with the
  exact serialized JSON body while preserving all RC-06 visibility, dedup,
  pairing, and UTF-8 invariants.
- `fsx.Root` validates parent directories and target regular-file/directory
  types before opening (with `O_NONBLOCK` on Unix and post-open `SameFile`
  checks), preventing FIFOs, sockets, devices, or non-regular entries from
  blocking execution.
- Export refuses linked output paths and prunes only unchanged outputs
  recorded by the previous export.
- Direct API generation re-reads source when its earlier result is no longer
  available to the model, protects the entire latest tool batch during
  compaction with deterministic context-bounded batch truncation and UTF-8
  safety, guards `ReadLog` against `nil` panics while failing closed on
  missing read logs, and fixes the legacy `rwiki workspace init` hint.

[Unreleased]: https://github.com/edynasty/RepoWiki/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/edynasty/RepoWiki/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/edynasty/RepoWiki/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/edynasty/RepoWiki/releases/tag/v0.1.0
