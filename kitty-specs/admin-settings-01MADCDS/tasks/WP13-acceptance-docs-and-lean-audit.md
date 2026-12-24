---
work_package_id: WP13
title: Acceptance, documentation and lean audit
dependencies:
- WP11
- WP12
requirement_refs:
- NFR-006
- C-011
- SC-003
- SC-005
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: 65b1b175bb5f234ca752b7876bcd119c2fe1d968
created_at: '2026-12-23T09:06:18.146916+00:00'
subtasks:
- T065
- T066
- T067
- T068
- T069
phase: Phase C - close
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/e2e/
create_intent:
- internal/e2e/admin_settings_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/e2e/admin_settings_test.go
- docs/operator/**
- docs/concepts.md
- docs/architecture.md
- docs/deployment.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP13: Acceptance, documentation and lean audit

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

The finished mission is shown to work end to end on scratch roots, and its documentation is current.

**Done when:** All nine quickstart steps pass with the built binary, and CI is green on three systems.

**Requirements:** NFR-006, C-011, SC-003, SC-005

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- `quickstart.md`
- The mission's success criteria in `spec.md`
- The current pages in `docs/operator`

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP13 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T065 - End-to-end test

- Automate the quickstart steps that no vector or package test already covers. List the owner of each step in the completion note.

### T066 - Refusals repair themselves

- For each new refusal, follow its named repair once and assert that the refusal clears.

### T067 - Documentation

- Document the settings file, its commands and the upgrade for the admin. Remove text that puts timers, limits, capacities or floors in policy or program configuration.

### T068 - All gates

- Run the untagged and tagged suites and every slice's vector gate on the joined candidate.

### T069 - Lean audit

- List leftover code from the old sources, unused members and size overruns. Remove what is unused, or record the reason.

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

- Skill text and agent-facing docs must stay free of admin names. WP02's test covers the skill text.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Does the documentation match the binary?
2. Is any success criterion claimed without a run?
