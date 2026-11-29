# Mission Specification: Slice 2 join and governance complete

**Mission Branch**: `feat/slice-2-join-governance` (mission branch `kitty/mission-slice-2-join-governance-01M8M6G0`)
**Created**: 2026-11-29
**Status**: Draft
**Input**: Phase-5 brief (slice 2, worker A), program charter §3, §5, §6, §8; slice plan "Slice 2" with its Sequence binding; agent-bus#12 items 1 to 6 (see #6 and #8 for context only); slice-1 contracts as changed by mission A's CR-1 to CR-7.

## Intent Summary

- **Primary actors:** the operator (approves workspaces, publishes policy, runs programs), the
  lead (offers seats to available agents) and the agent conversation that joins a project.
- **Trigger:** slice 1 joins only through the menu or parameters, publishes a project's policy
  once, has no programs, no workspace choice, no offer or cancel, no lockout, and no renewal or
  listing of credentials. Its vectors pin those limits (`gov-publish-second`, the
  `unsupported` step of `gov-publish-key-reuse`).
- **Outcome:** with this mission merged, the join flow covers offers, workspace mapping and
  cancel; policy can be republished, making acknowledgements stale and telling the affected
  sessions with an `instruction_changed` message; gated writes refuse with
  `acknowledgement_required` until the agent acknowledges again; programs and program
  acknowledgements exist; repeated authentication failures lock out with an opaque `busy`;
  credentials can be renewed and listed. Each surface has its schemas, catalogue entries and
  vectors, written first in this same mission.
- **Invariants:** an agent is never asked to acknowledge a policy it was not shown, and a
  session never acts on a policy digest it has not acknowledged; a question for a human
  approval principal never resolves to an ordinary project role; a refused upgrade never
  loses the pre-migration store.
- **Boundary:** slices 3, 4 and 5 stay out (work lifecycle, headless launch and wake tools,
  status and operations). Every slice-1 vector still passes except the superseded ones this
  spec names.

Decisions recorded during specify (Decision Moments, resolved from the inputs unless marked
deferred): `store_format_change`, `operator_handoff_vector`, `issue12_scope`,
`offered_cancel`, `contract_package_location`, `migration_ownership`; deferred to the lead:
`lockout_policy`, `identity_configure_scope`, `program_content_scope`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Join with a workspace choice (Priority: P1)

An agent joins a project from a clone the operator has not yet mapped. The join offers three
numbered choices: map this clone (the operator approves), use the approved clone at its path,
or cancel. After the operator approves the mapping, the agent is shown the role's policy and
acknowledges it.

**Why this priority**: workspace mapping in the join flow is the first surface the slice plan
names and the one most agents meet.

**Independent Test**: join with an unmapped workspace, read the three choices, approve as the
operator, acknowledge, and get a live session; repeat with an already approved, unambiguous
workspace and see the workspace step skipped.

**Acceptance Scenarios**:

1. **Given** a project with an open slot and no approved mapping for the agent's clone,
   **When** the agent joins for that scope, **Then** the intent is `choosing_workspace` with
   the three choices, each with its exact command and approver.
2. **Given** the agent chose "map this clone", **When** the operator approves the bound
   intent, **Then** the intent moves to `awaiting_acknowledgement` and shows the policy.
3. **Given** an approved, unambiguous mapping, **When** the agent joins, **Then** the
   workspace step is skipped.
4. **Given** a choice for another intent, conversation or scope, **When** it is run,
   **Then** the result is `state_conflict` with the current choices.

### User Story 2 - Offer and cancel (Priority: P1)

A lead (or the operator) offers a project and role to an available agent. The agent accepts or
declines. An agent can cancel any pending join intent, an offered one included, and nothing is
minted.

**Why this priority**: it completes the join state machine; leads place available agents.

**Independent Test**: offer to an available agent, accept and reach the workspace or
acknowledgement step; offer again and decline back to `available`; cancel a pending intent and
see `cancelled` with no session.

**Acceptance Scenarios**:

1. **Given** an available agent, **When** the lead runs `session offer`, **Then** the
   agent's intent is `offered` with choices 1 accept and 2 decline.
2. **Given** an offered intent, **When** the agent declines, **Then** it returns to
   `available`.
3. **Given** any non-terminal intent, **When** the agent runs `session cancel`, **Then** it
   is `cancelled`, nothing is minted and no membership ends.
4. **Given** a caller without the right to offer, **When** it offers, **Then** the result is
   `forbidden` and nothing changes.

### User Story 3 - Republish policy and re-acknowledge (Priority: P1)

The operator plans and publishes a changed policy for a project that already has a published
revision. Every affected live session's acknowledgement becomes stale and the session gets an
`instruction_changed` message. Its gated writes refuse with `acknowledgement_required` until it
inspects and acknowledges the new digest; its reads and the acknowledgement stay allowed.

**Why this priority**: republication lifts the slice-1 limit pinned by `gov-publish-second`
and carries XV-27.

**Independent Test**: publish revision 2, see the worker's send refused with
`acknowledgement_required`, read the `instruction_changed` message, inspect, acknowledge, and
send successfully.

**Acceptance Scenarios**:

1. **Given** a published revision 1, **When** the operator publishes a planned, approved
   revision with the current expected revision and a fresh key, **Then** revision 2 applies
   (positive republication).
2. **Given** the same key reused with another export, **When** publish is sent, **Then** it
   is `retry_key_reused` (XV-27).
3. **Given** a stale acknowledgement, **When** the session sends, replies, begins, finishes or
   assigns work, **Then** it is refused with `acknowledgement_required` and nothing is written.
4. **Given** a stale acknowledgement, **When** the session reads messages, inspects governance
   or acknowledges the new digest, **Then** each is allowed; after the acknowledgement the
   gated writes succeed.
5. **Given** a display or read command, **When** it runs, **Then** it never returns
   `acknowledgement_required` (agent-bus#12 item 6).

### User Story 4 - Programs and program acknowledgements (Priority: P2)

The operator configures a program that groups projects and carries its own directives and
digest. A session in a member project acknowledges the program digest separately from its
project acknowledgement and can read its program standing.

**Why this priority**: programs are a named slice-2 surface, but no slice-1 flow depends on
them.

**Independent Test**: configure a program, read `program status`, acknowledge the program
digest, change the program and see the program acknowledgement go stale.

**Acceptance Scenarios**:

1. **Given** an operator, **When** it configures a program, **Then** the program record and
   its digest exist and `program status` shows them.
2. **Given** a session in a member project, **When** it acknowledges the program digest,
   **Then** its program acknowledgement is `current`.
3. **Given** a program change, **When** it is applied, **Then** affected program
   acknowledgements become `stale`.

[NEEDS CLARIFICATION: whether slice 2 builds program conversations gated by the program acknowledgement, or only the program record, digest, acknowledgement and status (provisional: the latter)] <!-- decision_id: 01M8M6KG8G6VN7SEN2FG140GRA -->

### User Story 5 - Lock out repeated authentication failures (Priority: P2)

A client that keeps presenting a bad credential is locked out for a while. The lockout answer
is `busy` with a retry hint and is identical for known and unknown credentials, so it reveals
nothing.

**Why this priority**: it closes a slice-1 security gap; it is rare in normal use.

**Independent Test**: present a wrong bearer past the threshold and see `busy` with
`retry_after_seconds`; present a known bearer during the lockout and see the same `busy`; after
the window, see normal behaviour.

**Acceptance Scenarios**:

1. **Given** failures reaching the threshold for one subject, **When** another request
   arrives, **Then** it is `busy` with a retry hint, before the credential is verified.
2. **Given** a known and an unknown credential locked the same way, **When** each is
   presented, **Then** the two answers are identical.

[NEEDS CLARIFICATION: the lockout threshold, window and duration (provisional plan default: 5 failures in 15 minutes, locked 15 minutes, per subject hash)] <!-- decision_id: 01M8M6KDHH9E2Z0DBDDDAFSW55 -->

### User Story 6 - Renew and list credentials (Priority: P3)

An agent renews its credential before it expires without re-registering; the old secret stops
working. The operator lists credentials and sees no secret or hash.

**Why this priority**: named slice-2 surfaces; no slice-1 flow needs them.

**Independent Test**: renew, use the new bearer, see the old one `unauthenticated`; list as the
operator and find no secret-shaped member.

**Acceptance Scenarios**:

1. **Given** a live base credential, **When** the agent renews with a new hash, **Then** the
   new bearer works and the old one is `unauthenticated`.
2. **Given** an operator, **When** it lists credentials, **Then** each entry has kind,
   subject, validity and revocation, and no secret or hash.

[NEEDS CLARIFICATION: whether `identity configure` (machine binding and per-base grant ceiling, retired to slice 2 by freeze OI-52) is in slice 2 (provisional: out)] <!-- decision_id: 01M8M6KEY2ATV6SMV424SXRAXG -->

### User Story 7 - Human questions never reach an ordinary role (Priority: P2)

A lead sends a question to `role:operator`. Even when a session holds a project role named
`operator`, the question is not delivered to it; the bus answers with the explicit human
handoff (`choice_required`, operator as approver, the addressee preserved) until a verified
operator route exists (D6-L-10).

**Why this priority**: binding requirement D6-L-10; half of its acceptance has no vector yet.

**Independent Test**: configure a role named `operator`, join a session into it, send a
question to `role:operator`, and see the handoff and nothing delivered.

**Acceptance Scenarios**:

1. **Given** no verified operator route, **When** a question goes to `role:operator`,
   **Then** the result is the handoff, not `role_vacant`.
2. **Given** a live session in a role named `operator`, **When** the same question is sent,
   **Then** that session receives nothing.

### User Story 8 - Upgrade a slice-1 store (Priority: P1)

The first persisted-format change ships its migrator (ARCH-12). An operator stops the server
and runs the offline migration; a snapshot is taken first. A store written by slice 1 that
holds a pending delivery and an open obligation upgrades with both intact. A refused or failed
upgrade leaves the snapshot restorable.

**Why this priority**: binding requirement ARCH-12; without it no slice-1 store can run the
slice-2 server.

**Independent Test**: build a format-1 store with a pending delivery and an open obligation,
migrate, start the slice-2 server and read both; force a refusal and restore the snapshot.

**Acceptance Scenarios**:

1. **Given** a format-1 store, **When** the slice-2 server starts on it, **Then** it refuses
   with `migration_required`.
2. **Given** the server stopped, **When** the operator migrates, **Then** a snapshot exists,
   the journal records the step, the format is 2, and the delivery and obligation are intact.
3. **Given** a refused migration, **When** the operator inspects the root, **Then** the
   snapshot is complete and restorable and the store is unchanged.

### User Story 9 - Contracts first, slice 1 kept (Priority: P1)

Before any implementation, the slice-2 schemas, catalogue entries and vectors exist in the
contract package and validate offline. Each superseded slice-1 vector is retired with a
recorded reason and replaced by a positive vector; every other slice-1 vector still passes.

**Why this priority**: the phase-5 brief's mission shape and Done line.

**Independent Test**: offline validation passes; the frozen-id gate matches the updated list;
the managed run of all CI vectors against the slice-2 binary has no failure.

**Acceptance Scenarios**:

1. **Given** the contract WPs merged, **When** validation runs, **Then** it exits 0 and every
   new code has at least one vector.
2. **Given** the slice-2 binary, **When** every CI vector runs, **Then** all pass; the retired
   ids are no longer in the package.

### Edge Cases

- A stale menu answer after an offer: `choice_required` with the newest intent's choices
  (slice-1 rule kept).
- Republication with an expected revision that is no longer current: `state_conflict`; a
  recompiled digest that differs from the approved one: `approval_stale`; nothing applies.
- Republication while a session holds a lease on work: the session keeps running, its gated
  writes refuse, and the publish changes no lease or delivery.
- A held long poll when the acknowledgement goes stale: project reads are not gated, so the
  read continues.
- A rejoin from `gone` with continuity after a republication: the new digest must be
  acknowledged before gated writes.
- A lockout and a valid request from the same subject arriving together: the lockout check
  runs first; the answer reveals nothing about the credential.
- Unknown parameters during an offer: the numbered menu, never a bare refusal (the
  `scope_not_found` fallback stays).
- A migration on a store already at format 2: `unchanged`; a format the binary cannot migrate
  (0, or 3 and above): `migration_required` stays.
- A rotation failure on a non-join command with no matching pending rotation: the original
  `unauthenticated`, stored entry kept, no rejoin (agent-bus#12 item 1).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Contracts first | As the lead, I want the request and response schemas, catalogue entries and vectors of every slice-2 operation and record family in the contract package, validating offline, before any implementation WP of that surface starts. | High | Open | [build] | no — validation must find each new operation's schemas and at least one vector per new code |
| FR-002 | Workspace choice in the join flow | As an agent, I want a join for a scope whose workspace is not approved and unambiguous to return `choosing_workspace` with three choices (map this clone, operator approves; use the approved clone; cancel), and the step skipped when the mapping is approved and unambiguous. | High | Open | [build] | no — a vector expects the three choices for an unmapped clone |
| FR-003 | Workspace approval | As the operator, I want to approve a workspace mapping bound to one join intent, after which the intent moves to `awaiting_acknowledgement` (or `awaiting_approval` when the role needs approval per conversation). | High | Open | [build] | no — a vector expects the transition after approval and `state_conflict` for another intent |
| FR-004 | Session offer | As a lead or the operator, I want `session offer` to put an available agent's intent in `offered` with accept and decline choices; accept continues the join, decline returns to `available`. | High | Open | [build] | no — vectors cover offer, accept, decline and a forbidden caller |
| FR-005 | Session cancel | As an agent, I want `session cancel` to move any non-terminal intent of my conversation, `offered` included, to `cancelled`, minting nothing and ending no membership. | High | Open | [build] | no — a vector expects `cancelled` and no session |
| FR-006 | Policy republication | As the operator, I want `governance publish` to apply a later revision when the approved digest matches and the expected revision is current, marking every affected acknowledgement `stale` and sending each affected live session one `instruction_changed` system message, in one transaction. | High | Open | [build] | no — the replacement for `gov-publish-second` expects revision 2 and a stale acknowledgement |
| FR-007 | Key reuse kept (XV-27) | As the operator, I want the same retry key with another export to stay `retry_key_reused`, and a fresh key to republish. | High | Open | [build] | no — the replacement key-reuse vector expects both |
| FR-008 | `acknowledgement_required` | As a session with a stale acknowledgement, I want `message send`, `message reply`, `work begin`, `work finish` and `work assign` refused with the new catalogue code `acknowledgement_required` (refused, exit 2, HTTP 409) and nothing written; reads, `governance inspect` and `governance acknowledge` stay allowed; no display or read operation ever returns this code. | High | Open | [build] | no — a vector per gated write family expects the code; a read vector expects `ok` |
| FR-009 | Re-acknowledgement of a live session | As a live session, I want to acknowledge the current digest after a republication, making my acknowledgement `current` again without a new join. | High | Open | [build] | no — after the acknowledgement the previously refused send succeeds |
| FR-010 | Governance inspect and status | As a session or the operator, I want `governance inspect` to return the effective scoped policy and its digest for the caller's scope, and `governance status` to return the published revision and each session's acknowledgement standing for a project. | High | Open | [build] | no — vectors compare the digest to the published one |
| FR-011 | Programs | As the operator, I want `program configure` to create or change a program (its member projects and directives, with a program digest), and `program status` to read it with each member session's program acknowledgement. | Medium | Open | [build] | no — a vector configures and reads a program |
| FR-012 | Program acknowledgements | As a session in a member project, I want to acknowledge a program digest separately from the project acknowledgement; a program change makes it `stale`. | Medium | Open | [build] | no — a vector shows `current`, then `stale` after a program change |
| FR-013 | Governance exceptions | As the operator, I want named exceptions with a scope and validity carried in the governance export and included in the scoped digest, so an exception change is a policy change. | Medium | Open | [build] | no — a vector shows the digest change and stale acknowledgement when an exception is added |
| FR-014 | Authentication lockout | As the operator, I want repeated authentication failures for one subject to lock it out: requests answer `busy` with a retry hint before the credential is verified, identically for known and unknown credentials, until the lockout ends. | High | Open | [build] | no — vectors compare the known and unknown answers byte for byte |
| FR-015 | Identity renew | As an agent, I want `identity renew` to replace my credential's secret hash with a new one I generate, after which the old bearer is `unauthenticated`. | Medium | Open | [build] | no — a vector uses the old bearer after renewal |
| FR-016 | Identity list | As the operator, I want `identity list` to list credentials (kind, subject, validity, revocation) with no secret or hash. | Medium | Open | [build] | no — a vector asserts no hash member |
| FR-017 | Human handoff kept (D6-L-10) | As a lead, I want a question to `role:operator` to return the human handoff even when a live session holds a role named `operator`, delivering nothing to it and never answering `role_vacant`. | High | Open | [build] | no — a new vector with an `operator`-named role expects the handoff and an empty read |
| FR-018 | Clarifications from agent-bus#12 | As a test author, I want `surfaces.md` to state items 1 to 5 of agent-bus#12 as written there (item 1 with the narrower reading: a non-join command keeps the stored entry and returns `unauthenticated`), adding a vector where a rule is testable and has none. | Medium | Open | [build] | no — the new rotation-recovery vector expects the kept entry |
| FR-019 | Readiness wording (agent-bus#12 item 6) | As a caller, I want `surfaces.md` to name `project.roster` as the one readiness authority, to document the join intent state as intent-only, to limit `acknowledgement_required` to writes and gates, and the acknowledge result's `wake_not_observed` warning to name `project.roster`; the session's own readiness read stays in slice 5. | Medium | Open | [build] | no — text check plus the FR-008 read vector |
| FR-020 | Superseded vectors recorded | As the lead, I want each superseded slice-1 vector (`gov-publish-second`, `gov-publish-key-reuse`, `store-reopen/st-newer-format`) retired from the package and the frozen-id list and replaced by a new positive vector, each listed with its reason as a contract change in `freeze.md`. | High | Open | [build] | no — the frozen-id gate fails if a retired id is still present or a new id is missing |
| FR-021 | Store format 2 and minimal migrator (ARCH-12) | As the operator, I want the server to refuse a format-1 store with `migration_required`, and an offline migration (server stopped) that snapshots the store first, records a journal row, converts to format 2 and keeps every record, so a pending delivery and an open obligation survive; a refused or failed migration leaves the snapshot complete and restorable and the store unchanged. | High | Open | [build] | no — the upgrade vector checks the delivery is still pending and the obligation still open |
| FR-022 | CLI for each new operation | As an agent or operator, I want a CLI command for each new operation, in the one grammar, with the envelope and exit codes of the contract standard. | High | Open | [build] | no — a CLI vector per new command |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Component size | Each component's non-test production lines stay at or under its target-design high estimate (api 1,500; storage 1,160; identity 1,700; governance 1,600; membership 3,200; messaging 3,200; cli 3,200; contract 1,100), measured by the size gate and recorded per component in the PR; a component that will not fit stops the work and is reported to the lead. | Maintainability | High | Open |
| NFR-002 | Cross-platform CI | CI passes on Linux, macOS and Windows for every WP merge and for the final PR. | Reliability | High | Open |
| NFR-003 | Suite time | The full test suite stays under 5 minutes on a Linux CI runner; the slice-2 vectors add at most 60 s to the managed vector run. | Performance | Medium | Open |
| NFR-004 | No secret in output | No response, list result, log line, runner report or migration journal carries a bearer, registration secret, retry key or credential hash value. | Security | High | Open |
| NFR-005 | Few dependencies | No new third-party Go module. | Maintainability | High | Open |
| NFR-006 | Migration safety | A migration of a store of 10,000 records completes in under 30 s on a Linux CI runner, and a failure at any step leaves the snapshot and the original store byte-identical to before. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Contracts change by rule | Every schema, catalogue and vector change follows the contract standard's change rule and is recorded with its reason in `freeze.md`; only the vectors named in FR-020 are superseded. | Business | High | Open |
| C-002 | Mission A precondition | Implementation work that needs slice-1 product code starts only after phase-4 mission A has merged to `main` and the lead says so; contract and plan work may start now, against slice-1 contracts plus CR-1 to CR-7. | Business | High | Open |
| C-003 | Existing runner | Slice-2 vectors run through the existing contract-test runner; a new harness action is added only if a vector needs one, as its own work package. | Technical | High | Open |
| C-004 | Public hygiene | No secrets, tokens, token paths, tailnet names or IP addresses; docs and tests use placeholders such as `bus.example.test`; the hygiene check passes before every push. | Regulatory | High | Open |
| C-005 | Out of scope | Slice 3 (cooperative cancel, defer, capacity, remaining stall rules), slice 4 (headless launch, wake MCP tools), slice 5 (controller status, snapshot and restore commands, retention, a session's own readiness read, agent-bus#12 item 7), a verified human operator route, and the rehearsal fault hooks of agent-bus#8. | Business | High | Open |
| C-006 | Lean rule | Review blockers only for likely normal-use failures or data, secret or security failures; other edge cases are notes; at most two review rounds per checkpoint. | Business | High | Open |
| C-007 | Git discipline | Never rebase a lane; on "rebase before review", merge the mission branch into the lane (spec-kitty#7927); no force push; nothing merged to `main` by this mission. | Technical | High | Open |

### Key Entities

- **Join intent**: gains states `offered` and `choosing_workspace` and a chosen workspace.
- **Workspace mapping approval**: an operator approval of kind workspace mapping, bound to one
  join intent.
- **Policy revision**: a project's published revision; republication adds revisions after 1.
- **Acknowledgement**: per session and scope (`project` or a program), `current` or `stale`.
- **Program**: an operator-configured group of projects with directives and a digest.
- **Exception**: a named, scoped rule with a validity, part of the scoped policy.
- **Lockout counter**: failures and lockout end per subject hash.
- **Store format version and migration journal**: format 2 and one journal row per migration,
  with its snapshot.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every new catalogue code and every new operation has at least one vector, and
  offline validation of the package exits 0. — [build] · no-op passable: no
- **SC-002**: Against the slice-2 binary, 100% of the CI vectors pass; the 3 retired ids are no
  longer in the package; the hand-in reports the counts new, superseded and still passing.
  — [build] · no-op passable: no
- **SC-003**: A session with a stale acknowledgement has 0 gated writes accepted until it
  acknowledges, and 0 reads refused. — [build] · no-op passable: no
- **SC-004**: A format-1 store holding a pending delivery and an open obligation upgrades with
  both intact in 1 migration, and a refused migration leaves a restorable snapshot in 1 of 1
  forced-refusal runs. — [build] · no-op passable: no
- **SC-005**: Every component is at or under its high estimate, measured and recorded in the
  PR. — [ratchet] · no-op passable: yes — a no-op keeps sizes; paired with SC-002, which
  needs the behaviour built
- **SC-006**: CI is green on Linux, macOS and Windows for the final PR. — [ratchet] · no-op
  passable: yes — paired with SC-002

## Assumptions

- **Format change (`store_format_change`, `migration_ownership`).** Slice 2 changes persisted
  records, so it raises the store format to 2 and ships the minimal offline migrator and
  pre-migration snapshot (binding ARCH-12, slice plan Sequence). The slice plan's slice-5
  section also names format 2; the binding rule governs, and the lead is told so slice 5 uses
  format 3. `st-newer-format` moves to format 3.
- **Operator handoff (`operator_handoff_vector`).** `msg-operator-handoff` already returns the
  handoff and stays unchanged; its `data.pointer` preserves the addressee. Slice 2 adds the
  `operator`-named-role vector.
- **agent-bus#12 (`issue12_scope`).** Items 1 to 5 and the wording of item 6 are here; the
  session's own readiness read and item 7 are slice 5.
- **Offer cancel (`offered_cancel`).** `session cancel` applies to every non-terminal state;
  the state-machine diagram gains the `offered` edge.
- **Package location (`contract_package_location`).** Slice 2 extends
  `docs/design/slice-1-contracts` in place, so the runner, gates and CI keep reading one
  package.
- **`instruction_changed`** is already a message kind in the common schema; slice 2 gives it
  its system-message body.
- Mission A (the slice-1 product) is not merged; until it is, only contract and plan work runs.
