---
schema: 1
id: skills-workspace-export/multi-repo-workspaces
kind: module
title: Multi-Repository Workspaces
summary: 'Manages .rwiki/workspace.yaml for grouping separate repositories under one root directory: ancestor discovery across git work trees, symlink and untrusted-YAML defenses, membership editing, repository scanning, and atomic saves. Read before changing multi-repo discovery, membership rules, or workspace confinement.'
tags:
  - workspace
  - multi-repo
  - yaml
  - confinement
  - discovery
  - symlinks
scope:
  - /internal/workspace/
sources:
  - path: internal/workspace/workspace.go
    lines: 1-56
    hash: bde879b2a61be396
    anchor: e282008b410954d5
  - path: internal/workspace/workspace.go
    lines: 58-97
    hash: bde879b2a61be396
    anchor: 7107b44d846f75f3
  - path: internal/workspace/workspace.go
    lines: 162-206
    hash: bde879b2a61be396
    anchor: b1224cc1887b65b7
  - path: internal/workspace/workspace.go
    lines: 58-75
    hash: bde879b2a61be396
    anchor: 32af4232729725bb
  - path: internal/workspace/workspace.go
    lines: 80-97
    hash: bde879b2a61be396
    anchor: b89c459e70e37a2e
  - path: internal/workspace/workspace.go
    lines: 134-160
    hash: bde879b2a61be396
    anchor: 631ffa8b3d683ac5
  - path: internal/workspace/workspace.go
    lines: 208-220
    hash: bde879b2a61be396
    anchor: 5c1361c0f49374ca
  - path: internal/workspace/workspace.go
    lines: 371-388
    hash: bde879b2a61be396
    anchor: 25499ac55c85b886
  - path: internal/workspace/workspace.go
    lines: 99-132
    hash: bde879b2a61be396
    anchor: 1803475bd8e7f7b3
  - path: internal/workspace/workspace.go
    lines: 250-271
    hash: bde879b2a61be396
    anchor: 5f0adb9603327bf1
  - path: internal/workspace/workspace.go
    lines: 273-326
    hash: bde879b2a61be396
    anchor: 668f07489a1ead71
  - path: internal/workspace/workspace.go
    lines: 328-369
    hash: bde879b2a61be396
    anchor: f3c095d20eb40d8e
  - path: internal/workspace/workspace.go
    lines: 222-248
    hash: bde879b2a61be396
    anchor: 551a62459dfee018
  - path: internal/workspace/workspace.go
    lines: 282-295
    hash: bde879b2a61be396
    anchor: 4b4315fae8ac5f19
  - path: internal/workspace/workspace.go
    lines: 375-383
    hash: bde879b2a61be396
    anchor: 8e13c5e3ddd35666
  - path: internal/workspace/workspace.go
    lines: 277-325
    hash: bde879b2a61be396
    anchor: 0878a09aea40f827
  - path: internal/workspace/workspace.go
    lines: 191-205
    hash: bde879b2a61be396
    anchor: 0b837fc3a10bd292
  - path: internal/workspace/workspace.go
    lines: 356-365
    hash: bde879b2a61be396
    anchor: aca5f9215bfbf64c
  - path: internal/workspace/workspace_test.go
    lines: 13-81
    hash: b490d68dede5e37c
    anchor: 467a93ecace119a1
  - path: internal/workspace/workspace_test.go
    lines: 83-124
    hash: b490d68dede5e37c
    anchor: fb4a636f7cd67e5a
related:
  - skills-workspace-export
  - storage-and-policy/ignore-policy-and-secrets
  - storage-and-policy/atomic-io-and-file-locking
  - storage-and-policy/project-discovery-and-config
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:12:33Z"
scope_state:
  files: 2
  hash: 3d495bfe130ea1d6
---

## Responsibility and Schema

Package `workspace` groups multiple projects—typically separate git repositories under a common directory—so RepoWiki can inspect and search them together (`internal/workspace/workspace.go:1-56`). Each member keeps its own knowledge base; cross-member knowledge lives in an optional project at the workspace root.

The manifest path is `FileName = ".rwiki/workspace.yaml"` relative to the workspace root, with `rwikiDirName = ".rwiki"`, `workspaceBaseName = "workspace.yaml"`, and `maxWorkspaceBytes = 1 << 20` (1 MiB). When no enclosing manifest exists, `Find` returns `ErrNoWorkspace` (`"no RepoWiki workspace here (create one with: rwiki workspace init)"`).

| Type / Field | Tags | Meaning |
|---|---|---|
| `Workspace.Version` | `yaml:"version"` | Schema version; `Save` defaults `0` to `1` |
| `Workspace.Name` | `yaml:"name,omitempty"` | Optional workspace display name |
| `Workspace.Members` | `yaml:"members"` | Ordered list of `Member` entries |
| `Workspace.Root` | `yaml:"-"` | Absolute workspace root directory (runtime only) |
| `Member.Name` | `yaml:"name,omitempty" json:"name"` | Optional short display name; defaults to directory basename |
| `Member.Path` | `yaml:"path" json:"path"` | Relative, slash-separated path inside the workspace root |

## Architecture and Data Flow

`internal/workspace` delegates real-directory confinement, path cleaning, and bounded regular-file reads to `internal/fsx` (`storage-and-policy/ignore-policy-and-secrets`) and atomic writes to `internal/atomicfs` (`storage-and-policy/atomic-io-and-file-locking`).

```mermaid
flowchart LR
  Caller["Caller (dir / root)"] --> Find["Find / Load / Exists"]
  Find --> Open["openRwikiDir (fsx.OpenRealDir)"]
  Open --> RwikiRoot["os.Root on .rwiki"]
  RwikiRoot --> Loader["loadFromRwikiRoot (ReadRegularInRoot <= 1 MiB)"]
  Loader --> Sanitize["yaml.Decoder KnownFields + sanitizeWorkspaceYAMLError"]
  Sanitize --> Clean["cleanMember (fsx.Clean, rejects root)"]
  Clean --> Ws["Workspace struct"]
  Ws --> Ops["Member / Add / Remove / Resolve"]
  Ws --> Save["Save -> openRwikiDir(create=true) -> atomicfs.WriteFileInRoot"]
  RootDir["Root directory"] --> Scan["Scan (depth-limited .git walk)"]
```

## Confinement and Untrusted-Input Defenses

Because a workspace file can originate from a cloned repository, every read and write avoids following symlinks or exposing arbitrary file contents (`internal/workspace/workspace.go:58-97`, `internal/workspace/workspace.go:162-206`):

- **`openRwikiDir(root, create)`** (`internal/workspace/workspace.go:58-75`): When `create` is `false`, calls `fsx.OpenRealDir` on `<root>/.rwiki` (returning `(nil, false, nil)` if absent). When `create` is `true`, opens `root` via `os.OpenRoot` and calls `fsx.EnsureRealDir` with mode `0o755`, refusing symlinked or non-directory `.rwiki` paths.
- **`Exists(root)`** (`internal/workspace/workspace.go:80-97`): Opens `.rwiki` via `openRwikiDir(root, false)` and checks `rwikiRoot.Lstat("workspace.yaml")`. Returns `(false, nil)` for `fs.ErrNotExist`, errors if `!info.Mode().IsRegular()` (refusing symlinks and special files), and returns `(true, nil)` otherwise.
- **`Load(root)` and `loadFromRwikiRoot(root, rwikiRoot)`** (`internal/workspace/workspace.go:162-206`): Reads `workspace.yaml` with `fsx.ReadRegularInRoot` capped at `1 << 20` bytes so symlinks cannot leak outside files and special files cannot block. Decodes with `yaml.NewDecoder` and `dec.KnownFields(true)`, then calls `dec.Decode(new(any))` and requires `io.EOF` so multi-document YAML streams are rejected. Normalizes every member path via `cleanMember` and rejects duplicate `MemberName` values (`duplicate member name %q (set 'name' to tell them apart)`).
- **`sanitizeWorkspaceYAMLError(err)`** (`internal/workspace/workspace.go:134-160`): Preserves only numeric `line <N>` locations from `*yaml.TypeError` entries and unknown field names matching letters, digits, `_`, or `-`. Other type/duplicate errors become `incompatible value or duplicate field`, and syntax or non-`TypeError` failures collapse to `invalid YAML configuration`, discarding raw scalar values.
- **`cleanMember(p)`** (`internal/workspace/workspace.go:208-220`): Validates member paths with `fsx.Clean` and rejects `"."` and `""` (`"the workspace root itself cannot be a member"`).
- **`Resolve(m)`** (`internal/workspace/workspace.go:371-388`): Evaluates symlinks on both `w.Abs(m)` and `w.Root` via `filepath.EvalSymlinks`, computes `filepath.Rel(root, abs)`, and rejects errors, `"."`, `".."`, or `".."+sep` prefixes so a member cannot resolve to or escape the workspace root.

## Discovery, Membership, Scanning, and Persistence

- **Ancestor discovery (`Find`)** (`internal/workspace/workspace.go:99-132`): Resolves `dir` with `filepath.Abs` and best-effort `filepath.EvalSymlinks`, then walks `filepath.Dir(d)` to the filesystem root. Unlike project discovery (`storage-and-policy/project-discovery-and-config`), it intentionally crosses git work tree boundaries because members are separate repositories. Any symlinked or non-directory `.rwiki` along the ancestor chain aborts immediately with an error. If `.rwiki` exists and `rwikiRoot.Lstat("workspace.yaml")` succeeds, `loadFromRwikiRoot` loads and validates the file (rejecting symlinks/non-regular files). Reaching the filesystem root returns `ErrNoWorkspace`.
- **Lookups (`MemberName`, `Abs`, `Member`)** (`internal/workspace/workspace.go:250-271`): `MemberName` returns `m.Name` if set, otherwise `filepath.Base(filepath.FromSlash(m.Path))`. `Abs` joins `w.Root` with the OS-separator form of `m.Path`. `Member` matches either `w.MemberName(m)` or `m.Path` (with trailing `/` trimmed after `filepath.ToSlash`).
- **Membership mutation (`Add`, `Remove`)** (`internal/workspace/workspace.go:273-326`): `Add(cwd, dirs...)` resolves relative inputs against `cwd`, calls best-effort `filepath.EvalSymlinks`, requires `os.Stat` to report a directory, checks containment via `filepath.Rel(w.Root, abs)`, normalizes through `cleanMember`, and skips paths already present. When a new member's default basename collides with an existing member's name or path via `w.Member(w.MemberName(m))`, `m.Name` is disambiguated by replacing `/` with `-`. After processing all arguments, `Add` sorts `w.Members` lexicographically by `Path`. `Remove(names...)` resolves each target with `w.Member`, deletes matching `Path` entries via `slices.DeleteFunc`, and errors on the first unknown name.
- **Repository discovery (`Scan`)** (`internal/workspace/workspace.go:328-369`): Walks `root` starting at `level = 1` up to `depth`, skipping non-directories, hidden names (leading `.`), symlinks (`fs.ModeSymlink`), and `skipScan` directories (`node_modules`, `vendor`, `target`, `build`, `dist`, `out`). A subdirectory passes when `os.Lstat(filepath.Join(sub, ".git"))` succeeds (matching both `.git` directories and worktree/submodule `.git` files); `Scan` records its slash-separated relative path without descending into it. Recursive `fs.ErrPermission` errors are ignored, and results are sorted.
- **Atomic persistence (`Save`)** (`internal/workspace/workspace.go:222-248`): Defaults `Version` from `0` to `1`, prepends a single comment line, encodes YAML with 2-space indentation, opens/creates `.rwiki` through `openRwikiDir(w.Root, true)`, and writes `workspace.yaml` with mode `0o644` via `atomicfs.WriteFileInRoot`.

## Pitfalls and Verification

- **Asymmetric symlink resolution in `Add`:** Unlike `Resolve`, `Add` calls `filepath.EvalSymlinks` on each candidate directory but not on `w.Root` (`internal/workspace/workspace.go:282-295`, `internal/workspace/workspace.go:375-383`). If a caller constructs `Workspace.Root` with a symlink component instead of loading via `Find`, `filepath.Rel` can reject valid members as outside the workspace.
- **Partial in-memory mutation on error:** Both `Add` and `Remove` mutate `w.Members` inside their loops and return partial `added`/`removed` slices on error; in `Add`, `w.Members` is also left unsorted if a later argument fails (`internal/workspace/workspace.go:277-325`).
- **Schema checks left to callers:** `loadFromRwikiRoot` enforces unique `MemberName` values, not `Version` bounds or unique `Path` entries when two entries set distinct explicit `name` values (`internal/workspace/workspace.go:191-205`).
- **`Scan` depth boundary:** Because `walk` starts at `level = 1` and checks `level < depth` only before recursing, `depth <= 0` still scans immediate children of `root` (`internal/workspace/workspace.go:356-365`).
- **Unit test coverage:** `TestWorkspaceRefusesLinkedOrNonDirRwiki` verifies that symlinked `.rwiki` directories and symlinked `workspace.yaml` files are refused on `Find`, `Load`, and `Save` on non-Windows platforms without modifying outside sentinel files or leaking sentinel values (`internal/workspace/workspace_test.go:13-81`). It also verifies regular-file `.rwiki` refusal, YAML scalar redaction in `Load` errors, and that `ErrNoWorkspace` references `rwiki workspace init` (`internal/workspace/workspace_test.go:83-124`).
