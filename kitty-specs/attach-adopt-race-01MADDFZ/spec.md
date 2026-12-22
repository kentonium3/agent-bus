# Mission Specification: Attach survives a slow acknowledgement

**Mission Branch**: `kitty/mission-attach-adopt-race-01MADDFZ` (target `feat/attach-adopt-race`, then one PR to `main`)
**Created**: 2026-12-21
**Status**: Draft
**Input**: agent-bus #260. Lead rulings of 2026-12-21: full mission; wait rule A; 1A (keep waiting, show "needs action"); visibility is local only.

## Intent Summary

An agent acknowledges its instructions while its own `attach` process is running. The bus commits the join before the client has saved the new session on that machine. If `attach` asks the bus in that gap, it is told there is a conflict. Today it allows about 1 second for the save and then exits with `state_conflict`. The agent has a session but no wake channel.

After this mission, `attach` keeps waiting while the conversation's own acknowledgement is unfinished, picks up the session when it is saved, and says that it is waiting.

**What must always hold**

- `attach` decides whether to wait from a stored fact: an unfinished acknowledgement recorded for the same conversation and the same join intent. It never decides from elapsed time alone.
- With no such record, a conflict ends `attach` as it does today.
- `attach` never sends or replays an acknowledgement, and never adopts another conversation's session or credential.

**How a conflict is handled**

```mermaid
flowchart TD
  A[Bus reports a conflict on the join] --> B{Session saved locally?}
  B -- yes --> C[Pick up the session and go live]
  B -- no --> D{Unfinished acknowledgement for this conversation and intent?}
  D -- no --> E[Exit as today]
  D -- "yes, being worked on" --> F[Wait: saving]
  D -- "yes, nobody working on it" --> G[Wait: needs action, show the replay command]
  F --> B
  G --> B
  F -- intent expired --> E
  G -- intent expired --> E
```

## Domain Language

| Term | Meaning |
|---|---|
| Unfinished acknowledgement | The client's stored record of a `governance acknowledge` whose outcome is not yet settled on this machine. The contract calls it a retained or unsettled attempt. |
| Being worked on | A process holds the operating-system lock on that record. |
| Saving | The wait state while the record is being worked on. |
| Needs action | The wait state when the record is unfinished and nobody is working on it. Replaying it is the only way to recover a committed acknowledgement. |
| Intent expiry | The deadline of the join intent, set when the intent is created. |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A slow save no longer kills the wake channel (Priority: P1)

An agent acknowledges its instructions on a machine whose disk or network is briefly slow. Its `attach` process stays up and becomes live without help.

**Why this priority**: This is the defect. A session without a wake channel misses its work.

**Independent Test**: Delay the acknowledgement's reply, or the local save, past the old 1-second limit and check that the same `attach` process becomes ready.

**Acceptance Scenarios**:

1. **Given** a running `attach` showing instructions, **When** the acknowledgement's reply arrives 2.5 seconds late, **Then** the same `attach` process picks up the session, reports ready and does not exit.
2. **Given** the same, **When** the local save takes 2.5 seconds, **Then** the result is the same.
3. **Given** a conflict whose cause is this conversation's unfinished acknowledgement, **When** `attach` was started or restarted after that acknowledgement was sent, **Then** it waits in the same way.

---

### User Story 2 - A real conflict still ends attach promptly (Priority: P1)

A conflict with no unfinished acknowledgement behind it is a genuine refusal. `attach` stops and says so, as it does now.

**Why this priority**: Waiting on a real conflict would hide a fault for up to 30 minutes.

**Independent Test**: Cause each kind of conflict with no matching record and compare the exit code and timing with today's.

**Acceptance Scenarios**:

1. **Given** no unfinished acknowledgement for this conversation, **When** the bus reports a conflict, **Then** `attach` exits with the same code and terminal report as today, no later than today.
2. **Given** an unfinished acknowledgement that belongs to another conversation or another join intent, **When** the bus reports a conflict, **Then** `attach` treats it as a real conflict.
3. **Given** `attach` is waiting, **When** the record settles as refused, no session was saved and no other unfinished acknowledgement remains for that join intent, **Then** `attach` stops waiting and handles the conflict as today.

---

### User Story 3 - The wait is visible, and the agent can fix a stuck one (Priority: P2)

When the acknowledging process died before saving, nothing will finish the save by itself. The agent is told exactly what to run.

**Why this priority**: Without it, a stuck wait would be silent for up to 30 minutes.

**Independent Test**: Stop the acknowledging process after the bus commits and before the save. Check the notice and the status answer, run the command they give, and check that `attach` becomes live without a restart.

**Acceptance Scenarios**:

1. **Given** `attach` is waiting, **When** someone runs `agent-bus wake status --conversation C` on the same machine and client profile, **Then** the answer has a code, the conversation, the deadline and, when action is needed, the exact replay command.
2. **Given** the acknowledging process has died, **When** `attach` finds that nobody is working on the record, **Then** it sends one channel notification containing the exact replay command.
3. **Given** a wait that needs action, **When** the agent runs that command, **Then** `attach` picks up the session without a restart.
4. **Given** the wait has ended, its deadline has passed, or no `attach` is running, **When** someone reads the wake status, **Then** no wait is reported.

### Edge Cases

- The intent expires during the wait: `attach` stops with today's code and names the replay command in its diagnostic.
- `attach` restarted after the acknowledgement was sent, so it never learned the intent expiry (the bus's plain conflict reply does not carry it, and no earlier wait saved it): the wait ends at most 1800 seconds after the acknowledgement was recorded.
- The role choice moved to a newer join intent while a poll for the old one was in flight: `attach` follows the newer intent, and waits on its acknowledgement.
- Another client profile on the same machine is waiting for the same conversation reference: its wait is not reported.
- The acknowledging process finishes just as `attach` checks: a saved session always wins over the record.
- The replay is slow or fails with an unknown outcome: the state moves between "saving" and "needs action"; the notification is not repeated for the same record.
- The acknowledgement was sent through `attach`'s own tool: the same rules apply.
- The record or the wait file cannot be read, or is unsafe: existing local-state refusals apply; `attach` does not guess.
- The provider closes `attach` during the wait: it exits as today and its wait record is not reported afterwards.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Wait on an unfinished acknowledgement | As an agent, I want `attach` to keep waiting on a conflict while an unfinished acknowledgement is stored for the same conversation and join intent, so that a slow save does not end my wake channel. | High | Open | [build] | no — the delayed-reply and delayed-save tests exit with `state_conflict` today |
| FR-002 | Pick up the session without a restart | As an agent, I want the waiting `attach` to adopt the saved session, keep the nonce it displayed and become ready in the same process. | High | Open | [build] | no — same tests as FR-001, which require readiness |
| FR-003 | Real conflicts unchanged | As an agent, I want a conflict with no matching record to end `attach` with today's code and terminal report, so that genuine faults stay visible. | High | Open | [ratchet] | yes — paired with FR-001 on the same fixture, with only the record removed |
| FR-004 | Match conversation and intent | As the bus operator, I want a record for another conversation or another intent to be ignored, so that `attach` never waits on or adopts someone else's session. | High | Open | [ratchet] | yes — paired with FR-001 on the same fixture, with only the record's owner changed |
| FR-005 | Bounded by the intent expiry | As an agent, I want the wait to end when the join intent expires, or at an earlier deadline already saved for that intent, with today's exit code, and the diagnostic to name the replay command, because the acknowledgement may already be committed. | High | Open | [build] | no — today's exit comes about 1 second after the conflict, not at the expiry |
| FR-006 | Tell "saving" from "needs action" | As an agent, I want `attach` to report "needs action" only when the record is unfinished and no process is working on it. | High | Open | [build] | no — neither state exists today |
| FR-007 | Notify once with the replay command | As an agent, I want each `attach` process to send one channel notification per stuck record, containing the exact command that replays the acknowledgement, so that I can recover without help. | High | Open | [build] | no — no such notification exists today |
| FR-008 | Local wake status shows the wait | As an agent or operator on the same machine and client profile, I want `agent-bus wake status --conversation C` to report the wait with a code, the conversation, the deadline and any needed command. | High | Open | [build] | no — today the command reports a missing credential |
| FR-009 | No stale wait reported | As an agent, I want a wait that has ended, passed its deadline or lost its `attach` process never to be reported. | High | Open | [build] | no — paired with FR-008 on the same fixture, which must report the live wait |
| FR-010 | Contract records the change | As a reader, I want the wake channel and wake status contract, the catalogue and the vectors to state the new behaviour, under freeze row D113. | Medium | Open | [build] | no — the contract validators fail until the row, schema and vectors agree |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Pick-up time | `attach` picks up a saved session within 1 second of the save. | Performance | High | Open |
| NFR-002 | Prompt real conflicts | With no matching record, `attach` stops within the time it takes today (about 1 second after the conflict). | Performance | High | Open |
| NFR-003 | No extra bus load | `attach` sends 0 bus requests while it waits on an unfinished acknowledgement. | Performance | Medium | Open |
| NFR-004 | No secrets shown | The status answer, notification, wait record and diagnostics contain 0 bearers, nonces or proofs. Tests scan for all planted secrets. | Security | High | Open |
| NFR-005 | Deterministic tests | New tests add 0 real sleeps longer than 1 second and pass 20 of 20 consecutive runs on Linux. The pull request's Linux, macOS and Windows checks are green. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No server change | The server, its routes and its stored state do not change. | Technical | High | Open |
| C-002 | `attach` never acknowledges | `attach` neither sends nor replays an acknowledgement by itself. | Security | High | Open |
| C-003 | Mechanical decisions | Every state and next step is computed by the client and returned as a code and an exact command (Directive 6). | Technical | High | Open |
| C-004 | Private local record | Any new local file is owner-only and holds no secret. | Security | High | Open |
| C-005 | One limit applies | D106 bounds only the provider handshake, at 60 seconds from when `attach` holds the conversation lock. This wait starts after the handshake completes, so D106 no longer applies. The only limit is the wait's own deadline (FR-005). | Technical | High | Open |
| C-006 | Based on attach-bounds | Implementation starts from `main` after attach-bounds (D106) merges. File references in the plan are rechecked then. | Process | High | Open |

### Key Entities

- **Unfinished acknowledgement record**: already exists. Holds the conversation, the join intent and a reference used by the replay command.
- **Wait record**: new and local. Holds the conversation, the join intent, the record reference, the deadline and whether an `attach` is waiting now. The state (saving or needs action) is computed when it is read and never stored. Written and removed only by `attach`. (Corrected 2026-12-21 to match the data model; the join intent was added 2026-12-22 by the lead's ruling.)

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With the acknowledgement's reply or save delayed by 2.5 seconds, 100% of the attach test scenarios that fail today keep the same `attach` process and reach ready — [build] · no-op passable: no
- **SC-002**: A wait left by a dead acknowledging process is recovered with 1 command and 0 restarts — [build] · no-op passable: no
- **SC-003**: 100% of waits are reported by the local wake status while they last, and 0 are reported after they end — [build] · no-op passable: no
- **SC-004**: 0 real conflicts take longer to end `attach` than they do today — [ratchet] · no-op passable: yes, paired with SC-001 on the same fixture

## Assumptions

- The intent expiry is 1800 seconds (30 minutes): the code default, and the value in the local-agent-bus policy on 2026-12-21. It runs from the intent's creation, so the wait is always shorter than that. Flagged to the lead, who accepted it with the "needs action" state.
- When `attach` does not know the intent expiry, the fallback limit can end later than the real expiry by the age of the intent when the acknowledgement was recorded, or earlier if a policy sets more than 1800 seconds.
- The attach-bounds owner confirmed the reading of D106 in C-005 on 2026-12-21, against that branch at `c5b7c12a` (bus message `m-wdi1qwjjm6n8xlys7ylu62s8uk`): the timer ends when the handshake completes, and the join loop starts only after that.
- A committed acknowledgement keeps its record until the session is saved. The bug that broke this when a replay was busy or interrupted (https://github.com/kentonium3/agent-bus/issues/270) was fixed on 2026-12-21. A rarer older case remains: https://github.com/kentonium3/agent-bus/issues/283.

## Limits

- There is one wait file per conversation. If a newer join Y takes over while join X still has an unfinished acknowledgement, X's saved deadline is lost. If `attach` later goes back to X, the wait ends at X's real join expiry when `attach` knows it, otherwise 30 minutes after X's acknowledgement was recorded. Restarts can't extend it past that. Accepted by the lead on 2026-12-22 (bus messages `m-7u96yt24qv0ld2k20kr01h2x9a` and, for this corrected bound, `m-1g6kysqxytydodgr5ohc9f9ne0`): it is rare and bounded, and one file per join isn't worth its cost.
- The wait is visible only on the same machine and client profile. Before it has a credential, `attach` cannot report to the server, so the lead and other sessions cannot see it. Follow-up: https://github.com/kentonium3/agent-bus/issues/269

## Open Items (not blocking)

- `role_selection_hands_off_pin` was also reported failing while waiting for join read 3, before any acknowledgement. Delaying the role-select call by 2.5 seconds did not reproduce it (8 of 8 runs passed). Its cause is unknown.
- The reported `state_conflict` failures of `TestEnrollAdvanceOneJoinPerConversation` were not reproduced.
- All delays were forced. No real stall has been measured at the moment of a failure.
