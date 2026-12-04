# ADR-0009: Unified Executor Profiles and Honest Budget Metering

Status: accepted (2026-12-02)

## Context

RepoWiki previously configured a single `executor` (`model` or `agent:<name>`)
with one `model` block (Chat Completions only) and an `agents` map. Users
frequently switch between multiple execution backends on the same workstation:
- **Interactive Skill** inside their current coding-agent session (zero model
  config inside RepoWiki).
- **Agent CLI Executors** (`codex`, `omp`, `claude`, custom CLIs) reusing each
  CLI's existing login, subscription, and provider settings.
- **Direct API Executors** talking to OpenAI-compatible endpoints that may speak
  either Chat Completions (`/chat/completions`) or the OpenAI Responses API
  (`/responses`), independent of vendor name.

Furthermore, Direct API runs can enforce token budgets before every request,
whereas external Agent CLIs do not always report token usage and never allow
RepoWiki to pre-gate internal model turns. Claiming strict token budget
enforcement for an external CLI would mislead operators.

## Decision

1. Upgrade user configuration (`<UserConfigDir>/rwiki/config.yaml`) to support
   **named executor profiles** under `executors:` plus `default_executor`,
   CLI `--executor <profile|codex|agent:<name>|model>`, and explicit CLI
   overrides `--model <id>` and `--reasoning-effort <level>`:
   - `type: api` profiles specify `protocol` (`openai-chat` or
     `openai-responses`), `base_url`, `api_key_env`, `model`, optional
     `reasoning_effort`, timeouts, and optional per-profile `budget`.
   - `type: agent` profiles specify `preset` (`codex`, `omp`, `claude`,
     `opencode`, `agy`, `cursor`) or custom `command`, optional `model`,
     `reasoning_effort`, `profile`, `timeout_seconds`, and optional per-profile
     `budget`.
   - Frozen precedence: CLI flags (`--model`, `--reasoning-effort`) >
     applicable env overrides (`RWIKI_LLM_*` for `type: api` only; never
     applied to `type: agent`) > selected Executor Profile > global default /
     legacy `model:` > built-in recommended `codex` default (`gpt-6-luna`,
     `medium`, verified on `codex-cli 0.172.0`; only when `executors.codex` is
     unconfigured) or native Agent CLI default (`codex-native` / `agent:<preset>`).
   - Unsupported overrides fail loudly (exit 2) via `BuildAgentSpecE` — never
     silently ignored or auto-switched. Reports distinguish `profileSource`,
     `requestedModel` vs `observedModel`, and CLI invocations (`requests`) vs
     `observedModelRequests`.
   - Legacy `executor`, `model`, and `agents` fields remain supported as
     backward-compatible fallbacks.
   - CLI parsing produces values, not optional pointers. The zero value means
     inherit, so Auto and manual runs share precedence with no synthetic flags.
     The CLI validates user configuration before resolving or starting an
     executor; `doctor` still runs checks that do not depend on it.
2. Keep protocol decoupled from vendor: `internal/llm` implements both
   `openai-chat` (`/chat/completions`, including `reasoning_effort` and
   `reasoning_content` preservation across tool turns) and `openai-responses`
   (`/responses`, stateless loop with explicit `"stream": false`), sharing the
   same tool loop, context compaction, retry policy, `Meter` (including
   `CachedTokens` reporting from API `cached_tokens` and CLI `cacheRead` /
   `cached_input_tokens`), and explicit HTTP compression handling
   (`DisableCompression: true`, default `Accept-Encoding: identity` unless
   overridden by caller headers, and bounded transparent gzip decoding when an
   upstream returns `Content-Encoding: gzip`).
   A task's read evidence is independent of the active transcript. Compaction
   or truncation must never cause a later read to return only a reminder when
   the model no longer has the complete output.
3. Agent CLI executors reuse the user's existing CLI authentication directly
   without ever reading, copying, or re-storing agent credentials (such as
   `~/.codex/auth.json` or `~/.omp` auth stores), while stripping RepoWiki's
   own `RWIKI_LLM_*` and configured `api_key_env` variables from subprocess
   environments.
   - `codex` preset uses `codex exec -s read-only --ephemeral --skip-git-repo-check --color never --json -o {out} -C {root}` with optional `-m`, `-c model_reasoning_effort=...`, and `-p`, and parses `turn.completed.usage` from JSONL.
   - `omp` preset uses `omp -p --mode json --no-session --cwd {root}` with optional `--model`, `--thinking`, and `--profile`, and parses assistant `usage` from JSONL.
4. All three modes (Interactive Skill, Agent CLI, Direct API) share the exact
   same knowledge generation contract (`internal/generate`), evidence validation
   (`internal/evidence`), atomic publication (`internal/store`), and crash
   recovery.
5. Distinguish metering honesty in `llm.Stats` and CLI output:
   - `exact` / `estimated`: Direct API pre-reserves each request and charges
     missing or partial usage conservatively. A positive cap is reported as
     enforced only while the client can bound settlement; it is not an
     upstream billing guarantee.
   - `observed`: External CLI emitted post-hoc JSONL usage (`tokenBudgetEnforced: false`; RepoWiki cannot halt an external CLI mid-turn).
   - `unmeasured`: External CLI emitted no token usage (`tokenBudgetEnforced: false`).
6. Maintain strict trust boundary: repository-local `.rwiki/config.yaml` rejects
   unknown fields and can never define executors, shell commands, model URLs,
   API keys, or auto-update authorization.

## Consequences

- Users can keep multiple Direct API and Agent CLI profiles side by side and
  select them per command with `--executor <name>` without editing config.
- Budgets are composable (global defaults → executor profile overrides → CLI
  flags) and never misrepresent unmeasured CLI cost as budget-controlled.
- Codex CLI and OMP work out of the box with existing logins while preserving
  strict credential isolation.
