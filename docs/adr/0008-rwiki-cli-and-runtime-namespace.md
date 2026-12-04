# ADR-0008: Keep RepoWiki brand; separate CLI and runtime namespace as `rwiki`

Status: accepted (2026-12-02)

## Context

Pre-release ecosystem verification found a separate public open-source project
(`he-yufeng/RepoWiki`) that installs a CLI named `repowiki`, uses `~/.repowiki/`,
`.repowikiignore`, `.repowiki-state.json`, `REPOWIKI_*` environment variables,
and git hooks invoking `repowiki`. Shipping a second CLI binary named
`repowiki` with overlapping config/state/env namespaces would cause silent PATH
shadowing, config corruption, and hook collisions for users who install both
tools.

We audited `rwiki` across Homebrew, PyPI, npm, crates.io, pkg.go.dev, GitHub,
and local PATH: zero collisions in Go, Homebrew, PyPI, npm, or crates.io (the
only unrelated historical package is an old Ruby web wiki gem).

## Decision

1. Retain **RepoWiki** as the project name and `github.com/edynasty/RepoWiki`
   as the repository and Go module path.
2. Standardise the entire runtime surface on **`rwiki`**:
   - CLI binary and Go entrypoint: `cmd/rwiki` → `rwiki`
   - Agent Skill directory and name: `skills/rwiki/`, `name: rwiki`, metadata
     file `.rwiki-skill.json`
   - Committed in-repository directory: `.rwiki/` (`.rwiki/config.yaml`,
     `.rwiki/knowledge/`)
   - Per-user config and state directories: `<UserConfigDir>/rwiki/config.yaml`
     and `<XDG_STATE_HOME>/rwiki` (`~/.local/state/rwiki`)
   - Environment variables: `RWIKI_HOME`, `RWIKI_CONFIG`, `RWIKI_LLM_*`,
     `RWIKI_HOOK_*`, `RWIKI_AUTO_DELAY`
   - Git hook markers and config keys: `# >>> rwiki >>>` / `# <<< rwiki <<<`,
     `rwiki.autoupdate`
   - Export metadata file: `rwiki-export.json`
   - External generation markers: `=== BEGIN RWIKI ENTRY ===` /
     `=== END RWIKI ENTRY ===`
3. As a security hard limit, treat **both** `.rwiki/` and legacy `.repowiki/`
   as internal directories that cannot be cited or exposed as repository source
   files, and still read `.repowikiignore` in the Universal Ignore Policy Engine
   for zero-friction migration.

## Consequences

- Zero binary, Skill, state-directory, environment-variable, or Git-hook
  collisions with `he-yufeng/RepoWiki`.
- Single consistent user-facing command (`rwiki`) across CLI, Agent Skills,
  Git hooks, documentation, CI, and GoReleaser archives.
- Pre-1.0 repositories created with `.repowiki/` must rename `.repowiki/` to
  `.rwiki/` (there are no public releases prior to v0.1.0).
