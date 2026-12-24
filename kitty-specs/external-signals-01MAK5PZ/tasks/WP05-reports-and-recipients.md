---
work_package_id: WP05
title: 'Reports: levels, order and who is told'
dependencies:
- WP02
- WP03
- WP04
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-005
- FR-006
- FR-008
- FR-010
- FR-011
- FR-013
- FR-023
- NFR-002
- C-001
- C-002
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on kitty/mission-external-signals-01MAK5PZ for feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
subtasks:
- T021
- T022
- T023
- T024
- T025
agent: claude
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/
create_intent:
- internal/manager/signals.go
- internal/manager/signals_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/manager/signals.go
- internal/manager/signals_test.go
- internal/manager/api.go
- internal/membership/presence.go
- internal/membership/presence_test.go
- internal/api/wire.go
- internal/api/wiring_test.go
role: implementer
tags: []
---

# WP05: Reports: levels, order and who is told

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

**HOLD:** building starts only when the project lead says so.

## Objective

A report changes the stored level correctly, and the right sessions are told in the same transaction.

**Done when:** every rule in "Applying a report" and "Sending a level" has a test, and the contract vectors that need no timer pass.

**Requirements:** FR-001, FR-002, FR-003, FR-005, FR-006, FR-008, FR-010, FR-011, FR-013, FR-023, NFR-002, C-001, C-002
**Depends on:** WP02, WP03, WP04

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `data-model.md`, sections "Applying a report", "Sending a level" and "Invariants". They are the specification for this package
- `contracts/signals.md`, section `signal.emit`
- `internal/manager/ladder.go` and `publish.go`: how manager selects a lead and publishes

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP05 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T021 - One reconcile function

- Reports, timers, lead arrival and start-up all go through one function that takes the record, the current time and what happened. It decides what to send; one other function sends it and saves the record.
- WP06 calls the same function for timers. Shape it for that now: no rule may exist in two places.
- Keep the decision free of the store where practical, so the sequences below can be table tests.

### T022 - The emit operation

- `signal.emit`: producer credential, local-only, no retry key.
- Check in this order: type is on (`type_not_configured`); credential covers the type (`type_not_issued`); report order (`out_of_date`); then apply.
- Order: refuse a report over 120 seconds old, over 60 seconds ahead, or older than the newest applied. Ignore a stored time that is later than the server's clock, or a clock set back after a reboot would block a `clear`.
- The deadline time is the observed time plus the given seconds, so a retry can't move it.
- An `urgent` with under 600 seconds left is applied and flagged `short_warning`.
- Answer as the contract says: `ok` when something changed, `unchanged` when not. An unchanged report writes nothing unless the expiry moves by 60 seconds or more.

### T023 - Levels

- Up is sent at once. Down starts settling. The same level cancels settling.
- While settling, remember the highest level reported since the drop began, and keep the original due time.
- `clear` with nothing open changes nothing. `clear` from `unknown` settles.
- A deadline at least 60 seconds earlier than the one last sent is sent again. A later deadline is recorded, not sent.

### T024 - Who is told

- Add one membership read: every session that hasn't left or retired, with its project and role. Existing reads leave out away sessions.
- Apply the policy table. The lead step ends at the earlier of now plus the setting, and the deadline minus 300 seconds. If that isn't after now, tell the seats at once.
- Everyone already told hears every later message, unless they left or retired.
- One message for the lead and one for the seats of each project, because the wording differs.
- The lead is chosen with the existing live-lead lookup. Don't write another lead check; a gate forbids it.

### T025 - Sequences

Table tests with the injected clock. Each states who hears what, and who doesn't.

- A report every minute with a deadline that drifts by a few seconds: one message.
- The same with a deadline that gets 60 seconds worse: a second message.
- `urgent`, `notice` sent after settling, `urgent` again: both `urgent` messages are sent.
- Twenty flips inside the settling time, for each pair of levels: at most one message per level.
- Three projects: a live lead, a lead that is away, and no lead at all.
- Work, leases, stalls, waits and commitments are byte-identical before and after an episode.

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

- The largest logic in the mission. Keep to the rules in `data-model.md`. If one seems wrong, stop and report; don't adjust it quietly.
- `internal/manager/api.go` also feeds the sweep. WP06 builds on this package, so land the interfaces here.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Run through the sequences by hand from `data-model.md`, then compare with the tests.
2. Find a session that should hear and doesn't.
3. Can a producer cause unbounded writes or messages in normal use?
