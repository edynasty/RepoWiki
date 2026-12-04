---
schema: 1
id: modules/skillinstall
kind: module
title: internal/skillinstall — installing the RepoWiki skill into agent directories
summary: Copies the embedded RepoWiki Agent Skill into the per-user or per-project skill directories that coding agents load, tracks what it wrote with a manifest, and refuses to overwrite or delete foreign, linked or user-modified directories without force. Read it before changing install targets, state detection or uninstall behaviour.
tags:
  - skills
  - installation
  - agents
  - manifest
  - uninstall
scope:
  - internal/skillinstall/**
sources:
  - path: internal/skillinstall/skillinstall.go
    lines: 1-9
    hash: 8e7e7a4b7bfbca3a
    anchor: 178fcf9be4e7f9ca
  - path: internal/skillinstall/skillinstall.go
    lines: 32-43
    hash: 8e7e7a4b7bfbca3a
    anchor: 8ee253ce6c350281
  - path: skills/embed.go
    lines: 12-13
    hash: ff1e4f69fa0bb729
    anchor: 19ea4328c0a75d0c
  - path: internal/skillinstall/skillinstall.go
    lines: 92-105
    hash: 8e7e7a4b7bfbca3a
    anchor: c6952a3f966071b4
  - path: internal/skillinstall/skillinstall.go
    lines: 107-115
    hash: 8e7e7a4b7bfbca3a
    anchor: ac591fa0999118dd
  - path: internal/skillinstall/skillinstall.go
    lines: 117-150
    hash: 8e7e7a4b7bfbca3a
    anchor: 44c570a69a55fac6
  - path: internal/skillinstall/skillinstall.go
    lines: 29-30
    hash: 8e7e7a4b7bfbca3a
    anchor: 2645c3748e0b0dfa
  - path: internal/skillinstall/skillinstall.go
    lines: 63-67
    hash: 8e7e7a4b7bfbca3a
    anchor: 752405c5edb8e2f6
  - path: internal/skillinstall/skillinstall.go
    lines: 162-198
    hash: 8e7e7a4b7bfbca3a
    anchor: a5b7eb523a1df80f
  - path: internal/skillinstall/skillinstall.go
    lines: 376-391
    hash: 8e7e7a4b7bfbca3a
    anchor: 328449074f624e53
  - path: internal/skillinstall/skillinstall.go
    lines: 152-160
    hash: 8e7e7a4b7bfbca3a
    anchor: a63820bada0c64bc
  - path: internal/skillinstall/skillinstall.go
    lines: 202-234
    hash: 8e7e7a4b7bfbca3a
    anchor: 8d744372c4fdb3af
  - path: internal/skillinstall/skillinstall.go
    lines: 298-327
    hash: 8e7e7a4b7bfbca3a
    anchor: 8f5de649c7ea1c02
  - path: internal/skillinstall/skillinstall.go
    lines: 270-291
    hash: 8e7e7a4b7bfbca3a
    anchor: 19feea17a82e9bf4
  - path: internal/skillinstall/skillinstall.go
    lines: 240-268
    hash: 8e7e7a4b7bfbca3a
    anchor: b48e8eef97c97c0c
  - path: internal/skillinstall/skillinstall.go
    lines: 346-374
    hash: 8e7e7a4b7bfbca3a
    anchor: c0739cd808257534
  - path: internal/skillinstall/skillinstall.go
    lines: 214-228
    hash: 8e7e7a4b7bfbca3a
    anchor: 8ad75964aa5b9b51
  - path: internal/skillinstall/skillinstall.go
    lines: 79-90
    hash: 8e7e7a4b7bfbca3a
    anchor: 64d9013b95d0c6f6
related:
  - modules/userconfig
basis: source
managed: true
origin:
  by: agent:antigravity
  commit: a1327381a236f31f66f20fd471d9723d9cede516
  at: "2026-12-02T02:42:49Z"
scope_state:
  files: 2
  hash: c2b02e22aad06346
---

## Responsibility

`internal/skillinstall` installs the embedded RepoWiki Agent Skill into the
directories coding agents load skills from. One skill, many locations: the
content is identical everywhere and only the directory differs per agent, and
installs are plain copies with a manifest so RepoWiki can tell its own files
from a user's edits or another tool's skill of the same name
(`internal/skillinstall/skillinstall.go:1-9`).

## Targets

A `Target` names the skills directory (`…/skills/rwiki`, using `skills.Name`),
the agents known to read it, and whether the agent appears installed
(`internal/skillinstall/skillinstall.go:32-43`, `skills/embed.go:12-13`).
Global targets are `~/.agents/skills/rwiki` (shared by Codex, OpenCode, OMP,
Cursor and Gemini CLI), `~/.claude/skills/rwiki` and
`~/.gemini/config/skills/rwiki` for Antigravity; the latter two are marked
detected only when their configuration directory exists or the agent is on
`PATH` (`internal/skillinstall/skillinstall.go:92-105`). Project targets are
`.agents/skills/rwiki` and `.claude/skills/rwiki` under the project root
(`internal/skillinstall/skillinstall.go:107-115`). `Select` implements `auto`
(detected targets only), `all`, or a comma-separated list of target or agent
names, and errors on an unknown name
(`internal/skillinstall/skillinstall.go:117-150`).

## Installation states

The manifest `.rwiki-skill.json` records the RepoWiki version, a content hash
of the embedded skill and a per-file hash map
(`internal/skillinstall/skillinstall.go:29-30`,
`internal/skillinstall/skillinstall.go:63-67`). `Inspect` classifies each
target (`internal/skillinstall/skillinstall.go:162-198`):

- `missing` — no directory;
- `linked` — the directory is a symlink (for example to a development
  checkout);
- `foreign` — a directory without a readable manifest;
- `modified` — a manifest exists but a listed file's hash differs, and the
  first changed file is reported;
- `current` or `outdated` — hashes match the manifest, and the recorded
  content hash matches (or not) the embedded content.

A manifest naming a file that is not a clean relative name inside the skill
directory is treated as `modified`, not trusted
(`internal/skillinstall/skillinstall.go:376-391`). The content hash is the
first 16 hex characters of a SHA-256 over sorted file names and their hashes,
so identical content yields the same version everywhere
(`internal/skillinstall/skillinstall.go:152-160`).

## Install and uninstall

`Install` skips `current` targets; `foreign`, `linked` and `modified` targets
are left alone unless force is set, in which case the whole directory is
removed first; an `outdated` target goes through `removeOwned`
(`internal/skillinstall/skillinstall.go:202-234`). `removeOwned` deletes only
manifest-listed files whose current content still matches the recorded hash,
then empty directories and the manifest itself — a file edited since install
is left in place (`internal/skillinstall/skillinstall.go:298-327`). Files are
written atomically, with `scripts/` entries made executable
(`internal/skillinstall/skillinstall.go:270-291`). `Uninstall` mirrors the
same policy: `current`/`outdated` lose only owned files, symlinks are removed
with a plain unlink rather than recursively, and everything else is kept
unless force is set (`internal/skillinstall/skillinstall.go:240-268`). Both
return the refreshed status list plus a joined error, so one failing target
does not stop the others.

## Path safety

Manifest names come from a directory that may itself be committed repository
content, so `ownedPath`/`validName` refuse anything RepoWiki could not have
written: absolute paths, backslashes, `.`/`..` or hidden segments, the
manifest itself, and names whose cleaned form differs from the recorded one
(`internal/skillinstall/skillinstall.go:346-374`). A hostile manifest therefore
cannot make install or uninstall delete files outside the skill directory or
hidden files next to it.

## Pitfalls and change checklist

- Editing any installed file marks the whole install `modified`; the next
  install refuses without `--force`, which replaces the directory and loses
  user edits.
- `removeOwned` keeps files the user added next to the skill's own files and
  skips any listed file whose content changed, but `--force` on a modified
  target does not (`internal/skillinstall/skillinstall.go:214-228`,
  `internal/skillinstall/skillinstall.go:298-327`).
- A symlinked skills directory is never followed: it is reported `linked` and
  only replaced with force, which deletes the symlink, not its target.
- Changing which files are embedded changes `ContentHash`, so every existing
  install becomes `outdated` and is updated in place.
- Global targets assume agent home directories; `DefaultEnv` honours
  `CLAUDE_CONFIG_DIR` but nothing else (`internal/skillinstall/skillinstall.go:79-90`).
