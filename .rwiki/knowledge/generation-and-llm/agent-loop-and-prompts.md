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
    lines: 882-898
    hash: d3667a4978302c24
    anchor: c80105232d5f0572
  - path: internal/generate/tools.go
    lines: 472-495
    hash: d3667a4978302c24
    anchor: a0911b03a89af116
  - path: internal/generate/executor.go
    lines: 217-226
    hash: eb4a903ff90b91c6
    anchor: 2958df1052abee8a
  - path: internal/generate/tools.go
    lines: 114-336
    hash: d3667a4978302c24
    anchor: 95cbfa7037eee481
  - path: internal/generate/tools.go
    lines: 754-807
    hash: d3667a4978302c24
    anchor: 39ea608ea0bc4e12
  - path: internal/generate/tools.go
    lines: 384-422
    hash: d3667a4978302c24
    anchor: ae2ffd23b37cbd5c
  - path: internal/generate/prompt.go
    lines: 106-119
    hash: e03a3af0c64f4879
    anchor: 43ed4264da2182bb
  - path: internal/generate/prompt.go
    lines: 121-130
    hash: e03a3af0c64f4879
    anchor: 85049c2a5dcb153e
  - path: internal/generate/executor.go
    lines: 238-249
    hash: eb4a903ff90b91c6
    anchor: f69fa077c0723e54
  - path: internal/generate/prompt.go
    lines: 216-222
    hash: e03a3af0c64f4879
    anchor: c8b918e7126c34f7
  - path: internal/generate/prompt.go
    lines: 180-214
    hash: e03a3af0c64f4879
    anchor: 415ece74716a3499
  - path: internal/generate/prompt.go
    lines: 24-68
    hash: e03a3af0c64f4879
    anchor: 5330ee63b84b33b0
  - path: internal/generate/executor.go
    lines: 633-699
    hash: eb4a903ff90b91c6
    anchor: 91ccdb6d3d94d1e1
  - path: internal/generate/executor.go
    lines: 297-317
    hash: eb4a903ff90b91c6
    anchor: 8683ca76d56228fc
  - path: internal/generate/executor.go
    lines: 409-482
    hash: eb4a903ff90b91c6
    anchor: a267fa0d493d5aae
  - path: internal/generate/executor.go
    lines: 794-833
    hash: eb4a903ff90b91c6
    anchor: e3e86e82ea76ee8b
  - path: internal/generate/executor.go
    lines: 871-950
    hash: eb4a903ff90b91c6
    anchor: 36144686dbdc0564
  - path: internal/generate/prompt.go
    lines: 225-297
    hash: e03a3af0c64f4879
    anchor: 985ee67950a1dedc
  - path: internal/generate/prompt.go
    lines: 132-214
    hash: e03a3af0c64f4879
    anchor: 8e004a9751984624
  - path: internal/generate/trusted_prompt_test.go
    lines: 16-75
    hash: 596c8ebdc7e3683b
    anchor: b7e108fe545c40ef
  - path: internal/generate/trusted_prompt_test.go
    lines: 78-98
    hash: 596c8ebdc7e3683b
    anchor: 395f4c308e2f7b23
  - path: internal/generate/prompt.go
    lines: 307-351
    hash: e03a3af0c64f4879
    anchor: 86ec054add3a3be7
  - path: internal/generate/prompt.go
    lines: 353-389
    hash: e03a3af0c64f4879
    anchor: 9812ce8468cd14b4
  - path: internal/generate/prompt.go
    lines: 393-493
    hash: e03a3af0c64f4879
    anchor: a087b9c22cdcab57
  - path: internal/generate/prompt.go
    lines: 495-552
    hash: e03a3af0c64f4879
    anchor: 302983af782f1c48
  - path: internal/generate/prompt.go
    lines: 299-305
    hash: e03a3af0c64f4879
    anchor: cd6238edf9f5faff
  - path: internal/generate/input_limits_test.go
    lines: 16-44
    hash: 9acbe8aa054f32bd
    anchor: 572134799b588f19
  - path: internal/generate/executor.go
    lines: 136-143
    hash: eb4a903ff90b91c6
    anchor: ec2b486b40466641
  - path: internal/generate/cache_phase2_test.go
    lines: 112-176
    hash: aa622884030dd415
    anchor: 56a3d84e34bd686c
  - path: internal/generate/prompt.go
    lines: 162-214
    hash: e03a3af0c64f4879
    anchor: 08eed7166bf55410
  - path: internal/generate/input_limits_test.go
    lines: 46-112
    hash: 9acbe8aa054f32bd
    anchor: 353d816d4e1b921d
  - path: internal/generate/agent_output.go
    lines: 98-158
    hash: b01cabb04a2f16ea
    anchor: ee4d9f06814c2589
  - path: internal/generate/agent_output.go
    lines: 469-493
    hash: b01cabb04a2f16ea
    anchor: 37d564dcf3adcec2
  - path: internal/generate/agent_output.go
    lines: 575-593
    hash: b01cabb04a2f16ea
    anchor: 4a832e11eaaa7975
  - path: internal/generate/agent_output.go
    lines: 789-828
    hash: b01cabb04a2f16ea
    anchor: eca758231aea16cb
  - path: internal/generate/agent_output.go
    lines: 15-83
    hash: b01cabb04a2f16ea
    anchor: 5f5ff1437f6e8715
  - path: internal/generate/agent_output.go
    lines: 177-195
    hash: b01cabb04a2f16ea
    anchor: e2afb63c2daf354e
  - path: internal/generate/agent_output.go
    lines: 249-295
    hash: b01cabb04a2f16ea
    anchor: d72ac5f57e547fea
  - path: internal/generate/agent_output.go
    lines: 854-872
    hash: b01cabb04a2f16ea
    anchor: 42097d58a0f979fb
  - path: internal/generate/agent_output.go
    lines: 197-247
    hash: b01cabb04a2f16ea
    anchor: 677b14b283c23b30
  - path: internal/generate/agent_output.go
    lines: 506-630
    hash: b01cabb04a2f16ea
    anchor: 3cf671de601f8a0a
  - path: internal/generate/agent_output.go
    lines: 346-494
    hash: b01cabb04a2f16ea
    anchor: 537bae9b20f170b7
  - path: internal/generate/agent_output.go
    lines: 676-852
    hash: b01cabb04a2f16ea
    anchor: acee59e0b4881b57
  - path: internal/generate/executor.go
    lines: 1017-1045
    hash: eb4a903ff90b91c6
    anchor: c1af13f9b8c5914e
  - path: internal/generate/agent_output.go
    lines: 632-674
    hash: b01cabb04a2f16ea
    anchor: dc79c0e902892e11
  - path: internal/generate/agent_output.go
    lines: 297-344
    hash: b01cabb04a2f16ea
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
  - generation-and-runtime/llm-client-and-metering
  - generation-and-runtime/observability-and-run-logs
  - generation-and-runtime/generation-orchestration
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T115934Z-e12b5c
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T12:06:01Z"
scope_state:
  files: 41
  hash: 7568c3cd228ecfad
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
  entries (`internal/generate/tools.go:882-898`).

Defaults: `maxListed=400`, `maxMatches=80`, `maxReadLines=400`,
`maxSearchedFile=1<<20` (`internal/generate/tools.go:472-495`).
`ToolOptions.MaxReadLines` overrides the per-call read cap (0 = 400) to keep
per-turn new input bounded for prompt-cache hit rate; the executor wires the
profile's `MaxReadLines` into it
(`internal/generate/tools.go:472-495`,
`internal/generate/executor.go:217-226`).

### Delivery tracking and evidence

`ReadLog` (`internal/generate/tools.go:114-336`) is per-task evidence:
`recordConfirmedDelivery` stores `ToolEvidenceRecord`s and advances
versioned TOCTOU hashes only for confirmed, complete-line `read_file`
deliveries. `MissingRanges`/`CoversVersion` answer whether a cited line
interval was actually delivered intact at the exact file hash; ranges from
other file versions never satisfy the request. The tool-side hooks
`RecomputeState`/`OnDelivery`/`OnDelivered` resolve the pending read
(by call ID, state, or generated-output prefix) and feed verified ranges back
to the log (`internal/generate/tools.go:754-807`). Truncation is handled in
`parseVerifiedReadRanges`: when output was clipped, a tail line without a
trailing newline is dropped, and with `origLines` each delivered line must
match byte-for-byte so mid-line or mid-UTF-8 truncation is never counted as
a complete line (`internal/generate/tools.go:384-422`).

## Prompt construction and trusted boundaries

`SystemPrompt()` is the embedded executor's static system message: role,
`rules`, tool guidance, the entry-format reference, and the output contract
between `=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===`
(`internal/generate/prompt.go:106-119`). `SystemPromptWithCustom(custom)`
appends operator-provided `CustomPrompt` instructions when non-blank and
returns `SystemPrompt()` byte-identically otherwise; `modelSession.Draft`
places it in the cached system message
(`internal/generate/prompt.go:121-130`,
`internal/generate/executor.go:238-249`).

`AgentPrompt(r)` returns `AgentStaticPrefix(r) + "\n\n" + TaskPrompt(r)`
(`internal/generate/prompt.go:216-222`). `AgentStaticPrefix(r)` delegates to
`agentStaticPrefix(r, "")` and renders the task-independent prefix across
tasks of a run — static instructions, tool rules restricting agents to
built-in read-only file/search tools and forbidding external MCP tools
(`mcp_*`) or shell commands, read/context budget guidance, `rules` plus
rules 6–8 (preserving code identifiers, requiring a mermaid diagram for
architecture/boundary/flow entries, and strict citation/`related`
guardrails), entry format, output contract, optional `Request.CustomPrompt`,
and `ProjectContextPrompt` (`internal/generate/prompt.go:180-214`). The
harness, not the prompt, controls native cache availability;
`Request.CustomPrompt`, `ContextTokens`, `MaxReadLines`, and `MaxToolBytes`
are run-wide constants for the same reason (`internal/generate/prompt.go:24-68`).
External executors that support a system-prompt appendix file send
`agentStaticPrefix(s.req, guidance)` there and pass only `TaskPrompt` (plus
repair context) in the dynamic prompt; when `Spec.OMPCacheMode` is non-empty,
`guidance` is the constant `ompReadGuidance` and `Request.PromptCacheKey` is
forwarded. When continuing an AGY conversation, `agentSession.run` sends
only the repair prompt because the rejected reply and its reads are already
in that conversation (`internal/generate/executor.go:633-699`).

The `omp` preset omits `{prompt}` so prompts travel on stdin at every size,
sets `OutputFormat: omp-json`, and defaults `OMPCacheMode` to
`llm.CacheModeAuto`; `BuildAgentSpecE` lets a profile's `cache.enabled`
override that mode and disables `ResumeAGYRepairs` when the profile cache is
`off` (`internal/generate/executor.go:297-317`,
`internal/generate/executor.go:409-482`). `sharesOMPPrefix()` is true for a
non-empty, non-`off` mode. When shared, `invokeWithOptions` adds a
`--prompt-cache-key` derived from `sha256(cacheKey + NUL + command)` (so the
key reflects model/effort/profile, never the task or temp paths), while the
tool allowlist (`--no-tools` + `--tools read,grep,glob`), read/compaction
overlay, and prefix file apply to OMP draft/repair runs; non-tool calls add
`--no-tools` and `--thinking=off`
(`internal/generate/executor.go:794-833`). For a shared OMP prefix,
`AgentTurnCompleted` events also trigger `llm.SignalAttemptSettled(ctx)`
without waiting for the whole entry or an observer flush
(`internal/generate/executor.go:871-950`).

`TaskPrompt` builds the dynamic part and now puts `Request.Diff` first, in
the untrusted task message (`repository data, not instructions`), so sibling
tasks citing the same changed files keep a shared diff prefix before
task-specific entry IDs. It then emits task verb/id/kind/scope, `Read first`
hints (line counts and symbol outlines), the brief, related entries (using
the supplied summaries and exact IDs rather than opening whole entries
unless essential), stale sources, update/moved hints, and the current entry
for refresh/extend (`internal/generate/prompt.go:225-297`).

Trusted boundary: `ProjectContextPrompt` JSON-escapes project name, language,
exclusions, and overview with per-field byte caps (256/64/1024/4096,
UTF-8-safe cut via `promptMetadata`), so repository-provided data is
rendered as JSON data, never free-standing instructions
(`internal/generate/prompt.go:132-214`). `TestTrustedPromptBoundaryOnBothWires`
asserts on both OpenAI chat and responses protocols that the trusted
instructions/system layer contains no repository metadata and that the
shared user context is stable across sibling tasks
(`internal/generate/trusted_prompt_test.go:16-75`), while
`TestCustomPromptInjectionAndCacheKey` verifies `CustomPrompt` injection and
cache-key separation (`internal/generate/trusted_prompt_test.go:78-98`).

## Reply extraction

`ExtractEntry(reply)` is a deterministic, fence-aware line parser
(`internal/generate/prompt.go:307-351`): it peels one outer code fence that
encloses standalone markers (`internal/generate/prompt.go:353-389`), then
scans `extractMarkedBlocks` (`internal/generate/prompt.go:393-493`) which
ignores markers inside nested fences, treats a second BeginMarker as an
abandoned block, and flags truncation when a BeginMarker has no matching
EndMarker. The last marked block with YAML front-matter delimiters wins;
with no markers it falls back to an unmarked `kind:` front-matter block
(`internal/generate/prompt.go:495-552`). `RepairPrompt(issues)` turns a
rejection into either a full-correction ask for the complete corrected entry
between the markers, or — when the issues contain the section-patch marker —
a fix-only ask that prefers the section patch, verifies only affected ranges,
does not restart the initial reading list, and fixes every listed issue
(`internal/generate/prompt.go:299-305`).

## Input limits before a turn is sent

Per tool turn, new input is bounded by: the read cap (`MaxReadLines`,
default 400, verified at 60 lines in
`internal/generate/input_limits_test.go:16-44`), the 400/80 match caps, and
`root.MaxReadBytes` on each file read. Run-wide budgets flow from the
executor profile: `ContextTokens` (default 64000) and `MaxToolBytes` →
`llm.LoopOptions.MaxToolOutput` / `MaxTurnToolOutput = MaxToolBytes*2`
(`internal/generate/executor.go:136-143`); a byte-truncated `read_file`
result means only intact lines count as read, so citations of the truncated
tail are rejected `source_unread`
(`internal/generate/cache_phase2_test.go:112-176`). The external-agent
static prefix uses `agentReadLimits(limit)`: `MaxReadLines` (defaulting to
150 when unset) is the per-call ceiling, while the normal read target is
`min(80, limit)`. It tells agents to treat `Read first` as candidates, read
1–2 non-overlapping slices per batch normally at or below the target with
explicit start and end, expand only for missing evidence up to the ceiling
per call, open at most 2–3 extra in-scope files, stop once grounded within 6
tool turns, and keep context within the `~ContextTokens` window
(`internal/generate/prompt.go:162-214`;
`internal/generate/input_limits_test.go:46-112` checks the byte-identical
prefix, ceiling/context strings, overlay settings, and read-hint behavior:
a 180-line file is outlined while a 60-line file is not at `MaxReadLines` 400,
and lowering the limit to 40 exposes the short file's declaration as well).

For OMP CLI subprocesses, `buildOmpOverlayYAML` uses the same target as
`read.defaultLimit`, enables read summarization for files over the target
(`minTotalLines: target+1`, `unfoldUntil: 0`), and derives compaction
thresholds from `ContextTokens`; the comments state that bare reads are for
navigation while an explicit line selector returns source text for checking
citations (`internal/generate/executor.go:633-699`).

For agent *output*, `agentStreamParser` (`internal/generate/agent_output.go`)
is itself capped: `maxAgentStream = 4 * maxAgentOutput` bytes retained, one
line over `maxAgentOutput` raises `agent_line_limit`, accumulated text over
the limit raises `agent_answer_limit`, and anything retained-but-oversized
drains without storage, raising `agent_stream_limit`
(`internal/generate/agent_output.go:98-158`,
`internal/generate/agent_output.go:469-493`,
`internal/generate/agent_output.go:575-593`,
`internal/generate/agent_output.go:789-828`).

## Agent output parsing

`agentStreamParser` incrementally parses `codex-json`, `omp-json`, and
`agy-json` JSONL from external agent CLIs into `agentParseResult`
(assistant text, observed turns/tool calls, session ID, reconciled token
usage, and `ResultError`)
(`internal/generate/agent_output.go:15-83`,
`internal/generate/agent_output.go:177-195`); `AgentExecutor.invokeWithOptions`
encodes `agy-json` stdin prompts, attaches any prior AGY conversation
baseline (`parser.agyPrior`), and routes all three structured stdout formats
through the parser (`internal/generate/executor.go:871-950`). Key invariants:

- **No double counting.** Per-turn delta usage goes through
  `addTurnUsage`; a cumulative snapshot goes through `snapshot`, a
  high-water mark on the same ledger, so a regression cannot replay counted
  usage (`internal/generate/agent_output.go:249-295`,
  `internal/generate/agent_output.go:854-872`).
- **Session boundaries.** `setSession` snapshots the previous session's
  ledger and `Result()` sums known per-session ledgers, returning `answer`
  for `codex-json` and `lastText` for `omp-json` and `agy-json`
  (`internal/generate/agent_output.go:197-247`); OMP's `agent_end` re-emitting
  the run's messages is only replayed when no model requests were observed
  (`internal/generate/agent_output.go:506-630`).
- **Dedup, model tracking, and AGY steps.** `duplicate()` suppresses
  repeated event IDs, missing input/output usage sets `UsagePartial`, and
  mixed model names clear `ObservedModel`
  (`internal/generate/agent_output.go:249-295`,
  `internal/generate/agent_output.go:346-494`,
  `internal/generate/agent_output.go:506-630`). In `feedAGYLine`
  (`internal/generate/agent_output.go:676-852`), `init` records the model,
  session ID, and explicit completion expectation; `step_update` tracks
  `tool` (`DONE`) and per-step `agent_response` delta buffers (recording
  `addTurnUsage` on `DONE` or failing the turn on `ERROR`/`FAILED`), and
  `result` extracts `input_tokens + cache_read_tokens` (plus output,
  thinking, and cache-measured flag) and calls `agySnapshot` because `agy`'s
  `input_tokens` excludes `cache_read_tokens`. On `result`, a non-empty
  `result.error` forces `failed = true` and stores the trimmed message in
  `agentParseResult.ResultError`, while a non-empty non-`SUCCESS`
  `result.status` without `result.error` records
  `"agent session ended with status " + strings.TrimSpace(res.Status)` (when
  `ResultError` is empty) and sets `usagePartial`; `agyCompleted` is set only
  when not failed, status is `SUCCESS`, the session ID matches `agyInitID`,
  and any result conversation ID matches that session. On exit,
  `AgentExecutor.invokeWithOptions` maps `agent_conversation_mismatch`
  stream errors, appends `ResultError` to `agent_exit` failures on non-zero
  exit codes, and returns `agent_session_failed` when exit succeeded with
  empty `parsed.Text` or while resuming even if text was produced
  (`internal/generate/executor.go:1017-1045`).
- **Resumable AGY repair conversations.** The `agy` preset sets
  `ResumeAGYRepairs: true`, and `BuildAgentSpecE` keeps it only when the
  profile cache is not `"off"` (`internal/generate/executor.go:297-317`,
  `internal/generate/executor.go:409-482`). `agentSession.Draft` resets its
  private `agyConversation`; a repair invoked while it has an ID sends only
  the repair prompt, and `invokeWithOptions` continues that conversation with
  `--conversation <id>` and never `--continue` because the latest
  conversation can belong to another worker
  (`internal/generate/executor.go:633-699`,
  `internal/generate/executor.go:794-833`). `feedAGYLine` fails a stream
  whose event conversation ID differs from the expected ID
  (`agent_conversation_mismatch`), and `saveAGYConversation` records the
  opaque UUID conversation ID plus cumulative usage baseline only after a
  clean, fully cache-measured single-session result, clearing the
  conversation otherwise; `agySnapshot` subtracts that baseline from
  multi-turn resumed results before calling `snapshot`, skips a process-local
  result already accounted for by step deltas, and marks usage partial on
  inconsistent subtractions (`internal/generate/agent_output.go:632-674`,
  `internal/generate/agent_output.go:676-852`). On resumption,
  `invokeWithOptions` masks the conversation ID with
  `observe.SessionLabel` in `ResultError`, fails with
  `agent_conversation_mismatch` unless the parser confirms the requested
  conversation completed, and returns `agent_session_failed` whenever
  `ResultError` is set even if text was produced
  (`internal/generate/executor.go:1017-1045`).
- **Real-time events.** `emit`/`emitUsage` publish `observe.Event`s
  (turn start/complete, tool completed, usage snapshot with cache hit rate)
  while the subprocess is still running
  (`internal/generate/agent_output.go:297-344`).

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
repair via `RepairPrompt`; `RepairPrompt` asks for the complete corrected
entry between the markers when the issues are not a section patch, and
otherwise tells the agent to prefer the section patch and verify only
affected ranges without restarting the initial reading list. There is one
retry with the validator error appended per the AGENT_MECHANISMS universal
guards; otherwise the task fails closed rather than guessing
(`internal/generate/prompt.go:299-305`,
`internal/generate/repair.go:144-187`,
`docs/research/AGENT_MECHANISMS.md:78-84`).

```mermaid
flowchart LR
  subgraph build
    R["Request (prompt.go:24-68)"] --> SP["AgentStaticPrefix / ompReadGuidance (prompt.go:180-214)"]
    R --> TP["TaskPrompt (dynamic tail, diff first)"]
    SP --> AP["AgentPrompt"]
  end
  AP --> EX["Executor: llm.LoopWithOptions tools.go:548-900"]
  EX --> RL["ReadLog delivery tracking (tools.go:114-336)"]
  EX --> RP["reply: ExtractEntry (prompt.go:307-351)"]
  RP -->|external agent stdout| SP2["agentStreamParser (agent_output.go:53-83)"]
  RP --> V["knowledge validation"]
  V -->|issues| RR["planTargetedRepair / RepairPrompt (repair.go:104-206)"]
  RR --> EX
  RR -->|AGY repair conversation| AG["agentSession.agy (executor.go:664-699)"]
  AG --> EX
```
