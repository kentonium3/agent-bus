# Decision Moment `01M8SBJ8MR9N9K5RP9E53K7V4A`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.service.exit_codes`
- **Input key:** `exit_codes`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:43.544769+00:00`
- **Resolved:** `2026-12-01T17:48:45.004749+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How does the controller's exit code steer restarts?

## Options

_(none)_

## Final answer

Lead ruling E1 (binding): a startup busy (store lock held) stays a refusal with exit 2 and the unit does not restart on 2; transient failures exit 3 and are restarted. The resolved conflict with research-brief.md:376-392 is recorded in a freeze row.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:43.544769+00:00` - opened
- `2026-12-01T17:48:45.004749+00:00` - resolved (final_answer="Lead ruling E1 (binding): a startup busy (store lock held) stays a refusal with exit 2 and the unit does not restart on 2; transient failures exit 3 and are restarted. The resolved conflict with research-brief.md:376-392 is recorded in a freeze row.")
