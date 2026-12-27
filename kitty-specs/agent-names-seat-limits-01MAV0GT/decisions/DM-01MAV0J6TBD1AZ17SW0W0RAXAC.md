# Decision Moment `01MAV0J6TBD1AZ17SW0W0RAXAC`

- **Mission:** `agent-names-seat-limits-01MAV0GT`
- **Origin flow:** `specify`
- **Slot key:** `specify.names.carrier`
- **Input key:** `name_carrier`
- **Status:** `resolved`
- **Created:** `2026-12-27T05:46:19.851175+00:00`
- **Resolved:** `2026-12-27T05:47:16.891129+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What carries an agent's name, and what counts as a restart that keeps it? (A) A join creates an attended seat whose id is the name; a restart in a new conversation on the same machine is offered 'Resume <name>' as a numbered choice in the form. (B) The name lives on the session; only the same conversation resuming keeps it, a fresh conversation gets N+1.

## Options

- A: join creates a seat; Resume <name> in the form
- B: name on the session; same conversation only
- Other

## Final answer

A: a join creates an attended seat whose id is the name; a restart in a new conversation on the same machine is offered 'Resume <name>' as a numbered form choice (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g, 2026-12-27; Kent to confirm the form behaviour before any implement claim)

## Rationale

_(none)_

## Change log

- `2026-12-27T05:46:19.851175+00:00` - opened
- `2026-12-27T05:47:16.891129+00:00` - resolved (final_answer="A: a join creates an attended seat whose id is the name; a restart in a new conversation on the same machine is offered 'Resume <name>' as a numbered form choice (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g, 2026-12-27; Kent to confirm the form behaviour before any implement claim)")
