---
work_package_id: WP06
title: Lease guard and replay renewal
dependencies:
- WP04
requirement_refs:
- FR-011
- FR-012
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: e94a854bb6f1082129d219dba72c43ad6d74f5e7
created_at: '2026-12-22T10:47:48.695871+00:00'
subtasks:
- T027
- T028
- T029
- T030
- T031
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/renew.go
- internal/membership/renew_test.go
- internal/membership/expiry.go
- internal/membership/expiry_test.go
- internal/membership/floor.go
- internal/membership/floor_test.go
- internal/membership/hosted_renew.go
- internal/membership/sessions.go
- internal/membership/sessions_test.go
- internal/membership/wake.go
- internal/membership/wake_test.go
- internal/membership/continuity_stale_test.go
- internal/api/renew.go
- internal/api/renew_test.go
- internal/api/hosted_renew_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP06: Lease guard and replay renewal

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

No renewal moves a stored deadline earlier, and a verified replay renews.

**Done when:** One test per renewal path, each failing without the guard.

**Requirements:** FR-011, FR-012

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-4 in `plan.md` and "Lease renewal" in `data-model.md`
- `internal/membership/renew.go`: the shared renewal
- `internal/membership/sessions.go`: `replayCurrentExpiry`
- `internal/membership/hosted_renew.go`: `replayHostedRenewal`
- Mission B's changes to these files

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP06 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T027 - Guard

- Keep the later of the stored and the new deadline on: ordinary read, successful write, refresh, work operations, `wake.configure`, hosted renewal and the restart floor.
- The deliberate shortening at a confirmed seat stop stays. So do departure and mission B's away rules.

### T028 - Restart floor

- Use the larger of the effective lease and 90 seconds.

### T029 - Replays

- A replayed `session.refresh` or continuity join renews only when the receipt's session is the caller's current live binding at the same incarnation. It returns the actual deadline.
- Otherwise it renews nothing and keeps the saved session and deadline, with current timers shown as today (D103). An exact `seat.renew` replay stays non-extending (D81).

### T030 - Hosted defaults

- Remove the 90 and 30 defaults in `hosted_renew.go` and use the effective values.

### T031 - Tests

- One per path, plus a replay from an old incarnation that renews nothing, plus a confirmed stop that still shortens.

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

- Mission B rewrites the same paths. Work from the rebased code, not from line numbers in the plan.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Find a renewal path without a test.
2. Can a replay extend a session that is no longer the caller's?
