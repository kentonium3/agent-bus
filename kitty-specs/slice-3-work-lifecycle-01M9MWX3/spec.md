# Mission Specification: Slice 3: work lifecycle

**Mission Branch**: `kitty/mission-slice-3-work-lifecycle-01M9MWX3`. Target: `feat/slice-3-work-lifecycle`, then a PR into `main`.
**Created**: 2026-12-12
**Status**: Draft
**Input**: Lead request (program lead, 2026-12-12): the slice 3 work-lifecycle brief, `~/agent-notes/agent-bus-go-p5/slice3-work-lifecycle-brief.md`, with the lead's rulings at its head.

## Confirmed intent

**Discovery: minimized.** The lead ruled that the brief and its rulings are the confirmed intent, so no interview was held. The intent is summarized here.

- **Primary actors:**
  - an assigned **worker**, which receives a work request and executes it;
  - the **requester**, normally the project lead, who assigned it;
  - the **current lead**, which may be a successor to the requester.
- **Trigger:** a work request is assigned, and then one of these happens:
  - the worker does not begin it;
  - the worker begins it and goes silent;
  - the worker needs to hand it back;
  - the lead needs to stop it;
  - someone needs to discuss it.
- **Outcome:** every daily-use work action of the Python bus has a Go equivalent. No obligation is lost and no execution is accidentally repeated.
- **Invariant:** only two things close an obligation: a guarded finish by the assignee, or an authorized cancellation. These never close one:
  - reads;
  - transport acknowledgements;
  - progress, question or blocker messages;
  - replies to other messages;
  - wake notifications.

  Open work never expires silently.
- **Scope split:** this mission delivers the brief's FR-01..FR-10. FR-11..FR-14 (promises, waits and the full scope of #114) are a separate mission that waits on Kent's go. This mission does not claim to close #114.
- **Rulings (2026-12-12):**
  - **Stall rules** cover assigned work only:
    - not begun for 15 minutes;
    - inactive for 60 minutes;
    - holder lost;
    - assignee gone.

    Thresholds are per-project policy. Inactivity evidence is explicit work-related progress or monitoring updates. Heartbeats, reads and unrelated traffic do not count.
  - **Cancellation** may come from the current requester or the current lead. Successor behaviour is documented.
  - **Capacity changes** are non-binding, inspectable proposals only.
  - **Work inspection** keeps the existing two-read flow: work read, then message read. A selector is added only if acceptance shows it is needed.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| work request | A message that assigns work to one assignee. Its ID is the work identity. | "task", or "work item" as a separate entity |
| obligation | The open duty to answer a work request: `open`, then `completed`, `failed` or `cancelled`. | "job" |
| delivery | The assignee's copy of the request: `pending`, `leased` (begun), `stalled`, `acknowledged` or `withdrawn`. | "claim", for the delivery itself |
| begin | Taking the delivery's execution claim. | "claim", "dispatch" |
| finish | The guarded terminal answer, with an outcome. | "respond", "deliver", "complete" |
| defer | The holder gives the delivery back without executing it. | "release", "requeue" |
| cancellation request | A cooperative request to stop begun work. It does not close the obligation. | "cancel" alone, for the cooperative case |
| capacity proposal | A recorded, non-binding suggestion to change a role's concurrent-work limit. | "capacity change" |
| stall episode | One continuous period during which a stall rule holds for one delivery. It raises at most one alert. | |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Worker hands work back safely (Priority: P1)

A worker has begun a work request. Before doing anything external, it realizes it cannot proceed now, for example because it is on the wrong machine or a dependency is missing. It defers the request, declaring that no external effect started. The request returns to waiting, the obligation stays open, and the not-begun clock starts again.

**Why this priority**: today begun work can only be finished or force-cancelled. Without a safe way to hand work back, a worker either sits on work it cannot do or reports a false failure.

**Independent Test**: through the built binary, assign a request, begin it, defer it, and confirm it can be begun again and the obligation is still open.

**Acceptance Scenarios**:

1. **Given** a begun request held by the worker, **When** the worker defers it with the no-effect declaration, **Then** the delivery is pending again, the obligation stays open, and the request can be begun again.
2. **Given** a request the caller does not hold, **When** the caller defers it, **Then** the request is refused with `state_conflict` and nothing changes.
3. **Given** a defer without the no-effect declaration, **When** it is submitted, **Then** it is refused and the delivery stays begun.
4. **Given** a deferred request, **When** the not-begun threshold passes with no new begin, **Then** one not-begun alert is raised.

---

### User Story 2 - Lead asks a working worker to stop (Priority: P1)

The lead decides that work the worker has already begun is no longer wanted, and sends a cooperative cancellation request. The worker is notified. If the work has not happened yet, the worker finishes with outcome `cancelled`. If it has already happened, the worker reports honestly with `completed` or `failed`.

**Why this priority**: today the lead can cancel only work that was never begun, or force-cancel when the assignee is gone or the delivery is stalled. Stopping live work needs a handshake that never loses the result of work already done.

**Independent Test**: assign, begin, request cancellation, then finish with `cancelled`. Separately, assign, begin, request cancellation, then finish with `completed`.

**Acceptance Scenarios**:

1. **Given** a begun request, **When** its requester or the current lead requests cancellation, **Then** the request is recorded, the assignee receives a notice, and the obligation stays open.
2. **Given** a recorded cancellation request, **When** the assignee finishes with `cancelled`, **Then** the obligation closes as `cancelled`.
3. **Given** no cancellation request, **When** the assignee finishes with `cancelled`, **Then** the finish is refused with `state_conflict`.
4. **Given** a recorded cancellation request, **When** the assignee finishes with `completed` or `failed`, **Then** that outcome stands, and status reports what happened, not what was asked.
5. **Given** a caller that is neither the requester nor the current lead, **When** it requests cancellation, **Then** the request is refused with `forbidden`.
6. **Given** a never-begun request, **When** the lead cancels without force, **Then** behaviour is unchanged: the delivery is withdrawn and the obligation is cancelled.

---

### User Story 3 - Discussing a request with only its parties (Priority: P2)

While working, the worker sends progress, a question or a blocker about a specific request. The message reaches only the request's two parties, the requester and the assignee, and never closes the obligation.

**Why this priority**: progress messages exist today but are not bound to a request. They can reach third parties, or be mistaken for completion.

**Independent Test**: send a related progress message, then show that the requester receives it, a third session does not, and the obligation is still open.

**Acceptance Scenarios**:

1. **Given** an open request, **When** the assignee sends a related progress, question or blocker message, **Then** only the requester receives it, and the obligation stays open.
2. **Given** a caller that is not a party, or a request in another project, **When** that caller sends a related message, **Then** it is refused without revealing whether the request exists outside the caller's scope.
3. **Given** a related message that names extra recipients, **When** it is sent, **Then** it is refused rather than delivered more widely.

---

### User Story 4 - Lead sees stalled work without the bus acting on it (Priority: P1)

A worker begins a request, then produces no work-related activity for longer than the project's inactivity threshold. Separately, a worker holding unbegun work leaves or goes gone. In both cases the lead receives one alert per episode, and the bus never reassigns or re-executes the work.

**Why this priority**: the Python watchdog stopgap covers these stall rules today. Without them in Go, cutover loses that visibility.

**Independent Test**: on a test clock, let begun work go idle past the threshold and expect exactly one `inactive` alert. Make the assignee gone and expect one `assignee_gone` alert.

**Acceptance Scenarios**:

1. **Given** begun work, **When** the inactivity threshold passes with only heartbeats, reads or unrelated messages from the assignee, **Then** one `inactive` alert is raised.
2. **Given** begun work, **When** the assignee sends related progress before the threshold, **Then** no alert is raised, and the inactivity clock restarts from that progress.
3. **Given** an open request whose assignee becomes gone or retired, **When** the rule is evaluated, **Then** one `assignee_gone` alert is raised. A claim the assignee held keeps its existing holder-loss alert, which is not duplicated.
4. **Given** any stall alert, **When** no lead is present, **Then** the alert is retained until a lead arrives, under the existing manager rules.
5. **Given** any stall rule firing, **Then** no delivery, obligation or assignment changes because of it.

---

### User Story 5 - Proposing a capacity change (Priority: P3)

A worker or lead proposes raising or lowering a role's concurrent-work limit. The proposal is recorded and can be inspected. The capacity itself changes only through the existing configuration authority.

**Why this priority**: useful, but nothing depends on it.

**Independent Test**: submit a proposal, read it back, and confirm that the effective capacity and roster eligibility are unchanged.

**Acceptance Scenarios**:

1. **Given** a ready project member, **When** it proposes a capacity change, **Then** the proposal is recorded with its proposer, role, proposed limit, reason and time, and the effective capacity is unchanged.
2. **Given** a recorded proposal, **When** the current lead reads proposals, **Then** the proposal is listed.
3. **Given** a caller outside the project, **When** it proposes or reads, **Then** it is refused.

---

### User Story 6 - Inspecting the new facts (Priority: P2)

Through the existing nonconsuming work reads, the worker and the lead can see these facts:

- a cancellation request: whether one exists, who made it and when;
- the last defer;
- any active stall episode.

A successor lead keeps access to its predecessor's requests.

**Independent Test**: create each fact, then read it through `work read` as the assignee and as the lead, including as a successor lead.

**Acceptance Scenarios**:

1. **Given** a cancellation request, a defer or an active stall, **When** the assignee or the lead reads the work, **Then** the fact is shown, and reading changes nothing.
2. **Given** a successor lead, **When** it reads work its predecessor assigned, **Then** it sees the same facts.

### Edge Cases

- **Cancellation request racing a finish.** Terminals serialize. If the finish commits first, the cancellation request is refused with `state_conflict`. If the request is recorded first, any honest outcome may still follow.
- **Repeated cancellation request.**
  - The same caller with the same retry key replays the first result.
  - A second request with a new key returns `unchanged`. It does not stack, and the assignee is not notified again.
- **Defer after the holder lost authority.** A stalled delivery cannot be deferred: `state_conflict`. Recovery uses the existing stalled-delivery routes.
- **Forced cancellation after a cooperative request.** The rules are unchanged: force is allowed only when the assignee is gone, left or retired, or the delivery is stalled.
- **Inactivity during a defer.** Deferred work is not begun, so the not-begun rule applies, not the inactive rule.
- **Assignee gone while holding a claim.** The existing holder-loss (`delivery_stalled`) path owns this case. `assignee_gone` covers open obligations without a holder claim, so one episode never raises two alerts.
- **Older stores.** An existing Go store with open work upgrades without losing any open obligation or pending delivery. A failed upgrade leaves a restorable snapshot.
- **Two open requests.** Deferring, cancelling or finishing one leaves the other unaffected.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Existing work contract preserved | As a lead or worker, I want atomic assignment, assignee-only begin and finish, exact result correlation and retry recovery to stay unchanged across the command line, HTTP and the existing MCP tools, so that the new actions break nothing. (Source: brief FR-01) | High | Open | ratchet | yes. Positive control: the existing work-happy, two-open, stalled-resume, force-cancel and lost-response vectors stay green against the built binary |
| FR-002 | Cooperative cancellation of begun work | As the requester or the current lead, I want to request cancellation of begun work, so that the assignee is notified and the obligation stays open until its actual disposition. (Source: brief FR-02; O5) | High | Open | build | no |
| FR-003 | Cancelled finish | As the assignee, I want to finish with outcome `cancelled` only after a cancellation request, and under the same claim and recovery guards as other finishes. Terminal serialization and forced-cancel uncertainty stay as they are. (Source: brief FR-03; O3) | High | Open | build | no |
| FR-004 | Holder-only defer | As the claim holder, I want to defer begun work while declaring that no external effect started. It returns to waiting with its obligation and capacity reservation intact, and its not-begun deadline set again. (Source: brief FR-04; D5) | High | Open | build | no |
| FR-005 | Request-related discussion | As a party to a request, I want to send question, progress or blocker messages bound to that request, after the caller, request and recipients are validated. They are delivered only to the request's parties and never leak or close work. (Source: brief FR-05) | Medium | Open | build | no |
| FR-006 | Capacity proposal | As a project member, I want to record a non-binding, inspectable capacity proposal for the lead or operator to act on through the existing configuration authority. Recording it changes no capacity. (Source: brief FR-06) | Low | Open | build | no |
| FR-007 | Inactive and gone-assignee detection | As the lead, I want two kinds of silent stall detected: begun work with no related activity for the project's inactivity threshold (default 60 minutes), and open work whose assignee is gone or retired. Only related progress or monitoring updates count as activity. (Source: brief FR-07) | High | Open | build | no |
| FR-008 | Inspection of new facts | As an assignee or a lead, including a successor lead, I want the existing nonconsuming work reads to show cancellation requests, defer disposition and active stall episodes. (Source: brief FR-08) | Medium | Open | build | no |
| FR-009 | One alert per episode, no automatic action | As the lead, I want each applicable stall alert published once per episode and retained while no lead is present. The bus never reassigns or re-executes work because of a stall. (Source: brief FR-09) | High | Open | build | no |
| FR-010 | Instructions and tool contracts | As an agent, I want the participation instructions and MCP tool contracts updated for the new actions, distinguishing reads, begin, discussion, defer and terminal finish, so that I choose the right action. (Source: brief FR-10) | Medium | Open | build | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Contracts first | Every new or changed command has its schema, refusal codes and an owning black-box vector before its implementation is approved, and every frozen-contract change is recorded with a dated note. Threshold: 100% of new surfaces have a vector. | Maintainability | High | Open |
| NFR-002 | Atomic transitions and replay | A transition commits atomically with its reply, deadline change and retry receipt wherever they share a transaction. A lost response is recovered by replaying the same retry key, and the replay repeats no effect: 0 duplicated notices, alerts or transitions in the replay vectors. | Reliability | High | Open |
| NFR-003 | Scoped authority, no secret exposure | Every new write and read enforces current scoped authority, including on replay. 0 secrets or bearer material appear in projections, notices or alerts. | Security | High | Open |
| NFR-004 | Lean posture | One owning check per behaviour. At most two review rounds per checkpoint. Size-cap raises equal the measured delta, with the reason, in the same commit as the growth. WPs that edit the shared size-cap line run in one dependency chain, so no two lanes change it in parallel. | Maintainability | High | Open |
| NFR-005 | Cross-platform CI | The project's Linux, macOS and Windows checks and the local CI mirror pass on the merged branch with 0 failures. | Reliability | High | Open |
| NFR-006 | Store upgrade safety | An upgrade from the previous Go store format keeps 100% of open obligations and pending deliveries in the upgrade vector. A failed upgrade leaves a restorable snapshot. | Reliability | High | Open |

**NFR-006 amendment, 2026-12-12 (lead ruling; see the end of `plan.md`):** the store stays at format 3, widened in place. "The upgrade vector" means the orchestrator's cross-binary check: a format-3 store written by `main` reopens under the slice 3 binary with all open work intact. A failed upgrade is covered by `install apply`'s pre-apply snapshot. An older binary refuses a widened store with `record_corrupt`.

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Ownership boundary | Spec Kitty owns mission state. The bus owns communication, execution obligations and monitoring facts. Stall rules never touch mission state. | Technical | High | Open |
| C-002 | No Python import | No Python importer and no copied Python runtime data. A persisted-format change comes with an explicit Go-store migration. | Technical | High | Open |
| C-003 | Posture per project | This work does not impose agent-bus's quality posture on other projects. | Business | Medium | Open |
| C-004 | Rare faults | A rare internal fault gets a clear refusal or a known-limitation line, unless it threatens data or security. No speculative recovery framework. | Technical | Medium | Open |
| C-005 | Scope boundary | Out of scope: promises, waits and external-event observation (the separate P/W mission; see #114); Python import or carry-back; program messaging; Windows participation; the status line; managed Codex; endpoint move; review parking (D6-L-09, which the workflow owner owns); automatic reassignment; a separate work-item state machine; advisory file locks. | Business | High | Open |
| C-006 | Work identity | The existing request ID stays the work identity: one assignee, one delivery and one obligation per request. No parallel task entity. | Technical | High | Open |
| C-007 | Vehicle | Full Spec Kitty mission. Codex implements in lane worktrees, and a Claude model from a different vendor reviews. The orchestrating Claude session runs every Spec Kitty and git command. | Business | High | Open |

### Key Entities

- **Cancellation request**: attached to one open obligation. Records who requested it, when, and an optional reason. Its existence permits a `cancelled` finish.
- **Defer disposition**: recorded on the delivery: the holder, the time and the no-effect declaration. The obligation is unchanged.
- **Capacity proposal**: project, role, proposer, proposed limit, reason and time. Advisory only.
- **Stall episode**: rule (`not_begun`, `inactive`, `delivery_stalled`, `handover_uncertain` or `assignee_gone`), delivery, request, start time, and whether it has been alerted.
- **Request relation**: on a message, names the request the message relates to, and so limits delivery to that request's parties.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Through the built binary, every remaining obligation and delivery transition named for this slice (O3, O4, O5, D5, D11) is exercised by at least one passing black-box vector, and every pre-existing work vector still passes. — [build] · no-op passable: no
- **SC-002**: One vector shows a worker with two open requests deferring one, cooperating with cancellation of the other, and finishing exactly one without closing the other. — [build] · no-op passable: no
- **SC-003**: On a test clock, a live but inactive worker and an absent assignee each produce exactly one alert per episode, with 0 automatic reassignments or re-executions. — [build] · no-op passable: no
- **SC-004**: A third session receives 0 related discussion messages about a request it is not a party to. — [build] · no-op passable: no
- **SC-005**: Linux, macOS and Windows checks pass, and the independent reviews and a measured lean audit are recorded. — [ratchet] · no-op passable: no

## Assumptions

- The new inactivity threshold lives in the existing per-project expiry policy, where the not-begun threshold already lives.
- "Monitoring updates" means a related progress message the assignee sends about that request. This slice adds no separate monitoring command.
- An `assignee_gone` episode ends when the obligation closes, or when the assignee returns to a current session.
- The Python watchdog stays active until the separate P/W mission's replacement is independently accepted. This mission does not retire it.
- Follow-up: the promises and waits mission (see #114) depends on this mission's stall-episode seam and is not delivered here.


## Amendment 2026-12-12: smaller cut for the 2026-12-13 cutover (lead ruling)

Per the lead ruling 2026-12-12 19:04Z (bus discussion lead-a-slice3-smaller-cut), under Kent's 2026-12-12 decisions D4 (cutover needs slice 3 stall detection) and D5 (cutover on 2026-12-13):
- **FR-006 (capacity proposals) is descoped** to a follow-up mission, and WP07 is cancelled. The `messaging/capacity` store family that WP02 registered stays as an additive, unused family; the follow-up mission builds on it.
- **FR-008 (inspection of new facts) is descoped** to the same follow-up: WP08's T033 and T034 are marked not applicable.
- **FR-010 is cut to its documentation part.** CLI help and README rows for what lands (cancel reason, defer, stall rules, relates-to) stay in WP08 (T036), as does the final measurement (T037). The MCP tool descriptors (T035), including the `message.send` `relates_to` input, go to the follow-up. Agents use the CLI for the new actions meanwhile.
- WP08 now depends on WP06 instead of WP07.
- Delivered by this mission: FR-001 to FR-005, FR-007 and FR-009, plus FR-010's documentation part.
