# Data model: Slice 3 follow-up

Store format 3, widened in place (slice 3 plan amendment). Every addition is optional, so existing records stay valid; an older binary refuses a store that holds the new member (`record_corrupt`), and `install apply` snapshots first.

## messaging/deliveries (owner: messaging) — one new optional member

| Member | Type | Meaning |
|---|---|---|
| `stall` | `{rule, since}` | The work stall rule that applied to this delivery's current episode and when. `rule` ∈ `not_begun`, `inactive`, `delivery_stalled`, `assignee_gone`; `since` is the time the alert for that rule carries. |

**Set** when the rule applies: not_begun Apply (since = armed deadline), inactive Apply (since = `last_activity_at` + threshold), `StallHeldBy` (since = stall time), `NoteAssigneeGone` (since = departure time). A later rule replaces an earlier one (for example `not_begun` then `assignee_gone`).
**Cleared** at begin, defer, related activity from the assignee, assignee return, restore from stalled, and when the obligation closes (finish or cancel).

## messaging/capacity (owner: messaging) — registered by slice 3, first used here

| Member | Type | Meaning |
|---|---|---|
| `id` | `cp-` + 26 | Proposal ID; a replacement gets a new ID |
| `project` | slug | Caller's project |
| `role` | slug | A role in the project policy at the time of proposal |
| `proposer` | session ID | The proposing session |
| `proposed_capacity` | integer 0–64 | Proposed concurrent-work limit |
| `reason` | text 1–2000 | Why |
| `at` | time | When recorded |

Key `(project, role, proposer)`; one live record per key. Never written to governance or roster state.

## Read projections

- `obligation_view` (already published): `cancellation {requested_by, requested_at, reason?}` from the obligation; `last_defer {at}` from the delivery; `stall {rule, since}` from the delivery's `stall`, shown only while the live condition holds (research F-04).
- `capacity.read` result: `{proposals: [capacity_proposal], effective: [{role, capacity}]}`, proposals ordered by role then `at`.

## Manager alert records — unchanged shape

`not_begun` currency is taken from the delivery's `stall` through `WorkStallState`; a never-published record is refreshed rather than deduped (research F-06).

> **Correction (2026-12-21, post-merge Codex review):** `install apply` takes no snapshot for a same-format update; recovery to an older binary uses a `controller snapshot` taken before the first candidate write (freeze row D85). Requested rollback probing is tracked in kentonium3/agent-bus#82.
