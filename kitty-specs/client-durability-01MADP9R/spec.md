# Mission Specification: Client durability follow-ups

**Mission Branch**: `kitty/mission-client-durability-01MADP9R` (target `fix/client-durability`, PR into `main`)
**Created**: 2026-12-22
**Status**: Draft
**Input**: agent-bus#277 and agent-bus#278, both found in the plan review of agent-bus#274. The project lead confirmed the scope and intent on 2026-12-22 (request m-wo340suc44t8j2x5wgvh16pogf, reply m-efoo9gadryqluoeyva27b33dnh) and then added agent-bus#283 (m-sd9zz5szt3wsco0cfy4bwne5zp).

## Summary

The client keeps credentials, recovery records and new secrets in local files. In a few cases it says a save is done when a power loss could still undo it, accepts a credential whose save was never confirmed, or points to a recovery record it has already deleted. It also lets an operator overwrite the client's own files with a new secret.

After this mission, a save that the client reports as done survives a power loss. A failed save doesn't cost a credential. The client only offers a recovery record that is still there.

Two commands that overlap can also lead to a recovery record being deleted after the bus has acted on it.

These cases were found by reading the code. None has been seen in use. The overlap was reproduced in a test.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Keep a renewed credential after a failed save (Priority: P1)

A seat renews its credential. The new credential is written, but the disk reports an error before the save is confirmed. The seat runs the recovery command it was given. The client confirms the save before it deletes the recovery record.

**Why this priority**: Without this, a power loss after the recovery brings back the old, revoked credential, and the new one is gone.

**Independent Test**: Make the confirmation of the credential save fail once, then recover the attempt. The recovery confirms the save before it deletes the record. If confirmation fails again, the record is still there.

**Acceptance Scenarios**:

1. **Given** a renewal whose new credential is in place but unconfirmed, **When** the seat recovers the attempt and confirmation succeeds, **Then** the command succeeds and the record is deleted only after the confirmation.
2. **Given** the same renewal, **When** confirmation fails again, **Then** the outcome is still uncertain, the record is kept, and the same recovery command can be run again.
3. **Given** a registration, a join or an operator credential in the same position, **When** the command is recovered or run again, **Then** the same rule holds.

---

### User Story 2 - Don't lose a newly issued secret (Priority: P1)

An operator issues a registration secret to a file. The client deletes its own copy of the secret only when the file is certain to survive a power loss.

**Why this priority**: The client's copy is the only other one. If both are lost, the operator has to issue a new secret.

**Independent Test**: On Windows, keep the destination file open in another program and issue a secret to it. The client doesn't report success, keeps its own copy, and completes when the attempt is recovered after the file is closed.

**Acceptance Scenarios**:

1. **Given** a destination that another program holds open on Windows, **When** the secret can't be saved durably within the time limit, **Then** the outcome is uncertain, the old file is unchanged, the client's copy is kept, and the command returns the recovery command.
2. **Given** a secret file that is already in place from an earlier attempt, **When** the attempt is recovered, **Then** the client confirms that the file is saved before it deletes the recovery record.

---

### User Story 3 - Refuse to overwrite the client's own files (Priority: P1)

An operator names a file inside the client's own config or state folder as the destination for a new secret. The client refuses before it sends anything, says why, and names an allowed kind of place.

**Why this priority**: Today, naming the credential store as the destination destroys every stored credential.

**Independent Test**: Issue a secret to the credential store, to a recovery record, and to a new file in each folder, by the plain path and through a link. Each is refused, nothing is sent, and every client file is unchanged.

**Acceptance Scenarios**:

1. **Given** a destination inside the client's config or state folder, **When** the operator issues a secret, **Then** the client refuses, nothing is sent, no attempt is recorded, and the reply says why and where to put the file instead.
2. **Given** a destination that reaches one of those folders through a link or a different letter case, **When** the operator issues a secret, **Then** the result is the same.
3. **Given** a recorded attempt whose destination now leads into one of those folders, **When** it is recovered, **Then** the client gives the same refusal, sends nothing, overwrites nothing and keeps the attempt.
4. **Given** a destination in any other folder that passes today's checks, **When** the operator issues a secret, **Then** it works as it does today.

---

### User Story 4 - Never point to a deleted recovery record (Priority: P2)

A command succeeds, but the client can't finish its own clean-up after deleting the recovery record. The command reports success.

**Why this priority**: No credential is lost, but today the agent is told that the outcome is unknown and is given a command that can't work.

**Independent Test**: Make the clean-up after the record's deletion fail. The successful command reports success with no recovery command, and the leftover entry goes away at a later save.

**Acceptance Scenarios**:

1. **Given** a command that succeeded and whose result is saved, **When** clean-up fails after the recovery record is deleted, **Then** the command reports success and offers no recovery command.
2. **Given** an operator who discards an attempt, **When** the discard fails partway, **Then** running the same discard command again finishes it, and no leftover entry stays for good.

---

### User Story 5 - Two commands don't delete each other's evidence (Priority: P2)

One command saves its recovery record. Before it goes on, a second command finds the record, sends the request and crashes. The first command must not delete the record. *(added 2026-12-22, agent-bus#283)*

**Why this priority**: For a first join's acknowledgement, the record is the only way to recover the session. It takes an overlap and a crash at one moment.

**Independent Test**: Start a second recovery as soon as the first command's record is visible. It waits until the first command is finished.

**Acceptance Scenarios**:

1. **Given** a command that has saved its record, **When** another process tries to recover that record, **Then** it waits for the first command and sends nothing before then.
2. **Given** an enrolment that recovered an acknowledgement and got a definite refusal, **When** another process recovers the same record, **Then** it can't run between the refusal and the deletion of the record.

### Edge Cases

- Discarding an attempt must not remove a join that is still waiting for approval, even if the attempt was a later poll of that join. *(widened 2026-12-22, plan review)*
- Deleting the recovery record may itself be unconfirmed: the record is gone from the folder but could reappear after a power loss. The client's copy of the secret stays until the deletion is confirmed.
- An old join candidate is retired because its recovery record is absent: the absence is confirmed first. If it can't be confirmed, the candidate is kept.
- If a recovery is refused because its destination now leads into a client folder, that attempt can't be pointed elsewhere. The operator corrects the folder, or discards the attempt and issues a new secret.
- A power loss, a disk that reports a false success, and a program running as the same user are not simulated or defended against here.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Durable secret file | As an operator, I want `identity issue` to report success only when the secret file will survive a power loss, so that the client never drops the last safe copy. | High | Open | [build] | no |
| FR-002 | Durable recovery proofs | As a seat, I want the proof that recovery depends on to be saved durably before the request is sent, so that an interrupted registration, renewal or acknowledgement can be recovered. | High | Open | [build] | no |
| FR-003 | Confirm a credential that is already in place | As a seat, I want the client to confirm the saved credential store before it accepts a credential already in it and deletes the recovery record, so that a replay after a failed save can't lose the credential. This covers renewal, registration, join and acknowledgement. | High | Open | [build] | no |
| FR-004 | Confirm an operator credential that is already in place | As an operator, I want installing the operator credential again to confirm the save, so that success means it is saved. | Medium | Open | [build] | no |
| FR-005 | A secret file already in place is confirmed | As an operator, I want recovery of an issued secret to rely on the existing file only if it was confirmed, so that the secret isn't lost. FR-001 gives this: the client's copy is dropped only after a confirmed save. *(amended 2026-12-22, plan review)* | High | Open | [folded] | yes, satisfied by FR-001 |
| FR-006 | Confirm that a recovery record is gone | As a seat, I want a join candidate retired only when the deletion of its recovery record is confirmed, so that a record that reappears still has its secret. | Medium | Open | [build] | no |
| FR-007 | Refuse the client's own folders | As an operator, I want `--secret-out` refused for any path inside the client's config or state folder, with links and letter case resolved, before anything is sent or recorded, so that I can't destroy my credentials. | High | Open | [build] | no |
| FR-008 | Refuse on recovery too | As an operator, I want the same check when an attempt is recovered, before anything is sent, with the attempt kept, so that a folder changed since then can't cause the overwrite. | Medium | Open | [build] | no |
| FR-009 | The refusal explains itself | As an operator, I want that refusal to say why the path is refused and to name an allowed kind of place, so that I can correct the command without looking anything up. | High | Open | [build] | no |
| FR-010 | Other destinations still work | As an operator, I want every other destination that is accepted today to stay accepted, so that the check blocks only the client's folders. | High | Open | [ratchet] | yes, paired with FR-007 on the same fixture |
| FR-011 | Success stays success after failed clean-up | As a seat, I want a command whose result is saved to report success when only clean-up failed, so that I'm not given a recovery command for a deleted record. | High | Open | [build] | no |
| FR-012 | A failed discard can be finished | As an operator, I want to run the same discard again after it fails partway, so that no entry is left behind for good. | Medium | Open | [build] | no |
| FR-013 | The secret outlives its record | As a seat, I want the client's copy of a secret kept until the deletion of its recovery record is confirmed, so that a record that reappears can still be recovered. A discarded record is the exception, see FR-014. | High | Open | [ratchet] | yes, paired with FR-011 on the same fixture |
| FR-014 | A discarded attempt can't be sent again | As an operator, I want a discard to mark the record before it removes anything, so that a record that reappears is only cleaned up and never sent. *(added 2026-12-22, plan review)* | High | Open | [build] | no |
| FR-015 | A record can't be recovered while its command runs | As a seat, I want a command to hold its recovery record's lock from before the record is visible, so that no other process can send it and crash unnoticed. *(added 2026-12-22, agent-bus#283)* | High | Open | [build] | no |
| FR-016 | Enrolment settles under the same lock | As a seat, I want enrolment to recover an acknowledgement and delete its record under one lock, so that it can't delete a record that another process is using. *(added 2026-12-22, plan review)* | Medium | Open | [build] | no |
| FR-017 | Registration keeps a pending renewal | As a seat, I want registering again to keep the new credential of a session renewal whose reply was lost, so that the session can still be recovered. *(added 2026-12-22, plan review; lead ruling m-l0hutxoex6bmjlh2xf1swgqr26)* | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Bounded wait | A save blocked by another program on Windows gives up within 3 seconds. | Performance | Medium | Open |
| NFR-002 | No secret in output | 0 replies, refusals or messages added by this mission contain a secret or its hash. | Security | High | Open |
| NFR-003 | No added requests | The mission adds 0 bus requests to any command. | Performance | Medium | Open |
| NFR-004 | Proven red first | Each [build] requirement has at least 1 test that fails before the change and passes after it. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Order of clean-up | The recovery record is still deleted before the client's copy of the secret. That order protects the secret if the record reappears. A discard is the exception: its record is first marked as discarded, so nothing needs the secret again. *(amended 2026-12-22)* | Security | High | Open |
| C-002 | Build on #279 | Use the durable save that #279 already uses. Add no second one. | Technical | High | Open |
| C-003 | Start after #281 | Implementation is based on `main` after agent-bus PR #281 is merged, because both change the same file. | Scope | High | Open |
| C-004 | Freeze | A change to frozen contract text is recorded as freeze row D115, with the affected text and vectors. | Governance | High | Open |
| C-005 | Fix forward, stay lean | No compatibility path for older clients. Rare cases get a one-line note, not code. One owning test per behaviour. | Governance | High | Open |
| C-006 | Out of scope | Seat start proofs, hosted journals, the nonce file, the policy cache and launch files; acknowledgement record retention (see #273); same-user tampering (see #119). A credential loss found in one of these is filed separately. | Scope | High | Open |

### Key Entities

- **Credential store**: the client's file of operator, base and session credentials, and of pending entries.
- **Pending entry**: the client's copy of a new secret, kept until its result is saved.
- **Recovery record (attempt)**: the local record of a write that can be recovered or discarded by its reference.
- **Recovery proof**: a small file that shows which credential an attempt was going to replace.
- **Secret file**: the file named by `--secret-out`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After one failed confirmation and a recovery, 0 of the covered credentials can be lost to a power loss: every recovery record is deleted only after a confirmed save. — [build] · no-op passable: no
- **SC-002**: 100% of `--secret-out` paths inside the client's two folders are refused with 0 requests sent and 0 client files changed. — [build] · no-op passable: no
- **SC-003**: 0 replies offer a recovery command for a record that the client has deleted. — [build] · no-op passable: no
- **SC-004**: An operator can correct a refused destination from the refusal alone, with 0 lookups. — [build] · no-op passable: no

## Assumptions

- **A-1**: The whole of both folders is refused, not a list of file names. The lead chose this on 2026-12-22 (decision 01MADPAVMB9YK4S54NYDAZB3PW). An operator can no longer keep a registration file there. The plan checks the test layouts for this.
- **A-2**: On Linux and macOS a save is confirmed by flushing its folder. On Windows a failed durable save leaves the old file in place, so there is nothing to confirm later.
- **A-3**: A destination held open on Windows for more than the time limit is reported as an uncertain outcome, and recovery completes it.

## Dependencies

- agent-bus PR #279 (merged) provides the durable save. agent-bus PR #281 must merge before implementation starts.
