# Decision Moment `01M8M6K853XFFX6E94FT99CS5M`

- **Mission:** `slice-2-join-governance-01M8M6G0`
- **Origin flow:** `specify`
- **Slot key:** `specify.storage.format-change`
- **Input key:** `store_format_change`
- **Status:** `resolved`
- **Created:** `2026-11-29T17:45:40.771515+00:00`
- **Resolved:** `2026-11-29T17:46:18.026839+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Does slice 2 change a persisted format, and so carry ARCH-12's minimal offline migrator and pre-migration snapshot?

## Options

_(none)_

## Final answer

Yes. Slice 2 adds join-intent states offered and choosing_workspace, program-scoped acknowledgements, stale acknowledgement state and new families (governance/programs, governance/exceptions, identity/lockouts), so it raises the store format version from 1 to 2 and ships ARCH-12's minimal offline migrator (controller migrate, server stopped) and the automatic pre-migration snapshot. Acceptance per the slice plan Sequence: a version-1 store with a pending delivery and an open obligation upgrades with both intact; a refused upgrade leaves the snapshot restorable. Source: phase-5 brief and slice plan Sequence (binding WP17 ARCH-12).

## Rationale

_(none)_

## Change log

- `2026-11-29T17:45:40.771515+00:00` - opened
- `2026-11-29T17:46:18.026839+00:00` - resolved (final_answer="Yes. Slice 2 adds join-intent states offered and choosing_workspace, program-scoped acknowledgements, stale acknowledgement state and new families (governance/programs, governance/exceptions, identity/lockouts), so it raises the store format version from 1 to 2 and ships ARCH-12's minimal offline migrator (controller migrate, server stopped) and the automatic pre-migration snapshot. Acceptance per the slice plan Sequence: a version-1 store with a pending delivery and an open obligation upgrades with both intact; a refused upgrade leaves the snapshot restorable. Source: phase-5 brief and slice plan Sequence (binding WP17 ARCH-12).")
