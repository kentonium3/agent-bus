---
work_package_id: WP05
title: End-to-end acceptance tests
dependencies:
- WP04
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- NFR-005
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/attach-adopt-race
merge_target_branch: feat/attach-adopt-race
branch_strategy: Planning artifacts for this mission were generated on feat/attach-adopt-race. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-adopt-race unless the human explicitly redirects the landing branch.
subtasks:
- T019
- T020
- T021
- T022
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/attach_wait_acceptance_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/api/attach_wait_acceptance_test.go
- internal/api/attach_acceptance_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - End-to-end acceptance tests

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

Prove the whole behaviour with the real server handlers, the real client and a running `attach`: a slow save keeps the wake channel, a stuck one is recovered with one command, and a real conflict still ends promptly.

## Context

Read the test plan in `plan.md`, the user stories in `spec.md`, and research R7. `internal/api/attach_acceptance_test.go` has the fixture: `newAttachAcceptance`, `startAttach` with `wake.AttachTiming`, `intercept`, `acknowledge`, `acknowledgeTool`, `mintReady` and `assertReady`. WP04 added a time unit to `AttachTiming`.

This package changes no production code. If a test finds a defect, stop and report it; the fix belongs to the package that owns the file.

## Rules for this work package

- `spec.md`, `plan.md`, `data-model.md` and `contracts/wake-wait.md` are ruled. Don't redesign. If one is wrong or can't be built, stop and report it.
- Lean: no new flag, no new dependency, no machinery for rare cases beyond what the plan names.
- Test first. Show each new test failing for the intended reason before the change, and quote that failure in your report. Tests marked "guard" pass before and after.
- Order tests by events, not sleeps. No real sleep longer than 1 second (NFR-005).
- Stay within `owned_files`. The only out-of-map edits allowed are the ones named here; give each a one-line reason in the commit body.
- Size caps in `internal/buildgate/gates_test.go` are measured. Run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note. Don't golf code to fit.
- Don't edit `kitty-specs/` or `.kittify/`.
- Never put a bearer, nonce or proof in output, logs, test failure messages or your report.
- A live bus runs on this host. Never run the installed `agent-bus`, contact a live bus, or open real credential files. Tests use temporary fixtures.
- Judge a test run by its exit code and every package line in a full log, never by truncated output.

## Subtasks

### T019: The slow acknowledgement (fails before this mission)

Every case follows the same event order: the bus commits the acknowledgement; a join poll gets the conflict; the old grace period passes and `attach` is still running with no local session; only then is the reply or the save released. The third step is the assertion that fails without the fix.

- The acknowledgement's reply is held: through the CLI, and through `attach`'s own tool.
- The local save is held.
- `attach` is restarted after the acknowledgement was sent.
- The role choice moves to intent B, and B commits while a poll for A is in flight.
- Join B starts with its own credential and commits while a poll for A is in flight, so the reply names joined B, and B's save is held past the grace period.

Each ends with the same process, the same nonce, and ready within 1 second of the save (NFR-001).

To show that the tests are real, turn off the wait in a scratch copy and record that each one fails with `state_conflict`.

### T020: Recovery by one command

The acknowledging process dies after the bus commits. `attach` sends one notification. Run the exact command from it. The same `attach` goes live, with 0 restarts (SC-002). Also: a replay whose result is uncertain returns to "needs action" and doesn't notify again.

### T021: Status, from outside

With `attach` running, `wake status --conversation C` reports the wait in both states (SC-003), then stops reporting it: after the session is saved, after the deadline, after the provider closes `attach`, and after `attach` dies without cleaning up. If WP01 left a vector out, this test covers that state; name it as the coverage list does.

### T022: Real conflicts and the whole mission

- For every T019 case, the same fixture with only the record removed, or with only its owner changed, ends with today's code and no later than today (SC-004).
- No bus request is sent during the wait.
- Distinct planted secrets appear in no notification, status answer, wait file or diagnostic (NFR-004).
- Run the new tests of the whole mission 20 times in a row on Linux and give the count (NFR-005). Then run the full suite.

## Test commands

```sh
go test ./internal/api/ -run 'AttachWait|RunningAttach' -count=20
go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/hygiene
go vet ./... && GOOS=windows go vet ./... && gofmt -l internal cmd
```

## Definition of Done

- [ ] Every T019 case is shown failing with the wait turned off, and passing with it on.
- [ ] Every "none reported" assertion is paired with a live one on the same fixture.
- [ ] 20 of 20 runs pass, and the full suite passes.

## Risks

- A test that passes on unfixed code because the session was saved inside the old grace period. Assert the event order, not the elapsed time.
- Slow CI runners, especially Windows. Use generous upper limits and exact event order.

## Reviewer guidance

Two points in this mission were never checked by a plan reviewer. The lead requires them first in every review (plan, "Review brief"):

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until the record is finished, so a restart after expiry expires at once and never starts a second wait.

For this package: check that each point has an end-to-end test that fails when the behaviour is broken, and that the T019 tests can't pass without the wait.

## Branch Strategy

Planning ran on `kitty/mission-attach-adopt-race-01MADDFZ`. Completed changes merge into `feat/attach-adopt-race`. Each lane gets one worktree, allocated from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP05 --agent claude --mission attach-adopt-race-01MADDFZ`
