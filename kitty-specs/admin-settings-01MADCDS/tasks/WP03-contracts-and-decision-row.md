---
work_package_id: WP03
title: Contracts, codes and decision row D112
dependencies:
- WP01
- WP02
requirement_refs:
- FR-028
- C-004
- C-005
- C-007
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: 481d7b1d3bbcb93ec09358c53acf12f814b1739b
created_at: '2026-12-22T07:07:35.144876+00:00'
subtasks:
- T011
- T012
- T013
- T014
- T015
- T016
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/README.md
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/vector.schema.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/schemas/http/**
- docs/design/slice-1-contracts/schemas/cli/**
- docs/design/slice-1-contracts/schemas/store/**
- docs/design/slice-1-contracts/schemas/inputs/**
- docs/design/slice-1-contracts/vectors/**
- docs/design/slice-4-contracts/**
- docs/design/slice-4a-contracts/**
- docs/design/slice-5-contracts/**
- docs/design/slice-6-contracts/**
- internal/contract/**
- internal/contracttest/**
- internal/buildgate/**
- internal/wake/testdata/**
- internal/wake/tools.go
- internal/wake/tools_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP03: Contracts, codes and decision row D112

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

Schemas, catalogue codes, vectors, the fixture runner and row D112 describe the finished behaviour before product code changes.

**Done when:** `go run ./cmd/contract-test validate` passes for all five packages, `go test ./...` is green, and the completion note lists the vectors that stay red until a named package lands.

**Requirements:** FR-028, C-004, C-005, C-007

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- `contracts/surfaces.md`: the full list of changes
- AD-2, AD-7, AD-11 and AD-13 in `plan.md`
- `docs/design/slice-1-contracts/freeze.md`: how earlier rows were added
- `internal/contracttest/run/server.go`: `restartServer` calls `startServerLocked` again

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP03 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T011 - Codes and refusals

- Add `admin_settings_invalid`, `admin_settings_missing`, `admin_setting_in_export` and `role_owner_ambiguous`, which replaces `role_not_unique` everywhere. The first two are local; only the last two join the CLI's accepted server codes.
- Catalogue text names no admin command or setting, because MCP schemas embed the catalogue.

### T012 - Schemas

- Apply every row of `contracts/surfaces.md`: export version 3, programs without `floors`, over-limit data, `role_full`, controller status, migrate, snapshot and restore.
- Presented timers keep today's shape.
- In `surfaces.md`, describe the three surface classes and the two help lists that WP02 built.

### T013 - Fixture runner

- Write the settings file once per scratch root before the first start, from a fixture value that defaults to the base timer set. A restart never rewrites it. Old binaries get no file. No step is added.

### T014 - Vectors

- Move timers, limits, capacities and floors from policy fixtures to the settings fixture value. Vectors that change timers midway edit the file and restart.
- Rewrite the timer-only republish vector with its frozen expectation, because its premise is gone.
- Add vectors for: old export refused, over-limit data, a holder kept after a lowered limit, a reservation that blocks an ordinary join, `role_full` at late redemption, `role_owner_ambiguous`, and start with a missing and an invalid file.
- Update any mission C vector that pins the bare `state_conflict` at late redemption.

### T015 - Row D112

- Append D112 at the end of the table and pin it. If the gate objects, stop and report. Do not renumber.

### T016 - Pins and budgets

- Keep every mission's entries in the closed lists, then regenerate pins, counts and the MCP bundle once.
- Raise size caps only by measured amounts, with the reason.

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

- This is the largest package. If a schema edit turns a mirrored Go test red, move that edit to the package that owns the mirror and record it. Never land a red suite.
- About 200 vectors and fixtures are affected. Change them by script and review the diff by category.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Does any vector change hide a behaviour change instead of moving a setting?
2. Compare the schemas with `contracts/surfaces.md` row by row.
