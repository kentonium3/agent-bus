# Data model: Seat lifecycle: resume instead of rejoin, and the away state

All changes are in store format 5 (research.md R-9). Revised 2026-12-21 after post-plan review rounds 1 and 2 (research.md R-14, R-16) and the rulings in spec A-1 to A-6.

The admin constants live in one file, `internal/membership/adminsettings.go`:

| Constant | Value | Meaning |
|---|---|---|
| `AwayHold` | 72 h | From the lapse (`away_since`) to `held_until`, when the session becomes `gone` |
| `ResumeWindow` | 7 days | From `retirement.at`, inclusive, during which a rule-retired session resumes automatically |

Both are listed for agent-bus#252, with no flag, policy member, skill text or MCP tool (NFR-001).

## Session record (`membership/sessions`)

| Field | Change | Values | Rule |
|---|---|---|---|
| `state` | widened | `idle`, `working`, **`away`**, `gone`, `left`, `retired` | `away` isn't live (`live()` stays idle or working) and isn't departed |
| `away_since` | new, nullable | time | Set at the lapse to the lease deadline that lapsed. `held_until` = `away_since + AwayHold`; it's derived, not stored. Cleared on any exit from away |
| `away_episode` | new | integer ≥ 0, never null | Incremented at each lapse to `away`. It is the episode of the `session_away` alert |
| `retirement` | new, nullable | `{cause: "rule"\|"deliberate", at: time}` | Set in the transaction that retires. `at` is the effective retirement instant, which for a rule retirement is the stored `retire_deadline`, not the transaction clock. Cleared by a resume |
| `retire_deadline` | meaning changed | time | When a lapse ends in `gone` at the hold's end: `held_until + retirement_seconds`. A confirmed stop keeps today's rule |
| `returned_at` | new, nullable | time | Set on every in-place return. It is the return-time baseline for leased-claim inactivity: `applyInactive` uses `max(LastActivityAt, holder.returned_at)` (tasks.md D-2) |
| `incarnation` | unchanged rule | integer ≥ 1 | No bump on an ordinary-call return. Bumped, with the credential rotated, on any `session join` continuity (from away, gone or rule-retired; spec A-4) |

The deadline index gains `[unix_ms, "away_hold", sessionID]`. It is written at the lapse and removed on any exit from away. At equal times, `away_hold` sorts before `commitment_abandoned` (R-14 finding 14).

**Occupancy.** An away session counts toward its role's slot and keeps the conversation index, as gone does today (`membership/choices.go:26-34`: `live() || gone` becomes `live() || away || gone`). A rule-retired session has released both.

## Admission (one rule; R-16 item 2)

Membership has one function, `advance(session, now)`, that the request path and the sweeper both use. It applies every due transition at its own effective time:
- lease lapse → `away` at the lease deadline;
- `held_until` → `gone`;
- `retire_deadline` → `retired`.

The request is judged only after that. The pipeline reruns authorization writable whenever `advance` has a due transition, not only for an away caller (R-17 #1n). The request path tells three kinds of call apart:

| Call kind | Away session, `now < held_until` | Notes |
|---|---|---|
| First external admission (any session-authenticated operation) | Returns in place | The return is committed in its own step of the transaction. A business refusal of the operation rolls back only the operation, so the return stays |
| Continuity `session join` | Returns with rotation (A-4) | |
| Internal recheck (a held poll's rescan or any post-wait snapshot including a quiet timeout, a write-rollback re-auth) | Never returns | A held poll that meets an away caller ends with an empty page, and the client's next request returns it |

**Return.** Return sets `state = idle` and `presence = idle`, then applies any presence the operation supplies. The status line's `wake.self` is a genuine request, so it returns an away session; this is documented in IC-07.

**Effective state of another session** (R-16 item 3). Roster, assignment and forced cancel judge a *target's* effective state at `now` with `advance` evaluated read-only. A lead's request never counts as the target's return.

## Session transitions (state-machines.md Session section)

| From | Trigger | To | Effects, in one transaction |
|---|---|---|---|
| `idle`, `working` | Rule `session_lease`, or lazily on any request. The lease deadline has passed and the backend hasn't confirmed a stop | `away` | `away_since` = lease deadline; `away_episode`++; the `away_hold` deadline is written; the `session_away` alert record is created; the session's `inactive` and `not_begun` deadlines are deleted, the active `inactive` stall on each leased claim ends (its published message stays as history), and open unpublished episodes close (R-16 item 4); claims stay `leased`; `LeadDeparted` runs once if no other lead is live; owned commitments pause (source `away`); the seat and occupancy are unchanged |
| `away` | Any session-authenticated call with its own bearer, `now < held_until`, other than a poll rescan or a write-rollback re-auth | `idle` | The pipeline reruns authorization writable (R-14 finding 9). A lease starts; `away_hold` is removed; `away_since` is cleared; the leased `inactive` and pending `not_begun` clocks are re-armed with a return-time baseline that later rule application keeps; a new alarm episode is used and no work activity is written; state and presence become idle; the commitment pause with source `away` clears; lead arrival runs if it is the lead; same credential, same incarnation. The `session_away` alert record is kept until published |
| `away` | `session join` continuity with its own bearer, `now < held_until` | `idle` | As above, except the credential rotates and incarnation is bumped (spec A-4). Omitted project, role and workspace are taken from the session (R-14 finding 1) |
| `away` | `now ≥ held_until` (rule `away_hold`, or lazily) | `gone` | Today's `endLease` effects at `held_until`: D6 stall (`delivery_stalled`) on leased claims; `assignee_gone` on pending work; the seat goes `uncertain`; `retire_deadline` = `held_until + retirement_seconds`; the `away` pause clears (the ladder proceeds as for gone). Lead absence isn't reopened |
| `idle`, `working`, `away` | Confirmed stop (seat evidence, `stopped=true`) | `gone` | Today's `endLease(stopped)`. From away, the gone effects and `retire_deadline` are dated from the accepted stop evidence, not the old lease deadline (R-16 item 10). It also removes `away_hold` and clears the `away` pause in the same transaction |
| `gone` | `session join` continuity (today) | `idle` | Unchanged. Stalled claims stay held and are continued by `work begin` with evidence |
| `retired` with `retirement.cause = rule`, `now ≤ retirement.at + ResumeWindow`, the role's slot free and the conversation index free or still this session's | `session join` continuity with its own bearer and conversation | `idle` | As a gone rejoin. `retirement` is cleared; occupancy and the conversation index are re-taken |
| `retired` with `retirement.cause = rule`, and any of: past the window, slot taken, conversation taken | `session join` continuity, or any call | unchanged | Refused `not_member`, `data.reason = "session_retired"`; `next_step.command` = `agent-bus enroll advance --conversation <C> --project <P> --role <R>`, with a fresh-conversation hint when the old one is taken (spec A-6). The CLI clears exactly the binding that received it |
| `retired` with `retirement.cause = deliberate` | `session join` continuity, or any call | unchanged | The same refusal and command. When the base credential is revoked or the identity epoch is stale, authentication fails first and the existing credential-recovery path applies, not enrolment |
| any non-terminal, including `away` | `session remove`, base-credential revocation or restore | `retired` | `retirement = {deliberate, at: now}`; claims stall (D6) as today; from away, also remove `away_hold` and clear the pause |
| `retired` with `cause = rule` | `session remove` or base revocation | `retired` | `retirement.cause` becomes `deliberate`. The result is an effect, not `unchanged` (R-14 finding 3) |
| `gone` | Rule `retirement` | `retired` | `retirement = {rule, at: retire_deadline}`; occupancy and the conversation index are released, as today |

A call from a rule-retired session that **would** resume (within the window, slot free, conversation free across all scopes) returns `session_expired`, whose next step is `agent-bus session join --conversation <C>`, so wake takes its existing continuity path (R-14 finding 5). A call whose resume would be refused gets the `session_retired` refusal instead, so every call gets the same answer the join would (R-17 #4). Conversation ownership is checked per `(agent, conversation)` across every project and role (R-17 #3). The fresh-conversation hint is `data.fresh_conversation: true`. Resume rechecks base revocation and the identity epoch at redemption.

## Migration 4 → 5 (spec A-5)

| Format-4 state | Format-5 record |
|---|---|
| `idle`, `working` | unchanged; `away_episode = 0` |
| `gone` | unchanged, keeping its stalls, alerts and `retire_deadline`; `away_episode = 0` |
| `left` | unchanged; `away_episode = 0` |
| `retired` | `retirement = {cause: deliberate, at: retire_deadline if present and parseable, else the record's last change time}`; `away_episode = 0` |

## Restart (R-14 finding 8)

- **Stored `away` rows** keep `away_since`. Catch-up applies any `away_hold` and `retirement` due during the downtime, in order, before readiness.
- **Stored live rows** keep today's restart grace (`RestartFloor`).
- No second `session_away` note: the record is keyed by episode.

## Delivery (`messaging/deliveries`)

There are no field changes. Two rules are amended:
- **D6:** a claim may stay `leased` while its holder is `away` with `now < held_until`.
- **D10:** a forced cancel accepts an `away` assignee.

## Alert (`manager/alerts`)

There is a new rule `session_away`. Its key is `(session_away, session id, away_episode)`. Unlike delivery-subject alerts, the record stores its own subject: `{session, project, role, seat, since, held_until}`.

Its lifecycle is publication-driven (R-14 finding 13):
- It is published to the live lead at commit.
- With no live lead, it is retained and published on lead arrival, including when the worker has already returned or the lead itself was the away session.
- It closes only when its message is committed.

Its fixed alert-table text is past tense, because the note can be read after the session has returned (R-16 item 5):
- "Session <S> (<role>, seat <seat or none>) went away at <T>; its claims are held until <T+hold>."
- The command is rendered at publication for the receiving lead: `agent-bus session status --project <P> --conversation <lead's C> --session <S> --include-departed`.

## Commitment (`manager/commitments`)

`pause.source` gains `away`.

- The away hook only sets a pause where none exists, and only clears a pause whose source is `away`.
- An operator pause set during an away pause replaces the source with `operator`, and return then leaves it alone.
- Clearing restarts the ladder only when an `away` pause was actually cleared.
- A commitment created for an owner with an actual away holder starts paused with source `away`. A vacant owner keeps the existing owner-unreachable ladder (R-16 item 10).
- An explicit operator `commitment.resume` during away clears the pause. The away hook doesn't pause it again until the owner's next lapse.

## Views and readers

- `session_view.state` and `session_status_item` (`common.schema.json:1758`) gain `away`, plus optional `away {since, held_until}`.
- **Roster:** an away candidate is excluded with the existing reason `lease_expired`, before any live-only seat check. Its excluded row gains optional `away {since, held_until}`. A direct assignment to an away session is refused as for any excluded candidate.
- The operator roster includes away candidates with the same projection (R-16 item 3).
- Removal readback shows `retirement.cause` to an authorized reader.
- Reader answers are listed in plan.md IC-02, including that a bound away seat blocks hosted disable.
