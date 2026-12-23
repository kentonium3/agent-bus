---
work_package_id: WP04
title: One source for every reader
dependencies:
- WP03
requirement_refs:
- FR-009
- FR-010
- FR-011
- C-003
- C-005
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: 9914cd5df7a43048ab44ff18f95133bb56ec8fa9
created_at: '2026-12-22T09:42:57.777211+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent:
- internal/governance/settings.go
- internal/governance/settings_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/governance/settings.go
- internal/governance/settings_test.go
- internal/governance/api.go
- internal/governance/policies.go
- internal/governance/policies_test.go
- internal/api/wire.go
- internal/api/run.go
- internal/api/run_test.go
- internal/core/types.go
- internal/messaging/handover.go
- internal/messaging/capacity.go
- internal/manager/ladder.go
- internal/manager/api.go
- internal/roster/eligibility.go
- internal/roster/roster.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP04: One source for every reader

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

Every timer, floor, limit and capacity comes from the settings value that the controller loads at start.

**Done when:** A fixture with every value changed shows each reader using the new value, and an admin edit leaves acknowledgement digests unchanged.

**Requirements:** FR-009, FR-010, FR-011, C-003, C-005

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-1 in `plan.md`
- The activation table in `docs/design/admin-settings.md`
- `internal/governance/policies.go`: `Role`, `Roles` and `ProjectRoles` read the policy independently
- `internal/manager/ladder.go` and `internal/membership/hosted_renew.go`: defaults at the point of use

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP04 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T017 - Load and inject

- In `api.Run`, load the file after the service log opens and before `wire`, and pass one immutable value to governance.
- Until WP08 makes the file required, a missing file means the built-in defaults. An invalid file already refuses.

### T018 - Serve from governance

- Resolve on each lookup, so a project created after start gets `defaults`. The interfaces of membership, messaging, manager and roster don't change.
- Apply limit and capacity after the acknowledgement digest is computed.

### T019 - Remove other sources

- Delete the defaults at the point of use in `ladder.go` and `handover.go`, and any read of a policy's own timers, limits or capacities. The one in `hosted_renew.go` belongs to WP06.
- Mission B's away hold and resume window, seat-machine settings, the long-poll cap, the lockout and the execution budgets stay constants.

### T020 - Presented timers

- Keep today's shape. The eight required members are always present; an optional one appears only when the file sets it.

### T021 - Tests

- One test each for `Role`, `Roles` and `ProjectRoles` with changed values.
- A digest test that fails if a limit is applied before hashing.
- A restart test for the activation table.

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

- Applying a limit before hashing would make every acknowledgement stale after an admin edit.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Search for any remaining read of a timer, floor, limit or capacity from a policy or program.
2. Is the settings value ever changed after start?
