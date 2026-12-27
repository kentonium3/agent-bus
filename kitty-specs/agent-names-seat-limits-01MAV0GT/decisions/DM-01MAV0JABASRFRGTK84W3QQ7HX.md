# Decision Moment `01MAV0JABASRFRGTK84W3QQ7HX`

- **Mission:** `agent-names-seat-limits-01MAV0GT`
- **Origin flow:** `specify`
- **Slot key:** `specify.settings.api`
- **Input key:** `settings_api`
- **Status:** `resolved`
- **Created:** `2026-12-27T05:46:23.466809+00:00`
- **Resolved:** `2026-12-27T05:47:20.432806+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Admin settings today are a file read at controller start, with no API. What does keep it behind the API mean for S3? (a) Add an operator-authenticated read of the project maximums and role limits now; writing stays file plus restart until the control suite. (b) Read and write now, with live apply. (c) No API now; the spec only keeps it API-shaped.

## Options

- a: read API now, write later
- b: read and write now
- c: none now
- Other

## Final answer

a: operator-authenticated read only, in scope for the security review; no write surface (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g)

## Rationale

_(none)_

## Change log

- `2026-12-27T05:46:23.466809+00:00` - opened
- `2026-12-27T05:47:20.432806+00:00` - resolved (final_answer="a: operator-authenticated read only, in scope for the security review; no write surface (lead ruling m-5wu7ma3ytqlvc5uaz46cfc0w1g)")
