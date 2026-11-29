# Decision Moment `01M8MM0N8JMPP2CSMAK37MXMZY`

- **Mission:** `slice-2-join-governance-01M8MKZH`
- **Origin flow:** `specify`
- **Slot key:** `specify.storage.migrate-vectors`
- **Input key:** `store_migrate_vectors`
- **Status:** `resolved`
- **Created:** `2026-11-29T21:40:11.667024+00:00`
- **Resolved:** `2026-11-29T21:40:13.063908+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

With the migrator in the seam PR, how do slice 2's store-migrate vectors drive a migration?

## Options

_(none)_

## Final answer

Lead ruling 2026-11-29, option b: the seam PR includes a minimal controller migrate; slice 2's vectors drive it black-box on a fixture written by the pinned slice-1 binary. Slice 2 also proves by test, with no restore command, that restoring the pre-migration snapshot file gives back a store that strict-reopens with its pending delivery and open obligation.

## Rationale

_(none)_

## Change log

- `2026-11-29T21:40:11.667024+00:00` - opened
- `2026-11-29T21:40:13.063908+00:00` - resolved (final_answer="Lead ruling 2026-11-29, option b: the seam PR includes a minimal controller migrate; slice 2's vectors drive it black-box on a fixture written by the pinned slice-1 binary. Slice 2 also proves by test, with no restore command, that restoring the pre-migration snapshot file gives back a store that strict-reopens with its pending delivery and open obligation.")
