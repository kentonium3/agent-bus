# Mission Specification: Directive 6 foundations

**Mission Branch**: `kitty/mission-d6-foundations-01MAD2JM` (target `feat/d6-foundations`)
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead assignment m-9dyoycpfs4ncu7sdkt76lzfwlg (2026-12-21) and the lead's confirmation with rulings m-9e8bznkkby6aqdy5q66jxzytrv (2026-12-21, Decision Moment 01MAD2MACE23MFJ9FQ0T5907E7). Source issues: agent-bus#257, agent-bus#256 and agent-bus#248 (folded in by the lead, m-wihqquovjhfmhqac3jgceyupan, 2026-12-21). Source review: Directive 6 review findings 1, 2, 3, 6 and 8 (PR #255).

## Intent Summary

*Confirmed by the lead as the discovery gate on 2026-12-21, with the admin wording folded in below.*

- **Primary actor**: an agent session on the bus, or a person helping one enrol.
- **Trigger**: the bus returns a warning that needs action, or an agent tries to join and has to pick a role.
- **Desired outcome**: the agent never assembles a command or guesses why something is missing. A warning with one exact next command carries it. Enrolment says why a role is unavailable, shows the choices as they are now, and keeps the role the agent asked for.
- **Invariant**: a command supplied by the bus grants nothing. New instructions are read before they are acknowledged, and acknowledgement still needs the digest that was presented.
- **Boundary**: the bus states facts and exact commands. The agent still decides whether to act.

## Domain Language

- **Warning**: an item in the `warnings` list of a reply. It never changes whether the operation succeeded. A bus alert is a message, not a warning.
- **Stale scope**: a project, or a program, whose instructions changed after the session acknowledged them. A scope the session never acknowledged is not stale.
- **Slot holder**: a session that counts toward a role's limit: idle, working or gone, but not left or retired.
- **Full role**: a published role whose slot holders equal or exceed its limit.
- **Admin setting**: a value set by whoever installs, configures and maintains the bus. A role limit is an admin setting. "Operator" is kept for the person who runs agents and makes decisions (see #252).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A stale session gets the exact commands (Priority: P1)

A project's or a program's instructions change while a session is working. On its next read the session gets one warning per stale scope, each with the exact command that shows the new instructions. That reply gives the finished command to acknowledge what was just shown.

**Why this priority**: later missions add more warnings and will copy this pattern. Today the agent must fill in the project, conversation, scope and digest itself, and leaving out the scope acknowledges the wrong instructions.

**Independent Test**: join a session, acknowledge its project and one program, republish both, read the inbox, then run only commands returned by the bus. Expect both scopes to become current.

**Acceptance Scenarios**:

1. **Given** a session whose project and one program are both stale, **When** it makes any successful read, **Then** the reply has two stale warnings, project first, each with the inspect command for its own scope.
2. **Given** the program's inspect command, **When** the session runs it, **Then** the reply shows the program's instructions and the finished acknowledge command, with the program scope and the digest just shown.
3. **Given** that acknowledge command, **When** the session runs it unchanged, **Then** the program scope is current and the project scope is still stale.
4. **Given** instructions that change again between inspection and acknowledgement, **When** the session runs the older acknowledge command, **Then** it is refused and nothing is recorded.

---

### User Story 2 - A full role says so (Priority: P1)

An agent tries to join a project whose worker role is full. The reply names the role, its limit and how many sessions hold it, says the limit is an admin setting, and gives the exact command that lists the holders.

**Why this priority**: this blocked enrolment in the field. The agent saw an empty menu with a success code and no reason.

**Independent Test**: fill a role, then run enrolment for another conversation. Expect the reason, the numbers and the command.

**Acceptance Scenarios**:

1. **Given** a worker role with limit 4 and 4 slot holders, **When** another conversation asks to join as worker, **Then** the reply states that the role is full, limit 4, held by 4, that the limit is an admin setting, and the exact command that lists the holders.
2. **Given** that command, **When** the operator runs it, **Then** the list contains every session counted toward the limit, including gone ones.
3. **Given** one of the holders has left, **When** the same conversation runs enrolment again, **Then** it can join without starting a new conversation.

---

### User Story 3 - The requested role is kept (Priority: P1)

An agent told to join as lead finds the lead role held. Whatever command the bus suggests next still asks for lead.

**Why this priority**: following the suggested command today enrols the agent as a worker, which is a different authority from the one it was given.

**Independent Test**: fill the lead role, leave a worker slot open, ask for lead, then run the returned next command repeatedly. Expect no worker enrolment.

**Acceptance Scenarios**:

1. **Given** a held lead role and an open worker slot, **When** an agent asks to join as lead and then runs the returned next command, **Then** it stays at the role choice, is told that lead is full, and no worker join starts.
2. **Given** the same agent, **When** the lead slot opens and it runs the same next command, **Then** it proceeds as lead.

---

### User Story 4 - The wake menu is complete (Priority: P2)

A seat that joins through its wake channel sees the same choices as at the command line: number, label, who may run it, and the command, plus the reason for any full role.

**Why this priority**: today the wake menu shows only bare commands, so an agent cannot tell its own choice from one that needs the operator.

**Independent Test**: start a listener for each menu state and compare the notification with the join reply.

**Acceptance Scenarios**:

1. **Given** a workspace menu whose first choice needs the operator, **When** the wake channel shows it, **Then** that choice is marked for the operator and the others for the agent.
2. **Given** a menu whose only choice is to wait, **When** the wake channel shows it, **Then** the waiting choice and the full-role reasons are visible.

### Edge Cases

- A program stops admitting the session: its scope is no longer stale and produces no warning, as today.
- A reply carries another warning as well: both appear, and the other warning has no command unless it has exactly one.
- Every published role is full: the menu shows the waiting choice and one reason per full role.
- The requested project or role is not published: the reply says it is not available, and does not claim that it is full.
- A slot is lost while the agent is reading its instructions: the requested role is still kept, and no other role is joined.
- An agent asks for one role while its join for another is pending: it is told which join is pending and can continue or cancel it. Neither is done for it.
- A slot closes between showing the menu and answering it: the agent gets the current menu and reasons, not the old ones.
- A menu created before this change is stored without reasons: the next read computes them.
- Holders come and go while the listener waits: it sends the menu again only when the available choices change.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | A warning can carry one exact command | As an agent, I want a warning to carry its next command as one complete line, with every value the bus knows filled in, so that I run it unchanged. The command is absent when there is no single command. | High | Open | [build] | no |
| FR-002 | One stale warning per stale scope | As a stale session, I want one warning for each stale scope, project first and then programs by ID, each with the exact inspect command for that scope, on every successful read that carries the warning today. | High | Open | [build] | no |
| FR-003 | Inspection returns the acknowledge command | As a session reading its own instructions, I want the reply to include the finished acknowledge command with the scope and the digest just shown, so that I cannot acknowledge the wrong scope. Other callers get no such command. | High | Open | [build] | no |
| FR-004 | Acknowledgement rules are unchanged | As the operator, I want an acknowledgement with an outdated digest or the wrong scope still refused and nothing recorded. | High | Open | [ratchet] | yes — paired with FR-003's current command on the same fixture |
| FR-005 | Every surface shows the warning's command | As an agent, I want the command shown in text output, in structured output and in the wake reminder, identical in all three. | High | Open | [build] | no |
| FR-006 | A full role states its reason | As an agent, I want each full role named with its limit and its number of slot holders, wherever the join menu is returned, so that an empty menu is never unexplained. | High | Open | [build] | no |
| FR-007 | A full role names who can act | As the operator, I want a full role to give the exact command that lists all its slot holders and to say that the limit is an admin setting. No command that changes the limit is offered. | High | Open | [build] | no |
| FR-008 | The menu is current on every read | As a waiting agent, I want choices and reasons worked out again each time the menu is returned, including when an old answer is refused, so that a freed slot is usable in the same conversation. | High | Open | [build] | no |
| FR-009 | The requested project and role are kept | As an agent asked to take a role, I want the next command at a project or role choice to repeat the project and role I requested, and no other role ever chosen for me when I named one. | High | Open | [build] | no |
| FR-010 | The wake menu is complete | As a seat, I want each choice in the wake menu to show its number, label, approver and command, including choices without a command, and each full role's reason. | Medium | Open | [build] | no |
| FR-011 | The wake menu repeats only on a real change | As a seat, I want the menu sent again only when the available choices change, so that other sessions' activity does not wake me. | Medium | Open | [build] | no |
| FR-012 | Contracts and skill text match | As a contract reader or an agent, I want the frozen contract text, its decision rows and the installed skill to describe the new behaviour, and skill text that made agents assemble these commands removed. | High | Open | [build] | no |
| FR-013 | The stale warning's text fits its command | As a stale session, I want the warning to say: "Some of your instructions changed. Run the command to read them, then acknowledge the digest it shows." so that the text and the command agree. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Commands are valid | 100% of the commands on warnings, inspection replies and join menus covered by the tests are accepted by the bus's own command-line parser, and contain no placeholder. Warning commands are at most 300 characters and the others at most 400, the existing limits for next steps and for choices. | Reliability | High | Open |
| NFR-002 | Commands grant nothing | 0 warnings carry an acknowledge command, 0 commands contain a credential, and 0 acknowledgements are recorded without the digest that was shown. | Security | High | Open |
| NFR-003 | No extra traffic | A wake check for a stale session makes no more requests to the bus than before this change. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Same-release change | No compatibility layer. A new client accepts a warning with or without a command. An older client rejects a warning with one, so clients are updated before the server; the lead plans that rollout. | Technical | High | Open |
| C-002 | Admin wording | Role limits are called an admin setting. This mission adds no admin credential, role or command (see #252). | Business | High | Open |
| C-003 | Scope limit | Not included: other incomplete commands (see #258), paging (see #259), commands on alert messages (owned by the waits mission, see #114), and new warnings for the resume mission. | Technical | High | Open |
| C-004 | Owns the stale-warning text | This mission changes the stale warning's wording itself and closes agent-bus#248. No other mission edits that text. | Technical | Medium | Open |
| C-005 | Freeze rows | The decision row is D107, allocated by the lead on 2026-12-21, appended at the end of the table. | Process | Medium | Open |
| C-006 | Independent review | The implementer and the reviewer are different models. Review briefs name NFR-002 and User Story 3 as security properties. | Process | High | Open |

### Key Entities

- **Warning**: a code, its fixed message and, when there is exactly one, the next command.
- **Join menu**: the choices open to a conversation at the moment it is read, plus the reason for each full role.
- **Full-role reason**: project, role, limit, number of slot holders, the command that lists them, and who may run it.
- **Inspection reply**: the instructions for one scope, their digest and, for the session itself, the finished acknowledge command.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A session with one stale project and one stale program makes both current using only commands returned by the bus, typing no value itself. — [build] · no-op passable: no
- **SC-002**: 100% of refused role choices caused by a full role show the limit, the number of holders and the command that lists them. — [build] · no-op passable: no
- **SC-003**: A conversation waiting on a full role joins on its next attempt after a slot opens, in the same conversation. — [build] · no-op passable: no
- **SC-004**: An agent that asks for lead and follows every suggested next command is enrolled as worker 0 times. — [build] · no-op passable: no
- **SC-005**: For every menu state, the wake channel and the command line show the same choices, approvers and reasons. — [build] · no-op passable: no

## Assumptions

- The stale-instructions warning is the only existing warning that gets a command in this mission. The others have no single exact command, or belong to later missions.
- The command that lists slot holders is run by the operator. The agent relays it. It lists every session in the project that has not left or retired, with its role. The holders of the full role are the entries with that role (corrected 2026-12-21, post-plan review B5; User Story 2 scenario 2 tests it).
- An agent that names no role still defaults to worker when a worker slot is open. That default is unchanged.
- Showing limits and holder counts to an agent that may join adds little, because the menu already shows it which roles exist and are open.
- Worker A (waits) and worker B (resume) confirmed on 2026-12-21 that the warning shape fits their missions.
