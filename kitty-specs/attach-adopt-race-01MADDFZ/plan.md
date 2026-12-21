# Implementation Plan: Attach survives a slow acknowledgement

**Branch**: `kitty/mission-attach-adopt-race-01MADDFZ` (target `feat/attach-adopt-race`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/attach-adopt-race-01MADDFZ/spec.md`

File references are to `main` at `080b8822`. They are rechecked after attach-bounds (D106) merges, before tasks start.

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

## Design

### 1. Lock probe (`internal/platform`)

`LockHeld(path) (bool, error)` tries a shared, non-blocking lock on an existing file and releases it at once. It never creates the file; a missing file means "not held". Every process that works on an attempt takes the lock with a blocking call, so a probe can delay it for a moment but cannot make it fail.

### 2. Journal lookup (`internal/cli`)

The scan inside `enrollRecover` (`internal/cli/enroll_recover.go`) moves to one shared function that returns the newest unfinished `governance.acknowledge` for a conversation. `enrollRecover` keeps its behaviour. `attach` uses a wrapper that also requires the same bus origin, no session in the record's scope, and a `body.intent` equal to the pinned intent. The wrapper returns the reference, the creation time, whether the lock is held, and the replay command, built the same way as `withAttempt`: `agent-bus governance acknowledge --attempt <ref>`.

### 3. The wait (`internal/wake/supervisor.go`)

Only the `mintConflict` branch of `join` changes. `waitForMint(ctx, s.second)` there becomes a new wait. The checks after it stay as they are. The other `waitForMint` call does not change.

Every quarter second, in this order:

1. Read the conversation. If a session is saved, return it.
2. Look up the unfinished acknowledgement.
   - None, and none seen before: keep today's 1-second grace, then return "no session".
   - None, but one was seen before: read the conversation once more, then return the session or "no session".
3. If the deadline has passed, return "expired".
4. Write the wait file if the record or the deadline changed.
5. If the lock is free on two checks at least 1 second apart, the state is "needs action". Send the notification once per record, and write the same text to stderr. If the notification fails, try again on a later check.

The two checks matter because the client writes the record just before it takes the lock.

The session is saved before the record is removed (`promote`, then `settle`), so reading the conversation again after the record disappears cannot miss a session.

**Deadline**: the intent expiry that `join` already tracks. A restarted `attach` has none, because the bus's conflict reply carries no intent. It then uses the record's creation time plus 1800 seconds.

**Expiry**: same code as `expiredJoin` (`state_conflict`), but the diagnostic names the replay command instead of advising a new join.

The wait file is removed when the wait returns and when `attach` starts.

### 4. Wake status (`internal/cli`)

When `wake.status` with `--conversation` would be refused with `credential_missing`, the client checks the wait file first. It reports the wait only if all of these hold:

- the attach lock for the conversation is held;
- the deadline has not passed;
- the named record is still unfinished.

The state comes from a fresh probe, not from the file. The answer is the new refusal `acknowledgement_unsettled` (exit 2, retry true), described in [contracts/wake-wait.md](contracts/wake-wait.md). In every other case the answer is `credential_missing`, as today.

### 5. Contract

Freeze row D113; the `attach` and `wake status` sections of `surfaces.md`; the code in the catalogue, the envelope schema and `internal/contract/codes.go`; the schema copy embedded in `internal/wake/tools.go`; a schema for the wait file; vectors and `contract-tests.md` rows.

## Known limits

- If a replay is refused, the record stays unfinished and the state stays "needs action" until the deadline. The agent sees the refusal and its next step from the replay itself.
- "Needs action" can appear briefly if a process stalls between writing the record and taking its lock for more than 1 second. Running the command then is safe: it waits for the lock and rereads the record.
- Only the first join is covered. A reconnecting session already has a saved session.
- Remote visibility: https://github.com/kentonium3/agent-bus/issues/269

## Test plan

Each row marked "fails today" must be shown failing before the fix.

| Test | Covers | Today |
|---|---|---|
| Acknowledgement reply delayed 2.5 s: same process, same nonce, ready | FR-001, FR-002 | fails |
| Local save delayed 2.5 s | FR-001, FR-002 | fails |
| `attach` restarted after the acknowledgement was sent | FR-001, FR-005 | fails |
| Conflict with the record removed; with another conversation's or another intent's record | FR-003, FR-004 | passes; same fixture as row 1 |
| Record settles as refused, no session | FR-003 | fails (never waits) |
| Deadline passes; fallback deadline | FR-005 | fails |
| Lock held, free once, free twice; one notification per record | FR-006, FR-007 | fails |
| Acknowledging process killed after commit; replay; same `attach` goes live | FR-006 to FR-008 | fails |
| Status during the wait, after it, past the deadline, with no `attach` | FR-008, FR-009 | fails |
| No bus request during the wait; planted secrets absent from all output and the wait file | NFR-003, NFR-004 | new |
| `LockHeld`: held by another process, held in this process, missing file not created | FR-006 | new |

The acceptance fixture runs `attach` with short timers, so forced delays stay under 1 second of real time where the timer scale allows it. The 2.5-second cases use the scaled clock, not real sleeps.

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
docs/design/slice-1-contracts/    # surfaces, freeze D113, catalogue, schemas, vectors
```

**Structure Decision**: existing packages only. `internal/wake` already depends on `internal/cli`, so the lookup and the wait file live in `internal/cli`.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Contract

- **Purpose**: State the wait, the new code and the wait file before the code changes.
- **Relevant requirements**: FR-010, FR-008
- **Affected surfaces**: `docs/design/slice-1-contracts/`, `internal/contract/codes.go`, `internal/wake/tools.go`
- **Sequencing/depends-on**: none
- **Risks**: attach-bounds edits the same `surfaces.md` section and freeze table.

### IC-02 — Finding an unfinished acknowledgement

- **Purpose**: One function that finds the record and says whether anyone is working on it.
- **Relevant requirements**: FR-004, FR-006
- **Affected surfaces**: `internal/platform/`, `internal/cli/enroll_recover.go`, `internal/cli/attempts.go`
- **Sequencing/depends-on**: none
- **Risks**: `enroll advance` recovery must not change.

### IC-03 — The wait in attach

- **Purpose**: Wait, adopt, notify and expire.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-005, FR-007
- **Affected surfaces**: `internal/wake/supervisor.go`, `internal/api/attach_acceptance_test.go`, `internal/wake/pin_test.go`
- **Sequencing/depends-on**: IC-02
- **Risks**: attach-bounds changes nearby code in the same file.

### IC-04 — Showing the wait

- **Purpose**: The wait file and the local `wake status` answer.
- **Relevant requirements**: FR-008, FR-009
- **Affected surfaces**: `internal/cli/client.go`, new file in `internal/cli/`
- **Sequencing/depends-on**: IC-01, IC-02, IC-03
- **Risks**: a stale file must never be reported as a live wait.
