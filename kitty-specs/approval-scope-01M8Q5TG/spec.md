# Mission Specification: Scoped join approvals and approval re-evaluation

**Mission Branch**: `kitty/mission-approval-scope-01M8Q5TG` (target `fix/approval-scope`, then one PR to `main`)
**Created**: 2026-11-30
**Status**: Draft
**Input**: agent-bus #31 items R2-1 (security) and R1-22 ("S2"). Lead rulings 2026-11-30: 19:36Z (R2-1 (a), R1-22 (a)), 19:44Z (Q2), 21:28Z (assignment), 21:29Z (schema, legacy rule, store format (ii)). Kent may override. Handover and post-plan answer from worker B (findings 1, 2, 3 and 7 are this mission's).

## Intent Summary

A role that needs approval makes a join intent wait for an operator approval. Today the approval record is bound only to the intent:
- **R2-1 (security).** After an approved intent loses its slot race and returns to the menu, a lead can offer it a *different* approval-required project or role, and the old approval still lets it mint. The operator never approved that scope.
- **R1-22.** When a republished policy newly makes the intent's role need approval while the intent waits for acknowledgement, re-presentation does not re-evaluate approval, so the join is stranded or skips approval.

This mission:
- **Scoped approvals.** An intent approval records the project and role it was granted for and authorizes only that scope. A fresh approval for another scope replaces it atomically, leaving one authoritative approval per intent; only a full match (id, intent, approved state, project, role) answers `unchanged` or mints; a mint consumes only the matching approval.
- **Legacy approvals (Kent's Q2 ruling, as applied 2026-11-30 21:52Z).** Approvals written before this release carry no scope. They are accepted by the store but never authorize a fresh mint. At the agent-side first contact (acknowledgement or join read), an intent waiting for acknowledgement on a legacy approval returns to `awaiting_approval` with the operator/wait choices. The operator's re-approval is an approve that names the role: the scope comes from the operator, never inferred from the intent, and it replaces the legacy row directly and atomically.
- **Re-evaluation.** When re-presentation of a changed policy finds that a fresh mint now needs approval and no matching scoped approval exists, the intent moves to `awaiting_approval` with its presented digest cleared and the operator/wait choices. Continuity re-acknowledgement keeps its own transition.

Primary actors: the operator (approver), the lead (offerer), the joining agent. Invariant: no session is ever minted for a project and role the operator did not approve, after this release.

Accepted cost (store format, ruled (ii), no bump): a binary from before this release fails strict reopen once a scoped approval exists in the store; the rollback is restore from snapshot. Slice 5b's 2→3 format step must accept both intent approval forms.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An approval never authorizes another scope (Priority: P1)

**Why this priority**: R2-1, a security property.

**Independent Test**: Vectors: approve X, lose the slot, accept an offer of Y (approval-required) — Y needs a fresh approval; approving Y replaces X.

**Acceptance Scenarios**:

1. **Given** an intent approved for project P and role R that lost its slot race, **When** a lead offers it P with a different approval-required role, **Then** the join waits for a fresh approval and cannot mint on the old one.
2. **Given** the same, **When** the offer differs only in project, **Then** the same holds.
3. **Given** the same, **When** a lead offers the same P and R again after the slot reopens, **Then** the existing approval still applies (no re-approval).
4. **Given** X approved and an offer of Y declined, **When** X is offered again, **Then** X's approval still applies; X is replaced only when Y is actually approved.
5. **Given** an approval for the current scope, **When** the operator approves again, **Then** the answer is `unchanged` only if id, intent, state, project and role all match.

### User Story 2 - Legacy approvals are re-approved, not trusted (Priority: P1)

**Acceptance Scenarios**:

1. **Given** a store from before this release with an unscoped approval and its intent awaiting acknowledgement, **When** the agent acknowledges (or the join is read), **Then** the intent returns to `awaiting_approval`, the presented digest is cleared, and the operator/wait choices are returned; the operator's approve (naming the role) writes a scoped record replacing the legacy one, and the join then completes. An operator approve before any agent contact replaces the legacy row directly.
2. **Given** that store, **When** it is reopened strictly, **Then** both legacy and scoped approval records are accepted, and a half-scoped record is refused.

### User Story 3 - A changed policy re-checks approval (Priority: P2)

**Acceptance Scenarios**:

1. **Given** an intent awaiting acknowledgement for a role that did not need approval, **When** the policy is republished so it does, and the agent reads the join (or acknowledges the old digest), **Then** the intent moves to `awaiting_approval` with the operator/wait choices, not to a re-presented `awaiting_acknowledgement`.
2. **Given** an intent awaiting approval, **When** the policy is republished so the role no longer needs approval, **Then** a join read moves it to `awaiting_acknowledgement` with the new policy (the specified read behaviour).
3. **Given** a gone session's continuity join, **When** the policy changed, **Then** the continuity re-acknowledgement transition is unchanged (approval was already consumed at mint).

### Edge Cases

- Approval-required decision points: automatic workspace resolution, offer acceptance, operator workspace approval — each applies the same scoped decision.
- Fresh retry keys per entry point in tests (join read and acknowledgement are separate entry points).
- A workspace-mapping approval (the other approval kind) is unchanged.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Approvals record their scope | As the operator, I want an intent approval to record the project and role it was granted for, written in scoped form for every new approval. | High | Open | [build] | no — a store assertion expects project and role on the approved row |
| FR-002 | Scope-checked mint and unchanged | As the operator, I want a mint and an `unchanged` answer to require an approval matching id, intent, approved state, project and role; a mint consumes only that approval. | High | Open | [build] | no — the cross-scope offer vectors (role-only, project-only) mint today without approval |
| FR-003 | Atomic replacement | As the operator, I want a fresh approval for a new scope to replace the old approval in one transaction, leaving one approval per intent, and an offered-then-declined scope never to replace it. | High | Open | [build] | no — a vector approves Y after X and asserts exactly one approval row; a declined-Y vector keeps X |
| FR-004 | Same-scope retry keeps the approval | As an agent, I want a same-scope re-offer after a lost slot to use the existing approval. | Medium | Open | [ratchet] | no — paired with FR-002 on the same fixture |
| FR-005 | Legacy approvals accepted but insufficient | As the operator, I want unscoped approvals from earlier releases to pass strict reopen but never authorize a fresh mint; an intent awaiting acknowledgement on one returns to `awaiting_approval` (presented digest cleared, operator/wait choices) at the next acknowledgement, join read or approve; scope is never inferred. | High | Open | [build] | no — a seeded legacy store vector expects `awaiting_approval` and a re-approval |
| FR-006 | Half-scoped records refused | As the bus, I want an intent approval with only one of project and role refused by the store schema and the runtime shape. | High | Open | [build] | no — a store-validation case expects refusal |
| FR-007 | Re-evaluate approval on re-presentation | As an agent, I want a changed policy that newly needs approval for a fresh mint to move my intent to `awaiting_approval` (presented digest cleared, operator/wait choices) at the join read and at the old-digest acknowledgement, and the same scoped decision after workspace resolution, offer acceptance and operator workspace approval; continuity re-acknowledgement unchanged (R1-22). | High | Open | [build] | no — separate join-read and acknowledgement vectors strand today |
| FR-008 | Approval no longer needed | As an agent, I want a join read of an intent awaiting approval, after the policy drops the approval requirement, to move it to `awaiting_acknowledgement` with the current policy. | Medium | Open | [build] | no — a vector expects the move |
| FR-010 | Approve names the role | As the operator, I want the approve request and the displayed approve choice to carry the expected role, and the handler to refuse with `state_conflict` before replacing anything when the intent's role differs, so a delayed command never grants a role I did not review (B1, lead ruling (a)). | High | Open | [build] | no — a stale-command vector (approve X after the intent moved to Y in the same project) mints or replaces today |
| FR-011 | Legacy recovery is observable | As the operator and agent, I want the agent-side first contact with a legacy approval (acknowledgement, or a join read even with an unchanged digest) to commit `awaiting_approval`, clear the presented digest and return the recovery choices; an operator approve naming the current role to replace the legacy row directly and idempotently; and stored role-less choices on upgraded waiting intents to be refreshed wherever choices are returned. | High | Open | [build] | no — each first contact is a separate vector that fails today; a duplicate approve delivery yields one scoped grant |
| FR-009 | Contract records the change | As a reader, I want the store schema, runtime shape, `ApprovalView`, slice-1 surfaces text (approval scope, legacy rule, re-evaluation; the sentence that unconditionally promises `awaiting_acknowledgement` amended), a freeze row naming the format decision and the 5b note, and the amended frozen vector steps (`join-approval-kept-on-slot-failure` steps 8 and 9) with narrow frozen-field exceptions. | High | Open | [build] | no — validate, frozen-field and freeze gates fail until done |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gates | contract at or under 1,150 (lead recalibration 2026-11-30, row carried in this mission); membership, governance and storage within their gates; sizes estimated after the plan review and measured per WP; overages reported, never squeezed. | Maintainability | High | Open |
| NFR-002 | Gates green | `go test ./...`, vet on linux, darwin and windows, hygiene, contract validate, both managed vectorgates with zero gaps (new ids pinned first); the PR's 3-OS CI green. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No store format bump | Store format stays 2 (ruling (ii)); record schema_version stays 1. The freeze row and upgrade note state that a pre-S2 binary fails strict reopen once a scoped approval exists (rollback: restore from snapshot), and that slice 5b's 2→3 step must accept both intent forms. | Technical | High | Open |
| C-002 | Never infer scope | No code path derives an approval's scope from the intent. | Security | High | Open |
| C-003 | Based on S1 | The mission builds on S1's membership code (S1's published-lead check on offers, acceptance of an already-issued offer, continuity based on recorded and current digests are preserved): the target branch merges main after #55 before tasks. | Process | High | Open |
| C-004 | Scope | R2-1 and R1-22 only; S3 (R1-23) and the other #31 items are separate. | Process | High | Open |
| C-005 | Public-repo hygiene and agent safety | Placeholders only; Codex in a workspace-write sandbox limited to the git dirs, running no Spec Kitty command. | Security | High | Open |

### Key Entities

- **Intent approval**: kind `intent`, bound to an intent; legacy form (no project, no role) or scoped form (both); states approved or consumed.
- **Workspace-mapping approval**: unchanged.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: No join mints a session for a project and role the operator did not approve, across every offer and re-offer sequence tested — [build] · no-op passable: no
- **SC-002**: An upgraded store with legacy approvals completes every waiting join after one operator re-approval, with zero strict-reopen failures — [build] · no-op passable: no
- **SC-003**: A policy change that newly requires approval never strands a join — [build] · no-op passable: no

## Assumptions

- No Go store is in production yet (cutover pending), so the downgrade cost of ruling (ii) touches test and rehearsal roots only.
- S1 (#55) merges before this mission's tasks; its membership changes are the base.
