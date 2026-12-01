# Data model: slice 6a

The bus store's layout, records and families are in [docs/design/data-model.md](../../docs/design/data-model.md) and the slice-1 schemas; this file does not restate them. Slice 6a adds no store family and changes no store format. It adds install's machine files and maps what it reads or writes to an owner and package. The JSON Schemas are WP01's deliverable in `docs/design/slice-6-contracts/schemas/local/`.

## Machine files (owner: install, `internal/install`)

| File | Schema | Written by | Members (summary) | Invariants |
|---|---|---|---|---|
| `releases/<id>/release.json` | `local.release-manifest:1` | the release author; copied byte for byte at staging | `schema_version`, `version`, `store_format`, optional `commit`, `artefacts[{os, arch, file, sha256, size}]` | sha256 of the bytes equals the operator's pin; one artefact per (os, arch); `<id>` = `<version>-<sha256[:12]>` |
| `releases/<id>/agent-bus[.exe]` | none (binary) | staging | — | sha256 and size equal the manifest's artefact; never modified after publication |
| `current` | none (symlink; junction on Windows) | `platform.SwapPointer` | target `releases/<id>` | resolves to a published release directory |
| `install-pointer.json` | `local.install-pointer:1` | apply and rollback, after the switch | `schema_version`, `current{release_id, version, store_format, manifest_sha256, root, migration}`, `previous{...}` or null, `operation_id`, `updated_at` | `current.release_id` equals the pointer's target; `migration` is `{from_version, to_version, snapshot, snapshot_sha256, generation_after}` or null |
| `journal/<operation>.json` | `local.update-journal:1` | apply and rollback, after each step's check | `schema_version`, `operation_id`, `operation` (`install.apply` or `install.rollback`), `state` (`open`, `closed`), `result` (code or null), `command`, `approval{digest, approved_at, approver}`, `plan`, `steps[{name, at, outcome, code}]`, `effects` | at most one `open`; steps only appended; `command` is the resume command `install status` returns |
| `install.lock` | none | platform lock | — | one install operation at a time |

`operation_id` uses the contract package's id generator. Paths inside records are contract paths (`platform.ToContractPath`).

## Journal step names

`approved`, `staged`, `switched`, `migrated`, `checked`, then for a rollback `rollback_store_restored` (case b only), `rollback_switched`, `rollback_verified`. `effects` is derived: `pointer` once `switched`, `store` once `migrated`.

## Bus store records 6a reads or writes (no new families)

| Record | Owner / package | 6a use | WP |
|---|---|---|---|
| `storage/meta` (`format_version`, `generation`) | storage / `internal/storage` | read through the format-agnostic `migrate.ReadStamp` for the rollback (b) gate | WP04, WP07 |
| the whole store file | storage | migrated by the new release's own `controller migrate`; put back from the pre-migration snapshot in rollback (b) through install's slice-5 restore publication | WP07 |
| `snapshots/<name>.db`, `<name>.manifest.json` | storage / `internal/storage/migrate` | written by the migration; read and verified by rollback (b) (`ReadManifest`, `SnapshotFiles`) | WP07 |
| `<root>/store.db.replaced-<generation>-<time>` | install | rollback (b) keeps the replaced store, as restore does | WP07 |
| `<root>/counters.carry.json` | status / `internal/status` | an older reader drops unknown names and logs a count (kentonium3/agent-bus#38 item 1) | WP04 |
| messaging deliveries and obligations | messaging | read by the XV-27 rehearsals only (pending, open) | WP09 |

## States

- **Operation:** `open` -> `closed`. Closed results: `ok`, `restart_required`, `unchanged` (no journal), `staging_failed`, `staging_io_failed`, `post_switch_check_failed`, `rollback_unverified` (left `open` when a re-run can finish it). `update_incomplete` is returned while an operation is open; it is not a closed state.
- **Rollback case:** chosen from `current.migration`: null -> (a); present -> (b).
- **Rollback (b) gate:** store `generation == migration.generation_after`; else `rollback_unverified` with `data.reason: "store_written"`.

## Amendments (2026-12-01, post-plan R1)

Source: post-plan review R1 (R1-1, R1-4 to R1-8) and the lead's rulings. These govern where they differ from the text above.

- **Store stamp** (`migrate.ReadStamp`, WP04): `{format, generation, id, hat, bus_origin}` from `storage/meta`, read through the open-shape probe. It works at any format.
- **Pointer record `current.migration`** is now `{pre_stamp, target_format, snapshot_prefix}`.
  - `pre_stamp` is the store stamp before the update.
  - `snapshot_prefix` is `store-f<pre_format>-g<pre_generation>-`.
  - `generation_after` and the snapshot are derived at rollback time, from the observed stamp and the snapshot manifests.
  - `migration` is null only when the observed store still equals `pre_stamp` (case a).
- **Journal intents:** the step names gain intent records written before each effect: `switching`, `migrating`, `rolling_back` (with its direction and case), `restoring_store`. Completion is checked against observed state (the pointer target; the store stamp; the store digest), not inferred from the journal. `effects` is computed from observed state.
- **Journal `resume`:** `{executable, executable_sha256, argv}`. The executable is the installer's resolved path, outside `current`.
- **Approval digest inputs:** install root (contract path), store identity, observed format, target format, effect-bearing steps, release, and `from`.
- **Rollback side file:** `<root>/counters.carry.json.rolled-back-<operation>`, the carry file moved aside on every rollback.
- **Operation close:** a `store_written` refusal closes the operation (result `rollback_unverified`). A failed first install closes after removing `current`.

## Amendments (2026-12-01, post-plan R2)

These amendments govern where they differ from the text above.

- **Migration evidence** (R2-1, R2-7): `current.migration` is `{pre_stamp, target_format, intent_generation, snapshot, snapshot_sha256, generation_after}`. The last three come from the committed migration rows, reconciled under the store lock. `snapshot_prefix` and the derivation formula are withdrawn.
- **Store evidence seam** (R2-15): `storage.LockRoot` returns `LockedRoot`, whose `Evidence()` gives `{format, generation, hat, bus_origin, rows[]}`, read without retaking the lock.
- **Digest object** (R2-5): `{operation, install_root, scope{kind, bus_root}, store{format, generation, hat, bus_origin} or null, release{...}, from, target_format, steps}`. `meta.id` is not used.
- **Retained installer** (R2-6): `<install-root>/installer/<sha256[:12]>/agent-bus[.exe]`, never deleted. `journal.resume` is `{executable, argv, command}`.
- **Windows first-install temp pointer** (R2-3): `current.new-<operation>`, removed by recovery.
- **Carry quarantine** (R2-8): `counters.carry.json.rolled-back-<operation>[.<n>]`, written only by a scoped rollback that changes something.
- **First-install compensation** (R2-4): it closes only with `current` and `install-pointer.json` verified absent.
- **Delegation metadata** (lead ruling 10:22Z): `docs/design/slice-1-contracts/coverage-delegation.json`, a list of `{code, owner}`.

## Amendments (2026-12-01, post-plan R3 and lead ruling 10:29Z)

These amendments govern where they differ from the text above.

- **Correction (R3 note):** `snapshot_sha256` is read from the manifest that the qualifying migration row names. The row itself carries only the snapshot path.
- **Migration evidence (R3-1):** `current.migration` gains `evidence: "chain" | "ambiguous"`. It is `chain` only when the rows since the intent are exactly one chain from one invocation: the same snapshot path, linked generations, and starting at the pre-update format. Rollback (b) requires `chain`.
- **Retained installer (R3-2):** always copied before the first effect.
- **Evidence seam (R3-6):** `storage.LockRootForEvidence(root) (*LockedRoot, error)`. `storage.LockRoot` is unchanged. `Evidence()` closes its read handle before returning.
