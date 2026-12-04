---
schema: 1
id: decisions/0008-rwiki-cli-and-runtime-namespace
kind: decision
title: 'Decision: 0008-rwiki-cli-and-runtime-namespace.md'
summary: Why RepoWiki keeps its project brand and Go module path while standardising its CLI binary, Agent Skill, directory, environment variables, and Git hooks on rwiki.
tags:
  - naming
  - namespace
  - cli
  - skills
  - hooks
sources:
  - path: docs/adr/0008-rwiki-cli-and-runtime-namespace.md
    lines: 5-16
    hash: 8b0ec61a640f260b
    anchor: e6541d4c0c7083e7
  - path: docs/adr/0008-rwiki-cli-and-runtime-namespace.md
    lines: 18-41
    hash: 8b0ec61a640f260b
    anchor: 2b1618534e9698e3
  - path: docs/adr/0008-rwiki-cli-and-runtime-namespace.md
    lines: "3"
    hash: 8b0ec61a640f260b
    anchor: 0da2511cb00e3522
  - path: docs/adr/0008-rwiki-cli-and-runtime-namespace.md
    lines: 43-50
    hash: 8b0ec61a640f260b
    anchor: 8ea785462ef1c1a5
  - path: go.mod
    lines: 1-3
    hash: efe628a25faa9dba
    anchor: dffafa085095c616
  - path: cmd/rwiki/main.go
    lines: 1-12
    hash: 644d79d79743438d
    anchor: 543b6fa4546f2906
  - path: internal/project/project.go
    lines: 22-26
    hash: fe321b4cb47b900f
    anchor: 962aefc6558a68d2
  - path: internal/project/project.go
    lines: 213-232
    hash: fe321b4cb47b900f
    anchor: 952d71e6fc48dde0
  - path: internal/hooks/hooks.go
    lines: 39-42
    hash: c0e79ca8b714eac3
    anchor: e879ddcd918a6754
  - path: internal/hooks/hooks.go
    lines: 56-61
    hash: c0e79ca8b714eac3
    anchor: b3d85bece9762df0
  - path: internal/hooks/hooks.go
    lines: 348-355
    hash: c0e79ca8b714eac3
    anchor: ff935a4bc1189332
  - path: internal/fsx/ignore.go
    lines: 29-31
    hash: b2c4925ad7c3ee7f
    anchor: 0ea11ab2d7c310a3
related:
  - overview
  - modules/cli
  - modules/project
  - modules/hooks
  - modules/skillinstall
basis: documented
managed: true
origin:
  by: agent:antigravity
  commit: a1327381a236f31f66f20fd471d9723d9cede516
  at: "2026-12-02T02:42:49Z"
---

## Context

Pre-release ecosystem checks found an unrelated public project
(`he-yufeng/RepoWiki`) shipping a CLI binary named `repowiki`, `~/.repowiki/`,
`.repowikiignore`, `REPOWIKI_*` environment variables, and git hooks invoking
`repowiki`. Shipping a second tool on the same runtime namespace would cause
PATH shadowing, config collisions, and hook conflicts. Ecosystem checks found
no conflicting CLI package named `rwiki` across Homebrew, PyPI, npm,
crates.io, or pkg.go.dev
(`docs/adr/0008-rwiki-cli-and-runtime-namespace.md:5-16`).

## Decision

Keep **RepoWiki** as the project brand and `github.com/edynasty/RepoWiki` as
the repository and Go module path, while unifying the entire runtime surface
on `rwiki`: CLI entrypoint `cmd/rwiki`, Agent Skill `skills/rwiki`
(`.rwiki-skill.json`), committed project directory `.rwiki/`, per-user config
and state dirs under `rwiki/`, environment variables `RWIKI_*`, Git hook
markers `# >>> rwiki >>>` / `# <<< rwiki <<<` and `rwiki.autoupdate`, export
metadata `rwiki-export.json`, and external generation markers
`=== BEGIN RWIKI ENTRY ===` / `=== END RWIKI ENTRY ===`. Both `.rwiki/` and
legacy `.repowiki/` remain non-overridable internal security exclusions, and
`.repowikiignore` remains auto-discovered by the ignore engine
(`docs/adr/0008-rwiki-cli-and-runtime-namespace.md:18-41`). Status: accepted
(2026-12-02) (`docs/adr/0008-rwiki-cli-and-runtime-namespace.md:3`).

## Consequences

RepoWiki avoids binary, Skill, state-directory, environment-variable, and
Git-hook collisions with `he-yufeng/RepoWiki` while presenting one consistent
`rwiki` command surface across CLI, Agent Skills, CI, and release archives
(`docs/adr/0008-rwiki-cli-and-runtime-namespace.md:43-50`).

## Is the code still following it?

Yes:

- `go.mod` retains `github.com/edynasty/RepoWiki` (`go.mod:1-3`) while the
  binary entrypoint lives at `cmd/rwiki/main.go` (`cmd/rwiki/main.go:1-12`).
- Project directory and state home use `.rwiki`, `RWIKI_HOME`, and
  `XDG_STATE_HOME/rwiki` (`internal/project/project.go:22-26`,
  `internal/project/project.go:213-232`).
- Hooks use `# >>> rwiki >>>` / `# <<< rwiki <<<`, `rwiki.autoupdate`, and
  `RWIKI_HOOK_ACTIVE` (`internal/hooks/hooks.go:39-42`,
  `internal/hooks/hooks.go:56-61`, `internal/hooks/hooks.go:348-355`).
- The Universal Ignore Policy Engine reads both `.repowikiignore` and
  `.rwikiignore` while keeping both `.rwiki` and `.repowiki` as internal
  security limits (`internal/fsx/ignore.go:29-31`).
