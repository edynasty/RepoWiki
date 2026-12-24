---
schema: 1
id: generation-and-runtime/executor-config-and-budgets
kind: interface
title: Executor Configuration and Budgets
summary: 'Contract for RepoWiki''s per-user YAML configuration in internal/userconfig: path resolution, strict single-document validation with secret-scrubbed YAML errors, named Direct API and Agent CLI profiles, legacy compatibility, RWIKI_LLM_* isolation, layered budget resolution, credential env collection, and exact-model reference pricing validation. Read before changing executor selection, env overrides, budget limits, or pricing config.'
tags:
  - userconfig
  - executors
  - budgets
  - pricing
  - env-isolation
  - validation
scope:
  - /internal/userconfig/
sources:
  - path: internal/userconfig/userconfig.go
    lines: 1-58
    hash: 915ecee1b909c02c
    anchor: 6028b4b3724f83b4
  - path: internal/userconfig/userconfig.go
    lines: 659-725
    hash: 915ecee1b909c02c
    anchor: d86834e6c7fc7c31
  - path: internal/userconfig/userconfig.go
    lines: 174-202
    hash: 915ecee1b909c02c
    anchor: e0eeec276de76c9a
  - path: internal/userconfig/userconfig.go
    lines: 204-247
    hash: 915ecee1b909c02c
    anchor: 3ed5738711025bb4
  - path: internal/userconfig/userconfig.go
    lines: 174-185
    hash: 915ecee1b909c02c
    anchor: 24b790bde03e39c9
  - path: internal/userconfig/userconfig.go
    lines: 402-469
    hash: 915ecee1b909c02c
    anchor: 6bcb2b1b1a5e6874
  - path: internal/userconfig/userconfig.go
    lines: 249-275
    hash: 915ecee1b909c02c
    anchor: 6477949dab16f0ec
  - path: internal/userconfig/userconfig.go
    lines: 60-88
    hash: 915ecee1b909c02c
    anchor: 5bec69926666fa19
  - path: internal/userconfig/userconfig.go
    lines: 122-172
    hash: 915ecee1b909c02c
    anchor: 6f884e191f83efe0
  - path: internal/userconfig/userconfig.go
    lines: 154-165
    hash: 915ecee1b909c02c
    anchor: 4f2152506692edff
  - path: internal/userconfig/userconfig.go
    lines: 91-120
    hash: 915ecee1b909c02c
    anchor: aec034f804de6be4
  - path: internal/userconfig/userconfig.go
    lines: 333-396
    hash: 915ecee1b909c02c
    anchor: a8a61f80651123da
  - path: internal/userconfig/userconfig.go
    lines: 277-331
    hash: 915ecee1b909c02c
    anchor: d502cf0909365312
  - path: internal/llm/client.go
    lines: 332-377
    hash: 434ede4d1c4334eb
    anchor: f240a008c8ed7481
  - path: internal/generate/executor.go
    lines: 105-154
    hash: eb4a903ff90b91c6
    anchor: 368dcfdcf12870f1
  - path: internal/generate/executor.go
    lines: 353-391
    hash: eb4a903ff90b91c6
    anchor: 885c3d066ed21b46
  - path: internal/userconfig/userconfig.go
    lines: 471-513
    hash: 915ecee1b909c02c
    anchor: 832f280b1e4e52a2
  - path: internal/userconfig/userconfig.go
    lines: 514-584
    hash: 915ecee1b909c02c
    anchor: fca6600893cde458
  - path: internal/userconfig/userconfig.go
    lines: 586-620
    hash: 915ecee1b909c02c
    anchor: feb849caff66bc6f
  - path: internal/generate/executor.go
    lines: 1099-1138
    hash: eb4a903ff90b91c6
    anchor: 82b28b53852a8be2
  - path: internal/userconfig/userconfig.go
    lines: 632-657
    hash: 915ecee1b909c02c
    anchor: 00da8f367ded45ce
  - path: internal/observe/pricing.go
    lines: 15-33
    hash: 1253f40104fe402c
    anchor: afb0e029d7771473
  - path: internal/observe/pricing.go
    lines: 70-121
    hash: 1253f40104fe402c
    anchor: 5f928c4e042c0894
related:
  - generation-and-runtime
  - generation-and-runtime/generation-orchestration
  - generation-and-runtime/llm-client-and-metering
  - generation-and-runtime/observability-and-run-logs
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:12:01Z"
scope_state:
  files: 3
  hash: e1115e4bb8b74c11
---

## Trust Boundary and File Loading

`internal/userconfig` owns per-user settings that decide where source code is sent, which agent CLI executes, and what may spend money (`internal/userconfig/userconfig.go:1-58`). Repositories never supply these settings; a project can only narrow what RepoWiki reads (`internal/userconfig/userconfig.go:659-725`).

`Path` selects the first matching location (`internal/userconfig/userconfig.go:174-202`):
1. `$RWIKI_CONFIG` (returned via `filepath.Abs`).
2. `$RWIKI_HOME/config.yaml` (returned via `filepath.Abs`).
3. `<os.UserConfigDir()>/rwiki/config.yaml`.

`Load` starts from `Config{Version: 1}` when the file does not exist (`fs.ErrNotExist`), otherwise reads and decodes exactly one YAML document with `dec.KnownFields(true)` (`internal/userconfig/userconfig.go:204-247`). A second document causes an explicit error. All `RWIKI_*` environment overrides (`EnvHome`, `EnvConfig`, `EnvBaseURL`, `EnvModel`, `EnvAPIKey`, `EnvProtocol`, `EnvReasoningEffort`, `EnvExecutor`) avoid colliding with unrelated `REPOWIKI_*` variables (`internal/userconfig/userconfig.go:174-185`). After decoding, `Load` writes `RWIKI_LLM_BASE_URL`, `RWIKI_LLM_MODEL`, `RWIKI_LLM_PROTOCOL`, and `RWIKI_LLM_REASONING_EFFORT` onto `cfg.Model` (legacy block) and writes `RWIKI_EXECUTOR` onto both `cfg.DefaultExecutor` and `cfg.Executor`, then calls `cfg.Validate(path)`. `RWIKI_LLM_API_KEY` is never stored in `Config`; `ExecutorProfile.APIKey` and `Config.APIKey` read it directly from the environment ahead of `api_key_env` (`internal/userconfig/userconfig.go:402-469`).

Decode failures pass through `configYAMLError` (`internal/userconfig/userconfig.go:249-275`), which inspects `*yaml.TypeError` and emits only `line <n>: unknown field <name>` (when `<name>` contains only letters, digits, `_`, or `-`) or `line <n>: incompatible value or duplicate field`, falling back to `<path>: invalid YAML configuration`. Raw scalar values are never echoed, preventing accidental secret leakage in error output.

```mermaid
flowchart LR
  Path["Path (RWIKI_CONFIG / RWIKI_HOME / UserConfigDir)"] --> Load["Load (KnownFields, single doc, configYAMLError)"]
  Load --> Validate["Config.Validate (api / agent / pricing)"]
  Validate --> Resolve["ResolveExecutor"]
  Resolve -->|"type: api"| APIEnv["applyEnvToAPIProfile (RWIKI_LLM_*)"]
  APIEnv --> ModelExec["generate.NewModelExecutorFromProfile"]
  Resolve -->|"type: agent"| AgentSpec["generate.BuildAgentSpecE"]
  AgentSpec --> AgentEnv["AgentExecutor.environment (strip RWIKI_LLM_*, REPOWIKI_LLM_*, AllAPIKeyEnvs)"]
  Validate --> Budget["ResolveBudget (flag > executor > global > default)"]
  Validate --> Price["observe.LookupPrice / EstimateCost"]
```

## Config Schema and Profile Validation

`Config` holds `version` (must be `1`), `default_executor`, `executors` (named `ExecutorProfile` map), global `budget`, `concurrency`, `pricing` (`map[string]observe.PriceEntry`), and legacy v1 fields `executor`, `model`, and `agents` (`internal/userconfig/userconfig.go:60-88`, `internal/userconfig/userconfig.go:122-172`). The `Agent` struct also declares two `yaml:"-"` fields not populated from the config file: `ResumeAGYRepairs bool`, described as a capability of the built-in stream-json preset only, and `OMPCacheMode string` (auto/on/off for the built-in OMP preset; a custom command may emit the same JSONL but owns its own tools and routing) (`internal/userconfig/userconfig.go:154-165`).

`ExecutorProfile` defines two mutually exclusive profile types (`internal/userconfig/userconfig.go:91-120`, `internal/userconfig/userconfig.go:333-396`):

- **Direct API (`type: api`)**: supports `protocol` (`openai-chat` default via `EffectiveProtocol`, or `openai-responses`), `base_url` (HTTP/HTTPS with hostname and no userinfo, query, or fragment), `model`, `api_key_env` (no `=`, NUL, CR/LF, space, or tab), `headers`, `context_tokens`, `max_output_tokens`, `temperature`, `reasoning_effort`, `max_steps`, `final_tool_choice`, and `cache` (`CacheConfig`). Must not set `preset`, `profile`, or `command`. Validation invokes `llm.ValidateCacheConfig` (`internal/userconfig/userconfig.go:277-331`) against `llm.Config` and `llm.CacheConfig` (`internal/llm/client.go:332-377`). Note `cache.account` is not passed to `llm.ValidateCacheConfig`; `generate.NewModelExecutorFromProfile` folds `profileName`, `api_key_env`, and `cache.account` into `CacheIdentity` while defaulting `context_tokens` to `64000`, `max_output_tokens` to `8192`, `max_steps` to `12`, and scaling `max_tool_bytes` into `MaxToolOutput` / `2 * MaxTurnToolOutput` (`internal/generate/executor.go:105-154`).
- **Agent CLI (`type: agent`)**: requires `preset` or `command` (with non-blank `command[0]` when set), and supports `profile`, `model`, `reasoning_effort`, `env`, and `billing_mode: subscription` (the only accepted value, rejected on API profiles). Must not set `base_url`, `api_key_env`, `protocol`, `headers`, or `final_tool_choice`. `CacheConfig.Validate(false)` still permits `cache.enabled` (`""`, `"auto"`, `"on"`, `"off"`, case-insensitive) on agent profiles, while forbidding `cache.key`, `cache.retention`, and `cache.account` (`internal/userconfig/userconfig.go:277-331`).

Shared rules in `Config.Validate` (`internal/userconfig/userconfig.go:333-396`):
- Profile names cannot be blank, `"model"`, or start with `"agent:"`.
- `ValidateModelOptions` rejects leading `-`, whitespace, or control characters in `model`, `reasoning_effort`, and `profile`; `CacheConfig.Validate` applies the same token syntax check to `cache.key`, `cache.retention`, and `cache.account`.
- Legacy `model` is checked via `LegacyModelProfile().validateAPI()` (which omits `final_tool_choice` and shared limits absent from `Model`), and each legacy `agents.<name>` must have a non-blank `command[0]` (`internal/userconfig/userconfig.go:333-396`, `internal/userconfig/userconfig.go:402-469`).
- `Config.Validate` does not constrain `default_executor`, `concurrency`, `budget`, `temperature`, or preset names; `generate.BuildAgentSpecE` rejects unknown presets and unsupported overrides at execution time (`internal/generate/executor.go:353-391`).

## Executor Resolution and Environment Isolation

`ResolveExecutor` resolves `choice` (or `EffectiveDefault`, which prefers `default_executor` over legacy `executor`) into a `ResolvedExecutor{Name, Profile, Source, FromLegacy}` (`internal/userconfig/userconfig.go:471-513`), returning `(zero, false, nil)` when unset and an error on unknown names (`internal/userconfig/userconfig.go:514-584`):

| Order | Match | Result `Source` | `FromLegacy` | `RWIKI_LLM_*` applied? |
|---|---|---|---|---|
| 1 | `executors[choice]` | `SourceProfile` (`"profile"`) | `false` | Only if `type: api` |
| 2 | `choice == "model"` | `SourceLegacy` (`"legacy"`) if `ModelConfigured()` or fallback unset; `SourceProfile` if falling back to an API `default_executor` | `true` (or `false` on named fallback) | Yes (via `Load` or `applyEnvToAPIProfile`) |
| 3 | `agent:<name>` | `SourceProfile` (`executors[name]` with `type: agent`), else `SourceLegacy` (`agents[name]`), else `SourceAgentNative` (`"agent-native"`, bare preset) | `false` / `true` / `true` | No |
| 4 | `choice == "codex"` | `SourceLegacy` if `agents["codex"]` exists; else `SourceRecommended` (`"recommended"`: `gpt-6-luna`, `medium`, timeout `0`) | `true` / `false` | No |

Note the subtle difference between the built-in unconfigured `codex` shorthand (`RecommendedCodexTimeoutSeconds = 0`, no per-task timeout) and the commented `Example` written by `rwiki config init` (`timeout_seconds: 300`) (`internal/userconfig/userconfig.go:1-58`, `internal/userconfig/userconfig.go:659-725`).

`applyEnvToAPIProfile` injects `RWIKI_LLM_BASE_URL`, `RWIKI_LLM_MODEL`, `RWIKI_LLM_PROTOCOL`, and `RWIKI_LLM_REASONING_EFFORT` exclusively into Direct API profiles (`internal/userconfig/userconfig.go:586-620`). For subprocess isolation, `AllAPIKeyEnvs` returns a sorted, deduplicated list of every `api_key_env` referenced by legacy `model` or any `executors` profile (`internal/userconfig/userconfig.go:586-620`). `AgentExecutor.environment` drops every `RWIKI_LLM_*` and `REPOWIKI_LLM_*` variable from `os.Environ()` along with `StripEnv`, sets isolation defaults (`RWIKI_AGENT=1`, `OPENVIKING_MEMORY_ENABLED=false`, `OPENVIKING_BYPASS_SESSION=1`), and then applies profile `Spec.Env` entries on top so explicit overrides win (`internal/generate/executor.go:1099-1138`).

## Budgets and Reference Pricing

`ResolveBudget(flag, execBudget, globalBudget, defaults)` resolves `MaxRequests` and `MaxTokens` independently with precedence `flag > executor > global > default` (`internal/userconfig/userconfig.go:632-657`). At each level, `0` inherits from the next lower level and any negative value (conventionally `-1`) selects unlimited, returned as `0`. For external Agent CLIs, `max_requests` bounds invocations while token usage is post-hoc observed or unmeasured (`internal/userconfig/userconfig.go:659-725`).

`Config.Pricing` maps an exact observed model string to `observe.PriceEntry` (`internal/userconfig/userconfig.go:60-88`, `internal/observe/pricing.go:15-33`). `Config.Validate` rejects blank keys, non-finite (`NaN`/`Inf`) or negative rates across all five rate fields (`uncached_input_per_m`, `cached_input_per_m`, `cache_write_per_m`, `output_per_m`, `reasoning_per_m`), and any `cache_write_mode` other than `""`, `"replacement"` (`observe.WriteReplacement`), or `"surcharge"` (`observe.WriteSurcharge`) (`internal/userconfig/userconfig.go:333-396`).

Metadata completeness is enforced at lookup/estimation time rather than config load: `observe.LookupPrice` requires a non-empty exact match on `route`, `provider`, `currency`, `price_source`, and `effective_date`, and `observe.EstimateCost` returns `CostUnmeasured` if `cache_write > 0` without a `cache_write_mode`, if cache-write reporting is absent when a mode is configured, or if `replacement` writes exceed uncached input (`internal/observe/pricing.go:70-121`). Under `replacement`, `cacheWrite` is subtracted from `uncached` before multiplying; under `surcharge`, it is billed on top of uncached input.
