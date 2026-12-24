# Knowledge entry format

An entry is one Markdown file with a YAML header. Submit it with
`rwiki submit <file>` (or `-` for stdin); RepoWiki validates it, resolves
its citations, records the current version of every cited file and publishes
it to `.rwiki/knowledge/<id>.md`.

```markdown
---
id: modules/store
kind: module
title: Knowledge store
summary: >-
  Owns the knowledge directory and publishes entry files atomically; read it
  before changing how entries are written or recovered after a crash.
basis: source
tags: [storage, publish]
scope: ["internal/store/**"]
sources:
  - path: internal/store/store.go
    lines: 140-205
related: [architecture, workflows/publish]
---

## Responsibility

Entries are written only through publications
(`internal/store/store.go:140-205`) ...
```

## Header fields

| Field | Required | Meaning |
|---|---|---|
| `id` | no | Stable identifier and file path. Lowercase segments of `a-z0-9` joined by `-`, `_` or `.`, separated by `/`. Derived from kind and title when omitted (`modules/<slug>`, `workflows/<slug>`, `overview`, `architecture`). Keep ids stable: other entries and agents refer to them. |
| `kind` | yes | One of the kinds below. |
| `title` | yes | One line, at most 120 characters. |
| `summary` | yes | One paragraph, at most 600 characters: what it is and when a reader needs it. Search results show it, so make it specific. |
| `basis` | no | What the content rests on: `source`, `documented`, `confirmed` or `inferred` (see `evidence.md`). Omitted means `inferred`: RepoWiki does not silently upgrade an unstated basis. |
| `tags` | no | Up to 16 short search keywords. |
| `scope` | no | Path globs this entry is responsible for (`internal/store/**`; the plan writes the equivalent `/internal/store/`). Used to find the entry for a file and to notice files added or removed later. |
| `sources` | depends | Evidence, at most 128 entries in total (header sources plus citations folded from the body). Each item sets exactly one of `path` (with optional `lines: 12` or `lines: 12-40`), `url` or `note`. `basis: source` needs at least one `path`; `basis: documented` needs the document it was taken from (an ADR, design doc, README or URL), not code alone. |
| `related` | no | Ids of related entries. |

RepoWiki writes `schema`, `managed`, `origin`, `scope_state` and each source's
`hash` and `anchor`. Values you submit for `managed`, `origin`, `scope_state`,
`hash` and `anchor` are ignored; a `schema` value is validated before
anything is stamped, so an unsupported one is rejected with
`schema_unsupported` rather than ignored (leave it out and RepoWiki writes
the current schema).

## Citations in the body

Cite code inline; RepoWiki folds resolvable citations into `sources` (hard
limit 128 total sources per entry; aim for 12–30 cohesive 15–80 line blocks
inside the entry's `scope`, and link other modules via `related:` instead of
re-citing their internal files):

- explicit code span with lines: `` `internal/store/store.go:140-205` ``
- explicit relative Markdown link: `[publish](internal/store/store.go#L140-L205)`
- explicit whole-file link: `[implementation](internal/store/store.go)`;
  it is separate from any line ranges for the same file. For the embedded
  executor it requires the entire current version to be read.
- bare file code span: `` `internal/store/store.go` `` (a file mention when
  more specific ranges exist; otherwise folded only if it resolves at submit time)

Explicit citations (code spans with line ranges and relative Markdown links
outside inline code spans) must resolve to an existing, readable project file
inside the stated lines, or the submission is rejected. Ordinary prose is
ignored: fenced code blocks, Markdown link syntax inside inline code spans
(such as `` `[%s](%s.md)` ``), template/placeholder paths (`%s.md`,
`<id>.md`, `{name}.go`, `*.md`), bare single-segment dotfiles without a
line range (such as `` `.rwikiignore` `` or `` `.gitignore` ``), and
extensionless cross-links to sibling knowledge entry ids (such as
`[fsx](modules/fsx)` — prefer `related:` or inline backticks `` `modules/fsx` ``).
To cite a dotfile explicitly, include a line range (`` `.rwikiignore:1-10` ``),
a Markdown link, or a YAML header `sources:` entry.

Prefer cohesive line ranges of 15–80 lines around the code a claim depends
on: a ranged citation stays fresh when unrelated parts of the file change or
the block moves, whereas a whole-file citation goes stale on any edit. Omit
header `sources:` items that duplicate citations already written in the body.
Cite files that are committed or finished; a file another agent is still
writing makes the entry stale as soon as it changes.

Quote header values that contain `: ` (`title: "Decision: use Go"`), and
close every code fence: an unclosed fence is rejected because it would hide
the rest of the body.

## Kinds

| Kind | Write it for | Must contain |
|---|---|---|
| `overview` | the project as a whole (one entry, id `overview`) | purpose, users, stack, top-level layout, how to build, run and test (cite manifests) |
| `architecture` | system structure (one entry, id `architecture`) | components and boundaries, main data and control flows, dependency direction, cross-cutting concerns |
| `module` | one module, package or component | responsibility, key files and types (cited), how it interacts with others, extension points, pitfalls |
| `interface` | a public API, CLI, protocol, schema or cross-module contract | inputs, outputs, errors, stability guarantees, main callers |
| `workflow` | an important runtime or business flow | ordered steps, each citing the code that performs it |
| `invariant` | a rule the code must keep true | the rule, where it is enforced (cited), how a change is verified (test) |
| `decision` | a design decision | context, decision, consequences; basis must be `documented` (cite the ADR, design doc or commit) or `confirmed` |
| `testing` | how the project is tested | layout, commands, fixtures, how to verify a change |
| `troubleshooting` | a known failure mode | symptom, cause, diagnosis, fix |
| `lesson` | a verified engineering lesson | what happened, the evidence, what to do differently |

## Size

Aim for 300-1500 words per entry and use `##` sections: agents read entries
section by section, so each section should make sense on its own. Bodies over
24 KB draw a warning and over 128 KB are rejected; split large topics into
several entries linked with `related`.

## Rejected content

Submissions are rejected for: unknown kind or basis, invalid id, missing
title or summary, empty body, citations that do not resolve, citations of
excluded or secret files (`.env`, keys, credentials, generated directories,
paths excluded by the project configuration), anything that looks like a
credential, unresolved merge conflict markers, a `decision` without a
documented or confirmed basis, `basis: confirmed` without `--confirmed`, and
an unclosed code fence.

Links to entries the plan will create (`related: [architecture]` before the
architecture entry exists) are accepted silently; other unknown ids draw a
warning.
