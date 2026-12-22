# Data Model: Mission A follow-ups

No stored record, schema field or file format changes.

## Listener handling of a continuity join reply

| Reply | State in the reply | Today | After |
|---|---|---|---|
| Replayed from a saved receipt | `awaiting_acknowledgement`, valid | notify with the saved digest, print, exit 2 | settle, keep session and pending bearer, continue to the ordinary refresh and rejoin |
| Replayed from a saved receipt | `awaiting_acknowledgement`, malformed | the CLI's rotation check catches it first: the journal is kept, the result is `outcome_unknown`, and attach retries with backoff. The listener's own check, `response_invalid`, is a second guard | unchanged |
| Replayed from a saved receipt | `joined` | promote and continue | unchanged |
| Fresh | `awaiting_acknowledgement` | live wait: notify, print, poll | unchanged |
| Fresh | `joined` | promote and continue | unchanged |
| Any | `session_expired` | end as today | unchanged; never retried by the new path |

## Invariants

- The digest of a receipt saved before the listener started, or returned by the rejoin's recovery step, never reaches a notification, a diagnostic or a request.
- Resuming never records an acknowledgement. An acknowledged digest that differs from the current one stays stale. If the policy has returned to the digest the seat acknowledged, the rejoin marks it current, as today (`TestRejoinWithRestoredDigest`).
- One saved receipt causes at most one continuation, because replaying settles it.
