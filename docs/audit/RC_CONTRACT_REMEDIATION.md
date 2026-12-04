# RepoWiki — independent re-review handoff (Contracts A–D)

**Status: `RC_REMEDIATION_READY_FOR_INDEPENDENT_REVIEW`.** Implementation and offline regression are complete; Neon owns the new verdict. This is not sign-off, release approval, or authorization to begin cache implementation.

- Branch: `fix/rc-independent-audit`. Code and permanent tests: `83f7411c3527a7f3f23d5702f0e02f2a67eb109c`. Use the immutable candidate SHA in the separate `candidate-receipt.txt` for the full tree and refreshed knowledge.
- Rejected review baseline: `b6409149ec2430393abad653a6392728f79e03be` (`RC_FIX_REQUIRED`). Protected `main`: `08210ef29aaa6b7323351fae7333a4b62013991a`. Production delta: 14 Go files; six test files also changed. No harness or historical evaluation changes.
- Original review, probes, and failure logs: `/tmp/rwiki-contract-review.ZuMB3U` on the review host. Review report: `RC_CONTRACT_INDEPENDENT_REVIEW.md`. New evidence is separate: `/tmp/rwiki-remediation.4mfi16`. Do not regenerate the original failures in place. A new `preserved.sha256.log` records 89 successful checks across the original audit, earlier audit and remediation, and frozen live records.

## Before and after

| Contract | Original evidence and root cause | Fix and permanent regression | Implementer result |
|---|---|---|---|
| A1 — publication/recovery | `logs/cli-entry-size-confirmed.log`, `logs/store-with-backups.log`, `probes/store_lifecycle_test.go`. CLI published 4,194,507 bytes then strict verify could not read it. The second target's oversized backup failed after the first was changed, stranding recovery. | `Engine.Submit` checks the rendered 4 MiB limit; `Store.Publish` validates the batch, bounds staging/manifest, and prepares backups before committing the manifest. `Store.Recover` validates before replay and quarantines oversized staged data or an unbackable legacy batch. `TestIndependentCLIRejectsOversizedRenderedBatch`, `TestIndependentStoreBoundedLifecycle`, `TestIndependentRecoveryValidatesEntireBatch`. | CLI rejects the second entry with `entry_too_large`; neither entry is published. Store refuses 4 MiB + 1 byte; the failing backup leaves the first entry unchanged, with no pending transaction. Recovery rejects invalid staging without applying an earlier valid put. |
| A2 — state I/O | Original report A2: `.rwiki` fingerprint read directly by path and was unbounded; the lock acquisition did not compare the opened object to the path. Static finding, not a demonstrated dynamic attack. | `hashInternalState` and `fsx.ReadRegularStateInRoot` use the pinned root, size/type/identity checks and Unix non-blocking file opens. `flock.TryLockInRoot` verifies identity during acquisition. `TestIndependentFingerprintRejectsOversizedState`, existing FIFO, lock, and store tests. | Oversized internal state now stops the fingerprint; regular state and concurrent publication still work. |
| B1 — native Git paths | `logs/native-git-differential.log`. Native Git uses one XDG default even if missing; resolves directory aliases before parent traversal; failed expansion is not unset. RepoWiki fell back to HOME, cleaned too early, or swallowed the Git error. | `gitx.Repo.GlobalExcludesFile` / `workTreePath`, `Project.Policy` / `resolveGitGlobalIgnore`, `fsx` refusal reporting. `TestContractBGitExcludesDifferential` adds all three cases and preserves the earlier relative, CR, whitespace, tracked/worktree and hard-limit fixtures. | Missing XDG file does not fall back; alias path matches native `check-ignore`. Expansion failure yields `git_config_path_error` without the path or a fallback rule. On this fixture native Git also fails discovery; the diagnostic is recovered from the initialized project root. |
| C1 — fingerprint fidelity | `logs/native-hook-control.log`, `logs/independent-executed.log`, `probes/fingerprint_contract_test.go`. Editing the actual Hooks directory and changing a tracked knowledge file's executable bit both left the fingerprint unchanged. | `gitx.Repo.HooksDir` resolves the effective directory, and `hashInternalState` keys on raw digest plus mode. `RunWrites` only exempts a sibling publication whose physical state matches. `TestIndependentFingerprintFaithfulness`, `TestContractCFingerprintFidelityRawBytesAndSpecialPaths`, `TestSiblingPublicationDuringAnAgentRun`. | Both omitted changes now change the fingerprint. Legal sibling publication still passes; same-content mode drift is not exempt. |
| D1 — cumulative usage | `logs/independent-executed.log`, `probes/meter_lifecycle_test.go`. Two requests slipped through per protocol with missing usage; Chat charged 40, Responses 58, both reported enforcement. | `llm.Client.Complete` retains context admission; `apiUsage` detects missing, partial and explicit-zero counts in both decoders. `Meter.End`/`settleUnknown` settle at least the reservation; uncertain unbounded settlement blocks admission, and ambiguous failed attempts settle before retry. `TestIndependentMeterRetainsUnknownOutputCost`, `TestIndependentMeterUsagePresenceAndUncertainSettlement`, `TestIndependentMeterUncertainFailureUsesReservation`. | Same caps: Chat cap 120 ⇒ one request, 100 charged; Responses cap 138 ⇒ one request, 109 charged. With sufficient reservation the estimate remains usable; no output bound or reported excess blocks the next request and reports unenforced. A usable reply is not retried because usage is absent. |

`logs/original-red.log` replays the original Store, hook/mode, and two-protocol Meter assertions on the rejected baseline; `logs/targeted-final.log` is the equivalent green candidate run plus the added cases. The Git and CLI original observations also remain in the original evidence directory. No historical score, provider claim, or cost was regraded.

## Commands for Neon

Run on a local snapshot of the frozen candidate with a pre-populated Go dependency cache. Below, the existing installed Go cache locations are captured before switching to an empty HOME. Tests use temporary Git fixtures and loopback HTTP only. Do not call providers, invoke real CLI agents, read real credentials, merge, push, tag, or change the candidate while reviewing it.

```bash
set -eu
candidate=${1:?Pass the candidate SHA from candidate-receipt.txt as argument 1}
modcache=$(go env GOMODCACHE)
buildcache=$(go env GOCACHE)
review=$(mktemp -d)
mkdir -p "$review/src" "$review/home" "$review/tmp" "$review/bin" "$review/dist"
git archive "$candidate" | tar -x -C "$review/src"
cd "$review/src"
export HOME="$review/home" TMPDIR="$review/tmp"
export RWIKI_HOME="$review/home/state" RWIKI_CONFIG="$review/home/no-config.yaml"
export GOPROXY=off GOSUMDB=off GOENV=off GOTOOLCHAIN=local
export GOMODCACHE="$modcache" GOCACHE="$buildcache"
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null

go test -count=1 -v -run 'Test(Contract[A-D]|Independent|SiblingPublicationDuringAnAgentRun)' \
  ./internal/{store,project,gitx,generate,llm,fsx,flock} ./tests/e2e
go test -count=1 -race -run 'Test(Contract[A-D]|Independent|SiblingPublicationDuringAnAgentRun|ReadDedupObeysCompaction|DualProtocolCompactionMultiBatchRepairAndIsolation)' \
  ./internal/{store,project,gitx,generate,llm,fsx,flock} ./tests/e2e
test -z "$(gofmt -l .)"
go vet ./...
go build ./...
go test -count=1 ./...
go test -count=1 -race ./...
for os in linux darwin windows; do
  for arch in amd64 arm64; do
    name="$review/dist/rwiki-$os-$arch"
    if [ "$os" = windows ]; then name="$name.exe"; fi
    GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$name" ./cmd/rwiki
    shasum -a 256 "$name"
  done
done
host="$review/dist/rwiki-$(go env GOOS)-$(go env GOARCH)"
if [ "$(go env GOOS)" = windows ]; then host="$host.exe"; fi
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$review/dist/rwiki-repro" ./cmd/rwiki
cmp "$host" "$review/dist/rwiki-repro"
GOBIN="$review/bin" go install ./cmd/rwiki
"$review/bin/rwiki" version
"$review/bin/rwiki" verify --strict --json
```

On Darwin/arm64 with Go 1.26.5 and Apple Git 2.54.0, both full suites passed **24 test packages, 600 tests/subtests, zero failures** (three additional Go packages had no tests). Formatting, host vet/build, targeted checks, six cross-builds, native reproducibility comparison, isolated install, and strict knowledge verification (31/31 fresh, zero errors/warnings) passed. Full suite/build results bind to the exact Go source and test tree of `83f7411c`; the handoff commit adds docs/knowledge only. See the [build matrix](../OPEN_SOURCE_READINESS.md#auditor-remediation-build-and-install-evidence) and separate logs. The install reports `rwiki dev`; it is not a remote installation.

## Limits and review gate

- Per-file atomic rename and committed replay are not simultaneous multi-file snapshots for readers, nor universal power-loss durability. Quarantine does not undo entries an older writer already applied. Same-user actors that can replace state concurrently are not excluded by a cooperative lock.
- Git global ignores remain subject to security hard limits. The path behavior above was exercised natively on Darwin; Windows junctions/attributes/handle semantics and Linux native behavior remain unverified in this round.
- Fingerprints sample persistent state, not writes reverted between samples, nor every Git-ignored/index-hidden path. They are not an OS sandbox. Evidence hashing remains separate from the physical fingerprint.
- The context estimate and cumulative meter are local controls, not exact provider tokenization, invoice checks, or a guarantee that an upstream honors output bounds. Requests already admitted concurrently can complete. No new real-provider or Codex runs were performed.
- Neon should return an explicit verdict for this SHA and each A1/A2/B1/C1/D1, separate personally rerun tests from supplied receipts, and report blockers before any merge or cache work. Native three-OS CI, GoReleaser check, remote-install verification and any separately authorized targeted live checks remain release gates. No Session Reuse, Cache-aware Scheduler, or Append-only History was implemented; DeepSeek V4.1 Flash ≥99% and GPT-6 Luna ≥98% hot-cache goals remain unmeasured.
