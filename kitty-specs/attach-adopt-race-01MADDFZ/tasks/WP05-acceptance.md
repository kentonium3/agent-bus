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
base_branch: kitty/mission-attach-adopt-race-01MADDFZ
base_commit: 23761356b6e20e39b010f28bce1e8907e222f5e9
created_at: '2026-12-22T08:44:32.529320+00:00'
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

## The four points reviewers check first

1. A reply that names a different, already joined intent: `attach` waits on it only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

Each needs an end-to-end test here. For 3 and 4, turn the rule off in a scratch copy, see the test fail for that reason, and quote the failure.

## Subtasks

### T019: The slow acknowledgement (fails before this mission)

Every case follows the same event order: the bus commits the acknowledgement; a join poll gets the conflict; the old grace period passes and `attach` is still running with no local session; only then is the reply or the save released. The third step is the assertion that fails without the fix.

The fixture needs two additions, because `intercept` runs **after** the real handler has computed the reply, and a request is marked complete before the client has its reply:

- a barrier **before** the handler, so that a poll for A can be held while B commits and is then answered with B's state;
- evidence that the client has received the conflict, before the old grace period is counted.

Assert the reply's code, intent and state in each case, so that a test can't pass on a different reply from the one it names.

- The acknowledgement's reply is held: through the CLI, and through `attach`'s own tool.
- The local save is held, with its own barrier after the reply has arrived. Holding the HTTP reply doesn't test this.
- `attach` is restarted after the acknowledgement was sent.
- The role choice moves to intent B, and B commits while a poll for A is in flight.
- Join B starts with its own credential and commits while a poll for A is in flight, so the reply names joined B, and B's save is held past the grace period.

- The seven combinations in research R7, with a 2.5-second delay in scaled time. Reply delayed: `requirement_drop`, `approval_after_demotion`, `role_selection_hands_off_pin`. Save delayed: the same three and `slot_loss_and_same_scope_offer`. These are what SC-001 counts.

Each ends with the session adopted by the same process. Measure the 1-second pick-up from the moment the session is saved (NFR-001), not with `mintReady`, whose budget starts earlier and is longer.

What to expect for the nonce depends on what this process has shown:

- it showed a nonce: that nonce still confirms the channel, and `attach` goes ready. This includes a process that showed A's instructions and then adopts B's session without showing B's. Test that case by name;
- it showed none, as after a restart: prove that it survives the grace period and adopts the session, then confirm the channel in the normal way.

To show that the tests are real, turn off the wait in a scratch copy. Each must fail because `attach` exits before the save, with the original reply's code. That is not always `state_conflict`: a poll for A answered with joined B can be `choice_required`.

### T020: Recovery by one command

The acknowledging process dies after the bus commits. Use a real child process and kill it: the fixture's `acknowledge` calls the client directly, so it can't show that the operating system frees a dead process's lock. `attach` sends one notification. Run the exact command from it, through the real CLI argument parser. The same `attach` goes live, with 0 restarts (SC-002). Also: a replay whose result is uncertain returns to "needs action" and doesn't notify again.

### T021: Status, from outside

With `attach` running, `wake status --conversation C` reports the wait in both states (SC-003), then stops reporting it: after the session is saved, after the deadline, after the provider closes `attach`, and after `attach` dies without cleaning up (a killed child process). See it reported first on the same fixture each time.

While it waits, read the bytes of the wait file that `attach` wrote and validate them against the schema WP01 published (P2). A reader and a writer that share the same wrong field name would pass every other test.

Then, with the record still unfinished, start `attach` again after the provider closed it, and again right after an expiry. Make the saved deadline differ from the fallback, and check that the restart uses the saved one. An expired one ends at once.

Also end to end: a restart that learns a later real deadline still ends at the saved one, and the A, B, A case from point 4.

### T022: Real conflicts and the whole mission

- For every T019 case, the same fixture with only the record removed, or with only its owner changed, ends with the original reply's code, today's terminal report, and no later than today (SC-004).
- No bus request is sent during the wait.
- The fixture's real bearer, nonce and proof values appear in none of the new outputs: the wait notification, both status answers, the wait file and the expiry diagnostics (NFR-004). Leave out the existing enrolment prompt, which shows the nonce on purpose. A failure message must not print the value.
- Run every new test of the mission 20 times in a row on Linux, in the platform, cli, wake, contract and api packages, and give the count for each (NFR-005). That includes WP01's new contract check, and the new vectors **run** 20 times against the test binary: `validate` only reads them. Use the run command in `.github/workflows/ci.yml`, limited to the new vector IDs if the tool can do that. Then run the full suite. The Linux, macOS and Windows results come from the pull request, and the orchestrator records them.

## Test commands

```sh
go test ./internal/api/ -run 'AttachWait|RunningAttach' -count=20
go test ./internal/platform/ -run 'LockHeld' -count=20
go test ./internal/cli/ -run 'EnrollRecover|Unfinished|AttachWait|WakeStatus' -count=20
go test ./internal/wake/ -run 'AckWait|Pin|Mint' -count=20
go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-4a-contracts
go run ./cmd/contract-test validate docs/design/slice-4-contracts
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

The lead requires these four points first in every review (plan, "Review brief"):

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

For this package: check that each point has an end-to-end test that fails when the behaviour is broken, and that the T019 tests can't pass without the wait.

## Branch Strategy

Planning ran on `kitty/mission-attach-adopt-race-01MADDFZ`. Completed changes merge into `feat/attach-adopt-race`. Each lane gets one worktree, allocated from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP05 --agent claude --mission attach-adopt-race-01MADDFZ`
