# Implementation Plan: Slice 2 join and governance complete

**Branch**: `feat/slice-2-join-governance` (planning on mission branch `kitty/mission-slice-2-join-governance-01M8MGD3`, based on `main` at 860db905) | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-2-join-governance-01M8MGD3/spec.md`

## Summary

Slice 2 completes join and governance on top of the merged slice-1 product: workspace
mapping and offers in the join flow, `session offer` and `session cancel`, policy
republication with stale acknowledgements, `instruction_changed` and the
`acknowledgement_required` gate, `governance inspect` and `status`, programs and program
acknowledgements, governance exceptions, authentication lockouts, `identity renew` (with
lost-reply recovery) and `identity list`, the readiness member in `session.status`, the
D6-L-10 handoff vector, the agent-bus#12 clarifications, and the store format-2 step on the
shared migration seam (ARCH-12). It also takes two slice-1 judgment-review notes: N7 (CLI
result shapes generated from the schemas, then an honest CLI re-measure) and N1 (a
membership-owned renewal read).

This plan recreates the retired mission `slice-2-join-governance-01M8M6G0` (planned on
f538206) on post-slice-1 `main` and folds in its round-1 post-plan review (R1-1 to R1-19).

The mission has two halves:

1. **Contracts first.** One work package (WP01) lands every contract change at once: schemas,
   catalogue, surfaces text, new suites, supersessions, recorded expectation changes, index
   rows, frozen-id rows, the package-count tests and README counts, so the repository tests
   stay green after it alone (R1-1). It starts only after the lead approves the contract
   differences below.
2. **Implementation.** N1 and N7 run early; storage, identity, governance, membership and
   messaging run in parallel against WP01's contracts; then the api, CLI and wake wiring; then
   integration and hand-in. The storage step and every migration vector run need the migration
   seam PR (named external precondition P-SEAM).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`, no toolchain line), standard library first.
**Primary Dependencies**: existing modules only (`go.etcd.io/bbolt` v1.4.3,
`santhosh-tekuri/jsonschema/v6` v6.0.3, `golang.org/x/sys`); no new module (NFR-005).
**Storage**: the bus root's `store.db` (bbolt), format 1 today; slice 2 adds the format-2
step to the migration seam `internal/storage/migrate` (orchestrator's seam PR).
**Testing**: `go test ./...`, `go vet ./...`, `gofmt -l`, offline
`go run ./cmd/contract-test validate docs/design/slice-1-contracts`, the managed vector run
`go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci
docs/design/slice-1-contracts`, and the size gate `go test -run TestSizeGate ./internal/buildgate`.
**Target Platform**: Linux, macOS and Windows (CI matrix); Linux is the managed-vector
platform.
**Project Type**: single Go module (`cmd/`, `internal/`).
**Performance Goals**: suite under 5 minutes, slice-2 vectors add at most 60 s (NFR-003);
the format-2 step migrates 10,000 records under 30 s (NFR-006).
**Constraints**: contract differences approved before WP01 (C-001); P-SEAM (C-002); existing
runner (C-003); hygiene (C-004); component gates (NFR-001); shared contract files appended
only (C-008).
**Scale/Scope**: 8 new server operations and 8 new CLI commands (`controller migrate` moved
to the seam), about 8 changed operations, 1 new code, about 45 new vectors, 3 retired and
replaced, 2 recorded expectation changes across 41 frozen vectors (21 and 27, 7 in both), 10 WPs.

## Charter Check

| Charter rule | How this plan meets it |
|---|---|
| P2 Contracts first | WP01 lands schemas, catalogue entries and vectors, whole, before any implementation WP of those surfaces (FR-001). |
| P3 One writer per piece of state | Programs, exceptions, approvals and workspace mappings stay `governance`'s; intents, acknowledgements and session status `membership`'s; lockouts and credentials `identity`'s; the format step `storage`'s. Cross-owner effects use owner interfaces in one transaction. |
| P4 Explicit state machines | The join flow gains `offered` and `choosing_workspace` as the state machines already define; the `offered` cancel edge is added (decision `offered_cancel`). |
| P5 Idempotent | Every new write is keyed; republication reuses the retry-key registry (XV-27); renewal uses the pending-secret protocol (R1-9). |
| P6 Honest results | `acknowledgement_required` only from writes and gates; display reads carry no caller-state label; one readiness authority (agent-bus#12 item 6). |
| P11 Least privilege, secrets | `identity list` returns no hash; lockout is opaque and subject-based (R1-7); renewal checks hash uniqueness (R1-8); NFR-004. |
| P12 Few dependencies | No new module. |
| P15 Fix forward, every data change has a migration | Format 2 ships as a step on the seam, with the upgrade evidence (FR-021, ARCH-12). |
| Lean rule | Programs minimal, no `identity configure`, no operator route, no restore command. |
| Public-repo hygiene | Placeholders only; hygiene check before every push. |

No violation. Re-checked after Phase 1: unchanged.

## Engineering Alignment (inputs applied)

The brief, the lead rulings and the round-1 review answer the planning questions; no question
was put to the user.

1. **Package in place** (`contract_package_location`). New suites: `join-workspace.json`,
   `session-offer.json`, `governance-republish.json`, `program.json`, `identity-lockout.json`,
   `identity-renew.json`, `store-migrate.json`, plus one fixture store written by the pinned
   slice-1 binary (the 860db905 build). This mission appends only its own `freeze.md`
   section, index rows and frozen-id rows (C-008).
2. **Supersessions and recorded expectation changes** (FR-020): retire `gov-publish-second`,
   `gov-publish-key-reuse` and `st-newer-format`, replaced by `gov-republish`,
   `gov-republish-key-reuse` and `st-newer-format-3`. Record, under unchanged ids, the
   readiness member in 21 `session.status` expectations and the reworded `wake_not_observed`
   text in 27 vectors and 3 fixture literals (differences D6 and D7 below), each other
   assertion preserved.
3. **Record versions.** Every existing store family keeps record `schema_version` 1 and widens
   its closed enums in place (join-intent states, acknowledgement scope); store format 2 fences
   older binaries. So the runner and validator helpers that pin store schema `:1`
   (`internal/contracttest/run/store.go:143`, `internal/contracttest/validate/schema.go:239`)
   need no change (R1-6). If the lead prefers version bumps, a harness WP is added before
   WP01.
4. **Governance export.** Version 1 stays accepted; version 2 adds `exceptions` and program
   directives as an additive form; an unchanged policy keeps its digest; a new vector pins a
   digest computed independently from the slice-1 canonical form (R1-6).
5. **Republication transaction.** `governance publish` (revision > 1) writes the revision and
   `policy_current`, then, through owner interfaces in the same store transaction, asks
   `membership` to mark affected acknowledgements `stale` and `messaging` to commit one
   `instruction_changed` system message per affected live session.
6. **Gate placement** (R1-13). The acknowledgement and grant check runs inside each gated
   write's mutation transaction (messaging, through `membership`'s read interface) and again in
   `api` before a saved receipt is released. Mint and continuity rejoin recheck the effective
   digest (R1-12). Effective grants and digest are computed at authorization time, so an
   exception's `valid_until` takes effect without a publish (R1-14).
7. **Acknowledgement keys** (R1-15). Project scope keeps key `project`; program scope uses
   `program:<id>`, disjoint by construction; a missing program row reads `none`.
8. **Workspace mapping** (R1-10). `governance` records an approved mapping keyed by
   (base or machine, project, workspace reference); `membership` looks it up through an
   interface; an omitted reference is never a match; the per-intent mint approval stays
   separate.
9. **Offer** (R1-11). Caller is the operator or a live lead session of the target project
   (lead role, not a `lead` capability); the offer names one waiting intent; `attach` (wake)
   polls that intent and renders its choices.
10. **Lockout** (Q1, R1-7). Subject = a bounded, server-observed pre-authentication subject
    (the connection's peer identity class, never the bearer hash); count explicit
    authentication failures only; 5 in 15 minutes, locked 15 minutes; tested with an expired
    persisted counter written by `store_write`, so no new harness action is needed.
11. **Renew** (R1-8, R1-9). Eligible bearers: a live base credential and a live session
    credential renew themselves only; the target comes from authentication; grants, audience
    and validity rule are kept; revocation and hash uniqueness (against every credential,
    revoked included) are checked in the transaction before the index swap; the CLI uses the
    existing pending-secret protocol keyed by the stable credential id.
12. **Migration** (seam ruling). The seam PR provides the format record, `Step`, the offline
    migrator entry, the snapshot, the journal row and a minimal offline `controller migrate`.
    WP03 adds the format-2 step. The store-migrate vectors drive `controller migrate`
    black-box on the slice-1 fixture; a Go test restores the snapshot file and strict-reopens
    it (option b). R1-3 and R1-4 belong to the seam's design; R1-5 moved to slice 5's restore.
13. **N7.** WP02 generates the CLI result shapes from `schemas/cli/` (after WP01, so it sees
    the final schemas), keeps the 28 existing rows, and measures `cli` with gofmt-normalised,
    normally wrapped lines. The figure goes to the lead before WP09 starts; WP09 waits for the
    lead's confirmed gate.
14. **N1.** WP07 adds `membership`'s renewal read and removes `Tx.WithPreservedLastChange`
    from storage and api.
15. **Harness.** No new harness action is expected (C-003). If a vector needs one, WP01 stops
    and a harness WP is added before it.

## Contract changes vs the approved list (re-run on post-A main)

Re-run on `main` 860db905 against `docs/design/slice-1-contracts/` (214 vectors, 210 CI,
4 ci:false; 37 codes and 5 warnings; 28 routes; 28 store families) and the merged product
under `internal/`. The approved list is numbered as the lead's ruling lists it: (1)
`gov-publish-second` to `gov-republish`; (2) `gov-publish-key-reuse` to
`gov-republish-key-reuse`; (3) `st-newer-format` to `st-newer-format-3`; (4)
`acknowledgement_required`; (5) join-intent states, acknowledgement scope and `stale`; (6) the
three families; (7) governance-export v2, store format 2 and agent-bus#12 items 1 to 5 plus
the item-6 wording. CR-1 to CR-7 touched none of the vectors or schemas in (1) to (6): the
governance, store-reopen, session-status and acknowledgement files have had one commit since
the freeze.

**Every item below needs the lead's approval before WP01 starts. No contract file is edited by
this plan.**

| # | Item | Status | Difference from the approved list | Reason |
|---|---|---|---|---|
| D1 | (1) `gov-republish` | applies as approved | None. `gov-publish-second` is at `vectors/governance.json:678`; also touches `contract-tests.md:65`, frozen ids lines 59-61 and the rule text at `surfaces.md:418-420`. | `gov-publish-stale` and `gov-publish-forbidden` also send expected revision 1 but are refused earlier, so they do not change. |
| D2 | (2) `gov-republish-key-reuse` | applies, design refined | The replacement commits export A under key K, then sends B under K (`retry_key_reused`, revision and notification count unchanged), then B under a fresh key; the refusal-leaves-key-free check moves to an `approval_stale` step (R1-17). | The old ending (`project.configure` under the freed key) cannot prove same-operation, different-export detection. |
| D3 | (3) `st-newer-format-3` | applies, two more touch points | Also touches `internal/contracttest/gates/registry_test.go:74` (pending snapshot lists the id) and `internal/storage/reopen_test.go:150` (its format-2 case). `st-corrupt` and `st-older-format` stay. A new format-2 control vector (one unknown member, otherwise valid) is added beside `st-corrupt`, and the format-3 replacement runs both server start and `controller migrate` (R1-19). | `st-corrupt` also has invalid timestamps, so it can pass with a decoder that accepts unknown members. |
| D4 | (4) `acknowledgement_required` | applies, more files | The code joins the closed code enums of 10 existing response schemas (`schemas/http` and `schemas/cli` for `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish`), the embedded `internal/contract/catalogue.json`, and the count pins `internal/contract/codes_test.go:10`, `internal/schemacheck/check_test.go:198` and `README.md:34` (37 to 38). `freeze.md:150`'s historical "37" is left as written; the new count goes in this mission's section. | Every catalogue code needs a vector (`validate/coverage.go:44`); the enums are closed. |
| D5 | (5) intent states, scope, `stale` | partly a no-op | `cancelled` already exists (`membership-join_intents.schema.json:63`, `common.schema.json:318`), and acknowledgement state `stale` already exists (`membership-acknowledgements.schema.json:66-70`). Real changes: `offered` and `choosing_workspace` in both enums; scope `const "project"` (`membership-acknowledgements.schema.json:60-61`) widened to `project` or `program:<id>` (R1-15); the intent's offer and workspace members. Record `schema_version` stays 1 (alignment 3). New choice commands must fit CR-6's 400-character limit; the worst case is recomputed against `freeze.md:165`'s 324. | Found present on post-A main. |
| D6 | NEW: `session.status` readiness member (agent-bus#12 item 6) | new, needs approval | Added per session item through a status-only item definition (so `session_view`, shared by join, acknowledge, refresh, leave, remove and `work.begin`, is unchanged). Exact body comparison changes 21 frozen vectors' `session.status` ok expectations, recorded under unchanged ids: attach-wake-hint, attach-restart, attach-restart-expired, attach-channel-unconfirmed, attach-muted-replacement, attach-readiness-timing, attach-last-notified, rec-attach-rotation-lost, cli-root-read, lx-gone, lx-retired, lx-lead-reads-renew, lx-restart-floor, lx-restart-floor-live, ses-status, ses-remove, st-b, st-e, st-c1, st-g, st-request-expiry (ci:false). | `session.status` data and `session_view` are closed (`additionalProperties: false`); `readiness_view` already exists (`common.schema.json:1065-1090`). The CLI's own decode is open and needs no change. |
| D7 | NEW: `wake_not_observed` reworded to name `project.roster` (agent-bus#12 item 6) | new, needs approval | Changes `catalogue.json:436-437` and its embedded copy, `surfaces.md:530`, 32 literals in 27 frozen vectors (cli-attach 8, cli-recovery 3, cli 2, join 7, messaging 3, roster 1, work 3) and 3 literals in `vectors/fixtures/team.json` (306, 491, 669), recorded under unchanged ids, every other assertion preserved (R1-2). The server emits the catalogue text, so no product code changes. | Validation forces each literal to equal the catalogue text (`validate/semantic.go:92`). |
| D8 | (6) three families | applies | None. New store schemas `governance-programs`, `governance-exceptions`, `identity-lockouts`; `README.md:45` 28 to 31 families. Lockout record: failures, window start, until, per subject (not bearer hash, R1-7). | — |
| D9 | (7) governance-export v2 | applies with a condition | Version 1 must stay accepted: `fixtures/project.json:288` and `:401`, all 11 governance vectors and 8 more vectors send `export.schema_version: 1`; refusing v1 would change about 20 frozen vectors. Frozen policy digests are bound placeholders, never compared, so a new vector pins an independently computed slice-1 digest and shows an acknowledgement surviving an unchanged policy (R1-6). | No frozen digest changes; the digest check had no independent pin. |
| D10 | (7) store format 2 | applies | `schemas/store/storage-meta.schema.json:57-58` (const 1 to 2) and `surfaces.md:1302`. Product side (WP03, not contract): `internal/storage/families.go:26`, `store.go:64`. The harness stub `internal/contracttest/run/testdata/stubtarget/store.go:44` keeps format 1 unless a runner test needs otherwise. The migration framework, journal and `controller migrate` are the seam PR's (lead ruling), so slice 2's contract covers only the format value and the step's vectors. | Seam ruling. |
| D11 | (7) agent-bus#12 items 1 to 5 and item 6 | applies, widened | Item 6 is now taken in full (D6, D7), not wording only. Item 1's narrower reading is already recorded on main (`freeze.md:175`, "Readings of silent contract text" 1, no vector); WP01 adds the vector. | Lead scope addition 2. |
| D12 | Route table | count change | 28 to 36 routes in `README.md:39` and `internal/contracttest/validate/validate_test.go:377`, `:404` (WP01). The code-side pins `internal/api/routes_test.go:14` and `internal/cli/commands_test.go:64` move in WP09. `controller.migrate` is local and adds no route. | R1-1. |
| D13 | `controller.migrate` contract | changed owner | The old plan's `controller.migrate` contract (CLI result schema, surfaces text) now belongs to the seam PR, which lands on `main`. Slice 2's store-migrate vectors reference it (open question 2). | Seam ruling. |
| D14 | Counts after slice 2 | changed baseline | Baseline 214 (210 CI), not 213. After: 214 − 3 retired + 3 replacements + about 45 new; 4 ci:false stay unexecuted (lx-expired-before-sweep, rh-power-loss, rh-durable-publication, st-request-expiry). | R1-16. |

Not changed: `msg-operator-handoff` and `join-bad-params` stay as frozen; the new D6-L-10 vector
is additive (R1-18).

## Post-plan review disposition, round 1

Lean rule applied with the lead's reading for this mission: a false green, data loss, a
credential or revocation regression, or a migration hole counts as likely in normal use.

| Ref | Finding | Disposition | Where |
|---|---|---|---|
| R1-1 | Contract gates not atomic | kept, requirement | FR-001; WP01 lands the whole package with its tests |
| R1-2 | `wake_not_observed` frozen literals | kept, requirement | FR-019, FR-020; D7 |
| R1-3 | ARCH-12 upgrade evidence | seam PR (fixture and migrator tests); slice 2 keeps the vector on the slice-1 fixture | FR-021; WP01, WP10 |
| R1-4 | Partial migration | seam PR | lead seam ruling |
| R1-5 | Rollback can reverse a revocation | moved to slice 5 (restore), lead ruling | C-005; slice 2 keeps only the snapshot strict-reopen proof (FR-021a) |
| R1-6 | Export v2 and existing digests | kept, requirement | FR-013a; D9; alignment 3 and 4 |
| R1-7 | Lockout identity and expiry | kept, requirement | FR-014; alignment 10 |
| R1-8 | Renewal authority and hash uniqueness | kept, requirement | FR-015; alignment 11 |
| R1-9 | Lost renewal reply | kept, requirement | FR-015a; WP04, WP09 |
| R1-10 | Workspace approval across joins | kept, requirement | FR-003a; alignment 8 |
| R1-11 | Offer discovery and authority | kept, requirement | FR-004, FR-004a; alignment 9 |
| R1-12 | Publication between presentation and mint | kept, requirement | FR-009, FR-009a |
| R1-13 | Write authorization and roster eligibility | kept, requirement | FR-008, FR-008a; alignment 6 |
| R1-14 | Expiring exceptions | kept, requirement | FR-013; alignment 6 |
| R1-15 | Program acknowledgement keys | kept, requirement | FR-011, FR-012; alignment 7 |
| R1-16 | Done evidence | kept, requirement | FR-025; Hand-in |
| R1-17 | XV-27 replacement design | note (lean rule), applied to the vector design | D2 |
| R1-18 | D6-L-10 handoff evidence | note (lean rule), applied to the vector design | FR-017 |
| R1-19 | Strict reopen and newer-format vectors | note (lean rule), applied to the vector design | FR-021b; D3 |

Counts: 13 kept, 3 notes, 2 to the seam PR (R1-3 shared with slice 2's vector), 1 moved to
slice 5, 0 rejected.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-2-join-governance-01M8MGD3/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── slice-2-surfaces.md     # operation and code list WP01 turns into schemas
├── checklists/requirements.md
├── decisions/
└── tasks.md                    # /spec-kitty.tasks output, not created here
```

### Source Code (repository root)

```
docs/design/slice-1-contracts/   # WP01
docs/design/state-machines.md    # WP01: the offered cancel edge
internal/contract/               # WP01: the code, embedded catalogue, intent defaults
internal/storage/                # WP03 (format step), WP07 (records.go only)
internal/identity/               # WP04
internal/governance/             # WP05
internal/membership/             # WP06, WP07 (renew files only)
internal/messaging/, internal/roster/   # WP08
internal/cli/                    # WP02 (shape files), WP09 (the rest)
internal/api/, internal/wake/, cmd/agent-bus/   # WP09 (api/renew.go is WP07's)
internal/buildgate/, .github/workflows/          # WP10
```

**Structure Decision**: the merged component packages, one owner WP per path; no new package
except the format-2 step file inside the seam's `internal/storage/migrate`.

## Work package design (input for /spec-kitty.tasks)

### Phase-5 workflow rules applied

- **One owner per shared contract file**: WP01 owns `surfaces.md`, `catalogue.json`,
  `README.md`, `contract-tests.md`, `freeze.md` (this mission's section only), the frozen-id
  list and every schema and vector file it changes. No other WP edits them.
- **Disjoint, path-specific owned files; no stubs in another WP's package**: the table below
  names paths; shared packages are split by file (`internal/storage`, `internal/membership`,
  `internal/cli`, `internal/api`). Cross-owner interfaces are declared by the consumer in its
  own package and faked in its tests; WP09 wires the real ones. Checked with
  `finalize-tasks --validate-only` before finalizing.
- **A WP's tests need only its declared dependencies**: listed per WP below, including WP01
  for every WP whose tests read the catalogue, schemas or vectors (R1-1).
- **Contracts, index and frozen list land atomically**: all in WP01.
- **Analyze before the first claim**: `/spec-kitty.analyze` runs after `/spec-kitty.tasks` and
  before any claim.
- **safe-commit paths as separate arguments**: every WP prompt says so.
- **Mission branch**: never moved by hand; `main` is integrated once, on the feature branch,
  after landing (open question 1 covers how the seam reaches this mission).

### WP table

| WP | Title | Owned files | Depends on | External precondition |
|---|---|---|---|---|
| WP01 | Slice-2 contract package, whole | `docs/design/slice-1-contracts/**`, `docs/design/state-machines.md`, `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, `internal/contracttest/gates/registry_test.go`, `internal/contracttest/validate/validate_test.go`, `internal/schemacheck/check_test.go`, `internal/contract/catalogue.json`, `internal/contract/codes.go`, `internal/contract/codes_test.go`, `internal/contract/intent.go` | none | lead approval of D1-D14 |
| WP02 | N7: CLI result shapes from schemas, honest re-measure | `internal/cli/client.go`, `internal/cli/shapes.go` (new), `internal/cli/shapes_test.go` (new) | WP01 | none |
| WP03 | Storage format-2 step | `internal/storage/families.go`, `internal/storage/store.go`, `internal/storage/reopen_test.go`, `internal/storage/migrate/step2.go` (new), `internal/storage/migrate/step2_test.go` (new) | WP01 | P-SEAM |
| WP04 | Identity: lockout, renew, list | `internal/identity/**` | WP01 | none |
| WP05 | Governance: republication, programs, exceptions, inspect, status, workspace mappings, export v1/v2 | `internal/governance/**` | WP01 | none |
| WP06 | Membership: offer, cancel, workspace choice, stale and program acknowledgements, digest recheck, readiness member | `internal/membership/**` except `renew.go` and `renew_test.go` | WP01 | none |
| WP07 | N1: membership renewal read | `internal/membership/renew.go` (new), `internal/membership/renew_test.go` (new), `internal/storage/records.go`, `internal/storage/records_test.go`, `internal/api/renew.go`, `internal/api/renew_test.go` | none | none |
| WP08 | Messaging and roster: acknowledgement gate in the transaction, `instruction_changed`, handoff, typed roster exclusion | `internal/messaging/**`, `internal/roster/**` | WP01 | none |
| WP09 | API, CLI and wake wiring | `internal/api/**` except `renew.go` and `renew_test.go`; `internal/cli/**` except WP02's three files; `internal/wake/**`; `cmd/agent-bus/**` | WP02, WP04, WP05, WP06, WP07, WP08 | lead's confirmed cli gate after WP02's figure |
| WP10 | Integration, size and hand-in | `internal/buildgate/**`, `.github/workflows/**`, `kitty-specs/slice-2-join-governance-01M8MGD3/handin.md` (new) | WP03, WP09 | P-SEAM |

### What each WP's tests need

- **WP01**: none beyond the base; `go test ./...` and `validate` must pass with WP01 alone.
  The managed vector run is not a WP01 gate (new vectors fail until their implementation).
- **WP02**: WP01's final `schemas/cli/`; keeps the 28 result rows (`commands_test.go:64`
  unchanged).
- **WP03**: WP01's store schemas (format 2); the seam's `Step` and migrator (P-SEAM); the
  slice-1 fixture from WP01 for the snapshot restore proof.
- **WP04**: WP01's catalogue (`busy`, codes) and identity schemas.
- **WP05**: WP01's governance schemas and export v2; fakes for membership's stale marking and
  messaging's system message (interfaces declared in `internal/governance`).
- **WP06**: WP01's join and acknowledgement schemas and the code constant; fakes for the
  workspace-mapping lookup (interface in `internal/membership`) and the readiness read.
- **WP07**: the base only.
- **WP08**: WP01's code constant; a fake of membership's acknowledgement read.
- **WP09**: every server WP, WP02's shapes, WP01's routes and schemas.
- **WP10**: everything, plus the seam's `controller migrate` for the store-migrate vectors and
  `internal/buildgate/vectorgate`.

### Waves

1. After the lead approves D1-D14: WP01; WP07 in parallel (no dependency).
2. Parallel: WP02, WP04, WP05, WP06, WP08; WP03 when P-SEAM holds.
3. WP02's honest cli figure goes to the lead; WP09 after the lead confirms the cli gate.
4. WP10 when WP03 and WP09 are done.

### Per-WP gate

`go vet ./...`, `go test ./...`, `gofmt -l`, offline validate, the size gate for the touched
component, and `go run ./cmd/hygiene` before push. Per-WP review by Claude Sonnet, Codex at
standard tier implements (phase-5 models).

## Size budget

Measured on `main` 860db905 with `TestSizeGate` (non-test `.go` lines). The merged gate file
already holds slice-1 recalibrations: storage 1,200 (commit 2ee712d) and cli 3,700 (commit
03f9799, which measured the honest, normally wrapped cli at 3,651, including
`cmd/agent-bus`). Slice-2 gates are the target design's per-component highs (Q5).

| Component | Now | Slice-2 addition (est.) | Expected | Gate for slice 2 | Fits? |
|---|---|---|---|---|---|
| api | 1,296 | 150 (8 routes, lockout precheck, receipt recheck; −5 N1) | ~1,441 | 1,500 | yes, tight |
| storage | 1,189 | 60 (format-2 step) + the seam PR's own lines | ~1,249 + seam | 2,600 (raised by the seam PR) | yes |
| identity | 578 | 300 | ~878 | 1,700 | yes |
| governance | 588 | 600 | ~1,188 | 1,600 | yes |
| membership | 1,845 | 650 (incl. readiness and N1) | ~2,495 | 3,200 | yes |
| messaging | 1,806 | 120 | ~1,926 | 3,200 | yes |
| roster | 258 | 30 | ~288 | 500 | yes |
| wake | 882 | 80 (offer polling) | ~962 | 1,900 | yes |
| cli | 3,650 | 350 (8 commands, renew recovery) − N7's saving | ~4,000 − N7 | 3,600 proposed (Q5), unconfirmed | **not without N7 saving about 400; see open question 3** |
| contract | 1,087 | 8 (code constant, intent defaults) | ~1,095 | 1,100 | yes, 5 lines of headroom; stop and report if it would pass |
| other components | unchanged | 0 | | | yes |
| Product total | 15,255 | ~2,350 + seam | ~17,600 + seam | 30,000 cap | yes |

## Implementation Concern Map

### IC-01 — Contract package for slice 2

- **Purpose**: every slice-2 schema, catalogue entry, surfaces section and vector, the
  supersessions and the recorded expectation changes, whole.
- **Relevant requirements**: FR-001, FR-017 to FR-020, FR-013a, FR-021b; SC-001.
- **Affected surfaces**: `docs/design/slice-1-contracts/**`, `docs/design/state-machines.md`,
  the frozen-id list and the package-count tests.
- **Sequencing/depends-on**: lead approval of D1-D14.
- **Risks**: slice 5 also edits the shared files (append only, C-008); contract size.

### IC-02 — Store format-2 step

- **Purpose**: ARCH-12 on the seam: the format-2 step and its evidence.
- **Relevant requirements**: FR-021, FR-021a; NFR-006; SC-004.
- **Affected surfaces**: `internal/storage`, `internal/storage/migrate`.
- **Sequencing/depends-on**: IC-01, P-SEAM.
- **Risks**: open question 1 (seam on this mission's base).

### IC-03 — Join flow completion

- **Purpose**: offers, workspace choice and mapping, cancel, attach rendering.
- **Relevant requirements**: FR-002 to FR-005, FR-003a, FR-004a.
- **Affected surfaces**: `internal/membership`, `internal/governance`, `internal/wake`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: menu stability on a rejoin (agent-bus#12 item 4) and intent supersession (item 5)
  must hold with the new states.

### IC-04 — Republication and acknowledgement standing

- **Purpose**: later revisions, stale acknowledgements, `instruction_changed`, the gate,
  re-acknowledgement, mint recheck, inspect and status, exceptions, programs, readiness.
- **Relevant requirements**: FR-006 to FR-013a, FR-019; SC-003.
- **Affected surfaces**: `internal/governance`, `internal/membership`, `internal/messaging`,
  `internal/roster`, `internal/api`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: a three-owner transaction; owner interfaces only (P3).

### IC-05 — Identity hardening

- **Purpose**: lockout, renew with recovery, list.
- **Relevant requirements**: FR-014 to FR-016, FR-015a; NFR-004; SC-007.
- **Affected surfaces**: `internal/identity`, `internal/api`, `internal/cli`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: subject definition must be bounded and server-observed (R1-7).

### IC-06 — Slice-1 cleanups N7 and N1

- **Purpose**: generated CLI shapes and honest cli size; membership-owned renewal read.
- **Relevant requirements**: FR-023, FR-024.
- **Affected surfaces**: `internal/cli`, `internal/membership`, `internal/storage`,
  `internal/api`.
- **Sequencing/depends-on**: N7 after IC-01; N1 none.
- **Risks**: the cli gate (open question 3).

### IC-07 — Wiring, integration and hand-in

- **Purpose**: routes and commands, every CI vector green, sizes measured, CI on three OSes,
  done evidence.
- **Relevant requirements**: FR-022, FR-025; NFR-001 to NFR-003; SC-002, SC-005, SC-006.
- **Affected surfaces**: `internal/api`, `internal/cli`, `internal/wake`, `cmd/agent-bus`,
  `internal/buildgate`, `.github/workflows`.
- **Sequencing/depends-on**: IC-02 to IC-06.
- **Risks**: api and cli size.

## Hand-in content (planned)

The PR into `main`; the done table (slice plan Done line, slice-1 vectors still passing except
the superseded, each new code with vectors, CI on three OSes, sizes), each with evidence; the
measured size per component against its gate; the contract changes with reasons (from this
mission's `freeze.md` section); and, reported separately (R1-16): the baseline ids (214), the
frozen vectors whose expectations are unchanged, those with recorded expectation changes (D6,
D7), the retired (3) and their replacements, the new ids, the measured passes in the managed
CI run, and the unexecuted ci:false ids by name with any independent evidence; the Spec Kitty
findings.

## Risks

| Risk | Handling |
|---|---|
| The seam is not on this mission's base | Open question 1; WP03 and WP10 wait. |
| cli over its gate | WP02 measures first; WP09 waits for the lead (open question 3). |
| api and contract near their gates | Measured per WP; stop and report before passing. |
| Slice 5 edits the same contract files | Append only; the mission merging second integrates `main` once on its feature branch (C-008). |
| A vector needs a new harness action | WP01 stops; a harness WP is added (C-003). |

## Open questions for the lead

1. **How does the seam reach this mission?** The mission branch is based on 860db905, and the
   rules forbid moving it by hand. Options: (a) land the seam before `/spec-kitty.tasks` and
   recreate this mission once more from the post-seam `main` (only planning commits exist so
   far); (b) a lead-sanctioned single merge of `main` into the mission branch before the first
   claim, while no lane exists; (c) keep WP03 and WP10 out of this mission, as a follow-up
   mission or WP on the feature branch after landing.
2. **Who writes `controller.migrate`'s contract** (its CLI result schema and surfaces text)?
   If the seam PR does, slice 2's store-migrate vectors depend on it being on this mission's
   base (question 1); if WP01 does, the seam PR leaves those shared files alone.
3. **cli gate.** `cli` already measures 3,650 on `main` (normally wrapped; gate 3,700 since
   03f9799), which is above the proposed 3,600. With 8 new commands it reaches about 4,000
   before N7. WP02's figure comes first; the lead then sets WP09's gate.
4. **N7 counting rule.** If WP02 embeds JSON copies of the CLI schemas and builds shapes at
   start-up, the size gate does not count the JSON. Is that an honest measure, or should the
   embedded data be counted?
