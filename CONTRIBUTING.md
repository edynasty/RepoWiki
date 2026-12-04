# Contributing to RepoWiki

RepoWiki accepts focused changes that keep it local-first, deterministic and
dependency-light. Read `docs/ARCHITECTURE.md` for the package map and the
invariants each package owns. `docs/audit/BASELINE_AUDIT.md` records the
clean-room baseline and the defects the current design must avoid.

## Development environment

- Go 1.25 or newer (`go.mod` declares the toolchain).
- Git, used by the end-to-end tests to create real repositories and hooks.
- Linux, macOS or Windows on amd64 or arm64. The project builds with
  `CGO_ENABLED=0`; do not add cgo dependencies.

Run the same checks as CI before opening a pull request:

```bash
gofmt -l .                    # must print nothing
go vet ./...
go build ./...
go test ./...                 # unit + tests/e2e
go test -race ./...           # required on Linux and macOS
go test -run '^$' -bench . -benchmem ./tests/bench/   # benchmark smoke
```

Targeted runs:

```bash
go test ./tests/e2e/          # real binary, real git repositories, fake agent
go test ./internal/engine/    # one package
go test -run TestName -v ./internal/index/
```

To exercise the CLI against a scratch repository without touching your own
configuration, isolate the environment first:

```bash
go build -o /tmp/rwiki ./cmd/rwiki
tmp=$(mktemp -d)
mkdir -p "$tmp/repo" "$tmp/home"
git -C "$tmp/repo" init
RWIKI_HOME="$tmp/home" RWIKI_CONFIG="$tmp/config.yaml" HOME="$tmp/home" \
  /tmp/rwiki init -C "$tmp/repo"
```

## Rules

- **Dependencies.** No new direct or indirect dependency without prior
  discussion in an issue. Explain why the standard library cannot do the job,
  record the license, and keep the module graph small enough to audit. Run
  `go list -m all` and include the license of every new module in the
  discussion.
- **Tests must not use the network or a model.** Use `httptest` for
  OpenAI-compatible endpoints and a fake agent executable for the agent
  executor, as the existing tests do. Never call a paid endpoint in CI.
- **Tests must be deterministic.** No wall-clock sleeps for synchronization,
  no shared state outside `t.TempDir()`, no dependence on the developer's
  `~/.agents`, git config, global RepoWiki home or branch names. Tests use the
  helpers in `internal/testenv`.
- **Clean room.** Do not copy code, prompts, file formats or wording from
  another project unless its license permits it and the source is attributed
  in the commit message and, when the copied material is substantive, in
  `NOTICE`. `docs/research/OSS_SURVEY.md` records what was studied and its
  license; studying a design is not copying its expression.
- **Knowledge entries are data.** Changes that treat repository files or
  knowledge content as instructions are rejected.
- **Errors are values.** Do not swallow errors to make a test or command
  succeed; do not add retries or defensive branches for states that cannot
  happen.

## Pull requests

- One logical change per pull request; keep unrelated refactors out.
- Describe the user-visible behavior and the tests that prove it.
- Update `CHANGELOG.md` under `Unreleased` for changes users can see.
- Signing off is optional. If you sign off (`git commit -s`), the sign-off
  certifies you wrote the change or have the right to submit it (DCO 1.1).
- Security issues are not pull requests: see `SECURITY.md`.
