# Decision Moment `01M8MM07JTGQJ1JQVE895PYYF4`

- **Mission:** `slice-2-join-governance-01M8MKZH`
- **Origin flow:** `specify`
- **Slot key:** `specify.identity.lockout-policy`
- **Input key:** `lockout_policy`
- **Status:** `resolved`
- **Created:** `2026-11-29T21:39:57.658742+00:00`
- **Resolved:** `2026-11-29T21:39:59.019478+00:00`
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

- `2026-11-29T21:39:57.658742+00:00` - opened
- `2026-11-29T21:39:59.019478+00:00` - resolved (final_answer="Lead ruling Q1 (2026-11-29): 5 authentication failures within 15 minutes per subject lock that subject for 15 minutes. The subject is a bounded, server-observed pre-authentication subject, not the presented bearer's hash (post-plan review R1-7); only authentication failures count, not session_expired. The values are stated in surfaces.md and the timers table.")
