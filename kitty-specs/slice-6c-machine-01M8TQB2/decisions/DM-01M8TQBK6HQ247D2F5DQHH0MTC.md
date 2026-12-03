# Decision Moment `01M8TQBK6HQ247D2F5DQHH0MTC`

- **Mission:** `slice-6c-machine-01M8TQB2`
- **Origin flow:** `specify`
- **Slot key:** `specify.machine.registration`
- **Input key:** `registration_model`
- **Status:** `resolved`
- **Created:** `2026-12-02T06:34:02.321434+00:00`
- **Resolved:** `2026-12-02T06:34:03.754942+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How is a suite registered on an install?

## Options

_(none)_

## Final answer

Lead ruling G1 (binding): the unit record under the install root's units directory is the registration; install register --root writes the same record with manager none for a bus without a unit; no separate registry file; unregister through install remove --root. D6-L-11: the next install plan includes the suite and its data is not moved.

## Rationale

_(none)_

## Change log

- `2026-12-02T06:34:02.321434+00:00` - opened
- `2026-12-02T06:34:03.754942+00:00` - resolved (final_answer="Lead ruling G1 (binding): the unit record under the install root's units directory is the registration; install register --root writes the same record with manager none for a bus without a unit; no separate registry file; unregister through install remove --root. D6-L-11: the next install plan includes the suite and its data is not moved.")
