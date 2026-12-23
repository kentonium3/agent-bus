# Data Model: Declared waits follow-ups (#301)

No stored shape, schema or wire shape changes. The entities below are existing ones; only the rules that change are listed.

## Wait (`manager/waits`, unchanged shape)

- `deadline` (RFC 3339, millisecond precision), `renewals` (integer), `state` (`open`, `met`, `cleared`, `expired`, `failed`).
- **Changed rule (FR-001)**: a session `wait.renew` with a valid future deadline `d` where `d <= deadline` leaves the record unchanged and answers with it. Charging happens only when `d > deadline` and the existing rules accept it.

## Renewal budget (derived, unchanged)

- Sum of `renewals` over waits with the same project, subject and awaited event; spent at `waitRenewals` (1).
- **Changed rule (FR-001)**: a non-extending renewal neither reads the budget for refusal nor adds to it.

## Saved declaration (retry-key record, unchanged)

- **Changed rule (FR-002)**: on replay, checked only for authority: caller membership and standing per D97, subject in the caller's project, and owner or current lead for a session on a commitment subject. Not checked: request lease or delivery, commitment state, awaited event.
- *Amended 2026-12-22 (lead ruling option A):* the caller's lease on a request subject IS checked on replay (it is authority). Not checked: commitment state, awaited event.
- *Amended 2026-12-22 (FR-001):* the no-op renewal applies only to an open wait; a renewal can no longer shorten a wait.

## State transitions

None change. Expiry, met, cleared and failed transitions are as in D108.
