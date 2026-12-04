# Mission Specification: Lean cleanup after the 125 sweep

**Mission Branch**: `kitty/mission-lean-cleanup-01M8Z243`  
**Created**: 2026-12-03  
**Status**: Draft  
**Input**: Issue #136 sweep summary and both lens reports, as scoped by the lead's ruling on 2026-12-03 at 22:58 UTC.

### Intent Summary

After the post-#125 sweep identified unused code and duplicated implementations, the maintainer wants fewer production lines and size limits that reflect the smaller codebase. Start with WP01's dead and test-only code to measure headroom before shared helpers land in contract and platform. WP02 and WP03 may proceed in parallel after WP01. WP04 comes last. Preserve existing behaviour, as verified by the named tests at the affected entry points and all unchanged contract vectorgates. The boundary is the lead-approved likely findings and the final size-gate ratchet. Frozen surfaces, wire formats, schemas, and store formats stay intact.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Remove dead and test-only production code (Priority: P1)

As the maintainer, I want production to contain only the code it uses, while keeping the tests that exercise live behaviour.

**Why this priority**  
Take the low-risk cuts first and measure contract and platform headroom against their current gates before WP2 or WP4 adds shared code.

**Independent Test**  
Confirm every obsolete production declaration is absent, compile affected callers, run the tests in FR-001 through FR-006, and record the post-WP1 `TestSizeGate` counts.

**Acceptance Scenarios**

1. **Given** unused configuration, recovery, and index declarations, **when** WP1 removes them, **then** a declaration search finds none and tests still pass through the live paths.
2. **Given** snapshot, restart, and bearer helpers used only by tests, **when** WP1 removes them from production, **then** the existing tests still exercise snapshot consistency, retained restart, and bearer locking.

---

### User Story 2 - Share shape constructors and wake schema definitions (Priority: P2)

As the maintainer, I want one source for common shape construction and the frozen definitions used by wake, so future maintenance has fewer copies to inspect.

**Why this priority**  
This removes duplication across nine packages and wake while preserving the contract. Land it after WP1 and check the receiving contract component against its existing limit.

**Independent Test**  
In WP02, verify that its seven constructor consumers use the shared constructors and wake uses the embedded contract definitions. Run the shape and wake tests in FR-007 and FR-008, the existing vectorgates, and `TestSizeGate`. In WP04, complete the two remaining sites in `install/controller.go` and `cli/config.go`, then verify all nine sites and rerun the FR-007 pins.

**Acceptance Scenarios**

1. **Given** an existing caller validates a patterned string or a required member, **when** it uses the shared constructor, **then** it constructs the same shape with the same ordering and independent mutable values.
2. **Given** a tool descriptor references common definitions, **when** wake advertises or validates its schema, **then** the descriptor compiles standalone with the same reachable definitions and accepts and rejects the same inputs.

---

### User Story 3 - Share membership lease renewal and record reads (Priority: P3)

As the maintainer, I want membership to maintain one lease-renewal sequence and one typed record-read sequence, while preserving what each caller observes.

**Why this priority**  
The shared sequences remove repeated logic while keeping the distinctions between reads, activity writes, and missing records explicit.

**Independent Test**  
Inspect both renewal entry points and affected record readers for use of the shared paths. Run the renewal and record-consumer tests in FR-009 and FR-010.

**Acceptance Scenarios**

1. **Given** a live session, **when** a read or activity renews it, **then** the deadline and idle bookkeeping follow the existing rules, a read preserves `last_change`, and activity retains its indexed write.
2. **Given** a record is present, absent, or cannot be decoded, **when** a membership caller reads it, **then** it retains its previous result, including its handling of absence, decode errors, and any partial decode.

---

### User Story 4 - Reuse install and platform checks and tighten the size gates (Priority: P4)

As the maintainer, I want install and platform to reuse equivalent checks and helpers, then set component limits using the final measured counts.

**Why this priority**  
Finish the remaining internal cuts after the earlier packages have established actual headroom. Measure the entire mission before setting the new limits.

**Independent Test**  
Inspect the affected production paths and run the named tests in FR-011 through FR-023. Compare baseline and final `TestSizeGate` counts and limits and verify the full CI matrix.

**Acceptance Scenarios**

1. **Given** controller, verification, repair, or replay commands reach shared checks, **when** the checks succeed or refuse, **then** each command retains its current result, trust checks, and side effects.
2. **Given** lock and file-read helpers run on supported platforms, **when** a file is missing, inaccessible, or contended, **then** the existing caller and platform behaviour holds.
3. **Given** all four packages are implemented, **when** WP4 measures the final tree, **then** the maintainer can see the net production-line change and old and new limits for every component.

### Edge Cases

- A move to test code must leave the production declaration absent and preserve the test's original fixture and assertions, including snapshot metadata returned after a write error.
- Shared shape constructors must return fresh shapes. Wake must retain numeric decoding, reference rewriting, and each descriptor's reachable subset.
- Lease renewal must preserve the original idle timestamp and defer idle bookkeeping until commit. A missing membership row must remain distinguishable from a failed lookup or decode.
- Manifest loading checks a bad pin before any fetch and compares the raw digest before decode. Repair retains its physical-pointer, release-ID, and staged-byte checks. Verification rereads both journal and pointer after probing.
- Lock contention, release errors, owner-only reads, and journal recovery are interpreted at the same callers and checkpoints as before.
- WP4 may measure a component for which rounded 3% headroom would meet or exceed the old limit. At the sweep counts, the rounded caps would be 1,328 for contract (current cap 1,300) and 1,948 for platform (current cap 1,910). The identified WP1 deletions land in other components, so only measured headroom can justify adding helpers to contract or platform. Retain the old limit when the rounded 103% count meets or exceeds it. Retaining it satisfies the cap rule without escalation. See the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1).

## Requirements *(mandatory)*

### Functional Requirements

Source paths below are relative to `internal/` unless written otherwise. Finding numbers are scoped to the semantic compression lens (S) or architecture patterns lens (A) in #136. Every row requires both halves of acceptance. Use a scoped declaration or duplicate search, compilation, or inspection of production call sites to prove the old implementation is gone. Where there is a replacement, verify that live callers use it. Run the listed existing tests to prove behaviour. Validate an absence probe against the same baseline path, build tags, and search target before running it on the result. For rows with independent cuts, check each cut against the baseline separately so one removal cannot mask another. Helper-level pins supplement evidence from production wiring.

#### WP1 - Dead and test-only code

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Remove unused install configuration types | Remove `ControllerConfig` and `ClientConfig` from `install/api.go` and prove both declarations are absent. Retain compile-time handler conformance via the live dispatch binding to `cli.LocalHandlers` and the use of existing CLI options and contract types in `install/controller.go` and `cli/api.go`. Pass `TestControllerConfigure`, `TestInstallProvisioningTuple`, `TestHostedConfigureDispatch`, and `TestClientConfigShape`. (S4, A26) | High | Open | [ratchet] | no |
| FR-002 | Remove unused client recovery method | Remove `(*Client).Recover` from `cli/recovery.go` and prove the method is absent. Keep live attach recovery and rotation replay entry points passing, including `TestRotationRecoveryBeforeKeyedRetry`. (S5) | High | Open | [ratchet] | no |
| FR-003 | Move snapshot convenience out of production | Remove `WriteSnapshot` from production in `storage/migration.go`. Keep test fixtures using the existing `WithSnapshot` transaction semantics for metadata, sequence, and bytes, including metadata on write failure. Pass `TestMigrationChangesMetaShapeOnlyAtFormatStamp`, `TestRefusalsAndCurrentDoNotWrite`, and `TestFailedSnapshotLeavesCompactStoreUnmodified`. (S6) | High | Open | [ratchet] | no |
| FR-004 | Remove test-only restart result builder | Remove `unitRestartEntry` and its unused imports from `install/restart.go`. Keep the retained-installer command assertions in `TestInstallRestartUsesRetainedInstaller` and pass `TestInstallRestartResult` on the emitted result. (S8) | High | Open | [ratchet] | no |
| FR-005 | Remove unused index record declarations | Remove `deadlineRecord` from `membership/api.go` and `inboxRecord` from `messaging/api.go`. Verify both are absent and pass `TestLeaseAndRetirementTransitionsMatch` and `TestStoreShapes` for the active writers and shapes. (S15) | High | Open | [ratchet] | no |
| FR-006 | Move bearer update adapter out of production | Remove production `updateBearers` from `cli/bearers.go` and keep its test-only adapter to `withBearersLocked`, including its publish decision. Pass `TestConcurrentBearerUpdates` and `TestLockFileOwnerOnly`. (S27) | High | Open | [ratchet] | no |

**Characterization acceptance detail** (see the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1))

- **FR-003** — Call the existing snapshot adapter with a writer that fails during the snapshot write. Assert the returned metadata and a known nonzero last message sequence from that snapshot, and that the returned error preserves the original writer error. Keep those assertions when the adapter moves to test code.
- **FR-006** — Have an `updateBearers` callback mutate the in-memory state and then return a sentinel error. Assert the error propagates and the stored bytes are unchanged. Retain the same case against the test-only adapter.

#### WP2 - Contract constructors and wake schema definitions

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-007 | Consolidate shape constructors | Use one patterned-string and one required-member constructor beside `contract.Shape` and `contract.Member` in `contract/api.go`. Remove local copies from `install/controller.go`, `cli/config.go`, `membership/rules.go`, `storage/families.go`, `identity/shapes.go`, `governance/shapes.go`, `messaging/messages.go`, `status/observations.go`, and `manager/alerts.go`. Preserve fresh allocation, patterns, names, shape pointers, required flags, order, and historical schema versions. Pass both `TestShapeConformance` suites (identity and governance), `TestStorageShapesMatchSchemas`, `TestMembershipStoreShapes`, `TestSendAndReplyShapes`, `TestObservationShapes`, `TestAlertShape`, `TestStoreShapes`, and `TestClientConfigShape`. (S1, A2) | High | Open | [ratchet] | no |
| FR-008 | Remove wake's duplicate common definitions | Remove the second copy of the 50 common definitions in `wake/tools.go` and read from the existing embedded frozen contract. Use the existing `docs/design/slice-1-contracts/schemas/common.schema.json` embedded source referenced by `cli/shapes.go`. Preserve the numeric decoding, reference rewriting, and reachable definitions per descriptor. Pass `TestToolSchemaDefinitionsMatchContracts`, `TestToolDescriptors`, and `TestToolArguments`. (A3) | High | Open | [ratchet] | no |

#### WP3 - Membership

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-009 | Share membership lease renewal | Replace repeated deadline, idle timestamp, and post-commit tracking logic in `membership/renew.go` and `membership/presence.go` with one sequence. Keep the read path's `last_change` behaviour and the activity path's indexed session writer in `membership/sessions.go`. Pass `TestRenewReadKeepsLastChange`, `TestRenewKeepsWriteChange`, `TestActivityAndIdleSince`, `TestActivityLeaseWindow`, and `TestRenewReadLeaseWindow`. (S2, A6) | Medium | Open | [ratchet] | no |
| FR-010 | Share membership typed record reads | Replace repeated get-and-decode logic in `membership/intents.go`, `membership/sessions.go`, `membership/standing.go`, `membership/seats.go`, `membership/seat_join.go`, `membership/wiring.go`, and `membership/presence.go`. Decode only found rows and retain each caller's distinct absence, error, and partial-decode handling. Pass `TestGovernanceScope`, `TestIntentPendingTransitions`, `TestMarkStaleAndAcknowledge`, `TestAvailableAndAgent`, `TestConversationOfIntent`, and `TestSeatStatusSessionScope`. (A13; S3 covers the same item) | Medium | Open | [ratchet] | no |

**Characterization acceptance detail** (see the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1))

- **FR-010** — Read a stored session row that decodes a known field successfully and has a type error in another field. Assert `loadSession` returns the expected partial record, `found=true`, and the decode error together.

#### WP4 - Install and platform

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-011 | Share initial current-release verification | Consolidate the initial open-journal, pointer/record agreement, and release verification checks in `install/controller_service.go` and `install/verify.go`. Keep the caller-specific refusal codes and verify's second journal and pointer read after the executable or live probe. Pass `TestControllerStartRefusalsHaveNoEffects`, `TestVerifyInstallRejectsAlteredExecutable`, `TestVerifyScopedLiveStatus`, and `TestRegisterSuiteRefusals`. (S16, A8) | Medium | Open | [ratchet] | no |
| FR-012 | Share bounded manifest loading | Consolidate the bounded read, decode, and host artifact selection in `install/source.go` and `install/repair.go`. Preserve source pin validation before fetch and raw digest comparison before decode, and repair's physical-pointer, release-ID, and staged-byte checks. Pass `TestSourcePinBeforeFetch`, `TestSourceDirectoryAndManifestCap`, and `TestRepairRequiresInstallEvidence`. (A5) | Medium | Open | [ratchet] | no |
| FR-013 | Share platform lock entry points | Replace the duplicate `Lock` and `LockWithin` wrappers from `platform/lock_unix.go` and `platform/lock_windows.go` with a single definition of each on the same build targets. Preserve default timeouts, read-only shared-lock opens, Unix interruption handling, and Windows lock and unlock behaviour. Pass `TestLockContention` and `TestExistingSharedLockOpensReadOnly`. (S9, A25) | Medium | Open | [ratchet] | no |
| FR-014 | Share the owner-only whole-file reader | Replace the equivalent `readOwnerFile` implementations in `install/controller.go` and `cli/config.go` with one platform-owned reader. Preserve owner-only open, whole-file read, and deferred-close error treatment. Preserve the extra identity checks on separate repair and hosted reads. Pass `TestControllerConfigure`, `TestPolicyCacheReadAndWrite`, `TestConfigLocations`, and `TestReconfigureEndpointRefusals`. (S11, A19) | Medium | Open | [ratchet] | no |
| FR-015 | Share the store-lock probe | Remove the repeated nonwaiting acquire-and-release sequence in `install/controller_service.go` and `service/wait.go` by reusing one probe over `storage/lock.go`. Preserve release errors, caller-specific prerequisites for the lock file, and contention interpretations. Pass `TestApplyPreflightBusy`, `TestWaitStoppedQuiescence`, `TestWaitReadyRefusesUncorrelatedEvidence`, and `TestControllerStopRefusals`. (S14, A18) | Medium | Open | [ratchet] | no |
| FR-016 | Bind controller handlers directly | Remove the `controllerStart` and `controllerStop` forwarding closures in `install/handlers.go` and retain both table keys and the replaceable remove and repair bindings. Verify the production table bindings and pass `TestControllerStartAndStop`. (S17) | Medium | Open | [ratchet] | no |
| FR-017 | Reuse generation comparison | Replace the hand-written generation comparator in `install/health.go` with the standard comparison and retain three-way unsigned ordering, including equality. Pass `TestApplyCaptureSingleChainInGenerationOrder`. (S18) | Medium | Open | [ratchet] | no |
| FR-018 | Share approval digest computation | Remove the duplicate canonicalization and SHA-256 sequences in `install/approval.go`, `install/rollback_cmd.go`, and `install/remove.go`. Preserve exact inputs, including rollback's constructed map with `install_root` and removal's stored raw JSON, and caller-specific errors. Pass `TestInstallApprovalDigest`, `TestRequestedRollbackRetainsItsWriter`, and `TestRemoveStatusResumesScopedRemoval`. (S19) | Medium | Open | [ratchet] | no |
| FR-019 | Reuse the live status read in planning | Remove `readLiveStamp` from `install/live.go` and have `install/plan.go` consume the same stamp and error from `readLiveStatus`. Retain the cases covered by `TestReadLiveStamp` against the surviving path and pass `TestLivePlanApprovalBindsController` and `TestLivePlanApprovalAcceptsWriteBeforeApply` through planning. (S23) | Medium | Open | [ratchet] | no |
| FR-020 | Reuse the migration-report missing-root refusal | Remove the duplicate refusal and scope-hash construction in `install/migratereport.go` by reusing `serviceRootNotFound` in `install/controller_service.go` with the original operand, including relative spelling. Pass `TestControllerMigrateReportRefusals`. (S24) | Medium | Open | [ratchet] | no |
| FR-021 | Reuse the restore fallback file hash | Remove duplicate hashing in the corrupt-live fallback in `install/restore.go` by reusing the helper in `install/rollback_store.go`. Preserve maintenance-source opening, streamed hashing, close-error treatment, and return of the original inspection error if hashing fails. Pass `TestRestoreCorruptLiveDatabase`. The attempt-file cleanup in `install/issuance_cleanup.go` is summary item (8), outside this requirement. (S25) | Medium | Open | [ratchet] | no |
| FR-022 | Reuse the rollback pointer read | Remove the duplicate pointer and record reads in `install/rollback.go` by reusing `readInstallPointer` in `install/status.go`. Keep pointer-first order, first-error handling, and rollback's interruption mapping. Pass `TestRollbackReconcilesPublishedPointerOnStrictError`. (S26) | Medium | Open | [ratchet] | no |
| FR-023 | Share decoded journal identity validation | Replace repeated decoded journal filename/body checks in `install/journal.go`, `install/journal_history.go`, and `install/repair.go` with one predicate. Preserve closed-tail recovery after history decode failure, fatal handling of decoded invalid history, and repair's ability to skip invalid records. Pass `TestJournalHistoryRejectsUnclassifiedRecord`, `TestJournalCorruptClosedHistoryAllowsStatusAndReplay`, and `TestRepairRequiresInstallEvidence`. (A22) | Medium | Open | [ratchet] | no |

**Characterization acceptance detail** (see the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1))

- **FR-011** — During the live probe, independently make an open journal appear and change the pointer record while keeping the release pointer target fixed. Assert the journal produces the pending-install refusal and the record change produces `release_invalid`. Arrange a deferred busy error from the live probe in each case and assert the post-probe result takes precedence.
- **FR-012** — Give repair a physically valid current pointer to a correctly staged release as its sole install evidence. Assert acceptance. Independently give it a mismatched manifest-derived release ID and altered staged bytes. Assert refusal in each case, keeping physical pointer resolution valid and isolating the check under test.
- **FR-013** — Exercise the public `LockWithin` against an existing lock in shared-reader mode and assert that another shared reader can acquire it and the file contents are preserved. Run the existing shared-reader case in `TestControllerMigratePlan` alongside the platform lock pins.
- **FR-016** — Invoke both `controller.start` and `controller.stop` through the production `install.Handlers()` table in the existing controller fixture and assert the same results and effects as the direct handlers.
- **FR-018** — Pin requested rollback approval to fixed baseline digests for inputs with `install_root` and with the controller absent and present. Keep a fixed baseline removal raw-plan/digest pair as a compatibility pin. For end-to-end removal replay, render a baseline journal template with the test's actual roots and an independently computed expected digest. Assert successful resume and journal closure.
- **FR-020** — Give migration report a missing relative root whose literal spelling differs from its normalized path. Assert the `root_not_found` refusal scope digest is SHA-256 of the original operand.
- **FR-021** — Make live inspection fail and exercise the corrupt-live fallback with a failing hash. Assert restore returns the original inspection error, cleans up the candidate, leaves the live database byte-identical, and performs no backup or publication.
- **FR-022** — Fail the current pointer read and the pointer record read independently. Assert `rollback_unverified` with reason `interrupted` in both cases and confirm that a failed current pointer read short-circuits the record read.
- **FR-023** — Use two strictly decodable fixtures. Put an otherwise valid journal under a different valid operation filename, and put a journal body that fails `valid()` under its matching filename. For each, assert history returns an error matching `os.ErrInvalid` and repair skips the entry and keeps scanning to later valid evidence.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Frozen vectorgates | Preserve all existing vector inputs, expected outputs, fixtures, selections, gap and exclusion policies, and gate code and wiring. Pass every configured contract vectorgate for slices 1, 4a, 4 (including its baseline), 5, and 6 on all configured runners with zero new gaps or exclusions. | Compatibility | High | Open |
| NFR-002 | Full CI matrix | All existing jobs and configured matrix entries in `.github/workflows/ci.yml` pass on the final revision, including build and tests across Linux, macOS, and Windows and native checks where configured. | Reliability | High | Open |
| NFR-003 | Final size limits | Keep the existing limits through WP1–WP3. In WP4 after all production changes, set each component's cap in `internal/buildgate/gates_test.go` to `min(old limit, round(measured × 1.03))` using the final `TestSizeGate` count. Keep the old limit when the rounded count meets or exceeds it. The final gate must pass. See the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1). | Maintainability | High | Open |
| NFR-004 | Measured savings | Record baseline and final `TestSizeGate` production line counts and limits for 100% of the gate components and the tracking total. Report baseline minus final per component, including zero savings and growth, and include receiver costs for shared helpers. Record the contract and platform headroom after WP1 and before landing their respective helpers. | Measurement | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Confirmed scope and order | Implement only the lead-approved likely groups in four work packages. WP01 removes dead and test-only code first. WP02 and WP03 may proceed in parallel after WP01. WP04 comes last and owns the final size-limit changes. | Scope | High | Open |
| C-002 | Behaviour and compatibility | Preserve all observable behaviour, including errors, ordering, lock semantics, and persistence and replay decisions. Make zero changes to frozen surfaces, wire formats, schema content, or store formats or persisted layouts. The named tests and unchanged vectorgates are the compatibility pins. | Compatibility | High | Open |
| C-003 | Implementation and review | The implementer and reviewer of each WP are always different models. Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the fallback, Claude Opus implements and Claude Sonnet reviews. Cap implementation/review at two rounds per WP and surface any unresolved findings at the cap. | Delivery | High | Open |

### Key Entities *(include if the mission involves data)*

- **Frozen contract definitions** — the existing shape and common schema definitions that govern validation and tool descriptors.
- **Membership session and records** — existing lease, idle timestamp, and last-change fields, and the typed records read by membership callers.
- **Install evidence** — existing manifest, current-release pointer and record, and journal identity used in install commands.
- **Size-gate component** — a grouping already measured by `TestSizeGate`, which defines the directories, exclusions, physical production-line count, and cap.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Report before and after counts and net production lines removed for every `TestSizeGate` component and in total, using the same counting rules at both revisions. Aim for about 300 or more net lines overall and about 150 or more in install. Report the actual savings even if a target is missed. Zero net reduction fails the outcome. — [ratchet] · no-op passable: no
- **SC-002**: Verify every symbol and duplicate designated for removal is absent from its old production location on all applicable build targets, and all affected callers compile. Baseline probes must find the original declarations or duplicate sites, and the named existing tests must pass at the delivered revision. — [ratchet] · no-op passable: no
- **SC-003**: All named tests, all configured contract vectorgates, and the full CI matrix pass on the same final revision that satisfies SC-002. The vector definitions, expectations, and gate configuration match the baseline. SC-002 supplies the change-dependent check because a green baseline alone can pass CI. — [ratchet] · no-op passable: no
- **SC-004**: WP4 records old and final limits for every component and applies the NFR-003 formula to every measured count. A retained cap satisfies this outcome when the rounded 103% count meets or exceeds the old limit. Verify the recorded caps against the formula and pass `TestSizeGate` with those caps. See the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1). — [ratchet] · no-op passable: no

## Assumptions

- The lead ruling resolves the ranking difference for typed record reads. A13 is the approved likely finding, with S3 used as overlapping evidence only.
- Use the implementation baseline as the before measurement. The sweep counts at `7b623ecc` are estimates or historical measurements and do not substitute for fresh `TestSizeGate` output on the implementation baseline and final revision.
- The savings targets are planning goals. The sweep totals include work outside the lead-approved scope, and the item estimates for the approved scope may fall short, especially for install. Count additions to receiving components and report any shortfall within the approved scope.
- The named tests pin existing behaviour. The characterization tests in the [2026-12-03 amendment](#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1) supplement the existing pins and entry-point wiring checks.

## Out of Scope

- **Sweep summary item (8) / A1 (plausible)** — restore's attempt-file ownership leak in `install/issuance_cleanup.go` and `cli/attempts.go`. It stays on #136.
- **Other plausible architecture findings** — A7, approved-journal initialization (also mentioned in summary item 6). A9, open-handle identity checks. A10, typed service stop observations. A11, controller journal effect writers. A14, committed store stamp.
- **Semantic finding S3 (plausible)** — the lower-confidence formulation is outside scope as a separate change. FR-010 covers the same duplication strictly under approved A13. The supplied lens reports list no numbered rare findings. Every rare finding is outside scope.
- **Likely findings outside the four approved groups** — S7, S10, S12, S13, S20–S22, S28–S30 and A4, A12, A15–A17, A20, A21, A23, A24, A27. `service.Manager.Remove` also stays available for E2E teardown, as noted separately in the semantic lens.

## Amendments

### 2026-12-03 23:27 UTC — Lead-approved analysis remediation

C-003 requires different models for implementation and review in each WP. Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the fallback, Claude Opus implements and Claude Sonnet reviews.

FR-018 keeps a fixed removal raw-plan/digest compatibility pin and uses a baseline journal template rendered with the test's roots and an independently computed digest for end-to-end resume and closure. FR-021 pins the original inspection error, candidate cleanup, a byte-identical live database, and absence of backup and publication.

### 2026-12-03, post-plan review fold, Codex gpt-6.2-astra medium, round 1

The static post-plan review against `c25d7df` found gaps in the named pins for FR-003, FR-006, FR-010, FR-011, FR-012, FR-013, FR-016, FR-018 and FR-020–023. The owning WP first adds the characterization tests specified under those requirements, runs them against the current implementation and commits them green before starting the associated refactor. The same cases must pass after the refactor. FR-008 also captures and checks the pre-change bundles per descriptor.

NFR-003 and SC-004 use `min(old limit, round(measured × 1.03))`. When rounded 103% meets or exceeds the old limit, the old limit is the correct result and needs no escalation. A green `TestSizeGate` establishes that the counts fit. The recorded per-component comparison establishes that the final limits follow the formula. SC-001 still measures production-line savings independently.
