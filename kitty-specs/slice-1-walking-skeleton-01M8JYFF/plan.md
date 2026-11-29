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
  request path. *Confirmed by the lead 2026-11-29.*
- **N4:** `bearers.json.lock` is created owner-only (0600; Windows owner-only DACL).
- **N6:** the CLI adds a stderr explanation when a join fails because the conversation's session is
  still live; the envelope stays the frozen one. An envelope-level next step would be a contract
  change (CR-1, optional).
  *Amended 2026-11-29:* the lead took CR-1 and CR-2. The server's step-3 `state_conflict` now
  carries `agent-bus session leave --conversation <C>`; the stderr line stays only for the
  session-bearer `forbidden` path, printed when status confirms the exact stored session is live.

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
**Scale/Scope**: about 12,870 production lines expected (15 gated components against a 30,000 sum
of high estimates; corrected 2026-11-29, round 1 #18); 210 CI vectors plus 4 rehearsal vectors (Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved); 209 before CR-5).

## Charter Check

| Principle or rule | How the plan complies |
|---|---|
| P2 Contracts first | The package is frozen; the binary is built against it and accepted by its vectors. Shapes are held to the schemas by a conformance test. |
| P3 One writer per record | Each family is written only through its owner package's code; `storage` hands each owner an owner-bound handle to its own bucket only (`Store.Owner`, once per owner, at wiring; round 1 #2). Cross-owner effects go through the owner's interface in the same transaction. |
| P4 Explicit state machines | Session, intent, delivery and obligation transitions are each enforced in one function in their owner package, table-driven where the machine has more than three states. |
| P5 Idempotent | One retry-key registry in `storage`, applied by `api` for every keyed operation and `observation.report`. |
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
internal/core/            leaf package: types shared by interface signatures (counted under contract)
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
internal/buildgate/vectorgate/  TEST TOOLING: vector acceptance gate (product failures vs harness gaps)
internal/e2e/             TEST TOOLING: first integrated path against the real binary
scripts/live-check.sh     generic live-check runbook (FR-021)
```

**Structure Decision**: one package per Level 3 component, so each size gate is a directory. The
only other production packages are `api/op` (so components can describe operations without
importing `api`) and the leaf `internal/core` (shared interface types, round 1 #2).

## Inter-component interfaces (frozen by WP01)

Rule: an interface is declared in the **consumer** package and satisfied by the owner's concrete
type; `api/wire.go` connects them. **Every type that crosses a package boundary in an interface
signature lives in the leaf package `internal/core`** (revised 2026-11-29, round 1 #2), which
imports only the standard library and `contract`. So no component imports a peer, for a call or
for a type, and the import graph is acyclic by construction: `core → contract`; `storage →
contract, platform, keylayout`; every server component → `core`, `storage`, `contract`,
`platform`, and `api/op` (for the `Ops() []op.Op` signature; revised 2026-11-29, round 2 #2);
`api/op → core, storage, contract`; `api → api/op` and every server component; `cli → core, contract, platform,
launcher`; `install → storage, identity, cli, launcher, platform`; `wake → cli, launcher`;
`cmd/agent-bus → api, cli, install, wake`. `TestImportGraph` enforces this table, and WP01's
`wire.go` compiles the real two-way wiring (membership ↔ messaging ↔ manager) against the stubs,
so a cycle cannot survive WP01.

**Owner-bound store handles** (round 1 #2). `storage.Open` returns a `*Store`; `Store.Owner(name)`
returns an `*storage.Owned` handle and may be called once per owner name (a second call panics).
`wire.go` calls it once per component and passes the handle to that component's constructor; a
component can reach only `owned.In(tx)`, its own bucket. `Tx` exposes no bucket by name.

### Shared types (`internal/core`)

`SessionView`: the **complete** `session_view` of `schemas/common.schema.json` (every member,
including `seat` and `last_notified_at`), always built by membership, so a receipt that embeds a
session (`work.begin`, `work.finish`, `session.refresh`) carries the full projection (revised
2026-11-29, round 2 new blocker 3); `AgentView` (id, machine, provider, model,
capabilities_declared; round 2 #3); `PolicyView` (digest, role entry, expiry), `RoleEntry`, `Expiry`,
`ApprovalView`, `DeliveryRef` (id, message id, sequence, recipient session, request id or null,
project), `DeliveryState`, `AlertEvent` (rule, delivery, request, episode), `ReadinessView`,
`Due` (deadline, rule, subject, owner), `AgentSpec`, `AgentWaiting`, `NewMessage` and `Published` (WP07's internal publish helper, used by WP08), `HeldClaim` (delivery id,
request sequence), `ProjectRole` (project, role, limit, needs_approval; **no** `open` flag: membership computes open
slots from its own sessions, round 2 #3). Rule names and the equal-deadline
order are constants here.

### Operation descriptor (`internal/api/op`)

```go
type BearerKind uint8 // Operator, Registration, Base, Session; a mask

type Principal struct {
    Kind         BearerKind
    CredentialID string // operator, base or session credential, or registration key id
    AgentID      string // base and session
    SessionID    string // session (also for a gone/left/retired session's bearer)
    SessionState string // the stored state at authentication: idle, working, gone, left, retired
    Grants       []string
}

type Call struct {
    Tx        *storage.Tx
    Now       time.Time         // sampled after the write transaction is acquired (round 1 #8)
    Principal Principal
    Body      json.RawMessage   // validated; the handler unmarshals into its struct
    Query     map[string]string // built only after duplicate-parameter validation (round 1 #4)
    Renewed   *core.SessionView // set when the pipeline renewed the caller in this transaction
}

type HeaderRule uint8 // HeaderRequired, HeaderForbidden
type KeySource uint8  // KeyFromHeader, KeyFromObservationID, KeyNone
type RenewRule uint8  // RenewNever, RenewOnSuccess, RenewIfStillLive, RenewByHandler

// Policy is resolved per request from the validated body and the principal, so a session.remove
// dry run is {HeaderForbidden, KeyNone, RenewNever}: it skips the registry lookup, the
// reservation and renewal, while a confirmed removal is {HeaderRequired, KeyFromHeader,
// RenewIfStillLive}. observation.report is {HeaderForbidden, KeyFromObservationID, RenewNever}.
type Policy struct {
    Header HeaderRule
    Key    KeySource
    Renew  RenewRule
}

type Op struct {
    Name    string
    Method  string
    Bearers BearerKind
    Policy  func(body json.RawMessage, p Principal) Policy // resolved after decoding (round 2 new blocker 4)
    Scope   func(c *Call) ([]any, error) // retry scope; default by principal kind; base scope resolves the conversation from the body (join) or from the intent (acknowledge)
    Owner   string              // reservation owner name
    Grant   string
    OK      int
    Shape   *contract.Shape
    Handle  func(c *Call) (contract.Result, error)
    Replay  func(c *Call, saved contract.Result) (contract.Result, error) // current-state members (work.begin `current`)
    Warnings func(body json.RawMessage, saved any) []contract.Code     // rebuilds replay warnings from the same intent and saved data (receipts store no warnings)
    Wait    func(c *Call) time.Duration // message.read only
}
```

Every server component exports `Ops() []op.Op` and `Families() []storage.Family` from its
`api.go`. `internal/api/wire.go` is written by WP01 and edited afterwards only by the integration
WPs (WP13, WP15).

### Cross-component interfaces (declared in the consumer; types from `core`)

| Consumer | Interface | Methods (all take `*storage.Tx`; all return `error`) | Satisfied by |
|---|---|---|---|
| `api` | `Authenticator` (credential issuer seam) | `Lookup(tx, route op.BearerKind, bearer) (op.Principal, error)`: hash → credential → kind and subject. Opaque `unauthenticated` for unknown, revoked base, or superseded session credential (`revoked_at` set when a rejoin replaces it; a departure does **not** set it, so a departed session's current bearer still resolves to the session kind). **On the registration route only registration keys are looked up: any other bearer, valid or not, is `unauthenticated` with `WWW-Authenticate: Bearer`** (surfaces.md:155-158; round 2 new blocker 1). A registration key authenticates while active and unexpired regardless of remaining uses (round 1 #5) | `identity.Issuer` |
| `api` | `SessionGate` | `Authorize(tx, sessionID, now) (core.SessionView, error)` (3c, applies due expiry, committing refusal); `Renew(tx, sessionID, now) (core.SessionView, error)`; `Grants(tx, sessionID) ([]string, error)`; `ConversationOfIntent(tx, intentID) (agent, conv string, ok bool, error)`; `State(tx, sessionID) (state string, ok bool, error)` (read-only, same transaction, fills `Principal.SessionState` before 3b; round 2 #5) | `membership.Service` |
| `membership` | `Credentials` | `HashTaken(tx, hash) (bool, error)`; `CreateSession(tx, hash, agent, sessionID) (credID, error)`; `ReplaceSession(tx, oldCredID, hash) (credID, error)`; `RevokeSession(tx, credID)` | `identity.Service` |
| `membership` | `Policies` | `Current(tx, project) (core.PolicyView, bool, error)`; `Role(tx, project, role)`; `Roles(tx) ([]core.ProjectRole, error)` (every project's roles by id then name, with `limit`; membership computes open slots, round 2 #3); `Approval(tx, intentID) (core.ApprovalView, bool, error)`; `ConsumeApproval(tx, id)` | `governance.Service` |
| `membership` | `Holds` | `HeldClaims(tx, sessionID) ([]core.HeldClaim, error)` (read-only, request-sequence order, for the removal preview, round 1 #3); `StallHeldBy(tx, sessionID, at) ([]contract.Effect, error)` | `messaging.Service` |
| `membership` | `LeadHook` | `LeadArrived(tx, project, sessionID, at)` | `manager.Service` |
| `membership` | `Notifications` (read) | `LastNotified(tx, sessionID) (*time.Time, error)` (the accepted `wake_notification` observation's `received_at`, round 1 #10) | `status.Service` |
| `identity` | `Agents` | `CreateAgent(tx, core.AgentSpec) (agentID, error)`; `RetireAgentSessions(tx, agentID, at) ([]contract.Effect, error)` | `membership.Service` |
| `governance` | `Intents` | `ApproveIntent(tx, project, intentID, approvalID) (state string, error)` | `membership.Service` |
| `messaging` | `Members` (round 1 #3) | `Session(tx, id) (core.SessionView, bool, error)` (caller's project and role for lead authority and party views); `LiveInRole(tx, project, role) ([]string, error)`; `Activity(tx, sessionID, presence *string, at) (core.SessionView, error)`: the one membership operation that applies presence (begin → `working`; the last claim released → `idle`), lease renewal and the deadline-entry replacement once, in the claim transaction, and returns the complete session projection for the receipt (round 2 #7) | `membership.Service` |
| `messaging` | `Eligibility` | `Check(tx, project, sessionID, opts) ([]string, error)` | `roster.Service` |
| `messaging` | `StallHook` | `Stalled(tx, core.DeliveryRef, at)` | `manager.Service` |
| `roster` | `Sessions` (read) | `Candidates(tx, project, role) ([]core.SessionView, error)`; `IdleSince(tx, sessionID) (*time.Time, error)`; `Available(tx, project) ([]core.AgentWaiting, error)`; `Agent(tx, agentID) (core.AgentView, error)` (machine, provider, capabilities for the filters, round 2 #3) | `membership.Service` |
| `roster` | `Roles` (read) | `Role(tx, project, role) (core.RoleEntry, bool, error)` (capacity and grants, round 2 #3) | `governance.Service` |
| `roster` | `Load` (read) | `OpenObligations(tx, sessionID) (int, error)` | `messaging.Service` |
| `roster` | `Readiness` (read) | `Readiness(tx, sessionID, now) (core.ReadinessView, error)` | `status.Service` |
| `manager` | `Publisher` | `PublishAlert(tx, project, to string, core.AlertEvent, at) (messageID, error)`; `DeliveryState(tx, deliveryID) (core.DeliveryState, error)` (the delivery's consumption and its current stall/pending episode number, so an alert is open only when its episode equals the current one, round 2 #9) | `messaging.Service` |
| `manager` | `Leads` | `LiveLeadAt(tx, project, at) (sessionID string, ok bool, error)`: live means state `idle`/`working` **and** `lease_deadline > at` (round 1 #9) | `membership.Service` |
| `manager` | `RuleSource` ×2 | `Due(tx, upTo) ([]core.Due, error)`; `Apply(tx, core.Due)` (membership: `session_lease`, `retirement`, `intent_deadline`; messaging: `not_begun`) | `membership`, `messaging` |
| `wake` | (structs) | `cli.Client`, `cli.Local` | `cli` |

The `status.Notified` write interface of the first draft is removed: `membership/sessions` has no
`last_notified_at` member (`schemas/store/membership-sessions.schema.json`), so the session view
projects it from the observation (round 1 #10).

### Stub convention (compilable handoff, round 1 #15)

WP01 writes, per package: `api.go` (exported types, interfaces, `Service`, constructor, `Ops`,
`Families`; **frozen**), and one `stub_wpNN.go` per later WP holding exactly the methods that WP
implements, each returning `contract.ErrNotBuilt`. The later WP owns `stub_wpNN.go`: it deletes
it and adds its own files, so no two WPs edit one file and every intermediate state compiles. A
change to a frozen `api.go` is an interface amendment: the WP stops and the orchestrator approves
it, recorded in the WP. WP01 also owns `go.mod`/`go.sum` (it makes `golang.org/x/sys` direct and
references both modules from the platform and storage stubs), the gates, and `wire.go`.

### Seams

| Seam | Interface (package) | Slice-1 implementation | Everything else |
|---|---|---|---|
| Provider adapter | `launcher.Provider`: `Name()`, `VersionFloor()`, `CheckVersion(program string) error`, `ChannelMethod() string` | `launcher.ClaudeCode` (floor 1.0.0; `notifications/claude/channel`) | `launcher.ProviderFor(name)` returns `unsupported` for any other name |
| Lifecycle backend | `launcher.Backend`: `Start`, `Probe`, `Stop` | `launcher.Terminal`: every method returns `unsupported` (attach launches nothing; no fake terminal, lead ruling) | hosted: `unsupported` |
| Governance source | `governance.Source`: `Compile(export json.RawMessage) (Compiled, error)` | `governance.SpecKittyExport` | none |
| Credential issuer | `api.Authenticator` | `identity.Issuer` (SHA-256 bearer index) | none |
| Storage engine | `storage.Engine` / `EngineTx` | `storage.Bolt` | none |
| Sweep timing (lead ruling) | `manager.Scheduler`: `Ticks(ctx) <-chan time.Time`; with `platform.Clock` | `manager.Ticker` (250 ms) | the later `rule_sweep_hold` hook wraps it; not built |

`unsupported` is tested at the seams the contract documents: a `launch_id` on `session.join`, and
`launcher.ProviderFor`/`Backend` for non-slice-1 adapters. Seat and handover operations have no
route; their paths stay `http.unresolved` (`not_found`) and their commands `cli.unresolved`
(round 1 #17).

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

**Owner checks the schemas express as branches** (round 1 #14). `Shape.Check` hooks, each with a
unit test of its exact pointer and reason: `session.join` (project/role pairing, `launch_proof`
without `launch_id`); `session.remove` (`expected_effects_sha256` with `dry_run`);
`identity.revoke` (exactly one of `agent` and `registration_key`); `project.configure` (`action:
create` refuses `intent`, `action: approve_intent` requires it; round 2 note); `observation.report` (the
value set depends on `subject`); `local.wake-config` (`args` exactly `["attach",
"--conversation", <ref>]`, `env` exactly `{}`); store families with `oneOf` per subject
(`status/observations`). `install configure` decodes an existing wake file before any write and
refuses an invalid one with `state_conflict` (tested). Raw-byte cases (duplicate members at any
depth, trailing data, invalid UTF-8) and exact refusal pointers are tested on byte fixtures in
`contract`, separately from the schema-agreement test, because a parsed object has already lost
its duplicates.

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

- **Create** (round 1 #1; signature revised round 2 #1). `storage.Create(root, meta, families,
  first func(s *Store, tx *Tx) error)` gives the callback the new store, so it can take owner
  handles (`s.Owner("identity")`) and write through the owner's own code. It creates the file
  owner-only, every owner bucket and family bucket, and runs one write transaction that is the
  store's **generation 1**: `storage/meta` (`format_version` 1, `generation` 1, hat, origin) and
  whatever `first` writes (`controller configure` passes the operator credential and its hash
  index). Test: configure → close → strict reopen with real bbolt succeeds and reports generation
  1 on `health.ready`.
- **Open.** `storage.Open(root, families, opts)` opens `store.db` with a 1 s bbolt lock timeout;
  a timeout is `busy` (`retry_after_seconds` 1). In one read transaction it checks
  `storage/meta.format_version` (other than 1 is `migration_required`, `data.from_version`), then
  decodes every record of every registered family with its owner's shape (`record_corrupt`,
  `data.bucket`, `data.family`).
- **Transactions.** `Store.Update(fn func(*Tx) error) error` and `Store.View`. One write
  transaction at a time (bbolt). Owners reach their bucket only through the owner-bound handle
  (`owned.In(tx)`).
- **Records and indexes are different writes** (round 1 #1). `Family` is declared as
  `Record` or `Index`. `PutRecord(key, rec)` stamps the common fields: `generation`, `revision`
  (previous + 1, or 1), `created_at` (kept), `updated_at` (`Tx.Now`), `last_change` from
  `Tx.Change`. `PutIndex(key, target any)` (target nil, a string, or an unsigned integer written as
  a JSON integer: `policy_current` holds a revision and `message_ids` a sequence; round 2 #1) writes exactly `{"schema_version": 1}` or
  `{"schema_version": 1, "target": <value>}` (`membership/deadlines`, `messaging/inbox`,
  `messaging/deadlines`, `credential_by_hash`, `session_by_conversation`, `message_ids`,
  `policy_current`). Values are marshalled with `contract.Canonical`.
- **Generation.** The first write or delete in an `Update` advances `storage/meta.generation`
  once; a transaction that writes nothing advances nothing. A replay writes only its
  reservation's `replays` in the retry request's own transaction.
- **Keys and scans** (round 1 #19). `Get`/`Put`/`Delete` take full keys through
  `keylayout.Encode`. `Scan(prefix []any, fn)` takes **0**..n-1 parts (an empty prefix scans the
  whole family, e.g. every session; round 2 new blocker 2) and `ScanTo(upper []any, fn)` iterates
  in key order from the start of the family up to and including an upper bound on the leading
  parts (the sweeper reads `deadlines` up to `unix_ms(now)` without knowing exact deadlines).
  Prefixes are encoded
  the same part encoding plus the trailing zero separator, so a string prefix `a` never matches
  `ab`; tests cover a boundary case per composite family, the restart floor over several
  sessions, catch-up across distinct deadlines, and strict reopen after a first publish and a
  first send (typed index targets). keylayout is unchanged (it is on `main`).
- **Retry-key registry.** `Tx.Reservation(scope []any, key string)` and `Tx.Reserve(scope, key,
  Reservation{Operation, IntentSHA256, Owner, Result{Status, Code, HTTPStatus, Data}})`, the
  frozen receipt shape. The record key is the hex SHA-256 of the RFC 8785 form of `[scope, key]`;
  the raw key is never stored. `state` is always `committed` in slice 1.
- **Time.** `Tx.Now` is sampled by `api` immediately after the write transaction is acquired
  (round 1 #8), so a request that waited for the writer never stamps an earlier time.
- **Engine seam.** `storage` talks to bbolt only through `Engine`/`EngineTx` in `bolt.go`.
- **Rule from the store design.** No transaction is held across a wait or network I/O: the body
  is read before the transaction starts, and the long poll waits outside any transaction.

## Request pipeline (api)

Order from surfaces.md "The request pipeline" (`docs/design/slice-1-contracts/surfaces.md:134`).
Steps 1 and 2 run **before** any transaction; steps 3 to 7 run in one `Update` transaction
(revised 2026-11-29, round 1 #4).

| Step | Where | What |
|---|---|---|
| 1 | `api`, no transaction | route lookup in the table built from `Ops()` (`not_found`, operation `http.unresolved`, `data` null, path never echoed); method (`method_not_allowed`, `Allow`); POST `Content-Type` (`request_invalid`, header `Content-Type`). Health routes skip step 3. |
| 2 | `api`, no transaction | raw request target over 8192 bytes → `request_too_large` (`limit_bytes` 8192); a POST body is read fully into memory with a cap of 262145 bytes under the server's read deadline, and more than 262144 → `request_too_large` (`limit_bytes` 262144). A slow or oversized client never holds the writer. The raw query is parsed preserving repeats (`url.ParseQuery` keeps every value) so a parameter given twice reaches step 4 as `duplicate_member`. |
| 3a | `identity.Issuer.Lookup`, then `SessionGate.State` | **Registration route: only registration keys are looked up; any other bearer, valid or not, is the same opaque `unauthenticated`** (surfaces.md:155-158; round 2 new blocker 1; checked by WP01's gate test, below). SHA-256, index lookup, credential state. Unknown, revoked, superseded incarnation or wrong secret → opaque `unauthenticated` with `WWW-Authenticate: Bearer`. The **current** bearer of a `gone`, `left` or `retired` session still resolves to the session kind with its state (round 1 #5). A registration key authenticates while active and unexpired even with its uses exhausted; the uses check is `identity.register`'s own, after the registry (so a committed registration replays). |
| 3b | `api` | the principal's kind against `Op.Bearers` (`forbidden`, `data.capability`); on `session.join` a session bearer passes only when its state is `gone`; a live, `left` or `retired` session's bearer there is `forbidden`, capability `base`. |
| 3c | `membership.Authorize` | session routes only: apply a due `session_lease` or `retirement` transition (the shared transition function, at the stored deadline), then `session_expired` (command `agent-bus session join`, `WWW-Authenticate: Bearer`) or `not_member`, both with `Commit`. |
| 4 | `contract.Decode` with `Op.Shape` | body or query (GET with a body is `not_allowed`). |
| 5 | `api` | `Op.Policy(body, principal)` resolved (round 2 new blocker 4); Idempotency-Key per its `Header`: required and pattern-checked, or `not_allowed` when forbidden (`governance.plan`, a removal dry run, `observation.report`). |
| 6 | `api` + `storage` | skipped when the policy's `Key` is `KeyNone` (a removal preview never touches the registry); key per the policy's `Key` (header, or `observation_id` for `observation.report`); scope per `Op.Scope` (session → `["session", id]`; base or a gone session's bearer on join → `["base", agent, conversation]` with the conversation from the join body, or for `governance.acknowledge` from the intent through `SessionGate.ConversationOfIntent`, so a continuity join and its base-bearer recovery share one scope; operator; registration); intent `contract.IntentSHA256(op, body)`. Other op or intent → `retry_key_reused`. Same → grant recheck under current state, then in **this** transaction: the saved receipt's status, code and HTTP status, `data`, warnings rebuilt by `Op.Warnings`, `replayed: true`, `Op.Replay` current-state members, and the replay count; no renewal. None → continue. |
| 7 | `Op.Handle` | grant check (`forbidden`, `data.capability` the grant), then the operation's own checks. On `ok`/`unchanged`: renewal per the policy's `Renew` (below), `Reserve` with the result whenever the policy has a key source (keyed writes and `observation.report`, including an `applied: false` observation), commit, answer. |

**Renewal rule** (round 1 #7; per request since round 2). Renewal is not a generic post-step. The resolved policy's `Renew` is:
`RenewNever` for `observation.report`, a `session.remove` dry run (a preview writes nothing and
leaves generation unchanged, tested) and every operator- or base-bearer call; `RenewIfStillLive`
for `session.leave`, `session.remove` (self-removal) and any write that may end the caller's
membership: the pipeline renews only if the caller's session is still `idle`/`working` after the
handler; `RenewOnSuccess` for the rest. For operations that change presence and lease in their
own transaction (`work.begin`, `work.finish`, `session.refresh`) the policy is `RenewByHandler`:
the handler calls `Members.Activity` (messaging) or membership's own refresh path, which applies
presence, lease and deadline entry once and returns the complete session for the receipt, sets
`Call.Renewed`, and the pipeline does not renew again (round 2 #7);
so presence, lease and the deadline entry are written once and the receipt carries the renewed
lease (checked against the stored deadline key in `st-g`). Reads by a session bearer renew at
authorization, in the read's transaction.

**Long poll** (round 1 #8). `message.read` with `wait_seconds > 0`: (1) subscribe to
`messaging.Notifier` **before** the first snapshot (a generation-counted channel); (2) run steps
3-7; if the filtered read is non-empty, answer; (3) else commit, wait outside any transaction for
a notification, the original deadline or cancellation; (4) on a notification re-subscribe, then
re-read with the actual filter in a new transaction (re-authorizing, which applies expiry, but
**without renewal**: only the entry authorization and the final successful authorization renew,
round 2 #8, `surfaces.md:327-334`); repeat until a match, the deadline or cancellation; (5) at the deadline, a final
authorization and empty read immediately before answering. `Notifier.Broadcast` is called after
the commit returns, never inside it. Tests: a matching commit racing subscription; unrelated
traffic for another recipient or kind does not end the wait; the caller's lease expiring during
the wait answers `session_expired`.

Panics are recovered into `internal_error`. TLS: `tls.Config{MinVersion: TLS12}`, certificate from
the root, HTTP/1.1 only, no redirects; read deadline 30 s for headers and body.

## Expiry, rule sweeps and the restart floor

- **Deadline indices.** `membership/deadlines` holds `session_lease`, `retirement` and
  `intent_deadline` entries; `messaging/deadlines` holds `not_begun` entries (written at
  `work.assign`, deadline = request time + `stall_not_begun_seconds`). Each renewal replaces its
  entry in the same transaction (one `session_lease` entry per live session). Entries are index
  writes (`{"schema_version": 1}`).
- **One transition function per rule**, in the owner: `membership.expireLease(tx, s, at)` sets
  `gone`, `retire_deadline = lease_deadline + retirement`, swaps the deadline entry, and calls
  `Holds.StallHeldBy(tx, s.ID, at)`; messaging stalls each `leased` delivery (claim kept,
  `last_change` rule `holder_gone`) and calls `StallHook.Stalled`. The sweep and `Authorize`
  both call it (N1, confirmed by the lead 2026-11-29).
- **Alert publication is deferred to the end of the transaction** (round 1 #9). `Stalled`
  records the alert episode (`manager/alerts`, `message` null) and queues it on the transaction
  (`Tx.OnCommitting(fn)`, a storage hook run once, last, before commit, on request paths; the
  sweeper and the startup catch-up instead call `manager.PublishPending(tx, at)` explicitly
  **after each deadline instant**, so during startup each missed deadline's alerts are resolved
  and published at that deadline, before the restart floor moves any lease; round 2 #9). The
  publication resolves the
  recipient with `Leads.LiveLeadAt(tx, project, at)`, where `at` is the transition time and a lead
  whose `lease_deadline <= at` is not live, and publishes through `Publisher.PublishAlert`;
  with no live lead the alert stays undelivered. So a lead whose lease falls due at the same
  instant never receives the alert, whichever subject is visited first, and N1's single
  transaction is kept.
- **Sweeper** (`manager.Sweeper`): on each `Scheduler` tick, collect due entries from both
  `RuleSource`s and group them by deadline instant. Each instant is one write transaction that
  applies its entries in the frozen order (`session_lease`, `retirement`, `not_begun`,
  `delivery_stalled`, then subject id; `intent_deadline` after them, D-10), re-checking each entry
  still exists, then runs the end-of-transaction publication. The transition time is the
  deadline. The 250 ms ticker meets "within 1 s".
- **Lead arrival.** `LeadArrived` (mint in the lead role, or continuity rejoin of a gone lead)
  publishes every undelivered alert of the project whose episode is still open, checked with
  `Publisher.DeliveryState` (the delivery is still in the alert's condition). Test: lead and
  worker expire at one instant (restart floor), the alert stays undelivered, a successor lead
  joins and receives it.
- **`not_begun`.** Applies only while the delivery is still `pending` and the assignee live;
  raises one alert per episode.
- **Startup.** `api.Run` opens the store, then one `Update` at R (sampled after the transaction
  is acquired): catch-up of every due rule except `session_lease`, each at **its missed deadline**
  as the transition time, in deadline order and the frozen equal-deadline order (a `gone` session
  retires if its retirement passed); then `membership.RestartFloor(tx, R)`: every `idle` or
  `working` session gets `lease_deadline = max(lease_deadline, R + lease)` and its entry
  replaced, with `last_change` rule `session_lease_floor` when it moved. Only after that commit
  does the server listen and `health.ready` answer.
- **N1 decision** (registered 2026-11-29; **confirmed by the lead 2026-11-29**). A request-time
  expiry raises its `delivery_stalled` alerts in the refused request's transaction through the
  shared transition function. Reasons: surfaces.md requires "the same whole `session_lease`
  transition as the sweep" and says "Stall alerts follow the Stall alerts rules"; one code path,
  no window without an alert. CR-2 (taken) adds the sentence to surfaces.md.

## CLI attempt store and bearer store

- **Locations.** `$XDG_CONFIG_HOME/agent-bus/` (`client.json`, `bearers.json`,
  `bearers.json.lock`) and `$XDG_STATE_HOME/agent-bus/` (`attempts/`, `channel/`, `policy/`).
  When the variable is unset: `$HOME/.config` and `$HOME/.local/state` on every OS (the harness
  always sets them). Directories 0700, files 0600; any other mode is `unsafe_location` with the
  role.
- **Bearer store.** One JSON document (`local.bearer-store` shape). Every read-modify-write takes
  the exclusive lock on `bearers.json.lock` via `platform.Lock` from before the read through the
  durable publication of the replacement; the lock is never held across network I/O. Before
  clearing or replacing an entry the writer compares it, under the lock, with the entry the
  caller used, and keeps a changed entry (round 1 #11). Readers read without the lock. **N4:**
  the lock file is created with `platform.CreateOwnerOnly` (0600 on POSIX; a DACL granting only
  the owner on Windows) and checked like the store; a wrong mode is `unsafe_location`, role
  `bearer_store`.
- **Two files, an ordered protocol** (round 1 #11). The attempt record and the bearer store are
  separate files (possibly on separate filesystems), so they are never published by one rename.
  Order: (1) under the lock, publish `bearers.json` with the pending entry keyed by the attempt
  reference; (2) publish `attempts/<ref>.json` as `recorded`; (3) only then send. A pending entry
  with `intent` null and no attempt record is an **interrupted preparation** (a pending entry
  whose `intent` is set belongs to a verified join awaiting acknowledgement and is kept, round 2
  #11; test: join → restart → another conversation's write → acknowledge): nothing was sent, and the next locked
  write of the store removes it. On a verified result: (a) promote under the lock (base entry,
  session entry) or write `--secret-out` (atomic, 0600); (b) for `governance acknowledge`,
  publish the nonce candidate **before** publishing the minted session entry; (c) only then settle
  (remove) the attempt. A crash between (a) and (c) leaves the attempt; `--attempt` replays,
  and promotion is idempotent. Tests: a crash injected between every pair of publications; two
  processes updating different conversations concurrently keep both entries.
- **Attempts.** `attempts/<ref>.json` (`local.attempt` shape), durable publication through
  `platform.WriteAtomic` (temp file 0600 in the same directory, fsync, rename, directory fsync;
  on Windows `MoveFileEx` with write-through and no directory flush). The reference is 10 random
  lowercase letters and digits; the retry key 32 random bytes base64url. `intent_sha256` is
  `contract.IntentSHA256(op, body)`, the one normalization table that the server's step 6 also
  uses, so client and server cannot disagree.
- **Transport outcomes** (round 1 #12). The CLI does not use `http.Transport`: it dials TLS
  itself, serialises the whole request into a buffer, writes it over the connection counting
  bytes, and reads the reply with `http.ReadResponse` under the response deadline and the
  4194304-byte cap. So there is no implicit retransmission and no proxy, and the write outcome is
  exact: zero bytes written (connect failure → `bus_unreachable`; interruption → `interrupted`,
  attempt removed), partial (`outcome_unknown`, attempt kept `unknown`), complete (`sent` is
  republished, then the reply is read). Any byte written makes a failure `outcome_unknown`.
- **Settlement.** A reply settles only when it is a valid envelope naming the operation sent,
  with the route's HTTP status for `ok`, and the operation's result shape (`Open`, so additive
  fields are kept) validates; a valid server refusal settles as that refusal (except under
  `--attempt`, which keeps it `pending_reconciliation`). An unusable success is `outcome_unknown`
  for a write and `response_invalid` for a read. A failed replay keeps the attempt's key, body and
  membership binding. Tests name `cli-partial-write`, `cli-invalid-success-receipt` and
  `cli-replay-not-ok`.
- **Prospective secrets.** As above, then the promotion rules of surfaces.md "CLI".
- **Connection.** Trust pool from the **same bytes** whose SHA-256 is the provisioning digest (the
  file is read once, round 1 #20); `ServerName` from the origin; dial `connect` or the origin;
  tuple check before dial; response deadline `response_timeout_seconds` (+ wait). `root_not_found`
  carries `scope.root_sha256` and never the path (round 1 #20). `--retry-key-file` is opened once,
  then `Fstat` on the open handle checks a regular file, the caller's ownership and mode 0600
  (round 1 #20).
- **N6 decision** (registered 2026-11-29; **amended 2026-11-29** by the lead's ruling taking
  CR-1, and by round 1 #21). The server now carries the next step on the envelope (CR-1:
  `session.join` step 3, `state_conflict` with command `agent-bus session leave --conversation
  <C>`). The CLI keeps the stderr line only on the path the envelope cannot cover: a join sent with
  the stored session bearer that answers `forbidden` (`data.capability` `base`), and only when
  the status probe confirms that **the exact stored session** (same session id) is `idle` or
  `working`. The line is `agent-bus: this conversation still has a live session <session id>; run
  agent-bus session leave with the same --conversation before joining another scope.` It names
  no caller text. A base-bearer `state_conflict` from steps 4 or 5 (no continuity proof,
  pending-hash mismatch) prints nothing extra.

## Attach (MCP stdio)

`wake.Main(args, stdin, stdout, stderr)` (revised 2026-11-29, round 1 #13). Concurrency:

- one **stdin reader** goroutine (JSON-RPC requests, `ping`, EOF → exit 0);
- one **stdout writer** goroutine owning stdout; every notification and response goes through its
  channel, so lines never interleave;
- one **supervisor** goroutine owning the session state machine (`reconnect`, `resume`, `first
  join`), started after the handshake;
- independent **timers**: heartbeat (`session.refresh` every `heartbeat_seconds`, keyed, also while
  the channel is unconfirmed), readiness (`observation.report` immediately on the first nonce
  equality, then every `observation_interval_seconds`; unkeyed, random `observation_id`), local
  state poll every `heartbeat_seconds` (scoped join; candidate file
  `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`, deleted on either outcome; constant-time
  comparison; a mismatch sends a fresh confirmation request);
- a **poller** goroutine for the wake long poll, with its own cancellable context, so a 30 s
  `message.read` never blocks a heartbeat, a ping or EOF. It pages with `after` while `more`,
  hints each not-yet-hinted pending delivery once per process, reports `wake_notification`, and
  waits `heartbeat_seconds` before the next read when a page held only hinted deliveries.

All requests go through `cli.Client` and `cli.Local`, so bearer selection, attempts, pending
entries and rotation recovery are the CLI's code. The nonce is 32 random bytes base64url, in
memory only. Exit 0 on stdin EOF, 2 after a refused join or an ended session.

**Timing source for a replacement process** (round 1 #13). A reconnect has no policy in hand:
`session.refresh` returns only the session view and a continuity join returns `policy: null`.
The CLI therefore writes the verified role policy's `expiry` to
`$XDG_STATE_HOME/agent-bus/policy/<C>.json` (owner-only, atomic) whenever a verified join result
for C carries `policy`, and attach reads it on reconnect. **CR-3 option (a), approved by the lead
2026-11-29:** when the cache is missing or unreadable, attach falls back to the documented
slice-1 timer values (`docs/design/state-machines.md:691`: heartbeat 30 s within a 90 s lease;
the table states no observation interval, so readiness reports also use 30 s) and writes one
stderr diagnostic saying it is using the fallback and why. It never fails silently and never runs
without a heartbeat. The server-side source is the slice-2 follow-up, issue #10 (see
kentonium3/agent-bus#10). WP12 writes the cache and WP14 reads it. Tests: restart and muted replacement against an
in-process fake MCP peer and an `httptest` TLS server.

## Size gate per component

`internal/buildgate` (tests only) counts raw lines of non-test `.go` files per component
directory (sub-packages included; `stoppedstore`, `shapetest`, `buildgate` and `e2e` excluded and
reported apart) and fails when a component exceeds its high estimate. `go test -v -run
TestSizeGate ./internal/buildgate` prints the measured table for the PR and the hand-in.
`internal/core` (shared types, about 120 lines) counts under `contract`.

| Component | Package(s) | High estimate (gate) | Slice-1 expectation |
|---|---|---|---|
| contract | `internal/contract`, `internal/core` | 1,100 | 950 (core 120) |
| platform | `internal/platform` | 1,140 (data model M12) | 400 |
| storage | `internal/storage`, `keylayout` | 1,160 (M12) | 900 (the 182-line keylayout counted once, inside this figure) |
| identity | `internal/identity` | 1,700 | 550 |
| governance | `internal/governance` | 1,600 | 500 |
| membership | `internal/membership` | 3,200 | 1,700 |
| messaging | `internal/messaging` | 3,200 | 1,700 |
| roster | `internal/roster` | 500 | 250 |
| manager | `internal/manager` | 700 | 400 |
| status | `internal/status` | 1,600 | 250 |
| api | `internal/api`, `api/op` | 1,500 | 1,100 |
| cli | `internal/cli`, `cmd/agent-bus` | 3,200 | 2,550 |
| install | `internal/install` | 5,200 | 600 |
| launcher (seams) | `internal/launcher` | 2,300 | 120 |
| wake | `internal/wake` | 1,900 | 900 |
| **Total** | | **30,000** | **12,870** |

(Corrected 2026-11-29, round 1 #18: the first draft's totals, 13,500 and 31,500, were
mis-added.) `contract` (86%), `cli` (80%), `storage` (78%) and `api` (73%) are the tightest; each
is measured at the end of WP02, WP03, WP10 and WP12 and again on the first integrated path
(WP13), and a WP whose package passes 90% of its gate stops and reports before adding more.

## Module check and import graph

- **Modules** (`TestLinkedModules`): `go build -o <tmp>/agent-bus ./cmd/agent-bus`, then
  `go version -m`; the `dep` lines must be exactly `go.etcd.io/bbolt` and `golang.org/x/sys`,
  **from WP01 on**: WP01 owns `go.mod` and its platform and storage stubs already reference both
  modules (round 1 #15), so no later WP edits the gate.
- **Imports** (`TestImportGraph`): `go list -deps -json ./cmd/agent-bus` must not contain
  `internal/storage/stoppedstore`, `internal/contracttest`, `internal/schemacheck`,
  `internal/hygiene`, `internal/contract/shapetest`, `internal/buildgate`, `internal/e2e` or any
  `jsonschema` module; each component's imports of other internal packages must be in the
  allowed table of "Inter-component interfaces".
- Both run in `go test ./...` on every OS; the existing stoppedstore guard step stays.

## Vector acceptance: product failures apart from harness gaps

(Added 2026-11-29, round 1 #16.) The bare runner selects all 214 vectors (213 before CR-5; Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved)) and, in managed mode,
exits 1 for any pending result (`cmd/contract-test/run.go:99`), so it cannot be a WP's
acceptance while the harness mission is still building actions. The gate is
`go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select <set>
docs/design/slice-1-contracts` (test tooling, WP01):

1. It reads the frozen vector files and selects the CI vectors (`ci` not false): 210 ids (209 before CR-5).
   `--select http-only` narrows them to vectors whose own steps contain no `cli` step (fixtures
   may); `--select all-ci` keeps all 210.
2. It runs `go run ./cmd/contract-test run --cli <bin> --json --only <id,id,...>
   docs/design/slice-1-contracts` (the package directory last, `cmd/contract-test/run.go:18,40`),
   parses the complete JSON report **before** looking at the exit status (1 is expected while any
   vector is pending), and requires every
   selected id exactly once in the report.
3. It classifies each result: `passed`; **harness gap** = `pending` whose **(id, reason) pair**
   equals the reason that the runner's own static preflight
   (`internal/contracttest/run.Preflight(fixture chain, vector, Managed, GOOS)`,
   `preflight.go:19`) gives for that vector, all of them reasons of the freeze.md "Harness
   limits" classes (revised 2026-11-29, round 2 new blocker 5: a reason class alone would accept
   `pending: store` on `hc-method`);
   **product failure** = `failed`, or `pending` with any other reason.
4. It prints the three lists with counts, and exits 1 on any product failure. Harness gaps are
   reported, never counted as passes.

Because the gap set comes from the runner's own reasons, it shrinks automatically as the harness
mission lands actions; nothing in this mission records a stale list.

**Sign-off** (who decides what):

| Check | Owner | Passes when |
|---|---|---|
| First integrated path | WP13 | `vectorgate --select http-only`: 0 product failures; the Go end-to-end test passes |
| Full CI set | WP15 | `vectorgate --select all-ci`: 0 product failures; harness gaps listed with reasons in `vector-report.md` |
| Final sign-off (mission acceptance) | orchestrator | `vectorgate --select all-ci --require-zero-gaps`: 210 passed, 0 gaps (Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved)) |
| Done criterion 2 | orchestrator, after the harness mission merges and main is merged in | `vectorgate --select all-ci`: 210 passed, 0 gaps |
| Rehearsals (4 `ci: false`) | orchestrator, in the harness mission's rehearsal run | all 4 pass |
| Done criterion 5 | orchestrator | a real `scripts/live-check.sh` run on the program's own root and hat with `--guard` evidence for the neighbouring suite unchanged; a dry run proves only that the script lists its steps |

## Live-check runbook

`scripts/live-check.sh` (POSIX sh; WP15). Arguments: `--bin PATH --root DIR --hat NAME --port N
[--guard PATH]... [--dry-run]`. It refuses a root that exists and is not empty, a hat named
`personal`, and a port already listening. It creates per-actor `XDG_CONFIG_HOME`/`XDG_STATE_HOME`
under a work directory beside the root (operator, lead, worker), records a SHA-256 manifest of
every `--guard` path (recursive, with modes) and the listening-socket table before and after,
then: `controller configure`; `controller run` in the background (PID kept, `wait $pid` after
SIGTERM); `install configure` per actor; `identity issue` twice; `identity register` for lead and
worker; `project configure --create`; `governance plan` and `publish` with a generic two-role
export (lead `needs_approval`, worker); lead join, operator approval, lead acknowledge; worker
join and acknowledge; lead `message send` to the worker; worker `message read` and `message ack`;
both `session leave`; server stop. It prints each step's code, writes the before/after manifests
as its evidence, and exits 0 only if every step is `ok`, every guard manifest is unchanged and
every `--guard-port P` (the neighbouring suite's listening endpoint) is listening both before and
after. A real run (without `--dry-run`) refuses to start without at least one `--guard` and one
`--guard-port` (round 2 note).
`--dry-run` prints the steps. It prints no bearer and no environment. It records that
`start-launch-boundary` moved to slice 4 and needs no launch account. The orchestrator runs it
for real (sign-off table above); no WP runs it against a live suite.

## Contract changes CR-1 and CR-2 (taken by the lead, 2026-11-29), and CR-3 to CR-7

All approved changes are applied by **WP01**, so the package validates with them before any
implementation:

- **CR-1** (scope confirmed by the lead 2026-11-29T06:38Z: all three vectors).
  `docs/design/slice-1-contracts/surfaces.md` "Join flow", `session.join` step 3: the
  `state_conflict` for a conversation that already has a live session carries
  `next_step.command` `agent-bus session leave --conversation <C>` (C the request's conversation
  reference). Reason: N6, the generic next step gives no way forward. One refusal, one next step:
  `join-one-live-session` (step 2), `join-live-conflict` (step 2) and
  `join-conversation-per-agent` (step 4) in `vectors/join.json` expect the command instead of
  `null`. (The first draft of this section held CR-1 pending this scope question; resolved.)
- **CR-2.** `surfaces.md` "Retry keys", "What a refusal writes": add the sentence "Those
  transitions include the stall alerts that their claim stalls raise under Stall alerts." Reason:
  N1, confirmed.
- **CR-3** (approved, option (a)). The per-conversation policy cache
  `$XDG_STATE_HOME/agent-bus/policy/<C>.json`, written by the CLI and read by attach on restart,
  with the logged timer fallback (Attach section). Follow-up: kentonium3/agent-bus#10 (slice 2,
  server-side source).
- **CR-4** (accepted for slice 1). `idle_since` lives in memory in membership, seeded at restart
  from each idle session's `updated_at`; a status or roster read just after a restart shows
  `idle_since` reset to that value. Recorded in the PR text.
- All four are recorded with their reasons in a **new** section of `freeze.md`, "Phase-4 contract
  changes (slice-1-walking-skeleton)": CR-1 and CR-2 as contract edits, CR-3 and CR-4 as notes.
  No other `freeze.md` row is touched (the harness mission owns its rows).
- WP01 acceptance includes `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
  exiting 0 after the edits.

**Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved).** CR-5 below, first written as proposed, is taken: the approved form is
`id-register-other-bearer` in `vectors/identity.json` (not `hc-register-other-bearers` in
`http-common.json`), which makes the package 214 vectors with 210 in CI. Two further changes were
approved the same day and are rows of the freeze.md Phase-4 section:

- **CR-6** (taken). `$defs/choice/properties/command` maxLength rises from 300 to 400; the longest
  composed menu command is 324 characters. Applied by WP05.
- **CR-7** (taken). Vector `rec-rejoin-rotation-lost`, step 6 actor changes from `worker3` to
  `worker`: the step reads the worker's own conversation after its rotation recovery. Applied by
  WP15.

**Proposed, not taken (needs the lead)** (as first written; CR-5 is now taken, see above):

- **CR-5 (registration route, other bearer kinds; round 2 new blocker 1).** The frozen vectors
  cover a wrong registration secret (`id-wrong-secret`, `cli-register-wrong`), a revoked or
  exhausted key (`id-revoke-registration-key` steps 3-4, `id-register-replay` step 4) and a valid
  **session** bearer on `identity.register` (`hc-bearer-kind` step 2,
  `vectors/http-common.json:848`). No vector presents a valid **operator** or **base** bearer to
  `identity.register`. Proposal: a new vector `hc-register-other-bearers` asserting 401
  `unauthenticated` with `WWW-Authenticate: Bearer` for both. Until it is approved, WP01's gate
  test below covers them in Go.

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

## Proposed work-package split (15)

(Revised 2026-11-29, round 1 #15: whole-file ownership, a compilable stub handoff,
provisioning separated from attach, and an early integrated path. The split grows from 14 to 15
because of those two separations.)

Implementer Codex, reviewer Claude Sonnet, at most 2 rounds (charter §5, lean rule). Each WP owns
only the files listed and deletes its own `stub_wpNN.go`; a needed change to a frozen `api.go` or
to another WP's file is an interface amendment approved by the orchestrator. Common acceptance
for every WP: `gofmt -l .` empty, `go vet ./...`, `go test ./...` (which runs the size, module and
import gates) with `GOTOOLCHAIN=go1.27.4`, plus the WP's own commands. A product failure found by
an integration WP (WP13, WP15) is returned to the owning WP by the orchestrator (a rejection
while it is in review, else a fix WP), never patched in another WP's files. **Test files:** each
WP owns the `_test.go` file of every source file it owns (`join.go` → `join_test.go`); the
per-package `helpers_test.go` is WP01's and frozen; `cmd/agent-bus/main_test.go` is WP01's
(updated for the skeleton), `dispatch_test.go` WP11's (round 2 #15).

### WP01 interface review gate

WP01 gets a dedicated Codex review before any parallel WP is claimed; **no WP from WP02 on is
claimed until it passes** (lead ruling 2026-11-29). The review checks each item below, one by
one, against the delivered `api.go`, `core`, `op`, storage stubs, gates and wiring:

| Item | Source | WP01 must show |
|---|---|---|
| I-1 | R1 #1, R2 #1 | `storage.Create(root, meta, families, first func(*Store, *Tx) error)`; `PutRecord` and `PutIndex(key, target any)` with nil, string and unsigned-integer targets |
| I-2 | R2 new 2 | `Scan` with 0..n-1 prefix parts and `ScanTo(upper)` |
| I-3 | R1 #2, R2 #2 | every cross-package signature uses `core` types; `TestImportGraph` table includes `component → api/op` and `api/op → core, storage, contract`; `wire.go` compiles membership ↔ messaging ↔ manager; `Store.Owner` once per owner |
| I-4 | R1 #3, R2 #3 | `Policies.Roles` with limits (no `open`); `Members.Session/LiveInRole/Activity`; `Holds.HeldClaims`; roster `Sessions.Agent` and `Roles.Role` |
| I-5 | R1 #5, R2 #5 | `Authenticator.Lookup(tx, route, bearer)`; `SessionGate.State`; `Principal.SessionState` |
| I-6 | R1 #6, R2 new 4 | `op.Op.Policy(body, principal) Policy{Header, Key, Renew}`, `Scope`, `Owner`, `Warnings`, `Replay` |
| I-7 | R1 #7, R2 #7 | `RenewByHandler`; `Members.Activity` returns the complete session; `Call.Renewed` |
| I-8 | R2 new 3 | `core.SessionView` has every member of `common.schema.json` `session_view` (incl. `seat`, `last_notified_at`); `Notifications.LastNotified` |
| I-9 | R1 #9, R2 #9 | `Leads.LiveLeadAt`; `Publisher.DeliveryState` with the episode number; `manager.PublishPending(tx, at)`; `Tx.OnCommitting` |
| I-10 | R1 #15, R2 #15 | one `stub_wpNN.go` per later WP with exactly that WP's methods; `helpers_test.go`; WP07's internal `publish` signature frozen; `go.mod` with both modules direct; `TestLinkedModules` equality passes |
| I-11 | R1 #16, R2 #16, R2 new 5 | `vectorgate`: package dir passed last, full JSON parsed before the exit status, exact id/reason pairs from `run.Preflight`, `--require-zero-gaps` |
| I-12 | R2 new 1 (security) | the registration gate test below exists and compiles (`go vet -tags wpgate`) |
| I-13 | lead rulings | CR-1 on the three vectors and CR-2 applied, `validate` exits 0; freeze.md section holds CR-1 to CR-4 and touches no other row |

**Registration gate test** (`internal/api/gate_registration_test.go`, build tag `wpgate`, written
by WP01, frozen). Through the real pipeline with real identity, a `POST /v1/identity/register`
with a valid body authenticated by (a) a valid operator bearer, (b) a valid base bearer, (c) a
valid session bearer, (d) an unknown secret, (e) a revoked registration key must each answer
HTTP 401 with header `WWW-Authenticate: Bearer` and the body byte-equal to the catalogue
`unauthenticated` envelope for operation `identity.register` (`data` null, `next_step.command`
null), identical across (a) to (e), with nothing written (generation unchanged). WP01 delivers it
compiling against the stubs; **WP10's acceptance runs it** (`go test -tags wpgate -run
TestRegistrationOpaque401 ./internal/api`) and it joins the default build in WP15. The frozen
vectors that check the same property, run by WP13's vector gate with `--only`: `hc-bearer-kind`
step 2 (valid session bearer → 401 `unauthenticated`, `WWW-Authenticate: Bearer`),
`id-wrong-secret` (wrong secret → 401, never `forbidden`), `cli-register-wrong` (wrong secret end
to end, exit 2 `unauthenticated`), `id-revoke-registration-key` steps 3-4 and
`id-register-replay` step 4 (revoked key → 401). Cases (a) and (b) have no frozen vector: CR-5.

| WP | Component(s) and scope | Owned files | Acceptance commands (plus common) | Size budget (lines / gate) | Depends on |
|---|---|---|---|---|---|
| WP01 | Freeze: `contract` core (codes, catalogue copy, Refusal, Result, Effect, Envelope, time, ids, `ErrNotBuilt`); `internal/core`; `api/op`; every package's frozen `api.go`, its `stub_wpNN.go` files and its shared `helpers_test.go` (temp store, fakes of the neighbour interfaces); `api/wire.go` with the real two-way wiring; `go.mod`/`go.sum`; `buildgate` (size, modules = exactly two, imports with the `api/op` edges) and `buildgate/vectorgate` (exact id/reason pairs); `cmd/agent-bus` skeleton; the registration gate test; **CR-1 (all three vectors) and CR-2**, and the new freeze.md section with CR-1 to CR-4 | `internal/contract/{codes,catalogue,envelope,refusal,ids,time}.go` and their tests, `catalogue.json`; `internal/core/*`; `internal/api/op/*`; `internal/*/api.go`; `internal/*/stub_wp*.go`; `internal/*/helpers_test.go`; `internal/api/wire.go`; `internal/api/gate_registration_test.go`; `internal/buildgate/**`; `go.mod`, `go.sum`; `cmd/agent-bus/main.go`, `cmd/agent-bus/main_test.go`; `docs/design/slice-1-contracts/{surfaces.md,freeze.md,vectors/join.json}` (CR edits only) | `go build ./...`; `go test ./internal/contract/... ./internal/buildgate/...`; `go vet -tags wpgate ./internal/api/`; `go run ./cmd/contract-test validate docs/design/slice-1-contracts`; then the **WP01 interface review gate** (below) | contract 350 + core 120 / 1,100 | none |
| WP02 | `contract` decoder, shapes, owner-check hooks, RFC 8785, intent normalization, `shapetest`; `platform` (atomic replace, owner-only POSIX and Windows, lock, Clock) | `internal/contract/{decode,shape,canonical,intent}.go`, `stub_wp02.go`; `internal/contract/shapetest/*`; `internal/platform/*` (not `api.go`) | `go test ./internal/contract/... ./internal/platform/...` (raw-byte decoder fixtures; RFC 8785 examples; lock contention between two processes) | contract +480 (950 / 1,100); platform 400 / 1,140 | WP01 |
| WP03 | `storage`: engine seam, bbolt, Create (generation 1), Open, strict reopen, Tx, owner-bound handles, record vs index writes, boundary-aware prefix scans, generation, retry registry, `OnCommitting` hook | `internal/storage/*.go` except `api.go`, keylayout, stoppedstore | `go test ./internal/storage/...` (create → close → reopen; generation once per write tx; index records exactly as frozen; prefix boundary; second opener `busy`) | 720 + keylayout 182 = 900 / 1,160 | WP02 |
| WP04 | `identity` (issuer seam, Lookup states, issue/register/revoke, hash uniqueness) and `governance` (source seam, export shape, digests, plan/publish, project.configure, `Roles`) | `internal/identity/*`, `internal/governance/*` (not `api.go`) | `go test ./internal/identity/... ./internal/governance/...` (shape conformance; digest examples; exhausted registration key still authenticates for replay) | identity 550 / 1,700; governance 500 / 1,600 | WP03 |
| WP05 | `membership` join flow: agents, intents, session.join steps 1-6 and choices (menu over `Roles`), CR-1 command, governance.acknowledge mint guards, rejoin with continuity, `intent_deadline`, `LeadArrived` call, `ConversationOfIntent` | `internal/membership/{join,acknowledge,intents,choices}.go`, `stub_wp05.go` | `go test ./internal/membership/...` (menu, stale answer, one live session, choice commands verbatim) | 900 / 3,200 | WP03 |
| WP06 | `membership` sessions: refresh, leave, status (with `last_notified_at` from `Notifications`), remove (preview from `HeldClaims`), `Authorize`, `Renew`, `State`, `Activity`, `Agent`, lease and retirement rules, restart floor, `RuleSource`, `RetireAgentSessions`, `LiveLeadAt`, `IdleSince` | `internal/membership/{sessions,expiry,floor,remove,rules,presence}.go`, `stub_wp06.go` | `go test ./internal/membership/...` (N1 path through fakes; floor values; preview leaves generation unchanged) | 800 / 3,200 (WP05+WP06 ≤ 2,000) | WP03 |
| WP07 | `messaging` messages: send, reply, read (filters, `after`, `more`), Notifier, ack, plan, delivery (party and nonparty views via `Members`), reconcile; deliveries, inbox, cursors, sequence | `internal/messaging/{messages,deliveries,read,ack,plan,reconcile,notifier}.go`, `stub_wp07.go` | `go test ./internal/messaging/...` (filtered read; cursor never lowered; nonparty view omits evidence) | 900 / 3,200 | WP03 |
| WP08 | `messaging` work: assign (roster revalidation), begin and finish (presence, lease and deadline once through `Members.Activity`; receipts carry the full session), cancel (pending; forced), read; obligations; `not_begun` deadlines; `HeldClaims`, `StallHeldBy`, `DeliveryState`; and `roster` | `internal/messaging/{work,obligations,stall}.go`, `stub_wp08.go`; `internal/roster/*` (not `api.go`); calls WP07's frozen internal `publish(tx, core.NewMessage) (core.Published, error)` for the request and reply messages (round 2 #15) | `go test ./internal/messaging/... ./internal/roster/...` (`work_ref` round-trip, FR-020; `work-two-open` shape; eligibility reason order) | messaging 800 (WP07+WP08 ≤ 1,800 / 3,200); roster 250 / 500 | WP07 |
| WP09 | `manager` (episodes, deferred publication with `LiveLeadAt`, lead arrival, Sweeper by deadline instant, Scheduler seam, startup catch-up) and `status` (observation.report, freshness, readiness view, `LastNotified`) | `internal/manager/*`, `internal/status/*` (not `api.go`) | `go test ./internal/manager/... ./internal/status/...` (equal-deadline lead+worker; one alert per episode; older observation reserved but not applied) | manager 400 / 700; status 250 / 1,600 | WP03 |
| WP10 | `api`: TLS server, route table, pipeline steps 1-7 with pre-transaction size and buffering, retry registry use, renewal rules, long poll, health, `http.unresolved`, `controller run` | `internal/api/*.go` except `api.go`, `wire.go`, `op/` | `go test ./internal/api/...` (fake ops: pipeline order, oversized unauthenticated POST is 413, slow body holds no writer, held-read races, replay in one transaction) | 1,100 / 1,500 | WP03 |
| WP11 | `cli` core: grammar, `--help`, command table, client config, bearer store + lock (N4), raw TLS transport with byte-count outcomes, connection and bearer binding, `--root`, envelope acceptance, rendering, exit codes, non-keyed commands | `internal/cli/{grammar,help,commands,config,bearers,transport,connect,client,render}.go`, `stub_wp11.go`; `cmd/agent-bus/dispatch.go`, `dispatch_test.go` | `go test ./internal/cli/... ./cmd/agent-bus/...` (unknown token never echoed; lock 0600; proxy variables ignored; partial-write outcome) | 1,250 / 3,200 | WP02 |
| WP12 | `cli` writes: attempts, `--attempt`, `--discard`, `--retry-key-file`, the two-file publication protocol, prospective secrets, join bearer selection, stale-entry rule, rotation recovery, membership binding, N6 line, destructive `session remove`, policy cache (CR-3 interim) | `internal/cli/{attempts,secrets,join,recovery,remove,policycache}.go`, `stub_wp12.go` | `go test ./internal/cli/...` (crash between every publication pair; concurrent conversations; invalid success receipt; replay not ok) | 1,300 (cli ≤ 2,550 / 3,200) | WP11 |
| WP13 | Provisioning and the first integrated path: `install` (install.configure both forms, floor, tuple, invalid wake file); controller.configure (root, `storage.Create` with the operator credential at generation 1, trust root and server cert, endpoint file); `launcher` seams; `internal/e2e` end-to-end test; wiring fixes in `wire.go` | `internal/install/*`, `internal/launcher/*` (not `api.go`); `internal/e2e/*`; `internal/api/wire.go` | `go test ./internal/install/... ./internal/launcher/... ./internal/e2e/...` (configure → run → reopen → issue → register → publish → join → ack → send → read → ack, real binary); `go build -o bin/agent-bus ./cmd/agent-bus && go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select http-only docs/design/slice-1-contracts` | install 600 / 5,200; launcher 120 / 2,300 | WP04-WP12 |
| WP14 | `wake`: attach (goroutine model, nonce, heartbeat, readiness, poller, exit codes) | `internal/wake/*` (not `api.go`) | `go test ./internal/wake/...` (handshake, wrong nonce, restart and muted replacement against a fake MCP peer and an `httptest` TLS server; 30 s poll never delays a 2 s heartbeat) | 900 / 1,900 | WP12, WP13 |
| WP15 | Final integration: full vector gate and triage report; CI steps (build, vector gate as a report job on Linux, gates); `scripts/live-check.sh`; PR text sections for N1, N4, N6, CR-1 to CR-4 and the measured sizes | `internal/api/wire.go`, `.github/workflows/ci.yml`, `scripts/live-check.sh`, `kitty-specs/slice-1-walking-skeleton-01M8JYFF/vector-report.md` | `go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci docs/design/slice-1-contracts` (0 product failures); `go test -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`; `sh scripts/live-check.sh --dry-run ...` | fixes stay within each gate | WP01-WP14 |

Parallelism: after WP03, WP04-WP10 run at once; WP11-WP12 run beside them from WP02. WP13 joins
them into the first real path; WP14 and WP15 follow.

## Post-plan review round 1 (Codex gpt-6.2-astra, 2026-11-29)

Verdict REVISE, 16 blockers and 5 notes. All were checked against the frozen contracts; none is
rebutted. One line per finding:

1. Store bootstrap and index writes: **fixed**. Store transaction model (Create is generation 1
   with the operator credential; `PutRecord` vs `PutIndex`), WP03 acceptance. Confirmed:
   `schemas/store/storage-meta.schema.json` (`generation` minimum 1); index schemas allow only
   `schema_version` and `target`.
2. Import cycle and owner-bound handles: **fixed**. Shared types in the leaf `internal/core`,
   two-way wiring compiled in WP01, `Store.Owner` handles (Inter-component interfaces).
3. Missing owner methods: **fixed**. `Policies.Roles`, `Members.Session/LiveInRole/SetPresence`,
   `Holds.HeldClaims` added (interface table; WP05, WP06, WP08).
4. Size check order and the writer: **fixed**. Steps 1-2 before any transaction with a bounded
   buffer; repeated query parameters kept (Request pipeline).
5. Authentication results by credential state: **fixed**. `Lookup` keeps departed sessions'
   current bearers as the session kind; exhausted registration keys authenticate (3a, 3b).
6. Retry descriptor: **fixed**. `Header`, `Key`, `Scope`, `Owner`, `Warnings`; observation
   receipts reserved; replay in the retry's transaction (Operation descriptor, step 6).
7. Generic renewal: **fixed**. `Op.Renew` rules and handler-owned renewal for begin, finish and
   refresh (Renewal rule).
8. Long poll gaps: **fixed**. Subscribe before snapshot, broadcast after commit, loop on the real
   filter, time sampled after acquiring the transaction (Long poll; Store, Time).
9. Equal-deadline alert to a departing lead: **fixed**. Batch per deadline instant, deferred
   publication with `LiveLeadAt`, `DeliveryState` for open episodes, catch-up at missed deadlines
   (Expiry section). N1's single transaction is kept.
10. `last_notified_at` and `idle_since`: **fixed** for `last_notified_at` (projected from the
    observation; `status.Notified` removed). `idle_since` has no durable source in the frozen
    schemas: interim in-memory design plus **CR-4** for the lead.
11. Two-file publication: **fixed**. Ordered protocol, interrupted-preparation rule,
    compare-before-replace (CLI section; WP12 tests).
12. Partial sends and unusable successes: **fixed**. Raw TLS transport with byte-count outcomes;
    settlement validates status and result shape (CLI section; WP11, WP12).
13. Attach starvation and timings: **fixed**. Goroutine model with an independent poller and one
    stdout writer; policy cache for replacement processes, recorded as **CR-3** for the lead.
14. Decoder branches: **fixed**. Owner check hooks listed and tested; raw-byte fixtures separate
    from schema agreement (Strict decoding).
15. Handoff and integration timing: **fixed**. Stub convention, whole-file ownership, WP01 owns
    `go.mod` and gates, provisioning split from attach, first integrated path in WP13 (WP split).
16. Acceptance cannot separate harness gaps: **fixed**. `vectorgate` with 209 CI ids (210 after CR-5, Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved)), product
    failures vs harness gaps by the runner's reasons, and the sign-off table (Vector acceptance).
17. Scope counts: **fixed**. spec.md Intent Summary and Assumptions now give 28 HTTP operations,
    4 local paths including attach, 2 unresolved operations and 7 deferred (41 in all), and 125
    schemas (`find schemas -name '*.json'` counts 125); unsupported tested at the documented seams
    (Seams).
18. Size totals: **fixed**. 12,870 expected / 30,000 high, keylayout counted once, tight
    components measured early (Size gate).
19. Prefix scans: **fixed**. Boundary-aware prefix encoding in storage (Store, Keys and scans).
20. Credential and diagnostic checks: **fixed**. `Fstat` on the open retry-key file, one read of
    the trust root for digest and pool, `root_not_found` with `scope.root_sha256` (CLI section).
21. N6 guidance: **fixed**. The stderr line is printed only when status confirms the exact stored
    session is live; CR-1 covers the envelope (CLI section, N6).

Lead rulings folded in the same day: N1 confirmed; CR-1 and CR-2 taken (applied by WP01; CR-1's
two additional step-3 vectors await the lead's scope confirmation); the platform process probe is
deferred (D-13); N4 agreed.

## Post-plan review round 2 (Codex gpt-6.2-astra, 2026-11-29)

Verdict REVISE: 10 round-1 items open, 5 new blockers, 2 notes. None is rebutted. Lead rulings of
2026-11-29T06:38Z folded in the same pass.

Round-1 items re-opened:

- R1 #1: **fixed**. `Create` hands the callback the new `*Store` for owner handles; `PutIndex`
  takes typed targets (string or JSON integer, `governance-policy_current` and
  `messaging-message_ids` schemas); reopen tested after first publish and send (Store).
- R1 #2: **fixed**. Import table adds `component → api/op` and `api/op → core, storage,
  contract` (Inter-component interfaces; gate item I-3).
- R1 #3: **fixed**. `Roles` returns limits, membership computes open slots; roster gets
  `Sessions.Agent` and `Roles.Role` (interface table; I-4).
- R1 #5: **fixed**. `SessionGate.State` read in the same transaction; departures do not set a
  session credential's `revoked_at`, rejoin supersession does (interface table, step 3a; I-5).
- R1 #7: **fixed**. `Members.Activity` applies presence, lease and deadline once and returns the
  complete session; `RenewByHandler` (Renewal rule; I-7).
- R1 #8: **fixed**. Intermediate re-reads authorize without renewing; entry and final
  authorization renew; the timeout scan returns any match (Long poll).
- R1 #9: **fixed**. `PublishPending` after each deadline instant in sweeps and the startup
  catch-up, before the floor; episode number compared on lead arrival (Expiry; I-9).
- R1 #11: **fixed**. Pending entries with `intent` set are kept; only `intent` null without an
  attempt record is an interrupted preparation (CLI section).
- R1 #15: **fixed**. WP08 depends on WP07 and calls its frozen `publish` helper; test-file
  ownership stated; `main_test.go` to WP01, `dispatch_test.go` to WP11 (WP split; I-10).
- R1 #16: **fixed**. The runner gets the package directory last, the JSON report is parsed
  before the exit status, and final sign-off requires 209 passes with zero gaps (210 after CR-5, Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved)) (Vector
  acceptance; I-11).

New:

- N-1 registration route: **fixed**. Restored: only registration keys are looked up there; any
  other bearer is opaque 401 (`surfaces.md:155-158`; `hc-bearer-kind` step 2,
  `vectors/http-common.json:848`). WP01 writes a gate test for operator, base, session, unknown
  and revoked bearers; CR-5 proposes a vector for the operator and base cases (I-12).
- N-2 scans: **fixed**. Empty-prefix `Scan` and ordered `ScanTo(upper)`; tests for the floor
  over several sessions and catch-up across distinct deadlines (Store; I-2).
- N-3 session view: **fixed**. `core.SessionView` is the complete `session_view`; membership builds
  every receipt's session (Shared types; I-8).
- N-4 removal preview: **fixed**. `Op.Policy(body, principal)` resolves header, key source and
  renewal per request, so a preview skips the registry and renewal (Operation descriptor,
  steps 5-7; I-6).
- N-5 vectorgate pairs: **fixed**. Harness gaps are exact (id, reason) pairs from
  `run.Preflight` (Vector acceptance; I-11).
- Note, live isolation: **fixed**. A real run needs `--guard` and `--guard-port`, and checks the
  neighbour's port before and after (Live-check runbook).
- Note, decoder: **fixed**. `project.configure` action branch added to the owner checks.

Lead rulings: CR-1 on all three vectors (WP01 applies it); CR-3 option (a) with the logged
fallback to the state-machines.md timer values (follow-up: issue #10); CR-4 accepted (in memory,
reset at restart); all recorded in mission A's freeze.md section (Contract changes). WP01 gets a
dedicated Codex review gate before any parallel WP (WP01 interface review gate).
