---
work_package_id: WP05
title: 'Harness: two-binary runner, pinned format-2 binary, fixtures; vectors execute green'
dependencies:
- WP04
requirement_refs:
- FR-006
- NFR-002
- NFR-003
planning_base_branch: feat/slice-5b-migration
merge_target_branch: feat/slice-5b-migration
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5b-migration. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5b-migration unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5b-migration-01M8Q7ST
base_commit: c0ec24728989ccc4b8026dce95ead10c421aabba
created_at: '2026-11-30T23:39:41.806937+00:00'
subtasks:
- T019
- T020
- T021
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/**
- internal/buildgate/vectorgate/**
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# WP05: Harness: two-binary runner, pinned format-2 binary, fixtures; vectors execute green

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
Make every WP01 vector execute, including the two-binary format-2 refusal (R-4 item 10).

### T019: Two-binary runner
- The runner and vectorgate accept an explicit secondary executable (the format-2 binary), with an independent format-2 probe. The primary binary's anchor probe (format 3) is unchanged.
- The secondary is used only by vectors that name it, using the field WP01 defined.

### T020: Pinned old binary in CI
- In ci.yml, on each OS runner, build the format-2 binary from the pinned S2 merge commit `7e40c52ca0e811e298ecc13864478b6ed42851e0` in its own checkout and module root, with a distinct absolute path and the `.exe` suffix on Windows.
- Pass it to the vectorgate. The pin moves to S2's merge commit later (R3), so make it one variable.

### T021: Green
- Fixtures: format-1 (store-slice1.db, unchanged digest) and format-2 stores built by the stopped-store writer, with the construction recorded.
- Lift the not-yet-runnable markings from WP01's vectors.
- Both vectorgates pass with `--require-zero-gaps`; report the counts.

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
spec-kitty agent action implement WP05 --agent codex --mission slice-5b-migration-01M8Q7ST
```
