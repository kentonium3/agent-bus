# Mission Specification: Attach resumes reliably via a pinned read of the caller's own waiting intent

**Mission Branch**: `kitty/mission-attach-pinned-read-01M8QGPS` (target `fix/attach-pinned-read`, then one PR to `main`)
**Created**: 2026-12-01
**Status**: Draft
**Input**: agent-bus #62 (widened 2026-12-01). Lead ruling 2026-12-01 00:39Z: option A with three conditions. Kent may override. Builds on S2 (agent-bus #63, approval scope and re-evaluation): the target branch merges main after #63 before tasks.

## Intent Summary

A running `attach` waiting on a join intent cannot see server-side transitions, and some of its reads can create a new intent:
- **P1.** In `awaiting_acknowledgement` or `awaiting_approval`, attach watches only local state, so it never sees an operator approval after re-evaluation (S2 residual B1) or an approval requirement that dropped (S2 FR-008 on a running attach).
- **P2.** A restart with a stale on-disk scope sends an unpinned scoped join, which can supersede the approved intent. This is pre-existing on main.
- **P3.** When the agent follows a menu's role selection, a new intent is created, and attach must follow the local intent-id change.
- **P4.** A pinned read (`from_intent`, no choice) of a waiting intent answers `choice_required` with stored choices and no policy, before any re-evaluation.

This mission (option A):
- **Server.** A pinned read with no choice, of the caller's **own newest** intent in `awaiting_acknowledgement` or `awaiting_approval`, runs the same pending-join path a scoped read runs, including S2's re-evaluation. It returns the pending result: `ok` with the policy, or `awaiting_approval` with the operator/wait choices. It never creates or supersedes an intent. A pinned read of someone else's intent, or of a non-newest intent, keeps today's answer.
- **Attach.** Once an intent id is known, every read is pinned by the **current** local intent id. The pin follows local id changes, and startup with a stored intent is pinned too. The unpinned scoped join is used only for a genuinely fresh join with no known intent.

Invariant: no attach read ever creates or supersedes an intent once an intent id is known.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A running attach follows an approval (Priority: P1)

1. **Given** a running attach whose intent re-evaluation moved to `awaiting_approval`, **When** the operator approves (naming the role), **Then** at the next heartbeat attach presents the policy once and the agent's acknowledgement mints the session.
2. **Given** a running attach in `awaiting_approval`, **When** the policy is republished so the role no longer needs approval, **Then** attach presents the current policy once and the join completes.

### User Story 2 - Slot loss, role selection and restart never supersede (Priority: P1)

1. **Given** a running attach whose intent lost its slot (back to `available`), **When** heartbeats pass and a same-scope offer arrives, **Then** attach shows the menu and the offer on the **original** intent id, the offer is accepted on it, and its approval is reused; no new intent is created.
2. **Given** a running attach showing a menu, **When** the agent runs a displayed role-selection command that creates a new intent, **Then** attach follows the new local intent id and continues on it.
3. **Given** a stored intent id with a stale on-disk scope, **When** attach restarts, **Then** its first read is pinned by that id and no intent is created or superseded.

### User Story 3 - The pinned read is scoped to the caller's own newest intent (Priority: P1)

1. **Given** another agent's intent, or a caller's older (non-newest) intent, **When** a pinned read with no choice names it, **Then** the answer is today's (unchanged contract).

### Edge Cases

- A pinned read with a `choice` keeps today's behaviour (menu answers, offers, workspace choices).
- `offered`, `choosing_workspace`, `available`, `cancelled` and `joined` keep today's pinned-read answers.
- Continuity (gone-session) joins are unchanged.
- The one-request race of the S2 guarded design no longer exists: no unpinned join follows a pinned read.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Pinned read returns the re-evaluated pending result | As an agent, I want a pinned read with no choice of my own newest intent in `awaiting_acknowledgement` or `awaiting_approval` to return the pending-join result after re-evaluation (policy, or approval wait with choices) and never create or supersede an intent. | High | Open | [build] | no — a vector expects the policy on a pinned read after approval; today it is `choice_required` without policy |
| FR-002 | Ownership and newest checks | As the bus, I want a pinned read of another caller's intent, or of a non-newest intent, to keep today's answer. | High | Open | [ratchet] | no — the negative vector is paired with FR-001's on the same fixture |
| FR-003 | Attach pins every read once an intent is known | As an agent, I want attach to pin every read by the current local intent id once one is known, following local id changes, and to use the unpinned scoped join only for a fresh join. | High | Open | [build] | no — the slot-loss and role-selection tests fail today |
| FR-004 | Startup is pinned | As an agent, I want attach's first read after a restart with a stored intent to be pinned by that id. | High | Open | [build] | no — a restart test with a stale scope supersedes today |
| FR-005 | Running attach follows approval and requirement changes | As an agent, I want a running attach in a waiting state to present the policy once after an operator approval or after the approval requirement drops, verified with real-server HTTP tests in `internal/api` (no fakes). | High | Open | [build] | no — both HTTP tests fail today |
| FR-006 | Contract records the change | As a reader, I want slice-1 surfaces to state the pinned-read rule for one's own newest waiting intent and attach's pinning, with a freeze row and vectors (including the negative one). | Medium | Open | [build] | no — validate and freeze gates fail until done |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gates | Sizes estimated after the plan review; the lead sets the membership gate from the measurement (Kent: recalibrate); no squeezing. | Maintainability | High | Open |
| NFR-002 | Gates green | `go test ./...`, vet on 3 OSes, hygiene, contract validate, both managed vectorgates zero gaps; the PR's 3-OS CI green. | Quality | High | Open |
| NFR-003 | Load | At most one pinned read per waiting attach per heartbeat; no extra unpinned joins. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Real-server tests | The B1 and FR-008 running-attach regressions are HTTP tests against the real server in `internal/api` (lead condition 1). | Quality | High | Open |
| C-002 | No new route | No new operation; the change is to pinned-read semantics of `session.join` for the caller's own newest waiting intent. | Technical | High | Open |
| C-003 | Based on S2 | The target branch merges main after #63 before tasks. | Process | High | Open |
| C-004 | Hygiene and agent safety | Placeholders only; Codex sandboxed to the git dirs, running no Spec Kitty command. | Security | High | Open |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A running attach completes a join after an operator approval or a dropped requirement with zero manual steps beyond the agent's acknowledgement — [build] · no-op passable: no
- **SC-002**: Zero intents are created or superseded by attach once an intent id is known, across slot loss, role selection and restart — [build] · no-op passable: no

## Assumptions

- S2 (#63) merges before tasks; its re-evaluation path is what the pinned read reuses.
