# Decision Moment `01M8SBJE975FT4KF2VCWC6842Y`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.verify.live`
- **Input key:** `verify_live`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:49.319413+00:00`
- **Resolved:** `2026-12-01T17:48:50.751476+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How does install verify check a store that a running controller holds?

## Options

_(none)_

## Final answer

Lead ruling E5 (binding): while the bus runs, install verify reads the store format and generation from the running controller's controller status (operator bearer, local HTTPS) instead of opening the locked store; when the controller is down, the strict read-only open as today.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:49.319413+00:00` - opened
- `2026-12-01T17:48:50.751476+00:00` - resolved (final_answer="Lead ruling E5 (binding): while the bus runs, install verify reads the store format and generation from the running controller's controller status (operator bearer, local HTTPS) instead of opening the locked store; when the controller is down, the strict read-only open as today.")
