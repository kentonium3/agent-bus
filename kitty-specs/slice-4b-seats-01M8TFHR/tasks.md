# Work Packages: slice-4b-seats-01M8TFHR

**Inputs** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md)

## Work Package WP01: Contract cut and feasibility

**Prompt**: [tasks/WP01-contract-cut-and-feasibility.md](tasks/WP01-contract-cut-and-feasibility.md) · **Depends on**: —

Freeze the launch interfaces, prepare the vector cut and doubles, and hand off native tmux and size evidence.

**Subtasks**:

T001 Inventory the parked schemas and reconcile live bases (WP01)
T002 Freeze seat, stop, launch and persistence interfaces (WP01)
T003 Prepare the exact vector cut and acceptance cases (WP01)
T004 Add launch-only harness actions and provider doubles (WP01)
T005 Record native tmux feasibility and the version floor (WP01)
T006 Check component estimates and deliver the contract handoff (WP01)

## Work Package WP02: Membership and API

**Prompt**: [tasks/WP02-membership-and-api.md](tasks/WP02-membership-and-api.md) · **Depends on**: WP01

Implement seat state, transactional reservations and receipts, authorized operations, launch binding, stop and recovery.

**Subtasks**:

T007 Wire authorized seat operations and pure status (WP02)
T008 Reserve starts and preserve keyed replay transactionally (WP02)
T009 Apply holds, stop and recovery evidence against the pinned launch (WP02)
T010 Bind launches and gate settlement on current readiness (WP02)
T011 Prove strict format-3 compatibility (WP02)
T012 Collect local transaction and API evidence (WP02)

## Work Package WP03: Launcher and install

**Prompt**: [tasks/WP03-launcher-and-install.md](tasks/WP03-launcher-and-install.md) · **Depends on**: WP01

Implement native tmux and launch preflight, then wire the operator CLI, journal and keyed receipt resolution.

**Subtasks**:

T013 Implement native tmux launch-child modes and process observation (WP03)
T014 Configure prerequisites and isolate provider authority (WP03)
T015 Implement operator selection and the public seat CLI (WP03)
T016 Persist the attempt and fence dispatch across retry and crash (WP03)
T017 Resolve the original receipt and reconcile pinned stop and status (WP03)
T018 Collect CLI, launcher and native review evidence (WP03)

## Work Package WP04: Wake integration

**Prompt**: [tasks/WP04-wake-integration.md](tasks/WP04-wake-integration.md) · **Depends on**: WP02, WP03

Integrate launch-bound attach and nonce confirmation, then enforce holds at wake emission and assignment.

**Subtasks**:

T019 Connect launch-bound attach through the local wake configuration (WP04)
T020 Require a fresh positive nonce for the bound launch (WP04)
T021 Check the current hold before emitting a wake hint (WP04)
T022 Recheck seat eligibility inside assignment (WP04)
T023 Run integrated wake and hold evidence (WP04)

## Work Package WP05: Acceptance and freeze

**Prompt**: [tasks/WP05-acceptance-and-freeze.md](tasks/WP05-acceptance-and-freeze.md) · **Depends on**: WP04

Make strict validation, freeze pins, format-3 rehearsal and native hosted checks enforce the integrated slice.

**Subtasks**:

T024 Switch the repository to strict validation and pin exact ID sets (WP05)
T025 Append freeze rows and regenerate deterministic contract pins (WP05)
T026 Rehearse cross-build format-3 reopen and preserve restore coverage (WP05)
T027 Wire independently blocking native Linux and macOS checks (WP05)
T028 Apply approved size limits and collect full local acceptance (WP05)
T029 Hand off the final PR gate and attended acceptance (WP05)

The prompts carry file ownership and out-of-map edits. Codex Astra at medium effort and local evidence govern WP approval under the [evidence model](plan.md#native-terminal-and-evidence-model). WP02 and WP03 can run in parallel after WP01. Hosted CI on the actual candidate head is the final PR gate.

## Subtask index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Inventory the parked schemas and reconcile live bases | WP01 | [P] |
| T002 | Freeze seat, stop, launch and persistence interfaces | WP01 | |
| T003 | Prepare the exact vector cut and acceptance cases | WP01 | |
| T004 | Add launch-only harness actions and provider doubles | WP01 | |
| T005 | Record native tmux feasibility and the version floor | WP01 | [P] |
| T006 | Check component estimates and deliver the contract handoff | WP01 | |
| T007 | Wire authorized seat operations and pure status | WP02 | |
| T008 | Reserve starts and preserve keyed replay transactionally | WP02 | |
| T009 | Apply holds, stop and recovery evidence against the pinned launch | WP02 | |
| T010 | Bind launches and gate settlement on current readiness | WP02 | |
| T011 | Prove strict format-3 compatibility | WP02 | |
| T012 | Collect local transaction and API evidence | WP02 | |
| T013 | Implement native tmux launch-child modes and process observation | WP03 | |
| T014 | Configure prerequisites and isolate provider authority | WP03 | |
| T015 | Implement operator selection and the public seat CLI | WP03 | |
| T016 | Persist the attempt and fence dispatch across retry and crash | WP03 | |
| T017 | Resolve the original receipt and reconcile pinned stop and status | WP03 | |
| T018 | Collect CLI, launcher and native review evidence | WP03 | |
| T019 | Connect launch-bound attach through the local wake configuration | WP04 | |
| T020 | Require a fresh positive nonce for the bound launch | WP04 | |
| T021 | Check the current hold before emitting a wake hint | WP04 | |
| T022 | Recheck seat eligibility inside assignment | WP04 | |
| T023 | Run integrated wake and hold evidence | WP04 | |
| T024 | Switch the repository to strict validation and pin exact ID sets | WP05 | |
| T025 | Append freeze rows and regenerate deterministic contract pins | WP05 | |
| T026 | Rehearse cross-build format-3 reopen and preserve restore coverage | WP05 | |
| T027 | Wire independently blocking native Linux and macOS checks | WP05 | |
| T028 | Apply approved size limits and collect full local acceptance | WP05 | |
| T029 | Hand off the final PR gate and attended acceptance | WP05 | |

## Requirement coverage

| Requirement | Code or local checks | Mission evidence |
|---|---|---|
| FR-001 | T002, T007, T015 | Keyed configure and removal cases cover vacancy, workspace approval and occupied refusal. |
| FR-002 | T007, T009, T015, T020–T022 | Fresh and replayed holds preserve the expected epochs. Join, recovery, hinting and assignment honor the hold. |
| FR-003 | T002–T004, T009, T017, T026 | Matching and stale evidence, post-dispatch absence and live recovery reconcile across reopen. |
| FR-004 | T002, T007, T015, T017 | Scope and pure-read tests cover HTTP status and recorder tests cover operator CLI reconciliation. |
| FR-005 | T002–T004, T008, T015–T017, T027 | Both native legs run reservation, liveness/readiness, capacity and deadline vectors. |
| FR-006 | T002–T004, T008–T009, T016–T017, T026, T028 | Lost reply and both release paths preserve at-most-once dispatch and historical refusal through replacement and reopen. |
| FR-007 | T003, T008, T010, T016, T020, T028 | At-capacity resume reuses the saved conversation and title, with invalid continuity refused. |
| FR-008 | T002–T003, T007, T015, T027 | Both native vector runs show selected-seat-only dispatch and zero reservations on invalid input. |
| FR-009 | T002–T004, T009, T017, T027 | Native vectors verify scoped stop, incomplete evidence and late stop against replacement. |
| FR-010 | T001–T004, T010, T014–T015, T019–T020, T027 | Fresh proof and nonce, revived-session invalidation, and live 4a regression evidence. |
| FR-011 | T004, T010, T021–T023, T028 | Deterministic hold races count zero hints and assignments, then eligible delivery after release. |
| FR-012 | T004–T005, T013–T014, T016–T018, T027 | Both native smoke runs check exact private target, isolation, tri-state probe and stop. |
| FR-013 | T002, T005, T013–T014, T027 | Tested tmux floor and typed preflight results cover baseline and optional switch. |
| FR-014 | T001–T004, T024, T027 | Strict validation and reconciliation of 34 original IDs plus exact additional acceptance IDs on both hosts. |
| FR-015 | T001–T003, T024–T025 | D54 onward trace approvals, pinned artifacts and negative drift checks. |
| FR-016 | T002, T008, T011, T025–T026 | Candidate strictly reopens the integration-base store and its own writes, including absence semantics for any added fields. |
| NFR-001 | T006, T011, T018, T023, T028 | Measured base and component deltas plus size, import and link gates under lead-approved limits. |
| NFR-002 | T005, T018, T024, T027–T029 | Final-head Linux/macOS checks require native tmux smoke, exact vector results and existing regression checks. |
| NFR-003 | T029 | After merge and with Kent’s go, both attended runs record Claude start, verified wake and stop. A consent-free claim needs separate evidence. |
| C-001 | T002, T004, T009, T016–T017, T026 | Crash and stale evidence tests prove absence or time alone cannot release a launch. |
| C-002 | T003, T005, T013–T014, T027, T029 | Invoking-user baseline passes independently of optional switch coverage. |
| C-003 | T005, T013, T027 | Terminal launch covers Linux/macOS. #65 B3 remains a follow-up and existing Windows regressions still run. |
| C-004 | T001, T003, T024–T025 | The seven handover IDs stay indexed and inactive. Hosted seats, Codex, controller settings and review routing stay in 4c. |
| C-005 | T006, T011, T018, T023, T028–T029 | Post-plan and complete-diff Codex checkpoints, Astra medium review and local evidence per WP, plus one Sonnet final judgment. |
| SC-001 | T003–T004, T010, T016–T017, T019–T020, T027–T029 | One conversation and one start after fresh confirmed wake per host. Joined without confirmation yields zero successes. |
| SC-002 | T009, T017, T021–T022, T027–T029 | Zero hints or assignments in the hold race, pending wake after release and one confirmed stop leaving the seat reusable. |
| SC-003 | T003, T008, T010, T016, T020, T027–T028 | Saved conversation resumes under the same title with zero new conversations. |
| SC-004 | T003, T007, T015, T027–T028 | Two choices appear, only the selected seat starts, and invalid input starts none. |
| SC-005 | T003–T004, T008–T009, T016–T017, T026–T028 | Lost reply and replay spawn no duplicate. Absence alone frees no seat. Confirmed recovery restores or releases the reserved launch. |
