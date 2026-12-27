# Mission Specification: Agent names and seat limits

**Mission Branch**: `feat/agent-names-seat-limits`
**Created**: 2026-12-27
**Status**: Draft
**Input**: Lead brief "Join: agent names and seat limits (slice S3)", 2026-12-27 (request m-chaf8f3iamduvr8gwpr8arxodz), serving Promised Outcomes rows 3 and 5. Rulings: lead message m-5wu7ma3ytqlvc5uaz46cfc0w1g, 2026-12-27; Kent's ruling relayed in m-kfa6xsh9v51j827c3cuy7bi8dw, 2026-12-27.

**Revised 2026-12-27** by Kent's ruling (m-kfa6xsh9v51j827c3cuy7bi8dw): each agent name stays with its conversation. The join form has no resume or takeover choice. A restart of the conversation keeps the name, a fresh conversation gets the next number, and numbers are never reused. This removes the earlier resume choice (FR-004 and C-003 are withdrawn).

Outcome rows served, verbatim:
- Row 3. Promise: "An admin configures projects and programs in one screen: names, and a maximum number of seats per project." Check: "Creating a project and a program there, then seeing agents named by machine, project, role and number." The screen itself is not in this mission.
- Row 5. Promise: "Joining is a numbered choice." Check: "Picking a project: you're offered lead if it has none, otherwise you're a worker." The ruling of 2026-12-25 that the form always asks overrides the older wording of this row.

## Domain Language

| Term | Meaning | Avoid |
|------|---------|-------|
| Agent name | The stable name of a joined agent: `<machine>-<project>-<role>-<N>`, for example `office4-vikunja-worker-2`. It is the id of the seat the join creates. | display name, nickname, handle |
| Seat number (N) | The positive integer in an agent name. It is counted per project and role, is one more than the highest ever given for that pair, and is never reused. | index, slot number |
| Join-created seat | The attended seat that a join from a session creates and binds to that conversation. It carries the name while the conversation comes back, and keeps the number from ever being given again. | auto-seat, implicit seat |
| Project seat maximum | An admin setting: the most agents a project accepts at once, across all its roles. There is no default limit. | quota, capacity, minimum |
| Occupancy | Agents holding a role (live sessions) plus live seat reservations. It is the same count that role limits use today. | headcount |
| Not accepting | How the form lists a project or role that cannot take this agent now, with the reason: lead taken, full, project full, name too long, or not open. | disabled, hidden |
| Restart | The same conversation coming back, with its memory. A new conversation is not a restart; it is a new agent. | reconnect |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A joined agent has a name (Priority: P1)

The operator runs `/agent-bus` in a session on machine `office4` and picks project `vikunja`, role `worker` in the join form. The agent joins, and the result says it is `office4-vikunja-worker-1`. A second session on the same machine joins the same pair and becomes `office4-vikunja-worker-2`. The roster and session status show each agent's name.

**Why this priority**: This is the outcome check of row 3, "seeing agents named by machine, project, role and number".

**Independent Test**: Join two sessions into one project and role on one scratch bus. Each result, and the roster, shows a distinct name ending in 1 and then 2.

**Acceptance Scenarios**:

1. **Given** a project with room and no earlier seats for the pair, **When** the operator picks the pair in the form, **Then** the join result names the agent `<machine>-<project>-<role>-1`, and the roster lists that name.
2. **Given** `office4-vikunja-worker-1` exists, **When** another session joins the same pair, **Then** it is named `office4-vikunja-worker-2`.
3. **Given** two sessions join the same pair at the same moment, **When** both joins succeed, **Then** their numbers differ.

---

### User Story 2 - The name stays with the conversation and is never reused (Priority: P1)

The agent `office4-vikunja-worker-2` is restarted: its conversation comes back with its memory, and it is still `office4-vikunja-worker-2`. A fresh conversation on the same machine is a new agent. When the operator joins it to the same pair, it gets the next number, `office4-vikunja-worker-3`. Number 2 is never given again, even after its seat is retired.

**Why this priority**: Kent ruled on 2026-12-27 that the name stays with its conversation, a fresh conversation gets the next number, and numbers are never reused.

**Independent Test**: Join, restart the same conversation, and check the name is unchanged. Start a fresh conversation, join the same pair, and check it gets N+1. Retire the first seat, join again, and check the number is higher still.

**Acceptance Scenarios**:

1. **Given** a joined agent, **When** its conversation comes back (resumed, or rejoining after being away, gone or retired by rule within the resume window), **Then** it keeps its session or seat and its name.
2. **Given** `office4-vikunja-worker-2` exists, **When** a fresh conversation joins the same pair, **Then** it is named `office4-vikunja-worker-3`, and the join form offers no resume or takeover choice.
3. **Given** the seat `<machine>-<project>-<role>-2` was retired, or reconfigured, or a join was refused after N=2 was counted, **When** the next join for that pair succeeds, **Then** it gets a number higher than 2.

---

### User Story 3 - An admin caps the seats of a project (Priority: P1)

The admin sets a maximum of 3 seats for project `vikunja` in the admin settings and restarts the controller. With 3 agents in the project, across any roles, the join form lists `vikunja` as not accepting more agents ("project full"), so no operator picks it and is then refused. Every other way into the project is also refused with the same reason.

**Why this priority**: Row 3's promise is "a maximum number of seats per project", which the join form enforces.

**Independent Test**: Set a maximum of 2, join two agents into different roles, and open the form. The project is listed as not accepting with reason project full, and a third join by command is refused with the catalogued code.

**Acceptance Scenarios**:

1. **Given** no project seat maximum is set, **When** agents join, **Then** only the role limits apply (today's behaviour).
2. **Given** a maximum of 3 and an occupancy of 3, **When** the form opens, **Then** the project's pairs are listed as not accepting with reason project full, and are not offered as choices.
3. **Given** the same project, **When** a join, offer, seat start, launch or resume would exceed the maximum, **Then** it is refused with the catalogued code, the limit, the occupancy and the source "admin settings".
4. **Given** a maximum of 5 and a role limit of 1 for lead, **When** the lead is held, **Then** lead is listed as taken, and worker stays offered while the project total has room.

---

### User Story 4 - An operator reads the limits through the API (Priority: P2)

A future control screen, and today's operator, reads each project's seat maximum and role limits through an operator-authenticated read on the bus, and sees which values come from the admin settings and which are built-in defaults. Nothing on the API changes them.

**Why this priority**: The brief asks that the settings be kept behind the API, so a screen can use them later. It is read only.

**Independent Test**: With an operator bearer, the read returns each project's maximum and role limits with their source. With an agent's session bearer, it is refused.

**Acceptance Scenarios**:

1. **Given** admin settings with a maximum for one project, **When** the operator reads the limits, **Then** that project shows its maximum from the admin settings, and the others show no limit.
2. **Given** a session or base bearer, **When** it calls the read, **Then** it is refused with the catalogued code for a missing operator credential.

---

### User Story 5 - Existing seats and command joins keep working (Priority: P2)

Scripted and attended seats configured by the operator, and joins by command, behave as before. Existing seats keep their names. A new `install seat add` without an explicit name gets a numbered default name from the same counter.

**Why this priority**: The mission must not break the seats that run the bus today.

**Independent Test**: Run the existing seat, launch and enrol tests and contract vectors unchanged; they pass.

**Acceptance Scenarios**:

1. **Given** a seat configured before this change, **When** it starts, restarts or launches, **Then** it keeps its name and behaves as before.
2. **Given** `install seat add` without an explicit seat name, **When** it configures the seat, **Then** the seat is named `<machine>-<project>-<role>-<N>` from the same counter.

### Edge Cases

- The name would exceed 48 characters: the form lists that pair as not accepting with reason "name too long", and a join by command is refused with the catalogued code naming the limit.
- An operator-chosen seat id already uses the pattern, for example `office4-vikunja-worker-3`: the allocator skips that number.
- A join is refused or abandoned after its number was counted: the number is not reused.
- A conversation comes back after its project became full: it is refused like any join, with reason project full, until there is room.
- A gone agent still holds its place in the role and the project until its session is retired. How long that lasts is the existing configurable retirement setting.
- An upgraded bus with seats from before this change: the counters start above every existing seat id that matches the pattern.
- A project seat maximum lowered below the current occupancy: the agents already in the project stay, and nothing new is admitted until occupancy drops.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | A join names the agent | As the operator, I want a successful join from a session, by form or by command, to create an attended seat for the agent's machine, project and role named `<machine>-<project>-<role>-<N>`, bind the session to it, and report the name in the join result, so I can tell agents apart. A session that joins through an existing seat keeps that seat and gets no new one. | High | Open | [build] | no |
| FR-002 | Numbers are counted and never reused | As the operator, I want N to be one more than the highest number ever given for that project and role. It is stored by the bus, given in the same step that commits the join, and never given again after a retire, a reconfiguration or a refused join. A number whose name is already a seat id is skipped. | High | Open | [build] | no |
| FR-003 | Same conversation keeps its name | As the operator, I want a conversation that comes back (resumed, or rejoining after being away, gone or retired by rule within its resume window) to keep its seat and name. A fresh conversation is a new agent and gets the next number. | High | Open | [build] | no |
| FR-004 | No resume choice (withdrawn 2026-12-27) | Withdrawn by Kent's ruling (m-kfa6xsh9v51j827c3cuy7bi8dw): the join form offers no resume or takeover choice; the name stays with the conversation (FR-003). Kept as a row so the ID is not reused. The form's choices are unchanged apart from the new not-accepting reasons (FR-007). | High | Withdrawn | [folded] | yes |
| FR-005 | Project seat maximum setting | As the admin, I want a per-project seat maximum in the admin settings, a positive whole number within documented bounds, with no limit when unset, read when the controller starts, like the other admin settings. | High | Open | [build] | no |
| FR-006 | The maximum is enforced everywhere | As the admin, I want every admission that role limits govern (join, offer, offer accept, seat start, launch redemption and resume) to also refuse when the project's occupancy across all roles, lead included, would exceed its maximum. The refusal names the reason project full, the limit, the occupancy and the source. Role limits still apply. | High | Open | [build] | no |
| FR-007 | The form shows why a choice is not accepting | As the operator, I want the form to list as not accepting, with its reason, any pair whose project is full or whose name would exceed 48 characters, so that I never pick a choice that is then refused. The form's own room check uses the same occupancy count as admission. | High | Open | [build] | no |
| FR-008 | Name length limit | As the admin, I want a join whose name would exceed the 48-character seat-id limit to be refused by command with a catalogued code that names the limit, and the admin docs to explain how machine, project and role names add up. | Medium | Open | [build] | no |
| FR-009 | Operator read of limits | As the operator, and later a control screen, I want an operator-authenticated read, over HTTP and CLI, that returns each project's seat maximum and role limits with their source (admin settings or built-in default). Every other bearer is refused. There is no write surface. | Medium | Open | [build] | no |
| FR-010 | Store upgrade keeps everything | As the admin, I want a bus whose store is on the current format to upgrade to the new format at the documented step, keeping every record, with each project and role's counter starting above every existing seat id that matches the name pattern. | High | Open | [build] | no |
| FR-011 | Seat add uses numbered defaults | As the operator, I want `install seat add` without an explicit seat name to name the seat `<machine>-<project>-<role>-<N>` from the same counter. An explicit name still works as before. | Medium | Open | [build] | no |
| FR-012 | Existing seats and command joins unchanged | As the operator, I want seats configured before this change, scripted and attended, and joins through those seats, to keep their names and behaviour. The only visible change for an ordinary join is that it now carries a seat name (SC-005). | High | Open | [ratchet] | yes |
| FR-013 | Docs say what needs a restart | As the admin, I want the admin and operator docs to say which changes need a controller restart (a settings edit, the upgrade to the new store format), plus the name rules and the 48-character limit, and that the form prevents accidents but is not a security boundary. | Medium | Open | [build] | no |

FR-012 is a ratchet: a do-nothing change passes it, by design. It is checked by the existing seat and launch tests and vectors, run beside the new rows for FR-001, FR-002 and FR-003, which a do-nothing change fails. FR-004 is withdrawn and folded into FR-003.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Deterministic outcomes | 100% of join, rejoin and refusal outcomes added or changed here return a catalogued code and a next step. The model only relays them (Directive 6). | Reliability | High | Open |
| NFR-002 | No duplicate numbers | In a race test of at least 20 concurrent joins into one project and role, 0 numbers are given twice. Each given number is greater than every number given before for that pair. | Reliability | High | Open |
| NFR-003 | Upgrade is lossless and repeatable | Upgrading a store from the current format keeps 100% of records, byte-for-byte for unchanged families. Running the upgrade a second time changes nothing. | Reliability | High | Open |
| NFR-004 | Limits are honest | The form and every admission site agree in 100% of tested states: no choice the form offers is refused for a limit that admission checks, and no choice listed as not accepting is admitted. | Reliability | High | Open |
| NFR-005 | Read is operator-only | 100% of non-operator bearers (session, base, launch) are refused by the limits read, with the existing operator-credential refusal code. | Security | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Scope | Out of scope: the control screen; any write API for settings; asking to join a full project (see agent-bus#432); renaming existing seats; per-machine caps; a minimum seat count; program lead; status readout; leave; switching project. | Business | High | Open |
| C-002 | Rulings stand | The rulings of 2026-12-25 and 2026-12-27 are not reopened: the form always asks; full choices are listed as not accepting; the maximum is an admin setting, not an operator or agent surface; numbers are per project and role, kept through restarts of the conversation, never reused; no resume or takeover choice (2026-12-27). | Business | High | Open |
| C-003 | No resume choice (settled 2026-12-27) | Kent ruled that the name stays with the conversation and the form has no resume or takeover choice. How long a gone agent holds its place stays the existing configurable setting. Do not build for a later revisit. The plan report still goes to the lead before any implementation claim. | Business | High | Open |
| C-004 | No live changes | No change to a live bus, controller, host or account. Testing uses scratch buses. Nothing goes on the live bus without Kent's word. | Operational | High | Open |
| C-005 | Seat id limit stays | The 48-character seat-id limit and the frozen seat schemas keep their shape; the name is the seat id. | Technical | High | Open |
| C-006 | Accident prevention, not a boundary | A model with a shell can still run the join command or drive the bus itself. The form prevents accidents; it is not a security boundary, and the docs say so. | Business | Medium | Open |

### Key Entities

- **Join-created seat**: an attended seat with machine, project, role and backend, whose id is the agent name. It is created by a join and bound to that conversation. Its record is kept after the conversation ends, so the number is never reused.
- **Seat number counter**: per project and role, the highest number ever given. It only increases, and it is stored by the bus.
- **Project seat maximum**: per project, in the admin settings. Unset means no limit.
- **Occupancy**: per project and per role, holders plus live reservations, used by both the form and admission.

## Assumptions

- Upgrade order (lead ruling m-juq3hzjb67m19bmhlvsb8cs3ur): every client and attach is updated before the controller. The plan and admin docs say so.

- The machine name comes from the agent's registration, which already records it, and already satisfies the seat-id character rules.
- "A join from a session" covers both the join form and `enroll advance` by command; a join through an operator-configured seat is not a join from a session.
- What happens to a join-created seat once its conversation can no longer come back is settled in the plan, within the rulings: it never counts toward a limit by itself, and its number is never reused.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a scratch bus, two agents joined into one project and role on one machine are shown by name in the roster as `<machine>-<project>-<role>-1` and `-2`. — [build] · no-op passable: no
- **SC-002**: A restarted conversation keeps its name, and a fresh conversation in the same pair gets the next number, in 100% of runs. — [build] · no-op passable: no
- **SC-003**: After a seat is retired, the next join for the pair gets a higher number in 100% of runs; no name is ever given twice. — [build] · no-op passable: no
- **SC-004**: With a project maximum of N and N agents present, 0 joins are admitted by any route, and the form lists the project as not accepting with its reason. — [build] · no-op passable: no
- **SC-005**: Every existing seat, launch and enrolment test and vector passes. The one change to existing vectors is a scripted amendment, recorded in the new freeze row: where an ordinary join's `seat` was `null`, it is now a bound variable for the assigned name. The diff is checked to contain nothing else (lead ruling m-juq3hzjb67m19bmhlvsb8cs3ur, 2026-12-27). — [ratchet] · no-op passable: yes
