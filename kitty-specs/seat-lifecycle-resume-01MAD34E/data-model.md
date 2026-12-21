# Data model: Seat lifecycle: resume instead of rejoin, and the away state

All changes are in store format 5 (research.md R-9). The admin constants live in one file:

| Constant | Value | Meaning |
|---|---|---|
| `AwayHold` | 72 h | From the lapse to the hold's end, when the session becomes `gone` |
| `ResumeWindow` | 7 days | From a rule retirement to the point past which a resume needs operator approval |

Both are listed for agent-bus#252, with no flag, policy member, skill text or MCP tool (NFR-001).

## Session record (`membership/sessions`)

| Field | Change | Values | Rule |
|---|---|---|---|
| `state` | widened | `idle`, `working`, **`away`**, `gone`, `left`, `retired` | `away` isn't live (`live()` stays idle or working) and isn't departed |
| `away_since` | new, nullable | time | Set at the lapse to the lease deadline that lapsed. Cleared on return and at the hold's end |
| `away_episode` | new | integer ≥ 0 | Incremented at each lapse to `away`. It is the episode of the `session_away` alert |
| `retirement` | new, nullable | `{cause: "rule"\|"deliberate", at: time}` | Set in the same transaction as `retired`, and cleared by a resume |
| `retire_deadline` | meaning unchanged | time | Set when the session becomes `gone` at the hold's end: hold end + `retirement_seconds` |
| `incarnation` | unchanged rule | integer ≥ 1 | No bump on an away return. Bumped on a resume from `gone` or `retired` (the credential is swapped, as in today's rejoin) |

The deadline index gains `[unix_ms, "away_hold", sessionID]`, written at the lapse and removed on return or by the rule.

## Session transitions (state-machines.md Session section)

| From | Trigger | To | Effects, in one transaction |
|---|---|---|---|
| `idle`, `working` | Rule `session_lease`: the lease deadline passed (or lazily in `Authorize`) | `away` | `away_since` = lease deadline; `away_episode`++; the `away_hold` deadline is written; the session's `inactive` and `not_begun` deadlines are deleted; claims stay `leased`; the `session_away` alert is raised; `LeadDeparted` runs if no other lead is live; owned commitments pause (source `away`); the seat is unchanged |
| `away` | Any session-authenticated call with its own bearer, before the hold's end | `idle` | A lease starts; the `away_hold` deadline is removed; `away_since` is cleared; deadlines are re-armed with fresh clocks (`NoteAssigneeReturn` precedent); the commitment pause clears; the `session_away` episode closes; lead arrival runs if it is the lead; no credential swap, no incarnation bump |
| `away` | `session join` continuity with its own bearer | `idle` | As above |
| `away` | Rule `away_hold`: the hold ended | `gone` | Today's `endLease` effects at the hold's end: D6 stall (`delivery_stalled`); `assignee_gone` on pending work; the seat goes `uncertain`; `retire_deadline` is set; the commitment pause clears (the ladder proceeds as for gone); the `session_away` episode closes |
| `gone` | `session join` continuity (today) | `idle` | Unchanged. Stalled claims stay held and are continued by `work begin` with evidence |
| `retired` with `retirement.cause = rule` and `now ≤ retirement.at + ResumeWindow` | `session join` continuity with its own conversation | `idle` | As a gone rejoin; `retirement` is cleared |
| `retired` with `retirement.cause = rule` and `now > retirement.at + ResumeWindow` | `session join` continuity | unchanged, intent `awaiting_approval` | Refused `choice_required`; the operator choice is `project configure --approve-intent <J> --role <R>`. When approved, the next join resumes as above |
| `retired` with `retirement.cause = deliberate` | `session join` continuity | unchanged | Refused `not_member`; the next step is the exact fresh-join command |
| any non-terminal including `away` | `session remove` or base-credential revocation | `retired` | `retirement = {deliberate, at}`; claims stall (D6) as today |
| `gone` | Rule `retirement` | `retired` | `retirement = {rule, at}` |

## Delivery (`messaging/deliveries`)

There are no field changes. Two rules are amended:
- **D6:** a claim may stay `leased` while its holder is `away` within its hold.
- **D10:** a forced cancel accepts an `away` assignee.

## Alert (`manager/alerts`)

There is a new rule `session_away`, with subject the session id and episode `away_episode`. It is open from the lapse until the session returns or the hold ends. It is published to the live lead, and retained when none is live.

Its catalogue text is fixed:
- "Session <S> (<role>, seat <seat or none>) is away since <T>; its claims are held until <T+hold>."
- The command is `agent-bus session status --project <P> --conversation <lead's C>`, filled for the reader.

It isn't a stall rule.

## Commitment (`manager/commitments`)

`pause.source` gains `away`. The away hook only sets or clears pauses whose source is `away`; an `operator` pause wins and is never touched.

## Views

- `session_view.state` and the `session_status_item` state enum gain `away`.
- Both views gain optional `away {since, held_until}` when away.
- The roster excludes an away candidate with the existing reason `lease_expired` (`internal/roster/eligibility.go:53-54`), so it is not offered for assignment. No new reason code is needed (C-005). The away detail is in the session view.
