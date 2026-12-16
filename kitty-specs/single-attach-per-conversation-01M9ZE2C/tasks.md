# Tasks: One live bus listener per conversation

**Mission**: single-attach-per-conversation-01M9ZE2C
**Planning/base branch**: feat/single-attach-per-conversation
**Merge target**: feat/single-attach-per-conversation, then a PR into main
**Scope**:
- In scope: FR-001 to FR-004, FR-007 to FR-009, NFR-001, NFR-002, NFR-004, SC-001 to SC-003.
- Deferred to agent-bus#227: FR-005, FR-006, FR-010, NFR-003, SC-004.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Catalogue `conversation_held` in the slice-1 contract docs (catalogue, envelope enum, coverage delegation, freeze row) | WP01 | |
| T002 | Add the Go code and every mirrored enum the registry tests demand | WP01 | |
| T003 | Extend the vector schema with a declarative attach-refusal step that coverage counts | WP01 | |
| T004 | Teach the vector runner and coverage the new step | WP01 | |
| T005 | Add vector `attach-duplicate-refused` and the attach section of `surfaces.md` | WP01 | |
| T006 | Run the contract gates (expect only the new vector red until WP02) | WP01 | |
| T007 | `(*Local).HoldConversation` helper in internal/cli | WP02 | |
| T008 | attach takes and keeps the hold; refuses before the MCP handshake | WP02 | |
| T009 | Table-driven helper tests (missing dir, unsafe dir and file, held, exit during wait, survives GC) | WP02 | [P] |
| T010 | Subprocess tests: crash release, duplicate refused, holder unaffected, one-shot nonce untouched | WP02 | [P] |
| T011 | Full suites, vectorgate with zero gaps, size budget measured | WP02 | |
| T012 | Verify where Claude Code (and Codex) show a failed MCP server's stderr, and that a 10 s startup wait is tolerated | WP03 | |
| T013 | Skill text: the refusal, its remedy, and the remaining gap | WP03 | [P] |
| T014 | Operator guidance: the refusal, where to see it, the restart precondition, the remaining gap | WP03 | [P] |
| T015 | Doc and skill checks | WP03 | |

## WP01 — Contract: `conversation_held` code, vector step and vector (IC-01, IC-03)

- **Goal**: The new refusal code is in the frozen contract with a vector, before any code emits it (P2, C-004).
- **Priority**: P1.
- **Independent test**: the contract coverage and registry tests pass. The new vector is present and schema-valid; it fails against the unimplemented client, as expected.
- **Prompt**: [tasks/WP01-contract-conversation-held.md](tasks/WP01-contract-conversation-held.md)
- **Dependencies**: none.

T001 Catalogue `conversation_held` in the contract docs (WP01)
T002 Go code and mirrored enums (WP01)
T003 Vector schema step for an attach refusal (WP01)
T004 Runner and coverage support for the step (WP01)
T005 Vector `attach-duplicate-refused` and the `surfaces.md` attach section (WP01)
T006 Contract gates run (WP01)

## WP02 — The hold and the refusal (IC-02)

- **Goal**: At most one live attach per conversation per client profile; crash-safe; tolerant of restart overlap.
- **Priority**: P1 (the MVP).
- **Independent test**: two attaches for one conversation, where the second refuses `conversation_held` and the first still receives a wake. Kill the holder, then a new attach holds.
- **Prompt**: [tasks/WP02-hold-and-refusal.md](tasks/WP02-hold-and-refusal.md)
- **Dependencies**: WP01.

T007 HoldConversation helper (WP02)
T008 attach takes and keeps the hold (WP02)
T009 Helper tests (WP02)
T010 Subprocess tests (WP02)
T011 Suites, vectorgate, size budget (WP02)

## WP03 — Operator and agent guidance (IC-04)

- **Goal**: Operators and agents know what `conversation_held` means, where to see it, and what to do. The remaining gap (#227) is stated plainly.
- **Priority**: P3.
- **Independent test**: the skill and the guide each name the code, the remedy and the gap; the measured provider behaviour is recorded.
- **Prompt**: [tasks/WP03-operator-and-agent-guidance.md](tasks/WP03-operator-and-agent-guidance.md)
- **Dependencies**: WP01.

T012 Provider visibility and startup-timeout check (WP03)
T013 Skill text (WP03)
T014 Operator guidance (WP03)
T015 Doc checks (WP03)

## Parallelism

WP02 and WP03 both depend only on WP01 and touch disjoint files, so they can run in parallel lanes.
