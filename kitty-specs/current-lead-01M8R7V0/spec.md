# Mission Specification: One current-lead predicate for every lead-only path

**Mission Branch**: `kitty/mission-current-lead-01M8R7V0` (target `fix/current-lead`, then one PR to `main`)
**Created**: 2026-12-01
**Status**: Draft
**Input**: agent-bus #50. Lead ruling 2026-12-01 07:24Z: option (A), alert recovery (a), a full mission. Kent may override. The branch is created from main 5cde97b, and main is merged in after #72 lands (shared surfaces.md and freeze.md) before tasks.

## Intent Summary

A session is the project's **current lead** only when all of these hold:
- it is live and unexpired;
- its stored role is `lead`;
- its project matches;
- the `lead` role is **published in the current policy**.

One membership predicate implements this, and every lead-only path uses it:
- `session.offer`: the R2-5 check moves onto the predicate, leaving no second copy.
- `work.read?view=requested`, the current-lead branch.
- `LiveLeadAt`, which routes manager alerts.
- `work.assign`'s lead check.
- `work.cancel`'s current-lead branch.
- `message.reconcile`'s lead branch.
- `message.plan` with intent `assign_work`.
- the redelivery trigger on lead arrival, if it reads the stored role.

A session whose `lead` role was removed by republication therefore loses lead access and alert routing. Held alerts follow the existing triggers: they deliver on the next lead mint or continuity rejoin. That is documented, not changed (ruling (a)).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A removed lead loses lead-only access (Priority: P1)

1. **Given** a live lead, **When** the operator republishes the policy without a `lead` role, **Then**:
   - `work.read?view=requested` no longer shows the departed requesters' obligations to that session;
   - lead-only writes are refused with `forbidden` and capability `lead`, or by the grant check where one applies;
   - `session.offer` stays refused, as R2-5 already requires.
2. **Given** the same policy republished with `lead` restored, **Then** the session is the current lead again, with no rejoin.

### User Story 2 - Alerts never route to a removed lead (Priority: P1)

1. **Given** a live session in a removed `lead` role, **When** the manager raises an alert, **Then** it is held undelivered under the existing "no live lead" rule.
2. **Given** a new lead mint, or a continuity rejoin with `lead` published, **Then** the held alerts deliver.

### Edge Cases

- `lead` is removed and restored between two alert raises.
- Several live sessions are stored as `lead`. The predicate applies to each, and selection keeps today's order.
- Grant-gated sites (work.assign, work.cancel, reconcile): the plan review proves from the code whether a removed role carries no grants. Where it does, a Go test is enough.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | One predicate | As the bus, I want a single membership "is current lead" predicate (live, unexpired, stored role lead, project, `lead` published) that every lead-only path uses; `offer.go`'s R2-5 check moves onto it, with no second copy. | High | Open | [build] | no: a test fails if any site bypasses it (a grep-level gate or a table test per site) |
| FR-002 | Requested view | As the bus, I want `work.read?view=requested` to give a removed lead only its own requests. | High | Open | [build] | no: a vector with a removed lead and a departed requester |
| FR-003 | Alert routing | As the bus, I want `LiveLeadAt` to select only a current lead, so alerts are held rather than routed to a removed lead. | High | Open | [build] | no: a vector or Go test raising an alert after the lead is removed |
| FR-004 | Other lead-only sites | As the bus, I want work.assign, work.cancel (current-lead branch), reconcile and plan assign_work to use the predicate, or to be proven refused by grants. | High | Open | [build] | no: a Go test per site, or a vector for an ungated site |
| FR-005 | Restore | As the operator, I want the restored `lead` role to make the live session current lead again without rejoining. | Medium | Open | [build] | no: the same fixture, republished with lead |
| FR-006 | Documented recovery | As the operator, I want surfaces to state that held alerts deliver on the next lead mint or continuity rejoin. Republication alone does not deliver them. | Medium | Open | [build] | no: the text exists |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gates | Estimated after the plan review, reported, never squeezed. | Maintainability | High | Open |
| NFR-002 | Gates green | `go test ./...`, vet on 3 OS, hygiene, validate, both vectorgates with the format-2 `--secondary-bin`, the freeze pins regenerated for the new row, and PR CI on 3 OS. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | One implementation | There is no second lead check anywhere. Membership owns the predicate. | Architecture | High | Open |
| C-002 | Contract recorded | Surfaces text and a freeze row (the next free one at integration), with the pins regenerated. | Process | High | Open |
| C-003 | Agent safety | Codex runs sandboxed to the git dirs and runs no Spec Kitty commands. | Security | High | Open |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After its role is removed, a former lead gets no lead-only answer on any path and no alert. [build] No-op passable: no.
- **SC-002**: Restoring the role restores lead access with no rejoin. [build] No-op passable: no.
