---
schema: 1
id: storage-and-safety/git-excludes-and-diffs
kind: interface
title: Git Plumbing for Excludes and Diffs
summary: gitx shells out to the user's git (locks disabled, literal pathspecs) to find the work tree, read exclude config (core.excludesFile, ls-files --exclude-standard), and produce name-status/porcelain diffs and unified diffs for the incremental pipeline. Read it before changing how ignores are sourced or how commit-to-commit changes are computed.
tags:
  - git
  - plumbing
  - excludes
  - diff
  - ignore
  - worktree
  - hooks
scope:
  - /internal/gitx/
sources:
  - path: internal/gitx/gitx.go
    lines: 20-50
    hash: da8cfa617f7e98fc
    anchor: 8817f424d94b201a
  - path: internal/gitx/gitx.go
    lines: 52-105
    hash: da8cfa617f7e98fc
    anchor: 21093c09df1da76d
  - path: internal/gitx/gitx.go
    lines: 114-151
    hash: da8cfa617f7e98fc
    anchor: 83c769d803b3146d
  - path: internal/gitx/gitx.go
    lines: 153-207
    hash: da8cfa617f7e98fc
    anchor: f9b088fd9e64e21d
  - path: internal/gitx/gitx.go
    lines: 245-318
    hash: da8cfa617f7e98fc
    anchor: "6637012287462048"
  - path: internal/gitx/gitx.go
    lines: 327-368
    hash: da8cfa617f7e98fc
    anchor: 4082ad0e9a20e375
  - path: internal/gitx/gitx.go
    lines: 370-434
    hash: da8cfa617f7e98fc
    anchor: aecfb3edcaa582cf
  - path: internal/gitx/gitx.go
    lines: 436-494
    hash: da8cfa617f7e98fc
    anchor: 321aea5983896f42
  - path: internal/gitx/gitx.go
    lines: 496-516
    hash: da8cfa617f7e98fc
    anchor: 51ca1941dec37701
  - path: internal/gitx/gitx.go
    lines: 72-105
    hash: da8cfa617f7e98fc
    anchor: 151f8f191896c8e9
  - path: internal/gitx/gitx.go
    lines: 55-64
    hash: da8cfa617f7e98fc
    anchor: ff7054e62617aa66
  - path: internal/gitx/gitx.go
    lines: 107-112
    hash: da8cfa617f7e98fc
    anchor: 6a2cc57681c0a690
  - path: internal/gitx/gitx.go
    lines: 153-183
    hash: da8cfa617f7e98fc
    anchor: 83d39702fb601a3a
  - path: internal/gitx/gitx.go
    lines: 336-358
    hash: da8cfa617f7e98fc
    anchor: 4b1209aa69133072
  - path: internal/gitx/gitx.go
    lines: 245-258
    hash: da8cfa617f7e98fc
    anchor: 39dd5ddc1e939881
  - path: internal/gitx/gitx.go
    lines: 360-368
    hash: da8cfa617f7e98fc
    anchor: ea80529bc9ac6b93
  - path: internal/gitx/gitx.go
    lines: 379-406
    hash: da8cfa617f7e98fc
    anchor: 40a204c787741b36
  - path: internal/gitx/gitx.go
    lines: 481-494
    hash: da8cfa617f7e98fc
    anchor: fff0cde55c45de8f
  - path: internal/gitx/gitx.go
    lines: 510-516
    hash: da8cfa617f7e98fc
    anchor: da64c4219721ca3d
  - path: internal/gitx/gitx.go
    lines: 408-434
    hash: da8cfa617f7e98fc
    anchor: 99a1757d8bd89918
  - path: internal/gitx/gitx.go
    lines: 370-377
    hash: da8cfa617f7e98fc
    anchor: fff9b0850e84a5a7
  - path: internal/gitx/gitx.go
    lines: 446-470
    hash: da8cfa617f7e98fc
    anchor: 69e099fab32dc3b8
  - path: internal/gitx/gitx.go
    lines: 209-231
    hash: da8cfa617f7e98fc
    anchor: c2cd266f08fe585e
  - path: internal/gitx/gitx.go
    lines: 233-243
    hash: da8cfa617f7e98fc
    anchor: 4af94147e27c4772
  - path: internal/gitx/gitx.go
    lines: 45-50
    hash: da8cfa617f7e98fc
    anchor: a8ab4beb9316a97a
  - path: internal/gitx/gitx.go
    lines: 20-43
    hash: da8cfa617f7e98fc
    anchor: a9a8a93eeb2e4d69
  - path: internal/gitx/gitx.go
    lines: 185-207
    hash: da8cfa617f7e98fc
    anchor: 72ec02143e4f108c
  - path: internal/gitx/gitx.go
    lines: 153-231
    hash: da8cfa617f7e98fc
    anchor: 53f52603085bf672
  - path: internal/gitx/gitx.go
    lines: 327-494
    hash: da8cfa617f7e98fc
    anchor: 4a78509c64d3e034
  - path: internal/gitx/gitx.go
    lines: 273-318
    hash: da8cfa617f7e98fc
    anchor: b81f8f0b675351ed
  - path: internal/project/project.go
    lines: 99-100
    hash: 3951a0e2346feef1
    anchor: 474ed1a2fffbe1f9
  - path: internal/fsx/ignore.go
    lines: 192-196
    hash: 8350b835e97a07b7
    anchor: beea67774aa3e4b8
  - path: internal/project/project.go
    lines: 106-119
    hash: 3951a0e2346feef1
    anchor: 1788d9fd606e01eb
  - path: internal/engine/status.go
    lines: 46-52
    hash: ba70ba130ed1d113
    anchor: 8aae55d1432552c1
  - path: internal/engine/retrieve.go
    lines: 604-632
    hash: 47384876380bc8c1
    anchor: 99210b9788b20fd3
  - path: internal/generate/run.go
    lines: "1424"
    hash: a8ab681ac1207485
    anchor: 96e568f0b4ea077e
  - path: internal/cli/commands_hooks.go
    lines: 196-313
    hash: 0e4709ca32af27c2
    anchor: de9104a849c3723d
  - path: internal/hooks/hooks.go
    lines: 124-196
    hash: c0e79ca8b714eac3
    anchor: 128f8c461b36fc85
  - path: internal/gitx/gitx_test.go
    hash: 1c8698cc8d7dd16d
  - path: internal/gitx/hooks_path_test.go
    hash: 4f84a9dffbc6faec
related:
  - modules/fsx
  - modules/engine
  - modules/hooks
  - modules/project
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:05:15Z"
scope_state:
  files: 5
  hash: cfdbd0224bc147d1
---

## Responsibility

`internal/gitx` is the single git-plumbing layer: every git invocation in the
codebase goes through `Repo` methods that exec `git` with sanitized
environment, and its results feed the fsx ignore engine and the incremental
diff pipeline. It reads exclude configuration (`core.excludesFile`,
`ls-files --exclude-standard`), computes repository identity (top-level,
worktree, root commit), and produces `Change` lists plus unified diffs.

## Invoked git commands

- **Repo discovery.** `Find` runs `git rev-parse --show-toplevel
  --absolute-git-dir --git-common-dir` in the target directory and requires
  exactly three lines; it returns `ErrNotRepository` both for non-repos and
  for missing git (`Available()` is false), so callers must check
  `Available()` first to distinguish the cases
  (`internal/gitx/gitx.go:72-105`). Result is `Repo{Top, GitDir,
  CommonDir}`; `LinkedWorktree` compares resolved `GitDir` vs `CommonDir`
  (`internal/gitx/gitx.go:55-64`, `internal/gitx/gitx.go:107-112`).
- **State.** `Head` = `rev-parse --verify -q HEAD`; `Branch` = `symbolic-ref
  --short -q HEAD`; `RootCommit` = last (oldest) entry of `rev-list
  --max-parents=0 HEAD`, used to identify a project across clones
  (`internal/gitx/gitx.go:153-183`).
- **File listings.** `ListFiles` = `ls-files -z --cached --others
  --exclude-standard --deduplicate` (tracked + untracked-but-not-ignored);
  `TrackedFiles` = `ls-files -z --cached` only, which the ignore policy uses
  to apply Git's "tracked stays tracked despite .gitignore" semantics
  (`internal/gitx/gitx.go:336-358`).
- **Excludes config.** `GlobalExcludesFile` reads `core.excludesFile` via
  `configGetPath` — `git config --path --null --get` with NUL termination so
  trailing spaces and Unix trailing-CR pathnames survive; exit code 1 means
  unset (`configured == false`), and the returned path is deliberately not
  lexically cleaned before opening (`internal/gitx/gitx.go:245-258`,
  `internal/gitx/gitx.go:360-368`).
- **Diffs.** `DiffNames` = `diff --name-status -z -M --no-ext-diff from to
  --`; `CommitChanges` = `diff-tree -z -M --name-status`, comparing against
  `sha^1` when a first parent exists and `--root` for root commits
  (`internal/gitx/gitx.go:379-406`). `Status` = `status --porcelain=v1 -z
  --untracked-files=all --no-renames` (`internal/gitx/gitx.go:436-444`).
  `Diff` = `diff --no-color --no-ext-diff -U3 commit -- paths...`, truncated
  to `maxBytes` with a `[diff truncated]` marker (`internal/gitx/gitx.go:481-494`).

## Output shapes and parsing

- All list/diff output is NUL-terminated and split by `splitZ`
  (`internal/gitx/gitx.go:510-516`); rename/copy records (`R`, `C`) carry two
  paths, handled in `parseNameStatus` which stops at a truncated record
  (`internal/gitx/gitx.go:408-434`). `Change.Status` is one of A/M/D/R/C/T/U/?
  with `OldPath` set for R/C (`internal/gitx/gitx.go:370-377`).
- `parsePorcelainStatus` maps v1 codes: `??`→`?`, conflict patterns→`U`,
  either slot `D`→`D`, else `A` or `M` (`internal/gitx/gitx.go:446-470`).
- `TypeAt` parses one `ls-tree -z` record (`<mode> <type> <obj>\t<path>`)
  and returns "blob"/"tree"/"commit" (`internal/gitx/gitx.go:209-231`).
- Path-line trimming is platform-aware: `trimGitPathLine` strips `\n`
  always and `\r` only on Windows, because a trailing CR is a legal filename
  byte on Unix (`internal/gitx/gitx.go:233-243`).

## Environment, errors, and safety

`run` execs `git` with a 2-minute timeout when the context has no deadline,
and wraps failures in `gitError` (`"git <args>: <stderr>"`) that unwraps the
original error; stdout is still returned on failure
(`internal/gitx/gitx.go:114-151`). The environment is built by `gitEnv`:
`GIT_OPTIONAL_LOCKS=0` (never contend with a concurrent git index lock),
`LC_ALL=C`, `GIT_TERMINAL_PROMPT=0`, and `GIT_LITERAL_PATHSPECS=1` so paths
from untrusted entry files are never read as wildcards or `:(magic)`
pathspecs (`internal/gitx/gitx.go:45-50`). `StripLocation` removes git's
location variables (`GIT_DIR`, `GIT_WORK_TREE`, `GIT_PREFIX`, …) so child
processes spawned from a hook locate the repo from their own directory; a
hook-inherited `GIT_DIR` would otherwise make git treat a subdirectory as the
work tree top and stop applying the top-level `.gitignore`
(`internal/gitx/gitx.go:20-43`). Commit SHAs that arrive from entry files
are validated by `isObjectName` (4–64 lowercase hex chars) before use in
`CommitExists` and `TypeAt` (`internal/gitx/gitx.go:185-207`).

Error policy is split: identity queries (`Head`, `Branch`, `RootCommit`,
`CommitExists`, `TypeAt`, `ConfigGet`, `RemoteURL`, `CommitSubject`) degrade
to `""`/`false` on any error, while listing/diff methods (`ListFiles`,
`TrackedFiles`, `DiffNames`, `CommitChanges`, `Status`, `Diff`) propagate
errors (`internal/gitx/gitx.go:153-231`, `internal/gitx/gitx.go:327-494`).

`HooksDir` resolves `core.hooksPath` through the NUL-safe `configGetPath`
and falls back to `git rev-parse --git-path hooks`; `resolveHooksParent`
evaluates symlinks on `..` traversals but leaves the final component
unresolved so a hook-file fingerprint can refuse a symlink
(`internal/gitx/gitx.go:273-318`).

## Callers

- **project** assembles the ignore engine: `TrackedFiles` fills
  `fsx.Options.TrackedFiles` (`internal/project/project.go:99-100`;
  `internal/fsx/ignore.go:192-196`), and `GlobalExcludesFile` feeds the
  global-exclude config (`internal/project/project.go:106-119`).
- **engine** uses `Git.Status` for uncommitted-change detection
  (`internal/engine/status.go:46-52`), and the retrieve path guards against
  an unknown origin commit with `CommitExists` before calling `Diff` with a
  12000-byte cap (`internal/engine/retrieve.go:604-632`).
- **generate** pulls `Status` for the incremental pass
  (`internal/generate/run.go:1424`).
- **hooks/cli** use `Find`, `StripLocation`, and `HooksDir` to install and
  describe hooks safely (`internal/cli/commands_hooks.go:196-313`,
  `internal/hooks/hooks.go:124-196`).
- Tests: `internal/gitx/gitx_test.go` (ListFiles/DiffNames/CommitChanges
  behavior) and `internal/gitx/hooks_path_test.go` (HooksDir and
  GlobalExcludesFile contracts).

```mermaid
flowchart LR
  subgraph gitx[internal/gitx]
    Find[Find - rev-parse top-level] --> Repo[Repo Top GitDir CommonDir]
    Repo --> EX[GlobalExcludesFile / ListFiles / TrackedFiles]
    Repo --> DF[DiffNames / CommitChanges / Status / Diff]
    Repo --> HD[HooksDir / DefaultHooksDir]
  end
  EX --> FSX[internal/fsx ignore engine via internal/project]
  DF --> ENG[internal/engine status + retrieve / internal/generate incremental]
  HD --> HK[internal/hooks installer / internal/cli commands_hooks]
```

## Pitfalls

- `Find` conflates "no git installed" and "not a repository" into
  `ErrNotRepository`; callers wanting to distinguish use `Available()`.
- Renaming files or changing `parseNameStatus`/`splitZ` affects every
  incremental diff; keep `--no-ext-diff` (external diff drivers are not
  invoked) and NUL termination.
- `ConfigGet` trims whitespace; use `configGetPath` (via `GlobalExcludesFile`
  / `HooksDir`) for path-typed keys where trailing spaces are significant.
