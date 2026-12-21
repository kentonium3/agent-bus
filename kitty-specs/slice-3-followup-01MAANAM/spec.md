# Mission Specification: Slice 3 follow-up: capacity proposals, work-read facts and MCP tool contracts

**Mission Branch**: `kitty/mission-slice-3-followup-01MAANAM`. Target: `feat/slice-3-followup`, then a PR into `main`.
**Created**: 2026-12-20
**Status**: Draft
**Input**: Lead work request m-r1hxwutj6ib3phrqbk2y2olj1f (program lead, 2026-12-20; Kent approved this run that day): agent-bus#182, the slice 3 follow-up, including the retained `not_begun` alert item from the issue's post-merge review comment.

## Confirmed intent

**Discovery: minimized.** The lead's request and the issue are the confirmed intent: "Mission defaults: software-dev, feat/<slug>, no questions about type or branch", and "make the call yourself where the record settles it" (Kent is travelling until 2027-01-04). The design record is slice 3's mission `slice-3-work-lifecycle-01M9MWX3`: its spec, plan, research (R-06, R-07, R-08 and the post-plan folds), its amendments of 2026-12-12, and the prompts of its cancelled WP07 and its descoped WP08 subtasks T033–T035. This mission delivers what that record descoped and does not reopen its decisions.

- **Primary actors:**
  - an assigned **worker**, which reads and acts on its work;
  - the **current lead**, which may be a successor to the requester;
  - any **project member** that proposes a capacity change;
  - an **agent using the MCP tools** rather than the command line.
- **Trigger:** a member wants to suggest a capacity change; a worker or lead wants to see why work is in its current state; an agent picks a tool to act on work.
- **Outcome:** the remaining slice 3 surfaces exist: capacity proposals, the new facts in the work reads, and MCP tools that tell the work actions apart. Promises and waits (Kent's Q8) can build on this.
- **Invariant:** nothing in this mission changes an obligation, a delivery, an assignment, a capacity or the roster. Proposals are advisory, reads are nonconsuming, and descriptors only describe.

## Domain Language

Slice 3's Domain Language applies unchanged. In particular:

| Term | Meaning | Avoid |
|---|---|---|
| capacity proposal | A recorded, non-binding suggestion to change a role's concurrent-work limit. | "capacity change", "capacity request" for the record itself |
| effective capacity | The limit the project policy currently sets for a role. Only the existing configuration authority changes it. | |
| work-read fact | A cancellation request, the last defer, or an active stall shown in a work read. | |
| stall episode | One continuous period during which a stall rule holds for one delivery. It raises at most one alert. | |
| tool descriptor | The name, description and input schema an MCP client is shown for one tool. | |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Lead sees why work is where it is (Priority: P1)

A lead reads its project's work. For a request the lead asked to stop, the read shows the cancellation request: who asked, when, and the reason. For work that was handed back, it shows when the last defer happened. For work that has gone quiet, never been begun, or lost its assignee, it shows which stall rule holds and since when. The worker sees the same facts for its own work, and a successor lead sees them for work its predecessor assigned.

**Why this priority**: today these facts exist in the bus but no read shows them. A lead has to infer state from alerts that may have been retained or missed.

**Independent Test**: create a cancellation request, a defer and an inactive stall, then read the work as the assignee, as the lead and as a successor lead.

**Acceptance Scenarios**:

1. **Given** begun work with a cancellation request, **When** the assignee or the lead reads its work, **Then** the read shows who requested cancellation, when, and the reason if one was given.
2. **Given** work that was begun and then deferred, **When** it is read, **Then** the read shows the time of the last defer.
3. **Given** work for which a stall rule holds (not begun past its deadline, inactive past its threshold, a stalled delivery, or a gone assignee), **When** it is read, **Then** the read shows the rule and when the condition began.
4. **Given** work with none of these facts, **When** it is read, **Then** the read is unchanged from today.
5. **Given** any of the above, **When** the same read is repeated, **Then** it returns the same result, and reading changes nothing.
6. **Given** a successor lead, **When** it reads work its predecessor assigned, **Then** it sees the same facts.

---

### User Story 2 - Agent picks the right MCP tool (Priority: P1)

An agent connected over MCP, rather than the command line, needs to defer work, ask an assignee to stop, finish with `cancelled`, or discuss a specific request. Today it cannot: the MCP tools have no defer, a `work_cancel` that always forces, a finish without `cancelled`, and a send that cannot relate a message to a request and always requires recipients. Each tool's description also says too little to tell reading, beginning, discussing, deferring and finishing apart.

**Why this priority**: agents that use MCP tools fall back to the command line for slice 3's actions, or pick the wrong action and close or stall work by mistake.

**Independent Test**: list the MCP tools and check that each slice 3 action is reachable, then run defer, cooperative cancel, cancelled finish and a related send through the tools.

**Acceptance Scenarios**:

1. **Given** the MCP tool list, **When** an agent reads it, **Then** there is a defer tool, cancel accepts a cooperative request with an optional reason and an optional force, finish accepts `cancelled`, and send accepts a request relation with recipients optional.
2. **Given** each work and message tool, **When** an agent reads its description, **Then** the description says whether it reads, begins, discusses, defers or finishes work, and which of these close an obligation.
3. **Given** a related send through MCP with no recipients, **When** it is sent, **Then** it reaches the request's other party, as on the command line.
4. **Given** the tools that existed before, **When** they are called as before, **Then** they behave as before.

---

### User Story 3 - Member proposes a capacity change (Priority: P3)

A worker or lead thinks a role should be allowed more (or fewer) concurrent work requests. It records a proposal with the role, the proposed limit and a reason. The lead reads the proposals alongside each role's effective capacity and decides whether to change the project policy through the existing configuration authority.

**Why this priority**: useful, but nothing depends on it, and the policy can be changed directly today.

**Independent Test**: submit a proposal, read it back, and confirm that effective capacity and roster eligibility are unchanged.

**Acceptance Scenarios**:

1. **Given** a ready project member, **When** it proposes a capacity for a role, **Then** the proposal is recorded with its proposer, role, proposed limit, reason and time, and the effective capacity is unchanged.
2. **Given** recorded proposals, **When** a project member reads proposals, **Then** it sees its project's proposals and each role's effective capacity.
3. **Given** a recorded proposal, **When** the same member proposes again for the same role, **Then** the new proposal replaces the old one.
4. **Given** a role the project does not define, or a limit outside the allowed range, **When** it is proposed, **Then** the proposal is refused and nothing is recorded.
5. **Given** a caller outside the project, **When** it proposes or reads, **Then** it is refused.
6. **Given** a proposal submitted again with the same retry key, **When** it is replayed, **Then** the original result is returned and nothing is recorded twice.
7. **Given** the operator's controller status, **When** it lists the store's families, **Then** the capacity family names the capacity read as its read operation.

---

### User Story 4 - Lead does not get a stale not-begun alert (Priority: P3)

An assignee left while holding unbegun work, and a `not_begun` alert fired while no lead was present, so it was retained. The assignee then returns, and the not-begun clock restarts. A lead that arrives before the restarted deadline should not receive the alert from the earlier period as if it were current.

**Why this priority**: a rare sequence with a misleading but harmless result: the lead sees one extra alert. It is carried from slice 3's post-merge review.

**Independent Test**: on a test clock, make an assignee leave and return around a retained `not_begun` alert, then let a lead arrive before the restarted deadline.

**Acceptance Scenarios**:

1. **Given** a `not_begun` alert retained for want of a lead, **When** the assignee returns and a lead arrives before the restarted deadline, **Then** the retained alert from the earlier period is not delivered as current.
2. **Given** the restarted deadline passes with the work still unbegun, **When** a lead is present, **Then** exactly one `not_begun` alert is delivered for the new period.

### Edge Cases

- **Facts that end.** A cancellation request stays visible until the obligation closes; a stall stops showing as soon as its rule stops holding, for example after related progress or a begin.
- **Two stall rules.** At most one stall is shown per delivery, using the same precedence the manager uses, so the read never disagrees with the alert that would fire.
- **Policy changes.** A stall shown in a read uses the same threshold the alert uses, including the default when the policy omits it.
- **Proposals for a removed role.** If a role is later removed from the policy, its proposals remain readable and are marked by the absent effective capacity; they are not deleted.
- **Capacity bounds.** 0 is a valid proposal, meaning the role should take no work; the upper bound is 64.
- **Older stores.** A store written by the current `main` reopens with every open obligation and pending delivery intact; no stored record needs rewriting.
- **Older MCP clients.** A client that sends the old `work_cancel` with `force: true` gets the same forced cancellation as before.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Existing contract preserved | As a lead or worker, I want every existing work, message and MCP behaviour unchanged by this mission, so that nothing that works today breaks. (Source: slice 3 FR-001) | High | Open | ratchet | yes. Positive control: the existing work, work-cancel, work-defer, work-related, work-stall, messaging and wake descriptor checks stay green against the built binary |
| FR-002 | Capacity proposal | As a project member, I want to record a non-binding capacity proposal for a role in my project, with a proposed limit and a reason, replacing my earlier proposal for that role, so that the lead can act on it through the existing configuration authority. Recording it changes no capacity and no roster eligibility. (Source: #182 FR-006; slice 3 R-06, WP07) | Low | Open | build | no |
| FR-003 | Capacity read | As a project member, I want to read my project's capacity proposals together with each role's effective capacity. (Source: #182 FR-006; slice 3 R-06) | Low | Open | build | no |
| FR-004 | Controller status names the capacity read | As the operator, I want the controller status to name the capacity read as the read operation for the capacity family, so that status points to the real read. (Source: #182 FR-006) | Low | Open | build | no |
| FR-005 | Work-read facts | As an assignee or a lead, including a successor lead, I want the existing nonconsuming work reads to show a cancellation request (requester, time, reason), the last defer time, and the stall rule currently holding with its start time. (Source: #182 FR-008; slice 3 R-07) | Medium | Open | build | no |
| FR-006 | MCP tools for the slice 3 actions | As an agent using MCP, I want to defer work, request cooperative cancellation with an optional reason, finish with `cancelled`, and send a message related to a request with recipients optional, as the command line can. (Source: #182 FR-010; slice 3 R-08) | Medium | Open | build | no |
| FR-007 | Descriptions that tell actions apart | As an agent, I want each work and message tool's description to say whether it reads, begins, discusses, defers or finishes work, and which actions close an obligation. (Source: #182 FR-010) | Medium | Open | build | no |
| FR-008 | No stale not-begun alert after an assignee returns | As the lead, I want a `not_begun` alert retained from a pending period that ended when the assignee left not to be delivered as current after the assignee returns. If this cannot be done cleanly within this mission, it is recorded as a documented limit instead, and the README says so. (Source: #182 post-merge review comment) | Low | Open | build | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Contracts first | Every new or changed surface has its schema, refusal codes and one owning black-box check before its implementation is approved, and every frozen-contract change carries a dated note. Threshold: 100% of new surfaces have an owning check. | Maintainability | High | Open |
| NFR-002 | Replay without repeated effect | A proposal replayed with the same retry key returns the original result. Threshold: 0 duplicate records in the replay check. | Reliability | High | Open |
| NFR-003 | Scoped authority, no secret exposure | Every new read and write enforces current project authority, including on replay. Threshold: 0 cross-project reads or writes in the authority checks, and 0 secrets or bearer material in any proposal, read or descriptor. | Security | High | Open |
| NFR-004 | Lean posture | One owning check per behaviour. At most two review rounds per checkpoint. Size-cap raises equal the measured delta, with the reason, in the same commit as the growth. | Maintainability | High | Open |
| NFR-005 | Cross-platform CI | The project's Linux, macOS and Windows checks and the local CI mirror pass on the branch with 0 failures. | Reliability | High | Open |
| NFR-006 | Store compatibility | A store written by the current `main` reopens under this mission's binary with 100% of open obligations and pending deliveries intact, with no format change. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Slice 3 decisions stand | Slice 3's rulings, research decisions and post-plan folds are not reopened. Where they settle a question, this mission follows them. | Business | High | Open |
| C-002 | Advisory only | A capacity proposal never writes governance, policy or roster state. | Technical | High | Open |
| C-003 | No format step | The store stays at format 3. The capacity family and the read-fact members already exist in its shapes. | Technical | High | Open |
| C-004 | Rare faults | A rare internal fault gets a clear refusal or a known-limitation line, unless it threatens data or security. | Technical | Medium | Open |
| C-005 | Scope boundary | Out of scope: promises and waits; capacity tools over MCP (slice 3 R-08: capacity is a command-line and HTTP surface for leads and operators); the participation skill outside this repository; any change to stall detection itself beyond FR-008; Python import; automatic reassignment. | Business | High | Open |
| C-006 | Vehicle | Full spec-kitty mission. Claude implements, so every review is cross-vendor: Codex, or a different Claude model if Codex is rate-limited, with the models named in the review record. No metered CI Actions changes. Never push to `main`. | Business | High | Open |

### Key Entities

- **Capacity proposal**: project, role, proposer, proposed limit, reason and time. One live proposal per proposer and role. Advisory only.
- **Effective capacity**: a role's current concurrent-work limit from the project policy.
- **Work-read facts**: on one obligation, the optional cancellation request, last defer and current stall.
- **Tool descriptor**: an MCP tool's name, description and input schema.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Through the built binary, a proposal is recorded and read back, a second proposal replaces the first, and effective capacity and roster eligibility are unchanged in 100% of the checks. — [build] · no-op passable: no
- **SC-002**: A cancellation request, a defer and an inactive stall are each visible to the assignee, the lead and a successor lead, and two consecutive reads return identical results. — [build] · no-op passable: no
- **SC-003**: Every slice 3 work action (defer, cooperative cancel, cancelled finish, related send) is reachable through MCP, and every existing tool behaves as before. — [build] · no-op passable: no
- **SC-004**: In the retained-alert sequence, a lead receives 0 stale not-begun alerts and exactly 1 alert for the new period; or the limit is documented, per FR-008. — [build] · no-op passable: no
- **SC-005**: Linux, macOS and Windows checks pass, and the independent reviews and a measured lean audit are recorded. — [ratchet] · no-op passable: no

## Assumptions

- Any ready member of the project may read capacity proposals, not only the lead (slice 3 principle P7, nothing hidden). Writing and reading need the same standing as the existing project reads and sends.
- The proposed-limit bounds are 0 to 64, as slice 3 R-06 and WP07 set.
- Reading a stall uses messaging's own facts and membership status, not the manager's alert records (slice 3 R-07, P3).
- The published read-fact shapes from slice 3's WP01 stand; this mission fills them in.
- Follow-up: the promises and waits mission depends on this one and is not delivered here.
