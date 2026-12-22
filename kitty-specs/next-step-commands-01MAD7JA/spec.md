# Mission Specification: Complete next-step commands

**Mission Branch**: `kitty/mission-next-step-commands-01MAD7JA` (target `feat/next-step-commands`, PR into `main`)
**Created**: 2026-12-21
**Status**: Draft
**Input**: agent-bus#258, and findings 7 and 9 of the [Directive 6 review](../../docs/reviews/directive-6-2026-12-21.md). Scope and intent were confirmed by the project lead on 2026-12-21 (messages m-9xy22pofystl16wsjsyob34rww and the reply m-v3sieseknc04hfbkmdbpmjic8w).

## Summary

When the bus refuses a request or wakes a seat, it often names the command to run next. Some of those commands leave out required options, so the agent has to find ids the bus has just looked up. After a membership change, the bus suggests a command that deletes the record of an uncertain write, which the skill tells agents not to run.

After this mission, a returned command carries every required option. Values the bus knows are filled in. A value that needs the agent's judgment appears as a named placeholder from one short list. The bus no longer suggests discarding an uncertain write.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run the returned command without looking anything up (Priority: P1)

A seat uses the wrong command for a message. For example, it acknowledges a work request instead of beginning it. The refusal names the right command with the seat's conversation and the message's own ids already in it. The seat runs that command.

**Why this priority**: This is the main defect. Each missing option costs the agent an extra read or a guess, and a wrong guess can act on the wrong message.

**Independent Test**: Cause each refusal listed in FR-001 to FR-005, take the command from the reply, replace any declared placeholder with a valid value, and run it from the same conversation. It is accepted as a valid command and acts on the intended delivery, request or message.

**Acceptance Scenarios**:

1. **Given** a seat with a pending work request, **When** it acknowledges that delivery as an ordinary message, **Then** the refusal's command begins work on that delivery from that conversation, and it runs exactly as returned.
2. **Given** a seat that has begun a work request, **When** it replies to the request as if it were discussion, **Then** the refusal's command finishes that request, with the conversation and request filled in, the body read from standard input, and only the outcome left as a placeholder.
3. **Given** a seat using the wake channel's reply tool on a project message, **When** the tool refuses, **Then** the command replies to a message from that conversation and has every required option.
4. **Given** a lead that sends a message of kind `request`, **When** the bus refuses the kind, **Then** the command is the assignment command with every required option.
5. **Given** a seat that puts a program address in a project send, **When** the bus refuses it, **Then** the command is a program send with the conversation, program and kind filled in.

---

### User Story 2 - Keep the evidence of an uncertain write (Priority: P1)

A seat's write had an unknown outcome. The seat's membership then changed, and it retries the saved attempt. The bus refuses, as it does today. It now says that the operator has to reconcile the attempt, and it doesn't offer a command that deletes the record.

**Why this priority**: Following the bus's current suggestion destroys the only local evidence of a write that may have happened.

**Independent Test**: Replay a saved attempt under a new membership. Check the reply, then check that the attempt record still exists and is still pending.

**Acceptance Scenarios**:

1. **Given** an uncertain write saved under an earlier membership, **When** the seat replays it under a new one, **Then** the refusal is `not_member` with reason `membership_changed`, names the operator as the one to act, carries the attempt id, and has no command.
2. **Given** that refusal, **When** the seat takes no further action, **Then** the attempt is still recorded as pending reconciliation and nothing was sent to the bus.
3. **Given** the operator has reconciled the attempt, **When** the discard option is run deliberately, **Then** it still removes the attempt as it does today.

---

### User Story 3 - Read the right inbox after a wake (Priority: P2)

A seat is woken by the hint that new deliveries are pending. The hint contains the complete read command for the seat's own conversation.

**Why this priority**: It affects every project wake, but the seat usually knows its conversation already.

**Independent Test**: Deliver a project message to an attached seat and run the command in the hint exactly as written.

**Acceptance Scenarios**:

1. **Given** an attached seat, **When** a project delivery wakes it, **Then** the hint's read command includes that seat's conversation and runs exactly as written.
2. **Given** a joined seat, **When** its project's instructions change, **Then** the notice's inspect command includes that seat's conversation and runs exactly as written, and the notice has no finished acknowledge command.

---

### User Story 4 - Incomplete commands can't come back (Priority: P2)

A maintainer adds or changes a returned command and leaves out a required option. The test suite fails and names the command.

**Why this priority**: The review found five incomplete commands that had been added over time. Without a check, more will follow.

**Independent Test**: Remove a required option from one returned command and run the suite. It fails and names that command.

**Acceptance Scenarios**:

1. **Given** the set of commands the bus returns, **When** the suite runs, **Then** each one is parsed by the same grammar the command line uses, after declared placeholders are replaced.
2. **Given** a returned command with an undeclared placeholder, **When** the suite runs, **Then** it fails and names the command.

### Edge Cases

- A single acknowledgement names several deliveries and one is a work request: the command names the delivery that caused the refusal.
- The caller tries to reply to a request it wasn't sent: the refusal stays as it is today, with no command, so no request id is confirmed to a session that can't see it.
- A send of kind `request` is addressed to exactly one session: that session is filled in as the assignee if it is another current session in the caller's project. Anything else leaves `<assignee>`, and an unknown session looks the same as a hidden one.
- The caller's own subject and body are never copied into a returned command.
- A project send mixes a program address with other addresses: the command names the program and leaves out the other addresses.
- The refused reply on the wake channel has no message id the bus can trust: see A-3.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Begin-work command is complete | As a seat, I want the refusal for acknowledging a work request to name the begin command with my conversation and that delivery, so that I can run it as returned. | High | Open | [build] | no |
| FR-002 | Finish-work command is complete | As a seat, I want the refusal for replying to a work request to name the finish command with my conversation, that request, the `<outcome>` placeholder and the body from standard input, so that only my judgment is left to add. | High | Open | [build] | no |
| FR-003 | Channel reply command is complete | As a seat, I want the wake channel's reply refusal to name the reply command with my conversation and every other required option, so that I don't have to look up its form. | High | Open | [build] | no |
| FR-004 | Wrong-kind commands are complete | As a sender, I want the refusal for a kind that can't be sent to name the assignment or reply command with every required option, so that I can move straight to the right operation. | High | Open | [build] | no |
| FR-005 | Program-send command is complete | As a sender, I want the refusal for a program address in a project send to name the program send with my conversation, the program, my kind and the body from standard input, so that I can resend it correctly. If the send was tied to a request or commitment, there is no command, because a program send would show a private message to everyone in the program. If a program can't publish my kind, the command is the one for that kind, or none. *(amended 2026-12-21, review findings 2 and 4)* | Medium | Open | [build] | no |
| FR-006 | Wake hint is complete | As a seat, I want the pending-deliveries hint to include my conversation in its read command, so that I can run it as written. | Medium | Open | [build] | no |
| FR-007 | No discard suggestion after a membership change | As a seat, I want the `membership_changed` refusal to return no command, name the operator as the one to act, and show the attempt id in both the JSON and the plain-text output, so that I don't delete evidence by following the bus and can tell the operator which attempt it is. *(amended 2026-12-21, review finding 7)* | High | Open | [build] | no |
| FR-008 | The attempt and the discard option are unchanged | As an operator, I want the attempt to stay pending after that refusal and the discard option to keep working, so that I can still reconcile and clear it. | High | Open | [ratchet] | yes, paired with FR-007 on the same fixture |
| FR-009 | One declared placeholder list | As a maintainer, I want every placeholder for agent judgment to come from one short list, so that the skill text can refer to it instead of repeating it. | Medium | Open | [build] | no |
| FR-010 | Returned commands are checked against the grammar | As a maintainer, I want the suite to parse every returned command with the real command-line grammar and to fail on a missing required option or an undeclared placeholder, so that this defect can't return unnoticed. | High | Open | [build] | no |
| FR-011 | Skill text matches | As an agent, I want the skill to drop its warning about the offered discard and to say what a placeholder means, so that the skill and the bus agree. | Medium | Open | [build] | no |
| FR-012 | Project instruction notice names the full inspect command | As a seat, I want the notice that my project's instructions changed to give the inspect command with my conversation, and to tell me to acknowledge only after reading, so that I can run it as written. It carries no finished acknowledge command. *(added 2026-12-21, lead ruling m-28bjz3ddnoli385275d9bnppth)* | Medium | Open | [build] | no |
| FR-013 | Enrolment keeps an earlier session's attempt | As an operator, I want enrolment to leave an uncertain acknowledgement from an earlier session in place, so that enrolling again doesn't delete the evidence that FR-008 keeps. *(added 2026-12-21, review finding 1)* | High | Open | [build] | no |
| FR-014 | Removal preview keeps the caller's identity | As a lead, I want the command after a stale removal approval to include my conversation, so that the preview runs as me and not as the operator. An operator's own command is unchanged. *(added 2026-12-21, review finding 3)* | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No new disclosure | 0 returned commands contain caller-supplied subject or body text, a credential, a server path, or an id the caller couldn't already read. | Security | High | Open |
| NFR-002 | No added requests | A refusal or wake hint causes 0 additional bus requests compared with today. | Performance | Medium | Open |
| NFR-003 | Small list | The declared placeholder list for agent judgment has at most 5 entries. | Maintainability | Low | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Frozen contract | The `membership_changed` text is frozen, so its change is recorded as freeze row D111, and the affected contract text and vectors change with it. | Governance | High | Open |
| C-002 | Mission B's scope | The `session_expired` next step, and passing the server's command through attach and the wake workers, belong to mission B (seat-lifecycle-resume). The shared attempt helper keeps its signature, so that mission B can build on it. | Scope | High | Open |
| C-003 | D6 foundations' scope | The warning command field and the stale-acknowledgement surfaces it covers belong to D6 foundations (see #257). | Scope | High | Open |
| C-004 | Directive 6 | The bus fills in what it knows. Only real judgment is left to the agent, and no rule is added to the skill in place of a returned value. | Governance | High | Open |
| C-005 | Operator placeholders stay | Commands for the operator keep their existing placeholders, such as the bus root and workspace. Filling in the root would show a server path to a session. | Security | High | Open |
| C-006 | Lean rule | One owning test per behaviour, and no handling for rare cases beyond a one-line note. | Governance | Medium | Open |

### Key Entities

- **Returned command**: the command line in a refusal's next step, or in the wake hint, that tells the reader what to run next.
- **Placeholder**: a named gap in a returned command, such as `<outcome>`, that only the agent can fill.
- **Attempt**: the local record of a write whose outcome is uncertain. It is evidence until the operator reconciles it.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the returned commands in FR-001 to FR-006, FR-012 and FR-014 are accepted by the command line once declared placeholders are replaced, with 0 missing required options. — [build] · no-op passable: no
- **SC-002**: A seat needs 0 extra lookups to find an id that the bus used in producing the refusal, except as noted in A-3. — [build] · no-op passable: no
- **SC-003**: 0 replies suggest discarding an attempt. — [build] · no-op passable: no
- **SC-004**: Removing any one required option from a covered command makes the suite fail and name that command. — [build] · no-op passable: no

## Assumptions

- **A-1**: Values that need judgment are shown as `<outcome>`, `<assignee>` and `<subject>`. The lead chose this on 2026-12-21 (decision 01MAD7JQPG4NPAANK007G6NBQD) over returning no command.
- **A-1a**: Placeholders are shown in single quotes, such as `'<outcome>'`. Without quotes, a shell reads `<` and `>` as file redirections and can create a stray file. *(2026-12-21, review finding 5)*
- **A-2**: The message plan read returns the form of a command, not a next step. It is out of scope.
- **A-3**: Where the message to reply to isn't known to the bus at the point of refusal (FR-003, and the reply case of FR-004), the message id is also a declared placeholder. The plan settles its name and checks whether the id is available.
- **A-4**: The `not_member` text is shared by every use of that code and doesn't change here. The reason, the named operator and the absent command carry the difference.
- **A-5**: The project-scope "instructions changed" notice (finding 6) is in scope as FR-012, by lead ruling on 2026-12-21 (m-28bjz3ddnoli385275d9bnppth). The acknowledge command comes from the inspect reply, which D6 foundations adds. The program-scope notice already embeds a finished acknowledge command; it stays as it is and is noted for D6 foundations.

## Dependencies

- Mission B and D6 foundations change some of the same files in different places. Whoever lands second rebases, and the vector file lists are exchanged when the plan is written.
- The grammar-check helper is shared with mission B, which reuses it if it is on `main` by then.
