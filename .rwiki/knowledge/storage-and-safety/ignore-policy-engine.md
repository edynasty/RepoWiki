---
schema: 1
id: storage-and-safety/ignore-policy-engine
kind: module
title: Universal Ignore-Policy Engine
summary: 'Layered gitignore/ripgrep-style ignore engine in internal/fsx: merges .gitignore (root + nested + monorepo ancestors), git global/local excludes, .ignore/ .rgignore/.repowikiignore/.rwikiignore and opt-in ignore_files into a precedence-ordered rule list, evaluated under non-overridable security hard limits. Read it before changing ignore sources, precedence, explain-path diagnostics, or the hard-limit boundary.'
tags:
  - ignore
  - gitignore
  - security
  - hard-limit
  - glob
  - explain-path
  - monorepo
  - fsx
scope:
  - /internal/fsx/
sources:
  - path: internal/fsx/ignore.go
    lines: 190-458
    hash: 8350b835e97a07b7
    anchor: a3b340c9befb6233
  - path: internal/fsx/policy.go
    lines: 53-70
    hash: 9b2c1ad43a228ecf
    anchor: 3d189ba18e16a96d
  - path: internal/fsx/policy.go
    lines: 75-87
    hash: 9b2c1ad43a228ecf
    anchor: f59b3aec4e9f518d
  - path: internal/fsx/policy.go
    lines: 53-54
    hash: 9b2c1ad43a228ecf
    anchor: 4d246f0a60ef69b7
  - path: internal/fsx/policy.go
    lines: 10-17
    hash: 9b2c1ad43a228ecf
    anchor: 583629add74cc621
  - path: internal/fsx/ignore.go
    lines: 21-34
    hash: 8350b835e97a07b7
    anchor: fe8b735f5b9c41f9
  - path: internal/fsx/policy.go
    lines: 42-51
    hash: 9b2c1ad43a228ecf
    anchor: 95b42c72d6500f71
  - path: internal/fsx/ignore.go
    lines: 166-172
    hash: 8350b835e97a07b7
    anchor: 900df055943ca313
  - path: internal/fsx/ignore.go
    lines: 651-720
    hash: 8350b835e97a07b7
    anchor: 647a6d68fe9920ef
  - path: internal/fsx/glob.go
    lines: 24-74
    hash: 2140c8e4ea2d429e
    anchor: d0baee52e3436007
  - path: internal/fsx/ignore.go
    lines: 192-206
    hash: 8350b835e97a07b7
    anchor: d9f50355f3b7de82
  - path: internal/fsx/policy.go
    lines: 326-350
    hash: 9b2c1ad43a228ecf
    anchor: 58badc6ca00aed60
  - path: internal/fsx/ignore.go
    lines: 475-481
    hash: 8350b835e97a07b7
    anchor: 80cd6e34c97d0fd3
  - path: internal/fsx/policy.go
    lines: 24-36
    hash: 9b2c1ad43a228ecf
    anchor: 11a7b3ae1fdfdef5
  - path: internal/fsx/policy.go
    lines: 108-114
    hash: 9b2c1ad43a228ecf
    anchor: 2a883a06670adeac
  - path: internal/fsx/ignore.go
    lines: 482-524
    hash: 8350b835e97a07b7
    anchor: 0a488ea246ee2ce2
  - path: internal/fsx/open_unix.go
    lines: 1-28
    hash: 9d35df51b0686b3f
    anchor: df3536fe6e215ec3
  - path: internal/fsx/open_other.go
    lines: 1-17
    hash: e69a393b1804058f
    anchor: 0ebc29dcfd4268fc
  - path: internal/fsx/ignore.go
    lines: 90-104
    hash: 8350b835e97a07b7
    anchor: dc5602f71ce1c243
  - path: internal/fsx/ignore.go
    lines: 70-79
    hash: 8350b835e97a07b7
    anchor: a7932823728d2ff1
related:
  - storage-and-safety/file-store-and-locking
  - config-workspaces-skill/project-config
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T114750Z-640b36
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T12:05:34Z"
scope_state:
  files: 10
  hash: cbe029f9a92c5007
---

## Responsibility

`internal/fsx` decides which repository paths RepoWiki may read. `Policy` (`internal/fsx/policy.go:53-70`) holds project-level `Exclude`, `Include` and `IgnoreFiles` patterns plus a compiled `ignoreEngine`; `Policy.LoadIgnore(IgnoreOptions)` (`internal/fsx/policy.go:75-87`) attaches the engine for a project directory. Decisions are enforced in code on every read, listing and citation — never by prompt compliance (`internal/fsx/policy.go:53-54`, `:984-987`).

Reason codes returned by `Policy.Excluded` (`internal/fsx/policy.go:10-17`): `secret`, `internal`, `generated`, `ignored`, `configured`, `symlink`.

## Sources, tiers, and precedence

Ten `IgnoreTier`s order layered sources lowest-to-highest (`internal/fsx/ignore.go:21-34`): 1 `generated` (built-in `DefaultGeneratedDirs`, `internal/fsx/policy.go:42-51`), 2 `git_global` (`core.excludesFile`), 3 `git_local` (`<common-git-dir>/info/exclude`), 4 `gitignore`, 5 `ignore_file` (config `ignore_files`, e.g. `.cursorignore`), 6 `dot_ignore` (`.ignore`), 7 `rgignore`, 8 `repowikiignore`, 9 `rwikiignore`, 10 `configured` (`.rwiki/config.yaml` exclude/include). Auto-discovered filenames are fixed in `defaultAutoIgnoreFiles` (`internal/fsx/ignore.go:166-172`); opt-in names are listed in `DefaultOptionalIgnoreNames` (`:177-185`).

```mermaid
flowchart TD
  A[".gitignore / .rgignore / .rwikiignore\n(root, nested, monorepo ancestors)"] --> B
  G["git core.excludesFile\ninfo/exclude"] --> B
  C[".rwiki/config.yaml\nignore_files, exclude, include"] --> B
  B["buildIgnoreEngine\n(sort: tier, depth, order, line)"] --> E["evaluate / shouldPruneDir\n(last match wins)"]
  H["hardLimit (Phase 1)\ninternal segments + DefaultSecretPatterns"] --> E
  E --> X["PathExplanation\n(rwiki explain-path)"]
```

`buildIgnoreEngine` (`internal/fsx/ignore.go:190-458`) loads sources deterministically:

- **Git global/local**: `core.excludesFile` (tier 2, `:253-266`) and `info/exclude` (tier 3, `:268-279`) are read through `readTrustedGitIgnoreFile`; failures become sanitized `RefusedIgnoreSource` records (`:85-88`), and a failed git config lookup is recorded as `git_config_path_error` (`:255-256`) without exposing the path value.
- **Monorepo ancestors**: when `ProjectRoot` nests inside `GitTop` (linked worktrees honored via `GitCommonDir`), each ancestor dir from `GitTop` down to the root of `ProjectRoot` contributes its auto- and optional-ignore files, read through an `os.OpenRoot` at `GitTop` with a `matchPrefix` of the remaining relative path so patterns apply only inside the project subtree (`:309-344`, `:110-120`).
- **Nested discovery**: `filepath.WalkDir` from `ProjectRoot` collects root + nested rule files; symlinked dirs are skipped, and dirs named `isInternalSegment` (`:1005-1007`), `.aws`, `.ssh`, `.gnupg` or a `DefaultGeneratedDirs` entry (unless a config `include` targets beneath it) are pruned during discovery itself (`:346-408`).
- **Configured tier 10**: `Exclude` entries parse as normal rules; `Include` entries are forced to negations with order ≥ 10000 so they are the last word (`:410-436`).

All rules are then stable-sorted by tier, depth (shallowest first, ancestors negative), explicit order, source, line — evaluation is "last match wins" (`:438-455`, `:152-159`).

## Rule parsing and glob matching

`parseSingleRule` implements gitignore(5) line semantics: trailing unescaped spaces stripped, `#` comments, `!` negation (with `\!`, `\#` escapes), trailing-`/` dir-only flag, anchoring on leading `/` or an interior `/` (`internal/fsx/ignore.go:651-720`). Globs are `github.com/bmatcuk/doublestar/v4` patterns; `ignoreRule.matches` anchors to `baseDir` for nested files, matches the basename at any depth for unanchored patterns, and honors `matchPrefix` for monorepo ancestors (`:751-775`).

Separately, `fsx.Glob` (`internal/fsx/glob.go:24-74`) compiles slash-separated path patterns (used by `MatchAny` for config includes/excludes): `*`/`?` stop at `/`, `**` matches whole segments (leading `**/` or trailing `/**` collapse per `:98-124`), `[abc]`/`{a,b}` (no nesting) supported; compiled regexps are cached in a `sync.Map`. Trailing `/` means "the directory and everything below it".

## Tracked files and pruning

In a git repo, `TrackedFiles` are recorded with their ancestor dirs (`internal/fsx/ignore.go:192-206`). Git-only tiers (2–4) are skipped for tracked files during `evalSingle` (`:866-869`) — git ignore semantics apply only to untracked files, while knowledge tiers (5–10) and tier 1 still exclude tracked files; a tracked file matching a `.gitignore` rule gets an informative note suggesting `.rwikiignore`/config exclude instead (`:833-839`). `shouldPruneDir` (`:952-979`) prunes a walk only when no tracked file, tier-1 config include, or strictly-higher-tier negation can live beneath the dir; otherwise it conservatively descends.

## Security hard limits (non-overridable)

`hardLimit` (`internal/fsx/policy.go:326-350`) is Phase 1 and runs before any soft rule, on every untrusted read including rule-file discovery (`internal/fsx/ignore.go:475-481`):

- any path segment in `{.git, .hg, .svn, .jj, .rwiki, .repowiki}` → `ReasonInternal`;
- any match of `DefaultSecretPatterns` (env files, key/cert formats, credential dotfiles, `tfstate`/`tfvars`, agent auth files, `.aws/`, `.ssh/`, `.gnupg/`, kube configs — `internal/fsx/policy.go:24-36`) → `ReasonSecret`.

Matching runs on `normalizeSecurityPath` (`:288-317`): lowercased, backslash→slash, Windows drive/UNC roots and trailing dots/spaces stripped, so `.ENV` matches `.env` on case-insensitive filesystems. A small allowlist (`.env.example` etc., `:38-40`) admits conventional templates. No negation, `include`, or git-tracked status can re-admit a hard-limited path (`internal/fsx/policy.go:108-114`, `:319-325`); `PathExplanation.HardLimit` flags such decisions.

## Reading rule files safely

- Project-controlled files (explicit `ignore_files` paths, nested discoveries, monorepo ancestors) go through `readConfinedIgnoreFile` (`internal/fsx/ignore.go:482-524`): confined `os.Root` path, hard-limit check, no symlink on any component, Lstat-regular-file pre-check, 2 MiB bound enforced on the opened handle (`:460-473`), and `os.SameFile` re-verification against TOCTOU replacement.
- Git-designated files go through `readTrustedGitIgnoreFile` (`:541-609`): symlinks allowed (Git allows them) but both raw and resolved targets are classified — `core.excludesFile` needs full `hardLimit` on both, `info/exclude` is exempt from the internal-metadata check only at its canonical location; non-regular files (FIFO) and unresolvable targets are refused with a sanitized reason.
- Platform opens: `openRootNoBlock`/`openRootDirNoBlock`/`openFileNoBlock` (`internal/fsx/open_unix.go:1-28`, `!unix` fallback `internal/fsx/open_other.go:1-17`). Unix uses `O_NONBLOCK` (plus `O_DIRECTORY` for dirs) so a FIFO or device swapped between Lstat and open cannot hang the caller; non-unix uses plain `os.Open`.

## Explain-path diagnostics

`PathExplanation` (`internal/fsx/ignore.go:90-104`) is the structured output of `Root.Explain` and `rwiki explain-path <path>`: `allowed`, `reason`, `hardLimit`, `gitTracked`, `parentExcluded` (the excluded ancestor), `matchedRule` (tier/source/line/pattern, `internal/fsx/ignore.go:70-79`), `activeSources`, `refusedSources`, and a `note`. `evaluate` first walks ancestors shallowest→deepest; an excluded ancestor excludes all descendants unless a strictly higher-tier negation re-includes the exact descendant path (`higherTierInclude`, `:891-907`) or a config include targets inside a tier-1 generated dir (`:805-829`). `Policy.PromptSummary` (`:984-1003`) renders active sources and up to 12 excludes for agent prompts, guidance only.

## Pitfalls

- Depth is relative: monorepo ancestor rules use negative depth and a `matchPrefix`; editing `IgnoreOptions` plumbing without updating `matchPrefix` silently breaks ancestor scoping.
- Adding a new auto-discovered filename requires both `defaultAutoIgnoreFiles` and a new `IgnoreTier` constant plus `String()`/`tierFromString` cases (`:36-61`, `:922-947`), which are string-keyed in JSON output.
- `ignore_files` classification (`:283-307`): bare names are discovered recursively at every level; slash-paths load one confined file at root. `case-insensitive` config folds only via `CaseInsensitive`/`matchAnyFold`, not rule matching.
