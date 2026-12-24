---
work_package_id: WP01
title: Contracts, vectors and decision row D128
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-022
- FR-026
- C-003
- C-005
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-external-signals-01MAK5PZ
base_commit: ba02e2210d9ded98fb4b03146c6134740abafa04
created_at: '2026-12-24T05:02:38.235286+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/vectors/signals.json
- docs/design/slice-1-contracts/schemas/store/manager-signals.schema.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/**
- docs/design/slice-5-contracts/**
- docs/design/slice-6-contracts/**
- internal/contracttest/**
- internal/contract/**
- internal/schemacheck/**
- internal/wake/testdata/**
- internal/wake/tools.go
- internal/wake/tools_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contracts, vectors and decision row D128

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

The schemas, vectors, prose and row D128 describe the finished behaviour before any product code changes.

**Done when:** `go run ./cmd/contract-test validate` passes for every slice package, the gates under `internal/contracttest/gates` pass, and the completion note lists each new vector as red with the package that turns it green.

**Requirements:** FR-001, FR-002, FR-003, FR-004, FR-005, FR-022, FR-026, C-003, C-005
**Depends on:** none

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `contracts/signals.md`: every operation, refusal, alert member and vector this package must encode
- `data-model.md`: the stored record, field by field
- `research.md` R-02, R-06 and R-09
- `docs/design/slice-1-contracts/freeze.md`: how D108 (a new family and new rules), D109 (a new alert shape) and D124 were recorded
- `internal/contracttest/gates/frozen_fields_test.go` near line 925: how an earlier mission registered a new family

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP01 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T001 - Operation schemas

- Add request and response schemas for `signal.issue`, `signal.revoke`, `signal.emit` and `signal.status` under `schemas/http`, and the CLI responses under `schemas/cli`.
- `signal.emit` request: `type` (`power` only), `level` (`notice`, `urgent`, `clear`), `observed_at`, and `deadline_seconds` from 1 to 3600. The deadline is required with `urgent` and refused with the other two.
- Put shared shapes in `common.schema.json`: the signal view, the alert's `signal` object, and one project's progress.
- Every authenticated route lists `busy` as a possible refusal. A validator test enforces it.
- Add the four rows to the Transport table in `surfaces.md`, and state there that `signal.emit` is accepted only from the controller's own host.
- Widen the `kind` enum in the `identity.list` responses with `producer`.

### T002 - Alert and stored shapes

- `schemas/events/alert.schema.json`: add rule `external_signal`. It requires `signal` and `episode`, has `request: null`, and has no `delivery`.
- `level` is `notice`, `urgent`, `clear` or `unknown`. `deadline` is present only at `urgent`, `expires_at` only at `notice` and `urgent`, and `acknowledge_by` only for a lead whose lead step is running. Encode each with the file's existing `if/then` pattern.
- Mirror the alert in the stored message schema, and widen the stored credential `kind`.
- Add `schemas/store/manager-signals.schema.json` from the table in `data-model.md`, plus its row in the family table of `surfaces.md`.
- The MCP tool bundles embed the alert and envelope schemas. Regenerate `internal/wake/testdata/tool-schema-bundles.json` and stay within the bundle budget. If the budget fails, report the measured size instead of raising it.

### T003 - Closed lists in slice 5

- Add `manager/signals` to every ordered family list, with its `minItems`: controller status (HTTP and CLI), and the status, compact, logs, migrate-report, retention, snapshot and restore vectors.
- Add the four operation names and the three rules `signal_settled`, `signal_lead_step` and `signal_expired` to the log-line and status enums.
- Change these lists by script. Review the diff by category, not line by line.

### T004 - Vectors

- Write `vectors/signals.json` with the 14 vectors listed in `contracts/signals.md`. Move time with `set_time`; never sleep.
- Each vector asserts what each session's inbox holds **and** what sessions that shouldn't hear don't hold. A vector that checks only one side passes for the wrong reason.
- Give each vector one row in `contract-tests.md` and one line in the frozen ID list, in a block of its own at the end.
- Update the suite and vector totals in the package README.
- If the runner needs a producer actor, add it beside the existing operator and session actors. Add no new step type unless a listed vector can't be written without one; if so, say which.

### T005 - Prose and row D128

- In `surfaces.md`, describe reporting, the delivery policies, settling, expiry, the lead step, start-up behaviour and the refusal table. State that a repeat is identified by type, level and observed time, and why there is no retry key.
- Append row D128 at the end of the freeze table and pin it with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`. That run reports FAIL while it writes; run it again to check.
- If a gate objects to the number, stop and report. Don't renumber, and don't edit another mission's row.

### T006 - Pins

- Regenerate the slice-4b contract pins (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), and update the transport and schema counts in the validator tests.
- **Changing what an existing vector or test asserts goes to the lead first**, with the contract line that makes the old expectation outdated. Longer closed lists and widened enums are expected; list each one in the commit message.
- The store format number and its vector literals belong to WP02.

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

- Many pinned lists change at once. If a schema edit turns a Go test red that a later package owns, name it in the completion note. Never weaken the test.
- Another mission may add a freeze row first. Merge, keep both rows, and pin again.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Compare each schema with `contracts/signals.md` and `data-model.md`, member by member.
2. Does any vector pass on today's code? It should not.
3. Does any changed line in an existing vector hide a behaviour change?
