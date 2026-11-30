---
work_package_id: WP13
title: 'api: status, page and snapshot routes, Outside ops, observe and logging, maintenance start, Reset composition; manager Observe'
dependencies:
- WP05
- WP07
- WP09
- WP10
- WP12
requirement_refs:
- FR-002
- FR-004
- FR-005
- FR-007
- FR-008
- FR-010
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: fce1eaf3ec870740357540141c7dd806775f405c
created_at: '2026-11-29T23:52:46.093226+00:00'
subtasks:
- T054
- T055
- T056
- T057
- T058
- T059
- T060
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/page.go
- internal/api/page_test.go
- internal/api/snapshot.go
- internal/api/snapshot_test.go
- internal/api/observe.go
- internal/api/observe_test.go
- internal/api/reset.go
- internal/api/reset_test.go
- internal/manager/sweeper_observe_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/op/op.go
- internal/api/wire.go
- internal/api/run.go
- internal/api/pipeline.go
- internal/api/routes.go
- internal/api/server.go
- internal/api/routes_test.go
- internal/api/page.go
- internal/api/page_test.go
- internal/api/snapshot.go
- internal/api/snapshot_test.go
- internal/api/observe.go
- internal/api/observe_test.go
- internal/api/reset.go
- internal/api/reset_test.go
- internal/manager/api.go
- internal/manager/sweeper.go
- internal/manager/sweeper_observe_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP13: api: status, page and snapshot routes, Outside ops, observe and logging, maintenance start, Reset composition; manager Observe

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Wire slice 5 into the HTTP server: the `controller.status` route (GET, operator), the `controller.snapshot`
route (POST, operator, unkeyed, run OUTSIDE the request transaction), the HTML status page at `GET /`, the
observe hook that counts and logs every request (including early refusals, transport errors and panics), the
maintenance loop and the stderr logger in `controller run`, the offline `Reset` composition that restore
calls, and `manager.Sweeper.Observe`.

## Context

Slice 1's server (package `internal/api`) routes `op.Op` descriptors by name (`routes()` in `routes.go`:
`controller.status` maps to `/v1/controller/status`), runs every request in `handler.snapshot`
(`pipeline.go`) inside ONE store transaction (`h.store.Update` when `operation.Bearers != 0`, `View`
otherwise), authorizes with `h.authorize`, decodes with `contract.Decode`/`DecodeQuery`, and writes
envelopes with `writeJSON`/`writeRefusal` (`server.go`). `ServeHTTP` returns `not_found` for unknown paths.
Transport errors go to `transportLog` (an `ErrorLog` writer) and panics are recovered in `ServeHTTP`; today
both print a fixed line with `log.New(os.Stderr, ...)`.

What this WP consumes (all merged before it starts, from its dependencies):

- WP05 `internal/platform/log.go`:
  ```go
  type Registry struct{ Events, Components, Operations, Rules, Codes []string }
  type Fields struct { Operation, Status, Code, Rule string; DurationMS, Count, Generation int64 }
  func NewLogger(w io.Writer, clock Clock, reg Registry) *Logger
  func (l *Logger) Log(level, component, event string, f Fields)
  ```
  Unregistered string values are replaced by the logger; the schema is `local.log-line:1`
  (`docs/design/slice-5-contracts/schemas/local/log-line.schema.json`, WP02). Use only event names that schema
  registers; the plan's set is `start`, `ready`, `request`, `rule_applied`, `retention_run`,
  `transport_error`, `request_panic`, `shutdown` (check the schema; it is authoritative).
- WP09 `internal/identity/reset.go` and `internal/membership/{reset,summary}.go`:
  ```go
  func (s *identity.Service) ResetAll(tx *storage.Tx) (identity.ResetCounts, error)
  func (s *identity.Service) MintOperator(tx *storage.Tx) (id, secret string, err error)
  func (s *membership.Service) RetireAll(tx *storage.Tx, now time.Time) (int, error)
  func (s *membership.Service) Summary(tx *storage.Tx) (membership.Summary, error)
  func (s *membership.Service) EndedSessions(tx *storage.Tx) ([]string, error)
  func (s *membership.Service) SessionScope(tx *storage.Tx, session string) (project, role, state string, found bool, err error)
  ```
- WP10 `internal/messaging/{pending,reset}.go`:
  ```go
  func (s *messaging.Service) PendingBefore(tx *storage.Tx, before time.Time) ([]messaging.PendingGroup, error)
  func (s *messaging.Service) StallOpenWork(tx *storage.Tx, now time.Time) (int, error)
  ```
- WP12 (and WP08/WP11 through it) `internal/status`:
  ```go
  type Deps struct { Sessions func(*storage.Tx) (SessionCounts, error); Ended func(*storage.Tx) ([]string, error)
      Pending func(tx *storage.Tx, before time.Time) ([]PendingGroup, error); Migrations func(*storage.Tx) ([]storage.MigrationView, error)
      Logger *platform.Logger; Server ServerInfo; Root string }
  func (s *Service) Beat(b Beat); func (s *Service) Count(name string, delta uint64)
  func (s *Service) LoadCounters(*storage.Tx) error; func (s *Service) FlushCounters(*storage.Tx) error
  func (s *Service) Maintain(ctx context.Context, store *storage.Store) error; func (s *Service) WriteCarry() error
  func (s *Service) Status(tx *storage.Tx, now time.Time, q StatusQuery) (StatusData, error)
  func RenderPage(w io.Writer, data StatusData) error
  ```
  Read the merged `internal/status/api.go` and `types.go` for the exact field names before writing adapters.
  `storage.MigrationView` and `tx.Migrations()`/`tx.Rules()` come from WP06, which WP12 depends on.
- The migrate seam (in `main`): `migrate.SnapshotStore(st *storage.Store, dest string) (migrate.Manifest, error)`
  takes a consistent copy from its own read transaction and publishes it durably into `dest`
  (`<root>/snapshots`). ONLY the server process calls it (principle 9.3); the CLI never opens a live store.
  `internal/api -> internal/storage/migrate` is already an allowed import edge.

Plan decisions this WP carries (plan.md "Request pipeline", "Store transaction model", "Expiry, rule sweeps,
maintenance", "api (WP13): the offline composition"):

- **Outside op (R1-10).** `controller.snapshot` authorizes in a SHORT READ transaction, then calls
  `SnapshotStore` after that transaction has closed, so the single writer is never held across the copy and
  publication. The generation does not change. A concurrent writer's increment is that writer's, not the
  snapshot's.
- **Status page (R1-12, lead ruling 3).** `GET /` requires the operator bearer. An invalid or missing bearer
  is 401 with the opaque `unauthenticated` envelope and `WWW-Authenticate: Bearer`; a valid bearer of another
  kind is 403 `forbidden` with `data.capability` `operator`; both exactly as a JSON route and BEFORE any
  rendering. On success the page is plain HTML (`Content-Type: text/html; charset=utf-8`) rendered by
  `status.RenderPage` from the same `Status` result as `controller.status`. No path, bearer or message body.
- **Observe (R1-13, R1-15).** Every request, including routing, method, media-type and body-size refusals
  and panics, increments `requests.<status>` (the catalogue status of the result code: `ok`, `refused`,
  `uncertain`; use `contract.Status(code)`) and `codes.<code>`, and writes exactly one `request` log line
  (operation, status, code, duration_ms). Transport errors log `transport_error`; panics log
  `request_panic`. After every write transaction's commit, one `rule_applied` line per name in `tx.Rules()`
  (rules applied at authorization time included). Never a bearer, retry key, request value or path in a line.
- **Counters flush (R2-10; contract as WP11 implements it).** Storage cannot tell before commit whether a
  transaction wrote (`tx.Wrote()` is true only after commit), so call `status.FlushCounters(tx)` at the
  START of every write transaction (each `Update` in the pipeline, retention and sweeps already go through
  status): it records the generation then, flushes only if the generation advanced by commit time (the
  transaction already wrote), and marks the counts saved only after the commit succeeds. It never opens a
  transaction of its own and never advances an idle generation. Read WP11's merged code for the exact hook
  form and follow it.
- **Maintenance.** `controller run` starts `status.Maintain(ctx, store)` next to the sweeper (beats every
  30 s; first retention pass 5 s after ready, then every 600 s; WP11 implements the loop) and calls
  `WriteCarry` at graceful shutdown. `LoadCounters` runs in the startup transaction (it alone increments
  `server.starts`). The `api` heartbeat: pass `Deps.Ready` = a func running the in-process `health.ready`
  read (no HTTP round trip); WP11's `Maintain` calls it at start and every 30 s and beats `api`. Do not run
  a probe loop of your own. manager cannot import status, so sweeper transactions do not call
  `FlushCounters`; counts still flush on the next writing request or retention pass (accepted, L5).
- **Logger.** `controller run`'s stderr carries the server log stream (CR-S5-5). Build the logger in
  `run.go` with `platform.NewLogger(os.Stderr, clock, registry)`. `api.Config` lives in `api.go`, which this
  WP does NOT own: do not add a field there; tests reach the logger through `wire`'s new parameter.
- **Reset (R2-12).** `api.Reset` is the offline composition restore calls on the CANDIDATE store: it wires
  the server components on the given store exactly as `wire()` does and runs the reset transaction. It is the
  only path from install to the components; `cmd/agent-bus` passes it in (WP16). See T059 for the exact type
  form, which must match WP14's.
- **Sweeper Observe (R1-14).** `manager.Sweeper` gains `Observe func(at time.Time, rules []string, err error)`,
  called after each `Sweep`; the Ticker path and the injected clock are untouched.

Size: api is 1,257 of 1,500 at the base (it counts `internal/api` and `internal/api/op`); this WP's budget is
165 lines; manager 491 of 700, budget 6. `internal/api/run_files.go`, `api.go`, `migrate.go`, `health.go`,
`longpoll.go` and `intake.go` are NOT owned: if you find you must change one, STOP and report.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No edit of `internal/api/migrate.go` (the seam's handler) or any file under `internal/storage/migrate/`.
- No new import edge is needed; `TestImportGraph` must pass unchanged (WP06 owns `internal/buildgate/gates_test.go`).

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane from
`lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane instead,
spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP13 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T054: The Outside op kind

**Purpose**: let an operation authorize inside a short read transaction and do its work after that
transaction has closed.

**Steps**:
1. In `internal/api/op/op.go`, add to `Op`:
   ```go
   // Outside runs after the authorizing read transaction has closed; c.Tx is nil.
   // Only operator, unkeyed operations may set it; Handle stays nil.
   Outside func(c *Call) (contract.Result, error)
   ```
2. In `routes.go`, accept a descriptor with `Outside != nil` and `Handle == nil`; still panic when both or
   neither are set, or when an Outside op has a key policy or a non-operator bearer.
3. In `pipeline.go`, branch at the top of `snapshot` (or a new small function it calls): for an Outside op run
   `h.store.View` for authorize + strict body decode (`contract.Decode` of the body against `operation.Shape`),
   keep the `Principal`, close the transaction, then call `operation.Outside(call)` with `call.Tx = nil` and
   `call.Now = h.clock.Now()`. A refusal from authorize or decode answers exactly as for any op. The result
   envelope is built with `contract.Envelope(operation.Name, result)` and `contract.HTTPStatus(result.Code, operation.OK)`.
4. Do not change any other op's path through the pipeline.

**Files**: `op.go` (+3), `routes.go` (+3), `pipeline.go` (+20).

**Validation**: a unit test in `snapshot_test.go` registers a test Outside op and asserts the store's
generation and `tx.Wrote()` are unchanged and that the Outside function observed no open transaction
(it can run its own `store.Update` without deadlock).

### Subtask T055: Routes: `controller.status` and `GET /`

**Purpose**: the operator status read as JSON and as HTML from one authorized read.

**Steps**:
1. In `page.go`, define the `controller.status` descriptor: `Name "controller.status"`, `Method GET`,
   `Bearers op.Operator`, `OK 200`, `Shape` = the query shape (`family` string, `after` string, `limit`
   integer 1 to 100; all optional; unknown members refused by `contract.DecodeQuery`), `Handle` =
   `app.Status.Status(c.Tx, c.Now, status.StatusQuery{...})` returning `contract.Result{Code: ok, Data: data}`.
   Cross-check member names and limits against `schemas/http/controller.status.request.schema.json` (WP02).
2. Append it (and the snapshot op from T056) to the op list in `wire()` so `routes()` registers
   `/v1/controller/status` and `/v1/controller/snapshot`.
3. In `server.go`'s `ServeHTTP`, before the route lookup, handle `r.URL.Path == "/"`: method must be GET
   (otherwise `method_not_allowed` with `Allow: GET`, as `checkTransport`); authorize with the same operator
   descriptor in a read transaction; on refusal write the JSON refusal exactly as a JSON route (401 opaque
   plus `WWW-Authenticate: Bearer`, or 403 `forbidden` `capability` `operator`); on success compute the same
   `Status` result and render it with `status.RenderPage` into a buffer, then write `text/html; charset=utf-8`
   with status 200. Render nothing before authorization succeeds.
4. Status reads write nothing: the GET path already runs in `Update` for bearer ops; assert in tests that
   `tx.Wrote()` is false and the generation is unchanged after a status read and after a page read.
5. Update `routes_test.go`'s `TestTransportTable`: 30 routes, with rows
   `{"controller.status", "GET", "/v1/controller/status", 200}` and
   `{"controller.snapshot", "POST", "/v1/controller/snapshot", 200}` (use the OK status WP03's schema states
   if it differs). `GET /` is not an op route and is not counted.

**Files**: `page.go` (~40), `server.go` (+15), `wire.go` (+2), `routes_test.go`.

**Validation** (`page_test.go`): no bearer and a garbage bearer give 401 with `WWW-Authenticate: Bearer`
and the opaque envelope; a base and a session bearer give 403 with `capability` `operator`; the operator
gets 200 HTML containing each section heading `RenderPage` emits; the body contains no root path, no bearer
string, and no message body of a message sent in the fixture; the JSON route returns an envelope whose
`data` validates against `cli.controller.status.response`'s data shape (use the test-only validator the
contract-test packages use, as other api tests do) and lists every registered family exactly once.

### Subtask T056: `controller.snapshot`

**Purpose**: an online, consistent snapshot through the server.

**Steps**:
1. In `snapshot.go`, define the descriptor: `Name "controller.snapshot"`, `Method POST`, `Bearers op.Operator`,
   `Policy` returning `{HeaderForbidden, KeyNone, RenewNever}` (unkeyed), `Shape` = body `{schema_version: 1}`
   only (strict), `Outside` = a closure over the store and root that calls
   `migrate.SnapshotStore(store, filepath.Join(root, "snapshots"))`.
2. Map errors: an unsafe snapshots directory (not owner-only, a symlink, not a directory) is `state_conflict`
   (409) with `data.role` `snapshot_directory` (plan "The refusal and result types", HTTP row); any other
   failure is `internal_error`; the error text never reaches the body.
3. On success return `ok` with the data WP03's `http/controller.snapshot.response` schema defines:
   `{snapshot: <basename>, manifest: {format_version, generation, last_sequence, sha256, taken_at, hat,
   origin}}` (the manifest NESTED, as WP03 and WP16 use it), never a path. Call
   `app.Status.Count("snapshots.taken", 1)` and log one `snapshot` line (component `api`).
4. A second snapshot of identical bytes returns the existing manifest (the seam handles the reuse).

**Files**: `snapshot.go` (~40).

**Validation** (`snapshot_test.go`): generation before == after; the manifest validates against
`local.snapshot-manifest:1`; a concurrent writer test: start a `message.send` (or any write op) while a
snapshot is in progress (use a test hook around the Outside call) and assert the generation advanced by
exactly the writer's commits and the snapshot's manifest generation equals a value the store actually had;
a failed publication (make `snapshots` a file) answers `state_conflict` `snapshot_directory` and leaves no
partial file; the response contains no path.

### Subtask T057: Observe hook and log lines

**Purpose**: every request counted and logged once, with registered values only.

**Steps**:
1. In `observe.go`, add `func (h *handler) observe(name string, code contract.Code, started time.Time)`:
   `Count("requests."+contract.Status(code), 1)`, `Count("codes."+string(code), 1)` and one
   `Log("info", "api", "request", Fields{Operation: name, Status: contract.Status(code), Code: string(code), DurationMS: ...})`.
2. In `server.go`, call it exactly once per request on every exit path: success, `writeError`,
   `writeRefusal` (routing, method, media type, body size, decode), and the recovered panic (code
   `internal_error`). The simplest shape is a small recorder set by each write path and a deferred observe.
3. Route transport errors and panics through the logger: `transportLog` writes `transport_error` and the
   panic path writes `request_panic` (component `api`), replacing the fixed `log.New(os.Stderr, ...)` lines.
   The transport writer must not echo the net/http message (it may carry a peer address).
4. After every committed write transaction in the pipeline, register `tx.OnCommitted` to log one
   `rule_applied` line per name in `tx.Rules()` (Fields.Rule). Also call `status.FlushCounters(tx)` at the
   start of every write transaction, per WP11's contract (see Context).
5. Counters for requests are in memory until a flush rides on a writing transaction (WP11's rule); do not
   add a transaction for them.

**Files**: `observe.go` (~35), `server.go` (+10), `pipeline.go` (+6).

**Validation** (`observe_test.go`): capture the logger into a buffer; issue one ok request, one refused
request, one malformed (bad content type) request, one unknown path, and a forced panic (a test op whose
Handle panics); assert exactly one `request` line each, the counter deltas, a `request_panic` line, and that
every line validates against `local.log-line:1` and contains none of: the bearer, the retry key, the request
body values, the root path. A transport error (write garbage to the TLS listener) logs `transport_error`.

### Subtask T058: `controller run`: logger, startup, maintenance, shutdown

**Purpose**: the server's own lifecycle carries the slice-5 behaviour.

**Steps**:
1. Change `wire(store, clock, origin, hat)` to `wire(store *storage.Store, clock platform.Clock, origin, hat string, logger *platform.Logger, root string) *components`
   and fill `status.Deps` (including `FileBytes: store.FileBytes` and `ReopenTime: store.ReopenTime` from
   WP06/WP07): `Sessions` (adapter from `membership.Summary` to `status.SessionCounts`), `Ended`
   (`memberService.EndedSessions`), `Pending` (adapter from `messaging.PendingGroup` to `status.PendingGroup`),
   `Migrations` (`func(tx) { return tx.Migrations() }`), `Logger`, `Server` (version, start time, readiness
   as WP08 declares `ServerInfo`), `Root` (used ONLY for the counters carry file). Update every caller of
   `wire` (tests included) in owned files.
2. In `run.go`: build the logger on `os.Stderr` with a `platform.Registry` built from the registered sets
   (op names from `app.Ops`, catalogue codes, rule names, components `api`, `sweeper`, `maintenance`, and the
   schema's events); log `start` after open, add `app.Status.LoadCounters` to the `startup` transaction (it
   increments `server.starts`; do NOT `Count` it here), log `ready` once listening; run `app.Status.Maintain(running, store)` as a third
   goroutine in `serve` beside the sweeper (join its error like the sweeper's); on graceful shutdown call
   `app.Status.WriteCarry()` after the server and loops stop, then log `shutdown`.
3. Set `app.Sweeper.Observe` to a func that calls `app.Status.Beat(status.Beat{Component: "sweeper", At: at,
   Interval: manager.SweepInterval, OK: err == nil, Code: ...})` and logs one `rule_applied` line per rule.
   Do NOT count `beats.sweeper.failures` here: `Beat` counts a failing beat itself (WP11).

**Files**: `wire.go` (+25), `run.go` (+20).

**Validation**: `run_test.go` is not owned; extend coverage in `observe_test.go` with a test that calls
`wire` and `startup` on a temp store and asserts `server.starts` and a `start`/`ready` pair through the
logger; the existing `go test ./internal/api/...` must still pass.

### Subtask T059: `api.Reset`, the offline composition

**Purpose**: the one function restore calls on the candidate store.

**Steps**:
1. In `reset.go` declare the types as ALIASES of unnamed structs, field for field identical to WP14's
   install declarations, so `api.Reset` is directly assignable to install's parameter and `cmd/agent-bus`
   (which may not import `internal/storage`) passes it with no adapter:
   ```go
   type ResetInput = struct {
       Origin, Hat string
       Clock       platform.Clock
   }
   type ResetResult = struct {
       Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int
       OperatorID, OperatorSecret                                    string
   }
   func Reset(store *storage.Store, in ResetInput) (ResetResult, error)
   ```
   Do not reorder or rename fields; WP14 writes the same text.
2. `Reset` calls `wire(store, in.Clock, in.Origin, in.Hat, discardLogger, "")` and runs ONE `store.Update`:
   `tx.SetNow(in.Clock.Now())`; `tx.Change(storage.Change{By: "rule", Name: "restore"})`; then in order:
   `Identity.ResetAll(tx)` (every base, session and operator credential and every registration key
   revoked), `Messaging.StallOpenWork(tx, now)` (every open obligation's delivery stalled through legal
   transitions under rule `restore`, raising `delivery_stalled`; with no live lead the alerts are kept for
   the next lead session, slice-1 rule), `Membership.RetireAll(tx, now)` (every non-terminal session
   retired), `Identity.MintOperator(tx)`. This ORDER is binding: stalling work before retiring sessions
   records every open delivery under rule `restore`; retiring first would stall claims as `holder_gone`. Fill the counts; `Alerts` = the alerts the transaction raised (read
   from the manager or count `delivery_stalled` alerts created, whichever the merged API offers).
3. Every record the transaction writes carries rule `restore` (the Change above); re-set the Change before
   each owner call if an owner function overwrites it.
4. The secret is returned only to the caller; never logged.

**Files**: `reset.go` (~35).

**Validation** (`reset_test.go`): on a populated temp store (an operator, a registration key, an agent
with a base credential, a live lead and worker session, a pending assignment, a leased assignment): after
`Reset`, every old bearer fails `Authenticator.Lookup`, no registration key registers, every session is
`retired`, each open delivery is `stalled` with its delivery id, effect key and single obligation unchanged,
the counts match, the new operator secret authenticates as operator and can run `identity.issue`, and a
compile-time check `var _ func(*storage.Store, ResetInput) (ResetResult, error) = Reset` holds.

### Subtask T060: `manager.Sweeper.Observe`

**Purpose**: the sweeper heartbeat source without touching the Ticker path.

**Steps**:
1. In `internal/manager/api.go`, add an exported field to `Sweeper`:
   `Observe func(at time.Time, rules []string, err error) // called after each Sweep; nil = none`.
2. In `sweeper.go`'s `Run`, after each `s.Sweep(at)`, call `s.Observe(at, rules, err)` when non-nil, where
   `rules` are the distinct rule names applied by that sweep's transactions (collect `tx.Rules()` in each
   `Update` via `tx.OnCommitted` inside `Sweep`). Do not change `tickerTicks`, the scheduler or the clock.
3. Keep within the manager budget (6 lines beyond the rule collection; if collecting rules needs more than
   about 10 lines total, report the count).

**Files**: `api.go` (+1), `sweeper.go` (+5).

**Validation** (`sweeper_observe_test.go`): with a fake scheduler, a healthy sweep calls Observe with
`err == nil` and no rules; a sweep that applies `session_lease` reports that rule; a sweep whose store
`Update` fails reports the error; the existing manager tests still pass.

## Acceptance

Each command runs with only this WP's dependencies (WP05, WP09, WP10, WP12 and their predecessors) merged:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test ./internal/api/... ./internal/manager/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP outside `dependencies`; the CLI rows and `cmd/agent-bus` wiring are WP16's.
The api component must stay at or under 1,500 lines and manager at or under 700.

## Definition of Done

- `controller.status`, `controller.snapshot` and `GET /` behave as above, with refusals before rendering.
- Every request produces exactly one `request` line and the counter increments, early refusals and panics
  included; transport errors and panics are logged through the logger; rule lines follow commits.
- `controller run` logs start/ready/shutdown, loads counters at startup, runs maintenance, writes the carry
  file at graceful shutdown.
- `api.Reset` has the exact alias types and passes its populated-store test.
- `Sweeper.Observe` is called after each sweep with its rules and error.
- Size, import and module gates pass. Each subtask is recorded with
  `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **api budget** (78 lines of room after the plan's 165): measure with `TestSizeGate` after each subtask; if
  the adapters push past 1,500, STOP and report rather than moving code into another component.
- **Holding the writer during snapshot**: verify with the concurrency test that no write waits on the copy.
- **Log leakage**: net/http transport messages carry peer addresses; never forward them.
- **Alias drift with WP14**: the Reset types must be identical text; a mismatch is a compile error only once
  WP16 wires them, so add the compile-time assertion in `reset_test.go` and keep the field list exact.
- **Route count**: slice 2 adds routes too; the count in `TestTransportTable` is reconciled by the second
  mission to merge, not here.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- The Outside path really closes its read transaction before `SnapshotStore` (no write lock held).
- `GET /` refuses before rendering, with the same envelopes and headers as JSON routes.
- One `request` line per request on every path, no secret, key, value or path in any line.
- `FlushCounters` only rides on transactions that already write; status reads leave the generation alone.
- `Reset` runs one transaction, rule `restore`, in the stated order; the secret is never logged.
- No edit outside the owned files; no seam file touched; gates green.
