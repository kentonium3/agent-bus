# Mission Specification: Seat lifecycle: resume instead of rejoin, and the away state

**Mission Branch**: `kitty/mission-seat-lifecycle-resume-01MAD34E`
**Target Branch**: `feat/seat-lifecycle-resume` (cut from `main` at 218db550, after commitments agent-bus#243)
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead request m-1y2451sv3rdf72bx246k2i7xyl. It is mission B of the seat-lifecycle plan on agent-bus#225, and covers agent-bus#231 defect 1 and agent-bus#233 items 3 and 5. It runs under Kent's rulings of 2026-12-21 (agent-bus#225 comments; Decision Moments 01MAD357KCXE7EEZP1QCD8N3YA and 01MAD358TZW3VVT1YGBDTEHWZN).

## Intent Summary

- **Who:** an agent seat, attended or seated, whose host sleeps, loses its network or stops; and the project lead who depends on that seat.
- **Trigger:** the seat's lease lapses.
- **Outcome:** the seat comes back as the same session, with its claims and assignments. No alarm blames the agent while it is away. The lead is told once that the seat is away and until when its claims are held.
- **Rule:** the bus never mints a new identity for a returning seat unless the seat was removed on purpose.
- **Out of scope:**
  - sleep detection on the client;
  - creating seats, operator numbered questions and restart flows (mission C, `seat-entry-point-01MACZKV`);
  - moving settings into the admin configuration file (agent-bus#252).

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| **away** | A session state. The lease lapsed less than the away hold ago and the session has not returned. It holds no live authority, but its claims and assignments are held for it. | "paused" (the seat state and `seat pause` already use it), "asleep", "idle" |
| **away hold** | How long an away session's claims stay held before the session becomes `gone`: 72 hours. An admin setting. | "grace period", "claim hold" in a sense other than this |
| **resume** | A returning session continues as the same session id, keeping what it held. | "rejoin" (today's flow, which this mission keeps only as the path for a `gone` return), "re-enrol" |
| **resume window** | How long after a session's retirement by the stale-session rule it may still resume without the operator's approval: 7 days. An admin setting. | |
| **rule retirement** | Retirement by the stale-session rule (gone longer than the retirement window). | |
| **deliberate retirement** | Retirement by `session remove` or by revoking the base credential. | |
| **admin setting** | A value the admin role installs and maintains (agent-bus#252). It is a code constant for now: no flag, no policy member, no skill text, no MCP tool. | "operator-configurable" |

> **Correction, 2026-12-22 (lead m-6kh0h8hspsp6p22t2tw018v77n, Kent's 2026-12-21 ruling that these windows are admin-configurable).** In this release the away hold (72 h) and the resume window (7 d) are code constants in `internal/membership/windows.go`, not admin settings. Every place in this mission's planning artifacts that calls either window "an admin setting" (this table; spec.md :147; the decision record; the WP01, WP04 and WP10 prompts; analysis-report.md) means that. They move to `admin-settings.json` in agent-bus#296, after agent-bus#252's loader exists; that change adds their admin group and deletes `windows.go` together. Mission B adds no admin group.

## Lifecycle at a glance

```mermaid
stateDiagram-v2
    idle --> away : lease lapses (claims held, lead told once, commitments paused)
    working --> away : lease lapses
    away --> idle : the session's next authenticated call (same id, claims intact)
    away --> gone : away hold ends (today's gone effects)
    gone --> idle : resume (same id)
    gone --> retired : gone longer than the retirement window (rule retirement)
    retired --> idle : resume within the resume window
    idle --> retired : session remove or credential revocation (deliberate, not resumable)
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A laptop seat sleeps overnight and comes back by itself (Priority: P1)

The operator closes a laptop lid at 20:00 while its worker seat holds a claimed work request, and opens it at 08:00. The seat continues its work. Nothing was stalled or reassigned. The lead saw one note in the evening saying the seat was away and when the hold would end, and no stall alarm.

**Why this priority**: closing a laptop lid is normal behaviour, not a fault (agent-bus#233). Today an overnight sleep stalls in-flight work and raises alarms that blame the agent.

**Independent Test**: let a seat's lease lapse while it holds a leased claim and has a pending assignment. Advance time by 8 hours (less than the hold). Make the seat's next authenticated call. Check:
- the session id is unchanged;
- the claim is still leased by it;
- no stall alarm was recorded;
- the lead received exactly one away note.

**Acceptance Scenarios**:
1. **Given** a live session holding a leased claim, **When** its lease lapses, **Then** the session is `away`, the claim stays leased, no `delivery_stalled` or `assignee_gone` alarm is recorded, and the project's lead receives exactly one away note naming the session, "away since" and "claims held until".
2. **Given** an away session within the hold, **When** it makes its next authenticated call with its own credential, **Then** it is live again with the same session id, its claims are still leased, it needs no rejoin, acknowledgement wait or approval, and no second away note is sent.
3. **Given** an away session, **When** the lead lists the roster or reads session status, **Then** the session shows as `away`, with since and held-until times, and is not offered for new assignment.
4. **Given** an away session that owns an active commitment (through its role or seat) with no other live holder, **When** it goes away, **Then** that commitment is paused as a known absence. **When** the session returns, **Then** the pause clears.

---

### User Story 2 - A seat that stayed away past the hold resumes as itself (Priority: P1)

A Windows worker is shut down for a hardware move and comes back after four days, longer than the hold. Its claims stalled when the hold ended, and the lead was alerted as today. The seat resumes with the same identity, keeps the claims it held, and continues them with the existing evidence rules. No new conversation, wake configuration or session is needed.

**Why this priority**: agent-bus#231 defect 1. Today, an absence longer than the retirement window ends in a new identity, a hand-edited wake configuration and a fresh session with no history.

**Independent Test**: let a session pass the hold and become `gone`. Resume it. Check that the session id is unchanged and that each stalled claim is still held by it. Separately, let it pass the retirement window, and check the same within the resume window.

**Acceptance Scenarios**:
1. **Given** a session whose away hold ended, **When** the hold ends, **Then** the session is `gone`, with exactly today's effects at that moment: claims stalled, the stall alarms raised, the seat uncertain.
2. **Given** a `gone` session, **When** it returns with its own conversation and credential, **Then** it resumes with the same session id. The claims it held are still held by it, and its open assignments remain its own.
3. **Given** a session retired by the stale-session rule less than 7 days ago, **When** it returns, **Then** it resumes automatically with the same session id.
4. **Given** a session retired by the stale-session rule more than 7 days ago, **When** it returns, **Then** the resume waits for operator approval through the existing join-approval decision. **When** the operator approves, **Then** it resumes with the same session id. *(amended 2026-12-21, A-1)*
5. **Given** a session retired by `session remove` or credential revocation, **When** it tries to resume, **Then** it is refused with an exact next-step command to join fresh. No identity is reused.

---

### User Story 3 - The lead can still act on an absence (Priority: P2)

A seat really crashed, and the lead doesn't want to wait out the hold. The lead ends the hold now, with a forced cancel of the work or by removing the session, exactly as for a `gone` seat today.

**Why this priority**: holding claims for 72 hours must not trap work that the lead knows is dead (Kent's Q1 decision; leads must know about absences).

**Independent Test**: with an away session holding a claim, the lead force-cancels the work and removes the session. Both succeed at once.

**Acceptance Scenarios**:
1. **Given** an away session holding a leased claim, **When** the lead force-cancels that work, **Then** the cancel succeeds at once, and the result is the same as for a gone holder.
2. **Given** an away session, **When** the lead or operator runs `session remove`, **Then** the session is deliberately retired at once and cannot resume.

---

### User Story 4 - Every refusal on the way back names the exact command (Priority: P2)

A seat's attach or heartbeat hits a terminal refusal. The conversation shows the exact command that the bus returned, not general prose, and a session whose lease expired is told the exact resume command.

**Why this priority**: Directive 6 (Kent, 2026-12-21): the bus decides and returns the next step, and the agent doesn't infer it. Findings 7 and 10 of the Directive 6 review (agent-bus#255, agent-bus#258) route these to this mission.

**Independent Test**: drive a terminal refusal through attach, and an expired-lease refusal through a CLI call. Check that the reported next step is the server's exact command, with the conversation filled in, and that it parses against the CLI grammar.

**Acceptance Scenarios**:
1. **Given** a terminal refusal at attach whose server reply carries an exact next-step command, **When** attach reports it, **Then** the channel notification and stderr both carry that exact command.
2. **Given** a refusal whose next step is resume, **When** it is returned, **Then** the next step is the complete resume command for that conversation, and every command this mission returns parses against the CLI grammar.

### Edge Cases

- **A lead goes away.** The project has no live lead for that period. Lead-absence handling from agent-bus#243 applies unchanged, and the away note to the lead is retained and delivered when a lead next arrives, like any retained notice.
- **Several holders of a role.** A commitment owned by a role is paused only when no other live session holds that role.
- **A return in the last second of the hold.** Whichever of the hold's end and the return commits first wins. The return never sees a half-applied gone transition.
- **A bus restart while sessions are away.** The away hold and its end are recomputed from stored state. A restart neither shortens nor extends a hold, and sends no second away note.
- **Activity rules during away.** No activity rule (for example `inactive` on a leased claim, or `not_begun` on an assignment) raises an alarm against an away session.
- **Approval timing.** An approval-pending resume past the window that the operator never answers expires like any join intent. The session stays retired. *(amended 2026-12-21, A-1)*
- **The retirement window is shorter than the hold** (an admin misconfiguration). The hold still runs to its end before the session goes `gone`, and the retirement window then counts from that point.
- **An older binary.** After this version writes an away session, an older binary refuses the store, and rollback uses the migration snapshot.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | A lapse makes a session away | As a lead, I want a seat whose lease lapses to become `away` and not `gone`, so that a closed lid doesn't stall its work. While away, the session has no live authority, is not offered for new assignment, keeps its leased claims leased, and has no assignment flagged as its absence. | High | Open | [build] | no |
| FR-002 | One away note to the lead | As a lead, I want exactly one informational note per away episode, naming the session and seat and giving "away since T" and "claims held until T+hold". It is no stall alarm and needs no action. It is retained for the next lead when none is live. | High | Open | [build] | no — paired with the gone-path alarm on the same fixture |
| FR-003 | An away session returns by itself | As a seat, I want my next authenticated call within the hold to make me live again, with the same session id, claims still leased and assignments intact, so that I continue without a rejoin, acknowledgement wait or approval. | High | Open | [build] | no | *(amended 2026-12-21, A-4)*
| FR-004 | The hold ends in today's gone | As a lead, I want a session still away when the hold ends to become `gone` with exactly today's lease-lapse effects at that moment, so that a long absence is still handled. | High | Open | [build] | no — a positive control on the same fixture shows the gone effects at the hold's end and not before |
| FR-005 | A gone session resumes as itself | As a seat, I want to resume from `gone` with the same session id, keeping the claims I held (stalled claims stay held by me and continue under today's evidence rules) and my open assignments. | High | Open | [build] | no |
| FR-006 | A rule-retired session resumes within the window | As a seat, I want to resume automatically within 7 days of my rule retirement, and after operator approval through the existing join-approval decision later than that, keeping my session id as in FR-005. | High | Open | [build] | no | *(amended 2026-12-21, A-1)*
| FR-007 | A deliberately retired session doesn't resume | As an operator, I want a session retired by `session remove` or credential revocation to be refused on resume, with an exact command to join fresh, so that a deliberate removal sticks. *(amended 2026-12-21, A-6: a removed session is refused `not_member` with `data.reason` `session_retired` and the enrol command; a revoked credential or a stale epoch goes to credential recovery)* | High | Open | [build] | no — paired with FR-006's automatic resume on the same fixture |
| FR-008 | Away is a known absence for commitments | As a lead, I want each active commitment owned by an away session's role or seat, with no other live holder, paused as a known absence while the session is away, and cleared on its return or when it becomes `gone`. | High | Open | [build] | no |
| FR-009 | Away is visible | As a lead or operator, I want session status, the roster and the session view to show `away`, with since and held-until times. | Medium | Open | [build] | no |
| FR-010 | The lead can end a hold | As a lead, I want forced cancel and `session remove` to work on an away session at once, as for a gone one. | High | Open | [build] | no |
| FR-011 | The wake client follows the state | As a seat, I want my wake client to continue after an away return without re-prompting, and to take the resume path (not a new-identity join) from `gone` or a resumable retirement. | High | Open | [build] | no |
| FR-012 | Attach reports the exact command | As an operator, I want a terminal attach report to carry the server reply's own exact next-step command, on the channel and on stderr (Directive 6 review finding 10). | Medium | Open | [build] | no |
| FR-013 | Expired-lease next step is the resume command | As a seat, I want the next step of a lease-expiry refusal to be the complete resume command for my conversation, and every command this mission returns to parse against the CLI grammar (agent-bus#258). | Medium | Open | [build] | no |
| FR-014 | Skill text names resume | As an agent, I want the skill text to describe resume and away in one line each, without carrying any rule the bus returns. | Low | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Admin settings | The away hold (72 hours) and the resume window (7 days) are code constants. No flag, policy member, skill text or MCP tool reaches them. Both are listed for the single admin home in agent-bus#252. The hold's value equals the commitment away limit's default, but the two stay separate settings. | Governance | High | Open |
| NFR-002 | Lid-close acceptance | On a MacBook seat holding a claimed work request, after the lid has been closed for at least 8 hours and then opened: 0 manual steps; at most 1 confirm prompt; wake readiness fresh after answering it; the claim still leased; 0 stall alarms; exactly 1 away note to the lead. | Reliability | High | Open |
| NFR-003 | No regression | Linux, macOS and Windows CI pass with 0 product failures. Each slice gate passes with 0 harness gaps in the CI that enables it. | Reliability | High | Open |
| NFR-004 | Store compatibility | The store format advances by exactly one step, numbered 5. Rollback to the previous binary uses the migration's snapshot, and the rollback note states the refusal an older binary returns. | Compatibility | High | Open |
| NFR-005 | Bounded transitions | Away, the hold's end and resume each commit in one transaction. A restart neither shortens nor extends a hold by more than one sweep interval, and never sends a second away note. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Wording | "Admin" for the two windows and "operator" for approval decisions, per agent-bus#252's interim rule. No separate admin credential. | Governance | High | Open |
| C-002 | Seam with mission C | Mission C (`seat-entry-point-01MACZKV`) reuses this mission's resume entry point and past-window approval. Mission B owns the session side; mission C owns seat-side restart. The plan names the entry point, and the name is agreed with mission C's worker. | Technical | High | Open | *(amended 2026-12-21, A-1)*
| C-003 | Commitments seam | Built on agent-bus#243's away seam. The only change to it is accepting a second pause source for away. | Technical | High | Open |
| C-004 | Directive 6 | The bus decides away, the hold's end, resumability and approval, and returns the exact next step. Agents only follow returned commands. No skill text carries a rule. | Governance | High | Open |
| C-005 | Lean delivery | No client sleep detection, no new decision-record family, and no new refusal code where an existing one fits. | Technical | Medium | Open |
| C-006 | Warnings | Any new warning uses the warning command field from agent-bus#257 once that lands. This mission merges it in rather than inventing its own. | Technical | Medium | Open |

### Key Entities

- **Session**: gains the state `away` and records when it went away and when its hold ends. It keeps its id and incarnation semantics through away and resume. It records whether a retirement was by rule or deliberate, and when.
- **Claim (delivery)**: stays leased while its holder is away. It stalls only when the holder becomes `gone`, as today.
- **Away note**: an informational notice to the project's lead, one per away episode. It is retained when no lead is live.
- **Commitment pause**: agent-bus#243's away seam, with a second source for away besides the operator.
- **Join intent with approval**: the existing decision the operator answers. It is reused for a past-window resume. *(amended 2026-12-21, A-1: not used by this mission)*

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A seat whose host sleeps for 8 hours while holding work continues it with 0 manual steps and 0 stall alarms, and its lead receives exactly 1 away note — [build] · no-op passable: no
- **SC-002**: A seat absent for longer than the hold, or retired by the stale-session rule within the resume window, returns under the same identity in 100% of cases. 0 new conversations, wake configurations or sessions are needed — [build] · no-op passable: no *(amended 2026-12-21, A-2)*
- **SC-003**: A seat retired by rule longer ago than the resume window returns only after 1 operator approval, and a deliberately removed seat never returns under its old identity — [build] · no-op passable: no *(amended 2026-12-21, A-1)*
- **SC-004**: Every next-step command this mission returns runs as given, with 0 missing required options — [build] · no-op passable: no
- **SC-005**: The lead can end any hold at once; the time from the lead's decision to the work being released is a single command — [ratchet] · no-op passable: no *(amended 2026-12-21, A-3)*

## Assumptions

- The retirement window, which is a project policy value today, keeps its meaning but counts from the end of the away hold. That's how a session goes `gone` at the hold's end.
- A lead going away is handled by agent-bus#243's lead-absence rules without change.
- The seat's own state while its session is away (uncertain or kept) is a plan decision, agreed with mission C. It doesn't change any requirement here.

## Dependencies

- `main` at 218db550: mission A (agent-bus#251) and commitments (agent-bus#243).
- agent-bus#257, the warning command field, lands later and is merged in.
- Mission C plans on this mission's resume entry point.


## Amendments

Rulings made after the post-plan review, round 1 (research.md R-14). Each one is dated and cited. The text above keeps its original wording, with a marker where an amendment applies.

- **A-1 (2026-12-21, Kent, relayed by the lead in m-2gk2tvhs4937wdkq3b97idp7x0; first ruled by the lead in m-a5hc9pdgtxko9vjgbhtmk7oko6): no past-window resume.** This applies to FR-006, scenario 4, SC-003, C-002, the "Approval timing" edge case and the "Join intent with approval" entity. A rule-retired session resumes automatically within the 7-day window. Past the window it isn't resumed: it is refused `not_member` with the exact command to enrol fresh. There is no operator approval for a past-window resume, and none is planned. This replaces Kent's earlier ruling 1 ("confirmation after 7 days"). Mission C's seam is "resume within the window; past it, enrol fresh".
- **A-2 (2026-12-21, review finding 6): resume needs a free place.** A resume from rule retirement also needs the role's capacity and the conversation to be free, because retirement released both. If a fresh session has taken either, the resume is refused with an exact next step. SC-002 counts only resumes whose place is still free.
- **A-3 (2026-12-21, review finding 15): SC-005 is per command.** "Released" means each command's actual effect. A forced cancel withdraws the named delivery. `session remove` ends the session, and its claims stall as they do today.
- **A-4 (2026-12-21, the lead, m-a5hc9pdgtxko9vjgbhtmk7oko6): an away join rotates.** An explicit `session join` on an away session rotates the credential and bumps incarnation, as a gone rejoin does. Only the ordinary-call return (FR-003) keeps the credential in place.
- **A-5 (2026-12-21, the lead, m-hpzw0heg1bb7h0b66zqp8cdg02): pre-cutover retirements don't resume.** The format-5 migration records every session already `retired` in a format-4 store as a deliberate retirement, so none resumes automatically. A format-4 store can't show whether an operator later tried to remove a rule-retired session, so no timestamp is read as evidence of cause.
- **A-6 (2026-12-21, the lead, m-hpzw0heg1bb7h0b66zqp8cdg02): a machine-readable non-resumable retirement.** When a retired session can't resume (deliberate, past the window, or slot or conversation taken), the bus refuses `not_member` with `data.reason = "session_retired"`. Its `next_step.command` is the exact enrol command with `--project`, plus a fresh-conversation hint when the old conversation is taken. The CLI clears exactly the local binding that received the refusal. A revoked base credential or a stale identity epoch goes to the existing credential-recovery path, not to enrolment.
