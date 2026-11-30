# Mission Specification: Slice 2 join and governance complete

**Mission Branch**: `feat/slice-2-join-governance` (mission branch `kitty/mission-slice-2-join-governance-01M8MKZH`)
**Created**: 2026-11-29
**Status**: Draft
**Input**: Phase-5 brief (slice 2, worker A); program charter §3, §5, §6, §8; slice plan "Slice 2" with its Sequence binding; agent-bus#12 items 1 to 6; the slice-1 judgment-review notes N1 and N7 (agent-bus#17); the post-seam contract package on `main` 8df45d9f (CR-1 to CR-7 and the migration seam merged, 216 frozen ids, 212 in CI); lead rulings of 2026-11-29 (contract changes, Q1 to Q6, sizes, the recreate rulings, the scope additions, the migration-seam rulings, the rulings on the recreated plan, the ruling at the round-2 cap and the shared-file rule); the round-1 post-plan review of the retired mission `slice-2-join-governance-01M8M6G0` (refs R1-1 to R1-19) and the round-2 review of the retired mission `slice-2-join-governance-01M8MGD3` (refs N2-1 to N2-7).

This mission recreates the retired missions `slice-2-join-governance-01M8M6G0` and
`slice-2-join-governance-01M8MGD3` on the post-seam `main` 8df45d9f (lead ruling Q1 (a) on the
recreated plan). Its spec, plan and decisions are carried over and revised; the round-1 review
and, under the lead's ruling at the round-2 cap, every still-open round-1 finding and N2-1 to
N2-7 are folded in as requirements and work-package criteria (see the disposition tables in
`plan.md`). No round 3.

## Intent Summary

- **Primary actors:** the operator (approves workspaces, publishes policy, runs programs,
  migrates the store), the lead (offers seats to available agents) and the agent
  conversation that joins a project.
- **Trigger:** slice 1 joins only through the menu or parameters, publishes a project's policy
  once, has no programs, no workspace choice, no offer or cancel, no lockout, no renewal or
  listing of credentials, and no readiness member in `session.status`. Its vectors pin those
  limits (`gov-publish-second`, the `unsupported` step of `gov-publish-key-reuse`).
- **Outcome:** with this mission merged, the join flow covers offers, workspace mapping and
  cancel; policy can be republished, making acknowledgements stale and telling the affected
  sessions with an `instruction_changed` message; gated writes refuse with
  `acknowledgement_required` until the agent acknowledges again; programs and program
  acknowledgements exist; repeated authentication failures lock out with an opaque `busy`;
  credentials can be renewed (with lost-reply recovery) and listed; a session can read its
  own readiness; a slice-1 store upgrades to format 2 through the merged migration seam.
  Each surface has its schemas, catalogue entries and vectors, written first in this same
  mission.
- **Invariants:** an agent is never asked to acknowledge a policy it was not shown, and a
  session never acts on a policy digest it has not acknowledged (checked inside the write's
  transaction); a question for a human approval principal never resolves to an ordinary
  project role; an upgrade never loses the pre-migration store; a renewal never displaces
  another credential or loses the caller's only working bearer.
- **Boundary:** slices 3, 4 and 5 stay out (work lifecycle, headless launch and wake tools,
  status and operations, snapshot and restore commands). The migration framework itself, with the minimal
  `controller migrate` and its contract, is already on `main` (seam PR, 8df45d9f). Every slice-1 vector still passes except the superseded
  ones and the recorded expectation changes this spec names.

Decisions recorded during specify (Decision Moments, all resolved from the inputs and lead
rulings): `store_format_change`, `operator_handoff_vector`, `issue12_scope`,
`offered_cancel`, `lockout_policy`, `identity_configure_scope`, `program_content_scope`,
`contract_package_location`, `migration_ownership`, `store_migrate_vectors`,
`judgment_review_notes`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Join with a workspace choice (Priority: P1)

An agent joins a project from a clone the operator has not yet mapped. The join offers three
numbered choices: map this clone (the operator approves), use the approved clone at its path,
or cancel. After the operator approves the mapping, the agent is shown the role's policy and
acknowledges it. A later join from the same approved clone skips the workspace step; a join
from a different clone does not.

**Why this priority**: workspace mapping in the join flow is the first surface the slice plan
names and the one most agents meet.

**Independent Test**: join with an unmapped workspace, read the three choices, approve as the
operator, acknowledge, and get a live session; join again from the approved clone and see the
workspace step skipped; join from another clone and see the choices again.

**Acceptance Scenarios**:

1. **Given** a project with an open slot and no approved mapping for the agent's clone,
   **When** the agent joins for that scope, **Then** the intent is `choosing_workspace` with
   the three choices, each with its exact command and approver.
2. **Given** the agent chose "map this clone", **When** the operator approves the bound
   intent, **Then** the intent moves to `awaiting_acknowledgement` and shows the policy, and
   the server records a mapping bound to the authenticated base and the project (R1-10).
3. **Given** an approved mapping for this base, project and workspace reference, **When** the
   agent joins again, **Then** the workspace step is skipped; **Given** a different workspace
   reference, **Then** it is not (R1-10).
4. **Given** a join that omits the workspace reference, **When** it is sent, **Then** it
   never counts as an approved mapping, and an unmapped intent cannot mint, also after a
   store upgrade (R1-10). The frozen team join fixtures gain the workspace reference (D15).
5. **Given** a second base that declares the same machine label and workspace reference,
   **When** it joins, **Then** the first base's mapping does not apply: machine labels are
   self-declared and never the binding (R1-10, D15).
6. **Given** a choice for another intent, conversation or scope, **When** it is run,
   **Then** the result is `state_conflict` with the current choices.

### User Story 2 - Offer and cancel (Priority: P1)

The target project's live lead, or the operator, offers a project and role to one waiting
agent intent. The waiting agent sees the offer through `attach` and accepts or declines with
the displayed command. An agent can cancel any pending join intent, an offered one included,
and nothing is minted.

**Why this priority**: it completes the join state machine; leads place available agents.

**Independent Test**: offer to an available agent's intent, see the offer rendered by attach,
accept with the displayed command and reach the workspace or acknowledgement step; offer
again and decline back to `available`; cancel a pending intent and see `cancelled` with no
session; offer as the lead of another project and see `forbidden`.

**Acceptance Scenarios**:

1. **Given** an available agent's waiting intent, **When** the target project's live lead
   selects it from what the lead's own roster read shows and runs `session offer` with that
   selection, **Then** the selection resolves to the displayed intent and the intent is
   `offered` with choices 1 accept and 2 decline; the vector uses only information the lead
   can obtain (R1-11, N2-4).
2. **Given** an offered intent, **When** the agent's attach polls it, **Then** it renders the
   choices, and the displayed accept command continues the join (R1-11).
3. **Given** an offered intent, **When** the agent declines, **Then** it returns to
   `available`.
4. **Given** any non-terminal intent, **When** the agent runs `session cancel`, **Then** it
   is `cancelled`, nothing is minted and no membership ends.
5. **Given** a lead of another project, or a caller with no lead role, **When** it offers,
   **Then** the result is `forbidden` and nothing changes (R1-11).

### User Story 3 - Republish policy and re-acknowledge (Priority: P1)

The operator plans and publishes a changed policy for a project that already has a published
revision. Every affected live session's acknowledgement becomes stale and the session gets an
`instruction_changed` message. Its gated writes refuse with `acknowledgement_required` until it
inspects and acknowledges the new digest; its reads and the acknowledgement stay allowed. A
join intent presented the old policy cannot mint on it.

**Why this priority**: republication lifts the slice-1 limit pinned by `gov-publish-second`
and carries XV-27.

**Independent Test**: publish revision 2, see the worker's send refused with
`acknowledgement_required`, read the `instruction_changed` message, inspect, acknowledge, and
send successfully.

**Acceptance Scenarios**:

1. **Given** a published revision 1, **When** the operator publishes a planned, approved
   revision with the current expected revision and a fresh key, **Then** revision 2 applies
   (positive republication).
2. **Given** export A committed under key K, **When** export B is published under key K,
   **Then** it is `retry_key_reused` with the revision and notification count unchanged; B
   then publishes under a fresh key (XV-27, R1-17).
3. **Given** a stale acknowledgement, **When** the session sends, replies, begins, finishes or
   assigns work, **Then** it is refused with `acknowledgement_required` and nothing is
   written; the check runs inside the write's transaction and again before a saved receipt is
   released (R1-13).
4. **Given** a stale acknowledgement, **When** the session reads messages, inspects governance
   or acknowledges the new digest, **Then** each is allowed; after the acknowledgement the
   gated writes succeed. The acknowledgement binds to the authenticated session and its own
   scope (R1-12).
5. **Given** an intent presented revision 1's policy, **When** revision 2 is published before
   the intent mints, **Then** the mint (and a continuity rejoin) rechecks the effective digest,
   keeps the intent's approvals, and presents revision 2 before any acknowledgement (R1-12).
6. **Given** a display or read command, **When** it runs, **Then** it never returns
   `acknowledgement_required` (agent-bus#12 item 6).

### User Story 4 - Programs and program acknowledgements (Priority: P2)

The operator configures a program that groups projects and carries its own directives and
digest. A session in a member project acknowledges the program digest separately from its
project acknowledgement and can read its program standing, including `none` before its first
acknowledgement.

**Why this priority**: programs are a named slice-2 surface, but no slice-1 flow depends on
them. Program conversations are out (lead ruling Q3).

**Independent Test**: configure a program, read `program status` (standing `none`),
acknowledge the program digest, change the program and see the program acknowledgement go
stale while the project acknowledgement stays current.

**Acceptance Scenarios**:

1. **Given** an operator, **When** it configures a program, **Then** the program record and
   its digest exist and `program status` shows them, with `none` for a session that has not
   acknowledged (R1-15).
2. **Given** a session in a member project, **When** it acknowledges the program digest,
   **Then** its program acknowledgement is `current`.
3. **Given** a program change, **When** it is applied, **Then** affected program
   acknowledgements become `stale`.
4. **Given** a program whose id is `project`, **When** a session acknowledges it, **Then**
   the session's project standing is unchanged (R1-15).

### User Story 5 - Lock out repeated authentication failures (Priority: P2)

A client that keeps failing authentication is locked out for a while. The lockout answer is
`busy` with a retry hint and is identical whatever credential is presented, so it reveals
nothing.

**Why this priority**: it closes a slice-1 security gap; it is rare in normal use.

**Independent Test**: from one peer, present different invalid bearers past the threshold
and see `busy` with `retry_after_seconds`; present a valid bearer from that subject during the
lockout and see the identical `busy`; after the lockout ends, see normal behaviour.

**Acceptance Scenarios**:

1. **Given** 5 authentication failures within 15 minutes from one subject, each with a
   different invalid bearer, **When** another request arrives from that subject, **Then** it
   is `busy` with a retry hint, before the credential is verified (lead ruling Q1, R1-7).
2. **Given** a locked subject, **When** a valid and an invalid credential are each presented,
   **Then** the two answers, retry hint included, are identical (R1-7).
3. **Given** an expired session bearer, **When** it is presented, **Then** the answer is
   `session_expired` and it does not count as an authentication failure (R1-7).
4. **Given** a lockout whose 15 minutes have passed, **When** a valid request arrives,
   **Then** it is served normally (R1-7).
5. **Given** one peer locked after failures across fresh connections, **When** a second peer
   presents a valid credential, **Then** the second peer stays admitted (R1-7).
6. **Given** a locked peer, **When** it calls any authenticated route, **Then** every route
   answers `busy`, and the `Retry-After` header equals `retry_after_seconds` (N2-3).

### User Story 6 - Renew and list credentials (Priority: P3)

An agent renews its credential before it expires without re-registering; the old secret stops
working. If the renewal reply is lost, the CLI recovers the new bearer on restart. The
operator lists credentials and sees no secret or hash.

**Why this priority**: named slice-2 surfaces; no slice-1 flow needs them.

**Independent Test**: renew, use the new bearer, see the old one `unauthenticated`; drop the
renewal reply, restart the CLI and see the new bearer promoted; renew with a hash that
collides with another credential and see a refusal; list as the operator and find no
secret-shaped member.

**Acceptance Scenarios**:

1. **Given** a live, eligible credential, **When** its holder renews with a new hash,
   **Then** the new bearer works with the same grants, audience and validity rule, and the old
   one is `unauthenticated` (R1-8).
2. **Given** a new hash equal to another credential's hash (live or revoked), **When** the
   renewal is sent, **Then** it is refused and neither credential changes (R1-8).
3. **Given** a committed renewal whose reply was dropped, **When** the CLI restarts, **Then**
   it replays the renewal with the pending new bearer and the original key and body, verifies
   the credential id, and promotes the new bearer only after verifying it; this holds for both
   a base credential and a session credential (R1-9).
4. **Given** an operator, **When** it lists credentials, **Then** each entry has kind,
   subject, validity and revocation, and no secret or hash.

### User Story 7 - Human questions never reach an ordinary role (Priority: P2)

A lead sends a question to `role:operator`. Even when a named live session holds a project
role named `operator`, the question is not delivered to it; the bus answers with the explicit
human handoff until a verified operator route exists (D6-L-10).

**Why this priority**: binding requirement D6-L-10; half of its acceptance has no vector yet.

**Independent Test**: configure a role named `operator`, join a named session into it and
check it is live, send a question to `role:operator`, and see the handoff and nothing
delivered to either recipient.

**Acceptance Scenarios**:

1. **Given** no verified operator route, **When** a question goes to `role:operator`,
   **Then** the result is the handoff, not `role_vacant`.
2. **Given** a verified live session in a role named `operator`, **When** the same question
   is sent, **Then** the result is `choice_required` with approver `operator` and the original
   `/to/<index>` pointer, and there are zero new deliveries to either recipient (R1-18).

### User Story 8 - Read my own readiness (Priority: P2)

A worker without the `roster` grant asks `session status` about itself and gets a readiness
member that defers to `project.roster`, the one readiness authority. The acknowledge result's
`wake_not_observed` warning names `project.roster` as where readiness is read.

**Why this priority**: agent-bus#12 item 6, moved into slice 2 because `session.status` is
membership's (lead ruling).

**Independent Test**: join a worker, read `session status`, see the readiness member; observe
the wake, read again and see it change the same way `project.roster` reports it.

**Acceptance Scenarios**:

1. **Given** a live session, **When** it reads `session status`, **Then** the result carries a
   readiness member for its own session only, whose value matches what `project.roster`
   reports for that session; peer readiness stays roster-only, behind the `roster` grant
   (N2-6).
2. **Given** an acknowledgement with no wake observed, **When** it completes, **Then** the
   `wake_not_observed` warning names `project.roster`.

### User Story 9 - Upgrade a slice-1 store (Priority: P1)

The first persisted-format change ships with ARCH-12's evidence. The migration framework and
a minimal offline `controller migrate`, with its contract and two vectors, are on `main`
(seam PR, 8df45d9f); this mission adds the format-2 step and its own migrate vectors. A store written by the pinned slice-1 binary that holds a
pending delivery and an open obligation upgrades with both intact, by id; restoring the
pre-migration snapshot file gives back a store that strict-reopens with both.

**Why this priority**: binding requirement ARCH-12; without it no slice-1 store can run the
slice-2 server.

**Independent Test**: load the fixture store written by the pinned slice-1 binary into the
stopped test root (checksum verified, N2-5), start the slice-2
server and see `migration_required`; migrate offline; start and read the same delivery and
obligation by id; in a test, restore the snapshot file and strict-reopen with the slice-1
reader.

**Acceptance Scenarios**:

1. **Given** a format-1 store, **When** the slice-2 server starts on it, **Then** it refuses
   with `migration_required`.
2. **Given** the server stopped, **When** the operator runs `controller migrate`, **Then** a
   snapshot exists, one journal row records the step, the format is 2, and the same pending
   delivery and open obligation are found by id after strict reopen (R1-3).
3. **Given** the pre-migration snapshot, **When** it is restored as the store file in a test,
   **Then** the store strict-reopens at format 1 with its pending delivery and open obligation
   (lead ruling, ARCH-12).
4. **Given** a store at a future format, **When** the server starts or `controller migrate`
   runs, **Then** each answers `migration_required` and the source, journal and prior backup
   are unchanged (R1-19).

### User Story 10 - Contracts first, slice 1 kept (Priority: P1)

Before any implementation, the slice-2 schemas, catalogue entries and vectors exist in the
contract package and validate offline, landing with their index rows, route table and
frozen-id rows at once. Each superseded slice-1 vector is retired with a recorded reason and
replaced by a positive vector; each recorded expectation change is listed; every other
slice-1 vector still passes.

**Why this priority**: the phase-5 brief's mission shape and Done line.

**Independent Test**: offline validation and `go test ./...` pass after the contract work
package alone; the frozen-id gate matches the updated list; the managed run of every CI
vector against the slice-2 binary has no failure; the hand-in reports baseline, unchanged,
measured and unexecuted counts separately.

**Acceptance Scenarios**:

1. **Given** the contract work merged, **When** validation and the repository tests run,
   **Then** both pass, and every new code has at least one vector (R1-1).
2. **Given** the slice-2 binary, **When** every CI vector runs, **Then** all pass; the retired
   ids are no longer in the package; the vectors not executed in CI are listed by id with any
   separate evidence (R1-16).

### User Story 11 - Honest CLI size (Priority: P2)

The CLI's result shapes are generated from the contract schemas instead of being hand-copied,
and the CLI's size is re-measured on normally wrapped lines and reported to the lead before
the CLI size gate for slice 2 is confirmed (N7).

**Why this priority**: the CLI size gate for nine new commands depends on an honest baseline.

**Independent Test**: change a CLI response schema in a scratch copy and see the CLI decode
follow it without a hand edit; read the measured size in the note to the lead.

**Acceptance Scenarios**:

1. **Given** the generated shapes, **When** the CLI decodes each operation's result, **Then**
   it accepts every frozen CLI vector's result as before.
2. **Given** the change, **When** the CLI size is measured with normally wrapped lines,
   **Then** the figure is sent to the lead before the CLI wiring work starts.

### Edge Cases

- A stale menu answer after an offer: `choice_required` with the newest intent's choices
  (slice-1 rule kept).
- Republication with an expected revision that is no longer current: `state_conflict`; a
  recompiled digest that differs from the approved one: `approval_stale`; nothing applies.
  A refused publish leaves its key free (checked with `approval_stale`, R1-17).
- Republication while a session holds a lease on work: the session keeps running, its gated
  writes refuse, and the publish changes no lease or delivery.
- Republication between a write's acknowledgement check and its commit: the write refuses,
  because the check runs in the write's transaction (R1-13).
- A governance exception expires while a session holds a current acknowledgement: the
  effective grants and digest are computed at authorization time, so the session's standing
  follows the expiry (R1-14).
- A current lead assigns work to a worker whose standing is stale: `work.assign` rechecks the
  worker's eligibility and returns a typed exclusion, even with the wake-readiness override
  (R1-13).
- A held long poll when the acknowledgement goes stale: project reads are not gated, so the
  read continues.
- A rejoin from `gone` with continuity after a republication: the new digest must be
  acknowledged before gated writes.
- A lockout and a valid request from the same peer arriving together: the lockout check
  runs first; the answer reveals nothing about the credential.
- A locked peer that opens a fresh connection: still locked, because the key is the
  server-observed peer, not the connection (R1-7).
- A stale worker's gated CLI write: the CLI reports `acknowledgement_required` with exit 2,
  never `outcome_unknown` (N2-2).
- Unknown parameters during an offer: the numbered menu, never a bare refusal (the
  `scope_not_found` fallback stays).
- A migration on a store already at format 2: `unchanged`; a format the binary cannot migrate
  (0, or 3 and above): `migration_required` stays.
- A format-2 record with one unknown member and otherwise valid fields: strict reopen refuses
  it (R1-19).
- A rotation failure on a non-join command with no matching pending rotation: the original
  `unauthenticated`, stored entry kept, no rejoin (agent-bus#12 item 1).
- An unchanged slice-1 policy after the governance-export change: its digest is unchanged and
  an existing acknowledgement stays current (R1-6).
- A stored policy after the format-2 step: kept in its version-2 representation, with its
  exceptions and digest unchanged after strict reopen (R1-6).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Contracts first, landed whole | As the lead, I want the request and response schemas, catalogue entries, route table entries and vectors of every slice-2 operation and record family in the contract package, together with their index rows, frozen-id rows, the tests that pin package counts (the runner registry's pending snapshot, the store key layouts and the join decoder gates included), and the README counts, so offline validation and `go test ./...` pass after the contract work alone, before any implementation of that surface starts (R1-1). | High | Open | [build] | no — validation must find each new operation's schemas and at least one vector per new code |
| FR-002 | Workspace choice in the join flow | As an agent, I want a join for a scope whose workspace is not approved and unambiguous to return `choosing_workspace` with three choices (map this clone, operator approves; use the approved clone; cancel), and the step skipped when the mapping is approved and unambiguous. | High | Open | [build] | no — a vector expects the three choices for an unmapped clone |
| FR-003 | Workspace approval | As the operator, I want to approve a workspace mapping bound to one join intent, after which the intent moves to `awaiting_acknowledgement` (or `awaiting_approval` when the role needs approval per conversation). | High | Open | [build] | no — a vector expects the transition after approval and `state_conflict` for another intent |
| FR-003a | Mapping recognised across joins | As the operator, I want an approved mapping recorded by the server and bound to the authenticated base and the project, never to a self-declared machine label, so a later join from the same base and workspace reference skips the step, a different reference or another base does not, a join that omits the reference never counts as approved, and an unmapped intent cannot mint, also after a store upgrade; the frozen team join fixtures gain the workspace reference; the per-intent mint approval stays distinct (R1-10, D15). | High | Open | [build] | no — vectors cover reuse, a different clone, a second base with the same machine label, the omitted reference and an upgraded store |
| FR-004 | Session offer | As the target project's live lead or the operator, I want `session offer` to put one waiting intent in `offered` with accept and decline choices, selected through a roster selection the lead can read that resolves to the displayed intent; accept continues the join, decline returns to `available`; a lead of another project is `forbidden` (R1-11, N2-4). | High | Open | [build] | no — vectors cover offer from the lead's own roster read, accept, decline and a forbidden caller |
| FR-004a | Offer discovery | As a waiting agent, I want `attach` to poll my waiting intent and render an offer's choices with their exact commands (R1-11). | High | Open | [build] | no — a vector accepts from the displayed command |
| FR-005 | Session cancel | As an agent, I want `session cancel` to move any non-terminal intent of my conversation, `offered` included, to `cancelled`, minting nothing and ending no membership. | High | Open | [build] | no — a vector expects `cancelled` and no session |
| FR-006 | Policy republication | As the operator, I want `governance publish` to apply a later revision when the approved digest matches and the expected revision is current, marking every affected acknowledgement `stale` and sending each affected live session one `instruction_changed` system message, in one transaction. | High | Open | [build] | no — the replacement for `gov-publish-second` expects revision 2 and a stale acknowledgement |
| FR-007 | Key reuse kept (XV-27) | As the operator, I want the same retry key with another export to stay `retry_key_reused` after export A committed under it, with the revision and notification count unchanged, and a fresh key to republish; a refused publish leaves its key free (R1-17). | High | Open | [build] | no — the replacement key-reuse vector expects both |
| FR-008 | `acknowledgement_required` | As a session with a stale acknowledgement, I want `message send`, `message reply`, `work begin`, `work finish` and `work assign` refused with the new catalogue code `acknowledgement_required` (refused, exit 2, HTTP 409) and nothing written; the current grants and digest are checked inside the write's transaction and again before a saved receipt is released; reads, `governance inspect` and `governance acknowledge` stay allowed; no display or read operation ever returns this code; the code is in the shared envelope and in the CLI's own code list, so a real CLI write returns it with exit 2 (R1-13, N2-2). | High | Open | [build] | no — a vector per gated write family expects the code; a CLI write vector expects exit 2; a read vector expects `ok` |
| FR-008a | Roster eligibility on assignment | As a lead, I want `work assign` to recheck the assignee's eligibility (current standing included) and return a typed exclusion, even with the wake-readiness override (R1-13). | High | Open | [build] | no — a vector assigns to a stale worker and expects the exclusion |
| FR-009 | Re-acknowledgement of a live session | As a live session, I want to acknowledge the current digest after a republication, bound to my authenticated session and my own scope, making my acknowledgement `current` again without a new join (R1-12). | High | Open | [build] | no — after the acknowledgement the previously refused send succeeds |
| FR-009a | Digest recheck at mint and rejoin | As an agent, I want mint and continuity rejoin to recheck the effective digest, keep my approvals on a mismatch, and present the replacement policy before any acknowledgement (R1-12). | High | Open | [build] | no — a vector republishes between presentation and mint |
| FR-010 | Governance inspect and status | As a session or the operator, I want `governance inspect` to return the effective scoped policy and its digest for the caller's scope, and `governance status` to return the published revision and each session's acknowledgement standing for a project. | High | Open | [build] | no — vectors compare the digest to the published one |
| FR-011 | Programs | As the operator, I want `program configure` to create or change a program (its member projects and directives, with a program digest), and `program status` to read it with each member session's program standing, `none` before a first acknowledgement (R1-15). | Medium | Open | [build] | no — a vector configures and reads a program |
| FR-012 | Program acknowledgements | As a session in a member project, I want to acknowledge a program digest separately from the project acknowledgement, under a key namespace disjoint from the project's; a program change makes it `stale` (R1-15). | Medium | Open | [build] | no — a vector shows `current`, then `stale`, and an independent project standing with a program named `project` |
| FR-013 | Governance exceptions | As the operator, I want named exceptions with a scope and validity carried in the governance export and included in the scoped digest, so an exception change is a policy change, with effective grants and digest computed at authorization time so an expiry takes effect (R1-14). | Medium | Open | [build] | no — a vector shows two bases in one role across an exception's expiry and a re-acknowledgement |
| FR-013a | Export change keeps digests | As an operator with a published slice-1 policy, I want the governance export's version-1 form to stay accepted and an unchanged policy to keep its digest, pinned by an independently computed slice-1 digest, so an existing acknowledgement survives; the stored policy has a defined version-2 representation whose exceptions and digest are verified after strict reopen (R1-6). | High | Open | [build] | no — a vector pins the computed slice-1 digest and the surviving acknowledgement; a reopen test reads the v2 exceptions and digest |
| FR-014 | Authentication lockout | As the operator, I want 5 authentication failures within 15 minutes from one server-observed peer, keyed per peer across connections, to lock that peer for 15 minutes while a second peer stays admitted; locked requests on every authenticated route answer `busy` with `retry_after_seconds` equal to the `Retry-After` header, before the credential is verified, identically for every presented credential; only authentication failures count (lead ruling Q1, R1-7, N2-3). | High | Open | [build] | no — vectors use different invalid bearers across fresh connections then a valid one, compare answers byte for byte, admit a second peer and cover every authenticated route |
| FR-015 | Identity renew | As the holder of an eligible credential, I want `identity renew` to replace its secret hash with a new one I generate, the target derived from authentication, grants, audience and validity rule kept, revocation and hash uniqueness checked atomically before the index swap; the old bearer is then `unauthenticated` (R1-8). | Medium | Open | [build] | no — vectors use the old bearer after renewal and a colliding hash |
| FR-015a | Lost renewal reply | As an agent, I want a dropped `identity renew` reply followed by a CLI restart to be recovered by replaying the renewal with the pending new bearer and the original key and body, verifying the credential id, then promoting the new bearer, for both a base and a session credential (R1-9). | High | Open | [build] | no — a vector per bearer kind drops the reply and restarts the CLI |
| FR-016 | Identity list | As the operator, I want `identity list` to list credentials (kind, subject, validity, revocation) with no secret or hash. | Medium | Open | [build] | no — a vector asserts no hash member |
| FR-017 | Human handoff kept (D6-L-10) | As a lead, I want a question to `role:operator` to return the human handoff even when a verified live session holds a role named `operator`, with approver `operator`, the original `/to/<index>`, zero new deliveries to either recipient, and never `role_vacant` (R1-18). | High | Open | [build] | no — a new vector with an `operator`-named role expects the handoff and no delivery |
| FR-018 | Clarifications from agent-bus#12 | As a test author, I want `surfaces.md` to state items 1 to 5 of agent-bus#12 as written there (item 1 with the narrower reading: a non-join command keeps the stored entry and returns `unauthenticated`), adding a vector where a rule is testable and has none. | Medium | Open | [build] | no — the new rotation-recovery vector expects the kept entry |
| FR-019 | Readiness (agent-bus#12 item 6) | As a caller, I want `surfaces.md` to name `project.roster` as the one readiness authority, `session status` to carry a readiness member for the caller's own session only (peer readiness stays roster-only, behind the `roster` grant), the join intent state documented as intent-only, `acknowledgement_required` limited to writes and gates, and the acknowledge result's `wake_not_observed` warning to name `project.roster` in the catalogue, the shared envelope's warning constant and every frozen literal (R1-2, N2-6). | Medium | Open | [build] | no — a two-session status vector expects only the caller's member; the changed warning text is compared exactly |
| FR-020 | Superseded vectors and changed expectations recorded | As the lead, I want each superseded slice-1 vector (`gov-publish-second`, `gov-publish-key-reuse`, `store-reopen/st-newer-format`) retired and replaced by a new positive vector, and every other changed frozen expectation (the `session.status` results that gain the readiness member, every literal of the reworded `wake_not_observed` warning, fixtures included, and the workspace reference in the frozen team join fixtures) listed by vector id, each with its reason as a contract change in this mission's own `freeze.md` section, with every other assertion of those vectors preserved and proven by a field-level comparison against the pre-slice-2 package (8df45d9f) (R1-2, N2-1). | High | Open | [build] | no — the frozen-id gate fails if a retired id is still present or a new id is missing; the field-level gate fails on any unapproved field change |
| FR-021 | Store format 2 step (ARCH-12) | As the operator, I want a format-2 step on the merged migration seam that carries every slice-1 record to format 2 inside one store transaction, so a store written by the pinned slice-1 binary with a pending delivery and an open obligation, loaded into the stopped test root with its checksum verified, upgrades through `controller migrate` with both found by id after strict reopen (R1-3, N2-5). | High | Open | [build] | no — the upgrade vector checks the same delivery is still pending and the same obligation still open |
| FR-021a | Snapshot restore proof | As the operator, I want a test proving that restoring the pre-migration snapshot file gives back a store that strict-reopens at format 1 with its pending delivery and open obligation (lead ruling). | High | Open | [build] | no — the test reads both by id after the restore |
| FR-021b | Strict reopen controls | As a test author, I want a format-2 control record with one unknown member and otherwise valid fields refused at reopen, and a future-format store refused by both server start and `controller migrate` with source, journal and prior backup unchanged (R1-19). | Medium | Open | [build] | no — each vector compares the refusal and the unchanged files |
| FR-022 | CLI for each new operation | As an agent or operator, I want a CLI command for each new operation, in the one grammar, with the envelope and exit codes of the contract standard. | High | Open | [build] | no — a CLI vector per new command |
| FR-023 | Generated CLI result shapes (N7) | As a maintainer, I want the CLI's result shapes generated from the contract schemas instead of hand-copied, and the CLI re-measured on normally wrapped lines, with the figure sent to the lead before the CLI size gate for the new commands is confirmed. | High | Open | [build] | no — a test fails when a generated shape differs from its schema |
| FR-024 | Membership-owned renewal read (N1) | As a maintainer, I want the transaction-wide "preserve last change" flag set by api replaced with a membership-owned renewal read that keeps `last_change` on its own session write only. | Medium | Open | [build] | no — a test renews and changes another record in one transaction and sees that record's `last_change` advance |
| FR-025 | Done evidence | As the lead, I want the hand-in to report baseline ids (216, 212 in CI), unchanged expectations, measured passes and unexecuted (ci:false) cases separately, with independent evidence for any off-CI pass it claims; the local check uses `--require-zero-gaps` as CI does (R1-16, N2-7). | High | Open | [build] | no — the report lists every unexecuted id |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Component size | Each component's non-test production lines stay at or under its target-design per-component high (api 1,500; storage 2,600; identity 1,700; governance 1,600; membership 3,200; messaging 3,200; contract 1,100) and cli at or under its recalibrated gate (lead ruling Q5, pending N7's honest re-measure), measured by the size gate and recorded per component in the PR; a component that will not fit stops the work and is reported to the lead; contract past 1,100 stops the work. | Maintainability | High | Open |
| NFR-002 | Cross-platform CI | CI passes on Linux, macOS and Windows for every WP merge and for the final PR. | Reliability | High | Open |
| NFR-003 | Suite time | The full test suite stays under 5 minutes on a Linux CI runner; the slice-2 vectors add at most 60 s to the managed vector run. | Performance | Medium | Open |
| NFR-004 | No secret in output | No response, list result, log line, runner report or migration journal carries a bearer, registration secret, retry key or credential hash value. | Security | High | Open |
| NFR-005 | Few dependencies | No new third-party Go module. | Maintainability | High | Open |
| NFR-006 | Migration step speed | The format-2 step migrates a store of 10,000 records in under 30 s on a Linux CI runner. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Contracts change by rule | Every schema, catalogue and vector change follows the contract standard's change rule and is recorded with its reason in this mission's own `freeze.md` section; only the vectors and expectations named in FR-020 change, after the lead approves each. | Business | High | Open |
| C-002 | Migration seam on the base | The format-2 step and every vector or test that drives `controller migrate` or the snapshot build on the merged seam API on this mission's base (`main` 8df45d9f); this mission does not change the seam's `controller.migrate` contract or its two vectors, and adds only its own migrate vectors (lead ruling Q1 (a)). | Business | High | Open |
| C-003 | Existing runner | Slice-2 vectors run through the existing contract-test runner; a new harness action is added only if a vector needs one, as its own work package. | Technical | High | Open |
| C-004 | Public hygiene | No secrets, tokens, token paths, tailnet names or IP addresses; docs and tests use placeholders such as `bus.example.test`; the hygiene check passes before every push. | Regulatory | High | Open |
| C-005 | Out of scope | Slice 3 (cooperative cancel, defer, capacity, remaining stall rules), slice 4 (headless launch, wake MCP tools), slice 5 (extending `controller migrate`, the journal read, the format-3 step, controller snapshot and restore commands, retention, rollback rehearsal, agent-bus#12 item 7), `identity configure` (lead ruling Q2), program conversations (Q3), a verified human operator route, the rehearsal fault hooks of agent-bus#8, and agent-bus#17 notes N2 to N6. | Business | High | Open |
| C-006 | Lean rule | Review blockers only for likely normal-use failures or data, secret or security failures (for this mission a false green, data loss, a credential or revocation regression, or a migration hole counts as likely); other edge cases are notes; at most two review rounds per checkpoint. | Business | High | Open |
| C-007 | Git discipline | Never move the mission branch by hand; integrate `main` once, on the feature branch, after landing; never rebase a lane (on "rebase before review", merge the mission branch into the lane, spec-kitty#7927); no force push; nothing merged to `main` by this mission. | Technical | High | Open |
| C-008 | Shared contract files | Appends (own vectors, index rows, frozen ids, catalogue entries, its own `freeze.md` section "Phase-5 contract changes (slice-2)" and its own README row) are concurrent with slice 5 and need no announcement. In-place edits of existing shared text are owned and announced, small, and all in the contract work package; the mission merging second integrates `main` once on its feature branch after landing and resolves the append conflicts there (lead shared-file rule, 2026-11-29). | Business | High | Open |
| C-009 | Edit boundaries in shared design docs | In `docs/design/state-machines.md` this mission edits only the join-intent machine (the `offered`, `choosing_workspace` and `cancelled` states and edges; slice 5 edits the session and delivery machines); it does not edit `docs/design/contract-standard.md` or `target-design.md`; any CLI size recalibration goes to the lead first (lead, 2026-11-29). | Business | High | Open |

### Key Entities

- **Join intent**: gains states `offered` and `choosing_workspace` (`cancelled` already
  exists), an offer (by, project, role) and a chosen workspace reference.
- **Workspace mapping**: an operator-approved mapping bound to the authenticated base, the
  project and a workspace reference (never a self-declared machine label); distinct from the
  per-intent mint approval.
- **Policy revision**: a project's published revision; republication adds revisions after 1.
- **Acknowledgement**: per session and scope (project, or a namespaced program key),
  `current` or `stale`; a missing program row reads as `none`.
- **Program**: an operator-configured group of projects with directives and a digest.
- **Exception**: a named, scoped rule with a validity, part of the effective scoped policy.
- **Lockout counter**: failures, window start and lockout end per server-observed peer key.
- **Credential**: gains a renewal time; its hash is replaced on renewal.
- **Store format**: format 2, reached through one step on the migration seam.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every new catalogue code and every new operation has at least one vector, and
  offline validation of the package and the repository tests exit 0 after the contract work
  alone. — [build] · no-op passable: no
- **SC-002**: Against the slice-2 binary, 100% of the CI vectors pass; the 3 retired ids are no
  longer in the package; the hand-in reports baseline ids, unchanged expectations, measured
  passes and unexecuted cases as separate counts. — [build] · no-op passable: no
- **SC-003**: A session with a stale acknowledgement has 0 gated writes accepted until it
  acknowledges, and 0 reads refused. — [build] · no-op passable: no
- **SC-004**: A slice-1 store holding a pending delivery and an open obligation upgrades with
  both intact in 1 migration, and the restored snapshot strict-reopens with both in 1 of 1
  test runs. — [build] · no-op passable: no
- **SC-005**: Every component is at or under its gate, measured and recorded in the PR.
  — [ratchet] · no-op passable: yes — a no-op keeps sizes; paired with SC-002, which needs
  the behaviour built
- **SC-006**: CI is green on Linux, macOS and Windows for the final PR. — [ratchet] · no-op
  passable: yes — paired with SC-002
- **SC-007**: 0 locked-subject answers differ by presented credential, and 0 renewals displace
  another credential. — [build] · no-op passable: no

## Assumptions

- **Format change (`store_format_change`, `migration_ownership`).** Slice 2 changes persisted
  records, so it raises the store format to 2. The migration framework, snapshot, journal and
  a minimal offline `controller migrate` are the seam PR, merged into `main` as 8df45d9f;
  slice 2 adds the format-2 step and its own migrate vectors only. Slice 5 uses format 3. `st-newer-format` moves to
  format 3.
- **Migration vectors (`store_migrate_vectors`).** They drive `controller migrate` black-box on
  a fixture store written by the pinned slice-1 binary; the snapshot restore is proven by a
  test, with no restore command (lead ruling, option b).
- **Operator handoff (`operator_handoff_vector`).** `msg-operator-handoff` stays unchanged;
  slice 2 adds the `operator`-named-role vector.
- **agent-bus#12 (`issue12_scope`).** Items 1 to 6, the readiness member included; item 7 is
  slice 5.
- **Offer cancel (`offered_cancel`).** `session cancel` applies to every non-terminal state;
  the state-machine diagram gains the `offered` edge.
- **Package location (`contract_package_location`).** Slice 2 extends
  `docs/design/slice-1-contracts` in place.
- **Lockout values (`lockout_policy`).** 5 failures in 15 minutes, locked 15 minutes (Q1).
- **`identity configure` (`identity_configure_scope`)** is out (Q2); **programs
  (`program_content_scope`)** are minimal (Q3).
- **`instruction_changed`** is already a message kind in the common schema; slice 2 gives it
  its system-message body.
