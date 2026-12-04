# Open-source readiness

**Evidence basis:** the FINAL-01–04 invariant consolidation & Contract A–D candidate has offline results in
[review dossier §14](audit/RC_REVIEW_DOSSIER.md#14-remediation-verification-local-offline)
and in the build table below. The separate `08210ef`, `2045c5d`, and `10c701c` results are historical;
none of those revisions was accepted for release. Native toolchain:
`go1.26.5 darwin/arm64`; the cross-builds and local install used `CGO_ENABLED=0`.
**Repository:** https://github.com/edynasty/RepoWiki (currently **PUBLIC** and
empty; no branch pushed, no tag or release exists yet — waiting for Owner to
switch visibility to Private before pushing candidate branch for 3-OS CI).

**Release Finalization status:** The independently accepted Phase II candidate
(`21bb59bb51930b159ee5039f56d091104bc7c087`, linearly inheriting `main` `08210ef`
and `fix/rc-independent-audit` `4823ab0`) has been retained as the base of the
`v0.1.0-rc` release candidate. Owner formally closed the cache optimization
program and cancelled the DeepSeek `≥99%` hot-cache release gate (R5b hot hit
rate `45.71%`; incremental `update` achieved real-world gains; knowledge factual
quality equivalence is not yet proven — see [EVALUATION.md §11.4](EVALUATION.md#114-live-l1-r5--r5b-summary-529e8df-vs-21bb59bb--cache-program-closure)).
Release finalization added forced-SSE aggregation for `openai-chat` only
(`openai-responses` stays JSON-only) and strict `CacheTelemetry` accounting that
fails closed on conflicting cache counts. These are offline- and mock-tested
compatibility paths; no real provider validation is claimed. The independent
acceptance of the frozen `2bb3585` candidate returned
`RELEASE_CANDIDATE_REVISE_REQUIRED`; the fixes in this tree are pending
re-review. Final merge, tag, and public release remain gated on Owner approval.

Status values: **DONE** verified in this tree; **PENDING-OWNER** needs an
account action, quota authorization, or decision that only the owner can make;
**UNVERIFIED** implementable here but not exercised (for example GitHub
Actions cannot run until the candidate branch is pushed to a Private repo).

## Checklist

| Area | Status | Evidence |
|---|---|---|
| Project license | DONE | `LICENSE` is Apache-2.0, unmodified. |
| Brand & CLI namespace | DONE | Brand stays **RepoWiki** (`github.com/edynasty/RepoWiki`); CLI, Skill, directory, state, env vars, and Git hooks unified on `rwiki` / `.rwiki` / `RWIKI_*` to avoid all collisions with `he-yufeng/RepoWiki` ([ADR-0008](adr/0008-rwiki-cli-and-runtime-namespace.md)). |
| Module metadata | DONE | `go.mod` module `github.com/edynasty/RepoWiki`, `go 1.25.0`, three direct Apache-2.0-compatible dependencies with zero transitive runtime dependencies (table below). |
| Third-party notices | DONE | `THIRD_PARTY_NOTICES.md` reproduces `github.com/bmatcuk/doublestar/v4` (MIT), `go.yaml.in/yaml/v3` (MIT/Apache-2.0 + Canonical `NOTICE`), and `golang.org/x/sys` (BSD-3-Clause); included in `.goreleaser.yaml` archive `files:`. |
| Provenance / clean room | DONE | `docs/audit/BASELINE_AUDIT.md`, `docs/audit/PROVENANCE.md` (including 2026-12-02 addendum), `docs/research/OSS_SURVEY.md`, and `CONTRIBUTING.md`. |
| CI workflow | DONE / UNVERIFIED | `.github/workflows/ci.yml`: gofmt, vet, build, test on ubuntu/macos/windows; race on ubuntu/macos; benchmark smoke on ubuntu; 6-target `cmd/rwiki` cross-compile job. Not yet executed on GitHub (awaiting Private visibility switch). |
| Release workflow | DONE / PENDING-OWNER | `.github/workflows/release.yml`: tag `v*` triggers GoReleaser with `contents: write` and `GITHUB_TOKEN` only. No tag created; awaits independent review. |
| GoReleaser config | DONE / UNVERIFIED | `.goreleaser.yaml` version 2 (`project_name: rwiki`, `main: ./cmd/rwiki`, `binary: rwiki`): 6 targets, CGO off, `-trimpath`, stripped version-stamped binaries, `mod_timestamp` from commit, archives with `LICENSE`, `THIRD_PARTY_NOTICES.md`, `README.md`, checksums, changelog, `brews` (`skip_upload: true`). `goreleaser check` not run locally (`goreleaser` not installed). |
| Reproducible build | DONE (local) / UNVERIFIED (CI) | Two identical builds produced the same SHA-256 (below). Not reproduced on a different machine or in Actions. |
| Cross-platform builds | DONE (local) / UNVERIFIED (CI) | All six `GOOS/GOARCH` pairs built cleanly; sizes and hashes below. |
| `go install` from source | DONE (local) | `GOBIN` isolated install produced a working binary printing `rwiki dev` (below). |
| `go install ...@latest` | UNVERIFIED | The module path is not tagged/published; `@latest` resolution cannot work until `v0.1.0` exists. |
| Homebrew tap | PENDING-OWNER | `edynasty/homebrew-tap` does not exist. Formula generation is configured (`Formula/rwiki.rb`) with `skip_upload: true`. |
| Documentation set | DONE | Present and updated for `rwiki`, ADRs 0001–0010, Unified Executor Profiles, and Universal Ignore Policy Engine: root docs, `docs/`, `skills/rwiki/`, `.rwiki/knowledge/` (32/32 entries fresh under `rwiki verify --strict`). |
| Security policy & boundaries | DONE | `SECURITY.md`, `docs/SECURITY_MODEL.md`: Phase 1 hard limits (confinement, symlinks, `.git`/`.rwiki`/`.repowiki`, secrets) non-overridable; `.rwiki/config.yaml` `KnownFields(true)` cannot set commands/URLs/auto-update; production `rwiki` never copies external CLI credentials; external CLI prompt exclusion explicitly documented as guidance only (not OS sandbox). |
| Telemetry | DONE | No telemetry, analytics or update-check code; the only HTTP client is the user-configured Direct API executor (`internal/llm`). |
| Real-model runs | Historical only | E0–E3 `83bfae1`: ~$3.0203 uniform zero-cache vs $4.25 authorized; R1–R3 `63f3a0a`: $0.2649 uniform / $0.0766 observed-split conservative vs $0.60. Invoices unverified. Codex subscription tracked separately; initial creation rejected, incremental published; actual serving model unspecified. |
| Skill maintenance | **`SKILL_MAINTENANCE_LIVE_VALIDATION_INCOMPLETE`** | R3 did not observe a Skill body read or an `rwiki` call. No causal claim from the token comparison. |
| Independent review | Revise required / fix under re-review | `08210ef` remains `RC_FIX_REQUIRED`. Independent acceptance of the frozen `2bb3585` candidate returned `RELEASE_CANDIDATE_REVISE_REQUIRED`; the current-tree fixes are offline- and mock-tested only and release remains blocked. |

## Dependency licenses

`go list -m all` on 2026-12-02; `go list -deps -f '{{with .Module}}{{.Path}} {{.Version}}{{end}}' ./cmd/rwiki` yields only `github.com/bmatcuk/doublestar/v4 v4.10.7` and `go.yaml.in/yaml/v3 v3.0.4` on linux/darwin. `golang.org/x/sys` is compiled only for Windows (`internal/flock/flock_windows.go`).

| Module | Version | License (module cache `LICENSE`) | Role | Apache-2.0 compatible |
|---|---|---|---|---|
| `github.com/edynasty/RepoWiki` | main | Apache-2.0 | the project | — |
| `github.com/bmatcuk/doublestar/v4` | v4.10.7 | MIT (Copyright 2014 Bob Matcuk) | runtime: Universal Ignore Policy Engine glob / `**` matching (zero transitive deps) | Yes |
| `go.yaml.in/yaml/v3` | v3.0.4 | MIT **and** Apache-2.0 (dual; libyaml-derived files MIT; `NOTICE` Apache-2.0, Canonical) | runtime: knowledge headers, config, workspace files | Yes |
| `golang.org/x/sys` | v0.47.0 | BSD-3-Clause | runtime, Windows only: file locking | Yes |
| `gopkg.in/check.v1` | v0.0.0-20161208181325-20d25e280405 | BSD-2-Clause | test-only, pulled by yaml's own tests; not linked into `rwiki` | Yes |

No GPL, LGPL, AGPL, MPL or non-commercial dependency is in the build list.

## Reproducible build evidence

Command, run twice from the repository root (Go 1.26.5, darwin/arm64):

```bash
CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags '-s -w -X github.com/edynasty/RepoWiki/internal/cli.Version=v0.1.0-test -buildid=' \
  -o "$T/rwiki-1" ./cmd/rwiki
# same command with -o "$T/rwiki-2"
```

| Build | Bytes | SHA-256 |
|---|---:|---|
| `rwiki-1` | 7,653,986 | `31b0997dcba92bd5d29a6e2ce9c7f05e94e9d41c1d22f946abc050d0845caaf9` |
| `rwiki-2` | 7,653,986 | `31b0997dcba92bd5d29a6e2ce9c7f05e94e9d41c1d22f946abc050d0845caaf9` |

The pair is byte-identical. `-buildid=` removes the build ID, `-trimpath`
removes checkout paths, and `-buildvcs=false` removes the dirty work-tree VCS
stamp. Release-tag reproducibility across different runners remains
**UNVERIFIED** until a tagged build runs twice in CI.

## Cross-compile evidence

Built from the same tree with
`CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go build -trimpath -buildvcs=false -ldflags '-s -w -X github.com/edynasty/RepoWiki/internal/cli.Version=v0.1.0-test -buildid=' ./cmd/rwiki`:

| Target | Bytes | SHA-256 |
|---|---:|---|
| linux/amd64 | 8,175,742 | `089f391fd10294428dc995a85d5d7c78da8553c2f8179a15687fb40cb33672f5` |
| linux/arm64 | 7,536,766 | `f456181d4a4b3e33f0f20206e0761e439251fdb9a546683c0da6faeee7e5d393` |
| darwin/amd64 | 8,315,888 | `3dae7e6a96dd0f3bc5801464689ccfba570efe9b6b3f46951dcb7c1ec0e95b64` |
| darwin/arm64 | 7,653,986 | `31b0997dcba92bd5d29a6e2ce9c7f05e94e9d41c1d22f946abc050d0845caaf9` |
| windows/amd64 | 8,502,784 | `69c533e17a3bde01ca5d6b1c9f01fe5f02d2ed91a25b8a7f98d80e47da7a580a` |
| windows/arm64 | 7,675,392 | `6bd8a194e47b46c8f97874e216ccd58abdef6c080f70a549d5587fd6ac13fd96` |

All six produced binaries with `CGO_ENABLED=0` (note: cross-compilation proves
compilation only, not runtime execution on Linux/Windows). Windows uses
`golang.org/x/sys/windows` for OS file locking.

## `go install`

Verified locally with an isolated destination:

```bash
GOBIN="$T/gobin" CGO_ENABLED=0 go install ./cmd/rwiki
"$T/gobin/rwiki" --version   # rwiki dev
```

Binary: 11,118,146 bytes (default `go install` flags, unstripped).
`go install github.com/edynasty/RepoWiki/cmd/rwiki@latest` is **UNVERIFIED**
until a release tag is pushed.

## RC-01–06 build and install evidence (`2045c5d`, historical)

The same release-like flags as above produced six binaries from the
earlier remediation commit `2045c5d`. Both local darwin/arm64 builds matched byte for byte.

| Target | Bytes | SHA-256 |
|---|---:|---|
| linux/amd64 | 8,253,566 | `52e9c9fb54b8835fd47acfdd2e2c30b174c786abc518150c65ecfe1335d467c5` |
| linux/arm64 | 7,602,302 | `071f7b11c6f6ed9c7b25e600e8219f1fe41cb524233abbe1c0a35cffb6201662` |
| darwin/amd64 | 8,398,560 | `ca83a97212a69f0cde6fbf50121851e4fda1db4f14f3b36a96979309f7b6aa52` |
| darwin/arm64 | 7,720,770 | `dfac33de89744234930e9d6bff9e4b69900fdd54a6f8a0654d249d53d5f34b0d` |
| windows/amd64 | 8,582,656 | `c5183daeec51757708c3de7e14fe2d050ef69fb0d761ea244872c38f2a22f74b` |
| windows/arm64 | 7,744,000 | `be05375864957e703c0b71769e480635bb57ec51e9506eda99ecef0eb03b1a0d` |

## Final RC security-boundary closure build and install evidence (`10c701c`, historical)

The same release-like flags (`CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags '-s -w -X github.com/edynasty/RepoWiki/internal/cli.Version=v0.1.0-test -buildid='`) produced six binaries from historical commit `10c701c` (NEW-01–05). Both local `darwin/arm64` builds matched byte for byte (`7,786,850` bytes, SHA-256 `1be7e315ec3e3754ad4f71e616c0ef47bbfe64d7c9b14fd39ea591f82e114665`).

| Target | Bytes | SHA-256 |
|---|---:|---|
| linux/amd64 | 8,315,006 | `24bf6f8d9a772845612a7762ac45bf924dbe22d5d2fdfa8fba8fabcbdf838868` |
| linux/arm64 | 7,602,302 | `6451934dcf510741b68e45d61c01781d2bafb361b456b3daf363e0792d235976` |
| darwin/amd64 | 8,460,016 | `16d1dd484c7b82998d3ae947dc6791b566720b4696162d59c97925dafeae1d54` |
| darwin/arm64 | 7,786,850 | `1be7e315ec3e3754ad4f71e616c0ef47bbfe64d7c9b14fd39ea591f82e114665` |
| windows/amd64 | 8,640,512 | `76cb327f72acf7ea2278046ecbe32aca05f65dabc95ea48636126df39b254d75` |
| windows/arm64 | 7,793,152 | `e942c9496609fce6b3e0d6c447693cf8b3044075e36bea2daa515a963bbc7760` |

## Final invariant closure & RC consolidation build and install evidence (FINAL-01–04)

The same release-like flags (`CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags '-s -w -X github.com/edynasty/RepoWiki/internal/cli.Version=v0.1.0-test -buildid='`) produced six binaries from the FINAL-01–04 consolidation candidate. Both local `darwin/arm64` builds matched byte for byte (`7,803,650` bytes, SHA-256 `354f4ffe514d763039eb910c1a6df40f011d27b846081b8f8b5afec7cec83edc`).

| Target | Bytes | SHA-256 |
|---|---:|---|
| linux/amd64 | 8,351,870 | `a8086a698d87ec1169eb440ba9e49fa6320700d74aef5b13b26395ced2a57c0f` |
| linux/arm64 | 7,667,838 | `6a57fa6dcd35088a3b9705aec0671e918fb2125dc104110d73f0383002267995` |
| darwin/amd64 | 8,497,168 | `7b18967afd580bec6db604b8e99f820349fa5f7b0dfe82b6eeb5aba36eba5ec9` |
| darwin/arm64 | 7,803,650 | `354f4ffe514d763039eb910c1a6df40f011d27b846081b8f8b5afec7cec83edc` |
| windows/amd64 | 8,679,424 | `27f61b28fb9e8aff70fb84a2ae1f76a35089dcadf891fb9cb80a32f5d68fb5a8` |
| windows/arm64 | 7,825,408 | `69f1ffcdacc8dcc4ac0663485f1b8d9cb8be551ff2a146aa1f5ddf6679529913` |

An isolated `GOBIN` install (`11,362,210` bytes, SHA-256 `a5bf3a67d3235e72dbfd8572a54acf4d45d632ca27f9682ed9ffa5a66d78b451`) printed `rwiki dev`. Cross-compilation is not
native runtime verification. There is no new provider validation.

## Auditor remediation build and install evidence

Source: `83f7411c`, Go 1.26.5, Darwin/arm64. Built using
`CGO_ENABLED=0 go build -trimpath -buildvcs=false` (not GoReleaser packaging).
Both native builds matched byte for byte. Isolated `GOBIN` install reported
`rwiki dev`. Cross-compilation is not native target execution.

| Target | Bytes | SHA-256 |
|---|---:|---|
| linux/amd64 | 11,964,991 | `e68263061ce8a83e861ffada8233091dc0356da6e2f3b041734f46ae7f592df2` |
| linux/arm64 | 11,012,684 | `3d021f508eb3ce710d89804d1228e36ab4dd66772c366cd3e995b2b730d9f256` |
| darwin/amd64 | 12,211,792 | `28f6503649fae1f48fbd16779b83c8fd2968ee0a339b7610a672cb5e11b27052` |
| darwin/arm64 | 11,347,458 | `57814dabbc63395e9655b45033236127c25dd320dc65d7143f1bd7f87dbc7e30` |
| windows/amd64 | 12,397,056 | `c2a1024607306f3a743cd5de6b665d1495523471126e5c0766a836462e7cf52b` |
| windows/arm64 | 11,295,232 | `ab13d60ebf922c83614f6f363675e78fe3238023e9012c40696bd5029160083e` |

See [the independent re-review handoff](audit/RC_CONTRACT_REMEDIATION.md)
for the offline suite and residual limits.

## Homebrew

`.goreleaser.yaml` declares a formula for `edynasty/homebrew-tap`, uses
`HOMEBREW_TAP_GITHUB_TOKEN`, and sets `skip_upload: true`. Enable only if and
when Owner creates `edynasty/homebrew-tap` and configures the secret.

## Unverified / remaining before release

- GitHub Actions 3-OS CI, including native Windows and Linux test runners,
  was not run for this local candidate. Remote visibility was not rechecked.
- `goreleaser check` has not run locally (`goreleaser` not installed); will be
  checked in Private CI or with `goreleaser`.
- `go install github.com/edynasty/RepoWiki/cmd/rwiki@latest` cannot be verified
  until a tag is pushed.
- Two post-Phase-D deterministic fixes (`IsEntryIDLink` from E2b-1 and 7
  `"rwiki"` CLI hint strings from R1) were verified offline with `-race` and
  not re-run live (keeping within the authorized 2 Codex CLI invocations).
- Final RC sign-off awaits Neon's independent re-review.

## Owner authorization gates

1. **Independent RC Review:** `fix/rc-independent-audit` (`4823ab0`) accepted and
   linearly inherited into `21bb59bb` and `release/v0.1.0-rc`. See
   [the A–D handoff](audit/RC_CONTRACT_REMEDIATION.md) and
   [historical dossier](audit/RC_REVIEW_DOSSIER.md).
2. **Independent Phase II Cache Acceptance:** Frozen candidate `21bb59bb`
   accepted by Neon; cache optimization program formally closed by Owner.
3. **Live Provider Cache Evaluation Gate (CANCELLED BY OWNER):** R4 and R5b
   live DeepSeek V4.1 Flash runs are preserved in [EVALUATION.md §11](EVALUATION.md#114-live-l1-r5--r5b-summary-529e8df-vs-21bb59bb--cache-program-closure)
   (R5b hot cache hit rate `45.71%`; `≥99%` target not reached and cancelled as
   a release gate; incremental `update` gains verified; knowledge factual
   quality equivalence not yet proven).
4. **Final Merge, Tag & Release Authorization:** Awaiting independent
   re-review of the current tree after the `RELEASE_CANDIDATE_REVISE_REQUIRED`
   verdict on `2bb3585`, then Owner review before merging to `main`, cleaning up
   merged branches/worktrees, running 3-OS CI, and tagging `v0.1.0`.
