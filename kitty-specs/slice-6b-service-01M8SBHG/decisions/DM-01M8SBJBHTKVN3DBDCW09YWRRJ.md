# Decision Moment `01M8SBJBHTKVN3DBDCW09YWRRJ`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.update.integration`
- **Input key:** `update_integration`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:46.522298+00:00`
- **Resolved:** `2026-12-01T17:48:47.960913+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What happens to a running controller during a store-scoped install apply or rollback?

## Options

_(none)_

## Final answer

Lead ruling E4 (binding): when the controller is ours (our unit exists and is active), stop it through the service manager, wait for the store lock, run the step, start it, then poll readiness; every step journalled intent-before-effect as in 6a. When it is not ours, keep the busy refusal and tell the operator to stop it. Scoped apply no longer returns restart_required; the binary-only case is decided in the plan by precedent.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:46.522298+00:00` - opened
- `2026-12-01T17:48:47.960913+00:00` - resolved (final_answer="Lead ruling E4 (binding): when the controller is ours (our unit exists and is active), stop it through the service manager, wait for the store lock, run the step, start it, then poll readiness; every step journalled intent-before-effect as in 6a. When it is not ours, keep the busy refusal and tell the operator to stop it. Scoped apply no longer returns restart_required; the binary-only case is decided in the plan by precedent.")
