---
schema: 1
id: modules/evidence
kind: module
title: internal/evidence — freshness, anchors and citation stamping
summary: Decides whether a knowledge entry is still fresh by comparing recorded content hashes and line-range anchors against current files, and stamps a submission's sources. Read it before changing freshness states, source resolution, or how body citations become sources.
tags:
  - freshness
  - hashing
  - anchors
  - citations
  - verify
scope:
  - internal/evidence/**
sources:
  - path: internal/evidence/anchor.go
    lines: 1-4
    hash: b2216e4eff27c0a2
    anchor: 17bbddfd1378a175
  - path: internal/evidence/freshness.go
    lines: 17-30
    hash: 02a7b73c9fc28514
    anchor: f209a01fb6f0bb3e
  - path: internal/evidence/freshness.go
    lines: 32-42
    hash: 02a7b73c9fc28514
    anchor: e25094bef0a67653
  - path: internal/evidence/freshness.go
    lines: 138-164
    hash: 02a7b73c9fc28514
    anchor: 0a8f6b74d4e7c8c9
  - path: internal/evidence/freshness.go
    lines: 68-78
    hash: 02a7b73c9fc28514
    anchor: a76852b63adc3bd4
  - path: internal/fsx/root.go
    lines: 398-403
    hash: 147e4a3d2a8adf99
    anchor: f4a4f29e9749b8c9
  - path: internal/evidence/freshness.go
    lines: "115"
    hash: 02a7b73c9fc28514
    anchor: 7116ebbdbe2338ca
  - path: internal/evidence/anchor.go
    lines: 11-58
    hash: b2216e4eff27c0a2
    anchor: 571890b14acdf996
  - path: internal/evidence/freshness.go
    lines: 186-208
    hash: 02a7b73c9fc28514
    anchor: 1a6a1585ce427d5d
  - path: internal/evidence/anchor.go
    lines: 71-100
    hash: b2216e4eff27c0a2
    anchor: b1476374ce21c00f
  - path: internal/evidence/anchor.go
    lines: 97-98
    hash: b2216e4eff27c0a2
    anchor: f0f4f8d1f7f94aef
  - path: internal/evidence/anchor.go
    lines: 19-21
    hash: b2216e4eff27c0a2
    anchor: faf80634380311be
  - path: internal/evidence/freshness.go
    lines: 99-122
    hash: 02a7b73c9fc28514
    anchor: b7c439cf8245c118
  - path: internal/evidence/freshness.go
    lines: 260-310
    hash: 02a7b73c9fc28514
    anchor: e8c5bafa36666441
  - path: internal/evidence/freshness.go
    lines: 262-277
    hash: 02a7b73c9fc28514
    anchor: c031093778076ebc
  - path: internal/engine/submit.go
    lines: 191-207
    hash: 04100c84c3e6fb72
    anchor: af4a715192004307
  - path: internal/evidence/freshness.go
    lines: 409-467
    hash: 02a7b73c9fc28514
    anchor: 09589354c599b1e1
  - path: internal/evidence/freshness.go
    lines: 297-301
    hash: 02a7b73c9fc28514
    anchor: 04272d1b75034f93
  - path: internal/evidence/freshness.go
    lines: 293-295
    hash: 02a7b73c9fc28514
    anchor: 6424aa182f38bcd7
  - path: internal/evidence/freshness.go
    lines: 326-397
    hash: 02a7b73c9fc28514
    anchor: 2ec56f989a1f2fe7
  - path: internal/evidence/freshness.go
    lines: 375-382
    hash: 02a7b73c9fc28514
    anchor: 63800c422b9fb781
  - path: internal/evidence/freshness.go
    lines: 442-452
    hash: 02a7b73c9fc28514
    anchor: 9bb1a34b133968b0
  - path: internal/evidence/freshness.go
    lines: 475-511
    hash: 02a7b73c9fc28514
    anchor: b886c48d75a0aa9b
  - path: internal/evidence/freshness.go
    lines: 219-243
    hash: 02a7b73c9fc28514
    anchor: 6153947431f9266f
  - path: internal/evidence/freshness.go
    lines: 53-59
    hash: 02a7b73c9fc28514
    anchor: c03694df74a203e6
  - path: internal/evidence/freshness.go
    lines: 245-254
    hash: 02a7b73c9fc28514
    anchor: 2fc656fde0c90c77
  - path: internal/evidence/freshness.go
    lines: 304-308
    hash: 02a7b73c9fc28514
    anchor: be0da38f067b425a
  - path: internal/evidence/freshness.go
    lines: 169-180
    hash: 02a7b73c9fc28514
    anchor: 8bbaf38586913704
  - path: internal/evidence/freshness.go
    lines: 513-525
    hash: 02a7b73c9fc28514
    anchor: b7efbacb41ecb405
  - path: internal/engine/engine.go
    lines: 62-81
    hash: bbbf80f0b2b9231b
    anchor: 3cfa904a6ef22cb5
  - path: internal/engine/verify.go
    lines: 76-91
    hash: 3cbbedfb3994249a
    anchor: 318b3e171eec539a
  - path: internal/export/export.go
    lines: 112-147
    hash: 4457eff518177d45
    anchor: 1a8663c44d090c6c
  - path: internal/engine/retrieve.go
    lines: 369-391
    hash: 47384876380bc8c1
    anchor: 3f29b6ce9f42c1bd
  - path: internal/generate/run.go
    lines: 690-696
    hash: 8e8fda336e25dd41
    anchor: a6443ebf158bb9ea
  - path: internal/engine/engine.go
    lines: 92-99
    hash: bbbf80f0b2b9231b
    anchor: 7916b3253babd9dd
  - path: internal/evidence/freshness.go
    lines: 191-194
    hash: 02a7b73c9fc28514
    anchor: 9a82be1dcb6fc615
  - path: internal/evidence/evidence_test.go
    lines: 156-180
    hash: 5a50e2afb7b413d1
    anchor: dc31e44ec52889fb
related:
  - modules/fsx
  - modules/knowledge
  - modules/engine
basis: source
managed: true
origin:
  by: agent:sol
  commit: de680af49eaf5115972fe0ca548f0f99e786f0b7
  at: "2026-12-03T14:20:21Z"
scope_state:
  files: 4
  hash: d1eacedfb37fb8a3
---

## Responsibility

`internal/evidence` answers two questions the rest of RepoWiki depends on:
"is this entry still supported by the files it cites?" and "when an entry is
submitted, what exactly does it rest on?". Freshness is decided per source by
content hashes rather than git state, so it stays correct without hooks,
across branches and for uncommitted edits
(`internal/evidence/anchor.go:1-4`). The package never writes entries except
through the caller's `Stamp` result.

## Freshness states

`State` has three values that are part of the CLI contract: `fresh`, `stale`
and `unknown` (`internal/evidence/freshness.go:17-30`). Per-source states are
strings: `ok`, `moved`, `in_place`, `changed`, `missing`, `excluded`,
`unhashed`, `external` (`internal/evidence/freshness.go:32-42`).

`Checker.Check` walks the entry's sources, skips non-file sources as
`external`, and sets the entry to `stale` on any `changed`, `missing` or
`excluded` source, or to `unknown` when no file is checkable or any source is
`unhashed` (`internal/evidence/freshness.go:138-164`). This ordering matters:
`stale` wins over `unknown`.

`StaleSources` lists `changed`, `missing` and `excluded` refs
(`internal/evidence/freshness.go:68-78`), so a source newly excluded by ignore
or security policy makes an entry stale, while `in_place` and `moved` sources
do not produce "changed since written" warnings.

## Hash and anchor mechanics

Whole-file freshness is the first 64 bits of SHA-256 over line-ending
normalised content, hex encoded (`internal/fsx/root.go:398-403`, called at
`internal/evidence/freshness.go:115`). Line-range sources additionally get an
anchor: each line is normalised (trailing spaces/tabs/CR dropped) and hashed
with FNV-1a, and a block's anchor is a polynomial rolling hash over its line
hashes (`internal/evidence/anchor.go:11-58`).

`Check` uses that anchor to decide whether a ranged source is merely
`in_place` (file changed elsewhere, cited block still at its lines) or
`moved` (block found elsewhere) (`internal/evidence/freshness.go:186-208`).
`locate` finds the block by rolling the hash in one pass and prefers the
occurrence nearest the recorded start
(`internal/evidence/anchor.go:71-100`). The rolling update is
`h = (h - hashes[start]*pow)*rollBase + hashes[start+n]`
(`internal/evidence/anchor.go:97-98`).

`normLine` dropping trailing whitespace means editor whitespace and CRLF→LF
conversions do not count as changes (`internal/evidence/anchor.go:19-21`).
`maxLineBytes` caps which files are split into lines for anchor matching (8
MiB); larger files are still hashed whole
(`internal/evidence/freshness.go:99-122`).

## Stamping a submission

`Stamp` is what a submit runs before any structural validation: it folds
body citations into `sources`, then records each file source's hash and, for
line ranges, its anchor. Sources that cannot be stamped become issues and the
entry is left unchanged for them
(`internal/evidence/freshness.go:260-310`). `mergeCitations` returns the body
line each folded citation came from, and `Stamp` reports a problem with such
a source on field `body`, prefixing the message with `line N: citation `; a
declared header source keeps field `sources[i]`
(`internal/evidence/freshness.go:262-277`).

Key ordering behaviour: stamping happens before `ValidateStructure`, because
the structural rule "basis source needs a file source" must see citations
merged from the body (`internal/engine/submit.go:191-207`). An explicit
citation must resolve. A Markdown whole-file link and a ranged citation to
the same path are separate sources; only a bare code-span mention is dropped
when a ranged citation to that path exists (`internal/evidence/freshness.go:409-467`).

Out-of-range line ranges become `source_lines` issues with the file's actual
line count (`internal/evidence/freshness.go:297-301`); a non-text file cited
with lines becomes the same code with "not a text file"
(`internal/evidence/freshness.go:293-295`).

`Resolve` is the read-only counterpart used by verify
(`internal/evidence/freshness.go:326-397`): it validates each path and citation scope
without rewriting it and reports integrity problems only. A file source now
excluded by policy is an error, as is a source that never resolved (no recorded
hash) whose line range is unusable or an explicit citation that never resolved
(excluding extensionless Markdown cross-links to sibling knowledge entry ids
recognised by `knowledge.IsEntryIDLink`, `internal/evidence/freshness.go:375-382`,
`internal/evidence/freshness.go:442-452`); an unrecorded explicit body citation
(line range or Markdown link) of an existing file is a warning, whereas
non-explicit bare prose mentions are skipped so creating a file later does not
retroactively warn on historical entries. Evidence that resolved once and later
changed, moved or disappeared is left to `Check` as staleness, so verify and
retrieval share one policy for header sources and folded body citations.

## Editable form

`Editable` returns a copy of the entry in the form its author writes it, for
editing and resubmitting: it drops the `Origin` and `ScopeState`, clears each
source's hash and anchor, and drops header sources that only repeat a body
citation, so the next submit folds them in again from the edited body
(`internal/evidence/freshness.go:475-511`). Only a matching path and scope
are redundant. Removing a body citation does not remove a distinct header
source that covers a different scope of the same file.

## Scope drift

`ScopeState` hashes the sorted set of files matching an entry's scope globs
(`internal/evidence/freshness.go:219-243`). `drift` compares the recorded
`ScopeState` hash with the current one and reports counts, but drift never
makes an entry stale; cited evidence decides freshness
(`internal/evidence/freshness.go:53-59` and
`internal/evidence/freshness.go:245-254`). `Stamp` warns (`scope_empty`)
when the scope matches no project files
(`internal/evidence/freshness.go:304-308`).

## Errors and tolerance

`checkSource` maps unreadable paths to `missing` deliberately: a path that is
now a directory or lacks permissions no longer is the file the entry cited
(`internal/evidence/freshness.go:169-180`). `shortErr` trims wrapped Go errors
for readable messages (`internal/evidence/freshness.go:513-525`).

## How it is used

`engine` constructs one `Checker` per engine with `Root` and
`Root.Files` as the inventory (`internal/engine/engine.go:62-81`); `Submit`
calls `Stamp` and `Check`, `Verify` calls `Resolve` to validate references
without mutating the entry (`internal/engine/verify.go:76-91`), and `export`
gates its snapshot on verify's errors and records `Freshness` per entry
(`internal/export/export.go:112-147`). `Engine.Editable` renders
`evidence.Editable` for an entry (`internal/engine/retrieve.go:369-391`), and
the generator's `prepare` uses that text as the current entry of a refresh
task, so a rewritten body cannot resurrect citations it dropped
(`internal/generate/run.go:690-696`).

## Pitfalls

- The `Checker` caches file reads for its lifetime; `Engine.Reset` replaces
  it so a post-publication read sees the new files
  (`internal/engine/engine.go:92-99`). Reusing a checker across a publish
  would report pre-publish content.
- `stale` is set before `unknown`; code that treats "unknown" as "fine" will
  wrongly accept changed or newly excluded evidence if the order is reversed.
- Anchors are only meaningful for ranged sources. A whole-file source that
  changed cannot be `in_place`, only `changed`
  (`internal/evidence/freshness.go:191-194`).
- `mergeCitations` never removes an explicitly declared source even if the
  body does not cite it; declared sources are authoritative.
- `Resolve` must not hash or rewrite sources: if it stamped, a submit-shaped
  mutation could make verify's view diverge from the file on disk.

## Change checklist

1. Freshness state strings are CLI-visible; changing them requires updating
   the `internal/cli` renderers.
2. Add a test in the `internal/evidence` test suite (for example
   `internal/evidence/evidence_test.go:156-180`) for any new source state or
   anchor behaviour.
3. If hashing changes, every existing entry's recorded hashes become
   mismatches (entries go stale at once); treat `HashBytes` and anchor
   formatting as a storage format.
