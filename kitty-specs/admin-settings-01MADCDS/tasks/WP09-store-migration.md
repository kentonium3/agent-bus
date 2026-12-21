---
work_package_id: WP09
title: Migration to the settings file
dependencies:
- WP05
- WP08
requirement_refs:
- FR-017
- FR-018
- FR-019
- FR-020
- NFR-001
- NFR-002
- NFR-003
- C-006
- SC-002
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
subtasks:
- T044
- T045
- T046
- T047
- T048
- T049
- T050
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/migrate/
create_intent:
- internal/storage/migrate/step7.go
- internal/storage/migrate/step7_test.go
- internal/storage/migrate/settings.go
- internal/storage/migrate/settings_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/storage/format.go
- internal/storage/migration.go
- internal/storage/migration_test.go
- internal/storage/migrations.go
- internal/storage/migrations_test.go
- internal/storage/migrate/migrate.go
- internal/storage/migrate/migrate_test.go
- internal/storage/migrate/step7.go
- internal/storage/migrate/step7_test.go
- internal/storage/migrate/settings.go
- internal/storage/migrate/settings_test.go
- internal/storage/migrate/frozen.go
- internal/storage/migrate/frozen_test.go
- internal/storage/migrate/families.go
- internal/storage/migrate/families_test.go
- internal/api/migrate.go
- internal/api/migrate_test.go
- internal/install/migratereport.go
- internal/install/migratereport_test.go
- internal/install/apply.go
- internal/install/apply_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP09: Migration to the settings file

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

`controller migrate` derives the settings file from the store and converts the store, with no change in behaviour.

**Done when:** On a store with differing projects, exceptions, programs and a past restore, every effective value and every acknowledgement standing is equal before and after.

**Requirements:** FR-017, FR-018, FR-019, FR-020, NFR-001, NFR-002, NFR-003, C-006, SC-002

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-3 and AD-8 in `plan.md`, and "Migration outcomes" in `data-model.md`
- `internal/storage/migrate/step4.go`: writes bytes directly and preserves stamps
- `internal/membership/standing.go`: when an acknowledgement is stale

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP09 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T044 - Confirm the format

- Confirm with the orchestrator that this step is 6 to 7 before writing it. Freeze the old shapes and digest computations in the migration package.

### T045 - Extract

- Derive the file from the old view. Keep lease, heartbeat and observation together, and copy every role's limit and capacity.
- Take project thresholds before floors are applied. Keep the unscoped join deadline at 1,800 seconds even when all projects agree on another value.

### T046 - Publish once

- Publish under the root lock immediately before the transform. The transform stays a pure store step.
- Move a differing file aside create-only to `admin-settings.superseded-<sha12>.json`. Reuse the name only when the bytes match, else take the next free suffix. Never delete or overwrite.
- Check owner-only mode before adopting an identical file. List every superseded file on each run, and pass the list through `install apply`.

### T047 - Convert records

- Convert `governance/policies`, `governance/roles`, `governance/programs`, and `digest` with `notified_digest` in `membership/acknowledgements`. Preserve revision, generation and timestamps, and carry mission C's repo list.

### T048 - Carry acknowledgements

- For projects, compute old and new digests per role and base at the cutover and at each exception's expiry, with the last-restore generation check. For programs, translate only those that were current.
- Pending joins stay untouched.

### T049 - Refusals

- Let catalogued refusals through instead of turning them into `state_conflict`.

### T050 - Crash and equality tests

- Interrupt at each publish state in the data model's table and rerun. Extract twice and compare bytes.
- Assert that a stale acknowledgement stays stale, for projects and programs.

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

- This is the only one-way step. Restamping a generation could re-enable grants that a restore disabled.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Try to make a stale acknowledgement current, or a current one stale.
2. Can any crash or rerun lose the admin's own file?
