---
work_package_id: WP06
title: Timers, lead arrival, start-up and status
dependencies:
- WP05
requirement_refs:
- FR-009
- FR-012
- FR-014
- FR-015
- FR-016
- FR-022
- NFR-001
- NFR-003
- SC-001
- SC-002
- SC-003
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-external-signals-01MAK5PZ
base_commit: 555b0376ed700f316882ae2a2863fa16c500b81d
created_at: '2026-12-24T08:48:50.629009+00:00'
subtasks:
- T026
- T027
- T028
- T029
- T030
- T031
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/
create_intent:
- internal/manager/signaltimers.go
- internal/manager/signaltimers_test.go
- internal/manager/signalstatus.go
- internal/manager/signalstatus_test.go
- internal/api/signal_restart_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/manager/signaltimers.go
- internal/manager/signaltimers_test.go
- internal/manager/signalstatus.go
- internal/manager/signalstatus_test.go
- internal/manager/ladder.go
- internal/manager/publish.go
- internal/manager/publish_test.go
- internal/manager/sweeper.go
- internal/manager/sweeper_test.go
- internal/manager/catchup.go
- internal/manager/catchup_test.go
- internal/api/observe.go
- internal/api/observe_test.go
- internal/api/signal_restart_test.go
- internal/identity/api.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: Timers, lead arrival, start-up and status

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

Seats are told when a lead doesn't take charge, lower levels settle, silence expires, and none of it is lost or repeated across a restart.

**Done when:** every timed rule and start-up case has a test, `signal.status` matches the messages sent, and all vectors in `signals.json` pass.

**Requirements:** FR-009, FR-012, FR-014, FR-015, FR-016, FR-022, NFR-001, NFR-003, SC-001, SC-002, SC-003
**Depends on:** WP05

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `data-model.md`, section "Timed rules", and the paragraphs after it on settling, downtime and lead arrival
- `internal/manager/sweeper.go` and `catchup.go`: deadlines are applied one instant at a time, in order
- `internal/api/run.go` near line 266: the start-up order
- `research.md`, "Post-plan review": four of its findings land here

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP06 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T026 - The three timers

- `signal_settled`, `signal_lead_step` and `signal_expired`, through manager's existing due and apply functions.
- Every apply must write, or the sweep repeats it for ever.
- The lead step isn't due while a drop is settling. If the drop is sent, the step ends. If the level goes back up, the step resumes, at once if its time has passed.

### T027 - The lead step

- At its end, read the lead's delivery. If it is acknowledged, and that lead was live at the end of the step, the project becomes `lead_directing`.
- Otherwise tell every session of the project that hasn't been told, live or away.
- If the deadline has already passed by the current time, end the step and tell nobody.
- After expiry or a settled drop, no lead step may still be pending.

### T028 - A lead arrives

- Use the existing arrival hook, which covers new joins, restarts and returns from away.
- At `notice`, `urgent` or `unknown`, tell a lead that hasn't been told, and add it to those told, so it hears the end too.
- `waiting_lead` becomes `lead_told`. A running lead step keeps its end time and now watches this lead's delivery.
- A lead that comes back and was already told hears nothing twice.

### T029 - Start-up and restarts

- Start-up already runs whatever fell due, in time order. Don't add a second path.
- Tests with a real store, stopped and reopened:
  1. `urgent`, a silent lead, stop before the step ends, start an hour later: no session is sent an `urgent`; everyone told hears `unknown` once.
  2. `clear` reported, stop while it settles, start later: `clear` is sent, not `unknown`.
  3. Restart in the middle of a lead step: the step ends at its original time.
  4. Stop before and after each commit of an episode: nothing lost, nothing sent twice.

### T030 - Expiry

- `notice` expires 4 hours after the newest report, and `urgent` 15 minutes after its deadline.
- Send `unknown` once. Keep the list of those told, so a later `clear` reaches all of them, after settling.
- Test a lead that is replaced after expiry: the new one hears `unknown`, and then the `clear`.

### T031 - Status

- `signal.status` (operator credential, a read): signals with each project's stage and each told session's delivery; the types that are on with their policy; and producer credentials with `valid` and the reason when not.
- Identity supplies the producers through a narrow read. It returns no hash.
- Test the output against the messages sent, at each step of the main sequence.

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

- At start-up the current time and the time of the rule being applied differ. Use the rule's own time for whether the lead was live, and the current time for whether the deadline has passed.
- Sweep order changes can move existing vectors. If an existing expectation moves, stop and ask the lead.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Take each finding under "Post-plan review" and show the test that would catch it.
2. Look for a path where a timer is due and its apply writes nothing.
3. Can a session hear `unknown` or `clear` without ever having been told of a danger? Only a lead who arrived may.
