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
  - path: internal/gitx/worktree.go
    lines: 11-40
    hash: 7da8c118b8f107fe
    anchor: 8a67addfb6bb1956
  - path: internal/gitx/worktree.go
    lines: 42-79
    hash: 7da8c118b8f107fe
    anchor: d30a9072ccb1b740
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
    lines: 114-151
    hash: da8cfa617f7e98fc
    anchor: 83c769d803b3146d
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
    lines: 169-170
    hash: 473a5bb93a2ae273
    anchor: 474ed1a2fffbe1f9
  - path: internal/fsx/ignore.go
    lines: 208-222
    hash: 56c9e6e39ad1ba08
    anchor: d9f50355f3b7de82
  - path: internal/project/project.go
    lines: 176-196
    hash: 473a5bb93a2ae273
    anchor: 3e2a2bee9a3e4018
  - path: internal/engine/status.go
    lines: 46-52
    hash: ba70ba130ed1d113
    anchor: 8aae55d1432552c1
  - path: internal/engine/retrieve.go
    lines: 613-647
    hash: 1f6fc87a7492c170
    anchor: 0db032ae8aeaf53a
  - path: internal/generate/run.go
    lines: 1677-1703
    hash: 7952ba17a366a72f
    anchor: 9397bfb3c0091303
  - path: internal/cli/commands_hooks.go
    lines: 263-345
    hash: 2980891cf37bc931
    anchor: 812ac3138001f378
  - path: internal/cli/commands_hooks.go
    lines: 411-439
    hash: 2980891cf37bc931
    anchor: 18ad4442003f3f5c
  - path: internal/hooks/hooks.go
    lines: 132-198
    hash: b9f0812105b4041f
    anchor: 5482e6ce6e9c3bd6
  - path: internal/hooks/hooks.go
    lines: 217-236
    hash: b9f0812105b4041f
    anchor: 80f9cde934bfaa8a
  - path: internal/cli/commands_hooks.go
    lines: 526-545
    hash: 2980891cf37bc931
    anchor: 5a296f1185bffcb5
  - path: internal/cli/commands_hooks.go
    lines: 670-694
    hash: 2980891cf37bc931
    anchor: ce9e04c8ca569610
  - path: internal/cli/commands_hooks.go
    lines: 768-828
    hash: 2980891cf37bc931
    anchor: f6c811edb1506165
  - path: internal/gitx/gitx_test.go
    hash: 1c8698cc8d7dd16d
  - path: internal/gitx/hooks_path_test.go
    hash: 4f84a9dffbc6faec
  - path: internal/gitx/worktree_test.go
    lines: 13-90
    hash: 8757e4444af22575
    anchor: 0d9efb243ef268ff
related:
  - modules/fsx
  - modules/engine
  - modules/hooks
  - modules/project
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261223T055322Z-7d8408
  commit: 6193b2031c113d73bcbc025e77e4a963355ca24c
  at: "2026-12-23T06:00:09Z"
scope_state:
  files: 9
  hash: fdb9eedc17bd28f6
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
- **Detached worktrees.** `AddDetachedWorktree` creates a temporary empty hooks
  directory and runs `git -c core.hooksPath=<dir> worktree add --detach
  --quiet <dir> <commit>` so `post-checkout` hooks never fire for an internal
  snapshot, resolves the new `Repo` via `Find` (evaluating symlinks on `Top`),
  and removes the checkout if `Find` fails
  (`internal/gitx/worktree.go:11-40`). `RemoveWorktree` runs `worktree remove
  --force` under a 30-second `context.WithoutCancel` timeout and falls back to
  `os.RemoveAll` plus `worktree prune`; `PruneDetachedWorktrees` cleans up
  leftover `<baseDir>/*/tree` (or slot) directories and prunes git metadata
  under a 15-second non-canceled timeout (`internal/gitx/worktree.go:42-79`).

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
  `fsx.IgnoreOptions.TrackedFiles` (`internal/project/project.go:169-170`;
  `internal/fsx/ignore.go:208-222`), and `GlobalExcludesFile` feeds the
  global-exclude config (`internal/project/project.go:176-196`).
- **engine** uses `Git.Status` for uncommitted-change detection
  (`internal/engine/status.go:46-52`), and the retrieve path guards against
  an unknown origin commit with `CommitExists` before calling `Diff` with a
  12000-byte cap (`internal/engine/retrieve.go:613-647`).
- **generate** calls `Head` and `Status` in `WorkTreeFingerprint` to verify
  read-only tasks do not modify the work tree
  (`internal/generate/run.go:1677-1703`).
- **hooks/cli** use `Find`, `StripLocation`, and `HooksDir` to install and
  describe hooks safely (`internal/cli/commands_hooks.go:263-345`,
  `internal/cli/commands_hooks.go:411-439`,
  `internal/hooks/hooks.go:132-198`); `cmdHookEvent` also filters events by
  the local branch allowlist (`hooks.ConfiguredBranches`/`hooks.MatchBranch`),
  skips wiki-only `post-commit` commits via `CommitOnlyTouchesWiki`, and
  records `SourceTreeHash`, while `Inspect`, `ConfiguredBranches`, and
  `SetBranches` expose and maintain the local branch filter
  (`internal/hooks/hooks.go:217-236`). Background auto-updates prune stale
  worktrees with `PruneDetachedWorktrees`
  (`internal/cli/commands_hooks.go:526-545`), skip when `manifest.json`
  already tracks a descendant commit (unless `forceIDs` is non-empty) using
  `CommitExists` and `IsAncestor` in `runAutoAttempt`
  (`internal/cli/commands_hooks.go:670-694`), and pin detached worktrees to
  the trigger commit in `openAutoEngineForCommit` via `CommitExists`,
  `AddDetachedWorktree`, and `RemoveWorktree`
  (`internal/cli/commands_hooks.go:768-828`).
- Tests: `internal/gitx/gitx_test.go` (ListFiles/DiffNames/CommitChanges
  behavior), `internal/gitx/hooks_path_test.go` (HooksDir and
  GlobalExcludesFile contracts), and `internal/gitx/worktree_test.go:13-90`
  (`TestDetachedWorktreeSkipsHooksAndCleansUp` for hook suppression and
  worktree pruning).

```mermaid
flowchart LR
  subgraph gitx[internal/gitx]
    Find[Find - rev-parse top-level] --> Repo[Repo Top GitDir CommonDir]
    Repo --> EX[GlobalExcludesFile / ListFiles / TrackedFiles]
    Repo --> DF[DiffNames / CommitChanges / Status / Diff]
    Repo --> HD[HooksDir / DefaultHooksDir]
    Repo --> WT[AddDetachedWorktree / RemoveWorktree / PruneDetachedWorktrees]
  end
  EX --> FSX[internal/fsx ignore engine via internal/project]
  DF --> ENG[internal/engine status + retrieve / internal/generate WorkTreeFingerprint]
  HD --> HK[internal/hooks installer / internal/cli commands_hooks]
  WT --> HK
```

## Pitfalls

- `Find` conflates "no git installed" and "not a repository" into
  `ErrNotRepository`; callers wanting to distinguish use `Available()`.
- Renaming files or changing `parseNameStatus`/`splitZ` affects every
  incremental diff; keep `--no-ext-diff` (external diff drivers are not
  invoked) and NUL termination.
- `ConfigGet` trims whitespace; use `configGetPath` (via `GlobalExcludesFile`
  / `HooksDir`) for path-typed keys where trailing spaces are significant.
