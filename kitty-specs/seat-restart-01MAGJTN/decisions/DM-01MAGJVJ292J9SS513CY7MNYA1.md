# Decision Moment `01MAGJVJ292J9SS513CY7MNYA1`

- **Mission:** `seat-restart-01MAGJTN`
- **Origin flow:** `specify`
- **Slot key:** `specify.adoption.credential`
- **Input key:** `adoption_credential`
- **Status:** `resolved`
- **Created:** `2026-12-23T04:34:21.897333+00:00`
- **Resolved:** `2026-12-23T04:34:23.148778+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

On adoption, copy the session credential into the seat's launch profile, or rotate it once so it never exists in two places?

## Options

- rotate-on-adopt
- copy
- Other

## Final answer

rotate-on-adopt (lead m-khueahl3rxdytmpgdrlv2cmeif, 2026-12-23). New security design: named security review at post-plan and pre-merge, property: after adoption only the seat's launch profile holds a usable credential for that session.

## Rationale

_(none)_

## Change log

- `2026-12-23T04:34:21.897333+00:00` - opened
- `2026-12-23T04:34:23.148778+00:00` - resolved (final_answer="rotate-on-adopt (lead m-khueahl3rxdytmpgdrlv2cmeif, 2026-12-23). New security design: named security review at post-plan and pre-merge, property: after adoption only the seat's launch profile holds a usable credential for that session.")
