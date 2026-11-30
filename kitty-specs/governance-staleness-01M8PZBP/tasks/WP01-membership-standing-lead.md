---
work_package_id: WP01
title: 'Membership: digest-derived rejoin and program standing; published-lead authority on offer'
dependencies: []
requirement_refs:
- FR-003
- FR-004
- FR-007
- FR-009
- NFR-001
- C-001
- C-002
- C-003
planning_base_branch: fix/governance-staleness
merge_target_branch: fix/governance-staleness
branch_strategy: Planning artifacts for this mission were generated on fix/governance-staleness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/governance-staleness unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/standing.go
- internal/membership/standing_test.go
- internal/membership/offer.go
- internal/membership/offer_test.go
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/session-offer.json
- docs/design/slice-1-contracts/vectors/program.json
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/surfaces.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
role: implementer
tags: []
tracker_refs: []
---

# WP01: Membership: digest-derived rejoin and program standing; published-lead authority on offer

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Membership derives program standing and rejoin continuity from the acknowledged and current digests instead of stored flags (J2-2; R2-9, both halves). `session.offer` requires a `lead` role in the current published policy (R2-5). Each change is proved by a vector that fails on main 0709ebb8.

## Context

- Read `kitty-specs/governance-staleness-01M8PZBP/spec.md`, then `plan.md` (the "S1 work package shape" section is authoritative), then `research.md` (R-3, R-4).
- The full post-plan review is at /home/kgale/agent-notes/agent-bus-go-p5/gs/postplan.answer.md. Finding 6 (proof design) and finding 8 (offer) apply here.
- Lead rulings: R2-5 is the published-lead-role check ONLY. There is NO standing gate on offer and no contract change, because standing gates only the five messaging writes. A stale lead whose role is still published may offer.
- The model for derived standing is membership/wiring.go:76-84: acknowledged and digest equal to current gives `current`; acknowledged with a different digest gives `stale`; no acknowledgement gives `none`.

### Subtask T001: Program standing by digest (J2-2)
- In standing.go (~:201, programStatus), derive each member's program state from its acknowledged program digest and the program's current effective digest, rather than the stored flag.
- Proof vector in program.json: acknowledge the program; the worker goes gone (the existing heartbeat-stop and wait harness); change ONLY program directives (operator program.configure); `program.status` reports the member `stale`. The project acknowledgement is still valid. It fails on baseline (reports current).
- Add a Go unit test too.

### Subtask T002: Rejoin continuity by digest (R2-9 project half)
- In join.go (~:384-398), continuity compares the acknowledged digest with the current effective digest (`if !ok || digest != policy.Digest`) instead of trusting the stored stale flag.
- Proof vector in join.json: publish B while the worker is LIVE (marks it stale); the worker goes gone; publish A again (its acknowledged digest); rejoin; immediate continuity, with no acknowledgement demanded. It fails on baseline.

### Subtask T003: Offer requires the published lead role (R2-5)
- In offer.go offerCaller (~:91), also require that the current published policy for the project has a role named `lead` (the governance Policies.Role lookup used elsewhere), refusing as the existing non-lead refusal does. offerCaller also runs for the retry-scope replay (~:109), so the receipt release is covered.
- Proof vectors in session-offer.json:
  - (1) fresh: the operator republishes without `lead`; the former lead's offer is refused.
  - (2) replay: a lead makes a successful offer; `lead` is removed; replaying the same offer key is refused, not released.
  - (3) positive: a lead whose acknowledgement is stale but whose role is still published can offer.
  (1) and (2) fail on baseline.

### Subtask T004: Contract text, index and gates
- surfaces.md: program standing is derived from digests (program-standing section ~:513-521: replace the claim that standing is stored). Rejoin continuity compares digests. offer: lead means a role named `lead` in the current published policy (already stated at ~:134; confirm, add a clause if needed).
- contract-tests.md rows and frozen-vector-ids.txt (sorted) for every new vector.
- Run: gofmt -l .; go vet ./...; go test ./... -count=1 (sockets may be blocked in your sandbox: list what couldn't run). Report membership production lines before and after (non-test .go under internal/membership): a cap of +25.

## Definition of Done
- T001-T004 done (`spec-kitty agent tasks mark-status`).
- New vectors fail on 0709ebb8 and pass now; existing vectors unchanged; validate shows 0 errors.
- membership growth at most 25 lines, measured.

## Reviewer Guidance
- Derived standing must never report `current` without an acknowledgement.
- Mutation: restore the stored flag in programStatus, and the J2-2 vector must fail.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission governance-staleness-01M8PZBP
```
