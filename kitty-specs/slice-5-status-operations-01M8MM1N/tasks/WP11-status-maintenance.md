---
work_package_id: WP11
title: 'status: heartbeats, counters and carry file, retention rules, maintenance loop'
dependencies:
- WP06
- WP08
requirement_refs:
- FR-005
- FR-006
- FR-012
- FR-013
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 51c0c3dce118fc4f427acb1a87c7a05bb88ebb21
created_at: '2026-11-29T23:25:10.505086+00:00'
subtasks:
- T044
- T045
- T046
- T047
- T048
- T049
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/status/
create_intent:
- internal/status/heartbeats.go
- internal/status/heartbeats_test.go
- internal/status/counters.go
- internal/status/counters_test.go
- internal/status/retention.go
- internal/status/retention_test.go
- internal/status/maintain.go
- internal/status/maintain_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/status/heartbeats.go
- internal/status/heartbeats_test.go
- internal/status/counters.go
- internal/status/counters_test.go
- internal/status/retention.go
- internal/status/retention_test.go
- internal/status/maintain.go
- internal/status/maintain_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP11: status: heartbeats, counters and carry file, retention rules, maintenance loop

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement the status component's running state: in-memory heartbeats, counters that persist only by riding
on writes that happen anyway (plus an exactly-once carry file across a graceful restart), the three
retention rules of FR-09 with their stated ages, and the maintenance loop that drives beats and retention.

## Context

Design decisions this WP carries (plan "Expiry, rule sweeps, maintenance and the restart floor",
"Counters carry (R2-10)", "Retention rules", research R2, R8, R9):

- **Every stored write advances the store generation.** The restore confirmation digest and the seam's
  rollback window depend on an idle server keeping its generation. Therefore: heartbeats are process state
  (CR-S5-2, approved); counters never get a transaction of their own; a retention pass that finds nothing
  writes nothing.
- **Heartbeats** (`fresh`, `failing`, `stale`, `unknown`) record completed work and its outcome:

  | Component | Source (who calls `Beat`) | Interval | Failure counter |
  |---|---|---|---|
  | `api` | this WP: `Maintain` calls `Deps.Ready()` (passed in by WP13) at start and every 30 s and beats `api` with the outcome | 30 s | `beats.api.failures` |
  | `sweeper` | WP13: `manager.Sweeper.Observe` after each sweep | `manager.SweepInterval` (250 ms) | `beats.sweeper.failures` |
  | `maintenance` | this WP: once at start, then at the end of each 30 s pass | 30 s | `beats.maintenance.failures` |

  State: use WP08's `BeatState(b, interval, now)` (never re-implement it): never observed -> `unknown`
  (never `ok`, principle 9.6); `now - b.At > 3 * interval` -> `stale`; else `!b.OK` -> `failing`; else
  `fresh`. `Beat()` is the ONLY place a failure is counted: each `!OK` beat adds 1 to
  `beats.<component>.failures` (WP13's `Observe` only calls `Beat`). `LoadCounters` is the ONLY place
  `server.starts` is incremented (WP13 does not count it). Maintain beats `api` and `maintenance` once
  immediately when it starts (the caller starts it at ready), so heartbeats read `fresh` right after start.
- **Counters** (data-model "Counter names"): `server.starts`; `requests.<status>` for `ok`, `refused`,
  `uncertain`; `codes.<code>`; `retention.<rule>`; `snapshots.taken`; `beats.<component>.failures`.
  Non-negative, never reset. Stored in `status/counters` (key `[name]`, record `{common fields, value}`,
  frozen schema `store.status.counters:1`; the registered shape is `countersShape` in observations.go).
- **Retention rules** (FR-012, FR-013). "Ended" = `left` or `retired`, the ids `Deps.Ended` returns. Only
  receipts with `state` `committed` are ever deleted. Each receipt goes only with its effect or when its
  effect no longer matters and no caller can reach it (an ended session's bearer is refused at pipeline step
  3c before the registry is read).

  | Rule | Deletes | Eligible when | Age (from) |
  |---|---|---|---|
  | `superseded_observation` | a `status/observations` record **and its exact receipt**, together | its `source` session is ended; `source` is not `seat:` | 7 days (`received_at`) |
  | `replay_receipt` | an `observation.report` receipt whose observation is not the stored one | its scope is an ended session S: `storage.ReceiptHash([]any{"session", S}, data.observation.id) == receipt.Hash` for some S in `Deps.Ended` | 24 h (`committed_at`) |
  | `settled_reservation` | a `session.refresh` receipt | `data.session.id` names an ended session | 7 days (`committed_at`) |

  Protected (never deleted): the receipt of the stored observation while the observation exists (only
  `superseded_observation` removes the pair); every receipt of an `idle`, `working` or `gone` session;
  `in_progress` receipts; receipts of every other operation (their effects survive as records: sends,
  assignments, finishes, acknowledgements, joins, `session.leave`, removals, registrations, revocations);
  `seat:` observations. Any other receipt is kept for slice 5b because its scope principal is stored only
  inside its hash (missing datum: the scope principal in clear).

  **Boundary convention (fixed here; WP02/WP04 contracts and WP18 seed with 60 s margins, so they agree):**
  a record is past its age iff `now - t > age` (strictly). At exactly `age` it is kept; at `age + 1 ms`
  it is deleted.
- **Timing**: first retention pass 5 s after ready, then every 600 s; maintenance beats every 30 s. One
  transaction per rule; the rule's deletion counter `retention.<rule>` is written in the same transaction as
  its deletions; the log line is written after commit; a rule with nothing to delete runs no write at all.

### Inputs from earlier WPs (exact names; read the merged code)

- WP08 (`internal/status/api.go`, `types.go`): `Deps{Sessions, Ended, Pending, Migrations, Logger, Server,
  Root}`, `Beat{Component, At, Interval, OK, Code}`, `BeatView{Beat; State}`, `RetentionRule{Name, Age}`,
  `RetentionView{RetentionRule; LastRun *time.Time; Deleted uint64}`, and the `Service` struct with the
  state fields for beats, counters and retention. **This WP may not edit api.go or types.go.** It needs, in
  the Service: a mutex-guarded beats map; a mutex-guarded pending-counter map, the held carry batch (id and
  counts) and the start-of-transaction bookkeeping; a mutex-guarded retention-view map; and overridable
  intervals for tests. If WP08's declarations lack one of these, STOP and report (the orchestrator amends
  WP08); do not redeclare the struct.
- WP06 (`internal/storage`): `type Receipt struct{ Hash, Operation, Owner, State string; CommittedAt
  time.Time; Data json.RawMessage }`; `func (tx *Tx) Receipts(operation string) ([]Receipt, error)`;
  `func (tx *Tx) DropReceipt(hash string) error`; `func ReceiptHash(scope []any, key string) (string,
  error)`. `Data` is the stored result's `data` (for `observation.report`: `{"observation": {"id", "applied"},
  "readiness"}`; for `session.refresh`: `{"session": {"id", ...}}`).
- WP05 (`internal/platform/log.go`, via WP08's `Deps.Logger`): `func (l *Logger) Log(level, component, event
  string, f Fields)` with `Fields{Operation, Status, Code, Rule string; DurationMS, Count, Generation int64}`.
  Use the event names the `local.log-line:1` schema (WP02, `docs/design/slice-5-contracts/schemas/local/
  log-line.schema.json`) registers for a retention run and a heartbeat failure; read that schema, do not
  invent names. A nil Logger is allowed in tests (no line).
- Existing storage: `tx.OnCommitting(fn)` runs before commit and may register further hooks;
  `tx.OnCommitted(fn)` runs after durable commit; `tx.Generation()` is the begin generation until the first
  write, then the new one (storage `tx.write`); `store.Update`/`View`; `Bucket.PutRecord`, `Delete`, `Scan`.
- `platform.WriteAtomic(path, data, perm)`: temp file, sync, rename, directory sync (durable publication).
- status observations (existing): key `[source, subject]`, record `observationRecord{ObservationID,
  Subject, Value, ObservedAt, IntervalSeconds, ID, Source, ReceivedAt, ContentSHA256}`; subjects
  `wake_readiness`, `wake_notification`, `seat_report` (seat records have `source` `seat:<name>` and no
  observation id). The observation retry key is the `observation_id`, scope `["session", S]`
  (`internal/api/retry.go`, `KeyFromObservationID`).

### Interfaces this WP implements (plan; exact signatures, semantics corrected here)

```go
func (s *Service) Beat(b Beat)
func (s *Service) Beats(now time.Time) []BeatView           // api, sweeper, maintenance, in that order
func (s *Service) Count(name string, delta uint64)          // in memory, goroutine-safe
func (s *Service) LoadCounters(tx *storage.Tx) error         // at start, in a read transaction
func (s *Service) FlushCounters(tx *storage.Tx) error        // called at the START of a write transaction
func (s *Service) RetainRule(tx *storage.Tx, rule string, now time.Time) (int, error)
func (s *Service) Maintain(ctx context.Context, store *storage.Store) error
func (s *Service) WriteCarry() error                         // graceful shutdown only
// RetentionRules is declared by WP08 in types.go (this order); use it, do not redeclare it.
```

**Correction to the plan's `FlushCounters` sketch.** Storage has no "has this transaction written yet"
accessor before commit (`tx.Wrote()` is true only after commit). So `FlushCounters(tx)` is the registration
call itself: WP13 calls it at the start of every write transaction the server runs (requests, retention),
before any write. It records `start := tx.Generation()` and registers `tx.OnCommitting` with a hook that
flushes only if `tx.Generation() != start` (the transaction already wrote, so the flush adds no generation
step), and an `tx.OnCommitted` that marks the flushed deltas as persisted. A transaction that wrote nothing
flushes nothing. Tell WP13's reviewer this contract in your PR note.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No sanctioned out-of-map edits. Status writes only status records; receipts are deleted only through
  storage's `DropReceipt` inside status's transaction (storage owns the receipt family).
- No log line, counter name or carry file carries a bearer, hash, retry key, body or path. The carry file
  path is `Deps.Root` + `counters.carry.json`; never log it.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.
Implementation command (run by the orchestrator, not the implementer):
`spec-kitty agent action implement WP11 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T044: heartbeats

**Purpose**: per-component liveness that never claims health it has not seen.

**Steps**:
1. `internal/status/heartbeats.go`: `Beat(b)` stores the latest beat per component under the mutex; when
   `!b.OK` it calls `s.Count("beats."+b.Component+".failures", 1)`.
2. `Beats(now)` returns a `BeatView` for each of `api`, `sweeper`, `maintenance` in that order, with the
   state rule above. A never-observed component returns `BeatView{Beat: Beat{Component: c}, State:
   "unknown"}` (zero `At`; WP12 renders it as null).
3. A `Beat` for any component other than the three is not stored (only the three registered components
   exist; the log registry has the same three).
4. Nothing here touches the store.

**Files**: `heartbeats.go` (~40 lines).

**Validation**: T049 (`unknown` before any beat; `fresh`; `failing` after an error outcome; `stale` at
3 intervals + 1 ms but not at exactly 3 intervals; failure counter increments; concurrent `Beat` under
`-race`).

### Subtask T045: counters: `Count`, `LoadCounters`, `FlushCounters`

**Purpose**: counts that persist without ever causing a write.

**Steps**:
1. `internal/status/counters.go`: `type counterRecord struct{ storage.RecordMeta; Value uint64
   \`json:"value"\` }` (matches `countersShape`).
2. `Count(name, delta)`: add to the pending map under the mutex. Names are built only from registered
   values (the catalogue statuses and codes, the three rules, the three components).
3. `LoadCounters(tx)` (read transaction at start, before the server serves): adds 1 to `server.starts`
   pending; reads the carry file (T046).
4. `FlushCounters(tx)`: as corrected above. The OnCommitting hook, under the mutex, takes a snapshot of the
   pending deltas (and the held carry batch, T046); for each name reads the stored row (absent = 0), writes
   `value + delta` with `PutRecord("counters", []any{name}, rec)` (keep the transaction's current change; do
   not set a rule, so `tx.Rules()` gains nothing from a flush). The OnCommitted hook subtracts the flushed
   snapshot from pending. On rollback nothing is subtracted, so the counts flush with a later write.
5. Writers are serialized by the store (one writer at a time), so one flush is in flight at once; `Count`
   may run concurrently and must not be lost (subtract the snapshot, do not clear the map).

**Files**: `counters.go` (~90 lines with T046).

**Validation**: T049 (a read-only transaction or a write transaction that wrote nothing leaves counters
unflushed and the generation unchanged; a transaction that wrote flushes; a rolled-back one keeps the
pending counts; increments during a flush are kept).

### Subtask T046: carry file across a graceful restart

**Purpose**: read-only counts (refusals, status reads) survive a graceful restart, exactly once (R2-10).

**Steps**:
1. File `<Deps.Root>/counters.carry.json`, owner-only (`0o600`), content valid against
   `local.counters-carry:1` (WP02's `docs/design/slice-5-contracts/schemas/local/counters-carry.schema.json`;
   read it for member names; expected `schema_version`, `batch`, `counts`). `batch` is 16 random bytes,
   lowercase hex.
2. `WriteCarry()` (graceful shutdown, after the last write transaction): if pending plus held is empty, do
   nothing; else write a new batch (new id, counts = held + pending) with `platform.WriteAtomic`. Replacing
   an older unmerged file is correct: its batch never got a marker row, so its counts move into the new batch.
3. `LoadCounters(tx)`: if the file exists, decode strictly (unknown member or bad value: return an error so
   startup reports it; never guess). If row `carry.<batch>` exists in `status/counters`, the batch was
   already applied: remove the file, merge nothing. Else hold the batch in memory.
4. In the flush hook (T045), when a batch is held: add its counts, write row `carry.<batch>` with `value 1`,
   delete every other `carry.*` row (scan `counters`), all in that same transaction; in OnCommitted remove
   the file (a failed removal is harmless because the marker row now exists; log nothing with a path)
   and clear the held batch.
5. `carry.*` rows are bookkeeping: WP12 excludes them from the counters section.

**Files**: in `counters.go`.

**Validation**: T049 crash cases: (a) crash before the merging commit (simulate: roll back the transaction,
reopen, `LoadCounters`): counts merged exactly once on the next write; (b) crash after commit, before file
removal (commit, keep the file, new Service, `LoadCounters`): file removed, nothing merged twice; (c) file
mode `0600` on POSIX.

### Subtask T047: the three retention rules (`RetainRule`)

**Purpose**: delete only records past their stated age, never a receipt whose effect survives.

**Steps**:
1. `internal/status/retention.go` with `RetentionRules` and `RetainRule(tx, rule, now) (int, error)`;
   unknown rule: error.
2. Load `ended := s.deps.Ended(tx)` into a set.
3. Collect, then recheck, then delete, all in `tx`:
   - `superseded_observation`: scan `observations`; candidates: `Source` in `ended`, not `seat:` prefixed,
     `now - received_at > 7 d`. For each: delete the observation record (`Delete("observations",
     []any{source, subject})`); compute `h := storage.ReceiptHash([]any{"session", source},
     rec.ObservationID)`; if a `committed` receipt with that hash exists in `tx.Receipts("observation.report")`
     drop it with `tx.DropReceipt(h)`. Count observations deleted.
   - `replay_receipt`: for each `committed` `observation.report` receipt with `now - committed_at > 24 h`:
     decode `data.observation.id` X; find S in `ended` with `ReceiptHash(["session", S], X) == r.Hash` (none:
     keep, scope unknown or live); keep if S's stored observation for either wake subject has
     `ObservationID == X`; else `DropReceipt`. Count drops.
   - `settled_reservation`: for each `committed` `session.refresh` receipt with `now - committed_at > 7 d`
     whose `data.session.id` is in `ended`: `DropReceipt`. Count drops.
4. If the count is 0, write nothing. Else, under `tx.Change(storage.Change{By: "rule", Name: rule})`
   (restore the previous change after), add the count to row `retention.<rule>` in the same transaction.
5. Record `LastRun` and `Deleted` (cumulative this process) in the retention view only in `OnCommitted`
   (a rollback records nothing); `LastRun` is updated even when nothing was deleted (no transaction write:
   update it directly after a no-op pass).

**Files**: `retention.go` (~110 lines).

**Validation**: T049 boundary and protection tests.

### Subtask T048: the maintenance loop (`Maintain`)

**Purpose**: drive beats and retention on the injected clock without new writes when idle.

**Steps**:
1. `internal/status/maintain.go`: `Maintain(ctx, store)` runs until `ctx` is done; returns `nil` on
   cancellation. Intervals: beat 30 s, first retention 5 s after start (the caller starts it at ready), then
   600 s; test overrides through the Service's interval fields.
2. Each retention pass: for each rule in order, one `store.Update` that calls `s.FlushCounters(tx)` first
   (so a deleting pass also flushes pending counts), then `RetainRule`. A rule returning 0 writes nothing, so
   its transaction changes no generation. After a committed deletion, log one line (`rule`, `count`,
   `generation`) through `Deps.Logger` from the OnCommitted callback (no store access there).
3. End of each pass (beat tick or retention pass): `s.Beat(Beat{Component: "maintenance", At: clock.Now(),
   Interval: 30 s, OK: err == nil, Code: <catalogue code or "">})`; an error is logged (no path, no value)
   and the loop continues.
4. Use the injected `platform.Clock` for `At`/`now`; use timers from a small internal ticker seam so tests
   can drive passes deterministically (no sleeps longer than a few milliseconds in tests).

**Files**: `maintain.go` (~60 lines).

**Validation**: T049 (first pass at 5 s, next at 605 s on the fake clock; a pass with nothing eligible leaves
the generation unchanged; cancellation returns promptly).

### Subtask T049: tests

**Purpose**: the acceptance list of the plan's WP11 row, with fakes for `Deps` and the fake clock.

**Steps** (each in the matching `_test.go`):
1. Heartbeats: as in T044.
2. Counters and carry: as in T045 and T046, including "no generation advance after a snapshot without domain
   work": record `G` (`tx.Generation()` in a View), run a maintenance pass with nothing eligible and several
   `Count` calls, read `G` again: equal.
3. Retention boundaries, for each rule, on a fake clock: records at `age - 1 ms` and exactly `age` kept,
   `age + 1 ms` deleted (seed receipts with `tx.Reserve` at a set `tx.SetNow`, observations through
   `PutRecord` at a set time).
4. Protection: a live (idle) session's observation receipt older than 24 h is kept, so a same-body replay
   still finds it (assert `tx.Reservation(["session", S], obsID)` still present) and a changed-body replay
   would still be `retry_key_reused` (same check; the pipeline's comparison is WP13/vector territory); the
   stored observation's receipt is kept by `replay_receipt` while the observation exists; a `seat_report`
   observation of an ended name survives; an `in_progress` receipt survives; a `message.send` receipt of an
   ended session survives; a `gone` session's receipts survive.
5. Pairing: `superseded_observation` deletes the observation and exactly its receipt, nothing else.
6. Accounting: `retention.<rule>` equals the number deleted, written in the same transaction (roll back the
   transaction: neither deletions nor counter persist); the log line appears only after commit.
7. Strict reopen after retention: close and `storage.Open` the store strictly; every remaining record
   decodes.

**Files**: four `_test.go` files (~350 lines).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test -race ./internal/status/...`.

## Acceptance

Run with only WP06 and WP08 (and what they already contain: WP04, WP05, main) merged:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test -race ./internal/status/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs WP12, WP13 or any later WP (`Deps` are faked in tests). Size: status 280 + WP08 70
+ this WP ~340 (gate 1,600).

## Definition of Done

- All eight methods and `RetentionRules` exist with the signatures above; the corrected `FlushCounters`
  contract is documented in a doc comment.
- An idle server never advances the generation through status (beats, counters, empty retention).
- The carry batch applies exactly once across crashes on either side of its commit.
- Retention deletes only eligible records strictly past age; every protected class survives; counter in the
  same transaction; log after commit.
- Tests above pass with `-race`; buildgate tests pass.
- Each subtask recorded with `spec-kitty agent tasks mark-status T044 T045 T046 T047 T048 T049 --status done`.

## Risks

- **Hidden generation steps**: any `PutRecord` in a transaction that would otherwise not write advances the
  generation. Guard every write path (flush, carry merge, retention counter) on "the transaction already
  writes" or "there is a deletion".
- **Lost increments**: clearing the pending map instead of subtracting the snapshot loses concurrent counts.
- **Missing WP08 state fields**: STOP and report rather than redeclaring the struct.
- **Hash scope mistakes**: a receipt is matched only by `ReceiptHash(["session", S], key)` for an ended S;
  never by a bare observation id (R1-7).

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Heartbeat state precedence and the strict `> 3 intervals` boundary; `unknown` never reads healthy.
- Flush only in a transaction that already wrote (generation compare), mark in OnCommitted.
- Carry exactly-once logic: marker row, older marker deletion, file removal after commit, startup check.
- Each retention rule against the table: eligibility, strict age, protected classes, pairing, `committed`
  only, counter in the same transaction, no write when nothing qualifies.
- No path, bearer, hash or key in any log line.
