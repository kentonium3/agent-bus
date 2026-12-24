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
- (finding 4) While a mark exists and its session has not left or been removed, the seat's `conversation_ref`, project, role and the marked session are pinned: `seat.configure` refuses changing them, `seat.start` never returns slice 2's `fresh`, and competing fresh joins on C are refused. The hand provider's continuity rejoin works while `source`. (analyze fold, 2026-12-24) Except KL-11: a marked session whose agent's base is revoked can get slice 2's `fresh` or `recover` from `seat.start`, and the mark's pin then refuses the fresh configure with `state_conflict`.
- (added 2026-12-23 after post-plan round 2, item 3) `seat.adopt` writes nothing to the seat, approval or mark before its last eligibility check; only due transitions may commit with a committing refusal.
- (added 2026-12-23 after post-plan round 2, item 5) A rule-retired session that can still resume keeps the `source` guard; one that left or was deliberately removed (`Retirement.Cause == "deliberate"`) does not.
- (revised 2026-12-24 against slice 2 as built, PR #376) `seatOwnSession` (`membership/seat_join.go:77-86`) returns the marked session in either credential state, so `resumeSeat`, `joinLaunch` and `freshFence` all see it. Resume is refused while `source` by the guard in `restartSeat`. `bindSeat` (`:352-356`) clears the mark.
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
     (revised 2026-12-24 against slice 2 as built, PR #376: decided on the server in restartSeat's fresh/recover switch, before the source guard; the mark is cleared by the fenced fresh seat.configure; "left" needs a lead ruling, because D121 gives a left seat session plain not_member)
     (analyze fold, 2026-12-24) Ruled by lead ruling m-ca2lecsvexxvf86hi0odusjpbg (2026-12-24): departure first for adopt-marked seats only, as a D122 amendment of D121. A seat with no mark keeps D121's plain not_member for a left session.
{source} --deferred seat.adopt (no seat configuration, workspace_ref rechecked)--> {seat}   (round 2, item 4; refused without an existing source mark for S)
```

**Format 8.** Shape widening only (no row rewrite), built on #252's format 7. `CurrentFormat` goes 7 to 8. Rollback is through the pre-migration snapshot (KL-2).

**The format number is provisional** (revised 2026-12-24 against slice 2 as built, PR #376; lead ruling m-yx340ybl69mlptj1qt4co2ehx8, 2026-12-24). Mission #354 (signals) may also need a store format. Whichever of adoption and signals merges first takes 8, and the other takes 9. Every "format 8" in this mission means "the next format, 8 or 9 by that ruling". Code derives the number from `storage.CurrentFormat` and never writes it a second time. The integration step changes only the places below.

**Where the format number appears** (checked at PR #376, which is main b00198d5):
1. `internal/storage/format.go:11`, `CurrentFormat`: the one source.
2. `internal/storage/migrate/frozen.go:36-40`: the new `formatN = widen(format7, formatNChanges(format7))` entry and its `frozenFamilies` slot. The slot index is the number.
3. The new step file `internal/storage/migrate/stepN.go`: `Register(Step{From: 7, To: N, Name: "format-N"})`, and the file's name.
4. Test pins: the new step test (`stepN_test.go`), and any fixture directory named for the source format. The existing tests use `storage.CurrentFormat` symbolically (`api/helpers_test.go:35`, `api/migrate_test.go:48`, `api/run_test.go:610-642`, `api/seat_lifecycle_test.go:200`). `contracttest/load/anchor_test.go:10-36` ties the contract packages to the schema constant in item 5. New tests here pin the number only through `storage.CurrentFormat`.
5. Schemas: `docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json:58` (`format_version` const 7, read by the anchor test), and the comment in the stored seat schema `membership-seats.schema.json` (CD-7).
6. Docs: freeze row D122 (CD-10), CD-7, `surfaces.md`'s stored-record layout row if it names the format, and this mission's plan, research and data model, where the number is marked provisional.

`controller.migrate.response`'s consts 6 and 7 (`slice-1-contracts/schemas/cli/controller.migrate.response.schema.json:203`, slice-5 `:74`) belong to #252's settings step and don't change.

### Session and credential records

Unchanged shapes. The credential step is `ReplaceSession(old credential, bearer_sha256)`: the old credential gets `RevokedAt`, and the new hash is indexed for the same subject. Presence, state, lease, incarnation and claims are untouched. The first launch-bound join rotates it once more, as every continuity join does (`membership/join.go:621`); NFR-001 scans that bearer too.

### Seat configuration (`seat.configure`)

(added 2026-12-23 after post-plan round 1, finding 7) New optional request member `if_conversation`: the write is refused `state_conflict` in its transaction unless the seat's `conversation_ref` is null or equals it. (revised 2026-12-24 against slice 2 as built, PR #376) The refusal carries reason `conversation_changed`, which D121 already defines. As built, `expected_conversation` also requires the old session to be fresh-eligible (`membership/seats.go:376-394`). `seat add`'s final configure sends it. It is never sent with slice 2's `expected_conversation` (exactly the old conversation, to let `fresh` replace it).

### `seat.adopt` reply

`{seat, adoption: {session, credential: "moved" | "unchanged", reason, candidate}}`. `candidate` is `SHA-256("agent-bus seat.adopt candidate\0" + bearer_sha256)`, never the raw `bearer_sha256` (finding 1).

**Credential-state names across surfaces** (analyze fold, 2026-12-24). One state, three vocabularies:

| Meaning | HTTP `seat.adopt` reply `adoption.credential` | CLI `seat add` data `adoption.credential` | Seat view `adoption.credential` and stored `pending_adoption.credential` |
|---|---|---|---|
| the credential is still the hand profile's | `unchanged` | `pending` | `source` |
| the credential has moved to the seat profile | `moved` | `moved` | `seat` |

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
