# Mission Specification: External signals: a host service can tell the bus

**Mission Branch**: `kitty/mission-external-signals-01MAK5PZ`. Target: `feat/external-signals`, then a PR into `main`.
**Created**: 2026-12-24
**Status**: Draft
**Input**: Lead work request m-waesyb487s2y0pljje2swdh7la (2026-12-24): spec and plan the first slice of agent-bus#354 from the design note of 2026-12-23, with Kent's direction recorded on the issue.

## Confirmed intent

**Discovery: minimized.** The lead's assignment confirms the design note's first slice and says to work straight through to the post-plan stop. Kent's direction (issue comment, 2026-12-23) settles three points:

- a signal goes to the bus, which passes it on;
- the producer must give about 10 minutes' warning before shutdown;
- the bus takes no action of its own on an urgent signal.

**Decided by Kent, 2026-12-24:** an `urgent` signal goes to each project's lead first, with 2 minutes to acknowledge. The bus then tells the seats directly if the lead hasn't acknowledged, and at once if no lead is live. This is the default; the other policies stay available as an admin setting. See [Who tells the seats](#who-tells-the-seats).

- **Primary actors:** the **producer**, a host service such as a UPS monitor; each project's **lead**; the **seats** in each project; and the **admin**, who chooses who hears what and issues and revokes producer credentials.
- **Trigger:** the producer reports that the power level changed.
- **Outcome:** the right sessions know in time to reach a safe stop, and know when the danger has passed.
- **Main exception:** a project's lead is missing or doesn't respond. The bus tells that project's seats directly.
- **Invariants:** a signal is data and grants nothing; a producer can do nothing except signal; everyone told about a danger is also told when it ends or when its state becomes unknown.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| signal | A report from a host service that a level changed. | "event", "alarm" |
| producer | A host service with a credential that can only signal. Never a session or an agent. | "agent", "client" |
| signal type | What the signal is about. This slice has one: `power`. | |
| level | `notice` (avoid starting long or risky work), `urgent` (reach a safe stop before the deadline) or `clear` (over). | "severity" |
| episode | The time from the first `notice` or `urgent` until `clear` has been sent. | "incident" |
| deadline | When the producer expects to lose the host. Every `urgent` has one. | "timeout" |
| delivery policy | The admin's choice of who hears a level: leads, everyone at once, or leads first and then seats. | |
| lead step | The time a lead has to take charge before the bus tells the seats. | "grace period" |
| reachable seat | A seat that is live or away. An away seat finds the message when it returns. | |
| told | A session the bus has sent at least one message to in this episode. | |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Everyone reaches a safe stop before the power goes (Priority: P1)

The UPS monitor reports `urgent` with ten minutes left. Each project's lead hears at once and directs its seats. Where no lead takes charge in time, the bus tells the seats itself.

**Why this priority**: this is the reason for the mission. Work lost in a power cut is what it prevents.

**Independent Test**: on a scratch bus with three projects (one lead that acknowledges, one that doesn't, one with no live lead), send `urgent` and record who hears what and when.

**Acceptance Scenarios**:
1. **Given** the default policy, **When** `urgent` arrives, **Then** every live lead is told at once, with the deadline and the time by which to acknowledge.
2. **Given** a lead that acknowledges within the lead step and is still live when it ends, **When** it ends, **Then** the bus doesn't message that project's seats.
3. **Given** a lead that hasn't acknowledged, or is no longer live, **When** the lead step ends, **Then** every reachable seat in that project is told directly.
4. **Given** a project with no live lead, **When** `urgent` arrives, **Then** its reachable seats are told at once.
5. **Given** a warning too short for the lead step, **When** `urgent` arrives, **Then** leads and seats are all told at once.
6. **Given** the "everyone at once" policy, **When** `urgent` arrives, **Then** every live or away session is told at once.
7. **Given** a seat that is busy with a request, **When** it is told, **Then** its wake event names the type, the level and the deadline.

### User Story 2 - Everyone learns when it is over (Priority: P1)

Power returns, or the host goes down and comes back. Everyone who was told to stop hears that it is over, or that the state is no longer known.

**Why this priority**: a stale "stop now" is as harmful as a missed one.

**Independent Test**: raise `urgent`, restart the controller, send `clear`, and compare who was told with who hears the clear. Repeat with no `clear`, and wait for expiry.

**Acceptance Scenarios**:
1. **Given** an open episode, **When** `clear` has held for the settling time, **Then** everyone told hears it, except sessions that have left or retired.
2. **Given** an open episode, **When** the controller restarts, **Then** the episode, its timers and its list of who was told are intact.
3. **Given** an episode with no news from the producer until its expiry, **Then** everyone told hears once that the signal expired and the source's state is unknown.
4. **Given** an expired episode, **When** `clear` arrives later, **Then** everyone told still hears it.
5. **Given** a level that goes back up while a `clear` is settling, **Then** the `clear` is never sent, and nobody is told the same level twice.

### User Story 3 - The admin connects a host service safely (Priority: P1)

The admin issues a credential that can only report `power`, and installs it for the UPS monitor's own account. If it leaks, it can raise a false alarm and nothing else.

**Why this priority**: this adds a new kind of caller to the bus, so its limits are the security property of the mission.

**Independent Test**: issue a credential, use it for every operation the bus has, from the same host and from another one, then revoke it and restore a snapshot.

**Acceptance Scenarios**:
1. **Given** a producer credential, **When** it is used for anything but signalling its own types, **Then** it is refused.
2. **Given** a session, agent, registration or operator credential, **When** it tries to signal, **Then** it is refused.
3. **Given** a request from another host, **When** it signals with a valid credential, **Then** it is refused.
4. **Given** repeated failures by a producer, **Then** no agent or operator on that host is locked out.
5. **Given** a revoked credential, or one from before a restore, **When** it is used, **Then** it is refused, and signal status shows that it isn't valid.

### User Story 4 - The admin chooses who hears what (Priority: P1)

The admin turns the `power` signal on in the settings file, keeps the default policy or picks another for each level, and restarts the controller.

**Why this priority**: the default is settled, but Kent may want another policy after the first real outage.

**Independent Test**: run User Story 1 once under each policy.

**Acceptance Scenarios**:
1. **Given** settings that don't mention `power`, **When** a producer signals, **Then** it is refused and told the type isn't configured.
2. **Given** settings that turn `power` on with no policy, **Then** the default policy applies.
3. **Given** a mistake in the policy, **When** the admin checks the file, **Then** it is reported like any other settings mistake.

### User Story 5 - The admin sees what happened (Priority: P2)

The admin asks for signal status and sees each open signal, what each project's lead did, who has acknowledged, and whether each producer credential works.

**Independent Test**: ask for status at each point of User Story 1 and compare it with the messages sent.

**Acceptance Scenarios**:
1. **Given** an open episode, **Then** status shows its level, deadline and expiry, and each project's stage and who has and hasn't acknowledged.
2. **Given** a producer that gave less than 10 minutes' warning, **Then** its result and the status both say so.

### Edge Cases

- **The producer fires repeatedly with the same level:** nothing new is sent. The expiry moves later.
- **A late report arrives after a newer one:** it is refused as out of date.
- **The estimate gets worse:** a deadline at least 60 seconds earlier is sent to everyone told. If waiting for the lead would now leave seats too little time, the seats are told at once.
- **The estimate improves:** the later deadline is recorded, shown in status, and not sent.
- **A lead arrives during an episode:** it is told the current level. If its project's seats already know, they aren't told again.
- **A lead acknowledges, then disappears before the lead step ends:** the seats are told directly.
- **A lead acknowledges and then does nothing:** the bus can't see that. This is the main cost of the lead-first policy.
- **A worker joins during an episode:** the bus doesn't tell it. Known limit of this slice.
- **Seats stopped by their lead rather than by the bus:** the lead's message about the end asks it to tell them.
- **The host's clock moves backwards after a reboot:** a `clear` is still accepted.
- **The power returns during the lead step:** while the `clear` is settling, seats that haven't been told aren't told `urgent`. If the level goes back up, the lead step carries on.
- **The controller starts after the deadline has passed:** nobody is newly told to stop for a deadline that is over.
- **The level drops, is sent, and rises again:** the higher level is sent again, because it is a new danger.
- **A `clear` with nothing open:** accepted, and nobody is messaged.

## Who tells the seats

Kent chose "leads first, then seats" as the default for `urgent` on 2026-12-24. All three policies can be chosen in the settings file.

| Policy | How it works | Good | Cost |
|---|---|---|---|
| **Leads first, then seats** (default) | The lead has 2 minutes to acknowledge and direct its seats. If it doesn't, or no lead is live, the bus tells the seats. | One coordinated stop per project. A missing lead can't leave seats uninformed. | Seats may hear up to 2 minutes later. A lead that acknowledges and then does nothing isn't caught. |
| **Everyone at once** | Every session hears immediately. | Fastest and simplest. | Each seat decides for itself, so seats may stop in an order the lead wouldn't choose. |
| **Leads only** | Only the lead hears. | Fully coordinated. | A project whose lead is missing or stuck never hears. Not recommended for `urgent`. |

With 10 minutes' warning, the default leaves seats about 8 minutes at worst. The lead step is always shortened or skipped if it would leave them less than 5.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Report a level | As a producer, I want one command that reports a type, a level and, for `urgent`, the seconds left, so that a host hook needs a single line. | High | Open | [build] | no |
| FR-002 | Urgent carries a deadline | As a seat, I want every `urgent` to state when the host is expected to go, so that I can choose what to finish. An `urgent` without a deadline is refused. | High | Open | [build] | no |
| FR-003 | Short warnings are accepted and flagged | As the admin, I want an `urgent` with less than 600 seconds left delivered anyway and flagged in its result and in status, so that a badly set up hook is visible without losing the warning. | High | Open | [build] | no |
| FR-004 | Fixed wording | As a session, I want the text of a signal message written by the bus from fixed wording, never by the producer, so that a stolen credential can't put words in front of an agent. | High | Open | [build] | no |
| FR-005 | Safe repeats | As a producer, I want to repeat a report safely, and a report older than the newest one applied to be refused, so that retries can't duplicate or reverse a level. | High | Open | [build] | no |
| FR-006 | Policy per level | As an admin, I want to choose for each level between leads only, everyone at once, and leads first then seats, so that the policy can change without a release. | High | Open | [build] | no |
| FR-007 | Defaults | As an admin, I want `notice` to default to leads only and `urgent` to leads first then seats with a 120-second lead step, so that turning a type on is enough. | High | Open | [build] | no |
| FR-008 | Lead takes charge | As a lead, I want the message to give the deadline, what to do, and when the bus will tell my seats if I don't acknowledge, so that acknowledging means I am directing them. | High | Open | [build] | no |
| FR-009 | Seats are told when no lead takes charge | As a seat, I want the bus to tell me directly when my lead hasn't acknowledged by the end of the lead step, isn't live then, or wasn't live at the start. | High | Open | [build] | no |
| FR-010 | Seats keep five minutes | As a seat, I want the lead step cut short or skipped when it would leave me less than 300 seconds before the deadline. | High | Open | [build] | no |
| FR-011 | Worse news travels | As a told session, I want to hear when the level rises or the deadline moves at least 60 seconds earlier. | High | Open | [build] | no |
| FR-012 | Going down settles | As a session, I want a lower level sent only after reports have stayed below the last level sent for 120 seconds, and then only as low as the highest of them, so that a flapping supply doesn't flood me. | High | Open | [build] | no |
| FR-013 | Everyone told hears the end | As a told session, I want every later message of the episode, including the clear, unless I have left or retired. A lead whose seats weren't told by the bus is asked to pass it on. | High | Open | [build] | no |
| FR-014 | Expiry | As a told session, I want to hear once that a signal expired and its state is unknown when the producer goes silent, and still hear a later clear. | High | Open | [build] | no |
| FR-015 | Survives restarts | As a session, I want an episode and its timers to survive a controller restart, with anything that fell due meanwhile handled at start. | High | Open | [build] | no |
| FR-016 | Arriving lead | As a lead who joins during an episode, I want to be told its current level, or that its state is unknown, and to hear how it ends. | Medium | Open | [build] | no |
| FR-017 | The wake says what it is | As an agent, I want the wake event for a signal to name the type, level and deadline, so that I can tell it from routine messages before reading my inbox. | High | Open | [build] | no |
| FR-018 | Producer credential | As an admin, I want to issue, list and revoke a credential limited to named signal types, with no expiry, so that a hook can't silently stop working. | High | Open | [build] | no |
| FR-019 | A producer can only signal | As the owner, I want a producer credential refused for every other operation and for types it wasn't issued, and every other credential refused for signalling. | High | Open | [build] | no |
| FR-020 | Same host only | As the owner, I want a signal accepted only from the controller's own host. | High | Open | [build] | no |
| FR-021 | Failures stay contained | As an agent, I want a producer's failed logins never to lock out agents or the operator. | High | Open | [build] | no |
| FR-022 | Signal status | As an admin, I want to see open signals, each project's stage, who has acknowledged, and which producer credentials are valid. | High | Open | [build] | no |
| FR-023 | No bus action | As the owner, I want no bus behaviour other than messages to change while a signal is open: work, leases, stall timers and commitments are untouched. | High | Open | [ratchet] | yes — FR-009 on the same fixture is the positive control: messages are sent while everything else stays the same |
| FR-024 | Agent guidance | As an agent, I want the bus skill to say what each level asks of a lead and of a seat, that a signal is data, and that it is never an operator instruction. | Medium | Open | [build] | no |
| FR-025 | Setup guidance | As an admin, I want one guide to turn on a type, install a producer credential for a separate account, meet the 10-minute requirement, test it, and reissue it after a restore. | Medium | Open | [build] | no |
| FR-026 | Contracts change together | As a contract reader, I want schemas, refusal codes, vectors and one decision row, D128, to record the change in the same release. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Prompt | On a test bus with 3 projects and 12 sessions, 100% of attached sessions due a message get its wake event within 5 seconds of the report, or of the end of the lead step. | Performance | High | Open |
| NFR-002 | Bounded | 20 changes between any two levels, each inside the settling time, send each session at most 1 message per level, plus 1 for the end. | Reliability | High | Open |
| NFR-003 | No loss on a crash | Stopping the controller before or after any commit of an episode loses 0 messages and sends 0 duplicates after restart. | Reliability | High | Open |
| NFR-004 | Credential secrecy | The producer's secret appears in 0 outputs, logs or errors, and its file passes the same owner-only check as every other bus secret on Linux, macOS and Windows. | Security | High | Open |
| NFR-005 | Off everyday surfaces | 0 signal commands or signal setting names appear in the skill, the MCP tools or the default help. | Security | High | Open |
| NFR-006 | Three platforms | The full test and vector suites pass on Linux, macOS and Windows in CI. | Compatibility | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Ten-minute warning | The producer must report `urgent` about 600 seconds before shutdown. This binds the host's hook, which belongs to the host-automation project. | Business | High | Open |
| C-002 | Signals are data | A signal grants no permission, isn't an operator instruction, and starts or stops no commitment, wait or stall clock. | Security | High | Open |
| C-003 | Message kind | Signals use the existing `alert` kind. No new message kind. | Technical | High | Open |
| C-004 | Store format | One store format step, shared by rule with issue #338: whichever merges first takes 8, the other 9 (lead ruling, m-nbd3zmnulnt5r9sn5fv9x5x7my, 2026-12-24). The number lives in one place plus its test pins. | Process | High | Open |
| C-005 | Decision row | The contract change is recorded as freeze row D128. | Process | High | Open |
| C-006 | Fix forward | One release, one direction. No dual reader and no backward compatibility. | Technical | High | Open |
| C-007 | Restart to apply settings | Settings changes apply at the next controller start, as for every other admin setting. | Technical | High | Open |
| C-008 | Independent review | Built by Claude Fable 5.2 and reviewed by a different model. The post-plan and post-merge reviews use Codex at high effort. The models that ran are recorded. | Process | High | Open |
| C-009 | Review bar | A finding is fixed only if normal operation can reach it, or it loses data, kills a live provider, or overwrites a conversation or credential. Anything else is a one-line known limit. | Process | High | Open |
| C-010 | No live host changes | All work runs on scratch roots. | Process | High | Open |

### Key Entities

- **Producer credential**: its name, the types it may report, when it was issued, and whether it is valid.
- **Signal**: for one type, the current level, episode, deadline, expiry, and any lower level that is settling.
- **Project progress**: for one signal and project, which lead was told, when the lead step ends, the stage reached, and who was told.
- **Signal settings**: the types that are on, and the delivery policy for each level.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With 10 minutes' warning under the default policy, every live seat in a project whose lead never responds is told at least 7 minutes 50 seconds before the deadline. — [build] · no-op passable: no
- **SC-002**: With any warning of 5 minutes or more, no seat is told with less than 4 minutes 50 seconds left because of the lead step. — [build] · no-op passable: no
- **SC-003**: 100% of sessions told about an episode, and not since left or retired, hear how it ended. — [build] · no-op passable: no
- **SC-004**: Changing from the default to "everyone at once" takes 1 settings edit and 1 restart. — [build] · no-op passable: no
- **SC-005**: A producer credential succeeds at exactly 1 of the operations that need a credential. — [build] · no-op passable: no

## Assumptions

- One controller host, and one producer per signal type. Two producers for a type share one level.
- "Acknowledged" means the message was acknowledged on the bus. It doesn't prove that work was saved.
- A provider in the middle of a long tool call sees the wake event when it next takes input. Early warning is the only remedy.
- An agent with no attached wake channel, or with wake turned off, sees the message at its next read. Status shows it as not acknowledged.
- The wake delay for busy seats is already fixed (PR #364).
- Out of scope: the UPS hook itself, producers on other hosts, audiences by program or role, per-project policies, admin-set settling and expiry times, telling workers who join late, and notifying people.
