---
work_package_id: WP01
title: Settings file package
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- NFR-005
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: f3c6d8be2534414092176674225df8c9f0339d30
created_at: '2026-12-21T23:26:47.696362+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
phase: Phase A - before the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/adminsettings/
create_intent:
- docs/design/slice-1-contracts/schemas/local/admin-settings.schema.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/adminsettings/**
- docs/design/slice-1-contracts/schemas/local/admin-settings.schema.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP01: Settings file package

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

A new package, `internal/adminsettings`, parses, validates, encodes and resolves `<bus root>/admin-settings.json`. Nothing uses it yet.

**Done when:** `go test ./internal/adminsettings` covers every bound, every failure reason, inheritance and byte-stable encoding.

**Requirements:** FR-001, FR-002, FR-003, FR-004, NFR-005

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-1 and AD-4 in `plan.md`
- "Admin settings file" in `data-model.md`
- "The file" section of `docs/design/admin-settings.md`: bounds and failure reasons
- `internal/governance/shapes.go`: today's timer bounds
- `internal/platform/owner_*.go`: the owner-only checks to reuse

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP01 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T001 - Schema and types

- Write the closed schema: `schema_version` 1, `hat`, `defaults`, `projects`, `program_floors`. Use the 14 timers with today's bounds, role limits 1-64 and capacities 0-64.
- Mirror it in Go types. Every timer stays optional, so an absent value can be told from a set one.

### T002 - Complete validation

- `contract.Decode` stops at the first failure, so write a walker that collects every independent failure as JSON pointer, reason and allowed range.
- Cover: unknown member, wrong type, out of bounds, wrong version, wrong hat, duplicate key, invalid ID. Malformed JSON is one failure.
- Reading checks owner-only mode first and returns `unsafe_mode` with the path.

### T003 - Effective values

- Resolve project entry, else `defaults`, else built-in, and return the source of each value. The built-ins are listed in `data-model.md`.
- Apply the highest floor among a project's programs as a minimum. The caller supplies the program membership; this package reads no store.
- Role limits default to 1 and capacities to 0.

### T004 - Warnings

- Warn per project and for `defaults` when heartbeat or observation interval doesn't fit the lease. These never refuse.
- Warn `short_lease` below 90 s (reason `ordinary_clients`) and below 45 s (reason `hosted_tick`). A lease below 45 s reports both.

### T005 - One encoder

- Write the complete default file and any given value through one encoder: sorted keys, fixed indent, final newline. Equal values give equal bytes.
- Offer create-only and replace writes built on `internal/platform`, owner-only on all three systems.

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

- The package may import only `contract`, `core` and `platform`. Add its entry to the import and size gates in `internal/buildgate/gates_test.go` (owned by WP03; record the edit).
- Export the setting names as a list. WP02 matches on it.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Can one mistake hide another in the failure list?
2. Does any lookup return a value without its real source?
