# Work Packages: slice1-gate-3os-01M8SJ76

**Inputs**: [spec.md](spec.md), [plan.md](plan.md) (including the post-plan review folds), [research.md](research.md).

---

## Work Package WP01: Three-OS discovery and baseline exclusion pin

**Dependencies**: None
**Requirement Refs**: FR-001, FR-002, FR-003, NFR-001, C-001, C-002, C-003, SC-001
**Plan Concerns**: IC-01, IC-02
**Owned Files**: .github/workflows/ci.yml, internal/buildgate/vectorgate/slice1_exclusions_test.go
**Subtasks**: T001, T002, T003, T004
**Prompt**: `tasks/WP01-discovery-and-baseline-pin.md`

**Summary**: P1. Expand discovery to all three runners and preserve the 13 active baseline exclusions.
**Independent Test**: Review the matrix and summary wiring, and demonstrate that the exact-pair guard accepts the baseline and rejects an unpinned pair.
**Implementation Sketch**: Wire both native builds and the managed gate, add outcome and timing evidence, pin the baseline, then hand off the approved lane SHA for the hygiene-checked discovery publication and SC-001 lead check-in. Rerun affected jobs for incomplete evidence and reopen WP01 through review-cycle rejection and re-approval for wiring defects.
**Parallel Opportunities**: The workflow and guard can be developed independently. The work packages execute in sequence.
**Risks**: Tolerated failures, incomplete logs and inherited or mixed pending reasons can obscure the actual result.

T001 Wire the Slice-1 discovery matrix and native binary builds (WP01)
T002 Expose per-OS gate outcomes, timings and vector evidence (WP01)
T003 Pin the exact active Slice-1 OS exclusions and prove the guard rejects drift (WP01)
T004 Hand off the approved lane for the discovery run and lead check-in (WP01)

---

## Work Package WP02: OS client and harness gaps (all three OSes; Windows and macOS focus)

**Dependencies**: WP01
**Requirement Refs**: FR-002, FR-003, NFR-001, NFR-002, C-001, C-002, C-003, SC-002
**Plan Concerns**: IC-02, IC-03
**Owned Files**: internal/contracttest/run/**, internal/platform/**, internal/install/**, internal/cli/**, internal/wake/**
**Recorded out-of-map edits**: WP01’s `internal/buildgate/vectorgate/slice1_exclusions_test.go` after notifying the lead. Slice-1 vector or fixture JSON requires a lead ruling and freeze row, plus regenerated pins and passing freeze guards.
**Subtasks**: T005, T006, T008, T007
**Prompt**: `tasks/WP02-dispositions-and-native-parity.md`

**Summary**: P1. Resolve the lead-scoped discovery findings on Ubuntu, macOS and Windows and apply the exclusion audit.
**Independent Test**: Verify all three native managed reruns and the exact approved pin against the lead's disposition record.
**Implementation Sketch**: After the lead check-in with complete discovery evidence or a recorded lead waiver, apply the audit, resolve findings and update the final pin. If a ruling needs exact-ID selection, T005 defines the versioned contract and adds a failing black-box test before implementing it. The orchestrator merges and publishes the candidate on discovery before approval. Astra approves only the candidate SHA with matching passing evidence from all three OSes and requires a fresh run if the candidate changes.
**Parallel Opportunities**: Sequential package. Shared harness changes can affect all three OSes.
**Risks**: Premature fixes based on static predictions, weakening a frozen expectation, and exclusions that conceal harness gaps.

T005 Apply the exclusion-audit dispositions (WP02)
T006 Fix or obtain a lead-approved exclusion for each discovery failure or gap by OS (WP02)
T008 Update the exact active exclusion pin (WP02)
T007 Re-run the native managed gate on Ubuntu, macOS and Windows (WP02)

---

## Work Package WP03: Blocking gate and native CI proof

**Dependencies**: WP02
**Requirement Refs**: FR-004, NFR-001, NFR-002, C-001, C-002, C-003, SC-002, SC-003
**Plan Concerns**: IC-01, IC-02
**Owned Files**: docs/design/slice-1-contracts/README.md, internal/buildgate/vectorgate/slice1_seed_test.go
**Recorded out-of-map edit**: WP01’s `.github/workflows/ci.yml` to remove Slice-1 tolerance after notifying the lead.
**Subtasks**: T009, T010, T011, T012, T013
**Prompt**: `tasks/WP03-blocking-gate-and-ci-proof.md`

**Summary**: P1. Make every Slice-1 leg blocking and prove both failure classes in CI.
**Independent Test**: On the draft PR, verify one named red leg and two green siblings for each seed and all three checks green after each removal. Use the workflow as WP03 leaves it on `discovery/89-slice1-3os` for both proofs and recoveries.
**Implementation Sketch**: Remove tolerated legs, run the seeded product failure and recovery, run the seeded harness gap and recovery, then document coverage and hand off the discovery proof. The lead checks final PR CI after consolidation and review fixes.
**Parallel Opportunities**: Sequential proofs. Remove and verify recovery from the first seed before starting the second.
**Risks**: A seed can invalidate the run at setup, affect a sibling leg or leak into the final diff.

T009 Make all three Slice-1 legs blocking (WP03)
T010 Prove one product failure blocks one OS check and verify clean recovery (WP03)
T011 Prove one non-OS harness gap blocks one OS check and verify clean recovery (WP03)
T012 Verify classification and exit statuses with the seed test helper (WP03)
T013 Document OS coverage and hand off the discovery proof (WP03)

---

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Wire the Slice-1 discovery matrix and native binary builds | WP01 | [P] |
| T002 | Expose per-OS gate outcomes, timings and vector evidence | WP01 | |
| T003 | Pin the exact active Slice-1 OS exclusions and prove the guard rejects drift | WP01 | [P] |
| T004 | Hand off the approved lane for the discovery run and lead check-in | WP01 | |
| T005 | Apply the exclusion-audit dispositions | WP02 | |
| T006 | Fix or obtain a lead-approved exclusion for each discovery failure or gap by OS | WP02 | |
| T008 | Update the exact active exclusion pin | WP02 | |
| T007 | Re-run the native managed gate on Ubuntu, macOS and Windows | WP02 | |
| T009 | Make all three Slice-1 legs blocking | WP03 | |
| T010 | Prove one product failure blocks one OS check and verify clean recovery | WP03 | |
| T011 | Prove one non-OS harness gap blocks one OS check and verify clean recovery | WP03 | |
| T012 | Verify classification and exit statuses with the seed test helper | WP03 | |
| T013 | Document OS coverage and hand off the discovery proof | WP03 | |

## Requirement coverage

| Requirement | WP and subtask | Evidence |
|---|---|---|
| FR-001 | WP01 T001–T002 | Both binaries built natively on all three OSes, with raw managed gate outcomes. |
| FR-002 | WP01 T004, WP02 T005–T008 | WP01 delivers the discovery record and lead rulings. WP02 resolves and verifies the findings. |
| FR-003 | WP01 T003–T004, WP02 T005 and T008 | Exact baseline, audit rulings, and the final exclusion pin. |
| FR-004 | WP03 T009–T013 | Blocking workflow, both hosted red checks and both recoveries. |
| NFR-001 | WP01 T002, WP02 T007, WP03 T013 | Per-ID evidence and the handoff for the lead's final PR check after consolidation. |
| NFR-002 | WP02 T006, WP03 T013 and per-WP gates | Plan estimates and actual-diff size checks. |
| C-001 | WP01 T003, WP02 T005–T006 and T008, WP03 T010–T012 | Freeze rules, strict pin, and reversible seeds outside the frozen package. |
| C-002 | WP01 T001, WP02 T006, WP03 T009–T011 | Slice-1 scope for workflow, findings and proof. |
| C-003 | WP01 T004, WP02 T008 handoff and WP review, WP03 T013 | Sol implements, Astra reviews, and the orchestrator coordinates the single Sonnet judgment. |
| SC-001 | WP01 T002 and T004, at the lead check-in | Complete three-OS discovery record after WP01 approval. |
| SC-002 | WP02 T005, T008 and T007, WP03 T013 | Final pin and clean native reconciliation on all three OSes. WP03 T013 supplies the handoff for the lead to repeat the check on the final PR. |
| SC-003 | WP03 T009–T012 | Each seed turns one named check red and each recovery restores all three. |
