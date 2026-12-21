# Research: Attach survives a slow acknowledgement

Code read on `main` at `080b8822`, 2026-12-21.

## R1. How to know the conflict is our own acknowledgement

- **Decision**: Use the existing attempt journal: an unfinished `governance.acknowledge` with the same conversation, origin and join intent.
- **Rationale**: The client writes the record before it sends the request, and removes it only after the session is saved. So a committed but unsaved acknowledgement made on this client always has a record.
- **Alternatives considered**: A longer fixed wait hides real conflicts and still fails on a longer stall. Reading the cause from the bus reply needs a server change, because the reply to a used credential is a plain `state_conflict` (`internal/membership/join.go:120`).

## R2. How to tell "saving" from "needs action"

- **Decision**: Probe the attempt's lock with a shared, non-blocking try.
- **Rationale**: Every worker on an attempt holds this lock from before the send until after the settle (`internal/cli/attempts.go:431`, `internal/cli/recovery.go:30`). The operating system releases it when the process dies. The lock is taken with a blocking call, so a probe cannot make a worker fail. Unix uses `flock`, which also conflicts between two opens in one process.
- **Alternatives considered**: A process ID can be reused. An age limit on the record is a guess.

## R3. How long to wait

- **Decision**: Until the join intent expires (lead ruling, 2026-12-21). If the expiry is unknown, until 1800 seconds after the record was created.
- **Rationale**: The expiry is 1800 seconds in the code default and in the live project policy. `join` tracks it from earlier replies. A restarted `attach` gets only a plain conflict, without the intent.
- **Alternatives considered**: Storing the expiry with the pending credential needs a change to that file's format for a rare case.

## R4. Where to show the wait

- **Decision**: On the same machine only, through `wake status --conversation C` (lead ruling, 2026-12-21).
- **Rationale**: `attach` has no session credential yet, so it cannot report to the server.
- **Alternatives considered**: A server change, kept as a follow-up: https://github.com/kentonium3/agent-bus/issues/269

## R5. Why a wait file at all

- **Decision**: Keep a small file with the conversation, the record reference and the deadline.
- **Rationale**: Everything else can be computed from the journal and the locks. Only the running `attach` knows the deadline.
- **Alternatives considered**: Computing the whole answer without a file would leave out the deadline, which the lead asked for.

## R6. Relation to D106 (attach-bounds)

- **Finding**: From the attach-bounds branch at `c5b7c12a`: its 60-second limit covers only the provider handshake, counted from taking the conversation lock. The join loop starts after the handshake. The two limits never run together.
- **Status**: awaiting confirmation from the attach-bounds owner, together with the file name `attach/<C>.wait`. Known names there: `<C>.nonce`, `<C>.submission`, `<C>.<id>.receipt`.

## R7. Evidence for the defect

- With the acknowledgement's reply delayed by 2.5 seconds, three scenarios fail with exit 2 `state_conflict`: `requirement_drop`, `approval_after_demotion` and `role_selection_hands_off_pin`. A 2.5-second local write stall fails the same three and `slot_loss_and_same_scope_offer`.
- Unmodified code passed 158 of 158 local runs. No real stall was measured at the moment of a failure.
