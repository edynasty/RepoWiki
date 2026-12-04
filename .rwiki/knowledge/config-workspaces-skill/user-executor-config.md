---
schema: 1
id: config-workspaces-skill/user-executor-config
kind: interface
title: User Config, Executor Profiles & Budgets
summary: 'Per-user RepoWiki configuration at <UserConfigDir>/rwiki/config.yaml: named executor profiles (Direct API and Agent CLI), default executor, budgets and cache pricing. Read it before changing how RepoWiki picks or resolves an executor, reads API keys from environment, or enforces per-run limits.'
tags:
  - userconfig
  - executor
  - profile
  - budget
  - pricing
  - api
  - agent-cli
  - validation
scope:
  - /internal/userconfig/
sources:
  - path: internal/userconfig/userconfig.go
    lines: 33-58
    hash: f481abec0e2608f0
    anchor: dc87279372222b4e
  - path: internal/userconfig/userconfig.go
    lines: 91-120
    hash: f481abec0e2608f0
    anchor: aec034f804de6be4
  - path: internal/userconfig/userconfig.go
    lines: 1-6
    hash: f481abec0e2608f0
    anchor: ee86d61753f4b210
  - path: internal/userconfig/userconfig.go
    lines: 182-197
    hash: f481abec0e2608f0
    anchor: 6032966fc483e7da
  - path: internal/userconfig/userconfig.go
    lines: 199-242
    hash: f481abec0e2608f0
    anchor: 3ed5738711025bb4
  - path: internal/userconfig/userconfig.go
    lines: 244-270
    hash: f481abec0e2608f0
    anchor: 6477949dab16f0ec
  - path: internal/userconfig/userconfig.go
    lines: 60-88
    hash: f481abec0e2608f0
    anchor: 5bec69926666fa19
  - path: internal/userconfig/userconfig.go
    lines: 33-37
    hash: f481abec0e2608f0
    anchor: 63ac50d5c8e31346
  - path: internal/userconfig/userconfig.go
    lines: 122-129
    hash: f481abec0e2608f0
    anchor: 897101e065dfa557
  - path: internal/userconfig/userconfig.go
    lines: 494-579
    hash: f481abec0e2608f0
    anchor: 3761d698481c5ef1
  - path: internal/userconfig/userconfig.go
    lines: 50-57
    hash: f481abec0e2608f0
    anchor: acb5e5b00cd5cace
  - path: internal/userconfig/userconfig.go
    lines: 581-595
    hash: f481abec0e2608f0
    anchor: b5fb829145823f0a
  - path: internal/userconfig/userconfig.go
    lines: 448-464
    hash: f481abec0e2608f0
    anchor: 1179b6d6199967ea
  - path: internal/userconfig/userconfig.go
    lines: 39-48
    hash: f481abec0e2608f0
    anchor: d481fbbb2f2fb6a1
  - path: internal/userconfig/userconfig.go
    lines: 63-67
    hash: f481abec0e2608f0
    anchor: a8ccdf7cdcc96320
  - path: internal/userconfig/userconfig.go
    lines: 413-423
    hash: f481abec0e2608f0
    anchor: 3d3fb8d81e584158
  - path: internal/userconfig/userconfig.go
    lines: 430-440
    hash: f481abec0e2608f0
    anchor: 1ea0083086fbddda
  - path: internal/userconfig/userconfig.go
    lines: 597-615
    hash: f481abec0e2608f0
    anchor: 8b1ddaf86f6e385e
  - path: internal/userconfig/userconfig_test.go
    lines: 81-85
    hash: 794e95cd4b1ddee7
    anchor: 9ac0a69a2a440d18
  - path: internal/userconfig/userconfig.go
    lines: 627-652
    hash: f481abec0e2608f0
    anchor: 00da8f367ded45ce
  - path: internal/userconfig/userconfig_test.go
    lines: 86-94
    hash: 794e95cd4b1ddee7
    anchor: 29ae84b2ffe26c7e
  - path: internal/userconfig/userconfig.go
    lines: 377-389
    hash: f481abec0e2608f0
    anchor: 1209d80c0e255682
  - path: internal/userconfig/userconfig.go
    lines: 654-720
    hash: f481abec0e2608f0
    anchor: d86834e6c7fc7c31
  - path: internal/userconfig/userconfig.go
    lines: 328-391
    hash: f481abec0e2608f0
    anchor: a8a61f80651123da
  - path: internal/userconfig/userconfig_test.go
    lines: 132-155
    hash: 794e95cd4b1ddee7
    anchor: 6240af70fc51c0c5
  - path: internal/userconfig/cache_pricing_test.go
    lines: 71-90
    hash: 4ba6b797bb8f9fef
    anchor: 29864a2c45aa307b
  - path: internal/userconfig/cache_pricing_test.go
    lines: 92-102
    hash: 4ba6b797bb8f9fef
    anchor: 54654b7f9e5427b8
  - path: internal/userconfig/userconfig_test.go
    lines: 97-130
    hash: 794e95cd4b1ddee7
    anchor: db2aba9af8684887
  - path: internal/userconfig/cache_pricing_test.go
    lines: 83-90
    hash: 4ba6b797bb8f9fef
    anchor: 4eaf9de3fd6a07a2
  - path: internal/userconfig/userconfig.go
    lines: 550-577
    hash: f481abec0e2608f0
    anchor: 62684e12be230a2b
related:
  - modules/llm
  - modules/observe
  - modules/engine
  - modules/generate
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:51:24Z"
scope_state:
  files: 3
  hash: e1115e4bb8b74c11
---

## Responsibility

`internal/userconfig` loads the per-user configuration that decides where
source code is sent and what may spend money, so it deliberately never comes
from a repository — a project may only narrow what RepoWiki reads
(`internal/userconfig/userconfig.go:1-6`). The package exposes one config
type, executor resolution, budget combination, and strict validation of
executor/cache/pricing settings.

## File location and loading

`Path()` resolves in order: `$RWIKI_CONFIG` (absolute path), then
`$RWIKI_HOME/config.yaml` when set, then the platform user configuration
directory `<UserConfigDir>/rwiki/config.yaml`
(`internal/userconfig/userconfig.go:182-197`). `Load()` treats a missing file
as defaults (`Config{Version: 1}`), decodes strictly with
`KnownFields(true)`, rejects multi-document YAML, then applies env overrides
(`RWIKI_LLM_BASE_URL`, `RWIKI_LLM_MODEL`, `RWIKI_LLM_PROTOCOL`,
`RWIKI_LLM_REASONING_EFFORT`, `RWIKI_EXECUTOR`) and runs
`(*Config).Validate` (`internal/userconfig/userconfig.go:199-242`). YAML
decoder errors are sanitized so raw scalar values (potentially secrets) never
reach the message — `configYAMLError` keeps only line numbers and unknown
field names (`internal/userconfig/userconfig.go:244-270`).

## Types

`Config` (`internal/userconfig/userconfig.go:60-88`) holds `version` (must be
1), `default_executor`, the `executors` profile map, a global `budget`,
`concurrency` (default 2), `pricing` (reference rates keyed by exact observed
model), and legacy v1 fields `executor` / `model` / `agents`.

`ExecutorProfile` (`internal/userconfig/userconfig.go:91-120`) has two
valid types:

- **`api`** (const `ExecutorAPI`): `protocol` (`openai-chat` default or
  `openai-responses`, constants at
  `internal/userconfig/userconfig.go:33-37`, decoupled from model vendors),
  `base_url`, `model`, `api_key_env` (name of an env var — the key is never
  stored in a file), plus `headers`, `context_tokens`, `max_output_tokens`,
  `temperature`, `reasoning_effort`, `max_steps`, `final_tool_choice`.
- **`agent`** (const `ExecutorAgent`): an external Agent CLI, either a
  `preset` (`codex`, `omp`, `claude`, `opencode`, `agy`, `cursor`) with
  optional `model`/`reasoning_effort` overrides, or a custom `command` with
  `env`; agent CLIs reuse their own login/auth, so agent profiles must not
  set `base_url`, `api_key_env`, `protocol`, `headers`, or
  `final_tool_choice`.

Shared fields: `timeout_seconds`, `max_read_lines`, `max_tool_bytes`,
`budget`, `cache` (`CacheConfig` at
`internal/userconfig/userconfig.go:122-129`: `enabled` is `auto`/`on`/`off`,
plus `key`, `retention`, `account` — the latter three only valid on API
profiles). `billing_mode: subscription` is accepted only on agent profiles.

## Executor resolution

`(*Config).ResolveExecutor`
(`internal/userconfig/userconfig.go:494-579`) turns a `--executor` choice
(or `EffectiveDefault`, itself `default_executor` falling back to legacy
`executor`) into a `ResolvedExecutor` whose `Source` is one of
`profile`, `recommended`, `agent-native`, or `legacy`
(`internal/userconfig/userconfig.go:50-57`). Precedence:

1. A named `executors:` profile always wins; API profiles get `RWIKI_LLM_*`
   env overrides via `applyEnvToAPIProfile`
   (`internal/userconfig/userconfig.go:581-595`), agent profiles do not, so
   Direct API settings cannot leak into external CLIs.
2. Shorthand `"model"` resolves the legacy `model:` block
   (`LegacyModelProfile`, `internal/userconfig/userconfig.go:448-464`) with
   `SourceLegacy`/`FromLegacy`.
3. Shorthand `"agent:<name>"` resolves a named agent profile, a legacy
   `agents.<name>` command, else a built-in preset that inherits the CLI's
   native model/reasoning (`SourceAgentNative`).
4. Shorthand `"codex"` with no user-defined profile resolves to the
   recommended low-cost Codex default: `gpt-6-luna`, `medium` reasoning
   effort, `TimeoutSeconds` 0 — no timeout override is imposed, the CLI's
   native timeout behavior applies (constants
   `RecommendedCodexModel`/`RecommendedCodexReasoningEffort`/
   `RecommendedCodexTimeoutSeconds` at
   `internal/userconfig/userconfig.go:39-48`, `SourceRecommended`).

An unknown name is an error; an empty default returns
`(zero, false, nil)`. `DefaultExecutor` being empty is meaningful:
interactive Skill sessions need no executor, while unattended `generate`/
`update` commands require `--executor`
(`internal/userconfig/userconfig.go:63-67`).

```mermaid
flowchart LR
  CLI["--executor / default_executor"] --> R["ResolveExecutor"]
  R --> P["named executors profile (SourceProfile)"]
  R --> M["legacy 'model' block (SourceLegacy)"]
  R --> A["'agent:<preset>' native (SourceAgentNative)"]
  R --> C["'codex' recommended: gpt-6-luna/medium, no timeout override (SourceRecommended)"]
  P --> ENV["RWIKI_LLM_* overrides (api only)"]
  ENV --> OUT["ResolvedExecutor"]
  M --> OUT
  A --> OUT
  C --> OUT
```

## Keys, budgets, pricing

API keys resolve as `RWIKI_LLM_API_KEY` first, then the profile's
`api_key_env` (`ExecutorProfile.APIKey`,
`internal/userconfig/userconfig.go:413-423`; legacy equivalent at
`internal/userconfig/userconfig.go:430-440`). `AllAPIKeyEnvs`
(`internal/userconfig/userconfig.go:597-615`) collects every referenced
key-env name so spawned agent subprocesses can strip them all
(`internal/userconfig/userconfig_test.go:81-85`).

`ResolveBudget` (`internal/userconfig/userconfig.go:627-652`) combines flag,
executor-level, global, and built-in budgets field by field with precedence
flag > executor > global > default; a negative value means unlimited
(returned as 0), zero inherits. The test pins the behavior: executor
`max_requests: 80` beats global 200 while global `max_tokens: 2000000`
fills the unset executor field, and a flag `-1` yields 0
(`internal/userconfig/userconfig_test.go:86-94`). `pricing` entries are
validated as non-negative, non-NaN/Inf rates and `cache_write_mode` as
`replacement` or `surcharge` (`internal/userconfig/userconfig.go:377-389`).
The `Example` config constant written by `rwiki config init` shows the
intended shape (`internal/userconfig/userconfig.go:654-720`).

## Validation behavior (test-pinned)

`(*Config).Validate` rejects, loudly: wrong `version`; empty
`agents.<n>.command`; profile names that are empty, `"model"`, or start with
`agent:`; type mismatches; `type: api` setting `preset`/`profile`/`command`;
`type: agent` missing both `preset` and `command` or setting API-only
fields; unknown protocols; malformed `base_url` (must be HTTP(S), no
credentials, query, or fragment); and bad `cache.enabled` values
(`internal/userconfig/userconfig.go:328-391`, `283-304`, `306-326`).

- Invalid type, protocol `grpc`, agent with `api_key_env`, agent without
  `preset`/`command`, api with `command`, and the reserved name `model` all
  fail `Load` (`internal/userconfig/userconfig_test.go:132-155`).
- Agent profiles reject API-only cache `key`/`retention` ("only valid for
  Direct API"), and ineffective gateway cache flags must not be silently
  accepted (`internal/userconfig/cache_pricing_test.go:71-90`).
- A negative price fails `Load` with "negative price"
  (`internal/userconfig/cache_pricing_test.go:92-102`).
- Legacy configs keep working: `executor: model` + `model:` +
  `agents.custom` resolves with `FromLegacy`
  (`internal/userconfig/userconfig_test.go:97-130`).

## Pitfalls

- Agent profiles deliberately ignore `RWIKI_LLM_*` overrides; do not add
  env inheritance to them.
- `cache.key`/`retention`/`account` on an agent profile is a config error,
  not a no-op — validation was chosen over silent ignoring
  (`internal/userconfig/cache_pricing_test.go:83-90`).
- The recommended `codex` defaults only apply when the user has defined no
  `executors.codex` and no legacy `agents.codex`
  (`internal/userconfig/userconfig.go:550-577`).
