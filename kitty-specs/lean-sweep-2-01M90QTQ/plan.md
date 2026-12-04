# Implementation Plan: Lean cleanup after slices 4c, 4d, and 4f.1

**Branch**: `kitty/mission-lean-sweep-2-01M90QTQ` | **Date**: 2026-12-04 | **Spec**: [Mission specification](spec.md)  
**Input**: Issue #143, both independent sweep reports, the lead ruling at 14:36 UTC, and current source. The mission branch's committed changes since `c6253109` are mission metadata and specification files. Production research and counts use `c6253109`.

## Summary

Remove dead production code first, consolidate messaging writes and lookups, then consolidate the cross-slice rules and test fixtures. Record green behavior pins before each group's refactor. Preserve the existing execution order, trust checks, results, replay, and frozen surfaces. The 14:52Z lead ruling permits bounded growth in launcher and contract/core. Every other touched production component and the production total must shrink.

## Technical Context

**Language/Version**: Go 1.27.4 from `go.mod`.  
**Primary Dependencies**: Go standard library, bbolt v1.4.3, coder/websocket v1.8.15, x/sys v0.29.0, and jsonschema/v6 v6.0.3 for contract checking outside the product binary.  
**Storage**: Local bbolt records and indexes, owner-checked local files, and install journal and release records.  
**Testing**: Native Go package tests, `contractclock` and `hostedintegration` selections, managed hosted tests, frozen vectorgates, and build, size, import and linked-module gates.  
**Target Platform**: Linux, macOS and Windows. Hosted integration and Slice 4 vector runners are Linux and macOS. Windows keeps its existing non-POSIX hosted branch.  
**Project Type**: Single Go module with a product binary, a contract harness and supporting test packages.  
**Performance Goals**: Preserve lookup, transaction, I/O, polling and deadline behavior. Measure Go line reductions.  
**Constraints**: Approved #143 scope, strict production reduction outside the two approved receiver allowances, exact measured receiver caps, strict production total reduction, no frozen surface changes, and unchanged build and hygiene policies.  
**Scale/Scope**: Four concerns, 23 FR dispositions, 18 size-gated production components and 40,826 baseline production Go lines.

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Application |
|---|---|
| P1 | Run mechanical checks with commands. Reviewers judge behavioral equivalence, fixture fidelity and size conflicts. Spec Kitty owns workflow state. |
| P2, P6 and P9 | Preserve versioned interfaces and envelopes. Exercise the established entry points, catalogue and frozen black-box vectors. |
| P3–P5, P7 and P14 | Keep record ownership, transaction and activity ordering, transition rules, deadline indexes, replay and existing evidence. |
| P8, P10 and P12 | Use small operations at existing allowed edges, a typed wake dependency and standard-library test support. Keep test helpers out of the product graph. |
| P11 and P13 | Retain endpoint trust, UID and path checks, native identity observations and refusal order. Preserve existing binary and release controls. |
| P15 | Keep stored representation and cutover behavior as described in the [data model](data-model.md). |
| P16 | Track formatted deletions separately from test-support savings and charge each helper to its receiving component. Apply the 14:52Z receiver allowances and require both the component reductions elsewhere and the production total reduction. |
| Review and hygiene | Codex implements and Claude Sonnet reviews. If Codex implementation requires the Claude fallback, Claude Opus implements and the most capable Codex model reviews read-only. Both pairings require a different model at the author's tier or higher. Record actual models and park if there is no qualifying reviewer. Apply independent post-plan and post-merge review, a two-round cap per checkpoint, and the charter's likelihood, data-loss and security criteria. Preserve existing repository and PR-range hygiene. |

The research and design re-check preserves the charter boundaries. The 14:52Z ruling resolves the projected receiver conflicts within its limits. Refer any overage to the lead under C-004. Round 1 of independent post-plan review is folded below.

### P1 token estimates

| Agent-facing step | Class | Estimated tokens |
|---|---|---:|
| Verify source, design and reconcile the four planning artifacts | Judgment | 9,000 |
| Review the proposed resolution of both receiving-component size conflicts | Judgment | 3,000 |
| Implement IC-03 / IC-02 / IC-01 / IC-04, including characterization | Judgment | 7,000 / 8,000 / 10,000 / 9,000 |
| Independently review the corresponding changes, per round | Judgment | 4,000 / 5,000 / 6,000 / 5,000 |
| Independent post-plan and full-diff post-merge review, per round | Judgment | 6,000 / 7,000 |
| Source probes, formatting, build, vet, tests, vectors, measurement, cap arithmetic and workflow commands | Mechanical | 0 for execution |

### P16 deletion budget

The planning estimate is **74 net production Go lines saved** after charging the projected receiver growth, and **about 190 test-support Go lines saved** before new characterization. Round 1 adds an estimated 40–60 test-support lines to the earlier 120–170 pin budget: FR-001 adds 12–18, FR-005 adds 6–9, FR-017 adds 4–6, FR-018 adds 8–12, and FR-019 adds 10–15. The revised **160–230-line pin budget** projects a result between **30 test-support lines saved and 40 added**. These are planning estimates. Measure the actual deltas at implementation checkpoints. Report actual production and test-support savings separately. The mission touches zero lines of the 61,572-line predecessor Python baseline and introduces no transitional production code. [Predecessor inventory](../slice-4b-seats-01M8TFHR/research.md#predecessor-deletion-inventory-p16)

## Project Structure

### Documentation (this mission)

```text
kitty-specs/lean-sweep-2-01M90QTQ/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── tasks.md              # Future task decomposition
```

### Source Code (repository root)

```text
cmd/agent-bus/            # dispatch and hosted command tests
internal/
├── cli/, install/, launcher/, hostedtransport/, wake/
├── contract/, core/      # one combined size-gated component
├── messaging/, membership/, api/
├── storage/storagetest/ # existing fixture package
├── contracttest/        # fixtures, harness and planned test-only leaves
└── buildgate/           # size, dependency and vector checks
.github/workflows/ci.yml
```

**Structure Decision**: Keep the existing component layout and import allowlist. Put shared test fixtures under the existing test-support roots. Use aliases for the snapshot so existing API and membership source can stay byte-identical for that change.

## Complexity Tracking

The 14:52Z ruling sets the two bounded receiver allowances. The projected counts use the existing counting rules and exclusions.

## Implementation Concern Map

The proposed dependency chain is **IC-03 → IC-02 → IC-01 → IC-04**. IC-03 removes dead or redundant lines before cross-slice additions, notably in contract (at cap), wake, CLI and install. IC-02 banks messaging reductions before that component receives cross-slice edits. The test-support pass waits for characterization and source changes so that fixture consolidation can demonstrate that the same pins still exercise the same paths. WP03 owns the cap file and coordinates any interim contract/core cap edits. IC-04 performs the final cap reconciliation through the WP03 handoff.

Ownership below is by file. Where an FR needs a change in a path owned by another concern, the named file owner makes that edit during the FR's delivery checkpoint, after the relevant characterization passes. Keep one active writer and integrate those changes with their helper in the same green change. The FR owner records the evidence across files.

### IC-01 — Cross-slice rules (spec group 1)

- **Purpose**: Share launch account, handover digest and expiry selection rules, and make confirmation recovery explicit.
- **Relevant requirements**: FR-001–004.
- **Affected surfaces and owned files**: `internal/launcher/hosted_paths.go`, `internal/cli/{launch_child,connect}.go`, `internal/contracttest/run/hosted.go`, `internal/contract/intent.go`, `internal/core/types.go`, `internal/membership/intents.go`, `internal/messaging/deliveries.go`, `internal/wake/{handover,supervisor}.go`, plus related dedicated pins and a new shared handover test-vector leaf. IC-02 owns the expiry call-site edits in `messaging/{handover,stall}.go`. IC-03 owns edits in `cli/hosted_create_integration.go` and `install/hosted_feature.go`, and any changes to its existing tests.
- **Sequencing/depends-on**: IC-03 and IC-02. Require formatted size checkpoints after each. Check contract/core against the cap in effect at each formatted checkpoint and record the result before landing. See the [cap procedure](#cap-procedure).
- **Risks**: Preserve borrowed trust checks, named or numeric results, effect key bytes, bound startup recovery timing, and found-zero policy values.

### IC-02 — Messaging duplication (spec group 2)

- **Purpose**: Consolidate delivery writes, index-key construction and qualifying lookups.
- **Relevant requirements**: FR-005–008.
- **Affected surfaces and owned files**: `internal/messaging/{handover,handover_reconcile,reconcile,work,stall,ack}.go`, `internal/messaging/{stall,reset,reconcile,work}_test.go` and other messaging pins for these paths. Own shared API handover observation files `internal/api/{handover,handover_reconcile}_test.go`. Make IC-01's golden claim and expiry pins there at its checkpoint.
- **Sequencing/depends-on**: IC-03 for the initial messaging cut and stable headroom.
- **Risks**: Redaction, error precedence, malformed-row handling, save/index/activity ordering and stored deadline bytes.

### IC-03 — Dead code and CLI, install and contract (spec group 3)

- **Purpose**: Remove unused declarations and redundant code, freeing headroom before receiver changes.
- **Relevant requirements**: FR-009–019.
- **Affected surfaces and owned files**: `internal/cli/{client,recovery,remove,config,hosted_create_integration}.go`, `internal/messaging/api.go`, `internal/hostedtransport/{create.go,t3double/double.go}`, `internal/install/{controller,hosted_feature,t3_pairing_integration,live,wakeconfig,restore,t3_pairing_secret,register}.go`, `internal/contract/{catalogue,catalogue_hostedintegration}.go`, `internal/core/hosted_launch.go`, `internal/wake/attach.go` and `cmd/agent-bus/dispatch.go`. Own same-package test migrations for the removed entry points and aliases, including `internal/api/{run,reset_integration,hosted_admission}_test.go`, `internal/install/hosted_feature_swap_test.go`, `internal/contract/codes_test.go` and its build-selected test files, and the command adapter pin. IC-04 owns edits in `internal/wake/fakes_test.go` and `cmd/agent-bus/hosted_create_test.go`, including the FR-014–016 companion updates when these cuts land.
- **Sequencing/depends-on**: None. Bank the catalogue and status deletions before FR-019 adds its receiver cost. Measure FR-019 independently and check contract/core against the cap in effect at each IC-03 checkpoint.
- **Risks**: Tagged catalogue presence, stale rotations, typed-versus-shape config error mapping and snapshot emptiness.

### IC-04 — Test support (spec group 4)

- **Purpose**: Deduplicate store, certificate and managed hosted setup with equivalent fixtures.
- **Relevant requirements**: FR-020–023. Final measurement and cap edit for NFR-003–004.
- **Affected surfaces and owned files**: The twelve `helpers_test.go` files named under FR-020 and their live caller files, except `internal/api/run_test.go` (IC-03) and `internal/messaging/reconcile_test.go` (IC-02), which those owners update at the IC-04 checkpoint. Also own the `internal/storage/storagetest` helper, `internal/cli/client_test.go`, `internal/api/server_test.go`, `internal/wake/fakes_test.go`, `internal/contracttest/run/{selftest_test.go,testdata/fakecli/main.go}`, new `internal/contracttest/certs`, `internal/contracttest/fixture/http.go`, and `cmd/agent-bus/{dispatch_hosted,hosted_create}_test.go`. IC-04 performs the final measurement and patches `internal/buildgate/gates_test.go` through the post-merge handoff from its sole manifest owner, WP03.
- **Sequencing/depends-on**: IC-01, IC-02 and IC-03 for fixture refactors and final measurement. Compile-critical companion edits in IC-04-owned files participate in the earlier owner checkpoints.
- **Risks**: Test-only import isolation, distinct TLS trust shapes and TCP readiness, managed subtest skips, and identity assertions on native Windows.

### Current-code evidence and acceptance pins

Paths below omit `internal/` unless noted. Each baseline pin lands green before its refactor. For each delivered FR, preserve the baseline-positive source probe and record final declaration removal and replacement wiring. Pair negative tests with a same-fixture success and prove independent reverted pieces fail their corresponding pins or source probes. Names starting with “new” identify planned tests or cases.

| FR | Verified baseline and cut | Acceptance pins |
|---|---|---|
| 001 | `cli.HostedTargetUID` reads the owner-checked endpoint, allows missing client config, and trusts only a selected same-hat/origin config after `connectTarget` verifies the endpoint. Otherwise it returns numeric EUID without a named lookup. Tagged create selects a named user for its username/UID fingerprint, and the harness requires a named effective user for its monitor. `install.HostedTargetAccess.Check` short-circuits on non-POSIX and preserves an explicit UID override. Consolidate the OS selection beside `launcher.CheckHostedTarget`. Keep config/trust preparation outside the OS resolver. C-004 applies. | Tagged `TestHostedCreateRecovery`, `TestHostedCreateRefusals`, managed 4d vectors, and new `TestHostedTargetAccessDefaultSelection` for no UID override, configured match, absent or mismatched config, failed lookup/trust and non-POSIX. Test numeric fallback independently of a named account. Pin a pre-change launch journal fingerprint independently from the original JSON `Account` and `UID` values and verify compatible recovery. In a separate case, change the configured account after preflight and before authenticated socket preparation. Require `state_conflict` and zero launch writes, with an unchanged-account control that launches. |
| 002 | `messaging.createDelivery` hashes canonical JSON after minting, and `wake.handover` hashes quoted JSON. The minted alphabet makes the preimages identical. Use `contract.HandoverEffectKey` and the existing digest. Keep request validation and wake's two key comparisons, ID, recipient, epoch, replay and deadline gates. | `TestHandoverClaimHTTP`, `TestReceiverHandoverGates`, and new fixed mint and claim cases. Use the literal 43-byte vector in [research](research.md). Mutate each reply key individually and count both dispatch and confirmation, with success, invalid request ID, replay and elapsed controls. |
| 003 | `wake/supervisor.go` asserts concrete `*cli.Client` after successful initial `check(true)` on the session-bound context, logs error, then starts the poll worker. Add recovery to the private wake client interface and keep the call at that point. Heartbeat and confirmation readiness have their own start order. | `TestFirstJoinAndResume`, `TestRotationReplayOnRestart`, and new real-client startup cases exercising a retained matching H2 attempt, success before inbox polling, a recovery-only state-path failure with the existing log and continued polling, and startup refusal without recovery. A noncancelled replay HTTP error is swallowed by the production method, so it cannot establish the logged branch. Repeat on a recovery-capable fake after wiring. |
| 004 | `notBegunDeadline` and handover claim use found policy values including zero, after returning policy errors. `createIntent` overrides only for scoped, nonzero values. Share the default selection beside `core.Expiry`. Callers pass their own eligibility. | `TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange`, `TestHandoverClaimHTTP`, `TestSweepHandoverAtDeadline`, `TestIntentDeadline`. Add missing-policy 300s and same-fixture present override, found zero for messaging, scoped/unscoped join and read-error propagation controls. |
| 005 | Three delivery result tails and two work writes save then stamp on success. Work begin then removes NotBegun and records activity. `closeWork` saves obligation first and removes inbox after delivery. Share projection only for matching handover and reconcile OK tails, preserving party visibility and response fields. | `TestSuccessorLeadMutationRedactsEvidence`, `TestHandoverReconcileHTTPAndReplay`, `TestHandoverClaimHTTP`, `TestWorkTransitionsAndReplay`. New save-failure/order case where an existing pin lacks it. Seed at T1 and mutate at a distinct T2. Assert the returned `delivery.updated_at` equals T2 across all shared tails that return a delivery. Assert evidence survives the durable save, preserve omitted reconciliation evidence versus the empty array on non-party cancellation, and check that later effects stop on failure. |
| 006 | Both key functions build `[]any{uint64(deadline.UnixMilli()), rule, deliveryID}`. Replace both names and all constructor consumers, including sweep, confirm, reset/stall tests and writers. Preserve stored-key scanning in NotBegun deletion and H3's sampled epoch recheck. | `TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange` and `TestHandoverExpiryRejectsSampledEpochAfterReplacement`. Pin both on-disk encodings with independent baseline literals or literal tuples passed directly to the existing storage encoder, then compare the bytes touched by writers and deletions. |
| 007 | **Include.** Recipient ownership, reconcile standing and required-message checks have matching order and errors within each family. Preserve the loaded row on error where passed through, handover stored-ID validation, and all receipt/proof checks on replay. Share narrow helpers and expect about 10–14 net lines saved. | `TestWorkTransitionsAndReplay`, `TestAckIsAtomicAndCursorNeverLowers`, `TestHandoverClaimHTTP`, `TestReconcileRefusals`, `TestHandoverReconcileHTTPAndReplay`. Add missing-message and present controls through ack, stall and non-recipient reconcile, and definitively exercise storage error, wrong recipient, stored-ID mismatch and replay proof where uncovered. |
| 008 | **Omit.** Handed and uncertain already bypass the live `handing` lease branch and reach identical final `state_conflict`. Removing those two terms changes zero formatted lines. Keep the branch and #142 precedence. | Existing `TestHandoverClaimHTTP` covers state conflicts and valid busy control. Any reconsideration needs independent savings and a withdrawn-with-live-lease pin as well as acknowledged-with-live-lease. |
| 009 | Both unkeyed client call and remove verification already hold a `writeRun`. Keep bound-session bypass, first reply on unavailable bearer store, same retry destination, and update only run session/bearer after successful replay. | `TestUnkeyedRotationRecoveryTLS`, `TestRemoveVerificationTLS`. Add a bound-session control if the existing case cannot distinguish a recovery attempt. |
| 010 | `CleanCapture` has only its declaration, including tagged source. `CleanText` and `RequestLog` are live. | `TestCanaryChannels` in hostedtransport, with ordinary and hosted integration compilation. |
| 011 | Messaging `deadlineRecord` has no references. Keys carry the deadline data and the index operations do not serialize the struct. | `TestHandoverExpiryRejectsSampledEpochAfterReplacement` and messaging build. |
| 012 | Default `ControllerConfigure` has test-only callers in API and install. Replace each with `ControllerConfigureWithHosted(families, nil, CheckHostedTarget)`, including restore, migration and swap setup calls. | `TestControllerConfigure`, affected API/install suites and native paths. |
| 013 | `HTTPStatuses` is consumed only by same-package `codes_test.go` comparisons. Read `lookup(code).HTTP` directly in those tests and remove the clone import. | `TestHostedRefusalCatalogue`, `TestCatalogueCodes`. |
| 014 | Tagged `install.T3RePairRequired` aliases the contract code. Update both production returns, install tagged cases, and the command managed case. | Tagged `TestT3Pairing`, `TestHostedCreateRefusals` and managed create case. |
| 015 | Both `Launch` callers discard `CreateResult` (tagged CLI and managed command test). Use a function-local anonymous reply struct to remove the separate declaration, and keep private decoding, promised thread ID, matching projection, non-nil slices, present `Resumed`, absent `Sequence`, and `MayHaveWritten` mapping. | `TestHostedCreateVector` create-only case, `TestHostedCreateRecovery`, `TestRPCRefusals`. Add a valid create-reply control and individually invalid cases through `Launch`. Change only the top-level `ThreadID` in one reply, keeping the nested ID and all other fields valid. Require `ResponseInvalid` with `MayHaveWritten` set, and verify that removing only the top-level comparison makes the pin fail. |
| 016 | `wake.Main` uses a zero-timing wrapper. One scaled test caller in `fakes_test.go` uses it directly. Route Main through MainWithTiming and the test through `attachWithTiming` with its original second. | `TestAttachPolicyWait`, `TestPollNeverDelaysHeartbeat`, and `TestFirstJoinAndResume` for attach. |
| 017 | CLI and install both shape-check before typed JSON decode. Expose CLI's decoder (existing permitted edge), bind install's state-conflict refusal with a thin adapter if cheaper than rewriting every call, and remove install's second implementation. | `TestHostedFeatureRead`, tagged `TestT3Pairing`, `TestClientConfigShape`. For shape failure, prefill the destination and pass shape-invalid JSON that Go can unmarshal and would use to alter it. Require `state_conflict` and an unchanged destination, and confirm the fixture can alter it via standalone JSON unmarshal. Use valid-shaped JSON with an intentionally incompatible destination to isolate typed-decode failure and keep a valid control. |
| 018 | The default catalogue is initialized before tagged `init`. The POSIX hosted tag currently adds one row via a second map. Register the same row directly. Preserve all row fields and unknown-code panic. | `TestCatalogueCodes` uses independent expected keysets: the frozen base list for ordinary and Windows builds, and that list plus literal `re_pair_required` only on tagged Linux/macOS. Pin the effective keys across both maps before the cut and check all keys of the surviving map after it. Add tagged row equality, ordinary/Windows literal absence and unknown-code checks, and run tagged `TestHostedCreateRefusals`. |
| 019 | **Include on its standalone estimate.** Use one five-field contract struct and core/install aliases. Install blocker reads use `Outstanding` and `Unresolved`. Keep core's existing wire spelling, cancellation check and nil-on-error mapping, including a stopped store returning rows plus close error. Running success rejects nil and stopped success allocates an empty slice. The cut saves about 5 CLI and 4 install lines, costs about 3 contract/core lines and is subject to its receiver checkpoint. | `TestHostedSeatSnapshotRunningAndStopped`, `TestHostedFeatureDisableFence`, and new canceled, errored, and non-nil-empty adapter cases. Assert the exact emitted row keys `ID`, `Backend`, `Live`, `Outstanding`, and `Unresolved`. Decode independent old-format rows with `Outstanding: true` and `Unresolved: true` in separate cases. At the command adapter boundary, inject populated rows plus a stopped-store close error and require the error with nil outward rows. |
| 020 | Twelve named `tempStore` copies exist, with four uncalled and eight live. Use the existing excluded fixture package. Keep the storage package's own same-package helper, and preserve metadata, initial write handling, error attribution and cleanup. | `TestAckIsAtomicAndCursorNeverLowers`, `TestStalledCommittingRefusalAndRollback`, all eight consuming suites, build tags and a shared-fixture callback/cleanup characterization where missing. |
| 021 | CLI issues a CA and leaf. API and wake use different self-signed certificates. The run test at the reported line **loads artifacts from a fake CLI process**, so the direct duplication premise there fails. Share issuance with the fake CLI's actual `newCertificates`, keeping the run harness' invocation and loading. | `TestUnkeyedRotationRecoveryTLS`, `TestTLSTransport`, `TestFirstJoinAndResume`, `TestFakeCLICertificate`, `TestExternalRun`. Pin per-fixture trust shape, hostname acceptance/rejection and lifetimes before moving construction. Keep API’s existing protocol negotiation test and check its certificate template separately. |
| 022 | The fence TLS client and two TCP polling loops exist. Existing `fixture.WaitReady` uses a different HTTP predicate, timeout and cadence, so direct replacement fails the behavior premise. Share polling mechanics with a TCP mode. Share TLS construction, the reads and address reservation while preserving each caller's observable setup. | Managed `TestHostedSwitchFenceVector/hc-switch-refused`, `TestHostedOwnershipVector`, and `TestHostedCreateVector`. Retain verbose evidence that the fence subtest ran. Add ready/timeout/early-exit/failed-close controls as needed. |
| 023 | **Omit.** Hosted observes SDDL through an independently opened handle, stage/service use named SDDL with independent identity reads, and repair observes owner, raw DACL and content via no-follow handles. Mutation APIs, hooks and platform stubs differ. A common four-site replacement with unchanged assertions and independent net savings has no demonstrated design or native results. | Preserve `TestHostedFeatureRecordSwap`, `TestHostedFeatureLockSwap`, `TestStageReleaseFinalSwap`, `TestStageReleaseCleanupSwap`, `TestRepairSwapEntry`, `TestRepairSwapEvidence`, `TestRepairSwapAcceptedRoot`, `TestRepairRegistrationDirectorySwap` and `TestRegisteredBusRootsOwnerOnlyShortcutSwap` in the existing Windows suite. Record zero FR-023 changes. |

### WP verification

For every WP run `gofmt -l .` (require empty output), `go build ./...`, `go vet ./...` and `go test -count=1` on touched packages on native Linux, macOS and Windows. Repeat build, vet and relevant tests with `contractclock` and `hostedintegration` where the WP touches those paths or dependencies. Exercise the combined tags for the managed command binary on Linux/macOS and compile/vet the Windows tagged selection to confirm isolation. See [commands and CI parity](quickstart.md).

| WP scope | Touched package tests (include all named baseline pins) | Affected vectors |
|---|---|---|
| IC-03 | `./cmd/agent-bus ./internal/{api,cli,contract,core,install,messaging,wake,buildgate}`. Run tagged `./internal/contract` on Linux/macOS and with `GOOS=windows` on native Windows. Add `./internal/hostedtransport/...` with `hostedintegration` on Linux/macOS | 1, 4, 4a, 5 and 6 for catalogue, rotations, install, wake and hosted |
| IC-02 | `./internal/{api,messaging,buildgate}` | 1, 4, 4a and 5 for shared messaging and wake paths |
| IC-01 | `./cmd/agent-bus ./internal/{api,cli,contract,contracttest/run,core,install,launcher,membership,messaging,wake,buildgate}` | 1, 4, 4a, 5 and 6 for expiry, wake and hosted/installer dispatch |
| IC-04 | `./cmd/agent-bus ./internal/{api,cli,contracttest/...,governance,identity,install,manager,membership,messaging,platform,roster,status,storage/...,wake,buildgate}` | 1, 4, 4a, 5 and 6 through the shared harness and final CI |

Every affected Slice 4 run includes its historical baseline and candidate, and uses the 4d hosted helper binaries for the candidate. Use `--logical-time` for candidate slices 1, 4, 4a and 5. Keep CI's pinned secondary binary, selections, capability/opt-in policies, exact assertion counts and trace checks. Require all jobs and matrices on the same final revision.

### Size baseline and estimates

Passing `TestSizeGate` measured the baseline at `c6253109fd6e80b502952965d83dcd26c51e4f46`. Positive savings are deletions. Estimates count formatted source, charge helpers to their actual owners and include tagged Go source. Projected cap values follow the 14:52Z ruling. The baseline total is the sum of the 18 per-component lines from `TestSizeGate`. The projected total is the sum of the corresponding estimated final counts.

| Gate component | Current | Est. saving | Est. after | Old cap | Projected cap |
|---|---:|---:|---:|---:|---:|
| contract (includes core) | 1,321 | −6 | 1,327 | 1,321 | 1,327 |
| platform | 1,901 | 0 | 1,901 | 1,910 | 1,910 |
| storage | 3,333 | 0 | 3,333 | 3,350 | 3,350 |
| identity | 950 | 0 | 950 | 979 | 979 |
| governance | 1,264 | 0 | 1,264 | 1,302 | 1,302 |
| membership | 4,787 | 3 | 4,784 | 4,925 | 4,925 |
| messaging | 2,382 | 35 | 2,347 | 2,450 | 2,417 |
| roster | 347 | 0 | 347 | 357 | 357 |
| manager | 534 | 0 | 534 | 550 | 550 |
| status | 1,678 | 0 | 1,678 | 1,700 | 1,700 |
| api | 2,073 | 0 | 2,073 | 2,125 | 2,125 |
| cli (includes cmd) | 6,008 | 25 | 5,983 | 6,118 | 6,118 |
| install | 8,258 | 15 | 8,243 | 8,469 | 8,469 |
| transport | 530 | 2 | 528 | 530 | 530 |
| t3double | 350 | 5 | 345 | 360 | 355 |
| service | 2,104 | 0 | 2,104 | 2,140 | 2,140 |
| launcher | 785 | −12 | 797 | 809 | 797 |
| wake | 2,221 | 7 | 2,214 | 2,288 | 2,280 |
| **Tracking total** | **40,826** | **74** | **40,752** | | |

**Receiver decision.** Use launcher for the resolver within its +12 allowance. Contract/core receives the effect-key and expiry helpers plus the snapshot alias cost, projecting about 14 added lines against about eight catalogue/status deletions. This fits the +6 allowance if the measured counts confirm the estimate. Measure both receivers after the early deletions and at each helper checkpoint. Refer any overage to the lead under C-004 before expanding scope or integrating growth. See [placement analysis](research.md).

### Measurement procedure

Record the full SHA, package/file scope and `TestSizeGate` output at the baseline, each pin/refactor checkpoint, each receiving-helper checkpoint, and final integration. Sum the 18 gate component lines at baseline and closeout and require the final sum to be lower. The gate logs the total for tracking only. Record support-only Go additions and removals separately, including excluded fixture packages, new pin files and fake helper binaries' sources. For FR-019 and FR-007, record distinct formatted states immediately before and after each conditional patch, with unrelated refactors held fixed. Use separate commits for the conditional patches, or retain an exact isolated patch against a named revision. Record the before and after production counts, affected paths, and standalone delta using the gate's counting rules. Charge the command injection seam to FR-019. Drop the entire item's implementation if its standalone saving is zero or its line count increases, or if it fails behaviour verification. Record the disposition and verify conditional cases and own-path source probes at the final revision.

### Cap procedure

1. At each formatted checkpoint, run `TestSizeGate` with the then-current contract/core cap. For every actual crossing within 1,327, record the diagnostic, set the cap to the exact measured count through WP03 ownership, and record a green rerun before the crossing WP integrates. If the count fits, retain the current cap and record the passing result. Refer any overage beyond 1,327 to the lead under C-004.
2. In IC-04, start with the cap values actually received at handoff. Verify the measured receiver deltas (launcher ≤ +12, contract/core ≤ +6) and set each receiver cap to its exact final measured count. Launcher is projected to grow to 797 lines and its cap moves from 809 to 797.
3. Require each other touched production component to shrink strictly and set its cap to `min(old cap, floor(measured × 1.03))`. Record formula equality where a cap is retained. Preserve caps for untouched components. Rerun the buildgate after the final cap edit and retain the CI evidence.

## Amendments

- **2026-12-04 (lead ruling 14:52Z).** The single-source homes may grow: `launcher` by up to +12 production lines (the launch-account resolver) and `contract` by up to +6 (the shared `HandoverEffectKey` and the policy-expiry default helper). Each of those caps is raised to exactly its measured value at closeout. Conditions: every other touched component is net negative, and the production total is net negative. The lead approved the conditional dispositions: FR-007 and FR-019 in (subject to measured savings); FR-008 (zero lines) and FR-023 (Windows swap fixtures assert different identity and security observations) out. The test-support saving below the #143 estimate is accepted, since the pins are what make the consolidations safe.

- Post-plan review round 1 folded 2026-12-04 (Codex gpt-6.2-astra)
  The 2026-12-04 orchestrator ruling folds findings 1–2 for likely failures, 3–4 for security and identity compatibility, and 5–6 to enforce the spec's no-op detection requirement. The first over-cap WP applies the measured contract/core cap early. IC-04 verifies it at closeout.
- **2026-12-04 (post-plan review round 2, the last; orchestrator).** Contract cap procedure, clarifying lines 115 and 203: whenever a WP's formatted change makes contract/core exceed the *then-current* cap (still within the absolute ceiling of 1,327), that WP records the `TestSizeGate` diagnostic, sets the cap to the exact measured count, and records a passing rerun. An actual crossing requires the diagnostic. Each checkpoint that fits records a passing result with its cap unchanged. Closeout starts with the caps actually received. FR-019's close-error pin needs a command injection seam, whose production lines count toward FR-019's standalone delta.

- Analysis remediation applied 2026-12-04 (C1, I1, U1, U2, I2)
