---
schema: 1
id: modules/gitx
kind: module
title: internal/gitx — read-only git plumbing with a sanitised environment
summary: Runs the git commands RepoWiki needs by shelling out with optional locks off, git's location and pathspec variables stripped, and only hex object names and literal pathspecs reaching git. Read it before adding a git call or parsing git output.
tags:
  - git
  - plumbing
  - processes
  - security
scope:
  - internal/gitx/**
sources:
  - path: internal/gitx/gitx.go
    lines: 237-325
    hash: da37566799bf20ff
    anchor: 955f5eb74e53bd35
  - path: internal/gitx/gitx.go
    lines: 360-369
    hash: da37566799bf20ff
    anchor: 17f536c30d9b309e
  - path: internal/gitx/gitx.go
    lines: 1-4
    hash: da37566799bf20ff
    anchor: 0d7f936f5a5dc6a1
  - path: internal/gitx/gitx.go
    lines: 55-64
    hash: da37566799bf20ff
    anchor: ff7054e62617aa66
  - path: internal/gitx/gitx.go
    lines: 306-323
    hash: da37566799bf20ff
    anchor: 313c9ff7ec03782c
  - path: internal/gitx/gitx.go
    lines: 51-52
    hash: da37566799bf20ff
    anchor: 0327a644af46cd51
  - path: internal/gitx/gitx.go
    lines: 66-79
    hash: da37566799bf20ff
    anchor: 964302c610a502e3
  - path: internal/gitx/gitx.go
    lines: 73-105
    hash: da37566799bf20ff
    anchor: 3b19ba5fb2d02f8b
  - path: internal/gitx/gitx.go
    lines: 92-112
    hash: da37566799bf20ff
    anchor: 33221d4d4e7b80f6
  - path: internal/gitx/gitx.go
    lines: 119-151
    hash: da37566799bf20ff
    anchor: c58da50f29cbe2a3
  - path: internal/gitx/gitx.go
    lines: 20-50
    hash: da37566799bf20ff
    anchor: 8817f424d94b201a
  - path: internal/gitx/gitx.go
    lines: 19-42
    hash: da37566799bf20ff
    anchor: c98c06c09555a2a2
  - path: internal/gitx/gitx.go
    lines: 44-49
    hash: da37566799bf20ff
    anchor: 4b9ad733dde4c785
  - path: internal/gitx/gitx.go
    lines: 133-140
    hash: da37566799bf20ff
    anchor: 51caacb7638a73b7
  - path: internal/gitx/gitx.go
    lines: 142-149
    hash: da37566799bf20ff
    anchor: 99342314ad3b7a9e
  - path: internal/gitx/gitx.go
    lines: 151-163
    hash: da37566799bf20ff
    anchor: 342ac7703895a2c8
  - path: internal/gitx/gitx.go
    lines: 165-187
    hash: da37566799bf20ff
    anchor: 2b4be93b71f2b75a
  - path: internal/gitx/gitx.go
    lines: 189-211
    hash: da37566799bf20ff
    anchor: 914f8454fb445640
  - path: internal/gitx/gitx.go
    lines: 339-348
    hash: da37566799bf20ff
    anchor: 85a3bc1f607294af
  - path: internal/gitx/gitx.go
    lines: 352-362
    hash: da37566799bf20ff
    anchor: 5429ed2520789d79
  - path: internal/gitx/gitx.go
    lines: 325-333
    hash: da37566799bf20ff
    anchor: 1f0938f13ceced4d
  - path: internal/gitx/gitx.go
    lines: 335-351
    hash: da37566799bf20ff
    anchor: 39b6de012e3ef095
  - path: internal/gitx/gitx.go
    lines: 353-373
    hash: da37566799bf20ff
    anchor: cd02ad049a39a922
  - path: internal/gitx/gitx.go
    lines: 375-404
    hash: da37566799bf20ff
    anchor: 699ea43837261e65
  - path: internal/gitx/gitx.go
    lines: 406-414
    hash: da37566799bf20ff
    anchor: 056d6826863e06c0
  - path: internal/gitx/gitx.go
    lines: 416-428
    hash: da37566799bf20ff
    anchor: 14d7aced004db096
  - path: internal/gitx/gitx.go
    lines: 430-437
    hash: da37566799bf20ff
    anchor: 805f372b336ef4f4
  - path: internal/gitx/gitx.go
    lines: 439-441
    hash: da37566799bf20ff
    anchor: 9a8cd833c1f549ec
  - path: internal/gitx/gitx.go
    lines: 443-449
    hash: da37566799bf20ff
    anchor: 4314e79a315ff073
  - path: internal/project/project.go
    lines: 84-145
    hash: 3951a0e2346feef1
    anchor: 275c2c5886753c71
  - path: internal/engine/engine.go
    lines: 52-60
    hash: bbbf80f0b2b9231b
    anchor: 3f33ff888a23740f
  - path: internal/engine/status.go
    lines: 36-60
    hash: ba70ba130ed1d113
    anchor: 242bf10fc16f0fc5
  - path: internal/hooks/hooks.go
    lines: 123-129
    hash: c0e79ca8b714eac3
    anchor: 6af457884c6e9576
  - path: internal/cli/commands_hooks.go
    lines: 310-315
    hash: 0e4709ca32af27c2
    anchor: 62291065d7523f59
  - path: internal/generate/run.go
    lines: 1000-1145
    hash: d9b26118622c164d
    anchor: 475b3850ab66f255
  - path: internal/engine/retrieve.go
    lines: 598-637
    hash: 47384876380bc8c1
    anchor: 08ad6d8bee22ec9a
  - path: internal/engine/status.go
    lines: 49-57
    hash: ba70ba130ed1d113
    anchor: 0d41c81a15d1e1a3
related:
  - modules/project
  - modules/generate
  - modules/engine
basis: source
managed: true
origin:
  by: agent:neon
  commit: 529e8dfee99b08ed41467e4c360eb02cc965cf0b
  at: "2026-12-03T06:37:53Z"
scope_state:
  files: 4
  hash: 63ca123bcc5c1774
---

## Responsibility

`internal/gitx` runs the git plumbing RepoWiki needs by shelling out to the
user's git with optional locks disabled, so RepoWiki never contends with a
concurrent git operation for the index lock (`internal/gitx/gitx.go:1-4`). It
does not implement any git semantics of its own; it parses machine-readable
output into small Go types.

## Key types

- `Repo{Top, GitDir, CommonDir}`: the work tree root, this work tree's git
  dir, and the shared git dir (they differ in a linked worktree)
  (`internal/gitx/gitx.go:55-64`).
- `Change{Status, Path, OldPath}`: one changed path, with status bytes
  `A M D R C T U ?` documented on the type
  (`internal/gitx/gitx.go:306-323`).
- `ErrNotRepository` is returned for a directory outside a work tree, and
  also when git is not on PATH (`internal/gitx/gitx.go:51-52` and
  `internal/gitx/gitx.go:66-79`).

## Discovery and process execution

`Find` runs `git rev-parse --show-toplevel --absolute-git-dir --git-common-dir`,
requires exactly three lines, and trims each line with platform-aware
`trimGitPathLine` (preserving trailing spaces and Unix trailing CRs)
(`internal/gitx/gitx.go:73-105`). A relative
common dir is joined to the starting dir, and `CommonDir` is symlink-resolved
so `LinkedWorktree` can compare the two paths
(`internal/gitx/gitx.go:92-112`).

`run` (`internal/gitx/gitx.go:119-151`) is the single execution point:
- applies a 2-minute timeout when the context has no deadline;
- runs git with `gitEnv()`: `GIT_OPTIONAL_LOCKS=0`, `LC_ALL=C`,
  `GIT_TERMINAL_PROMPT=0` and `GIT_LITERAL_PATHSPECS=1`, on top of an
  environment with git's location and pathspec variables stripped
  (`internal/gitx/gitx.go:20-50`);
- returns stdout and wraps failures in `gitError` (`git <args>: <stderr>`),
  preserving `*exec.ExitError` via `Unwrap()` so callers like `configGetPath`
  distinguish unset config keys (exit code 1) from command failures.

`StripLocation` drops `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_PREFIX`,
`GIT_COMMON_DIR`, the object-dir variables, `GIT_NAMESPACE` and the four
pathspec glob variables. RepoWiki always locates the repository from a
directory, so inheriting `GIT_DIR` from a hook in a linked worktree would make
git treat a subdirectory as the work tree top and stop applying the top-level
`.gitignore` (`internal/gitx/gitx.go:19-42`). `GIT_LITERAL_PATHSPECS=1` keeps
a path taken from an entry file from being read as a wildcard or `:(magic)`
(`internal/gitx/gitx.go:44-49`).

`LC_ALL=C` matters: parsers depend on English porcelain/`--name-status`
output. `GIT_TERMINAL_PROMPT=0` means a call can never block on a credential
prompt.

## Read operations

- `Head` uses `rev-parse --verify -q HEAD`, returning `""` on an unborn branch
  (`internal/gitx/gitx.go:133-140`).
- `Branch` uses `symbolic-ref --short -q HEAD`, `""` when detached
  (`internal/gitx/gitx.go:142-149`).
- `RootCommit` returns the last field of `rev-list --max-parents=0 HEAD`, i.e.
  the oldest root commit, used to identify a project across clones; `""` when
  there is no commit (`internal/gitx/gitx.go:151-163`).
- `CommitExists` accepts only a hexadecimal object name (4-64 lowercase hex
  digits, `isObjectName`) and checks `cat-file -e <sha>^{commit}`; the value
  comes from untrusted entry files and is passed to git as an argument
  (`internal/gitx/gitx.go:165-187`).
- `TypeAt` runs `ls-tree -z <commit> -- <path>` and returns `blob` (a file or
  symbolic link), `tree`, `commit` (a submodule) or `""` when the path is
  absent, the commit is not a hex object name, or the output is not exactly
  one record for that path (`internal/gitx/gitx.go:189-211`).
- `HooksDir` queries `core.hooksPath` via NUL-terminated `configGetPath`
  (`git config --path --null --get`, preserving trailing spaces and Unix legal
  trailing CRs). It anchors relative paths at the work-tree root and resolves
  directory aliases before `..`, with `rev-parse --git-path hooks` as the
  fallback when unset. `DefaultHooksDir` uses the common Git directory
  (`internal/gitx/gitx.go`).
- `ListFiles` runs `ls-files -z --cached --others --exclude-standard
  --deduplicate` **relative to the given dir**, so paths come back relative to
  that dir; deleted tracked files may be listed and the caller must
  check existence (`internal/gitx/gitx.go:339-348`).
- `TrackedFiles` runs `ls-files -z --cached` relative to `dir` to return paths
  tracked in the git index (`internal/gitx/gitx.go:352-362`). The ignore
  policy uses it to distinguish Git tracking semantics (tracked files stay
  readable despite `.gitignore`) from RepoWiki knowledge exclusions
  (`.rwikiignore`, `.repowikiignore`, `.ignore`, `.rgignore`, configured
  `ignore_files`, `config.exclude` and security hard limits).
- `GlobalExcludesFile` queries `core.excludesFile` via NUL-terminated
  `configGetPath`, anchors relative paths at `r.Top` without lexical cleanup,
  and returns `(path, configured, err)` to distinguish absence, explicit
  empty values, and a failed lookup (`internal/gitx/gitx.go`).

## Change listing

`DiffNames(from, to)` uses `diff --name-status -z -M --no-ext-diff`
(`internal/gitx/gitx.go:325-333`). `CommitChanges(sha)` first checks whether
`sha^1` resolves: when the commit has a first parent it runs `diff-tree` with
`sha^1 sha` explicitly, because `diff-tree` prints nothing for a merge commit
unless told which parent to compare with; otherwise (a root commit) it uses
`diff-tree --root` so every path is listed
(`internal/gitx/gitx.go:335-351`).

Both go through `parseNameStatus`, which handles the three-field `R`/`C`
records (`old`, `new`) and the two-field records for everything else, and
stops early if a record is truncated (`internal/gitx/gitx.go:353-373`).

`Status` uses `status --porcelain=v1 -z --untracked-files=all --no-renames`
and collapses the two status columns into one byte: `??` → `?`; any `U`, or
`AA`/`DD` → `U`; a `D` on either side → `D`; `A` in the index → `A`;
otherwise `M` (`internal/gitx/gitx.go:375-404`). Rename detection is
deliberately off here, so a staged rename appears as `D` + `A`.

## Content and diffs

`ShowFile` returns `git show <commit>:<path>` (`internal/gitx/gitx.go:406-414`).
`Diff(commit, maxBytes, paths...)` produces a `-U3` diff from a commit to the
work tree and appends a `[diff truncated]` marker when it exceeds `maxBytes`
(`internal/gitx/gitx.go:416-428`). `CommitSubject` is `log -1 --format=%s`
(`internal/gitx/gitx.go:430-437`); `RemoteURL` reads `remote.origin.url`
through `ConfigGet` (`internal/gitx/gitx.go:439-441`).

`splitZ` trims trailing NULs and splits on NUL; empty output yields `nil`
(`internal/gitx/gitx.go:443-449`). Every list-parsing call uses `-z` so paths
with newlines or quotes survive.

## How it is used

`project.Discover` uses `gitx.Find` and keeps a `*gitx.Repo` on the project,
and `project.Policy` calls `TrackedFiles` and `GlobalExcludesFile` to populate
the Universal Ignore Policy Engine (`internal/project/project.go:84-145`).
`engine` opens the project (`internal/engine/engine.go:52-60`) and uses
`e.P.Git.Status` in `Status` (`internal/engine/status.go:36-60`). `hooks` uses
`HooksDir` (`internal/hooks/hooks.go:123-129`) and builds the detached
updater's environment with `StripLocation`
(`internal/cli/commands_hooks.go:310-315`). `generate` fingerprints the work
tree from `Status`, config and default and effective hooks
(`internal/generate/run.go:1000-1145`), and
`engine.sourceDiff` refuses a citation unless `CommitExists` holds and
`TypeAt` says the path was a blob (or is a current regular file), then diffs
it (`internal/engine/retrieve.go:598-637`).

## Pitfalls

- Some accessors return zero values on errors. Use error-returning `Run`,
  `Status` and `HooksDir` where absence and failure must be distinct
  (`internal/gitx/gitx.go`).
- Object names are validated (`isObjectName`) but paths are not: a path from
  an entry file is safe only because `GIT_LITERAL_PATHSPECS=1` makes git treat
  it literally. Do not drop that variable or pass a path to a call that
  interprets revisions.
- `ListFiles` and `TrackedFiles` paths are relative to the directory passed
  in, not to `Repo.Top`; mixing the two breaks status-prefix logic
  (`internal/engine/status.go:49-57` strips a project prefix from
  `Repo.Top`-relative paths).
- `Status` merges staged and unstaged state into one byte; do not use it to
  decide what is staged.
- Adding a call that writes (checkout, reset, apply) breaks the package's
  stated contract of never contending for locks; keep gitx read-only.

## Change checklist

1. Use `-z` and parse with `splitZ` for any new list output.
2. Keep `GIT_OPTIONAL_LOCKS=0` and `gitEnv()`; a write call would need a
   different helper and a documented reason.
3. Add coverage in the package's integration tests (real repositories) or its
   unit tests (parsers) for a new parser.
