# Implementation Plan: Lean cleanup after the 125 sweep

**Branch**: `kitty/mission-lean-cleanup-01M8Z243` | **Date**: 2026-12-03 | **Spec**: [Mission specification](spec.md)  
**Input**: Issue #136's two sweep lenses and lead ruling, checked against the mission tree at `2423cd4`. Production matches the specified `7b623ecc` baseline. The local `main` ref resolves to `b9140d5`.

## Summary

Remove dead and test-only production code first. Then share the contract shape constructors and wake's embedded schema source, consolidate membership's renewal and record reads, and reuse install and platform primitives. Keep each caller's ordering, errors and side effects. Use the final formatted Go counts to set each new limit to `min(old limit, round(measured × 1.03))`.

## Technical Context

**Language/Version**: Go 1.27.4, as pinned in `go.mod`.  
**Primary Dependencies**: Go standard library, bbolt v1.4.3 for the store, `golang.org/x/sys` v0.29.0 for native primitives, and `jsonschema/v6` v6.0.3 for contract checks outside the product binary. Frozen schemas are embedded at build time.  
**Storage**: Local bbolt store, CLI files, installed-release pointers and records, and install journals.  
**Testing**: Native Go packages and `contractclock` tests, frozen contract vectorgates, and size, linked-module and import gates.  
**Target Platform**: Linux, macOS and Windows. Slice 4 vectors and native tmux jobs are Linux/macOS in CI. Preserve the broader existing `unix` build constraint of the platform locks.  
**Project Type**: Single Go module and `agent-bus` binary with CLI, API/server and local service integration.  
**Performance Goals**: Preserve the existing transaction, I/O and lock-wait behavior. The measured improvement is production Go lines.  
**Constraints**: Lead-approved FR-001–023 only. Preserve frozen interfaces and vectors, store formats, dependency edges and access checks. Keep old size limits through WP3.  
**Scale/Scope**: Four WPs with a shared WP01 prerequisite for WP02 and WP03, nine constructor consumers and 16 measured components. Baseline 39,166 production Go lines.\

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Application |
|---|---|
| P1 and mechanical steps | Commands format, build, vet, test, run vectors and count lines. Reviewers judge equivalence and trust boundaries and verify that the measured limits follow NFR-003. Spec Kitty owns mission state. |
| P2, P6 and P9 | Use existing versioned schemas, frozen black-box vectors, result envelopes and refusal codes. Wake descriptors still bundle the same reachable definitions. |
| P3–P5, P7 and P14 | Keep existing record owners, transaction and commit hooks, transition rules, retries, replay, and status evidence. |
| P8, P10 and P12 | Share small operations at existing package boundaries. Use the standard library and the current embedded source and OS adapters. |
| P11 and P13 | Preserve owner-only opens, pinned evidence, lock behavior, and pointer publication. The same binary remains the delivery unit on each OS/architecture. |
| P15 | No data migration or cutover is needed. Existing install verification, repair and rollback paths remain the acceptance points. |
| P16 | Track net Go production deletions and receiver costs in every component. See the deletion budget below. |
| Review, lean and public-repo hygiene | C-003 requires different models for implementation and review in every WP. Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the fallback, Claude Opus implements and Claude Sonnet reviews. Apply the review rules below at dispatch. Run the independent post-plan checkpoint before task decomposition and whole-diff checkpoint after mission merge. Limit each checkpoint to two rounds and bring remaining blockers to the lead. Keep fixtures and evidence generic and run existing hygiene checks before publication. |

The draft design fits the charter at the research and design re-check. The first independent post-plan review has been folded into the acceptance checks and sequencing below.

### P1 token estimates

Estimates are agent tokens per action and include interpretation of the evidence used in each judgment.

| Agent-facing step | Class | Tokens |
|---|---|---:|
| Draft and reconcile planning artifacts | Judgment | 7,000 |
| Implement WP1 / WP2 / WP3 / WP4 | Judgment | 5,000 / 8,000 / 7,000 / 13,000 |
| First-round independent WP review, WP1 / WP2 / WP3 / WP4 | Judgment | 3,000 / 5,000 / 5,000 / 8,000 |
| Independent post-plan Codex review, per round | Judgment | 6,000 |
| Independent post-merge Codex review of the full diff and evidence, per round | Judgment | 7,000 |
| Additional review round where needed | Judgment | Same per-round estimate, two-round cap |
| Baseline probes, formatting, build, vet, tests, vector execution, count and cap calculation, and workflow transitions | Mechanical | 0 for command execution |

### P16 deletion budget

This mission touches 0 predecessor Python lines out of the 61,572-line production baseline and claims 0 lines of predecessor deletion. [Predecessor inventory](../slice-4b-seats-01M8TFHR/research.md#predecessor-deletion-inventory-p16)

Plan for **248 net Go production lines removed**, including **97 in install**, after receiver costs. The estimate is below the SC-001 goals of about 300 overall and 150 in install. Report actual results within approved scope. WP1 owns deletion of dead symbols and removal of test conveniences from production. WP2–WP4 own the remaining duplicate removals within their respective packages. WP4 records the final net count. No transitional production code is planned.

## Project Structure

### Documentation (this mission)

```text
kitty-specs/lean-cleanup-01M8Z243/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
└── quickstart.md
```

### Source Code (repository root)

```text
cmd/agent-bus/                         # typed dispatch and executable
docs/design/slice-1-contracts/         # existing embedded common schema
internal/
├── contract/                         # Shape and Member
├── cli/ and wake/                     # client and standalone tool validation
├── membership/                        # session renewal and typed record reads
├── identity/, governance/, messaging/, status/, manager/  # constructor consumers
├── install/, platform/ and service/   # update, install evidence and lock checks
├── storage/ and storage/migrate/      # store primitives and snapshot fixtures
└── buildgate/                         # size, import, link and vector gates
.github/workflows/ci.yml              # verification matrix
```

**Structure Decision**: Keep one Go module and place each helper in the existing owner. Tests stay beside the code they exercise. The existing contract sources and vector wiring supply the acceptance baseline.

## Complexity Tracking

The design requires no charter exception. Apply the NFR-003 formula independently to each measured component.

## Implementation Concern Map

WP01 removes dead and test-only code first. WP02 and WP03 may proceed in parallel after WP01. Integrate WP02 before WP03, then start WP04 after all three are integrated. In each owning WP, add the characterization cases below, run them on the current implementation and commit them green before starting the associated refactor. Rerun the same cases afterward.

### IC-01 — Dead and test-only production code

- **Purpose**: Remove unused declarations and relocate test conveniences.
- **Relevant requirements**: FR-001–006.
- **Affected surfaces**: `install`, `cli`, `storage` and `storage/migrate`, `membership`, `messaging`, plus the `cmd/agent-bus` and wake caller tests.
- **Sequencing/depends-on**: WP1 first.
- **Risks**: Retain snapshot metadata on write failure, the original retained-installer assertions, and the locked bearer publish decision. Measure contract and platform headroom after WP1. The named WP1 cuts land in other components, so contract and platform are expected to retain their baseline margins.

**Characterize first**

- **FR-003** — Call the existing snapshot adapter with a writer that fails during the snapshot write. Assert the returned metadata and a known nonzero last message sequence from that snapshot, and that the returned error preserves the original writer error. Keep those assertions when the adapter moves to test code.
- **FR-006** — Have an `updateBearers` callback mutate the in-memory state and then return a sentinel error. Assert the error propagates and the stored bytes are unchanged. Retain the same case against the test-only adapter.

### IC-02 — Contract constructors and wake schema definitions

- **Purpose**: Reuse the existing shape types and embedded schema source.
- **Relevant requirements**: FR-007–008.
- **Affected surfaces**: `contract/api.go`, the nine constructor consumers, `cli/shapes.go`, and `wake/tools.go`.
- **Sequencing/depends-on**: WP2 after WP1 and its measured headroom checkpoint. Measure contract before the constructor move and again with WP2's formatted constructors in place. Run `TestSizeGate` against the existing 1,300-line contract cap. The baseline has 11 lines of margin and WP1 adds zero.
- **Risks**: Fresh shape allocation, no new wake-to-embed import edge, exact numeric decoding, and independent reachable bundles. Measure the formatted receiving component before landing.

**Characterize first**

- **FR-008** — Capture the bundled input and output schemas for every advertised tool descriptor before changing the lookup, keyed by tool name and input/output direction. Add a test against these captured bundles, run it before the move and rerun it afterward. Compare the exact reachable definition names and values, numeric literals and rewritten references. Keep standalone compilation and argument validation. The embed supplies 63 common definitions and the current wake copy has 50. The per-descriptor comparison catches additional definitions even if standalone compilation passes.

**Move affected test callers with production**

- **FR-007, patterned string** — Switch `storage/reopen_test.go` from local `pattern` to the shared contract constructor.
- **FR-007, required member** — Switch `storage/families_test.go`, `storage/inspect_test.go` and `storage/snapshotfile_test.go` from local `member` to the shared contract constructor.
- **FR-008, definition reader** — Update `wake/tools_test.go` in the same change. `TestToolSchemaDefinitionsMatchContracts` currently iterates `toolSchemaDefinitions`. Have it check the resolved common definitions as well as the remaining local ones, and preserve the descriptor and argument tests.

### IC-03 — Membership lease and record helpers

- **Purpose**: Share internal renewal and decoding sequences while preserving caller policy.
- **Relevant requirements**: FR-009–010.
- **Affected surfaces**: Membership renewal, session and seat writers, and typed record consumers.
- **Sequencing/depends-on**: WP03 depends on WP01 and may proceed in parallel with WP02. Integrate it after WP02.
- **Risks**: Preserve read `last_change`, activity's indexed save, commit-only idle tracking, and the lookup/decode result distinctions.

**Characterize first**

- **FR-010** — Read a stored session row that decodes a known field successfully and has a type error in another field. Assert `loadSession` returns the expected partial record, `found=true`, and the decode error together.

### IC-04 — Install, platform and final size limits

- **Purpose**: Reuse existing trust and lock primitives and apply the measured size ratchet.
- **Relevant requirements**: FR-007 handoff, FR-011–023 and NFR-001–004.
- **Affected surfaces**: `install`, `cli`, `platform`, `storage`, `service`, and `internal/buildgate/gates_test.go`.
- **Sequencing/depends-on**: Use WP1's measurement and keep the approval helper in install. Land FR-013's lock-wrapper consolidation before adding FR-014's platform reader, and measure the formatted platform count after each change against the existing 1,910-line cap. WP1 adds zero to the baseline margin of 19 lines. Apply the ratchet after integrating all four WPs.
- **Risks**: Preserve install trust-check order, caller-specific recovery and refusals, and native locking semantics. Measure platform immediately before its helper changes and size every component after integration.

**Characterize first**

- **FR-011** — During the live probe, independently make an open journal appear and change the pointer record while keeping the release pointer target fixed. Assert the journal produces the pending-install refusal and the record change produces `release_invalid`. Arrange a deferred busy error from the live probe in each case and assert the post-probe result takes precedence.
- **FR-012** — Give repair a physically valid current pointer to a correctly staged release as its sole install evidence. Assert acceptance. Independently give it a mismatched manifest-derived release ID and altered staged bytes. Assert refusal in each case, keeping physical pointer resolution valid and isolating the check under test.
- **FR-013** — Exercise the public `LockWithin` against an existing lock in shared-reader mode and assert that another shared reader can acquire it and the file contents are preserved. Run the existing shared-reader case in `TestControllerMigratePlan` alongside the platform lock pins.
- **FR-016** — Invoke both `controller.start` and `controller.stop` through the production `install.Handlers()` table in the existing controller fixture and assert the same results and effects as the direct handlers.
- **FR-018** — Pin requested rollback approval to fixed baseline digests for inputs with `install_root` and with the controller absent and present. Keep a fixed baseline removal raw-plan/digest pair as a compatibility pin. For end-to-end removal replay, render a baseline journal template with the test's actual roots and an independently computed expected digest. Assert successful resume and journal closure.
- **FR-020** — Give migration report a missing relative root whose literal spelling differs from its normalized path. Assert the `root_not_found` refusal scope digest is SHA-256 of the original operand.
- **FR-021** — Make live inspection fail and exercise the corrupt-live fallback with a failing hash. Assert restore returns the original inspection error, cleans up the candidate, leaves the live database byte-identical, and performs no backup or publication.
- **FR-022** — Fail the current pointer read and the pointer record read independently. Assert `rollback_unverified` with reason `interrupted` in both cases and confirm that a failed current pointer read short-circuits the record read.
- **FR-023** — Use two strictly decodable fixtures. Put an otherwise valid journal under a different valid operation filename, and put a journal body that fails `valid()` under its matching filename. For each, assert history returns an error matching `os.ErrInvalid` and repair skips the entry and keeps scanning to later valid evidence.

**Move affected test callers with production**

- **FR-014, owner-only reader** — Switch direct `readOwnerFile` calls to the platform reader in CLI's `join_test.go`, `policycache_test.go` and `secrets_test.go`, and install's `journal_history_test.go`, `journal_test.go`, `machine_apply_test.go`, `prune_test.go`, `register_test.go`, `restore_test.go`, `rollback_test.go`, `service_steps_test.go`, `verify_test.go` and `wakeconfig_test.go`. Move any new characterization calls that use the old reader too.

### Current-code evidence and acceptance pins

All 23 cuts still have matching production sites. WP1 has no planned deletions in contract or platform. Verify each original declaration or duplicate independently, then confirm its absence at the old site and the replacement wiring where applicable. Paths are under `internal/` unless indicated.

| FR | Baseline and preservation check | Existing pins |
|---|---|---|
| FR-001 | `install/api.go` owns both unreferenced config types and separately asserts `Configure` is a `cli.Handler`. Remove the types, retain the assertion and trace the typed `cli.LocalHandlers` binding in `cmd/agent-bus/dispatch.go`. Active configure uses CLI options and the contract endpoint type. | `TestControllerConfigure`, `TestInstallProvisioningTuple`, `TestHostedConfigureDispatch` (command package, POSIX), `TestClientConfigShape` |
| FR-002 | Only the declaration of `(*Client).Recover` exists. Keep `AttachRecover` in `cli/join.go`, `replayRotation` and keyed retry in `cli/recovery.go`, and wake's attach recovery wiring. | `TestRotationRecoveryBeforeKeyedRetry`, `TestRestartedAttachRecoversCancelledJoin`, `TestRotationReplayOnRestart` |
| FR-003 | `MigrationStore.WriteSnapshot` has three migration fixture calls across `frozen_test.go` and `migrate_test.go`. Replace with a migrate test helper calling `WithSnapshot` and capturing metadata and sequence before calling the in-transaction writer, including on writer error. | `TestMigrationChangesMetaShapeOnlyAtFormatStamp`, `TestRefusalsAndCurrentDoNotWrite`, `TestFailedSnapshotLeavesCompactStoreUnmodified` |
| FR-004 | `install/restart.go`'s `unitRestartEntry` has one test call. Preserve the unit, bus root and command assertions in the test fixture, including the retained executable and `--restart`. Check the live result separately. | `TestInstallRestartUsesRetainedInstaller`, `TestInstallRestartResult` |
| FR-005 | `membership.deadlineRecord` and `messaging.inboxRecord` have zero references. Membership expiry and messaging index writes use live shapes and maps. Check each symbol in its own package. | `TestLeaseAndRetirementTransitionsMatch`, `TestStoreShapes` |
| FR-006 | All `updateBearers` callers are CLI tests. Move the receiver method to same-package test code and retain its `true, mutate(st)` callback to `withBearersLocked`, including abort on mutation error. | `TestConcurrentBearerUpdates`, `TestLockFileOwnerOnly` |
| FR-007 | The nine files named in the spec construct the same patterned string and required member. Storage's member helper is named `member` and manager's string helper is `textPattern`. Preserve the regexp and per-call allocations, exact member pointer and order, and format-specific field choices. The frozen migration subpackage has its own historical constructor outside this cut. | Both `TestShapeConformance` suites, `TestStorageShapesMatchSchemas`, `TestMembershipStoreShapes`, `TestSendAndReplyShapes`, `TestObservationShapes`, `TestAlertShape`, `TestStoreShapes`, `TestClientConfigShape` |
| FR-008 | `wake/tools.go` has exactly 50 common URN entries. Use raw definitions from the embed already read by `cli/shapes.go`, through an allowed CLI import. Keep the other local definitions and descriptor literals. Retain `UseNumber`, JSON-pointer escaping, input registration by original ref, and per-descriptor transitive reachability. | `TestToolSchemaDefinitionsMatchContracts`, `TestToolDescriptors`, `TestToolArguments`, `TestImportGraph` |
| FR-009 | `RenewRead` and `Activity` already share live lookup and lease-window arithmetic. Unify the remaining sequence. Read keeps `PutRecordKeepingLastChange`, activity uses `saveSession` and its indexes, and both update deadline indexes after save and idle state after durable commit. Preserve the prewrite idle timestamp and optional presence transitions. | `TestRenewReadKeepsLastChange`, `TestRenewKeepsWriteChange`, `TestActivityAndIdleSince`, `TestActivityLeaseWindow`, `TestRenewReadLeaseWindow` |
| FR-010 | All seven specified files have point reads. Use a typed helper over `Bucket.Get` returning the possibly partial value, original found flag and error. `loadIntent`, `loadSession` and the acknowledgement lookup return the tuple. `seat` discards found. Intent creation, `GovernanceScope` and `Agent` preserve their distinct absent-agent errors. `seatPrincipal` preserves its state conflict. Keep scans and request decoding at their own sites. Run the malformed-session characterization in IC-03. | `TestGovernanceScope`, `TestIntentPendingTransitions`, `TestMarkStaleAndAcknowledge`, `TestAvailableAndAgent`, `TestConversationOfIntent`, `TestSeatStatusSessionScope` |
| FR-011 | Start and register already use `serviceStartInstall`; verify repeats its initial journal and pointer/record checks. Share a result-bearing initial check. Keep `release_invalid` for start and verify and `state_conflict` for register. Verify keeps its second journal and pointer reads and deep comparison after the probe, before surfacing a deferred live error. | `TestControllerStartRefusalsHaveNoEffects`, `TestVerifyInstallRejectsAlteredExecutable`, `TestVerifyScopedLiveStatus`, `TestRegisterSuiteRefusals` |
| FR-012 | `loadRelease` and `hasCurrentReleaseEvidence` repeat the capped read, decode and host selection. Preserve pin shape validation before opening a source and raw SHA-256 comparison before any decode. Repair first resolves the physical pointer, then checks the derived release ID and staged bytes. Keep source refusals and repair's boolean result. | `TestSourcePinBeforeFetch`, `TestSourceDirectoryAndManifestCap`, `TestRepairRequiresInstallEvidence` |
| FR-013 | Both tagged lock files have identical wrappers. Share under `unix || windows`; preserve `false, -1` for `Lock`, pass-through for `LockWithin`, read-only shared opens, Unix EINTR retries and Windows unlock/close error joining. | `TestLockContention`, `TestExistingSharedLockOpensReadOnly` |
| FR-014 | Install and CLI each open via `platform.OpenOwnerOnly`, read all bytes and ignore the deferred close error. Replace both wrappers and update their consumers, including journal/history, policy cache and CLI config. The separately verified repair and hosted opens retain their identity checks. | `TestControllerConfigure`, `TestPolicyCacheReadAndWrite`, `TestConfigLocations`, `TestReconfigureEndpointRefusals` |
| FR-015 | `probeServiceStoreLock` and `service.probeLock` both call `storage.LockRoot` then return unlock's error. Move just that operation to storage. Update the install callers in service, verify, remove and rollback paths and service readiness/quiescence. Keep each existing lock-file existence check and busy/unmanaged/ready interpretation. | `TestApplyPreflightBusy`, `TestWaitStoppedQuiescence`, `TestWaitReadyRefusesUncorrelatedEvidence`, `TestControllerStopRefusals` |
| FR-016 | Start and stop handler variables have no setters or other callers. Bind the functions directly in `install.Handlers`. Inspect both keys in the table and retain the replaceable removal and repair bindings and removal approval validation. | `TestControllerStartAndStop` |
| FR-017 | `install/health.go` orders migration rows by unsigned `GenerationBefore`. Use `cmp.Compare` on those operands for the same three-way ordering, including ties. | `TestApplyCaptureSingleChainInGenerationOrder` |
| FR-018 | Share `contract.Canonical` then `releaseDigest` inside install. Preserve the typed apply plan, rollback's map with `install_root` and optional controller, removal approval's freshly marshaled bytes, and replay's original `entry.Plan` raw bytes. Keep the replay's `os.ErrInvalid` mapping and each approval error. | `TestInstallApprovalDigest`, `TestRequestedRollbackRetainsItsWriter`, `TestRemoveStatusResumesScopedRemoval` |
| FR-019 | `readLiveStamp` forwards only the stamp and error from `readLiveStatus`; production has one plan call. Update that call and both test callers in `live_test.go` and `plan_test.go`. Keep status scope/origin and unreadable-result cases. | `TestReadLiveStamp`, `TestLivePlanApprovalBindsController`, `TestLivePlanApprovalAcceptsWriteBeforeApply` |
| FR-020 | `migratereport.go` hashes `givenRoot` with the same hex SHA-256 as `serviceRootNotFound`. Preserve the branch for bare missing paths only and pass the original operand including relative spelling. | `TestControllerMigrateReportRefusals` |
| FR-021 | Restore's corrupt-live fallback repeats the verified open, streamed hash and joined close error in `rollbackFileHash`. Reuse it with the same root and file name, and surface the original live inspection error when the helper fails. | `TestRestoreCorruptLiveDatabase` |
| FR-022 | `rollbackFiles` reads current release before the record. `readInstallPointer` has the same order and skips the record on pointer error. Keep interruption mapping and run both read-failure cases in IC-04. | `TestRollbackReconcilesPublishedPointerOnStrictError` |
| FR-023 | `readJournal`, `walkJournalHistory` and repair evidence each require decoded body ID to match the filename-derived ID and `.valid()`. Share that predicate after decode. Preserve the history damaged-close recovery branch for decode failures, rejection for decoded invalid entries, and repair's skip behavior. | `TestJournalHistoryRejectsUnclassifiedRecord`, `TestJournalCorruptClosedHistoryAllowsStatusAndReplay`, `TestRepairRequiresInstallEvidence` |

### WP verification

For **each WP**, run `test -z "$(gofmt -l .)"`, `go build ./...` and `go vet ./...` on native Linux, macOS and Windows. Run the package sets below with `go test -count=1` on each OS, plus the named pins through the affected entry points. Run `go vet -tags contractclock ./...` and `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` whenever tagged files or their dependency paths are affected. Run the tagged checks for each WP here because they touch those dependency paths. Run the size, linked module and import gates including `TestEmbeddedContractImports`. See [local commands and CI vector parity](quickstart.md).

| WP | Package test arguments (relative to module root) | Vector coverage |
|---|---|---|
| WP1 | `./cmd/agent-bus ./internal/{install,cli,storage/...,membership,messaging,wake}` | 1 and 6 for configuration, migration and retained restart. 4, 4a and 5 for client, index and attach paths. |
| WP2 | `./internal/{contract,install,cli,membership,storage/...,identity,governance,messaging,status,manager,wake}` | 1, 4, 4a and 5 for store, schema and CLI consumers. 6 for install and client shape use. |
| WP3 | `./internal/{membership,api,cli,wake,messaging,governance,manager,status}` | 1, 4, 4a and 5 for session, governance, messages and seats. 6 for live service/store compatibility. |
| WP4 | `./cmd/agent-bus ./internal/{install,platform,cli,service,storage/...,buildgate}` | 6 for install/repair/update. 1, 4, 4a and 5 for shared lock and owner-read paths. |

Use `--logical-time` on candidate slices 1, 4, 4a and 5. Run the historical slice-4 baseline with its own pinned binary and fixture tree and the CI invocation without logical time. Slice 6 uses a regular binary and CI service opt-in. Preserve all configured selections and expectations, including expected skips/exclusions, and require zero new gaps or exclusions. For NFR-002, verify the entire existing CI matrix and native checks on the same final revision, including its `go test ./...` and rehearsals.

### Work package review rules

The implementer and reviewer are always different models. Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the fallback, Claude Opus implements and Claude Sonnet reviews. Record the actual models at dispatch. Verify that the reviewer meets the charter's requirement to review at the author's tier or higher. Park the WP and raise it with the lead if the assigned pairing fails that check. Cap implementation and review at two rounds per WP and bring unresolved findings to the lead.

### Size baseline and estimates

Current lines and limits come from the passing `TestSizeGate` on commit `2423cd491bc83eab276f520a455210e23621db9a`. Positive savings are deletions. The estimates apportion only approved cuts, retaining the existing handler assertion in install and charging the constructor, schema-access, owner-read and lock-probe helpers to their receivers. The last two columns show rounded 103% of estimated size and the projected limit under NFR-003.

| Gate component | Current lines | Est. saving | Est. after | Old cap | Rounded 103% | Projected limit |
|---|---:|---:|---:|---:|---:|---:|
| contract | 1,289 | −8 | 1,297 | 1,300 | 1,336† | 1,300 |
| platform | 1,891 | 1 | 1,890 | 1,910 | 1,947† | 1,910 |
| storage | 3,337 | 9 | 3,328 | 3,350 | 3,428† | 3,350 |
| identity | 958 | 6 | 952 | 1,700 | 981 | 981 |
| governance | 1,271 | 6 | 1,265 | 1,600 | 1,303 | 1,303 |
| membership | 4,825 | 46 | 4,779 | 4,970 | 4,922 | 4,922 |
| messaging | 2,040 | 9 | 2,031 | 3,200 | 2,092 | 2,092 |
| roster | 347 | 0 | 347 | 500 | 357 | 357 |
| manager | 531 | 8 | 523 | 700 | 539 | 539 |
| status | 1,687 | 8 | 1,679 | 1,700 | 1,729† | 1,700 |
| api | 2,071 | 0 | 2,071 | 2,125 | 2,133† | 2,125 |
| cli | 5,732 | 23 | 5,709 | 5,920 | 5,880 | 5,880 |
| install | 8,093 | 97 | 7,996 | 8,240 | 8,236 | 8,236 |
| service | 2,112 | 7 | 2,105 | 2,140 | 2,168† | 2,140 |
| launcher | 785 | 0 | 785 | 2,300 | 809 | 809 |
| wake | 2,197 | 36 | 2,161 | 2,200 | 2,226† | 2,200 |
| **Tracking total** | **39,166** | **248** | **38,918** | — | — | — |

† Rounded 103% meets or exceeds the old cap in seven projected rows, including API with zero planned savings. These rows project retention of the old cap. WP4 uses actual formatted counts. Capture actual after-WP1 and pre-helper margins and rerun the gate on the formatted helpers.

### Measurement procedure

Measure only committed trees. For each checkpoint, record the full commit SHA of the tree measured alongside its `TestSizeGate` output. Use the [quickstart procedure](quickstart.md#3-measure-and-apply-the-ratchet-in-wp4) for the fresh implementation baseline, each WP's entry and delivery, and the receiving-component checkpoints. In WP04, keep separate committed checkpoints for the FR-013 wrappers, the FR-014 reader, the integrated production changes under the old caps, and the final caps. Format the source before committing each checkpoint.

### Gate-lowering rule

Per the [spec amendment](spec.md#2026-12-03-post-plan-review-fold-codex-gpt-62-astra-medium-round-1), keep the existing limits through WP3. In WP4 set each new limit to `min(old limit, round(measured × 1.03))`. A component whose rounded 103% count meets or exceeds the old cap keeps that cap and needs no escalation. Verify each configured cap against the recorded calculation as well as running `TestSizeGate`, which checks whether counts fit.

### Post-plan round-2 folds (Codex gpt-6.2-astra medium, round 2 of 2, 2026-12-03; folded without a further round per the 2-round cap)

- **FR-018 (removal digest pin):** a fixed removal journal cannot replay under fresh temporary roots, because replay checks the exact resume arguments and both stored absolute paths before hashing. Keep a fixed raw-plan/digest pair as the compatibility pin, and for the end-to-end replay render a baseline journal template with the actual test roots and an independently computed expected digest.
- **FR-021 (restore fallback pin):** the current implementation removes stale temporary files and writes the snapshot candidate before inspecting the live database. Assert that restore returns the original inspection error, cleans up the candidate, leaves the live database byte-identical, and performs no backup or publication.
- **FR-003 (snapshot failure pin):** the failing writer accepts both metadata pages and fails on the first data-page write, which returns the writer error directly. Assert `errors.Is(err, writerErr)` together with the metadata and last-sequence values. The metadata-page path formats errors with `%s` in bbolt v1.4.3 and loses sentinel identity.
- **FR-015 (store-lock probe):** add an unlock-failure case to the shared probe's test, so a probe that drops `unlock()`'s error fails. `TestApplyPreflightBusy` covers a different stamp-read path and does not pin this.
