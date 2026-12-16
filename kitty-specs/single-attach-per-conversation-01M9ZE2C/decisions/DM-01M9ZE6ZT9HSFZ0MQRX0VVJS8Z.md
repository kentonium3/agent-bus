# Decision Moment `01M9ZE6ZT9HSFZ0MQRX0VVJS8Z`

- **Mission:** `single-attach-per-conversation-01M9ZE2C`
- **Origin flow:** `specify`
- **Slot key:** `specify.writes.unverifiable`
- **Input key:** `unverifiable_holder`
- **Status:** `resolved`
- **Created:** `2026-12-16T12:46:08.201660+00:00`
- **Resolved:** `2026-12-16T12:47:55.256023+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

If the client cannot determine whether the caller belongs to the holder (process lookup fails), should the write fail closed with its own refusal or be allowed?

## Options

- Fail closed with a distinct code (recommended)
- Allow and warn
- Other

## Final answer

Fail closed with a distinct code; message says close the duplicate session or restart the seat

## Rationale

_(none)_

## Change log

- `2026-12-16T12:46:08.201660+00:00` - opened
- `2026-12-16T12:47:55.256023+00:00` - resolved (final_answer="Fail closed with a distinct code; message says close the duplicate session or restart the seat")
