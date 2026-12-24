# Specification Quality Checklist: CI throughput

**Purpose**: Validate the revised specification and its Stage 2 planning coverage.  
**Created**: 2026-12-23  
**Mission**: [CI throughput specification](../spec.md)

## Content Quality

- [x] No implementation details. The specification names the existing systems and the owner-selected shard counts. Algorithms, commands and workflow wiring are in [the design](../design.md).
- [x] Focused on user value and business needs. The stories address time to feedback, confidence in merge checks and reproducibility for workers.
- [x] Written for non-technical stakeholders. The intent and key entities explain shards, active vectors, required checks and full verification.
- [x] All mandatory sections completed in template order.

## Requirement Completeness

- [x] No unresolved clarification markers remain.
- [x] Requirements are testable and unambiguous. Each story identifies the actor, fixture and observable outcome.
- [x] Functional requirements, non-functional requirements and constraints are separated.
- [x] All declared IDs are unique and follow the FR, NFR, C and SC grammar.
- [x] Every requirement table row has a non-empty status.
- [x] Non-functional requirements have measurable thresholds for elapsed time, inventory coverage and decision visibility.
- [x] Every FR row and success criterion has a delivery label and no-op mark. FR-001 is a ratchet: demonstrate a reduced PR change running full on main. Full-trigger and hygiene behavior also have paired controls.
- [x] Success criteria are measurable through revision counts, actual job timings, per-ID results, check inventories or observed merge conditions.
- [x] Success criteria are technology-agnostic about implementation. A reviewer can assess them from observed work and results.
- [x] Acceptance scenarios cover successful execution, deliberate omission, fallback and blocking failures.
- [x] Edge cases include displaced runs, retargeting, crossed decisions, renames and deletions, partial retries, cancellation and unapproved step skips.
- [x] Scope is bounded by the existing gate inventory, branch protection and explicit non-goals.
- [x] Dependencies and assumptions are identified. C-001 requires the external fix on main and three completed overlapping main pushes. The project lead owns post-landing schedule/dispatch receipts before rollout. Hosted timing, skipped-matrix names and cancellation behavior remain empirical acceptance checks.

## Mission Readiness

- [x] All functional requirements have acceptance criteria. SC-001 covers full-run triggers and isolation. SC-002 and SC-003 cover sharding and local parity. SC-004 through SC-007 cover selection, hygiene, names and change boundaries.
- [x] User scenarios cover the primary maintainer, contributor and worker flows.
- [ ] Mission meets the measurable outcomes defined in Success Criteria. Implementation and hosted acceptance are pending.
- [x] No implementation details leak into the specification.

## Notes

The plan maps all requirements to implementation concerns. The quickstart maps all 25 IDs to acceptance checks, including a same-run shard retry. Research replays all four supplied PRs. PR 336 qualifies as ordinary mission records. Two independent review reports were supplied and their decisions are reflected in the plan. The cancellation probe judges the 19 CI-owned names, and Kent dropped F on 2026-12-23 (relayed by the project lead). SC-002 and SC-006 still require hosted evidence. The longest Windows shard must take at most 40 minutes including setup, with queue delay reported separately.
