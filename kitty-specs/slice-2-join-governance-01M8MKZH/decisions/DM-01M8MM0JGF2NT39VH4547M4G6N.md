# Decision Moment `01M8MM0JGF2NT39VH4547M4G6N`

- **Mission:** `slice-2-join-governance-01M8MKZH`
- **Origin flow:** `specify`
- **Slot key:** `specify.storage.migration-ownership`
- **Input key:** `migration_ownership`
- **Status:** `resolved`
- **Created:** `2026-11-29T21:40:08.848022+00:00`
- **Resolved:** `2026-11-29T21:40:10.217199+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Who owns the migration framework, controller migrate and the format steps?

## Options

_(none)_

## Final answer

Lead ruling 2026-11-29: one migration framework, internal/storage/migrate, built by the orchestrator and landed first as a separate seam PR into main. It holds the store-format record and read, the Step interface (format N to N+1 in one store transaction), the offline migrator entry point, the pre-migration snapshot, the storage/migrations journal row written inside the step transaction, and a minimal offline controller migrate that runs all pending steps and refuses while the server runs. Slice 2 owns its format-2 Step. Slice 5 owns extending controller migrate and its journal read, the format-3 step, controller snapshot and restore, and retention. (Seam merged into main as 8df45d9f on 2026-11-29; this mission is based on it.)

## Rationale

_(none)_

## Change log

- `2026-11-29T21:40:08.848022+00:00` - opened
- `2026-11-29T21:40:10.217199+00:00` - resolved (final_answer="Lead ruling 2026-11-29: one migration framework, internal/storage/migrate, built by the orchestrator and landed first as a separate seam PR into main. It holds the store-format record and read, the Step interface (format N to N+1 in one store transaction), the offline migrator entry point, the pre-migration snapshot, the storage/migrations journal row written inside the step transaction, and a minimal offline controller migrate that runs all pending steps and refuses while the server runs. Slice 2 owns its format-2 Step. Slice 5 owns extending controller migrate and its journal read, the format-3 step, controller snapshot and restore, and retention. (Seam merged into main as 8df45d9f on 2026-11-29; this mission is based on it.)")
