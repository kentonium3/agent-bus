---
work_package_id: WP02
title: Public vectors and HTTP proofs for notice episodes
dependencies:
- WP01
requirement_refs:
- NFR-002
- NFR-003
- SC-001
- SC-002
- SC-003
planning_base_branch: fix/notice-episodes
merge_target_branch: fix/notice-episodes
branch_strategy: Planning artifacts for this mission were generated on fix/notice-episodes. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/notice-episodes unless the human explicitly redirects the landing branch.
subtasks:
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/notice_episodes_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/contract-tests.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/api/notice_episodes_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Public vectors and HTTP proofs for notice episodes

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

Read first: `kitty-specs/notice-episodes-01M8QMFX/spec.md`, `plan.md` and `research.md`. **Research R-3 (the post-plan review) is authoritative.** Lead rulings: R1-23 (b); Q1 (an episode ends when the effective digest equals the acknowledged digest again); expiry owes no notice; membership gate 3,300, shared with #62.

## Objective
Public and HTTP proofs (R-3 items 2, 6 and 7). New vectors go in governance-republish.json as a recorded out-of-map edit (WP01 owns that file).

### T006: Public vectors (governance-republish.json)
- `gov-notice-episode-return`: A, then B, then A, then C, with fresh keys and successive expected revisions. Notices at B and C only.
- `gov-notice-expiry-identical`: acknowledge, then take the inbox baseline; an exception expires (0 new notices); an identical publication (1); an identical publication again with a fresh key (0). Reuse the existing timed fixture (~:5296).
- `gov-notice-removed-role`: the role is removed and republished twice; exactly one notice.
- Add contract-tests.md rows and frozen IDs (sorted).

### T007: HTTP Go tests (internal/api/notice_episodes_test.go)
- Lease-lapse: publish B after the lease deadline while the row is idle or working; run startup catch-up and the restart floor BEFORE any ordinary sweep or authenticated request; republish an identical B with a fresh key; exactly one notice.
- Rollback: inject failure on the second recipient after the first tentative delivery. The revision, both marks, the deliveries and the key reservation roll back. Retry with the same request and key: one notice each, including after an exact replay.
- Gone continuity: notify at B; gone; publish A; rejoin at A; publish C; a notice at C.

### T008: Gates
- Both vectorgates (with --secondary-bin <format-2 binary>, which the orchestrator runs outside the sandbox), the full suite and validate.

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
spec-kitty agent action implement WP02 --agent codex --mission notice-episodes-01M8QMFX
```
