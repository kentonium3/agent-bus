# Decision Moment `01M8M6KG8G6VN7SEN2FG140GRA`

- **Mission:** `slice-2-join-governance-01M8M6G0`
- **Origin flow:** `specify`
- **Slot key:** `specify.governance.program-content`
- **Input key:** `program_content_scope`
- **Status:** `deferred`
- **Created:** `2026-11-29T17:45:49.072740+00:00`
- **Resolved:** `2026-11-29T17:46:37.376511+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Programs: does slice 2 build program conversations (program-scoped sends, history, wake) gated by the program acknowledgement, or only the program record, digest, acknowledgement and status?

## Options

_(none)_

## Final answer

_(none)_

## Rationale

The slice plan names program configure, program status and program acknowledgements, while the state machines gate program content (history, sends, replies, wake) on the program acknowledgement. No slice-2 input names program conversations. Goes to the lead. Provisional: slice 2 builds the program record, digest, acknowledgement, inspect and status; program conversations are deferred.

## Change log

- `2026-11-29T17:45:49.072740+00:00` - opened
- `2026-11-29T17:46:37.376511+00:00` - deferred
