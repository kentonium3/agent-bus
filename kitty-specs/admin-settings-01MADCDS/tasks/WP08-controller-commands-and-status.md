---
work_package_id: WP08
title: Controller commands and status
dependencies:
- WP04
requirement_refs:
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- C-002
- SC-001
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: 6264ffa22213d24c7fe997ad2e1246694a9b3948
created_at: '2026-12-22T10:47:58.253104+00:00'
subtasks:
- T038
- T039
- T040
- T041
- T042
- T043
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/settings.go
- internal/install/settings_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/settings.go
- internal/install/settings_test.go
- internal/install/configure.go
- internal/install/configure_test.go
- internal/install/controller.go
- internal/install/controller_test.go
- internal/install/controller_service.go
- internal/install/controller_service_test.go
- internal/install/service_steps.go
- internal/install/service_steps_test.go
- internal/install/handlers.go
- internal/api/run_files.go
- internal/status/controller.go
- internal/status/controller_test.go
- internal/status/types.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP08: Controller commands and status

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

An admin can create, check, load and see the settings file. From here on a missing file refuses the start.

**Done when:** Quickstart steps 1 to 3 pass on a scratch root.

**Requirements:** FR-004, FR-005, FR-006, FR-007, FR-008, C-002, SC-001

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-6 and AD-10 in `plan.md`
- `internal/install/controller_service.go` and `service_steps.go`: both call `stopUnit`
- `internal/api/run.go`: when the log and store open

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP08 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T038 - Create the file

- `controller configure` on a new root writes the complete defaults before `endpoint.json`. On an existing root it never touches the file.
- `controller settings init` creates the defaults only when the file is absent and the store is at the current format.

### T039 - Check command

- `controller settings check` is local and lists all failures, effective values with sources, and warnings. When the controller holds the store lock, store checks report `unchecked`.

### T040 - Require the file

- Remove the temporary fallback from WP04. A missing or invalid file refuses with exit 2 and the exact command.
- Open the service log before the store. An old store still refuses `migration_required` first, now with the exact migrate command.
- `unsafe_mode` gives the repair command for the OS.

### T041 - Validate before stopping

- Validate before every path that calls `stopUnit`: `--restart` and a changed service definition. An invalid file leaves the controller running.

### T042 - Status

- Show path, digest and version, plus combination and `short_lease` warnings, unmatched entries, constrained roles and roles on the default limit. Status reports the loaded file, not the file on disk.

### T043 - Test roots

- Give tests that build a root by hand the file through one shared helper.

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

- Both admin commands need a registry entry with class `admin` in `internal/cli/commands.go` (owned by WP02; record the edit).
- `api/run.go` is owned by WP04. Record the edit.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Find a path that stops a running controller before validation.
2. Does any status field claim something that wasn't checked?
