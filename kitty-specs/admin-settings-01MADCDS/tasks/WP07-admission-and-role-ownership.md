---
work_package_id: WP07
title: Admission and role-owned commitments
dependencies:
- WP06
requirement_refs:
- FR-014
- FR-015
- FR-016
- SC-004
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: 2b9ae25dbc483ba7542bacbb32043ae2333220ba
created_at: '2026-12-23T05:34:57.388945+00:00'
subtasks:
- T032
- T033
- T034
- T035
- T036
- T037
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/occupancy.go
- internal/membership/occupancy_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/occupancy.go
- internal/membership/occupancy_test.go
- internal/membership/choices.go
- internal/membership/choices_test.go
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/offer.go
- internal/membership/offer_test.go
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/membership/seat_start.go
- internal/membership/seat_lifecycle_test.go
- internal/membership/wiring.go
- internal/manager/commitments.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP07: Admission and role-owned commitments

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

One occupancy calculation decides every admission. Limits stop additions, never holders, and role-owned commitments stay unambiguous.

**Done when:** With a limit lowered below the number of holders, every holder can continue and no new session is admitted.

**Requirements:** FR-014, FR-015, FR-016, SC-004

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-2 in `plan.md` and "Admission" in `data-model.md`
- `occupiedSlots` in `choices.go` and `seatSlot` in `seat_start.go`: the two counts to replace
- `applySeatDeadline` in `seat_evidence.go`: a missed launch keeps its reservation and loses its timer
- Research R-13

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP07 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T032 - One calculation

- `roleOccupancy(tx, scope, exclude)` counts sessions that are live, away or gone, plus each reservation that would add a holder, once. It includes a reservation to resume a rule-retired session and leaves out the caller's own at redemption.
- A reservation counts only until its launch deadline. Compare with the stored deadline, since the timer is gone after it fires.
- Replace every caller of `occupiedSlots` and `seatSlot`.

### T033 - Who is compared

- Skip the comparison when the session is already counted and its binding is verified.
- Compare new joins, offers, mints, new reservations, and mission B's resume of a rule-retired session, at reservation and at redemption. A role that has left the policy counts as full.
- Keep mission B's `not_member` / `session_retired` refusal, resume window and conversation guard.

### T034 - Only the slot lapses

- An expired reservation still counts as outstanding for conversation uniqueness (mission C) and keeps its launch evidence.
- A late redemption is checked again in its own transaction. With no room it is refused `state_conflict` with `reason: "role_full"`, the seat, `limit`, `occupancy`, `source`, and the command `agent-bus seat status --seat <S>`. The refusal changes nothing.

### T035 - Refusal data

- Every other over-limit refusal carries `limit`, `occupancy` and `source: "admin_settings"`.

### T036 - Role-owned commitments

- While a role owns active commitments, paused ones included, hold additions at 1 through an injected lookup.
- `commitment.create` for a role reads the unheld limit and the list of actual holders, not reservations. It refuses `role_owner_ambiguous` with each failed condition and its fix.

### T037 - Tests

- A lowered limit with several holders. An ordinary join against a reserved slot. A launch that never binds, then a join after its deadline. A late redemption with and without room.
- A past-window restart of a seat whose role has limit 1: the retired session isn't counted and the fresh conversation is (promised to mission C).
- Conversation uniqueness while a reservation is expired.

## Tests

- Tests are required. For each behaviour change, write the test first and see it fail.
- Run `gofmt -l .` (must print nothing), `go vet ./...`, `go build ./...` and `go test ./...` before handing over.
- Run the vector gate for each slice whose behaviour you changed, and list any vector that is still red with the package that will fix it.
- Record the size-gate figures you measured. Raise a cap only by the measured amount, with the reason.

## Rules

- Stay within `owned_files`. For a small edit elsewhere, record one line with `spec-kitty agent tasks add-history`.
- Scratch roots only. Never touch a live bus root, controller, service, or any token, key or bearer file. Never use `--operator-approved`.
- This repository is public. Use synthetic data only, and no bare issue numbers in code or docs.
- If spec-kitty behaves unexpectedly, stop and report the exact command and error.
- Fix forward: no compatibility reader, no dual format.

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.

## Risks

- Missions B and C and D6 foundations also change these files. Keep D6's one menu function.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. **Check this first (round 2 blocker, a condition of the lead's acceptance):** can a reservation that never binds hold a role's slot after its launch deadline, on any admission path? These fixes have had no independent review before this one.
2. Is any reservation counted twice, or missed?
3. Can two late redemptions both take the last slot?
