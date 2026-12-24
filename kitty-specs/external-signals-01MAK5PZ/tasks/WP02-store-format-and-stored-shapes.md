---
work_package_id: WP02
title: Store format step and stored shapes
dependencies:
- WP01
requirement_refs:
- FR-004
- FR-013
- FR-015
- C-003
- C-004
- C-006
- NFR-003
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-external-signals-01MAK5PZ
base_commit: 4e898b98b894152c833bb74362184e51e811480c
created_at: '2026-12-24T06:03:56.844244+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/migrate/step8.go
- internal/storage/migrate/step8_test.go
- internal/manager/signalrecord.go
- internal/manager/signalrecord_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/storage/**
- internal/core/**
- internal/messaging/messages.go
- internal/messaging/messages_test.go
- internal/identity/shapes.go
- internal/identity/shapes_test.go
- internal/manager/alerts.go
- internal/manager/signalrecord.go
- internal/manager/signalrecord_test.go
- internal/status/controller.go
- internal/status/types_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Store format step and stored shapes

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

The store can hold signals, producer credentials and signal alerts, and a store of the previous format migrates without losing anything.

**Done when:** a store written by the previous format's last build migrates, reopens and keeps every row; the frozen and live shapes agree; and one signal message can be published to several sessions in one transaction.

**Requirements:** FR-004, FR-013, FR-015, C-003, C-004, C-006, NFR-003
**Depends on:** WP01

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `research.md` R-06 and R-09, `data-model.md`
- `internal/storage/migrate/step.go`, `step6.go`, `step7.go` and `frozen.go`
- `internal/storage/migrate/testdata/format6`: the fixture pattern to copy
- `PublishAlert` in `internal/messaging/messages.go`

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP02 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T007 - Take the format number

- Rule (lead, 2026-12-24): whichever of this mission and the seat adoption mission reaches `main` first takes 8; the other takes 9. **Check `main` before starting.** If format 8 is there, merge `main` and take 9.
- Write the step so the number appears in `internal/storage/format.go`, the step's file name and registration, and the test pins, and nowhere else.
- Update the number pins: the store-meta schema, the migrate and reopen vectors, the install vectors, the two-part package fixture, the stub target, and the step-count tests. Leave literals that describe the 6-to-7 settings step alone.

### T008 - The step

- No row is rewritten. The step widens the credential kind and the alert inside stored messages, and adds the `manager/signals` family.
- Mark the family additive, so it may be absent until the first write. Add its key layout.
- The previous last step must now validate its own result, as steps 2 to 6 do. Only the last step is validated for it.
- Extend the expected family list in `families_test.go`.

### T009 - Migration tests

- Commit a fixture store written by the last build of the previous format, holding a pending delivery, an open work request, an alert message and each kind of credential. Record how it was made.
- Test: migrate and reopen; every row unchanged; a snapshot of the old format restores; a corrupt row is refused.
- Test that an older binary would refuse the new format as `migration_required`, never as corruption.

### T010 - The signal record and shared names

- `signalrecord.go`: the types, the stored shape and the family, exactly as `data-model.md` lists them. No behaviour here.
- `internal/core`: the alert's `signal` object, the three rule names, and their place in the deadline order: settled, then lead step, then expired, all after every existing rule.
- Check the alert's custom JSON encoding still omits absent members.
- Add the family to the status reads.

### T011 - Publish a signal message

- Add one method beside `PublishAlert` that takes a project, several recipients and a signal event, and returns the message and each delivery. `to` lists the recipients, so each of them is woken.
- Fixed wording comes from the table in `contracts/signals.md`, chosen by level, by whether the reader is a lead with a running lead step, and by whether a lead must pass the end on to its seats. No caller can supply text.
- Test every wording against that table, and that a second identical call creates a second message. Preventing repeats is the caller's job.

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

- The live and frozen shapes must match exactly, or `TestFrozenCurrentFormatMatchesLiveFamilies` fails.
- The size of `core` and `contract` together must equal its budget exactly.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Migrate the fixture yourself and compare the rows.
2. Can any stored shape accept a signal alert that the event schema refuses, or the reverse?
3. Is the number really in one place plus pins?
