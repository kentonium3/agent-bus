# Mission Specification: Program messaging parity

**Mission Branch**: `kitty/mission-program-messaging-01M9MAJM` (lands on `feat/program-messaging`, PR into `main`)
**Created**: 2026-12-12
**Status**: Approved at `f8f4eff` (the plan builds on it); amended below
**Input**: Lead request (2026-12-12T05:10Z): run the program-messaging mission from worker B's brief, "parity with the Python program messaging we use daily, driven continuously to cutover-ready".

## Intent Summary (brief-intake, discovery minimized)

Discovery was minimized at the lead's direction, relaying Kent's intent (decision `01M9MAJXJJXXDBE99M7HP2JD00`). Source: worker B's design brief `program-messaging-brief.md` (Codex draft, Claude reviewed, 2026-12-12), checked against the Python bus (`local-agent-bus`) and this repository at `98388b5`.

- **Primary actor:** an agent session (lead or worker) joined to a project that belongs to a program.
- **Trigger:** the agent needs to tell, ask or answer agents of *other* projects in the same program (today it uses the Python bus's `program send`, `program listen`, program wake and `reply_to_bus`).
- **Desired outcome:** on the Go bus the agent can send to program members across projects, read and listen to the shared program history, be woken by program messages addressed to it, and reply, with the same authority and recovery guarantees as project messaging.
- **Invariant:** a session sees and sends program content only while its project is in the program, its role passes the program's per-project role filter, its project standing is live and it has acknowledged the current program directive. Nothing leaks between programs or from a program into a project conversation.
- **Boundary:** discussion only. Program messages never create, claim or close work; work stays project-scoped.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Send to members of other projects (Priority: P1)

A project lead in project A tells the lead of project B, in the same program, that an interface changed. The lead addresses the other project's lead by role (`B:lead`) or by session, or omits recipients to reach every program member.

**Why this priority**: this is the cross-project coordination the gap inventory names as the first cutover blocker.

**Independent Test**: on a seeded bus with one program over two projects, a send from A addressed to `B:lead` produces exactly one delivery to B's lead and is refused for a project outside the program.

**Acceptance Scenarios**:

1. **Given** a program over projects A and B and an acknowledged lead in each, **When** A's lead sends a `question` to `B:lead`, **Then** the message is published once and B's lead has one delivery.
2. **Given** the same program, **When** A's lead sends with no recipients, **Then** every other currently eligible member of A and B receives a delivery and the sender does not.
3. **Given** a recipient list where one entry names a session of a project outside the program, **When** the send runs, **Then** the whole send is refused, the refusal names the failing entry's position, and no message or delivery exists.

---

### User Story 2 - Read and listen to the shared program history (Priority: P1)

A worker that just acknowledged the program directive reads the program's history, including messages addressed to others, then listens for new messages within its active turn.

**Why this priority**: shared history is how program participants catch up; the Python skills teach read and listen as the normal loop, and Codex participants rely on it with no wake.

**Independent Test**: after three program messages, a member's read returns all three in order and a listen with a cursor returns only newer messages or an empty timeout.

**Acceptance Scenarios**:

1. **Given** three messages in program P, **When** an eligible member reads, **Then** it receives them in publication order with a cursor, and reading consumes nothing.
2. **Given** a member listening with the latest cursor, **When** another member sends, **Then** the listen returns that message; with no send it returns empty at the wait limit.
3. **Given** a member whose program access is removed while it is listening, **When** a message arrives, **Then** the listen returns no content.

---

### User Story 3 - Be woken by a program message and reply (Priority: P1)

A Claude session with its wake channel on is woken by a program message addressed to it, to its `project:role`, or sent to the whole program. It answers with `reply_to_bus`, and the reply goes to the original author.

**Why this priority**: in daily use the lead and workers are woken by program messages and answer them in place; without it a program question waits until someone polls.

**Independent Test**: with a fake provider on the wake channel, a program message addressed to the session yields one wake event carrying a program-qualified decision id and the message body; `reply_to_bus` with that id publishes one reply to the author.

**Acceptance Scenarios**:

1. **Given** a session with wake on, **When** a program message addressed to it is published, **Then** its wake channel emits one event whose decision id names the program and message and whose content carries the message as data, not as an instruction.
2. **Given** that event, **When** the agent calls `reply_to_bus` with the decision id and a body, **Then** one reply is published to the original author with `reply_to` set to the original message; repeating the identical call returns the same reply.
3. **Given** a project event's decision id, **When** the agent calls `reply_to_bus`, **Then** it is refused, nothing is published, and the refusal names the project reply command.

---

### User Story 4 - Recover an uncertain program send (Priority: P2)

A send's response is lost. The agent retries with the same retry key and gets the original publication back, not a duplicate.

**Why this priority**: parity with the Python retry-key contract; duplicates in a shared program history are visible to every member.

**Independent Test**: publish, drop the response, retry with the same key and identical intent: one message exists and the retry returns its id; a changed body under the same key is refused.

**Acceptance Scenarios**:

1. **Given** a published program message with retry key K, **When** the same sender retries in the same program with key K and identical intent, **Then** the original id and recipients are returned and nothing new is published.
2. **Given** the same, **When** the retry changes the body, **Then** it is refused as a conflict.

---

### User Story 5 - Operator limits a program to leads (Priority: P2)

Kent's live program is leads-only by his choice (2026-11-23). The operator configures the program so that only the `lead` role of each project may participate.

**Why this priority**: without it the Go bus would widen the live program's audience at cutover.

**Independent Test**: with a leads-only filter, a worker of an included project is refused program read and send and gets no wake; the lead of the same project is admitted.

**Acceptance Scenarios**:

1. **Given** a program whose filter admits only leads, **When** a worker of an included project reads or sends, **Then** it is refused and sees no program content.
2. **Given** the same, **When** a sender addresses the program with no recipients, **Then** only leads receive deliveries.

### Edge Cases

- A program id equal to a project id must not let program content appear in that project's conversation, or the reverse.
- A role address whose only holder is the sender, or that resolves to nobody eligible, is refused (vacant), not silently dropped.
- Recipient lists are bounded: at most 32 entries; duplicates and overlapping session and role entries resolve to one delivery per session.
- A program directive changes while a member holds an old acknowledgement: its reads, sends and wake handling refuse with an actionable "inspect and acknowledge" step until it acknowledges again.
- A member removed from the program, or whose project leaves it, keeps its authorship in history but loses read, send and wake from that moment, including during a held listen.
- Existing project behaviour is unchanged: project sends still refuse cross-project recipients and program-only kinds.
- A project send that names `program:<id>` is refused with the program command as the next step.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Program send | As a program member, I want to publish `question`, `blocker`, `note`, `proposal`, `decision` or `reply` messages to my program (with `blocked` and program `progress` accepted as synonyms for `blocker` and `note`) so that I can coordinate across projects. | High | Open | [build] | no |
| FR-002 | Cross-project addressing | As a sender, I want to address up to 32 entries, each a session or a project-qualified role (`<project>:lead` or `<project>:worker`) of any project in the program, resolved to unique eligible sessions, so that I reach the right agents in other projects. | High | Open | [build] | no |
| FR-003 | Program-wide send | As a sender, I want a send with no recipients to reach every other currently eligible program member, fixed at send time, so that I can announce to the program. | High | Open | [build] | no |
| FR-004 | Atomic address refusal | As a sender, I want an invalid recipient list (malformed, self only, unknown, outside the program, filtered out by role, vacant role, stale acknowledgement or over the limit) to refuse the whole send with the failing position and publish nothing, so that a partial send never happens. | High | Open | [build] | yes — paired with the FR-002 valid-list send on the same fixture |
| FR-005 | Shared program history | As a program member, I want to read every retained message of my program in stable order, in bounded pages with a cursor, without consuming anything, so that I can catch up on the program. | High | Open | [build] | no |
| FR-006 | Program listen | As a program member, I want a bounded wait on the program history that returns newer messages or an empty result at the limit, rechecking my access before returning content, so that I can follow the program within my turn. | High | Open | [build] | no |
| FR-007 | Manual program reply | As a program member, I want to reply to a program message so that the reply is published in the same program to the original author, with `reply_to` set to the original, and no work obligation changes. | High | Open | [build] | no |
| FR-008 | Program wake | As a session with wake on, I want any program message addressed to me, to my `project:role`, or sent program-wide to wake me through my wake channel with a program-qualified decision id and the message as data, so that I can respond without polling. | High | Open | [build] | no |
| FR-009 | reply_to_bus | As a woken agent, I want `reply_to_bus` with a delivered program decision id and a body to publish one reply to the original author, idempotently for identical retries, so that I can answer in place. | High | Open | [build] | no |
| FR-010 | reply_to_bus refusals | As a woken agent, I want `reply_to_bus` to refuse a project event (naming the project reply command), an unknown or undelivered decision id, and an id I am no longer authorized for, publishing nothing, so that replies cannot be forged or misrouted. | High | Open | [build] | yes — paired with the FR-009 accepted reply on the same fixture |
| FR-011 | Retry-key replay | As a sender, I want an identical retry with the same retry key, scoped to me and the program, to return the original publication and recipients, and a changed intent under that key to be refused, so that uncertain sends never duplicate. | High | Open | [build] | no |
| FR-012 | Sender delivery view | As a sender, I want to inspect each recipient's delivery outcome for my program message, so that I know who was notified. | Medium | Open | [build] | no |
| FR-013 | Program access rule | As an operator, I want program access to require that the session's project is in the program, its role passes the program's per-project role filter, its project standing is live and it has acknowledged the current program directive, so that only intended agents see program content. | High | Open | [build] | no |
| FR-014 | Per-project role filter | As an operator, I want to configure, per project in a program, which roles may participate (default: all roles), so that a program can be leads-only. | High | Open | [build] | no |
| FR-015 | Project isolation kept | As a project member, I want project sends to keep refusing cross-project recipients and program-only kinds, and a project send naming `program:<id>` to be refused with the program command as the next step, so that the two scopes never mix. | High | Open | [ratchet] | yes — paired with the FR-002 cross-project program send on the same fixture |
| FR-016 | Agent instructions | As an agent, I want the installed participation instructions for Claude and Codex to name the program commands and `reply_to_bus`, checked against the command table, so that agents use the Go program surface after cutover. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No cross-scope leakage | 0 program messages, deliveries or receipts returned to a session outside the program (or filtered out by role), to another program, or through any project read, delivery or reconcile view, across every refusal vector. | Security | High | Open |
| NFR-002 | No secrets in program output | 0 credentials, bearers, raw retry keys, nonces or private evidence in program message views, wake events or refusals, checked by the existing secret scanner over every new vector's output. | Security | High | Open |
| NFR-003 | Atomic publication | A program send commits its message, every recipient delivery and its retry reservation together: in a forced failure between steps, 0 partial messages or orphan deliveries remain. | Reliability | High | Open |
| NFR-004 | Bounded waits | Program listen returns within its declared wait plus 1 s, and a single request never exceeds the server's existing held-read cap (60 s). | Performance | Medium | Open |
| NFR-005 | Existing stores reopen | A store written by `98388b5` reopens after upgrade with 100% of project bindings, pending deliveries and open obligations preserved; existing programs keep all roles admitted. | Reliability | High | Open |
| NFR-006 | Frozen behaviour kept | 100% of existing frozen project-messaging and program-governance vectors still pass unchanged, except rows this mission amends with a recorded freeze delta. | Compatibility | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Reuse project machinery | Program messaging reuses the existing publication, delivery, retry, notifier and wake-channel machinery; no second message store, delivery ledger or MCP server. | Technical | High | Open |
| C-002 | Contracts first | New and changed behaviour is defined in the slice-1 messaging/governance/store contracts and the slice-4a wake contracts before product code, with freeze deltas and pinned freeze rows. | Technical | High | Open |
| C-003 | No live host changes | No change to any live bus host, store or installed client; native checks run only on isolated roots. | Operational | High | Open |
| C-004 | Out of scope | Python history import and cutover, Windows or Codex managed wake, program seat lifecycle, the Python project-to-program forwarding adapter, legacy command aliases, dashboard work, and any program work or obligation kind. | Business | High | Open |
| C-005 | Lean delivery | lean-delivery@1 applies: one owning check per behaviour at one layer; findings ranked likely/plausible/rare; two review rounds per checkpoint. | Process | High | Open |

### Key Entities

- **Program**: an operator-configured group of projects with a directive and its digest; gains a per-project role filter.
- **Program message**: a discussion message published to one program; carries author, kind, body, optional `reply_to`, original recipient entries and resolved recipients; shared with every eligible program member.
- **Program delivery**: one recipient's copy of a program message, with its consumption state (`pending` → `acknowledged`) and a handover facet that stays `not_handed`; no per-delivery notification state is recorded (FR-012 amendment).
- **Program acknowledgement**: a session's acknowledgement of the current program directive digest (exists today).
- **Retry key**: the sender's idempotency key for one logical program send, scoped to sender and program.

## Assumptions and lead rulings

- **Q1 access (lead, 2026-12-12):** project inclusion + live standing + program acknowledgement, plus a per-project role filter, because Kent's live agent-bus-dev program is leads-only by his choice (2026-11-23).
- **Reply (lead):** parity; a program reply goes to the original author.
- **Wake (lead, Kent 2026-11-23):** any program message addressed to the session or its `project:role` wakes it, and a send with no recipients wakes every member. This supersedes target-design M5's per-kind wake preference for program messages.
- **Retry keys (lead):** scoped per sender per program.
- Program wake uses the session's existing wake channel and wake setting; there is no separate program-wake opt-in. Codex participants use read and listen (no managed Codex wake in scope).
- A program with no role filter admits every role, so existing programs keep their current admission.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An agent in one project can send a program message that agents in two other projects of the same program receive, read and answer, in one end-to-end run on an isolated root. — [build] · no-op passable: no
- **SC-002**: Every daily-use Python program action named in the brief (send, addressed send, program-wide send, read, listen, reply, delivery check, wake, reply_to_bus, retry recovery) has a passing Go equivalent vector. — [build] · no-op passable: no
- **SC-003**: 0 leaks across the refusal vectors for non-members, role-filtered members, other programs and project views. — [build] · no-op passable: yes — paired with SC-001's admitted members on the same fixture
- **SC-004**: All pre-existing frozen vectors still pass, apart from rows amended with a recorded freeze delta. — [ratchet] · no-op passable: yes — paired with SC-002's new vectors in the same gate run

## Amendments (plan phase, 2026-12-12)

Added during planning by worker B, from the plan research (`research.md`). The rows above are unchanged; these notes govern where they differ.

- **FR-001:** `reply` is published only through the reply command (FR-007), per target-design M5; FR-001's send kinds are the other five plus the synonyms.
- **FR-012:** the Go bus records no per-delivery "notified" state. The sender's view shows each recipient's consumption and handover state; Python's pending/notified/uncertain labels are not reproduced.
- **NFR-001:** "project read" means project conversation views. A program delivery may appear in its recipient's own inbox only while that recipient currently has program access (plan PD-3, pending the lead's confirmation).
- **NFR-002:** the check is closed exact-body matching in every new vector, plus the wake event framing test; no separate secret scanner exists.
- **SC-002:** "vector" reads "vector or owning Go test"; `reply_to_bus` is owned by a Go test, because the harness cannot drive MCP tool calls.
- **FR-016:** the Go bus installs no participation skill today. Proposed (plan PD-9, pending the lead's ruling): a committed agent instruction text checked against the CLI grammar, with packaging out of scope.
- **Lead rulings, 2026-12-12 05:28Z (supersede "pending" in the bullets above):** PD-2, no objection: writes on message send and reply, one table per M5. PD-3, approved: a program delivery may sit in its recipient's own inbox, gated per item by current program access; NFR-001's "project read" means project conversation, delivery and reconcile views. PD-9, approved: FR-016 is met by a committed `docs/agents/program-messaging.md` and a test that every command in it parses with the CLI grammar; Go skill packaging is a cutover item tracked by the lead in the cutover brief, and repository-only delivery is accepted for this mission.
- **NFR-001 (PD-3 vectors):** a recipient that loses program access (its project removed, its role filtered out, or its acknowledgement stale) no longer sees, acknowledges or is woken by the item; another member of the recipient's project never sees it in any view. A sender or recipient sees `message delivery` for a program message only while it currently has program access; the operator keeps its header view. Program deliveries are excluded from hosted handover and reconcile.
- **Edge cases (post-plan review):** a still-admitted member whose program acknowledgement goes stale receives a content-free `instruction_changed` notice naming `program:<id>`, and its program reads and sends refuse with `acknowledgement_required` naming `agent-bus governance inspect --conversation <C> --scope program:<id>`. In a program send, literal repeats in the recipient list resolve to one delivery; project sends keep refusing them as today.
- **FR-002/FR-003/FR-007:** "eligible" is one predicate for every recipient path and the reply author, and includes an unexpired session lease.
- **FR-011:** the per-sender, per-program retry scope also applies to a program reply, derived from the stored parent message.
- **NFR-002:** supersedes the framing-test half of the NFR-002 bullet above: the wake vector's exact notification-sequence comparison owns the wake event's framing and secret exclusion.
- **NFR-003:** owned by one forced-rollback integration test of a real multi-recipient program send.
- **NFR-005:** owned by a one-time recorded upgrade run from a `98388b5`-produced store (plan PD-14, for the lead's confirmation). After the first program write a `98388b5` binary refuses the store; recovery needs a snapshot taken before that write.
- **SC-001:** owned by the `msg-program-three-projects` vector on the real binary; the live isolated-root walkthrough is optional evidence outside the acceptance budget.
- **Mission-owner rulings, 2026-12-12 (round-2 fold):** PD-14 is ruled: the one-time recorded upgrade run owns NFR-005, and its recovery input is a `controller snapshot` (database and manifest) taken with the `98388b5` binary before the first candidate write; a copied root is only a refusal-test clone. FR-002's qualified roles stay `lead` and `worker`: any other `<project>:<role>` in a program send is refused as malformed, and the whole list publishes nothing.
- **NFR-001 / FR-013 (round 2):** a saved result never bypasses revocation: replaying an accepted `message ack` releases nothing for a program delivery the caller can no longer access, and replaying an accepted program `governance acknowledge` is refused once the session is filtered out or its project removed. Program content also needs a current project acknowledgement; a missing grant is still refused first, as the frozen write contract requires.
- **Edge case, stale acknowledgement (round 2):** supersedes the inspect-command wording of the earlier edge-case bullet: the program notice names both commands with the recipient's conversation, `agent-bus governance inspect --conversation <C> --scope program:<id>` and `agent-bus governance acknowledge --conversation <C> --scope program:<id> --digest <D>`; the project notice text is unchanged.
- **NFR-004:** the server's wait-plus-one-second bound is owned by the existing long-poll deadline test (program listen uses the same long poll); the CLI test owns only the client socket headroom.
- **Analyze round 1 (mission owner, worker B, 2026-12-12):** FR-003's "a send with no recipients" means the `to` member is absent; an explicit `to: []` is refused as malformed (`request_invalid`, reason `format`) and publishes nothing. The expired-but-unswept lease clause of "eligible" is owned by one unit test of the eligibility predicate, because no CI vector can expire a lease before the sweep. WP judgment reviews run on Claude Opus, at or above the implementer's tier and from another vendor.
