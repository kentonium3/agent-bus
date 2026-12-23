---
work_package_id: WP02
title: Surface classes and admin help
dependencies:
- WP01
requirement_refs:
- FR-026
- FR-027
- NFR-004
- C-001
- C-002
- SC-003
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: f8db1dc972a6365dffc724a92a02a4403b70b6ce
created_at: '2026-12-21T23:58:29.117935+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
phase: Phase A - before the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/wake/surface_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/wake/surface_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP02: Surface classes and admin help

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

Every registered command has a surface class, admin commands appear only in the admin help, and a test keeps admin names off everyday surfaces.

**Done when:** Adding an unclassed command, or an admin name to the skill text, fails the test.

**Requirements:** FR-026, FR-027, NFR-004, C-001, C-002, SC-003

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-12 in `plan.md`
- "Command registry" in `data-model.md`
- `internal/cli/commands.go` and `help.go`
- `internal/install/skills/`: the skill text

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP02 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T006 - Class on every entry

- Add `class` with the values `everyday`, `operator` and `admin` to the registry entry. A missing class fails a test over the whole registry.
- Class all existing commands from the design's table. `controller.status` is `operator`.

### T007 - Two help lists

- `agent-bus --help` lists everyday and operator commands. `agent-bus --help admin` lists admin commands and also `controller.status`.
- A direct `<command> --help` keeps working for admin commands.

### T008 - Surface test

- Build the forbidden names from the registry (full path and dotted operation of each admin command) and from the setting names exported by WP01.
- Match whole tokens against the skill text, the default help, and the options and description of every everyday command. Normalize option names, so `--heartbeat-seconds` matches `heartbeat_seconds`.
- WP05 adds the MCP tools and their schemas, because they carry the program floors until then. Leave a clear place for it.
- No exemption list. Bare words such as "limit" are not setting names.

### T009 - Prove the test can fail

- Add cases that plant an admin command, a setting name and a hyphenated option, and expect a failure for each.

### T010 - Capacity help

- Stop pointing the capacity commands' help at project policy. Don't name the admin file there.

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

- Commands added later (`settings check`, `settings init`, `governance convert`, and those of missions B and C) each need a class. The test catches a missing one.
- If the import gate forbids the test's imports, use a test-only edge and record it.

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Try to get an admin name past the test through an option, a description or a schema enum.
2. Is there any allowlist in disguise?
