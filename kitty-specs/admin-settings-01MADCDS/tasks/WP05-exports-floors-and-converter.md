---
work_package_id: WP05
title: Export version 3, program floors and the converter
dependencies:
- WP04
requirement_refs:
- FR-019
- FR-023
- FR-024
- FR-025
planning_base_branch: feat/admin-settings
merge_target_branch: feat/admin-settings
branch_strategy: Planning artifacts for this mission were generated on feat/admin-settings. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/admin-settings unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-admin-settings-01MADCDS
base_commit: 97e8a5bec8e5b70c1c10981401548050490fc6a0
created_at: '2026-12-22T10:47:39.642011+00:00'
subtasks:
- T022
- T023
- T024
- T025
- T026
phase: Phase B - after the rebase
history:
- at: '2026-12-21T23:25:02Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent:
- internal/governance/convert.go
- internal/governance/convert_test.go
- internal/cli/governance_convert.go
- internal/cli/governance_convert_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/governance/shapes.go
- internal/governance/shapes_test.go
- internal/governance/publish.go
- internal/governance/publish_test.go
- internal/governance/programs.go
- internal/governance/programs_test.go
- internal/governance/project.go
- internal/governance/project_test.go
- internal/governance/digest.go
- internal/governance/digest_test.go
- internal/governance/source.go
- internal/governance/source_test.go
- internal/governance/exceptions.go
- internal/governance/exceptions_test.go
- internal/governance/convert.go
- internal/governance/convert_test.go
- internal/api/pipeline.go
- internal/api/pipeline_test.go
- internal/cli/governance_convert.go
- internal/cli/governance_convert_test.go
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# WP05: Export version 3, program floors and the converter

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** do not start until mission C is on `main`, the orchestrator has brought `main` into this mission's branch, and the lead has confirmed the store format number.

## Objective

Exports and program configuration no longer carry admin settings, and an operator can convert an old export locally.

**Done when:** A version 2 export is refused with every obsolete member; the named command converts it; planning and publishing the result succeeds.

**Requirements:** FR-019, FR-023, FR-024, FR-025

## Context

Read first. Mission files are under `kitty-specs/admin-settings-01MADCDS/`; where the plan and the design differ, the plan wins.
- AD-8 (digests) and AD-11 in `plan.md`
- `internal/governance/programs.go`: `digestOf(req)` includes floors today
- `internal/api/pipeline.go`: where the shape check runs

## Branch Strategy

- **Planning base and merge target**: `feat/admin-settings`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main` or to the mission branch.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP05 --agent claude --mission admin-settings-01MADCDS`

## Subtasks

### T022 - Export version 3

- Remove `expiry`, `roles[].limit` and `roles[].capacity` from the export and policy shapes. Keep mission C's repo list, in the approval digest only.
- Map stored version 3 explicitly to digest version 1 or 2, so live exceptions stay in the digest.

### T023 - Programs without floors

- Remove `floors` from the shape and the record. The digest input carries an explicit format tag, so a new digest can never equal one from before the cutover.
- Then extend the surface test in `internal/wake/surface_test.go` (owned by WP02; record the edit) to the MCP tools and their schemas. Until now they carried the floors. Prove that a planted setting name fails it.

### T024 - Refuse obsolete members

- Before the shape check on `governance.plan`, `governance.publish` and `program.configure`, list every obsolete member by pointer in one `admin_setting_in_export` refusal.
- A publish that committed before the cutover and is retried after it is refused, not replayed.

### T025 - Converter

- `agent-bus governance convert --export-file <F> --out <G> [--root <R>]`, operator class, local only. It accepts versions 1, 2 and 3 and lists dropped pointers. With `--root` it compares them with the admin file.
- `cli` can't import `governance`, so inject the converter from `cmd/agent-bus`. Create the output file only if it doesn't exist.

### T026 - Commands in refusals

- The CLI adds the convert command from `--export-file`, shell-quoted. Over 300 characters it goes in `data.command`. An `--attempt` retry has no file name and gets the command without a path.
- An approval from before the cutover is refused `approval_stale` with `agent-bus governance plan --export-file <G>`. That command has no `--project` option.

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

- The registry entry goes in `internal/cli/commands.go` (owned by WP02; record the edit).

## Definition of Done

- Every subtask is done and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, and anything not checked.

## Review Guidance

Reviewer: Codex `gpt-6.2-astra` at high, read-only. The implementer never reviews its own work. Record the models used and the date.

1. Can a converted export publish anything other than the old team rules?
2. Can any digest from before the cutover equal a new one?
