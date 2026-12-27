# Decision Moment `01MAV0JBGMNB4YF3JBJD4NRD5W`

- **Mission:** `agent-names-seat-limits-01MAV0GT`
- **Origin flow:** `specify`
- **Slot key:** `specify.store.counter`
- **Input key:** `store_counter`
- **Status:** `resolved`
- **Created:** `2026-12-27T05:46:24.660306+00:00`
- **Resolved:** `2026-12-27T05:47:21.638540+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

The never-reused number needs a stored high-water mark per project and role, because seat ids can be reconfigured or collide with the pattern. That is a new store family and store format 9 with a migration step. Approve?

## Options

- Approve format 9 counter family
- Derive from seat records instead
- Other

## Final answer

Approved: stored high-water mark per (project, role), store format 9 with a migration step; nothing on the live bus without Kent's word (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g)

## Rationale

_(none)_

## Change log

- `2026-12-27T05:46:24.660306+00:00` - opened
- `2026-12-27T05:47:21.638540+00:00` - resolved (final_answer="Approved: stored high-water mark per (project, role), store format 9 with a migration step; nothing on the live bus without Kent's word (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g)")
