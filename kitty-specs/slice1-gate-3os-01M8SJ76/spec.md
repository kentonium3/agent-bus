## Intent Summary

1. **Prove the frozen Slice-1 contract on three OSes.** At mission base `44e40cfc`, the `vectors` job in `.github/workflows/ci.yml` runs the 325-vector package in `docs/design/slice-1-contracts` only on Ubuntu. Windows and macOS lack CI evidence for CLI setup, `install configure`, attach, local state and retry files. PR #87 exposed two Windows gaps through Slice-4a fixtures copied from Slice-1 attach setup. D51 fixed #21's native wake path with `native_abs_path`. A test fixture also lacked the owner-only ACL.
2. **Discover failures on a draft PR.** WP01 wires all three runners and tolerates failures on macOS and Windows. At Check-in A, the lead scopes WP02 from the discovery run and exclusion audit. Check-in B verifies the final pin on all three OSes. WP03 makes all legs blocking for Check-in C.
3. **Fix gaps and pin genuine exceptions.** Prefer restoring the frozen behavior in the client or harness. Use a justified `os:<goos>` exclusion only where the vector cannot apply on that OS. Pin the exact vector/OS set, even if empty. The final gate reports a named red check that maintainers honor by convention for any product failure or harness gap on any of the three OSes.

# Mission Specification: Slice-1 vector gate on Windows, macOS and Linux

**Mission Branch** `kitty/mission-slice1-gate-3os-01M8SJ76` (target `feat/89-slice1-3os`)

**Created** 2026-12-01 · **Status** Draft

**Input** Agent-bus #89, PR #87 and lead ruling 2026-12-01 19:44Z (decision `01M8SJ7JZ7AMKM2TRBHXTJAYMK`), updated by the 2026-12-01 20:21Z lead ruling.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A Windows operator provisions and attaches (Priority: P1)

1. **Given** a fresh Windows fixture, **When** the operator runs CLI setup, configures the install and attaches, **Then** the applicable vectors verify the frozen results, including local state and retry files where exercised.
2. **Given** a Windows vector that exercises a native wake path or owner-only state, **When** the fixture runs, **Then** it proves the expected path or access behavior on Windows.

### User Story 2 - A macOS operator provisions and attaches (Priority: P1)

1. **Given** a fresh macOS fixture, **When** the operator runs CLI setup, configures the install and attaches, **Then** the applicable vectors verify the frozen results, including local state and retry files where exercised.

### User Story 3 - A maintainer sees a named red check for an OS regression (Priority: P1)

1. **Given** a final gate run with one OS-specific product failure or harness gap, **When** the other two OSes pass, **Then** the gate reports a named red check that maintainers honor by convention and identifies the OS and vector.
2. **Given** the same gate with the fault removed, **When** all applicable vectors pass and the exclusion set matches its pin, **Then** the Slice-1 checks pass on all three OSes.

### Edge Cases

- A failure on one OS leaves the other legs running. A cancelled job, empty report or setup failure before vectors leaves discovery evidence incomplete. The orchestrator reruns the affected jobs.
- An inherited fixture can introduce an exclusion. An `os:<goos>` reason cannot excuse a separate harness gap in the same fixture or vector.
- A vector excluded on one OS still runs wherever it applies. An empty exclusion set still needs a pin.

## Requirements *(mandatory)*

Requirement references use the declared FR, NFR, C and SC IDs. SC IDs are declared under Measurable Outcomes.

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Three-OS discovery | In WP01, wire `vectors` to run independently on all three named runners. Keep Ubuntu blocking, tolerate macOS and Windows failures during discovery and retain each leg’s actual outcome. Use the Slice-4a/5/6 matrix pattern. On each runner, build the candidate from the PR and the format-2 secondary binary from `FORMAT2_PIN`. Preserve `all-ci` selection and `--require-zero-gaps` so discovery records gaps. | High | Open | [build] | no |
| FR-002 | Resolve discovery findings | At Check-in A, reconcile results on all three OSes, including proof that each built and invoked the format-2 secondary. The lead rules KEEP or RUN NATIVELY on every existing exclusion and sets a disposition for every failure or gap by OS and vector ID. WP02 applies the rulings and fixes each finding or records a lead-approved OS exclusion under FR-003. At Check-in B, verify all three OSes pass with the final pin. | High | Open | [build] | no |
| FR-003 | Declare and pin exclusions | For a vector that genuinely cannot apply on an OS, declare the exclusion with its reason. Use the Slice-4a model for `wake-cli-interrupted` and `wake-prefs-cli-unsafe` on Windows. Check `run.PendingReasons` for `os:<goos>` across `all-ci` vectors and their fixture chains, and pin the exact active vector/OS set as `wantExclusions` does in `internal/contracttest/gates/active_ids_test.go`. The guard must reject an unpinned exclusion. | High | Open | [ratchet] | no |
| FR-004 | Blocking final gate | In WP03, remove job-level tolerance so any failed Slice-1 leg reports a named red check that maintainers honor by convention. At Check-in C, seed one product failure and one non-OS harness gap in separate runs across Windows and macOS, with each OS red once and both siblings green in each run. Then verify a clean run on all three OSes. Branch protection is out of scope. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status | Delivery | No-op passable? |
|----|-------|-------------|----------|----------|--------|----------|-----------------|
| NFR-001 | Gate quality | Final PR CI reports zero harness gaps and zero product failures on each OS. Each OS report shows totals and lists any failures, gaps or declared exclusions by vector ID. | Quality | High | Open | [folded] | no |
| NFR-002 | Size gates | Every component stays within its production line budget in `internal/buildgate/gates_test.go`. Record estimates for affected components after plan review. | Maintainability | High | Open | [ratchet] | yes — check the actual fix diff against the budgets |

### Constraints

| ID | Title | Constraint | Category | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|----------|--------|----------|-----------------|
| C-001 | Frozen expectations | Preserve vector expectations and format. Any frozen contract change requires a lead ruling, the next free freeze row after D52 in `docs/design/slice-1-contracts/freeze.md`, and regenerated pins. Never weaken a vector to make it pass. No format bump. | Contract | High | Open | [ratchet] | yes — review each contract diff and rerun the freeze guards |
| C-002 | Mission boundaries | Windows and macOS server behavior is in scope only where a Slice-1 vector exercises it. Out of scope are Slice-4b seats and terminal launch, new client features, macOS/Windows packaging and install-update (Slice 6c), and changes to the other slice packages' gates. | Scope | High | Open | [ratchet] | yes — review the actual fix diff against these boundaries |
| C-003 | Review roles | Codex implements and Codex Astra reviews each WP. Use one Sonnet final judgment under Kent's 2026-12-01 conserve-Claude ruling through the Dec 3 reset. | Process | High | Open | [ratchet] | no — verify the WP review records and final judgment |

## Success Criteria *(mandatory)*

FR-002, FR-004 and SC-001 through SC-003 are lead-check-in acceptance criteria recorded at mission accept. The final mission PR’s CI is the last gate. [Evidence model](plan.md#evidence-model)

### Measurable Outcomes

- **SC-001**: At Check-in A, maintainers receive complete discovery results for all three OSes. Each leg proves the format-2 secondary was built and invoked and reconciles all selected vector IDs, including the classified outcome of `st-migrate-format-2`. Every failure or gap is traceable to its OS and contract case before the lead settles WP02 scope. — [build] · no-op passable: no
- **SC-002**: At Check-in B on Linux, macOS and Windows, every `all-ci` frozen case per OS is accounted for, with zero harness gaps and zero product failures. Every excluded case has a documented OS-specific reason and appears in the exact approved exception set. — [build] · no-op passable: no
- **SC-003**: At Check-in C, separate seeds for a product failure and a non-OS harness gap turn the Windows and macOS checks red once each, with both siblings green in each run. All three pass after seed removal. — [build] · no-op passable: no
