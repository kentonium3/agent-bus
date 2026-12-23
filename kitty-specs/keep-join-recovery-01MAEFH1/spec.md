# Mission Specification: Keep what recovers a committed join

**Mission Branch**: `kitty/mission-keep-join-recovery-01MAEFH1` (target `feat/keep-join-recovery`, then one PR to `main`)
**Created**: 2026-12-22
**Status**: Draft, corrected 2026-12-22 after the research (see [research.md](research.md)): one fact from the bus proves that a join is over, instead of two ordered steps
**Input**: agent-bus #273, with #291 and #298 folded in. Lead rulings of 2026-12-22: full mission (`m-8soga1li77qxxpgu58cggptp3j`); discard rule, intent summary and scope (`m-uy4pkmhxq87i0fevmuvq4o0n41`).

## Intent Summary

An agent acknowledges the instructions of its first join. The bus creates its session, but the reply is lost or late. From then on, the only way back to that session is on the agent's own machine: the record of the acknowledgement, and the credential that was sent with the join. Today the client can delete either of them too early. The agent then has a session on the bus that it can't use, and the bus refuses its next join.

After this mission, the client keeps the record and the credential until the session is saved or the join is proven over. Recovery tries every record of the current join.

**What must always hold**

- The client never deletes the only record or the only credential that can recover a session that the bus has created, or still can create, for a first join.
- A refused replay alone is not proof that the original request failed. The original can still be carried out later (see #272, context only).
- **A join is proven over by one fact from the bus:** it names the join itself as cancelled or expired, or it names a different join of the conversation that is still open. An agent never has two open joins in one conversation, and an open join means that no earlier join has a live session. "Another join is newest" is not proof when that other join isn't open.
- The client never concludes from its own clock that a join expired.
- A late reply proves nothing about a record that was made after the request was sent. A saved reply that the bus returns again proves nothing about which join is open now.
- Recovery never saves the session of an older join over the current one.

```mermaid
flowchart TD
  A[Unfinished acknowledgement of a first join] --> B[Replay it]
  B -- session returned --> C[Save the session, then remove the join's records]
  B -- no reply --> K[Keep the record and its credential]
  B -- refused --> D{Does the bus say that this join is over?}
  D -- no --> K
  D -- yes --> E[Remove the record and its credential copy]
  K --> F[Continue enrolment with the join that the bus reports]
  F -- "a later reply says that this join is over" --> E
```

## Domain Language

| Term | Meaning |
|---|---|
| Join | One attempt by a conversation to get a session. The contract calls it a join intent. |
| First join | A join of a conversation that has no session yet. |
| Current join | The newest join that the bus reports for the conversation. |
| Record | The client's stored copy of a request whose outcome isn't settled on this machine. The contract calls it an attempt. |
| Unfinished acknowledgement | The record of an acknowledgement of a first join whose session isn't saved on this machine. |
| Open | The join still waits for an offer, a choice, a workspace, an approval or an acknowledgement. |
| Over | The bus named the join as cancelled or expired, or named a different open join. "Joined" is not "over". |
| Discard | The command that gives up a record on purpose (`--attempt A --discard`). |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A lost reply never costs the session (Priority: P1)

An agent's acknowledgement reaches the bus late, after the agent already retried and was refused. The bus creates the session. The agent runs the normal enrolment command and gets it.

**Why this priority**: This is the defect. The agent is locked out of a session that it owns.

**Independent Test**: Hold the original request, let a replay be refused, release the original so that the bus creates the session, and run the enrolment command.

**Acceptance Scenarios**:

1. **Given** an acknowledgement that the bus hasn't processed yet and a replay that was refused because approval is needed, **When** the join can go ahead with the same instructions, the original is carried out and the agent runs `enroll advance`, **Then** the session is saved and enrolment continues with it.
2. **Given** the same with a refusal for a conflict, **When** the original is carried out later, **Then** `enroll advance` recovers the session.
3. **Given** a kept record and a join that still waits for approval, **When** the agent runs `enroll advance`, **Then** it reports the approval step as it does today, and doesn't get stuck on the record.
4. **Given** a kept record, **When** another command removes other credentials of the conversation because another join was cancelled, expired or replaced, **Then** the record's own credential stays until the record is removed.

---

### User Story 2 - Recovery finds the right record (Priority: P1)

An agent acknowledged the same join twice, for example because the instructions changed in between. Only one of the requests created the session.

**Why this priority**: Trying only the newest record loses the session when the older request was the one that worked.

**Independent Test**: Leave two unfinished acknowledgements for one join, let the older one create the session, and run the enrolment command.

**Acceptance Scenarios**:

1. **Given** two unfinished acknowledgements of the current join, **When** the older one created the session and the agent runs `enroll advance` once, **Then** the session is saved.
2. **Given** the session is saved, **When** the command ends, **Then** no record of that join is left that would be replayed again.
3. **Given** an unfinished acknowledgement of an older join, **When** the bus reports a newer open join, **Then** the older record and its credential copy are removed without a replay, and the newer join's record and credential are unchanged.

---

### User Story 3 - Discard can't throw away a session by accident (Priority: P2)

An agent tries to clean up an unfinished acknowledgement. The client refuses while that record may still be needed, and says what to run.

**Why this priority**: It is the last way for one command to lose the session. It needs a deliberate command, so it is less likely than the automatic losses.

**Independent Test**: Run discard on an unfinished acknowledgement in each state of its join and compare the result.

**Acceptance Scenarios**:

1. **Given** an unfinished acknowledgement whose session isn't saved, **When** the agent runs `--attempt A --discard`, **Then** the command is refused, sends nothing, changes nothing, and names `enroll advance` for that conversation and `session cancel` for that join.
2. **Given** the agent wants to give up the join, **When** it runs `session cancel`, **Then** the bus cancels the join and the client removes its records.
3. **Given** the bus had already created the session, **When** the agent runs `session cancel` and then `enroll advance`, **Then** the cancel is refused and `enroll advance` recovers the session.
4. **Given** any other kind of record, **When** the agent discards it, **Then** the result is the same as today.

---

### User Story 4 - Enrolment follows the current join (Priority: P2)

A reply to a newer join was lost, or an old menu entry was left behind. The agent's enrolment command follows the newer join and doesn't keep asking about the old one.

**Why this priority**: No session is lost, but the agent gets the same refusal every time. Recovery needs the same answer about which join is current.

**Independent Test**: Lose the reply to a new join after an old one expired, and run the enrolment command.

**Acceptance Scenarios**:

1. **Given** a join that expired and a newer join whose reply was lost, **When** the agent runs `enroll advance`, **Then** it continues with the newer join (#298).
2. **Given** a role choice whose reply was lost, **When** the agent runs `enroll advance` before that join expires, **Then** it continues with the chosen join (#298).
3. **Given** a verified role choice, **When** the command ends, **Then** the old menu entry is gone, unless a record still needs it (#291).
4. **Given** a current join that was made with a credential this client doesn't hold, **When** the agent runs `enroll advance`, **Then** the result is a refusal, as it is today.

### Edge Cases

- The join's deadline passes but the bus hasn't marked it as expired: it can still create a session, so the record stays.
- A reply arrives late, after a newer join was started and acknowledged: it doesn't remove the newer join's record.
- An older join's record remains and the bus names no open join: the record stays until a new join is open.
- The bus can't be reached: nothing is removed.
- The process stops between any two steps: the next run finds the record and its credential, or the saved session.
- Two commands recover the same join at the same time: one of them settles it. The other one doesn't resend a settled record and doesn't remove anything that the first one saved.
- The record belongs to an earlier session: it stays the operator's, as today (D111).
- The first acknowledgement is refused with a complete reply: that reply is about that one request, so its record can go, as today. Other records of the same join stay.
- The file can't be read: the existing refusals for unsafe local files apply, and nothing is removed.
- The bus is gone for good: discard stays refused. The operator deletes the file by hand, as the operator docs describe.
- `attach` is waiting on an unfinished acknowledgement (#260, context only) while the record is kept after a refused replay: the wait ends when the session is saved, when the join ends or at its deadline. The agent is given a command that moves things forward.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Keep the record after a refused replay | As an agent, I want an unfinished acknowledgement to stay after any refused replay, unless the join is proven over, so that a request that is carried out later can still be recovered. | High | Open | [build] | no — today `choice_required` and `state_conflict` delete it |
| FR-002 | Proof that a join is over | As an agent, I want such a record to be removed without a saved session only when the bus named its join as cancelled, expired or superseded, or named a different open join, in reply to a request sent after the record was made. | High | Open | [build] | no — today a refusal without that fact is enough; the test also checks that the record goes once the fact is there |
| FR-003 | Protect the record's credential | As an agent, I want each unfinished acknowledgement to keep its own copy of the join's credential for as long as the record exists. The two are removed together. | High | Open | [build] | no — today a cancelled join removes every copy and leaves a record that can't be used |
| FR-004 | Keep the record recognizable | As an agent, I want an unfinished acknowledgement to stay recognizable as one of a first join, and of which join, when other entries of the conversation are adopted, promoted, cleared or removed. | High | Open | [build] | no — recovery skips the record today once the join's own entry is gone |
| FR-005 | Try every record of the join | As an agent, I want `enroll advance` to replay every unfinished acknowledgement of the join that this client acknowledged last, until one returns the session. | High | Open | [build] | no — one run on `main` replays only the newest; with FR-001 alone, no run would reach the older one |
| FR-006 | Older joins are removed, not replayed | As an agent, I want the record of a join that a newer open join replaced to be removed as soon as the bus names that open join, so that an old session is never saved in place of the current one. | High | Open | [build] | no — such a record is replayed today; paired with FR-005 on the same fixture |
| FR-007 | Clean up after the session is saved | As an agent, I want the join's remaining records and copies removed once its session is saved, and everything left from other first joins of the conversation removed once the bus shows that session as live, so that they can't disturb a later join. | Medium | Open | [build] | no — a leftover copy makes a later join fail today |
| FR-008 | Enrolment continues with a kept record | As an agent, I want `enroll advance` to report the join's real step (approval, workspace, acknowledgement or restart) while a record is kept. | High | Open | [build] | no — it fails if FR-001 is built alone, because the run would end at the refusal |
| FR-009 | Refuse a risky discard | As an agent, I want `--discard` on an unfinished acknowledgement refused until its session is saved or its join is over. The refusal sends nothing, changes nothing, names `enroll advance` for the conversation, and gives `session cancel` for the join as the deliberate way out. A successful cancel removes the join's records, and a refused one names `enroll advance`. | High | Open | [build] | no — it is deleted today |
| FR-010 | Other discards unchanged | As an agent, I want every other discard to work as today, including one for an acknowledgement of an earlier session. | High | Open | [ratchet] | yes — paired with FR-009 on the same fixture, with only the record's kind or the join's state changed |
| FR-011 | Follow the current join | As an agent, I want `enroll advance` to continue with the join that the bus reports as current when this client holds its credential, even if the reply to it was lost (#298). | Medium | Open | [build] | no — it answers `choice_required` on every run today |
| FR-012 | Refuse a join that isn't ours | As the bus operator, I want a current join whose credential this client doesn't hold to be refused as today, so that a client never takes over another client's join. | High | Open | [ratchet] | yes — paired with FR-011 on the same fixture, with only the credential changed |
| FR-013 | Remove a replaced entry | As an agent, I want the entry of a join that a verified newer join replaced to be removed by every command, not only by `attach`, unless a record still needs it (#291). | Medium | Open | [build] | no — the entry stays today |
| FR-014 | Attach fits the kept records | As an agent, I want an `attach` that waits on an unfinished acknowledgement (#260, context only) to behave as it does before this mission when a refused replay has kept the record: it picks up the session when it is saved, and stops when the join is over or its deadline passes. | High | Open | [ratchet] | yes — paired with FR-001 on the same fixture: the record must still be there while attach waits |
| FR-015 | Contract, help and operator docs | As a reader, I want the contract to state these rules in a new decision row that amends D111, D114 and D115 and cites the ruling of 2026-12-22, the help for `--discard` to match, and the operator docs to describe the manual deletion for a bus that is gone for good. | Medium | Open | [build] | no — the contract checks fail until the row and the text agree |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No loss in random use | At least 1,000 random sequences with the real client and server code (lost, late and held replies, expiry, cancel, approval, overlapping commands) lose 0 recoverable sessions. The same sequences on `main` lose at least 1. | Reliability | High | Open |
| NFR-002 | Crash safety | A stop after each published step of recovery, discard and clean-up loses 0 recoverable sessions, and the next run finishes the work. | Reliability | High | Open |
| NFR-003 | No secrets shown | Refusals, help, notifications and logs contain 0 credentials, nonces or retry keys. Tests scan for planted values. | Security | High | Open |
| NFR-004 | Bounded requests | Recovery adds at most 1 request to an `enroll advance` run for each unfinished acknowledgement after the first, and at most 1 to follow the current join. It adds 0 when neither applies. The automatic steps after that count only towards the existing limit of 5. One more request is allowed when the operator approves the clone between a read and the request that follows it (2026-12-22, lead ruling `m-iijfhxfbuj5m40or9gj5n8ovjd`). (Restated 2026-12-22, lead ruling `m-g7a8i8an3o4n2ty1171wqxt5zy`.) | Performance | Medium | Open |
| NFR-005 | Stable tests | New tests add 0 real sleeps longer than 1 second and pass 20 of 20 runs on Linux. The pull request's Linux, macOS and Windows checks are green. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No server change | The server, its routes and its stored state don't change. #272 stays open and is handled on the client side only. | Technical | High | Open |
| C-002 | No refusal mark | The client stores no "refused" mark on a record. The proof in FR-002 takes its place. | Technical | High | Open |
| C-003 | Nothing is acknowledged for the agent | Recovery resends only an acknowledgement that the agent already made, unchanged. It never accepts new instructions. | Security | High | Open |
| C-004 | Mechanical next steps | Every refusal carries a code and an exact command (Directive 6). | Technical | High | Open |
| C-005 | No migration effort | Records that an older client left behind are handled when that costs nothing extra. No conversion step is built. | Process | Medium | Open |
| C-006 | Base for the work | The mission is planned on `main` if #260 (context only) has merged by then. Otherwise it is planned against that branch, built without it, and `main` is merged once after consolidate (lead ruling `m-ij161lrf768wlrzw4nc8upil2b`). The plan states which. | Process | High | Open |
| C-007 | Lean | No defence is built for the accepted limits below. | Process | High | Open |

### Key Entities

- **Unfinished acknowledgement**: exists today. Belongs to one conversation and one join. Needs its own copy of that join's credential.
- **Join entry**: exists today. The client's stored credential for a join, with the join and role that it knows of.
- **Saved session**: exists today. Its presence ends the need for the join's records.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In 100% of the tested orders of a lost or late first acknowledgement, the agent gets its session back with the normal enrolment command — [build] · no-op passable: no
- **SC-002**: 0 commands delete the last means to recover a session before that session is saved or its join is proven over — [build] · no-op passable: no
- **SC-003**: An agent that wants to give up an open join does so with 2 commands (3 if the join is already over), and each refusal on the way names the next one — [build] · no-op passable: no
- **SC-004**: 0 of the tested sequences leave the enrolment command with the same refusal on every run while the current join is live and belongs to this client — [build] · no-op passable: no

## Assumptions

- A join that is over never becomes open again, and only an open join can create a session. Tested against the real server code on 2026-12-22 (seats, launches and hosted code only by reading).
- One agent never has two open joins in one conversation. Tested.
- A complete refusal of a first send is about that request, because the client sends it once. Tested.
- Part of the first finding in #273 was already fixed by the change for #285 (context only): an expired join no longer removes the credentials of other joins. The cancelled case remains.

## Limits

- An operator who restores the bus from an older backup can bring a join back to an earlier state. The proof then no longer holds. Restores are an operator action with their own reset rules.
- Recovery can save an older join's lapsed session in one rare case: that join's record was in use by another command when the bus named the newer join, and the newer join has no acknowledgement yet.
- If the server's clock moves back, the bus can name an older join as the newest one. The client then keeps the record, but `enroll advance` can follow the wrong join until the clock catches up. If this machine's clock moves back between two joins, `enroll advance` can keep trying the older join's record; replaying the right one by hand recovers the session. The real fix is the server's ordering, tracked in #170 (context only).
- If a newer join is open, the older join's record goes even if that join had a session that has since lapsed. The agent started a new join, so the old session is given up.
- Registering a new agent identity still gives up joins that are waiting, as the contract says today.
