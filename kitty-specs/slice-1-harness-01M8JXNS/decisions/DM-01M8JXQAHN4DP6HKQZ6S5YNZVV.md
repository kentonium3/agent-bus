# Decision Moment `01M8JXQAHN4DP6HKQZ6S5YNZVV`

- **Mission:** `slice-1-harness-01M8JXNS`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.pending-target`
- **Input key:** `pending_target`
- **Status:** `resolved`
- **Created:** `2026-11-29T05:51:22.677326+00:00`
- **Resolved:** `2026-11-29T05:51:32.978201+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Which vectors may still report pending against a target after the mission? The brief says the 2 rehearsal vectors, but the package has 4 ci:false vectors (rh-power-loss, rh-durable-publication, lx-expired-before-sweep, st-request-expiry).

## Options

_(none)_

## Final answer

Every ci:true vector (50 of the 54 pending today) stops reporting pending. The 4 ci:false vectors may stay pending: they need server-side fault injection (rule_sweep_hold, fault_injector) that belongs to the rehearsal run. The discrepancy with the brief's count of 2 is reported to the lead.

## Rationale

_(none)_

## Change log

- `2026-11-29T05:51:22.677326+00:00` - opened
- `2026-11-29T05:51:32.978201+00:00` - resolved (final_answer="Every ci:true vector (50 of the 54 pending today) stops reporting pending. The 4 ci:false vectors may stay pending: they need server-side fault injection (rule_sweep_hold, fault_injector) that belongs to the rehearsal run. The discrepancy with the brief's count of 2 is reported to the lead.")
