---
work_package_id: WP06
title: CI rollback rehearsal (the frozen restore contract) and OI-56 migrate timing
dependencies:
- WP05
requirement_refs:
- FR-007
- NFR-001
- SC-005
planning_base_branch: feat/slice-5b-migration
merge_target_branch: feat/slice-5b-migration
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5b-migration. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5b-migration unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5b-migration-01M8Q7ST
base_commit: c992a290485bb25b70aa622fc79a280bb6f59895
created_at: '2026-12-01T00:17:43.740132+00:00'
subtasks:
- T022
- T023
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/e2e/
create_intent:
- internal/e2e/migrate_rollback_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/e2e/migrate_rollback_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: CI rollback rehearsal (the frozen restore contract) and OI-56 migrate timing

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-5b-migration-01M8Q7ST/spec.md`, `plan.md` (the "Work package shape" table), and `research.md`. **R-4, the post-plan review and the lead's rulings R1-R4, is authoritative.** Item numbers below refer to R-4.

## Objective
Rehearse migrate-then-rollback with open work, proving the frozen restore contract (R1 (a)). Measure the OI-56 migrate time.

### T022: Rehearsal (model it on internal/e2e/restore_test.go ~:480)
- Use the format-2 binary (WP05's pinned build) to seed identifiable open work: a delivery with an effect key and an open obligation.
- Migrate with the format-3 binary, and verify the work is still pending and usable.
- Stop. With the format-2 binary, restore the pre-migration format-2 snapshot.
- Verify: the original IDs, the effect key, a single obligation, the stalled state, and the lead alert.
- Reconcile under fresh authority.
- Make it a ci:false rehearsal plus the CI job step, as 5a's restore rehearsal is wired.

### T023: Timing
- At the OI-56 population (50 sessions, 5,000 messages, 500 obligations, 100 observations), time migrate from 2 to 3 (snapshot through strict reopen): under 5 s on CI ubuntu-latest. Record the measured value in the report and the test output.

## Definition of Done

- Every subtask is done and recorded with `spec-kitty agent tasks mark-status`.
- `gofmt -l .` is empty.
- `go vet ./...` and `go test ./... -count=1` pass.
- Production lines per component are reported (from the size gate test).
- Only owned files change, plus any recorded, sanctioned out-of-map edit.
- Public-repo hygiene: no secrets, tokens, token paths, tailnet names or IPs.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP06 --agent codex --mission slice-5b-migration-01M8Q7ST
```
