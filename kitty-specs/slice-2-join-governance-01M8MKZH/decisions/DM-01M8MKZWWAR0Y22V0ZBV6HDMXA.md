# Decision Moment `01M8MKZWWAR0Y22V0ZBV6HDMXA`

- **Mission:** `slice-2-join-governance-01M8MKZH`
- **Origin flow:** `specify`
- **Slot key:** `specify.storage.format-change`
- **Input key:** `store_format_change`
- **Status:** `resolved`
- **Created:** `2026-11-29T21:39:46.698970+00:00`
- **Resolved:** `2026-11-29T21:39:48.055082+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Does slice 2 change a persisted format, and so need a store format step and ARCH-12's pre-migration evidence?

## Options

_(none)_

## Final answer

Yes. Slice 2 adds join-intent states offered, choosing_workspace and cancelled, program-scoped and stale acknowledgements, and new families governance/programs, governance/exceptions and identity/lockouts, so it raises the store format from 1 to 2. Under the lead ruling of 2026-11-29 the migration framework (format record, Step interface, offline migrator entry, pre-migration snapshot, storage/migrations journal and a minimal offline controller migrate) lands first as a separate seam PR into main; slice 2 builds only its format-2 Step on that seam. Acceptance per the slice plan Sequence: a slice-1 store with a pending delivery and an open obligation upgrades with both intact, and restoring the pre-migration snapshot gives back a store that strict-reopens with both.

## Rationale

_(none)_

## Change log

- `2026-11-29T21:39:46.698970+00:00` - opened
- `2026-11-29T21:39:48.055082+00:00` - resolved (final_answer="Yes. Slice 2 adds join-intent states offered, choosing_workspace and cancelled, program-scoped and stale acknowledgements, and new families governance/programs, governance/exceptions and identity/lockouts, so it raises the store format from 1 to 2. Under the lead ruling of 2026-11-29 the migration framework (format record, Step interface, offline migrator entry, pre-migration snapshot, storage/migrations journal and a minimal offline controller migrate) lands first as a separate seam PR into main; slice 2 builds only its format-2 Step on that seam. Acceptance per the slice plan Sequence: a slice-1 store with a pending delivery and an open obligation upgrades with both intact, and restoring the pre-migration snapshot gives back a store that strict-reopens with both.")
