# Decision Moment `01M8TQBNXHWPB068DTZWCTWFQ8`

- **Mission:** `slice-6c-machine-01M8TQB2`
- **Origin flow:** `specify`
- **Slot key:** `specify.machine.apply`
- **Input key:** `machine_apply`
- **Status:** `resolved`
- **Created:** `2026-12-02T06:34:05.105959+00:00`
- **Resolved:** `2026-12-02T06:34:06.473063+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What does the machine form of plan and apply do?

## Options

_(none)_

## Final answer

Lead ruling G2 (binding): plan and apply without --root carry every registered suite: stop each running owned controller, flip, start each with readiness, journalled per step, reusing the 6b finalizer. Store-scoped steps stay per suite and are only listed with exact commands. A running foreign controller refuses the whole plan before any change.

## Rationale

_(none)_

## Change log

- `2026-12-02T06:34:05.105959+00:00` - opened
- `2026-12-02T06:34:06.473063+00:00` - resolved (final_answer="Lead ruling G2 (binding): plan and apply without --root carry every registered suite: stop each running owned controller, flip, start each with readiness, journalled per step, reusing the 6b finalizer. Store-scoped steps stay per suite and are only listed with exact commands. A running foreign controller refuses the whole plan before any change.")
