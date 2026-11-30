# Mission Specification: R2-4: a live deny always wins over an allow

**Mission Branch**: `kitty/mission-r2-4-deny-precedence-01M8PP6H` (lands on `fix/r2-4-deny-precedence`, then one PR to `main`)
**Created**: 2026-11-30
**Status**: Draft
**Input**: The lead's request of 2026-11-30 16:55Z, relaying Kent's priority: R2-4 (agent-bus issue 31) is P1. Fix it so a deny always wins over an allow regardless of order, with vectors for both orders and the base-scoped-after-restore case. One PR, full CI green.

## Intent Summary (confirmed)

Brief-intake mode: the lead's request is the brief, and the lead approved this summary on the bus at 16:56Z. The operator is not asked in session, by standing rule.

- **Primary actor:** the bus operator, who publishes a project's governance policy with named exceptions (project-, role- or base-scoped allows and denies, each with a `valid_until`).
- **Trigger:** a published policy holds a live deny and a live allow of the same grant that both apply to one session. The session's role and authenticated base decide which exceptions apply.
- **Outcome:** the grant is absent from that session's effective grants. A write that needs the grant (for example `send`) is refused with `forbidden` until the deny expires, whatever order the two exceptions have in the export.
- **Invariant:** a live deny that applies to a session removes its grant. No allow can restore that grant while the deny is live.
- **Boundary:** the restore rule (freeze D20/D25) is unchanged. After a restore, a base-scoped allow stays inert until republication, and a base-scoped deny stays in force until expiry.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A deny listed before an allow still denies (Priority: P1)

The operator publishes a policy whose export lists a base-scoped deny of `send` for base B, followed by a project-scoped allow of `send`. A worker on base B must not be able to send while the deny is live.

**Why this priority**: this is the defect. Today the later allow adds `send` back, so the denied base can send. It is a security regression of an explicit operator restriction.

**Independent Test**: publish the two-exception policy in deny-then-allow order, then attempt a send from a session on base B.

**Acceptance Scenarios**:

1. **Given** a live base-scoped deny of `send` for B followed by a live project allow of `send`, **When** a session on B sends, **Then** the bus refuses it with `forbidden`.
2. **Given** the same policy, **When** a session on another base sends, **Then** the send succeeds, because the allow applies and the deny does not.

---

### User Story 2 - The same policy in the other order behaves identically (Priority: P1)

The same two exceptions are listed allow-then-deny. The outcome is the same as Story 1.

**Why this priority**: the outcome must not depend on order. Pinning both orders is what makes the fix non-vacuous.

**Independent Test**: publish the allow-then-deny order and attempt the same send.

**Acceptance Scenarios**:

1. **Given** a live project allow of `send` followed by a live base-scoped deny of `send` for B, **When** a session on B sends, **Then** it is refused with `forbidden`.
2. **Given** both orders, **When** the effective policy for a B session is computed, **Then** the effective grants are equal.

---

### User Story 3 - After restore, the deny still wins over a project allow (Priority: P1)

The operator restores a snapshot. The policy holds a base-scoped deny of `send` for B and a project allow of `send`. The base-scoped deny stays in force (D20), and the project allow must not override it.

**Why this priority**: restore is when base IDs may be reused, and the case the issue names.

**Independent Test**: publish the policy, restore, then attempt a send from a session on base B while the deny is live and at its expiry. Republication is already covered by the existing D20 proof.

**Acceptance Scenarios**:

1. **Given** a live base-scoped deny of `send` for B and a live project allow of `send`, both published before a restore, **When** a session on B sends after the restore, **Then** it is refused with `forbidden`.
2. **Given** the same state, **When** the deny reaches its `valid_until`, **Then** the session is stale (`acknowledgement_required`), and after it acknowledges the changed digest its sends follow the project allow (`ok`).

### Edge Cases

- A deny and an allow of the same grant at the same scope (both project, both role, or both for one base): the deny wins.
- A deny of a grant the role does not hold, plus an allow of it: the grant stays absent.
- An expired deny no longer counts. The allow then applies, and the effective digest changes at expiry without a publish (existing rule).
- A base-scoped allow made inert by restore does not count as an allow. A deny is never inert while live.
- Several denies and allows of different grants: each grant is decided on its own.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Deny precedence | As an operator, I want any live deny that applies to a session to remove its grant even when a live allow of the same grant applies too, so that my restrictions hold. | High | Open | [build] | no — the deny-then-allow order sends today; the fix must turn it into `forbidden` |
| FR-002 | Order independence | As an operator, I want the effective grant set (membership) to be the same for any order of the same set of live exceptions, so that the export's list order carries no authority. For any one conflict-free export, the effective grants keep today's exact order and digest. (Narrowed 2026-11-30 at plan, research R-3 and the post-plan review: the digest covers the export's exception list, so two exports that differ only in order are different policies; grant order may differ across permutations.) | High | Open | [build] | no — today the two orders give different grants |
| FR-003 | Write-path proof for both orders | As an operator, I want contract vectors that attempt a real send under deny-then-allow and allow-then-deny, so that the fix is proved through a write, not only through the effective-grant computation. | High | Open | [build] | no — paired positive control: the same fixture's send from an unaffected base succeeds |
| FR-004 | Restore case | As an operator, I want a base-scoped deny plus a project allow of the same grant to keep the base's send refused after a restore, so that a reused base ID cannot send while denied. | High | Open | [build] | no — the deny-then-allow order sends after restore today |
| FR-005 | D20 unchanged | As an operator, I want a base-scoped allow to stay inert after restore until republication, and a base-scoped deny to stay in force until expiry, exactly as before. | High | Open | [ratchet] | yes — existing restore tests and the gov-exception-expiry vector pin it; they must stay green |
| FR-006 | Contract text | As a reader of the contract, I want the governance surface to state that a live deny wins over any allow of the same grant, whatever the order, so that the rule is in the contract and the freeze record. | Medium | Open | [build] | no — the sentence is absent today |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size | Production lines grow only in governance, by at most 15 lines. api (1,644/1,650) and cli are unchanged. | Maintainability | High | Open |
| NFR-002 | No regression | Every existing slice-1 and slice-5 vector still passes with `--require-zero-gaps`, and `go test ./...` passes. | Reliability | High | Open |
| NFR-003 | 3-OS CI | The PR's CI is green on Linux, macOS and Windows. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Disjoint from worker A | Don't touch the lockout or workspace code (worker A's issues 32 and 29). If a freeze row or contract-tests entry collides at merge, whoever merges second rebases and renumbers its own row. | Technical | High | Open |
| C-002 | Public repo | No secrets, tokens, token paths, tailnet names or IPs in any committed file. | Regulatory | High | Open |
| C-003 | Precedence, not rejection | Fix it by deny precedence at evaluation. Don't reject conflicting exceptions at plan or publish (lead ruling, 16:56Z). | Technical | High | Open |

### Key Entities

- **Exception**: a named, scoped (project, role, or authenticated base) allow or deny of one grant, with a `valid_until`. It is stored only in the published policy.
- **Effective grants**: a role's grants after the live exceptions that apply to a session's role and base are applied.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In 2 of 2 export orders, a send from the denied base is refused with `forbidden` while the deny is live — [build] · no-op passable: no
- **SC-002**: After a restore, a send from the denied base is refused in 1 of 1 cases while a project allow of the same grant is live — [build] · no-op passable: no
- **SC-003**: 0 previously passing vectors or tests fail — [ratchet] · no-op passable: yes

## Assumptions

- Precedence is decided per grant. Exceptions of different grants don't interact.
- The fix doesn't need a new format or store migration, because exceptions already live in the published policy.
