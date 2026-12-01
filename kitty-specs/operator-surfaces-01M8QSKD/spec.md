# Mission Specification: Operator roster selections and per-base governance inspect

**Mission Branch**: `kitty/mission-operator-surfaces-01M8QSKD` (target `fix/operator-surfaces`, then one PR to `main`)
**Created**: 2026-12-01
**Status**: Draft
**Input**: agent-bus #30 items R1-13 and J-12. Lead ruling 2026-12-01 03:15Z (A/A). Kent may override. Integrates main after #67 and #66 settle (before tasks).

## Intent Summary

- **R1-13.** An operator cannot obtain the selection handle that `session.offer` needs, because `project.roster` accepts only session bearers; an operator-driven offer therefore needs a live lead. Selection handles are project-scoped (not caller-bound), so `project.roster` will accept the operator bearer with a required `project` query parameter. A session passing `project` is refused. The route becomes a shared-class route for authentication lockout; agent failures on it can never lock operator-only routes. A selection handle authorizes nothing by itself: `session.offer` still requires the published lead role or the operator.
- **J-12.** The operator form of `governance.inspect` cannot show a particular base's effective policy. It accepts an optional `base` query parameter (a base credential id); with it, inspect evaluates the effective scoped policy for that base, exceptions included; an unknown base answers `not_found`; a session cannot pass `base`; without it, behaviour is unchanged.

Primary actor: the operator. Invariant: both surfaces are read-only and widen no authority.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The operator offers without a live lead (Priority: P1)

1. **Given** a project with a waiting agent and no live lead, **When** the operator reads `project.roster` with `project`, **Then** it gets the waiting selections, and an operator `session.offer` with a selection succeeds.
2. **Given** a session, **When** it reads `project.roster` passing `project`, **Then** it is refused; without `project` it reads its own project as today.
3. **Given** the operator, **When** it reads `project.roster` without `project`, **Then** it is refused.
4. **Given** agent bearer failures on `project.roster` from one peer, **When** the operator presents its valid bearer on an operator-only route from that peer, **Then** it is admitted (shared class never locks operator-only routes).

### User Story 2 - The operator inspects one base's effective policy (Priority: P2)

1. **Given** a base with a live exception, **When** the operator inspects with `base`, **Then** the effective policy for that base includes the exception and its digest matches that base's effective digest.
2. **Given** an unknown base, **Then** `not_found`. **Given** a session passing `base`, **Then** refused. **Given** no `base`, **Then** today's operator answer.

### Edge Cases

- A selection handle read by the operator cannot be used by a non-lead session to offer.
- Lockout table: `project.roster` moves from the agent class to the shared class.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Operator roster read | As the operator, I want `project.roster` with a required `project` to return that project's waiting selections. | High | Open | [build] | no — an operator vector is refused today |
| FR-002 | Session roster unchanged and guarded | As the bus, I want a session passing `project` refused and a session without it unchanged; the operator without `project` refused. | High | Open | [ratchet] | no — paired negatives on the same fixture |
| FR-003 | Operator offer end to end | As the operator, I want the offer vector to run both steps (roster, offer) as the operator with no live lead. | High | Open | [build] | no — fails today at the roster step |
| FR-004 | Shared-class lockout | As the operator, I want agent failures on `project.roster` never to lock operator-only routes; the lockout table records the class change. | High | Open | [build] | no — a vector locks the shared class via roster and admits the operator on an operator-only route |
| FR-005 | Handles authorize nothing | As the bus, I want surfaces to state that a selection handle authorizes nothing by itself; a non-lead session offering with an operator-read handle is refused. | High | Open | [ratchet] | no — negative vector |
| FR-006 | Per-base inspect | As the operator, I want `governance.inspect` with an optional `base` to return that base's effective scoped policy (exceptions included) and digest; unknown base `not_found`; session passing `base` refused; no `base` unchanged. | Medium | Open | [build] | no — a vector with a live base exception differs from the base-less answer |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gates | Estimated after the plan review; reported, never squeezed. | Maintainability | High | Open |
| NFR-002 | Gates green | `go test ./...`, vet 3 OS, hygiene, validate, both managed vectorgates (with the pinned format-2 `--secondary-bin`), PR 3-OS CI. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Read-only | No new state, no authority widened. | Security | High | Open |
| C-002 | Contract recorded | Request schemas, surfaces text, the lockout table, a freeze row, vectors. | Process | High | Open |
| C-003 | Agent safety | Codex sandboxed to the git dirs; no Spec Kitty commands by Codex. | Security | High | Open |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The operator completes an offer with no live lead in one roster read and one offer — [build] · no-op passable: no
- **SC-002**: The operator sees a base's effective policy including its exceptions in one read — [build] · no-op passable: no
