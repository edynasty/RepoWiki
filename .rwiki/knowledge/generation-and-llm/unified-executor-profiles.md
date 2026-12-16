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
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 23-64
    hash: 87d85cce9ff0069d
    anchor: f73451a3ab7960a6
  - path: docs/adr/0005-executors-decoupled-from-the-engine.md
    lines: 11-35
    hash: 4a1f804037497dd7
    anchor: 63e3f3d0755030a7
  - path: internal/generate/executor.go
    lines: 24-47
    hash: 1b3bd790bee6cd64
    anchor: 40349793a22991ff
  - path: internal/generate/executor.go
    lines: 49-76
    hash: 1b3bd790bee6cd64
    anchor: afec8ac22a7cd618
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 23-47
    hash: 87d85cce9ff0069d
    anchor: 47501ec1b1975a1d
  - path: internal/generate/executor.go
    lines: 306-319
    hash: 1b3bd790bee6cd64
    anchor: 3630af6e483f22b6
  - path: internal/generate/executor.go
    lines: 337-385
    hash: 1b3bd790bee6cd64
    anchor: 4c5362a0df5057dd
  - path: internal/generate/executor.go
    lines: 386-469
    hash: 1b3bd790bee6cd64
    anchor: 69f164ba0fc88ab0
  - path: internal/cli/commands_generate.go
    lines: 374-390
    hash: 32adfc364015a442
    anchor: a085c9fd1f061c55
  - path: internal/generate/executor.go
    lines: 104-153
    hash: 1b3bd790bee6cd64
    anchor: 368dcfdcf12870f1
  - path: internal/generate/executor.go
    lines: 288-301
    hash: 1b3bd790bee6cd64
    anchor: fde9dcd11e827674
  - path: internal/generate/executor.go
    lines: 217-272
    hash: 1b3bd790bee6cd64
    anchor: 65b92716214b7aed
  - path: internal/generate/executor.go
    lines: 199-214
    hash: 1b3bd790bee6cd64
    anchor: b9e170879c685d90
  - path: internal/generate/executor.go
    lines: 652-658
    hash: 1b3bd790bee6cd64
    anchor: 57bd12206a3b320a
  - path: internal/generate/executor.go
    lines: 678-727
    hash: 1b3bd790bee6cd64
    anchor: d363550b3ba164f4
  - path: internal/generate/executor.go
    lines: 731-786
    hash: 1b3bd790bee6cd64
    anchor: 18ba45a63f02ab2d
  - path: internal/generate/executor.go
    lines: 572-625
    hash: 1b3bd790bee6cd64
    anchor: 17d0407136eed17a
  - path: internal/generate/executor.go
    lines: 731-809
    hash: 1b3bd790bee6cd64
    anchor: 2b6f18471e4916c5
  - path: internal/generate/executor.go
    lines: 810-836
    hash: 1b3bd790bee6cd64
    anchor: 3b1498d5dd6210e6
  - path: internal/generate/executor.go
    lines: 876-910
    hash: 1b3bd790bee6cd64
    anchor: af77a0c7ab2b0ebb
  - path: internal/generate/executor.go
    lines: 1048-1061
    hash: 1b3bd790bee6cd64
    anchor: 2dbe7adfa704795d
  - path: internal/generate/executor.go
    lines: 940-993
    hash: 1b3bd790bee6cd64
    anchor: 38e9be8da88a8c9d
  - path: internal/generate/executor.go
    lines: 487-498
    hash: 1b3bd790bee6cd64
    anchor: 0e88d8d690626090
  - path: internal/generate/executor.go
    lines: 1003-1046
    hash: 1b3bd790bee6cd64
    anchor: 80d7c5f968ffa303
  - path: docs/AGENT_INTEGRATION.md
    lines: 11-15
    hash: 8c2ddd6297c852ba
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
    lines: 911-917
    hash: 1b3bd790bee6cd64
    anchor: 6143c7d360850340
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 76-82
    hash: 87d85cce9ff0069d
    anchor: 4f6e86b4b08ed417
  - path: internal/generate/executor.go
    lines: 337-360
    hash: 1b3bd790bee6cd64
    anchor: 28653a1a00dd12a1
  - path: internal/generate/executor.go
    lines: 404-458
    hash: 1b3bd790bee6cd64
    anchor: 90aa9606028978d2
  - path: internal/generate/executor.go
    lines: 715-717
    hash: 1b3bd790bee6cd64
    anchor: a18410dcb2a96c07
  - path: internal/generate/executor.go
    lines: 798-829
    hash: 1b3bd790bee6cd64
    anchor: 6960a0991c7f5316
  - path: internal/generate/executor.go
    lines: 940-953
    hash: 1b3bd790bee6cd64
    anchor: bebc4d1385541f45
  - path: internal/generate/executor_profiles_test.go
    lines: 38-91
    hash: bd1eb7d4b4f037cc
    anchor: 73976b386c69ff58
  - path: internal/generate/executor_profiles_test.go
    lines: 297-350
    hash: bd1eb7d4b4f037cc
    anchor: 6717e17c6a51831c
  - path: internal/generate/executor_profiles_test.go
    lines: 191-259
    hash: bd1eb7d4b4f037cc
    anchor: 134bf69c1a1c4914
related:
  - modules/generate
  - modules/llm
  - modules/engine
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261215T083409Z-daddce
  commit: 0a662cc249b0a4404efca8db2062a54163bfb427
  at: "2026-12-15T08:36:06Z"
scope_state:
  files: 60
  hash: 9ed0465ae2aef797
---

## Executor abstraction

The engine plans and validates knowledge but never runs a model itself: ADR-0005 (`docs/adr/0005-executors-decoupled-from-the-engine.md:11-35`) fixes three interchangeable producers — the user's agent (interactive skill, zero RepoWiki model calls), an external agent CLI run headless, and an embedded API executor. Nothing an executor returns is trusted; all entries pass the same validation and atomic publication.

The contract is `Executor` plus `Session` (`internal/generate/executor.go:24-47`): `Name`/`By` (report and authorship), `Begin(req, log) Session`, and `Session.Draft(ctx)` / `Session.Repair(ctx, issues)` returning the entry text, and a corrected draft after a rejection. `Meter()` shares the run-wide `llm.Meter`; `VerifiesReads()` states whether the executor's file reads are observable — true for `ModelExecutor` (every read goes through a hash-logging tool), false for `AgentExecutor` (the agent's own tools are unobservable, so only the work-tree fingerprint applies to entry tasks). Optional capabilities: `MetaProvider` returns `ExecutorMeta` distinguishing requested vs observed model and `profileSource`, `ObserverAware` wires an `observe.Bus`, and `TextCompleter` runs one lightweight non-entry completion for catalog planning (`internal/generate/executor.go:49-76`).

## Profile resolution

Profiles live in per-user config (`executors:` + `default_executor`), never in the repository. ADR-0009 freezes the selection precedence: CLI `--model` / `--reasoning-effort` > `RWIKI_LLM_*` env (api profiles only, never applied to agents) > selected profile > legacy `model:` / global defaults > the built-in recommended codex default (`docs/adr/0009-unified-executor-profiles.md:23-47`). Legacy `executor:`/`agents:` fields remain as fallbacks.

- **Agent side.** `ResolveAgent` checks `cfg.Executors[name]` for `type: agent` (building via `BuildAgentSpec`), then legacy `cfg.Agents`, then the built-in `Presets` map (`internal/generate/executor.go:306-319`). `BuildAgentSpecE` expands a `type: agent` profile onto a preset: codex inserts `-m`/`-c model_reasoning_effort=…`/`-p` before the `-` stdin sentinel; omp inserts `--model`/`--thinking`/`--profile` before `{prompt}`; claude/opencode accept only `--model`; agy inserts `--model`/`--effort` before `-p {prompt}` but rejects CLI profile overrides. Cursor and custom `command` accept none of these overrides. Unsupported overrides are hard errors (CLI exit 2), not silently dropped flags (`internal/generate/executor.go:337-385`, `internal/generate/executor.go:386-469`, `internal/cli/commands_generate.go:374-390`).
- **API side.** `NewModelExecutorFromProfile` turns a `type: api` profile into a `ModelExecutor`: it errors when `base_url`+`model` are unset, resolves `api_key_env`, applies defaults (64k context tokens, 8192 max output, 12 max tool steps), derives `CacheIdentity` from profile name + key env + cache account, and validates cache config (`internal/generate/executor.go:104-153`). The CLI wires both: `internal/cli/commands_generate.go` picks `NewModelExecutorFromProfile` or `BuildAgentSpecE` from the resolved profile.

Built-in presets select read-only, plan, or ask modes where the CLI provides them. Codex runs `codex exec --sandbox read-only --ephemeral … -C {dir} -o {out} -` with JSONL stdout. OMP runs `omp -p --mode json … --tools read,grep,glob --cwd {dir} {prompt}`; its preset also disables sessions, default tools, extensions, LSP, prewalk, rules, skills, and context files. The other presets are claude, opencode, agy, and cursor (`internal/generate/executor.go:288-301`).

## What each executor owns

**ModelExecutor** owns process-less model routing: `Begin` constructs the confined read-only tools bound to the task's `ReadLog`; `modelSession.Draft` builds the static system/project-context prefix plus task prompt and runs the client's tool loop; `Repair` appends the rejection feedback and re-runs with a reduced `MaxSteps` (`internal/generate/executor.go:217-272`). `CompleteText` issues one tool-free completion reusing the executor's client and cache key (`internal/generate/executor.go:199-214`).

**AgentExecutor** owns process management. `invokeWithOptions` refuses `{prompt}` argv over `maxArgvPrompt` (32 KiB, clear of Linux `MAX_ARG_STRLEN`) and fingerprints the work tree before entry runs when a fingerprinter is configured. A fingerprint failure fails the task rather than skipping the check. `CompleteText` uses the `noTools` path instead: it skips fingerprints and adds tool-disabling flags where supported (`internal/generate/executor.go:652-658`, `internal/generate/executor.go:678-727`, `internal/generate/executor.go:731-786`). The invocation substitutes `{dir}`/`{out}`/`{prompt}`. For `omp` with `omp-json` output and no explicit system-prompt flag, it passes static prefixes via `--append-system-prompt` and adds a read-line and compaction overlay for entry runs if the overlay file can be written (`internal/generate/executor.go:572-625`, `internal/generate/executor.go:731-809`). It starts the child in its own process group with the configured timeout (unset means no per-task timeout; callers cancel via ctx) and parses stdout through `newAgentStreamParser` for `codex-json`/`omp-json` usage or caps plain stdout at 8 MiB (`internal/generate/executor.go:810-836`, `internal/generate/executor.go:876-910`, `internal/generate/executor.go:1048-1061`). For fingerprinted runs it rechecks the tree even after timeout/cancellation and fails with `agent_tree_modified` on any change; `{out}` files are read back through `fsx` (symlink-safe) (`internal/generate/executor.go:940-993`). Credential isolation: the inherited environment excludes `RWIKI_LLM_*`/`REPOWIKI_LLM_*` variables and profile `api_key_env` names passed via `StripEnv`; explicit profile environment entries are applied separately (`internal/generate/executor.go:487-498`, `internal/generate/executor.go:1003-1046`, `internal/cli/commands_generate.go:374-390`).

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

Per ADR-0009 §5: direct-API metering is `exact`/`estimated` (pre-reserved, conservatively settled); agent CLIs report `observed` usage parsed from their JSONL via `meter.AddObservedTurnsWithScope`, or `unmeasured` when the CLI emits no usage (`internal/generate/executor.go:911-917`). RepoWiki cannot halt an external CLI mid-turn, so a positive budget is never claimed as enforced for them (`docs/adr/0009-unified-executor-profiles.md:76-82`).

## Pitfalls

- Unsupported overrides (`--reasoning-effort` on claude/opencode, CLI profiles on agy, any of these overrides on cursor/custom commands) are hard errors by design; do not "fix" by silently dropping flags (`internal/generate/executor.go:337-360`, `internal/generate/executor.go:404-458`).
- `{prompt}` argv is visible in `ps` to local users; prefer stdin-based commands and keep prompts under `maxArgvPrompt` (`internal/generate/executor.go:715-717`, `internal/generate/executor.go:798-829`).
- Fingerprint failures must fail the task, not be skipped, including after timeout or cancellation (`internal/generate/executor.go:940-953`).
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

The tests cover Codex and OMP profile expansion, agy flag placement and unsupported override rejection, and end-to-end generation through the Responses protocol (`internal/generate/executor_profiles_test.go:38-91`, `internal/generate/executor_profiles_test.go:297-350`, `internal/generate/executor_profiles_test.go:191-259`).
