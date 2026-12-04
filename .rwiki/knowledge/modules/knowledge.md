---
schema: 1
id: modules/knowledge
kind: module
title: internal/knowledge — the entry format, its validation and body parsing
summary: 'Defines what a knowledge entry is: YAML header fields, the closed sets of kinds and bases, line ranges, canonical rendering, the validation issue codes the CLI reports, and the body parser for sections and citations. Read it before changing the entry format, adding a validation rule or touching how sections and citations are extracted.'
tags:
  - entry-format
  - validation
  - citations
  - sections
  - schema
scope:
  - internal/knowledge/**
sources:
  - path: internal/knowledge/entry.go
    lines: 1-5
    hash: edc405c5489ba250
    anchor: ea5e5e104d2ee459
  - path: internal/knowledge/entry.go
    lines: 207-228
    hash: edc405c5489ba250
    anchor: 490a2aa3db666b50
  - path: internal/knowledge/entry.go
    lines: 25-64
    hash: edc405c5489ba250
    anchor: 3cd45f4aee3db659
  - path: internal/knowledge/entry.go
    lines: 66-83
    hash: edc405c5489ba250
    anchor: 3008ba27cafe9411
  - path: internal/knowledge/entry.go
    lines: 163-172
    hash: edc405c5489ba250
    anchor: e3bd1f72584c8885
  - path: internal/knowledge/entry.go
    lines: 188-198
    hash: edc405c5489ba250
    anchor: fda59e2545d4ba3d
  - path: internal/knowledge/entry.go
    lines: 94-100
    hash: edc405c5489ba250
    anchor: 17d41941bb1f200f
  - path: internal/knowledge/entry.go
    lines: 113-135
    hash: edc405c5489ba250
    anchor: 3c0df12494ac6aa2
  - path: internal/knowledge/entry.go
    lines: 137-161
    hash: edc405c5489ba250
    anchor: 4b1c8339b8065d53
  - path: internal/knowledge/entry.go
    lines: 234-263
    hash: edc405c5489ba250
    anchor: 42dd5342bc93846d
  - path: internal/knowledge/entry.go
    lines: 265-278
    hash: edc405c5489ba250
    anchor: 1609618ed3a265b2
  - path: internal/knowledge/entry.go
    lines: 258-259
    hash: edc405c5489ba250
    anchor: 7c6bd57123aafa6f
  - path: internal/knowledge/entry.go
    lines: 280-295
    hash: edc405c5489ba250
    anchor: b8360826db2bd3c2
  - path: internal/knowledge/entry.go
    lines: 230-263
    hash: edc405c5489ba250
    anchor: 809ae8052ac444e9
  - path: internal/knowledge/entry.go
    lines: 297-320
    hash: edc405c5489ba250
    anchor: abdf162684890246
  - path: internal/knowledge/entry.go
    lines: "20"
    hash: edc405c5489ba250
    anchor: a814b28ba9353085
  - path: internal/knowledge/entry.go
    lines: 299-304
    hash: edc405c5489ba250
    anchor: d1cfe21a6909a51d
  - path: internal/knowledge/entry.go
    lines: 323-333
    hash: edc405c5489ba250
    anchor: 635a2483c748f711
  - path: internal/knowledge/entry.go
    lines: 335-367
    hash: edc405c5489ba250
    anchor: 55c811d707527d39
  - path: internal/knowledge/validate.go
    lines: 95-207
    hash: b1578991a8234719
    anchor: 190b8a2ff5cb8043
  - path: internal/knowledge/validate.go
    lines: 135-138
    hash: b1578991a8234719
    anchor: f4fa388d44563076
  - path: internal/knowledge/validate.go
    lines: 129-131
    hash: b1578991a8234719
    anchor: b279182d1c9984cb
  - path: internal/knowledge/body.go
    lines: 98-118
    hash: 5b47818110390e6e
    anchor: ca4199a63f8c6aa9
  - path: internal/knowledge/validate.go
    lines: 200-239
    hash: b1578991a8234719
    anchor: 905e4e84b0f5b717
  - path: internal/knowledge/validate.go
    lines: 242-249
    hash: b1578991a8234719
    anchor: 07d4fe87cf61fe39
  - path: internal/knowledge/validate.go
    lines: 22-49
    hash: b1578991a8234719
    anchor: e1ee6a3fd407e348
  - path: internal/knowledge/body.go
    lines: 27-86
    hash: 5b47818110390e6e
    anchor: f65c98f1f0d41de7
  - path: internal/knowledge/body.go
    lines: 53-78
    hash: 5b47818110390e6e
    anchor: 0eac45ddcd56811b
  - path: internal/knowledge/body.go
    lines: 120-133
    hash: 5b47818110390e6e
    anchor: da83d298afe8acae
  - path: internal/knowledge/body.go
    lines: 166-219
    hash: 5b47818110390e6e
    anchor: ac5bde3be860ae8f
  - path: internal/knowledge/body.go
    lines: 221-260
    hash: 5b47818110390e6e
    anchor: 80bb3f1260a605ab
  - path: internal/knowledge/body.go
    lines: 280-287
    hash: 5b47818110390e6e
    anchor: d261347c823d6ea3
  - path: internal/knowledge/body.go
    lines: 141-145
    hash: 5b47818110390e6e
    anchor: 4c2b6feda1086f47
  - path: internal/knowledge/body.go
    lines: 205-217
    hash: 5b47818110390e6e
    anchor: 56220b796bc62e19
  - path: internal/knowledge/body.go
    lines: 207-210
    hash: 5b47818110390e6e
    anchor: e12b77298a15c73c
  - path: internal/knowledge/validate.go
    lines: 100-105
    hash: b1578991a8234719
    anchor: 9216b37494cff2fd
  - path: internal/knowledge/validate.go
    lines: 65-74
    hash: b1578991a8234719
    anchor: bf2f6c4360b8bf39
related:
  - modules/store
  - modules/plan
  - modules/engine
basis: source
managed: true
origin:
  by: agent:antigravity
  commit: ed9f638a59e37bfc8f6a56535704bd34612e31e0
  at: "2026-12-02T05:10:30Z"
scope_state:
  files: 5
  hash: f5fe55262a63c764
---

## Responsibility

`internal/knowledge` owns RepoWiki's knowledge contract and nothing else: the
entry file format, entry identity, and structural validation. The package
doc comment states that the format is RepoWiki's own and that nothing here
depends on a model or an agent (`internal/knowledge/entry.go:1-5`). File
storage, citation resolution, hashing and freshness live in other packages
(`modules/store`, `modules/evidence`); this package only describes and checks
entries in memory.

## Entry format

An entry is a YAML header followed by a Markdown body. Header fields are
`id`, `kind`, `title`, `summary`, `tags`, `scope`, `sources`, `related`,
`basis`, plus RepoWiki-written `schema`, `managed`, `origin` and
`scope_state` (`internal/knowledge/entry.go:207-228`). `Kinds` is a closed
list of ten kinds — overview, architecture, module, interface, workflow,
invariant, decision, testing, troubleshooting, lesson — and an unknown kind is
a validation error (`internal/knowledge/entry.go:25-64`). `Basis` has four
values: `source`, `documented`, `confirmed`, `inferred`
(`internal/knowledge/entry.go:66-83`); the comment stresses that basis never
upgrades by itself, only a person (or an agent acting on a person's explicit
statement) may mark an entry confirmed.

`Source` sets exactly one of `path`, `url` or `note`, and carries `lines` for
a path (`internal/knowledge/entry.go:163-172`). `Hash` and `Anchor` are
written by RepoWiki and never trusted from a submitter
(`internal/knowledge/entry.go:163-172`).
`Origin` records the producer (`embedded:<model>`, `agent:<name>` or
`human`), the run, HEAD at write time and the timestamp
(`internal/knowledge/entry.go:188-198`).

`Lines` is an inclusive, 1-based range whose zero value means "whole file"
(`internal/knowledge/entry.go:94-100`). `ParseLines` accepts `12`, `12-40`,
`L12` and `L12-L40`, trims spaces, and rejects `0`, reversed and non-numeric
ranges (`internal/knowledge/entry.go:113-135`). The type also marshals to and
parses from both YAML and JSON in those forms
(`internal/knowledge/entry.go:137-161`).

## Parsing and rendering

`Parse` strips a UTF-8 BOM and normalises CRLF (including stray CRs before a
line feed, in a loop, so a rendered entry parses back to the same text), then
requires a leading `---\n` line and a closing `\n---\n` (or a file that ends
with `\n---`), and decodes the header with `KnownFields(true)`, so any unknown
field is an error rather than being silently dropped
(`internal/knowledge/entry.go:234-263`). Every `line N:` in a YAML header error
is renumbered as a line of the entry file — the opening `---` is file line 1 —
by `fileLines`, so one message never mixes the two numberings
(`internal/knowledge/entry.go:265-278`, applied at
`internal/knowledge/entry.go:258-259`). A `mapping values are not allowed`
error, caused by an unquoted value containing `: `, then gains a hint that
names the offending field to quote; the line is already in the error
(`internal/knowledge/entry.go:280-295`). `ErrNoHeader` and the "unterminated
YAML header" error are the two shape errors; a YAML syntax error is wrapped as
"invalid YAML header" (`internal/knowledge/entry.go:230-263`).

`Render` writes the canonical file form: a fixed field order, two-space
indent, a blank line after the closing `---`, and the body trimmed
(`internal/knowledge/entry.go:297-320`). The doc comment promises that
re-rendering an unchanged entry is byte-identical, which is what makes
publication and freshness comparison stable. A zero `Schema` is filled with
`SchemaVersion` (currently 1) on render
(`internal/knowledge/entry.go:20`, `internal/knowledge/entry.go:299-304`).

## Identity

Ids are lowercase segments of `a-z0-9` joined by `-`, `_` or `.`, separated
by `/`, with a length cap of 120 (`internal/knowledge/entry.go:323-333`).
`FileName` maps an id to `<id>.md`, `IDFromFile` maps back and rejects
non-`.md` and ill-formed paths, and `Slugify` derives an id segment from a
title or path (`internal/knowledge/entry.go:335-367`). `Slugify` truncates to
60 characters and trims trailing dashes.

## Validation

`ValidateStructure` checks what can be checked without project files
(`internal/knowledge/validate.go:95-207`): schema version, id (and optionally
that it matches the implied file path), kind, a one-line title of up to 120
runes, a single-paragraph summary of up to 600 runes (a blank line inside
warns), a non-empty body under 128 KB (over 24 KB warns), merge-conflict
markers, an unclosed code fence, basis validity, source shape, scope globs,
related ids and tags.

Three rules carry meaning beyond shape:

- A `decision` entry must be `documented` or `confirmed`; the message says
  intent must not be inferred from code (`internal/knowledge/validate.go:135-138`).
- An unclosed code fence is an error naming the opening body line, because
  Markdown would hide every heading and citation after it from sections and
  `Citations` (`internal/knowledge/validate.go:129-131`,
  `internal/knowledge/body.go:98-118`).
- Every field a submitter controls is scanned by `internal/secrets`
  (id, kind, title, summary, body, tags, scope, related, source paths, URLs
  and notes, and origin); a finding is an error on field `entry` with the rule
  name and a redacted value (`internal/knowledge/validate.go:200-239`).
  RepoWiki-written fields (hashes, anchors, scope_state) are not scanned.

Conflict detection requires both an opening `<<<<<<< ` and a closing
`>>>>>>> ` line, because a bare `=======` is a valid Setext heading underline
(`internal/knowledge/validate.go:242-249`).

`Issue` codes are declared as "part of the CLI contract"
(`internal/knowledge/validate.go:22-49`). Several of them —
`source_missing`, `source_excluded`, `source_lines_out_of_range`,
`citation_unresolved`, `scope_matches_nothing`, `id_duplicate`,
`source_unhashed` — are not emitted by `ValidateStructure` itself; they come
from citation resolution and publication elsewhere. Adding a rule here
without keeping the code list stable breaks consumers that match on codes.

## Body parsing: sections and citations

`Sections` splits the body at ATX headings while ignoring anything inside
fenced code blocks (backtick or tilde); a section runs until the next heading
of the same or a higher level, and the text before the first heading becomes a
section with an empty anchor (`internal/knowledge/body.go:27-86`). Duplicate
headings get `-1`, `-2` suffixes in document order
(`internal/knowledge/body.go:53-78`). `Anchor` is a GitHub-style slug: lower
case letters, digits, `-` and `_` kept, spaces become `-`, everything else
dropped (`internal/knowledge/body.go:120-133`).

`Citations` extracts two forms from non-fenced lines — code spans and relative
Markdown links (`internal/knowledge/body.go:166-219`):

```markdown
`path/to/file.go:40-88`
[label](path/to/file.go#L40-L88)
```

`splitInlineCodeSpans` masks Markdown inline code spans before `linkRe` runs so
code literals such as `` `[%s](%s.md)` `` are never parsed as Markdown links
(`internal/knowledge/body.go:221-260`). HTTP(S), `mailto:`, `#anchor`, and
template/placeholder paths (`%s.md`, `<id>.md`, `{name}.go`, `*.md` via
`isTemplatePath`, `internal/knowledge/body.go:280-287`) are skipped. A citation
is `Explicit` when it carried a line range or was a Markdown link; only
explicit citations must resolve, while bare single-segment dotfiles without a
line range (such as `` `.rwikiignore` `` or `` `.gitignore` ``) are ignored as
ordinary prose unless explicitly cited (`internal/knowledge/body.go:141-145`,
`internal/knowledge/body.go:205-217`). Code-span candidates must contain a `/`
or a `.` to be considered at all (`internal/knowledge/body.go:207-210`).

## Pitfalls and change checklist

- A whole-file citation (no `lines:`) goes stale on any edit of that file;
  prefer 5-80 line ranges around the claim. See `modules/evidence`.
- Bare code spans are silent typos: a path in backticks without a line range
  is accepted, but if the path is wrong it is simply not recorded, and the
  entry loses that evidence without an error.
- `KnownFields(true)` means adding a header field requires a struct field here
  first, or every existing file fails to parse.
- Inserting a second heading with the same text renumbers later duplicate
  anchors, so anchor-based links to a duplicated heading can move.
- `ValidateStructure` is called with the id implied by the file path at
  publication time; the `id_path_mismatch` check is skipped when that
  argument is empty (`internal/knowledge/validate.go:100-105`).
- Body limits: 24 KB warns, 128 KB errors, and an entry that large should be
  split into related entries (`internal/knowledge/validate.go:65-74`).
- A title or summary containing `: ` must be quoted in YAML; the parser
  renumbers the error to a file line and names the field to quote, but cannot
  repair the file.
