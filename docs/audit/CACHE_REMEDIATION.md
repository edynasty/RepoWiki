# Cache contract remediation — independent review handoff

This is the implementation handoff, not an independent PASS. Neon reviews the immutable SHA in the accompanying local `candidate.txt` and its SHA-256 evidence directory. The rejected audit SHA `fa6cd035b6c24f8508aa4b8f242c8009c2b9a8b5` and its original `CACHE_FIX_REQUIRED` report are unchanged. The accepted comparison baseline is `4823ab0c235f8b33faa332511af7f9e81823499c`; protected `main` is `08210ef29aaa6b7323351fae7333a4b62013991a`.

## Implementation and evidence

One path for Direct API: task executor → tool loop → Chat/Responses encoder → context admission and Meter reservation for each HTTP attempt → one settlement → runtime observer. External CLIs own their auth, native session and model loop; RepoWiki observes their output and validates publications. No new dependencies, daemons, cross-task sessions or paid warming. See the [pinned Pi, OMP and OpenCode reference matrix](CACHE_REFERENCE_MATRIX.md) for source/test/commit/license provenance and rationale.

| Phase | Commit | Scope |
|---|---|---|
| 1 | `880ada282300f3ad7094f462fd4f12e2e93fd058` | Typed diagnostics, trusted message roles, read-only observation |
| 2 | `b020ce000478bcacd09cd0f5261cf1b10a6a5cd7` | Usage ledger, dispatch cohorts and route-bound costs |
| 3 | `715e50d4daa4536e30b88893e7d1ff36ee16fcb0` | Active repair, actual wire sizing, capability checks |
| 4 | `66a03150aa3ff762309f2367565af40f49779932` | Durable run receipts, bounded streams, CLI framing and follow |
| 5 | `d154aa581d56ad1e8fe652850d0cacead1b5141c` | Mock ledger, logical prefix diagnostics and offline evaluation gates |

The old logs and exact probes in `cache-audit-fa6cd035.tar.gz` remain historical evidence. `phase-{1,2,3,4,5}-mapping.md` ties original triggers to permanent positive assertions; it does not relabel the old red runs. `production.diff` and `changed-paths.tsv` in the final submission are computed from the rejected SHA to the frozen SHA. Evidence is local; links to remote commit IDs are not prerequisites.

## Finding closure matrix

All rows are implementation-side changes for re-test, not signed-off findings. Log names below are relative to the original archive. Test names are unqualified Go `Test*` names.

| Finding | Severity | Original evidence | Production boundary changed | Permanent regression |
|---|---|---|---|---|
| CA-01 | P1 | `audit-cli.log` provider body in outputs; Agent static path | `llm.Diagnostic`, `runner` reports, `AgentExecutor.invoke`, `SanitizeEvent`: bounded safe diagnostics | `TestCacheContractDiagnosticsDoNotExposeExternalPayload` |
| CA-02 | P1 | `audit-llm.log` write-only/miss-only/conflicting and partial fields | `apiUsageWithExtras`, `Meter`: presence, disjoint values, local reservation vs measured subset | `TestLedgerUsesReportedInputOnlyForCoverage`, `TestEvaluationGateStopsOnUnreportedUsageAndDisablesRetries` |
| CA-03 | P1 | `audit-agent.log`, `audit-generate.log`: cumulative/delta double count, ordering, cache writes | `agent_output.go`: session/turn reconciliation; no inferred inner HTTP or serving identity | `TestAgentLedgerReconcilesSessionUsage`, `TestAgentLedgerKeepsIndependentSessionsAcrossInterleavedSnapshots`, `TestAgentLedgerDoesNotReplayOMPEndMessages` |
| CA-04 | P2 | `audit-epoch-observe.log` active repair lost after reset | `buildEpochMessages`, `modelSession.Repair`: preserve current directive and latest batch independently of old drafts | `TestRepairDirectiveSurvivesEpoch`, `TestDualProtocolCompactionMultiBatchRepairAndIsolation` |
| CA-05 | P2 | `audit-cache-key-final.log` keyed second call incorrectly rejected at 300 | `llm/loop.go`, `Client.Complete`: same wire request shape and cap in sizing/admission | `TestBatchesFitActualWireBudgetWithCacheKey` (both protocols, with/without key) |
| CA-06 | P1 | Audit §3 role lowering trace | `modelSession.Draft`, `ProjectContextPrompt`: trusted code rules and bounded untrusted user data | `TestTrustedPromptBoundaryOnBothWires` |
| CA-07 | P1 | `audit-cli.log` staged transaction removed by history query | `openRunHistory`: read-only project/state discovery outside `Engine.Open` | `TestCacheContractObservationLeavesStagedTransactionAndStateAlone` |
| CA-08 | P2 | `audit-llm.log` run and scope counts `1/2/2/2` | `Meter`: a single terminal record per admitted attempt | `TestLedgerOneRecordPerHTTPAttempt` |
| CA-09 | P2 | Audit §3 dispatch vs settlement and C4/C5 | `Meter.Dispatch`, `coldPrefixGate`: local dispatch cohorts, independent bounded release | `TestLedgerClassifiesAtDispatchNotAtSettlement`, `TestColdPrefixGateUnblocksOnSignalAndContextCancel` |
| CA-10 | P2 | `audit-epoch-observe.log` `$0.00695` instead of `$0.00395` | `EstimateCost`: exact route/model, separate replacement vs surcharge, explicit subscription | `TestPricingReplacementAndSurchargeByExactRoute` |
| CA-11 | P2 | `audit-epoch-observe.log` terminal lost on saturation | `Bus`, `EventWriter`, `Run`: separate bounded drain, terminal/gap or explicit receipt | `TestRunTerminalSurvivesSaturatedSubscriberAndRecorderDrains`, `TestRunLogReportsClosedEventFile` |
| CA-12 | P2 | `audit-agent.log` malformed/oversized stream and retained answer | `invoke`, `agentStreamParser`: exec-owned stream lifecycle, unified caps, observed partial settlement | `TestAgentOutputLimitsPreserveObservedEvidence`, `TestAgentOutputFileOversizeFailsWithMatchingUsageEvent` |
| CA-13 | P2 | `audit-epoch-observe.log` final metadata failure hidden; audit static read/rotation paths | `observe.Store`, `EventLog`: rooted bounded files, version/identity/sequence, recognized records, separate evidence status | `TestRunRecordFailureIsNotPublicationFailure`, `TestHistoryRefusesLinkedStateAndKeepsUnknownEntries`, `TestEventLogRejectsWrongIdentityVersionAndOversizeAndKeepsTail` |
| CA-14 | P2 | Audit §3 generic gateways, key namespace, schema and reasoning | `DetectCacheCapabilities`, derived key, canonical schema, explicit Responses continuation rejection | `TestProviderCacheCapabilitiesGating`, `TestCacheKeySeparatesRoutingNamespaces`, `TestCacheSchemaPreservesLargeNumbersOnBothWires`, `TestResponsesRejectsNativeReasoningContinuationWithoutRetry` |
| CA-15 | P2 | `audit-cli.log` empty JSONL dry-run; audit static framing/follow paths | CLI framing before discovery, pinned run follow and final drain, separate invocation/turn/attempt live views | `TestJSONLDryRunPublishesNonemptyPlanAndNoopFrame`, `TestRunFramingBeforeDiscoveryAndOnWriteFailure`, `TestMonitorReplacesLiveAgentUsageAndCountsAttemptsBeforeFinish` |
| CA-16 | P2 | `audit-lab-totals.log`, `audit-c4-repeat.log`: sample and control defects | Mock observations kept separate from provider measurement and actual old kernel comparison | `TestCacheLabExperimentsC1toC12`, `TestEvaluationGateSharesAttemptsAcrossGenerateAndUpdate`, `TestEvaluationAgentFixtureHonorsThreeLaunchLimit`; [evaluation limitations](../EVALUATION.md#9-cache-aware-execution--runtime-observability-offline-mock-lab-c1c12) |
| CA-17 | P3 | Audit §3 prior wire retention and append false positive | `prefixTracker`: fingerprints/lengths of complete logical segments, no provider-token LCP claim | `TestPrefixDiagnosticsSeparateAppendEpochAndToolOmission`, `TestAppendOnlyHistoryWithinEpochByteStablePrefix` |

## Contract A–H review focus

| Contract | Independent re-test focus |
|---|---|
| A — Knowledge State Boundary | `TestContractAKnowledgeStateBoundaryStore`, `TestContractAEngineLoadUsesStoreReadBoundary`, `TestContractAStoreRefusesFIFOWithoutBlocking`; existing transaction/recovery and CLI link tests |
| B — Git Path Semantics | `TestContractBGitExcludesDifferential`, `TestGitPathSemanticsPreservesSpecialChars` |
| C — Fingerprint Fidelity | `TestContractCFingerprintFidelityRawBytesAndSpecialPaths`; `run_rc03_test.go` publication/physical-state cases |
| D — Unified Request Admission | `TestContractDUnifiedRequestAdmission`, `TestContractDModelExecutorRequestAdmission`, `TestBatchesFitActualWireBudgetWithCacheKey`; RC-06 dual-wire repair, read eviction and isolated publication |
| E — Trusted Prompt Boundary | `TestTrustedPromptBoundaryOnBothWires` |
| F — Observable Accounting | `TestLedger*`, `TestAgentLedger*`, `TestPricingReplacementAndSurchargeByExactRoute` |
| G — Durable Run Evidence | Saturated sink, separate recorder failure and file/type/sequence/terminal receipts in `internal/observe/evidence_test.go`; subprocess boundaries in `internal/generate/agent_stream_limits_test.go` |
| H — Read-only Observation | `TestCacheContractObservationLeavesStagedTransactionAndStateAlone`; generation and watch framing in `internal/cli/observation_test.go` and `tests/e2e/observability_test.go` |

## Independent replay (no models)

1. Verify the accompanying `SHA256SUMS` and read `candidate.txt`. Extract `source.tar` into a new directory or use `git archive <full-SHA>` from a local repository that contains it. Do not run red probes unchanged as positive assertions: use the mapping documents to preserve the trigger while checking the repaired result.
2. Use isolated `HOME`, `TMPDIR`, `RWIKI_HOME`, `RWIKI_CONFIG` and Git configuration. Use cached Go dependencies with `GOPROXY=off GOSUMDB=off GOENV=off GOTOOLCHAIN=local`; do not pass endpoint credentials. Full commands and evidence paths are in the final submission's `verify.sh`.
3. Execute the full offline and race suites from the frozen source. Retain all C4 samples and run 20 consecutive ordinary and 20 consecutive race iterations with no retries; compare the controlled request multisets and ledger aggregates, not timing. The original arrival-order-sensitive samples remain historical evidence. C8 verifies structural/evidence correctness, not actual model semantic quality.
4. Record an independent determination before considering any live run. Preserve zero paid calls and no merge, push, tag or publication. Local cross-builds do not close the native Linux/Windows CI gate or attest native CLI or gateway behavior. GoReleaser and release installation are separate gates.

## Live evaluation gate

The [L1/L2 design](../EVALUATION.md#10-minimal-live-evaluation--not-run) is not an authorization. L1 uses one common corpus and identical cited Git edit: 25 HTTP attempts / 450,000 local tokens total per arm, 8,192 output tokens per request, concurrency 2; no replays or automatic retries. Separate CLI invocations do **not** share a production ledger by default. Before live evaluation, reconcile usage and verify an independent admission/usage gate on the stock baseline plus an actual provider-side credit or spend cap. The peak zero-cache reference is $0.319320 per arm, $0.638640 combined, not a gateway tariff or invoice. L2 covers two creations and one targeted refresh in at most three Codex launches without repair/relaunch; fixture turns do not prove real serving identity or inner request count. DeepSeek V4.1 Flash ≥99% and GPT-6 Luna ≥98% remain `NOT RUN`.

## NEW-CA-01 / NEW-CA-02 remediation addendum (for GPT-6.2 Sol independent review)

Neon's independent acceptance review of `7bc2dad23f6776b361cae548e4880dd0227b4b69` verified all 17 original findings (CA-01–CA-17) as `CLOSED` and identified two regressions introduced during remediation (`NEW-CA-01`, `NEW-CA-02`), remediated on top of `7bc2dad` without modifying any prior CA-01–CA-17 fixes or historical evidence:

| Finding | Severity | Root cause & production fix | Permanent regression |
|---|---|---|---|
| NEW-CA-01 | P1 | `SafeLabel` rejected spaces and parentheses used by `ModelExecutor.Name()`, blanking `Executor` for named Direct API profiles. Added dedicated `observe.SafeExecutorLabel` (`internal/observe/redact.go`, preserving strict `SafeLabel` for all non-executor identifiers while keeping `RedactText`, `<=128` length, no `://`/userinfo/control/`Cf`/leading-trailing whitespace), wired through `SanitizeEvent`, `generate.Run`, `commands_generate.go`, `commands_runs.go`, and `observe.Store` summary fallback. | `TestSafeExecutorLabelContract`, `TestNamedAPIProfileExecutorIdentityPersistsAndSeparatesCacheKey`, `TestObservabilityOutputModesPersistenceRedactionAndReadOnlyCLI` |
| NEW-CA-02 | P1 | `observe.Store.active()` only recognized `generate` and `update` in `run.lock`, misclassifying active `auto-update` runs as `interrupted` and breaking live `runs watch` / `logs --follow`. Added `auto-update` recognition (`validRunOperation` in `internal/observe/store.go`), updated `Monitor` title handling (`internal/observe/monitor.go`), and passed `PriceOverrides`/`PriceRoute`/`Subscription` through `runAutoOnce` (`internal/cli/commands_hooks.go`). | `TestActiveAutoUpdateHolderLifecycle`, `TestCacheContractAutoUpdateLifecycleAndLiveObservation` |

## SOL-CA-01–04 independent replay

Use the same offline gates above. `TestCacheLabExperimentsC1toC12/C4_` compares the controlled schedules and `TestColdPrefixWaitersReleaseOnCancellationFailureAndBudgetDenial` checks release without relying on the stagger timeout. `TestRunHistoryExecutorProjection` covers UTF-8 table columns and read-only label projection in list/show/watch/logs. `TestMalformedLockedHolderCannotBindRun` tests the on-disk holder under an OS lock for all three operations. Re-run the original Unicode and history/holder probes without changing their inputs; their diagnostic fields, not their exit codes, indicate whether the symptoms cleared. Neon independently decides acceptance. L1/L2 remain **NOT RUN**.
