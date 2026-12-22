---
affected_files: []
cycle_number: 1
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T06:43:23Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review round 1 — Codex gpt-6.2-astra (high), 2026-12-22, read-only, reviewing 36c026a8..19067ef9 (built by Claude Fable 5.2)

VERDICT: CHANGES REQUIRED

1. **Blocking** — `internal/storage/migrate/step6.go:20`. A direct 5→6 migration can succeed with a rollback snapshot that the format-5 reader rejects. Step 6 checks seats against format 5, but an existing policy carrying `repos` or a scoped approval carrying `basis` is checked only against format 6. Both fields are valid there. Validate the two widened governance families with `ValidateMigrationSource` before writing seats. Add a regression case that asserts `record_corrupt`, unchanged `store.db` bytes, format 5, and no journal entry.

2. **Blocking** — `internal/storage/migrate/step6_test.go:223`. The green `entry-format-six/migrate` case reads a raw seat row. The public `seat.status` handler constructs a separate response at `internal/membership/seats.go:234`, and that response omits `autostart`, `role_approval`, and `operator_profile`. The test also ignores the candidate binary supplied by the vector harness. Call the candidate’s public `seat.status` operation after reopen and assert the binding and the presence of `false`, `null`, and `null`. Coordinate the response change with WP05, or obtain a lead ruling to defer vector activation.

3. **Blocking under the stated pin allowance** — `docs/design/slice-6-contracts/vectors/install-apply.json:1788` and `docs/design/slice-6-contracts/vectors/install-service.json:1086` change release-fixture **inputs** from 6 to 7 for `in-apply-store-busy` and `in-apply-service-unmanaged`. The named future-format exception is `st-newer-format-3`. Also, `docs/design/slice-6-contracts/vectors/install-rollback.json:1024` advances the generation written by a fixture mutation. That increment follows mechanically from the extra step, but it is a write operand outside an expected report. Obtain an explicit extension for these fixture inputs and their dependent expectations. Include the `st-newer-format` unit-test mirror at `internal/storage/reopen_test.go:221` in the ruling.

4. **Blocking under the stated pin allowance** — `docs/design/slice-1-contracts/vectors/store-reopen.json:419` changes the decision citation from `D109` to `D110` alongside the permitted future-format number. Restore the citation or obtain approval for that correction.

**Verified at `19067ef95478`**

- Step 6 writes only `membership/seats`. It preserves existing seat fields and record metadata, adds the three declared defaults, and refuses a seat already carrying any of them before overwriting it. The corrupt-seat test checks rollback of earlier seat writes against the original file bytes. The rerun test checks zero steps, no new snapshot, and unchanged file bytes.
- The frozen and live conditional branches agree with the schemas for terminal autostart, attended non-POSIX workspaces, version-2 policy repos, and scoped credential-approved intent grants. The parity exception changes only the three named root `Required` flags on a cloned member slice. The accepted request-side `repos` omission leaves existing policy revisions intact.
- Step 5 validates its format-5 target after transforming sessions and before the journal entry, format stamp, and commit. This protects the intermediate 4→5 boundary when continuing to 6. A valid migration targeting 5 still succeeds.
- A 5→6 migration snapshots under the exclusive lock before opening the store writable. Restore checks the original product-row bytes and strict format-5 reopen using the predecessor registry allowed by R-20. **Whole-file equality with the original `store.db` is not guaranteed**: bbolt regenerates metadata pages when writing a snapshot.
- Only `entry-format-six` was enabled and unparked. The `Expected red until WP02` sentence was removed. The general instruction to exercise the public surface remains in the `note` member at `docs/design/slice-4-contracts/vectors/seat-entry.json:43`. The regenerated pins match. The three changed caps equal the measured totals: storage 3,785, governance 1,420, and membership 5,564. The net increase is 141 lines against the 144-line allowance.

Checklist: dead code **PASS** · synthetic-fixture/public-path check **FAIL** · silent empty return **PASS** · FR coverage at the WP02 storage layer **PASS** · frozen surface **FAIL** · locked decisions **FAIL** · shared-file ownership **FAIL** · production fragility **PASS**.

This was a read-only review. Build and test results are the orchestrator’s reported runs.