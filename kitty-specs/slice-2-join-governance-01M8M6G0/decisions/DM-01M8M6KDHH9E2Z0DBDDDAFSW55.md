# Decision Moment `01M8M6KDHH9E2Z0DBDDDAFSW55`

- **Mission:** `slice-2-join-governance-01M8M6G0`
- **Origin flow:** `specify`
- **Slot key:** `specify.identity.lockout-policy`
- **Input key:** `lockout_policy`
- **Status:** `deferred`
- **Created:** `2026-11-29T17:45:46.289808+00:00`
- **Resolved:** `2026-11-29T17:46:34.593739+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What failure threshold, window and lockout duration does the authentication lockout use? No design document states values.

## Options

_(none)_

## Final answer

_(none)_

## Rationale

No input states a threshold, window or duration (data model identity/lockouts has failures and until only). Goes to the lead. The plan carries a provisional default (5 failures within 15 minutes, locked 15 minutes, per subject hash, the same busy for known and unknown credentials) only so the contract WP can be drafted; a ruling replaces it before that WP is approved.

## Change log

- `2026-11-29T17:45:46.289808+00:00` - opened
- `2026-11-29T17:46:34.593739+00:00` - deferred
