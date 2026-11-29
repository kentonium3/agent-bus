# Decision Moment `01M8MGGXS2J04H6D1E8Y9DJJR6`

- **Mission:** `slice-2-join-governance-01M8MGD3`
- **Origin flow:** `specify`
- **Slot key:** `specify.storage.migration-ownership`
- **Input key:** `migration_ownership`
- **Status:** `resolved`
- **Created:** `2026-11-29T20:39:10.370311+00:00`
- **Resolved:** `2026-11-29T20:39:11.739394+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Who owns the migration framework, controller migrate and the format steps?

## Options

_(none)_

## Final answer

Lead ruling 2026-11-29: one migration framework, internal/storage/migrate, built by the orchestrator and landed first as a separate seam PR into main. It holds the store-format record and read, the Step interface (format N to N+1 in one store transaction), the offline migrator entry point, the pre-migration snapshot, the storage/migrations journal row written inside the step transaction, and a minimal offline controller migrate that runs all pending steps and refuses while the server runs. Slice 2 owns its format-2 Step. Slice 5 owns extending controller migrate and its journal read, the format-3 step, controller snapshot and restore, and retention.

## Rationale

_(none)_

## Change log

- `2026-11-29T20:39:10.370311+00:00` - opened
- `2026-11-29T20:39:11.739394+00:00` - resolved (final_answer="Lead ruling 2026-11-29: one migration framework, internal/storage/migrate, built by the orchestrator and landed first as a separate seam PR into main. It holds the store-format record and read, the Step interface (format N to N+1 in one store transaction), the offline migrator entry point, the pre-migration snapshot, the storage/migrations journal row written inside the step transaction, and a minimal offline controller migrate that runs all pending steps and refuses while the server runs. Slice 2 owns its format-2 Step. Slice 5 owns extending controller migrate and its journal read, the format-3 step, controller snapshot and restore, and retention.")
