# Research: Slice 2 join and governance complete

Sources: phase-5 brief; program charter §3, §5, §6, §8; `docs/design/slice-plan.md` (Slice 2,
Sequence, Slice 5); `docs/design/target-design.md` (components, size estimates);
`docs/design/state-machines.md` (Join flow, Session); `docs/design/data-model.md`;
`docs/design/contract-standard.md`; the contract package on `main` 8df45d9f (CR-1 to CR-7
and the migration seam merged, 216 vectors, 212 in CI); the merged product under `internal/`;
agent-bus#12 and agent-bus#17 (N1, N7); the lead rulings of 2026-11-29; the round-1 post-plan
review (R1-1 to R1-19) and the round-2 review (N2-1 to N2-7). Carried over from the retired
missions `slice-2-join-governance-01M8M6G0` and `slice-2-join-governance-01M8MGD3` and revised.

## R1. Where the slice-2 contracts live

- **Decision**: extend `docs/design/slice-1-contracts` in place; append only this mission's
  `freeze.md` section, index rows and frozen-id rows.
- **Rationale**: the runner, `validate`, the gates and the CI vector job all name that
  package; slice 5 edits the same files, so each mission appends only its own section.
- **Alternatives**: a separate `slice-2-contracts` package. Rejected: it would need a snapshot
  of every shared schema and fixture, new gates and CI steps.

## R2. Superseded vectors and recorded expectation changes

- **Decision**: retire `gov-publish-second`, `gov-publish-key-reuse` and `st-newer-format`,
  each replaced by a positive vector under a new id. Record, under unchanged ids, the
  `session.status` readiness member (21 vectors) and the reworded `wake_not_observed` text
  (27 vectors, 3 fixture literals).
- **Rationale**: retiring keeps "still passing" countable where the behaviour changes;
  the readiness and wording changes add or reword one member and leave every other assertion,
  so the ids stay and the change is listed by id (R1-2).
- **Kept**: `msg-operator-handoff`, `join-bad-params`, `st-older-format`, `st-corrupt`.
- **Alternatives**: retire the 41 vectors with changed expectations. Rejected: it would hide
  41 unchanged behaviours behind new ids.

## R3. Store format 2 on the migration seam

- **Decision**: slice 2 raises the format to 2 with one `Step` on the merged seam
  (`internal/storage/migrate`, `main` 8df45d9f), which also provides the snapshot, the journal,
  `storage.LockRoot` and a minimal offline `controller migrate` with its contract and two
  vectors (lead rulings 2026-11-29). The stored policy gets a defined v2 representation (v1 or
  v2 embedded export; digest unchanged for an unchanged v1 policy), verified after strict
  reopen (R1-6). Every existing family keeps record
  `schema_version` 1 and widens its enums; the format fences older binaries.
- **Rationale**: one migration framework for slices 2 and 5; binding ARCH-12 is met by the
  seam plus slice 2's step and evidence.
- **Consequence**: R1-3's fixture and R1-4's partial-migration design are the seam's; R1-5
  (restore safety) moves to slice 5's restore. Slice 2 proves by test that the restored
  snapshot strict-reopens (option b).
- **Alternatives**: bump record versions. Rejected unless the lead prefers it: it breaks the
  runner and validator helpers that pin `:1`, so it would need a harness WP first (R1-6).

## R4. Republication and the acknowledgement gate

- **Decision**: one transaction writes the revision, marks affected acknowledgements stale
  (membership) and commits one `instruction_changed` system message per affected live session
  (messaging). Gated writes: `message send`, `message reply`, `work assign`, `work begin`,
  `work finish`; the check runs inside each write's transaction and again before a saved
  receipt is released (R1-13). Mint and continuity rejoin recheck the effective digest
  (R1-12). Effective grants and digest are computed at authorization time (R1-14).
- **Code**: `acknowledgement_required`: refused, exit 2, HTTP 409, owner `membership`.
- **Alternatives**: mark stale lazily at the next request. Rejected: the system message must
  be sent at publish.

## R5. Join flow additions

- **Decision**: `offered` and `choosing_workspace`; `cancelled` already exists; `session
  cancel` from every non-terminal state. A workspace mapping is a server record in
  `governance`, keyed by (authenticated base, project, workspace reference), never by the
  self-declared machine label, distinct from the per-intent mint approval; an omitted
  reference never matches and an unmapped intent cannot mint, also after upgrade (R1-10,
  D15). The workspace
  reference is opaque and minted by the client; no machine path in public vectors.
- **Offer**: the caller is the operator or a live lead session of the target project; the
  offer names one waiting intent, which the lead picks through a selection handle in its own `project.roster` read; the handle
  resolves server-side to the displayed intent (N2-4); `attach` polls it (R1-11).

## R6. Lockouts

- **Decision (lead ruling Q1)**: 5 authentication failures within 15 minutes per peer lock
  that peer for 15 minutes; the key is a bounded, server-observed peer key, the same across
  fresh connections, never the presented bearer's hash; a second peer stays admitted; only
  authentication failures count (`session_expired` does not); `busy` with
  `retry_after_seconds` equal to `Retry-After`, identical for every presented credential, on
  every authenticated route (R1-7, N2-3).
- **Test approach**: an expired persisted counter written with `store_write`, so no new
  harness clock action.

## R7. Renew

- **Decision**: eligible bearers renew themselves only; grants, audience and validity rule are
  kept; revocation and hash uniqueness (revoked credentials included) are checked in the
  transaction before the index swap (R1-8); a lost reply is recovered by replaying the
  renewal with the pending new bearer and the original retry key and body, then verifying the
  credential id; tested for base and session credentials (R1-9).

## R8. Readiness (agent-bus#12 item 6)

- **Decision**: `project.roster` is the one readiness authority; `session.status` gains a
  readiness member for the caller's own session only (peer readiness stays roster-only behind
  the `roster` grant, N2-6) through a status-only item definition, so `session_view`
  (shared by six results) is unchanged; the `wake_not_observed` text names `project.roster`.
  The server emits the catalogue text, so the rewording is contract-only; the envelope's
  warning `const` changes with it (R1-2).

## R9. N7 and N1 (agent-bus#17)

- **N7 decision**: generate the CLI result shapes from `schemas/cli/` after the contract WP,
  keeping the 28 existing rows; re-measure with gofmt-normalised, normally wrapped lines;
  report before the CLI wiring WP.
- **Finding**: on 8df45d9f `TestSizeGate` reads cli 3,655 of 3,700 (the lead's shared figure
  is about 3,697); cli is a shared budget and whoever needs cli lines asks the lead first. If
  N7 needs the schemas moved under a Go package to go:embed them, that is a contract-location
  change for the lead (not done).
- **N1 decision**: a membership-owned renewal read replaces `Tx.WithPreservedLastChange`
  (`internal/storage/records.go:71-73`, `internal/api/renew.go:35`).

## R10. Size

- **Finding** (measured on 8df45d9f): contract 1,087 of 1,100; api 1,257 of 1,500; storage
  2,022 of 2,600 (seam included); cli 3,655 of 3,700 (see R9). Other components have room.
- **Disposition**: contract and api are watched per WP; cli goes to the lead after N7.

## R11. Harness

- **Finding**: existing actions (`store_write` with `raw_text`, `set_time`, `read_file`, CLI
  steps, relay faults for dropped replies) cover the planned vectors except one: the managed
  runner creates an empty workspace, confines file reads to it and takes text for
  `write_file`, so it cannot load the pinned slice-1 binary database (N2-5).
- **Decision**: one harness WP (WP11) before WP01 adds `load_store_fixture`, which copies a
  named fixture database into the stopped root's `store.db` after verifying its SHA-256.

## R12. Frozen-assertion preservation (N2-1)

- **Decision**: the name-only frozen-id gate cannot see a changed assertion inside a surviving
  vector. WP01 adds a field-level gate comparing every id D6, D7 and D15 touch against a
  testdata copy of the pre-slice-2 package (8df45d9f) by id, step and field, allowing only the
  approved readiness fields and bindings, the exact warning substitution and the workspace
  reference, and checking step counts per vector.

## R13. Shared contract files (lead rule, 2026-11-29)

- **Decision**: appends are concurrent with slice 5; in-place edits of existing shared text are
  owned, announced and small, all in WP01 (WP11 for `vector.schema.json`). In
  `docs/design/state-machines.md` only the join-intent machine is edited; `contract-standard.md`
  and `target-design.md` are not edited.

## Supply-chain check

No dependency is added, upgraded or removed (NFR-005), so DIRECTIVE_051 has no control to
apply and no adversarial-squad pass is required.
