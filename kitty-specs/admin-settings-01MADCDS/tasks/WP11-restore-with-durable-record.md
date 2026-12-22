---
work_package_id: WP11
title: Restore behind a durable record
dependencies:
- WP10
requirement_refs:
- FR-021
- FR-022
- SC-006
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: e4b902ab47486213af5403eb861ea083f5b9ad29
created_at: '2026-12-22T16:42:30.312128+00:00'
subtasks:
- T054
- T055
- T056
- T057
- T058
- T059
- T060
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- docs/design/slice-1-contracts/schemas/local/restore-pending.schema.json
- internal/install/restore_record.go
- internal/install/restore_record_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/schemas/local/restore-pending.schema.json
- internal/install/restore.go
- internal/install/restore_test.go
- internal/install/restore_record.go
- internal/install/restore_record_test.go
- internal/install/restore_hostedintegration.go
- internal/install/compact.go
- internal/install/compact_test.go
- internal/api/reset.go
- internal/api/reset_test.go
- internal/e2e/restore_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP11: Restore behind a durable record

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

A restore replaces store, settings and bearer as one set, and every interruption has a defined way forward.

**Done when:** A crash rehearsal for every row of the recovery table ends in a bus that starts without manual edits.

**Requirements:** FR-021, FR-022, SC-006

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-7 in `plan.md`: the recovery table is the specification
- `internal/install/restore.go`: today it deletes its candidate and `operator.bearer.next` on entry
- `internal/api/reset.go`: `CancelRestoreIntents` needs the previous store
- `internal/platform/publication.go`: a rename can succeed before its directory sync reports an error
- Research R-13

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP11 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T054 - The record

- First add its closed, versioned schema, `schemas/local/restore-pending.schema.json`, and validate the record against it on write and on read. A record that fails is refused, never guessed at.
- `restore.pending.json`, owner-only: source snapshot hash and name, digests of the original store and settings or their absence, backup paths, and the staged store, settings and bearer with digests.
- Sync backups, staged files and directories before publishing the record.

### T055 - Resume

- Read the record under the root lock before deleting or replacing anything. Compare live digests with it and finish only the missing replacements, in the order store, settings, bearer.
- A rerun needs no new confirmation. Another snapshot is refused and the pending restore stays intact.

### T056 - Finish

- Verify all three live files, remove the record, sync its directory, then discard the stage. If all three already match, only clear. Never reset or rotate the bearer twice.

### T057 - Damaged stage

- Refuse `confirmation_required`. With the confirmation, rebuild a complete set from the verified snapshot and the original backups, keep the original epoch and join intents, and replace the record in one step. The old record stays in force until then.

### T058 - Block other commands

- Start (including `controller run`), `settings init`, `migrate` and `controller compact` refuse `state_conflict` with the exact restore command. Check under the root lock before any format, missing-store or settings check.

### T059 - Sources

- Verify a pre-cutover snapshot in its own format, then migrate a staged copy with the steps of `controller migrate`. Restore a cut-over snapshot's settings byte for byte.
- Read the old live store with its own frozen format, for both its epoch and its join intents. Absent and unreadable are different. The confirmation binds source, live store and live settings.

### T060 - Crash rehearsals

- One per row of the AD-7 table: while staging or writing the record, before the store is replaced, after the store, after the settings, with everything replaced but the record present, and with a damaged stage at each durable point.
- Also: a second snapshot while one is pending, and each blocked command.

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

- The staged bearer is a secret. Keep it owner-only, and never print or log it.
- Use scratch roots only. Never point a rehearsal at a live root.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. **Check this first (round 2 blocker, a condition of the lead's acceptance):** walk every row of the AD-7 recovery table, including a crash while writing or clearing the record and a damaged stage. Each must have a tested way out. These fixes have had no independent review before this one.
2. Can a rerun mix files from two restores?
3. Can any path lose the identity epoch or revive old join intents?
