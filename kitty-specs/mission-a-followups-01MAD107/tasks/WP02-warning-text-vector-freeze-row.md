---
work_package_id: WP02
title: Wake vector and freeze row (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-007
- FR-008
- FR-009
- NFR-001
- NFR-002
- SC-003
- C-002
- C-004
- C-006
- C-007
planning_base_branch: feat/mission-a-followups
merge_target_branch: feat/mission-a-followups
branch_strategy: Planning artifacts for this mission were generated on feat/mission-a-followups. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/mission-a-followups unless the human explicitly redirects the landing branch.
subtasks:
- T008
- T009
- T010
phase: Phase 2 - Frozen text, vector and row
history:
- at: '2026-12-21T19:50:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4a-contracts/vectors/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-4a-contracts/vectors/wake-notify.json
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Wake vector and freeze row

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Fix agent-bus#246, and record the mission's frozen changes in one freeze row.

Amended 2026-12-21 by the lead's ruling m-z034cd3iyiuf79fvqgpumhjeag: the warning text left this mission, so T006 and T007 are gone. Do not change the `acknowledgement_stale` text or any copy of it.

Read first, in `kitty-specs/mission-a-followups-01MAD107/`: `spec.md` (User Story 3, Amendments), `plan.md` (D-3, D-4, Test plan), `research.md` R-03.

### T008 The wake vector

In `wake-notify-no-cache` (slice-4a `vectors/wake-notify.json`) set these numbers:

- step 0, `/harness/args/times`: 4 → 7
- step 6, `/harness/args/seconds`: stays 4
- step 8, `/harness/args/seconds`: 8 → 14

Do not touch `internal/contracttest/run/` (C-002). The scheduled margin before the earliest hint becomes 8 s, or 6 s with one extra read before the send.

### T009 The freeze row

Add one row after the last row in `freeze.md`. Read the last row on `origin/main` first and take the next number: D104 today, D105 if agent-bus PR #243 has merged. Same columns and register as D99 to D103. It records:

1. the resume rule for a replayed saved wait (amends D97, and the saved-receipt wording added with D100), linked to the slice-1 and slice-4a paragraphs;
2. the wake vector's numbers, with the reason (agent-bus#246).

Name it "mission-a-followups" with the date. Put the number into WP01's comment in `supervisor.go`; record that as a one-line out-of-map edit.

Regenerate the freeze-row pin with `-update-freeze-rows`, then read the diff. The contract pins in `slice4b-contract-pins.txt` cover none of this mission's files, so they must not move. Only rows and files this mission changed may move. Never update a pin to hide a change you cannot explain.

### T010 Verification

Run these in parallel where they are independent:

- `gofmt -l`; `go vet` on changed packages.
- `go test -count=1 ./internal/contract ./internal/cli ./internal/wake ./internal/contracttest/... ./internal/buildgate`.
- `go run ./cmd/contract-test validate` on slices 1, 4, 4a, 5 and 6.
- The wake vector alone with a `-tags contractclock` binary and `--logical-time`: as committed, and from a scratch copy with step 6 at 8 s. Both pass.
- `go test ./...` once.

## Definition of Done

- The scheduled margin before the earliest hint is at least 6 seconds, computed from the committed numbers (it was 0 to 2 seconds).
- The vector passes with and without the added delay, and still ends by proving that the same delivery is hinted.
- The JSON diff shows only the two changed numbers.
- One freeze row, with its pin, explains every frozen change in the mission.

## Risks for the reviewer

- A freeze row that claims more than the diff, or less.
- A pin regenerated over an unintended change.

## Working rules

- Work only in the checkout you are given. This mission uses the single-branch topology: both packages are built one after the other on the mission branch. Stay inside `owned_files`; record any small edit outside them with a one-line reason.
- Do not run any `spec-kitty` command, do not push, and do not change installs, services or bus configuration. The orchestrator records lanes and verdicts.
- Commit with plain `git commit` on the mission branch. Write the red evidence before the fix.
- Directive 6: the bus or the listener owns every step that can be checked mechanically. Do not add prose that asks an agent to infer state or pick a next step.
- Keep it small. Both remaining issues are P3. Add no new abstraction, flag, code or field.
- Split slow test commands into independent parts and run those at the same time. Do not skip any.

## Branch Strategy

Planning happened on `kitty/mission-mission-a-followups-01MAD107`. `lanes.json` puts both packages in one lane on that branch, with no separate worktree. Completed work merges into `feat/mission-a-followups`, then a PR goes into `main`.
