---
schema: 1
id: config-workspaces-skill/skill-installation
kind: workflow
title: Skill Installation into Agent Homes
summary: How rwiki installs the embedded Agent Skill into per-agent skill directories (~/.agents/skills, ~/.claude/skills, ~/.gemini/config/skills), tracks ownership via .rwiki-skill.json with per-file hashes, and reports six installation states. Read it before changing `rwiki skills install/uninstall/status` or the manifest format.
tags:
  - skill
  - install
  - agents
  - manifest
  - cli
scope:
  - /internal/skillinstall/
sources:
  - path: internal/skillinstall/skillinstall.go
    lines: 1-9
    hash: 8e7e7a4b7bfbca3a
    anchor: 178fcf9be4e7f9ca
  - path: internal/skillinstall/skillinstall.go
    lines: 29-43
    hash: 8e7e7a4b7bfbca3a
    anchor: fe2c05e93a2437e4
  - path: internal/skillinstall/skillinstall.go
    lines: 45-67
    hash: 8e7e7a4b7bfbca3a
    anchor: 662e16fa8141894e
  - path: internal/skillinstall/skillinstall.go
    lines: 69-90
    hash: 8e7e7a4b7bfbca3a
    anchor: e821a727d3ed6576
  - path: internal/skillinstall/skillinstall.go
    lines: 92-115
    hash: 8e7e7a4b7bfbca3a
    anchor: e09e42a6087431c0
  - path: internal/skillinstall/skillinstall.go
    lines: 117-150
    hash: 8e7e7a4b7bfbca3a
    anchor: 44c570a69a55fac6
  - path: internal/skillinstall/skillinstall.go
    lines: 152-160
    hash: 8e7e7a4b7bfbca3a
    anchor: a63820bada0c64bc
  - path: internal/skillinstall/skillinstall.go
    lines: 172-198
    hash: 8e7e7a4b7bfbca3a
    anchor: 9dab8c2b22153890
  - path: internal/skillinstall/skillinstall.go
    lines: 200-234
    hash: 8e7e7a4b7bfbca3a
    anchor: f7a832dc57efd16e
  - path: internal/skillinstall/skillinstall.go
    lines: 236-268
    hash: 8e7e7a4b7bfbca3a
    anchor: 43a09dee59184dbd
  - path: internal/skillinstall/skillinstall.go
    lines: 270-291
    hash: 8e7e7a4b7bfbca3a
    anchor: 19feea17a82e9bf4
  - path: internal/skillinstall/skillinstall.go
    lines: 293-327
    hash: 8e7e7a4b7bfbca3a
    anchor: 597d94deae156d5a
  - path: internal/skillinstall/skillinstall.go
    lines: 346-374
    hash: 8e7e7a4b7bfbca3a
    anchor: c0739cd808257534
  - path: internal/skillinstall/skillinstall.go
    lines: 376-403
    hash: 8e7e7a4b7bfbca3a
    anchor: b902ad9dfab46198
  - path: internal/skillinstall/skillinstall.go
    lines: 405-424
    hash: 8e7e7a4b7bfbca3a
    anchor: bd7671c70721ed82
  - path: skills/rwiki/SKILL.md
    hash: 19581d539119f9db
  - path: internal/skillinstall/skillinstall.go
    lines: 107-115
    hash: 8e7e7a4b7bfbca3a
    anchor: ac591fa0999118dd
  - path: internal/skillinstall/skillinstall.go
    lines: 63-67
    hash: 8e7e7a4b7bfbca3a
    anchor: 752405c5edb8e2f6
  - path: internal/skillinstall/skillinstall.go
    lines: 45-53
    hash: 8e7e7a4b7bfbca3a
    anchor: 29eb562194a51c19
  - path: internal/skillinstall/skillinstall.go
    lines: 393-403
    hash: 8e7e7a4b7bfbca3a
    anchor: 25cd704ffcfb5b6e
  - path: internal/skillinstall/skillinstall.go
    lines: 376-391
    hash: 8e7e7a4b7bfbca3a
    anchor: 328449074f624e53
  - path: internal/cli/commands_skills.go
    lines: 15-50
    hash: 8d00b2b689b1a2d5
    anchor: 43ced7204c91e098
  - path: internal/cli/commands_skills.go
    lines: 83-96
    hash: 8d00b2b689b1a2d5
    anchor: 90942bc4959545e6
  - path: internal/cli/commands_skills.go
    lines: "69"
    hash: 8d00b2b689b1a2d5
    anchor: f82c4e1a2d5774bd
related:
  - modules/cli
basis: source
managed: true
origin:
  by: agent:paseo-default
  run: 20261204T105555Z-2af228
  commit: 74a64bc739616faacc2c6cbc1d06761edd4a91ff
  at: "2026-12-04T11:08:09Z"
scope_state:
  files: 2
  hash: c2b02e22aad06346
---

## Responsibility

`internal/skillinstall` installs the RepoWiki Agent Skill (embedded at build time from `skills/rwiki/`, e.g. `skills/rwiki/SKILL.md`) into the directories coding agents load skills from, and tracks whether an existing skill directory is RepoWiki's own, so RepoWiki can update its own files but never overwrite or delete user edits or a foreign skill of the same name without `--force` (`internal/skillinstall/skillinstall.go:1-9`).

## Target model

A `Target` is one skills directory: `Name` (`"agents"`, `"claude"`, `"antigravity"`), `Agents` (the agents that read it), `Dir` (`…/skills/rwiki`), and `Detected`, true when the agent appears installed (`internal/skillinstall/skillinstall.go:29-43`).

`GlobalTargets` (user-wide) produces three targets (`internal/skillinstall/skillinstall.go:92-115`):

- `agents` → `~/.agents/skills/rwiki`, shared by Codex, OpenCode, OMP, Cursor and Gemini CLI; always `Detected: true`.
- `claude` → `$CLAUDE_CONFIG_DIR/skills/rwiki` or `~/.claude/skills/rwiki`; detected when the directory exists or `claude` is on PATH.
- `antigravity` → `~/.gemini/config/skills/rwiki` (agent `agy`); detected when `~/.gemini` exists or `agy` is on PATH.

`DefaultEnv` resolves `Home` and `ClaudeDir` (honouring `CLAUDE_CONFIG_DIR`) and injects `LookPath` so tests can fake agent detection (`internal/skillinstall/skillinstall.go:69-90`).

`ProjectTargets` returns the in-repo equivalents `<root>/.agents/skills/rwiki` and `<root>/.claude/skills/rwiki` for teams that commit the skill with the repository (`internal/skillinstall/skillinstall.go:107-115`).

`Select` filters targets: `auto` keeps only detected ones, `all` keeps everything, otherwise it matches a comma-separated list of target or agent names and errors on any unknown name (`internal/skillinstall/skillinstall.go:117-150`).

## Ownership manifest

`write` copies the embedded files into `Dir` with `atomicfs.WriteFile` (0644, or 0755 for `scripts/*`) and writes `.rwiki-skill.json` (`ManifestName`) containing the RepoWiki `Version`, `Content` hash, and a `Files` map of per-file sha256 hashes (`internal/skillinstall/skillinstall.go:270-291`). The manifest struct is `{Version, Content, Files map[string]string}` at `internal/skillinstall/skillinstall.go:63-67`.

`ContentHash` is a 16-hex-char digest over the sorted embedded file names and per-file hashes, identifying the skill content shipped in the binary (`internal/skillinstall/skillinstall.go:152-160`). The embedded content itself is read from `skills.FS()` via `embedded()` (`internal/skillinstall/skillinstall.go:405-424`).

## Six installation states

`inspect` classifies each target into one of the six `State` constants (`internal/skillinstall/skillinstall.go:45-53`):

| State | Detection in `inspect` (`internal/skillinstall/skillinstall.go:172-198`) |
|---|---|
| `missing` | `Lstat(Dir)` fails |
| `linked` | `Dir` is a symlink (e.g. to a development checkout) — checked before the manifest |
| `foreign` | no readable `.rwiki-skill.json` (`readManifest` fails or `Files` is nil, `internal/skillinstall/skillinstall.go:393-403`) |
| `modified` | manifest present but `modifiedFile` finds a listed file that is absent or whose hash differs (`Status.Changed` names the first offender); a manifest name that is not a clean owned path also counts as modified, `internal/skillinstall/skillinstall.go:376-391` |
| `current` | `Content` hash equals the running `ContentHash()` |
| `outdated` | installed by RepoWiki, `Content` hash differs (older content) |

```mermaid
stateDiagram-v2
    [*] --> missing: Lstat fails
    [*] --> linked: Dir is a symlink
    [*] --> foreign: no .rwiki-skill.json
    linked --> linked
    [*] --> modified: manifest file hash differs
    [*] --> current: m.Content == ContentHash()
    [*] --> outdated: m.Content != ContentHash()
    current --> current: install: no-op
    outdated --> current: install: removeOwned + atomic copy
    modified --> modified: install: left alone unless --force
    foreign --> foreign: install: left alone unless --force
    linked --> linked: install: never touched; uninstall --force removes the link only
```

## Install / uninstall semantics

`Install(targets, version, force)` (`internal/skillinstall/skillinstall.go:200-234`):

- `current` → skipped.
- `outdated` → `removeOwned` deletes only the manifest's own files, then a fresh atomic copy.
- `foreign` / `linked` / `modified` → left alone unless `force`, which does `os.RemoveAll(Dir)` first. Errors per target are joined and returned; the result is a re-`Inspect` of all targets.

`Uninstall(targets, force)` (`internal/skillinstall/skillinstall.go:236-268`): `missing` is a no-op; `current`/`outdated` go through `removeOwned` (user files added next to the skill stay); `foreign`/`linked`/`modified` are kept unless `force` — for `linked`, force removes just the symlink, not the target it points at.

`removeOwned` (`internal/skillinstall/skillinstall.go:293-327`) deletes only manifest-listed files whose current hash still matches the recorded one, then removes now-empty directories and the manifest. Manifest names pass through `ownedPath`/`validName` (`internal/skillinstall/skillinstall.go:346-374`): clean slash-separated relative names without hidden segments, traversal, or absolute paths; anything else is refused, so a malicious or hand-edited manifest cannot make RepoWiki touch paths outside the skill directory.

## CLI entry points

`rwiki skills install|uninstall|status [--agent A] [--project] [--force]` is handled by `cmdSkills` in `internal/cli/commands_skills.go:15-50`: default `--agent` selection is `auto` for install/uninstall and `all` for status; `--project` switches to `ProjectTargets` via `project.Discover`, otherwise `GlobalTargets` with `exec.LookPath` detection (`internal/cli/commands_skills.go:83-96`). Status output lists each target with state, directory, agents, detection, and the edited filename when `modified`. Errors surface as `engine.CodeConflict` in text mode; in `--json` the error is embedded in the output document. `rwiki doctor` also inspects global targets and suggests `rwiki skills install` for non-missing states (see `modules/cli`).

## Pitfalls

- `inspect` uses `Lstat`, so a broken symlink is still `linked` — never follow it.
- A `modified` directory cannot be safely updated in place: `Install` removes the whole directory only under `--force`.
- The shared `agents` target always reports `Detected: true`, so `--agent auto` installs into `~/.agents/skills` even when no listed agent is present; use `all`/explicit names otherwise.
- After installing, a new agent session is needed for agents to pick the skill up (CLI status hint, `internal/cli/commands_skills.go:69`).
