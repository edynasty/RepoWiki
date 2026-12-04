---
schema: 1
id: generation-and-llm/agent-loop-and-prompts
kind: module
title: Tool-Calling Agent Loop & Prompt Construction
summary: 'The execution surface RepoWiki hands to an LLM executor or external coding agent: read-only tools with dedup and delivery tracking, the static/dynamic prompt split that keeps cache prefixes byte-identical, per-turn input caps, JSONL stream parsing of agent output, and how rejected entries feed targeted section-patch repair. Read it before changing tool limits, prompt layout, or agent output handling.'
tags:
  - agent-loop
  - tools
  - prompts
  - llm
  - stream-parsing
  - repair
  - dedup
scope:
  - /internal/generate/
sources:
  - path: docs/research/AGENT_MECHANISMS.md
    lines: 78-84
    hash: e38eb61193cdd96f
    anchor: 6607a1de2ac11303
  - path: internal/generate/tools.go
    lines: 548-900
    hash: d3667a4978302c24
    anchor: 7849a03d86ed89e0
  - path: internal/generate/tools.go
    lines: 545-547
    hash: d3667a4978302c24
    anchor: a01333efad368cf7
  - path: internal/generate/tools.go
    lines: 655-694
    hash: d3667a4978302c24
    anchor: 11ef975dce329294
  - path: internal/generate/tools.go
    lines: 503-538
    hash: d3667a4978302c24
    anchor: 9203c388587a8f99
  - path: internal/generate/tools.go
    lines: 629-652
    hash: d3667a4978302c24
    anchor: 1d6f3ea1b75673a9
  - path: internal/generate/tools.go
    lines: 704-738
    hash: d3667a4978302c24
    anchor: 9870a7404ac84c38
  - path: internal/generate/tools_dedup_test.go
    lines: 45-98
    hash: c4417dd53bbccc10
    anchor: bbe06870a549d5e9
  - path: internal/generate/tools_dedup_test.go
    lines: 107-134
    hash: c4417dd53bbccc10
    anchor: 8559613b88ad4047
  - path: internal/generate/tools.go
    lines: 809-880
    hash: d3667a4978302c24
    anchor: f095c697816c3cfa
  - path: internal/generate/tools.go
    lines: "470"
    hash: d3667a4978302c24
    anchor: 08b75a564504883e
  - path: internal/generate/tools.go
    lines: 882-898
    hash: d3667a4978302c24
    anchor: c80105232d5f0572
  - path: internal/generate/tools.go
    lines: 472-477
    hash: d3667a4978302c24
    anchor: 1d62542ad67b727f
  - path: internal/generate/tools.go
    lines: 489-495
    hash: d3667a4978302c24
    anchor: 9987b72446ebac9a
  - path: internal/generate/executor.go
    lines: 216-225
    hash: 659a4fdf8fdfbb37
    anchor: 2958df1052abee8a
  - path: internal/generate/tools.go
    lines: 114-336
    hash: d3667a4978302c24
    anchor: 95cbfa7037eee481
  - path: internal/generate/tools.go
    lines: 192-237
    hash: d3667a4978302c24
    anchor: e8c639ad98b98fbc
  - path: internal/generate/tools.go
    lines: 754-807
    hash: d3667a4978302c24
    anchor: 39ea608ea0bc4e12
  - path: internal/generate/tools.go
    lines: 384-422
    hash: d3667a4978302c24
    anchor: ae2ffd23b37cbd5c
  - path: internal/generate/prompt.go
    lines: 108-114
    hash: f953c655d7e1208e
    anchor: 1087de1236058642
  - path: internal/generate/prompt.go
    lines: 101-106
    hash: f953c655d7e1208e
    anchor: 96434b38d8949b62
  - path: internal/generate/prompt.go
    lines: 182-184
    hash: f953c655d7e1208e
    anchor: a7284f75502396b8
  - path: internal/generate/prompt.go
    lines: 146-176
    hash: f953c655d7e1208e
    anchor: 7850d0611b9b35d7
  - path: internal/generate/prompt.go
    lines: 24-64
    hash: f953c655d7e1208e
    anchor: a47c665c9d36e6f5
  - path: internal/generate/prompt.go
    lines: 187-255
    hash: f953c655d7e1208e
    anchor: 9e9e52c6d87fdb1a
  - path: internal/generate/prompt.go
    lines: 116-144
    hash: f953c655d7e1208e
    anchor: f7b61108ded4f6bd
  - path: internal/generate/trusted_prompt_test.go
    lines: 16-75
    hash: 4b234bee681dc586
    anchor: b7e108fe545c40ef
  - path: internal/generate/prompt.go
    lines: 265-309
    hash: f953c655d7e1208e
    anchor: 86ec054add3a3be7
  - path: internal/generate/prompt.go
    lines: 311-347
    hash: f953c655d7e1208e
    anchor: 9812ce8468cd14b4
  - path: internal/generate/prompt.go
    lines: 351-451
    hash: f953c655d7e1208e
    anchor: a087b9c22cdcab57
  - path: internal/generate/prompt.go
    lines: 453-510
    hash: f953c655d7e1208e
    anchor: 302983af782f1c48
  - path: internal/generate/prompt.go
    lines: 257-263
    hash: f953c655d7e1208e
    anchor: cbd39a8ee0866f14
  - path: internal/generate/input_limits_test.go
    lines: 15-43
    hash: c87dcdec540f0b23
    anchor: 572134799b588f19
  - path: internal/generate/executor.go
    lines: 135-142
    hash: 659a4fdf8fdfbb37
    anchor: ec2b486b40466641
  - path: internal/generate/cache_phase2_test.go
    lines: 112-176
    hash: fde4b49c2525a501
    anchor: 56a3d84e34bd686c
  - path: internal/generate/prompt.go
    lines: 151-162
    hash: f953c655d7e1208e
    anchor: 97ffa68b5469fb71
  - path: internal/generate/input_limits_test.go
    lines: 45-89
    hash: c87dcdec540f0b23
    anchor: 93e6f269a1121e3f
  - path: internal/generate/agent_output.go
    lines: 90-150
    hash: b629bdfe98c4685d
    anchor: ee4d9f06814c2589
  - path: internal/generate/agent_output.go
    lines: 460-484
    hash: b629bdfe98c4685d
    anchor: 0bfe1e7b4429d298
  - path: internal/generate/agent_output.go
    lines: 570-583
    hash: b629bdfe98c4685d
    anchor: 8897cac1730789b4
  - path: internal/generate/agent_output.go
    lines: 14-75
    hash: b629bdfe98c4685d
    anchor: db36cb1f0e2f4626
  - path: internal/generate/agent_output.go
    lines: 169-185
    hash: b629bdfe98c4685d
    anchor: 0b5464f95e280681
  - path: internal/generate/agent_output.go
    lines: 263-285
    hash: b629bdfe98c4685d
    anchor: 1aad781d88a15a61
  - path: internal/generate/agent_output.go
    lines: 622-640
    hash: b629bdfe98c4685d
    anchor: 42097d58a0f979fb
  - path: internal/generate/agent_output.go
    lines: 223-237
    hash: b629bdfe98c4685d
    anchor: 6ee29015dc9b7b4b
  - path: internal/generate/agent_output.go
    lines: 187-221
    hash: b629bdfe98c4685d
    anchor: 7eba8916a02ae736
  - path: internal/generate/agent_output.go
    lines: 543-554
    hash: b629bdfe98c4685d
    anchor: 2946ad4aa68e5739
  - path: internal/generate/agent_output.go
    lines: 248-261
    hash: b629bdfe98c4685d
    anchor: e2e09461073ee588
  - path: internal/generate/agent_output.go
    lines: 336-484
    hash: b629bdfe98c4685d
    anchor: 537bae9b20f170b7
  - path: internal/generate/agent_output.go
    lines: 496-620
    hash: b629bdfe98c4685d
    anchor: 3cf671de601f8a0a
  - path: internal/generate/agent_output.go
    lines: 287-334
    hash: b629bdfe98c4685d
    anchor: 7e8117d75a8296f8
  - path: internal/generate/repair.go
    lines: 104-206
    hash: 45c65f0ff3377be4
    anchor: c16211452f030ed5
  - path: internal/generate/repair.go
    lines: 144-187
    hash: 45c65f0ff3377be4
    anchor: 6e96f2b8182ceef9
related:
  - modules/llm
  - modules/observe
  - generation-and-llm
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:55:42Z"
scope_state:
  files: 39
  hash: 9ca1b675947a36f7
---

## Responsibility

`internal/generate` turns one knowledge task into an executor reply and back
into a validated entry. This entry covers the agent-facing half: the tool set
(`tools.go`), prompt assembly and reply extraction (`prompt.go`), external
agent stream parsing (`agent_output.go`), the input limits enforced before a
turn is sent, and how validation errors become repair prompts. The
mechanism choices mirror `docs/research/AGENT_MECHANISMS.md:78-84`: task
handoff to a headless agent with a per-agent adapter, schema/JSON-event
output tiers, universal guards (hard timeout, read-only sandbox, fresh
session, fail-closed on invalid output), and a single retry with the
validator error appended.

## Tool definitions and dispatch

`ToolsWithOptions(root, log, knowledge, opts)` (`internal/generate/tools.go:548-900`)
builds the read-only tool set for the embedded executor; all access goes
through `fsx.Root`, which confines paths to the project and applies the
exclusion policy — the tools cannot write, execute, or reach the network
(`internal/generate/tools.go:545-547`).

- `list_files`: glob over `root.Files()`, one path plus size per line, at
  most 400 lines then `[N more; use a narrower glob]`
  (`internal/generate/tools.go:655-694`).
- `read_file`: `Versioned`/`ContextAware` hooks with a per-call line cap.
  `prepareReadWithLimit` clamps `end_line` to `from + lineLimit - 1` and sets
  `capped`, rendered as `[continues; read from line N]`
  (`internal/generate/tools.go:503-538`, `internal/generate/tools.go:629-652`).
  Re-reading the same range at the same file hash returns an `[already read
  …]` reminder instead of the content
  (`internal/generate/tools.go:704-738`); the reminder replaces the earlier
  output only while that output is still model-visible — after context
  compaction elides it, the re-read returns content again. This is verified by
  `TestReadDedupObeysCompaction`, which walks epoch reset, re-read,
  dedup, and reminder-displacement cases against real wire requests
  (`internal/generate/tools_dedup_test.go:45-98`,
  `internal/generate/tools_dedup_test.go:107-134`).
- `search_code`: RE2 over text files, `path:line: text` for at most 80
  matches, files read with a 1 MiB cap; it only notes the file snapshot hash
  for TOCTOU tracking and never grants citation authority
  (`internal/generate/tools.go:809-880`).
- `read_knowledge`: delegates to a `KnowledgeReader` callback for existing
  entries (`internal/generate/tools.go:470`, `internal/generate/tools.go:882-898`).

Defaults: `maxListed=400`, `maxMatches=80`, `maxReadLines=400`,
`maxSearchedFile=1<<20` (`internal/generate/tools.go:472-477`). `ToolOptions.MaxReadLines`
overrides the per-call read cap (0 = 400) to keep per-turn new input bounded
for prompt-cache hit rate; the executor wires the profile's `MaxReadLines`
into it (`internal/generate/tools.go:489-495`, `internal/generate/executor.go:216-225`).

### Delivery tracking and evidence

`ReadLog` (`internal/generate/tools.go:114-336`) is per-task evidence:
`recordConfirmedDelivery` stores `ToolEvidenceRecord`s and advances versioned
TOCTOU hashes only for confirmed, complete-line `read_file` deliveries
(`internal/generate/tools.go:192-237`). `MissingRanges`/`CoversVersion` answer
whether a cited line interval was actually delivered intact at the exact file
hash; ranges from other file versions never satisfy the request. The
tool-side hooks `RecomputeState`/`OnDelivery`/`OnDelivered` resolve the
pending read (by call ID, state, or generated-output prefix) and feed
verified ranges back to the log
(`internal/generate/tools.go:754-807`). Truncation is handled in
`parseVerifiedReadRanges`: when output was clipped, a tail line without a
trailing newline is dropped, and with `origLines` each delivered line must
match byte-for-byte so mid-line or mid-UTF-8 truncation is never counted as
a complete line (`internal/generate/tools.go:384-422`).

## Prompt construction and trusted boundaries

`SystemPrompt()` is the embedded executor's static system message: role,
`rules`, tool guidance, the entry-format reference, and the output contract
between `=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===`
(`internal/generate/prompt.go:108-114`,
`internal/generate/prompt.go:101-106`).

`AgentPrompt(r) = AgentStaticPrefix(r) + TaskPrompt(r)`
(`internal/generate/prompt.go:182-184`). The static prefix — static
instructions, rules, entry format, output contract, and the deterministic
`ProjectContextPrompt` — is byte-identical across all tasks of a run so
external agent CLIs maximize prefix cache reuse; `Request.ContextTokens`,
`MaxReadLines`, and `MaxToolBytes` are run-wide constants for the same reason
(`internal/generate/prompt.go:146-176`,
`internal/generate/prompt.go:24-64`). `TaskPrompt` appends the dynamic part:
task verb/id/kind/scope, `Read first` hints (line counts and symbol
outlines), related entries, stale sources, update/moved hints, diff, and the
current entry for refresh/extend
(`internal/generate/prompt.go:187-255`).

Trusted boundary: `ProjectContextPrompt` JSON-escapes project name, language,
exclusions, and overview with per-field byte caps (256/64/1024/4096,
UTF-8-safe cut via `promptMetadata`), so repository-provided data is
rendered as JSON data, never free-standing instructions
(`internal/generate/prompt.go:116-144`). `TestTrustedPromptBoundaryOnBothWires`
asserts on both OpenAI chat and responses protocols that the trusted
instructions/system layer contains no repository metadata and that the
shared user context is stable across sibling tasks
(`internal/generate/trusted_prompt_test.go:16-75`).

## Reply extraction

`ExtractEntry(reply)` is a deterministic, fence-aware line parser
(`internal/generate/prompt.go:265-309`): it peels one outer code fence that
encloses standalone markers (`internal/generate/prompt.go:311-347`), then
scans `extractMarkedBlocks` (`internal/generate/prompt.go:351-451`) which
ignores markers inside nested fences, treats a second BeginMarker as an
abandoned block, and flags truncation when a BeginMarker has no matching
EndMarker. The last marked block with YAML front-matter delimiters wins;
with no markers it falls back to an unmarked `kind:` front-matter block
(`internal/generate/prompt.go:453-510`). `RepairPrompt(issues)` turns a
rejection into either a full-correction ask or, when the reply may be a
section patch, a fix-only ask
(`internal/generate/prompt.go:257-263`).

## Input limits before a turn is sent

Per tool turn, new input is bounded by: the read cap (`MaxReadLines`,
default 400, verified at 60 lines in
`internal/generate/input_limits_test.go:15-43`), the 400/80 match caps, and
`root.MaxReadBytes` on each file read. Run-wide budgets flow from the
executor profile: `ContextTokens` (default 64000) and `MaxToolBytes` →
`llm.LoopOptions.MaxToolOutput` / `MaxTurnToolOutput = MaxToolBytes*2`
(`internal/generate/executor.go:135-142`); a byte-truncated `read_file`
result means only intact lines count as read, so citations of the truncated
tail are rejected `source_unread`
(`internal/generate/cache_phase2_test.go:112-176`). The external-agent
prompt repeats the caps as guidance — reads of at most `MaxReadLines` lines,
2–3 targeted slices per turn, 4–6 tool turns total, and a `~ContextTokens`
window (`internal/generate/prompt.go:151-162`, asserted in
`internal/generate/input_limits_test.go:45-89`).

For agent *output*, `agentStreamParser` (`internal/generate/agent_output.go`)
is itself capped: `maxAgentStream = 4 * maxAgentOutput` bytes retained, one
line over `maxAgentOutput` raises `agent_line_limit`, accumulated text over
the limit raises `agent_answer_limit`, and anything retained-but-oversized
drains without storage, raising `agent_stream_limit`
(`internal/generate/agent_output.go:90-150`,
`internal/generate/agent_output.go:460-484`,
`internal/generate/agent_output.go:570-583`).

## Agent output parsing

`agentStreamParser` incrementally parses `codex-json` and `omp-json` JSONL
from external agent CLIs into `agentParseResult`: assistant text, observed
turns/tool calls, session ID, and reconciled token usage
(`internal/generate/agent_output.go:14-75`,
`internal/generate/agent_output.go:169-185`). Key invariants:

- **No double counting.** Per-turn delta usage goes through
  `addTurnUsage`; a cumulative snapshot goes through `snapshot`, a
  high-water mark on the same ledger, so a regression cannot replay counted
  usage (`internal/generate/agent_output.go:263-285`,
  `internal/generate/agent_output.go:622-640`).
- **Session boundaries.** `setSession` snapshots the previous session's
  ledger and `Result()` sums known per-session ledgers
  (`internal/generate/agent_output.go:223-237`,
  `internal/generate/agent_output.go:187-221`); OMP's `agent_end` re-emitting
  the run's messages is only replayed when no model requests were observed
  (`internal/generate/agent_output.go:543-554`).
- **Dedup and completeness flags.** `duplicate()` suppresses repeated
  event IDs; missing input/output usage sets `UsagePartial`; mixed model
  names clear `ObservedModel`
  (`internal/generate/agent_output.go:248-261`,
  `internal/generate/agent_output.go:336-484`,
  `internal/generate/agent_output.go:496-620`).
- **Real-time events.** `emit`/`emitUsage` publish `observe.Event`s
  (turn start/complete, tool completed, usage snapshot with cache hit rate)
  while the subprocess is still running
  (`internal/generate/agent_output.go:287-334`).

## Output errors feeding repair

A rejected entry's issues are first run through `planTargetedRepair`
(`internal/generate/repair.go:104-206`). When every blocking error is
strictly localized to a proper subset of uniquely-headed body sections
(citation/`source_unread`/missing/excluded-source codes mappable via `line N:`
prefixes or body citations), the repair prompt offers a section-patch
format: `=== BEGIN RWIKI SECTION PATCH ===` with a `base_digest` (16-hex
sha256 prefix of the rejected draft) binding the patch to that exact draft,
and only the affected `=== SECTION: … ===` blocks. Any structural,
front-matter, secret, size, or conflict error falls back to full-entry
repair via `RepairPrompt`, which asks for the complete corrected entry
between the markers, one retry with the validator error appended per the
AGENT_MECHANISMS universal guards; otherwise the task fails closed rather
than guessing (`internal/generate/prompt.go:257-263`,
`internal/generate/repair.go:144-187`,
`docs/research/AGENT_MECHANISMS.md:78-84`).

```mermaid
flowchart LR
  subgraph build
    R["Request (prompt.go:24-64)"] --> SP["AgentStaticPrefix (byte-identical)"]
    R --> TP["TaskPrompt (dynamic tail)"]
    SP --> AP["AgentPrompt"]
  end
  AP --> EX["Executor: llm.LoopWithOptions tools.go:548-900"]
  EX --> RL["ReadLog delivery tracking (tools.go:192-237)"]
  EX --> RP["reply: ExtractEntry (prompt.go:281-309)"]
  RP -->|external agent stdout| SP2["agentStreamParser (agent_output.go:54-75)"]
  RP --> V["knowledge validation"]
  V -->|issues| RR["planTargetedRepair / RepairPrompt (repair.go:108)"]
  RR --> EX
```
