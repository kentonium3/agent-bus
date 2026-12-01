# Implementation Plan: Slice 5b: store format 3 (identity epoch) and real migrations

**Branch**: minted mission branch, landing on `feat/slice-5b-migration` (from `main` ae3866ec), then one PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

Store format 3 adds a stored identity epoch (CR-S5-7).
- `storage/meta.identity_epoch` is required.
- Every identity credential and registration key carries `epoch`.
- The 2-to-3 step sets the epoch to 1 and stamps every row.
- The identity issuer refuses a stale epoch through #32's `knownRefusal` path: opaque `unauthenticated`, never counted toward lockout, with no api change.
- Restore increments the epoch in its reset transaction.

Each migration step reads and writes through frozen definitions of its own formats, rather than the live registry. The bump changes the `current_format` anchor (the store-meta schema const) to 3. Bound vectors follow automatically, and only the named 5b vectors are edited. A CI rehearsal migrates a store with outstanding deliveries, then rolls it back by snapshot with the format-2 binary.

## Engineering Alignment (lead rulings)

- D1 (17:59Z): the stamped, enforced epoch (a), aligned with #32's known-hash rule, plus a vector showing the format-2 binary refusing format 3.
- D2: #25 is done (merged as #48).
- D3: a full mission from main after #32 (done).
- Gates (18:04Z): storage 2,900 and contract 1,150; api stays within 1,750 with no pipeline branch. They land as the first edit of the WP that first crosses a gate.
- S2 (21:29Z): accept both the legacy and the scoped intent-approval forms.
- Estimates (20:22Z): re-estimate after the post-plan review.

## Technical Context

**Language/Version**: Go 1.27.4 (GOTOOLCHAIN=go1.27.4)
**Primary Dependencies**: bbolt v1.4.3 and x/sys only
**Storage**: bbolt store. Format 2 to 3: meta `identity_epoch`, credential and key `epoch`. Snapshots are named by format (`store-f<N>-g<gen>-<sha>.db`).
**Testing**:
- `go test ./...`;
- the migrate package tests, with frozen fixtures;
- the slice-1 and slice-5 vectorgates `--select all-ci --require-zero-gaps`;
- `contract-test validate` with 0 current-format advisories;
- a CI rehearsal job.
**Target Platform**: Linux, macOS, Windows
**Project Type**: single Go module
**Performance Goals**: migrating the OI-56 population from 2 to 3 in under 5 s; strict reopen under 1 s
**Constraints**: storage at most 2,900 (2,597 now); contract at most 1,150 (1,099 now); identity 940/1,700; api 1,681/1,750 with 0 growth expected
**Scale/Scope**: storage and migrate, identity, the install restore path, the slice-1 store schemas, the slice-1 and slice-5 vectors, and the CI rehearsal

## Charter Check

- 9.2 contracts before code: WP01 (contracts) precedes the product WPs.
- 9.3 one writer: the epoch lives in storage meta (storage owns it). Identity stamps its own rows. The 2-to-3 step runs in the migrate seam, which may import identity's frozen shapes (an allowed edge, gates_test.go:194).
- 9.11 secrets: the epoch is not a secret, and no bearer material is logged.
- Charter item 15: restore still revokes everything. The epoch is defence in depth.
- Review rule: the post-plan and post-merge reviews are Codex gpt-6.2-astra (read-only); Codex gpt-6.2-sol implements; Claude Sonnet reviews each WP with mutation checks.

## Implementation Concern Map

### IC-01: Format-3 contracts (WP01)
- **Schemas** in `docs/design/slice-1-contracts/schemas/store/`:
  - `storage-meta`: `format_version` const 3 (the anchor), plus a required `identity_epoch` (a positive integer);
  - `identity-credentials`: a required `epoch`;
  - `identity-registration_keys`: a required `epoch`.
- **Surfaces**: a stale-epoch bearer is refused as a known hash, opaque `unauthenticated`, not counted; restore increments the epoch; the migration from 2 to 3.
- **Records**: a 5b freeze section (CR-S5-7 approved), and the frozen-field allowances that the named vector edits need.

### IC-02: Frozen per-format definitions (WP02; R1-24, R1-21)
- A `migrate` family registry frozen per format: the format-1, format-2 and format-3 shapes for the changed families (meta, credentials, registration keys, approvals with both S2 forms).
- step2 uses its frozen format-2 target, not the live `Families()`.
- The rollback test uses the frozen format-1 reader, with a format-2-only field as the negative control.

### IC-03: Storage format 3 (WP03)
- `CurrentFormat = 3`.
- The meta `IdentityEpoch` field, with an accessor and a writer (with increment).
- `step3.go`: create the epoch at 1, stamp every credential and key with `epoch: 1` by decoding with the frozen format-2 shape and encoding with the format-3 shape, and refuse corrupt rows with `record_corrupt`.
- Reads go through the frozen definitions.

### IC-04: The identity epoch (WP04)
- Stamp the current epoch in `newCredential`, `issue` (keys) and `renew`.
- Check the epoch in `Lookup`, `lookupRegistration`, `renew`, `register` and `OperatorID`. A mismatch returns `knownRefusal{unauthenticated()}`.
- `ResetAll` increments the epoch before `MintOperator`, so the new operator credential carries the new epoch.
- No api change.

### IC-05: Migration vectors (WP05)
- slice-1 `store-migrate.json`:
  - 1 to 3 (`st-migrate-slice1`'s chain becomes two steps);
  - 2 to 3;
  - 3 to 3 `unchanged`;
  - a corrupt row (`record_corrupt`, rollback);
  - a legacy-plus-scoped approval store.
- slice-1 `store-reopen.json`: `st-newer-format-3` becomes format 4; `st-older-format` stays.
- A vector where the format-2 binary refuses a format-3 file. This may need a pinned format-2 binary in the harness; WP05 decides, otherwise it becomes a Go test.
- Slice 5:
  - a stale-epoch vector: an opaque 401 with the lockout counter unchanged;
  - a restore-epoch vector: the epoch increments, and pre-restore bearers are refused;
  - a Go test with a lost revocation row.
- Fixtures: format-2 stores (`store-slice2.db`-like) built by the harness's stopped-store writer.

### IC-06: The rollback rehearsal (WP06)
- CI: build the format-2 binary from the merge-base (or the last format-2 tag) and the format-3 binary from HEAD.
- Seed a format-2 store with outstanding deliveries, migrate with the format-3 binary, stop, restore the pre-migration snapshot with the format-2 binary, start, and receive the deliveries.
- Runs as a ci:false rehearsal plus a CI job step, as 5a's restore rehearsal does.
- Also the OI-56 migrate timing.

### IC-07: Gates (folded in)
- storage 2,900 and contract 1,150 in `gates_test.go`, plus a `freeze.md` recalibration line, as the FIRST edit of the WP that first crosses a gate (WP02 or WP03 for storage).
- The reason text is the lead's.

## Work package shape (after the post-plan review; research R-4 is authoritative over the IC text above)

| WP | Scope | Owns (main paths) | Depends |
|---|---|---|---|
| WP01 | Contracts first: format-3 store schemas (the anchor const 3; the epoch members); surfaces (stale-epoch known hash; the restore epoch rule R2; the source-format rollback rule; record_corrupt; `--journal` strict open); the slice-5 restore and rollback runbook; a 5b freeze section (CR-S5-7 approved) and the frozen-field allowances for the new required members; ALL new and changed vector definitions with expected outcomes (migration 1 to 3, 2 to 3, 3 to 3, a corrupt row after a valid rewrite, newer 4 and older 0 for run and migrate, the format-2-binary refusal, stale epoch with a sub-threshold counter, stale key, stale renew, the restore epoch, the legacy approval, plus a no-ci scoped-approval placeholder); the contract-tests rows; the frozen IDs | docs/design/slice-1-contracts/**, docs/design/slice-5-contracts/**, internal/contracttest/gates/** | none |
| WP02 | Frozen per-format definitions plus format-aware meta and snapshot I/O (R-4 items 1 and 3), and the R1-21/R1-24 tests. **Measure storage and report to the lead before WP03 (R4).** If it crosses 2,600, carry the storage gate row with the reason, as its first edit | internal/storage/migrate/** (except step3), internal/storage/{migration,tx,store,api,families,format}.go as needed, internal/buildgate/gates_test.go (if it crosses) | WP01 |
| WP03 | Storage format 3: CurrentFormat 3; epoch 1 at Store.create; the meta epoch accessors and increment; step3 (a cursor-safe rewrite with index and retired-marker preservation); record_corrupt surfacing (R-4 items 2, 7 and 8) | internal/storage/migrate/step3*.go, internal/storage/migrate/migrate.go, the storage meta files left over from WP02 | WP02 |
| WP04 | The identity epoch: stamps in every mint path; early checks in Lookup and lookupRegistration; renew; OperatorID filtered by epoch; restore's max(live, snapshot)+1 with fallback and overflow (R2), carried through the corrupt-join-intent retry (R-4 items 4, 5 and 6) | internal/identity/**, internal/install/restore.go, internal/api/reset.go (only if plumbing needs it; api stays within 1,750) | WP03 |
| WP05 | Harness: a two-binary runner (explicit secondary executable and an independent format-2 probe); format-2 binary pinned at S2 merge commit `7e40c52ca0e811e298ecc13864478b6ed42851e0`, built per OS (.exe); make the WP01 vectors execute; fixtures; both vectorgates green | internal/contracttest/run/**, internal/buildgate/vectorgate/**, .github/workflows/ci.yml, fixtures | WP04 |
| WP06 | The CI rollback rehearsal (R1 (a)) and the OI-56 migrate timing | internal/e2e/** (rehearsal), the CI job step | WP05 |

Gate rows: storage, per the lead after the WP02 measurement (R4); contract 1,150 only if a WP crosses 1,100, as that WP's first edit.
