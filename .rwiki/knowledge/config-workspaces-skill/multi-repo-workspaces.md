---
schema: 1
id: config-workspaces-skill/multi-repo-workspaces
kind: module
title: Multi-Repo Workspaces
summary: Groups several git repositories under one directory so their knowledge bases are searched and reported together. Covers the .rwiki/workspace.yaml file format, symlink-safe confined I/O, member enumeration, and the rwiki workspace init / search CLI flows. Read it before changing workspace files or cross-member discovery.
tags:
  - workspace
  - multi-repo
  - knowledge-base
  - cli
scope:
  - /internal/workspace/
sources:
  - path: internal/workspace/workspace.go
    lines: 1-9
    hash: bde879b2a61be396
    anchor: 687ff44ce9416ba7
  - path: internal/workspace/workspace.go
    lines: 29-36
    hash: bde879b2a61be396
    anchor: e6f40c1245fba328
  - path: internal/workspace/workspace.go
    lines: 49-56
    hash: bde879b2a61be396
    anchor: 50f6fc3881332e0b
  - path: internal/workspace/workspace.go
    lines: 41-47
    hash: bde879b2a61be396
    anchor: 08c043be6dce59d8
  - path: internal/workspace/workspace.go
    lines: 175-206
    hash: bde879b2a61be396
    anchor: 9a2a094b5ae8014f
  - path: internal/workspace/workspace.go
    lines: 208-220
    hash: bde879b2a61be396
    anchor: 5c1361c0f49374ca
  - path: internal/workspace/workspace.go
    lines: 134-160
    hash: bde879b2a61be396
    anchor: 631ffa8b3d683ac5
  - path: internal/workspace/workspace.go
    lines: 58-75
    hash: bde879b2a61be396
    anchor: 32af4232729725bb
  - path: internal/workspace/workspace.go
    lines: 224-248
    hash: bde879b2a61be396
    anchor: f195ac87fce3e1d3
  - path: internal/workspace/workspace.go
    lines: 371-388
    hash: bde879b2a61be396
    anchor: 25499ac55c85b886
  - path: internal/workspace/workspace_test.go
    lines: 13-50
    hash: b490d68dede5e37c
    anchor: 5d13660c8bc250c1
  - path: internal/workspace/workspace_test.go
    lines: 99-123
    hash: b490d68dede5e37c
    anchor: f9b4952a501b74ab
  - path: internal/workspace/workspace.go
    lines: 273-312
    hash: bde879b2a61be396
    anchor: c6626be725d4a5c7
  - path: internal/workspace/workspace.go
    lines: 314-326
    hash: bde879b2a61be396
    anchor: 338cff3155bf9b23
  - path: internal/workspace/workspace.go
    lines: 250-271
    hash: bde879b2a61be396
    anchor: 5f0adb9603327bf1
  - path: internal/workspace/workspace.go
    lines: 328-369
    hash: bde879b2a61be396
    anchor: f3c095d20eb40d8e
  - path: internal/workspace/workspace.go
    lines: 99-132
    hash: bde879b2a61be396
    anchor: 1803475bd8e7f7b3
  - path: internal/workspace/workspace.go
    lines: 38-39
    hash: bde879b2a61be396
    anchor: 4878f59786cb1d28
  - path: internal/cli/commands_workspace.go
    lines: 225-231
    hash: 68b1b9b67634a302
    anchor: eea9d5e790b16374
  - path: internal/cli/commands_workspace.go
    lines: 41-94
    hash: 68b1b9b67634a302
    anchor: 2d54837465597554
  - path: internal/cli/commands_workspace.go
    lines: 96-127
    hash: 68b1b9b67634a302
    anchor: c7ca0b7dba518910
  - path: internal/cli/commands_workspace.go
    lines: 185-223
    hash: 68b1b9b67634a302
    anchor: 2e8f2ad49a9880a3
  - path: internal/cli/commands_workspace.go
    lines: 354-432
    hash: 68b1b9b67634a302
    anchor: 0b02234917e4f4ff
  - path: internal/cli/commands_workspace.go
    lines: 242-264
    hash: 68b1b9b67634a302
    anchor: a038ded47e2a7725
  - path: internal/workspace/workspace.go
    lines: 77-97
    hash: bde879b2a61be396
    anchor: 3660c72d0b083811
  - path: internal/workspace/workspace.go
    lines: 162-173
    hash: bde879b2a61be396
    anchor: 0d3f0dc7b2eb8901
  - path: internal/cli/commands_workspace.go
    lines: 215-221
    hash: 68b1b9b67634a302
    anchor: faf3ef09a411a9ce
related:
  - modules/cli
  - modules/atomicfs
  - modules/fsx
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T105555Z-2af228
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:07:16Z"
scope_state:
  files: 2
  hash: 3d495bfe130ea1d6
---

## Responsibility

Package `workspace` (internal/workspace) makes several projects — usually separate git repositories under one directory — inspectable and searchable together. A workspace is *only* a list of member directories stored in `<root>/.rwiki/workspace.yaml`; each member keeps its own knowledge base. Knowledge that spans members lives in an optional RepoWiki project at the workspace root, whose entries may cite files of any member (`internal/workspace/workspace.go:1-9`).

## File format

The file is `FileName = ".rwiki/workspace.yaml"` (`internal/workspace/workspace.go:29-36`):

```yaml
version: 1
name: my-workspace        # optional
members:
  - path: repo-a
    name: a               # optional display name, defaults to directory name
```

`Workspace{Version, Name, Members []Member, Root}`; `Root` is the absolute workspace directory and is never serialized (`yaml:"-"`) (`internal/workspace/workspace.go:49-56`). `Member.Path` is relative to the workspace root and slash-separated (`internal/workspace/workspace.go:41-47`).

Parsing in `loadFromRwikiRoot` (`internal/workspace/workspace.go:175-206`): the file is read through `fsx.ReadRegularInRoot` capped at `maxWorkspaceBytes = 1 << 20` (1 MiB); YAML decoding uses `KnownFields(true)` and accepts exactly one document. Member paths are normalized by `cleanMember` (`internal/workspace/workspace.go:208-220`): they must be relative, inside the workspace, and not `.` — a workspace file that arrives via a cloned repository cannot point RepoWiki at arbitrary directories. Duplicate member names (after default-name resolution) are rejected with a hint to set `name`. YAML parse failures pass through `sanitizeWorkspaceYAMLError` (`internal/workspace/workspace.go:134-160`), which keeps line numbers and unknown field names but discards raw scalar values so untrusted YAML cannot leak its contents into error text.

## Confinement and atomic create

All access to `.rwiki` goes through `openRwikiDir` (`internal/workspace/workspace.go:58-75`). In create mode it calls `os.OpenRoot(root)` plus `fsx.EnsureRealDir(base, ".rwiki", 0o755)`; read-only mode uses `fsx.OpenRealDir`. Both refuse a symlinked `.rwiki` and a non-directory `.rwiki`. `Save` writes the file atomically as a regular file inside that confined root via `atomicfs.WriteFileInRoot(..., 0o644)`, prepending a comment line and using 2-space YAML indent (`internal/workspace/workspace.go:224-248`); it refuses to write through a linked `.rwiki` or a linked `workspace.yaml`. `Resolve` (`internal/workspace/workspace.go:371-388`) follows symlinks on the member path and fails if the result escapes the workspace.

Tests pin this down: a sentinel YAML file outside the tree proves Find/Load/Save neither follow nor modify through a symlinked `.rwiki` or symlinked `workspace.yaml` (unix only), a regular-file `.rwiki` is refused on all three, and parse errors contain no raw scalar values (`internal/workspace/workspace_test.go:13-50`, `internal/workspace/workspace_test.go:99-123`).

## Member operations

- `Add(cwd, dirs...)` (`internal/workspace/workspace.go:273-312`): directories must exist, be real directories, and resolve inside `w.Root`; duplicates are skipped; a new member whose default display name clashes gets `name` set to its path with `/` replaced by `-`; members are kept sorted by path.
- `Remove(names...)` matches by display name or path (`internal/workspace/workspace.go:314-326`).
- `Member` / `MemberName` / `Abs` enumerate and resolve members (`internal/workspace/workspace.go:250-271`).
- `Scan(root, depth)` (`internal/workspace/workspace.go:328-369`) finds candidate members: directories containing a `.git` entry, up to `depth` levels (CLI default 2). It never descends into a repository it found, into hidden or symlinked directories, or into `node_modules`, `vendor`, `target`, `build`, `dist`, `out`.

## Discovery: Find and ErrNoWorkspace

`Find(dir)` (`internal/workspace/workspace.go:99-132`) resolves symlinks on the starting directory, then walks up ancestor directories checking for `.rwiki/workspace.yaml` — deliberately crossing git work-tree boundaries, since members are usually separate repositories. A linked or non-directory `.rwiki` on the path is an error, not something to follow. When the filesystem root is reached with no workspace, it returns `ErrNoWorkspace` (`internal/workspace/workspace.go:38-39`), whose text is `no RepoWiki workspace here (create one with: rwiki workspace init)` — the `rwiki` command name is asserted by test. The CLI maps this error to `engine.CodeNotFound` in `findWorkspace` (`internal/cli/commands_workspace.go:225-231`).

## CLI flows

`rwiki workspace init` (`internal/cli/commands_workspace.go:41-94`): refuses an existing workspace with `CodeConflict` ("this directory is already a workspace"); otherwise `Scan` with `-depth` (default 2) supplies the members, `Add` + `Save` write the file, and `-knowledge` additionally runs `initWorkspaceProject` (`internal/cli/commands_workspace.go:96-127`): it initialises a project at the workspace root, registers each member path as a module glob, and excludes top-level non-member directories so planning and citations stay within the members. `workspace add` / `remove` re-apply that policy via `syncRootConfig` (`internal/cli/commands_workspace.go:185-223`): every current member gets a `/path/` module glob, and top-level directories holding no member get a `/top/` exclude — keeping membership and the root project's read policy in step.

`rwiki workspace search <query>` (`internal/cli/commands_workspace.go:354-432`): `openMembers` (`internal/cli/commands_workspace.go:242-264`) opens an engine per member plus, when present, the initialised root project listed under the name `"(workspace)"`; a member directory nested inside *another* project is reported as uninitialised rather than opening that foreign project. Each opened knowledge base is searched with `engine.Search`, uninitialised members are reported as `uninitialised`, and the combined hits are stably sorted by BM25 score — the in-code comment notes cross-base scores are only roughly comparable, "good enough to order a short list". Defaults: limit 8, budget 2000 estimated tokens, +8 cost per hit for member name and read command; the human output suggests `rwiki -C <member-dir> read <id>` per hit.

```mermaid
flowchart TD
    INIT[rwiki workspace init] --> SCAN[workspace.Scan git work trees]
    SCAN --> ADD[Workspace.Add]
    ADD --> SAVE[Workspace.Save]
    SAVE --> ROOT[os.OpenRoot + EnsureRealDir .rwiki]
    ROOT --> ATOM[atomicfs.WriteFileInRoot workspace.yaml]
    SEARCH[rwiki workspace search] --> FIND[workspace.Find upward walk]
    FIND --> LOAD[loadFromRwikiRoot, 1 MiB cap]
    LOAD --> MEM[openMembers: root project + engine per member]
    MEM --> BMD[engine.Search each member, stable-sort by BM25]
```

## Pitfalls

- `.rwiki` and `workspace.yaml` must stay real directories / regular files; `Exists` reports a symlink as an error rather than "absent" (`internal/workspace/workspace.go:77-97`).
- `Load` returns a `fs.PathError` with `fs.ErrNotExist` when `.rwiki` does not exist, and the 1 MiB read cap applies to the file, not to the number of members (`internal/workspace/workspace.go:162-173`).
- Member display names default to the base directory name; two members like `a/b` and `c/b` would clash, and `Add` renames the newcomer to a `a-b` / `c-b` style slug.
- Removing a member re-excludes its top-level directory in the root project config only when no remaining member occupies that directory (`internal/cli/commands_workspace.go:215-221`).
