# Implementation Plan: Attach survives a slow acknowledgement

**Branch**: `kitty/mission-attach-adopt-race-01MADDFZ` (target `feat/attach-adopt-race`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/attach-adopt-race-01MADDFZ/spec.md`

File references are to `main` at `080b8822`. They are rechecked after attach-bounds (D106) merges, before tasks start. Rechecked 2026-12-21 on `main` at `7796d25c`, after attach-bounds and the fix for #270 merged: the design still fits, and the code it changes in the join loop is unchanged.

## Summary

When the bus reports a conflict on the first join, `attach` looks for this conversation's unfinished acknowledgement in the client's existing attempt journal. If there is one, it waits for the saved session instead of giving up after 1 second. It checks the attempt's lock to tell "saving" from "needs action", sends the replay command once when action is needed, and leaves a small local record so `wake status` can show the wait. The server does not change.

## Technical Context

**Language/Version**: Go 1.27.4
**Primary Dependencies**: Go standard library and the existing `golang.org/x/sys`. No new dependency.
**Storage**: Owner-only files in the client state directory. Existing: `attempts/<ref>.json` and the attempt lock. New: `attach/<C>.wait`.
**Testing**: `go test`: unit tests in `internal/platform`, `internal/cli` and `internal/wake`; acceptance tests in `internal/api`; contract vectors. Delays are forced in process.
**Target Platform**: Linux, macOS and Windows clients
**Project Type**: single Go module
**Performance Goals**: session picked up within 1 second of the save; 0 bus requests while waiting
**Constraints**: no server change; `attach` never sends or replays an acknowledgement; no secret in output or in the new file
**Scale/Scope**: one join-loop branch, one lock probe, one journal lookup, one local file, one new code

## Charter Check

| Rule | How the plan meets it |
|---|---|
| P1, Directive 6 | The client computes the state and the exact command. The agent only runs it. |
| P2 | Contract, schema, catalogue and vectors change first, under D113. |
| P3 | `attach` alone writes the wait file. The journal keeps its current writers. |
| P4 | Two named wait states, computed in one function (data-model.md). |
| P6 | The new code has a next step. An unreadable record is an error, never "no wait". |
| P7 | Waits end by rule: the deadline, a settled record, or no running `attach`. |
| P8, P12 | No new command and no new dependency. |
| P11 | The wait file and the output hold no bearer, nonce or proof. |
| Lean rule | Cases outside normal use are listed under Known limits. |

No violations. Rechecked after the design: unchanged.

**Agent-facing steps (P1)**, added 2026-12-21. Token costs are estimates.

| Step | Class | Decided by | Cost |
|---|---|---|---|
| Notice the wait: one channel notification, only when action is needed | read | client | about 100 tokens, once per stuck record |
| Read `wake status` (optional) | mechanical | client | about 200 tokens per call |
| Run the replay command it was given | mechanical; no choice to make | client gives the exact command | about 250 tokens, call and reply |

When the save is only slow, the agent does nothing and the cost is zero. Today the same case costs a session restart.

**Deletion budget (P16)**: zero. Nothing in the predecessor Python system corresponds to this wait, and the change adds no transitional code.

## Design

### 1. Lock probe (`internal/platform`)

`LockHeld(path) (bool, error)` tries a shared, non-blocking lock on an existing file and releases it at once. It never creates the file; a missing file means "not held". Every process that works on an attempt takes the lock with a blocking call, so a probe can delay it for a moment but cannot make it fail.

### 2. Journal lookup (`internal/cli`)

The scan inside `enrollRecover` (`internal/cli/enroll_recover.go`) becomes one shared function that takes a filter and returns the newest match. The filter runs inside the scan, so a newer record for another intent cannot hide the right one. `enrollRecover` keeps its behaviour.

`attach` filters on conversation, bus origin and `body.intent`, and requires that no session is saved for the conversation. (`scope.session` is empty on every acknowledgement of a join, so it cannot identify a first join.) The result holds the reference, the creation time, whether the lock is held, and the replay command, built as in `withAttempt`: `agent-bus governance acknowledge --attempt <ref>`.

### 3. The wait (`internal/wake/supervisor.go`)

Only the `mintConflict` branch of `join` changes.

**First, find the intent the conflict is about:**

- The reply names another intent that is already joined, and this conversation has a local pending join and an unfinished acknowledgement for exactly that intent: use it as the pin and wait. This covers a join started with its own new credential while a poll for the old intent was in flight.
- The reply names any other intent: no long wait. Today's 1-second grace and pin adoption run unchanged.
- The reply names the pin, or names no intent: read the conversation. If it now has a newer pending intent, adopt it with `AdoptJoinCandidate`, as the loop already does before a poll, and use it as the pin. This covers a role choice that moved to a new intent while a poll for the old one was in flight.

**Then, every quarter second, in this order:**

1. Read the conversation. If a session is saved, return it.
2. Look up the unfinished acknowledgement for the pin.
   - None: read the conversation once more and return the session if it is there. Otherwise, if a record was seen before, or 1 second has passed since the conflict, return "no session" with the original reply.
3. If the deadline has passed, save it in the wait file with `waiting` false if it isn't there yet, then return "expired". (Clarified 2026-12-21: without this, a restart could start a second wait.)
4. Write the wait file if the intent, the record, the deadline or `waiting` changed.
5. If the lock is free on two checks at least 1 second apart, the state is "needs action". A held lock or a different record restarts the count. Read the record again before notifying.

The two checks matter because the client writes the record just before it takes the lock. The session is saved before the record is removed (`promote`, then `settle`), so reading the conversation again after the record disappears cannot miss a session.

**Notification**: sent from its own goroutine with a time limit, as the confirmation prompt already is, so a provider that stops reading cannot delay the pick-up. An accepted line is never sent again; only a line that was not accepted is retried. The same text goes to stderr once.

**Deadline**, first one available:

1. the intent deadline in the conflict reply, if it names the pin;
2. the deadline `join` already tracks, if it is for the pin;
3. the deadline saved in the wait file by an earlier `attach` for the same join intent, even if it has passed;
4. the record's creation time plus 1800 seconds (accepted by the lead for this rare case).

**A saved deadline only moves earlier.** If the wait file holds a deadline for the same join intent, use the earlier of that one and the source chosen above. Without this, a restart that learns a later real deadline would extend a wait that began on the fallback. (Lead's ruling, 2026-12-22, bus message `m-cwscn3kxpxx3im7vzltyvbsov9`.)

**Expiry**: same code as `expiredJoin` (`state_conflict`). Both the terminal channel report and the diagnostic name the replay command instead of the general next step. Other `state_conflict` exits keep today's report.

**Wait file life**: the wait belongs to the join intent, not to one record. The file stays as long as any unfinished acknowledgement remains for its intent, so a restart after an expiry or a provider exit finds the same deadline and cannot start a new 1800-second wait. Its `waiting` field says whether an `attach` is waiting now. `attach` sets it to false right after taking the conversation lock and when a wait ends, and to true while it waits. A wait for a different intent replaces the file, which is an accepted limit (spec, Limits). If one record finishes and another remains for the same intent, the file moves to that record and keeps its deadline. (Lead's ruling, 2026-12-22, bus message `m-cwscn3kxpxx3im7vzltyvbsov9`.) `attach` deletes the file when no unfinished acknowledgement remains for its intent.

### 4. Wake status (`internal/cli`)

The client checks for a wait only when the profile is configured and `wake.status --conversation` fails because this conversation has no saved session. A missing or unreadable configuration keeps its own refusal.

It reports the wait only if all of these hold:

- the attach lock for the conversation is held, and the wait file exists with `waiting` true;
- the deadline has not passed;
- the record named in the file is unfinished, and has this profile's bus origin;
- this profile's credential store has a pending join for the same conversation and intent. This excludes another profile that shares the state directory.

If the lock looks free, it checks again 1 second later, then repeats every condition above before it answers `needs_action`. If a session was saved meanwhile, it runs the normal request.

The answer is the new refusal `acknowledgement_unsettled` (exit 2, retry true), described in [contracts/wake-wait.md](contracts/wake-wait.md).

### 5. Contract

- Slice 1: freeze row D113; the `attach` section of `surfaces.md`; the code in the catalogue, the envelope schema and `internal/contract/codes.go`; a schema for the wait file; `attach` file-role values for its read errors.
- Slice 4a, which owns the `wake status` response: the code in the CLI response schema, `record_corrupt` for an unreadable local record, a branch for the new code's data, the surface text, and vectors for "needs action" and `record_corrupt`.
- Slice 4: the vector for "saving". It needs relay actions that only that slice's vector schema allows (lead's ruling, 2026-12-22). Slice 4a's "needs action" vector covers the new code in the catalogue.
- Pins: the schema copy in `internal/wake/tools.go` and its golden file, the catalogue count, and a test that D113 and the new vectors exist. Without that test the validators pass on today's package.

## Known limits

- If a replay is refused, the record stays unfinished and the state stays "needs action" until the deadline. The agent sees the refusal and its next step from the replay itself. Running `enroll advance` for the conversation also replays the record: it saves the session, or deletes the record if the refusal is `choice_required` or `state_conflict` (fixed on `main` by https://github.com/kentonium3/agent-bus/pull/286, freeze row D114).
- "Needs action" can appear briefly if a process stalls between writing the record and taking its lock for more than 1 second. Running the command then is safe: it waits for the lock and rereads the record.
- Only the first join is covered. A reconnecting session already has a saved session.
- When an `attach` replaces one that died while waiting, `wake status` can still show the old wait for the few milliseconds between taking the lock and resetting `waiting`. The record is unfinished in that case, so the advice is still right.
- On Windows, a probe that is open while a record is cleaned up can leave an empty lock file. It is harmless.
- An older bug can still delete a record: a command saves its record before taking the lock, so if another process replays it in that gap and crashes, the original command can delete it (https://github.com/kentonium3/agent-bus/issues/283, fixed separately). The wait then ends early as "no session". Added 2026-12-21; it replaces the note on https://github.com/kentonium3/agent-bus/issues/270, which is fixed.
- Remote visibility: https://github.com/kentonium3/agent-bus/issues/269

## Test plan

The API fixture runs `attach` with a real 1-second unit, so moving its clock does not move the old grace period. `AttachTiming` gains a unit setting, which lets a test use a short unit. The defect tests are ordered by events, not by sleeps:

1. the bus commits the acknowledgement;
2. a join poll gets the conflict;
3. the old grace period passes and `attach` is still running, with no local session;
4. only then is the reply or the save released.

Step 3 is the assertion that fails today.

| Test | Covers | Today |
|---|---|---|
| Acknowledgement reply held (CLI, and `attach`'s own tool): same process, same nonce, session picked up within 1 second of the save; readiness is checked separately | FR-001, FR-002, NFR-001 | fails |
| Local save held | FR-001, FR-002 | fails |
| `attach` restarted after the acknowledgement was sent | FR-001, FR-005 | fails |
| Role choice moves to intent B, and B commits while a poll for A is in flight | FR-001, FR-004 | fails |
| Join B starts with its own credential and commits while a poll for A is in flight, so the reply names joined B; B's save held past the grace period | FR-001, FR-004 | fails |
| Restart after the provider closed `attach` during a wait: same deadline. Restart right after expiry: expires at once | FR-005 | new |
| Reply names a different, unjoined intent while an old record exists: adopted as promptly as today | FR-003 | passes |
| Each of the three `mintConflict` reply forms, with no record: same code, no later than the old grace period | FR-003, NFR-002 | passes; same fixture as row 1 |
| Record for another conversation, another intent, or both an old and a new intent | FR-004 | passes; same fixture as row 1 |
| Record settles as refused after the grace period, no session | FR-003 | fails |
| Deadline from each of the four sources; terminal report names the replay command | FR-005 | fails |
| Lock held, free once, free twice; an uncertain replay returns to "needs action"; one notification per record; a provider that stops reading does not delay the pick-up | FR-006, FR-007 | fails |
| Acknowledging process killed after commit; replay; same `attach` goes live | FR-006 to FR-008 | fails |
| Status during the wait, after it, past the deadline, with no `attach`, with a dead `attach`'s file, from another profile, and when the save lands between the two checks | FR-008, FR-009 | fails |
| Provider closes `attach` during the wait; unsafe or corrupt record and wait file; wait file is owner-only | FR-009, C-004 | new |
| No bus request during the wait; planted secrets absent from the new outputs and the wait file | NFR-003, NFR-004 | new |
| `LockHeld`: held by another process, held in this process, missing file not created | FR-006 | new |

The new focused tests run 20 times in a row, not only the acceptance tests.

## Review brief (lead's condition, 2026-12-21)

The lead accepted this plan with two changes that no reviewer had checked. They are the first two items in every work package review brief and in the pre-merge review brief:

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds its pending join and its unfinished acknowledgement (section 3).
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, so a restart after expiry expires at once and never starts a second wait (section 3, wait file life).

## Project Structure

### Documentation (this mission)

```
kitty-specs/attach-adopt-race-01MADDFZ/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/wake-wait.md
└── tasks.md             # created later by /spec-kitty.tasks
```

### Source Code (repository root)

```
internal/
├── platform/            # LockHeld
├── contract/            # new code
├── cli/                 # journal lookup, wait file, wake status answer
├── wake/                # the wait in the join loop, notification, embedded schemas
├── api/                 # acceptance tests
└── buildgate/           # measured size caps for cli and wake
docs/design/slice-1-contracts/    # freeze D113, attach surface, catalogue, wait file schema
docs/design/slice-4a-contracts/   # wake status response, surface text, vectors
```

**Structure Decision**: existing packages only. `internal/wake` already depends on `internal/cli`, so the lookup and the wait file live in `internal/cli`.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Contract

- **Purpose**: State the wait, the new code and the wait file before the code changes.
- **Relevant requirements**: FR-010, FR-008
- **Affected surfaces**: `docs/design/slice-1-contracts/`, `docs/design/slice-4a-contracts/`, `internal/contract/codes.go`, `internal/wake/tools.go`
- **Sequencing/depends-on**: none
- **Risks**: attach-bounds edits the same `surfaces.md` section and freeze table.

### IC-02 — Finding an unfinished acknowledgement

- **Purpose**: One function that finds the record and says whether anyone is working on it.
- **Relevant requirements**: FR-004, FR-006
- **Affected surfaces**: `internal/platform/`, `internal/cli/enroll_recover.go`, new file in `internal/cli/`
- **Sequencing/depends-on**: none
- **Risks**: `enroll advance` recovery must not change.

### IC-03 — The wait in attach

- **Purpose**: Wait, adopt, notify and expire.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-005, FR-007
- **Affected surfaces**: `internal/wake/supervisor.go`, `internal/wake/attach.go`, new file in `internal/wake/`, `internal/api/attach_acceptance_test.go`, `internal/wake/pin_test.go`
- **Sequencing/depends-on**: IC-02, IC-04
- **Risks**: attach-bounds changes nearby code in the same file.

### IC-04 — Showing the wait

- **Purpose**: The wait file, the shared state decision and the local `wake status` answer. IC-03 uses the first two.
- **Relevant requirements**: FR-008, FR-009
- **Affected surfaces**: `internal/cli/client.go`, new file in `internal/cli/`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: a stale file must never be reported as a live wait.
