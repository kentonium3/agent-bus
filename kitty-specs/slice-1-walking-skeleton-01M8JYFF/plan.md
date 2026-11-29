# Implementation Plan: Slice 1 walking skeleton

**Branch**: `kitty/mission-slice-1-walking-skeleton-01M8JYFF` (consolidates into `feat/slice-1-walking-skeleton`; the PR to `main` goes from `feat/slice-1-walking-skeleton`) | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-1-walking-skeleton-01M8JYFF/spec.md`

## Summary

Build `agent-bus`, one Go binary that implements the frozen slice-1 contract package
`docs/design/slice-1-contracts/`: the 28 server operations over HTTPS from one bbolt store, the
local operations, the `attach` wake channel and the CLI. Components are Go packages under
`internal/`, one per target-design Level 3 component. WP01 freezes every package's exported API
and the cross-component interfaces as compiling stubs, plus the wiring and the gates, so the
component WPs then run in parallel, each against its own package and fakes of its neighbours. One
integration WP runs the contract-test runner against the binary and triages.

Decisions in brief (each in [research.md](research.md)):

- The binary decodes requests, records and machine files with its own **shape tables** and one
  strict decoder in `contract`; no JSON Schema engine is linked. A test-only conformance check
  holds every shape to its schema.
- One **request transaction** per request covers authentication through the operation. A refusal
  rolls back, except the refusals the contract allows to write, which opt in explicitly.
- **N1:** the `delivery_stalled` alert is written in the same transaction as the request-time
  expiry that stalled the delivery, because one transition function serves the sweep and the
  request path.
- **N4:** `bearers.json.lock` is created owner-only (0600; Windows owner-only DACL).
- **N6:** the CLI adds a stderr explanation when a join fails because the conversation's session is
  still live; the envelope stays the frozen one. An envelope-level next step would be a contract
  change (CR-1, optional).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`; local runs use `GOTOOLCHAIN=go1.27.4`).
**Primary Dependencies**: In the binary: `go.etcd.io/bbolt` v1.4.3 (already in `go.mod` with
keylayout and stoppedstore) and `golang.org/x/sys` (becomes a direct requirement: file locks and
Windows owner-only security descriptors). Everything else is the standard library: `net/http`,
`crypto/tls`, `crypto/x509`, `crypto/ecdsa`, `crypto/sha256`, `crypto/rand`, `encoding/json`
(token API only for decoding), `os/exec`, `os/signal`. Test-only: `jsonschema/v6` through
`internal/schemacheck`, and the contract-test runner. No new module (DIRECTIVE_051: no dependency
is added, upgraded or removed by this plan; the supply-chain check has nothing to examine, and the
module gate below enforces it).
**Storage**: one bbolt file `<root>/store.db`, buckets per owner and nested families per
surfaces.md "Stored records", keys through `internal/storage/keylayout` (on `main`).
**Testing**: `go test ./...` on three OSes: unit tests per package (real temp bbolt stores, fakes
for neighbour components), shape-conformance tests against the schemas (test-only), and the gates
in `internal/buildgate` (size, linked modules, import graph). Acceptance: `contract-test run --cli`
against the built binary on Linux.
**Target Platform**: Linux (supported). macOS and Windows build and pass unit tests.
**Project Type**: single (one Go module).
**Performance Goals**: rules applied within 1 s of their deadline; long poll up to 60 s; nothing
else matters at slice volume.
**Constraints**: two linked third-party modules; per-component size gates; public-repo hygiene;
no network in tests beyond loopback; no environment dumps; frozen contracts.
**Scale/Scope**: about 13,500 production lines expected (14 components against a 31,500 sum of
high estimates); 209 CI vectors plus 4 rehearsal vectors.

## Charter Check

| Principle or rule | How the plan complies |
|---|---|
| P2 Contracts first | The package is frozen; the binary is built against it and accepted by its vectors. Shapes are held to the schemas by a conformance test. |
| P3 One writer per record | Each family is written only through its owner package's code; `storage` hands each owner its own bucket only (`Tx.Bucket(owner)` checks the caller's registered owner). Cross-owner effects go through the owner's interface in the same transaction. |
| P4 Explicit state machines | Session, intent, delivery and obligation transitions are each enforced in one function in their owner package, table-driven where the machine has more than three states. |
| P5 Idempotent | One retry-key registry in `storage`, applied generically by `api` for every keyed operation. |
| P6 Honest results | One envelope built only from the embedded catalogue; any non-refusal error is `internal_error`; the runner reports `pending`, never a false pass. |
| P7 Nothing hidden | Every expiry is a rule with `last_change` naming it; the sweep and request-time expiry share one transition. |
| P8 Deep modules | Fifteen packages, each with a narrow exported API frozen in WP01. |
| P10 Seams named | Provider adapter, lifecycle backend, governance source, credential issuer and storage engine are interfaces with one implementation; the sweep scheduler is a sixth seam (lead ruling). |
| P11 Least privilege | Secrets are hashed on arrival; bearers never logged; owner-only files and lock file (N4); proxy ignored. |
| P12 Few dependencies | Two linked modules, gated from the built binary. |
| Lean rule | Shapes and handlers sized to the slice; process probe, migrations, snapshots, counters and status pages are not built. |
| Boundary (C-005) | `work_ref` is an opaque string stored and returned unchanged. |

No violations; Complexity Tracking is empty.

## Engineering Alignment

The operator's brief and mission input answer every planning question (Decision Moment
`01M8JYXQ64TENE7XJXP9TQGJJ3`). The lead's rulings of 2026-11-29 apply: the sweep's timing is a
seam (`manager.Scheduler`) a later `rule_sweep_hold` hook can hold, and there is no fake terminal.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-1-walking-skeleton-01M8JYFF/
├── spec.md
├── plan.md              # this file
├── research.md          # decisions and alternatives
├── data-model.md        # records mapped to owners and packages
├── quickstart.md
├── contracts/README.md  # pointer: the contracts are docs/design/slice-1-contracts/
├── checklists/requirements.md
└── tasks/               # created by /spec-kitty.tasks
```

### Source Code (repository root)

```
cmd/agent-bus/            main: builds the wiring, dispatches to cli.Main (counted under cli)
internal/contract/        envelope, catalogue (embedded copy), codes, Refusal, Result, Effect,
                          time and id formats, strict decoder and shapes DSL, RFC 8785
internal/contract/shapetest/   TEST TOOLING: shape-vs-schema conformance helper (not counted)
internal/platform/        atomic replace with flush, owner-only create and check, file lock,
                          Clock (lock_unix.go, lock_windows.go, owner_windows.go)
internal/storage/         Store, Tx, buckets, families, generation, common fields, retry
                          registry, strict reopen; engine seam (engine.go) and bbolt (bolt.go)
internal/storage/keylayout/    on main: key codec (counted under storage)
internal/storage/stoppedstore/ on main: harness tooling (counted apart, never imported by the binary)
internal/identity/        credential issuer seam + bus token store; registration keys, agents'
                          base credentials, session and operator credentials; ops issue/register/revoke
internal/governance/      governance source seam + spec-kitty export; projects, roles, policies,
                          approvals, digests; ops plan/publish, project.configure
internal/membership/      agents, intents, sessions, acknowledgements, deadlines; join flow,
                          session ops, lease/retirement/intent rules, restart floor
internal/messaging/       messages, deliveries, inbox, cursors, obligations, deadlines; message
                          and work ops; read notifier
internal/roster/          eligibility rule, project.roster
internal/manager/         alerts; rule sweeper and Scheduler seam; startup catch-up
internal/status/          observations; observation.report; readiness views
internal/api/             TLS server, route table, request pipeline, retry registry use, lease
                          renewal, long poll, health, http.unresolved, controller run, wiring
internal/api/op/          operation descriptor, Call, Principal (counted under api)
internal/cli/             grammar, help, command table, client config, bearer store and lock,
                          connection and bearer binding, attempts, rendering, exit codes, client
                          library used by wake
internal/install/         install.configure, controller.configure (root, certs, operator bearer)
internal/launcher/        seams only: ProviderAdapter (Claude Code), LifecycleBackend (terminal,
                          unsupported in slice 1); Codex and hosted answer unsupported
internal/wake/            agent-bus attach: MCP stdio JSON-RPC, session paths, nonce, heartbeat,
                          readiness, wake hints
internal/buildgate/       TEST TOOLING: size gate, module check, import-graph check (tests only)
scripts/live-check.sh     generic live-check runbook (FR-021)
```

**Structure Decision**: one package per Level 3 component, so each size gate is a directory. The
only sub-packages are `api/op` (a leaf so components can describe operations without importing
`api`), and the two test-tooling packages.

## Inter-component interfaces (frozen by WP01)

Rule: an interface is declared in the **consumer** package and satisfied by the owner's concrete
type; `api` (the wiring) connects them. So no component imports a peer it calls through an
interface, and the import graph follows the target-design arrows: `membership → identity,
governance`; `messaging → roster`; `roster → membership, status` (read interfaces); `manager →
messaging, membership`; all → `storage`, `contract`, `platform`; `api → all server components`;
`wake → cli`; `cli → contract, platform, launcher`; `install → storage, identity, platform,
launcher, cli` (client config and bearer store writers).

### Operation descriptor (`internal/api/op`)

```go
type BearerKind uint8 // Operator, Registration, Base, Session, GoneSessionOnJoin; set as a mask

type Principal struct {
    Kind         BearerKind
    CredentialID string // operator, base or session credential, or registration key id
    AgentID      string // base and session
    SessionID    string // session
    // Grants is filled by the pipeline from membership + governance for session bearers.
    Grants       []string
}

type Call struct {
    Tx        *storage.Tx
    Now       time.Time       // the request's server time, one value per request
    Principal Principal
    Body      json.RawMessage // decoded and shape-checked; the handler unmarshals into its struct
    Query     map[string]string
}

type Op struct {
    Name      string          // catalogue operation name, e.g. "message.send"
    Method    string          // GET or POST; the route is derived by rule
    Bearers   BearerKind      // accepted kinds (Transport table)
    Keyed     bool            // Idempotency-Key required; false for plan, remove dry run, observation
    KeyedFn   func(body json.RawMessage) bool // only session.remove: keyed unless dry_run
    Grant     string          // required session grant, "" for none
    OK        int             // 200 or 201
    Shape     *contract.Shape // request body or query shape
    Handle    func(c *Call) (contract.Result, error)
    Replay    func(c *Call, saved contract.Result) (contract.Result, error) // optional: work.begin `current`
    Wait      func(c *Call) (wait time.Duration) // only message.read: long-poll length
    NoRenew   bool            // observation.report never renews
}
```

Every server component exports `func (s *Service) Ops() []op.Op` and `func Families()
[]storage.Family`. `internal/api/wire.go` (WP01) lists them all; later WPs never edit it except
WP14.

### Cross-component interfaces (declared in the consumer)

| Consumer | Interface | Methods (all take `*storage.Tx`) | Satisfied by |
|---|---|---|---|
| `api` | `Authenticator` (credential issuer seam) | `Authenticate(tx, route op.BearerKind, bearer string) (op.Principal, error)` | `identity.Issuer` |
| `api` | `SessionGate` | `Authorize(tx, sessionID, now) (live bool, err error)` applies due expiry at authorization and returns `session_expired`/`not_member` refusals that opt in to commit; `Renew(tx, sessionID, now) error`; `Grants(tx, sessionID) ([]string, error)` | `membership.Service` |
| `membership` | `Credentials` | `CreateSession(tx, hash, agent, session) (credID, error)`, `RevokeSession(tx, credID)`, `HashTaken(tx, hash) (bool, error)` | `identity.Service` |
| `membership` | `Policies` | `Current(tx, project) (Policy, bool, error)`, `Role(tx, project, role) (Role, bool, error)`, `Approval(tx, intentID) (Approval, bool, error)`, `ConsumeApproval(tx, id)` | `governance.Service` |
| `membership` | `Holds` | `StallHeldBy(tx, sessionID, rule string, at) ([]contract.Effect, error)` (stalls every `leased` delivery and calls the stall hook) | `messaging.Service` |
| `membership` | `LeadHook` | `LeadArrived(tx, project, sessionID, at) error` (publish undelivered open alerts) | `manager.Service` |
| `identity` | `Agents` | `CreateAgent(tx, AgentSpec) (agentID string, err error)` (`identity.register` creates the agent with its base credential) | `membership.Service` |
| `identity` | `AgentRetirer` | `RetireAgentSessions(tx, agentID, at) ([]contract.Effect, error)` (revoke by agent) | `membership.Service` |
| `governance` | `Intents` | `ApproveIntent(tx, project, intentID, approvalID) (state string, err error)` | `membership.Service` |
| `messaging` | `Eligibility` | `Check(tx, project, sessionID, opts) ([]string /*reasons*/, error)`, `ResolveRole(tx, project, role) ([]string, error)` | `roster.Service` |
| `messaging` | `StallHook` | `Stalled(tx, delivery DeliveryRef, at) error` | `manager.Service` |
| `roster` | `Sessions` (read) | `Candidates(tx, project, role) ([]SessionView, error)`, `Session(tx, id) (SessionView, bool, error)`, `Available(tx, project) ([]AgentWaiting, error)` | `membership.Service` |
| `roster` | `Load` (read) | `OpenObligations(tx, sessionID) (int, error)` | `messaging.Service` |
| `roster` | `Readiness` (read) | `Readiness(tx, sessionID, now) (ReadinessView, error)` | `status.Service` |
| `manager` | `Publisher` | `PublishAlert(tx, project string, to []string, alert AlertEvent, at) (messageID string, err error)` | `messaging.Service` |
| `manager` | `Leads` | `LiveLead(tx, project) (sessionID string, ok bool, err error)`, `IsLive(tx, sessionID)` | `membership.Service` |
| `manager` | `RuleSource` ×2 | `Due(tx, upTo time.Time) ([]Due, error)`, `Apply(tx, Due) error` (membership: `session_lease`, `retirement`, `intent_deadline`; messaging: `not_begun`) | `membership`, `messaging` |
| `status` | `Notified` | `SetLastNotified(tx, sessionID, at) error` | `membership.Service` |
| `wake` | (struct, not interface) | `cli.Client`: `Do(ctx, conv, op, body, keyed) (Envelope, error)`; `cli.Local`: bearer store and pending entries | `cli` |

View types (`SessionView`, `DeliveryRef`, `Policy`, `Role`, `ReadinessView`, `AlertEvent`, `Due`)
are declared in the consumer package next to the interface, with only the fields the consumer
reads, so no package imports a peer for a type. WP01 writes each interface, each view type, each
`Service` constructor and each method as a stub returning `contract.ErrNotBuilt` (mapped to
`internal_error`), with compile-time assertions in `wire.go` that each owner satisfies each
interface.

### Seams

| Seam | Interface (package) | Slice-1 implementation | Everything else |
|---|---|---|---|
| Provider adapter | `launcher.Provider`: `Name()`, `VersionFloor()`, `CheckVersion(program string) error`, `ChannelMethod() string` | `launcher.ClaudeCode` (floor 1.0.0; `notifications/claude/channel`) | `launcher.ProviderFor(name)` returns `unsupported` for any other name |
| Lifecycle backend | `launcher.Backend`: `Start`, `Probe`, `Stop` | `launcher.Terminal`: every method returns `unsupported` (attach launches nothing; no fake terminal, lead ruling) | hosted: `unsupported` |
| Governance source | `governance.Source`: `Compile(export json.RawMessage) (Compiled, error)` | `governance.SpecKittyExport` (the `inputs/governance-export` shape) | none |
| Credential issuer | `api.Authenticator` above | `identity.Issuer` (SHA-256 bearer index) | none |
| Storage engine | `storage.Engine`: `Begin(write bool) (EngineTx, error)`, `Close()`; `EngineTx`: nested bucket get/put/delete/cursor, `Commit`, `Rollback` | `storage.Bolt` | none |
| Sweep timing (lead ruling) | `manager.Scheduler`: `Ticks(ctx) <-chan time.Time`; with `platform.Clock` | `manager.Ticker` (250 ms) | the later `rule_sweep_hold` hook wraps it; not built |

## The refusal and result types (`internal/contract`)

```go
type Code string                 // the 37 catalogue codes and 5 warning codes as constants

type Refusal struct {
    Code       Code
    Data       any               // members surfaces.md names, else nil
    Command    string            // next_step.command; "" encodes null
    Header     http.Header       // Allow, WWW-Authenticate, Retry-After when the code needs them
    RetryAfter int               // only with busy
    Commit     bool              // the request transaction commits despite the refusal (see below)
}
func (r *Refusal) Error() string
func Refuse(c Code) *Refusal     // plus WithData, WithCommand, Committing

type Result struct {             // ok and unchanged
    Code     Code
    Data     any
    Scope    *Scope              // GET results only
    Warnings []Code
    Replayed bool
}

type Effect struct{ Kind, Target, Result string }

func Envelope(operation string, r Result) []byte       // status, message, next_step.text from the catalogue
func RefusalEnvelope(operation string, r *Refusal) []byte
func HTTPStatus(c Code, okStatus int) int
var ErrNotBuilt = errors.New("not built")
```

Handlers return `(Result, error)`. An error that `errors.As` to `*Refusal` is rendered from the
catalogue; any other error is `internal_error` (500) and the transaction rolls back. The catalogue
is an embedded copy `internal/contract/catalogue.json`; a test asserts it is byte-identical to
`docs/design/slice-1-contracts/catalogue.json` and that the code constants equal its code set.
The CLI's client-side codes (`outcome_unknown`, `bus_unreachable`, `credential_missing`, ...) and
the `attempt` member use the same types, with `Envelope` taking an optional attempt.

**Commit rule.** A refusal rolls the request transaction back unless `Commit` is set. Exactly
these refusals set it, matching surfaces.md "What a refusal writes": `session_expired` and
`not_member` raised by `SessionGate.Authorize` after it applied a due `session_lease` or
`retirement` transition (with their deadline updates, claim stalls and, by N1, stall alerts), and
`choice_required` from `governance.acknowledge` mint guard 5 (the intent returns to `available`).
Reviewers check that no other refusal sets it.

## Strict decoding without a JSON Schema engine (criterion 3)

`contract.Decode(data []byte, s *Shape) (any, *Refusal)` does the pipeline's step 4 in one pass:

1. Tokenise with `encoding/json.Decoder` (`UseNumber`), building an ordered tree; reject trailing
   data (`not_json`), and a repeated member name in any object (`duplicate_member` at the
   containing object's pointer). Invalid UTF-8 is `not_json`.
2. `schema_version` (when the shape declares it): missing, not an integer, then not 1
   (`version_unsupported`).
3. Members of each object in schema order: a name equal to a member's only when case-folded
   (`case_folded`) or unknown (`unknown_member`) at the object's pointer; then the first missing
   required member; then the first member in document order with the wrong type or out of
   range, length, pattern or enumeration (`type` or `format`); arrays with `Unique` report
   `duplicate_item` at the second occurrence's pointer.
4. Combination rules are a per-shape `Check func(obj) *Refusal` hook (the join and remove rules).

```go
type Kind uint8 // String, Integer, Boolean, Null-able, Object, Array, Any(JSON value, for evidence notes)
type Shape struct {
    Kind      Kind
    Members   []Member           // objects, in schema order
    Open      bool               // unknown members allowed (CLI acceptance of server envelopes, R8 additive)
    Items     *Shape             // arrays
    Unique    bool
    Nullable  bool
    Enum      []string
    Pattern   *regexp.Regexp     // RE2; the schemas' patterns are RE2-compatible (no counted repeat over 1000)
    MinLen, MaxLen, Min, Max int64 // zero means unset where the schema has none; flags mark set bounds
    Version   bool               // object carries schema_version const 1
    Check     func(obj *Object) *Refusal
}
type Member struct{ Name string; Shape *Shape; Required bool }
```

Integers are checked with `json.Number` and `strconv.ParseInt`; the slice-1 schemas use no
non-integer number, so a fractional number is `type`. GET queries use the same members with every
value a string, parsed per member kind. The same decoder, with `Report` returning a `record_corrupt`
or a local `unsafe/invalid` refusal instead of `request_invalid`, decodes stored records, the
governance export inside `governance.publish`, and the machine files (`client.json`,
`bearers.json`, attempt records, `endpoint.json`, wake configuration).

**Conformance.** Each owner writes its shapes as Go literals. `internal/contract/shapetest`
(test-only; imports `internal/schemacheck`) gives `AssertMatches(t, shape, schemaID)`: it runs
every request body and query of every vector that uses the schema, plus a fixed set of mutations
(drop each required member, add an unknown and a case-folded member, swap each member's type,
duplicate each unique-array item), through both the Go shape and the JSON Schema, and fails when
they disagree on valid or invalid. Store-family and machine-file shapes are checked the same way
on the records the vectors' `store` steps and fixtures contain. RFC 8785 (`contract.Canonical`) is
integer-only and uses the RFC's UTF-16 key ordering; its tests reuse the RFC's string and ordering
examples.

## Store transaction model over bbolt

- **Open.** `storage.Open(root, families, opts)` opens `store.db` with a 1 s bbolt lock timeout;
  a timeout is `busy` (`retry_after_seconds` 1). In one read transaction it checks
  `storage/meta.format_version` (other than 1 is `migration_required`, `data.from_version`), then
  decodes every record of every registered family with its owner's shape, and the common fields
  (`record_corrupt`, `data.bucket`, `data.family`). `storage.Create(root, meta)` (used by
  `controller configure`) creates the file owner-only, every owner bucket and family bucket, and
  `meta` with generation 0.
- **Transactions.** `Store.Update(fn func(*Tx) error) error` and `Store.View`. One write
  transaction at a time (bbolt). `Tx.Bucket(owner)` returns a handle limited to that owner's
  families; `Family.Get(key []any, into Record)`, `Put(key []any, rec Record)`, `Delete`,
  `Scan(prefix []any, fn)` encode keys with `keylayout.Encode`.
- **Common fields.** `Put` stamps `generation` (the transaction's), `revision` (previous + 1, or 1),
  `created_at` (kept), `updated_at` (`Tx.Now`), and `last_change` from `Tx.Change`, which the
  caller sets once per transaction or per record (`tx.Command(op, actor)` or `tx.Rule(name)`).
  Values are marshalled with `contract.Canonical`.
- **Generation.** The first `Put` or `Delete` in an `Update` advances `storage/meta.generation`
  once; a transaction that writes nothing advances nothing. A replay writes only its
  reservation's `replays`, in a transaction of its own.
- **Retry-key registry.** `Tx.Reservation(scope []any, key string) (*Reservation, error)` and
  `Tx.Reserve(scope, key, Reservation{Operation, IntentSHA256, Owner, Result})`. The record key
  is the hex SHA-256 of the RFC 8785 form of `[scope, key]`; the raw key is never stored.
  `state` is always `committed` in slice 1. `api` drives it (pipeline step 6, below).
- **Time.** `Tx.Now` is set once per request by `api` from `platform.Clock`, so every record and
  deadline in a request shares one server time; times are formatted by `contract.FormatTime`
  (three fractional digits, `Z`).
- **Engine seam.** `storage` talks to bbolt only through `Engine`/`EngineTx` in `bolt.go`.
- **Rule from the store design.** No transaction is held across a wait or network I/O; the long
  poll waits outside any transaction.

## Request pipeline (api)

Order from surfaces.md "The request pipeline"; one `Update` transaction covers steps 3 to 7.

| Step | Where | What |
|---|---|---|
| 1 | `api` before any read of the body | route lookup in the table built from `Ops()` (`not_found`, operation `http.unresolved`, `data` null, path never echoed); method (`method_not_allowed`, `Allow`); POST `Content-Type` (`request_invalid`, header `Content-Type`). Health routes skip step 3. |
| 2 | `api` | `http.MaxBytesReader` at 262144 + 1; target over 8192 (`request_too_large`, `data.limit_bytes`). |
| 3a | `identity.Issuer.Authenticate` | SHA-256 the bearer, index lookup, credential state; any failure `unauthenticated` with `WWW-Authenticate: Bearer`. Registration route accepts only registration keys. |
| 3b | `api` | the principal's kind against `Op.Bearers` (`forbidden`, `data.capability`); `session.join` admits a session bearer only for a `gone` session. |
| 3c | `membership.Authorize` | session routes only: apply a due `session_lease` or `retirement` transition (the sweep's function, at the stored deadline), then `session_expired` (command `agent-bus session join`) or `not_member`, both with `Commit`. |
| 4 | `contract.Decode` with `Op.Shape` | body or query; GET with a body is `not_allowed`. |
| 5 | `api` | Idempotency-Key: required, pattern, or `not_allowed` on a non-keyed write. |
| 6 | `api` + `storage` | scope by principal kind (surfaces.md "Retry keys"); intent = `contract.IntentSHA256(op, body)`; reservation lookup: other op or intent → `retry_key_reused`; same → grant recheck, saved envelope with `replayed: true` (+ `Op.Replay`), replay count written; none → continue. `observation.report` uses `observation_id` as the key. |
| 7 | `Op.Handle` | grant check (`forbidden`, `data.capability` = grant), then the operation's own checks. On `ok`/`unchanged`: `Reserve` with the result (keyed ops), lease renewal via `SessionGate.Renew` for session bearers (not on replay, not `observation.report`), commit, then answer. |

Reads by a session bearer renew at authorization in the same transaction as the read. The long
poll (`message.read` with `wait_seconds`): the first transaction reads; if empty and
`Op.Wait > 0`, it commits, waits on `messaging.Notifier` (a broadcast channel closed on every
commit that adds an inbox entry) or the deadline outside any transaction, then repeats steps 3
to 7 in a new transaction (the final authorization) and answers. Panics are recovered into
`internal_error`. TLS: `tls.Config{MinVersion: TLS12}`, certificate from the root, HTTP/1.1 only,
no redirects.

## Expiry, rule sweeps and the restart floor

- **Deadline indices.** `membership/deadlines` holds `session_lease`, `retirement` and
  `intent_deadline` entries; `messaging/deadlines` holds `not_begun` entries (written at
  `work.assign`, deadline = request time + `stall_not_begun_seconds`). Each renewal replaces its
  entry in the same transaction (one `session_lease` entry per live session).
- **One transition function per rule**, in the owner: `membership.expireLease(tx, s, at)` sets
  `gone`, `retire_deadline = lease_deadline + retirement`, swaps the deadline entry, and calls
  `Holds.StallHeldBy(tx, s.ID, "holder_gone", at)`; messaging stalls each `leased` delivery
  (claim kept) and calls `StallHook.Stalled`, which makes `manager` raise `delivery_stalled`
  (episode rules) in the same transaction. The sweep and `Authorize` both call it.
- **Sweeper** (`manager.Sweeper`): on each `Scheduler` tick, in a read transaction, collect due
  entries from both `RuleSource`s, order them by deadline, then rule order (`session_lease`,
  `retirement`, `not_begun`, `delivery_stalled`, `intent_deadline` last as it shares no
  instant-order rule), then subject id; apply each in its own write transaction (re-checking the
  entry still exists and is due; a renewed session has a new entry). The transition time is the
  deadline. The 250 ms ticker meets "within 1 s".
- **`not_begun`.** Applies only while the delivery is still `pending` and the assignee live;
  raises one alert per episode.
- **Startup.** `api.Run` opens the store, then one `Update` at R = now: catch-up of every due rule
  except `session_lease` in the order above at its missed deadline (a `gone` session retires if
  its retirement passed), then `membership.RestartFloor(tx, R)`: every `idle` or `working`
  session gets `lease_deadline = max(lease_deadline, R + lease)` and its entry replaced, with
  `last_change` rule `session_lease_floor` when it moved. Only after that commit does the server
  listen and `health.ready` answer.
- **N1 decision.** A request-time expiry raises its `delivery_stalled` alerts in the refused
  request's transaction. Reasons: surfaces.md requires "the same whole `session_lease` transition
  as the sweep" and says "Stall alerts follow the Stall alerts rules"; one code path removes any
  window in which a stalled delivery has no alert; departures (leave, remove, revoke) already
  raise in their own transaction. The literal "It writes no other domain changes" is read as
  covering changes beyond the transition and its consequences. Documented in the PR; CR-2 offers
  a one-line text clarification, not needed to build.

## CLI attempt store and bearer store

- **Locations.** `$XDG_CONFIG_HOME/agent-bus/` (`client.json`, `bearers.json`,
  `bearers.json.lock`) and `$XDG_STATE_HOME/agent-bus/` (`attempts/`, `channel/`). When the
  variable is unset: `$HOME/.config` and `$HOME/.local/state` on every OS (the harness always sets
  them). Directories 0700, files 0600; any other mode is `unsafe_location` with the role.
- **Bearer store.** One JSON document (`local.bearer-store` shape): the provisioning tuple,
  operator, base and per-conversation session entries, and pending entries keyed by attempt.
  Every read-modify-write takes the exclusive lock on `bearers.json.lock` via `platform.Lock`
  from before the read through the durable publication of the replacement; readers read without
  the lock. **N4:** the lock file is created with `platform.CreateOwnerOnly` (0600 on POSIX; a
  DACL granting only the owner on Windows) and its mode is checked like the store's; a wrong mode
  is `unsafe_location`, role `bearer_store`.
- **Attempts.** `attempts/<ref>.json` (`local.attempt` shape), durable publication through
  `platform.WriteAtomic` (temp file 0600 in the same directory, fsync, rename, directory fsync;
  on Windows `MoveFileEx` with write-through and no directory flush). States `recorded` → `sent`
  (republished after the last request byte) → removed on a settled result, or kept `unknown` /
  `pending_reconciliation`. The attempt reference is 10 random lowercase letters and digits; the
  retry key 32 random bytes base64url. `intent_sha256` is `contract.IntentSHA256(op, body)`, the
  one normalization table (absent optional members to their defaults, the sets `to`,
  `deliveries` and `capabilities_declared` sorted, `launch_proof` replaced by its SHA-256) that
  the server's step 6 also uses, so client and server cannot disagree.
- **Prospective secrets.** Published as pending entries together with the attempt record before
  sending; promotion rules as surfaces.md "CLI".
- **Connection.** `tls.Config` with `RootCAs` from `trust_root_file` only, `ServerName` from the
  origin; `Transport.Proxy = nil`; `CheckRedirect` refuses; dial `connect` or the origin; tuple
  check before dial; response deadline `response_timeout_seconds` (+ wait).
- **N6 decision.** When `session join` with a stored session bearer gets `forbidden`
  (`data.capability` `base`) and the status probe shows the session live, or the base-bearer join
  gets `state_conflict` while the CLI holds a session entry for the conversation, the CLI writes
  one stderr line: `agent-bus: this conversation still has a live session <session id>; run
  agent-bus session leave with the same --conversation before joining another scope.` stdout
  carries the frozen envelope unchanged. stderr may carry bus-minted ids but never caller text, so
  the line names the session id and not the conversation reference. `join-one-live-session` and
  every CLI vector stay unchanged.

## Attach (MCP stdio)

`wake.Main(args, stdin, stdout, stderr)`: a line-delimited JSON-RPC 2.0 loop; handshake answers
exactly as surfaces.md step 1 (`tools/list` is `[]`). One goroutine owns the session state
machine (`reconnect`, `resume`, `first join`) and uses `cli.Client` and `cli.Local` for every
request, so bearer selection, attempts, pending entries and rotation recovery are the CLI's code.
Timers: heartbeat (`session.refresh` every `heartbeat_seconds`, keyed), readiness
(`observation.report` every `observation_interval_seconds` after the first successful nonce
comparison, unkeyed, `observation_id` random), local-state poll every `heartbeat_seconds` (scoped
join, candidate nonce file `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`, deleted on either
outcome; constant-time comparison). The nonce is 32 random bytes base64url, in memory only. The
wake loop long-polls `message.read` (`wait_seconds` 30, `after` paging while `more`), hints each
not-yet-hinted pending delivery once per process and reports `wake_notification`. Exit 0 on stdin
EOF, 2 after a refused join or an ended session. Provider specifics (method name) come from
`launcher.ClaudeCode`. `attach --channel-nonce N` writes the candidate owner-only and exits 0.

## Size gate per component

`internal/buildgate` (tests only) counts raw lines of non-test `.go` files per component
directory (sub-packages included; `stoppedstore`, `shapetest` and `buildgate` excluded and
reported apart) and fails when a component exceeds its high estimate. `go test -v -run
TestSizeGate ./internal/buildgate` prints the measured table for the PR and the hand-in.

| Component | Package(s) | High estimate (gate) | Slice-1 expectation |
|---|---|---|---|
| contract | `internal/contract` | 1,100 | 850 |
| platform | `internal/platform` | 1,140 (data model M12) | 400 |
| storage | `internal/storage`, `keylayout` | 1,160 (M12) | 900 (keylayout 182) |
| identity | `internal/identity` | 1,700 | 550 |
| governance | `internal/governance` | 1,600 | 500 |
| membership | `internal/membership` | 3,200 | 1,700 |
| messaging | `internal/messaging` | 3,200 | 1,700 |
| roster | `internal/roster` | 500 | 250 |
| manager | `internal/manager` | 700 | 400 |
| status | `internal/status` | 1,600 | 250 |
| api | `internal/api`, `api/op` | 1,500 | 1,100 |
| cli | `internal/cli`, `cmd/agent-bus` | 3,200 | 2,500 |
| install | `internal/install` | 5,200 | 600 |
| launcher (seams) | `internal/launcher` | 2,300 | 120 |
| wake | `internal/wake` | 1,900 | 900 |

`cli` is the tightest (78% of its gate expected); `api` next (73%). A WP whose package passes 90%
of its gate stops and reports before adding more.

## Module check and import graph

- **Modules** (`TestLinkedModules`): `go build -o <tmp>/agent-bus ./cmd/agent-bus`, then
  `go version -m`; the `dep` lines must be exactly `go.etcd.io/bbolt` and `golang.org/x/sys`.
  Until storage lands (WP03) the test accepts a subset; WP03 switches it to equality.
- **Imports** (`TestImportGraph`): `go list -deps -json ./cmd/agent-bus` must not contain
  `internal/storage/stoppedstore`, `internal/contracttest`, `internal/schemacheck`,
  `internal/hygiene`, `internal/contract/shapetest`, `internal/buildgate` or any `jsonschema`
  module; each component's imports of other components must be in the allowed table above.
- Both run in `go test ./...` on every OS; the existing stoppedstore guard step stays.

## Live-check runbook

`scripts/live-check.sh` (POSIX sh; WP14). Arguments: `--bin PATH --root DIR --hat NAME --port N
[--guard PATH]... [--dry-run]`. It refuses a root that exists and is not empty, a hat named
`personal`, and a port already listening. It creates per-actor `XDG_CONFIG_HOME`/`XDG_STATE_HOME`
under a work directory beside the root (operator, lead, worker), checksums every `--guard` path
before and after, then: `controller configure`; `controller run` in the background (PID kept,
`wait $pid` after SIGTERM); `install configure` per actor; `identity issue` twice; `identity
register` for lead and worker; `project configure --create`; `governance plan` and `publish` with
a generic two-role export (lead `needs_approval`, worker); lead join, operator approval, lead
acknowledge; worker join and acknowledge; lead `message send` to the worker; worker `message read`
and `message ack`; both `session leave`; server stop. It prints each step's code and exits 0 only
if every step is `ok` and every guard checksum is unchanged. `--dry-run` prints the steps. It
prints no bearer and no environment. It records that `start-launch-boundary` moved to slice 4 and
needs no launch account. The orchestrator runs it; no WP runs it against a live suite.

## Implementation Concern Map

### IC-01 — Shared library and frozen interfaces
- **Purpose**: the envelope, catalogue, refusal type, decoder, RFC 8785, platform helpers, and every
  package's exported API, so later work runs in parallel.
- **Relevant requirements**: FR-002, FR-003, FR-016, NFR-001, NFR-002, NFR-007.
- **Affected surfaces**: `internal/contract`, `internal/platform`, every package's stub files,
  `internal/api/wire.go`, `internal/buildgate`.
- **Sequencing/depends-on**: none.
- **Risks**: an interface frozen wrong forces a cross-WP change; mitigated by deriving every
  method from the surfaces.md sections listed in the table above.

### IC-02 — Store
- **Purpose**: transactions, common fields, generation, retry registry, strict reopen.
- **Relevant requirements**: FR-004, FR-014 (reopen).
- **Affected surfaces**: `internal/storage`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: bbolt lock behaviour on Windows CI; strict reopen of every record at start.

### IC-03 — Server components
- **Purpose**: identity, governance, membership, messaging, roster, manager, status.
- **Relevant requirements**: FR-005 to FR-012, FR-017, FR-020.
- **Affected surfaces**: their packages.
- **Sequencing/depends-on**: IC-02.
- **Risks**: transaction-spanning calls through interfaces (stalls, alerts, mint); fakes may hide
  integration faults until the vector run.

### IC-04 — HTTP server
- **Purpose**: pipeline, routes, TLS, long poll, startup.
- **Relevant requirements**: FR-001, FR-002, FR-004, FR-005 (startup).
- **Affected surfaces**: `internal/api`.
- **Sequencing/depends-on**: IC-02.
- **Risks**: the long poll and renewal-at-authorization interplay.

### IC-05 — Client side
- **Purpose**: CLI, local operations, attach.
- **Relevant requirements**: FR-013, FR-014, FR-015, FR-018, FR-019.
- **Affected surfaces**: `internal/cli`, `internal/install`, `internal/launcher`, `internal/wake`,
  `cmd/agent-bus`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: cli size; attach testable end to end only with the harness's fake provider.

### IC-06 — Integration and acceptance
- **Purpose**: wiring, vector run and triage, gates in CI, runbook.
- **Relevant requirements**: FR-021, NFR-003 to NFR-006, SC-002.
- **Affected surfaces**: `internal/api/wire.go`, `.github/workflows/ci.yml`, `scripts/`.
- **Sequencing/depends-on**: IC-02 to IC-05.
- **Risks**: pending vectors until the harness mission merges.

## Proposed work-package split (14)

Implementer Codex, reviewer Claude Sonnet, at most 2 rounds (charter §5, lean rule). Each WP owns
only the files listed; every WP runs gofmt, vet, its package tests and the size gate. Common
acceptance for every WP: `GOTOOLCHAIN=go1.27.4 gofmt -l . ` is empty, `go vet ./...` and
`go test ./internal/buildgate/...` pass, plus the WP's own commands.

| WP | Component(s) and scope | Owned files | Acceptance commands (plus common) | Size budget (lines / gate) | Depends on |
|---|---|---|---|---|---|
| WP01 | Freeze: `contract` core (codes, catalogue copy, Refusal, Result, Effect, Envelope, time, ids, `ErrNotBuilt`); `api/op`; every package's exported API as stubs with interfaces and view types; `api/wire.go` with compile-time assertions; `buildgate` (size, modules subset, imports); `cmd/agent-bus` dispatch skeleton | `internal/contract/{codes,catalogue,envelope,refusal,ids,time}.go`, `catalogue.json`; `internal/api/op/*`; `internal/*/api.go` stub files; `internal/api/wire.go`; `internal/buildgate/*`; `cmd/agent-bus/main.go` | `go build ./...`; `go test ./internal/contract/... ./internal/buildgate/...` (catalogue equality, envelope rendering of every code) | contract 350 / 1,100; stubs ≤ 15% of each gate | — |
| WP02 | `contract` decoder, shapes, RFC 8785, intent normalization, `shapetest`; `platform` (atomic replace, owner-only POSIX and Windows, lock, Clock) | `internal/contract/{decode,shape,canonical,intent}.go`; `internal/contract/shapetest/*`; `internal/platform/*` | `go test ./internal/contract/... ./internal/platform/...` (decoder reason/pointer table from the `http-common` vectors; RFC 8785 examples; lock contention between two processes) | contract +500 (850 / 1,100); platform 400 / 1,140 | WP01 |
| WP03 | `storage`: engine seam, bbolt, Create/Open, strict reopen, Tx, families, common fields, generation, retry registry; modules test to equality | `internal/storage/*.go` (not keylayout, stoppedstore) | `go test ./internal/storage/...` (reopen refusals; generation once per write tx; reservation key hash; second opener `busy`) | 720 + keylayout 182 = 900 / 1,160 | WP02 |
| WP04 | `identity` (issuer seam, token store, issue/register/revoke, hash uniqueness) and `governance` (source seam, export shape, digests, plan/publish, project.configure) | `internal/identity/*`, `internal/governance/*` | `go test ./internal/identity/... ./internal/governance/...` (shape conformance for their request and store shapes; digest examples from `governance` vectors) | identity 550 / 1,700; governance 500 / 1,600 | WP03 |
| WP05 | `membership` join flow: agents, intents, session.join (steps 1-6, choices), governance.acknowledge (mint guards), rejoin with continuity, `intent_deadline` rule, lead hook | `internal/membership/{join,acknowledge,intents,choices}.go` and their tests | `go test ./internal/membership/...` (choice commands verbatim; stale answer; one live session) | 900 / 3,200 (shared) | WP03 |
| WP06 | `membership` sessions: refresh, leave, status, remove (preview digest), Authorize (request-time expiry), Renew, lease and retirement rules, restart floor, RuleSource, retire by agent | `internal/membership/{sessions,expiry,floor,remove,rules}.go` and tests | `go test ./internal/membership/...` (N1 path: refused request commits expiry, stall and alert through fakes; floor values) | 800 / 3,200 (shared; WP05+WP06 ≤ 2,000) | WP03 |
| WP07 | `messaging` messages: send, reply, read (filters, `after`, `more`, notifier), ack, plan, delivery (party and nonparty views), reconcile; deliveries, inbox, cursors, sequence | `internal/messaging/{messages,deliveries,read,ack,plan,reconcile,notifier}.go` and tests | `go test ./internal/messaging/...` (filtered read leaves earlier deliveries; ack never lowers the cursor) | 900 / 3,200 (shared) | WP03 |
| WP08 | `messaging` work: assign (roster revalidation), begin, finish, cancel (pending; forced), read; obligations; `not_begun` deadlines; StallHeldBy; and `roster` (eligibility, project.roster) | `internal/messaging/{work,obligations,stall}.go`; `internal/roster/*` | `go test ./internal/messaging/... ./internal/roster/...` (`work_ref` round-trip byte-for-byte, FR-020; eligibility reason order) | messaging 800 (WP07+WP08 ≤ 1,800 / 3,200); roster 250 / 500 | WP03 |
| WP09 | `manager` (alerts, episodes, undelivered and lead publish, Sweeper, Scheduler seam, startup catch-up) and `status` (observation.report, freshness, readiness view, last notified) | `internal/manager/*`, `internal/status/*` | `go test ./internal/manager/... ./internal/status/...` (equal-deadline order; one alert per episode; older observation not applied) | manager 400 / 700; status 250 / 1,600 | WP03 |
| WP10 | `api`: TLS server, route table, pipeline steps 1-7, retry registry use, renewal, long poll, health, `http.unresolved`, `controller run` (signals, startup transaction, `ok` on stop) | `internal/api/*.go` except `wire.go` | `go test ./internal/api/...` (pipeline order with fake ops; a held read rechecks authorization; replay writes only the count) | 1,100 / 1,500 | WP03 |
| WP11 | `cli` core: grammar, `--help` text, command table, client config, bearer store + lock (N4), connection and bearer binding, `--root`, client library, envelope acceptance, rendering, exit codes, non-keyed commands | `internal/cli/{grammar,help,commands,config,bearers,connect,client,render}.go`, `cmd/agent-bus/main.go` (body) | `go test ./internal/cli/... ./cmd/agent-bus/...` (unknown token never echoed; lock file 0600; proxy variables ignored) | 1,200 / 3,200 (shared) | WP02 |
| WP12 | `cli` writes: attempts, `--attempt`, `--discard`, `--retry-key-file`, prospective secrets and pending entries, join bearer selection, stale-entry rule, rotation recovery, membership binding, N6, destructive `session remove`, client-side use of `contract.IntentSHA256` | `internal/cli/{attempts,secrets,join,recovery,remove}.go` and tests | `go test ./internal/cli/...` (crash between recorded and sent resends under the same key; N6 stderr line with unchanged envelope) | 1,300 (WP11+WP12 ≤ 2,600 / 3,200) | WP11 |
| WP13 | `install` (install.configure both forms, provider floor, provisioning tuple; controller.configure: root, store create, trust root and server cert, operator credential, endpoint file); `launcher` seams (Claude Code adapter, terminal backend `unsupported`); `wake` (attach) | `internal/install/*`, `internal/launcher/*`, `internal/wake/*` | `go test ./internal/install/... ./internal/launcher/... ./internal/wake/...` (wake handshake and wrong-nonce through an in-process fake MCP peer and an `httptest` TLS server) | install 600 / 5,200; launcher 120 / 2,300; wake 900 / 1,900 | WP12, WP03 |
| WP14 | Integration: final wiring fixes in `wire.go`; build the binary; `contract-test run --cli` on Linux; triage every fail (fix requests go to the owning package under this WP, recorded per vector); pass/fail/pending report with reasons; CI steps (build, managed vector run as a report, gates); `scripts/live-check.sh`; PR text sections for N1, N4, N6 and the measured sizes | `internal/api/wire.go`, `.github/workflows/ci.yml`, `scripts/live-check.sh`, `kitty-specs/.../vector-report.md`; fix commits in any package, each naming the vector | `go build -o bin/agent-bus ./cmd/agent-bus && go run ./cmd/contract-test run --cli bin/agent-bus docs/design/slice-1-contracts`; `go test -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`; `sh scripts/live-check.sh --dry-run ...` | fixes stay within each component's gate | WP01-WP13 |

Parallelism after WP03: WP04-WP10 run at once (7 lanes), WP11-WP13 run beside them from WP02.
Each server WP tests with fakes of its neighbours through the WP01 interfaces; the first real
end-to-end run is WP14, so WP14 carries a triage budget. If the vector run shows a contract gap,
WP14 stops and raises a change request (C-002) instead of bending a vector.
