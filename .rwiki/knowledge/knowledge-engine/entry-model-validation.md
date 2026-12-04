---
schema: 1
id: knowledge-engine/entry-model-validation
kind: interface
title: Entry Schema, Sections & Validation
summary: 'The knowledge-entry contract: a Markdown file with a YAML header (SchemaVersion 1), closed Kinds and Basis values, Source exactly-one semantics, the byte-identical Render/Parse round-trip, the body''s ATX section and citation model, and ValidateStructure''s issue codes, size limits, secret scan and conflict-marker check. Read it before changing the entry format, header fields, or CLI validation behavior.'
tags:
  - knowledge
  - entry
  - schema
  - validation
  - citation
  - yaml
scope:
  - /internal/knowledge/
sources:
  - path: internal/knowledge/entry.go
    lines: 19-37
    hash: edc405c5489ba250
    anchor: 5b6b0251147a0449
  - path: internal/knowledge/entry.go
    lines: 335-344
    hash: edc405c5489ba250
    anchor: a0836a0bf234890e
  - path: internal/knowledge/entry.go
    lines: 1-5
    hash: edc405c5489ba250
    anchor: ea5e5e104d2ee459
  - path: internal/knowledge/entry.go
    lines: 19-21
    hash: edc405c5489ba250
    anchor: cc651bf8433f6b76
  - path: internal/knowledge/validate.go
    lines: 97-99
    hash: b1578991a8234719
    anchor: 0528be72d174613f
  - path: internal/knowledge/entry.go
    lines: 26-64
    hash: edc405c5489ba250
    anchor: 2031901cb60f287f
  - path: internal/knowledge/entry.go
    lines: 66-92
    hash: edc405c5489ba250
    anchor: d1107cb120073f36
  - path: internal/knowledge/validate.go
    lines: 135-138
    hash: b1578991a8234719
    anchor: f4fa388d44563076
  - path: internal/knowledge/entry.go
    lines: 94-135
    hash: edc405c5489ba250
    anchor: 239599d58d7d23ac
  - path: internal/knowledge/entry.go
    lines: 140-161
    hash: edc405c5489ba250
    anchor: 300f2adf18753778
  - path: internal/knowledge/entry.go
    lines: 163-172
    hash: edc405c5489ba250
    anchor: e3bd1f72584c8885
  - path: internal/knowledge/entry.go
    lines: 188-198
    hash: edc405c5489ba250
    anchor: fda59e2545d4ba3d
  - path: internal/knowledge/entry.go
    lines: 200-205
    hash: edc405c5489ba250
    anchor: a3724cf776dde821
  - path: internal/knowledge/entry.go
    lines: 207-228
    hash: edc405c5489ba250
    anchor: 490a2aa3db666b50
  - path: internal/knowledge/entry.go
    lines: 323-332
    hash: edc405c5489ba250
    anchor: 02636c19d6a28ba4
  - path: internal/knowledge/entry.go
    lines: 346-367
    hash: edc405c5489ba250
    anchor: 30b35b6aa7ad7082
  - path: internal/knowledge/entry.go
    lines: 297-321
    hash: edc405c5489ba250
    anchor: 7abe6e93aa8db2da
  - path: internal/knowledge/entry.go
    lines: 233-263
    hash: edc405c5489ba250
    anchor: 06e05f4197ce6c2d
  - path: internal/knowledge/entry.go
    lines: 265-295
    hash: edc405c5489ba250
    anchor: b96e5999bbeef83d
  - path: internal/knowledge/body.go
    lines: 11-87
    hash: e2116f4a80ea6aa0
    anchor: 7f202c9c015223c0
  - path: internal/knowledge/body.go
    lines: 89-119
    hash: e2116f4a80ea6aa0
    anchor: dc5fce3c2b15f9f0
  - path: internal/knowledge/body.go
    lines: 121-134
    hash: e2116f4a80ea6aa0
    anchor: da83d298afe8acae
  - path: internal/knowledge/body.go
    lines: 73-79
    hash: e2116f4a80ea6aa0
    anchor: 23bedddb629aa7fb
  - path: internal/knowledge/body.go
    lines: 136-227
    hash: e2116f4a80ea6aa0
    anchor: d8557f7df73b5f65
  - path: internal/knowledge/body.go
    lines: 229-286
    hash: e2116f4a80ea6aa0
    anchor: f9aae586ea5ef504
  - path: internal/knowledge/body.go
    lines: 142-144
    hash: e2116f4a80ea6aa0
    anchor: aa87a80ab67df1ba
  - path: internal/knowledge/body.go
    lines: 293-357
    hash: e2116f4a80ea6aa0
    anchor: 8f861fd21d5dcf23
  - path: internal/knowledge/body.go
    lines: 288-317
    hash: e2116f4a80ea6aa0
    anchor: 487d1aa53bdcb3e6
  - path: internal/knowledge/validate.go
    lines: 93-134
    hash: b1578991a8234719
    anchor: 2fdd0f62907d6d58
  - path: internal/knowledge/validate.go
    lines: 12-48
    hash: b1578991a8234719
    anchor: 0ad721ab4fdd10c9
  - path: internal/knowledge/validate.go
    lines: 139-205
    hash: b1578991a8234719
    anchor: 48457971d6a74f5e
  - path: internal/knowledge/validate.go
    lines: 65-74
    hash: b1578991a8234719
    anchor: bf2f6c4360b8bf39
  - path: internal/knowledge/validate.go
    lines: 200-238
    hash: b1578991a8234719
    anchor: f2c7310b00606a26
  - path: internal/knowledge/validate.go
    lines: 240-249
    hash: b1578991a8234719
    anchor: e7d238d08ff0a647
  - path: internal/knowledge/validate.go
    lines: "21"
    hash: b1578991a8234719
    anchor: 001f32e16ee6af67
  - path: internal/knowledge/validate.go
    lines: 209-212
    hash: b1578991a8234719
    anchor: 63fc279959995d65
  - path: internal/knowledge/entry.go
    lines: 236-240
    hash: edc405c5489ba250
    anchor: b0eb9d1551cab812
  - path: internal/knowledge/entry.go
    lines: 255-260
    hash: edc405c5489ba250
    anchor: 8e42a6760012b77e
  - path: internal/knowledge/body.go
    lines: 99-101
    hash: e2116f4a80ea6aa0
    anchor: 72e3b6aa6a01c544
  - path: internal/knowledge/validate.go
    lines: 129-131
    hash: b1578991a8234719
    anchor: b279182d1c9984cb
related:
  - modules/knowledge
  - modules/store
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:02:28Z"
scope_state:
  files: 5
  hash: f5fe55262a63c764
---

## Responsibility

An entry is a Markdown file under `.rwiki/knowledge/<id>.md` (`FileName`,
`internal/knowledge/entry.go:335-344`) with a YAML header parsed by
`Parse` and checked by `ValidateStructure`. The package owns the whole
contract; nothing here depends on a model or agent
(`internal/knowledge/entry.go:1-5`).

## Header fields and id rules

`SchemaVersion` is 1; an entry with a nonzero `schema` that differs is a
`schema_unsupported` error (`internal/knowledge/entry.go:19-21`,
`internal/knowledge/validate.go:97-99`). `Kinds` is a closed set of ten
values with one-line purposes; any other kind is `kind_invalid`
(`internal/knowledge/entry.go:26-64`).

`Basis` has four values — `source`, `documented`, `confirmed`,
`inferred` — and the type comment states it never upgrades by itself: only
a person (or an agent acting on a person's explicit statement) may mark an
entry confirmed (`internal/knowledge/entry.go:66-92`). A `decision` entry
must rest on `documented` or `confirmed` basis, else `decision_needs_record`
(`internal/knowledge/validate.go:135-138`).

`Lines` is an inclusive, 1-based range; the zero value means whole file.
`ParseLines` accepts `"12"`, `"12-40"`, and `L`-prefixed forms, rejects
`from < 1` and `to < from` (`internal/knowledge/entry.go:94-135`); YAML and
JSON unmarshaling accept bare numbers or strings
(`internal/knowledge/entry.go:140-161`).

`Source` sets exactly one of `Path`, `URL`, `Note` plus `Lines` on path
sources; `Hash` and `Anchor` are written by RepoWiki and never trusted from
a submitter (`internal/knowledge/entry.go:163-172`). `Origin` records
`By` (`embedded:<model>`, `agent:<name>`, `human`), `Run`, `Commit` and
RFC 3339 `At` (`internal/knowledge/entry.go:188-198`); `ScopeState`
snapshots scope file membership for drift detection
(`internal/knowledge/entry.go:200-205`).

The `Entry` struct carries `Managed` — managed entries may be rewritten by
RepoWiki when stale, unmanaged (human-curated) ones are only flagged
(`internal/knowledge/entry.go:207-228`). Entry ids match `idPattern`
(lowercase `a-z0-9` segments joined by `-`, `_` or `.`, separated by `/`),
capped at `MaxIDLength` 120 bytes; `ValidID` enforces both
(`internal/knowledge/entry.go:323-332`). `Slugify` turns titles into id
segments, truncating at 60 characters
(`internal/knowledge/entry.go:346-367`).

## Canonical round-trip and diagnostics

`Render` writes the canonical form with fixed field order so a rewrite of
an unchanged entry is byte-identical; a zero `Schema` is defaulted to
`SchemaVersion` before encoding (`internal/knowledge/entry.go:297-321`).
`Parse` strips BOM, normalizes CRLF to LF, splits at `\n---\n` (or a
trailing `\n---`), decodes with `KnownFields(true)` so unknown header keys
fail hard, and errors if the file does not start with `---`
(`internal/knowledge/entry.go:233-263`). On a YAML "mapping values are not
allowed" error, `fileLines` renumbers header-line references into whole-file
line numbers and `yamlHint` names the offending field and suggests quoting,
e.g. `title: "Decision: use Go"` (`internal/knowledge/entry.go:265-295`).

## Section and citation model

`Sections` splits a body at ATX headings found outside fenced code blocks;
a section runs until the next heading of the same or higher level. The
preamble before the first heading becomes a section with empty `Anchor`
(`internal/knowledge/body.go:11-87`). `UnclosedFence` returns the body line
of a never-closed ``` ``` ``` or `~~~` fence, or 0 — Markdown treats
everything after it as code, hiding later headings and citations
(`internal/knowledge/body.go:89-119`). `Anchor` produces GitHub-style
slugs (lowercase, spaces to `-`, other punctuation dropped), and duplicate
slugs get `-2`, `-3` suffixes within the body
(`internal/knowledge/body.go:121-134`, `internal/knowledge/body.go:73-79`).

`Citations` extracts references from code spans matching `path:12[-40]`
(`citeRe`) and from relative Markdown links with `#L12[-L40]` fragments
(`linkRe`, `linkTargetRe`); fenced code is skipped, and link syntax inside
inline code spans is treated as literal code via `splitInlineCodeSpans`
(`internal/knowledge/body.go:136-227`, `internal/knowledge/body.go:229-286`).
Skips: template placeholders containing `*?<>{}$` or printf verbs
(`%s.md`, `api.go:%s`) via `isTemplatePath`, IP and network host:port
spans (`127.0.0.1:8080`, `nacos.internal:8848`) via `isNetworkHostPort`,
and bare single-segment dotfiles without a line range (`.gitignore`) unless
cited explicitly. A `Citation` is `Explicit` when it carried a range or was
a Markdown link; explicit citations must resolve, bare code spans need not
(`internal/knowledge/body.go:142-144`, `internal/knowledge/body.go:293-357`).
`IsEntryIDLink` distinguishes cross-links to sibling entry ids
(overview/architecture/testing, or the kind prefixes `modules/`,
`workflows/`, `interfaces/`, `invariants/`, `decisions/`,
`troubleshooting/`, `lessons/`) from source-file paths
(`internal/knowledge/body.go:288-317`).

## ValidateStructure

`ValidateStructure(e, wantID)` checks everything that does not need project
files; `wantID` (implied by the file path) must equal `e.ID`
(`internal/knowledge/validate.go:93-134`). Checks and their codes
(`internal/knowledge/validate.go:12-48`,
`internal/knowledge/validate.go:139-205`):

- id vs `wantID` mismatch → `id_path_mismatch`; kind → `kind_invalid`; title
  one line of ≤120 runes; summary ≤600 runes, multi-paragraph is a warning;
  basis → `basis_invalid`.
- Body: empty → `body_invalid`; >24 KiB → `body_too_large` warning, >128 KiB
  error ("entries are meant to be read piecemeal by agents; a huge entry
  defeats progressive loading", `internal/knowledge/validate.go:65-74`).
- Merge conflicts → `merge_conflict_markers`; `UnclosedFence` > 0 →
  `body_invalid` naming the fence line.
- Sources: at most 64; exactly one of path/url/note; a path must be clean,
  repository-relative and slash-separated (`fsx.Clean`, not `.`); `lines`
  only on path sources; URLs must be http(s) → `source_invalid`. Basis
  `source` needs ≥1 path source, `documented` needs any source
  (`source_required`); `inferred` with none is a warning only.
- Scope globs must compile (`fsx.CompileGlob`); `related` entries must be
  valid ids and not the entry's own id; tags ≤16, each ≤40 characters with
  no spaces or commas.
- `secretText` joins every submitter-controlled field (id, kind, title,
  summary, body, tags, scope, related, source paths/URLs/notes, origin)
  one per line for `secrets.Scan`; RepoWiki-written fields (hashes,
  anchors, `scope_state`) are excluded because they are computed from file
  contents → `secret_detected`
  (`internal/knowledge/validate.go:200-238`).
- Conflict detection requires both a `<<<<<<< ` and a `>>>>>>> ` line; a
  lone `=======` is a valid Setext heading underline
  (`internal/knowledge/validate.go:240-249`).

Issue codes are part of the CLI contract (`internal/knowledge/validate.go:21`),
so renaming one breaks external consumers. `Issues.HasErrors` drives whether
an entry is publishable; warnings (`summary_invalid` on multi-paragraph,
inferred-without-sources, body >24 KiB) do not block.

```mermaid
flowchart LR
  F[".rwiki/knowledge/&lt;id&gt;.md"] --> P["Parse (entry.go:234-263)"]
  P --> E["Entry"]
  E --> V["ValidateStructure (validate.go:95-207)"]
  V --> I["Issues (CLI contract codes)"]
  E --> B["Sections / Citations / UnclosedFence (body.go)"]
  B --> V
  E --> R["Render byte-identical (entry.go:299-321)"]
  R --> F
```

## Pitfalls

- `Hash`/`Anchor` in `Source` and the whole `ScopeState` are
  RepoWiki-written; submit values are ignored at publish time, but
  validation of a rendered file re-reads them as data, not trust
  (`internal/knowledge/entry.go:163-172`, `internal/knowledge/validate.go:209-212`).
- CRLF and BOM must keep being normalized in `Parse` or the Render/Parse
  byte-identity promise breaks on Windows-authored files
  (`internal/knowledge/entry.go:236-240`).
- `KnownFields(true)` means adding a header field requires updating both
  `Entry` and every tool that renders headers — extra keys are parse
  errors, not ignored
  (`internal/knowledge/entry.go:255-260`).
- An unclosed fence is a `body_invalid` error, not a cosmetic one, because
  everything after it is invisible to sections and citations
  (`internal/knowledge/body.go:99-101`, `internal/knowledge/validate.go:129-131`).
