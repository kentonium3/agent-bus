# Implementation Plan: Slice 2 join and governance complete

**Branch**: `feat/slice-2-join-governance` (planning on mission branch `kitty/mission-slice-2-join-governance-01M8M6G0`) | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-2-join-governance-01M8M6G0/spec.md`

## Summary

Slice 2 completes join and governance on top of the slice-1 walking skeleton: workspace
mapping and offers in the join flow, `session offer` and `session cancel`, policy
republication with stale acknowledgements, `instruction_changed` and the
`acknowledgement_required` gate, `governance inspect` and `status`, programs and program
acknowledgements, governance exceptions, authentication lockouts, `identity renew` and
`identity list`, the D6-L-10 handoff vector, the agent-bus#12 clarifications, and store
format 2 with the minimal offline migrator and pre-migration snapshot (ARCH-12).

The mission has two halves:

1. **Contracts first (claimable now).** Five WPs extend `docs/design/slice-1-contracts` in
   place: one foundation WP owns every shared contract file (surfaces text, catalogue,
   common, input, store and operation schemas); three parallel WPs write the vectors, each in
   its own new suite file; one close-out WP owns the index, the supersessions, `freeze.md`,
   the frozen-id list and the README counts. They are written against slice-1 contracts plus
   mission A's CR-1 to CR-7.
2. **Implementation (needs "mission A merged").** Seven WPs build against those contracts:
   storage and codes first, then identity, governance, membership and messaging in parallel,
   then the api and CLI wiring, then the integration and hand-in WP that runs every CI vector
   and measures sizes.

**Two components will not fit their high estimate as currently measured** (see
[Size budget](#size-budget)): `storage` (1,151 of 1,160 used before the migrator) and `cli`
(3,026 of 3,200 used before nine new commands). Per the phase-5 brief this is reported to the
lead now; WP06 and WP11 must not start until the lead rules (recalibrate, or move code).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`, no toolchain line), standard library first.
**Primary Dependencies**: existing modules only (`go.etcd.io/bbolt` v1.4.3,
`santhosh-tekuri/jsonschema/v6` v6.0.3, `golang.org/x/sys`); no new module (NFR-005).
**Storage**: the bus root's `store.db` (bbolt), format 1 today; slice 2 raises it to 2.
Snapshots under `<root>/snapshots/` with a manifest (data model, Store layout).
**Testing**: `go test ./...`, `go vet ./...`, `gofmt -l`, offline
`go run ./cmd/contract-test validate docs/design/slice-1-contracts`, the managed vector run
`go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci
docs/design/slice-1-contracts` (mission A's CI job), and the size gate
`go test -run TestSizeGate ./internal/buildgate`.
**Target Platform**: Linux, macOS and Windows (CI matrix); Linux is the managed-vector
platform.
**Project Type**: single Go module (`cmd/`, `internal/`).
**Performance Goals**: suite under 5 minutes, slice-2 vectors add at most 60 s (NFR-003);
migration of 10,000 records under 30 s (NFR-006).
**Constraints**: mission-A precondition (C-002); in-place contract changes recorded in
`freeze.md` (C-001); existing runner (C-003); hygiene (C-004); component high estimates
(NFR-001).
**Scale/Scope**: 9 new operations (8 server, 1 local), 7 changed operations, 1 new code,
about 45 new vectors, 3 retired and replaced, 12 WPs.

## Charter Check

| Charter rule | How this plan meets it |
|---|---|
| P2 Contracts first | WP01 to WP05 land schemas, catalogue entries and vectors before any implementation WP starts (FR-001). |
| P3 One writer per piece of state | Programs, exceptions and approvals stay `governance`'s; intents and acknowledgements `membership`'s; lockouts and credentials `identity`'s; the format and journal `storage`'s. Republication crosses owners only through owner interfaces in one transaction. |
| P4 Explicit state machines | The join flow gains `offered` and `choosing_workspace` as the state machines already define; the `offered` cancel edge is added to the diagram (decision `offered_cancel`). |
| P5 Idempotent | Every new write is keyed; republication reuses the retry-key registry (XV-27). |
| P6 Honest results | `acknowledgement_required` only from writes and gates; display reads carry no caller-state label (agent-bus#12 item 6). |
| P11 Least privilege, secrets | `identity list` returns no hash; lockout is opaque; NFR-004. |
| P12 Few dependencies | No new module. |
| P15 Fix forward, every data change has a migration | Format 2 ships with its migrator and snapshot (FR-021, ARCH-12). |
| Lean rule | Provisional defaults for the three deferred questions; no speculative machinery (no operator route, no program conversations). |
| Public-repo hygiene | Placeholders only; hygiene check before every push. |

No violation. The size estimate is not a charter rule but a phase-5 Done criterion; its two
expected overruns are reported, not waived. Re-checked after Phase 1: unchanged.

## Engineering Alignment (inputs applied)

The brief and inputs answer the planning questions; no question was put to the user.

1. **Package in place** (`contract_package_location`). New suites:
   `join-workspace.json`, `session-offer.json`, `governance-republish.json`, `program.json`,
   `identity-lockout.json`, `identity-renew.json`, `store-migrate.json`. New schemas follow the
   slice-1 naming (`http/<op>.request|response`, `cli/<op>.response`,
   `store/<bucket>-<family>`). Changed schemas bump their `$id` version only when the change
   is breaking under the contract standard (a persisted record's shape, or a closed request
   enum that changes meaning); additive response members do not.
2. **Supersessions** (FR-020): `gov-publish-second`, `gov-publish-key-reuse` and
   `st-newer-format` are retired (removed from the package and the frozen-id list) and
   replaced by `gov-republish`, `gov-republish-key-reuse` and `st-newer-format-3`. The
   replacement ids are provisional names for WP05. `msg-operator-handoff` and
   `join-bad-params` stay unchanged.
3. **Format 2** (`store_format_change`, `migration_ownership`). The migrator converts format 1
   to 2 by stamping the new format and adding no record (every slice-1 record is valid at
   format 2; new families start empty; `membership/acknowledgements` keys keep scope
   `project`). Order: refuse while the server runs (store lock), snapshot with manifest and
   SHA-256, convert in one transaction, journal row in the same transaction. A failure before
   the transaction commits leaves the store and the snapshot as they were. Restore of the
   snapshot is a file copy with the server stopped; the operator command `controller restore`
   stays in slice 5.
4. **Republication transaction.** `governance publish` (revision > 1) writes the new revision
   and `policy_current`, then, through owner interfaces in the same store transaction, asks
   `membership` to mark affected acknowledgements `stale` and `messaging` to commit one
   `instruction_changed` system message per affected live session. "Affected" means every live
   session whose scope's digest changed.
5. **Gate placement.** `messaging` checks the acknowledgement state through `membership`'s
   read interface on `message send`, `message reply`, `work assign`, `work begin` and
   `work finish`, after authorization and before any write. Reads are not gated.
6. **Live-session acknowledgement.** `governance acknowledge` gains a session form (session
   and digest, or a program and its digest) beside the intent form. The intent form is
   unchanged.
7. **D6-L-10.** `messaging` resolves `role:operator` to the handoff before role lookup, so a
   project role named `operator` never receives it (already true in slice 1; the new vector
   pins it).
8. **Provisional defaults for deferred decisions** (replaced by the lead's ruling before the
   owning contract WP is approved): lockout 5 failures in 15 minutes per subject hash, locked
   15 minutes, counted on 401 only (`lockout_policy`); `identity configure` out
   (`identity_configure_scope`); programs without program conversations
   (`program_content_scope`).
9. **Harness.** No new harness action is expected: a format-1 store is written with
   `store_write` (`raw_text`), lockout windows use `set_time`, snapshot checks use
   `read_file`. If a vector needs more, its WP stops and a harness WP is added (C-003).

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-2-join-governance-01M8M6G0/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── slice-2-surfaces.md     # operation and code list the contract WPs turn into schemas
├── checklists/requirements.md
├── decisions/
└── tasks.md                    # /spec-kitty.tasks output, not created here
```

### Source Code (repository root)

```
docs/design/slice-1-contracts/  # WP01 shared files; WP02-WP04 new suites; WP05 index, supersessions, freeze
docs/design/state-machines.md   # WP01: the offered cancel edge
internal/contracttest/gates/testdata/frozen-vector-ids.txt   # WP05 only
internal/contract/              # WP06: acknowledgement_required code
internal/storage/               # WP06: format 2, families, migrator, snapshot
internal/identity/              # WP07
internal/governance/            # WP08
internal/membership/            # WP09
internal/messaging/             # WP10
internal/api/, internal/cli/, cmd/agent-bus/   # WP11
internal/buildgate/, .github/workflows/        # WP12
```

**Structure Decision**: mission A's component packages, one owner WP per package; no new
package.

## Work package split (input for /spec-kitty.tasks)

### Shared-file rule

Every file has one owning WP, and parallel WPs never share a file. The shared contract files
go to WP01 (writing) and WP05 (closing): `surfaces.md`, `catalogue.json`, `README.md`,
`common.schema.json` and every schema are WP01's; `contract-tests.md`, `freeze.md`, the
frozen-id list and the edits to existing vector files (`governance.json`,
`store-reopen.json`) are WP05's. Route and command tables (`internal/api/routes.go`,
`internal/cli/commands.go`) are WP11's. Size budgets and CI are WP12's.

### WP table

| WP | Title | Owned files | Depends on | Needs "mission A merged" |
|---|---|---|---|---|
| WP01 | Contract foundation | `docs/design/slice-1-contracts/surfaces.md` (new slice-2 sections; the changed join, governance, identity and stored-records text; agent-bus#12 items 1 to 6), `catalogue.json` (`acknowledgement_required`), `README.md`, `schemas/**` (new http and cli schemas for 9 operations; changed `session.join`, `governance.publish`, `governance.acknowledge` schemas; `common.schema.json` intent states and choices; `inputs/governance-export` v2 with exceptions and program directives; store schemas for format 2 and the 3 new families), `docs/design/state-machines.md` (offered cancel edge) | none | no |
| WP02 | Join and session vectors | `vectors/join-workspace.json`, `vectors/session-offer.json`, any new fixture file they need (`vectors/fixtures/workspace.json`) | WP01 | no |
| WP03 | Governance, program and handoff vectors | `vectors/governance-republish.json`, `vectors/program.json` (including the D6-L-10 `operator`-role vector and the `acknowledgement_required` gate vectors) | WP01 | no |
| WP04 | Identity and store vectors | `vectors/identity-lockout.json`, `vectors/identity-renew.json` (renew, list, the agent-bus#12 item 1 rotation vector), `vectors/store-migrate.json` | WP01 | no |
| WP05 | Contract close-out | `contract-tests.md` (index rows for every new vector), `vectors/governance.json` and `vectors/store-reopen.json` (retire and replace the 3 superseded vectors), `freeze.md` (new "Slice-2 contract changes" section with every change and reason), `internal/contracttest/gates/testdata/frozen-vector-ids.txt` | WP02, WP03, WP04 | no |
| WP06 | Storage format 2, codes, migrator | `internal/storage/**` (families for the new records, format 2, migration core, snapshot), `internal/contract/**` (the new code and catalogue embedding) | WP05; mission A; size ruling | yes |
| WP07 | Identity: lockout, renew, list | `internal/identity/**` | WP06 | yes |
| WP08 | Governance: republication, programs, exceptions, inspect, status | `internal/governance/**` | WP06 | yes |
| WP09 | Membership: offer, cancel, workspace choice, stale and program acknowledgements | `internal/membership/**` | WP06 | yes |
| WP10 | Messaging: acknowledgement gate, `instruction_changed`, operator handoff | `internal/messaging/**` | WP06 | yes |
| WP11 | API and CLI wiring | `internal/api/**`, `internal/cli/**`, `cmd/agent-bus/**` | WP07, WP08, WP09, WP10; size ruling | yes |
| WP12 | Integration, size and hand-in | `internal/buildgate/**` (budgets change only after a lead ruling), `.github/workflows/**`, hand-in record | WP11 | yes |

### Dependencies tests need (dependency gaps)

- WP02, WP03 and WP04 tests read WP01's schemas, catalogue and fixtures. Their gate is
  instance validation of their own files (`contract-test validate --files <file>`), because
  the index rows land in WP05.
- WP05's full `validate` and the frozen-id gate read WP01 to WP04.
- WP06's tests read WP01's store schemas (strict decoding); WP06 unit tests build format-1
  stores in code. The `store-migrate` vectors run in WP12.
- WP07 to WP10 unit tests read WP06's family shapes and the `acknowledgement_required`
  constant. WP08's republication test needs WP09's stale-marking and WP10's system-message
  interfaces: WP08 defines both interfaces in its own package and tests with fakes; WP11
  wires the real ones.
- WP11's route and CLI tests read every server WP and the WP01 schemas.
- WP12 runs every vector, so it reads WP01 to WP11; the vector gate also needs mission A's
  `internal/buildgate/vectorgate`.

### Waves

1. Now: WP01.
2. Now, parallel: WP02, WP03, WP04.
3. Now: WP05. Contracts complete; reported to the lead.
4. After mission A merges and the lead says so, and after the size ruling: merge `main` into
   the mission branch (merge, never rebase), then WP06.
5. Parallel: WP07, WP08, WP09, WP10.
6. WP11, then WP12.

### Per-WP gate

`go vet ./...`, `go test ./...`, `gofmt -l`, offline validate (contract WPs with the files
rule above), the size gate for the touched component, and `go run ./cmd/hygiene` before push.
Per-WP review by a model of the other vendor at the implementer's tier or higher (charter §5).

## Size budget

Measured on mission A's lane-o (the whole slice-1 product, not yet merged), by its
`TestSizeGate` rule (non-test `.go` lines). Additions are this plan's estimates.

| Component | Now | Slice-2 addition (est.) | Expected | High estimate | Fits? |
|---|---|---|---|---|---|
| api | 1,086 | 150 | 1,236 | 1,500 | yes |
| storage | 1,151 | 400 (migrator 220, snapshot 120, families 60) | 1,551 | 1,160 | **no, about 390 over** |
| identity | 578 | 300 | 878 | 1,700 | yes |
| governance | 588 | 600 | 1,188 | 1,600 | yes |
| membership | 1,823 | 600 | 2,423 | 3,200 | yes |
| messaging | 1,796 | 120 | 1,916 | 3,200 | yes |
| cli | 3,026 | 350 (9 commands) | 3,376 | 3,200 | **no, about 180 over** |
| contract | 1,064 | 20 | 1,084 | 1,100 | yes, tight |
| other components | unchanged | 0 | | | yes |
| Product total | about 15,200 | about 2,540 | about 17,750 | 30,000 cap | yes |

`storage`'s 1,160 is the store design's reconciled high (data model M12), which predates any
migrator. The target design's `storage` band (700 to 2,600) and the 30,000 total have room;
the lead decides whether to recalibrate `storage` and `cli` from slice 1's measured sizes
(target design, Result and disposition item 3) or to move code.

## Implementation Concern Map

### IC-01 — Contract package for slice 2

- **Purpose**: write every slice-2 schema, catalogue entry, surfaces section and vector, and
  record the supersessions, before code.
- **Relevant requirements**: FR-001, FR-017 to FR-020; SC-001.
- **Affected surfaces**: `docs/design/slice-1-contracts/**`, `docs/design/state-machines.md`,
  `internal/contracttest/gates/testdata/frozen-vector-ids.txt`.
- **Sequencing/depends-on**: none.
- **Risks**: mission A also edits `surfaces.md`, `freeze.md`, `README.md`,
  `contract-tests.md`, `common.schema.json`, three vector files and the frozen-id list; the
  merge of `main` after mission A lands will conflict there. Keep slice-2 text in new
  sections, and reconcile in that merge.

### IC-02 — Store format 2 and the minimal migrator

- **Purpose**: ARCH-12: format 2, offline migration with snapshot and journal.
- **Relevant requirements**: FR-021; NFR-006; SC-004.
- **Affected surfaces**: `internal/storage`, `internal/contract`, the `controller migrate`
  command.
- **Sequencing/depends-on**: IC-01.
- **Risks**: storage size (above); slice 5's own migration must use format 3.

### IC-03 — Join flow completion

- **Purpose**: offers, workspace choice and approval, cancel.
- **Relevant requirements**: FR-002 to FR-005.
- **Affected surfaces**: `internal/membership`, `internal/governance` (workspace approvals).
- **Sequencing/depends-on**: IC-02.
- **Risks**: menu stability on a rejoin (agent-bus#12 item 4) and intent supersession (item
  5) must hold with the new states.

### IC-04 — Republication and acknowledgement standing

- **Purpose**: later revisions, stale acknowledgements, `instruction_changed`, the gate,
  re-acknowledgement, inspect and status, exceptions, programs.
- **Relevant requirements**: FR-006 to FR-013; SC-003.
- **Affected surfaces**: `internal/governance`, `internal/membership`, `internal/messaging`.
- **Sequencing/depends-on**: IC-02.
- **Risks**: a three-owner transaction; owner interfaces only (P3).

### IC-05 — Identity hardening

- **Purpose**: lockout, renew, list.
- **Relevant requirements**: FR-014 to FR-016; NFR-004.
- **Affected surfaces**: `internal/identity`, `internal/api` (the lockout check runs before
  verification).
- **Sequencing/depends-on**: IC-02.
- **Risks**: the lockout values are a deferred decision.

### IC-06 — Wiring, integration and hand-in

- **Purpose**: routes and commands, every CI vector green, sizes measured, CI on three OSes,
  hand-in.
- **Relevant requirements**: FR-022; NFR-001 to NFR-003; SC-002, SC-005, SC-006.
- **Affected surfaces**: `internal/api`, `internal/cli`, `cmd/agent-bus`, `internal/buildgate`,
  `.github/workflows`.
- **Sequencing/depends-on**: IC-03, IC-04, IC-05.
- **Risks**: cli size (above).

## Hand-in content (planned)

The PR into `main`; the done table (slice plan Done line, slice-1 vectors still passing except
the superseded, each new code with vectors, CI on three OSes, sizes), each with evidence; the
measured size per component against its high estimate; the contract changes with reasons (from
`freeze.md`); vector counts: new (about 45), superseded (3), still passing (211 of mission A's
214, or the count after the merge); the Spec Kitty findings.

## Risks

| Risk | Handling |
|---|---|
| `storage` and `cli` over their high estimates | Reported now; WP06 and WP11 wait for the lead's ruling. |
| Conflicts with mission A's contract edits | New sections; reconcile in the post-merge of `main` (merge, not rebase). |
| Slice 5 also planned format 2 | The lead tells worker B that slice 5 uses format 3. |
| Deferred decisions change a contract | Provisional defaults; each owning contract WP waits for the ruling before approval. |
| A vector needs a new harness action | The vector WP stops; a harness WP is added (C-003). |
