# Mission Specification: Refuse a cancelled join's credential at seat launch

**Mission Branch**: `kitty/mission-launch-cancelled-credential-01MAF71H`
**Created**: 2026-12-22
**Status**: Draft
**Input**: agent-bus#304, "A seat launch accepts the credential of a cancelled join". The lead confirmed the intent and the scope on 2026-12-22 (`m-16zes7dp05xfza8jyisw312mq3`).

## Summary

When a join is cancelled, the credential it was opened with is dead. An ordinary join that sends it again is refused. A seat launch isn't: the bus opens a new join with the dead credential. The client treats the credential as finished, so its clean-up can delete the only credential of the new join, and the seat then can't launch.

This mission makes a launch follow the same rule as an ordinary join, protects joins that are already open, gives a launch a next command that works, and lets attach carry on by itself after the refusal.

The client's rule for dropping a dead credential is already covered by agent-bus#273 (freeze row D117). This mission builds on it and doesn't change it.

**Amended 2026-12-22, lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`:** agent-bus#305 joins this mission as a second work package. A session that has ended for good, but is still saved on the client, blocks the recovery of a newer join. User Story 5, FR-011 to FR-014, C-007 and SC-005 cover it, and C-004 now says two work packages. The [design note](https://github.com/kentonium3/agent-bus/issues/305#issuecomment-7958297067) has the evidence.

## Domain Language

- **Launch join**: a join that belongs to a seat's launch. An **ordinary join** has no launch.
- **Cancelled credential**: a credential whose join was cancelled. It stays dead: no later join may open with it.
- **Open join**: a join that is neither finished (joined) nor over (cancelled, expired or superseded).
- **Lost reply**: the bus acted on a request, but the client never got the answer, so the client has the credential and doesn't know the join's ID.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A relaunched seat gets a new credential (Priority: P1)

A seat's first join reply is lost and the join is cancelled. The seat joins again. The bus refuses the cancelled credential and names the cancelled join, and the seat's next join uses a new credential.

**Why this priority**: this is the defect. Today the seat gets a join whose only credential can be deleted by the client's own clean-up.

**Independent Test**: with the real client and the real bus, lose the reply of a launch join, cancel the join, and join again twice.

**Acceptance Scenarios**:

1. **Given** a launch join whose reply was lost and which was then cancelled, **When** the seat joins again, **Then** the bus refuses with `state_conflict`, names the cancelled join, and opens no new join.
2. **Given** that refusal, **When** the seat joins once more, **Then** a new join opens with a credential that was never used before, and it can be acknowledged.
3. **Given** a cancelled launch join whose ID the client did save, **When** the client polls that join, **Then** the refusal names the cancelled join in the same way.
4. **Given** a cancelled hosted launch join, **When** the hosted seat sends the cancelled credential with an attach handle that is still valid, **Then** the bus refuses in the same way and the handle can still be used.

---

### User Story 2 - An open join never loses its credential (Priority: P1)

Before this fix, a launch may already have opened a join with a cancelled credential. While that join is open, the bus lets it continue.

**Why this priority**: the refusal tells the client to delete the credential. Sent at the wrong time, it would destroy the only way to finish a join that is still open.

**Independent Test**: build the state that today's bus can leave behind (a cancelled join and a newer open join with the same credential), then join, poll and acknowledge.

**Acceptance Scenarios**:

1. **Given** a cancelled join and an open launch join with the same credential, **When** the seat joins again or polls the open join, **Then** the bus continues the open join and doesn't refuse.
2. **Given** the same state, **When** the open join is acknowledged, **Then** its session is created and the client saves it.
3. **Given** the same state, **When** the open join is itself cancelled and the seat joins again, **Then** the credential is refused.
4. **Given** a credential that belongs to a session, **When** a launch join sends it, **Then** the refusal doesn't name a cancelled join.
5. **Given** the same state, **When** a join with that credential would open a different join, for example for another role, **Then** it is refused without naming a cancelled join, and the open join stays as it is. The same goes for a poll of the cancelled join.

---

### User Story 3 - Attach carries on by itself (Priority: P2)

Attach starts after a lost reply and a cancel. Its first join is refused because of the cancelled credential. It starts one fresh join by itself and doesn't exit.

**Why this priority**: without it, the seat stays down until someone restarts attach. The contract already promises this one fresh join, but attach keeps the promise only when it had saved the join's ID.

**Independent Test**: run the real attach after a lost reply and a cancel, for a launch and for an ordinary conversation.

**Acceptance Scenarios**:

1. **Given** a launch join whose reply was lost and which was cancelled, **When** attach starts, **Then** it gets one refusal, starts one fresh join with a new credential, and presents that join.
2. **Given** an ordinary join in the same state, **When** attach starts, **Then** it does the same.
3. **Given** that attach has already used its one fresh join, **When** the fresh join is cancelled too, **Then** attach ends and doesn't start another.

---

### User Story 4 - The refusal says what to run (Priority: P2)

Someone reads the refusal of a launch join, or attach's final message about it, and gets a command that works for a launch.

**Why this priority**: today's command, `session join --conversation <C>`, is itself refused while the seat's launch is waiting for its join.

**Independent Test**: start attach with exactly the refusal's arguments in the seat's own environment, complete the provider's handshake, and check that the seat joins.

**Acceptance Scenarios**:

1. **Given** a terminal seat's launch join, **When** it is refused because of a cancelled credential, **Then** the next command is `agent-bus attach --launch-id <L> --conversation <C>` with the launch's own values.
2. **Given** an ordinary join, **When** it is refused for the same reason, **Then** the next command is unchanged.
3. **Given** a hosted seat's launch join, **When** it is refused for the same reason, **Then** the reply doesn't offer a command that can't work for that launch.
4. **Given** a cancelled launch join, **When** it is acknowledged, also after its launch was released or replaced, **Then** the refusal's next command follows the same rule.

### User Story 5 - An ended session doesn't block a newer join (Priority: P2)

*(Amended 2026-12-22, lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`.)* The client recovers an old join late and saves its session, which the bus has already retired. A newer join of the same conversation has a live session, but its reply was lost. Today `enroll advance` answers `not_member` each time, and the client never saves the newer session.

**Why this priority**: it's rare, but the command that should recover the seat can't, and the only way out today goes through a refusal that names the wrong next step.

**Independent Test**: with the real client and the real bus, lose both acknowledgement replies, let the older session retire, save it by a replay, and run `enroll advance` once.

**Acceptance Scenarios**:

1. **Given** a saved session that is retired, and an unfinished acknowledgement of a newer join, **When** `enroll advance` runs once, **Then** the newer join's session replaces it and is reported.
2. **Given** a saved session that is live or has only lapsed, **When** `enroll advance` runs, **Then** the saved session stays, whatever records exist.
3. **Given** a retired saved session and no unfinished acknowledgement of another join, **When** `enroll advance` runs, **Then** it answers `not_member` and changes nothing, as today.
4. **Given** the state of scenario 1, **When** `session leave` runs, **Then** it answers `not_member`, keeps the saved session, and names `enroll advance` as the next command.
5. **Given** the state of scenario 1, **When** the saved session's entry changes while `enroll advance` waits for the bus, **Then** the changed entry stays.

### Edge Cases

- **The recovery is refused, or its reply is lost.** The ended session stays saved, no join is sent, and the record stays unless the bus says that its join is over (D117).
- **The only record belongs to the ended session itself.** The session stays saved, and the record is settled.
- **The newer session has lapsed too.** It is saved and reported as lapsed, like any lapsed session.

- **The cancelled join was opened by another base identity.** The bus must not name that join. This is the same rule as for an ordinary join.
- **A resumed launch.** Its join is made with the session's own credential, and the same rule applies to the new credential it sends.
- **A restore cancelled the join.** That refusal is already in place for both kinds of join and stays as it is.
- **The join expired and wasn't cancelled.** The credential may be used again (freeze row D116).
- **A cancel arrives while attach is already waiting on its join.** Attach ends, as it does today, and for a launch it names the launch's command.
- **A hosted launch.** The refusal doesn't use up the attach handle, so the same `hosted attach` command can be run again while the handle is valid. Once the handle is used or has expired, the way on is a new launch.
- **Attach already has a saved session** (a rejoin or a resumed launch). The one fresh join is only for a first join. Attach ends, as it does today, and the next start of attach joins with a new credential.
- **The credential in another conversation or under another identity.** This stays as it is for an ordinary join. The client makes a credential for one conversation only.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Refuse a cancelled credential at launch | As a seat, I want a launch join that sends a cancelled join's credential refused with `state_conflict` and the cancelled join in `data.intent`, for new and resumed launches and with or without a saved join ID, so that no join opens with a dead credential. | High | Open | [build] | no |
| FR-002 | Recover with a new credential | As a seat, I want the join after that refusal to open with a new credential and lead to a session, so that a lost reply and a cancel don't block the seat. | High | Open | [build] | no |
| FR-003 | Keep open joins alive | As a seat, I want an open join to continue even if its credential also belongs to a cancelled join, and no other join to open with that credential, so that the client is never told to delete the only credential of an open join. | High | Open | [build] | no: today another join can open with that credential |
| FR-004 | Don't name a cancelled join for a session's credential | As a session, I want a launch join that sends my credential refused without a cancelled join in the reply, so that the client keeps its recovery records (D117). | High | Open | [ratchet] | yes: paired with FR-001 on the same fixture |
| FR-005 | Hosted seats | As a hosted seat, I want the same refusal before my attach handle is used, so that the refusal costs me nothing. | High | Open | [build] | no |
| FR-006 | A next command that works for a launch | As the reader of a terminal launch's refusal or of attach's final message about it, I want `agent-bus attach --launch-id <L> --conversation <C>`, so that restarting the seat's agent-bus connection with it makes the seat join. The refusal of an acknowledgement follows the same rule. | High | Open | [build] | no |
| FR-007 | No dead-end command for a hosted launch | As the reader of a hosted launch's refusal, I want no command that can't work for that launch, so that I'm not sent in a circle. | Medium | Open | [build] | no |
| FR-008 | One fresh join by attach | As a seat or agent, I want attach, when it has no saved session, to start one fresh join when its first join is refused because of a cancelled credential, with or without a saved join ID, for launch and ordinary joins, so that nobody has to restart attach. | High | Open | [build] | no |
| FR-009 | Only one | As an operator, I want attach to end if the fresh join is cancelled too, so that it never joins in a loop. | High | Open | [ratchet] | yes: paired with FR-008 on the same fixture |
| FR-011 | Recover past an ended session | As a seat, I want one `enroll advance` to recover the newer join's session and to put it in the place of a saved session that the bus says has ended, so that the conversation isn't stuck. | High | Open | [build] | no |
| FR-012 | Never remove a session that can come back | As a session, I want my saved entry kept unless the bus says that I ended, so that nobody loses a live or lapsed session. | High | Open | [ratchet] | yes: paired with FR-011 on the same fixture |
| FR-013 | `session leave` names the way on | As the reader of the refusal of `session leave` for an ended session, I want `enroll advance` as the next command when an unfinished acknowledgement of another join exists, so that I can recover it. | Medium | Open | [build] | no |
| FR-014 | Contract text for an ended session | As a contract reader, I want this rule in the enrolment and `session leave` text, recorded in freeze row D119, so that the text and the behaviour agree. | High | Open | [build] | no |
| FR-010 | Contract text | As a contract reader, I want the rule for launch joins, the launch's next command and the open-join rule in the contract, recorded in freeze row D118, so that the text and the behaviour agree. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No secret in any output | 0 occurrences of a credential, launch proof or attach handle in any refusal, log line, notification, stderr or stored receipt that this mission's tests capture. The launch proof in a successful hosted join's private reply is by design. | Security | High | Open |
| NFR-002 | One extra request | After the refusal, attach without a saved session sends exactly 1 fresh join if the client has no pending credential left for the conversation, and 0 otherwise. | Reliability | High | Open |
| NFR-003 | Platforms | All CI checks pass on Linux, macOS and Windows. | Reliability | High | Open |
| NFR-004 | Red first | Every [build] row has at least 1 test that fails on the merge base and passes after the change. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Build order | Implementation starts only after agent-bus#273 has merged, on a base that contains it. | Technical | High | Open |
| C-002 | The client's drop rule stays | The client's rule for dropping a dead credential belongs to agent-bus#273 (D117). This mission doesn't change it. | Technical | High | Open |
| C-003 | The other missions' code stays | No change to seat start, launch or readiness code, which mission C owns. | Technical | High | Open |
| C-004 | Two work packages | The mission is planned as two work packages that can be built in parallel: agent-bus#304 and agent-bus#305. (Amended 2026-12-22, lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`; before that, one.) | Technical | Medium | Open |
| C-005 | Ordinary joins keep their refusal | The code, data and next command of an ordinary join's refusal don't change, with two exceptions for joins that a launch opened before this fix: the open join is protected, and a poll gets back the join it named. | Technical | High | Open |
| C-007 | What proves that a session has ended | Only the bus's `not_member` to a request that the saved session's own credential made, and that names no other project or session. `session_expired`, `unauthenticated`, a local clock or deadline, a saved reply and a refusal by the client itself don't prove it. | Security | High | Open |
| C-006 | No stored format change | No change to what the bus or the client stores. | Technical | High | Open |

### Key Entities

- **Join intent**: one attempt to join, with its state, credential hash, launch (if any) and the base identity that opened it.
- **Seat launch**: a seat's reservation, with its launch ID and conversation, waiting for one join.
- **Pending entry**: the client's saved credential of a join, with the join's ID when the client knows it.

## Assumptions

- agent-bus#273 merges with the client rule described in D117. If its final text differs, the plan is checked again before implementation.
- A launch ID and a conversation reference aren't secrets. They are already in the seat's status and in the seat's own configuration.
- Losing the reply of a launch join is rare, so one automatic fresh join is enough.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After a lost launch reply and a cancel, a seat without a saved session has a working session after exactly one refused join and one fresh join, with no manual step apart from the usual acknowledgement. — [build] · no-op passable: no
- **SC-002**: In 100% of the tested states with an open join, that join can still be finished with its saved credential while its launch waits, and keeps its credential after the launch is released. — [ratchet] · no-op passable: yes, paired with SC-001 on the same fixture
- **SC-003**: The next command in a terminal launch's refusal makes the seat join when its provider starts it exactly as written. — [build] · no-op passable: no
- **SC-005**: With an ended session saved and a newer join's acknowledgement unfinished, exactly one `enroll advance` saves the newer session. — [build] · no-op passable: no
- **SC-004**: All existing seat, launch, hosted, join and attach tests still pass; none is weakened to make room for the change. — [ratchet] · no-op passable: yes, paired with SC-001
