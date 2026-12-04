# Product vision

**RepoWiki: an agent-native repository knowledge engine.**

> A local-first repository knowledge engine that helps coding agents build,
> maintain, verify, and progressively load project knowledge.

## The problem

Coding agents are good at reading code and bad at remembering it. In real
work on a large repository:

1. Every new session starts from zero and re-reads the same files to find out
   how the project fits together.
2. That rediscovery costs tokens and time on every task, and the context it
   consumes is not available for the task itself.
3. Long tasks and later sessions cannot reuse what an earlier session learned.
4. Architecture, invariants and design decisions are spread over many files,
   commits and documents; some are recorded nowhere.
5. The project keeps changing, so any notes go stale silently.
6. Different agents and harnesses (Codex, Claude Code, OpenCode, OMP, Cursor,
   Antigravity, CI jobs) cannot share what one of them learned.

Documentation generators (DeepWiki-style wikis) produce pages for people to
browse. They do not tell an agent which page is still true, do not let it
load one section at a time, and are not maintained as the code changes.
Repository packers (Repomix and similar) put everything into one prompt,
which is the cost the agent was trying to avoid.

## What RepoWiki is

A small, local tool that keeps **typed, evidence-linked knowledge** about a
repository next to the code and serves it to agents **in small, verified
pieces**:

- **Typed entries**: overview, architecture, modules, interfaces, workflows,
  invariants, decisions, testing, troubleshooting, lessons. Each entry has a
  stable id, a declared basis (source, documented, confirmed, inferred) and
  citations of the files it rests on.
- **Freshness you can check**: every cited file and line block is hashed when
  the entry is written; every query reports `fresh`, `stale` or `unknown`
  from the current files, including uncommitted edits, on any branch.
- **Progressive loading**: overview → search → read one section → check the
  sources. Every step is budgeted; nothing is injected into prompts
  automatically.
- **Maintained, not regenerated**: a deterministic planner turns missing,
  stale and drifted knowledge into small tasks; an interactive coding agent
  using the `rwiki` Skill, a configured Agent CLI profile (`codex`, `omp`,
  `claude`, `opencode`, `agy`, `cursor`), or a Direct API profile
  (`openai-chat` / `openai-responses`) can do them; RepoWiki validates and
  publishes the result atomically.
- **Shared**: knowledge is plain Markdown in `.rwiki/knowledge/`, reviewed
  and versioned with the code, readable by every agent through one CLI
  (`rwiki`) and one Agent Skill (`rwiki`).

## Principles

| Principle | Meaning in practice |
|---|---|
| Source code is the final authority | Knowledge points to code and says what must stay true; agents verify against source. Missing or stale knowledge never blocks work. |
| Evidence over eloquence | Claims cite files and lines; submissions with unresolvable or policy-excluded citations are rejected; facts, documented intent, confirmed decisions and inference are labelled differently. No invented design rationale. |
| Local-first, private by default | No service, no telemetry, nothing sent anywhere unless the user runs generation with an executor profile they configured; universal ignore rules and non-overridable secret hard limits keep sensitive files out of reads and citations. |
| Agent- and model-agnostic | `rwiki` CLI + JSON + a standard Agent Skill; works with any agent that can run a shell command, plus named Agent CLI and vendor-decoupled Direct API profiles (`openai-chat` and `openai-responses`). |
| Deterministic where possible | Planning, freshness, ignore-policy evaluation, validation and ranking are algorithms; models only write and revise prose. |
| Cheap to adopt | One static binary (`rwiki`), one `rwiki init`, one global skill install. |

## Users and scenarios

| User | Scenario |
|---|---|
| A developer with a coding agent | Install once; in any repository the agent runs `rwiki overview` and `rwiki search` before exploring, reads one section instead of twenty files, and refreshes stale entries after finishing a change. |
| A team | Commit `.rwiki/knowledge/`; review knowledge changes in pull requests; every teammate's agent starts from the same verified map. |
| CI / unattended | `rwiki verify --strict` gates stale knowledge; `rwiki update --executor <profile>` refreshes it under a request and token budget with honest metering. |
| Multi-repository products | `rwiki workspace` groups repositories; each keeps its own knowledge, with optional cross-repository entries. |

## Non-goals

- A documentation website generator. (`export` writes Markdown or JSON that
  other tools can publish.)
- A general coding-agent harness, an MCP server or a daemon.
- Embeddings, vector databases or knowledge graphs, unless experiments show
  that lexical retrieval over typed entries fails for real tasks
  ([ADR-0003](adr/0003-in-memory-bm25f-no-embeddings.md)).
- Replacing reading the code. RepoWiki shortens the path to the right code.

## Success criteria

RepoWiki is worth using on a project when, measured against an agent reading
source directly ([EVALUATION.md](EVALUATION.md)):

- tasks are at least as correct;
- the agent reads materially less source and spends fewer input tokens per
  task after the knowledge exists;
- the one-time generation cost and the per-change maintenance cost are
  recovered within a small number of sessions;
- stale knowledge is flagged before it misleads.

It is not worth it for small projects an agent can read in a few calls; the
planner deliberately produces almost nothing for them.

## Position among existing projects

Surveyed in [research/OSS_SURVEY.md](research/OSS_SURVEY.md). The closest
project, OpenWiki, shares the per-evidence hash and section retrieval ideas;
RepoWiki differs in its fixed typed-entry taxonomy with basis labels, a
freshness state exposed on every result, a deterministic planner and
validation gate for any producer, and a single static binary with no
runtime. Embedding-based wiki generators (DeepWiki-open), repository packers
(Repomix, gitingest) and symbol servers (Serena) solve neighbouring problems
and can be used alongside it.
