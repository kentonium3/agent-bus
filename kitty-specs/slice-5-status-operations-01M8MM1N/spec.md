# Mission Specification: Slice 5 status and operations

**Mission Branch**: `kitty/mission-slice-5-status-operations-01M8MM1N` (coordination branch; consolidates into `feat/slice-5-status-operations`)
**Created**: 2026-11-29
**Status**: Draft (base commit 8df45d9f, the migrate seam's merge into `main`, kentonium3/agent-bus#23)
**Input**: The phase-5 mission input for `slice-5-status-operations`, the lead's rulings of 2026-11-29 on the
migration framework and the scope split, and the migrate seam interface as agreed with the slice-2 mission
(amendments A1 to A5) and as merged in kentonium3/agent-bus#23.

## Intent Summary

- **Primary actor.** The bus operator. They run one bus root and need to see its health, back it up,
  restore it and keep its store from growing without bound. Agents (lead and workers) are secondary actors:
  their pending work must stay intact through a restore and must not sit unnoticed.
- **Trigger.** Slice 1 ships a running server with no status read, no counters, no structured logs, no
  snapshot or restore, and a store that only grows. The migration framework (format record, step registry,
  offline migrator, pre-migration snapshot) lands in `main` as a seam owned by slice 2. Slice 5 builds the
  operator surfaces on top of it.
- **Outcome.** `controller status` and one server-rendered status page report the server, the store, each
  component's heartbeat, the counters, every record family, the retention rules and any delivery that has
  sat pending. The server writes one structured log line per event. `controller snapshot` takes an online,
  consistent copy through the server. `controller restore` puts a verified snapshot back as an identity
  epoch reset: every bearer and registration key is invalidated, all open work is stalled for the lead, and
  a fresh operator credential is minted. `controller compact` rewrites the store compactly. Stated retention
  rules delete only records past their stated age. `controller migrate` plans, reports and reads its
  journal. Strict reopen has a measured time at the stated population.
- **Invariant.** A restore never doubles work: after it, no open work is offered again (9.5). A restore
  loses everything written after its snapshot and all live membership (charter item 15) but never regresses
  security: after it, no pre-restore bearer or registration key works. A restore never activates a snapshot
  of another bus (hat and origin), one without a manifest, or bytes that differ from the manifest in hash,
  format, generation or last sequence. A retention rule deletes nothing younger than its stated age, never a
  receipt whose effect survives, and strict reopen still decodes every remaining record.
- **Boundary.** Slice 5 does not change the store format. It adds no format-3 step, no migration vectors
  and no format-related supersession of `st-older-format` or `st-newer-format`. Those are slice 5b
  (deferred below). It does not change the migrate seam's interface. It changes no frozen slice-1 vector.

## Discovery answers (from the mission input; recorded per the specify runbook)

| Question | Answer | Source |
|---|---|---|
| Mission type | software-dev | mission input header |
| What is built | the slice-5 surfaces listed in Scope, contracts first, then implementation | mission input 1, 2 |
| Format 2 and the migrator | owned by slice 2 as a seam in `main`; slice 5 builds against it | lead ruling 2026-11-29 |
| Format 3 | slice 5b, a later follow-up mission | lead ruling 2026-11-29 (scope split) |
| `controller migrate` | one command; the seam ships it minimal; slice 5 extends it with planning, reporting and the journal read | lead ruling (b); seam amendments |
| Restore | slice 5 owns `controller restore` and the restore rehearsal with outstanding deliveries | lead ruling (c) |
| Retention | binding slice-plan retention requirement: rules with values, compaction or snapshot-and-rewrite, a past-age-only deletion vector | slice plan, Slice 5 |
| Reopen time | binding OI-56: measured at a stated population and recorded as the pass criterion | slice plan, freeze.md OI-56 |
| kentonium3/agent-bus#12 | item 7 only (stalled pending delivery); item 6 belongs to slice 2 | mission input 2 |
| kentonium3/agent-bus#17 | N2 and N3 only where slice 5 touches those packages; it does not (see plan) | mission input 3 |
| Size | each component within its buildgate high; storage gate 2,600 from phase 5 | mission input 2; lead size update |
| Platforms | CI green on Linux, macOS and Windows | mission input 2 |
| Modules | the binary links only bbolt and golang.org/x/sys | mission input 6 |
| Workflow rules | the ten binding rules of mission input 4; the plan checks each | mission input 4 |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - The operator reads the bus's health (Priority: P1)

The operator runs `agent-bus controller status --root R` (or opens the status page with the operator
bearer) and sees: server version, start time and readiness; store format, binary format, generation, file
size, the last strict-reopen time and the migration journal; each server component's last heartbeat,
interval and freshness; every counter; every record family with its owner, record count and the read that
exposes it; each retention rule with its age, last run and deletions; and the sessions with deliveries
pending past the stated threshold.

**Why this priority**: every other operator action starts from this read, and principle 9.7 needs a read
for every record family.

**Independent Test**: start a `team` fixture, call `controller.status` with the operator bearer, validate
the result against `cli.controller.status.response`, and check that a non-operator bearer gets the opaque
`unauthenticated` or `forbidden` (catalogue rules, unchanged).

**Acceptance Scenarios**:

1. **Given** a running bus, **When** the operator reads status, **Then** the result validates, names no
   filesystem path, and lists every registered family exactly once.
2. **Given** a component whose heartbeat stopped for more than three intervals, **When** status is read,
   **Then** that component reads `stale`; a component never observed reads `unknown`, never `ok`.
3. **Given** a delivery pending longer than 300 s for a live session, **When** status is
   read, **Then** that session is listed with the count and the oldest pending time, with no message
   content (kentonium3/agent-bus#12 item 7).
4. **Given** the status page, **When** it is fetched with the operator bearer, **Then** it is plain HTML
   rendered from the same result as `controller.status`, with no path, bearer or message body.

### User Story 2 - The operator snapshots, compacts and restores the store (Priority: P1)

The operator runs `controller snapshot` against the running server and gets a manifest. With the server
stopped, `controller compact` rewrites the store compactly without changing any record, and `controller
restore --snapshot <name> --confirm <digest>` activates a verified snapshot as an identity epoch reset, then
follows the post-restore runbook.

**Why this priority**: storage requirement 7, lead rulings (c) and 21:21Z, data-model CR-17 (a restore never
undoes a revocation).

**Independent Test**: the restore rehearsals (plan, "Restore: an identity epoch reset").

**Acceptance Scenarios**:

1. **Given** a running server, **When** `controller snapshot` runs, **Then** the server takes it outside any
   write transaction, publishes it and its manifest (`format_version`, `generation`, `last_sequence`,
   `sha256`, `taken_at`, `hat`, `origin`) durably, and the generation is unchanged.
2. **Given** a running server, **When** restore or compact runs, **Then** it is refused `busy` at once.
3. **Given** a snapshot without a manifest, with a changed byte, whose decoded store disagrees with its
   manifest, of another hat or origin than the root, at another format, or not owner-only, **When** restore
   runs, **Then** it is refused as the plan's table states and `store.db` is byte-for-byte unchanged.
4. **Given** a store with freed pages, **When** `controller compact` runs, **Then** the file is strictly
   smaller, the content digest is equal and the generation is unchanged.
5. **Given** a restore, **Then** every pre-restore base, session and operator bearer fails, every
   registration key fails, and a revocation made after the snapshot still holds.
6. **Given** a snapshot holding an untouched outstanding assignment, **When** it is restored, **Then** the same
   delivery id, effect key and single obligation survive, the delivery is `stalled` by rule `restore`, it is
   not offered, and the next lead session receives its alert.
7. **Given** an assignment finished at a counting destination after the snapshot, **When** the snapshot is
   restored and the runbook followed, **Then** the destination's effect count stays one.
8. **Given** a restore, **When** the operator uses the new `operator.bearer`, **Then** it can issue a
   registration key (`rs-operator-after-restore`); the secret was never printed.
9. **Given** an unsettled pre-restore attempt, **When** it is replayed after re-registration, **Then** it
   creates no work.

### User Story 3 - Retention keeps the store bounded (Priority: P1)

The server applies stated retention rules on a timer. Snapshot-then-restore rewrites the store into a
compact file, which is the store's compaction.

**Why this priority**: the binding slice-plan retention requirement; slice 7 imports history on top, so it lands before slice 7.

**Independent Test**: the retention vector: with the server stopped, aged receipts and observations are
seeded through `store_write` timestamps on both sides of each rule's age (60 s margins); the server starts;
the harness waits for each `retention.<rule>` counter; then stop and strict reopen: only eligible records
past their age are gone and every survivor decodes. Exact boundaries (age − 1 ms, age, age + 1 ms) are unit
tests with a fake clock.

**Acceptance Scenarios**:

1. **Given** records one second younger and one second older than a rule's age, **When** the rule runs,
   **Then** only the older record is deleted.
2. **Given** any retention run, **When** the server restarts, **Then** strict reopen succeeds.
3. **Given** a store with freed pages, **When** the operator runs `controller compact`, **Then** the new
   file is strictly smaller and the content digest (records and indexes) is equal.
4. **Given** a live session's observation receipt older than 24 h, **When** the session reuses that
   observation id with a changed body, **Then** the result is still `retry_key_reused`.

### User Story 4 - The operator plans and audits a migration (Priority: P2)

`controller migrate --plan` lists the pending steps from the store's format to the binary's without
changing anything. `controller migrate` reports each applied step with generations before and after.
`controller migrate --journal` (and `controller status`) reads `storage/migrations`.

**Why this priority**: lead ruling (b) and the seam amendments put the extension in slice 5; the actual
format-3 step is slice 5b.

**Independent Test**: the plan logic lists pending steps for a given store format and step list (a store
at the binary's format plans `unchanged`); the run path returns the seam's step report; the journal read
returns one row per stored journal row. Applying a real step end to end is slice 5b, since the merged seam
has no step above format 1 that a test outside its package can apply (plan S-10).

**Acceptance Scenarios**:

1. **Given** a store at the binary's format, **When** `--plan` runs, **Then** it returns `unchanged` with no
   steps.
2. **Given** a migrated store, **When** the journal is read, **Then** each stored row validates against
   `store.storage.migrations:1`, each returned row validates against the `controller.migrate` response
   schema, and both match the step report.

### User Story 5 - The server writes structured logs and counters (Priority: P2)

`controller run` writes one JSON line per event to stderr: start, ready, each request's outcome, each rule
application, each retention run and shutdown. Counters persist in `status/counters`.

**Independent Test**: run the server under the harness, issue one ok and one refused request, and check
that every stderr line validates against the log line schema and that no line contains a bearer, a retry
key, a request value or a path.

### Edge Cases

- A snapshot requested twice with the same bytes returns the existing manifest; snapshot names carry a
  content-hash prefix (CR-S5-6), and backups are unique by exclusive create.
- Restore of a snapshot at an older format: `migration_required`. Activating one (migrate the snapshot,
  then restore) is slice 5b.
- A heartbeat persisted to the store would advance the generation; heartbeats are therefore in memory.
- A counter flush rides on a generation that advanced anyway, so an idle store keeps its generation;
  read-only counts survive a graceful restart through an owner-only carry file outside the store.
- A retention run that finds nothing writes nothing (no generation change).
- Only receipts of ended sessions are deleted; an ended session's bearer is refused before the registry is
  read, so a deleted receipt can never be replayed against.
- A crash during restore leaves either the old or the new `store.db`; re-running the same restore completes
  it (with a new `--confirm` digest if `store.db` was already replaced). Mail addressed to pre-restore sessions is lost (accepted data loss); open work survives as stalled.
- A carry-file batch is applied exactly once, on either side of a crash.
## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Contracts first | As a maintainer, I want slice 5's contracts (schemas, vectors, surface text, test index) to land first, in `docs/design/slice-5-contracts/`, validate with `contract-test validate`, and sit inside every contract gate (CI validate step, vectorgate selection, frozen-id check). | High | Open | [build] | no — validate fails on a package with no vectors; the frozen-id check fails if a slice-5 vector and its index row are removed together |
| FR-002 | controller.status | As the operator, I want `controller.status` (GET, operator bearer) to return the server, store, components, counters, families, retention, migrations, sessions and stalled-pending sections defined in its schema. | High | Open | [build] | no — the status vectors fail against the slice-1 binary (no route) |
| FR-003 | Every family has a read | As the operator, I want every registered family in `controller.status` with owner, record count and its read; record families also readable as common-field metadata, paged by id (`--family F --after ID --limit N`, N ≤ 100); index families counted, never listed; no hash, raw key or value exposed. | High | Open | [build] | no — a page-two read of `messaging/messages` and a refused index-family listing |
| FR-004 | Status page | As the operator, I want one status page, `GET /`, operator bearer: invalid bearer 401 opaque, valid other kind 403 `forbidden` (`capability` `operator`), as JSON routes; on success plain HTML from the same result. | High | Open | [build] | no — the page vectors assert 401, 403 and the rendered sections |
| FR-005 | Heartbeats | As the operator, I want heartbeats for `api`, `sweeper` and `maintenance` that record completed work and its outcome, with states `fresh`, `failing`, `stale`, `unknown`, kept in memory (CR-S5-2). | High | Open | [build] | no — a never-observed component reads `unknown`, a stopped one `stale`, an error outcome `failing` |
| FR-006 | Counters | As the operator, I want counters (`server.starts`, `requests.<status>` for the catalogue statuses, `codes.<code>`, `retention.<rule>`, `snapshots.taken`, `beats.<component>.failures`) persisted in `status/counters` by piggyback flush, with read-only counts surviving a graceful restart via an owner-only carry file. | High | Open | [build] | no — a restart test reads the carried counts; a crash test shows a batch applied exactly once |
| FR-007 | Structured logs | As the operator, I want one structured log line per event on `controller run`'s stderr (CR-S5-5), valid against `local.log-line:1`, with registered values only, including transport errors, panics and early refusals; never a secret, key, request value or path. | High | Open | [build] | no — every captured line validates and no line carries a secret marker |
| FR-008 | Online snapshot | As the operator, I want `controller.snapshot` (POST, operator bearer, unkeyed) authorized in a short read transaction and then taken by `SnapshotStore` outside it, with the generation unchanged. | High | Open | [build] | no — the snapshot vector asserts a manifest and an unchanged generation; a concurrent writer test attributes the increment |
| FR-009 | Restore safety | As the operator, I want `controller restore` (local, holding `LockRoot`) to pin, hash and strictly open one candidate; cross-check every manifest member and the root; require `--confirm <digest>`; keep a unique backup; replace atomically; and be re-runnable after a crash. | High | Open | [build] | no — one refusal test per mismatch, each leaving `store.db` byte-for-byte unchanged |
| FR-010 | Restore is an identity epoch reset | As the operator, I want restore to run, in one candidate transaction by rule `restore`: every base, session and operator credential and every registration key revoked; every non-terminal session retired; every open obligation's delivery stalled (alert raised); a fresh operator credential minted, its secret written only to `operator.bearer`. | High | Open | [build] | no — `rs-operator-after-restore` and the restore rehearsals |
| FR-011 | Compaction | As the operator, I want `controller compact` (local, holding `LockRoot`) to rewrite the store with `bbolt.Compact`, check the content digest, keep a backup and replace atomically, writing no record. | High | Open | [build] | no — a fixture with freed pages becomes strictly smaller with an equal digest |
| FR-012 | Retention rules | As the operator, I want retention rules with values: `superseded_observation` (an ended session's observation and its receipt, 7 days), `replay_receipt` (a receipt of a non-stored observation of an ended session, 24 h), `settled_reservation` (an ended session's `session.refresh` receipt, 7 days); receipts whose effect survives are kept, and every other receipt is kept with its missing datum named. | High | Open | [build] | no — the retention vector deletes only past-age eligible records; same-fixture survivors are asserted present |
| FR-013 | Retention timing | As the operator, I want retention's first pass 5 s after ready, then every 600 s; one transaction per rule with its deletion counter; a log line after commit; no write when nothing qualifies. | High | Open | [build] | no — fake-clock unit tests at the boundaries; an idle run leaves the generation unchanged |
| FR-014 | Post-restore runbook | As the operator, I want the post-restore runbook (re-provision the operator, re-register agents, reconcile or reassign stalled work, discard old attempts) in the mission's quickstart. | Medium | Open | [build] | no — the live check follows it through issuing one key with the new operator bearer |
| FR-015 | Migrate extension | As the operator, I want `controller migrate` to gain `--plan`, a step report with generations, and `--journal` (the `storage/migrations` rows, projected without the snapshot path), still one command. | Medium | Open | [build] | no — the plan logic lists the steps of a given step list above a given format, the journal read returns seeded rows, and the `--plan`/`--journal` vectors fail against the seam's minimal command (plan S-10) |
| FR-016 | OI-56 reopen time | As the maintainer, I want OI-56 measured at 50 sessions, 5,000 messages, 500 obligations and 100 observations: the complete `storage.Open` on the stopped store under 1 s on Linux CI; counts, time and runner class recorded; `controller.status` measured at the same population. | High | Open | [build] | no — the measurement test fails over 1 s and records its values in the vector report |
| FR-017 | Stalled pending delivery (kentonium3/agent-bus#12 item 7) | As a lead, I want a delivery whose consumption is `pending` for more than 300 s since it last became `pending`, addressed to an `idle` or `working` session, listed by session with count and oldest time, regardless of the handover facet. | Medium | Open | [build] | no — tests at the threshold ±1 s, for both live states and after a handover |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gates | Each component stays within its buildgate high (status 1,600; storage 2,600; install 5,200; cli 3,700 (D-3); api 1,500; platform 1,140; messaging 3,200; membership 3,200; contract 1,100); `TestSizeGate` passes with 0 components over. If one will not fit, stop and report. | Maintainability | High | Open |
| NFR-002 | Linked modules | The binary links exactly 2 external modules, `go.etcd.io/bbolt` and `golang.org/x/sys`; no JSON Schema engine in the binary (`TestLinkedModules`). | Security | High | Open |
| NFR-003 | Platforms | CI green on 3 platforms (Linux, macOS, Windows); 100% of slice-1 vectors still pass. | Reliability | High | Open |
| NFR-004 | Status read cost | Status reads write 0 records; `controller.status` completes within 1 s at the OI-56 population. | Performance | High | Open |
| NFR-005 | Strict reopen time | Strict reopen at the OI-56 population completes in under 1 s on the Linux CI runner (lead ruling). | Performance | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Toolchain | Go `GOTOOLCHAIN=go1.27.4`. | Technical | High | Open |
| C-002 | Seam unchanged | The migrate seam's exported interface (kentonium3/agent-bus#23) is used as merged and not changed; the only addition is a new file `internal/storage/migrate/snapshot_read.go` (lead ruling 21:37Z). | Technical | High | Open |
| C-003 | Frozen contracts | No frozen slice-1 vector, schema or catalogue entry changes. Shared contract files get only slice-5 appended sections or rows, with one owner at a time; no in-place edit of `common.schema.json`, `envelope.schema.json`, an existing catalogue entry or existing `surfaces.md` wording (lead ruling 21:38Z). | Technical | High | Open |
| C-004 | Public hygiene | Public repository hygiene: vector ids, R<n>-<k> ids, operation names and repo paths only; issues repo-qualified. | Regulatory | High | Open |
| C-005 | Mission state | spec-kitty owns mission state; nothing here stores it. | Business | Medium | Open |

### Key Entities

- **Status result**: the `controller.status` data; computed, not stored.
- **Snapshot and manifest**: files in `<root>/snapshots/`, made by the seam; the manifest type is the
  seam's exported `Manifest`.
- **Counter**: `status/counters` record (`store.status.counters:1`, frozen schema, real rows from slice 5).
- **Migration journal row**: `storage/migrations` (`store.storage.migrations:1`), written by the seam.
- **Log line**: one JSON object per line on stderr; schema `local.log-line:1`.
- **Root lock**: `<root>/store.lock`, the seam's `storage.LockRoot`, taken first by every store opener.
- **Counters carry file**: `<root>/counters.carry.json`, owner-only, one batch with an id.
- **Retention rule**: a named rule with an age, applied on the maintenance tick.

## Deferred to slice 5b (with reasons)

| Item | Reason |
|---|---|
| The format-3 Step | lead scope split: format 2 must merge first; slice 5 needs no format change |
| The migration's positive and negative vectors | they need a real step |
| The migration half of the rollback rehearsal | it needs a real step |
| `st-older-format` / `st-newer-format` positive migration path (supersession) | it needs a real step and the slice-2 format |
| Expiry of receipts other than the three rules | the reservation's scope principal is stored only inside its hash (missing datum) |
| Restoring an older-format snapshot | needs a real migration step |
| A stored identity epoch member in `storage/meta` (CR-S5-7) | a format change; slice 5 realizes the epoch by revoking every credential |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The slice-5 contract package validates with 0 findings (`go run ./cmd/contract-test validate docs/design/slice-5-contracts` exits 0). — [build] · no-op passable: no
- **SC-002**: 100% of slice-5 CI vectors pass against the built binary, and 100% of slice-1 CI vectors still pass (vectorgate `--require-zero-gaps`). — [build] · no-op passable: no
- **SC-003**: The restore rehearsals pass on all 3 CI platforms (Linux, macOS, Windows). — [build] · no-op passable: no
- **SC-004**: The retention vector deletes 0 records younger than their stated age and strict reopen decodes 100% of the remaining records. — [build] · no-op passable: no
- **SC-005**: The OI-56 measurement is recorded with its population, time and runner class and is under 1 s. — [build] · no-op passable: no
- **SC-006**: `TestSizeGate`, `TestLinkedModules` and `TestImportGraph` pass with 0 failures. — [ratchet] · no-op passable: yes — paired with the new code's own tests, which a do-nothing change fails

## Assumptions

- The migrate seam in `main` (8df45d9f, kentonium3/agent-bus#23) matches the agreed interface with
  amendments A1 to A5; slice 5's API review approved it. The plan records each place where the merged code
  differs from the draft's provisional reading.
- The seam exports `SnapshotStore(*storage.Store, dest)` for the server (ruling 20:45Z).
- The seam provides `storage.LockRoot` and content-hash snapshot names (ruling 21:09Z).
- The harness clock offset (`offset_seconds`) and server stop/start actions are usable for slice-5 vectors.
