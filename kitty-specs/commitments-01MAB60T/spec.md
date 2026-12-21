# Mission Specification: Commitments and the absence ladder

**Mission Branch**: `kitty/mission-commitments-01MAB60T`. Target: `feat/commitments`, then a PR into `main`.
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead work request m-w39sbcrvdav1p7ti34j9g2gumt (program lead, 2026-12-20): agent-bus#114, commitments and waits. This mission is **part 1 of 2**: commitments and the absence ladder. Waits (deadline-backed, renewal-limited, satisfiable from outside the bus) follow as a second mission that builds on this one.

## Confirmed intent

**Discovery: minimized.** Kent decided every design question on 2026-12-20 ([agent-bus#114 rulings](https://github.com/kentonium3/agent-bus/issues/114#issuecomment-7897421001)), and the lead's request sets the scope. Sources in order of authority: Kent's rulings; the research in local-agent-bus PRs #496 (`docs/research/promises-and-waits.md`) and #495 (`docs/research/stall-detection-114.md`), where "promise" now reads **commitment**; the principle in agent-bus#237 (everything ships inside the Go system; no host-side helper). Kent is travelling until 2027-01-04, so where the record settles a question this mission follows it and records the call as an assumption.

- **Primary actors:** a **project lead** that creates commitments; the **owner** of a commitment (a role or a named seat, resolved to its live session at each check); any **project member** whose tagged messages or work steps move a commitment; the **operator**, who may pause a commitment and is the target of the ladder's operator step.
- **Trigger:** the program sat idle for hours when no request existed (2026-11-28/29); workers waited hours with nobody told (2026-12-02). Nothing in the bus watches a scope that owes work while no request is open.
- **Outcome:** a scope that has committed to keep moving is watched by the bus. When it goes quiet, the owner is prompted directly and the lead is always told; continued silence escalates to unresponsive (operator step) and presumed abandoned (a reassignment proposal to the lead). The bus never reassigns.
- **Invariant:** the bus never parses a tracked ref, never transitions or reassigns work because of the ladder, and never holds a notification to an agent.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| commitment | A manager-held record: a scope's standing commitment to keep moving toward a stated end until it is kept or withdrawn. It names an owner, the refs it tracks and a statement. | "promise" (renamed by Kent), "outcome" |
| owner | A role or a named seat in the commitment's project, resolved to its live session at each check. Never a session id. | |
| tracked ref | An opaque string a commitment watches. A work step counts as progress only when its request's `work_ref` equals a tracked ref exactly. | |
| progress | A work step (assign, begin, defer, finish, cancel) on a tracked ref, or a message whose `relates_to` names the commitment. Nothing else. | "activity" |
| stall window | The period without progress after which a commitment is quiet. Default 60 minutes, per project. | |
| absence ladder | The escalation stages of one quiet episode: quiet, unresponsive, presumed abandoned. Away holds the clock. | |
| away | A known absence that holds the clock and keeps claims, up to the away limit (default 72 hours). In this mission it comes only from an operator-declared pause; declared waits arrive in part 2, and the closed-lid signal in agent-bus#225. | "blocked" |
| prompt | An alert to the owner's live session about its commitment. The lead is always told when an owner is prompted. | |
| operator step | The record the controller makes when a commitment becomes unresponsive or a lead stays absent, delivered to leads over the bus, at the named seam where operator channels attach later. | |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A quiet commitment wakes its owner and tells the lead (Priority: P1)

A lead creates a commitment for its project: "carry mission X until it merges", owned by worker seat A, tracking the mission's work ref. Work steps on that ref and messages tagged with the commitment move it. When nothing moves it for one stall window, the bus prompts worker A directly and tells the lead.

**Why this priority**: this is the incident that started #114 (no request open, nothing watched).

**Independent Test**: create a commitment, send tagged progress, let a window pass without progress, and check that the owner and the lead each receive exactly one alert for that episode; then send tagged progress and check the episode closes.

**Acceptance Scenarios**:
1. **Given** an active commitment owned by seat A with a live session, **When** a stall window passes with no progress, **Then** seat A's session gets one prompt and the current lead gets one alert naming the commitment and the owner.
2. **Given** a quiet commitment, **When** any project member sends a message tagged with the commitment, or a work step happens on a tracked ref, **Then** the episode ends and the clock restarts from that progress.
3. **Given** an active commitment, **When** the owner sends untagged messages only, **Then** the commitment still goes quiet (activity is not progress).
4. **Given** the owner is the lead role, **When** the commitment goes quiet, **Then** the lead is prompted once (not twice).

### User Story 2 - Silence escalates, and the bus proposes rather than acts (Priority: P1)

If a quiet commitment stays without progress for three windows after the owner and lead were told, it becomes unresponsive: the controller makes an operator-step record and tells the lead. If it stays unresponsive for 24 hours, it is presumed abandoned: the lead gets a reassignment proposal as a decision to make. The bus never reassigns, cancels or transitions anything.

**Independent Test**: drive one commitment through quiet, unresponsive and presumed abandoned with logical time; check each stage's records and alerts, and that no work or membership state changed.

**Acceptance Scenarios**:
1. **Given** a quiet commitment whose owner and lead were told, **When** three more windows pass without progress, **Then** it is unresponsive, one operator-step record exists for that episode, and the lead gets one alert saying so.
2. **Given** an unresponsive commitment, **When** 24 hours pass without progress, **Then** it is presumed abandoned and the lead gets one reassignment-proposal alert; no obligation, delivery, seat or session changes.
3. **Given** any stage, **When** progress arrives, **Then** the episode ends and the next quiet period starts a new episode.

### User Story 3 - The operator pauses a commitment (Priority: P2)

The operator declares a pause on a commitment (for example, the owner's machine is down for maintenance). The clock is held and nothing escalates, up to the away limit (72 hours by default). Past the limit the commitment is presumed abandoned. Resuming restarts the clock.

**Independent Test**: pause a quiet commitment, pass several windows, check no prompt is sent; resume and check the clock restarts; pause again past the away limit and check the abandonment proposal.

**Acceptance Scenarios**:
1. **Given** an active commitment, **When** the operator pauses it, **Then** no stage is entered while the pause holds, and claims and work are untouched.
2. **Given** a paused commitment, **When** the away limit passes, **Then** it is presumed abandoned and the lead gets the reassignment proposal.
3. **Given** a paused commitment, **When** the operator resumes it, **Then** the clock restarts from the resume.

### User Story 4 - Owner declares a commitment kept (Priority: P1)

When the end is reached (for example, the mission merged), the owner declares the commitment kept with a required evidence ref (such as a merge commit). The lead or the operator may withdraw a commitment with a reason. A kept or withdrawn commitment is never watched again.

**Acceptance Scenarios**:
1. **Given** an active commitment, **When** the owner declares it kept with an evidence ref, **Then** it is kept, the evidence ref is stored, and no further stage is entered.
2. **Given** a keep without an evidence ref, **Then** it is refused.
3. **Given** an active commitment, **When** the lead withdraws it with a reason, **Then** it is withdrawn.

### User Story 5 - A project whose lead is gone is raised (Priority: P2)

A project with an active commitment or open obligations whose lead role has had no live session for 10 minutes is raised: the controller makes an operator-step record, and an alert is retained for the next lead that arrives.

**Acceptance Scenarios**:
1. **Given** a project with an active commitment and no live lead session for 10 minutes, **Then** one operator-step record exists for that absence and one alert waits for the next lead.
2. **Given** the lead returns before 10 minutes, **Then** nothing is raised.

### User Story 6 - Members see commitments and their state (Priority: P2)

Any project member can list and show the project's commitments: owner and the session it resolves to now, tracked refs, statement, stage, last progress and when the clock started. The roster shows an idle worker that owns an active commitment as a fact, not a stall.

### User Story 7 - Agents learn to tag progress (Priority: P2)

The agent skill text explains how to create commitments (leads), how to tag progress with `relates_to` the commitment id, how to declare one kept with evidence, and why untagged progress lets a commitment go quiet.

### Edge Cases

- The owner role has no live session when a prompt is due: the lead is told that the owner could not be reached, and the prompt is not held for an agent that is gone.
- No live lead when the lead is to be told: the alert is retained for the next lead that arrives (existing alert retention).
- A role owner held by more than one live member: creation refuses a role that is not unique in the project (a worker needs a named seat).
- A tracked ref that is a substring of a `work_ref`: no match (equality only).
- Progress tagged with a commitment of another project, or a kept or withdrawn commitment: refused.
- Thresholds changed by policy while a stage is pending: the next check uses the new values.
- Store reopened after restart in the middle of a stage: the ladder resumes from persisted state without repeating a stage's alerts.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|
| FR-001 | Existing contract preserved | As a lead or worker, I want every existing work, message, alert and MCP behaviour unchanged except where this spec widens it, so that nothing that works today breaks. | High | Open | ratchet | yes. Positive control: existing slice 1, 4a, 5 and 6 vectors stay green |
| FR-002 | Create a commitment | As a project lead, the operator, or a member creating a commitment owned by its own seat or role, I want to create a commitment in my project with a statement, an owner (a role held by exactly one member, or a named seat) and zero or more tracked refs, so that the bus watches it. Replay with the same retry key returns the original result. (Kent Q1, Q2) | High | Open | build | no |
| FR-003 | Progress counts only when tagged or tracked | As an owner, I want only work steps on a tracked ref and messages whose `relates_to` names the commitment to count as progress, from any project member. (Kent Q7) | High | Open | build | no |
| FR-004 | Tag a message with a commitment | As any project member, I want to send a question, progress or blocker message with `relates_to` naming an active commitment of my project, on the CLI, HTTP and MCP. | High | Open | build | no |
| FR-005 | Quiet: prompt the owner, tell the lead | As the bus, after one stall window without progress, I want to prompt the owner's live session directly and always tell the lead, once each per episode. (Kent Q3, Q6) | High | Open | build | no |
| FR-006 | Unresponsive: operator step | After three further windows without progress since the owner and lead were told, I want the commitment marked unresponsive, one operator-step record made, and the lead told. (Kent Q3, Q5) | High | Open | build | no |
| FR-007 | Presumed abandoned: proposal only | After 24 hours unresponsive, or past the away limit, I want the commitment marked presumed abandoned and the lead sent a reassignment proposal as a decision; the bus never reassigns or transitions anything. (Kent Q3) | High | Open | build | no |
| FR-008 | Operator pause holds the clock | As the operator, I want to pause and resume a commitment; a pause holds the clock and keeps claims up to the away limit. (Kent Q3; away) | Medium | Open | build | no |
| FR-009 | Keep and withdraw | As the owner, I want to declare a commitment kept with a required evidence ref; as the lead or operator, to withdraw it with a reason. (Kent Q4: no authority constraint on keep beyond ownership) | High | Open | build | no |
| FR-010 | Lead absent | As the operator, I want a project with an active commitment or open obligations whose lead role has had no live session for 10 minutes raised: one operator-step record per absence, and an alert retained for the next lead. (#495 Q2) | Medium | Open | build | no |
| FR-011 | Configurable thresholds with program floors | As the operator, I want the stall window, the unresponsive window count, the unresponsive-to-abandoned time, the away limit and the lead-absent time configurable per project through the existing policy, and program-level floors for the operator-facing ones (unresponsive window count and lead-absent time). (Kent Q3; #495 Q5) | Medium | Open | build | no |
| FR-012 | Read commitments | As a project member, I want to list and show my project's commitments with owner, resolved session, tracked refs, statement, state, ladder stage, last progress and clock start. | Medium | Open | build | no |
| FR-013 | Idle owner is a roster fact | As the lead, I want the roster to show active commitments owned by each member, so that an idle worker with a commitment is visible without being a stall. (#495 Q4) | Low | Open | build | no |
| FR-014 | Skill text | As an agent, I want the installed agent-bus skill to explain creating, tagging, keeping and withdrawing commitments, and why untagged progress goes quiet. (lead scope) | Medium | Open | build | no |
| FR-015 | Away seam | As a future mission (agent-bus#225), I want one named seam through which another absence source (the closed-lid signal) can hold a commitment's clock, without building that source here. | Low | Open | build | yes. Positive control: the operator pause uses the same seam |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|---|---|---|---|---|---|
| NFR-001 | Contracts first | Every new or changed surface has its schema, refusal codes and one owning black-box vector before its implementation is approved; every frozen-contract change carries a dated freeze note. Threshold: 100% of new surfaces have an owning check. | Maintainability | High | Open |
| NFR-002 | Exactly once per stage | Each ladder stage sends at most one alert per recipient per episode, across restarts. Threshold: 0 duplicate stage alerts in the restart vector. | Reliability | High | Open |
| NFR-003 | Scoped authority, no secret exposure | Every new read and write enforces current project authority, including on replay; operator-only actions need the operator bearer. Threshold: 0 cross-project reads or writes in the authority checks; 0 bearer material in any record, alert or read. | Security | High | Open |
| NFR-004 | Lean posture | One owning check per behaviour; at most two review rounds per checkpoint; size-cap raises equal the measured delta, with the reason, in the commit that grows. | Maintainability | High | Open |
| NFR-005 | Cross-platform CI | The project's Linux, macOS and Windows checks pass on the PR with 0 failures. | Reliability | High | Open |
| NFR-006 | Store compatibility | A store written by the current `main` reopens under this mission's binary with all records intact, with no format step (format 3 widened in place; new families additive). | Reliability | High | Open |
| NFR-007 | Timing | A stage is entered within one sweep interval plus 1 second of its due time under logical time in the vectors. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|---|---|---|---|---|---|
| C-001 | Kent's rulings stand | The 2026-12-20 rulings on #114 override the research documents wherever they differ. | Business | High | Open |
| C-002 | Never acts on work | The ladder only records and alerts. It never assigns, reassigns, cancels, transitions an obligation, a delivery, a seat or a session. | Technical | High | Open |
| C-003 | Opaque refs | Tracked refs, evidence refs and reasons are stored and compared for equality only, never parsed. | Technical | High | Open |
| C-004 | Inside the Go system | No host-side helper, script or timer. The Python watchdog and `promises.json` are not imported or bridged. (agent-bus#237) | Technical | High | Open |
| C-005 | Scope boundary | Out of scope: waits (part 2); operator notification delivery (ntfy and other channels) and human quiet hours (the notification-seam mission, Kent Q5, Q9); the closed-lid signal (#225); links to Desired Outcomes (Kent Q8, later); automatic reassignment. | Business | High | Open |
| C-006 | Rare faults | A rare internal fault gets a clear refusal or a known-limitation line, unless it threatens data or security. | Technical | Medium | Open |
| C-007 | Vehicle | Full spec-kitty mission. Claude implements; Codex at its most capable model gives every review that counts (charter review rule); if Codex cannot review a WP, the WP is parked and the lead told. No metered CI Actions changes. Never push to `main`. | Business | High | Open |

### Key Entities

- **Commitment**: id, project, owner (role or seat), statement, tracked refs, state (active, kept, withdrawn), pause (operator, reason, since), ladder (stage, episode, clock start, who was told and when), end (by, at, evidence ref or reason).
- **Operator-step record**: id, project, cause (unresponsive commitment or lead absent), subject, episode, created time, delivered-to-lead message.
- **Commitment alert**: an `alert` message whose subject is a commitment or a project, with a rule naming the stage.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In the owning vectors, a commitment left without progress for one window produces exactly one owner prompt and one lead alert, and tagged progress ends the episode (100% of runs).
- **SC-002**: A commitment driven through all stages produces one operator-step record and one reassignment proposal, and 0 changes to obligations, deliveries, seats or sessions.
- **SC-003**: Untagged owner messages never count as progress in the vectors (0 false resets).
- **SC-004**: After a restart mid-ladder, 0 stage alerts are repeated.
- **SC-005**: Every existing vector suite stays green, and the PR's CI passes on all three platforms.

## Assumptions

Calls made from the record (Kent away until 2027-01-04):
- **Creation authority:** the project's lead or the operator creates commitments, and any member may create one owned by its own seat or role (lead ruling 2026-12-21, following Kent's Q4 reasoning: no authority constraints that deeper hierarchies would have to undo). Keep is by the owner (Kent Q4); withdraw by the lead or operator.
- **Unresponsive timing:** "three windows after the owner and lead were told" counts from the quiet stage's alerts.
- **Owner unreachable:** when the owner has no live session at a prompt, the lead is told the owner could not be reached; agent prompts are never held (Kent Q9).
- **Commitment-tagged message recipients:** a tagged message is delivered to the recipients it names; with none named, to the current lead; a lead tagging its own commitment without recipients records it without delivery.
- **Operator step:** delivered to leads over the bus as an alert and recorded by the controller; the seam where operator channels attach is named but no channel is built (Kent Q5; notification-seam mission).
- **Program floors:** apply to the operator-facing thresholds only (unresponsive window count, lead-absent time); a project value below its program's floor uses the floor.
- **Split:** #114 is delivered as two missions (this one, then waits), because commitments and the ladder work without waits, and waits only add a second away source and expiry entry at quiet.
