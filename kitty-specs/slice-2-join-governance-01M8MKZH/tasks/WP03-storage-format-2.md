---
work_package_id: WP03
title: Storage format-2 step on the merged seam
dependencies:
- WP01
requirement_refs:
- FR-021
- FR-021a
- FR-013a
- NFR-006
- C-002
- SC-004
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 1cc2148730be305cdc90ceb673b31d0579a6a7e2
created_at: '2026-11-30T00:35:27.911806+00:00'
subtasks:
- T015
- T016
- T017
- T018
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/migrate/step2.go
- internal/storage/migrate/step2_test.go
execution_mode: code_change
owned_files:
- internal/storage/format.go
- internal/storage/reopen_test.go
- internal/storage/migrate/step2.go
- internal/storage/migrate/step2_test.go
- internal/storage/migration_test.go
- internal/storage/migrate/migrate_test.go
- internal/api/migrate_test.go
- internal/api/run_test.go
- internal/e2e/path_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Storage format-2 step on the merged seam

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add the store format-2 Step to the merged migration seam (a per-format file with `init()` registration), raise `storage.CurrentFormat` to 2, and prove the upgrade: a format-1 store with a pending delivery and an open obligation migrates in one store transaction, both are found by id after strict reopen, the pre-migration snapshot restores to a format-1 store that strict-reopens with both, v1 and v2 policy rows read back unchanged (R1-6), and 10,000 records migrate in under 30 s (NFR-006).

## Context

Slice 2 widens closed enums in place (join-intent states, acknowledgement scope) and gives the stored policy a v2 representation. Every existing family keeps record `schema_version` 1, so store format 2 is the fence that stops an older binary from opening a store it cannot validate (plan.md "Engineering Alignment" 3; D10). The seam (merged on the base, `main` 8df45d9f) already owns the journal row, the meta stamp, the pre-step snapshot, the strict reopen and `controller migrate`. This WP supplies the one Step and the evidence. Nothing else in the seam moves (C-002).

Binding design decisions and criteria (from plan.md):

- **D10**: store format 2; product side is `internal/storage/format.go` `CurrentFormat`. The seam's journal and `controller migrate` are unchanged. The schema side (`schemas/store/storage-meta.schema.json` const 1 to 2) is WP01's, not yours.
- **D3 / R1-19**: `internal/storage/reopen_test.go` (the `st-newer-format` case at about line 219) moves to format 3, because 2 is now current. A format-2 control (one unknown member, otherwise valid) is refused at strict reopen. A future-format store is refused by server start and by `controller migrate` with source, journal and prior backup unchanged. The runner-side vectors (`st-newer-format-3`, the control vector, `internal/contracttest/run/registry_test.go`) belong to WP01 and WP11, not here; your Go tests are the in-package counterpart.
- **D13 / C-002**: the seam's `controller.migrate` contract and its two vectors (`cl-migrate-busy`, `cl-migrate-current`) are not changed. Slice 2's own migrate vectors are WP10/WP11's.
- **WP03 criterion 1**: the format-2 Step is registered per format, runs in one transaction with the meta stamp and journal row (seam API; the seam writes both, the Step writes neither).
- **WP03 criterion 2 / FR-021a**: the snapshot restore strict-reopen proof. There is no restore command; the test copies the snapshot file over `store.db`.
- **WP03 criterion 3 / R1-6 / FR-013a**: after the step and a strict reopen, a v2 policy row's exceptions and digest and a v1 policy row's slice-1 digest read back unchanged. v1 policy rows are kept byte for byte by the step. A v2 representation is: the stored policy's embedded export is the v1 export or the v2 export (with `exceptions` and program directives), and the record's `digest` is the scoped digest of the canonical form (alignment 3). The widened `governance/policies` shape is WP05's work in `internal/governance/shapes.go`; your test must not depend on WP05 (see Reviewer Guidance and Risks).
- **WP03 criterion 4 / NFR-006**: 10,000 records in under 30 s on a Linux runner.
- **R1-3 / N2-5**: the black-box vector on the pinned slice-1 binary's fixture (written by the 860db905 build, loaded by WP11's `load_store_fixture`) is WP10/WP11's. Your fixture is built in the test, mirroring the WP01 fixture shape: one pending delivery, one open obligation.
- **Out of scope, mention only**: an unmapped join intent cannot mint after the upgrade is WP06's (R1-10). SC-004 as a whole is closed by WP10's integration vector.

Dependency: WP01 (store schemas at format 2 and the fixture). Your Go tests need only the seam on the base and WP01's merged state; they do not read WP01's fixture file directly (build the store in the test).

## Owned files

- `internal/storage/format.go` (edit: `CurrentFormat` 1 to 2, line 11)
- `internal/storage/reopen_test.go` (edit)
- `internal/storage/migrate/step2.go` (new)
- `internal/storage/migrate/step2_test.go` (new)
- `internal/storage/migration_test.go`, `internal/storage/migrate/migrate_test.go`, `internal/api/migrate_test.go`, `internal/api/run_test.go`, `internal/e2e/path_test.go` (format-bound tests; edit only to follow `CurrentFormat` 2, see Risk 1)

**Sanctioned out-of-map edits: none.** Risk 1 was resolved at planning by giving this WP the five format-bound test files above. Touch nothing else; STOP and ask the orchestrator if another file turns red.

## Branch Strategy

- Planning base: `feat/slice-2-join-governance`. Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; work in the worktree the implement command gives you.
- Never move the mission branch by hand. Never rebase a lane; on "rebase before review", merge the mission branch into the lane (spec-kitty#7927).

Start with: `spec-kitty agent action implement WP03 --agent codex --mission slice-2-join-governance-01M8MKZH`

### Subtask T015: The format-2 Step, CurrentFormat 2

**Purpose**: One Step from format 1 to 2 that carries every slice-1 record across in the seam's single store transaction, and the constant that makes 2 current.

**Steps**:

1. Read, in order: `internal/storage/migrate/step.go` (`Step{From, To, Name, Apply func(*storage.Tx) error}`, `Register`, `registry.validate`), `migrate.go` (`migrate` loops `r.steps[format-1:target-1]` and calls `store.Apply`), `internal/storage/migration.go` (`MigrationStore.Apply` at about line 221, `Tx.MigrationBucket`, `Tx.CreateMigrationFamily`), `families.go` (`Families()`), `snapshot.go`. Confirm what `Apply` does around your callback: it checks `meta.FormatVersion == from`, refuses an occupied journal sequence, runs your callback with `tx.migration = true`, then writes the journal row (`storage/migrations`, key `[]any{uint64(from)}`) and the meta stamp (`FormatVersion = to`) in the same transaction, and validates every family on the final step. Your Step writes neither the journal nor the meta.
2. Create `internal/storage/migrate/step2.go`, `package migrate`, with an `init()` that calls `Register(Step{From: 1, To: 2, Name: "...", Apply: applyFormat2})`. Choose a stable, descriptive `Name` (it appears in `StepError` data and the journal-facing result); confirm at WP start that no existing test pins a name. `Register` returns an error: do not drop it silently. Registry poisoning is already recorded by `Register`, and `Validate()` reports it at startup, but a `panic` in `init` on a non-nil error is the clearer failure for a build-time-fixed registration.
3. Implement `applyFormat2(tx *storage.Tx) error`. The model is the one the seam's own tests use (`TestFailureResumesAndSnapshotRestores`, `TestMigrationCreatesMissingFamily` in `migrate_test.go`): borrow each owner's bucket with `tx.MigrationBucket(owner)` (it refuses `storage` and any unknown owner) and read raw rows with `Bucket.Scan(family, nil, fn)` or `Get`. Slice 2 changes no record layout: families keep `schema_version` 1 and only widen closed enums and the policy export form. The Step therefore must (a) leave every v1 row byte for byte as stored, (b) create any family or index slice 2 adds (plan.md "Contract changes" and WP07's `records.go` define them; **confirm at WP start** whether any new product family exists at format 2 and, if so, create it with `tx.CreateMigrationFamily(owner, family)` before use; if none exists, the Step creates nothing), and (c) fail the transaction, rolling everything back, if any stored row cannot be carried (decode failure against the widened shape).
4. "Carries every slice-1 record to format 2": decide with the orchestrator-visible rule that the Step walks every registered product family (`Families()` gives `identity`, `governance`, `membership`, `messaging`, `roster`, `manager`, `status` registrations; owner is the part of `Family.Name` before `/`), reads each row raw, and re-puts it only if the widened shape would store it differently. For the slice-1 content that is none, so the walk is a validation pass, not a rewrite. Do not use `PutRecord` to rewrite an unchanged row: it re-stamps record metadata (check `records.go:81`), which would change bytes and the v1 policy digest check in T017. If you find a family where a row must change, STOP and report which, with the row, before changing it.
5. Honour the seam's contract that the callback runs only inside the transaction and must not open or close the store, call the clock for durable data, or touch the journal. Use no goroutines and no I/O outside the transaction. Keep it small: the plan budgets about 60 non-test lines for the whole WP in storage.
6. Edit `internal/storage/format.go` line 11: `const CurrentFormat = 2`. This single change flips `storage.Create` (it stamps `CurrentFormat`), `Open`'s strict validation, `migrate.Validate()` (chain must be contiguous from 1 to `CurrentFormat`, so the chain is exactly the one Step), `migrate.MigrateContext`'s target, and `internal/api/migrate.go`'s `controller migrate` target.
7. Run `go test ./internal/storage/migrate/ -run Registry` early: `Validate()` must now pass with your registered Step. See Risk 1 for what else turns red.

**Files**: `internal/storage/migrate/step2.go` (new, about 40-60 lines), `internal/storage/format.go`.

**Validation**: `migrate.Validate()` returns nil on the production registry; `storage.Create` stamps 2; a format-1 store is migrated to 2 by `migrate.Migrate(root, storage.CurrentFormat, dest)` with one journal row (`from_version` 1, `to_version` 2, `result` "applied", `generation_after` = `generation_before` + 1).

### Subtask T016: reopen_test.go: format 3 and the format-2 control

**Purpose**: Keep `internal/storage`'s reopen refusals true now that 2 is current (R1-19, D3).

**Steps**:

1. In `internal/storage/reopen_test.go`, `TestOpenRefusals` (table at about lines 210-275): the case `{"st-newer-format", "storage", "meta", "meta", {"format_version":2}, CodeMigrationRequired, {from_version: 2}}` (about line 219) becomes format 3: value `{"format_version":3}`, data `{"from_version": 3}`. Keep the case's label unless the orchestrator says otherwise (the runner vector is renamed `st-newer-format-3` in WP01; confirm at WP start whether the Go case label should follow).
2. `bad current meta` (value `{"format_version":1}`, want `record_corrupt` on `storage/meta`) was the "current format but invalid meta" case. With 2 current it now yields `migration_required` (format 1 is a valid older format). Change its value to `{"format_version":2}` so it still means "current format, meta missing its required members" (`hat`, `bus_origin`, record metadata) and still returns `record_corrupt`. Confirm the refusal in the run.
3. `TestCreateCloseReopen` (about line 49) asserts `meta.FormatVersion != 1`: change it to 2 (use `CurrentFormat`, not a literal, if the surrounding style allows).
4. Add the format-2 control (R1-19): a case beside `st-corrupt` (about line 220) that stores a valid `governance/projects` record plus exactly one unknown member (use the same valid body as `st-corrupt` with `example_extra` as the only defect) and no other defect (`st-corrupt` itself also has invalid timestamps, which is why the control is needed). Expect `record_corrupt` with `{"bucket":"governance","family":"projects"}` at strict reopen. Build the body so every other field is valid: `schema_version`, `id`, `revision`, `generation`, valid `created_at`/`updated_at` (millisecond UTC form), `last_change`, `enabled`.
5. A future-format store is refused by server start and by `controller migrate` with source, journal and prior backup unchanged. In package `storage` you can only test the storage half (`Open` refuses `{"format_version":3}` with `migration_required` and does not modify `store.db`: compare bytes before and after). The server-start and `controller migrate` halves live in `internal/api` and the vector layer. **Do not edit `internal/api/*`**; instead add the storage-level unchanged-bytes assertion here and, in T017, assert that `migrate.Migrate` on a format-3 store returns `migration_required` and leaves `store.db`, the journal rows and the snapshot directory unchanged. Report to the orchestrator that the black-box server-start half is WP10/WP11's.

**Files**: `internal/storage/reopen_test.go`.

**Validation**: `go test ./internal/storage/ -run 'TestOpenRefusals|TestCreateCloseReopen'` passes; the control case fails if the unknown member is removed (prove once by temporarily deleting it, then restore).

### Subtask T017: step2_test.go: upgrade, restore, R1-6

**Purpose**: The upgrade evidence (FR-021, FR-021a, FR-013a).

**Steps**:

1. Create `internal/storage/migrate/step2_test.go`, `package migrate`. Reuse the in-package helpers in `migrate_test.go`: `fixture`, `must`, `journal`, `assertFormat`, `manifestFor`, `copySnapshot`, `seedPending` (messaging message, a pending delivery `deliveryID`, an open obligation `requestID`/`assignee`, `message_ids` and `inbox` indexes). They are unexported test helpers in a sibling file of the same package, so your file may call them. **Confirm at WP start** they still exist with these signatures; do not edit `migrate_test.go`.
2. Build a format-1 store in the test. `storage.Create` stamps `CurrentFormat` (now 2), so after `fixture(t, seedPending)` rewrite the stored meta to `format_version` 1 with `stoppedstore.Open(root, stoppedstore.ReadWrite)`, reading `storage/meta` key `"meta"` with `Scan`, replacing `format_version` and writing it back with `Put("storage", "meta", []any{"meta"}, raw)`, then `Close`. Make this a small helper `format1Fixture(t, seed)` in your file. This is the same trick Risk 1 needs for the existing seam tests, so keep it self-contained and name it so the orchestrator can reuse it. Confirm the `stoppedstore.Put` key form against `stoppedstore.go` (about line 167).
3. `TestFormat2UpgradeKeepsPendingDeliveryAndOpenObligation` (R1-3 Go half): `Migrate(root, storage.CurrentFormat, dest)`; assert `Result{FromVersion:1, ToVersion:2}`, one `Steps` entry, a non-nil `Snapshot`, `journal(t, root, 1)`, `assertFormat(t, root, 2)`. Then `storage.Open(root, Families(), storage.Options{})` (strict) and read, by id through `store.Owner("messaging").In(tx)`: the delivery `deliveryID` has `consumption` "pending" and the obligation `[requestID, assignee]` has `state` "open" (copy the field-check loop from `TestFailureResumesAndSnapshotRestores`).
4. `TestFormat2SnapshotRestoresToFormat1` (FR-021a, no restore command): after the migration above, `manifestFor(t, *res.Snapshot)` has `FormatVersion` 1; `copySnapshot(t, *res.Snapshot, filepath.Join(root, "store.db"))`; then strictly open. Because the binary now expects 2, strict `Open` of a format-1 file returns `migration_required`; therefore verify the restore with `stoppedstore.Open(root, ReadOnly)` plus `ReadFormat(root)` == 1, **and** with `WithMigrationStore`/`StrictReopen(1, nil)` if the seam exposes a strict check at a stated format (`MigrationStore.StrictReopen(format, beforeOpen)` at `migration.go:118` is exported: confirm at WP start that it validates every family at format 1 and returns both records readable). Read the pending delivery and open obligation by id after the restore. If no exported path strict-reopens at format 1, STOP and ask the orchestrator rather than weakening the test to a bytes comparison.
5. `TestFormat2KeepsPolicyRowsByteForByte` (R1-6): seed `governance/policies` rows in the format-1 store: (a) a v1 row whose `policy` is a version-1 export and whose `project_digest` is an independently computed slice-1 digest; (b) a v2 row (export carrying `exceptions`). Construct them with the same helper the governance package's tests use (`internal/governance/shapes_test.go:36` builds a `policies` record from `compiled.ProjectDigest` and an export) **only if** that helper is importable from a non-test file; it is test-only, so instead write the two rows as literal JSON built from the base's current v1 shape plus, for (b), the v2 members from `data-model.md` / `contracts/slice-2-surfaces.md`. **Dependency trap**: the v2 export is validated by `internal/governance/shapes.go` (WP05's file). If WP05 has not merged, a v2 row fails strict validation at the final step. Seed row (b) through the raw seam bucket with `Put` and assert the Step carries it unchanged; if strict validation of (b) depends on WP05, split that one assertion behind a skip that names WP05 and report this to the orchestrator in the hand-off. Do not import `internal/governance` internals or edit them.
6. After `Migrate`, read both policy rows raw with `store.Owner("governance").In(tx).Get("policies", key)` and assert the bytes equal the pre-migration bytes (read them before with `stoppedstore.Scan`), and that the v1 row's digest field equals the independently computed slice-1 digest and the v2 row's `exceptions` and digest are unchanged. Reading raw bytes both times is the proof.
7. A future-format and a failed-step control: `TestFormat3StoreRefusedWithoutWrites`: rewrite meta to 3, call `Migrate(root, storage.CurrentFormat, dest)`, assert `CodeMigrationRequired` (use `refusal(t, err, contract.CodeMigrationRequired)`), and assert `store.db` bytes, the (empty) journal and the snapshot directory are unchanged (`assertAbsent` style, see `TestRefusalsAndCurrentDoNotWrite`).
8. Mention only (do not test here): an unmapped join intent cannot mint after the upgrade is WP06's.

**Files**: `internal/storage/migrate/step2_test.go` (new).

**Validation**: `go test ./internal/storage/migrate/ -run Format2 -count=1` passes; each test fails if the Step is deleted from the registry (mentally or by a one-off run).

### Subtask T018: NFR-006 timing

**Purpose**: The Step migrates 10,000 records in under 30 s on a Linux runner.

**Steps**:

1. In `step2_test.go` add `TestFormat2MigratesTenThousandRecordsUnderThirtySeconds`. Seed 10,000 records across the families the Step walks in one `storage.Create` first-callback transaction (the `first func(*storage.Store, *storage.Tx) error` argument in `fixture`), for example 10,000 `messaging/messages` plus their `deliveries`, or a mix; the simplest valid record is the one in `seedPending` with a varying sequence and id. Keep generation bounded: seed is outside the timed region.
2. Rewrite the meta to format 1 (the T017 helper), then time only `Migrate(root, storage.CurrentFormat, dest)` with `time.Now()`/`time.Since`. Assert the elapsed time is under 30 s. Log the measured figure with `t.Logf` so the reviewer sees it.
3. Skip under `testing.Short()` only if the seed plus the migrate exceeds the repository's short-test budget on your machine (confirm by measuring); otherwise run it always. Do not skip on a platform other than a slow runner without saying so in the hand-off. The gate is Linux CI; do not add a build tag.
4. Optionally add a `BenchmarkFormat2Step` in the same file that reports ns/op for the same shape; the test above is the gate, the benchmark is not required.
5. Do not loosen the 30 s bound; if the measured time is over a few seconds, STOP and report (the Step is meant to be a validation walk, not a rewrite).

**Files**: `internal/storage/migrate/step2_test.go`.

**Validation**: the test passes in under 30 s; the logged elapsed time is recorded in the hand-off message.

## Acceptance commands

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
go test -count=1 ./internal/storage/... -run 'Format2|OpenRefusals|CreateCloseReopen|Registry'
```

`go test ./...` must be green for the WP to pass its gate; Risk 1 lists the format-bound tests this WP updates. Run `go run ./cmd/hygiene` before push.

## Size budget

Storage: 2,022 non-test lines now (seam included), plan estimate +60 for the format-2 step, expected about 2,082, gate 2,600. Check with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Stop and report to the orchestrator before passing a gate. Tests do not count. cli is a shared budget and is not touched by this WP.

## Definition of Done

- `internal/storage/migrate/step2.go` registers exactly one Step from 1 to 2 from an `init()`; `migrate.Validate()` passes; `storage.CurrentFormat` is 2.
- The Step writes neither the journal nor the meta; v1 policy rows are byte for byte unchanged (R1-6).
- `reopen_test.go` has the format-3 case, the corrected "current format, invalid meta" case, and the format-2 control with exactly one unknown member (R1-19).
- `step2_test.go` proves: upgrade with pending delivery and open obligation found by id after strict reopen (R1-3 Go half); snapshot restore strict-reopens at format 1 with both (FR-021a); v1 and v2 policy rows read back unchanged (R1-6); a format-3 store is refused with no writes; 10,000 records under 30 s (NFR-006), the measured time logged.
- No change to the seam (`step.go`, `migrate.go`, `snapshot.go`, `migration.go`), to `controller.migrate`, or to `cl-migrate-busy`/`cl-migrate-current` (C-002).
- Every gate in "Acceptance commands" is green.
- Each subtask recorded with `spec-kitty agent tasks mark-status T015 --status done` (and T016, T017, T018): event-sourced, not a checkbox.
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path as a separate argument. Public-repo hygiene: placeholders such as `bus.example.test`, no secrets, tokens, tailnet names or IPs.

## Risks

1. **Setting `CurrentFormat` to 2 turns format-bound tests red** (measured on a scratch copy of the base): `internal/storage/migration_test.go`; most of `internal/storage/migrate/migrate_test.go` (its `fixture` uses `storage.Create`, which now stamps 2, and its synthetic registries assume format 1); `internal/api/migrate_test.go` and `internal/api/run_test.go` (`TestMigrateMissingBusyAndCurrent`, `TestMigrateCurrentStrictlyValidatesProductFamilies`, `TestRunConfiguredThroughSymlinkedParent`, `TestRunMissingAndBusy`, `TestRunPublishesMissedAlertAfterRestartFloor`); `internal/e2e/path_test.go` (`TestFirstIntegratedPath`). Planning ruling: these five files are owned by this WP. Update them to build format-1 stores with the `format1Fixture` helper where they test the migration from 1, and to expect format 2 as current where they test a current store. Keep every assertion's intent; never skip or delete a failing test. Any other red test outside the map: STOP and ask.
2. **WP05 owns the v2 policy shape** (`internal/governance/shapes.go`); a v2 policy row cannot pass final-step family validation until WP05 merges. Keep the byte-for-byte assertion independent (raw bytes in, raw bytes out) and report any skip.
3. **Fixture root metadata**: the fixture's root metadata must match the vector's configured root (WP01 recipe, IC-02 risk). Your Go tests use `hat` "example" and origin `https://bus.example.test` as the existing seam tests do; the black-box vector side is WP10/WP11's.
4. **Re-stamping**: using `PutRecord` on carried rows would change bytes and invalidate R1-6. Use raw `Get`/`Scan` for the walk and `Put` only for rows that truly change.
5. **Timing**: a 10,000-row seed in a unit test can be slow on a loaded runner; the timed region is only `Migrate`. Report the measured figure.
6. The `Register` return value and registry poisoning: an invalid registration is a startup failure (`migrate.Validate()`), which the api and server paths call. Do not leave the error ignored.

## Reviewer Guidance

The Claude Sonnet per-WP reviewer must check:

- The Step is registered from `init()` in `step2.go` only; the seam files are untouched (`git diff --stat` shows only the four owned files unless the orchestrator sanctioned others in writing, which must be cited in the commit).
- The Step writes no journal row and no meta; there is exactly one registered Step, 1 to 2; `Validate()` passes.
- v1 policy rows are byte for byte equal before and after (the test compares raw bytes, not decoded fields only); the v1 digest equals the independently computed slice-1 digest, not one recomputed by the code under test.
- The snapshot-restore test reads the pending delivery and the open obligation by id, from the restored file, at format 1 through a strict check, not a bytes comparison.
- `reopen_test.go`: the format-3 case, the corrected current-format invalid-meta case, and a control whose only defect is one unknown member (verify by reading the record body).
- NFR-006: the timed region is only `Migrate`; the bound is 30 s; the measured time is in the hand-off; any `-short` skip is justified.
- The WP's tests need only the declared dependency (WP01) and the seam on the base: they must not import or require WP05/WP06/WP07 code; any assertion that does is skipped with a message naming that WP.
- Size: storage non-test lines stay under 2,600; contract, cli and api untouched; no new Go module; no edits to `docs/design/contract-standard.md`, `target-design.md` or `state-machines.md`; public-repo hygiene (placeholders only).
- No file outside the owned list was edited, and no failing test was skipped or deleted (Risk 1).
