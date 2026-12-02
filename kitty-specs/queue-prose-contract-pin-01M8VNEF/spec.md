# Mission Specification: Reviewed queue prose contract pin

**Mission Branch**: `kitty/mission-queue-prose-contract-pin-01M8VNEF`  
**Created**: 2026-12-02  
**Status**: Ready for planning  
**Input**: Finish the approved queue pilot, correct the confirmed shared prose-contract inconsistency, and retain the conditional agent-bus-only activation gate.

## Confirmed Intent and Assumptions

The operator has authorized a full follow-up mission, minimal discovery, and publication with automation disabled before live canaries. The orchestrator supplies the final independently reviewed shared source revision; this mission must wait for that handoff before implementation. Two existing revision references move together from `8d9f00ef865ccd1f6999f29ed603415520450412` to that final revision. The new revision is intentionally not guessed or replaced with a temporary value. The user subsequently resumed work and requested automatic intake and daily catch-up in agent-bus, kg-automation and rrule-go, with grouping kept manual and existing labels preserved. This public mission owns only agent-bus.

The already approved timing exception permits local review before a positive hosted run because collection requires the actual default branch. It does not waive hosted testing or authorize activation before passing live canaries. Rollout beyond those three named repositories remains on hold.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Consume the reviewed correction (Priority: P1)

As the queue operator, I want agent-bus to use the reviewed prose-contract correction so neutral grouping proposals can reach the existing writer guard consistently.

**Why this priority**: The confirmed mismatch currently blocks the grouping pilot.

**Independent Test**: Compare both public revision references to the final orchestrator-provided source and verify that the public caller preserves its existing interface.

**Acceptance Scenarios**:

1. **Given** the final reviewed shared revision, **When** the public integration is prepared, **Then** both existing revision references identify that exact revision and neither retains the old revision.
2. **Given** the amended workflow, **When** a scheduled run occurs, **Then** it performs daily catch-up; grouping is selectable only on manual dispatch and no weekly grouping cron remains.
3. **Given** no final reviewed revision, **When** planning completes, **Then** implementation remains unstarted and no temporary source pin is written.
4. **Given** the integration is published, **When** the operator runs grouping canaries, **Then** automatic execution remains disabled until the operator verifies the live results.

### Edge Cases

- An inferred branch tip, unreviewed source, mismatched caller and guide revisions, or nonexistent source file blocks handoff.
- A failed live canary leaves automation disabled; this mission does not change provider trust or enable the repository variable.
- Existing unrelated main-branch work and historical mission records retain their original contents.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Reviewed revision integration | As the operator, I want the caller and operations-guide reference to move together to the final independently reviewed shared revision so the queue consumes the correction. | High | Open | [build] | no |
| FR-002 | Preserve bounded operation | As the operator, I want the existing queue policy, routing, permissions and disabled activation gate preserved while the new revision is tested; only the explicitly authorized weekly grouping automation is removed. | High | Open | [ratchet] | yes; paired with FR-001 on the same before-and-after files |
| FR-003 | Manual grouping only | As the operator, I want grouping available only by manual dispatch while automatic issue intake and daily catch-up remain available, so grouping is deliberate and existing labels stay preserved. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Narrow production diff | Only the two existing production files change: the matching source reference values, removal of the weekly automatic grouping route, and corresponding operating guidance. No label, policy, rubric, dependency or permission changes are introduced. | Maintainability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Source authority | Implementation waits for the orchestrator's final consolidated independently reviewed shared SHA. | Governance | High | Open |
| C-002 | Deployment boundary | The orchestrator owns remote publication, provider trust, hosted tests and conditional agent-bus-only activation; rollout beyond the three named repositories remains on hold. | Operational | High | Open |
| C-003 | Honest validation | Existing hosted evidence cannot be represented as a successful run of the new revision; local review follows the previously approved timing exception. | Verification | High | Open |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Both current public source references identify the final reviewed correction, with zero unrelated production changes and manual-only grouping. — [build] · no-op passable: no
- **SC-002**: No automatic queue work is authorized by this update before new live canary results pass. — [ratchet] · no-op passable: yes; paired with SC-001 on the same integration
