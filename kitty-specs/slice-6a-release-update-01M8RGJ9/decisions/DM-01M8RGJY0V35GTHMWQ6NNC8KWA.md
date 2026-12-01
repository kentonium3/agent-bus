# Decision Moment `01M8RGJY0V35GTHMWQ6NNC8KWA`

- **Mission:** `slice-6a-release-update-01M8RGJ9`
- **Origin flow:** `specify`
- **Slot key:** `specify.rollback.model`
- **Input key:** `rollback_model`
- **Status:** `resolved`
- **Created:** `2026-12-01T09:57:13.883384+00:00`
- **Resolved:** `2026-12-01T09:57:15.275582+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How does rollback behave with and without a store migration?

## Options

_(none)_

## Final answer

Lead ruling D1 (binding): (a) no store-format change: a pointer flip back, no restore, no revocation; (b) the update migrated the store: restore the pre-migration snapshot only while the store generation equals generation_after, otherwise refuse with rollback_unverified and the next step forward fix; no carry-back of newer data; CR-S5-7's lighter restore epoch is out of scope.

## Rationale

_(none)_

## Change log

- `2026-12-01T09:57:13.883384+00:00` - opened
- `2026-12-01T09:57:15.275582+00:00` - resolved (final_answer="Lead ruling D1 (binding): (a) no store-format change: a pointer flip back, no restore, no revocation; (b) the update migrated the store: restore the pre-migration snapshot only while the store generation equals generation_after, otherwise refuse with rollback_unverified and the next step forward fix; no carry-back of newer data; CR-S5-7's lighter restore epoch is out of scope.")
