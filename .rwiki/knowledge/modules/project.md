---
schema: 1
id: modules/project
kind: module
title: internal/project — locating the project, its configuration and its file view
summary: Answers which directory is the project root, where its knowledge and configuration live, and what the committed configuration says, builds the Universal Ignore Policy view, and refuses linked `.rwiki` content. Read it before changing discovery, config loading, ignore wiring or initialisation.
tags:
  - project
  - discovery
  - configuration
  - ignore
  - security
scope:
  - internal/project/**
sources:
  - path: internal/project/project.go
    lines: 1-5
    hash: 3951a0e2346feef1
    anchor: df4386dd16f44d53
  - path: internal/project/project.go
    lines: 29-41
    hash: 3951a0e2346feef1
    anchor: 525fe0a7738ea544
  - path: internal/project/project.go
    lines: 22-23
    hash: 3951a0e2346feef1
    anchor: 1375c339269802b9
  - path: internal/project/project.go
    lines: 42-49
    hash: 3951a0e2346feef1
    anchor: 505f165bcd598f17
  - path: internal/project/project.go
    lines: 52-60
    hash: 3951a0e2346feef1
    anchor: 93d146d5e01107c2
  - path: internal/project/project.go
    lines: 62-68
    hash: 3951a0e2346feef1
    anchor: 6b2c796e46df5b80
  - path: internal/project/project.go
    lines: 69-82
    hash: 3951a0e2346feef1
    anchor: d968a4d4d6cbeb4f
  - path: internal/project/project.go
    lines: 154-216
    hash: 3951a0e2346feef1
    anchor: 1ac1b2416d3e6fca
  - path: internal/project/project.go
    lines: 188-206
    hash: 3951a0e2346feef1
    anchor: d75372da41267bb7
  - path: internal/project/project.go
    lines: 208-216
    hash: 3951a0e2346feef1
    anchor: fb8b186cdc3fd7c7
  - path: internal/project/project.go
    lines: 25-26
    hash: 3951a0e2346feef1
    anchor: fc27808c010b68c2
  - path: internal/project/project.go
    lines: 218-225
    hash: 3951a0e2346feef1
    anchor: b76d9cabe9dd4dd4
  - path: internal/project/project.go
    lines: 227-246
    hash: 3951a0e2346feef1
    anchor: 66dd4b8403602847
  - path: internal/project/project.go
    lines: 80-115
    hash: 3951a0e2346feef1
    anchor: a2415d44d6a4bb82
  - path: internal/project/project.go
    lines: 117-145
    hash: 3951a0e2346feef1
    anchor: b87d6872cb505c43
  - path: internal/project/project.go
    lines: 146-152
    hash: 3951a0e2346feef1
    anchor: 76cc7555aecabd1f
  - path: internal/project/config.go
    lines: 25-33
    hash: 80d5f14324632546
    anchor: cc06d92e28f9ee92
  - path: internal/project/config.go
    lines: 35-56
    hash: 80d5f14324632546
    anchor: 997df38084f96d39
  - path: internal/project/config.go
    lines: 64-125
    hash: 80d5f14324632546
    anchor: 32dc65c44741b14a
  - path: internal/project/config.go
    lines: 111-159
    hash: 80d5f14324632546
    anchor: 9b206acd1fe9935b
  - path: internal/project/config.go
    lines: 160-190
    hash: 80d5f14324632546
    anchor: f5c7eafbecfa8c0a
  - path: internal/project/config.go
    lines: 206-225
    hash: 80d5f14324632546
    anchor: a979f6a5bd8c01b8
  - path: internal/project/project.go
    lines: 248-262
    hash: 3951a0e2346feef1
    anchor: "6991104098755692"
  - path: internal/project/config.go
    lines: 206-294
    hash: 80d5f14324632546
    anchor: ed5491a2d4969c74
  - path: internal/project/config.go
    lines: 64-80
    hash: 80d5f14324632546
    anchor: 079b4d4b98b09a5d
  - path: internal/project/config.go
    lines: 21-23
    hash: 80d5f14324632546
    anchor: df78b41b17bfc2de
  - path: internal/project/config.go
    lines: 126-142
    hash: 80d5f14324632546
    anchor: 5f613939d61a1c20
  - path: internal/project/config.go
    lines: 206-214
    hash: 80d5f14324632546
    anchor: e9e89ec8e427fb03
related:
  - modules/fsx
  - modules/gitx
basis: source
managed: true
origin:
  by: agent:sol
  commit: 83f7411c3527a7f3f23d5702f0e02f2a67eb109c
  at: "2026-12-02T12:43:51Z"
scope_state:
  files: 4
  hash: 9b242e0e78257108
---

## Responsibility

`internal/project` answers three questions: which directory is the project
root, where its knowledge and configuration live, and what the committed
project configuration says. A project is a directory whose knowledge lives in
`<root>/.rwiki/knowledge`; derived state (index caches, run records) lives
in the per-user RepoWiki home, keyed by the work tree path
(`internal/project/project.go:1-5`).

## The Project value

`Project` holds the absolute root, the enclosing git work tree (nil outside
git), the loaded configuration, whether `.rwiki/config.yaml` exists, and
the home directory (`internal/project/project.go:29-41`). `DirName` is
`".rwiki"` (`internal/project/project.go:22-23`), and path helpers return
`<root>/.rwiki`, its `knowledge/` child and `config.yaml`
(`internal/project/project.go:42-49`). `Name` is the configured name or the
root's base name (`internal/project/project.go:52-60`).

`StateDir` hashes the absolute root path and appends six hash bytes to the
sanitised base name, so a moved checkout gets a fresh, rebuildable state
directory instead of another checkout's
(`internal/project/project.go:62-68`). `RelRoot` is the root relative to the
git top, empty when they coincide or there is no git
(`internal/project/project.go:69-82`).

## Discovery

`Discover` resolves symlinks, starts from the directory (or its parent for a
file), finds the enclosing git repository, then walks upwards looking for
`.rwiki/config.yaml`, stopping at the git top
(`internal/project/project.go:154-216`). The nearest initialised ancestor
wins, which is what lets a monorepo hold several projects; without one the
git top is the root, and outside git the starting directory is an
uninitialised root (`internal/project/project.go:188-206`). If the resolved
root is not inside the work tree, the git repository is dropped
(`internal/project/project.go:208-216`). `Require` returns
`ErrNotInitialized` (`"project is not initialised (run: rwiki init)"`) for
commands that need a config file (`internal/project/project.go:25-26`,
`internal/project/project.go:218-225`).

`Home` honours `RWIKI_HOME`, then `%LocalAppData%\rwiki` on Windows, then
`XDG_STATE_HOME/rwiki`, then `~/.local/state/rwiki`
(`internal/project/project.go:227-246`).

## Read policy and file access

`Policy` maps the project configuration's `exclude`, `include` and
`ignore_files` into an `fsx.Policy` and loads the Universal Ignore Policy
Engine via `LoadIgnore` (`internal/project/project.go:80-115`). When a git
repository is present it supplies `GitTop`, `GitCommonDir`, `TrackedFiles`
(from `p.Git.TrackedFiles`) and `GitGlobalIgnore` via
`resolveGitGlobalIgnore` (`internal/project/project.go:117-145`), which
distinguishes unset, explicitly empty, and failed Git path expansion. The
last case gets a sanitized refusal, even when Git discovery itself failed.
The default uses `$XDG_CONFIG_HOME/git/ignore` if an absolute XDG directory
is set, otherwise `~/.config/git/ignore`; a missing XDG file does not trigger
HOME fallback. `GIT_CONFIG_GLOBAL=/dev/null` disables the default for isolation.

`OpenRoot` calls `fsx.Open(p.Root, p.Policy(), nil)`
(`internal/project/project.go:146-152`): listing walks through the unified
ignore engine directly rather than delegating to `git ls-files
--exclude-standard`, so `.rwikiignore`/`.repowikiignore`/`.ignore`/`.rgignore`
negations and Git tracked semantics apply identically across discovery, reads,
citations and verification.

## Configuration

The configuration file (`.rwiki/config.yaml`) is repository content and
therefore untrusted: the type comment states it can narrow what RepoWiki
reads or opt into additional project ignore files, but can never choose a
model endpoint, an agent command, an update mode that spends model quota, or
re-admit secret files — those live in the user configuration and local git
config (`internal/project/config.go:25-33`). Fields are `version`, `name`,
`language` (BCP 47 tag), `exclude`, `include` (re-admits generated or ignored
paths, never security hard limits), `ignore_files` (selectively loads
ecosystem ignore files such as `.cursorignore`, `.aiderignore`,
`.dockerignore`, or a confined relative path) and `modules`
(`internal/project/config.go:35-56`).

`LoadConfig` opens the parent `.rwiki` directory via shared `fsx.OpenRealDir`
(`os.Lstat`, `os.OpenRoot`, and `os.SameFile` — refusing symlinked or
non-directory `.rwiki`), returns defaults for a missing file, reads
`config.yaml` via `fsx.ReadRegularInRoot` (bounded regular file, Unix
`O_NONBLOCK`, `f.Stat()`/`os.SameFile`), and sanitizes YAML parse errors so raw
scalar values from untrusted files are never echoed
(`internal/project/config.go:64-125`). It decodes with `KnownFields(true)`,
rejects a config version newer than the build supports (`upgrade rwiki`),
defaults the language to `en`, compiles every glob in `exclude`, `include` and
`modules`, and validates every `ignore_files` entry with `fsx.Clean` so
non-relative paths fail at load time (`internal/project/config.go:111-159`).
`SaveConfig` writes a header comment and the YAML atomically through
`fsx.OpenRealDir`/`EnsureRealDir` and `atomicfs.WriteFileInRoot`
(`internal/project/config.go:160-190`).

`Init` is idempotent: it first rejects `--private` without a git repository
and calls `checkDirs`, which refuses a `.rwiki` or `knowledge/` that is a
symbolic link or not a directory, so nothing is created below a link
(`internal/project/config.go:206-225`,
`internal/project/project.go:248-262`). It then creates `knowledge/` with a
`.gitkeep`, writes the default configuration when absent, writes
`.rwiki/.gitignore` covering `.txn/` and `.tmp-*`, and with `--private`
appends the directory to `<Git.CommonDir>/info/exclude` so the knowledge base
stays out of version control (`internal/project/config.go:206-294`).
`Discover` uses `hasProjectConfig` (refusing symlinked or non-directory `.rwiki`
instead of following it) and `Init`/`SaveConfig` operate strictly through
confined `os.Root` handles (`internal/project/config.go:64-80`).

## Pitfalls and change checklist

- `Discover` never walks above the git top, so a `.rwiki` directory outside
  the repository is ignored; initialise inside the work tree.
- `KnownFields(true)` means a configuration key added in a newer release makes
  older builds fail to load the file rather than ignore it; bump `version`
  deliberately (`internal/project/config.go:21-23`,
  `internal/project/config.go:126-142`).
- `StateDir` depends on the absolute path; moving or renaming a checkout
  orphans run records and caches (they are rebuildable, not migrated).
- `Init --private` needs a git repository and returns an error otherwise, and
  it returns that before creating anything
  (`internal/project/config.go:206-214`).
- `.rwiki` and `knowledge/` are refused when they are links, by both
  `LoadConfig`'s reader path and `Init`; do not add an `os.MkdirAll` or
  `os.ReadFile` that follows one (`internal/project/config.go:64-80`,
  `internal/project/project.go:248-262`).
- The project configuration cannot override security hard limits or select
  executors; do not add model or executor settings here
  (`internal/project/config.go:25-33`).
