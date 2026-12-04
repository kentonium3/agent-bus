# Mission Specification: Lean cleanup after slices 4c, 4d, and 4f.1

**Mission Branch**: `kitty/mission-lean-sweep-2-01M90QTQ`  
**Created**: 2026-12-04  
**Status**: Draft  
**Input**: Issue #143 and its Codex semantic-compression and Claude Sonnet architecture reports at `c6253109`, scoped by the lead ruling of 2026-12-04 14:36 UTC.

### Intent Summary

The maintainer wants fewer copies of cross-slice rules, fewer lines of production and test-support code, and size caps based on the resulting code. Pin existing behaviour at the affected entry points before refactoring each of the four approved groups. Preserve results, errors, ordering, security checks, and compatibility, including the exact handover effect key for minted delivery IDs. The boundary is the lead-approved #143 findings, their stated conditions, and unchanged frozen wire, store, envelope, and vector surfaces.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Share cross-slice rules (Priority: P1)

As the maintainer, I want one source for launch-account selection, handover effect keys, confirmation recovery wiring, and policy expiry defaults so the slices keep agreeing as they evolve.

**Why this priority**: Drift at these seams can affect ownership checks, provider dispatch, and expiry deadlines.

**Independent Test**: Use the hosted switch and create paths, the messaging and wake handover paths with the same golden key, wake startup with a recovery-capable fake, and the policy-driven operations with and without overrides. Check each former site uses the approved shared rule or explicit seam.

**Acceptance Scenarios**:

1. **Given** default, configured, and unresolvable launch accounts, **when** the hosted checks and launch paths select an account, **then** they preserve their existing lookup, trust, and refusal behaviour through one resolver.
2. **Given** a minted delivery ID and a fresh handover claim, **when** messaging publishes the key and wake validates and dispatches it, **then** both observe the same fixed key bytes. A mismatching claim on the same fixture produces neither dispatch nor confirmation.
3. **Given** a successful wake startup and expiry operations with absent or explicit policy values, **when** the supervisor starts polling and the operations store deadlines, **then** recovery uses the explicit seam and deadlines follow the original rules.

---

### User Story 2 - Consolidate messaging paths (Priority: P2)

As the maintainer, I want repeated persistence and deadline-key logic to share one implementation so changes to delivery handling have fewer places to drift.

**Why this priority**: The copies sit in work, reconciliation, and handover paths where order, redaction, and index bytes matter.

**Independent Test**: Run the work, reconcile, role-redaction, and deadline tests. Verify the former write and key sites reach their shared implementations. If a conditional change qualifies, run its additional lookup or claim tests.

**Acceptance Scenarios**:

1. **Given** a delivery with evidence and an authorized mutation, **when** work, handover, or reconcile writes it, **then** the existing evidence order, timestamp, side effects, and caller-specific response are preserved.
2. **Given** stored stall and handover deadlines, **when** the operations write, find, or delete their rows, **then** the same index keys are used, including after policy drift or lease replacement.

---

### User Story 3 - Remove dead code and narrow CLI, install, and contract paths (Priority: P3)

As the maintainer, I want to delete unused symbols and collapse redundant internal code so the remaining entry points are easier to maintain.

**Why this priority**: These cuts reduce production size and keep current rotation, config decoding, and hosted behaviour covered.

**Independent Test**: Verify the designated declarations, redundant return value, and parallel implementations are gone. Compile the ordinary and relevant tagged builds, then run the rotation, controller, catalogue, transport, wake, and swap-independent hosted pins named below.

**Acceptance Scenarios**:

1. **Given** the existing CLI, install, and hosted invocations, **when** the reduced paths handle a rotation, validate input, or look up a refusal, **then** they emit the same results and errors and keep the same guards.
2. **Given** the ordinary and hosted integration build selections, **when** both compile and run their affected tests, **then** callers use the surviving entry points, including the one catalogue lookup.

---

### User Story 4 - Share test support (Priority: P4)

As the maintainer, I want common store, certificate, and hosted test setup to have shared owners so I can maintain equivalent fixtures in one place.

**Why this priority**: The largest expected line savings are in test support, where the same setup has accumulated across packages.

**Independent Test**: Check former fixture sites, compile and run the affected package tests, and exercise the two 4d hosted tests with their managed CI setup. If Windows swap fixtures qualify, verify the native Windows cases and compare their assertions with the #125 baseline.

**Acceptance Scenarios**:

1. **Given** tests using live store or certificate setup, **when** they use the shared fixtures, **then** they exercise the same metadata, cleanup, trust, and verification cases. The four unused store helpers disappear.
2. **Given** the provisioned 4d fence fixture, **when** the hosted switch and ownership vector tests run under their configured tag, **then** both execute and retain their original assertions and setup semantics.
3. **Given** a candidate Windows fixture merge, **when** the helper changes can preserve all #125 identity assertions and pass Windows CI, **then** the former setup copies share one source. Otherwise record the reason for omitting the merge.

### Edge Cases

- The install default may use a numeric effective UID without a named user entry. Tagged create and the harness require a named user where they do today. Preserve matching hat and origin, endpoint trust, the launch UID override, lookup failures, and the non-POSIX short circuit.
- Invalid delivery IDs continue to fail closed. A wrong key in either claim field, replay, and an elapsed lease still suppress wake dispatch. Preserve #142's acknowledged and withdrawn precedence over a live lease wherever claim checks are simplified.
- Missing policy, a found policy containing zero, an unscoped join intent, and a policy read error follow their existing distinct branches.
- A save error stops later effects as before. Successor-lead evidence stays redacted. Stale deadline cleanup and exact deadline equality keep their current semantics.
- Ordinary, tagged, and native Windows branches must exercise their own cases. A skipped managed fence subtest or a Windows cross-compile alone is insufficient delivery evidence for the corresponding fixture change.
- The cap formula can retain an old cap even after a measured reduction. Report formula equality and require a strict production reduction independently.

## Requirements *(mandatory)*

### Functional Requirements

Paths beginning with a package name below are relative to `internal/`. Issue line numbers refer to the sweep revision. For every delivered FR, record baseline-positive source probes and final grep, build, or call-site evidence that the dead declaration or duplicated implementation is gone and every former site uses the single source where a source survives. Run the named pins at the exercised entry points. Pin baseline behaviour with the specified characterization before refactoring each affected group. Add seam-specific wiring checks when the seam is available. Apply `acceptance-criteria-non-vacuity`: pair refusal and absence checks with same-fixture positive controls and verify independently revertible parts fail their respective checks when reverted. For conditional rows, the marks apply when delivered. A scoped omission requires the disposition evidence in SC-006.

#### Group 1 - Cross-slice rules

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Launch-account resolution (#143 item 1) | Consolidate account resolution beside `launcher.CheckHostedTarget` for `cli/launch_child.go:172–199`, `cli/hosted_create_integration.go:96–106`, `contracttest/run/hosted.go:296–300`, and `install/hosted_feature.go:78`. Remove install's call into CLI for this rule and the separate derivations. Keep the numeric vs named effective-user behaviour, configured-account checks, and refusals described above. Pin with tagged `TestHostedCreateRecovery`, `TestHostedCreateRefusals`, the 4d hosted vectors, and a new default-path case through `HostedTargetAccess.Check` without a `LaunchUID` override. Include configured and failed selection controls. | High | Open | [ratchet] | no |
| FR-002 | Handover effect key (#143 item 11) | Replace the two derivations in `messaging/deliveries.go:70–77` and `wake/handover.go:36` with `contract.HandoverEffectKey`. Use one shared test vector with input ID `d-abcdefghijklmnopqrstuvwxyz`, exact UTF-8 preimage `["handover","d-abcdefghijklmnopqrstuvwxyz"]` (43 bytes, no newline), and exact lowercase key bytes `4fc9fbf881d84394422bdc082eafe6a27830661bf4414f71953d29600f6c35a9`. Assert the literal expected key on messaging delivery creation and claim readback and on wake claim validation and dispatch, independent of the helper's output. Pin with `TestHandoverClaimHTTP` and `TestReceiverHandoverGates`, extending them or adding companion cases for the shared vector. Mutate each claim key field separately on the same fixture and assert no dispatch or confirm. Preserve the invalid-ID refusal. | High | Open | [ratchet] | no |
| FR-003 | Wake confirmation recovery seam (#143 item 12) | Remove the concrete `*cli.Client` assertion in `wake/supervisor.go:691` and call recovery through an explicit wake dependency. Preserve the production recovery timing, error log, and continuation to polling. Pin with `TestFirstJoinAndResume` and `TestRotationReplayOnRestart`. Pin existing recovery once after a successful startup check and before polling, logged-error continuation, and startup refusal without recovery using the existing production client path. Exercise those cases through supervisor startup with a recovery-capable fake once the seam is available. | High | Open | [ratchet] | no |
| FR-004 | Policy expiry defaults (#143 item 9) | Use one expiry-default rule beside `core.Expiry` from `messaging/stall.go:120`, `messaging/handover.go:104`, and `membership/intents.go:129`. Remove the repeated ladders and preserve 900, 300, and 1800 seconds respectively, each caller's eligibility for an override, and read-error propagation. Pin with `TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange`, `TestHandoverClaimHTTP`, `TestSweepHandoverAtDeadline`, and `TestIntentDeadline`. Add entry-point characterization for missing-policy handover at 300 seconds and a present-policy control on the same fixture. | High | Open | [ratchet] | no |

#### Group 2 - Messaging duplication

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-005 | Save and stamp delivery mutations (#143 item 2) | Share save followed by response timestamp across `messaging/handover.go:148–156`, `handover_reconcile.go:69–76`, `reconcile.go:75–80`, and the two sites at `work.go:204,471` in that package. Share projection and the OK result where the tails match, with explicit party visibility. Keep evidence append before save and preserve work's obligation, index, and activity ordering and each response shape. Pin with `TestSuccessorLeadMutationRedactsEvidence`, `TestHandoverReconcileHTTPAndReplay`, `TestHandoverClaimHTTP`, and `TestWorkTransitionsAndReplay`. | High | Open | [ratchet] | no |
| FR-006 | Deadline index key (#143 item 5) | Replace separate `notBegunKey` and `handoverDeadlineKey` implementations in `messaging/stall.go:115` and `messaging/handover.go:158` with one rule-parameterized constructor for every former writer, reader, deletion, and test site. Pin exact stored bytes with the same millisecond value, unsigned type, rule, ID, and tuple order. Run `TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange` and `TestHandoverExpiryRejectsSampledEpochAfterReplacement`, using baseline keys independent of the shared constructor for byte checks. | High | Open | [ratchet] | no |
| FR-007 | Shared lookups (#143 item 4, conditional) | If behaviour-preserving and net negative, consolidate the recipient-owned lookup in `messaging/{handover.go:44–51,work.go:162–169,221–227,ack.go:34–40}`, delivery and party lookup in `messaging/{handover_reconcile.go:83–93,reconcile.go:41–51}`, and required-message lookup in `messaging/{handover_reconcile.go:21–27,stall.go:76–82,ack.go:41–47}`. Require one source per rule for all former sites. Preserve storage error order, missing-row and wrong-recipient refusals, handover stored-ID checks, and replay proof checks. Run `TestWorkTransitionsAndReplay`, `TestAckIsAtomicAndCursorNeverLowers`, `TestHandoverClaimHTTP`, `TestReconcileRefusals`, and `TestHandoverReconcileHTTPAndReplay`. Add a missing required-message row with a present-row control through the affected operations. | Medium | Open | [ratchet] | no |
| FR-008 | Claim conflict precedence (#143 item 14, conditional) | If behaviour-preserving and net negative, remove the redundant early `handed` and `handover_uncertain` checks in `messaging/handover.go:83–99` and verify both reach the surviving conflict rule. Keep acknowledged and withdrawn checks ahead of live-lease handling as in #142. Pin with `TestHandoverClaimHTTP`, covering both redundant states and the acknowledged and withdrawn cases alongside a valid live-lease control. | Medium | Open | [ratchet] | no |

#### Group 3 - Dead code and CLI, install, and contract

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-009 | Rotation recovery belongs to the write run (#143 item 3) | Move the standalone `callWithRotation` in `cli/recovery.go:14–34` onto `writeRun` and route `cli/client.go:120–124` and `cli/remove.go:25–36` through it. Preserve the bound-session guard and the same destination, session, and bearer updates after rotation. Pin with `TestUnkeyedRotationRecoveryTLS` and `TestRemoveVerificationTLS`. | High | Open | [ratchet] | no |
| FR-010 | Remove CleanCapture (#143 item 6) | Delete the unused `CleanCapture` declaration in `hostedtransport/t3double/double.go:106–110`. Verify absence across build tags and pin the surviving `CleanText` and `RequestLog` paths with `TestCanaryChannels`. | Medium | Open | [ratchet] | no |
| FR-011 | Remove deadlineRecord (#143 item 6) | Delete unreferenced `deadlineRecord` from `messaging/api.go:156–158`. Compile messaging and pin unchanged deadline index behaviour with `TestHandoverExpiryRejectsSampledEpochAfterReplacement`. | Medium | Open | [ratchet] | no |
| FR-012 | Remove default controller wrapper (#143 item 6) | Delete `install.ControllerConfigure` from `install/controller.go:39–45`. Switch every remaining test caller to `ControllerConfigureWithHosted` with the same `nil` snapshot and `CheckHostedTarget` defaults. Pin with `TestControllerConfigure`. | Medium | Open | [ratchet] | no |
| FR-013 | Remove test-only status export (#143 item 6) | Delete `HTTPStatuses` and any now-unused import in `contract/catalogue.go:5,69`. Have all same-package callers read the existing catalogue HTTP statuses without mutating them. Pin with `TestHostedRefusalCatalogue` and `TestCatalogueCodes`. | Medium | Open | [ratchet] | no |
| FR-014 | Remove re-pair alias (#143 item 6) | Delete `install.T3RePairRequired` in `install/t3_pairing_integration.go:19–20` and use `contract.CodeRePairRequired` at its former sites, including lines 34 and 89. Pin the same refusal and envelope with tagged `TestT3Pairing` and `TestHostedCreateRefusals`. | Medium | Open | [ratchet] | no |
| FR-015 | Narrow hosted launch return (#143 item 6) | Remove the unused success return and exported `CreateResult` from `hostedtransport/create.go:127–146`. All callers use the error-only form. Retain private reply decoding, all four field checks, and the same `MayHaveWritten` handling. Pin the create-only case in `TestHostedCreateVector` and run `TestHostedCreateRecovery` and `TestRPCRefusals` for the surrounding success and refusal paths. | Medium | Open | [ratchet] | no |
| FR-016 | One wake attach entry path (#143 item 6) | Route `Main` through `MainWithTiming` in `wake/attach.go:23–43` with zero timing options. Remove the extra `attach` wrapper and migrate its test caller with the original scaled second. Pin with `TestAttachPolicyWait` and `TestPollNeverDelaysHeartbeat`. | Medium | Open | [ratchet] | no |
| FR-017 | One config decode path (#143 item 7) | Remove the duplicate decoder in `install/controller.go:262–271` and delegate every former install site to the decoder logic at `cli/config.go:109–121` with `CodeStateConflict`. Preserve shape validation before typed decode and the refusal from either failure. Pin with `TestHostedFeatureRead`, `TestT3Pairing`, and `TestClientConfigShape`. | High | Open | [ratchet] | no |
| FR-018 | One tagged catalogue lookup (#143 item 8) | Consolidate `contract/catalogue.go:23–24,51–59` and `contract/catalogue_hostedintegration.go:7–13` into one catalogue, with the tag-only entry registered only in the tagged build. Remove the second map and fallback lookup. Preserve each entry field and the unknown-code panic. Pin with ordinary `TestCatalogueCodes` and tagged `TestHostedCreateRefusals`. Compare tagged presence with untagged absence. | High | Open | [ratchet] | no |
| FR-019 | Hosted-seat snapshot type (#143 item 13, conditional) | If net negative with behaviour preserved, share the five-field snapshot type through `internal/contract` from `cmd/agent-bus/dispatch.go:36–49`, `install/hosted_feature.go:41–49`, and `core/hosted_launch.go:6–10`. Remove redundant definitions and per-row conversion. Preserve field spelling, cancellation, nil on error, and non-nil empty success. Pin with `TestHostedSeatSnapshotRunningAndStopped` and `TestHostedFeatureDisableFence`. | Medium | Open | [ratchet] | no |

#### Group 4 - Test support

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-020 | One shared tempStore fixture (#143 item 15) | Delete the four unused `tempStore` declarations in `{install,platform,wake,cli}/helpers_test.go`. Replace the eight live copies in `{api,governance,identity,manager,membership,messaging,roster,status}/helpers_test.go` with one helper in existing `storage/storagetest`, retaining the in-package storage fixture to avoid a cycle. Preserve metadata, first-write callbacks, failure attribution, and close-error reporting. Verify absence of the 12 old declarations, exercise all eight consuming package suites, compile the affected tagged builds, and run `TestAckIsAtomicAndCursorNeverLowers` and `TestStalledCommittingRefusalAndRollback`. Keep existing build and hygiene rules. | High | Open | [ratchet] | no |
| FR-021 | Shared TLS certificate fixture logic (#143 item 20) | Consolidate common certificate fixture logic from `cli/client_test.go:103`, `api/server_test.go:114`, `wake/fakes_test.go:281`, and `contracttest/run/selftest_test.go:80` in a leaf test-support package. Remove duplicate construction, preserve each caller's issuer and trust shape, hostname, verification and cleanup semantics, and retain `run`'s invocation of fake CLI certificate generation where it is the subject of the test (`contracttest/run/testdata/fakecli/main.go`). Use the shared source at every former duplication site without a CLI import cycle. Pin with `TestUnkeyedRotationRecoveryTLS`, `TestTLSTransport`, `TestFirstJoinAndResume`, `TestFakeCLICertificate`, and `TestExternalRun`. | High | Open | [ratchet] | no |
| FR-022 | Share 4d hosted fixture helpers (#143 item 17) | Replace hand-built TLS setup, both readiness loops, repeated operator-bearer and trust-root reads, and both free-port reservations in `cmd/agent-bus/dispatch_hosted_test.go:42–60,85–99,250–284` and `cmd/agent-bus/hosted_create_test.go:333–356` with shared `contracttest/fixture` support. Preserve the dial override, TLS trust, timeouts, polling conditions, cleanup, and reply assertions. Reuse the readiness machinery with the existing TCP probe semantics for these consumers. Run `TestHostedSwitchFenceVector` and `TestHostedOwnershipVector` with `hostedintegration` and the CI-provisioned `AGENT_BUS_4C_FENCE_ROOT`, and `TestHostedCreateVector` for the shared setup. Record execution of the fence subtest. | High | Open | [ratchet] | no |
| FR-023 | Share Windows swap fixture setup (#143 item 19, conditional) | If it merges cleanly without changing any #125 identity assertions, consolidate common setup from `install/hosted_feature_swap_fixture_windows_test.go:28–41`, `install/stage_swap_fixture_windows_test.go:35`, `install/repair_swap_fixture_windows_test.go:55–72`, and `service/record_swap_fixture_windows_test.go:14–68`, including duplicated setup in their companion swap tests and platform stubs. Remove duplicate setup at the former sites and preserve native identity and SDDL observations, hook order, failure paths, and platform stubs. Pin on native Windows with `TestHostedFeatureRecordSwap`, `TestHostedFeatureLockSwap`, `TestStageReleaseFinalSwap`, `TestStageReleaseCleanupSwap`, `TestRepairSwapEntry`, `TestRepairSwapEvidence`, `TestRepairSwapAcceptedRoot`, `TestRepairRegistrationDirectorySwap`, and `TestRegisteredBusRootsOwnerOnlyShortcutSwap`. | Medium | Open | [ratchet] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|--------|--------|
| NFR-001 | Unchanged vectorgates | All configured contract vectorgates for slices 1, 4a, 4 including its baseline, 5, and 6 pass on every configured runner. Preserve all vector inputs, expected outputs, assertions, selections, gate logic and wiring, and gap and exclusion policies. Permit the scoped internal fixture refactors under the FRs with identical gate expectations. | Compatibility | High | Open |
| NFR-002 | Full CI matrix | Pass every existing job and matrix entry in `.github/workflows/ci.yml` on the final revision, including Linux, macOS, Windows, and configured tagged and native checks. | Reliability | High | Open |
| NFR-003 | Net negative by size-gate component | For each component whose counted production source changes, require final `TestSizeGate` measured lines to be strictly below the baseline count using the existing counting rules. Count additions in the receiving component, including shared helpers. Apply the final cap in `internal/buildgate/gates_test.go` only after measuring the completed cleanup. Each touched production cap equals `min(old cap, floor(final measured lines × 1.03))`. Pass `TestSizeGate` with the final caps and retain existing measurement rules and exclusions. See the 2026-12-04 amendment for the receiver allowances and timing. | Maintainability | High | Open |
| NFR-004 | Report measured savings | On the PR report baseline, final, and net line counts per affected component and in total, with production and test support separate, including shared fixture additions. Record old and final caps and the calculation for every affected production component, even where the formula retains the old cap. Record test-support savings for test-only changes as well. | Measurement | High | Open |
| NFR-005 | Frozen compatibility surfaces | Make zero changes to frozen wire formats, store schemas and layouts, envelopes, or vector surfaces. Preserve observable results, error mapping, security and identity checks, ordering, locking, and replay semantics at all affected entry points. | Compatibility | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|--------|--------|
| C-001 | Lead-approved scope | Deliver only the four groups approved at 14:36 UTC on 2026-12-04. Pin first, then refactor per group. Items 4 and 14 require behaviour preservation and independently net-negative changes. Item 13 requires net savings within the same mission-wide behaviour rule. Item 19 requires a clean fixture merge with every #125 identity assertion preserved. Worker B owns the 4e.1-side overlap folds before that PR. | Scope | High | Open |
| C-002 | Implementation and review roles | Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the Claude fallback for implementing a WP (Claude Opus implements), Codex reviews that WP (the most capable Codex model, read-only). If no qualifying reviewer (a different model at the implementer's tier or higher) can complete the review, the WP parks until one is available; there is no degraded-review branch. Each review record names the models actually used (Kent ruling 2026-12-04; lead ruling 2026-12-04 06:42Z). | Process | High | Open |
| C-003 | Lean reviews | Cap reviews at two rounds per checkpoint. Fold only findings likely in normal use, or that could lose or corrupt data, leak a secret, or cause a security failure. Record other findings with a one-line disposition. Refer remaining blockers at the cap to the lead. | Process | High | Open |
| C-004 | Resolve size conflicts within the ruling | Confirm the design can meet per-component reductions, including in any receiving component such as launcher or contract. If the approved changes cannot meet the reduction in a receiving component, report the measured conflict to the lead before expanding scope or accepting growth. | Scope | High | Open |

### Key Entities *(include if the mission involves data)*

- **Launch account** — the selected account or effective UID used by hosted launch and ownership checks, with each caller's existing trust and lookup requirements.
- **Handover effect key** — the stable lowercase hexadecimal SHA-256 value used by the messaging delivery and wake receiver for the same delivery ID.
- **Deadline index key** — the existing persisted tuple of unsigned epoch milliseconds, rule, and delivery ID.
- **Policy expiry** — the existing project policy intervals and caller-specific defaults used to compute stored deadlines.
- **Size-gate component** — the existing group of directories counted with the production-line rules and limits of `TestSizeGate`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Record baseline and final lines and net savings for every affected component and in total, with production and test support separate. Every component with a counted production change has final lines strictly below baseline, with receiver costs included. Report test-support savings with shared helper costs included. See the 2026-12-04 amendment for the receiver allowances and required total reduction. - [ratchet] · no-op passable: no
- **SC-002**: For every delivered FR, baseline-positive probes find the original declarations, duplicates, or call shapes. Final probes or builds confirm their removal and that every former site uses the surviving source where applicable. The required pins pass, and the characterization record shows positive controls and independent detection of reverted parts on the affected paths. - [ratchet] · no-op passable: no
- **SC-003**: The shared FR-002 vector asserts the same literal key bytes on messaging delivery creation and claim readback and at wake validation and dispatch. Both former derivations are absent and both production paths call `contract.HandoverEffectKey`. Each mismatched-key mutation prevents dispatch and confirmation while the unmodified fixture dispatches and confirms. - [ratchet] · no-op passable: no
- **SC-004**: All named applicable tests, unchanged vectorgates, and the entire CI matrix pass on the same final revision that satisfies SC-002, with zero frozen-surface differences. Record a successful managed fence execution and native Windows swap results if FR-023 lands. - [ratchet] · no-op passable: no
- **SC-005**: For every affected production component, the recorded final cap equals the lesser of its old cap and the floor of 103% of its final measured lines. Verify the cap values against the buildgate and pass `TestSizeGate` on the revision that meets SC-001. Record each actual cap decrease or formula equality. See the 2026-12-04 amendment for the exact measured receiver caps. - [ratchet] · no-op passable: no
- **SC-006**: Record one evidence-backed disposition for each conditional item 4, 13, 14, and 19 on a revision satisfying SC-002. Delivered items show their required source and test evidence and applicable condition. Omitted items show the measured or compatibility reason and have zero implementation changes for that item. - [ratchet] · no-op passable: no

## Assumptions

- The lead's ruling governs scope and uses `floor` for this cap ratchet. Issue #143's closing suggestion and the #136 model use `round`.
- Use the implementation baseline for counts and before/after probes. Both readers performed static sweeps and supplied verification targets. Their savings estimates and test references do not establish delivered reductions or passing verification.
- Reader savings estimates sometimes combine costs across packages. `launcher` and `contract` are independently counted. The resolver and effect-key helper can add lines in their receiving components. In particular, #143 identifies no separate launcher cut. Plan and measure within approved scope and refer any remaining conflict to the lead under C-004.
- A component touched only in excluded test support is measured in the separate test-support report. Its production cap is governed by the existing counted-source boundary.
- The lead checked 100,000 minted delivery IDs with zero disagreements between the two effect-key derivations and found divergence only for invalid IDs that fail closed. FR-002 still requires a fixed shared vector through both production paths.
- The 4d tagged CI job supplies the managed fence fixture. Native Windows CI is the verifier for a delivered item 19. The certificate fixtures differ across packages, so share common setup while preserving each fixture's verification role.
- The architecture report describes 11 `tempStore` copies but lists 12 packages. The issue and ruling agree on four unused and eight live copies, excluding the separate in-package storage fixture.

## Out of Scope

- **#143 item 10** — the install hosted feature and T3 pairing reader consolidation.
- **#143 items 16 and 18** — module-root discovery and the smaller test-support cleanups, including the separate `hostedCaptureLazy` branch removal.
- **#143 items 21 and 22** — private row fixture builders and E2E pinned-client consolidation.
- **Conditional exclusions** — #143 items 4 and 14 when behaviour or net-line conditions fail, item 13 when it cannot save lines within the approved behaviour boundary, and item 19 when the fixture merge would disturb any #125 identity assertion or cannot be verified on Windows.
- **4e.1-side overlaps** — suite construction, discovery-base selection, provider list, evidence scanning, and the adjacent TTY helper comparison. Worker B handles those on the 4e.1 side.
- **Unnumbered rare findings** — owner-only readers with distinct rules, the deadline-expiry prologue, wake semantic claim revalidation, `requireRefusal` variants, and small two-copy helpers outside the approved groups.
- **Frozen surfaces and broader cleanup** — wire, store, envelope, and vector changes, and additional findings beyond the ruling.

## Amendments

- **2026-12-04 (lead ruling 14:52Z, folded after post-plan review round 1).** This size ruling supersedes the conflicting portions of NFR-003, SC-001, and SC-005 and resolves C-004 within the approved bounds. Relative to the production baseline, launcher may grow by at most +12 lines and contract/core by at most +6 lines. Set each receiver cap to its exact measured count. In the first WP that takes contract/core above its old cap of 1,321 (planned for IC-01), record the old-cap diagnostic and set the cap to the measured count within the allowance, then record a passing gate before integrating. Verify both exact caps at closeout. Every other touched production component must shrink strictly and gets `min(old cap, floor(final measured lines × 1.03))`. Sum the 18 `TestSizeGate` per-component counts at baseline and closeout and require the final production total to shrink. The gate logs the total for tracking only. The existing counting rules and exclusions apply.

- **2026-12-04 (analysis remediation U2).** For SC-004, compare the frozen inputs byte-for-byte between main `c6253109` and the final CI SHA. The inputs are the `docs/design/*-contracts` directories (slice 1, 4, 4a, 5 and 6), including their `schemas/`, `vectors/` and `catalogue.json` files, and `internal/contracttest/gates/testdata/`, including the pins `freeze-rows.txt`, `frozen-vector-ids.txt` and `slice4b-contract-pins.txt`. This includes the envelope schemas `docs/design/slice-1-contracts/schemas/envelope.schema.json` and `docs/design/slice-4-contracts/schemas/parked-4c-envelope.schema.json`, and the store schemas in `docs/design/slice-1-contracts/schemas/store/`. Require `git diff --exit-code --no-ext-diff --no-textconv c6253109 "$final_ci_sha" -- ':(glob)docs/design/*-contracts/**' internal/contracttest/gates/testdata` to succeed even when every vector passes. Approved fixture-support changes may edit test helper source, test setup and callers, and fake CLI fixture source outside those paths while preserving fixture behaviour and independent expectations. Frozen files permit zero fixture-support edits.
- **2026-12-04 (post-merge review, orchestrator).** SC-004's frozen-surface comparison baseline: after the second-merger integration of 4e.1 (#144, merged from main c4691b5 as 20ba4fa), the comparison is against the integrated `origin/main`, not `c6253109`. #144 itself changed the slice-4 hosted vector, its contract-test documentation and their hash pins; those are inherited from main, not changed by this mission. Against `origin/main`, this mission changes zero frozen files (`git diff --exit-code origin/main HEAD` over the frozen paths). Against `c6253109`, the only differences are #144's.
