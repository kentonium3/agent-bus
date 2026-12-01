---
work_package_id: WP01
title: 'Notice episodes: mark dedup and episode end, every republication evaluated, removed-role sentinel, contract and frozen amendment'
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- NFR-001
- C-001
- C-002
- C-003
planning_base_branch: fix/notice-episodes
merge_target_branch: fix/notice-episodes
branch_strategy: Planning artifacts for this mission were generated on fix/notice-episodes. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/notice-episodes unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/contracttest/gates/testdata/gov-republish-key-reuse-pre-s3.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/governance/publish.go
- internal/governance/publish_test.go
- internal/governance/exceptions_test.go
- internal/membership/standing.go
- internal/membership/standing_test.go
- internal/membership/join.go
- internal/membership/join_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/vectors/governance-republish.json
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/gov-republish-key-reuse-pre-s3.json
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Notice episodes: mark dedup and episode end, every republication evaluated, removed-role sentinel, contract and frozen amendment

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

Read first: `kitty-specs/notice-episodes-01M8QMFX/spec.md`, `plan.md` and `research.md`. **Research R-3 (the post-plan review) is authoritative.** Lead rulings: R1-23 (b); Q1 (an episode ends when the effective digest equals the acknowledged digest again); expiry owes no notice; membership gate 3,300, shared with #62.

## Objective
Exactly one `instruction_changed` notice per staleness episode, with every committed republication evaluated (R-3 items 1-5 and 7).

### T001: MarkStale and episode logic (membership/standing.go)
- At each publication, for each live session: it is stale if its acknowledged digest differs from its effective digest.
- Return its ID (so it is notified) when the stale mark is NEWLY set, OR when its outgoing (pre-publish) effective digest equalled its acknowledgement (the episode ended between publications).
- When digests are equal, set the mark back to current.
- Update only State: preserve Digest and AcknowledgedAt, and skip the write when it's unchanged.
- The outgoing digest needs governance to pass the pre-publish effective digest. Design the seam minimally.
- Update the standing_test.go:55 assertion.

### T002: Gone-session continuity (membership/join.go ~:403)
- On continuity at an equal digest, reconcile the mark to current (State only).

### T003: governance/publish.go
- Remove the identical-publication shortcut (~:131-145, including its base-allow branch). Every committed republication calls notifyRepublication.
- Select roleRemovedDigest on EVERY successful !hasRole lookup (~:171), keeping previous.Roles for deleting role records.
- Keep the restore-generation rule in EffectivePolicy.
- Rewrite the restored-deny test fake (publish_test.go:231): the scan runs and sends zero notices. Keep the allow coverage (exceptions_test.go:307).
- A Go test inspects the digest callback on the SECOND publication after a role removal.

### T004: Contract and frozen amendment
- surfaces.md, in the governance publication and gated-write paragraphs: one notice per staleness episode; the episode end, including between publications; the mark only deduplicates notices (standing and the write gate compare digests).
- A freeze row at the next free number.
- gov-republish-key-reuse (governance-republish.json ~:2211): keep item 0 and its digest; remove only item 1 and its vars, ignore and templates pointers.
- Pin the vector's pre-S3 body as testdata (internal/contracttest/gates/testdata/gov-republish-key-reuse-pre-s3.json, from main 1f523809) with exactly that allowance, per the later-vector precedent (frozen_fields_test.go ~:70). Add a control where a neighbouring change fails.

### T005: Gate and size
- If membership would exceed 3,200, the FIRST edit is the gates_test.go row membership 3,300, with the reason "lead recalibration 2026-12-01; #62 (+10-25) and S3 (+3-20) both on 3,165", plus a matching freeze.md line. Report the measured lines.

## Definition of Done

- Subtasks recorded with `spec-kitty agent tasks mark-status`.
- gofmt clean; `go vet ./...` and `go test ./... -count=1` pass.
- validate passes on both packages.
- Sizes reported (governance, membership).
- Hygiene clean.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission notice-episodes-01M8QMFX
```
