# Work Packages: slice1-gate-3os-01M8SJ76

**Inputs** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md)

## Work Package WP01: Three-OS discovery and baseline pin

**Prompt**: [tasks/WP01-discovery-and-baseline-pin.md](tasks/WP01-discovery-and-baseline-pin.md) · **Depends on**: —

Wire the three native legs, capture raw step outcomes and pin the 13 active exclusions.

**Subtasks**:

T001 Wire the Slice-1 discovery matrix and native binary builds (WP01)
T002 Expose per-OS gate outcomes, timings and vector evidence (WP01)
T003 Pin the exact active exclusions and reject drift (WP01)
T004 Collect local review evidence (WP01)

## Work Package WP02: Dispositions and native parity

**Prompt**: [tasks/WP02-dispositions-and-native-parity.md](tasks/WP02-dispositions-and-native-parity.md) · **Depends on**: WP01 and Check-in A

Apply the appended lead rulings, fix the confirmed gaps and update the exact pin.

**Subtasks**:

T005 Apply the exclusion audit and implement exact-ID selection if the ruling requires it (WP02)
T006 Fix or apply a lead-approved exclusion for each discovery failure or gap (WP02)
T008 Update the exact active exclusion pin (WP02)
T007 Collect local review evidence after the pin update (WP02)

## Work Package WP03: Blocking gate

**Prompt**: [tasks/WP03-blocking-gate-and-ci-proof.md](tasks/WP03-blocking-gate-and-ci-proof.md) · **Depends on**: WP02

Remove job tolerance, test classification and exit status, and document coverage.

**Subtasks**:

T009 Make all three Slice-1 legs blocking (WP03)
T012 Test classification and exit statuses (WP03)
T013 Document OS coverage (WP03)

The prompts carry file ownership and out-of-map edits. Astra approves each WP using the local checks in the [evidence model](plan.md#evidence-model). The lead’s hosted acceptance findings are recorded at mission accept.

## Subtask index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Wire the Slice-1 discovery matrix and native binary builds | WP01 | [P] |
| T002 | Expose per-OS gate outcomes, timings and vector evidence | WP01 | |
| T003 | Pin the exact active exclusions and reject drift | WP01 | [P] |
| T004 | Collect local review evidence | WP01 | |
| T005 | Apply the exclusion audit and implement exact-ID selection if the ruling requires it | WP02 | |
| T006 | Fix or apply a lead-approved exclusion for each discovery failure or gap | WP02 | |
| T008 | Update the exact active exclusion pin | WP02 | |
| T007 | Collect local review evidence after the pin update | WP02 | |
| T009 | Make all three Slice-1 legs blocking | WP03 | |
| T012 | Test classification and exit statuses | WP03 | |
| T013 | Document OS coverage | WP03 | |

## Requirement coverage

| Requirement | Code or local checks | Mission evidence |
|---|---|---|
| FR-001 | WP01 T001–T002 | Check-in A shows both native builds and raw gate outcomes. |
| FR-002 | WP01 T002, WP02 T005–T006 and T008 | Lead acceptance at A and B covers complete discovery, dispositions, fixes and three green legs with the final pin. |
| FR-003 | WP01 T003, WP02 T005 and T008 | A records audit rulings and B verifies the final pin. |
| FR-004 | WP03 T009 and T012 | Lead acceptance at C covers both seeded red checks and the clean run. |
| NFR-001 | WP01 T002, WP02 T006 and T008, WP03 T009 and T013 | B, C and final PR CI reconcile IDs with zero failures and gaps on clean runs. |
| NFR-002 | Per-WP size checks | Plan estimates and actual component counts. |
| C-001 | Per-WP freeze controls and strict pin | C’s seeds preserve frozen expectations. |
| C-002 | WP01 T001, WP02 T006, WP03 T009 | Scope stays within Slice-1. |
| C-003 | Astra review of each WP | Full-diff Astra review and one Sonnet final judgment. |
| SC-001 | WP01 T002 | Lead acceptance at A covers reconciled results and format-2 invocation on all three OSes. |
| SC-002 | WP02 T005–T006 and T008 | Lead acceptance at B covers all selected IDs and the exact approved exceptions. Final PR CI verifies the consolidated result. |
| SC-003 | WP03 T009 and T012 | Lead acceptance at C covers a product failure and harness gap across Windows and macOS, with green siblings and a clean three-OS run. |
