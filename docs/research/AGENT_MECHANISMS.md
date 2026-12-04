<!-- Research snapshot produced 2026-12-01 by a read-only survey agent; claims cite upstream docs/source. Verify against installed versions before relying on a path. -->
# Agent discovery / loading / hooks / headless — findings

Verified from official docs/source (fetched 2026-12-01). Anomaly noted: `cursor.com/docs/*` now 302s to `docs.grok.com` ("Grok Build"/SpaceXSI, xAI models), which documents Cursor-compatible `.cursor/` paths and `cursor-agent`.

## 1. Agent Skills spec (baseline for one shared SKILL.md)
`name` required (1–64, lowercase `a-z0-9-`, no leading/trailing/`--`, **must equal directory name**); `description` required (1–1024); optional `license`, `compatibility` (≤500), `metadata`, `allowed-tools`. Layout `skill/SKILL.md` + `scripts/ scripts refs assets/`. Progressive disclosure: metadata ~100 tokens at startup, body <5000 tokens recommended (SKILL.md <500 lines), resources on demand. Validator `skills-ref validate`. — https://agentskills.io/specification

## 2. AGENTS.md convention
Plain Markdown, **no required fields**; nearest file to the edited file wins; nested files per package; ~60k repos; stewarded by Agentic AI Foundation. Adopters listed include Codex, Cursor, Gemini CLI, opencode, Copilot, Amp, Jules. — https://agents.md/

## 3. Per-agent

### Claude Code (Anthropic) — https://code.claude.com/docs/en/skills
- Skills: `~/.claude/skills/<n>/SKILL.md`, `.claude/skills/` (cwd + every parent to repo root; subdir skills load on demand), enterprise managed dir, `--add-dir` dirs, plugins (`/plugin:skill`), claude.ai-synced (`~/.claude/skills/synced`). **No `.agents/skills` support.**
- Frontmatter: all optional; `description` recommended (`description`+`when_to_use` truncated at 1536 chars in listing); Claude-only extras: `disable-model-invocation`, `user-invocable`, `allowed-tools`, `disallowed-tools`, `context: fork`, `agent`, `argument-hint`, `arguments`, `model`, `effort`, `hooks`, `paths`, `shell`, `metadata`, `license`, `compatibility`. claude.ai upload/API accepts only the 6 spec fields (extra keys = hard error). Startup context = name+description only; body on invoke; supporting files on demand.
- Instructions: `./CLAUDE.md`, `./.claude/CLAUDE.md`, `CLAUDE.local.md`, `~/.claude/CLAUDE.md`, managed; ancestor concat root→cwd, subdir on demand; `@path` imports (4 hops); **AGENTS.md read when no CLAUDE.md** (v2.1.277+), `claude-md-and-agents-md` to load both; `.claude/rules/*.md` with `paths` globs. (https://code.claude.com/docs/en/memory)
- Hooks: JSON in `~/.claude/settings.json`, `.claude/settings.json`, `.claude/settings.local.json`, managed, plugin `hooks/hooks.json`, skill/subagent frontmatter. Events incl `SessionStart`, `UserPromptSubmit`, `PreToolUse`, `PermissionRequest`, `PostToolUse`, `PostToolUseFailure`, `PostToolBatch`, `Stop`, `SubagentStart/Stop`, `PreCompact`, `InstructionsLoaded`, `FileChanged`, `SessionEnd`. **Can inject context**: `SessionStart additionalContext` (or plain stdout), `PreToolUse updatedInput` + `additionalContext`, `reloadSkills`. (https://code.claude.com/docs/en/hooks)
- Headless: `claude -p`; `--output-format text|json|stream-json`; `--json-schema` → `structured_output`; `--permission-mode plan|dontAsk|…`; `--allowedTools/--tools`; `--bare` (skips skills/hooks/CLAUDE.md); `--continue/--resume`; `--max-turns`, `--max-budget-usd`. Reuses stored login; `--bare` needs `ANTHROPIC_API_KEY`. (https://code.claude.com/docs/en/headless, /cli-reference)
- MCP: yes — `.mcp.json` (project), `~/.claude.json` (local/user), `--mcp-config`.

### OpenAI Codex CLI — https://learn.chatgpt.com/docs/build-skills
- Skills: `$HOME/.agents/skills`, `$CWD/.agents/skills` walked up to repo root, `$REPO_ROOT/.agents/skills`, `/etc/codex/skills`, bundled system skills; symlinks followed. SKILL.md must include `name`+`description`; optional `agents/openai.yaml` (`policy.allow_implicit_invocation`, `dependencies`). Listing budget: ≤2% of context or 8000 chars, cap 10000 via `skills.max_context_tokens`; full body read on select; descriptions shortened/omitted when crowded. Toggle `[[skills.config]] path/name = false`; `[skills.bundled] enabled=false`. **No `.codex/skills`, no `.claude/skills`.**
- Instructions: `~/.codex/AGENTS.override.md` else `AGENTS.md` (first non-empty global); project walk repo-root→cwd, `AGENTS.override.md`→`AGENTS.md`→`project_doc_fallback_filenames`; concat root-down; cap `project_doc_max_bytes` 32 KiB. (https://learn.chatgpt.com/docs/agent-configuration/agents-md)
- Hooks: `hooks.json` at `/etc/codex/`, `$CODEX_HOME/`, `.codex/` (trusted only), plugins; inline `[hooks]` in `config.toml`; `features.hooks` (default on). Events `PreModelRequest`, `PostModelRequest`, `PreToolUse`, `PermissionRequest`, `PostToolUse`, `PreCompact`, `PostCompact`, `SessionStart`, `SessionEnd`, `SubagentStart/Stop`, `UserPromptSubmit`, `Stop`, `Interrupt`. Command + `mcp_tool` handlers; `additionalContext` (default limit 2500 tokens); trust-by-hash (`/hooks`, `--dangerously-bypass-hook-trust`). (https://learn.chatgpt.com/docs/hooks)
- Headless: `codex exec` — **read-only sandbox by default**; `--sandbox workspace-write|danger-full-access`; `--json` (JSONL: `thread.started/turn.*/item.*/error`); `--output-schema schema.json` + `-o out.json`; `--ephemeral`, `--skip-git-repo-check`, `--trust`, `--ignore-user-config`; `CODEX_API_KEY`; reuses saved auth. (https://learn.chatgpt.com/docs/non-interactive-mode)
- MCP: yes — `~/.codex/config.toml` `[mcp_servers.*]`, trusted `.codex/config.toml`.

### OpenCode (V2) — https://opencode.ai/docs/skills
- Skills: global `~/.config/opencode/skills`; compat `~/.claude/skills`, `~/.agents/skills`; project `.opencode/skills` + compat `.claude/skills`, `.agents/skills` (cwd→fs root, every level); `skills` array (paths/HTTP catalogs). Frontmatter all optional; `description` needed to advertise; `metadata.opencode/autoinvoke`/`disable-model-invocation`; ID from file path (not `name`). Startup = ID+name+description; `skill` tool loads body + base dir + ≤10 file paths. No size limits enforced.
- Instructions: `~/.config/opencode/AGENTS.md` then `AGENTS.md` workspace→home (or project root), nested files on demand; `CLAUDE.md` fallback; `instructions` array (globs/URLs). (https://opencode.ai/docs/instructions)
- Hooks: **plugin-only** (no settings hooks file). `ctx.session.hook("prompt"|"context"|"compaction"|"generate"|"title"|"fork"|"model.request"|"http.request"|"http.response")`; prompt hook can add files/skills, context hook can push system text; `ctx.event.subscribe`. (https://opencode.ai/docs/build/plugins/server)
- Headless: `opencode run`; `--format json` (NDJSON); `--auto`, `--standalone`, `--agent`, `--file`, `--session`, `--continue`, `--archived`; permissions config for read-only; no schema flag. (https://opencode.ai/docs/cli/commands)
- MCP: yes — `opencode.json(c)` → `mcp.servers`.

### Google Antigravity (agy) — https://antigravity.google/docs/skills
- Skills: workspace `<root>/.agents/skills/<n>/SKILL.md` (walk to repo root, **one level deep**; `.agents/skills.json` manifest for nested); global `~/.gemini/config/skills`; CLI also `~/.gemini/antigravity-cli/skills`, `~/.gemini/skills`; plugin skills. Frontmatter `description` **required**, `name` optional (defaults to folder). Every turn = name+description list; full body on activation. (https://antigravity.google/docs/customization-discovery)
- Instructions: `AGENTS.md`/`GEMINI.md` at each level; `.agents/rules/*.md` with `trigger: always_on|model_decision|glob|manual` (+`description`,`globs`); global `~/.gemini/AGENTS.md`, `~/.gemini/config/AGENTS.md`, `~/.gemini/config/rules/*.md`; 24 KB/file, 20k-token aggregate. (https://antigravity.google/docs/rules)
- Hooks: `.agents/hooks.json`, `~/.gemini/config/hooks.json`, plugin `hooks.json`; events `SessionStart`, `PreToolUse`, `PostToolUse`, `PreInvocation`, `PostInvocation`, `Stop`; stdin/stdout JSON; SessionStart `injectSteps.systemMessage`, PreToolUse `decision/overwrite/permissionOverrides`. (https://antigravity.google/docs/hooks)
- Headless: `agy -p`; `--output-format text|json|stream-json`; `--json-schema` → `structured_output`; `--input-format stream-json` (persistent session); `--mode plan|accept-edits|auto`; `--sandbox`; `--dangerously-skip-permissions`; `--print-timeout`; **uses cached interactive credentials**. (https://antigravity.google/docs/cli/headless)
- MCP: yes — `.agents/mcp_config.json`, `~/.gemini/config/mcp_config.json`.

### Cursor (cursor-agent / `agent`) — docs redirected to https://docs.grok.com/build/agents-window/skills
- Skills: project `.agents/skills/` + `.cursor/skills/` (recursive; nested dirs auto-scoped); user `~/.agents/skills/` + `~/.cursor/skills/`; compat `.claude/skills`, `.codex/skills`, `~/.claude/skills`, `~/.codex/skills`. Frontmatter `name`+`description` required (name must match folder), plus `paths`, `disable-model-invocation`, `icon`, `color`, `metadata`; `globs` legacy fallback.
- Instructions: `.cursor/rules/*.mdc` with `description`/`globs`/`alwaysApply` (plain `.md` ignored in the Agents Window); `AGENTS.md` supported. (https://docs.grok.com/build/agents-window/rules)
- Hooks: `.cursor/hooks.json` (v1, `~/.cursor/` or `.cursor/`), camelCase events (`sessionStart`, `beforeShellExecution`, `afterShellExecution`, `beforeReadFile`, `afterFileEdit`, `preToolUse`, `postToolUse`, `beforeSubmitPrompt`, `preCompact`, `stop`, …); command + prompt hooks; project hooks run without a trust step. (https://docs.grok.com/build/agents-window/hooks)
- Headless: `agent`/`cursor-agent` `-p`; `--output-format text|json|stream-json` (+`--stream-partial-output`); `--force` for writes (without it writes are proposed only); `--mode ask` = read-only; `--sandbox`, `--trust`; `CURSOR_API_KEY` or `agent login`. No JSON-schema flag documented — **UNVERIFIED**. (https://docs.arantic.com/cursor/cli third-party; https://cursor.com/changelog/2-4)
- MCP: yes — `.cursor/mcp.json`, `~/.cursor/mcp.json`.

### OMP (oh-my-pi, MIT) — https://github.com/can1357/oh-my-pi
- Skills: `~/.omp/agent/skills`, `<ancestor>/.omp/skills` (cwd→repo root, **non-recursive**), providers: project-only `.claude/skills`, `.codex/skills`, `.opencode/skills`; `.agent/skills`+`.agents/skills` (user `~/.agent`,`~/.agents` + project walk-up); plugins; `skills.customDirectories`. Frontmatter: `name` (defaults dir), `description` **required for native**, `globs`, `alwaysApply`, `hide`, `disableModelInvocation`, `enabled`; Agent-Plugins packages enforce the 6-field closed spec. Startup = name+description in prompt; `read skill://<n>[/path]`; `/skill:<n>`.
- Instructions: `.omp/AGENTS.md` (nearest non-empty), `~/.omp/agent/AGENTS.md`, sticky `RULES.md`; plus walk-up `AGENTS.md`, `CLAUDE.md`, `.claude/CLAUDE.md`, `.agent[s]/AGENTS.md`; injected as one `<repo-rules>` block with absolute paths. (omp://context-files.md)
- Hooks: `.omp/hooks/pre/*.{ts,js}`, `.omp/hooks/post/*`, `~/.omp/agent/hooks/{pre,post}`; extension API events `session_start`, `before_agent_start`, `context`, `tool_call`, `tool_result`, `session_*`; can block, rewrite `input`, inject `additionalContext`. (omp://hooks.md)
- Headless: `omp -p`; `--mode text|json|rpc|acp`; `--approval-mode always-ask|write|yolo`; `--no-tools`/`--tools`; `--max-time`, `--config`, `--no-context-files`; no schema flag documented → structured output absent. (omp://cli-reference.md)
- MCP: yes — `.omp/mcp.json`, `~/.omp/agent/mcp.json`.

## 4. Matrix

| Agent | Skills global | Skills project | AGENTS.md | Hooks | Headless | Read-only | JSON out | Schema out |
|---|---|---|---|---|---|---|---|---|
| Claude Code | `~/.claude/skills` | `.claude/skills` + parents | ✅ (fallback to CLAUDE.md; import) | ✅ settings/skill/plugin; injects | `claude -p` | `--permission-mode plan`, `--tools`, `--bare` | text/json/stream-json | `--json-schema` → `structured_output` |
| Codex | `~/.agents/skills` | `.agents/skills` walk-up | ✅ 32 KiB chain | ✅ `hooks.json`; injects | `codex exec` | default read-only sandbox | `--json` JSONL | `--output-schema` |
| OpenCode | `~/.config/opencode/skills` (+`~/.agents`,`~/.claude`) | `.opencode/skills` (+`.agents`,`.claude`) | ✅ + CLAUDE.md fallback | plugin `selssion.hook` only | `opencode run` | permissions config (partial) | `--format json` | ❌ |
| Antigravity | `~/.gemini/config/skills` | `.agents/skills` | ✅ + GEMINI.md/rules | ✅ `hooks.json`; injects | `agy -p` | `--mode plan`, `--sandbox` | text/json/stream-json | `--json-schema` |
| Cursor | `~/.agents/skills`, `~/.cursor/skills` | `.agents/skills`, `.cursor/skills` | ✅ (+`.cursor/rules/*.mdc`) | ✅ `.cursor/hooks.json` | `agent -p` | `--mode ask`, no `--force` | text/json/stream-json | UNVERIFIED |
| OMP | `~/.omp/agent/skills` (+`~/.agents/skills`) | `.omp/skills` (+`.agents`,`.claude`,`.codex`,`.opencode`) | ✅ (+RULES.md) | ✅ `.omp/hooks`; injects | `omp -p` | `--approval-mode always-ask`, `--no-tools` | `--mode json` | ❌ |

## 5. `repowiki skills install` write set
**One shared SKILL.md, spec-only frontmatter** (`name`=dir, `description`≤1024, `license: Apache-2.0`, optional `metadata`) — no Claude-only keys (claude.ai upload rejects them).

1. **Project, primary:** `<repo>/.agents/skills/<name>/SKILL.md` — honored by Codex, OpenCode, OMP (agents provider), Cursor (both surfaces), Antigravity workspace (one level), Gemini CLI.
2. **Project, Claude bridge:** `<repo>/.claude/skills/<name>` → relative symlink `../../.agents/skills/<name>` (Claude Code follows symlinked skill dirs; OMP/OpenCode/Cursor also read `.claude/skills`, harmless). Do not duplicate content.
3. **Global, primary:** `~/.agents/skills/<name>/SKILL.md` — Codex, OpenCode, OMP, Cursor, Gemini CLI.
4. **Global, per-agent only where mandatory:** `~/.claude/skills/<name>` (symlink to `~/.agents/skills/<name>`), `~/.omp/agent/skills/<name>` (symlink, OMP native wins), `~/.gemini/config/skills/<name>` (Antigravity does **not** read `~/.agents/skills` globally), `~/.config/opencode/skills/<name>` (only if OpenCode global compat is disabled).
   → **`~/.agents/skills` is honored by 5 of 6 agents; Claude Code and Antigravity-global are the exceptions.**
5. Nothing per-agent in content; only paths differ. Skills are inert markdown, so installing never requires hooks/MCP.

## 6. External Agent Mode contract (recommendation)
Task handoff = generated `.repowiki/task/<id>/TASK.md` (goal, allowed paths, target entry types, evidence rules, the exact output path) + `schema.json`. RepoWiki spawns the agent headless with a **per-agent adapter**, validates, then records provenance (git HEAD + per-file hashes + agent id/version + exit code + stdout hash).

- **Tier A — schema-native (preferred):** `claude -p --output-format json --json-schema schema.json --permission-mode plan` → `.structured_output`; `codex exec --output-schema schema.json -o out.json --sandbox read-only` → file; `agy -p --output-format json --json-schema schema.json --mode plan` → `.structured_output`. RepoWiki reads the schema field/file, not prose.
- **Tier B — JSON events only (OpenCode, OMP, Cursor):** prompt must end with "write the JSON object to `out.json` exactly per schema; print nothing else"; parse `--format json`/`--mode json`/`--output-format json` final message, then read `out.json`; reject on missing file, non-zero exit, or schema failure. Never trust stdout as the artifact.
- **Universal guards:** hard timeout; read-only sandbox/permission mode (agents must not mutate the repo during knowledge generation — RepoWiki writes); `--continue/--resume` never used (fresh session, deterministic); no network; capture source version *before* the run; invalid output → single retry with the validator error appended, then fail closed to `unknown` freshness rather than guessing.
- **Do not require** hooks, MCP, or a specific skills directory. Skills-based discovery (L0) is the only cross-agent contract that holds: `name`+`description` listing + on-demand body.