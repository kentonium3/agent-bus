# Decision Moment `01MAV0J94MTA9MFYP4KMRXP23H`

- **Mission:** `agent-names-seat-limits-01MAV0GT`
- **Origin flow:** `specify`
- **Slot key:** `specify.names.length`
- **Input key:** `name_length`
- **Status:** `resolved`
- **Created:** `2026-12-27T05:46:22.228465+00:00`
- **Resolved:** `2026-12-27T05:47:19.256539+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Seat ids are slugs capped at 48 characters, so a long machine-project-role-N cannot be a seat id. What happens? (A) Keep the cap; a join whose name would exceed it is refused with a catalogued code naming the limit. (B) The name becomes its own field (longer cap) separate from the seat id.

## Options

- A: keep 48, refuse with a code
- B: separate name field
- Other

## Final answer

A: keep the 48 cap; where the name would not fit, the form lists that project/role as not accepting with its reason; a catalogued code; admin docs (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g)

## Rationale

_(none)_

## Change log

- `2026-12-27T05:46:22.228465+00:00` - opened
- `2026-12-27T05:47:19.256539+00:00` - resolved (final_answer="A: keep the 48 cap; where the name would not fit, the form lists that project/role as not accepting with its reason; a catalogued code; admin docs (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g)")
