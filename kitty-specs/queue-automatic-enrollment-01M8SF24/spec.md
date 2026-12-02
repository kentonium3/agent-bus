# Mission Specification: Bounded issue queue automation

**Mission Branch**: `codex/agent-bus-queue-automatic`  
**Created**: 2026-12-01  
**Status**: Confirmed scope  
**Input**: Fix classification consistency, test duplicate linking and grouping, then enable automatic runs on agent-bus. Keep wider rollout on hold.

## Intent Summary

The operator wants the two administrative agents to maintain the agent-bus queue
after controlled live verification. Intake handles new, substantively edited and
reopened issues; bounded daily catch-up and weekly symptom grouping cover existing
reports. Manual preview remains available. Automatic execution stays off until
hosted classification, duplicate-link and grouping checks pass. Wider enrollment
is excluded. The user authorized the full arc without repeated discovery or phase
confirmations; the Decision Moment records this explicit boundary.

Research seeks evidence before choosing a remedy. Debt is concrete maintenance
preserving behavior. A known contract violation remains a Bug even when diagnosis
is incomplete. Work type, priority and component are separate. Symptom grouping
records related reports without asserting a common root cause.

## User Scenarios & Testing

### User Story 1 — Gated automatic execution (Priority: P1)

The operator deploys the caller and performs manual checks while automatic work
is off. After live verification, one enrollment switch enables only this repo.

**Independent Test**: actual caller routing for the same issue event with the
switch absent, false and true; only the true counterpart may execute.

**Acceptance Scenarios**:

1. **Given** enrollment absent or false, **when** intake or a schedule fires,
   **then** no administration job executes while manual preview remains available.
2. **Given** enrollment true, **when** a new, edited or reopened issue arrives,
   **then** only that issue is selected for administrative work.
3. **Given** enrollment true, **when** the daily or weekly schedule fires,
   **then** bounded catch-up or explicit grouping runs respectively.

### User Story 2 — Guard reviewed manual actions (Priority: P1)

The operator selects bounded existing reports for preview and optionally binds
apply to its reviewed action digest. A changed action set is refused before any
receipt or issue write. An unbound preview remains advisory because inference is
fresh. Automatic routes omit explicit selectors and the manual guard.

**Independent Test**: manual selectors and guard reach the shared runtime
unchanged; automatic routes provide neither field.

### User Story 3 — Preserve policy boundaries (Priority: P1)

The classifier receives the six documented type meanings. Grouping can inspect
three reports while catch-up handles at most two targets without budget expansion.
Human priorities, holds, unrelated labels and existing parent ownership remain
protected by the shared runtime.

**Independent Test**: production policy has exact type-definition keys and limits;
the caller preserves least privilege and disables priority takeover.

### Edge Cases

- Non-title/body issue edits produce no intake work.
- Bot metadata/comments cannot create an intake loop.
- Waiting runs queue without canceling earlier work.
- Invalid selectors or digests fail closed before issue writes.
- Failed canaries leave enrollment false; existing CI remains available.

## Requirements

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Taxonomy and bounded batches | Supply six documented type meanings, three-member grouping and two-target catch-up within existing inference budgets. | High | Open | build | no |
| FR-002 | Manual selection and action guard | Preserve manual preview default and forward bounded issue selections and optional reviewed-action digest, with takeover disabled. | High | Open | build | no |
| FR-003 | Gated automatic routes | Route intake, daily catch-up and weekly grouping only when explicit enrollment is true; queue work without canceling waiting runs and retain manual access while disabled. | High | Open | build | no |
| FR-004 | Honest operating guidance | Document activation after hosted gates, current limits, digest semantics, cadence, cost, pause steps and wider rollout hold; separate local and hosted evidence. | High | Open | build | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Bounded inference | At most four calls and 150000 aggregate input characters per run, two event/catch-up targets and three grouping targets. | Cost | High | Open |
| NFR-002 | Least privilege | Only contents read, issues write and ID-token write for administration; empty top-level permissions and takeover false. | Security | High | Open |
| NFR-003 | Disabled execution | Every automatic route with absent/false enrollment executes zero administration jobs; the same enabled fixture works. | Safety | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Single enrollment | Only agent-bus; no private harness reactivation or wider rollout. | Scope | High | Open |
| C-002 | Runtime authority | Shared runtime owns collection, classification, validation, action digests and writes; this repository supplies policy and caller. | Architecture | High | Open |
| C-003 | Hosted activation gates | Parent-owned live classification, duplicate/group checks and readback pass before activation; offline checks are not hosted evidence. | Delivery | High | Open |
| C-004 | Immutable source | Pin caller and guide to the same reviewed full commit; preserve unrelated work and existing CI. | Delivery | High | Open |

### Key Entities

- **Enrollment switch**: explicit repository authority for automatic execution.
- **Type definition**: trusted meaning for each configured native type.
- **Selected issue set**: bounded explicit manual targets.
- **Action digest**: fingerprint of reviewed actions for optional guarded apply.
- **Hosted verification gate**: live evidence required before activation.

## Success Criteria

- **SC-001**: Enabled/disabled counterparts prove every automatic route respects enrollment while manual preview works in both states. — build · no-op passable: no
- **SC-002**: Production caller and policy pass selector, action-guard, taxonomy, budget and privilege checks without new production dependencies. — build · no-op passable: no
- **SC-003**: The guide identifies cadence, pause procedure and completed versus pending verification. — build · no-op passable: no

## Assumptions and Delivery Boundary

The parent owns remote PRs, CI, publication, federation pin confirmation, disposable
clearly marked duplicate fixtures, real symptom-group canaries and final enrollment
activation. This local mission returns reviewed code with enrollment still off.
The manual digest guard does not waive freshness or human-override checks.

The coordinated shared fields are `type_definitions`, `issues`,
`expected_actions_digest` and output `actions_digest`. No labels, types,
credentials, permissions or runtime rules are invented here. Synchronize triage
guidance and applicable architecture/data docs. This caller does not change the Go
product architecture, schema catalogue, INDEX or release roadmap.
