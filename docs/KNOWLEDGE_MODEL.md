# Knowledge model

RepoWiki's knowledge contract is its own: typed entries stored as Markdown
files with a YAML header, one file per entry, under
`<project>/.rwiki/knowledge/<id>.md`. The contract is defined in
`internal/knowledge` (`entry.go`, `validate.go`, `body.go`) and is independent
of any model, agent or harness. The entry-writing guide given to agents is
`skills/rwiki/references/entry-format.md` (also `rwiki help entry`).

## Why files, not a database

Entries are the product: people review them in pull requests, agents read
them with ordinary tools, and teams share them through version control. A
Markdown file per entry gives line-level diffs, merge conflict visibility and
zero tooling requirements. Everything derived from the files (the search
index, freshness results) is recomputed per process; see
[ADR-0002](adr/0002-files-as-the-knowledge-store.md) and
[BENCHMARKS.md](BENCHMARKS.md).

## An entry

```markdown
---
schema: 1
id: modules/store
kind: module
title: Knowledge store
summary: Owns the knowledge directory and publishes entry files atomically.
tags: [storage, publish]
scope: ["internal/store/**"]
sources:
  - path: internal/store/store.go
    lines: 140-205
    hash: 3f1c9a0d6b2e4471        # written by RepoWiki
    anchor: a90c55e1f2d3b804      # written by RepoWiki
related: [architecture]
basis: source
managed: true                   # written by RepoWiki
origin:                         # written by RepoWiki
  by: agent:codex
  commit: 2d1952c...
  at: "2026-12-01T11:00:17Z"
scope_state: {files: 4, hash: 9e1d...}   # written by RepoWiki
---

## Responsibility

Entries are written only through publications
(`internal/store/store.go`) ...
```

## Identity

| Rule | Where |
|---|---|
| `id` is the file path without `.md`: lowercase segments of `a-z0-9` joined by `-`, `_` or `.`, separated by `/` | `knowledge.ValidID`, `entry.go` |
| An id never contains `..`, absolute paths or backslashes, so it cannot address a file outside the knowledge directory | `ValidID`; tested in `tests/e2e` (`TestSecurityBoundaries`) |
| Omitted ids are derived from kind and title: `overview`, `architecture`, `modules/<slug>`, `workflows/<slug>`, ... | `engine/submit.go` |
| Ids are stable: planned entries use deterministic ids (`modules/<dir-derived-name>`), so regeneration replaces rather than duplicates | `internal/plan/layout.go` (`assignIDs`) |

## Kinds

The set is closed; an unknown kind is a validation error.

| Kind | Purpose |
|---|---|
| `overview` | what the project is, its stack and its main parts (one entry, id `overview`) |
| `architecture` | system structure, module boundaries and main data flows (one entry, id `architecture`) |
| `module` | one module's responsibility, key files and mechanisms |
| `interface` | a public API, CLI, protocol or cross-module contract |
| `workflow` | an important runtime or business flow, step by step |
| `invariant` | a rule the code must keep true, and where it is enforced |
| `decision` | a confirmed design decision and its recorded rationale |
| `testing` | how the project is tested and how to verify a change |
| `troubleshooting` | a known failure mode and how to diagnose it |
| `lesson` | a verified engineering lesson learned while working here |

## Basis: facts, documents, confirmations, inference

Every entry declares what its content rests on. The value never upgrades by
itself.

| Basis | Meaning | Enforced rule |
|---|---|---|
| `source` | derived from the project's own code, configuration or tests | needs at least one file source (`source_required`) |
| `documented` | taken from project prose: ADRs, design docs, READMEs, commit messages | needs a source naming the document it rests on, code alone is not enough (`source_required`); may describe intent or history rather than behaviour, so agents are told to say "the design doc states" |
| `confirmed` | a maintainer confirmed it | accepted only with `submit --confirmed` (`basis_invalid` otherwise) |
| `inferred` | synthesis without direct citation support | allowed; no sources at all draws a warning (`source_required`, warning), and results flag it as inference |

A `decision` must have basis `documented` or `confirmed`
(`decision_needs_record`): RepoWiki does not accept design rationale invented
from code. The prompts and the skill tell writers to state "the rationale is
not recorded" instead of guessing. Inside a body, facts carry citations and
inference is worded as inference; this is guidance, not machine-checked.

Non-source evidence (session logs, issue text, chat) is recorded as a `url`
or `note` source. Such sources are shown as `external` and are never counted
as checkable evidence: an entry whose only sources are external is `unknown`.

## Sources and versions

A source sets exactly one of `path` (optionally with `lines`), `url` or
`note`. On submission RepoWiki:

1. resolves every explicit inline citation in the body (code spans with line
   ranges such as `` `path:12-40` `` and relative Markdown links such as
   `[text](path#L12-L40)` outside inline code spans) plus any bare file code
   span that already resolves on disk at submit time, and folds them into
   `sources` (`engine/submit.go`, `knowledge/body.go`). Ordinary prose is
   ignored: fenced code blocks, Markdown link syntax inside inline code spans
   (e.g. `` `[%s](%s.md)` ``), template/placeholder targets (`%s.md`,
   `<id>.md`, `{name}.go`, `*.md`), and bare single-segment dotfiles without a
   line range (e.g. `` `.rwikiignore` ``, `` `.gitignore` ``). On subsequent
   `verify` passes (`evidence.Checker.Resolve`), only explicit citations trigger
   `source_unhashed` warnings, so creating a file later whose name appeared in
   historical bare prose does not retroactively invalidate untouched entries;
2. rejects citations that do not resolve, point outside the project, go
   through any symbolic link, target excluded, internal (`.rwiki/`, legacy
   `.repowiki/`, `.git/`, etc.) or secret files, or reach past the end of the
   file;
3. stamps each file source with `hash` (truncated SHA-256 of the file) and,
   for line ranges, `anchor` (a rolling hash of the cited lines after
   trailing-whitespace and line-ending normalisation; `internal/evidence/anchor.go`);
4. records `origin` (who, run, `HEAD` commit, time) and `scope_state` (count
   and hash of the files matching `scope`).

Values a submitter provides for `hash`, `anchor`, `origin`, `managed` and
`scope_state` are ignored and recomputed. `schema` is different: an absent
value is filled with the current schema, and any other value is validated
before anything is stamped (`schema_unsupported`), not ignored.

## Freshness

Freshness is computed on every read from the current files, including
uncommitted edits; nothing is cached across processes
(`internal/evidence/freshness.go`).

Per source:

| State | Condition |
|---|---|
| `ok` | file hash unchanged |
| `in_place` | file changed, cited block unchanged at the same lines |
| `moved` | cited block found unchanged at other lines (nearest occurrence) |
| `changed` | file changed and the cited block (or the whole file, if no range) is gone |
| `missing` | file deleted, renamed or unreadable |
| `excluded` | file is now off limits by policy (security hard limit or Universal Ignore Policy Engine) |
| `unhashed` | no recorded version (hand-written entry file) |
| `external` | `url` or `note`: not checkable |

Per entry: `stale` if any source is `changed`, `missing`, or `excluded` (all
three appear in `StaleSources()` / `staleSources`); otherwise `unknown` if
there is no file source or any source is `unhashed`; otherwise `fresh`.
Marking `SourceExcluded` as `stale` — combined with `rwiki verify` reporting
`source_excluded` as an integrity error — ensures that newly ignored or newly
forbidden files immediately invalidate existing citations rather than leaving
entries in `unknown`. Independently, *drift* reports that the set of files
under `scope` changed since the entry was written (files added or removed);
drift does not make an entry stale but makes the planner schedule an `extend`
task.

Freshness answers "did the evidence change", not "is the entry complete or
correct". Source files remain the final authority; every retrieval result
carries the state so an agent can decide how much to trust it.

## Managed and curated entries

`managed: true` entries (the default for generated and agent-submitted
entries) may be rewritten by `rwiki update` when stale. Entries submitted
with `--curated`, or written by a person (`--by human`), are `managed: false`:
RepoWiki flags them when stale but never rewrites them automatically, and
replacing one through `submit` requires `--force`.

## Relations

`related` lists other entry ids. Ids that do not exist are a warning from
`verify`. Relations are used for navigation and for planning (the
architecture task lists the module entries it builds on); RepoWiki does not
maintain a graph store.

## Validation

`rwiki submit` and `rwiki verify` share the structural rules
(`internal/knowledge/validate.go`): header fields, limits, citations, scope
globs, related ids and credentials. The credential scan covers the whole
entry: every header field a submitter controls (title, summary, source paths,
notes and URLs, tags, scope, related, origin) and the body, so a secret
cannot enter through a field nobody screens. They differ in what they do with
evidence that no longer resolves: `submit` refuses it (an entry must be
stamped against the files as they are), while `verify` accepts a relocated
block at its anchor-found lines and reports evidence that resolved once and
has since changed or disappeared as staleness (`stale`, failing only with
`--strict`). A reference that never resolved, or any file source that is now
excluded by ignore or security policy (`source_excluded`, including `.rwiki/`
and legacy `.repowiki/`), is an integrity error in both (exit 1).
Issue codes are stable and appear in JSON output:

`schema_unsupported`, `id_invalid`, `id_path_mismatch`, `kind_invalid`,
`title_invalid`, `summary_invalid`, `body_invalid`, `body_too_large`,
`basis_invalid`, `decision_needs_record`, `source_required`, `source_invalid`,
`source_missing`, `source_excluded`, `source_lines_out_of_range`,
`citation_unresolved`, `scope_invalid`, `scope_matches_nothing`,
`related_invalid`, `tags_invalid`, `merge_conflict_markers`,
`secret_detected`, `parse_failed`, `id_duplicate`, `source_unhashed`.

Limits: title ≤ 120 characters, summary ≤ 600 characters, up to 16 tags,
at most 64 sources (recorded sources plus citations folded from the body),
body warning above 24 KB and rejection above 128 KB.

## What is shared and what stays local

| Data | Location | In version control |
|---|---|---|
| Entries | `<project>/.rwiki/knowledge/*.md` | yes (intended) |
| Project configuration (`language`, `exclude`/`include`, `ignore_files`, `modules`) | `<project>/.rwiki/config.yaml` | yes |
| Transient publication state | `<project>/.rwiki/.txn/` | no (`.rwiki/.gitignore`) |
| Run records, hook journal, auto-update log | `$RWIKI_HOME/worktrees/<name>-<hash>/` (default `~/.local/state/rwiki`) | no |
| User configuration (`default_executor`, named `executors:` profiles, budgets, legacy `model`/`agents`) | `<UserConfigDir>/rwiki/config.yaml` (Linux `~/.config/rwiki/config.yaml`, macOS `~/Library/Application Support/rwiki/config.yaml`); `RWIKI_CONFIG` / `RWIKI_HOME` override it | no |

`rwiki init --private` keeps `.rwiki/` out of version control via
`.git/info/exclude` for people who want local-only knowledge.

Because entries are committed, every branch and worktree carries its own
version of the knowledge, and freshness is always evaluated against the
checked-out files. Merge conflicts in entries are ordinary text conflicts;
an entry with conflict markers fails validation (`merge_conflict_markers`).

## Versioning

`schema: 1` is written into every entry. A build rejects entries with a
newer schema (`schema_unsupported`) instead of misreading them. Format
changes that older builds cannot read will bump the schema; readers keep
accepting older schemas.
