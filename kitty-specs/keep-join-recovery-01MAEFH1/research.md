# Research: Keep what recovers a committed join

Done 2026-12-22 by debugger-debbie on Claude Opus 5.6, with the real client and server code in one process, on `main` at 72e2a622. "Read" marks answers that come only from reading the code. X is the acknowledged join and Y is a newer one.

## R-1 One fact proves that a join is over

- **Decision**: X is over when a fresh reply names X as `cancelled`, `expired` or `superseded`, or names another join of the conversation that is open.
- **Rationale**:
  - A held original was released after a cancel, an expiry and a replacement. It never created a session. 7,200 random server steps never changed a join that was over.
  - One agent never had two open joins in one conversation. The bus refuses a new join while a session of the conversation is live (read, `joinSession`).
  - "Joined" and "over" exclude each other, and both are set in one transaction.
- **Alternatives considered**:
  - *Two ordered steps (the bus says that X ended, then a replay is refused), as the first draft of the spec said.* It failed in one test: an earlier join was cancelled, the bus's clock went back 50 seconds, and a read of the open join X named the cancelled one. It also needs a replay of older joins, which could save an old session. The rule that the other join must be open covers both.
  - *A stored refusal mark.* A refusal doesn't prove anything about the original request.
  - *The client's clock.* A join whose deadline had passed 540 seconds earlier still created a session, because the bus hadn't marked it as expired.

## R-2 Only a fresh reply counts, and only for older records

- **Decision**: ignore the "another join is open" fact in a reply that the bus marks as `replayed`. Apply every fact only to records whose credential copy was in the store when the command read it, before it sent the request.
- **Rationale**: the bus answers a replayed request with the saved reply. That reply can name a join that was open then and isn't now. A late reply has the same problem. This is the same class of defect as #285 (context only), and `run.store` already holds the snapshot that its fix uses.

## R-3 The losses on `main`

| Case | Result on `main` |
|---|---|
| Original held, replay refused for approval, original then carried out | Lost. Every `enroll advance` answers `state_conflict` with no next command while the session is live |
| The same with a conflict (instructions change and change back) | Lost in the same way |
| Two acknowledgements, the older one created the session | One run fails and deletes the newer record. A second run recovers the session |
| Discard of the record | Lost |

- The approval case needs the same instruction digest before and after. If the approval rule itself is added and stays, the digest changes and the original is refused.
- 28 of 30 originals still created the session when a relay held the bytes until the client had closed. A late original is realistic.
- With a leftover credential copy, a later join of the conversation fails with `state_conflict`.

## R-4 What a poll says

| X is | Poll of X with X's credential | Acknowledge X |
|---|---|---|
| cancelled | `state_conflict`, names X cancelled | `state_conflict`, names X cancelled |
| expired | `choice_required`, names X expired | `state_conflict`, no data |
| replaced | `choice_required`, names Y | `state_conflict`, no data |
| joined | `state_conflict`, no data | `state_conflict`, no data |

`session cancel` of X answers `ok` while X is open, and a bare `state_conflict` in all four rows above.

A bare conflict on a poll with X's own credential therefore means that X has joined. The replay of the right record then returns the session. So `attach`'s advice to replay the record (#260, context only) stays correct.

## R-5 Is the current join ours?

- **Decision**: ask with the credential that this client stored for the conversation, in a poll that names the current join. For a join in the workspace step, the poll also carries `choice: use_approved_clone`.
- **Rationale**: a poll returns `ok` with the join's own credential and a refusal with another one, for a join that waits for acknowledgement or approval, and for a menu. In the workspace step both credentials get the same reply to a poll, but the choice tells them apart: `ok` with the same join, against `state_conflict`. If the join was replaced in the meantime, the answer is `state_conflict` and nothing is created (run against the real server on 2026-12-22, review round 1).
- **Alternatives considered**: *The ordinary join with the role and that credential.* Rejected in review round 1: it replaced another client's join when ours was no longer current.
- **Also considered**: replay the lost join's own record. It returned the right join in both states that were tried. It was rejected because a request that never arrived would start a new join and replace the current one, which may belong to another client.

## R-6 First sends

A first acknowledgement is sent exactly once per command (six kinds of failed reply, one request each). A complete refusal of it is about that request, so its record can be removed as today.

## Not checked

- Seats, launches, hosted code and the full restore command, beyond reading.
- A running `attach`, beyond reading.
- Crashes between steps, overlapping commands, macOS and Windows. The implementation's tests cover these.
