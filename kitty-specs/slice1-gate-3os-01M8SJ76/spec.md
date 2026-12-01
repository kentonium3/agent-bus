## Intent Summary

1. **Prove the frozen Slice-1 contract on three OSes.** At mission base `44e40cfc`, the `vectors` job in `.github/workflows/ci.yml` runs the 325-vector package in `docs/design/slice-1-contracts` only on Ubuntu. Windows and macOS lack CI evidence for CLI setup, `install configure`, attach, local state and retry files. PR #87 exposed two Windows gaps through Slice-4a fixtures copied from Slice-1 attach setup. D51 fixed #21's native wake path with `native_abs_path`. A test fixture also lacked the owner-only ACL.
2. **Discover failures on a draft PR.** WP01 wires Slice-1 on `ubuntu-latest`, `macos-latest` and `windows-latest`, with `continue-on-error` on macOS and Windows. After WP01 approval, the lead opens the draft PR for discovery CI. At the check-in, the lead scopes WP02 from those results and the exclusion audit. WP03 makes all three legs blocking.
3. **Fix gaps and pin genuine exceptions.** Prefer restoring the frozen behavior in the client or harness. Use a justified `os:<goos>` exclusion only where the vector cannot apply on that OS. Pin the exact vector/OS set, even if empty. The final gate reports a named red check that maintainers honor by convention for any product failure or harness gap on any of the three OSes.

# Mission Specification: Slice-1 vector gate on Windows, macOS and Linux

**Mission Branch** `kitty/mission-slice1-gate-3os-01M8SJ76` (target `feat/89-slice1-3os`)

**Created** 2026-12-01 · **Status** Draft

**Input** Agent-bus #89, PR #87 and lead ruling 2026-12-01 19:44Z (decision `01M8SJ7JZ7AMKM2TRBHXTJAYMK`).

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

- A failure on one OS still leaves results available from the other two. A cancelled job, empty report or setup failure before vectors leaves discovery evidence incomplete. The orchestrator reruns the affected jobs. A WP01 wiring defect requires a review-cycle rejection, fix and re-approval before discovery is repeated. The lead may record a waiver allowing WP02 to start with incomplete evidence.
- An inherited fixture can introduce an exclusion. An `os:<goos>` reason cannot excuse a separate harness gap in the same fixture or vector.
- A vector excluded on one OS still runs wherever it applies. An empty exclusion set still needs a pin.

## Requirements *(mandatory)*

Requirement references use the declared FR, NFR, C and SC IDs. SC IDs are declared under Measurable Outcomes.

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Three-OS discovery | In WP01, wire `vectors` to run independently on all three named runners. Keep Ubuntu blocking, tolerate macOS and Windows failures during discovery and retain each leg’s actual outcome. Use the Slice-4a/5/6 matrix pattern. On each runner, build the candidate from the PR and the format-2 secondary binary from `FORMAT2_PIN`. Preserve `all-ci` selection and `--require-zero-gaps` so discovery records gaps. | High | Open | [build] | no |
| FR-002 | Resolve discovery findings | At the lead check-in after WP01 approval, record complete draft PR discovery results for all three OSes, including zero findings and proof on each OS that the format-2 secondary was built and invoked. A reconciled migration failure with invocation proved is a finding. Rule KEEP or RUN NATIVELY on each existing exclusion. WP02 applies those rulings and fixes or obtains a lead-approved exclusion for each failure or gap by OS and vector ID. Prove fixes with native reruns on the affected OS and record clean rerun evidence on Ubuntu, macOS and Windows against the exact WP02 candidate SHA before approving that candidate. Every retained or new exclusion must satisfy FR-003. | High | Open | [build] | no |
| FR-003 | Declare and pin exclusions | For a vector that genuinely cannot apply on an OS, declare the exclusion with its reason. Use the Slice-4a model for `wake-cli-interrupted` and `wake-prefs-cli-unsafe` on Windows. Check `run.PendingReasons` for `os:<goos>` across `all-ci` vectors and their fixture chains, and pin the exact active vector/OS set as `wantExclusions` does in `internal/contracttest/gates/active_ids_test.go`. The guard must reject an unpinned exclusion. | High | Open | [ratchet] | no |
| FR-004 | Blocking final gate | In WP03, remove `continue-on-error` so the Slice-1 job fails red on any of the three runners. Branch protection is out of scope: main has none (checked 2026-12-01), so "blocking" means a named red check that maintainers honor by convention. Account for every `all-ci` vector per OS as passed or explicitly excluded. Use separate seeded CI runs on the draft discovery PR to verify that a single product failure and a single non-OS harness gap each turn one named check red while its two siblings stay green. Verify all three checks pass after removing each seed. | High | Open | [build] | no |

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

### Measurable Outcomes

- **SC-001**: At the lead check-in after WP01 approval, maintainers receive complete discovery results for all three OSes. Each leg proves the format-2 secondary was built and invoked and reconciles all selected vector IDs, including the classified outcome of `st-migrate-format-2`. Every failure or gap is traceable to its OS and contract case before the lead settles WP02 scope. — [build] · no-op passable: no
- **SC-002**: On Linux, macOS and Windows, every `all-ci` frozen case per OS is accounted for, with zero harness gaps and zero product failures. Every excluded case has a documented OS-specific reason and appears in the exact approved exception set. — [build] · no-op passable: no
- **SC-003**: A single contract failure or a single missing test capability on any one OS produces a named red check that maintainers honor by convention. The other two checks stay green, and all three pass after the fault is removed. — [build] · no-op passable: no
