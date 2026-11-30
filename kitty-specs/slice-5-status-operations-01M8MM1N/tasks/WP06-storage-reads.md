---
work_package_id: WP06
title: 'storage: inspection, receipts, migration journal read, rule capture, install-to-migrate import edge'
dependencies:
- WP04
requirement_refs:
- FR-003
- FR-012
- FR-015
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: d20be8df8f084f9478fbe5a28b69402f79618a30
created_at: '2026-11-29T23:09:25.711495+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/inspect.go
- internal/storage/inspect_test.go
- internal/storage/receipts.go
- internal/storage/receipts_test.go
- internal/storage/migrations.go
- internal/storage/migrations_test.go
- internal/storage/records_rules_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/storage/inspect.go
- internal/storage/inspect_test.go
- internal/storage/receipts.go
- internal/storage/receipts_test.go
- internal/storage/migrations.go
- internal/storage/migrations_test.go
- internal/storage/api.go
- internal/storage/records.go
- internal/storage/records_rules_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: storage: inspection, receipts, migration journal read, rule capture, install-to-migrate import edge

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Give `internal/storage` the read surfaces slice 5 builds on: per-family statistics and paged record
metadata (principle 9.7, every family has a read), the retry-receipt list and drop used by retention, the
`storage/migrations` journal read, and capture of the rule names applied in a write transaction. Also add
the one import-graph edge `internal/install -> internal/storage/migrate` that WP14 and WP15 need.

## Context

- Consumers: WP08 names `storage.MigrationView`; WP11 (retention) calls `Receipts`, `DropReceipt`,
  `ReceiptHash`; WP12 (status) calls `Registered`, `FamilyStats`, `InspectRecords`, `FileBytes`;
  WP13 (api) logs one `rule_applied` line per name in `tx.Rules()` after each write commit; WP15 calls
  `tx.Migrations()` for `controller migrate --journal`; WP14 and WP15 import `internal/storage/migrate`
  from `internal/install`. The signatures below are FROZEN for those WPs.
- Real code you build on (read it first):
  - `internal/storage/api.go`: `Family{Name "owner/family", Kind Record|Index, Shape}`, `RecordMeta`
    (`schema_version`, `id`, `revision`, `generation`, `created_at`, `updated_at`, `last_change`),
    `Change{By "command"|"rule", Name, Actor}`, `Store{engine, families map[string]Family, ...}`,
    `Tx{store, engine, now, change, generation, writable, wrote, committed, ...}`.
  - `internal/storage/records.go`: `Bucket.Get/Put/Delete/PutRecord/PutIndex`; every mutation goes
    through `tx.write` (`tx.go`), which calls `tx.checkStamp()` (time and change required).
  - `internal/storage/scan.go`: `Bucket.Scan(family, prefix, fn)`; `EngineTx.Scan(owner, family, start, fn)`.
  - `internal/storage/retry.go`: receipts live in `storage/retry_keys`, keyed by
    `hex(sha256(contract.Canonical([]any{scope, key})))`; the stored record (`receipt`) has `operation`,
    `intent_sha256`, `owner`, `state` (`committed`|`in_progress`), `result{status, code, http_status, data}`,
    `committed_at`, `replays`.
  - `internal/storage/migration.go` (the seam, merged in kentonium3/agent-bus#23): the journal row is
    written by `MigrationStore.Apply` as `storage.JournalRow` into `storage/migrations` keyed by
    `[]any{uint64(from)}`; its `FinishedAt` is a Go `string`, but the frozen schema
    `store.storage.migrations:1` (`migrationShape` in `families.go`) allows `finished_at` to be null.
  - `internal/storage/hooks.go`: `OnCommitting` runs before commit; `OnCommitted` runs after durable
    commit and "cannot access the transaction or reenter the store".
- **Correction to the plan's sketch (recorded at prompt writing):** the plan put rule capture in
  `records.go` only, but `Tx` is declared in `internal/storage/api.go`, so a `rules` field needs an edit
  there. This WP therefore also owns `internal/storage/api.go` and makes exactly two struct-field additions
  in it: `rules []string` on `Tx` (for T027) and `reopenTime time.Duration` on `Store` (unused here; WP07
  fills it, so WP07 does not need to edit `api.go`). No other change to `api.go`.
- **Correction:** the seam already has `storage.JournalRow` (the writer's type). Do not redeclare it. Your
  `MigrationRow` is the READ form (nullable `finished_at`, common fields); `MigrationView` is the public
  projection without the snapshot path.
- Size: storage is at 2,022 of 2,600. Budget for this WP: about 150 non-test lines (inspect ~60,
  receipts ~35, migrations ~30, rule capture ~10, api.go +2).

Frozen interfaces (plan.md "storage (WP06, WP07)", corrected to the code):

```go
// inspect.go
type FamilyStat struct { Name, Owner string; Kind FamilyKind; Records int; LastGeneration uint64 }
type MetaPage struct { Items []RecordMeta; Next string }
func (s *Store) Registered() []Family                                   // sorted by Name
func (tx *Tx) FamilyStats() ([]FamilyStat, error)                        // every registered family, sorted by Name
func (tx *Tx) InspectRecords(family, afterID string, limit int) (MetaPage, error)
func (s *Store) FileBytes() (int64, error)
var ErrNotListable error   // InspectRecords on an index family or storage/retry_keys
var ErrUnknownCursor error // afterID names no record of the family
// receipts.go
type Receipt struct { Hash, Operation, Owner, State string; CommittedAt time.Time; Data json.RawMessage }
func (tx *Tx) Receipts(operation string) ([]Receipt, error)
func (tx *Tx) DropReceipt(hash string) error
func ReceiptHash(scope []any, key string) (string, error)
// migrations.go
type MigrationRow struct { RecordMeta; FromVersion, ToVersion int; Snapshot string;
    GenerationBefore, GenerationAfter uint64; StartedAt string; FinishedAt *string; Result string }
type MigrationView struct { Sequence uint64; FromVersion, ToVersion int; GenerationBefore, GenerationAfter uint64;
    StartedAt string; FinishedAt *string; Result string }
func (tx *Tx) Migrations() ([]MigrationView, error)
// records.go
func (tx *Tx) Rules() []string
```

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- Never edit a seam file (`internal/storage/migration.go`, `lock.go`, `format.go`, `hooks.go`,
  `internal/storage/migrate/*`). Never change the storage format or any registered family shape.
- No read surface exposes a key hash, raw key, record value or credential. `InspectRecords` returns only
  the common fields.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP06 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T024: inspect.go: family stats, record metadata pages, file size

**Purpose**: the 9.7 metadata read (FR-003) and the store section's file size.

**Steps**:
1. `Registered()`: return a copy of `s.families` values sorted by `Name`.
2. `FamilyStats()`: works in a read (`View`) or write transaction. For each registered family, split
   `Name` into owner and family, count entries with `tx.engine.Scan(owner, family, nil, ...)`; for record
   families decode only `generation` from each value (a small struct with `json:"generation"`) and keep the
   max as `LastGeneration`; index families report `LastGeneration` 0. Return sorted by `Name`.
3. `InspectRecords(family, afterID, limit)`:
   - `family` is qualified (`messaging/messages`). Unknown family: return an error wrapping `fs.ErrNotExist`.
   - Index family, or `storage/retry_keys` (its ids are registry hashes): return `ErrNotListable`.
   - `limit` outside 1..100: return an error (the HTTP and CLI layers validate first; this is a guard).
   - Scan in key order; decode each value into `RecordMeta` only (never expose other members); if `afterID`
     is non-empty, skip entries up to and including the first whose `id == afterID`; if none matches, return
     `ErrUnknownCursor`. Collect up to `limit` items; set `Next` to the last item's `id` when at least one
     more entry follows, else `""`.
4. `FileBytes()`: the size of the open database file (`s.engine.(*Bolt).db` → `os.Stat(db.Path())`). If the
   engine is not a `*Bolt` (tests with a fake engine), return 0 and no error.

**Files**: `internal/storage/inspect.go` (new, ~60 lines), `internal/storage/inspect_test.go` (new).

**Validation** (`inspect_test.go`, reuse helpers in `helpers_test.go`):
- A store with 3 registered families and known contents gives the exact counts and last generations.
- Page two of `messaging/messages` (register a test family of that name, or use the product families if
  helpers provide them): 5 records, `limit` 2 → pages `[a b]` `Next=b`, `[c d]` `Next=d`, `[e]` `Next=""`.
- An index family and `storage/retry_keys` give `ErrNotListable`; a bad cursor gives `ErrUnknownCursor`.
- Items carry only common fields (marshal an item; assert no extra member names).
- `FileBytes` > 0 for a bbolt store.

### Subtask T025: receipts.go: receipt list, drop, hash

**Purpose**: what WP11's three retention rules need (FR-012).

**Steps**:
1. `ReceiptHash(scope, key)`: exactly the computation in `retry.go`'s `retry()`:
   `hex(sha256(contract.Canonical([]any{scope, key})))`. Do not edit `retry.go`; duplicate the two lines and
   pin equality with a test.
2. `Receipts(operation)`: scan `storage/retry_keys`; decode each value (the `receipt` struct in `retry.go`
   is in the same package, reuse it); keep those whose `operation` matches (empty `operation` = all); map to
   `Receipt{Hash: id, Operation, Owner, State, CommittedAt: parsed committed_at, Data: result.data}`. A value
   that fails to decode or parse returns the `corrupt("storage", "retry_keys")` refusal.
3. `DropReceipt(hash)`: write transaction only; delete the `storage/retry_keys` record keyed
   `[]any{hash}` through `Bucket.Delete` (so the change stamp and generation rules apply; the caller has set
   `tx.Change(Change{By: "rule", Name: <rule>})`). Deleting an absent hash is a no-op returning nil.

**Files**: `internal/storage/receipts.go` (new, ~35 lines), `internal/storage/receipts_test.go` (new).

**Validation**:
- `Reserve(scope, key, …)` then `Receipts(op)` returns one receipt whose `Hash == ReceiptHash(scope, key)`.
- Filtering by operation; `in_progress` receipts are listed with their state (the caller protects them).
- `DropReceipt` removes it; `Reservation(scope, key)` then reports not found; the generation advanced once.
- `DropReceipt` on a read transaction fails; on an absent hash is nil and writes nothing (generation unchanged).

### Subtask T026: migrations.go: the journal read

**Purpose**: `controller migrate --journal` and the status migrations section (FR-015).

**Steps**:
1. `MigrationRow` mirrors the stored record `store.storage.migrations:1` (all common fields via embedded
   `RecordMeta`, plus `from_version`, `to_version`, `snapshot`, `generation_before`, `generation_after`,
   `started_at`, `finished_at` (nullable, `*string`), `result` (`applied`|`failed`)), with JSON tags equal to
   the stored member names.
2. `Migrations()`: scan `storage/migrations` in key order; decode each value strictly with the registered
   family shape (`contract.Decode(value, family.Shape)`, refusal → `corrupt("storage", "migrations")`), then
   unmarshal into `MigrationRow`; project to `MigrationView` with `Sequence` = the key's uint64 part, and no
   `Snapshot` (the snapshot path is never exposed).
3. JSON tags of `MigrationView`: `sequence`, `from_version`, `to_version`, `generation_before`,
   `generation_after`, `started_at`, `finished_at`, `result`. Check them against the `controller.migrate`
   response schema WP03 wrote (`docs/design/slice-5-contracts/schemas/cli/controller.migrate.response.schema.json`,
   the journal item definition); the schema wins.

**Files**: `internal/storage/migrations.go` (new, ~30 lines), `internal/storage/migrations_test.go` (new).

**Validation**:
- Write one journal row the way the seam does (use `storage.WithMigrationStore` + `MigrationStore.Apply`
  with a no-op apply in a test store, or the seam's test helpers if exported) and read it back.
- A row with `finished_at: null` (written directly with `PutRecord` in a test, as the schema allows) reads
  with `FinishedAt == nil`.
- The stored row validates against `docs/design/slice-1-contracts/schemas/store/storage-migrations.schema.json`
  and the returned view (marshalled) validates against the journal item of the slice-5 migrate response
  schema (test-only `github.com/santhosh-tekuri/jsonschema/v6`, pattern in
  `internal/membership/choices_test.go`). The view has no `snapshot` member.

### Subtask T027: rule capture: `tx.Rules()`

**Purpose**: WP13 logs one `rule_applied` line per rule applied in a write transaction, including rules
applied at authorization time (pipeline step 3c) and by the sweeper (R1-15).

**Steps**:
1. `api.go`: add `rules []string` to `Tx` (and `reopenTime time.Duration` to `Store`, for WP07; nothing else).
2. `records.go`: add an unexported `func (tx *Tx) noteRule()` that, when `tx.change.By == "rule"` and
   `tx.change.Name` is not yet in `tx.rules`, appends it. Call it at the top of each successful mutation in
   `Put`, `Delete` (only when a record was actually deleted) and `PutRecord` (after the write succeeds).
   `PutIndex` goes through `Put`, so it is covered.
3. `Rules()`: returns a copy of `tx.rules` (distinct names in first-applied order). It is a pure field read,
   so it may be called from an `OnCommitted` callback that captured the `*Tx` (the hook's "no access"
   rule is about store operations). After a rollback the list is meaningless; callers only read it after a
   successful commit.
4. Do NOT change `checkStamp`, `write`, or any behaviour of existing writes.

**Files**: `internal/storage/records.go` (~10 lines), `internal/storage/api.go` (+2 lines),
`internal/storage/records_rules_test.go` (new).

**Validation** (`records_rules_test.go`):
- In one `Update`: write with `Change{By:"command"}` (no rule), then `Change{By:"rule", Name:"session_lease"}`
  twice, then `Change{By:"rule", Name:"delivery_stalled"}`; register `OnCommitted` reading `tx.Rules()`:
  exactly `["session_lease", "delivery_stalled"]`.
- A rule-attributed `Delete` of an absent record adds nothing.
- An authorization-shaped transaction (a rule write followed by a command write in the same tx, as the
  pipeline does) still lists the rule.
- A read transaction's `Rules()` is empty.

### Subtask T028: buildgate: the install-to-migrate edge

**Purpose**: WP14 (`controller restore` reads snapshots through `internal/storage/migrate`) and WP15
(`controller migrate --plan` uses `migrate.Steps` and `migrate.ReadFormat`) import
`internal/storage/migrate` from `internal/install`. The seam allowed `internal/api -> internal/storage/migrate`
but not this edge.

**Steps**:
1. In `internal/buildgate/gates_test.go`, `allowedEdges["internal/install"]`, add
   `"internal/storage/migrate"`. That is the only change to this file: no budget row, no other edge, no
   exclusion.
2. Keep gofmt alignment of the map.

**Files**: `internal/buildgate/gates_test.go` (1 line).

**Validation**: `go test -run 'TestImportGraph' ./internal/buildgate` passes; nothing in `install` imports
`migrate` yet, so this only widens the allowance.

## Acceptance

Each command needs only this WP's declared dependency (WP04, which brings WP01 to WP03) plus `main`:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test -count=1 ./internal/storage/...
GOTOOLCHAIN=go1.27.4 go test -count=1 -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

The migrations test reads WP03's slice-5 schema (present via WP04). No acceptance step needs a WP that is
not in `dependencies`. storage must stay ≤ 2,600 (expected ~2,172 after this WP).

## Definition of Done

- All frozen signatures exist and behave as specified; no read exposes a hash, raw key or value.
- `Rules()` lists distinct rule names in order, readable from `OnCommitted`, covering authorization-time rules.
- `api.go` has exactly the two field additions; no seam file changed; storage format unchanged.
- The one buildgate edge row added; all buildgate gates pass.
- Each of T024 to T028 recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Paging by id vs key order**: composite keys may not sort by `id`. Mitigation: pages follow key order and
  the cursor is resolved by scanning; cost is linear, fine at the OI-56 population (5,000 messages).
- **Receipt hash drift**: a duplicate of `retry()`'s hash could diverge. Mitigation: the equality test.
- **Write-path regressions**: rule capture touches every mutation. Mitigation: one guarded append, the full
  `./internal/storage/...` suite must stay green.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Check `api.go` gained only `Tx.rules` and `Store.reopenTime`, and no seam file is touched.
- Check `InspectRecords` refuses index families and `storage/retry_keys`, and returns common fields only.
- Check `ReceiptHash` is pinned to `retry.go` by a test, and `DropReceipt` goes through `Bucket.Delete`.
- Check `MigrationView` omits the snapshot path and both schemas validate in tests.
- Check the buildgate diff is exactly one edge entry.
