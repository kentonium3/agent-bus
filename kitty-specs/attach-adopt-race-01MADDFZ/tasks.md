# Work Packages: Attach survives a slow acknowledgement (attach-adopt-race-01MADDFZ)

**Inputs**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/wake-wait.md`, `quickstart.md`
**Issue**: agent-bus#260

WP01 and WP02 can run side by side. WP03, WP04 and WP05 then run in sequence. WP02 changes `enroll_recover.go`, which already has the fix from PR #286.

Every review starts with the two points in the plan's "Review brief".

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Add the code in every place | WP01 | [P] |
| T002 | Add the wait file schema | WP01 | [P] |
| T003 | Add the wake status answer to slice 4a | WP01 | [P] |
| T004 | Write the attach text and freeze row D113 | WP01 | [P] |
| T005 | Add vectors, pins and their check | WP01 | [P] |
| T006 | Add the LockHeld probe | WP02 | [P] |
| T007 | Move the journal scan into one shared function | WP02 | [P] |
| T008 | Add the lookup for one conversation, origin and intent | WP02 | [P] |
| T009 | Read, write and delete the wait file | WP03 |  |
| T010 | Answer wake status from local state | WP03 |  |
| T011 | Render the refusal and its command | WP03 |  |
| T012 | Status, stale-wait and secret tests | WP03 |  |
| T013 | Find the intent the conflict is about | WP04 |  |
| T014 | Wait and pick up the session | WP04 |  |
| T015 | Deadline sources, file life and expiry text | WP04 |  |
| T016 | Needs action and the single notification | WP04 |  |
| T017 | Add a time unit to AttachTiming | WP04 |  |
| T018 | Wake tests | WP04 |  |
| T019 | Slow acknowledgement tests | WP05 |  |
| T020 | Recovery by one command | WP05 |  |
| T021 | Status seen from outside | WP05 |  |
| T022 | Real conflicts, secrets and repeat runs | WP05 |  |

## Work Package WP01: Contract for the wait (Priority: P1)

**Goal**: State the wait, the new code, the wait file and the status answer under D113, before the code changes.
**Independent test**: the contract validators pass, and the new check fails without D113.
**Prompt**: `tasks/WP01-contract-wait-code.md`
**Requirement Refs**: FR-008, FR-010, C-001, C-003, C-004

### Included Subtasks

T001 Add the code in every place (WP01)
T002 Add the wait file schema (WP01)
T003 Add the wake status answer to slice 4a (WP01)
T004 Write the attach text and freeze row D113 (WP01)
T005 Add vectors, pins and their check (WP01)

### Dependencies

- None.

### Risks

- A missed copy of the code enum.

## Work Package WP02: Find an unfinished acknowledgement (Priority: P1)

**Goal**: One lookup for the record, and one probe that says whether a process is working on it.
**Independent test**: enrollRecover's existing tests pass unmodified, and each filter condition has a test.
**Prompt**: `tasks/WP02-find-unfinished-acknowledgement.md`
**Requirement Refs**: FR-004, FR-006, C-002

### Included Subtasks

T006 Add the LockHeld probe (WP02)
T007 Move the journal scan into one shared function (WP02)
T008 Add the lookup for one conversation, origin and intent (WP02)

### Dependencies

- None.

### Risks

- Changing when a recovery record is deleted.

## Work Package WP03: Wait file and local wake status (Priority: P2)

**Goal**: Record a wait in an owner-only file, and report it only while it is live.
**Independent test**: a hand-built live wait is reported, and removing any one condition stops it.
**Prompt**: `tasks/WP03-wait-file-and-status.md`
**Requirement Refs**: FR-008, FR-009, NFR-004, C-002, C-003, C-004

### Included Subtasks

T009 Read, write and delete the wait file (WP03)
T010 Answer wake status from local state (WP03)
T011 Render the refusal and its command (WP03)
T012 Status, stale-wait and secret tests (WP03)

### Dependencies

- Depends on WP01, WP02.

### Risks

- Reporting a stale file as a live wait.

## Work Package WP04: The wait in attach (Priority: P1)

**Goal**: Wait on our own unfinished acknowledgement, pick up the session, notify once, and expire on time.
**Independent test**: a session saved after the old grace period is adopted by the same process.
**Prompt**: `tasks/WP04-attach-waits.md`
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-009, NFR-001, NFR-002, NFR-003, C-001, C-002, C-003, C-005

### Included Subtasks

T013 Find the intent the conflict is about (WP04)
T014 Wait and pick up the session (WP04)
T015 Deadline sources, file life and expiry text (WP04)
T016 Needs action and the single notification (WP04)
T017 Add a time unit to AttachTiming (WP04)
T018 Wake tests (WP04)

### Dependencies

- Depends on WP03.

### Risks

- Hiding a real conflict behind a long wait.

## Work Package WP05: End-to-end acceptance tests (Priority: P1)

**Goal**: Prove the behaviour with the real handlers, client and attach.
**Independent test**: the slow-save tests fail with the wait turned off and pass with it on.
**Prompt**: `tasks/WP05-acceptance.md`
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009, NFR-001, NFR-002, NFR-003, NFR-004, NFR-005, SC-001, SC-002, SC-003, SC-004

### Included Subtasks

T019 Slow acknowledgement tests (WP05)
T020 Recovery by one command (WP05)
T021 Status seen from outside (WP05)
T022 Real conflicts, secrets and repeat runs (WP05)

### Dependencies

- Depends on WP04.

### Risks

- A test that passes on unfixed code.

C-006 (based on attach-bounds) is met by the base branch, not by a subtask.
