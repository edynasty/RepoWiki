# Security Policy

## Supported versions

RepoWiki is pre-1.0. Only the latest tagged release and the current `main`
branch are supported; older tags do not receive fixes. Once 1.0 exists,
supported major versions will be listed here.

## Reporting a vulnerability

Report privately through GitHub Security Advisories:

https://github.com/edynasty/RepoWiki/security/advisories/new

Do not open a public issue for a suspected vulnerability. Include the version
or commit, the operating system, the repository layout needed to reproduce
(the smallest fixture you can), the command or executor invocation, and
observed versus expected behavior. Never include a real credential; redact
keys and tokens.

Expect an initial acknowledgement within seven days. This is a volunteer
project: no bounty and no guaranteed fix deadline.

## Scope

In scope, because RepoWiki itself enforces these boundaries:

- **Path confinement.** Reads, searches, citations, writes and exports must
  stay inside the project root and must reject symlinks, `..`, and absolute
  paths that resolve outside it (`internal/fsx`, `internal/export`).
- **Secret exclusion & ignore policy hard limits.** Files excluded by Phase 1
  security limits (`.env`, keys, certificates, credential files, internal
  `.git`/`.rwiki`/`.repowiki` metadata) must never be read, indexed, cited,
  sent to an executor, or exported, even if negated by `!` in an ignore file
  (`internal/fsx`, `internal/secrets`).
- **Untrusted project config boundary.** Repository-local `.rwiki/config.yaml`
  must never define external commands, model endpoints, API keys, or auto-update
  authorization; unknown keys are rejected (`internal/project`).
- **Hook safety.** RepoWiki-managed git hooks (`# >>> rwiki >>>`) must only
  append and remove their own marked block, must not overwrite foreign hook
  content, and in `auto` mode (`rwiki.autoupdate`) must start a bounded
  detached update rather than run unbounded work (`internal/hooks`).
- **Executor boundaries.** Direct API executors run strictly read-only tools
  confined to the repository. External Agent CLI executors receive exclusion
  summaries explicitly labelled as prompt-level guidance only (not an OS
  sandbox), and RepoWiki independently validates citations, rejects excluded
  paths, and rejects dirty work trees (`internal/generate`).
- **Credential handling.** API keys and tokens must not be printed, logged,
  written to knowledge entries or passed on a command line by RepoWiki;
  production `rwiki` never reads or copies external agent credentials
  (`~/.codex/auth.json`, etc.) and strips `RWIKI_LLM_*` and configured
  `api_key_env` vars from agent subprocesses (`internal/secrets`,
  `internal/userconfig`, `internal/generate`).
- **Publication integrity.** Multi-file knowledge publications are atomic;
  a partial or concurrent write must not expose half a knowledge base
  (`internal/store`, `internal/atomicfs`).
- **Supply chain of the binary itself.** Release artifacts are built with
  `CGO_ENABLED=0`, `-trimpath`, no network at build time, and published with
  checksums.

## Out of scope

- The OS sandbox of an external coding agent you configure with
  `--executor <agent-profile>` or `--executor agent:<name>`. That agent's
  permissions, network access and filesystem isolation are its own
  responsibility; prompt-level exclusion summaries sent by RepoWiki are
  guidance only, not an OS-level access boundary.
- The security of the model endpoint you configure. RepoWiki does not run a
  server and does not protect remote inference providers.
- Vulnerabilities in the repositories you point RepoWiki at, or in knowledge
  content written by a model or a person.
- Denial of service from a repository so large that indexing is slow; report
  it as a performance issue unless it crosses a confinement or secret
  boundary.
- Anything requiring a compromised local account, `sudo`, or physical access.
