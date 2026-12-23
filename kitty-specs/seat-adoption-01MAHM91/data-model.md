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
- `pending_adoption` is never read by wake, readiness or `SeatApproval`. Holds read it only to make the marked session hold C in every scope against fresh joins (`conversationHeld`).
- (added 2026-12-23 after post-plan round 1, finding 4) Monotonic: `seat` never becomes `source`. A repeat for the same session is idempotent; a different candidate is refused once `seat`, so the credential rotates at most once.
- (finding 4) While a mark exists and its session has not left or been removed, the seat's `conversation_ref`, project, role and the marked session are pinned: `seat.configure` refuses changing them, `seat.start` never returns slice 2's `fresh`, and competing fresh joins on C are refused. The hand provider's continuity rejoin works while `source`.
- (added 2026-12-23 after post-plan round 2, item 3) `seat.adopt` writes nothing to the seat, approval or mark before its last eligibility check; only due transitions may commit with a committing refusal.
- (added 2026-12-23 after post-plan round 2, item 5) A rule-retired session that can still resume keeps the `source` guard; one that left or was deliberately removed (`Retirement.Cause == "deliberate"`) does not.
- (finding 4) Removal while `source` retires the seat and clears the mark. Removal while `seat` is refused, naming `start --seat S`. Once the marked session has left or been removed, removal and `fresh` clear the mark.

**Transitions**
```
null --seat.adopt (no exit proof)--> {credential: source}
null --seat.adopt (--provider-exited, not live)--> {credential: seat}
{source} --seat.adopt (--provider-exited, not live)--> {seat}
{source} --seat.adopt (same session, no exit proof)--> {source}   (idempotent)
{seat} --seat.adopt (same session, same candidate)--> {seat}       (idempotent, answers moved)
{seat} --seat.adopt (other candidate)--> refused state_conflict
{source} --seat removal--> null   (seat retired)
{seat} --seat removal--> refused state_conflict, next step start --seat S
{seat} --first launch-bound join (bindSeat)--> null   (session.seat = seat, bound_session = session)
any --marked session left or removed, then removal or fresh--> null
any --start, marked session left, deliberately removed or no longer resumable--> fresh, mark cleared   (round 2, item 5; checked before the source guard and the flag)
{source} --deferred seat.adopt (no seat configuration, workspace_ref rechecked)--> {seat}   (round 2, item 4; refused without an existing source mark for S)
```

**Format 8.** Shape widening only (no row rewrite), built on #252's format 7. `CurrentFormat` goes 7 to 8. Rollback is through the pre-migration snapshot (KL-2).

### Session and credential records

Unchanged shapes. The credential step is `ReplaceSession(old credential, bearer_sha256)`: the old credential gets `RevokedAt`, and the new hash is indexed for the same subject. Presence, state, lease, incarnation and claims are untouched. The first launch-bound join rotates it once more, as every continuity join does (`membership/join.go:621`); NFR-001 scans that bearer too.

### Seat configuration (`seat.configure`)

(added 2026-12-23 after post-plan round 1, finding 7) New optional request member `if_conversation`: the write is refused `state_conflict` in its transaction unless the seat's `conversation_ref` is null or equals it. `seat add`'s final configure sends it. It is never sent with slice 2's `expected_conversation` (exactly the old conversation, to let `fresh` replace it).

### `seat.adopt` reply

`{seat, adoption: {session, credential: "moved" | "unchanged", reason, candidate}}`. `candidate` is `SHA-256("agent-bus seat.adopt candidate\0" + bearer_sha256)`, never the raw `bearer_sha256` (finding 1).

## Client files

### Seat launch profile `bearers.json`

New pending-entry kind `adoption`: `{attempt, kind: "adoption", intent: null, conversation_ref, scope: {project, role}, bearer, replaces_session}`, in the local schema's kind enum and the runtime shape (`cli/bearers.go:71`; finding 10). The sweep and `initializeProfile` keep this kind, because its attempt lives in the default profile.

(revised 2026-12-23 after post-plan round 1, findings 1 and 6)
- **Before staging:** the profile's tuple is empty or the source's, it has no operator, its base is absent or has the source base's agent, and it has no entry for C. Otherwise nothing is staged.
- **Promoted** to `sessions[]` as `{conversation_ref, session, project, role, bearer, seat}` only on a verified `moved` (seat, session and candidate match). A missing base is installed in the same write.
- **Dropped** only on a verified `unchanged` or a definite refusal, and never once it has authenticated as the subject. **Kept** on anything inconclusive, including a `401` that the operator-only `seat status` read attributes to the candidate (revised 2026-12-23 after post-plan round 2, item 1). Unrelated entries are never touched.
- **Prior absence restored** (added 2026-12-23 after post-plan round 2, item 3): if the checkpoint says `seat_profile_created` and, after the drop, the store holds only the tuple, `bearers.json` and the directories this attempt created are removed.

### `<seat dir>/provision.json`

| Field | Values |
|---|---|
| `mode` | `"new"` (today) \| `"adopt"`. Absent in a legacy checkpoint, read as `"new"` (finding 10) |
| `adopt_session` | session id, adopt only |
| `provider_exited` | bool, adopt only |
| `conversation` | the requested C when adopting |
| `outcome` | adopt: bearer-free `{credential, reason, source_entry}`, written before the candidate is dropped, the source deleted or the attempt settled, so an `approved` rerun repeats its answer (added 2026-12-23 after post-plan round 2, item 2) |
| `seat_profile_created` | adopt: bool, the seat profile had no `bearers.json` before staging (round 2, item 3) |
| `retry_keys` | adopt: `[0]` `seat add`'s `seat.adopt`, `[1]` the deferred move's at `start` (finding 2) |
| `step` | adopt: `resolved → adopted → promoted → approved` (revised 2026-12-23 after post-plan round 1, finding 5; was `resolved → requested → workspace_ready → adopted → promoted → approved`). New: unchanged |

Never stored: any bearer, SHA-256 of any bearer, or the source proof. Each adoption attempt's reference is `sha256(operation \0 origin \0 seat \0 key)[:16]`, derived before staging, as `seat.start` does (`cli/seat_attempt.go:98-104`). A definite refusal of the first `seat.adopt` removes this file and the adoption-owned staging.

### `<seat dir>/adoption-source.sha256`

The SHA-256 of the source session entry's canonical JSON, mode 0600. Compare-before-delete uses it. It is not a credential lookup key.
