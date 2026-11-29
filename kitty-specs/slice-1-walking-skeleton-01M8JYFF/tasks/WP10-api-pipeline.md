---
work_package_id: WP10
title: 'API: TLS server, route table, request pipeline, long poll, health, controller run'
dependencies:
- WP03
- WP04
requirement_refs:
- FR-001
- FR-002
- FR-004
- FR-005
- FR-012
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: ce94f76680233ab366848d54f202da99dab8de30
created_at: '2026-11-29T10:05:31.438232+00:00'
subtasks:
- T058
- T059
- T060
- T061
- T062
- T063
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/server.go
- internal/api/server_test.go
- internal/api/routes.go
- internal/api/routes_test.go
- internal/api/health.go
- internal/api/health_test.go
- internal/api/intake.go
- internal/api/intake_test.go
- internal/api/pipeline.go
- internal/api/pipeline_test.go
- internal/api/retry.go
- internal/api/retry_test.go
- internal/api/renew.go
- internal/api/renew_test.go
- internal/api/longpoll.go
- internal/api/longpoll_test.go
- internal/api/endpoint.go
- internal/api/endpoint_test.go
- internal/api/run.go
- internal/api/run_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/server.go
- internal/api/server_test.go
- internal/api/routes.go
- internal/api/routes_test.go
- internal/api/health.go
- internal/api/health_test.go
- internal/api/intake.go
- internal/api/intake_test.go
- internal/api/pipeline.go
- internal/api/pipeline_test.go
- internal/api/retry.go
- internal/api/retry_test.go
- internal/api/renew.go
- internal/api/renew_test.go
- internal/api/longpoll.go
- internal/api/longpoll_test.go
- internal/api/endpoint.go
- internal/api/endpoint_test.go
- internal/api/run.go
- internal/api/run_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP10 - API: TLS server, route table, request pipeline, long poll, health, controller run

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the generic HTTP side of `agent-bus` in `internal/api`: the TLS server, the route table
built from every component's `Ops()`, the request pipeline (surfaces.md steps 1 to 7) with the
retry-key registry, the renewal rules, the long poll for `message.read`, the two health reads,
and `controller run` (`api.Run`: strict open, startup catch-up and restart floor, then listen).
Components never see HTTP; they describe operations with `op.Op` and this WP drives them.

## Context

- **Why this WP exists.** Plan IC-04 "HTTP server": "pipeline, routes, TLS, long poll, startup";
  research D-08: "Each component exports `Ops() []op.Op`; `api` applies steps 1-6, the grant
  check, the reservation, renewal and the long poll generically." Plan WP10 row: "`api`: TLS
  server, route table, pipeline steps 1-7 with pre-transaction size and buffering, retry registry
  use, renewal rules, long poll, health, `http.unresolved`, `controller run`".
- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat its `api.go` files, `wire.go`, `op/`, `core`, the stubs of other WPs and every
  `helpers_test.go` as frozen. Your declared dependencies are WP03 (storage) and WP04 (identity,
  orchestrator decision D2): the real store and the real `identity.Issuer` are in your base, so
  `TestRegistrationOpaque401` runs with real identity. Every other component may still be a stub
  returning `contract.ErrNotBuilt`, so your unit tests use **fake ops** and the fakes of
  `Authenticator` and `SessionGate` from `internal/api/helpers_test.go`.
- **Stub convention** (plan "Stub convention", copied): "WP01 writes, per package: `api.go`
  (exported types, interfaces, `Service`, constructor, `Ops`, `Families`; **frozen**), and one
  `stub_wpNN.go` per later WP holding exactly the methods that WP implements, each returning
  `contract.ErrNotBuilt`. ... A change to a frozen `api.go` is an interface amendment: the WP
  stops and the orchestrator approves it, recorded in the WP." Ownership is disjoint (D1): WP01
  owns every file it creates, stubs included. Deleting `internal/api/stub_wp10.go` (it holds the
  body of `Run` and any other WP10 method WP01 declared) is a sanctioned out-of-plan edit
  (spec-kitty may print ACTIVE_WP_SCOPE_VIOLATION); record it in the hand-in.
- **Who depends on you.** WP13 (first integrated path: the real binary through `vectorgate
  --select http-only`) and WP15 (all CI vectors, 210 with CR-5). Product failures they find in
  the pipeline come back to this WP through the orchestrator.

### Interfaces you consume (frozen by WP01; copied from plan "Inter-component interfaces")

```go
// internal/api/api.go (WP01, frozen)
type Authenticator interface { // credential issuer seam, satisfied by identity.Issuer
    Lookup(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error)
}
type SessionGate interface { // satisfied by membership.Service
    Authorize(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
    Renew(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
    Grants(tx *storage.Tx, sessionID string) ([]string, error)
    ConversationOfIntent(tx *storage.Tx, intentID string) (agent, conv string, ok bool, err error)
    State(tx *storage.Tx, sessionID string) (state string, ok bool, err error)
}
func Run(ctx context.Context, cfg Config) error // root, clock, listen address; body was stub_wp10.go
```

`Lookup` semantics (plan step 3a, copied): "**Registration route: only registration keys are
looked up; any other bearer, valid or not, is the same opaque `unauthenticated`** ... Unknown,
revoked, superseded incarnation or wrong secret -> opaque `unauthenticated` with
`WWW-Authenticate: Bearer`. The **current** bearer of a `gone`, `left` or `retired` session still
resolves to the session kind with its state. A registration key authenticates while active and
unexpired even with its uses exhausted."

The operation descriptor (`internal/api/op`, frozen; plan "Operation descriptor"):

```go
type Principal struct { Kind BearerKind; CredentialID, AgentID, SessionID, SessionState string; Grants []string }
type Call struct {
    Tx *storage.Tx; Now time.Time; Principal Principal
    Body json.RawMessage; Query map[string]string; Renewed *core.SessionView
}
type Policy struct { Header HeaderRule; Key KeySource; Renew RenewRule }
// HeaderRequired, HeaderForbidden; KeyFromHeader, KeyFromObservationID, KeyNone;
// RenewNever, RenewOnSuccess, RenewIfStillLive, RenewByHandler
type Op struct {
    Name, Method string; Bearers BearerKind
    Policy   func(body json.RawMessage, p Principal) Policy
    Scope    func(c *Call) ([]any, error) // retry scope; default by principal kind
    Owner, Grant string; OK int; Shape *contract.Shape
    Handle   func(c *Call) (contract.Result, error)
    Replay   func(c *Call, saved contract.Result) (contract.Result, error)
    Warnings func(body json.RawMessage, saved any) []contract.Code
    Wait     func(c *Call) time.Duration // message.read only
}
```

Storage (WP03, real): `Store.Update(fn)` commits when `fn` returns nil **or** a
`*contract.Refusal` with `Commit` true, and rolls back on any other error; `Tx.SetNow`/`Tx.Now`;
`Tx.Reservation(scope, key) (*Reservation, bool, error)`; `Tx.Reserve(scope, key,
Reservation{Operation, IntentSHA256, Owner, Result ReservedResult{Status, Code, HTTPStatus,
Data}})`; the frozen replay-count method; `storage.Open` mapping a 1 s lock timeout to `busy`.
Contract (WP01/WP02): `contract.Decode(data, shape) (any, *Refusal)`, the query entry point WP01
froze, `contract.IntentSHA256(op, body)`, `Envelope`, `RefusalEnvelope`, `HTTPStatus`,
`Refuse(...).WithData/WithCommand/Committing`; `contract.Refusal.Scope *contract.Scope`, which
`RefusalEnvelope` renders (D3.8). Messaging: the `Notifier` (generation-counted subscribe,
`Broadcast`) as WP01 exposed it through `wire.go`; WP01 also passes it to the manager Sweeper as
its `Broadcaster` (D3.6), so sweep commits are not yours to broadcast.

### Key plan decisions (quoted; cite these in review)

- Plan "Request pipeline (api)": "Steps 1 and 2 run **before** any transaction; steps 3 to 7 run
  in one `Update` transaction."
- Plan "Store transaction model", Rule: "No transaction is held across a wait or network I/O:
  the body is read before the transaction starts, and the long poll waits outside any
  transaction." Time: "`Tx.Now` is sampled by `api` immediately after the write transaction is
  acquired, so a request that waited for the writer never stamps an earlier time."
- Plan "The refusal and result types", **Commit rule**: "A refusal rolls the request transaction
  back unless `Commit` is set. Exactly these refusals set it ...: `session_expired` and
  `not_member` raised by `SessionGate.Authorize` after it applied a due `session_lease` or
  `retirement` transition ..., and `choice_required` from `governance.acknowledge` mint guard 5."
  The pipeline itself never sets `Commit`.
- Handlers: "An error that `errors.As` to `*Refusal` is rendered from the catalogue; any other
  error is `internal_error` (500) and the transaction rolls back." "Panics are recovered into
  `internal_error`."
- Data model "In-memory state": "Server clock reading per request | `api` | one `Now` per
  request, through `platform.Clock`"; "Read notifier | `messaging` | broadcast on commits that
  add inbox entries; wakes long polls".

## Owned files

Exactly the frontmatter `owned_files`, all new (each `_test.go` is yours):

- `server.go` (TLS server, handler wrapper, panic recovery), `routes.go` (route table, step 1),
  `health.go` (the two health reads), `intake.go` (step 2: target and body limits, query
  parsing), `pipeline.go` (steps 3 to 5 and 7, the commit, render and broadcast path),
  `retry.go` (step 6), `renew.go` (renewal rules), `longpoll.go`, `endpoint.go` (reading
  `<root>/endpoint.json`), `run.go` (`Run`: strict open, startup transaction, listen, sweeper,
  shutdown);
- `server_test.go`, `routes_test.go`, `health_test.go`, `intake_test.go`, `pipeline_test.go`,
  `retry_test.go`, `renew_test.go`, `longpoll_test.go`, `endpoint_test.go`, `run_test.go`.
- **Sanctioned deletion** (D1): `internal/api/stub_wp10.go`, WP01's file; record it in the
  hand-in.
- **WP01's, frozen, not yours:** `internal/api/api.go`, `internal/api/wire.go` (later edited only
  by WP13 and WP15), `internal/api/helpers_test.go`, `internal/api/gate_registration_test.go`
  (later edited only by WP15, to drop its `wpgate` tag), and the sub-package `internal/api/op/`.
- Test-file rule (plan "Proposed work-package split"): each WP owns the `_test.go` of every
  source file it owns; the per-package `helpers_test.go` is WP01's and frozen. Add test helpers
  you need in your own `_test.go` files. A needed extra file in `internal/api` is a small
  out-of-map edit, recorded with a one-line rationale in the hand-in.

**Read but do not edit:** `internal/api/{api.go,wire.go,helpers_test.go,gate_registration_test.go}`;
`internal/api/op/*`; `internal/core/*`; `internal/contract/*`; `internal/storage/*`;
`internal/platform/*`; every component's `api.go` (for `Ops()`, `Families()`, the Notifier, the
manager catch-up and Sweeper, `membership.RestartFloor`); `docs/design/slice-1-contracts/`
(`surfaces.md` "The envelope in slice 1", "Transport", "The request pipeline", "Retry keys",
"Expiry, rules and timing", "Messages" (`message.read`), "Health", "Local operations"
(`controller run`), `catalogue.json`, `schemas/local/endpoint.schema.json`,
`vectors/http-common.json`, `vectors/cli-local.json`, `contract-tests.md`); this mission's
`plan.md`, `spec.md`, `research.md`, `data-model.md`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP10-specific:

- This WP changes nothing under `docs/design/`.
- `api.go`, `wire.go`, `helpers_test.go` and `gate_registration_test.go` are WP01's files, not
  yours (only deleting `stub_wp10.go` is sanctioned): a needed change to any of them is an
  interface amendment. STOP and report.
- No operation-specific logic in `api` beyond what the plan assigns it (the `session.join` rule
  of step 3b, the long poll for `message.read`, the health reads). Everything else goes through
  `op.Op`.
- Tests use loopback only (`127.0.0.1`/`::1`, port 0) and certificates generated in the test;
  no test reaches beyond loopback (NFR-005).
- The server never logs a bearer, a request path or query, a body, an Idempotency-Key or a
  raw error string from a request (vector `hc-unknown-route` asserts the server log does not
  contain the path's marker). Log only operation names, codes and generic lines to stderr.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP10 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

## Resolved points (orchestrator decisions D2 and D3, frozen by WP01)

1. **`Notifier.Broadcast` after commits.** The pipeline calls `Notifier.Broadcast()` after
   **every** committed request transaction, committing refusals included (they can publish stall
   alerts through N1), and long-poll re-read transactions too; never inside `Update`, and not
   after a rollback. A spurious broadcast is harmless (waiters re-read with their own filter).
   Sweep commits are broadcast by the Sweeper through its `Broadcaster`; the startup catch-up runs
   before listening and needs none.
4. **`controller run` refusals and rendering.** `contract.Refusal.Scope` exists:
   `root_not_found` sets `scope.root_sha256` (never the path), and `RefusalEnvelope` renders it
   (vector `cl-run`). `Run` returns the refusal; its caller in `cmd/agent-bus` (WP11's dispatch)
   renders the `controller.run` envelope and the final `ok` with `data.root`, and turns signals
   into `ctx` cancellation. Confirm against `Run`'s frozen doc comment.
5. **Gate test.** WP04 is a declared dependency, so `TestRegistrationOpaque401` runs with real
   identity in your base.

## Open points to confirm with the orchestrator before coding

Check WP01's `api.go` doc comments first; if they settle a point, follow them. Otherwise report
the point and use the stated default only once the orchestrator agrees.

2. **Long-poll emptiness signal.** `op.Op` has no frozen "nothing matched" member. Default: the
   pipeline decides emptiness by unmarshalling the handler's `Result.Data` into
   `struct{ Items []json.RawMessage }` (the `message.read` result's `items`), only for an op
   whose `Wait` is non-nil.
3. **GET query decoding.** surfaces.md: "a parameter given twice is `duplicate_member` at
   `/<name>`", and an unknown parameter is `unknown_member` at `""`. The body decoder reports
   duplicates at the containing object's pointer, so the query needs contract's own query entry
   point. Use the one WP01/WP02 froze; if none exists, report (do not reimplement decoding in
   `api`).

## Subtasks

### Subtask T058: TLS server, route table, health, `http.unresolved`, method and media type

**Purpose.** Step 1 of the pipeline and the transport rules (surfaces.md "Transport", "The
request pipeline" step 1, "Health"; plan "Request pipeline", last paragraph: "TLS:
`tls.Config{MinVersion: TLS12}`, certificate from the root, HTTP/1.1 only, no redirects; read
deadline 30 s for headers and body").

**Steps.**

1. `server.go`: build `http.Server{Handler: <your handler>, TLSConfig: &tls.Config{MinVersion:
   tls.VersionTLS12, NextProtos: []string{"http/1.1"}, Certificates: ...}, ReadTimeout: 30 *
   time.Second, ReadHeaderTimeout: 30 * time.Second, TLSNextProto: map[string]func(...){}}` (the
   empty non-nil `TLSNextProto` disables HTTP/2). Do **not** set a `WriteTimeout` shorter than the
   longest long poll (60 s) plus margin; leave it unset or at least 75 s. No `ErrorLog` output
   that could contain a request line: route `ErrorLog` to a logger that writes a generic line.
2. Never use `http.ServeMux` (it redirects cleaned paths and trailing slashes; the server never
   redirects). Look routes up by exact `r.URL.Path` in a `map[string]*route` built once.
3. `routes.go`: build the table from the `Ops()` of every server component as `wire.go` collects
   them, plus the two health routes you define. Route path rule (surfaces.md "Transport"):
   `/v1/<noun>/<verb>` from the operation name, underscores in the verb written as hyphens. Fail
   at construction (panic or error from the builder) on a duplicate path, an empty `Method`, or a
   nil `Handle`/`Shape`. A test asserts that the 28 operations of the Transport table map to
   exactly the routes, methods and `ok` statuses listed there once real `Ops()` are wired (write
   it against a table literal of the 28 rows; skip ops a stub still returns nil for, so it passes
   now and tightens as components land).
4. Unknown path: `not_found` (404), operation `http.unresolved`, `data` null, next step command
   null; **the path is never echoed** in body, header or log (`hc-unknown-route`).
5. Known path, other method (HEAD included): `method_not_allowed` (405) with header `Allow:
   <route method>` and the **route's own** operation name (`hc-method`).
6. POST media type, before size, authentication and decoding (surfaces step 1, OI-46): a
   missing `Content-Type`, or a media type other than `application/json` (case-insensitive;
   parameters allowed; a `charset` other than `utf-8`, case-insensitive, is the same refusal) is
   `request_invalid` (400) with `data` `{"header": "Content-Type", "reason": "content_type"}`
   (`hc-content-type`; use `mime.ParseMediaType`). A GET's `Content-Type` is not examined.
7. Every response: the envelope body and `Content-Type: application/json` (optionally
   `; charset=utf-8`); headers from `Refusal.Header`; with `busy`, `Retry-After` equal to
   `RetryAfter` (and `retry_after_seconds` in the envelope, built by `contract`).
8. `health.go`: `health.live` (`GET /v1/health/live`) answers `ok` `{"process": "live"}`;
   `health.ready` (`GET /v1/health/ready`) answers `ok` `{"store": "ready", "generation": <store
   generation>}` read in a `View` transaction through the storage API WP01 froze for the meta
   generation (report if none exists). Both carry `scope` `{"origin": <origin>}` from
   `endpoint.json`. They skip step 3 entirely; an `Authorization` header is not examined. They
   still run steps 1, 2 and 4 with an empty member set: `hc-get-params` step 1 expects
   `GET /v1/health/live?example_extra=1` to be `request_invalid`, pointer `""`, reason
   `unknown_member`.
9. GET results: when an `ok`/`unchanged` GET result's `Scope` has no origin, the pipeline sets
   it from `endpoint.json` (surfaces.md "The envelope": `scope` is present on every `ok` or
   `unchanged` GET result, `origin` always). Writes carry no `scope`.

**Files.** `server.go`, `routes.go`, `health.go` and their tests.

**Validation.** Handler tests with `httptest.NewRecorder` and fake ops for steps 4 to 7; one
`httptest.NewUnstartedServer` + `StartTLS`-style test with your own `tls.Config` proving a TLS 1.1
client is refused and an `h2` ALPN offer negotiates `http/1.1`. Byte-compare bodies against the
expected envelopes of `hc-unknown-route`, `hc-method`, `hc-content-type`, `hc-health`.

**Edge cases.** A path with a trailing slash, `//`, `%2F` or `..` is simply unknown (`not_found`),
never redirected or cleaned. A query string on an unknown path is not echoed either.

### Subtask T059: steps 1-2 before any transaction: target and body limits, query parsing

**Purpose.** A slow or oversized client never holds the writer (plan step 2, copied): "raw
request target over 8192 bytes -> `request_too_large` (`limit_bytes` 8192); a POST body is read
fully into memory with a cap of 262145 bytes under the server's read deadline, and more than
262144 -> `request_too_large` (`limit_bytes` 262144). ... The raw query is parsed preserving
repeats (`url.ParseQuery` keeps every value) so a parameter given twice reaches step 4 as
`duplicate_member`."

**Steps.**

1. `intake.go`: after step 1, measure `len(r.RequestURI)` (path and query as sent). Over 8192:
   `request_too_large` (413), `data` `{"limit_bytes": 8192}`, with the route's operation.
2. POST: `io.ReadAll(io.LimitReader(r.Body, 262145))`. More than 262144 bytes:
   `request_too_large`, `data` `{"limit_bytes": 262144}` (`hc-too-large`, which pads to 262145).
   A `Content-Length` over 262144 may short-circuit without reading. A read error (deadline,
   reset) ends the request without a transaction; write nothing to the store.
3. GET: read at most 1 byte of body (or check `ContentLength != 0` / chunked); a GET with a body
   is `request_invalid`, pointer `""`, reason `not_allowed` **at step 4**, so keep the fact and
   raise it in step 4's place (after authentication), not here.
4. Query: `url.ParseQuery(r.URL.RawQuery)`; keep every value and the parameter order for the
   decoder. An unparsable query is refused at step 4 with whatever contract's query entry point
   returns for it (open point 3); do not invent a reason in `api`.
5. Only after steps 1 and 2 succeed does the request enter `Store.Update`.

**Files.** `intake.go`, `intake_test.go`.

**Validation.** Plan WP10 row: "oversized unauthenticated POST is 413" (no `Authorization` at all,
body 262145 bytes: 413, not 401) and "slow body holds no writer": a client trickling its body
while a second request runs a write to completion; assert the second request commits before
the first finishes uploading (use a fake op whose handler records it ran, and a real temp store
from `helpers_test.go`). A target of exactly 8192 bytes passes step 2; 8193 is refused.

### Subtask T060: steps 3a-5 in one `Update`: Lookup, State, kind check, Authorize, Decode, Policy, Idempotency-Key

**Purpose.** Authentication through header rules, in the order surfaces.md gives, inside the
request transaction (plan steps 3a to 5).

**Steps.**

1. `pipeline.go`: `store.Update(func(tx *storage.Tx) error { tx.SetNow(clock.Now()); ... })`.
   `SetNow` is the **first** statement, after the writer is acquired (plan, "Time"). The same
   instant is `Call.Now` and the `now` passed to `Authorize`/`Renew`.
2. **3a.** Parse `Authorization: Bearer <secret>`. Missing, other scheme or malformed:
   `unauthenticated` (401). Otherwise `Authenticator.Lookup(tx, route.Op.Bearers, secret)`.
   Every `unauthenticated` and every `session_expired` response carries `WWW-Authenticate:
   Bearer`, whether or not the refusal from a component already set it. If the principal is of
   kind Session, fill `Principal.SessionState` with `SessionGate.State(tx, SessionID)` (plan:
   "read-only, same transaction, fills `Principal.SessionState` before 3b").
3. **3b.** `principal.Kind & op.Bearers == 0` -> `forbidden` (403), `data` `{"capability":
   <kind needed>}`: `operator` for operator routes, `session` for session routes (including
   "session or operator" routes), `base` for `session.join` and `governance.acknowledge`
   (`hc-bearer-kind` step 1: operator bearer on `message.read` -> capability `session`). On
   `session.join` a session bearer passes only when `SessionState == "gone"`; a live, `left` or
   `retired` session's bearer there is `forbidden`, capability `base` (`hc-bearer-kind` step 2,
   `hc-bearer-kind-left`). This runs before decoding, so a wrong kind with an invalid body is
   `forbidden`.
4. **3c.** Session routes only (bearer kind includes session; `session.join` is not one), and
   only for a Session principal: `SessionGate.Authorize(tx, SessionID, now)`. Its refusals
   (`session_expired` with command `agent-bus session join`, or `not_member`) are returned
   unchanged; storage commits them when `Commit` is set. Then `Grants(tx, SessionID)` fills
   `Principal.Grants`. For a **GET** by a Session principal, renew here with
   `SessionGate.Renew(tx, SessionID, now)` (plan "Renewal rule": "Reads by a session bearer renew
   at authorization, in the read's transaction"); a later refusal of the read rolls it back, so
   "a read that is refused renews nothing" holds. Long-poll re-reads skip this renewal (T062).
   `hc-bearer-kind-gone`: a gone session's bearer is `forbidden` on an operator route (3b) and
   `session_expired` on a session route (3c).
5. **4.** POST: `contract.Decode(body, op.Shape)`; GET: contract's query entry point (open point
   3); a GET with a body: `request_invalid`, pointer `""`, reason `not_allowed`. The validated
   body goes to `Call.Body`; `Call.Query` is built only after validation (plan, "built only after
   duplicate-parameter validation").
6. **5.** `policy := op.Policy(body, principal)` (resolved after decoding; research D-22). For a
   POST: `HeaderRequired` and the `Idempotency-Key` header missing -> `request_invalid` `data`
   `{"header": "Idempotency-Key", "reason": "missing"}`; not matching
   `^[A-Za-z0-9_-]{16,128}$` -> reason `format`; `HeaderForbidden` and the header present ->
   reason `not_allowed` (`governance.plan`, a `session.remove` dry run, `observation.report`). A
   GET's `Idempotency-Key` is not examined (surfaces step 5 speaks only of writes). `hc-no-key`.

**Files.** `pipeline.go`, `pipeline_test.go`.

**Validation.** One table test per step with fake ops proving **pipeline order**: each case
breaks two steps at once and asserts the earlier step answers (wrong kind + invalid body ->
`forbidden`; bad Content-Type + oversize -> `request_invalid` content type; oversize + no bearer
-> 413; expired session + invalid body -> `session_expired`). Committing refusal: a fake
`SessionGate.Authorize` that writes a record and returns a `Committing()` `session_expired`
leaves the write and an advanced generation; any other refusal leaves generation unchanged.

**Edge cases.** The registration route never reaches 3b with another kind: `Lookup` already
returned `unauthenticated` (tested in T063 with the gate test). `Bearer` scheme match is
case-insensitive; an empty secret is malformed.

### Subtask T061: steps 6-7: scope, intent, replay in this transaction, grant check, renewal, Reserve, commit rule, panics

**Purpose.** One retry-key registry for every keyed write (FR-004; surfaces.md "Retry keys") and
the operation call with renewal (plan steps 6 and 7, "Renewal rule").

**Steps.**

1. `retry.go`. Skip step 6 entirely when `policy.Key == KeyNone` ("a removal preview never
   touches the registry"). Key: the `Idempotency-Key` header (`KeyFromHeader`) or the body's
   `observation_id` (`KeyFromObservationID`). Scope: `op.Scope(call)` when non-nil, else by
   principal kind: Session `["session", SessionID]`; Operator `["operator", CredentialID]`;
   Registration `["registration", CredentialID]`. A Base principal (or a gone session's bearer on
   join) requires `op.Scope` (it resolves `["base", agent, conversation]` from the body or, for
   `governance.acknowledge`, through `SessionGate.ConversationOfIntent`); a nil `Scope` there is
   `internal_error`. Intent: `contract.IntentSHA256(op.Name, body)`.
2. `tx.Reservation(scope, key)`: another operation or another intent -> `retry_key_reused`
   (422), nothing changes (`msg-key-changed`, `msg-key-other-op`). Same operation and intent:
   **grant recheck** under current state (step 7's grant rule; on failure the current refusal,
   and the saved result is not disclosed), then replay **in this transaction**: status, code and
   HTTP status from the saved result, `data` the saved data, `Warnings` from
   `op.Warnings(body, savedData)` (receipts store no warnings), `Replayed: true`, current-state
   members from `op.Replay(call, saved)` when non-nil (`work.begin` `current`), and the frozen
   replay-count write. **No renewal** on a replay (surfaces: "it renews no lease").
3. `pipeline.go`, step 7: for a Session principal and `op.Grant != ""`, the grant must be in
   `Principal.Grants`, else `forbidden` `data` `{"capability": <grant>}`. An Operator principal
   on a "session (grant X) or operator" route needs no grant. Then `op.Handle(call)`.
4. Errors: `errors.As(err, &*contract.Refusal)` -> render it; storage commits only when `Commit`
   is set (the pipeline never sets it). Any other error, including `contract.ErrNotBuilt` from a
   stub -> `internal_error` (500), rolled back; the error text is never put in the envelope.
5. `renew.go`, on `ok`/`unchanged`, by `policy.Renew`, and **only for a Session principal**
   (plan: `RenewNever` for "every operator- or base-bearer call"):
   - `RenewNever`: nothing (`observation.report`, a removal dry run).
   - `RenewOnSuccess`: `SessionGate.Renew(tx, SessionID, now)` (skip for GETs: they renewed at
     3c).
   - `RenewIfStillLive`: after the handler, `State(tx, SessionID)`; renew only when `idle` or
     `working` (`session.leave`, self-removal).
   - `RenewByHandler`: nothing; the handler applied presence, lease and deadline once and set
     `Call.Renewed` (`work.begin`, `work.finish`, `session.refresh`). Never renew twice.
6. Reserve whenever `policy.Key != KeyNone` and the result is `ok`/`unchanged` (including an
   `applied: false` observation): `tx.Reserve(scope, key, storage.Reservation{Operation:
   op.Name, IntentSHA256: intent, Owner: op.Owner, Result: {Status, Code, HTTPStatus:
   contract.HTTPStatus(code, op.OK), Data: <canonical JSON of result.Data or null>}})`. The
   replayed envelope must be byte-identical to the original except `replayed: true` (and the
   `Replay` members). A refusal writes no reservation.
7. Commit, then `Notifier.Broadcast()` after every committed transaction, committing refusals
   included (resolved point 1), then answer; no broadcast after a rollback.
8. Panics: recover in the HTTP handler wrapper **outside** `Update`, so storage has rolled the
   transaction back before you answer `internal_error` with the route's operation (or
   `http.unresolved` if no route matched). Log one generic line.

**Files.** `retry.go`, `renew.go`, `pipeline.go` and their tests. Add a test: a fake Notifier
sees one `Broadcast()` after a committed write and after a committing `session_expired`, and none
after a rolled-back refusal or a panic.

**Validation.** Plan WP10 row: "replay in one transaction": a keyed fake op called twice with one
key -> the second answers `replayed: true`, its HTTP status and data equal the first's, the
handler ran once, generation advanced by exactly one for the replay (the count), and no
`Renew` call happened (fake `SessionGate` counts calls). Reuse with another body ->
`retry_key_reused`; another op with the same key -> `retry_key_reused`. Grant revoked between
calls -> the replay answers `forbidden`, not the saved result. Each `RenewRule` drives the fake
`SessionGate` exactly as listed (a table test); a `KeyNone` policy never calls `Reservation`.
A handler that writes then returns a non-committing refusal leaves generation unchanged; a
handler that panics after writing leaves it unchanged and answers 500.

**Edge cases.** `observation.report` with `KeyFromObservationID` and `HeaderForbidden`: the key is
never the header. A base-bearer join and its gone-session-bearer recovery share one scope
(through `op.Scope`), so the second replays.

### Subtask T062: long poll for `message.read`

**Purpose.** A held read that wakes on matching traffic without holding the writer (plan "Long
poll", copied): "(1) subscribe to `messaging.Notifier` **before** the first snapshot (a
generation-counted channel); (2) run steps 3-7; if the filtered read is non-empty, answer; (3)
else commit, wait outside any transaction for a notification, the original deadline or
cancellation; (4) on a notification re-subscribe, then re-read with the actual filter in a new
transaction (re-authorizing, which applies expiry, but **without renewal**: only the entry
authorization and the final successful authorization renew ...); repeat until a match, the
deadline or cancellation; (5) at the deadline, a final authorization and empty read immediately
before answering. `Notifier.Broadcast` is called after the commit returns, never inside it."

**Steps.**

1. `longpoll.go`, only for a route whose `op.Wait != nil`. Subscribe **before** entering the
   first `Update` (cheap; harmless when `wait_seconds` turns out to be 0).
2. Entry transaction: the normal pipeline (renewal at 3c). `d := op.Wait(call)` after decoding.
   If `d == 0`, or any refusal, or the result is non-empty (open point 2), commit and answer.
3. Else commit (the entry renewal), then `select` on the subscription channel, a timer at
   `entry + d`, and `r.Context().Done()` (client gone: return, write nothing more).
4. On a notification: re-subscribe first, then a new `Update` with `SetNow`, steps 3a to 7 again
   **without** the 3c renewal. A refusal (for example `session_expired`, committed by
   `Authorize`) answers immediately ("A held read is authorized again immediately before it
   answers: if the session is no longer live it answers with the current refusal ... and
   releases nothing", surfaces.md "Messages"). A non-empty result is the final successful
   authorization: renew in that same transaction, commit, answer. An empty result: commit (it
   wrote nothing) and keep waiting.
5. At the deadline: one final transaction with authorization **and** renewal, run the read, answer
   whatever it returns (empty `items` is `ok`; any match is returned).
6. No transaction spans a wait; the request context's cancellation stops the wait.

**Files.** `longpoll.go`, `longpoll_test.go`.

**Validation** (plan "Long poll", tests named there; use a real `messaging`-style fake Notifier
with the generation semantics, or the real Notifier if WP07 has landed): "a matching commit
racing subscription" (broadcast between subscribe and the first snapshot still wakes the
waiter); "unrelated traffic for another recipient or kind does not end the wait" (spurious
broadcasts cause empty re-reads; the answer comes only at the deadline or on a match); "the
caller's lease expiring during the wait answers `session_expired`" (fake `Authorize` starts
refusing with a committing `session_expired`). Plus: renew calls are exactly entry + final (count
them across three spurious wake-ups); a 2 s wait with nothing arriving answers within 2 s + 1 s
with empty items; a write request completes while a poll is waiting (no writer held).

**Edge cases.** `wait_seconds` is at most 60 (decoder); the server's write timeout must not cut a
60 s poll (T058 step 1). Client disconnect mid-wait leaks no goroutine (test with `-race` locally
if supported).

### Subtask T063: `controller run`: `api.Run`, startup, busy, gate test

**Purpose.** The server process (surfaces.md "Local operations", **`controller run`**; plan
"Expiry, rule sweeps and the restart floor", Startup; FR-005).

**Steps.**

1. `endpoint.go`: read `<root>/endpoint.json` (shape `urn:agent-bus:contract:local.endpoint:1`:
   `schema_version` 1, `hat`, `origin`, `listen` (`^[A-Za-z0-9.-]+:[0-9]{1,5}$`),
   `trust_root_file`, `tls_certificate_file`, `tls_private_file`; all required, no others),
   decoded strictly with `contract.Decode` and a shape you declare in this file. No bus root or no
   endpoint file: `root_not_found` with `Refusal.Scope` carrying `root_sha256` (never the path).
2. `run.go` `Run(ctx, cfg)`: `storage.Open(root, families, opts)` with the families `wire.go`
   collects; its `busy` (`retry_after_seconds` 1), `migration_required` (`data.from_version`) and
   `record_corrupt` (`data.bucket`, `data.family`) refusals return **before listening**.
3. Build the components through `wire.go` (it calls `Store.Owner` once per component; never call
   it yourself for a component).
4. One startup `Update` at R: `tx.SetNow(clock.Now())` first; then the manager's startup catch-up
   as WP01 froze it (every due rule except `session_lease`, each at its missed deadline, with
   `PublishPending` after each instant, WP09's code); then `membership.RestartFloor(tx, R)`
   (WP06's code: `lease_deadline = max(lease_deadline, R + lease)`, `last_change` rule
   `session_lease_floor` when moved). Only after that commit: load the TLS key pair, listen on
   `endpoint.listen`, serve, and start the sweeper with its `Scheduler` as WP01's `manager`
   API provides. `health.ready` therefore cannot answer before the startup commit.
5. Shutdown on `ctx` cancellation: `http.Server.Shutdown` (stops accepting, finishes open
   requests, which also ends long polls through their request contexts), stop the sweeper, close
   the store, return nil. Logs go to stderr, with the hygiene rule of Boundaries.
6. Gate test (WP01's, frozen, build tag `wpgate`): `go test -tags wpgate -run
   TestRegistrationOpaque401 ./internal/api` must pass: through the real pipeline with real
   identity, `POST /v1/identity/register` with a valid body under (a) a valid operator bearer,
   (b) a valid base bearer, (c) a valid session bearer, (d) an unknown secret, (e) a revoked
   registration key each answer 401, `WWW-Authenticate: Bearer`, the body byte-equal to the
   catalogue `unauthenticated` envelope for `identity.register` (`data` null,
   `next_step.command` null), identical across (a) to (e), generation unchanged. If it fails in
   your code, fix your code; if it fails in identity or in the test itself, report.

**Files.** `run.go`, `endpoint.go`, `run_test.go`, `endpoint_test.go`.

**Validation.** With fakes for the catch-up and the floor: their order (catch-up before floor,
both in one transaction, at one R); the listener is not open until the startup commit (a probe
dial before commit fails); a second `Run` on the same root while the first holds the store
returns `busy` with `retry_after_seconds` 1 and never listens (vector `cl-run` step 1; plan WP03
"second opener `busy`"); a missing root returns `root_not_found` without the path in the error
text; `ctx` cancel during a held read returns from `Run` with nil. Real TLS on `127.0.0.1:0` with
a test certificate; `health.ready` reports the store generation after startup.

**Edge cases.** The 1 s bbolt lock timeout means the `busy` test takes about 1 s; keep it to one
case. On Windows CI the listener and file lock behave the same; avoid Unix-only syscalls.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/api/...
go test -tags wpgate -run TestRegistrationOpaque401 ./internal/api
```

The WP-specific run must cover, as the plan's WP10 row requires: "fake ops: pipeline order,
oversized unauthenticated POST is 413, slow body holds no writer, held-read races, replay in one
transaction". The `wpgate` run uses the real identity from WP04.

## Size budget

- api: WP10 about 1,100 lines; gate 1,500 for the component (`internal/api` plus `api/op`, raw
  lines of non-test `.go` files, including WP01's frozen `api.go`, `wire.go` and `op/`). The plan
  names `api` among the tightest components (73% expected) and measures it at the end of WP10.
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more. For api that is 1,350 lines including WP01's files.

## Definition of Done

- `internal/api/stub_wp10.go` is deleted (recorded in the hand-in); no `contract.ErrNotBuilt` remains in your files;
  `api.go`, `wire.go`, `helpers_test.go`, `gate_registration_test.go` and `op/` are untouched.
- T058: TLS 1.2 minimum, HTTP/1.1 only, 30 s read deadline, no redirects, no ServeMux; routes from
  `Ops()` plus health; `http.unresolved` `not_found` never echoing the path; `method_not_allowed`
  with `Allow`; Content-Type rule; health reads without a bearer, with `scope.origin`.
- T059: 8192-byte target and 262144-byte body limits enforced before any transaction (body read
  with a 262145 cap); repeated query parameters preserved for step 4.
- T060: steps 3a, 3b (with the `session.join` gone-bearer rule), 3c, 4 and 5 in one `Update` with
  `SetNow` first; `WWW-Authenticate: Bearer` on every 401.
- T061: scope, intent, `retry_key_reused`, grant recheck and replay in the retry's transaction
  without renewal; grant check; the four renewal rules; `Reserve` on every keyed success; only
  `Commit` refusals commit; non-refusal errors and panics are `internal_error`, rolled back.
- T062: long poll subscribes before the snapshot, waits outside transactions, renews only at entry
  and final authorization, answers refusals from re-authorization; the three named race tests.
- T063: `Run` opens strictly, refuses before listening, runs catch-up then floor in one startup
  transaction at R, listens only after commit, shuts down cleanly; second opener `busy`;
  `TestRegistrationOpaque401` passes under `-tags wpgate`.
- `Broadcast` is called after every committed request (committing refusals included) and never
  inside a transaction; open points 2 and 3 settled with the orchestrator and noted in the hand-in.
- Common acceptance and the WP commands pass; the measured api size is reported.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| A slow client holds the bbolt writer | Steps 1-2 and the full body read happen before `Update`; dedicated slow-body test |
| A refusal commits partial writes | Storage commits only on `Commit`; the pipeline never sets it; tests assert generation unchanged after every other refusal and after a panic |
| Renewal applied twice or on a replay | One `renew.go` switch on `policy.Renew`; fake `SessionGate` counts `Renew` calls per rule and on replays |
| Lost wake-up in the long poll | Subscribe before the first snapshot and re-subscribe before every re-read; race test |
| Long poll cut by a server write timeout | No `WriteTimeout` below 75 s; a 60 s-class test with a shortened wait proves the path |
| Leaking a secret or path into logs or bodies | No request data in logs; `hc-unknown-route` marker test on the captured server log; error text never in envelopes |
| Long polls miss alerts from committing refusals | Broadcast after every committed transaction, committing refusals included; fake-Notifier test |
| Size over 90% | Generic code only; no per-operation adapters (research D-08); measure after T061 |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it is
likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:

1. Only owned files changed; `stub_wp10.go` deleted and recorded in the hand-in; `api.go`, `wire.go`, `helpers_test.go`,
   `gate_registration_test.go` and `op/` untouched.
2. Pipeline order exactly as surfaces.md "The request pipeline": route, method, media type, size
   (all before any transaction), then 3a, 3b, 3c, 4, 5, 6, 7 in one `Update`; `SetNow` first in
   every `Update`.
3. Security: the registration route's opaque 401 (gate test passes); every 401 carries
   `WWW-Authenticate: Bearer`; no path, bearer, key or body in logs or envelopes; TLS 1.2 minimum
   and HTTP/1.1 only; no redirects.
4. Commit rule: the pipeline never sets `Commit`; non-refusal errors and panics roll back.
5. Retry registry: scope by kind or `op.Scope`, intent by `contract.IntentSHA256`, reuse refused,
   grant recheck before replay, replay in the retry's transaction with only the count written and
   no renewal; `KeyNone` never touches the registry; `observation.report` keyed by
   `observation_id`.
6. Renewal: only Session principals; GET renews at authorization; `RenewIfStillLive` checks state
   after the handler; `RenewByHandler` never renews again.
7. Long poll: subscribe before snapshot, no transaction across the wait, renewal only at entry and
   final authorization, refusal on re-authorization answered; the three named tests exist.
8. `Run`: refusals before listening; catch-up then floor in one transaction at R; listen after
   commit; clean shutdown.
9. Resolved points 1, 4 and 5 followed; how open points 2 and 3 were settled, and that the
   orchestrator agreed.
10. Measured size reported from `TestSizeGate`; api under 1,350 lines (90% of 1,500).

## Addendum, 2026-11-29: lead ruling after the WP01 interface gate (overrides the text above)

The lead ruled at 2026-11-29T08:43Z, after the WP01 interface-gate review (Codex gpt-6.2-astra, round 2, blocker 9 and a new finding). Where this addendum conflicts with "resolved point 1", pipeline step 7 or the acceptance commands above, this addendum wins.

1. **Broadcast only after a committed write.** Call `Notifier.Broadcast()` only when the committed transaction wrote something: `Tx.Wrote()` is true, per the frozen rule at `internal/api/api.go` (WP01). Never broadcast after a write-free transaction. That includes a write-free long-poll reread, a read and a rollback. A committing refusal that wrote, such as `session_expired` applying the lease transition, still broadcasts. The reason: a broadcast after a write-free reread closes the channel that the idle poll has just subscribed to, so the reader wakes itself in a loop.
2. **Acceptance runs both wpgate tests.** Replace the single tagged command with:
   `go test -tags wpgate -run '^(TestRegistrationOpaque401|TestLongPollWaitsAfterWriteFreeReread)$' ./internal/api`
   Both must pass. `TestLongPollWaitsAfterWriteFreeReread` checks that unrelated traffic causes no extra renewal and that the poll answers only at the deadline or on a match.
3. WP10's per-WP review checks this addendum explicitly.
