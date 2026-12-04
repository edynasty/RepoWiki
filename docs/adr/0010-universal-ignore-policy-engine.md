# ADR-0010: Universal Ignore Policy Engine

Status: accepted (2026-12-02)

## Context

Previously, RepoWiki combined a small hand-written glob helper in `internal/fsx`
with `git ls-files --cached --others --exclude-standard`. That approach had
three serious limitations:
1. It could not faithfully apply nested `.gitignore`, Git global/local
   excludes, `.ignore`, `.rgignore`, `.repowikiignore`, `.rwikiignore`, or
   opt-in AI-tool ignore files (`.cursorignore`, `.aiderignore`, etc.) across
   both Git and non-Git directories without external `rg` binaries.
2. Relying on `git ls-files --cached` mixed Git tracking semantics with
   RepoWiki knowledge exclusion: a tracked file excluded by `.rwikiignore`
   remained visible to `Walk`, and negations (`!`) across layers could not be
   evaluated uniformly.
3. Newly excluded source files left citing knowledge entries in `unknown`
   freshness instead of `stale`, allowing obsolete citations to linger.

## Decision

Implement a pure-Go **Universal Ignore Policy Engine** in `internal/fsx` backed
by `github.com/bmatcuk/doublestar/v4` (MIT, zero transitive dependencies),
requiring no `rg` binary and working consistently across Git repositories,
non-Git directories, Monorepos, Git worktrees, macOS, Linux, and Windows.

1. **Two-phase evaluation**:
   - **Phase 1 — Hard security limits (non-overridable)**: path confinement
     (`outside`), symlink rejection (`symlink`), internal metadata directories
     (`.git`, `.rwiki`, `.repowiki`, `.hg`, `.svn` → `internal`), and default
     secret file patterns (`secret`, e.g. `.env*`, `*.pem`, `*.key`,
     `id_rsa*`, `.npmrc`, `.netrc`). No ignore rule, `!` negation, or
     `ignore_files` entry can ever bypass Phase 1.
     Project and ancestor ignore loaders apply these limits before reading
     rules. Only Git-designated metadata and user-configured external excludes
     have a separate loading boundary; project config cannot designate them.
   - **Phase 2 — Ordered 10-tier ignore rule evaluation** (later matching rule
     wins, with full gitignore/ripgrep semantics: `*`, `?`, `[...]`, `**`, `!`
     negation, trailing `/` directory-only rules, anchored/unanchored relative
     paths, `#` comments, `\#`/`\!`/`\ ` escapes, and nested directory
     inheritance):
     1. `generated` directory defaults (`node_modules/`, `vendor/`, `dist/`,
        `build/`, `target/`, etc.)
     2. `git_global` (`git config --path --get core.excludesFile`, fallback
        `$XDG_CONFIG_HOME/git/ignore` or `~/.config/git/ignore`)
     3. `git_local` (`<common-git-dir>/info/exclude`, supporting linked Git
        worktrees)
     4. `gitignore` (root and nested `.gitignore`, plus ancestor `.gitignore`
        files up to the enclosing Git root in Monorepo subdirectories)
     5. `ignore_file` (optional opt-in project-configured files in
        `.rwiki/config.yaml`'s `ignore_files:`, e.g. `.cursorignore`,
        `.cursorindexingignore`, `.aiderignore`, `.geminiignore`,
        `.codeiumignore`, `.dockerignore`, `.npmignore`, or any confined
        project-relative path)
     6. `dot_ignore` (root and nested `.ignore`)
     7. `rgignore` (root and nested `.rgignore`)
     8. `repowikiignore` (root and nested `.repowikiignore`)
     9. `rwikiignore` (root and nested `.rwikiignore`)
     10. `configured` (`exclude` patterns in `.rwiki/config.yaml`)
2. **Git tracking vs RepoWiki exclusion semantics**:
   - For Git-layer rules (`git_global`, `git_local`, `gitignore`), a file
     already tracked in Git's index (`git ls-files -z --cached`) is not
     excluded by Git ignore files, matching Git's own tracking contract.
   - Higher-precedence RepoWiki/tool layers (`ignore_file`, `.ignore`,
     `.rgignore`, `.repowikiignore`, `.rwikiignore`, `config.exclude`) apply
     equally to tracked and untracked files so projects can exclude tracked
     generated/vendor/noise files from knowledge without untrack-committing
     them.
3. **Single policy across the whole system**: `Root.Walk`, `ReadFile`,
   `ReadLines`, `Stat`, module discovery, embedded LLM tools
   (`read_file`/`glob`/`grep`), citation verification, freshness checking,
   and incremental update all evaluate the same `fsx.Policy`.
4. **Immediate invalidation**: `internal/evidence` marks `SourceExcluded` as
   `Stale` (and includes it in `StaleSources()`), while `rwiki verify` reports
   `source_excluded` as an error so excluded files can never remain valid
   citations.
5. **External CLI boundary honesty**: `Policy.PromptSummary()` passes active
   exclusion rules into external agent prompts explicitly labelled as
   prompt-level guidance only — never as an OS sandbox — while RepoWiki
   independently rejects any excluded citation on validation and publication.
6. **Diagnostics**: `rwiki explain-path <path>...` reports whether each path is
   allowed, the exact winning rule, tier, source file, and line number (human
   and `--json`).

## Consequences

- Zero-config compatibility with `.gitignore`, Git global/local excludes,
  `.ignore`, `.rgignore`, `.repowikiignore`, and `.rwikiignore`.
- Opt-in support for AI-editor and ecosystem ignore files without silently
  changing defaults.
- Conservative directory pruning during `Walk` preserves correctness whenever
  descendant `!` negation rules exist, while skipping subtrees that have no
  applicable negations.
- Every exclusion decision is deterministic, testable, and inspectable with
  `rwiki explain-path`.
