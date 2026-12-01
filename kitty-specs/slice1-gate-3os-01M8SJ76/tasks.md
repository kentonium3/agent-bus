# Work Packages: slice1-gate-3os-01M8SJ76

**Inputs**: [spec.md](spec.md), [plan.md](plan.md) (including the post-plan review folds), [research.md](research.md).

---

## Work Package WP01: Three-OS discovery and baseline exclusion pin

**Dependencies**: None
**Requirement Refs**: FR-001, FR-003, NFR-001, C-001, C-002, C-003
**Plan Concerns**: IC-01, IC-02
**Owned Files**: .github/workflows/ci.yml, internal/buildgate/vectorgate/slice1_exclusions_test.go
**Subtasks**: T001, T002, T003, T004
**Prompt**: `tasks/WP01-discovery-and-baseline-pin.md`

**Summary**: P1. Expand discovery to all three runners and preserve the 13 active baseline exclusions.
**Independent Test**: Review the matrix and summary wiring, and demonstrate that the exact-pair guard accepts the baseline and rejects an unpinned pair.
**Implementation Sketch**: Wire both native builds and the managed gate, add outcome and timing evidence, pin the baseline, then hand off the approved lane for SC-001.
**Parallel Opportunities**: The workflow and guard can be developed independently. The work packages execute in sequence.
**Risks**: Tolerated failures, incomplete logs and inherited or mixed pending reasons can obscure the actual result.

T001 Wire the Slice-1 discovery matrix and native binary builds (WP01)
T002 Expose per-OS gate outcomes, timings and vector evidence (WP01)
T003 Pin the exact active Slice-1 OS exclusions and prove the guard rejects drift (WP01)
T004 Hand off the approved lane for the discovery run and lead check-in (WP01)

---

## Work Package WP02: Discovery dispositions and native parity

**Dependencies**: WP01
**Requirement Refs**: FR-002, FR-003, NFR-002, C-001, C-002, C-003
**Plan Concerns**: IC-02, IC-03
**Owned Files**: internal/contracttest/run/**, internal/platform/**, internal/install/**, internal/cli/**, internal/wake/**
**Subtasks**: T005, T006, T007, T008
**Prompt**: `tasks/WP02-dispositions-and-native-parity.md`

**Summary**: P1. Resolve the lead-scoped discovery findings and apply the exclusion audit.
**Independent Test**: Verify both native managed reruns and the exact approved pin against the lead's disposition record.
**Implementation Sketch**: After the SC-001 check-in and orchestrator prompt update, apply the audit, resolve each failure or gap, rerun both OSes and update the pin.
**Parallel Opportunities**: Sequential package. Shared harness changes can affect both OSes.
**Risks**: Premature fixes based on static predictions, weakening a frozen expectation, and exclusions that conceal harness gaps.

T005 Apply the exclusion-audit dispositions (WP02)
T006 Fix or obtain a lead-approved exclusion for each discovery failure or gap by OS (WP02)
T007 Re-run the native managed gate on Windows and macOS (WP02)
T008 Update the exact active exclusion pin (WP02)

---

## Work Package WP03: Blocking gate and native CI proof

**Dependencies**: WP02
**Requirement Refs**: FR-004, NFR-001, NFR-002, C-001, C-002, C-003
**Plan Concerns**: IC-01, IC-02
**Owned Files**: docs/design/slice-1-contracts/README.md, internal/buildgate/vectorgate/slice1_seed_test.go
**Subtasks**: T009, T010, T011, T012, T013
**Prompt**: `tasks/WP03-blocking-gate-and-ci-proof.md`

**Summary**: P1. Make every Slice-1 leg blocking and prove both failure classes in CI.
**Independent Test**: On the draft PR, verify one named red leg and two green siblings for each seed and all three checks green after each removal. Verify the clean final PR accounts for every selected vector on each OS.
**Implementation Sketch**: Remove tolerated legs, run the seeded product failure and recovery, run the seeded harness gap and recovery, then document coverage and hand off final PR evidence.
**Parallel Opportunities**: Sequential proofs. Remove and verify recovery from the first seed before starting the second.
**Risks**: A seed can invalidate the run at setup, affect a sibling leg or leak into the final diff.

T009 Make all three Slice-1 legs blocking (WP03)
T010 Prove one product failure blocks one OS check and verify clean recovery (WP03)
T011 Prove one non-OS harness gap blocks one OS check and verify clean recovery (WP03)
T012 Verify classification and exit statuses with the seed test helper (WP03)
T013 Document OS coverage and hand off the final three-OS evidence (WP03)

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
| T007 | Re-run the native managed gate on Windows and macOS | WP02 | |
| T008 | Update the exact active exclusion pin | WP02 | |
| T009 | Make all three Slice-1 legs blocking | WP03 | |
| T010 | Prove one product failure blocks one OS check and verify clean recovery | WP03 | |
| T011 | Prove one non-OS harness gap blocks one OS check and verify clean recovery | WP03 | |
| T012 | Verify classification and exit statuses with the seed test helper | WP03 | |
| T013 | Document OS coverage and hand off the final three-OS evidence | WP03 | |
