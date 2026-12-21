# Mission Specification: Seat lifecycle defects

**Mission Branch**: `feat/seat-lifecycle-defects` (spec-kitty working branch `kitty/mission-seat-lifecycle-defects-01MAAT2P`)
**Created**: 2026-12-20
**Status**: Draft
**Input**: Lead assignment m-u3k22afxpjuzo1jo3hxkne65xr (2026-12-20), Mission A of the seat-lifecycle plan in agent-bus#225 (plan comment 7896025758), covering #231 defects 3, 4 and 5, #233 item 2, and a skill-text change. Requirement set confirmed by the lead on the bus, 2026-12-20 (m-j4gkdljbaxhbc4emi7s4deen2z), with the program-scope answer recorded as decision 01MAAT53KH8TS4G6EKHNXM89C1.

## Intent Summary

**Primary actors**: a seat (an agent session enrolled in a project with a role), the project lead who assigns it work, and the operator who starts seats and reads what their provider shows.

**Problem**: four separate defects can cut a working seat off from its lead without anyone being told. A change to a control-suite timer looks like an instruction change, and until the seat re-acknowledges, the lead cannot assign it work and messages to it go unseen. An `attach` that ends on a terminal refusal shows the operator only a disconnected marker. `launch print` can bind whatever directory it was run from as the seat's workspace. A laptop that sleeps while its seat's lease lapses can pile up confirm prompts that nobody can answer.

**Desired outcome**: none of these conditions silently cuts a seat off. Instruction acknowledgement becomes something a seat does on its own while it keeps working; failures say what happened and what to do next where the operator looks; and a sleeping seat leaves at most one prompt behind.

**Governing rule** (operator ruling, 2026-12-18, on #231): seats acknowledge instruction changes on their own, and an instruction change must never pause a seat's processing of further instructions from its lead. A stale acknowledgement does not block assignment or hide messages; at most the seat is told to inspect and acknowledge, and it keeps working while it does. The lead confirmed (2026-12-20) that this covers program directives as well as project instructions.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Timer changes do not look like instruction changes (Priority: P1)

The operator publishes a policy change that only alters control-suite timers, such as the lease, the retirement window or a stall window. No seat is told its instructions changed, and every seat's acknowledgement stays current.

**Why this priority**: this was the trigger for #231 defect 3. A policy-only publish on 2026-12-17 left an idle seat unacknowledged for a day and cut it off from its lead.

**Independent Test**: publish a timer-only policy change to a project with enrolled seats and check that the acknowledgement digest each seat sees is unchanged and no instruction-change notice is delivered.

**Acceptance Scenarios**:

1. **Given** a project whose seats have current acknowledgements, **When** the operator publishes a policy change that alters only control-suite timers, **Then** each seat's acknowledgement remains current and no seat receives an instruction-change notice.
2. **Given** the same project, **When** the operator publishes a change to the instruction text itself, **Then** seats are told their instructions changed, as today.
3. **Given** a program with a current directive acknowledgement, **When** only program-level timers change, **Then** the program acknowledgement remains current.

---

### User Story 2 - A stale acknowledgement never cuts a seat off (Priority: P1)

A seat's acknowledgement has gone stale because its instructions really did change. The lead can still assign it work, the seat still sees every message addressed to it, and the seat is told to inspect and acknowledge the new instructions while it keeps working.

**Why this priority**: this is the operator's 12-18 ruling and the harm seen on 2026-12-18: `work assign` refused, the roster showed only a stale-acknowledgement reason, and messages to the seat produced no answer.

**Independent Test**: change a project's instructions, leave one seat unacknowledged, then assign it work and send it a message; check that both reach the seat and that the seat is told to re-acknowledge.

**Acceptance Scenarios**:

1. **Given** a seat whose project acknowledgement is stale, **When** the lead assigns it work, **Then** the assignment succeeds and reaches the seat.
2. **Given** a seat whose project acknowledgement is stale, **When** a peer or the lead sends it a project message, **Then** the seat sees the message in its inbox.
3. **Given** a seat whose program acknowledgement is stale, **When** a program message is addressed to it, **Then** the seat sees that message.
4. **Given** a seat whose acknowledgement (project or program) is stale, **When** it next reads its inbox or is woken, **Then** it is told which scope to inspect and acknowledge, and the read or wake otherwise proceeds normally.
5. **Given** any operation that is still refused because an acknowledgement is stale, **When** the refusal is returned, **Then** it names whose acknowledgement is stale (session, role and scope), so a lead is never left guessing whether it means its own.

---

### User Story 3 - A failed attach tells the operator why (Priority: P2)

The operator starts or resumes a seat. Its wake channel ends on `not_member` or another terminal refusal. The operator sees the refusal and its next step in a place the provider shows them, instead of only a disconnected marker.

**Why this priority**: #231 defect 4. On 2026-12-17 the only symptom was `×` in `/mcp`, with no error anywhere the operator could see.

**Independent Test**: start the channel for a conversation that is not a member, then check that the refusal code and next step appear where the provider shows server errors to the operator.

**Acceptance Scenarios**:

1. **Given** a conversation whose session was retired, **When** the wake channel starts and gets `not_member`, **Then** the operator can read the refusal code and its next step in the provider's view of that channel.
2. **Given** any other terminal refusal at channel start, **When** the channel ends, **Then** the same holds: code and next step are visible, and the channel does not end silently.

---

### User Story 4 - `launch print` never guesses the workspace (Priority: P2)

The operator asks for a seat's launch or resume line. The printed line uses the workspace recorded for that seat. If no workspace is recorded, the command refuses and says what to do, instead of using the directory it was run from.

**Why this priority**: #231 defect 5. Run from the home folder, it printed a resume line for the wrong workspace.

**Independent Test**: run `launch print` from an unrelated directory for a seat with a recorded workspace, and again for a seat without one; check the first uses the recorded workspace and the second refuses.

**Acceptance Scenarios**:

1. **Given** a seat with a recorded workspace, **When** the operator runs `launch print` from any other directory, **Then** the printed line uses the recorded workspace.
2. **Given** a seat with no recorded workspace, **When** the operator runs `launch print`, **Then** the command refuses with a catalogued code and a next step, and prints no launch line.

---

### User Story 5 - A sleeping seat leaves at most one prompt (Priority: P2)

A laptop with an attended seat sleeps for hours, waking briefly in the dark from time to time. Its lease lapses while it sleeps. When the operator opens the lid, at most one confirm prompt is waiting, and answering it makes the channel ready.

**Why this priority**: #233 item 2. A 40-hour lid close produced bursts of 16 and 37 prompts.

**Independent Test**: simulate a lapsed lease followed by several dark wakes without any answer, then count the outstanding prompts; answer the one prompt and check readiness becomes fresh.

**Acceptance Scenarios**:

1. **Given** a seat whose lease lapsed during sleep, **When** any number of dark wakes pass with no answer, **Then** at most one confirm prompt is outstanding.
2. **Given** that one outstanding prompt, **When** the seat answers it, **Then** readiness becomes fresh and no further prompt follows.

---

### User Story 6 - Progress on assigned work counts as activity (Priority: P3)

A worker reports progress on assigned work as the skill tells it to, tagged to the request, so the lead does not get an `inactive` alert for a worker that is reporting.

**Why this priority**: seen on 2026-12-20, when both workers' untagged progress raised `inactive` alerts.

**Independent Test**: read the shipped skill text and check that its progress instruction carries the request tag.

**Acceptance Scenarios**:

1. **Given** the shipped agent-bus skill, **When** an agent reads how to report progress on assigned work, **Then** the instruction sends progress tagged to the request it relates to.

---

### Edge Cases

- A policy publish that changes both timers and instruction text: seats are told about the instruction change only, once.
- A seat whose project and program acknowledgements are both stale: it is told about each scope it must acknowledge.
- A seat that keeps working with a stale acknowledgement for a long time: it keeps being reminded on reads and wakes, but is never blocked.
- The lead's own acknowledgement is stale when it assigns work: the assignment still succeeds; any remaining refusal names the lead's own session.
- `attach` ends on a refusal that is not terminal (a transient error it will retry): behaviour is unchanged; only terminal refusals are reported.
- `launch print` for a seat whose recorded workspace no longer exists on disk: refused with a code and next step, not silently replaced.
- A dark wake during which the channel is answered and then sleeps again: a later lapse may raise a new prompt, but never more than one outstanding. *(Superseded 2026-12-20 by AD-9 and research.md R-12: one prompt per process, no new prompt on a later lapse; WP07.)*
- Rare internal faults while reporting a refusal or reminder (for example the provider not exposing the error): accepted as documented notes under the charter's lean rule.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Timer-only policy changes leave the acknowledged digest unchanged | As a seat, I want a publish that changes only control-suite timers (lease, retirement, stall windows) to leave my project and program acknowledgement digests unchanged, with no instruction-change notice, so that a policy tweak never forces me to re-acknowledge. | High | Open | [build] | no — paired with the instruction-text change on the same fixture, which must still change the digest and notify |
| FR-002 | A stale project acknowledgement never blocks `work assign` | As the lead, I want `work assign` to a seat to succeed whether or not either party's project acknowledgement is current, so that an instruction change never cuts a seat off from its lead. | High | Open | [build] | no — the fixture first reproduces today's `acknowledgement_not_current` refusal |
| FR-003 | A stale acknowledgement never hides a message | As a seat, I want every project and program message addressed to me to appear in my inbox whether or not my acknowledgement for that scope is current, so that I keep receiving my lead's instructions. | High | Open | [build] | no — the fixture first reproduces a message hidden by a stale acknowledgement in each scope |
| FR-004 | A stale seat is told to re-acknowledge and keeps working | As a seat, I want each inbox read or wake while my project or program acknowledgement is stale to tell me which scope to inspect and acknowledge, while the read or wake otherwise proceeds normally, so that I re-acknowledge on my own without pausing work. | High | Open | [build] | no — the same read on a current acknowledgement must carry no reminder |
| FR-005 | Remaining refusals name whose acknowledgement is stale | As the lead, I want any refusal that still depends on acknowledgement standing to name the session, role and scope whose acknowledgement is stale, so that I know whether it means mine or the other party's. | Medium | Open | [build] | no — the fixture makes the other party's acknowledgement stale and checks that party is named, not the caller |
| FR-006 | A terminal `attach` refusal reaches the operator | As the operator, I want an `attach` that ends on `not_member` or any other terminal refusal to put the refusal code and its next step where the provider shows that server's errors, so that a broken channel is never only a silent `×`. | High | Open | [build] | no — the fixture checks the code and next step text appear, not merely that the process exits |
| FR-007 | `launch print` uses the recorded workspace or refuses | As the operator, I want `launch print` to take the workspace from the seat record, and to refuse with a catalogued code and next step when none is recorded or it no longer exists, so that it never binds the current directory silently. | High | Open | [build] | no — run from an unrelated directory, the fixture checks the recorded workspace is printed, and a seat without one is refused |
| FR-008 | A lapsed lease during sleep leaves at most one confirm prompt | As the operator, I want a seat whose lease lapses while its machine sleeps to have at most one outstanding confirm prompt after any number of dark wakes, so that I answer one prompt on wake, not a burst. The suspected mechanism (per dark wake: run, session expired, rejoin, live, a fresh challenge) is verified before the fix. | High | Open | [build] | no — the fixture first reproduces more than one outstanding prompt across repeated lapses |
| FR-008a | Answering the one prompt makes the channel ready | As the operator, I want answering that single outstanding prompt to make the channel's readiness fresh with no further prompt, so that recovery after sleep needs no other step. | Medium | Open | [ratchet] | yes — the #192 fix already does this for one prompt; paired with FR-008 on the same fixture |
| FR-009 | Skill text tags progress on assigned work | As the lead, I want the agent-bus skill to tell assignees to send progress on assigned work tagged to the request it relates to, so that reported work does not raise `inactive` alerts. | Medium | Open | [build] | no — today's skill text sends progress without the tag |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Prompt bound under repeated sleep | Across a simulated run of at least 10 consecutive lease lapses and dark wakes with no answer, the number of outstanding confirm prompts never exceeds 1. | Reliability | High | Open |
| NFR-002 | No blocking from stale standing | In the acceptance fixtures, 0 assignments are refused and 0 addressed messages are withheld because of a stale acknowledgement, in project and program scope. | Reliability | High | Open |
| NFR-003 | Refusals stay honest | Every new or changed refusal in this mission has a catalogued code and a non-empty next step (charter P6); 100% of them are pinned by a contract test. | Reliability | High | Open |
| NFR-004 | Cross-platform | Every acceptance fixture passes in CI on Linux, macOS and Windows. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Mission A scope only | Resuming retired seats, the away state and the single entry point are out of scope (missions B and C of agent-bus#225). | Business | High | Open |
| C-002 | Contracts first | Every changed frozen surface (the acknowledgement rules, `attach` refusal output, `launch print`) gets a versioned schema or catalogue update and a contract test before its implementation changes (charter P2). | Technical | High | Open |
| C-003 | Independent judgment review | Claude implements; the review that counts is Codex at its most capable model. A cheaper-model review alone is not counted; if Codex cannot review, the work package is parked and the lead is told (charter review rule). | Process | High | Open |
| C-004 | Lean edge cases | Rare internal-fault edge cases are recorded as documented notes rather than built out (charter lean rule). | Process | Medium | Open |
| C-005 | Branch discipline | Work lands through a PR from `feat/seat-lifecycle-defects` into `main`; nothing is pushed to `main`; the lead merges after every check is green. | Process | High | Open |
| C-006 | Program scope may split | If program-scope acknowledgement needs a separate mechanism that materially grows the mission, it is raised at plan time for the lead to decide whether to split it out (lead, 2026-12-20). | Process | Medium | Open |

### Key Entities

- **Acknowledgement**: a seat's record that it read the instructions for a scope (project, or a named program), identified by the digest of what was presented. It is current when it matches the digest now served for that scope, and stale otherwise.
- **Instruction digest**: the identifier of the instruction content a seat must acknowledge. After this mission it covers instruction text and nothing the control suite enforces as a timer.
- **Control-suite timers**: lease, retirement and stall windows set in project policy and enforced by the control suite, not by agents.
- **Confirm prompt**: a wake-channel challenge, carrying a nonce, that the seat answers with one `attach` to prove its channel is live.
- **Seat record**: what the bus keeps about a seat, including its recorded workspace.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After a timer-only policy publish, 100% of seats with current acknowledgements still have current acknowledgements, and 0 instruction-change notices are delivered. — [build] · no-op passable: no
- **SC-002**: With a seat's acknowledgement stale, 100% of assignments to it and 100% of messages addressed to it reach it, and it is told to re-acknowledge on its next read or wake. — [build] · no-op passable: no
- **SC-003**: In 100% of terminal channel refusals, the operator can read the refusal and its next step without opening any log file. — [build] · no-op passable: no
- **SC-004**: `launch print` binds the wrong workspace in 0 cases; it either uses the recorded workspace or refuses. — [build] · no-op passable: no
- **SC-005**: After any length of sleep with a lapsed lease, the operator answers at most 1 confirm prompt to bring a seat back. — [build] · no-op passable: no
- **SC-006**: The shipped skill text tells agents to tag progress on assigned work in 100% of the places it describes sending progress on assigned work. — [build] · no-op passable: no

## Assumptions

- "Control-suite timers" means the lease, retirement and stall-window settings, plus any other policy field the control suite enforces and no agent acts on. The plan lists the exact fields after reading the code.
- Removing the reason to block (FR-002, FR-003) is preferred over adding a wake to unblock; a reminder on read or wake (FR-004) is the only nudge required.
- "Where the provider shows that server's errors" (FR-006) is whatever channel Claude Code surfaces to the operator for an MCP server; the plan establishes which channels it shows.
- Implementation and its review run on a seat with Go 1.27.4; this seat (Office3, no Go toolchain) carries specify, plan, the post-plan review and tasks (lead, option A, 2026-12-20).

## Amendments

Added 2026-12-20 after the post-plan review (research.md R-10). The rows above stand as confirmed; these notes refine how they are read.

- **FR-003 (finding 11).** A stale project acknowledgement already does not hide project messages (verified, `internal/messaging/read.go:70`). For project scope, FR-003 is a ratchet test. The project-side harm is reproduced through FR-002: the stale seat's own replies and work commands were refused. For program scope it remains a build: program messages sent after the recipient's acknowledgement went stale must be delivered.
- **FR-007 (finding 9; AD-8, accepted 2026-12-20, research.md R-12).** "The seat record" means the bus seat's workspace when the conversation has a bus seat. An explicit `--workspace` that differs from it is refused. A conversation without a bus seat (an attended seat enrolled with `enroll advance`) uses the workspace recorded locally when `launch print` was last given one, and otherwise refuses. When the bus cannot be asked, the local record is used with a warning that it is unverified. The current directory is never used.
- **FR-007, second amendment.** **Amended 2026-12-20 (lead ruling m-260g0loit6brcmb0iiaslj71ih):** `workspace_mismatch` is dropped from this mission. Attended seats have `seat: null` until mission C creates seats, so the check could never fire, and mission C enforces it (agent-bus#238). An explicit `--workspace` is used as given. With the bus unreachable it carries no warning: `workspace_unverified` applies only to the fallback to the recorded workspace.
- **FR-005.** **Amended 2026-12-20 (WP01 review round 1; the record settles it):** catalogue messages are fixed text (docs/design/contract-standard.md:80, the AD-6 precedent), so a refusal names the stale session, role and scope only in `data.stale`. Its catalogue message is fixed wording that fits every caller, history reads included.
- **FR-004 / FR-002 (findings 1 and 3).** "Keeps working" includes continuity rejoin after a lease lapse: a returning session with a stale acknowledgement resumes rather than waiting to acknowledge. Program-change notices reach a seat whatever its project standing.
- **FR-004, how a read tells the scope (added 2026-12-21, lead ruling m-9ww13morbcuudrujdxgozz6p8w).** Per AD-6, warnings carry only catalogue text, so a stale inbox read carries the fixed `acknowledgement_stale` warning that points to `agent-bus session status`, and that status names each stale scope with its inspect command. A wake names the scopes directly. Acceptance treats this two-step read as meeting FR-004.
- **FR-001 (finding 4; AD-3, accepted 2026-12-20, research.md R-12).** The digest formula change is itself a persisted change of meaning. An explicit store migration marks acknowledgements made under the old formula as stale once. Under FR-002 to FR-004 that blocks nothing; each seat re-acknowledges on its own.

## Related

- Parent epic: agent-bus#225 (single entry point; this is Mission A of its plan).
- Source defects: #231 (defects 3, 4 and 5, plus the 2026-12-18 ruling), #233 (item 2).
- Context only: #192 and PR #235 (stale confirm answers, fixed at 1e2e6f27), #197 (skill rule on answering prompts), #114 (stall detection).
