---
schema: 1
id: modules/userconfig
kind: module
title: internal/userconfig — the per-user configuration (executors, profiles, cache, pricing, budgets)
summary: 'Loads ~/.config/rwiki/config.yaml (or $RWIKI_HOME/config.yaml): named Direct API and Agent CLI executor profiles, default_executor, optional cache and reference pricing config, hierarchical run budgets, concurrency and RWIKI_* environment overrides.'
tags:
  - configuration
  - executors
  - cache
  - pricing
  - budgets
  - environment
scope:
  - internal/userconfig/**
sources:
  - path: internal/userconfig/userconfig.go
    lines: 1-6
    hash: 39694689dbe650aa
    anchor: ee86d61753f4b210
  - path: internal/userconfig/userconfig.go
    lines: 60-88
    hash: 39694689dbe650aa
    anchor: 5bec69926666fa19
  - path: internal/userconfig/userconfig.go
    lines: 91-129
    hash: 39694689dbe650aa
    anchor: 23cbcdcf2a23c023
  - path: internal/userconfig/userconfig.go
    lines: 130-168
    hash: 39694689dbe650aa
    anchor: 5fd022787f80e48d
  - path: internal/userconfig/userconfig.go
    lines: 170-200
    hash: 39694689dbe650aa
    anchor: 456aa536a221890b
  - path: internal/userconfig/userconfig.go
    lines: 202-265
    hash: 39694689dbe650aa
    anchor: afa0d87f6c6202bd
  - path: internal/userconfig/userconfig.go
    lines: 305-435
    hash: 39694689dbe650aa
    anchor: e047f6894bd4ba60
  - path: internal/userconfig/userconfig.go
    lines: 440-565
    hash: 39694689dbe650aa
    anchor: c3c19d467043714b
  - path: internal/userconfig/userconfig.go
    lines: 395-640
    hash: 39694689dbe650aa
    anchor: 67bcd3b6df4ad1d0
  - path: internal/userconfig/userconfig.go
    lines: 642-702
    hash: 39694689dbe650aa
    anchor: d8ee989cf4558eed
related:
  - modules/project
  - modules/llm
  - modules/observe
  - modules/skillinstall
  - modules/generate
basis: source
managed: true
origin:
  by: agent:sol
  commit: d154aa581d56ad1e8fe652850d0cacead1b5141c
  at: "2026-12-02T16:24:15Z"
scope_state:
  files: 3
  hash: e1115e4bb8b74c11
---

## Responsibility

`internal/userconfig` loads the per-user RepoWiki configuration: named executor
profiles (Direct API and Agent CLI), default executor selection, optional
prompt-cache/pricing settings, and run budgets. These settings decide where
source code is sent and what may spend money, so they never come from a
repository (`internal/userconfig/userconfig.go:1-6`).

## Configuration schema

- `Config` (`internal/userconfig/userconfig.go:60-88`) holds `version`,
  `default_executor`, `executors`, global `budget`, `concurrency` (default 2),
  optional `pricing` (`map[string]observe.PriceEntry` for reference cost
  estimates), and legacy v1 fallbacks (`executor`, `model`, `agents`).
- `ExecutorProfile` (`internal/userconfig/userconfig.go:91-129`) configures
  `type: api` (`protocol`, `base_url`, `model`, `api_key_env`, `headers`,
  `context_tokens`, `max_output_tokens`, `temperature`, `reasoning_effort`,
  `max_steps`, `final_tool_choice`) or `type: agent` (`preset`, `profile`,
  `command`, `env`, `billing_mode`), plus profile timeout and budget.
  API cache controls include `enabled`, `retention`, `key` salt and a
  non-secret `account` label.
- Legacy `Model`, `Agent`, and `Budget` structs remain supported
  (`internal/userconfig/userconfig.go:130-168`).

## Loading, environment overrides and strict validation

- Environment overrides (`RWIKI_HOME`, `RWIKI_CONFIG`, `RWIKI_LLM_*`,
  `RWIKI_EXECUTOR`) and `Path` resolution live in
  `internal/userconfig/userconfig.go:170-200`.
- `Load` decodes a single YAML document with `KnownFields(true)`, sanitizes
  YAML type errors so scalar secrets are never echoed (`configYAMLError`),
  applies environment overrides, and validates loudly
  (`internal/userconfig/userconfig.go:202-265`).
- `Validate` and `CacheConfig.Validate` (`internal/userconfig/userconfig.go:305-435`)
  reject invalid protocols, unsafe model options, invalid cache settings,
  API-only fields on `type: agent`, missing route-specific tariff metadata,
  and reserved profile names.

## Executor resolution, credentials and budget precedence

- `ResolveExecutor` (`internal/userconfig/userconfig.go:440-565`) enforces the
  precedence order: named `executors:` profile (`SourceProfile`, overlaying
  `RWIKI_LLM_*` strictly onto `type: api`), legacy `"model"`, `"agent:<name>"`
  (`SourceAgentNative`), and built-in recommended `"codex"` (`gpt-6-luna` /
  `medium`, `SourceRecommended`). Unknown names return an error.
- `APIKey`, `ModelConfigured`, `AllAPIKeyEnvs` (collected across all profiles
  so agent subprocesses strip them), and `ResolveBudget` (`flag > executor >
  global > defaults`, negative = unlimited) live in
  `internal/userconfig/userconfig.go:395-640`.
- `Example` (`internal/userconfig/userconfig.go:642-702`) writes the commented
  template for `rwiki config init`.

## Pitfalls

- `KnownFields(true)` fails loudly on typos in YAML keys.
- `userconfig.Budget` treats `0` as inherit and `-1` as unlimited, whereas
  `llm.Budget` treats `0` as unlimited; `ResolveBudget` performs the translation.
- `cache.enabled` defaults to `"auto"` when omitted; normal users require zero
  cache configuration.
