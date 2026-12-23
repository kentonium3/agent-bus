# Work Packages: Attach bounds (attach-bounds-01MAD1TY)

**Inputs**: `spec.md` (with two dated Additions), `plan.md`, `research.md`, `data-model.md`, `contracts/attach-cli-delta.md`, `quickstart.md`
**Issues**: agent-bus#241 (handshake bound), agent-bus#234 (answer report)

The packages run in sequence. WP01 freezes the contract, and WP02 and WP03 both change `internal/wake/attach.go`.

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Amend the attach contract text in surfaces.md | WP01 | |
| T002 | Add one freeze row and its pin | WP01 | |
| T003 | Add the three codes in all eight places | WP01 | |
| T004 | Add the three attach vectors with index rows and frozen ids | WP01 | |
| T005 | Regenerate pins and run the contract gates | WP01 | |
| T006 | Add the 60 s handshake bound to attach | WP02 | |
| T007 | In-process bound tests with positive controls and boundary orderings | WP02 | |
| T008 | Real-process test with a held stdin pipe | WP02 | |
| T009 | Submission and receipt files with the named write order | WP03 | |
| T010 | Listener takes, compares and publishes in one lock scope | WP03 | |
| T011 | Writer waits for its receipt and reports one of four outcomes | WP03 | |
| T012 | Update existing tests that expect silence | WP03 | |
| T013 | Write-order, interleaving, backlog and security tests | WP03 | |
| T014 | Skill text, phrase test and full verification run | WP03 | |

## Work Package WP01: Contract text, codes, freeze row and vectors (Priority: P1)

**Goal**: Freeze the text, the three codes, one decision row and three vectors before any behaviour changes.
**Independent test**: `contract-test validate` and the contract, schema, pin and budget tests pass.
**Prompt**: `tasks/WP01-contract-codes-vectors.md`
**Requirement Refs**: FR-010, NFR-005, C-001, C-003, SC-004

### Included Subtasks

T001 Amend the attach contract text in surfaces.md (WP01)
T002 Add one freeze row and its pin (WP01)
T003 Add the three codes in all eight places (WP01)
T004 Add the three attach vectors with index rows and frozen ids (WP01)
T005 Regenerate pins and run the contract gates (WP01)

### Dependencies

- None.

### Risks

- A missed copy of the code enum; two tests compare the copies. The freeze row is D106, allocated by the lead.

## Work Package WP02: Bound the provider handshake wait (Priority: P1)

**Goal**: attach exits 2 with `handshake_timeout` 60 s after it takes the conversation lock, if the handshake has not completed.
**Independent test**: a peer that sends `initialize` but never `initialized` gets exit 2 at the scaled bound, with no bus request, and the lock is free at once.
**Prompt**: `tasks/WP02-handshake-bound.md`
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, NFR-001, NFR-004, NFR-005, C-001, C-002, SC-001

### Included Subtasks

T006 Add the 60 s handshake bound to attach (WP02)
T007 In-process bound tests with positive controls and boundary orderings (WP02)
T008 Real-process test with a held stdin pipe (WP02)

### Dependencies

- Depends on WP01.

### Risks

- Closing a held stdin pipe may block on some platforms; the real-process test exposes it.

## Work Package WP03: Report what happened to a channel answer (Priority: P1)

**Goal**: every `attach --channel-nonce` call reports one of four outcomes within 3 seconds, and the skill acts on it.
**Independent test**: against a running listener, a backlog of old answers each reports stale, the current one is accepted, and a replay reports already confirmed.
**Prompt**: `tasks/WP03-answer-report.md`
**Requirement Refs**: FR-005, FR-006, FR-007, FR-008, FR-009, FR-011, NFR-002, NFR-003, NFR-004, NFR-005, C-004, C-006, SC-002, SC-003, SC-004

### Included Subtasks

T009 Submission and receipt files with the named write order (WP03)
T010 Listener takes, compares and publishes in one lock scope (WP03)
T011 Writer waits for its receipt and reports one of four outcomes (WP03)
T012 Update existing tests that expect silence (WP03)
T013 Write-order, interleaving, backlog and security tests (WP03)
T014 Skill text, phrase test and full verification run (WP03)

### Dependencies

- Depends on WP01, WP02.

### Risks

- A receipt credited to the wrong command. The write order (remove the old id, write the answer, publish the new id, all under the lock) is a named review item with a test for a failure after each step.

C-005 (independent review) is met by the review of each package, not by a subtask.
