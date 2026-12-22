# Work Packages: Refuse a cancelled join's credential at seat launch (launch-cancelled-credential-01MAF71H)

**Inputs**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/launch-join-refusal.md`, `quickstart.md`
**Issue**: agent-bus#304

There are two work packages (C-004), which don't depend on each other. They share one branch and workspace, so WP01 is built first. WP01 owns all contract files and writes the text for both. WP02 (agent-bus#305) changes only client code. Both start only after agent-bus#273 has merged and this branch contains it (C-001).

Every review starts with the security property and the three points under "Review status" in the plan.

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Check the base and write the failing tests | WP01 | |
| T002 | Put the contract text and rows D118 and D119 in place | WP01 | [P] |
| T003 | The shared refusal rule and the guard | WP01 | |
| T004 | The check in the launch join, with the hosted case | WP01 | |
| T005 | The next command, also for acknowledgements | WP01 | |
| T006 | Attach: one fresh join, and the command in its final message | WP01 | |
| T007 | Acceptance tests and the full checks | WP01 | |
| T008 | The failing tests for an ended session | WP02 | |
| T009 | The bound read and the replay | WP02 | |
| T010 | The replacement in promote | WP02 | |
| T011 | The next command of session leave | WP02 | |
| T012 | Races, secrets and the full checks | WP02 | |

## Work Package WP01: Refuse a cancelled credential at launch (Priority: P1)

**Goal**: A launch refuses a cancelled join's credential, never at the cost of an open join, and the seat then joins with a new credential.
**Independent test**: with the real client, attach and server code, a launch whose reply was lost and whose join was cancelled gets one refusal and then a session with a new credential.
**Prompt**: `tasks/WP01-refuse-cancelled-credential-at-launch.md`
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, FR-010, FR-014, NFR-001, NFR-002, NFR-003, NFR-004, C-001, C-002, C-003, C-004, C-005, C-006

### Included Subtasks

T001 Check the base and write the failing tests (WP01)
T002 Put the contract text and rows D118 and D119 in place (WP01)
T003 The shared refusal rule and the guard (WP01)
T004 The check in the launch join, with the hosted case (WP01)
T005 The next command, also for acknowledgements (WP01)
T006 Attach: one fresh join, and the command in its final message (WP01)
T007 Acceptance tests and the full checks (WP01)

### Dependencies

- None inside the mission. Outside it: agent-bus#273 is merged.

### Risks

- A named refusal at the wrong time makes the client delete the credential of an open join.
- A guard in the wrong place refuses a resumed launch that waits for approval.
- Attach joins in a loop.

## Work Package WP02: Recover past an ended session (Priority: P2)

**Goal**: One `enroll advance` recovers a newer join's session although an ended session is still saved, and never replaces a session that can come back.
**Independent test**: the sequence of agent-bus#305 with the real client and server code, then one `enroll advance`.
**Prompt**: `tasks/WP02-recover-past-an-ended-session.md`
**Requirement Refs**: FR-011, FR-012, FR-013, NFR-001, NFR-003, NFR-004, C-001, C-006, C-007, SC-005

### Included Subtasks

T008 The failing tests for an ended session (WP02)
T009 The bound read and the replay (WP02)
T010 The replacement in promote (WP02)
T011 The next command of session leave (WP02)
T012 Races, secrets and the full checks (WP02)

### Dependencies

- None inside the mission. Outside it: agent-bus#273 is merged.

### Risks

- A session that could still resume is replaced.
- A refused recovery opens or replaces a join.
