# Data model: Seat lifecycle: resume instead of rejoin, and the away state

All changes are in store format 5 (research.md R-9). Revised 2026-12-21 after the post-plan review, round 1 (research.md R-14), and the lead's rulings (spec A-1 to A-4).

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
| `incarnation` | unchanged rule | integer ≥ 1 | No bump on an ordinary-call return. Bumped, with the credential rotated, on any `session join` continuity (from away, gone or rule-retired; spec A-4) |

The deadline index gains `[unix_ms, "away_hold", sessionID]`. It is written at the lapse and removed on any exit from away. At equal times, `away_hold` sorts before `commitment_abandoned` (R-14 finding 14).

**Occupancy.** An away session counts toward its role's slot and keeps the conversation index, as gone does today (`membership/choices.go:26-34`: `live() || gone` becomes `live() || away || gone`). A rule-retired session has released both.

## One deadline rule

A single function, used by the request path and the sweeper, decides what an away session is at instant `now` (R-14 finding 7):

- `now < held_until`: still away, so an ordinary call returns it in place.
- `now ≥ held_until`: the hold-end effects apply first, in the same transaction, before the call is judged. The call is then judged against a `gone` session.

## Session transitions (state-machines.md Session section)

| From | Trigger | To | Effects, in one transaction |
|---|---|---|---|
| `idle`, `working` | Rule `session_lease`, or lazily on any request. The lease deadline has passed and the backend hasn't confirmed a stop | `away` | `away_since` = lease deadline; `away_episode`++; the `away_hold` deadline is written; the `session_away` alert record is created; the session's `inactive` and `not_begun` deadlines are deleted, and their open, unpublished alarm episodes are closed; claims stay `leased`; `LeadDeparted` runs once if no other lead is live; owned commitments pause (source `away`); the seat and occupancy are unchanged |
| `away` | Any session-authenticated call with its own bearer, `now < held_until`, other than a poll rescan or a write-rollback re-auth | `idle` | The pipeline reruns authorization writable (R-14 finding 9). A lease starts; `away_hold` is removed; `away_since` is cleared; the leased `inactive` and pending `not_begun` clocks are re-armed from the return time, with no work activity written; the commitment pause with source `away` clears; lead arrival runs if it is the lead; same credential, same incarnation. The `session_away` alert record is kept until published |
| `away` | `session join` continuity with its own bearer, `now < held_until` | `idle` | As above, except the credential rotates and incarnation is bumped (spec A-4). Omitted project, role and workspace are taken from the session (R-14 finding 1) |
| `away` | `now ≥ held_until` (rule `away_hold`, or lazily) | `gone` | Today's `endLease` effects at `held_until`: D6 stall (`delivery_stalled`) on leased claims; `assignee_gone` on pending work; the seat goes `uncertain`; `retire_deadline` = `held_until + retirement_seconds`; the `away` pause clears (the ladder proceeds as for gone). Lead absence isn't reopened |
| `idle`, `working`, `away` | Confirmed stop (seat evidence, `stopped=true`) | `gone` | Today's `endLease(stopped)`. From away it also removes `away_hold` and clears the `away` pause in the same transaction |
| `gone` | `session join` continuity (today) | `idle` | Unchanged. Stalled claims stay held and are continued by `work begin` with evidence |
| `retired` with `retirement.cause = rule`, `now ≤ retirement.at + ResumeWindow`, the role's slot free and the conversation index free or still this session's | `session join` continuity with its own bearer and conversation | `idle` | As a gone rejoin. `retirement` is cleared; occupancy and the conversation index are re-taken |
| `retired` with `retirement.cause = rule`, and any of: past the window, slot taken, conversation taken | `session join` continuity, or any call | unchanged | Refused `not_member`; `next_step.command` = `agent-bus enroll advance --conversation <C> --role <R>` (spec A-1, A-2). The CLI drops its saved binding |
| `retired` with `retirement.cause = deliberate` | `session join` continuity, or any call | unchanged | Refused `not_member` with the same enrol command |
| any non-terminal, including `away` | `session remove`, base-credential revocation or restore | `retired` | `retirement = {deliberate, at: now}`; claims stall (D6) as today; from away, also remove `away_hold` and clear the pause |
| `retired` with `cause = rule` | `session remove` or base revocation | `retired` | `retirement.cause` becomes `deliberate`. The result is an effect, not `unchanged` (R-14 finding 3) |
| `gone` | Rule `retirement` | `retired` | `retirement = {rule, at: retire_deadline}`; occupancy and the conversation index are released, as today |

A heartbeat from a rule-retired session within the window returns `session_expired`, whose next step is `agent-bus session join --conversation <C>`, so wake takes its existing continuity path (R-14 finding 5). Resume rechecks base revocation and the identity epoch at redemption.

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

Its fixed alert-table text is:
- "Session <S> (<role>, seat <seat or none>) is away since <T>; its claims are held until <T+hold>."
- The command is `agent-bus session status --project <P> --session <S>`, filled for the reader.

## Commitment (`manager/commitments`)

`pause.source` gains `away`.

- The away hook only sets a pause where none exists, and only clears a pause whose source is `away`.
- An operator pause set during an away pause replaces the source with `operator`, and return then leaves it alone.
- Clearing restarts the ladder only when an `away` pause was actually cleared.
- A commitment created for an owner who is away (the seat, or the role with no live holder) starts paused with source `away`.

## Views and readers

- `session_view.state` and `session_status_item` (`common.schema.json:1758`) gain `away`, plus optional `away {since, held_until}`.
- **Roster:** an away candidate is excluded with the existing reason `lease_expired`, before any live-only seat check. Its excluded row gains optional `away {since, held_until}`. A direct assignment to an away session is refused as for any excluded candidate.
- Reader answers are listed in plan.md IC-02, including that a bound away seat blocks hosted disable.
