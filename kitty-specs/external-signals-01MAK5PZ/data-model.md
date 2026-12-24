# Data model: External signals

## Constants

| Name | Value | Used for |
|---|---|---|
| settling time | 120 s | FR-012 |
| seat minimum | 300 s | FR-010 |
| promised warning | 600 s | FR-003 |
| material change | 60 s | FR-011 |
| `notice` expiry | 4 h after the newest report | FR-014 |
| `urgent` expiry | deadline + 15 min | FR-014 |
| report age limit | 120 s old, 60 s ahead | FR-005 |

None of these is an admin setting in this slice. The lead step is.

## Signal record: `manager/signals`, key `[type]`

One record per type, so each change is one atomic write. The family is additive. A type with no record has never been reported.

| Field | Meaning |
|---|---|
| `type` | `power` |
| `episode` | Goes up by one when `notice` or `urgent` is applied from `clear` or `unknown`. An episode stays open through `unknown`, until `clear` is sent or a new one starts and takes over its `told[]`. |
| `level` | The last level **sent**: `notice`, `urgent`, `clear` or `unknown`. |
| `reported` | The newest level reported. Below `level` only while settling. |
| `observed_at` | When the newest applied report was observed. |
| `raised_at` | When the episode began. |
| `deadline`, `sent_deadline` | The newest deadline, and the one last sent. Null unless `urgent`. |
| `short_warning` | Any rise to `urgent` in the episode left less than 600 s. (Corrected 2026-12-24, WP05 review: it said the first `urgent` only, which hides a short warning that follows a `notice`.) |
| `expires_at` | Null at `clear` and `unknown`. |
| `settling` | Null, or `{level, due_at}`: the highest level reported since the drop began, and when to send it. |
| `projects[]` | See below. Emptied when `clear` is sent. |

**Project progress** (`projects[]`, ordered by project):

| Field | Meaning |
|---|---|
| `project` | |
| `stage` | `waiting_lead`, `lead_told`, `lead_directing` or `seats_told` |
| `lead_step_ends` | Null unless the lead step is running. |
| `lead` | Null, or the session and delivery last sent to the lead. |
| `told[]` | Each session told in this episode, with its latest delivery. |

## Applying a report

In this order. The first rule that matches decides.

1. Type not in the settings: `not_found`. Type not in the credential's capabilities: `forbidden`.
2. Too old, too far ahead, or older than the newest applied: `state_conflict`, reason `out_of_date`. A stored `observed_at` later than the server's clock is ignored.
3. `clear` with nothing open: `unchanged`, nothing sent.
4. **Up** (`urgent` from `notice`, or `notice` or `urgent` from `clear` or `unknown`): cancel settling and send at once.
5. **Same level:** cancel settling, and record the new deadline and expiry. If the deadline is at least 60 s earlier than `sent_deadline`, send again.
6. **Down** (including `clear` from `unknown`): start settling, due 120 s from now. If already settling, raise `settling.level` to the reported level if that is higher, and keep `due_at`.

**What is saved and answered** (settled 2026-12-24 after the WP01 review):

- Once a type has a record, every accepted report saves its `observed_at`, even when nothing else changes. Otherwise an older report could be accepted later.
- A `clear` for a type with no record writes nothing.
- The answer is `unchanged` when the signal in it is the same as before the report, else `ok`. An exact repeat is always `unchanged`.

## Sending a level

**Who hears it:**
- everyone in `told[]`, except sessions that have left or retired; and
- for `notice` and `urgent`, whoever the policy adds:

| Policy | Adds | Stage |
|---|---|---|
| `leads` | The live lead, or nobody yet | `lead_told`, or `waiting_lead` |
| `all` | Every live or away session | `seats_told` |
| `leads_then_seats`, lead live and time to spare | The live lead | `lead_told`, with `lead_step_ends` |
| `leads_then_seats`, otherwise | Every live or away session | `seats_told` |

`lead_step_ends` is the earlier of (now + `lead_step_seconds`) and (deadline − 300 s). If that isn't after now, there is no time to spare. An earlier deadline recalculates it and never moves it later.

A project already at `seats_told` stays there. A rise from `notice` to `urgent` restarts the stage from the `urgent` policy.

Each project gets one message for its lead and one for its seats, because the wording differs. Both carry the same `signal` object.

## Timed rules

Manager's existing sweep runs them. Each always writes, so none can loop. A restart handles whatever fell due while the controller was down.

| Rule | Due | Effect |
|---|---|---|
| `signal_settled` | `settling.due_at` | Send `settling.level`. If `reported` is lower still, start settling again. After `clear`, empty `projects[]`. |
| `signal_lead_step` | `lead_step_ends`, but never while settling | Lead's delivery `acknowledged` and that lead live at that time: `lead_directing`. Otherwise tell the seats: `seats_told`. If the deadline has already passed by the current time, end the step and tell nobody. |
| `signal_expired` | `expires_at` | Send `unknown` once. Keep `told[]`, so a later `clear` still reaches everyone. |

At the same instant they run in that order, after every existing rule.

**Settling holds the lead step.** If the drop is sent, the step ends. If the level goes back up, the step resumes with its old end time, or at once if that has passed.

**After downtime** the rules run in time order, as existing ones do. A `clear` that was settling when the controller stopped is therefore sent, not replaced by `unknown`. The deadline check above stops an old `urgent` from being sent first.

**One function.** Reports, timed rules, lead arrival and start-up all go through one reconcile step that takes the current time, so these rules exist in one place.

**A lead arrives** (existing hook): if the level is `notice`, `urgent` or `unknown` and this session isn't in `told[]`, send it the current level and add it. It then hears the end like everyone else. `waiting_lead` or `lead_directing` becomes `lead_told`: a new lead hasn't acknowledged anything, so it doesn't inherit the old lead's direction (corrected 2026-12-24, WP06 review). This also holds between an `urgent`'s deadline and its expiry: the new lead is sent the `urgent`, with no lead step, and nobody else is newly told. A running lead step keeps its end time and now watches the new lead's delivery.

With no lead step running, a new lead told an `urgent` before its deadline, in a project not yet at `seats_told`, is placed by the current `urgent` policy exactly as in "Sending a level": under `leads_then_seats` a lead step starts, ending at the earlier of (now + `lead_step_seconds`) and (deadline − 300 s), and the lead's message carries `acknowledge_by`. If that time isn't after now, the live and away sessions not yet told are told at once: `seats_told`. A step that starts while a drop is settling is held like any other. `notice`, `unknown` and the policies `leads` and `all` start no step on arrival. (Corrected 2026-12-24, final review: a lead who took over from a directing lead was told with no step, so its silence never reached the seats.)

```mermaid
stateDiagram-v2
    [*] --> clear
    clear --> notice: report
    clear --> urgent: report
    notice --> urgent: report, at once
    urgent --> notice: after settling
    notice --> clear: after settling
    urgent --> clear: after settling
    notice --> unknown: expired
    urgent --> unknown: expired
    unknown --> clear: after settling
    unknown --> notice: new episode
    unknown --> urgent: new episode
```

## Invariants

1. Every session in `told[]` that hasn't left or retired receives the message that ends the episode.
2. No session is sent a level twice in a row, except an `urgent` with a materially earlier deadline. A level can be sent again after a lower one was sent.
3. The record and its messages are written in one transaction.
4. No other record changes: work, leases, stalls, waits and commitments are untouched.
5. Producer text never reaches a message. The report carries only a type, a level, a number of seconds and a time.

## Producer credential: `identity/credentials`

An existing record with `kind: "producer"`, `subject` the name the admin gave it (for example `ups`), `capabilities: ["signal:power"]` and `expires_at: null`. Two valid credentials may share a name, so a new one can be installed before the old one is revoked.

It is valid when it isn't revoked and its epoch is current. A restore ends both.

## Settings: `signal_delivery` in `admin-settings.json`

```json
"signal_delivery": {
  "power": {
    "notice": { "deliver": "leads" },
    "urgent": { "deliver": "leads_then_seats", "lead_step_seconds": 120 }
  }
}
```

- `"power": {}` is enough: the values above are the defaults. Without `power`, the type is off.
- `deliver` is `leads`, `all` or `leads_then_seats`. `notice` can't be `leads_then_seats`, because it has no deadline to work back from.
- `lead_step_seconds` is 30 to 300, and only allowed with `leads_then_seats`.
- The group is optional and the file stays at version 1.

## Store format

One step: format 8 if this merges before #338, else 9. It widens the credential kind and the alert in stored messages, and rewrites no rows.
