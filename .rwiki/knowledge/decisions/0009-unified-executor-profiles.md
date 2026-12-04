---
schema: 1
id: decisions/0009-unified-executor-profiles
kind: decision
title: 'Decision: 0009-unified-executor-profiles.md'
summary: Named Direct API and Agent CLI executor profiles, protocol-decoupled openai-chat and openai-responses support, credential-free CLI auth reuse, cache capability gating, and honest token/cache metering.
tags:
  - executors
  - profiles
  - openai-chat
  - openai-responses
  - codex
  - metering
sources:
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 5-20
    hash: 87d85cce9ff0069d
    anchor: 43a120a279f5c10e
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 22-86
    hash: 87d85cce9ff0069d
    anchor: bf15d80ce6661061
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: "3"
    hash: 87d85cce9ff0069d
    anchor: 0da2511cb00e3522
  - path: docs/adr/0009-unified-executor-profiles.md
    lines: 77-86
    hash: 87d85cce9ff0069d
    anchor: f98de8d74d793add
  - path: internal/userconfig/userconfig.go
    lines: 60-129
    hash: 39694689dbe650aa
    anchor: bbba92d640d2cfe8
  - path: internal/llm/meter.go
    hash: 888eb2eeba4518f3
  - path: internal/generate/executor.go
    hash: 33e70a78709c947f
related:
  - decisions/0005-executors-decoupled-from-the-engine
  - modules/userconfig
  - modules/llm
  - modules/generate
  - modules/observe
basis: documented
managed: true
origin:
  by: agent:sol
  commit: de680af49eaf5115972fe0ca548f0f99e786f0b7
  at: "2026-12-03T14:20:21Z"
---

## Context

Users switch across three execution modes on the same workstation: Interactive
Skill (zero model config), Agent CLI executors (`codex`, `omp`, `claude`, or
custom CLIs) reusing existing logins, and Direct API endpoints speaking either
Chat Completions (`/chat/completions`) or the OpenAI Responses API
(`/responses`) independent of vendor. Direct API runs can enforce token
budgets before every request, whereas external CLIs cannot be pre-gated and
may emit only post-hoc or unavailable token counts
(`docs/adr/0009-unified-executor-profiles.md:5-20`).

## Decision

Upgrade per-user configuration to named `executors:` profiles (`type: api` or
`type: agent`), `default_executor`, `--executor <profile|codex|agent:<name>|model>`,
and CLI `--model` / `--reasoning-effort` overrides with frozen 5-level
precedence (`RWIKI_LLM_*` scoped strictly to `type: api`; recommended built-in
`codex` default `gpt-6-luna` / `medium` only when `executors.codex` is
unconfigured; `codex-native` / `agent:<preset>` preserving native CLI defaults;
loud errors on unsupported overrides), keeping legacy single-executor fields as
backward-compatible fallbacks. Decouple protocol (`openai-chat` and
`openai-responses`, with explicit `"stream": false`, explicit HTTP compression
negotiation, `CachedTokens`, `CacheWriteTokens`, and `ObservedModel` capture) from
vendor in `internal/llm`, preserve `reasoning_content` and `reasoning_effort`,
let Agent CLI presets inherit existing CLI auth without ever reading or copying
credentials while stripping RepoWiki's API keys, share one validation/publication
pipeline across all three modes, and explicitly distinguish locally budgeted
`exact`/`estimated` API metering from post-hoc `observed` or `unmeasured` CLI
usage (`docs/adr/0009-unified-executor-profiles.md:22-86`). Status: accepted
(2026-12-02) (`docs/adr/0009-unified-executor-profiles.md:3`).

## Consequences

Multiple Direct API and Agent CLI profiles coexist cleanly with layered
global → profile → CLI budgets, zero-config `cache.enabled: auto` capability
gating, optional `pricing:` reference rates, honest metering reports, and strict
separation from untrusted repository-local `.rwiki/config.yaml`
(`docs/adr/0009-unified-executor-profiles.md:77-86`).

## Is the code still following it?

Yes:

- `internal/userconfig` defines `ExecutorAPI`, `ExecutorAgent`,
  `ProtocolOpenAIChat`, `ProtocolOpenAIResponses`, `DefaultExecutor`,
  `Executors`, optional `CacheConfig`, and `Pricing` overrides
  (`internal/userconfig/userconfig.go:60-129`).
- `internal/llm/meter.go` records explicit `TokenMetering` (`exact`,
  `estimated`, `observed`, `unmeasured`), `CacheTelemetry` (`measured`,
  `partial`, `unmeasured`), token-weighted cold/hot cache hit rates, and clears
  `TokenBudgetEnforced` when settlement cannot bound the remaining budget
  (`internal/llm/meter.go`).
- `internal/generate/executor.go` runs `codex` (`--sandbox read-only --json -o {out}`)
  and `omp` (`--mode json`) inheriting user CLI authentication. It processes
  JSONL incrementally with bounded output and strips `RWIKI_LLM_*`,
  `REPOWIKI_LLM_*` and configured key variables (`internal/generate/executor.go`).
