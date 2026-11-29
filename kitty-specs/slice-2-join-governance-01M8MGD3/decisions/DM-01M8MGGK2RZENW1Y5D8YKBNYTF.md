# Decision Moment `01M8MGGK2RZENW1Y5D8YKBNYTF`

- **Mission:** `slice-2-join-governance-01M8MGD3`
- **Origin flow:** `specify`
- **Slot key:** `specify.identity.lockout-policy`
- **Input key:** `lockout_policy`
- **Status:** `resolved`
- **Created:** `2026-11-29T20:38:59.416234+00:00`
- **Resolved:** `2026-11-29T20:39:00.762415+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What failure threshold, window and lockout duration does the authentication lockout use?

## Options

_(none)_

## Final answer

Lead ruling Q1 (2026-11-29): 5 authentication failures within 15 minutes per subject lock that subject for 15 minutes. The subject is a bounded, server-observed pre-authentication subject, not the presented bearer's hash (post-plan review R1-7); only authentication failures count, not session_expired. The values are stated in surfaces.md and the timers table.

## Rationale

_(none)_

## Change log

- `2026-11-29T20:38:59.416234+00:00` - opened
- `2026-11-29T20:39:00.762415+00:00` - resolved (final_answer="Lead ruling Q1 (2026-11-29): 5 authentication failures within 15 minutes per subject lock that subject for 15 minutes. The subject is a bounded, server-observed pre-authentication subject, not the presented bearer's hash (post-plan review R1-7); only authentication failures count, not session_expired. The values are stated in surfaces.md and the timers table.")
