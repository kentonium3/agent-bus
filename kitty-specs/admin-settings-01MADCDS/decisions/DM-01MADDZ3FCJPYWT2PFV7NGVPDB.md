# Decision Moment `01MADDZ3FCJPYWT2PFV7NGVPDB`

- **Mission:** `admin-settings-01MADCDS`
- **Origin flow:** `plan`
- **Slot key:** `plan.leases.wider-gap`
- **Input key:** `lease_gap`
- **Status:** `resolved`
- **Created:** `2026-12-21T23:11:11.852720+00:00`
- **Resolved:** `2026-12-21T23:12:46.826820+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

The post-plan review found a wider lease gap than the one accepted with decision 2. Accept it with a weaker FR-012, or restore the per-session lease length?

## Options

- accept the wider gap
- restore presented_lease_seconds
- Other

## Final answer

accept the wider gap (lead, m-l4cjphuh55osc6obhmbqwpoema, 2026-12-21): FR-012 narrows to the never-shorten guarantee; settings check and controller status warn, with the reason, when an effective lease is below 90 s or below the hosted 30 s maintenance tick plus margin

## Rationale

_(none)_

## Change log

- `2026-12-21T23:11:11.852720+00:00` - opened
- `2026-12-21T23:12:46.826820+00:00` - resolved (final_answer="accept the wider gap (lead, m-l4cjphuh55osc6obhmbqwpoema, 2026-12-21): FR-012 narrows to the never-shorten guarantee; settings check and controller status warn, with the reason, when an effective lease is below 90 s or below the hosted 30 s maintenance tick plus margin")
