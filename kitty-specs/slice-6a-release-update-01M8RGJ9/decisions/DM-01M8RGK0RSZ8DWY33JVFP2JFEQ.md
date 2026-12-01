# Decision Moment `01M8RGK0RSZ8DWY33JVFP2JFEQ`

- **Mission:** `slice-6a-release-update-01M8RGJ9`
- **Origin flow:** `specify`
- **Slot key:** `specify.approval.model`
- **Input key:** `approval_model`
- **Status:** `resolved`
- **Created:** `2026-12-01T09:57:16.697123+00:00`
- **Resolved:** `2026-12-01T09:57:18.136666+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How are plans approved, and what makes an approval stale?

## Options

_(none)_

## Final answer

Lead ruling D7 (binding, D6-L-15): the operator approves a digest of the chosen release and scope, recorded in the journal; a changed plan gives approval_stale; without --yes the result is approval_required with numbered release and scope choices, each with its approver and exact command; install status returns the original resume command for an interrupted operation, never install repair.

## Rationale

_(none)_

## Change log

- `2026-12-01T09:57:16.697123+00:00` - opened
- `2026-12-01T09:57:18.136666+00:00` - resolved (final_answer="Lead ruling D7 (binding, D6-L-15): the operator approves a digest of the chosen release and scope, recorded in the journal; a changed plan gives approval_stale; without --yes the result is approval_required with numbered release and scope choices, each with its approver and exact command; install status returns the original resume command for an interrupted operation, never install repair.")
