# Decision Moment `01M9ZE6XDSTVSHJNFVZ242K972`

- **Mission:** `single-attach-per-conversation-01M9ZE2C`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.duplicate-boundary`
- **Input key:** `duplicate_boundary`
- **Status:** `resolved`
- **Created:** `2026-12-16T12:46:05.753743+00:00`
- **Resolved:** `2026-12-16T12:47:52.912383+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Should the one-attach guard cover duplicates on the same machine and client profile only (a local OS lock: no new server state, crash-safe by construction), or also a second attach from another host (needs server-side holder state)?

## Options

- Same machine and client profile only (recommended)
- Also cross-host (server-side holder)
- Other

## Final answer

Same machine and client profile only (local); cross-host filed as a follow-up

## Rationale

_(none)_

## Change log

- `2026-12-16T12:46:05.753743+00:00` - opened
- `2026-12-16T12:47:52.912383+00:00` - resolved (final_answer="Same machine and client profile only (local); cross-host filed as a follow-up")
