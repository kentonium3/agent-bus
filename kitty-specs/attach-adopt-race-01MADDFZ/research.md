# Research: Attach survives a slow acknowledgement

Code read on `main` at `080b8822`, 2026-12-21.

## R1. How to know the conflict is our own acknowledgement

- **Decision**: Use the existing attempt journal: an unfinished `governance.acknowledge` with the same conversation, origin and join intent.
- **Rationale**: The client writes the record before it sends the request, and removes it only after the session is saved. So a committed but unsaved acknowledgement made on this client always has a record.
- **Alternatives considered**: A longer fixed wait hides real conflicts and still fails on a longer stall. Reading the cause from the bus reply needs a server change, because the reply to a used credential is a plain `state_conflict` (`internal/membership/join.go:120`).

## R2. How to tell "saving" from "needs action"

- **Decision**: Probe the attempt's lock with a shared, non-blocking try.
- **Rationale**: Every worker on an attempt holds this lock from before the send until after the settle (`internal/cli/attempts.go:431`, `internal/cli/recovery.go:48`, as of `7796d25c`). The operating system releases it when the process dies. The lock is taken with a blocking call, so a probe cannot make a worker fail. Unix uses `flock`, which also conflicts between two opens in one process.
- **Alternatives considered**: A process ID can be reused. An age limit on the record is a guess.

## R3. How long to wait

- **Decision**: Until the join intent expires (lead ruling, 2026-12-21). If no source knows the expiry, until 1800 seconds after the record was created (accepted by the lead, 2026-12-21). A deadline already saved for the same join intent only moves earlier (lead ruling, 2026-12-22).
- **Rationale**: The expiry is 1800 seconds in the code default and in the live project policy. `join` tracks it from earlier replies. A restarted `attach` gets only a plain conflict, without the intent.
- **Alternatives considered**: Storing the expiry with the pending credential needs a change to that file's format for a rare case.

## R4. Where to show the wait

- **Decision**: On the same machine only, through `wake status --conversation C` (lead ruling, 2026-12-21).
- **Rationale**: `attach` has no session credential yet, so it cannot report to the server.
- **Alternatives considered**: A server change, kept as a follow-up: https://github.com/kentonium3/agent-bus/issues/269

## R5. Why a wait file at all

- **Decision**: Keep a small file with the conversation, the join intent, the record reference and the deadline. (The join intent was added 2026-12-22.)
- **Rationale**: Everything else can be computed from the journal and the locks. Only the running `attach` knows the deadline.
- **Alternatives considered**: Computing the whole answer without a file would leave out the deadline, which the lead asked for.

## R6. Relation to D106 (attach-bounds)

- **Finding**: Its 60-second limit covers only the provider handshake, counted from taking the conversation lock. The join loop starts after the handshake. The two limits never run together.
- **Status**: confirmed by the attach-bounds owner on 2026-12-21, against the branch at `c5b7c12a` (bus message `m-wdi1qwjjm6n8xlys7ylu62s8uk`). `attach/<C>.wait` does not clash with its files, which are in the `channel` directory.

## R7. Evidence for the defect

- With the acknowledgement's reply delayed by 2.5 seconds, three scenarios fail with exit 2 `state_conflict`: `requirement_drop`, `approval_after_demotion` and `role_selection_hands_off_pin`. A 2.5-second local write stall fails the same three and `slot_loss_and_same_scope_offer`.
- Unmodified code passed 158 of 158 local runs. No real stall was measured at the moment of a failure.

## R8. Post-plan review

Codex gpt-6.2-astra, high effort, read-only, 2026-12-21, on the plan at `9d1f9b01`. The plan was written by Claude Opus 5.6. Verdict: changes requested.

| Finding | Disposition |
|---|---|
| `enroll advance` can delete the recovery record | Confirmed with a throwaway test: lost reply, then a busy or interrupted replay, leaves no session and no record; the control case recovers. Filed: https://github.com/kentonium3/agent-bus/issues/270 |
| The conflict can be about a newer intent than the pin, and a long wait can hide a newer intent | Accepted. The effective intent is found first |
| A restart can ignore a deadline that is known | Accepted. Four sources in order; since 2026-12-22, a saved deadline also caps the result. Saving the deadline when the intent is first received was not adopted, because the lead accepted the fallback |
| Wake status can show another profile's wait, or one that just ended | Accepted. Profile checks added; all conditions repeated after the second probe |
| The slice 4a schema governs the `wake status` response | Accepted |
| The regression tests could pass on unfixed code | Accepted. Tests are ordered by events and assert survival past the old grace period |
| Notes on the final read, filtering, probes, notification delivery, expiry text, missing assertions and the D113 check | Accepted |

### Second round

Same reviewer and settings, on the revision at `7c36a1c7`. Four of the six blockers are resolved. Two parts remained. Both were changed in the plan afterwards; no reviewer has checked those changes, because the project allows two rounds. The lead accepted the plan on 2026-12-21, on condition that both points come first in the later review briefs (bus message `m-pvo0mhdw7d3v6k7hn9p73naia1`).

| Finding | Change |
|---|---|
| A reply that names a different, already joined intent still ended `attach` after 1 second | Wait on that intent when this machine holds its pending join and its unfinished acknowledgement |
| Deleting the wait file at expiry or exit let a restart begin a new 1800-second wait | Keep the file until no unfinished acknowledgement remains for its join intent (per record until 2026-12-22); a `waiting` field shows whether a wait is active |
| Notes: a replaced `attach` can show an old wait for milliseconds; `record_corrupt` missing from the response schema | The first is a known limit; the second is added |

## R9. Refusal mark, considered and dropped (2026-12-21)

- **Decision**: No stored "refused" mark on the acknowledgement record. A refused record left by an explicit `--attempt` replay keeps `attach` waiting until the deadline.
- **Rationale**: A refusal of a replay does not prove that the original request failed, so a mark could make `attach` give up on a live acknowledgement. Without it, the only cost is a longer wait. The lead agreed and asked for no further review (bus message `m-e3qclcpcxnovetgpdxnggpv2tm`).
- **Alternatives considered**: The mark was planned in commit `b0614eb4` and rejected by a focused Codex review (gpt-6.2-astra, xhigh). The findings moved to https://github.com/kentonium3/agent-bus/issues/273.
