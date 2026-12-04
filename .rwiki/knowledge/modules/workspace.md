---
schema: 1
id: modules/workspace
kind: module
title: internal/workspace — several projects searched and reported together
summary: A workspace is a list of member project directories in `.rwiki/workspace.yaml`, found across git boundaries and confined so a workspace file cannot point RepoWiki at arbitrary directories. Read it before changing member discovery, loading or confinement.
tags:
  - workspace
  - monorepo
  - discovery
  - configuration
  - confinement
scope:
  - internal/workspace/**
sources:
  - path: internal/workspace/workspace.go
    lines: 1-9
    hash: bde879b2a61be396
    anchor: 687ff44ce9416ba7
  - path: internal/workspace/workspace.go
    lines: 27-28
    hash: bde879b2a61be396
    anchor: 03de318f45d9ec51
  - path: internal/workspace/workspace.go
    lines: 43-59
    hash: bde879b2a61be396
    anchor: 484d108f71eaf1cf
  - path: internal/workspace/workspace.go
    lines: 61-134
    hash: bde879b2a61be396
    anchor: b828f57204df67f1
  - path: internal/workspace/workspace.go
    lines: 61-190
    hash: bde879b2a61be396
    anchor: 2658a83b7a381537
  - path: internal/workspace/workspace.go
    lines: 175-209
    hash: bde879b2a61be396
    anchor: 8cfbf8edc2dee993
  - path: internal/workspace/workspace.go
    lines: 211-222
    hash: bde879b2a61be396
    anchor: 822586c0b1395c3d
  - path: internal/workspace/workspace.go
    lines: 224-249
    hash: bde879b2a61be396
    anchor: b891a508af5ba35e
  - path: internal/workspace/workspace.go
    lines: 251-273
    hash: bde879b2a61be396
    anchor: 1e283506f902fbbf
  - path: internal/workspace/workspace.go
    lines: 275-313
    hash: bde879b2a61be396
    anchor: eeff3f4cea5a9337
  - path: internal/workspace/workspace.go
    lines: 315-332
    hash: bde879b2a61be396
    anchor: f850c5a06351132c
  - path: internal/workspace/workspace.go
    lines: 334-372
    hash: bde879b2a61be396
    anchor: 06453e17ce433dd2
  - path: internal/workspace/workspace.go
    lines: 163-209
    hash: bde879b2a61be396
    anchor: fff9d06d7c0be586
  - path: internal/workspace/workspace.go
    lines: 374-388
    hash: bde879b2a61be396
    anchor: 99d3cfa48f723e9f
  - path: internal/workspace/workspace.go
    lines: 103-134
    hash: bde879b2a61be396
    anchor: d89d053d4bcda33a
  - path: internal/project/project.go
    lines: 146-152
    hash: f931cbccf9bef098
    anchor: 5714bd85889802f5
  - path: internal/workspace/workspace.go
    lines: 195-209
    hash: bde879b2a61be396
    anchor: ffa1a7192815ec9f
  - path: internal/workspace/workspace.go
    lines: 275-305
    hash: bde879b2a61be396
    anchor: 813c166f9e222b52
  - path: internal/workspace/workspace.go
    lines: 346-366
    hash: bde879b2a61be396
    anchor: aaf9fcf019f80676
related:
  - modules/project
  - modules/gitx
basis: source
managed: true
origin:
  by: agent:antigravity
  commit: 10c701ce9ab7cbd4fff31de4edbd5914f098985a
  at: "2026-12-02T10:48:12Z"
scope_state:
  files: 2
  hash: 3d495bfe130ea1d6
---

## Responsibility

`internal/workspace` groups several projects, usually separate git
repositories under one directory, so they can be inspected and searched
together. A workspace is only a list of member directories in
`<root>/.rwiki/workspace.yaml`; each member keeps its own knowledge base,
and knowledge that spans members lives in an optional project at the workspace
root, which may cite files of any member
(`internal/workspace/workspace.go:1-9`).

## File format and loading

The file is `.rwiki/workspace.yaml` (`internal/workspace/workspace.go:27-28`).
A `Workspace` has a version, an optional name, the members and, at runtime,
the absolute root; a member has an optional display name and a slash-separated
path relative to the root (`internal/workspace/workspace.go:43-59`). `Find` walks upwards from a directory until it finds that file, and unlike
project discovery it crosses git work tree boundaries, because members are
usually separate repositories (`internal/workspace/workspace.go:61-134`).

`Find`, `Exists`, `Load`, and `Save` confine `.rwiki` access through
`openRwikiDir` (reusing shared `fsx.OpenRealDir`/`EnsureRealDir`), refusing
symlinked or non-directory `.rwiki`, reading `workspace.yaml` via
`fsx.ReadRegularInRoot` (bounded regular file, Unix `O_NONBLOCK`, `SameFile`),
and sanitizing YAML parse errors via `sanitizeWorkspaceYAMLError` so untrusted
scalar values are never echoed (`internal/workspace/workspace.go:61-190`). It
then decodes with `KnownFields(true)`, cleans each member path, and rejects
duplicate display names with a hint to set `name`
(`internal/workspace/workspace.go:175-209`). A member path must be relative and
may not be the workspace root itself (`internal/workspace/workspace.go:211-222`).
`Save` writes a header comment and the YAML atomically via
`atomicfs.WriteFileInRoot`, defaulting the version to 1
(`internal/workspace/workspace.go:224-249`).

## Members

`MemberName` falls back to the directory base name, `Abs` joins the root, and
`Member` looks a member up by name or path
(`internal/workspace/workspace.go:251-273`). `Add` resolves symlinks, requires
a directory inside the workspace root, skips duplicates, disambiguates a name
clash by replacing slashes with dashes, and keeps the member list sorted by
path (`internal/workspace/workspace.go:275-313`). `Remove` drops members by
name or path and errors on an unknown one
(`internal/workspace/workspace.go:315-332`).

`Scan` finds candidate members: directories containing a `.git` entry, down to
a depth limit, skipping hidden directories, dependency and build directories,
directories that are themselves symbolic links, and not descending into a
repository it already found (`internal/workspace/workspace.go:334-372`).

## Confinement

A workspace file can come from a repository, so it must not be able to point
RepoWiki at arbitrary directories. `Load` refuses a linked workspace file;
`cleanMember` enforces a relative path on load; and `Resolve` follows
symlinks and fails when the resolved member leaves the workspace root
(`internal/workspace/workspace.go:163-209`,
`internal/workspace/workspace.go:211-222`,
`internal/workspace/workspace.go:374-388`). Callers that read member files are
expected to use `Resolve` rather than `Abs`.

## Pitfalls and change checklist

- `Find` intentionally crosses git boundaries while `project.Discover` stops at
  the git top; nesting a workspace inside a repository changes which one each
  command sees (`internal/workspace/workspace.go:103-134`,
  `internal/project/project.go:146-152`).
- Duplicate member display names are a load error, not a warning; two
  `repo` directories require explicit `name:` values
  (`internal/workspace/workspace.go:195-209`).
- `Add` refuses directories outside the root and resolves symlinks before
  checking, so a symlink that escapes the workspace is rejected
  (`internal/workspace/workspace.go:275-305`).
- `Scan` never descends into a directory that is itself a repository or a
  symbolic link, so nested repositories inside a member and linked
  directories are not candidates (`internal/workspace/workspace.go:346-366`).
- `Save` re-encodes the whole file; hand-written comments other than the
  generated header are lost.
