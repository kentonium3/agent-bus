# Mission Specification: Slice 5b: store format 3 (identity epoch) and real migrations

**Mission Branch**: minted at create, landing on `feat/slice-5b-migration` (cut from `main` at ae3866ec), then one PR to `main`
**Created**: 2026-11-30
**Status**: Draft
**Input**:
- the lead's request of 2026-11-30 17:02Z, relaying Kent's ruling "5b next, with recalibration";
- `docs/design/slice-plan.md`, slice 5's "Delivery split";
- the lead's rulings of 17:59Z (D1 to D3), 18:04Z (gates), 21:29Z (the S2 approval forms) and 22:03Z (start).

## Intent Summary (confirmed)

Brief-intake mode: the lead's request and rulings are the brief. The operator is not asked in session, by standing rule.

- **Primary actor:** the bus operator, who upgrades the controller binary and must migrate the store forward or roll back safely.
- **Trigger:** a binary whose current store format is 3 meets a format-1 or format-2 store, or an operator restores a snapshot.
- **Outcome:**
  - `controller migrate` moves a format-1 or format-2 store to format 3 through real steps, after a snapshot.
  - Format 3 stores an identity epoch. Every identity credential and registration key carries the epoch it was issued in, and authentication refuses one whose epoch differs from the store's.
  - Restore increments the epoch.
  - A rollback restores the pre-migration snapshot of the SOURCE format with a binary of that format. A 1-to-3 migration yields a format-1 snapshot; if 2 to 3 fails after 1 to 2 committed, the store stays at format 2 and a retry snapshots format 2 (post-plan review, finding 7).
- **Invariants:**
  - Nothing issued before a restore authenticates after it, even if a revocation row were lost.
  - A stale-epoch hash is a *known* hash under #32's rule: an opaque `unauthenticated` that never counts toward lockout.
  - A binary refuses, on strict reopen, any store format it can't read.
- **Boundaries:**
  - The live rollback rehearsal runs only on Kent's go in session.
  - Gates are the lead's ruling: storage 2,900 and contract 1,150. There's no squeezing.
  - The format bump edits the `current_format` anchor (the store-meta schema const), not the vectors (#25 and D33).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Migrate to format 3 (Priority: P1)

An operator upgrades and runs `controller migrate`. The store is snapshotted, then migrated: `storage/meta` gains `identity_epoch: 1`, and every credential and registration key gains `epoch: 1`. Existing agents keep authenticating.

**Acceptance Scenarios**:
1. **Given** a format-2 store, **When** migrate runs, **Then** it reports 2 to 3, writes one journal row, and the store strictly reopens at format 3.
2. **Given** a format-1 store, **When** migrate runs, **Then** both steps apply in order (1 to 2, then 2 to 3), each with frozen definitions of its own source and target formats.
3. **Given** a format-3 store, **When** migrate runs, **Then** it is `unchanged`.
4. **Given** a format-2 store holding a legacy (unscoped) intent approval, **When** migrate runs, **Then** it survives byte-identical and the store reopens. The scoped form (S2) gets a no-ci placeholder now and lands after S2 merges (lead ruling R3 (a)).

### User Story 2 - Negative migrations refuse safely (Priority: P1)

**Acceptance Scenarios**:
1. **Given** a format newer than 3 (now 4) or older than 1, **When** the binary opens or migrates the store, **Then** it refuses with `migration_required` and changes nothing.
2. **Given** a format-2 store with a corrupt identity row, **When** migrate runs, **Then** the step fails `record_corrupt`, the transaction rolls back, and the store stays at format 2.
3. **Given** a format-3 store, **When** the format-2 binary strictly reopens it, **Then** it refuses, so a rollback must use the snapshot.

### User Story 3 - The epoch is enforced (Priority: P1)

**Acceptance Scenarios**:
1. **Given** a format-3 store, **When** a bearer is presented whose credential epoch differs from the store epoch, **Then** the call is refused with an opaque `unauthenticated` and the lockout failure counter does not change.
2. **Given** a registration key with a stale epoch, **When** it is used to register, **Then** the same refusal applies, with no count.
3. **Given** a restore, **When** it completes, **Then** the epoch is max(readable live epoch, snapshot epoch) + 1. If the live store is unreadable, it is the snapshot epoch + 1, reported in the restore report; overflow is refused (lead ruling R2). The fallback is safe because credentials minted on a lost live store are not in the restored index anyway, and the epoch is defence in depth over the revocations. The operator credential minted by the reset carries the new epoch, and every pre-restore credential is refused even if its revocation were cleared.

### User Story 4 - Rollback rehearsal with outstanding deliveries (Priority: P2)

**Acceptance Scenarios**:
1. **Given** identifiable open work (a delivery with an effect key and an open obligation) seeded with the format-2 binary, **When** the store is migrated to 3 (the work is still pending and usable), then rolled back (stop; the format-2 binary restores the pre-migration snapshot), **Then** the restore contract as frozen holds: the original IDs, the effect key and a single obligation, stalled, with the lead alert; reconciliation under fresh authority then works. Lead ruling R1 (a), 22:11Z: fix forward, snapshot restore only. This is a CI rehearsal; the live run happens only on Kent's go.

### Edge Cases

- A renew of a stale-epoch credential is refused.
- An expired, revoked AND stale credential is still one opaque refusal, with no count.
- A format-2 snapshot restored by the format-3 binary is refused by the manifest-format check (`migration_required`), as today.
- A format-1 fixture carrying a format-2-only field (R1-21's negative control) is refused by the frozen format-1 definitions.
- Migrating a format-1 store must not scan families that only a later step creates (R1-24).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Format-3 contracts | As an operator, I want the format-3 store schemas: `storage/meta.identity_epoch`, and `epoch` on credentials and registration keys, with the `format_version` anchor at 3. I also want surfaces text for the epoch and its refusal, and a 5b freeze section. | High | Open | [build] | no — the anchor drives every bound vector |
| FR-002 | Frozen per-format definitions | As a maintainer, I want each step to read and write with frozen definitions of its source and target formats, not the live registry (R1-24), and rollback checks to use the frozen format-1 reader (R1-21). Both intent-approval forms are accepted. | High | Open | [build] | no — a 1 to 3 migration and a format-2-only field in a format-1 fixture |
| FR-003 | Step 2 to 3 | As an operator, I want a registered 2 to 3 step that creates the epoch (1) and stamps every credential and key, refusing corrupt rows with `record_corrupt`. | High | Open | [build] | no — the migration vectors |
| FR-004 | Epoch enforcement | As an operator, I want authentication, renew and register to refuse a credential or key whose epoch differs from the store's as a known hash: opaque `unauthenticated`, not counted toward lockout. | High | Open | [build] | no — a stale-epoch vector with the counter unchanged |
| FR-005 | Restore increments the epoch | As an operator, I want restore to increment the epoch in its reset transaction, beside the existing revocations. | High | Open | [build] | no — a restore vector, and a Go test with a lost revocation |
| FR-006 | Migration vectors | As a maintainer, I want positive and negative migration vectors: 1 to 3, 2 to 3, 3 to 3, a newer (4) and an older (0) refusal, a corrupt row, a legacy-plus-scoped approval store, and the format-2 binary refusing format 3. `st-newer-format-3` moves to format 4, and `st-migrate-slice1`'s chain grows to two steps. | High | Open | [build] | no |
| FR-007 | Rollback rehearsal | As an operator, I want a CI rehearsal that migrates 2 to 3 with outstanding deliveries, rolls back by snapshot with the format-2 binary, and finds the deliveries intact. | Medium | Open | [build] | no |
| FR-008 | Gates | As the lead, I want the ruled gates (storage 2,900, contract 1,150) landed in `internal/buildgate/gates_test.go` and `freeze.md`, as the first edit of the WP that first crosses a gate, with a re-estimate after the post-plan review. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Migration time | Migrating the OI-56 population from 2 to 3 completes in under 5 s on CI ubuntu-latest. | Performance | Medium | Open |
| NFR-002 | No regression | Every slice-1 and slice-5 vector passes with `--require-zero-gaps`; `go test ./...` passes; gofmt is clean. | Reliability | High | Open |
| NFR-003 | 3-OS CI | Green on Linux, macOS and Windows, including the rehearsal job. | Reliability | High | Open |
| NFR-004 | Strict reopen | Strict reopen at the OI-56 population stays under 1 s. | Performance | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Gates by ruling | Raise no gate except storage 2,900 and contract 1,150; api stays within 1,750 with no pipeline branch for the epoch; report the measured numbers. | Business | High | Open |
| C-002 | Live rehearsal | The live rollback rehearsal runs only on Kent's go in session. | Business | High | Open |
| C-003 | Public repo | No secrets, tokens, token paths, tailnet names or IPs. | Regulatory | High | Open |
| C-004 | Modules | bbolt and x/sys only. | Technical | High | Open |
| C-005 | Concurrent work | Worker A's S2 widens governance-approvals (legacy and scoped intent forms, no format bump). Build on main if it merged first, otherwise tell A. Freeze row: the next free number at merge. | Technical | High | Open |

## Success Criteria *(mandatory)*

- **SC-001**: A format-2 store with live agents migrates to 3, and 100% of its existing bearers still authenticate — [build] · no-op passable: no
- **SC-002**: After a restore, 0 pre-restore bearers authenticate, including one whose revocation row was deliberately removed — [build] · no-op passable: no
- **SC-003**: A stale-epoch attempt increments the lockout failure counter 0 times — [build] · no-op passable: no
- **SC-004**: The format bump edits 0 current-format comparison sites (D33). Only the anchor, the named 5b vectors, and the sites that need the new required members (the registration-key expectation, the stopped-store credential write, the retention meta records) change, each with a frozen-field allowance — [build] · no-op passable: no
- **SC-005**: In the rollback rehearsal, 100% of the outstanding deliveries are intact after the rollback — [build] · no-op passable: no

## Assumptions

- #32's known-hash classification is on main (3372e145), so the epoch check returns through it.
- The live store is at format 2. The live rehearsal uses a copy under a scratch root beside the live system, guarded like 5a's live check.
