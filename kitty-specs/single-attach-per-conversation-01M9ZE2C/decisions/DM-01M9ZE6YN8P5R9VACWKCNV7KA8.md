# Decision Moment `01M9ZE6YN8P5R9VACWKCNV7KA8`

- **Mission:** `single-attach-per-conversation-01M9ZE2C`
- **Origin flow:** `specify`
- **Slot key:** `specify.writes.non-holder-scope`
- **Input key:** `non_holder_scope`
- **Status:** `resolved`
- **Created:** `2026-12-16T12:46:07.016084+00:00`
- **Resolved:** `2026-12-16T12:47:54.075812+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

While a seat holds the attach, should every other process writing as that conversation be refused, including an operator typing agent-bus in a separate terminal?

## Options

- Yes, refuse all non-holder writes (recommended)
- Exempt operator terminals
- Other

## Final answer

Yes, refuse all non-holder writes; op helper uses its own profile; out-of-tree writers inventoried and moved first (FR-010)

## Rationale

_(none)_

## Change log

- `2026-12-16T12:46:07.016084+00:00` - opened
- `2026-12-16T12:47:54.075812+00:00` - resolved (final_answer="Yes, refuse all non-holder writes; op helper uses its own profile; out-of-tree writers inventoried and moved first (FR-010)")
