---
work_package_id: WP04
title: The wait in attach
dependencies:
- WP03
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-009
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-003
- C-005
planning_base_branch: feat/attach-adopt-race
merge_target_branch: feat/attach-adopt-race
branch_strategy: Planning artifacts for this mission were generated on feat/attach-adopt-race. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-adopt-race unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-adopt-race-01MADDFZ
base_commit: 9d4af47de9e6f4d71a16f215197273e75a6e6c3f
created_at: '2026-12-22T06:40:49.131679+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/ack_wait.go
- internal/wake/ack_wait_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/wake/supervisor.go
- internal/wake/attach.go
- internal/wake/ack_wait.go
- internal/wake/ack_wait_test.go
- internal/wake/pin_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - The wait in attach

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

When the bus reports a conflict on the first join and this conversation's own acknowledgement is unfinished, `attach` keeps waiting, picks up the saved session, and says when action is needed. Every other conflict ends as it does today (agent-bus#260).

## Context

Read `plan.md` section 3 in full: it gives the exact order of steps. Also `data-model.md` and `contracts/wake-wait.md`.

In `internal/wake/supervisor.go`:

- the `case mintConflict(reply, joined):` branch of `join` calls `waitForMint(ctx, s.second)`, a grace of about 1 second, then returns the conflict or falls through to pin adoption;
- `mintConflict` accepts three reply forms: `state_conflict`; `choice_required` with a joined intent and no session; `forbidden` with capability `base`;
- `promote` saves the session **before** `settle` removes the record. That is why reading the conversation again after the record disappears can't miss a session.

D106 bounds only the handshake, which is over before `join` runs (C-005). Put the new code in `ack_wait.go` and keep the change to `join` small.

## Settled by WP01 and WP02 (added 2026-12-22)

- The lookups are `(*cli.Local).UnfinishedAcknowledgement(conversation, origin, intent)` (newest match) and `(*cli.Local).UnfinishedAcknowledgementAttempt(ref, conversation, origin)` (one exact record; compare its `Intent` yourself). Both return `UnfinishedAck{Attempt, Intent, Created, LockHeld, Command}`, found, and an error. `LockHeld` false means the record was read as unfinished both before and after the probe.
- The newest-match lookup can refuse with `busy` when records keep finishing under it. That means "look again", never "no record" and never the end of the wait.
- **Changed (lead, 2026-12-22, reply to m-zq9trttjixg0ilcvc9cjw7j30q):** a `saving` answer carries `agent-bus wake status --conversation <C>` as its next command, never null. This replaces every earlier line that says `saving` has no command. `needs_action` keeps the replay command. If the wait file changes at all during the second check of `wake status`, the answer is `saving`.
- A malformed wait file is `record_corrupt` with `data.role` `attach`; an unsafe one is `unsafe_location` with the same role.
- The second between the two lock checks is real elapsed time. The contract harness runs with a logical clock that doesn't advance by itself, so don't measure it with the clock used for deadlines.
- WP01's vectors `wake-status-ack-needs-action` (slice 4a) and `wake-status-ack-saving` (slice 4) must pass once this package is in. Run them with the real harness and report the result.
- `cli.AckWaitState` needs the whole unbroken run of free observations, long enough to span a second. Keeping only the last two quarter-second polls would leave the wait in `saving` for ever. Give it real times, not the deadline clock.
- A `state_conflict` that names the current intent as cancelled is handled before the wait, as today. Never wait on a cancelled intent.
- At expiry the replay command takes the place of the catalogue next step, in the final notification's `next_step` and on stderr.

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

- `attach` never sends or replays an acknowledgement, and never writes the journal (C-002).
- Out-of-map edit allowed: the `wake` row in `internal/buildgate/gates_test.go`.

## The four points reviewers check first

1. A reply that names a different, already joined intent: `attach` waits on it only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

Each needs its own test here. For 3 and 4, turn the rule off in a scratch copy, see the test fail for that reason, and quote the failure.

## Subtasks

### T013: Which intent is the conflict about?

Work out the effective intent before waiting:

- **The reply names another intent that is already joined**, and this machine has both a pending join and an unfinished acknowledgement for exactly that intent: use it as the pin and wait. If either is missing, no long wait.
- **The reply names any other intent:** no long wait. Today's 1-second grace and pin adoption run unchanged.
- **The reply names the pin, or no intent:** read the conversation. If it has a newer pending intent, adopt it with `AdoptJoinCandidate`, as the loop already does before a poll, and use it as the pin.

### T014: The wait

Every quarter second (`s.second/4`), in this order:

1. Read the conversation. A saved session is returned as adopted, keeping the policy and the last nonce this process showed, whichever intent it was shown for. That is how `join` works today.
2. Look up the unfinished acknowledgement for the pin. If there is none, read the conversation once more and return a session if it is there. Otherwise, if a record was seen before, or 1 second has passed since the conflict, return the original reply.
3. If the deadline has passed, first make sure the file holds this intent, record and deadline, with `waiting` false, then end as expired. Without this, a deadline that has already passed at the first look is lost, and a restart begins a second wait.
4. Write the wait file if the intent, the record, the deadline or `waiting` changed. `waiting` counts: after a restart, the record and deadline can be the same while it is still false.
5. Check for "needs action" (T016).

The first look must not delay today's result: with no record, `attach` still stops about 1 second after the conflict (NFR-002). A lookup or file error ends the wait with that error; it is never "no record". No bus request is sent during the wait (NFR-003).

### T015: The deadline and the file's life

Use the first source available:

1. the intent deadline in the conflict reply, if it names the pin;
2. the deadline `join` already tracks, if it is for the pin;
3. the deadline saved in the wait file for the **same join intent**, even if it has passed;
4. the record's creation time plus 1800 seconds.

**A saved deadline only moves earlier.** If the file holds one for the same intent, use the earlier of it and the source chosen above. A different intent starts fresh and replaces the file: this is an accepted limit (spec, Limits), so don't build a file per join.

- Right after `attach` takes the conversation lock, set `waiting` to false if a file exists, or delete the file if no unfinished acknowledgement remains for its intent. This covers a record that was finished while no `attach` ran, and an `attach` that starts with a saved session and never enters the join loop.
- **Start the 60-second handshake timer first, straight after the lock, as today.** The file work must not extend D106 (C-005).
- Set it to true while waiting, and to false when the wait ends for any reason, including a provider that closes.
- Delete the file only when no unfinished acknowledgement remains for its intent (WP02's newest-match lookup answers this). If another remains, move the file to that record and keep the deadline. A session can be adopted just before the record is removed, so the clean-up at the next start covers that case.
- An unreadable file at startup is reported when the wait needs it. It must not stop an `attach` that has a saved session. After an expiry or a provider exit it stays, so a restart finds the same deadline and can't start a new 1800-second wait.

At expiry the code is `state_conflict`, as in `expiredJoin`. The terminal channel report and the stderr line name the replay command instead of the general next step. Other `state_conflict` exits keep today's text exactly.

### T016: "Needs action" and the notification

Use the shared decision function from WP03. Don't write a second one. Read the record again just before notifying.

Send the notification in `contracts/wake-wait.md` once per record in one `attach` process, from its own goroutine with a time limit, as the confirmation prompt is. A provider that stops reading must not delay the pick-up. A line the writer accepted is never sent again; only one it didn't accept is retried (`post` returns both facts). Write the same text to stderr once.

### T017: A time unit for tests

`MainWithTiming` always uses a real second, so moving the test clock doesn't move the grace period. Add a unit field to `AttachTiming`, where zero means one second. WP05 needs it. Fix the comment above `AttachTiming` if it is attached to the wrong declaration.

### T018: Tests in `internal/wake`

Use `startBus`, `startPeer` and a scaled second. For the tests that fail today, the order is: the conflict arrives; the old grace period passes and `attach` is still running; only then is the session saved.

- The session is saved late, for each of the three `mintConflict` reply forms: same process, same nonce, adopted.
- The same three with no record (guard): same code, no later than today, and the same channel text, `meta` and stderr as before the change.
- The first read of the conversation finds nothing; then the session is saved and the record removed before the lookup. It must be adopted at once. This is the only test that proves the second read.
- A record for another conversation or another intent (guard). Both an old and a new intent on disk.
- T013: the reply names joined B, with B's pending join and record, with only one of them, and with neither; the pin moves to B while a poll for A is in flight; the reply names a different, unjoined intent (guard).
- Each of the four deadline sources. At expiry, the channel report and stderr each name the exact replay command.
- The deadline has already passed at the first look, and the fallback would still be in the future: this `attach` and the next one both expire at once.
- Restart after an expiry: expires at once. Restart after the provider closed: same deadline, and `waiting` is true again.
- The file holds the fallback deadline, and a restart learns a later real one: the saved one still ends the wait. Also with a saved deadline that has already passed. And the reverse: a restart that learns an **earlier** real one uses that, so always keeping the saved value fails too.
- Records A and B for the same intent, with A's saved deadline earlier than its fallback: B replaces A, finishes without a session, and `attach` restarts with a plain conflict. It waits on A until the saved deadline, no longer.
- Two intents: X has a saved deadline, Y replaces the file and ends without a session, and `attach` goes back to X. The wait ends at X's real expiry when it is known, including one later than the fallback, and otherwise 1800 seconds after X's record was created. Restarting again doesn't move it later (the accepted limit).
- Startup with a file for which no unfinished acknowledgement remains, with and without a saved session: the file is gone. For the handshake bound (D106), hold the startup file work until after the scaled deadline: `attach` must still time out, counted from when it took the lock. A fast file read would pass even if the timer started late or nothing could act on it.
- The record finishes with no session after the grace period: original reply.
- Lock held; free once; free twice; free, held, then free; a new record after a notification.
- Notification delivery, both outcomes of `post`: a line that was not accepted is sent again; a line accepted but written late is delivered exactly once. Check the delivered notice in full, not only that one arrived: its exact content, and all four `meta` values (`code`, `conversation`, `deadline`, `command`). One stderr line either way, with the same text. A provider that stops reading doesn't delay the pick-up.
- An unreadable record, and an unreadable wait file.
- The bus request count doesn't change during the wait.

## Test commands

```sh
go test ./internal/wake/ -run 'AckWait|Pin|Mint' -race -count=20
go test ./internal/wake/ ./internal/cli/ ./internal/api/ ./internal/buildgate/ -count=1
go vet ./... && GOOS=windows go vet ./internal/wake/ && gofmt -l internal
```

## Definition of Done

- [ ] Every test marked as failing today was seen failing for the intended reason.
- [ ] Existing wake tests pass unmodified, except where the plan changes the text at expiry.
- [ ] Removing the second conversation read, the intent match, the saved deadline, the file write at expiry or the second lock check each makes a test fail.

## Risks

- Hiding a real conflict behind a long wait. Every long wait needs a matching record.
- Blocking the wait on a provider that has stopped reading.

## Reviewer guidance

The lead requires these four points first in every review (plan, "Review brief"):

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

For this package these are the main review. Trace each through the code and its tests. Then check that a real conflict is never slower than today, that no path sends an acknowledgement, and that a session saved at any moment is picked up.

## Branch Strategy

Planning ran on `kitty/mission-attach-adopt-race-01MADDFZ`. Completed changes merge into `feat/attach-adopt-race`. Each lane gets one worktree, allocated from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP04 --agent claude --mission attach-adopt-race-01MADDFZ`
