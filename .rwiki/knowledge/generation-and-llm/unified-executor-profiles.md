---
schema: 1
id: generation-and-llm/unified-executor-profiles
kind: architecture
title: 'Unified Executor Profiles: Skills, Agent CLIs & API Executors'
summary: 'The Executor abstraction in internal/generate with per-user named profiles: three interchangeable entry producers (in-agent interactive skill, headless agent CLI, direct OpenAI-compatible API) and the llm.Client''s two wire protocols. Read before changing how entries are generated, how executors are resolved and launched, or how model requests are metered and budgeted.'
tags:
  - executor
  - llm
  - profiles
  - openai
  - agent-cli
  - metering
  - budget
scope:
  - /internal/generate/
  - /internal/llm/
sources:
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: 11-35
    hash: 4a1f804037497dd7
    anchor: 63e3f3d0755030a7
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 23-64
    hash: 87d85cce9ff0069d
    anchor: f73451a3ab7960a6
  - path: internal/generate/executor.go
    lines: 24-47
    hash: 659a4fdf8fdfbb37
    anchor: 40349793a22991ff
  - path: internal/generate/executor.go
    lines: 49-79
    hash: 659a4fdf8fdfbb37
    anchor: 4e9f7489394a7b2f
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 23-47
    hash: 87d85cce9ff0069d
    anchor: 47501ec1b1975a1d
  - path: internal/generate/executor.go
    lines: 305-318
    hash: 659a4fdf8fdfbb37
    anchor: 3630af6e483f22b6
  - path: internal/generate/executor.go
    lines: 336-448
    hash: 659a4fdf8fdfbb37
    anchor: 557aa9c6c388d0bc
  - path: internal/generate/executor.go
    lines: 104-153
    hash: 659a4fdf8fdfbb37
    anchor: 368dcfdcf12870f1
  - path: internal/cli/commands_generate.go
    hash: 32adfc364015a442
  - path: internal/generate/executor.go
    lines: 287-300
    hash: 659a4fdf8fdfbb37
    anchor: fde9dcd11e827674
  - path: internal/generate/executor.go
    lines: 217-272
    hash: 659a4fdf8fdfbb37
    anchor: 65b92716214b7aed
  - path: internal/generate/executor.go
    lines: 199-214
    hash: 659a4fdf8fdfbb37
    anchor: b9e170879c685d90
  - path: internal/generate/executor.go
    lines: 919-972
    hash: 659a4fdf8fdfbb37
    anchor: 38e9be8da88a8c9d
  - path: internal/generate/executor.go
    lines: 466-477
    hash: 659a4fdf8fdfbb37
    anchor: 0e88d8d690626090
  - path: docs/AGENT_INTEGRATION.md
    lines: 11-15
    hash: df431bb70c1f78c7
    anchor: 12ab1b4313e35f54
  - path: internal/llm/client.go
    lines: 828-881
    hash: 8836795506ff1c9d
    anchor: 763e3d8421cc083f
  - path: internal/llm/client.go
    lines: 828-874
    hash: 8836795506ff1c9d
    anchor: aea3566b86d95322
  - path: internal/llm/responses.go
    lines: 8-90
    hash: bffe388a2bb244a5
    anchor: 4fe0bb4bc48b5f38
  - path: internal/llm/client.go
    lines: 35-94
    hash: 8836795506ff1c9d
    anchor: 54cf7b7c91c6efde
  - path: internal/llm/client.go
    lines: 296-330
    hash: 8836795506ff1c9d
    anchor: 11fa3c6beb7cdb64
  - path: internal/llm/client.go
    lines: 599-729
    hash: 8836795506ff1c9d
    anchor: 33267615939d5e87
  - path: internal/llm/responses.go
    lines: 92-185
    hash: bffe388a2bb244a5
    anchor: cbbd33a0511e9ef5
  - path: internal/generate/executor.go
    lines: 890-896
    hash: 659a4fdf8fdfbb37
    anchor: 6143c7d360850340
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 76-82
    hash: 87d85cce9ff0069d
    anchor: 4f6e86b4b08ed417
  - path: internal/generate/executor.go
    lines: 405-436
    hash: 659a4fdf8fdfbb37
    anchor: e27107fc6a5e5b97
  - path: internal/generate/executor.go
    lines: 694-696
    hash: 659a4fdf8fdfbb37
    anchor: a18410dcb2a96c07
  - path: internal/generate/executor.go
    lines: 919-932
    hash: 659a4fdf8fdfbb37
    anchor: bebc4d1385541f45
  - path: internal/generate/executor_profiles_test.go
    hash: aec947ed8a8aa32f
related:
  - modules/generate
  - modules/llm
  - modules/engine
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:04:53Z"
scope_state:
  files: 60
  hash: 9ed0465ae2aef797
---

## Executor abstraction

The engine plans and validates knowledge but never runs a model itself: ADR-0005 (`docs/adr/0005-executors-decoupled-from-the-engine.md:11-35`) fixes three interchangeable producers — the user's agent (interactive skill, zero RepoWiki model calls), an external agent CLI run headless, and an embedded API executor. Nothing an executor returns is trusted; all entries pass the same validation and atomic publication.

The contract is `Executor` plus `Session` (`internal/generate/executor.go:24-47`): `Name`/`By` (report and authorship), `Begin(req, log) Session`, and `Session.Draft(ctx)` / `Session.Repair(ctx, issues)` returning the entry text, and a corrected draft after a rejection. `Meter()` shares the run-wide `llm.Meter`; `VerifiesReads()` states whether the executor's file reads are observable — true for `ModelExecutor` (every read goes through a hash-logging tool), false for `AgentExecutor` (the agent's own tools are unobservable, so only the work-tree fingerprint applies). Optional capabilities: `MetaProvider` returns `ExecutorMeta` distinguishing requested vs observed model and `profileSource`, `ObserverAware` wires an `observe.Bus`, and `TextCompleter` runs one tool-free completion for catalog planning (`internal/generate/executor.go:49-79`).

## Profile resolution

Profiles live in per-user config (`executors:` + `default_executor`), never in the repository. ADR-0009 freezes the selection precedence: CLI `--model` / `--reasoning-effort` > `RWIKI_LLM_*` env (api profiles only, never applied to agents) > selected profile > legacy `model:` / global defaults > the built-in recommended codex default (`docs/adr/0009-unified-executor-profiles.md:23-47`). Legacy `executor:`/`agents:` fields remain as fallbacks.

- **Agent side.** `ResolveAgent` checks `cfg.Executors[name]` for `type: agent` (building via `BuildAgentSpec`), then legacy `cfg.Agents`, then the built-in `Presets` map (`internal/generate/executor.go:305-318`). `BuildAgentSpecE` expands a `type: agent` profile onto a preset: codex inserts `-m`/`-c model_reasoning_effort=…`/`-p` before the `-` stdin sentinel; omp inserts `--model`/`--thinking`/`--profile` before `{prompt}`; claude/opencode accept only `--model`; agy/cursor/custom `command` accept no overrides, which are hard errors (CLI exit 2) rather than silently dropped flags (`internal/generate/executor.go:336-448`).
- **API side.** `NewModelExecutorFromProfile` turns a `type: api` profile into a `ModelExecutor`: it errors when `base_url`+`model` are unset, resolves `api_key_env`, applies defaults (64k context tokens, 8192 max output, 12 max tool steps), derives `CacheIdentity` from profile name + key env + cache account, and validates cache config (`internal/generate/executor.go:104-153`). The CLI wires both: `internal/cli/commands_generate.go` picks `NewModelExecutorFromProfile` or `BuildAgentSpecE` from the resolved profile.

Built-in presets run agents read-only with RepoWiki config disabled (`--no-tools --no-rules --no-skills …`): codex (`codex exec --sandbox read-only --ephemeral … -C {dir} -o {out} -` with JSONL stdout), omp (`omp -p --mode json --tools read,grep,glob --cwd {dir} {prompt}`), plus claude, opencode, agy, cursor (`internal/generate/executor.go:287-300`).

## What each executor owns

**ModelExecutor** owns process-less model routing: `Begin` constructs the confined read-only tools bound to the task's `ReadLog`; `modelSession.Draft` builds the static system/project-context prefix plus task prompt and runs the client's tool loop; `Repair` appends the rejection feedback and re-runs with a reduced `MaxSteps` (`internal/generate/executor.go:217-272`). `CompleteText` issues one tool-free completion reusing the executor's client and cache key (`internal/generate/executor.go:199-214`).

**AgentExecutor** owns process management. `invokeWithOptions` (a) refuses `{prompt}` argv over `maxArgvPrompt` (32 KiB, clear of Linux `MAX_ARG_STRLEN`), (b) fingerprints the work tree before running — a fingerprint failure fails the task, it is never skipped, (c) substitutes `{dir}`/`{out}`/`{prompt}`, injects omp-specific read-line caps and a compaction overlay YAML, and appends `--append-system-prompt` for static prefixes, (d) starts the child in its own process group with the configured timeout (unset means no per-task timeout; callers cancel via ctx), and (e) parses stdout through `newAgentStreamParser` for `codex-json`/`omp-json` usage or caps plain stdout at 8 MiB (`internal/generate/executor.go:631-637, 684-896`). Afterwards it re-fingerprints the tree even after timeout/cancellation and fails with `agent_tree_modified` on any change; `{out}` files are read back through `fsx` (symlink-safe) (`internal/generate/executor.go:919-972`). Credential isolation: every `RWIKI_LLM_*`/`REPOWIKI_LLM_*` variable and each profile's `api_key_env` is stripped from the subprocess via `StripEnv` (`internal/generate/executor.go:466-477`).

**The engine** owns the rest: task planning, prompts, `Request` contents, repair issues, evidence validation, and publication — executors merely return text. The integration contract (who runs the model, who writes entries, where tokens spend) is mapped in `docs/AGENT_INTEGRATION.md:11-15`.

## Direct-API path in internal/llm

`Client` speaks two protocols per `Config.Protocol`: `openai-chat` (`/chat/completions`) and `openai-responses` (`/responses`), both stateless, sharing one tool loop and retry policy; `body` dispatches and `endpointURL` picks the path suffix (`internal/llm/client.go:828-881`).

Request shaping:
- `chatBody` emits `stream:false`, `tools`/`tool_choice` (default `auto`), `max_tokens`, `temperature`, `reasoning_effort`, plus cache params; `ToolChoice:"none"` with tools is rejected when the endpoint cannot support it (`internal/llm/client.go:828-874`).
- `responsesBody` maps the shared transcript onto the Responses wire: system messages collapse into `instructions`, assistant tool calls become `function_call` items, tool results become `function_call_output`, and `reasoning_effort` becomes `reasoning:{effort}` (`internal/llm/responses.go:8-90`).
- `Message.MarshalJSON` emits `"content": null` for tool-only assistant messages (strict servers) and preserves `reasoning_content` across tool turns; `StaticMessage`/`ProjectContextMessage`/`RepairMessage` mark the prefix-stability boundaries the cache logic uses (`internal/llm/client.go:35-94`). `Request` carries per-call overrides (`MaxTokens`, `ContextTokens`, `ToolChoice`, `PromptCacheKey`, `Scope`) that never enlarge client-level caps (`internal/llm/client.go:296-330`).

Admission and settlement: `Complete` refuses requests whose client-side `EstimateRequestTokens` exceeds `effectiveContextTokens` (a request may tighten, never enlarge, the configured budget), then for every attempt calls `Meter.Dispatch` (reserving prompt + max output) before any HTTP; exhaustion emits `EventBudgetExhausted` and returns `ErrBudget`. On success, `Meter.EndWithScope` settles against reported usage — missing or partial usage charges the reservation — and the observed model is recorded for `ExecutorMeta` (`internal/llm/client.go:599-729`).

Transport: `NewClient` clones the default transport with `DisableCompression: true` (so gateways default to `Accept-Encoding: identity`) and never follows redirects, keeping `api-key`-style headers on the original host. `once` adds Bearer auth, caps responses at 32 MiB, transparently decompresses in-cap gzip, and rejects unexpected SSE on the Responses API. Retries use exponential backoff honoring `Retry-After` for 408/409/429/5xx only; `ProtocolError` (malformed JSON, provider error, unsupported tool choice) is non-retryable (`internal/llm/client.go:395-432, 511-543, 883-945`). `parseResponsesPayload` normalizes `output` items into one `Message` with text parts, tool calls, finish reason and `Usage` (`internal/llm/responses.go:92-185`).

## Metering honesty

Per ADR-0009 §5: direct-API metering is `exact`/`estimated` (pre-reserved, conservatively settled); agent CLIs report `observed` usage parsed from their JSONL via `meter.AddObservedTurnsWithScope`, or `unmeasured` when the CLI emits no usage (`internal/generate/executor.go:890-896`). RepoWiki cannot halt an external CLI mid-turn, so a positive budget is never claimed as enforced for them (`docs/adr/0009-unified-executor-profiles.md:76-82`).

## Pitfalls

- Unsupported overrides (`--reasoning-effort` on claude/opencode, any override on agy/cursor/custom commands) are hard errors by design; do not "fix" by silently dropping flags (`internal/generate/executor.go:405-436`).
- `{prompt}` argv is visible in `ps` to local users; prefer stdin-based commands and keep prompts under `maxArgvPrompt` (`internal/generate/executor.go:694-696`).
- Fingerprint failures must fail the task, not be skipped, including after timeout or cancellation (`internal/generate/executor.go:919-932`).
- `Request.ContextTokens` only shrinks the client cap; `EffectiveProtocol`/precedence changes break the frozen order in ADR-0009.

```mermaid
flowchart LR
  cfg["user config: executors / default_executor"] --> cli["CLI: resolve profile + --model/--reasoning-effort"]
  cli -->|type: api| m["ModelExecutor + llm.Client (openai-chat / openai-responses)"]
  cli -->|type: agent| b["BuildAgentSpecE -> Presets (codex, omp, claude, ...)"]
  b --> a["AgentExecutor: subprocess + JSONL stream parser + fingerprint"]
  m --> s1["Session.Draft / Repair"]
  a --> s2["Session.Draft / Repair"]
  s1 --> eng["engine: validate, stamp evidence, publish"]
  s2 --> eng
```

Profile expansion, override rejection, and dual-protocol construction are covered by `internal/generate/executor_profiles_test.go` (`internal/generate/executor_profiles_test.go:39-65, 232-313`).
