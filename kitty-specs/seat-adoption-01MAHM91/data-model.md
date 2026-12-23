# Data Model: Adopt an existing session into a seat

## Server records

### Seat record (`membership/seats`, store format 8)

New optional member `pending_adoption`:

| Field | Type | Meaning |
|---|---|---|
| `session` | session id | the hand-started session this seat will take over |
| `credential` | `"source"` \| `"seat"` | `source`: the session's usable credential is still the hand profile's; `seat`: it has moved to the seat's launch profile |
| `recorded_at` | timestamp | when `seat.adopt` first recorded the mark |

**Invariants**
- At most one seat names a session in `pending_adoption`, and a marked seat has `bound_session == null`.
- While `credential == "source"`, `seat.start` refuses resume and no reservation exists.
- `pending_adoption` is never read by wake, readiness, holds or `SeatApproval`.

**Transitions**
```
null --seat.adopt (no exit proof)--> {credential: source}
null --seat.adopt (--provider-exited, not live)--> {credential: seat}
{source} --seat.adopt (--provider-exited, not live)--> {seat}
{seat} --first launch-bound join (bindSeat)--> null   (session.seat = seat, bound_session = session)
```

**Format 8.** Shape widening only (no row rewrite), built on #252's format 7. `CurrentFormat` goes 7 to 8. Rollback is through the pre-migration snapshot (KL-2).

### Session and credential records

Unchanged shapes. The credential step is `ReplaceSession(old credential, bearer_sha256)`: the old credential gets `RevokedAt`, and the new hash is indexed for the same subject. Presence, state, lease, incarnation and claims are untouched.

## Client files

### Seat launch profile `bearers.json`

New pending-entry kind `adoption`: `{attempt, kind: "adoption", intent: null, conversation_ref, scope: {project, role}, bearer, replaces_session}`. The sweep exempts this kind, because its attempt lives in the default profile. It is promoted to `sessions[]` as `{conversation_ref, session, project, role, bearer, seat}` on `moved`, and dropped on `unchanged` or a definite refusal.

### `<seat dir>/provision.json`

| Field | Values |
|---|---|
| `mode` | `"new"` (today) \| `"adopt"` |
| `adopt_session` | session id, adopt only |
| `provider_exited` | bool, adopt only |
| `conversation` | the requested C when adopting |
| `step` | `resolved → requested → workspace_ready → adopted → promoted → approved` (adopt) |

Never stored: any bearer, SHA-256 of any bearer, or the source proof.

### `<seat dir>/adoption-source.sha256`

The SHA-256 of the source session entry's canonical JSON, mode 0600. Compare-before-delete uses it. It is not a credential lookup key.
