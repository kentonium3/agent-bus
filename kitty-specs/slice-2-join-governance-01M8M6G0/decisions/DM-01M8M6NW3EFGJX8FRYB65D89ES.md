# Decision Moment `01M8M6NW3EFGJX8FRYB65D89ES`

- **Mission:** `slice-2-join-governance-01M8M6G0`
- **Origin flow:** `specify`
- **Slot key:** `specify.storage.migration-ownership`
- **Input key:** `migration_ownership`
- **Status:** `resolved`
- **Created:** `2026-11-29T17:47:06.734031+00:00`
- **Resolved:** `2026-11-29T17:47:08.127072+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

The slice plan gives controller migrate and store format 2 to slice 5, but the binding ARCH-12 sequence rule gives the minimal migrator to whichever slice first changes a persisted format. Which slice ships format 2?

## Options

_(none)_

## Final answer

Slice 2, under the binding ARCH-12 rule (slice plan Sequence) and the phase-5 brief: format 2 and the minimal offline migrator (1 to 2, server stopped, automatic pre-migration snapshot, migration journal row) ship here, and st-newer-format moves to format 3 (superseded). Slice 5 keeps controller snapshot and restore as operator commands, retention, and the rollback rehearsal, and builds on this migrator. The lead is told so worker B's slice-5 plan uses format 3 for its own change.

## Rationale

_(none)_

## Change log

- `2026-11-29T17:47:06.734031+00:00` - opened
- `2026-11-29T17:47:08.127072+00:00` - resolved (final_answer="Slice 2, under the binding ARCH-12 rule (slice plan Sequence) and the phase-5 brief: format 2 and the minimal offline migrator (1 to 2, server stopped, automatic pre-migration snapshot, migration journal row) ship here, and st-newer-format moves to format 3 (superseded). Slice 5 keeps controller snapshot and restore as operator commands, retention, and the rollback rehearsal, and builds on this migrator. The lead is told so worker B's slice-5 plan uses format 3 for its own change.")
