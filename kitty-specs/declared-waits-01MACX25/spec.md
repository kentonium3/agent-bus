# Mission Specification: Declared waits

**Mission Branch**: `kitty/mission-declared-waits-01MACX25`. Target: `feat/waits`, then a PR into `main`.
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead work request m-w39sbcrvdav1p7ti34j9g2gumt (program lead, 2026-12-20): agent-bus#114, commitments and waits. This mission is **part 2 of 2**: declared waits. Part 1 (`commitments-01MAB60T`, PR #243) built commitments and the absence ladder. The lead's message of 2026-12-21 adds #250 and #244 to this mission, plus the lesson from long sub-agent gate runs.

## Confirmed intent

**Discovery: minimized.** Kent decided the design on 2026-12-20 ([agent-bus#114 rulings](https://github.com/kentonium3/agent-bus/issues/114#issuecomment-7897421001)). The lead answered the four open scope questions on 2026-12-21; each is recorded as a resolved Decision Moment. Sources, in order of authority:
1. Kent's rulings.
2. The lead's answers.
3. The research in local-agent-bus PRs #496 (`docs/research/promises-and-waits.md` §5.2–5.3) and #495 (`docs/research/stall-detection-114.md` §6.2), where "promise" now reads **commitment**.
4. agent-bus#237: everything ships inside the Go system.

Kent is travelling until 2027-01-04. Where the record settles a question, this mission follows it and records the call as an assumption.

**Terminology (Kent, 2026-12-21, relayed by the lead; agent-bus#252).** Kent's "configurable by the operator" means **admin**-configurable. The **admin** installs, configures and maintains the suite: defaults, caps, thresholds and channels. The **operator** runs agents and makes decisions. In this mission, the wait caps, the renewal limit and the policy members are admin-configurable. "Operator" is kept for waits on a human decision (`awaited.kind: operator`), for the decision ref that meets them, and for extension past the limits. Nothing new is built for the admin role: both roles still use today's operator credential.

**Admin settings home (Kent's ruling on agent-bus#252, relayed by the lead 2026-12-21).** Admin settings (wait caps, renewals, stall windows, away limits, quiet hours) must not be settable from everyday surfaces. Until there is a UI and permissions, they belong in a JSON config file the admin edits and the control suite reads, designed so a separate admin credential can be added later. That file does not exist yet, and this mission does not build it: the wait caps are code constants. **Gap:** the caps are not admin-configurable until #252 lands.

- **Primary actors:**
  - the **owner** of a commitment, and the **holder** of a request (the assignee of an obligation), who declare what they are waiting on;
  - the **project lead**, who may declare or clear a wait on a project commitment and is told when a wait ends badly;
  - any **project member**, who may report that an awaited outside event happened;
  - the **operator**, who alone may extend a wait past its limits.
- **Trigger:**
  - On 2026-12-02 two workers waited 3–5 hours on PR CI, and nobody was told.
  - Over December one wait on Kent was renewed four times in four days.
  - On 2026-12-21 both workers' requests tripped `inactive` episodes 9 to 20 times or more, while their sub-agents ran 30–60-minute gate runs (vector gate, Codex review).
  - Today the only way to say "I am waiting" is prose, which the bus cannot see.
- **Outcome:**
  - A wait is declared to the bus with a reason, the thing awaited and a deadline. While it is open, the ladder holds: a commitment is away, and a request's `inactive` rule is suspended.
  - The wait ends when its event happens, when it is cleared, or at its deadline. An expired wait re-enters the ladder at quiet, so silence after a missed deadline is caught.
  - Renewals are bounded; past the limit only the operator can extend.
  - Waits on the operator are listable, so the "WAITING ON KENT" queue becomes records instead of prose.
- **Invariant:** the bus never polls GitHub or any outside system, never parses a wait's ref, and never acts on work because a wait opened or closed. It only holds, resumes, records and alerts.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| wait | A declared, deadline-backed expectation of one event, about one subject. It has a reason, a deadline, the thing awaited, and a renewal count. | "block", "hold", "pause" (pause is the operator's; a wait is the owner's) |
| subject | What a wait holds: a commitment (part 1), or one obligation (a request held by its assignee). | |
| awaited event | What the wait is for. Four kinds: **operator** (a decision by the operator), **commitment** (another commitment kept), **obligation** (a request completed), **external** (an outside event named by an opaque ref, such as a CI run or a PR). | |
| open | A wait whose event has not happened, that is not cleared, and whose deadline has not passed. Only open waits hold. | "active" (that word belongs to commitments) |
| met | The awaited event happened. Met counts as progress on the subject. | |
| cleared | The declarer, the owner or holder, the lead or the operator ended the wait without the event. Cleared is not progress. | |
| expired | The deadline passed while the wait was open. The subject re-enters the ladder at quiet. | |
| failed | The awaited record ended badly: a commitment withdrawn, or a request failed or cancelled. The owner and the lead are told. | |
| renewal | An extension of a wait's deadline. Renewals are counted across waits on the same subject and the same awaited event, so replacing a wait does not reset the count. | |
| away | Part 1's term: a known absence that holds a commitment's clock up to the away limit. An open wait on a commitment is an away source. | |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A worker waits on CI inside its own request (Priority: P1)

A worker holds a begun request. It has pushed a PR and needs CI to finish, so it declares a wait on its request, with the CI run's ref as an external event, a reason and a two-hour deadline. While the wait is open, that request's `inactive` rule does not fire. When CI finishes, any project member reports the event by its ref. The wait is met, the request's clock restarts from the report, and nobody is alerted.

**Why this priority**: the 2026-12-02 incident and the 2026-12-21 gate-run episodes are the main reason waits exist (lead, 2026-12-21).

**Independent Test**: begin a request, declare a wait on it, then pass more than the `inactive` window. Check that no `inactive` alert is raised. Report the event and check that the wait is met and the request's quiet clock restarts.

**Acceptance Scenarios**:
1. **Given** a begun request held by worker A, **When** A declares an external wait on it with a deadline within limits, **Then** the wait is open and the request raises no `inactive` alert while it stays open.
2. **Given** an open external wait with ref R, **When** any project member reports that R happened, **Then** the wait is met and the request's `inactive` clock restarts from the report.
3. **Given** an open wait on a request, **When** its deadline passes without the event, **Then** the wait is expired and that request's `inactive` alert is raised at once, to the holder and the lead as today.
4. **Given** a request held by worker A, **When** worker B tries to declare a wait on it, **Then** it is refused; only the holder or the operator may.

### User Story 2 - A commitment waits, and the ladder holds (Priority: P1)

The owner of a commitment declares a wait: for example, on the operator's decision about a design question, or on another commitment being kept. While the wait is open the commitment is away: its clock is held and no stage is entered. When the wait is met, that counts as progress and the clock restarts. When it expires, the commitment enters the ladder at quiet, the owner is prompted and the lead is told.

**Independent Test**: create a commitment and declare a wait, then pass several stall windows. Check that no stage is entered. Let the wait expire and check that the quiet alerts are sent once.

**Acceptance Scenarios**:
1. **Given** an active commitment, **When** its owner or the lead declares a wait on it, **Then** no stage is entered while the wait is open.
2. **Given** a commitment waiting on another commitment, **When** that one is kept, **Then** the wait is met automatically, and the waiting commitment's clock restarts.
3. **Given** a commitment with an open wait, **When** the deadline passes, **Then** the wait is expired and the commitment enters at quiet: the owner is prompted and the lead is told, once each.
4. **Given** a commitment waiting on a request, **When** that request fails or is cancelled, **Then** the wait fails, the owner and the lead are told once, and the commitment's clock resumes.
5. **Given** a quiet or unresponsive episode, **When** a wait is declared, **Then** the episode is suspended, not closed. If the wait is cleared or expires, the same episode resumes at its stage; if it is met, the episode ends.

### User Story 3 - Renewals are bounded; the operator decides beyond them (Priority: P1)

A wait may be renewed once. Its deadline may be at most 24 hours ahead, or 72 hours for a wait on the operator. The count follows the subject and the awaited event, so clearing a wait and declaring a new one on the same event does not reset it. Past the limit, only the operator can extend.

**Independent Test**: declare a wait, renew it once, and check that a second renewal is refused for the owner. Clear it, declare a new wait on the same event, and check that its renewal is also refused. Check that the operator's extension is accepted.

**Acceptance Scenarios**:
1. **Given** a wait with no renewals, **When** its declarer renews it within the cap, **Then** the deadline moves and the renewal count is 1.
2. **Given** a wait renewed once, **When** a non-operator renews it again, **Then** it is refused with a code that names the operator as the one who can extend.
3. **Given** a cleared wait renewed once, **When** a new wait is declared on the same subject and the same event, **Then** it starts with the inherited count, and its first renewal is refused for non-operators.
4. **Given** a deadline more than 24 hours ahead (72 hours for an operator wait), **When** declared or renewed by a non-operator, **Then** it is refused.
5. **Given** any wait, **When** the operator extends it, **Then** the extension is accepted and recorded as the operator's.

### User Story 4 - Waits on the operator are a list, not prose (Priority: P2)

The lead and the operator can list every open wait in a project, and every open wait on the operator across the projects they can see, with the subject, the declarer, the reason, the deadline and the renewals. The operator meets an operator wait by recording a decision ref on it.

**Acceptance Scenarios**:
1. **Given** open waits of several kinds, **When** a member lists the project's waits, **Then** each open wait is shown with its subject, kind, ref, reason, declarer, deadline and renewal count.
2. **Given** an open operator wait, **When** the operator records a decision ref on it, **Then** the wait is met and the decision ref is stored.

### User Story 5 - Members see waits where they already look (Priority: P2)

Showing a commitment shows its open waits. Reading a request shows the holder's open wait on it. The roster shows each member's open waits, so a waiting worker is a visible fact, not a stall.

### User Story 6 - Agents learn when to declare a wait (Priority: P2)

The installed agent-bus skill explains how to declare a wait, report an event, renew and clear. It teaches the long-gate-run lesson: before launching a sub-agent run expected to outlast the stall window (a vector gate, a Codex review), the owner declares an external wait with a ref naming the run, and clears it, or reports it, when the run comes back.

### User Story 7 - Capacity follows D97 (Priority: P2)

A member whose project acknowledgement is stale can still propose and read capacity. The response carries the `acknowledgement_stale` warning, as every other D97 operation does, instead of the refusal `acknowledgement_required`. (#250, option 2; lead 2026-12-21.)

**Acceptance Scenarios**:
1. **Given** a member with a stale project acknowledgement, **When** it sends `capacity.request` or `capacity.read`, **Then** the result is `ok` with the `acknowledgement_stale` warning.
2. **Given** the same member, **When** it replays a `capacity.request`, **Then** the replay is `ok` with the warning.

### Edge Cases

- **Waits overlapping on one subject:** several open waits may hold one subject. The subject is held while any of them is open. An expiry raises at once, even while other waits stay open (one expiry, one alert). *Amended 2026-12-21 (plan, research "Calls recorded"):* an expired wait is recorded at once. The subject re-enters the ladder only when no hold remains, so an owner legitimately waiting on something else is not prompted.
- **Ref reported more than once:** the second report changes nothing.
- **Exact match only (lead, 2026-12-21):** a report meets only waits whose ref is exactly equal. A report of `pr:x#1` meets neither `pr:x#10` nor `pr:x`.
- **Ref reported before the wait is declared:** an event reported before the wait exists does not meet it. The declarer reports again, or clears.
- **External ref that matches waits in two projects:** a report meets only the waits in the reporter's project.
- **A request completed by its holder with a wait still open:** the wait is cleared with the request; no alert.
- **A commitment kept or withdrawn with a wait open:** its waits are cleared; no alert.
- **The away limit (part 1, default 72 hours) is reached while waits keep a commitment away:** the commitment is presumed abandoned as in part 1. The operator can extend the waits, but not the away limit.
- **Wait declared on a commitment that is already away by operator pause:** accepted. The commitment stays away until both end.
- **Store reopened after a restart in the middle of a wait:** the wait keeps its deadline. An expiry that passed during the downtime is applied once on the first sweep.
- **Waited-on record in another project:** refused at declare (waits stay inside one project).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|
| FR-001 | Existing contract preserved | As a lead or worker, I want every existing behaviour unchanged except where this spec widens it, or where FR-012 changes capacity and commitments to follow D97, or FR-015 to FR-017 add members, so that nothing that works today breaks. | High | Open | ratchet | yes. Positive control: the existing slice 1, 4a, 5 and 6 vectors stay green |
| FR-002 | Declare a wait on a request | As the holder of a begun request, or the operator, I want to declare a wait on that request with a reason, the awaited event (kind and ref) and a deadline, so that its `inactive` rule is suspended while the wait is open. Replay with the same retry key returns the original result. (lead Q1) | High | Open | build | no |
| FR-003 | Declare a wait on a commitment | As a commitment's owner, the project lead or the operator, I want to declare a wait on an active commitment, so that the commitment is away (its clock held) while the wait is open. (Kent Q3) | High | Open | build | no |
| FR-004 | Report an external event | As any project member, I want to report that an external event with ref R happened, so that every open external wait in my project whose ref equals R is met. The bus never polls an outside system. (Kent; #495 Q3) | High | Open | build | no |
| FR-005 | Automatic meeting and failure | As a waiting owner or holder, I want a wait on a commitment met when that commitment is kept, and a wait on a request met when it completes. I want the wait failed when the commitment is withdrawn or the request fails or is cancelled; the owner and the lead are told once, under the last-hold rule (only when no other hold remains on the subject). (Clarified 2026-12-21, analysis fix U3.) | High | Open | build | no |
| FR-006 | Operator decision meets an operator wait | As the operator, I want to meet an operator wait by recording a decision ref on it. | Medium | Open | build | no |
| FR-007 | Clear | As the declarer, the owner or holder, the lead (for a commitment) or the operator, I want to clear an open wait. Clearing ends the hold, does not count as progress, and resumes any suspended episode at its stage. | High | Open | build | no |
| FR-008 | Expiry enters at quiet | As the bus, when an open wait's deadline passes, I want the wait expired. A commitment then enters the ladder at quiet (owner prompted, lead told, once each). A request then has its `inactive` alert raised at once. (Kent: "an expired wait enters at quiet") | High | Open | build | no |
| FR-009 | Suspend, don't close | As the bus, I want a wait declared during an open episode to suspend it. The episode resumes at its stage when the hold ends by clear, expiry or failure, and closes when the wait is met. | High | Open | build | no |
| FR-010 | Bounded deadlines and renewals | As the admin, I want a non-operator deadline capped at 24 hours ahead (72 hours for an operator wait) and one renewal. The renewal is counted across waits on the same subject and the same awaited event. Past either limit, only the operator may extend, and the refusal says so. These limits are admin settings. Admin settings must not be settable from everyday surfaces (no CLI command or flag an agent can reach, no skill text, no MCP tool, no policy published from the charter), and are to live in an admin JSON config file that #252 designs. Until that exists, the limits are code defaults, and this mission adds no surface that sets them. Amended 2026-12-21 (Kent's ruling on agent-bus#252, relayed by the lead 2026-12-21). (Kent Q3; #496 Q3. Amended 2026-12-21, plan alignment point 5 accepted by the lead: no program floors on caps, because a floor raises a minimum.) | High | Open | build | no |
| FR-011 | Read waits | As a project member, I want to list a project's open waits (filterable to operator waits), see a commitment's waits when it is shown, see a request's wait when it is read, and see each member's open waits in the roster. (#114 item 4) | Medium | Open | build | no |
| FR-012 | Capacity and commitments follow D97 | As a member with a stale project acknowledgement, I want `capacity.request`, its replay, and `capacity.read` to succeed with the `acknowledgement_stale` warning, instead of being refused. The D97 freeze row is amended to name both operations, and the restored standing gate is removed. (#250 option 2; lead 2026-12-21) Commitment create, keep, withdraw and read (including replay) follow D97 and D99 the same way (lead ruling 2026-12-21; WP06 T040). | Medium | Open | build | no |
| FR-013 | Skill text, including long gate runs | As an agent, I want the installed agent-bus skill to explain declaring, reporting, renewing and clearing waits, including declaring an external wait before a long sub-agent gate run and clearing or reporting it afterwards. (lead Q3) | Medium | Open | build | no |
| FR-014 | Commitments cleanup | As a maintainer, I want #244's consolidation done in the files this mission touches, and its coverage gaps closed where they are likely in normal use. The rest stay recorded as notes, and #244 closes from the PR. (lead Q4, lean rule) | Low | Open | build | yes. Positive control: the existing commitments vectors stay green after each consolidation |
| FR-015 | Commitment read shows what comes next | As a commitment owner or lead, I want a commitment read to return the next ladder stage and its deadline (`next_stage`, `next_due_at`, both omitted when there is no next stage; analysis re-check 2026-12-21) from the bus's own `nextStage`, so I don't work it out from thresholds and floors. While a wait holds, they show the only due stage, abandonment at the away limit. (Directive 6 review, docs/reviews/directive-6-2026-12-21.md (PR #255), finding 4; lead, 2026-12-21.) | High | Open | build | no |
| FR-016 | Alerts say who is told, why, and what to run | As the recipient of a commitment alert, I want it to say whether I am the owner or the lead (`recipient_role`), carry an exact `commitment read` command, carry `owner_unreachable` on the unresponsive alert as on the quiet one, and give a `cause` that separates `no_progress` from `away_limit`. The abandonment text must not suggest keep to the lead, since only the owner keeps. A commitment read also lists the actions this caller may take. (Directive 6 review, docs/reviews/directive-6-2026-12-21.md (PR #255), finding 5; lead, 2026-12-21.) | High | Open | build | no |
| FR-017 | Progress says which clock it restarted | As a sender of tagged progress, I want the send receipt to carry `progress_recorded_for`: the request or the commitment, omitted when nothing was recorded (analysis re-check 2026-12-21). Then I can see whether my message counted. (Directive 6 review, docs/reviews/directive-6-2026-12-21.md (PR #255), finding 13; lead, 2026-12-21.) | Medium | Open | build | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|---|---|---|---|---|---|
| NFR-001 | Contracts first | Every new or changed surface has its schema, refusal codes and one owning black-box vector before its implementation is approved. Every frozen-contract change carries a dated freeze note. Threshold: 100% of new surfaces have an owning check. | Maintainability | High | Open |
| NFR-002 | Exactly once | An expiry, a failure, or a resumed stage sends at most one alert per recipient, across restarts. Threshold: 0 duplicate alerts in the restart vector. | Reliability | High | Open |
| NFR-003 | Scoped authority, no secret exposure | Every new read and write enforces current project authority, including on replay. Extending past a limit needs the operator bearer. Threshold: 0 cross-project reads, writes or event matches in the authority checks; 0 bearer material in any record, alert or read. | Security | High | Open |
| NFR-004 | Lean posture | One owning check per behaviour. At most two review rounds per checkpoint. Size-cap raises equal the measured delta, with the reason, in the commit that grows. | Maintainability | High | Open |
| NFR-005 | Cross-platform CI | The project's Linux, macOS and Windows checks pass on the PR with 0 failures. | Reliability | High | Open |
| NFR-006 | Store compatibility | A store written by `main` (with part 1 merged) reopens under this mission's binary with all records intact, and with no format step (new families additive). | Reliability | High | Open |
| NFR-007 | Timing | An expiry is applied within one sweep interval plus 1 second of its deadline, under logical time in the vectors. | Performance | Medium | Open |
| NFR-008 | No added write cost on idle sweeps | A sweep with no wait due writes nothing. Threshold: equal storage-commit counts for the `internal/api` tests with and without this mission, within 1%. (Lesson from #243 and #245: Windows pays for every commit.) | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|---|---|---|---|---|---|
| C-001 | Kent's rulings stand | The 2026-12-20 rulings on #114 override the research documents wherever they differ. | Business | High | Open |
| C-002 | Never acts on work | Waits only hold, resume, record and alert. They never assign, reassign, cancel or transition an obligation, a delivery, a seat or a session. | Technical | High | Open |
| C-003 | Opaque refs | Wait refs, event refs, decision refs and reasons are stored and compared for equality only, never parsed. | Technical | High | Open |
| C-004 | Inside the Go system, no polling | No host-side helper, script or timer. The bus never calls GitHub or any outside system; outside events arrive only as reports from members. A CI-watching reporter, if wanted, is a separate Go mission. (agent-bus#237) | Technical | High | Open |
| C-005 | Scope boundary | Out of scope: operator notification channels and human quiet hours (Kent Q5, Q9); the closed-lid signal (#225); links to Desired Outcomes (Kent Q8); automatic reassignment; a CI watcher; waits across projects or programs. | Business | High | Open |
| C-006 | Rare faults | A rare internal fault gets a clear refusal or a known-limitation line, unless it threatens data or security. | Technical | Medium | Open |
| C-007 | Vehicle | Full spec-kitty mission. *(Superseded 2026-12-21 by Kent's model ruling, relayed by the lead, until 2026-12-26: Codex gpt-6.2-astra implements; the strongest Claude model, Fable 5.2 else Opus 5.5, reviews each WP; post-plan and post-merge reviews stay on Codex.)* Claude implements; Codex at its most capable model gives every review that counts. If Codex cannot review a WP, the WP is parked and the lead told. Post-plan and post-merge Codex reviews. No metered CI Actions changes. Never push to `main`. | Business | High | Open |
| C-008 | Ordering | Implementation starts only after part 1 (PR #243) and mission A are on `main`. `feat/waits` takes `main` before any WP touches capacity or commitments. Freeze rows take the next free D-numbers at that point. *(Superseded 2026-12-21: the lead allocates freeze numbers; this mission's row is D108, kept at the end of the table.)* Planning may proceed first. | Business | High | Open |

### Key Entities

- **Wait**: id, project, subject (commitment id, or the request and its delivery), awaited event (kind and ref), reason, declarer (session and role), declared time, deadline, renewal count (inherited across waits on the same subject and event), state (open, met, cleared, expired, failed), and the ending (by whom, when, the decision or event ref).
- **Event report**: project, ref, reporter, time. It meets the matching open external waits in that project.
- **Wait alert**: an `alert` message about a wait that expired or failed, naming the subject and the rule.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In the owning vectors, a request with an open wait raises 0 `inactive` alerts across 3 windows, and raises exactly one at expiry. — [build] · no-op passable: no
- **SC-002**: A commitment with an open wait enters no stage across 3 windows. At expiry, exactly one owner prompt and one lead alert are sent. — [build] · no-op passable: no
- **SC-003**: A reported external event meets 100% of the matching open waits in the reporter's project, and 0 waits in other projects. — [build] · no-op passable: no
- **SC-004**: Renewals past the limit are refused for every non-operator, including through a replacement wait, in 100% of the vector cases. — [build] · no-op passable: no
- **SC-005**: After a restart, 0 expiry or failure alerts are repeated. — [build] · no-op passable: no
- **SC-006**: Every existing vector suite stays green, apart from the capacity and commitment stale-acknowledgement steps FR-012 changes on purpose, and the PR's CI passes on all three platforms. — [ratchet] · no-op passable: yes. Positive control: the changed capacity steps fail before FR-012 and pass after it

## Assumptions

Calls made from the record (Kent away until 2027-01-04):
- **Who declares:**
  - **On a commitment:** its owner, the project lead or the operator (#496 §5.2).
  - **On a request:** its holder or the operator. A requester waiting on someone else's request declares a commitment-subject wait naming that request, or an obligation wait on its own request (#495 §6.2).
- **Who reports an external event:** any project member. The report is recorded with its reporter, so a false report is attributable. Kent's "satisfied from outside the bus" is read as satisfied by an outside event that a member reports, never by the bus polling (#237).
- **Operator waits:** the 72-hour cap replaces the 24-hour one, with the same single renewal (Kent: "72 h when waiting on the operator").
- **"An expired wait enters at quiet":** read as "no later than quiet". An episode already at a higher stage resumes at that stage, rather than dropping back to quiet (#496 §5.3, suspend and don't close).
- **Requests:** a wait on a request suspends only that delivery's `inactive` rule. It never holds a commitment that tracks the request (#496 §5.2).
- **Away limit:** waits are an away source, so part 1's away limit still bounds the whole away spell. The operator extends waits, not the limit.
- **Event before wait:** a report does not meet a wait declared after it. Keeping no history of unmatched reports keeps the store small, and the declarer can report again.
- **Long gate runs:** no new kind of wait. The external kind with a ref naming the run covers them (lead Q3).

## Reference notes

**Known causes of a seat waiting without the bus knowing** (context for `not_begun` and `inactive` alerts; no new machinery). A declared wait covers only waits the agent knows about. These causes are invisible to the bus and still surface as the existing alerts:
- **A provider UI panel left open** (Kent, 2026-12-21, relayed by the lead). On the Mac seat, a Claude Code `/usage` panel left open in the session held incoming wakes in a queue until Esc was pressed, so assigned work stayed un-begun. The cure is operator action at the terminal; the bus cannot see or clear it.
- **A long sub-agent or gate run with no declared wait** (the 12-21 vectorgate and Codex runs, decision `long_gate_runs`). The cure is the skill guidance (WP06): declare an external wait before the run.
