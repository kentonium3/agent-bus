# Decision Moment `01M8TFJ0XEXZWNRK77TD74RMQQ`

- **Mission:** `slice-4b-seats-01M8TFHR`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.cut`
- **Input key:** `scope_cut`
- **Status:** `resolved`
- **Created:** `2026-12-02T04:17:44.366655+00:00`
- **Resolved:** `2026-12-02T04:17:45.808674+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What is in 4b's scope, and what are the design rulings?

## Options

- Scope cut as proposed with lead rulings 1-7
- Other

## Final answer

Scope cut as proposed (p1fix/s4b/scope-draft.md) with the lead's rulings 1-7 of 2026-12-02 03:50Z (lead relays count as Kent's per rev-4): tmux sole backend on Linux+macOS (min version pinned after native testing); multiple seats per project/role, one reservation per seat, existing role limit, numbered choice when ambiguous; the occupied-seat table as written; operator-only keyed session stop --seat S pinned to the launch id, launch-child --stop (kill-session) + probe + record, vacant only on both confirmations, --resume via existing continuity guards; HTTP seat.status a pure read, the operator CLI probes and reports, dispatch-end evidence = the launcher's own journal or an explicit operator report (no heuristics); format 3, no migration (optional members widen format 3 + freeze row + reopen test + tell the lead); un-defer slice-4-contracts in place, 34 of 41 vectors, 7 handover vectors to 4c; CI = activated vectors with doubles on Linux+macOS + a real tmux smoke with a stub provider on both; attended Claude Code acceptance is post-merge (Kent's go), not a merge gate; launch_account = current user baseline, a separate account and switch optional. Windows launch is a follow-up.

## Rationale

_(none)_

## Change log

- `2026-12-02T04:17:44.366655+00:00` - opened
- `2026-12-02T04:17:45.808674+00:00` - resolved (final_answer="Scope cut as proposed (p1fix/s4b/scope-draft.md) with the lead's rulings 1-7 of 2026-12-02 03:50Z (lead relays count as Kent's per rev-4): tmux sole backend on Linux+macOS (min version pinned after native testing); multiple seats per project/role, one reservation per seat, existing role limit, numbered choice when ambiguous; the occupied-seat table as written; operator-only keyed session stop --seat S pinned to the launch id, launch-child --stop (kill-session) + probe + record, vacant only on both confirmations, --resume via existing continuity guards; HTTP seat.status a pure read, the operator CLI probes and reports, dispatch-end evidence = the launcher's own journal or an explicit operator report (no heuristics); format 3, no migration (optional members widen format 3 + freeze row + reopen test + tell the lead); un-defer slice-4-contracts in place, 34 of 41 vectors, 7 handover vectors to 4c; CI = activated vectors with doubles on Linux+macOS + a real tmux smoke with a stub provider on both; attended Claude Code acceptance is post-merge (Kent's go), not a merge gate; launch_account = current user baseline, a separate account and switch optional. Windows launch is a follow-up.")
