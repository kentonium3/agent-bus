# Decision Moment `01MAATNX0SSEPY62MTMWGWYS4M`

- **Mission:** `seat-lifecycle-defects-01MAAT2P`
- **Origin flow:** `plan`
- **Slot key:** `plan.launch.workspace-source`
- **Input key:** `launch_workspace_source`
- **Status:** `resolved`
- **Created:** `2026-12-20T22:55:38.521037+00:00`
- **Resolved:** `2026-12-20T22:55:42.339320+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Where does launch print take the workspace from when --workspace is omitted?

## Options

- Bus seat record only
- Seat record, then wake config, else refuse
- Always require --workspace
- Other

## Final answer

Seat record, then wake config, else refuse (AD-8). Planner's call under the lead's instruction to decide where the record settles it (m-u3k22afxpjuzo1jo3hxkne65xr); the record does not fully settle it because attended seats have no bus seat record, so the lead confirms or amends at the plan-review report.

## Rationale

_(none)_

## Change log

- `2026-12-20T22:55:38.521037+00:00` - opened
- `2026-12-20T22:55:42.339320+00:00` - resolved (final_answer="Seat record, then wake config, else refuse (AD-8). Planner's call under the lead's instruction to decide where the record settles it (m-u3k22afxpjuzo1jo3hxkne65xr); the record does not fully settle it because attended seats have no bus seat record, so the lead confirms or amends at the plan-review report.")
