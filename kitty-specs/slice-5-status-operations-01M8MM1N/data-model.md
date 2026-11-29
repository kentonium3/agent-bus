# Data model: Slice 5 status and operations

The store layout, common record fields, keys and families are in
[docs/design/data-model.md](../../docs/design/data-model.md) and the slice-1 schemas; this file does not
restate them. It maps what slice 5 reads, writes or adds to its owner and package. Slice 5 changes no
stored format.

## Stored records slice 5 touches

| Family | Owner / package | Slice-5 use | Schema | WP |
|---|---|---|---|---|
| `status/counters` | status / `internal/status` | first real rows; key = counter name | `store.status.counters:1` (frozen) | WP11 |
| `status/observations` | status | deleted by `superseded_observation` | `store.status.observations:1` | WP11 |
| `storage/retry_keys` | storage / `internal/storage` | receipts deleted by `replay_receipt` and `settled_reservation` | `store.storage.retry_keys:1` | WP06, WP11 |
| `storage/migrations` | storage (written by the seam) | read and projected (no snapshot path) | `store.storage.migrations:1` | WP06, WP15 |
| `storage/meta` | storage | read: format, generation, hat, origin | `store.storage.meta:1` | WP07, WP14 |
| `identity/credentials`, `identity/registration_keys` | identity / `internal/identity` | restore: all revoked; a new operator credential minted | frozen | WP09 |
| `membership/sessions` | membership / `internal/membership` | restore: every non-terminal session retired; counts, scope, ended list | frozen | WP09 |
| `messaging/deliveries`, `messaging/inbox`, `messaging/obligations` | messaging / `internal/messaging` | pending groups; restore stalls every open obligation's delivery | frozen | WP10 |
| `manager/alerts` | manager | `delivery_stalled` alerts raised by the restore stall, kept for the next lead | frozen | WP13 (composition) |
| every family | its owner | counts; record metadata paged by id | frozen | WP06, WP12 |

## Counter names

`server.starts`; `requests.<status>` for the catalogue statuses `ok`, `refused`, `uncertain`;
`codes.<code>`; `retention.<rule>`; `snapshots.taken`; `beats.<component>.failures`. Non-negative integers,
never reset.

## Retention rules

| Rule | Family deleted | Eligible | Age |
|---|---|---|---|
| `replay_receipt` | `storage/retry_keys` (`observation.report`, observation not stored) | scope hash matches an ended session | 24 h after `committed_at` |
| `settled_reservation` | `storage/retry_keys` (`session.refresh`, `committed`) | `data.session.id` names an ended session | 7 days after `committed_at` |
| `superseded_observation` | `status/observations` and its exact receipt | source session ended | 7 days after `received_at` |

"Ended" means `left` or `retired` (plan.md; a session with no record cannot be enumerated, so it is not ended). Status decides; storage deletes receipts
(`DropReceipt`) inside status's transaction; the counter is written in the same transaction.

## Files (not store records)

| File | Owner / package | Written by | Schema |
|---|---|---|---|
| `<root>/store.lock` | the seam / `internal/storage` (`storage.LockRoot`) | every store opener (lock only) | none |
| `<root>/operator.bearer`, `operator.bearer.next` | install (written by restore) | `controller restore` (new operator secret; never printed) | none |
| `<root>/snapshots/<name>.db`, `<name>.manifest.json` | the seam / `internal/storage/migrate` | `controller.snapshot` (server) or offline `Snapshot` | `local.snapshot-manifest:1` mirrors the seam's `Manifest` |
| (located by) `SnapshotFiles`, `ReadManifest` | `internal/storage/migrate/snapshot_read.go` (WP14, new file) | `controller restore` reads; names `store-f<format>-g<generation>-<sha256[:12]>.db` | as above |
| `<root>/store.db.replaced-<generation>-<utc time>` | install / `internal/install` | `controller restore` (exclusive create) | none |
| `<root>/store.db.candidate`, `store.db.next` | install | `controller restore`, `controller compact` (temporary) | none |
| `<root>/counters.carry.json` | status / `internal/status` | graceful shutdown (durable publication); one batch id, consumed by a `carry.<batch>` counters row | `local.counters-carry:1` (WP02) |
| server stderr log lines | platform logger, called from `internal/api` and `internal/status` | `controller run` | `local.log-line:1` |

## Computed, not stored

| Projection | Package | Source |
|---|---|---|
| `controller.status` result and the status page | `internal/status` | storage stats, counters, beats, retention views, `Deps` reads |
| heartbeats | `internal/status` (memory) | maintenance loop, `Sweeper.Observe` |
| last strict-reopen time | `internal/storage` (memory) | the complete `Open` |
| content digest | `internal/storage` | `controller compact`'s check |
