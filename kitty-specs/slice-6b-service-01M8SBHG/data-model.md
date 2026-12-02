# Data model: slice 6b

The bus store's layout, records and families are in [docs/design/data-model.md](../../docs/design/data-model.md) and the slice-1 schemas. Install's machine files from 6a (pointer, pointer record, release directories, update journal) are in [the 6a data model](../slice-6a-release-update-01M8RGJ9/data-model.md) and the slice-6 schemas. This file does not restate them. Slice 6b adds no store family and changes no store format. It adds one machine record, the unit files the service managers read, and new members and step names in 6a's records (CR-1). The JSON Schemas are WP01's deliverable in `docs/design/slice-6-contracts/schemas/`.

## New machine files

| File | Owner / package | Schema | Written by | Members (summary) | Invariants |
|---|---|---|---|---|---|
| `<install-root>/units/<unit>.json` | install / `internal/service` | `local.service-unit:1` | `controller start` (register or refresh), after the manager accepted the unit | `schema_version`, `unit`, `manager` (`systemd`, `launchd`, `task_scheduler`), `bus_root`, `install_root`, `file`, `content_sha256`, `registered_at` | `unit` equals the name derived from `bus_root`; `content_sha256` is the SHA-256 of the rendered unit; written with the strict durable replace; owner-only directory |
| `<install-root>/units/<unit>.xml` (Windows) | install / `internal/service` | the Task Scheduler task schema (golden: `units/task.xml`) | `controller start`, before `Register-ScheduledTask` | the rendered task | byte-equal to the rendered content |
| systemd unit `<user unit dir>/<unit>.service` | install / `internal/service` | golden `units/systemd.service` | `controller start` | `[Unit]` start limit; `[Service]` `ExecStart`, restart policy, `UMask`; `[Install]` | the user unit directory comes from the user manager's environment |
| launchd agent `~/Library/LaunchAgents/<unit>.plist` | install / `internal/service` | golden `units/launchd.plist` | `controller start` | `Label`, `ProgramArguments`, `RunAtLoad`, `KeepAlive`, `ThrottleInterval`, `Umask`, log paths | home from the account database, not `$HOME` |
| `<install-root>/logs/<unit>.log` (macOS) | the controller's stderr and stdout, via launchd | none | launchd | — | owner-only directory created by install |

The unit name is `<prefix>controller-<sha12>`: `<prefix>` is `agent-bus-` (or the validated test prefix), and `<sha12>` is the first 12 lowercase hex digits of the SHA-256 of the bus root's contract path after symlink resolution. Paths inside records are contract paths (`platform.ToContractPath`).

## Changes to 6a's records (CR-1)

| Record | Change | Reader that must accept it |
|---|---|---|
| `local.update-journal:1` step `name` | adds `controller_stopping`, `controller_stopped`, `controller_starting`, `controller_started`; the two intents carry `unit` | a 6b installer resuming; a 6a installer never reads a 6b journal (the retained installer that wrote it resumes it) |
| `local.update-journal:1` `effects` | adds `controller`: present from `controller_stopping` until `controller_started` | `install status`, `update_incomplete` data |
| `local.update-journal:1` `result` | adds `service_unverified` | `install status` |
| `cli.install.plan.response:1` `plan_members` | optional `controller` `{unit, manager}`; `store.generation` may be null only when `controller` is present | the apply digest (RFC 8785 of the plan) |
| rollback plan (journal `$defs/rollback_plan`) | optional `controller` | the rollback digest |
| `install.apply`, `install.rollback` responses | code `service_unverified`; `data.controller` on results after a stop; `data.restart.units` on `restart_required` | operators and vectors |
| `install.status` response | optional `data.linger` `{enabled, command}` (Linux only) | operators |
| `install.verify` response | optional `data.live` `{format, binary_format, generation, version}` when read from a running controller | operators |

## Bus records 6b reads (no new families, no writes)

| Record | Owner / package | 6b use | WP |
|---|---|---|---|
| `<bus>/endpoint.json` (`listen`, `origin`, `hat`, `trust_root_file`) | install (`controller configure`) | the readiness read's address and trust; a missing file is `root_not_found` | WP05, WP06 |
| `<bus>/store.lock` | storage / `internal/storage` | ownership and stop checks, probed without waiting (`storage.LockRoot`) | WP06, WP07 |
| `health.ready` reply | api | readiness | WP05, WP06 |
| `controller.status` reply (`server`, `store`) | status | live verify and a live plan's store stamp | WP08, WP09 |

## States

- **Unit (as install reports it):** `absent` (no record or the manager does not know it), `inactive`, `activating`, `active`, `failed`. Managers' own words map onto these: systemd `is-active` text; launchd `state = running` is active, a loaded agent that is not running is inactive, an unknown label is absent; Task Scheduler `Running` is active, `Ready`/`Disabled` is inactive, `Queued` is activating.
- **Controller start:** `absent` -> registered -> started -> `ok` once `health.ready` answers; `service_unverified` if the wait ends first or the unit becomes `failed`/`inactive`.
- **Controller stop:** `active` -> stopped and disabled -> `ok` once the store lock is free; `service_unverified` if the wait ends first.
- **Update with our controller:** `approved` -> `staged` -> `controller_stopping` -> `controller_stopped` -> (6a's switch, migrate, check, or rollback steps) -> `controller_starting` -> `controller_started` -> closed. `effects` holds `controller` between the stopping and started records.

## Amendments (2026-12-01, post-plan R1 and lead rulings of 18:01Z and 18:05Z)

- **Paths (F2 refined):** `unit.file`, the task XML copy and the log path are `native_abs_path` (kentonium3/agent-bus#87). `bus_root` and `install_root` stay `abs_path`.
- **Journal (R1-6):** no new members. The step-level `unit` is withdrawn, and the unit is named by the plan's `controller` member. The changes are only these:
  - new step names: `controller_stopping`, `controller_stopped`, `finalizing`, `controller_starting`, `controller_started`;
  - the effect `controller`;
  - the result `service_unverified`.
- **Step meanings (R1-2, R1-4):**
  - `controller_stopping` is recorded before disable-then-stop. Its `outcome` records the prior state (`active`).
  - `controller_stopped` is recorded after the manager reports the unit quiescent and the store lock was taken.
  - `finalizing` records the terminal code (in `code`) before the controller is started. Resume reads it and finishes with that code.
- **Plan (R1-1):** `store.generation` is no longer nullable. With `controller` present it is a floor from the authenticated `controller status`. The full locked stamp is recorded in 6a's `migrating` intent as before.
- **Stop request (R1-8):** `<bus>/controller.stop` is written by install (Windows), owner-only and empty. The controller honours it and removes it. A stale request is removed at start-up. The file is not a store record.
- **Unit record (R1-5):** `exec` (the registered executable, `native_abs_path`) is added. Ownership needs the manager's registered executable to equal it and this install root's `current` binary.

## Amendments (2026-12-01, post-plan R2 and the lead's ruling of 18:10Z)

- **Paths (Q1):** `unit.file`, `exec`, the task XML copy and the log path use the existing contract encoding. They are marked "native_abs_path after kentonium3/agent-bus#87" and switch at integration, with a freeze note.
- **Run record (R2-4, R2-5):** new file `<bus>/controller.run` (`local.controller-run:1`).
  - Members: `{schema_version, run_id (random, 128-bit hex), pid, started_at}`.
  - The controller writes it owner-only, through the verified bus-root handle, after its listener is bound and the store is open. It removes the file after a successful carry write on a clean exit.
  - A stale file is replaced at start-up.
- **Stop request (R2-4):** `<bus>/controller.stop` holds `{run_id}`.
  - Install writes it through the verified bus-root handle, as a regular file, with the strict replace. Links and reparse points are refused.
  - The controller acts on it only when `run_id` is its own, and deletes any other request it finds.
  - A stop is reported `graceful` only when the run record for that run is gone, the lock is free and the process ended. A run record that remains means the carry write failed: `data.stop: "unclean"`.
- **Journal (R2-3):**
  - `finalizing` keeps the terminal code in `code` and its reason (for example `store_written` or `snapshot_unusable`) in `outcome`.
  - `controller_started` keeps the restart outcome in `code` (`ok` or `service_unverified`).
  - The `result` enum is completed from every close call site. It gains at least `busy`, `approval_stale`, `previous_release_incomplete` and `service_unverified`.
- **Unit states (R2-2):** systemd `auto-restart` and Windows `Queued` map to `activating`. Ownership and quiescence treat `activating` like `active`.
- **Allocation marker (R2-6):** `<root>/.agent-bus-test-allocation`, written by the harness in each of its roots. It is owner-only and holds the run's prefix. The product's test-prefix guard requires the marker, with that prefix, in both roots.

## Amendments (2026-12-01, post-plan R3 (final))

- **Unit states (R3-1):** launchd maps a loaded job with no running pid whose last exit was unsuccessful (a throttled retry is pending) to `activating`. An unclear `print` state maps to `unknown`. Before any update effect, `unknown` is a refusal: `service_unverified` with `action: "stop"` and nothing changed.
- **Journal (R3-2):** `controller_starting` records the readiness baseline in its existing `outcome` field: `prior_run:<run_id>`, or `prior_run:none`. A replay reads it back instead of re-observing. No new member is added, as R1-6 requires.
