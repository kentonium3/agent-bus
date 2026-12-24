---
work_package_id: WP03
title: Delivery policy in the admin settings
dependencies: []
requirement_refs:
- FR-006
- FR-007
- C-007
- NFR-005
- SC-004
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-external-signals-01MAK5PZ
base_commit: 7bd7e15d28c732ec72c5ebac48a5ec2d3674ed7c
created_at: '2026-12-24T05:02:49.616922+00:00'
subtasks:
- T012
- T013
- T014
- T015
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/adminsettings/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/adminsettings/**
- internal/governance/settings.go
- internal/governance/settings_test.go
- docs/operator/admin-settings.md
role: implementer
tags: []
tracker_refs: []
---

# WP03: Delivery policy in the admin settings

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

The admin can turn a signal type on and choose who hears each level, and mistakes are reported like any other settings mistake.

**Done when:** `"signal_delivery": {"power": {}}` resolves to the two defaults, each policy can be set, and every invalid form is reported with its place and reason.

**Requirements:** FR-006, FR-007, C-007, NFR-005, SC-004
**Depends on:** none

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `data-model.md`, section "Settings"
- `internal/adminsettings/settings.go` and `validate.go`
- `internal/governance/settings.go`: how manager reads a setting today

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP03 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T012 - The group

- Optional group `signal_delivery`, keyed by type. The only type is `power`. An unknown type or level is `unknown_member`.
- Each level has `deliver`: `leads`, `all` or `leads_then_seats`. `clear` isn't configurable, because it goes to everyone who was told.
- `lead_step_seconds` is 30 to 300, and allowed only with `leads_then_seats`.
- `notice` can't use `leads_then_seats`, because it has no deadline to work back from.
- The file stays at schema version 1. A file without the group is valid and leaves every type off.

### T013 - Defaults and lookup

- Defaults when a type is on: `notice` is `leads`; `urgent` is `leads_then_seats` with 120 seconds.
- Kent chose the `urgent` default on 2026-12-24. Keep it in one constant, and have the tests read that constant except for the one test that states the value.
- One lookup returns the policy for a type and level, whether the type is on, and where each value came from. A new root's default file doesn't mention signals.

### T014 - Reach manager through governance

- Governance hands the policy to manager through a narrow method. Only governance may import `adminsettings`; the import gate enforces it.
- Add the setting names to `Names()`, so the everyday-surface scan covers them. Check that the scan still passes.

### T015 - Check command and guide

- The local check command prints the effective policy for each level with its source.
- Add the group to `docs/operator/admin-settings.md`: the example, what each policy means, and one sentence on the trade-off. Link to the signal guide that WP08 writes.
- Test: snapshot and restore already carry the settings file. One test shows the group survives both.

## Tests

- Tests are required. For each behaviour, write the test first and see it fail.
- Drive time with the injected clock. Never sleep in a unit test.
- Before handing over: `gofmt -l .` prints nothing, and `go vet ./...`, `go build ./...` and `go test ./...` pass. If a contract vector is still red, name the package that turns it green.
- Run the vector gate for every slice whose behaviour changed.
- Raise a size cap in `internal/buildgate/gates_test.go` only by the measured amount, with the reason in the row. That edit is expected in every code package; record it.

## Rules

- Stay within `owned_files`. For a small edit elsewhere, record one line with `spec-kitty agent tasks add-history`.
- Changing what an existing test or vector asserts goes to the lead first, with the spec or contract line that makes the old expectation outdated.
- Scratch roots only. Never touch a live bus root, controller or service, or any token, key or bearer file. Never use `--operator-approved`.
- This repository is public. Use synthetic data and placeholder hosts, and no bare issue numbers in code or docs.
- No new dependency, message kind, refusal code or compatibility path.
- If spec-kitty behaves unexpectedly, stop and report the exact command and error.
- Run heavy commands at nice 19 on at most 16 processors.

**Review bar (Kent), quote it verbatim in every reviewer brief:** "Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b)."

## Risks

- The settings encoder must write the group back unchanged, or a migration or restore would drop it.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Try each invalid form and read the report as an admin would.
2. Is the default in exactly one place?
3. Can a setting name reach the skill, the MCP tools or default help?
