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
  - path: internal/generate/executor.go
    lines: 25-48
    hash: eb4a903ff90b91c6
    anchor: 40349793a22991ff
  - path: internal/generate/executor.go
    lines: 50-77
    hash: eb4a903ff90b91c6
    anchor: afec8ac22a7cd618
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 23-47
    hash: 87d85cce9ff0069d
    anchor: 47501ec1b1975a1d
  - path: internal/generate/executor.go
    lines: 322-335
    hash: eb4a903ff90b91c6
    anchor: 3630af6e483f22b6
  - path: internal/generate/executor.go
    lines: 353-422
    hash: eb4a903ff90b91c6
    anchor: dd387dbe1443f7e8
  - path: internal/generate/executor.go
    lines: 423-483
    hash: eb4a903ff90b91c6
    anchor: 8486ecb0c239d7c9
  - path: internal/cli/commands_generate.go
    lines: 413-452
    hash: 884ced665ec308f6
    anchor: d3c991f10eee87e8
  - path: internal/generate/executor.go
    lines: 105-154
    hash: eb4a903ff90b91c6
    anchor: 368dcfdcf12870f1
  - path: internal/generate/executor.go
    lines: 276-317
    hash: eb4a903ff90b91c6
    anchor: b63a12f44c6b0975
  - path: internal/generate/executor.go
    lines: 353-483
    hash: eb4a903ff90b91c6
    anchor: d34faef83701a801
  - path: internal/generate/executor.go
    lines: 218-273
    hash: eb4a903ff90b91c6
    anchor: 502e489b4ed127ea
  - path: internal/generate/executor.go
    lines: 200-215
    hash: eb4a903ff90b91c6
    anchor: b9e170879c685d90
  - path: internal/generate/executor.go
    lines: 485-512
    hash: eb4a903ff90b91c6
    anchor: ae8cf48325ba4c58
  - path: internal/generate/executor.go
    lines: 587-662
    hash: eb4a903ff90b91c6
    anchor: ff54a7dcc94ad22e
  - path: internal/generate/executor.go
    lines: 701-717
    hash: eb4a903ff90b91c6
    anchor: 26ecf852327accac
  - path: internal/generate/executor.go
    lines: 749-786
    hash: eb4a903ff90b91c6
    anchor: 95a1a4291ef4003f
  - path: internal/generate/executor.go
    lines: 719-738
    hash: eb4a903ff90b91c6
    anchor: ba87cce50f5f628d
  - path: internal/generate/executor.go
    lines: 787-852
    hash: eb4a903ff90b91c6
    anchor: f8548599882ae883
  - path: internal/generate/executor.go
    lines: 633-662
    hash: eb4a903ff90b91c6
    anchor: 13cebc6edde00b3d
  - path: internal/generate/executor.go
    lines: 664-699
    hash: eb4a903ff90b91c6
    anchor: f1e8a60043503105
  - path: internal/generate/executor.go
    lines: 927-973
    hash: eb4a903ff90b91c6
    anchor: 9fd31ac83a70a8ce
  - path: internal/generate/executor.go
    lines: 858-884
    hash: eb4a903ff90b91c6
    anchor: b64de267990ae3df
  - path: internal/generate/executor.go
    lines: 1071-1086
    hash: eb4a903ff90b91c6
    anchor: 22f717491a8cd7b8
  - path: internal/generate/executor.go
    lines: 1140-1153
    hash: eb4a903ff90b91c6
    anchor: 2dbe7adfa704795d
  - path: internal/generate/executor.go
    lines: 996-1068
    hash: eb4a903ff90b91c6
    anchor: 4027346d8fc6383b
  - path: internal/generate/executor.go
    lines: 1095-1138
    hash: eb4a903ff90b91c6
    anchor: 80d7c5f968ffa303
  - path: internal/generate/executor.go
    lines: 580-585
    hash: eb4a903ff90b91c6
    anchor: 792dddb921973dd6
  - path: internal/generate/agent_output.go
    lines: 632-674
    hash: b01cabb04a2f16ea
    anchor: dc79c0e902892e11
  - path: internal/generate/agent_output.go
    lines: 720-727
    hash: b01cabb04a2f16ea
    anchor: e8859aba3f6cc080
  - path: internal/generate/run.go
    lines: 1235-1248
    hash: 9aeeaf8793b8d219
    anchor: d996519a73ac6954
  - path: docs/AGENT_INTEGRATION.md
    lines: 11-15
    hash: b9f12cd4706c2894
    anchor: 12ab1b4313e35f54
  - path: internal/llm/client.go
    lines: 828-881
    hash: 434ede4d1c4334eb
    anchor: 763e3d8421cc083f
  - path: internal/llm/client.go
    lines: 828-874
    hash: 434ede4d1c4334eb
    anchor: aea3566b86d95322
  - path: internal/llm/responses.go
    lines: 8-90
    hash: bffe388a2bb244a5
    anchor: 4fe0bb4bc48b5f38
  - path: internal/llm/client.go
    lines: 35-94
    hash: 434ede4d1c4334eb
    anchor: 54cf7b7c91c6efde
  - path: internal/llm/client.go
    lines: 296-330
    hash: 434ede4d1c4334eb
    anchor: 11fa3c6beb7cdb64
  - path: internal/llm/client.go
    lines: 602-729
    hash: 434ede4d1c4334eb
    anchor: d44db1a982797563
  - path: internal/llm/responses.go
    lines: 92-185
    hash: bffe388a2bb244a5
    anchor: cbbd33a0511e9ef5
  - path: internal/generate/executor.go
    lines: 967-973
    hash: eb4a903ff90b91c6
    anchor: 6143c7d360850340
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 76-82
    hash: 87d85cce9ff0069d
    anchor: 4f6e86b4b08ed417
  - path: internal/cli/commands_generate.go
    lines: 26-30
    hash: 884ced665ec308f6
    anchor: 2cdb0a38109aaa96
  - path: internal/cli/commands_generate.go
    lines: 330-346
    hash: 884ced665ec308f6
    anchor: a71f41cb7263614c
  - path: internal/generate/executor_profiles_test.go
    lines: 39-92
    hash: 8a782a684c5d636f
    anchor: 73976b386c69ff58
  - path: internal/generate/executor_profiles_test.go
    lines: 298-358
    hash: 8a782a684c5d636f
    anchor: 396051726c3d56f9
  - path: internal/generate/executor_profiles_test.go
    lines: 360-419
    hash: 8a782a684c5d636f
    anchor: 0bd99bb59f5b53b9
  - path: internal/generate/executor_profiles_test.go
    lines: 421-482
    hash: 8a782a684c5d636f
    anchor: 17f6da81c399716a
  - path: internal/generate/executor_profiles_test.go
    lines: 484-515
    hash: 8a782a684c5d636f
    anchor: bfe36b20109b1815
  - path: internal/generate/executor_profiles_test.go
    lines: 192-260
    hash: 8a782a684c5d636f
    anchor: 134bf69c1a1c4914
  - path: internal/generate/agy_repair_test.go
    lines: 80-159
    hash: 246b5f853400db5d
    anchor: 40c23c4865622588
  - path: internal/generate/agy_repair_test.go
    lines: 161-181
    hash: 246b5f853400db5d
    anchor: 210352101a997b92
related:
  - generation-and-runtime/generation-orchestration
  - generation-and-runtime/llm-client-and-metering
  - knowledge-engine/engine-and-retrieval
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T124859Z-b86321
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:52:51Z"
scope_state:
  files: 62
  hash: a3dfc0838adb0fbe
---

## Executor abstraction

The engine plans and validates knowledge but never runs a model itself: ADR-0005 (`docs/adr/0005-executors-decoupled-from-the-engine.md:11-35`) fixes three interchangeable producers — the user's agent (interactive skill, zero RepoWiki model calls), an external agent CLI run headless, and an embedded API executor. Nothing an executor returns is trusted; all entries pass the same validation and atomic publication.

The contract is `Executor` plus `Session` (`internal/generate/executor.go:25-48`): `Name`/`By` (report and authorship), `Begin(req, log) Session`, and `Session.Draft(ctx)` / `Session.Repair(ctx, issues)` returning the entry text, and a corrected draft after a rejection. `Meter()` shares the run-wide `llm.Meter`; `VerifiesReads()` states whether the executor's file reads are observable — true for `ModelExecutor` (every read goes through a hash-logging tool), false for `AgentExecutor` (the agent's own tools are unobservable, so only the work-tree fingerprint applies to entry tasks). Optional capabilities: `MetaProvider` returns `ExecutorMeta` distinguishing requested vs observed model and `profileSource`, `ObserverAware` wires an `observe.Bus`, and `TextCompleter` runs one lightweight non-entry completion for catalog planning (`internal/generate/executor.go:50-77`).

## Profile resolution

Profiles live in per-user config (`executors:` + `default_executor`), never in the repository. ADR-0009 freezes the selection precedence: CLI `--model` / `--reasoning-effort` > `RWIKI_LLM_*` env (api profiles only, never applied to agents) > selected profile > legacy `model:` / global defaults > the built-in recommended codex default (`docs/adr/0009-unified-executor-profiles.md:23-47`). Legacy `executor:`/`agents:` fields remain as fallbacks.

- **Agent side.** `ResolveAgent` checks `cfg.Executors[name]` for `type: agent` (building via `BuildAgentSpec`), then legacy `cfg.Agents`, then the built-in `Presets` map (`internal/generate/executor.go:322-335`). `BuildAgentSpecE` expands a `type: agent` profile onto a preset: codex inserts `-m`/`-c model_reasoning_effort=…`/`-p` before the `-` stdin sentinel; omp appends `--model`/`--thinking`/`--profile` and copies a non-empty `prof.Cache.Enabled` into `OMPCacheMode`; claude/opencode accept only `--model`; agy inserts `--model`/`--effort` before trailing `-p {prompt}` or `{prompt}` or appends them when using stream-json stdin, and rejects CLI profile overrides. Cursor and custom `command` accept none of these overrides. Unsupported overrides are hard errors (CLI exit 2), not silently dropped flags (`internal/generate/executor.go:353-422`, `internal/generate/executor.go:423-483`, `internal/cli/commands_generate.go:413-452`).
- **API side.** `NewModelExecutorFromProfile` turns a `type: api` profile into a `ModelExecutor`: it errors when `base_url`+`model` are unset, resolves `api_key_env`, applies defaults (64k context tokens, 8192 max output, 12 max tool steps), derives `CacheIdentity` from profile name + key env + cache account, and validates cache config (`internal/generate/executor.go:105-154`). The CLI wires both: `internal/cli/commands_generate.go` picks `NewModelExecutorFromProfile` or `BuildAgentSpecE` from the resolved profile.

Built-in presets select read-only, plan, or ask modes where the CLI provides them. Codex runs `codex exec --sandbox read-only --ephemeral … -C {dir} -o {out} -` with JSONL stdout (`codex-json`). The OMP preset runs `omp -p --mode json --no-session --no-tools --no-extensions --no-lsp --no-prewalk --no-rules --no-skills --no-context-files --cwd {dir}` with `omp-json` output and `OMPCacheMode: llm.CacheModeAuto`; its prompt goes on stdin at every size, and the comment notes `--tools` re-enables named tools even under `--no-tools`, so only draft/repair get the `read,grep,glob` allowlist. AGY runs `agy --mode plan --input-format stream-json --output-format stream-json --disable-slash-commands --settings` with `agyReadOnlySettings` (`{"permissions":{"deny":["mcp(*)","command(*)","write_file(*)"]}}`) and `agy-json` output, reading prompts over stdin instead of argv; per the comment, in `agy >= 1.6.3` stream-json mode tools governed by `"ask"` abort the turn immediately when no interactive approver is attached, whereas explicit `"deny"` rules enforce read-only execution and return a recoverable tool error so the model falls back to built-in read-only file/search tools. The agy preset is the only built-in preset setting `ResumeAGYRepairs: true`; `BuildAgentSpecE` carries that flag onto the resolved preset unless the profile's cache setting is `off`. A non-empty `prof.Cache.Enabled` overrides OMP's `OMPCacheMode`; `off` disables OMP shared-prefix caching and agy repair resumption. The other presets are claude, opencode, and cursor (`internal/generate/executor.go:276-317`, `internal/generate/executor.go:353-483`).

## What each executor owns

**ModelExecutor** owns process-less model routing: `Begin` constructs the confined read-only tools bound to the task's `ReadLog`; `modelSession.Draft` builds the static system prefix (via `SystemPromptWithCustom(s.req.CustomPrompt)`), project-context prefix, and task prompt and runs the client's tool loop; `Repair` appends the rejection feedback and re-runs with a reduced `MaxSteps` (`internal/generate/executor.go:218-273`). `CompleteText` issues one tool-free completion reusing the executor's client and cache key (`internal/generate/executor.go:200-215`).

**AgentExecutor** owns process management, launching a separate headless process for each `Draft` and `Repair` (`internal/generate/executor.go:485-512`). For `{prompt}` argv over `maxArgvPrompt` (32 KiB, clear of Linux `MAX_ARG_STRLEN`), `invokeWithOptions` uses `supportsPromptFile` to write `prompt.md` and pass `@<path>` for OMP commands that still contain `{prompt}`, and refuses all other `{prompt}` commands over the limit with `agent_prompt_limit`; it fingerprints the work tree before entry runs when a fingerprinter is configured, failing the task rather than skipping on error (`internal/generate/executor.go:587-662`, `internal/generate/executor.go:701-717`, `internal/generate/executor.go:749-786`). `CompleteText` uses the `noTools` path instead: it skips fingerprints, forwards its `cacheKey` for OMP, and adds tool-disabling flags where supported (`internal/generate/executor.go:719-738`, `internal/generate/executor.go:749-786`, `internal/generate/executor.go:787-852`). The invocation substitutes `{dir}`/`{out}`/`{prompt}`. For `omp` with `omp-json` output and no explicit system-prompt flag, `supportsSystemPromptFile` is true; `invokeWithOptions` writes the static prefix to a temp file and passes `--append-system-prompt`, and entry runs always require the read/compaction `--config` overlay (a write failure fails with `agent_temp_dir`) (`internal/generate/executor.go:587-662`, `internal/generate/executor.go:787-852`). The overlay sets `defaultLimit` from `agentReadLimits(a.MaxReadLines)`, enables read summarization above that target (`minTotalLines: target+1`, `unfoldUntil: 0`) while the comment notes bare reads are for navigation and explicit line selectors still return source text, and configures compaction thresholds from `ContextTokens` (`internal/generate/executor.go:633-662`). For entry runs with a non-empty `OMPCacheMode`, `agentSession.run` appends `ompReadGuidance` to the static prefix and sets the cache key from `req.PromptCacheKey`; when `sharesOMPPrefix()` is true (non-empty and not `off`), `invokeWithOptions` requests the `read,grep,glob` allowlist under `--no-tools` and, when a cache key is present, adds `--prompt-cache-key rwiki-<hex>` derived from SHA-256 of that key plus `Spec.Command` (`internal/generate/executor.go:664-699`, `internal/generate/executor.go:787-852`). The structured stream callback calls `llm.SignalAttemptSettled(ctx)` on `EventAgentTurnCompleted` for OMP shared-prefix runs (`internal/generate/executor.go:927-973`). When `{prompt}` is absent, `agy-json` encodes the prompt as a `{"event":"user","message":{"content":…}}` JSON line on stdin via `encodeAGYStreamInput`, while other stdin commands receive raw prompt text (`internal/generate/executor.go:858-884`, `internal/generate/executor.go:1071-1086`). It starts the child in its own process group with the configured timeout (unset means no per-task timeout; callers cancel via ctx) and parses stdout through `newAgentStreamParser` for `codex-json`/`omp-json`/`agy-json` usage or caps plain stdout at 8 MiB (`internal/generate/executor.go:858-884`, `internal/generate/executor.go:927-973`, `internal/generate/executor.go:1140-1153`). For fingerprinted runs it rechecks the tree even after timeout/cancellation and fails with `agent_tree_modified` on any change; non-zero exits append `parsed.ResultError` (when non-empty) to the `agent_exit` message, zero-exit runs with a non-empty `parsed.ResultError` fail with `agent_session_failed` when `parsed.Text` is blank or an AGY repair conversation is being resumed, a resumed process must confirm the requested conversation or fail `agent_conversation_mismatch`, and `{out}` files are read back through `fsx` (symlink-safe) (`internal/generate/executor.go:996-1068`). Credential isolation: the inherited environment excludes `RWIKI_LLM_*`/`REPOWIKI_LLM_*` variables and profile `api_key_env` names passed via `StripEnv`; explicit profile environment entries are applied separately (`internal/generate/executor.go:485-512`, `internal/generate/executor.go:1095-1138`, `internal/cli/commands_generate.go:413-452`).

AGY repair resumption is opt-in per task: `agentSession` owns a private `agyConversation` (never shared between tasks on the same worker), `Draft` resets it, and when a conversation ID exists `run` sends only `RepairPrompt(issues)` and passes `--conversation <id>` rather than `--continue`; otherwise `Repair` builds a full prompt with the previous reply appended (`internal/generate/executor.go:580-585`, `internal/generate/executor.go:664-699`, `internal/generate/executor.go:787-852`). The parser rejects a mismatched conversation with `agent_conversation_mismatch`, only saves a conversation when `agyCompleted` is set with no extra session IDs, a UUID conversation ID, and known non-partial cache-measured usage, and subtracts prior conversation usage from multi-turn snapshots (marking usage partial when inconsistent); if a repair follows `engine.CodeSourceChanged`, `runTask` clears `agent.agy` and refreshes snapshot hashes (`internal/generate/agent_output.go:632-674`, `internal/generate/agent_output.go:720-727`, `internal/generate/run.go:1235-1248`).

**The engine** owns the rest: task planning, prompts, `Request` contents, repair issues, evidence validation, and publication — executors merely return text. The integration contract (who runs the model, who writes entries, where tokens spend) is mapped in `docs/AGENT_INTEGRATION.md:11-15`.

## Direct-API path in internal/llm

`Client` speaks two protocols per `Config.Protocol`: `openai-chat` (`/chat/completions`) and `openai-responses` (`/responses`), both stateless, sharing one tool loop and retry policy; `body` dispatches and `endpointURL` picks the path suffix (`internal/llm/client.go:828-881`).

Request shaping:
- `chatBody` emits `stream:false`, `tools`/`tool_choice` (default `auto`), `max_tokens`, `temperature`, `reasoning_effort`, plus cache params; `ToolChoice:"none"` with tools is rejected when the endpoint cannot support it (`internal/llm/client.go:828-874`).
- `responsesBody` maps the shared transcript onto the Responses wire: system messages collapse into `instructions`, assistant tool calls become `function_call` items, tool results become `function_call_output`, and `reasoning_effort` becomes `reasoning:{effort}` (`internal/llm/responses.go:8-90`).
- `Message.MarshalJSON` emits `"content": null` for tool-only assistant messages (strict servers) and preserves `reasoning_content` across tool turns; `StaticMessage`/`ProjectContextMessage`/`RepairMessage` mark the prefix-stability boundaries the cache logic uses (`internal/llm/client.go:35-94`). `Request` carries per-call overrides (`MaxTokens`, `ContextTokens`, `ToolChoice`, `PromptCacheKey`, `Scope`) that never enlarge client-level caps (`internal/llm/client.go:296-330`).

Admission and settlement: `Complete` refuses requests whose client-side `EstimateRequestTokens` exceeds `effectiveContextTokens` (a request may tighten, never enlarge, the configured budget), then for every attempt calls `Meter.Dispatch` (reserving prompt + max output) before any HTTP; exhaustion emits `EventBudgetExhausted` and returns `ErrBudget`. On success, `Meter.EndWithScope` settles against reported usage — missing or partial usage charges the reservation — the observed model is recorded for `ExecutorMeta`, and settlement calls `SignalAttemptSettled(ctx)` (`internal/llm/client.go:602-729`).

Transport: `NewClient` clones the default transport with `DisableCompression: true` (so gateways default to `Accept-Encoding: identity`) and never follows redirects, keeping `api-key`-style headers on the original host. `once` adds Bearer auth, caps responses at 32 MiB, transparently decompresses in-cap gzip, and rejects unexpected SSE on the Responses API. Retries use exponential backoff honoring `Retry-After` for 408/409/429/5xx only; `ProtocolError` (malformed JSON, provider error, unsupported tool choice) is non-retryable (`internal/llm/client.go:395-432, 511-543, 883-945`). `parseResponsesPayload` normalizes `output` items into one `Message` with text parts, tool calls, finish reason and `Usage` (`internal/llm/responses.go:92-185`).

## Metering honesty

Per ADR-0009 §5: direct-API metering is `exact`/`estimated` (pre-reserved, conservatively settled); agent CLIs report `observed` usage parsed from their JSONL via `meter.AddObservedTurnsWithScope`, or `unmeasured` when the CLI emits no usage (`internal/generate/executor.go:967-973`). RepoWiki cannot halt an external CLI mid-turn, so a positive budget is never claimed as enforced for them (`docs/adr/0009-unified-executor-profiles.md:76-82`).

Default run budgets differ by executor type (`internal/cli/commands_generate.go:26-30`, `internal/cli/commands_generate.go:330-346`, `internal/cli/commands_generate.go:413-452`): `buildExecutor` passes `resolved.Profile.Type` into `budgetFrom`, which resolves `rf.maxRequests`/`rf.maxTokens`, `execBudget`, `cfg.Budget`, and fallback defaults via `userconfig.ResolveBudget`. Both API and agent runs inherit `defaultMaxRequests` (`300`), while `defaultMaxTokens` (`3,000,000`) applies only to non-agent runs; for `userconfig.ExecutorAgent`, `defTokens` is `0` so no default token cap is imposed unless `max_tokens` is explicitly configured (external CLIs report cumulative multi-turn input tokens).

## Pitfalls

- Unsupported overrides (`--reasoning-effort` on claude/opencode, CLI profiles on agy, any of these overrides on cursor/custom commands) are hard errors by design; do not "fix" by silently dropping flags (`internal/generate/executor.go:353-422`, `internal/generate/executor.go:423-483`).
- `{prompt}` argv is visible in `ps` to local users and limited to `maxArgvPrompt` unless `supportsPromptFile` applies to an OMP command that still contains `{prompt}` (it spills to `@<promptFile>`); the built-in OMP preset omits `{prompt}` and uses stdin, as do `codex` and `agy` stream-json (`internal/generate/executor.go:276-317`, `internal/generate/executor.go:587-662`, `internal/generate/executor.go:749-786`, `internal/generate/executor.go:858-884`).
- Fingerprint failures must fail the task, not be skipped, including after timeout or cancellation (`internal/generate/executor.go:996-1068`).
- Do not replace agy's task-local `--conversation` handshake with `--continue` or a shared conversation: resumption is private to each `agentSession` and must be cleared when source evidence changed (`internal/generate/executor.go:580-585`, `internal/generate/executor.go:664-699`, `internal/generate/executor.go:787-852`, `internal/generate/run.go:1235-1248`).
- Keep OMP's `--prompt-cache-key` input limited to the shared cache key and `Spec.Command` (model, effort, CLI profile), not task text, temp paths, or provider session IDs, or prefix caching loses hits (`internal/generate/executor.go:787-852`).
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

The tests cover Codex and OMP profile expansion, agy stream-json flag placement (including `--settings` with `agyReadOnlySettings`) and unsupported override rejection, `codex-json`/`omp-json`/`agy-json` telemetry and `ResultError` parsing, large-prompt `agy-json` stdin execution over 32 KiB, `agy-json` `agent_session_failed` error surfacing, and end-to-end generation through the Responses protocol (`internal/generate/executor_profiles_test.go:39-92`, `internal/generate/executor_profiles_test.go:298-358`, `internal/generate/executor_profiles_test.go:360-419`, `internal/generate/executor_profiles_test.go:421-482`, `internal/generate/executor_profiles_test.go:484-515`, `internal/generate/executor_profiles_test.go:192-260`). AGY task-local repair resumption (parallel tasks, cache `off`, custom-command fallback, invalid conversation IDs, source-changed reset, conversation mismatch, and resumed usage snapshot reconciliation) is covered in `internal/generate/agy_repair_test.go:80-159` and `internal/generate/agy_repair_test.go:161-181`.
