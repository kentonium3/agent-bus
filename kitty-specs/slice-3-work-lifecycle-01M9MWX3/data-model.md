# Data model: Slice 3 work lifecycle

**Amendment 2026-12-12 (lead ruling; see the end of `plan.md`):** the store stays at format 3, widened in place. Read every "format 4, opt" below as "format 3 widened in place, optional", and read "migration (PP-1)" in the deadline index as removed: PP-1 is a known limitation.

Store format 4. Every addition below is an optional member, or a new family, so format-3 records stay valid (research R-01).

## messaging/obligations (owner: messaging)

| Member | Type | Since | Meaning |
|---|---|---|---|
| `cancel_requested` | bool | existing, now set | A cooperative cancellation was requested (O5) |
| `cancel_requested_by` | session id | format 4, opt | Who requested it |
| `cancel_requested_at` | time | format 4, opt | When |
| `cancel_reason` | text 1–2000 | format 4, opt | Optional reason, shown to parties only |

## messaging/deliveries (owner: messaging)

| Member | Type | Since | Meaning |
|---|---|---|---|
| `last_activity_at` | time | format 4, opt | Set at begin, and on related progress from the assignee while leased |
| `episode_seq` | int ≥1 | format 4, opt | Persisted and never reset. Starts at 1 at assign or migration. Increments on begin, defer, related progress from the assignee, and the assignee's return. It is the episode for `inactive` and `assignee_gone` (PP-3/PP-8). |
| `last_defer` | `{at, by}` | format 4, opt | Last holder defer (D5) |

## messaging/messages (owner: messaging)

| Member | Type | Since | Meaning |
|---|---|---|---|
| `relates_to` | `{request: m-…}` | format 4, opt | Binds a question, progress, blocker or note to one work request, and limits delivery to its parties |

## messaging/capacity (new family, owner: messaging)

Key: (project, role, proposer). Bounded: one live proposal per key, and a new proposal replaces it.

| Member | Type | Meaning |
|---|---|---|
| `id` | `cp-…` | Proposal id |
| `project` | project id | |
| `role` | role name | Must exist in the project policy |
| `proposer` | session id | |
| `proposed_capacity` | int 0–64 | Same bounds as role `capacity` |
| `reason` | text 1–2000 | |
| `at` | time | |

Advisory only. `roster` never reads this family.

## governance expiry policy

| Member | Type | Default | Meaning |
|---|---|---|---|
| `stall_inactive_seconds` | int 1–31536000, opt | 3600 | Inactivity threshold for begun work |

## manager/alerts

The rule enum gains `inactive` and `assignee_gone`. The subject stays a delivery id.

## Deadline index (messaging)

| Key | Armed | Removed | Apply guard |
|---|---|---|---|
| `[armed_at+not_begun, not_begun, d]` | assign; defer; assignee return | begin; cancel-close; finish | pending, obligation open, assignee current. The threshold is captured when armed (PP-7). |
| `[last_activity_at+inactive, inactive, d]` | begin; related progress; migration (PP-1) | finish; defer; stall; cancel-close; next re-arm | leased, same `episode_seq`, threshold elapsed |

## State transitions added or changed

| Id | From → To | Trigger | Guard | Same transaction |
|---|---|---|---|---|
| O5 | open → open | `work cancel` (no force) on leased or stalled | project `CurrentLead`, or the current requesting session (not the `assign` grant alone, PP-6) | sets `cancel_requested*`; publishes the owner-composed related `question` to the assignee (PP-5) |
| O3 | open → cancelled | `work finish --outcome cancelled` | as O2, and `cancel_requested` | reply, close and acknowledgement (as O2) |
| D5 | leased → pending | `work defer` | holder at current epoch; `no_external_effect: true` | `last_defer`; `PendingSince`; arm not_begun; drop inactive |
| D11/O4 | pending → withdrawn / cancelled | `work cancel` while pending (never begun, or deferred, PP-4) | unchanged authority | unchanged |
| — | (alert) | `inactive` deadline due | as in the deadline index | alert only; no state change |
| — | (alert) | assignee becomes gone, left or retired with a pending delivery | the delivery is pending and the obligation is open | alert only; no state change |

## Projection: obligation_view (work read)

Adds optional `cancellation {requested_by, requested_at, reason?}`, `last_defer {at}` and `stall {rule, since}`. The `stall` member is computed from messaging facts and membership status; it is not read from manager alerts. The view stays nonconsuming.

## Invariants

1. Only O2, O3 or an authorized cancellation (O4, O6) closes an obligation.
2. No stall rule writes a delivery, an obligation or an assignment.
3. A related message reaches only the request's parties.
4. Each of (rule, delivery, episode) is alerted at most once.
5. A capacity proposal never changes effective capacity.
