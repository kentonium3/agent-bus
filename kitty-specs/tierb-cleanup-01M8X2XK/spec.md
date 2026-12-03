# Mission Specification: Tier-B cleanup

**Mission Branch**: `kitty/mission-tierb-cleanup-01M8X2XK`, landing on `feat/tierb-cleanup` from `main` at `5c62891e`  
**Created**: 2026-12-03 UTC  
**Status**: Draft  
**Input**: `s7/mission-input.md`, the binding lead ruling of 2026-12-03 04:34Z. `s7/s92-scope.md` records the verified file and line scope.

## Intent Summary (confirmed)

When maintainers address the Tier-B duplication and dead code tracked in kentonium3/agent-bus#92, they need fewer production lines and fewer copies of the same rule to maintain. Operators, callers and contract consumers must see exactly the same behaviour, including failure and recovery outcomes.

### Discovery answers

| Slot key | Answered by mission input |
|---|---|
| `specify.scope.boundary` | The five KEEP areas are record shapes and manager transaction state, storage scans, domain decisions, install and endpoint, and contract tooling. Install includes the release-ID and refusal overlap with kentonium3/agent-bus#81. The DROP list is binding. |
| `specify.quality.behaviour` | Run each WP’s full characterization suite against unchanged baseline production code before any production edit. Preserve existing test assertions, contract artefacts and vector results. Report the net production-line delta by component and any item dropped because its risk outweighed its benefit. |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Maintain shared rules without regressions (Priority: P1)

A maintainer can consolidate each retained rule and show that ordinary and exceptional cases still have the same outcomes.

**Why this priority** — Operators depend on stable data, dispatch and recovery behaviour across releases.

**Independent Test** — For each retained group, run its characterization tests against the baseline and the consolidated paths, then compare the existing test and vector results.

**Acceptance Scenarios**

1. **Given** a retained rule and fixtures for its affected paths, **When** the maintainer verifies the cleanup, **Then** the duplicate or dead production or tooling code is reduced, the new characterization tests pass before and after, and existing assertions and vector results are preserved.
2. **Given** a scan that finds eligible records and later encounters an error, **When** the scan fails, **Then** zero records are deleted. **Given** the equivalent complete scan, **When** it succeeds, **Then** the eligible records are deleted as before.

### User Story 2 - Review the cleanup's value (Priority: P2)

A reviewer can account for each scoped group and see the net production-line savings.

**Why this priority** — The cleanup should reduce maintenance cost without taking on disproportionate risk.

**Independent Test** — Compare the baseline and delivered production-line counts using the same counting method for every affected component. Match the retained and dropped groups to the delivery report.

**Acceptance Scenarios**

1. **Given** the scoped baseline and delivered changes, **When** the reviewer reads the report, **Then** it shows the measured delta for each affected component and a strictly negative total production delta.
2. **Given** a group whose risk outweighs its benefit, **When** the reviewer checks the report and delivered scope, **Then** the group is absent from the cleanup and the report names it and explains why it was dropped.

### Edge Cases

- `Scan` matches exact leading key parts, including when adjacent string keys share the same initial characters.
- `ScanTo` reads from the beginning through its inclusive leading-part upper bound, including every row with equal leading parts.
- Manager publication, commit and rollback retain their distinct effects. Install rollback retains journal closure and public refusal data.
- Contract checks cover escaped pointers, array indices, cycles, missing parents and empty parents.

## Requirements *(mandatory)*

### Functional Requirements

Acceptance for each retained row requires actual consolidation or removal of the cited dead defaults, with characterization tests pinning each listed behaviour on the affected paths before and after the change. “Existing tests unchanged” means that every existing assertion is preserved at its original strength and all existing tests and vectors retain their baseline results. Adding new cases or subtests to existing test files is allowed. Tests alone cannot satisfy a row.

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Record metadata envelopes (#92 item 9) | As a maintainer, I want the seven metadata envelopes consolidated across storage, identity, governance, membership, messaging, manager and status so their shared shape is maintained consistently. Pin shape parity, the governance ID override and the v1 migration envelope. | High | Open | [ratchet] | no |
| FR-002 | Manager transaction queue (#92 item 20) | As a maintainer, I want pending manager alerts scoped to their transaction and the global queue retired so alert ownership follows transaction boundaries. Pin explicit publication, commit and rollback. | High | Open | [ratchet] | no |
| FR-003 | Collect-then-delete scans (#92 item 10) | As a maintainer, I want the four duplicated deletion scans in identity lockout, membership reset, governance reset and messaging stall consolidated so all four preserve the same failure protection. Pin zero deletes after a late scan error and normal deletion after a complete scan. | High | Open | [ratchet] | no |
| FR-004 | Scan bounds (#92 item 19) | As a maintainer, I want storage scan bounds to follow the canonical key layout so duplicated key and suffix assumptions cannot drift. Pin prefix boundaries and the inclusive upper bound. | High | Open | [ratchet] | no |
| FR-005 | Membership lease calculation (#92 item 17) | As a maintainer, I want lease calculation consolidated across presence, renewal, wake and restart-floor cases so rounding and minimums stay consistent. Pin millisecond rounding, the restart minimum and read-renewal metadata. | High | Open | [ratchet] | no |
| FR-006 | Messaging retry evidence (#92 item 18) | As a maintainer, I want retry evidence consolidated across reconciliation and work handling so both use consistent evidence. Pin effect keys and references with table-driven cases, and preserve the distinct holder and finish checks. | High | Open | [ratchet] | no |
| FR-007 | Dead install dispatch defaults (#92 item 11) | As a maintainer, I want unreachable install, apply and rollback dispatch defaults removed so only active dispatch rules need maintenance. Exercise existing dispatch and preserve remove approval and the remove/repair test seam. | High | Open | [ratchet] | no |
| FR-008 | Release-ID generation (#92 item 21, kentonium3/agent-bus#81 overlap) | As a maintainer, I want release-ID generation consolidated across release, apply and install-record handling so the same input retains the same identifier throughout. Preserve the runner's independent expectation and check that current prune-ID validation still agrees. | High | Open | [ratchet] | no |
| FR-009 | Store-written refusal (#92 item 22, kentonium3/agent-bus#81 overlap) | As a maintainer, I want the duplicated `store_written` refusal consolidated so rollback outcomes are reported consistently. Pin journal closure and the public refusal data. | High | Open | [ratchet] | no |
| FR-010 | Endpoint validation (#92 item 13) | As a maintainer, I want the three `endpoint.json` readers to share their wire fields and validation so endpoint acceptance stays consistent. Pin each reader's path conversion and refusals. | High | Open | [ratchet] | no |
| FR-011 | Contract pointer interpretation (#92 item 12) | As a maintainer, I want schema validation and matching to share pointer interpretation so they agree on the same location. Pin escape handling and array indices. | High | Open | [ratchet] | no |
| FR-012 | Contract parent preflight (#92 item 14) | As a maintainer, I want the duplicated parent preflight rules consolidated so both contract checks make the same decisions. Pin cycles, missing parents and empty parents. | High | Open | [ratchet] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Zero behaviour change | Zero differences from the baseline in production behaviour or existing test and vectorgate results. Verify all existing tests and every vector for slices 1, 4a, 5 and 6 in `all-ci` with `--require-zero-gaps`. | Reliability | High | Open |
| NFR-002 | Net production-line reduction | Deliver a total production-line delta of at most −1 from the baseline. Measure and report the before and after counts and net delta per affected component. Count contract-harness savings separately from production savings. | Maintainability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Scope exclusions | Exclude item 15 (release fixtures) and item 16 (direct-child variants) of kentonium3/agent-bus#92, the 6b publication merge, 4b seat cleanup, untiered change-name enforcement, kentonium3/agent-bus#98 service locks and owner-checked reads, and kentonium3/agent-bus#107 repair, prune and journal policy changes. Reassess the 4b seat items separately after kentonium3/agent-bus#111 merges. | Business | High | Open |
| C-002 | Contract preservation | Keep schemas, existing vectors and freeze rows unchanged. Preserve all existing contracts and add zero features. | Technical | High | Open |
| C-003 | Risk-based drops | Drop an item if its implementation risk proves disproportionate to its benefit. Identify each dropped item and the reason in the delivery report. | Business | High | Open |
| C-004 | Isolated verification | Use isolated test fixtures and touch zero live machines. | Operational | High | Open |

### Key Entities

- **Metadata envelope** — The shared record fields whose shape must remain compatible across current readers and v1 migration.
- **Transaction-scoped alerts** — Pending manager publications whose outcomes depend on explicit publication, commit or rollback.
- **Contract vector** — An existing case with a fixed expected outcome used to verify contract behaviour.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every retained group shows a completed consolidation or dead-code removal and has characterization cases that pass before and after the change. The comparison finds zero differences in existing test and contract-vector results. — [ratchet] · no-op passable: no
- **SC-002**: The delivery report accounts for all 12 groups through retained evidence or a named risk-based drop, shows the measured production-line delta for every affected component and records at least one net production line removed overall. — [ratchet] · no-op passable: no

## Dependencies

- Scope was verified at `main` commit `5c62891e`, after slices 6a–6c merged. Integrate `main` again after kentonium3/agent-bus#111 (slice 4b) merges and compare against that integrated baseline.
