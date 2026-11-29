# Implementation Plan: Slice 5 status and operations

**Branch**: `feat/slice-5-status-operations` (coordination branch `kitty/mission-slice-5-status-operations-01M8MM1N`)
**Date**: 2026-11-29 (round-1 revision, final fold and seam reconciliation the same day) | **Spec**: [spec.md](spec.md) |
**Status**: final; base = 8df45d9f, the migrate seam's merge into `main` (kentonium3/agent-bus#23)
**Author**: Claude Opus 5.5 (design author, charter §5). Post-plan review: Codex gpt-6.2-astra, two rounds
(cap reached); the restore WP (WP14) gets one extra Codex astra review (lead ruling 21:21Z).

## Summary

Slice 5 adds the operator's view and the store's upkeep to the slice-1 server: `controller status` and a
status page, heartbeats, counters, structured logs, an online snapshot through the server, an offline
**restore that is an identity epoch reset** (every bearer and registration key is invalidated, all open work
is stalled and the lead alerted, and a fresh operator credential is minted), a separate offline
`controller compact`, three retention rules with stated ages, the `controller migrate` extension (plan,
report, journal read) and a measured strict reopen (OI-56). Contracts come first in
`docs/design/slice-5-contracts/`. The store format does not change; the format-3 step and the migration
vectors are slice 5b.

**Seam reconciled.** The seam merged at 8df45d9f. Every call into `internal/storage/migrate` and
`storage.LockRoot` was re-checked against the merged code at mission create; the section "Seam
reconciliation (8df45d9f)" lists each difference from the provisional reading and its fix. WP01 re-checks
the signatures once more at its claim.

## Technical Context

**Language/Version**: Go, `GOTOOLCHAIN=go1.27.4`
**Primary Dependencies**: `go.etcd.io/bbolt`, `golang.org/x/sys` (the only modules the binary links)
**Storage**: one bbolt store file per bus root (`<root>/store.db`), the seam's `store.lock` and `snapshots/`
**Testing**: `go test` per package; the contract-test runner and vectorgate against the built binary; e2e rehearsals
**Target Platform**: Linux, macOS and Windows (CI on all three)
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: strict reopen and `controller.status` each under 1 s at the OI-56 population on Linux CI
**Constraints**: buildgate size highs per component (cli 3,700 shared); no new modules; public-repo hygiene
**Scale/Scope**: OI-56 population: 50 sessions, 5,000 messages, 500 obligations, 100 observations; 19 WPs

| Item | Value |
|---|---|
| Language | Go, `GOTOOLCHAIN=go1.27.4` |
| Modules in the binary | `go.etcd.io/bbolt`, `golang.org/x/sys` only (`TestLinkedModules`) |
| Test-only | the contract-test runner and its JSON Schema validator |
| Store files | `<root>/store.db`; `<root>/store.lock` (the seam's `LockRoot`); `<root>/snapshots/` |
| Platforms | Linux, macOS, Windows CI |
| Sizes at main 8df45d9f (measured, `TestSizeGate`) | storage 2,022 (incl. the seam); status 280; api 1,257 (incl. `api/op`); cli 3,655 (incl. `cmd/agent-bus`); install 673; platform 910; identity 578; membership 1,845; messaging 1,806; manager 491; contract 1,087 (incl. `core`) |
| Seam | merged: `internal/storage/migrate` (about 410 lines) and `storage.LockRoot`, both under storage; its cli wiring (5 lines) is in the 3,655 |

## Charter Check

- 9.2 contracts before code: WP01 to WP04 precede every product WP.
- 9.3 one writer: each record is written by its owner's code; the restore reset runs each owner's own
  function inside one transaction on the candidate store; `storage` alone opens the store file (the server,
  or one offline maintenance command holding `LockRoot`, CR-S5-1).
- 9.5 no doubled work: after a restore no open work is offered again; it is stalled and reconciled (AP-1).
- 9.6 unknown is never false: heartbeats `unknown` until observed, `failing` on an error outcome.
- 9.7 every family has a read: domain reads plus the metadata read.
- 9.11 secrets: no log line, status field, page or command output carries a bearer, hash, retry key,
  body or path; the new operator secret is written to its file only, never printed.
- Charter item 15 (fix forward): a restore loses everything after the snapshot and all live membership;
  it never regresses security (lead 20:56Z, 21:21Z).

## Engineering Alignment (lead rulings, 2026-11-29)

1. One migration framework, owned by slice 2, landed first as a seam PR; it also provides `LockRoot`
   (non-blocking, `ErrServerRunning` when held, taken first by every opener) and content-hash snapshot
   names (CR-S5-6, approved).
2. The online snapshot goes through the server (`SnapshotStore`); offline use only with the server stopped.
3. `controller migrate`: one command; slice 5 extends it with one sanctioned edit (WP15).
4. Shared contract files: the first to start a contract WP on a file owns it until that PR merges; each
   mission appends only its own section and rows; the second to merge reconciles on its feature branch.
5. Storage gate 2,600 (migrate counts under storage). cli stays at 3,700 (D-3: no 3,800); the lead takes
   one consolidated cli recalibration to Kent after slice 2's N7 is measured.
6. Retention: the three FR-09 kinds stay in slice 5 where expiry is computable from stored fields.
7. OI-56: 50 sessions, 5,000 messages, 500 obligations, 100 observations; strict reopen under 1 s on Linux CI.
8. The status page requires the operator bearer.
9. Restore is an identity epoch reset; compaction is a separate command; the credential journal (former
   CR-S5-3) is withdrawn; CR-S5-4 is "all open work stalled"; CR-S5-1, CR-S5-2, CR-S5-5, CR-S5-6 approved.

## Project Structure

### Documentation (this mission)

WP01 copies into the slice-5 package only request, store, common, envelope, vector, events and inputs
schemas, never a slice-1 RESPONSE schema: the validator's coverage rule applies to every response schema in a
package, so a copied one would demand slice-5 vectors for all its codes. Copied fixtures, and slice-5 steps
that call slice-1 operations, check their responses against `urn:agent-bus:contract:envelope:1` instead (the
copied fixtures therefore differ from slice 1's in those `expect.schema` values; the second mission to merge
reconciles the copies).

```
kitty-specs/slice-5-status-operations-<mid>/
  spec.md plan.md research.md data-model.md quickstart.md (post-restore runbook, live check)
  tasks.md tasks/   (the vector report is docs/reports/slice-5-status-operations/vector-report.md, WP19)
docs/design/slice-5-contracts/
  README.md catalogue.json surfaces.md contract-tests.md                                 (WP01)
  schemas/{common,envelope,vector}.schema.json and every schema the copied fixtures reference
  (e.g. schemas/cli/controller.configure.response.schema.json), vectors/fixtures/*.json   (WP01)
  schemas/http/controller.status.{request,response}.schema.json
  schemas/cli/controller.status.response.schema.json
  schemas/local/{log-line,counters-carry}.schema.json vectors/{status,logs}.json         (WP02)
  schemas/http/controller.snapshot.{request,response}.schema.json
  schemas/cli/controller.{snapshot,restore,compact,migrate}.response.schema.json
  schemas/local/snapshot-manifest.schema.json
  vectors/{snapshot,restore,compact,migrate-report}.json                                 (WP03)
  vectors/retention.json                                                                 (WP04)
```

WP01 writes `surfaces.md` (all slice-5 surface text, including the Transport table the validator reads)
and `contract-tests.md` (every index row, with every vector id frozen there). WP02 to WP04 write the
schemas and vector files that realize those ids and change neither file.

### Source Code (literal paths; owner WP in brackets)

```
internal/contract/shapetest/shapetest.go, shapetest_test.go                 [WP01]
docs/design/slice-1-contracts/freeze.md (append)                            [WP01]
docs/design/target-design.md (amendment entries)                            [WP01]
docs/design/state-machines.md, docs/design/contract-standard.md (CR text)   [WP01]
internal/platform/log.go, log_test.go                                       [WP05]
internal/storage/inspect.go, inspect_test.go, receipts.go, receipts_test.go [WP06]
internal/buildgate/gates_test.go (edge row internal/install -> internal/storage/migrate) [WP06]
internal/storage/migrations.go, migrations_test.go                          [WP06]
internal/storage/records.go (rule-name capture), records_rules_test.go      [WP06]
internal/storage/api.go (two struct fields: Tx.rules, Store.reopenTime)    [WP06]
internal/storage/store.go (reopen time), digest.go, digest_test.go          [WP07]
internal/storage/snapshotfile.go, snapshotfile_test.go                      [WP07]
internal/status/api.go, types.go, types_test.go                             [WP08]
internal/identity/reset.go, reset_test.go                                   [WP09]
internal/identity/credentials.go (OperatorID matches only a non-revoked operator credential) [WP09]
internal/membership/reset.go, reset_test.go, summary.go, summary_test.go    [WP09]
internal/messaging/pending.go, pending_test.go, reset.go, reset_test.go     [WP10]
internal/status/{heartbeats,counters,retention,maintain}.go and their _test.go [WP11]
internal/status/{controller,page}.go, controller_test.go, page_test.go      [WP12]
internal/api/op/op.go                                                       [WP13]
internal/api/{wire,run,pipeline,routes,server}.go, routes_test.go           [WP13]
internal/api/{page,snapshot,observe,reset}.go and {page,snapshot,observe,reset}_test.go [WP13]
internal/manager/api.go, sweeper.go, sweeper_observe_test.go                [WP13]
internal/install/restore.go, restore_test.go, compact.go, compact_test.go   [WP14]
internal/storage/migrate/snapshot_read.go, snapshot_read_test.go            [WP14] (new file, ruling 21:37Z)
internal/install/migratereport.go, migratereport_test.go                    [WP15]
internal/cli/{commands,client,render}.go, commands_test.go, render_test.go, grammar_test.go [WP16]
cmd/agent-bus/dispatch.go, dispatch_test.go                                 [WP16]
internal/contracttest/gates/frozen_ids_test.go, testdata/frozen-vector-ids.txt (append) [WP04]
internal/contracttest/run/slice5.go, slice5_test.go                         [WP17]
internal/e2e/{restore,compact,reopen}_test.go                               [WP18]
.github/workflows/ci.yml, scripts/live-check.sh                             [WP19] (WP04 makes one sanctioned ci.yml edit)
docs/reports/slice-5-status-operations/vector-report.md                     [WP19]
```

## Inter-component interfaces (frozen in this plan; implemented by the owning WP)

No WP writes a stub in another WP's package. Each WP tests against fakes in its own `_test.go` files.
`internal/core` is not changed.

### seam (slice 2; merged at 8df45d9f)

```go
// internal/storage
func LockRoot(root string) (func() error, error) // non-blocking; ErrServerRunning (busy, retry_after 1) when held
var ErrServerRunning error
const CurrentFormat = 1                          // slice 2 raises it to 2
// internal/storage/migrate
type Step struct { From, To int; Name string; Apply func(*storage.Tx) error }
func Register(step Step) error; func Steps() []Step; func Validate() error // RegistryError
func ReadFormat(root string) (int, error)
type Manifest struct { FormatVersion int; Generation, LastSequence uint64; SHA256, TakenAt, Hat, Origin string } // json tags snake_case
func Snapshot(root, dest string) (Manifest, error)                  // offline; opens and locks the root
func SnapshotStore(st *storage.Store, dest string) (Manifest, error) // server only (9.3)
func Migrate(root string, target int, snapshotDest string) (Result, error)
func MigrateContext(ctx context.Context, root string, target int, snapshotDest string) (Result, error)
type Result struct { FromVersion, ToVersion int; Steps []AppliedStep; Snapshot *string }
type AppliedStep struct { From, To int; Name string; GenerationBefore, GenerationAfter uint64 }
func Families() []storage.Family                                     // the full product family set
// internal/api (the seam's handler, wired by cmd/agent-bus)
func Migrate(ctx context.Context, root string) (contract.Result, error)
```

Snapshot file names are `store-f<format>-g<generation>-<sha256[:12]>.db` plus `<name>.manifest.json`, built
inline in `snapshot.go` (no exported constant). Opening a file while `LockRoot` is already held: the seam has
no such form (`storage.Open` and `WithMigrationStore` each take the root lock themselves), so WP07's
`OpenPinned` is that form (OP-7 closed, see "Seam reconciliation").

### snapshot read (WP14, sanctioned new file in the seam package; lead ruling 21:37Z)

```go
// internal/storage/migrate/snapshot_read.go (new file; no seam file is edited)
func SnapshotFiles(m Manifest) (db, manifest string)       // the seam's naming, from the manifest
func ReadManifest(dir, name string) (Manifest, error)      // owner-only open; strict decode; refuses a db without its manifest
```

### storage (WP06, WP07)

```go
// WP06 inspect.go
type FamilyStat struct { Name, Owner string; Kind FamilyKind; Records int; LastGeneration uint64 }
type MetaPage struct { Items []RecordMeta; Next string }
func (s *Store) Registered() []Family
func (tx *Tx) FamilyStats() ([]FamilyStat, error)
func (tx *Tx) InspectRecords(family, afterID string, limit int) (MetaPage, error)
// refused for index families and for storage/retry_keys, whose ids are registry hashes: those are counted
// (record count, like any family) and never listed.
func (s *Store) FileBytes() (int64, error)
// WP06 receipts.go
type Receipt struct { Hash, Operation, Owner, State string; CommittedAt time.Time; Data json.RawMessage }
func (tx *Tx) Receipts(operation string) ([]Receipt, error)
func (tx *Tx) DropReceipt(hash string) error
func ReceiptHash(scope []any, key string) (string, error)
// WP06 migrations.go
type MigrationRow struct { RecordMeta; FromVersion, ToVersion int; Snapshot string;
    GenerationBefore, GenerationAfter uint64; StartedAt string; FinishedAt *string; Result string } // = store schema
type MigrationView struct { Sequence uint64; FromVersion, ToVersion int; GenerationBefore,
    GenerationAfter uint64; StartedAt string; FinishedAt *string; Result string }              // = response schema
func (tx *Tx) Migrations() ([]MigrationView, error)
// WP06 records.go: every record written while tx.CurrentChange().By == "rule" adds its rule name
func (tx *Tx) Rules() []string        // distinct, in order; read in OnCommitted
// WP07 store.go, digest.go, snapshotfile.go
func (s *Store) ReopenTime() time.Duration
func (tx *Tx) ContentDigest() (string, error)
func OpenPinned(path string, families []Family, opts Options) (*Store, string, error) // strict; sha256 of the same bytes;
    // opens the given file WITHOUT taking the root lock: the caller already holds storage.LockRoot (OP-7)
func (s *Store) CompactTo(path string) error
```

### status (WP08 declares; WP11, WP12 implement)

```go
type Deps struct {
    Sessions   func(*storage.Tx) (SessionCounts, error)
    Ended      func(*storage.Tx) ([]string, error)               // ids of left or retired sessions
    Pending    func(tx *storage.Tx, before time.Time) ([]PendingGroup, error)
    Migrations func(*storage.Tx) ([]storage.MigrationView, error)
    Ready      func() error                                      // in-process health.ready; Maintain beats `api`
    FileBytes  func() (int64, error)                             // Store.FileBytes (WP06)
    ReopenTime func() time.Duration                              // Store.ReopenTime (WP07)
    Logger     *platform.Logger
    Server     ServerInfo
    Root       string                                            // counters carry file only
}
type SessionCounts struct{ Idle, Working, Gone, Left, Retired int }
type PendingGroup struct { Session, Project, Role string; Count int; Oldest time.Time }
type Beat struct { Component string; At time.Time; Interval time.Duration; OK bool; Code string }
type BeatView struct { Beat; State string }
type RetentionRule struct { Name string; Age time.Duration }
type RetentionView struct { RetentionRule; LastRun *time.Time; Deleted uint64 }
type StatusQuery struct { Family, After string; Limit int }
type StatusData struct { /* sections defined by WP02's schema */ }
type Service struct { /* fields for owned, clock, deps, beats, counters, retention */ }
// WP11
func (s *Service) Beat(b Beat); func (s *Service) Beats(now time.Time) []BeatView
func (s *Service) Count(name string, delta uint64)
func (s *Service) LoadCounters(*storage.Tx) error       // merges a pending carry batch exactly once
func (s *Service) FlushCounters(*storage.Tx) error      // registered with OnCommitting on write transactions
func (s *Service) RetainRule(tx *storage.Tx, rule string, now time.Time) (int, error)
func (s *Service) Maintain(ctx context.Context, store *storage.Store) error
func (s *Service) WriteCarry() error                    // graceful shutdown only
// WP12
func (s *Service) Status(tx *storage.Tx, now time.Time, q StatusQuery) (StatusData, error)
func RenderPage(w io.Writer, data StatusData) error
```

### identity, membership, messaging (WP09, WP10): the reset functions

```go
// identity/reset.go
func (s *Service) ResetAll(tx *storage.Tx) (ResetCounts, error)  // revokes every base, session and operator
                                                                  // credential and every registration key
func (s *Service) MintOperator(tx *storage.Tx) (id, secret string, err error)
// membership/reset.go and summary.go
func (s *Service) RetireAll(tx *storage.Tx, now time.Time) (int, error) // every non-terminal session retired,
                                                                         // held claims stalled (as identity.revoke)
func (s *Service) Summary(tx *storage.Tx) (Summary, error)
func (s *Service) EndedSessions(tx *storage.Tx) ([]string, error)
func (s *Service) SessionScope(tx *storage.Tx, session string) (project, role, state string, found bool, err error)
// messaging/pending.go and reset.go
func (s *Service) PendingBefore(tx *storage.Tx, before time.Time) ([]PendingGroup, error)
func (s *Service) StallOpenWork(tx *storage.Tx, now time.Time) (int, error) // every open obligation's delivery:
     // pending -> leased (assignee, claim_epoch+1) -> stalled (holder_gone); leased -> stalled; rule restore
```

### api (WP13): the offline composition (R2-12)

```go
// api/reset.go: wires the server components on a given (candidate) store, as wire() does, and runs the
// reset transaction; the only path from install to the components, passed in by cmd/agent-bus.
type ResetInput struct { Origin, Hat string; Clock platform.Clock }
type ResetResult struct { Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int; OperatorID, OperatorSecret string }
func Reset(store *storage.Store, in ResetInput) (ResetResult, error)
```

### platform (WP05), install and cli (WP14 to WP16)

```go
type Registry struct{ Events, Components, Operations, Rules, Codes []string }
type Fields struct { Operation, Status, Code, Rule string; DurationMS, Count, Generation int64 }
func NewLogger(w io.Writer, clock Clock, reg Registry) *Logger
func (l *Logger) Log(level, component, event string, f Fields)

func ControllerRestore(families []storage.Family, reset func(*storage.Store, api.ResetInput) (api.ResetResult, error)) cli.Handler
// install cannot import api; the parameter type is declared in install with the same shape and adapted in
// cmd/agent-bus/dispatch.go.
func ControllerCompact(families []storage.Family) cli.Handler
func ControllerMigrate(run func(context.Context, string) (contract.Result, error)) cli.Handler // WP15: wraps the
    // seam's api.Migrate (passed in by cmd/agent-bus); adds --plan (migrate.ReadFormat + migrate.Steps) and
    // --journal (a shared-lock read-only storage.Open with migrate.Families(), then tx.Migrations())
// cli/render.go: LocalHandlers gains the restore and compact slots, and its migrate slot becomes a Handler
// (it was func(ctx, root) in the seam) so --plan and --journal reach install.
```

## The refusal and result types

Unchanged types; existing codes only. Slice-5 operation schemas define their own refusal-data object, a
superset of the frozen `common#refusal_data` (its `role` enum is frozen and lacks the snapshot roles), so no
frozen schema changes (R1-10):

| Case | Code | Data |
|---|---|---|
| Server running (restore, compact) | `busy` | `retry_after_seconds` (from `ErrServerRunning`) |
| Snapshot name not a plain basename, or absent | `not_found` | none (never echoed) |
| Snapshot or snapshots directory not owner-only (CLI) | `unsafe_location` | `role` `snapshot` |
| Snapshots directory unsafe (HTTP) | `state_conflict` (409) | `role` `snapshot_directory` |
| Manifest missing or invalid | `record_corrupt` | `role` `snapshot_manifest` |
| Hash, format, generation, last sequence, hat or origin of the decoded store differs from the manifest | `record_corrupt` | `role` `snapshot`, `member` |
| Manifest hat or origin differs from the root's endpoint | `state_conflict` | `member` `hat` or `origin` |
| Snapshot format differs from the binary's | `migration_required` | `from_version` |
| Restore without `--confirm <digest>` | `confirmation_required` | `expected_digest` = lowercase hex SHA-256 of the UTF-8 JSON array `["<manifest sha256>","<live store.db sha256>"]` (no spaces), computed under the held lock |
| Compaction output's content digest differs | `internal_error` (nothing replaced) | none |
| `controller.status` unknown `family` | `not_found` | none |
| `controller.status` malformed query (`limit` outside 1 to 100, `after`/`limit` without `family`) | `request_invalid` | none |
| `controller.status` listing of an index family or `storage/retry_keys` | `request_invalid` | `member` `family` |

**Restore check order (binding).** (a) snapshot name → `not_found`; (b) owner-only → `unsafe_location`;
(c) manifest present and valid → `record_corrupt` `snapshot_manifest`; (d) manifest hat/origin vs the root →
`state_conflict`; (e) manifest format vs the binary → `migration_required`; (f) candidate bytes vs
`manifest.sha256` → `record_corrupt` `snapshot` `sha256`; (g) strict open and decoded format, generation,
last sequence, hat and origin vs the manifest → `record_corrupt` `snapshot` `member`; (h) `--confirm`. An
edited manifest format answers (e) and an edited manifest hat or origin answers (d); (g) is reached by an
edited generation or last sequence, or by a consistent snapshot of a foreign store (unit tests only).

## Strict decoding without a JSON Schema engine (criterion 3)

As slice 1. WP01 makes `shapetest` package-aware. New shapes: the `controller.status` query (`family`,
`after`, `limit` 1 to 100), the snapshot body (`schema_version` only), the manifest, the carry file. The log
line is produced, not decoded; WP05 validates emitted lines with the test-only validator.

## Store transaction model over bbolt

| Action | Writes | Generation |
|---|---|---|
| `controller.status`, page | nothing | unchanged |
| Online snapshot | nothing: authorize in a short read transaction, then `SnapshotStore` | unchanged |
| Retention rule | one transaction per rule: collect, recheck, delete, count; skipped if nothing qualifies | only on deletion |
| Counter flush | `FlushCounters` registered with `OnCommitting` on write transactions that already write (requests, retention); never a transaction of its own | never advances it alone |
| Carry merge | the first such transaction after a start also writes the carry batch's counts and its marker row | with that write |
| Restore | none on the live store; one reset transaction on the candidate | the candidate's |
| Compact | none: a byte-for-byte logical copy | unchanged |

**Locking (R1-4, R2-7).** Every opener takes the seam's `LockRoot` first: server, stopped-store reader,
migrate, offline snapshot, restore and compact. It is non-blocking and answers `busy` at once. Restore and
compact hold it from start to finish and open files only through the already-locked path.

**Restore publication.** Under the lock: (1) copy `store.db` to a unique owner-only backup
`store.db.replaced-<generation>-<utc time>` (exclusive create), sync it and the directory; (2) copy the
named snapshot to an owner-only `store.db.candidate`, hash those bytes, `OpenPinned` the same file, cross-check
every manifest member and the destination; (3) run `api.Reset` on the candidate; (4) strictly reopen;
(5) write the new operator secret to `operator.bearer.next` (owner-only, durable publication); (6) atomically
replace `store.db` with the candidate; (7) atomically replace `operator.bearer` with `.next`. A crash at any
step leaves either the old store or the new one at `store.db`; re-running the same restore completes it (it
needs no bearer and is idempotent from the same snapshot). If `store.db` was already replaced, the live hash
has changed, so the re-run answers `confirmation_required` with a new digest, which the operator confirms. The secret is never printed; the result names
only the file.

**Compact publication.** Under the lock: `CompactTo` `store.db.next`, strictly reopen it, check its content
digest equals the live store's, back up as above, atomically replace. No record changes.

## Request pipeline (api)

Unchanged order. Slice 5 adds `GET /v1/controller/status` and `POST /v1/controller/snapshot` (operator,
`Outside` for the snapshot), and `GET /` (refusals exactly as a JSON route: 401 opaque with `WWW-Authenticate`,
403 `capability` `operator`; success renders the same `Status` result). The observe hook counts
`requests.<status>` (`ok`, `refused`, `uncertain`) and `codes.<code>` and writes one `request` line, for early
refusals and panics too; `transportLog` and the panic path log `transport_error` and `request_panic`. After
every write transaction's commit, api logs one `rule_applied` line per name in `tx.Rules()`, which covers
rules applied at authorization (R1-15). The concurrency test attributes the generation increment to the
concurrent writer, not the snapshot.

## Expiry, rule sweeps, maintenance and the restart floor

Unchanged sweeper, catch-up and restart floor. `manager.Sweeper` (declared in `manager/api.go`) gains
`Observe func(at time.Time, rules []string, err error)`, called after each `Sweep` with `tx.Rules()`; the
Ticker path and injected clock are untouched.

| Component | Source | Interval | Counter |
|---|---|---|---|
| `api` | maintenance loop runs the `health.ready` read in-process | 30 s | `beats.api.failures` |
| `sweeper` | `Sweeper.Observe` | `manager.SweepInterval` (250 ms) | `beats.sweeper.failures` |
| `maintenance` | end of each pass | 30 s | `beats.maintenance.failures` |

States `fresh`, `failing`, `stale` (older than three intervals), `unknown`; in memory (CR-S5-2).
`status.Maintain`: beats every 30 s; first retention pass 5 s after ready, then every 600 s.

**Counters carry (R2-10).** At graceful shutdown, unflushed increments go to `<root>/counters.carry.json`
(owner-only, durable publication) with a random `batch` id. At the next start the batch is held in memory;
the first write transaction adds its counts and writes `status/counters` row `carry.<batch>` (value 1),
deleting any older `carry.*` row, in the same transaction; the file is removed after that commit. At start, a
carry file whose `carry.<batch>` row already exists is removed without merging. So each batch is applied
exactly once on both sides of a crash.

### Retention rules (FR-09; R1-6, R1-7, R2-9)

"Ended" = `left` or `retired`. Every rule needs `state` `committed` and pairs each receipt with its effect.
A record is past its age only when now minus its timestamp is strictly greater than the age: at exactly the
age it is kept; one millisecond later it is deleted.

| Rule (FR-09 kind) | Deletes | Eligible when | Age |
|---|---|---|---|
| `superseded_observation` (superseded observations) | an observation record **and its exact receipt**, together | its source session has ended | `received_at` + 7 days |
| `replay_receipt` (replay receipts) | an `observation.report` receipt whose observation is not the stored one (a superseded or never-applied report) | its scope is an ended session S, found by testing `ReceiptHash(["session", S], data.observation.id)` for each id from `Deps.Ended` | `committed_at` + 24 h |
| `settled_reservation` (settled reservations) | a `session.refresh` receipt | `data.session.id` names an ended session; a refresh's effect (a lease) ends with the session | `committed_at` + 7 days |

Protected: the receipt of the stored observation while the observation exists; every receipt of an `idle`,
`working` or `gone` session; `in_progress` receipts; receipts whose effect survives as a record or state
(sends, assignments, finishes, acknowledgements, joins, **`session.leave`**, removals, registrations,
revocations); `seat:` observations (none exist before slice 4). Kept for 5b: any other receipt, because its
scope is stored only inside its hash (missing datum: the scope principal in clear).

## CLI attempt store and bearer store

Unchanged. After a restore every stored bearer, including the operator's, is invalid; the CLI reports
`unauthenticated`. The runbook re-provisions the operator with `install configure` and the new
`operator.bearer`. An unsettled attempt from before the restore cannot be replayed into new work: its
bearer is revoked, and under a new session it is refused by the membership binding (R-02); the runbook
discards it.

## Attach (MCP stdio)

Unchanged. Item 7 is option (b), surfaced in status; a restored bus's attach exits on `unauthenticated` and
the conversation joins again after re-registration.

## Restore: an identity epoch reset (lead ruling 21:21Z)

The candidate transaction (`api.Reset`, rule `restore` on every record it writes):

1. **Credentials.** Every base, session and operator credential is revoked and every registration key is
   revoked (`identity.ResetAll`). The lead asked for an identity epoch in `storage/meta`; the frozen
   `store.storage.meta:1` has no such member and adding one is a format change, so slice 5 realizes the
   epoch as revocation of every credential in the restored store. Any bearer minted after the snapshot is
   unknown to it anyway. Effect: every pre-restore bearer is `unauthenticated` (base, operator) or refused
   (session), and no registration key registers. A stored epoch member is listed for 5b.
2. **Work.** Every open obligation's delivery is stalled (`messaging.StallOpenWork`) through legal
   transitions and raises `delivery_stalled`; with no live lead the alerts are kept and published to the next
   lead session (slice-1 rule). Nothing is offered again.
3. **Sessions.** Every non-terminal session is retired (`membership.RetireAll`, the same transition as
   `identity.revoke` for an agent). The order (credentials, work, sessions, operator) is binding: stalling
   work before retiring sessions records every open delivery under rule `restore`, not `holder_gone`.
4. **Operator.** A fresh operator credential is minted (`identity.MintOperator`); its secret goes only to
   `operator.bearer` (steps 5 and 7 above).

Operator gap: **recommended** the restore command mints the operator (one command, under the lock, no
store open from the client; vector `rs-operator-after-restore` issues a registration key with the new
bearer). Alternative: `install configure` re-provisions an operator offline, which would open the store from
the client role and widen N4.

Rehearsals (WP18): an untouched outstanding assignment survives as the same delivery id, effect key and
single obligation, now `stalled` by rule `restore` and not offered; after the runbook the new lead receives
the alert and reassigns or reconciles it; a counting destination's effect count stays one; a post-snapshot
revocation and a pre-snapshot key are both refused; the old operator bearer fails and the new one issues a
key; a replayed pre-restore attempt creates nothing.

**Post-restore runbook** (quickstart.md, WP19): stop the server; `controller restore --snapshot <name>
--confirm <digest>`; start; `install configure` with the new `operator.bearer`; issue registration keys; agents
register and join again; the lead reads its alerts and, per stalled delivery, reconciles, cancels or
re-assigns; each agent discards pre-restore attempts (`--discard`).

## Size gate per component

| Component | Now (8df45d9f) | Slice-5 adds | After | Gate | Room |
|---|---|---|---|---|---|
| storage | 2,022 (incl. seam) | WP06 150, WP07 90, WP14 `snapshot_read.go` 40 | ~2,302 | 2,600 | ~298 |
| status | 280 | WP08 70, WP11 340, WP12 300 | ~990 | 1,600 | ~610 |
| api | 1,257 | WP13 165 (WP15 adds nothing to api) | ~1,422 | 1,500 | **~78** |
| cli | 3,655 (incl. seam wiring) | WP16 38 (itemized below) | **3,693** | 3,700 | **7** |
| install | 673 | WP14 260, WP15 120 | ~1,053 | 5,200 | large |
| platform | 910 | WP05 80 | ~990 | 1,140 | ~150 |
| identity | 578 | WP09 60 | 638 | 1,700 | large |
| membership | 1,845 | WP09 70 | 1,915 | 3,200 | large |
| messaging | 1,806 | WP10 90 | 1,896 | 3,200 | large |
| manager | 491 | WP13 6 | 497 | 700 | 203 |
| contract | 1,087 | 0 | 1,087 | 1,100 | 13 |

**cli (D-3, ruling: plan against 3,700; cli is a budget SHARED with slice 2).** Exact WP16 budget, 38 lines:

| File | Change | Lines |
|---|---|---|
| `internal/cli/commands.go` | four new `define` rows (`controller.status`, `controller.snapshot`, `controller.restore`, `controller.compact`); the `controller.migrate` row's specs gain `[plan] [journal]` in place | +4 |
| `internal/cli/render.go` | `LocalHandlers` gains `restore` and `compact` Handler parameters on its existing signature line and two map entries (+2); the migrate slot becomes a Handler, so its 3-line closure becomes one entry (−2) | 0 |
| `internal/cli/client.go` | recursive required-member result shapes: `controller.status` (+24), `controller.snapshot` with its nested manifest (+8) | +32 |
| `cmd/agent-bus/dispatch.go` | two new `LocalHandlers` arguments, `install.ControllerRestore(api.Families(), api.Reset)` and `install.ControllerCompact(api.Families())` (+2); the migrate argument wrapped as `install.ControllerMigrate(api.Migrate)` in place (0). `api.Reset` passes directly because WP13 and WP14 declare `ResetInput`/`ResetResult` as identical aliases of unnamed structs | +2 |
| **Total** | 3,655 + 38 | **3,693** |

WP16 recounts cli at its claim (slice 2 may have spent some of the shared room). If its change would take cli
over 3,700 at any point, WP16 STOPS and reports the count to the lead; it does not shorten unrelated code,
move code to another component to dodge the gate, or edit the budget row. The lead decides (nobody creeps the
gate). No budget row is edited in slice 5 (R2-14). api is also tight (~78 left).

## Module check

`TestLinkedModules` unchanged. `TestImportGraph`: `internal/api -> internal/storage/migrate` is already allowed
by the seam. `internal/install -> internal/storage/migrate` is not, and WP06 adds that one edge row (WP14 and
WP15 both need it and both depend on WP06). install reaches the server components only through the functions
`cmd/agent-bus` passes in (`cmd/agent-bus -> internal/api` is already allowed); `cmd/agent-bus` may not import
`internal/storage`, so the restore adapter in `dispatch.go` names only api and install types.

## Live-check runbook

`scripts/live-check.sh` (WP19), program root and hat only, with both guards:
`sh scripts/live-check.sh --bin <fresh build> --root <new, previously nonexistent root> --hat <program hat>
--port <port> --guard <live root> --guard-port <live port>`; the dry run adds `--dry-run`.

1. Server stopped: `controller migrate --plan`: `unchanged`.
2. Start; `controller status --json`: validates; no path; heartbeats `fresh`.
3. `controller snapshot`; generation unchanged.
4. Stop; `controller compact`: `ok`, file not larger, digest equal.
5. Restore the snapshot; follow the runbook through issuing one key with the new operator bearer.
6. Every stderr log line validates; no secret marker.

## Decisions on kentonium3/agent-bus#17 N1, N4 and N6 (approved)

N1 declined (slice 2). N4 kept with CR-S5-1 (the restore-minted operator avoids a new client-side open).
N6 declined (contract has 13 lines).

## Contract changes and amendments

None to frozen slice-1 files. WP01 appends the slice-5 section to `freeze.md` and records in the
target-design amendment list:

| Id | Target | Change | Reason | State |
|---|---|---|---|---|
| CR-S5-1 | target-design storage requirement 1, Component: storage | the store file is opened by the server or one offline maintenance command holding `LockRoot` | restore, compact, migrate and configure run with the server stopped (N4) | approved |
| CR-S5-2 | target-design Component: status | heartbeats are process state | a stored heartbeat advances the generation every interval | approved |
| CR-S5-3 | (withdrawn) credential journal | — | replaced by the epoch reset | withdrawn |
| CR-S5-4 | state-machines (session and delivery machines), target-design Command catalogue | restore retires every session and stalls all open work by rule `restore`; `controller compact` added | 9.5 and the security floor | approved (21:21Z) |
| CR-S5-5 | contract-standard Streams | `controller run`'s stderr carries the server log stream | R1-15 | approved |
| CR-S5-6 | migrate seam | content-hash snapshot names | R1-5 | approved, in the seam |
| CR-S5-7 | data-model storage/meta (5b) | a stored identity epoch member | the ruling's epoch, needing a format change | proposed for 5b |

## Open points

- OP-7 closed at create: the merged seam has no open-under-held-lock form; WP07's `OpenPinned` is it (it
  opens the named file without taking the root lock; bbolt's own flock stays the second line).
- OP-8 (open, for worker A and the lead): the seam's snapshot naming (`store-f%d-g%d-%s.db`, `.manifest.json`)
  is inline in `snapshot.go`, with no exported constant. `snapshot_read.go` (WP14) must repeat the two literals.
  WP14 pins them with a test that takes a real `Snapshot` and checks `SnapshotFiles(manifest)` names exactly
  the files it published, so any drift fails. A one-line follow-up in the seam exporting the format would remove
  the duplication; WP14 never edits a seam file.

## Seam reconciliation (8df45d9f)

Each difference between the draft's provisional seam reading and the merged code, and its fix:

| # | Draft assumed | Merged seam | Fix in this plan |
|---|---|---|---|
| S-1 | the seam's migrate handler is `internal/install/migrate.go`, edited once by WP15 | the handler is `api.Migrate` in `internal/api/migrate.go`; `cmd/agent-bus/dispatch.go` passes it to `cli.LocalHandlers` as `func(ctx, root)` | WP15 adds `install.ControllerMigrate(run)` wrapping it; WP16 wires `install.ControllerMigrate(api.Migrate)` and makes the migrate slot a Handler; no seam or api edit; api gains no WP15 lines |
| S-2 | the step report needs new code | `migrate.Result` already carries `AppliedStep{From, To, Name, GenerationBefore, GenerationAfter}` | WP15 adds only `--plan` and `--journal`; the report is the seam's |
| S-3 | `Register(Step)` | `Register(Step) error`, plus `Validate()` and a typed `RegistryError` | WP15's test registers the synthetic step and checks the error |
| S-4 | an open-under-held-lock form might exist (OP-7) | none: `storage.Open`, `Create`, `OpenBolt` and `WithMigrationStore` each take the root lock | WP07's `OpenPinned` opens a named file without the root lock; restore and compact hold `LockRoot` |
| S-5 | `internal/install -> internal/storage/migrate` might be added by the seam | not added; `internal/api -> internal/storage/migrate` was | WP06 owns `buildgate/gates_test.go` and adds the one install edge row; WP13 needs no edge row |
| S-6 | naming constants reusable by `snapshot_read.go` | names are built inline (`store-f%d-g%d-%s.db`, `.manifest.json`); `existingManifest` unexported | WP14 repeats the literals with a drift test (OP-8) |
| S-7 | sizes at 860db905 (storage 1,189 + ~300; platform 520; api 1,296; cli 3,650) | measured at 8df45d9f: storage 2,022, platform 910, api 1,257, cli 3,655, install 673 | size table rebuilt; all components fit; cli 3,693 of 3,700 |
| S-8 | `controller.migrate` contract new in slice 5 | the seam added `schemas/cli/controller.migrate.response.schema.json`, a surfaces row and two frozen vectors to slice-1 | slice 5's extended response schema lives in `slice-5-contracts` (WP03); the seam's frozen vectors must still pass (WP16 acceptance) |
| S-9 | `storage.CurrentFormat` | is 1 on main (slice 2 raises it to 2) | restore refuses any snapshot format other than the binary's (`migration_required`), whatever the number |
| S-10 | a synthetic step registered in a test binary can be planned, applied and journaled through the exported API | `Migrate` refuses a target above `storage.CurrentFormat` (1), and a registered production step makes `Validate()` fail for that test binary; only the seam's own package tests reach its unexported registry | WP15 tests the plan logic through an unexported helper taking the binary format, registers one test-only step and expects `unchanged`, uses a fake run for the step report, and seeds journal rows with the test-only stopped-store writer. The end-to-end apply with a real step is slice 5b (already deferred: the migration vectors need a real step) |
| S-11 | `cmd/agent-bus` adapts `api.Reset` to install's parameter type | `cmd/agent-bus` may not import `internal/storage`; install may not import api | WP13 and WP14 both declare `ResetInput`/`ResetResult` as aliases of the same unnamed structs, so `api.Reset` is assignable directly; dispatch costs +2 cli lines, not +4 |

## Shared contract files (lead rulings 21:38Z, 21:39Z, and the state-machines coordination)

- **Appends are concurrent with slice 2.** Slice 5 adds only its OWN rows (frozen-id list, index rows,
  catalogue entries, vectors) and its OWN sections (a "Phase-5 contract changes (slice-5)" block in
  `freeze.md`, new sections only), never touching slice 2's.
- **In-place edits of existing shared text are owned and need a bus announcement first** (rewording an
  existing `surfaces.md` passage; changing `common.schema.json`, `envelope.schema.json` or an existing
  catalogue entry). Slice 2 holds `common.schema.json`, the envelope, the code enums of ten response schemas,
  the `surfaces.md` wording for kentonium3/agent-bus#12 items 1 to 6, the Join and Sessions sections and the
  storage-meta format 2 text, the `session.status` and `wake_not_observed` literals in frozen vectors and
  `vectors/fixtures/team.json`, and the `wake_not_observed` catalogue text. **No slice-5 WP edits any of
  these.** New shared definitions go in slice-5's own schemas; a new code is a NEW catalogue entry. A WP that
  finds it needs an in-place edit STOPS and reports so the lead can sequence it.
- **The new package sits inside every gate in the WP that owns its gate (WP04):** CI's `contract-test
  validate` step and the vector gate's selection cover `docs/design/slice-5-contracts`, and the frozen-id list
  plus its test cover slice-5 vector ids.
- `docs/design/state-machines.md`: slice 5 (WP01) edits ONLY the session and delivery machines (the CR-S5-4
  restore transition), nothing in the join-intent section, which slice 2 edits.
- `contract-standard.md` (CR-S5-5) and `target-design.md` (the CR-S5-1 line plus amendment-list appends) are
  slice 5's alone.

| Shared file | Slice-5 owner WP | Change |
|---|---|---|
| `docs/design/slice-1-contracts/freeze.md` | WP01 | append the "Phase-5 contract changes (slice-5)" block |
| `internal/contracttest/gates/testdata/frozen-vector-ids.txt` | WP04 | append slice-5 vector ids (sorted insert; slice-1 ids untouched) |
| `internal/contracttest/gates/frozen_ids_test.go` (the frozen-id test) | WP04 | extend the check to the slice-5 package and add a slice-5 removed-with-row case |
| `docs/design/slice-1-contracts/surfaces.md` | none | untouched; slice-5 text goes in `slice-5-contracts/surfaces.md` (WP01) |
| `docs/design/slice-1-contracts/contract-tests.md` (index) | none | untouched; slice-5 index in `slice-5-contracts/contract-tests.md` (WP01) |
| `docs/design/slice-1-contracts/catalogue.json` | none | untouched; slice-5 subset (verbatim copies) in `slice-5-contracts/catalogue.json` (WP01) |
| README counts | WP01 | the slice-5 package's own `README.md`; the slice-1 README is untouched (slice 5 adds no slice-1 vector) |
| `common.schema.json`, `envelope.schema.json` | none | never edited; WP01 copies them read-only into `slice-5-contracts/schemas/` as at 8df45d9f |
| `docs/design/state-machines.md`, `contract-standard.md`, `target-design.md` | WP01 | CR text and amendment rows as stated above |
| `.github/workflows/ci.yml` | WP19 (owner); WP04 one sanctioned edit | WP04: validate and vectorgate for the new package; WP19: the three-OS rehearsal jobs |

## Proposed work-package split (19)

Common acceptance for every product WP: `go build ./...`, `go vet ./...`, its own `go test`, and
`go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate`.

| WP | Scope | Owned files | Acceptance (plus common) | Budget | Depends on |
|---|---|---|---|---|---|
| WP01 | Contract foundation: README, catalogue subset, `surfaces.md` (with Transport table), `contract-tests.md` (all ids), shared and fixture-referenced schema snapshots, fixtures, package-aware `shapetest`, freeze.md section, amendment entries, CR text, seam check | as listed above for WP01 | `go run ./cmd/contract-test validate --deferred docs/design/slice-5-contracts` (only missing-vector findings); `go test ./internal/contract/shapetest/... ./internal/contracttest/gates/...`; slice-1 validate 0 | docs | none |
| WP02 | Status, page, counters, carry, logs: schemas and vectors | as listed | `validate --deferred`: no findings in its files | docs | WP01 |
| WP03 | Snapshot, restore, compact, migrate report: schemas and vectors | as listed | as WP02 | docs | WP01 |
| WP04 | Retention vectors; **full contracts gate**; the package inside every gate (ruling 21:39Z) | `vectors/retention.json`, `internal/contracttest/gates/frozen_ids_test.go`, `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (append slice-5 ids); sanctioned edit: `.github/workflows/ci.yml` (validate step and vectorgate selection for the new package) | `go run ./cmd/contract-test validate docs/design/slice-5-contracts` exits 0; the frozen-id test covers slice-5 ids and fails when a slice-5 vector and its index row are removed together; `go test ./internal/contracttest/gates/...` | docs | WP02, WP03 |
| WP05 | platform logger | `internal/platform/log.go`, `log_test.go` | lines validate; unregistered values replaced; no secret marker | 80 | WP04 |
| WP06 | storage reads: inspection, receipts, migrations, rule capture; the `internal/install -> internal/storage/migrate` edge row | as listed | page two of `messaging/messages`; retry_keys and indexes counted only; nullable `finished_at`; stored row and view each validate; `Rules()` lists a rule applied at authorization | 150 | WP04 |
| WP07 | storage reopen time, content digest, pinned open, compact | as listed | pinned hash equals opened bytes; compact of a file with freed pages strictly smaller, digest equal | 90 | WP04, WP06 (`Store.reopenTime` field) |
| WP08 | status declarations | `internal/status/{api,types}.go`, `types_test.go` | builds; type tests | 70 | WP05, WP06 |
| WP09 | identity `ResetAll`, `MintOperator`; membership `RetireAll`, summary, ended list, scope | as listed | every credential kind and key revoked; held claims stalled; `left` counted | 60 + 70 | WP04 |
| WP10 | messaging pending groups, `StallOpenWork` | as listed | threshold ±1 s, any handover state; legal lease-then-stall; same ids and effect keys kept | 90 | WP04 |
| WP11 | status heartbeats, counters and carry, retention, maintenance | as listed | the three rules at age − 1 ms, age, age + 1 ms; same-body and changed-body replays of a live session after 24 h; a stored observation's receipt kept; carry applied once across crashes on either side of its commit; no generation advance after a snapshot without domain work | 340 | WP06, WP08 |
| WP12 | status `controller.status` and page | as listed | result matches the schema; every family through its read; no secret, body or path | 300 | WP08, WP11 |
| WP13 | api routes, `Outside`, snapshot, page, observe, logging, maintenance start, `Reset` composition; manager `Observe` | as listed | 401 and 403 before rendering; snapshot with a concurrent writer; failed publication; logs for malformed, transport, panic; healthy, blocked, failing sweeps; `Reset` on a populated store | 165 + 6 | WP05, WP07, WP09, WP10, WP12 |
| WP14 | install `controller restore` and `controller compact`; `SnapshotFiles` and `ReadManifest` in the new `internal/storage/migrate/snapshot_read.go` (**extra Codex astra review**) | as listed | `SnapshotFiles` names exactly what a real `Snapshot` published; a snapshot without its manifest is refused; each refusal leaves `store.db` unchanged; each manifest mismatch; interrupt at each publication step then re-run; start racing restore is `busy`; operator file never printed | 260 | WP06, WP07 (Reset via a fake) |
| WP15 | `controller migrate` plan and journal, wrapping the seam's `api.Migrate` (whose Result already reports each step's generations); no edit of `internal/api/migrate.go` is needed | as listed | plan logic over a given binary format and step list; a registered test-only step at the binary format gives `unchanged`; the run path's step report through a fake run; the journal read of seeded rows (S-10) | 120 | WP06 |
| WP16 | cli rows, recursive shapes, handler slots; cmd wiring incl. `api.Reset` (direct, via identical aliases) and `install.ControllerMigrate(api.Migrate)` | as listed | a snapshot result missing a nested `sha256` is `response_invalid`; the seam's migrate vectors still pass; cli ≤ 3,700 (stop and report if not) | 38 (exact, above) | WP13, WP14, WP15 |
| WP17 | harness actions: counter wait, aged `store_write`, snapshot and file inspection, log capture | as listed | `go test ./internal/contracttest/...` | test | WP04 |
| WP18 | rehearsals and OI-56 | as listed | build `$RUNNER_TEMP/agent-bus$EXE`; `go test ./internal/e2e/...`; vectorgate `--require-zero-gaps` on slice 5 | test | WP16, WP17 |
| WP19 | CI, runbooks, report | as listed | the slice-1 full-suite gate stays Linux-only (existing pattern, `cl-install` needs `loosen_config_dir`); slice-5 vectors and the restore rehearsals run on all three OSes with a per-runner executable suffix; live-check dry run with both guards | fixes within gates | WP01-WP18 |

Waves (each builds on merged predecessors): 1: WP01. 2: WP02, WP03. 3: WP04. 4: WP05, WP06, WP09, WP10,
WP17. 5: WP07, WP08, WP15. 6: WP11, WP14. 7: WP12. 8: WP13 (also after WP07). 9: WP16. 10: WP18. 11: WP19.

## Workflow-rule check

1. Never move the mission branch by hand: the base is the seam's merge commit; no WP merges `main`.
2. Every edit goes through a WP. Sanctioned out-of-map edits: WP04's ci.yml edit (gate wiring, ruling
   21:39Z). The approved one-time edit of the seam's handler (ruling 20:46Z item 7) is not needed: the handler
   is `internal/api/migrate.go` and WP15 wraps it instead. WP14's `snapshot_read.go` is a new owned file in
   the seam package (ruling 21:37Z), not an edit of a seam file.
3. Never rebase a lane; merge the mission branch into the lane instead.
4. Owned files are disjoint and literal; every existing file slice 5 edits has exactly one owner
   (`storage/{api,records,store}.go`, `status/api.go`, `api/{wire,run,pipeline,routes,server}.go`,
   `api/routes_test.go`, `api/op/op.go`, `manager/{api,sweeper}.go`, `buildgate/gates_test.go` (WP06),
   `cli/{commands,client,render}.go`, `cli/{render,grammar}_test.go`, `cmd/agent-bus/dispatch.go`,
   `shapetest/shapetest.go`, `contracttest/gates/frozen_ids_test.go` and the frozen-id list (WP04)); the
   slice-5 `surfaces.md` and `contract-tests.md` are WP01's alone; no stubs. Checked with
   `finalize-tasks --validate-only`.
5. Acceptance needs only declared dependencies: WP08 now depends on WP05 and WP06, whose types it names;
   WP14 tests against a fake `Reset`; WP14 and WP15 get the install-to-migrate import edge from WP06; WP16 is
   the first to wire the real `api.Reset`; WP18 builds its own binary.
6. `/spec-kitty.analyze` plus record-analysis after tasks and before the first claim.
7. Review-finding ids R<n>-<k>; issues repo-qualified.
8. safe-commit paths are separate literal arguments.
9. Shared contract files: see "Shared contract files (lead rulings 21:38Z, 21:39Z)" below.
10. Acceptance matrix with `agent mission acceptance-verdict`, `--waive-path-conventions`
    (spec-kitty/spec-kitty#2330 registry row).

## Post-plan review round 1 (Codex gpt-6.2-astra, 2026-11-29)

Verdict REVISE, 20 blockers and 2 notes. Each was fixed in round 1; none was rebutted. Where the final fold
below replaced a design (D-1, D-2, the journal, compact mode, `store.lock`), the round-2 section governs.

- R1-1 (blocker, restore reactivates a revoked credential): fixed by D-1 (sessions forced `gone`; credential journal B1 applied and verified before publication and at startup; reconcile only by explicit flag, CR-17); DECISION FOR THE LEAD.
- R1-2 (blocker, finished work runnable twice): fixed by D-2 W2 (progressed work stalled by legal transitions, never re-offered); positive and progressed rehearsals separated; DECISION FOR THE LEAD.
- R1-3 (blocker, manifest unbound to the database): restore pins the snapshot bytes in an owner-only candidate, hashes, strictly opens and compacts that same file, and cross-checks format, generation, last sequence, hat and origin; basename only; owner-only checks; one test per mismatch.
- R1-4 (blocker, lock across replacement): `<root>/store.lock` taken by every opener in `storage.Open`/`Create`; backup copied (never renamed away); atomic replace; interrupt and race tests on three OSes.
- R1-5 (blocker, generation reuse): compact mode requires equal content digest, not equal generation; unique backup names; CR-S5-6 asks the seam for content-hash snapshot names; the reuse sequence is a WP14 test.
- R1-6 (blocker, FR-09 incomplete): three rules, one per FR-09 kind, with eligibility, age and protected cases; each kept class names its missing datum.
- R1-7 (blocker, live receipt deletion): receipts are matched to their exact scope with the registry's hash; only ended sessions' receipts are deleted; two-session and changed-body tests; `seat_report` excluded.
- R1-8 (blocker, retention accounting): one transaction per rule with collect-then-recheck, deletions and their counter in the same transaction, log after commit; three tests.
- R1-9 (blocker, ages not exercisable): aged records seeded by `store_write` timestamps; first retention pass 5 s after ready; the harness waits on the `retention.<rule>` counter; exact boundaries in WP11 unit tests with a fake clock; compaction uses a fixture with freed pages and requires a strictly smaller file and equal digest.
- R1-10 (blocker, snapshot in the write transaction): `Outside` op: authorize in a short read transaction, then `SnapshotStore`; offline fallback removed; HTTP refusal `state_conflict` with `role` `snapshot_directory` (OP-6).
- R1-11 (blocker, 9.7 read gaps): record families paged by id with `after` and `limit` through HTTP, status and CLI; index families counted, never listed; no hash or raw key exposed; every family exercised.
- R1-12 (blocker, page refusals): 401 opaque for invalid bearers and 403 with `capability` `operator` for a valid wrong kind, both before rendering; same authorized read for HTML and JSON.
- R1-13 (blocker, counters lost): piggyback flush plus an owner-only carry file at graceful shutdown; mark moves in `OnCommitted`; restart test; statuses from the catalogue (`ok`, `refused`, `uncertain`) and `codes.<code>`.
- R1-14 (blocker, sweeper heartbeat): `Sweeper.Observe` after each `Sweep` with its outcome; Ticker path and clock untouched; `failing` state; source and counter per component.
- R1-15 (blocker, logger values and paths): registered value sets plus typed numeric fields; transport, panic and early refusals routed through the writer; CR-S5-5 for the Streams exception; secret-marker tests.
- R1-16 (blocker, migration row): stored row mirrors the frozen schema (common fields, nullable `finished_at`); public `MigrationView` without the snapshot path; synthetic step registered in the test binary; `--plan` live check moved before the restart; older-format snapshots: refused, and restoring one is slice 5b (migrate the snapshot, then restore).
- R1-17 (blocker, cli budget): recursive required-member shapes budgeted (45 lines); recount at the seam merge; D-3 to the lead.
- R1-18 (blocker, dependency cycle): `status/api.go` and `types.go` moved to WP08, ahead of WP11 and WP12; every owned path literal, including `store.go`, `server.go`, test files, `cli/api.go`, the seam handler and `target-design.md`.
- R1-19 (blocker, contract tooling): WP01 owns the catalogue subset, shared snapshots, fixtures and package-aware `shapetest`; WP02 and WP03 own disjoint surface and vector groups; WP04 runs the full gate; HTTP work (WP13) is separate from maintenance (WP11); harness (WP17) separate from rehearsals and measurement (WP18).
- R1-20 (blocker, integration commands): WP18 builds a fresh platform executable and requires zero gaps for slice 5; WP19's dry run passes real arguments; the restore rehearsal is named in CI on three OSes.
- R1-21 (note, OI-56): the ruling's population and under-1 s bound; time the complete `storage.Open` on the stopped store, fixture construction excluded; record counts, elapsed time and runner class; the status read measured at the same population.
- R1-22 (note, item 7 filter): pending consumption regardless of the handover facet; age restarts when a delivery returns to `pending`; tests at the threshold, both live states and after handover; `left` added to the summary.

## Post-plan review round 2 (Codex gpt-6.2-astra, 2026-11-29) and final fold

Round 2 returned REVISE; the review cap is reached and the lead ruled (21:09Z, 21:21Z). Status after the fold:

- R1-1: closed by construction: every credential and key is revoked in the restored store; nothing pre-restore authorizes.
- R1-2: closed by construction: all open work is stalled and never offered again.
- R1-3: resolved in round 1; kept.
- R1-4: closed: the seam's non-blocking `LockRoot`, taken first by every opener, held through restore and compact.
- R1-5: closed: content-hash snapshot names (CR-S5-6, in the seam); `--confirm` binds the snapshot hash and the live file's hash under the lock.
- R1-6: closed: `session.leave` receipts protected (effect survives); rules pair each receipt with its effect.
- R1-7: closed: same-body replay and a `seat_report` survivor added to WP11's tests.
- R1-8, R1-9, R1-12, R1-17, R1-21: resolved in round 1.
- R1-10: closed: slice-5 schemas carry their own refusal-data superset; the concurrency test attributes the generation increment.
- R1-11: closed: `storage/retry_keys` counted, never listed; page-two test on `messaging/messages`.
- R1-13: closed by R2-10.
- R1-14: closed; interval from `manager.SweepInterval` (250 ms).
- R1-15: closed: `tx.Rules()` captured in storage and logged after commit, including authorization-time rules and sweeps via `Observe`.
- R1-16: closed: the stored row and the public view validate against their own schemas.
- R1-18: closed: see R2-11 and R2-12.
- R1-19: closed: WP01 owns `surfaces.md` (Transport table), `contract-tests.md` and the fixtures' schema closure.
- R1-20: closed: see R2-13.
- R1-22: note kept: the pending age uses the delivery's `updated_at` while `pending`; slice 1 writes no handover facet, and slice 4, which does, must add a durable pending-since member (recorded for 5b/4).
- R2-1: closed by construction (no journal).
- R2-2: closed by construction: every session retired; no continuity proof survives; mail to old sessions is lost (accepted data loss).
- R2-3: closed by construction (no journal).
- R2-4: closed by construction: every registration key revoked; every session retired.
- R2-5: closed by construction: all open work stalled, no comparison with the live store.
- R2-6: closed by construction: a pre-restore attempt's bearer is revoked, and under a new session R-02 refuses it; vector in WP18; the runbook discards such attempts.
- R2-7: fixed: the seam's `LockRoot`; prompt `busy`; covered on three OSes.
- R2-8: closed by construction: compaction is a separate command that writes no record.
- R2-9: fixed: receipts paired with surviving effects; supersession separated from departure; scope found by hash over `Deps.Ended`; `committed` only.
- R2-10: fixed: carry batches with an id and a marker row, applied exactly once; flushes only inside transactions that already write.
- R2-11: fixed: WP08 depends on WP05 and WP06; waves rebuilt; `routes_test.go`, `manager/api.go`, `cli/render.go` owned.
- R2-12: fixed: `api.Reset` is the offline composition, passed in by `cmd/agent-bus`.
- R2-13: fixed: the slice-1 full-suite gate stays on Linux; slice-5 rehearsals on all three OSes; both live-check guards and a new root.
- R2-14: closed: no budget row changes in slice 5 (D-3).

