---
work_package_id: WP01
title: 'Freeze: contract core, shared types, frozen package APIs, stubs, wiring, gates and contract changes'
dependencies: []
requirement_refs:
- FR-003
- FR-016
- FR-017
- FR-019
- NFR-001
- NFR-002
- NFR-007
- C-002
- C-006
- SC-001
- SC-003
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: f861a9423633a13ed1cb52ce68a384a6b8070f7a
created_at: '2026-11-29T07:42:56.412051+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
- T009
- T010
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: architect-alphonso
authoritative_surface: internal/
create_intent:
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/contract/catalogue.go
- internal/contract/catalogue_test.go
- internal/contract/envelope.go
- internal/contract/envelope_test.go
- internal/contract/refusal.go
- internal/contract/refusal_test.go
- internal/contract/ids.go
- internal/contract/ids_test.go
- internal/contract/time.go
- internal/contract/time_test.go
- internal/contract/catalogue.json
- internal/contract/api.go
- internal/contract/stub_wp02.go
- internal/platform/api.go
- internal/platform/helpers_test.go
- internal/platform/stub_wp02.go
- internal/platform/stub_wp02_unix.go
- internal/platform/stub_wp02_windows.go
- internal/storage/api.go
- internal/storage/helpers_test.go
- internal/storage/stub_wp03.go
- internal/identity/api.go
- internal/identity/helpers_test.go
- internal/identity/stub_wp04.go
- internal/governance/api.go
- internal/governance/helpers_test.go
- internal/governance/stub_wp04.go
- internal/membership/api.go
- internal/membership/helpers_test.go
- internal/membership/stub_wp05.go
- internal/membership/stub_wp06.go
- internal/messaging/api.go
- internal/messaging/helpers_test.go
- internal/messaging/stub_wp07.go
- internal/messaging/stub_wp08.go
- internal/roster/api.go
- internal/roster/helpers_test.go
- internal/roster/stub_wp08.go
- internal/manager/api.go
- internal/manager/helpers_test.go
- internal/manager/stub_wp09.go
- internal/status/api.go
- internal/status/helpers_test.go
- internal/status/stub_wp09.go
- internal/api/api.go
- internal/api/helpers_test.go
- internal/api/stub_wp10.go
- internal/api/wire.go
- internal/api/gate_registration_test.go
- internal/cli/api.go
- internal/cli/helpers_test.go
- internal/cli/stub_wp11.go
- internal/cli/stub_wp12.go
- internal/install/api.go
- internal/install/helpers_test.go
- internal/install/stub_wp13.go
- internal/launcher/api.go
- internal/launcher/stub_wp13.go
- internal/wake/api.go
- internal/wake/helpers_test.go
- internal/wake/stub_wp14.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/contract/catalogue.go
- internal/contract/catalogue_test.go
- internal/contract/envelope.go
- internal/contract/envelope_test.go
- internal/contract/refusal.go
- internal/contract/refusal_test.go
- internal/contract/ids.go
- internal/contract/ids_test.go
- internal/contract/time.go
- internal/contract/time_test.go
- internal/contract/catalogue.json
- internal/contract/api.go
- internal/contract/stub_wp02.go
- internal/platform/api.go
- internal/platform/helpers_test.go
- internal/platform/stub_wp02.go
- internal/platform/stub_wp02_unix.go
- internal/platform/stub_wp02_windows.go
- internal/storage/api.go
- internal/storage/helpers_test.go
- internal/storage/stub_wp03.go
- internal/identity/api.go
- internal/identity/helpers_test.go
- internal/identity/stub_wp04.go
- internal/governance/api.go
- internal/governance/helpers_test.go
- internal/governance/stub_wp04.go
- internal/membership/api.go
- internal/membership/helpers_test.go
- internal/membership/stub_wp05.go
- internal/membership/stub_wp06.go
- internal/messaging/api.go
- internal/messaging/helpers_test.go
- internal/messaging/stub_wp07.go
- internal/messaging/stub_wp08.go
- internal/roster/api.go
- internal/roster/helpers_test.go
- internal/roster/stub_wp08.go
- internal/manager/api.go
- internal/manager/helpers_test.go
- internal/manager/stub_wp09.go
- internal/status/api.go
- internal/status/helpers_test.go
- internal/status/stub_wp09.go
- internal/api/api.go
- internal/api/helpers_test.go
- internal/api/stub_wp10.go
- internal/api/wire.go
- internal/api/gate_registration_test.go
- internal/cli/api.go
- internal/cli/helpers_test.go
- internal/cli/stub_wp11.go
- internal/cli/stub_wp12.go
- internal/install/api.go
- internal/install/helpers_test.go
- internal/install/stub_wp13.go
- internal/launcher/api.go
- internal/launcher/stub_wp13.go
- internal/wake/api.go
- internal/wake/helpers_test.go
- internal/wake/stub_wp14.go
- internal/core/**
- internal/api/op/**
- internal/buildgate/**
- go.mod
- go.sum
- cmd/agent-bus/main.go
- cmd/agent-bus/main_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/identity.json
role: architect
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Freeze: contract core, shared types, frozen package APIs, stubs, wiring, gates and contract changes

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `architect-alphonso`
- **Role**: `architect`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---
## Objective

Freeze every cross-package interface of the `agent-bus` binary as compiling Go: the `contract`
core, `internal/core` types, the `api/op` descriptor, each package's frozen `api.go` with one
`stub_wpNN.go` per later WP, the two-way wiring, the build gates and the vector gate. Apply CR-1,
CR-2 and CR-5 and record CR-1 to CR-5 in freeze.md. Then WP02 to WP14 run in parallel.

## Context

- **Why this WP exists.** Every later WP runs in parallel against what WP01 freezes. An interface
  frozen wrong forces a cross-WP amendment (IC-01 risk), so derive every method from the plan
  sections below and the 2026-11-29 decisions (D2, D3) in this prompt, not from invention.
- **Mission inputs** (the plan is authoritative; its dated "Post-plan review round 1"/"round 2"
  sections override earlier text): `kitty-specs/slice-1-walking-skeleton-01M8JYFF/plan.md` sections
  "Inter-component interfaces (frozen by WP01)", "Stub convention", "Seams", "The refusal and
  result types", "Strict decoding without a JSON Schema engine", "Store transaction model over
  bbolt", "Size gate per component", "Module check and import graph", "Vector acceptance", "Contract
  changes CR-1 and CR-2 ...", "WP01 interface review gate"; `research.md` D-07, D-08, D-11, D-14,
  D-15, D-17, D-19, D-22, D-23, D-24; `data-model.md` (owners per record).
- **Import rule** (plan "Inter-component interfaces"): an interface is declared in the
  **consumer** and satisfied by the owner's type; `api/wire.go` connects them. Every type in a
  cross-package signature lives in `internal/core` (stdlib and `contract` only). No peer imports.
- **Stub convention** (plan "Stub convention"): per package, `api.go` (exported types,
  interfaces, `Service`, constructor, `Ops`, `Families`; **frozen**) and one `stub_wpNN.go` per
  later WP holding exactly that WP's methods, each returning `contract.ErrNotBuilt` (panicking
  with it where there is no `error` result). The later WP deletes its stub and adds its own files.
- **Approved, not yet in the plan** (lead, 2026-11-29): CR-5 is **taken**: vector
  `id-register-other-bearer` in `vectors/identity.json` (not the plan's `hc-register-other-bearers`
  in http-common.json). CI vectors become **210**, the package 214 (was 213); gate item **I-14**
  is added. Read the plan's 209 as "every CI vector (210 with CR-5)"; never hard-code it.
- **Commit rule** (plan "The refusal and result types"): a refusal rolls the transaction back
  unless `Refusal.Commit` is set. Exactly these set it: `session_expired` and `not_member` from
  `SessionGate.Authorize` after it applied a due `session_lease` or `retirement` transition, and
  `choice_required` from `governance.acknowledge` mint guard 5. WP01 provides the type.
- **Two reviews** (decision D5, 2026-11-29): a per-WP review by Claude (Sonnet) AND a separate
  Codex (gpt-6.2-astra) interface-gate review of I-1 to I-15. No WP from WP02 on is claimed until
  both pass (see Reviewer Guidance).

## Owned files

Exactly the frontmatter `owned_files`. In component packages these are literal paths and WP01
creates exactly those files there (each `api.go`, the listed `helpers_test.go`, every
`stub_wpNN.go` including platform's `stub_wp02.go`, `stub_wp02_unix.go`, `stub_wp02_windows.go`,
plus `internal/api/wire.go` and `gate_registration_test.go`), and no other file there without an
amendment. Also: the six `internal/contract` sources, their tests and `catalogue.json`;
`internal/core/**`, `internal/api/op/**`, `internal/buildgate/**` (incl. `vectorgate/`); `go.mod`,
`go.sum`, `cmd/agent-bus/main.go` and `main_test.go`; the five docs/design files (CR edits only).

Later WPs own only the new files their frontmatter lists. The only sanctioned later edits to WP01
files (each recorded in that WP's hand-off), paths under `internal/`:
- each later WP **deletes its own stub(s)**: WP02 `contract/stub_wp02.go`, `platform/stub_wp02*.go`;
  WP03 `storage/stub_wp03.go`; WP04 `identity/stub_wp04.go`, `governance/stub_wp04.go`; WP05
  `membership/stub_wp05.go`; WP06 `membership/stub_wp06.go`; WP07 `messaging/stub_wp07.go`; WP08
  `messaging/stub_wp08.go`, `roster/stub_wp08.go`; WP09 `manager/stub_wp09.go`,
  `status/stub_wp09.go`; WP10 `api/stub_wp10.go`; WP11 `cli/stub_wp11.go`; WP12
  `cli/stub_wp12.go`; WP13 `install/stub_wp13.go`, `launcher/stub_wp13.go`; WP14 `wake/stub_wp14.go`;
- **WP13 and WP15 edit `api/wire.go`**, integration wiring only;
- **WP15 edits `api/gate_registration_test.go`**, only to drop the `wpgate` build tag.

A change to any `api.go` is an interface amendment. Every `api.go` and `helpers_test.go` is
frozen once both reviews pass.

**Read but do not edit:** `internal/storage/{keylayout,stoppedstore}/**`, `internal/contracttest/**`,
`cmd/contract-test/**`, `internal/schemacheck/**`, `internal/hygiene/**`, `cmd/hygiene/**`,
`.github/workflows/ci.yml`, every other `docs/design/` file (notably `slice-1-contracts/README.md`,
`catalogue.json`, `schemas/**`, the other vector files), and the mission's `kitty-specs/` files.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP01 is the WP that says: it applies CR-1, CR-2 and CR-5 and the freeze.md section, and nothing
else under docs/design.

Additional for WP01: no module is added, upgraded or removed (DIRECTIVE_051, research D-15);
`golang.org/x/sys` only moves from indirect to direct at its current version (v0.29.0 in
`go.mod` today). Do not write any behaviour a later WP owns: a stub is a signature and
`ErrNotBuilt`, nothing more.

## Branch Strategy

Planning base and merge target: `feat/slice-1-walking-skeleton`; mission branch
`kitty/mission-slice-1-walking-skeleton-01M8JYFF`; worktrees per computed lane from `lanes.json`
(never pick a base by hand). The orchestrator starts this WP with
`spec-kitty agent action implement WP01 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`;
the implementer runs no spec-kitty commands.

### Subtask T001: contract core

**Purpose**: the one envelope and refusal model every package uses (FR-003, plan "The refusal and
result types").

**Steps**:
1. `catalogue.json`: byte copy of `docs/design/slice-1-contracts/catalogue.json`. `catalogue.go`
   embeds it (`//go:embed`), parses it once (`codes` and `warnings` arrays; rows carry `code`,
   `status`, `exit`, `http`, `retry`, `message`, `next_step`, `owner`) and exposes lookups for
   status, message, next-step text, HTTP statuses and CLI exit code.
2. `codes.go`: `type Code string`, one constant per code: the 37 catalogue codes (`ok`,
   `unchanged`, ..., `could_not_check`, `internal_error`) and the 5 warnings (`scope_not_found`,
   `kind_synonym`, `wake_not_observed`, `seat_state_changed`, `no_eligible_candidate`), named
   `CodeOK`, `CodeStateConflict`, `WarnScopeNotFound` and so on.
3. `refusal.go`, from the plan plus decision D3 item 8 (`Scope`):
   ```go
   type Refusal struct {
       Code       Code
       Data       any         // members surfaces.md names, else nil
       Command    string      // next_step.command; "" encodes null
       Header     http.Header // Allow, WWW-Authenticate, Retry-After when the code needs them
       RetryAfter int         // only with busy
       Commit     bool        // the request transaction commits despite the refusal
       Scope      *Scope      // envelope scope; e.g. root_not_found sets scope.root_sha256, never the path
   }
   func (r *Refusal) Error() string
   func Refuse(c Code) *Refusal // plus WithData, WithCommand, WithScope, Committing (chainable)
   type Result struct {
       Code     Code
       Data     any
       Scope    *Scope // GET results only
       Warnings []Code
       Replayed bool
   }
   type Effect struct{ Kind, Target, Result string }
   var ErrNotBuilt = errors.New("not built")
   ```
   `Scope` holds the envelope `scope` members (`origin`; optional `project`, `session`,
   `root_sha256`, per surfaces.md); `Effect` has JSON tags `kind`, `target`, `result`. The CLI
   (WP11) and `controller run` (WP10, via `cmd/agent-bus`) set `Refusal.Scope` on `root_not_found`.
4. `envelope.go`: `Envelope(operation string, r Result, attempt ...any) []byte`,
   `RefusalEnvelope(operation string, r *Refusal, attempt ...any) []byte` (or an equivalent
   optional-attempt form; the CLI adds `attempt`) and `HTTPStatus(c Code, okStatus int) int`.
   Rules (surfaces.md "The envelope in slice 1"): `status`, `code`, `message`, `next_step.text`
   verbatim from the catalogue; `next_step` null exactly for `ok`/`unchanged`;
   `next_step.command` null unless set; `data` null on a refusal unless set; `warnings` as codes
   (never null); `exclusions` always `[]`; `scope` only when set (`RefusalEnvelope` renders
   `Refusal.Scope`); `replayed: true` only when replayed; `retry_after_seconds` exactly with
   `busy`. Order: `schema_version` (1), `operation`, `status`, `code`, `message`, `data`,
   `next_step`, `warnings`, `exclusions`, then optional members. `encoding/json` (RFC 8785 is WP02's).
5. `time.go`: format and parse UTC RFC 3339 with exactly three fractional digits and `Z`
   (pattern `^[0-9]{4}-...\.[0-9]{3}Z$` in `schemas/common.schema.json`), plus `UnixMS`.
6. `ids.go`: new ids `<prefix>-<26 chars [0-9a-z]>` from `crypto/rand` for prefixes `a r c j s m
   d l o p`, and a validator per prefix (patterns in `common.schema.json` `$defs`).

**Files**: the six sources and their tests, `catalogue.json`.

**Validation**: `catalogue_test.go`: byte equality with `../../docs/design/slice-1-contracts/catalogue.json`
and code constants equal to the catalogue's set (37 + 5). `envelope_test.go`: the
`unauthenticated` refusal for `identity.register` is byte-equal to vector `id-wrong-secret`'s body
(`data` null, `next_step.command` null, `warnings: []`, `exclusions: []`); a refusal with `Scope`
renders `scope`; `HTTPStatus` for `ok` (200 vs 201), a 4xx and `internal_error`.

**Edge cases**: a code missing from the catalogue panics at init; never put caller text in `message`.

### Subtask T002: internal/core shared types

**Purpose**: the leaf package holding every type used in a cross-package signature (plan "Shared
types (`internal/core`)", research D-17). Counted under `contract` (about 120 lines).

**Steps**:
1. `SessionView`: the **complete** `session_view` of `schemas/common.schema.json`: `id`, `agent`,
   `conversation_ref`, `project`, `role`, `state`, `presence`, `lease_deadline`, `retire_deadline`,
   `incarnation`, `seat`, `last_notified_at` (nullable as pointers; JSON tags = schema names).
2. `IntentView`: the **complete** `intent_view`: `id`, `state`, `scope`, `deadline`, `launch_id`
   (D3 item 1). `AgentView`: the complete `agent_view`: `id`, `machine`, `provider`, `model`,
   `capabilities_declared`, `registered_at` (D3 item 5; WP06 fills it from the agent record).
3. `PolicyView` (digest, role entry, expiry), `RoleEntry`, `Expiry` (policy timers incl.
   `stall_not_begun_seconds`), `ApprovalView`, `DeliveryRef` (id, message id, sequence, recipient
   session, request id or null, project), `DeliveryState` with `Consumption`, `Episode` (the
   current stall/pending episode), `Project` and `Request` (the request message id) (D3 item 2),
   `AlertEvent` (rule, delivery, request, episode), `ReadinessView`, `Due` (deadline, rule,
   subject, owner), `AgentSpec`, `AgentWaiting`, `NewMessage` and `Published` (WP07's internal
   publish helper), `HeldClaim` (delivery id, request sequence), `ProjectRole` (project, role,
   limit, needs_approval; **no** `open` flag: membership computes open slots, round 2 #3).
4. Rule-name constants `RuleSessionLease`, `RuleRetirement`, `RuleIntentDeadline`,
   `RuleNotBegun`, `RuleDeliveryStalled`, `RuleSessionLeaseFloor`, `RuleHolderGone` (values
   `session_lease`, ..., `holder_gone`), and the equal-deadline order as a function or table:
   `session_lease`, `retirement`, `not_begun`, `delivery_stalled`, then subject id;
   `intent_deadline` after them (plan "Sweeper", D-10). Imports: stdlib and `contract` only.

**Files and validation**: `internal/core/*.go` and a small `_test.go`: the order function, and
the JSON member names of `SessionView`, `IntentView`, `AgentView` equal to the properties of
`session_view`, `intent_view`, `agent_view` (read `schemas/common.schema.json` with
`encoding/json`; do not import `schemacheck`).

### Subtask T003: internal/api/op

**Purpose**: the operation descriptor so components describe operations without importing `api`
(plan "Operation descriptor (`internal/api/op`)", D-08, D-22).

**Steps**: copy the plan's declarations exactly:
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
    Now       time.Time         // sampled after the write transaction is acquired
    Principal Principal
    Body      json.RawMessage   // validated; the handler unmarshals into its struct
    Query     map[string]string // built only after duplicate-parameter validation
    Renewed   *core.SessionView // set when renewed in this transaction
}
type HeaderRule uint8 // HeaderRequired, HeaderForbidden
type KeySource uint8  // KeyFromHeader, KeyFromObservationID, KeyNone
type RenewRule uint8  // RenewNever, RenewOnSuccess, RenewIfStillLive, RenewByHandler
type Policy struct { Header HeaderRule; Key KeySource; Renew RenewRule }
type Op struct {
    Name     string
    Method   string
    Bearers  BearerKind
    Policy   func(body json.RawMessage, p Principal) Policy
    Scope    func(c *Call) ([]any, error)
    Owner    string
    Grant    string
    OK       int
    Shape    *contract.Shape
    Handle   func(c *Call) (contract.Result, error)
    Replay   func(c *Call, saved contract.Result) (contract.Result, error)
    Warnings func(body json.RawMessage, saved any) []contract.Code
    Wait     func(c *Call) time.Duration // message.read only
}
```
Bearer kinds are bit flags (`Operator = 1 << iota` ...) so `Bearers` can be a mask. Policy
examples to keep in comments: a `session.remove` dry run is `{HeaderForbidden, KeyNone,
RenewNever}`; a confirmed removal `{HeaderRequired, KeyFromHeader, RenewIfStillLive}`;
`observation.report` `{HeaderForbidden, KeyFromObservationID, RenewNever}`.

**Imports**: `core`, `storage`, `contract` only (allowed edge `api/op -> core, storage, contract`).

**Validation**: a test that the bearer kinds are distinct single bits and that a mask check works.

### Subtask T004: storage and platform frozen api.go and stubs

**Purpose**: the store and platform APIs every component programs against (plan "Store
transaction model over bbolt", "Seams"). WP03 implements storage; WP02 implements platform.

**Steps**:
1. `internal/storage/api.go` declares (signatures from the plan; bodies in `stub_wp03.go`):
   - `Create(root string, meta Meta, families []Family, first func(s *Store, tx *Tx) error) (*Store, error)`
     (generation 1: `storage/meta` plus whatever `first` writes).
   - `Open(root string, families []Family, opts Options) (*Store, error)`; `(*Store).Close`;
     `(*Store).Update(fn func(*Tx) error) error`, `(*Store).View(fn func(*Tx) error) error`.
   - `(*Store).Owner(name string) *Owned`: once per owner name, **a second call panics**.
     `(*Owned).In(tx *Tx) *Bucket` (the owner's own bucket only; `Tx` exposes no bucket by name).
   - `Family{Name string; Kind FamilyKind; Shape *contract.Shape}`, `FamilyKind` `Record`/`Index`.
   - On the bucket handle: `PutRecord(family string, key []any, rec any) error` (stamps
     `generation`, `revision`, `created_at`, `updated_at`, `last_change`),
     `PutIndex(family string, key []any, target any) error` (target nil, a string, or an unsigned
     integer written as a JSON integer), `Get`, `Put`, `Delete`,
     `Scan(family string, prefix []any, fn func(key []any, raw []byte) error) error` (0..n-1
     parts; empty prefix scans the whole family), `ScanTo(family string, upper []any, fn ...) error`.
   - Retry registry on `Tx`: `Reservation(scope []any, key string) (*Reservation, bool, error)`,
     `Reserve(scope []any, key string, r Reservation) error`, with
     `Reservation{Operation, IntentSHA256, Owner string; Result ReservedResult}` and
     `ReservedResult{Status, Code string; HTTPStatus int; Data json.RawMessage}` (the frozen
     receipt shape, `schemas/store/storage-retry_keys.schema.json`).
   - `(*Tx).Now() time.Time`, `(*Tx).SetNow`, `(*Tx).Change(rule, ...)` (the `last_change` for
     the next writes), `(*Tx).OnCommitting(fn func(*Tx) error)` (once, last, before commit).
   - Engine seam: `Engine` and `EngineTx` interfaces; `Bolt` is WP03's implementation.
   Shape exact argument lists where the plan is silent, but every capability above must exist
   under the name given.
2. `stub_wp03.go` holds every body (`contract.ErrNotBuilt`, or a panic without an error result)
   and **references `go.etcd.io/bbolt`** (e.g. `var _ = bbolt.Open`) so the binary links it.
3. `internal/platform/api.go`: `WriteAtomic(path string, data []byte, perm os.FileMode) error`,
   `CreateOwnerOnly(path string) (*os.File, error)`, `CheckOwnerOnly(path string) error`,
   `Lock(path string) (Unlock func() error, err error)` (exclusive, blocking), `type Clock
   interface{ Now() time.Time }` and `SystemClock`. Bodies in `stub_wp02.go`; reference
   `golang.org/x/sys` (`x/sys/unix` in `stub_wp02_unix.go`, `x/sys/windows` in
   `stub_wp02_windows.go`) so every OS links it.
4. `go.mod`: move `golang.org/x/sys` to the direct `require` block at its current version
   (`go mod tidy` only if it changes nothing else; check the diff). `go.sum` unchanged unless
   tidy requires an existing hash.

**Validation**: `go build ./...` on Linux; `GOOS=windows GOARCH=amd64` and `GOOS=darwin`
`go vet ./internal/platform/ ./internal/storage/` compile. Storage imports only `contract`,
`platform`, `keylayout` (and bbolt); keylayout is unchanged.

### Subtask T005: server components' frozen api.go, stubs and helpers

**Purpose**: identity, governance, membership, messaging, roster, manager, status APIs (plan table
"Cross-component interfaces" with decision D3 applied; all methods take `*storage.Tx` first and
return `error` last; types from `core`).

**Steps**:
1. Each `api.go`: `type Service struct` (unexported fields), `New(owned *storage.Owned, clock
   platform.Clock, <consumer interfaces>...) *Service` (a `Deps` struct is fine), `Ops() []op.Op`
   and `Families() []storage.Family`, which concatenate unexported per-WP functions declared in
   the stubs (e.g. `s.joinOps()` in `stub_wp05.go`), returning nil until built.
2. Consumer-declared interfaces (declare each in the consumer's `api.go`):

| Consumer | Interface | Methods | Satisfied by |
|---|---|---|---|
| membership | `Credentials` | `HashTaken(tx, hash) (bool, error)`; `CreateSession(tx, hash, agent, sessionID) (credID, error)`; `ReplaceSession(tx, oldCredID, hash) (credID, error)`; `RevokeSession(tx, credID)` | identity |
| membership | `Policies` | `Current(tx, project) (core.PolicyView, bool, error)`; `Role(tx, project, role) (core.RoleEntry, bool, error)`; `Roles(tx) ([]core.ProjectRole, error)`; `Approval(tx, intentID) (core.ApprovalView, bool, error)`; `ConsumeApproval(tx, id)`; `Project(tx, project) (exists bool, err error)` | governance |
| membership | `Holds` | `HeldClaims(tx, sessionID) ([]core.HeldClaim, error)`; `StallHeldBy(tx, sessionID, at) ([]contract.Effect, error)` | messaging |
| membership | `LeadHook` | `LeadArrived(tx, project, sessionID, at)` | manager |
| membership | `Notifications` | `LastNotified(tx, sessionID) (*time.Time, error)` | status |
| identity | `Agents` | `CreateAgent(tx, core.AgentSpec) (agentID, error)`; `RetireAgentSessions(tx, agentID, at) ([]contract.Effect, error)` | membership |
| governance | `Intents` | `Intent(tx, project, intentID) (core.IntentView, bool, error)`; `ApproveIntent(tx, project, intentID, approvalID) (core.IntentView, error)` | membership |
| messaging | `Members` | `Session(tx, id) (core.SessionView, bool, error)`; `LiveInRole(tx, project, role) ([]string, error)`; `Activity(tx, sessionID, presence *string, at) (core.SessionView, error)` | membership |
| messaging | `Policy` | `Role(tx, project, role) (core.RoleEntry, bool, error)`; `Expiry(tx, project) (core.Expiry, bool, error)` | governance |
| messaging | `Eligibility` | `Check(tx, project, sessionID, opts) ([]string, error)` | roster |
| messaging | `StallHook` | `Stalled(tx, ref core.DeliveryRef, rule string, at time.Time) error` | manager |
| roster | `Sessions` | `Candidates(tx, project, role) ([]core.SessionView, error)`; `IdleSince(tx, sessionID) (*time.Time, error)`; `Available(tx, project) ([]core.AgentWaiting, error)`; `Agent(tx, agentID) (core.AgentView, error)` | membership |
| roster | `Roles` | `Role(tx, project, role) (core.RoleEntry, bool, error)` | governance |
| roster | `Load` | `OpenObligations(tx, sessionID) (int, error)` | messaging |
| roster | `Readiness` | `Readiness(tx, sessionID, now) (core.ReadinessView, error)` | status |
| manager | `Publisher` | `PublishAlert(tx, project, to string, core.AlertEvent, at) (messageID, error)`; `DeliveryState(tx, deliveryID) (core.DeliveryState, error)` | messaging |
| manager | `Leads` | `LiveLeadAt(tx, project, at) (sessionID string, ok bool, error)` | membership |
| manager | `RuleSource` (x2) | `Due(tx, upTo) ([]core.Due, error)`; `Apply(tx, core.Due)` | membership, messaging |
| manager | `Broadcaster` | `Broadcast()` | messaging (`Notifier`) |

   Doc comments to freeze (D3): `ApproveIntent` also sets `presented_digest` (vector
   `join-approval-kept-on-slot-failure`); `Intent` is the read without a move for `unchanged`.
   `Stalled`'s `rule` is `core.RuleDeliveryStalled` or `core.RuleNotBegun`; manager records one
   episode per (delivery, rule, episode); messaging fills `DeliveryState` (stalled gives
   `claim_epoch`, pending `claim_epoch + 1`). `Policies.Project` serves `session.status`
   (`ses-status-unknown` gives `not_found`, `ses-status-other` `not_member`). Messaging checks
   `Policy.Role` first (unknown role: `recipient_unknown` at `/to/<i>`), then `Members.LiveInRole`
   (empty for a known role: `role_vacant`); `LiveInRole` refuses nothing. `Policy.Expiry` gives
   WP08 the `not_begun` deadline. One governance method satisfies all three `Role` methods.
   Also declare: `governance.Source` (`Compile(export json.RawMessage) (Compiled, error)`) with
   `SpecKittyExport`; `manager.Scheduler` (`Ticks(ctx) <-chan time.Time`) with `Ticker` (250 ms);
   `manager.PublishPending(tx, at)`; `messaging.Notifier` (generation-counted subscribe, and
   `Broadcast`, only ever called after commit); `membership.RestartFloor(tx, R)`; and WP07's
   `func (s *Service) publish(tx *storage.Tx, m core.NewMessage) (core.Published, error)`.
3. Stub files and their owners (method sets from the plan's WP rows and decisions D2/D3):

| Package | Stub | Holds |
|---|---|---|
| identity | `stub_wp04.go` | Issuer `Lookup`, `Credentials` methods, ops `identity.issue`, `identity.register`, `identity.revoke`, families |
| governance | `stub_wp04.go` | `Policies`/`Roles`/`Policy` methods (incl. `Project`, `Expiry`), `Compile`, ops `governance.plan`, `governance.publish`, `project.configure` |
| membership | `stub_wp05.go` | join flow: `CreateAgent`, `Intent`, `ApproveIntent`, `ConversationOfIntent`, ops `session.join`, `governance.acknowledge`, the `intent_deadline` apply hook |
| membership | `stub_wp06.go` | `Authorize`, `Renew`, `Grants`, `State`, `Activity`, `Session`, `LiveInRole`, `Candidates`, `IdleSince`, `Available`, `Agent`, `RetireAgentSessions`, `LiveLeadAt`, `Due`, `Apply`, `RestartFloor`, ops `session.refresh`, `session.leave`, `session.status`, `session.remove`; the shared session helpers (below) and `Families()` for every membership family |
| messaging | `stub_wp07.go` | `publish`, `PublishAlert`, `Notifier`, ops message send/reply/read/ack/plan/delivery/reconcile; the shared delivery helpers (below) and `Families()` for every messaging family, obligations included |
| messaging | `stub_wp08.go` | `HeldClaims`, `StallHeldBy`, `DeliveryState`, `OpenObligations`, `Due`, `Apply` (`not_begun`), work ops |
| roster | `stub_wp08.go` | `Check`, op `project.roster` |
| manager | `stub_wp09.go` | `LeadArrived`, `Stalled`, `PublishPending`, Sweeper, `Ticker`, startup catch-up |
| status | `stub_wp09.go` | `LastNotified`, `Readiness`, op `observation.report` |

   Use the operation names exactly as surfaces.md "Transport" lists them. `manager` holds two
   `RuleSource` values (membership's and messaging's); messaging's `Due`/`Apply` are WP08's.
   **Two WPs in one package** (D2). **WP06 owns and implements the shared membership session
   code**: the session record type, the complete `core.SessionView` builder, the
   `membership/sessions` and `session_by_conversation` writers, the `session_lease` deadline-entry
   writer, and every membership family in `Families()`; WP05 depends on WP06 and calls them for
   mint and rejoin. **WP07 owns the shared messaging delivery code**: message, delivery, inbox and
   cursor records and writers, and `Families()` for every messaging family (obligations included);
   WP08 calls it. Freeze in `api.go` all record types of both packages (WP08's obligation and
   deadline records too) and these helpers' signatures as package-internal funcs, with bodies in
   `stub_wp06.go` and `stub_wp07.go`. Neither WP edits the other's files.
   **I-15** checks D3 items 1-9 are frozen (this table, the T002 types, `Refusal.Scope`, the T007
   `Broadcaster` wiring, the T008 edges) and every other "Open point" in the later prompts is
   resolved in `api.go` or recorded as deferred.
4. `helpers_test.go` in each package the frontmatter lists (package-internal, reused by later
   WPs' tests): a temp-store helper (`t.TempDir()`, `storage.Create`; it fails with `ErrNotBuilt` until
   WP03, which is expected) and in-memory fakes of each neighbour interface the package consumes.

**Validation**: `go build ./...`, `go vet ./...`; compile-time assertions are in `wire.go` (T007).

### Subtask T006: client-side frozen api.go and stubs, cmd/agent-bus skeleton

**Purpose**: the cli, install, launcher and wake APIs (plan "Seams", "Attach", "CLI attempt store").

**Steps**:
1. `internal/cli/api.go`: `Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int`,
   `type Client` (bearer selection, attempts, transport; used by wake) and `type Local` (client
   config, bearer store, install writes), with constructors and the methods wake calls (a request
   call returning the parsed envelope; local state reads). Bodies: grammar, help, config, bearer
   store, transport, rendering in `stub_wp11.go`; attempts, secrets, join, recovery, remove and
   the policy cache in `stub_wp12.go`.
2. `internal/install/api.go`: `install.configure` and `controller.configure` entry points for
   `cli` dispatch (`stub_wp13.go`). `internal/wake/api.go`: `Main` with cli's signature
   (`stub_wp14.go`).
3. `internal/launcher/api.go` (bodies in `stub_wp13.go`): `Provider` (`Name() string`,
   `VersionFloor() string`, `CheckVersion(program string) error`, `ChannelMethod() string`),
   `ClaudeCode` (floor `1.0.0`, method `notifications/claude/channel`), `ProviderFor(name string)
   (Provider, error)` (`unsupported` for other names), `Backend` (`Start`, `Probe`, `Stop`) and
   `Terminal` (every method `unsupported`).
4. `cmd/agent-bus/main.go`: only the dispatch (`attach` to `wake.Main`, everything else to
   `cli.Main`, `os.Exit` with the code); `dispatch.go` and `dispatch_test.go` are WP11's.
5. `cmd/agent-bus/main_test.go`: replace the old `version` test with one that the skeleton routes
   `attach` to wake and other arguments to cli (injectable function variables, or the stub exit code).

**Validation**: `go build ./cmd/agent-bus`; `go test ./cmd/agent-bus/`. **Edge cases**: edges as
in T008 (`cli -> core, contract, platform, launcher`; `wake -> cli, launcher, contract`; `install
-> storage, identity, cli, launcher, platform, contract`; `launcher -> contract`; `cmd/agent-bus ->
api, cli, install, wake`). `cli -> api` is **not** allowed: route `controller run` from
`cmd/agent-bus` to `api.Run`.

### Subtask T007: internal/api/api.go and wire.go

**Purpose**: the pipeline-facing interfaces and the compiled two-way wiring (plan table rows for
`api`, "Owner-bound store handles").

**Steps**:
1. `internal/api/api.go`:
   - `Authenticator`: `Lookup(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error)`.
     Doc comment from the plan: on the registration route only registration keys are looked up;
     any other bearer, valid or not, is opaque `unauthenticated` with `WWW-Authenticate: Bearer`;
     a registration key authenticates while active and unexpired regardless of remaining uses; a
     departed session's current bearer still resolves to the session kind.
   - `SessionGate`: `Authorize(tx, sessionID, now) (core.SessionView, error)`;
     `Renew(tx, sessionID, now) (core.SessionView, error)`; `Grants(tx, sessionID) ([]string, error)`;
     `ConversationOfIntent(tx, intentID) (agent, conv string, ok bool, err error)`;
     `State(tx, sessionID) (state string, ok bool, err error)`.
   - `Run(ctx context.Context, cfg Config) error` (root, clock, listen address; `stub_wp10.go`):
     opens the store, runs catch-up and the restart floor, then listens. The pipeline (WP10)
     calls `Notifier.Broadcast()` after every committed request, committing refusals included.
2. `internal/api/wire.go`: construct every component with real neighbours; call
   `Store.Owner(name)` **once per component**; connect membership <-> messaging <-> manager both
   ways (two-phase construction or setters, so the cycle exists only at run time); pass
   messaging's `Notifier` to the Sweeper's constructor as its `manager.Broadcaster` (the Sweeper
   calls `Broadcast()` after each deadline-instant transaction commits, never inside it; startup
   catch-up runs before listening and needs none); assert satisfaction at compile time (`var _
   membership.Holds = (*messaging.Service)(nil)` for every T005 row, `Broadcaster` included, and
   `Authenticator`/`SessionGate`); collect `Ops()` and `Families()` of all seven server components.

**Validation**: `go build ./...` proves the assertions; `TestImportGraph` (T008) proves no cycle.

### Subtask T008: internal/buildgate gates

**Purpose**: NFR-001, NFR-002, NFR-007 as tests that run in `go test ./...` on every OS.

**Steps**:
1. `TestSizeGate`: count raw lines of non-test `.go` files per component directory (sub-packages
   included), fail when a component exceeds its high estimate, `t.Log` the table. Gates (plan "Size gate per component"): contract (`internal/contract`,
   `internal/core`) 1,100; platform 1,140; storage (incl. `keylayout`) 1,160; identity 1,700;
   governance 1,600; membership 3,200; messaging 3,200; roster 500; manager 700; status 1,600;
   api (incl. `api/op`) 1,500; cli (incl. `cmd/agent-bus`) 3,200; install 5,200; launcher 2,300;
   wake 1,900; total 30,000. Excluded and reported apart: `storage/stoppedstore`,
   `contract/shapetest`, `buildgate`, `e2e`. Non-component packages (`contracttest`,
   `schemacheck`, `hygiene`, `cmd/contract-test`, `cmd/hygiene`) are ignored.
2. `TestLinkedModules`: `go build -o <t.TempDir()>/agent-bus[.exe] ./cmd/agent-bus`, then
   `go version -m` on it; the `dep` lines must be exactly `go.etcd.io/bbolt` and
   `golang.org/x/sys` (equality, from WP01 on). Find the module root by walking up to `go.mod`.
3. `TestImportGraph`: `go list -deps -json ./cmd/agent-bus` must not contain
   `internal/storage/stoppedstore`, `internal/contracttest`, `internal/schemacheck`,
   `internal/hygiene`, `internal/contract/shapetest`, `internal/buildgate`, `internal/e2e` or any
   `jsonschema` module. Then each production package's imports of other internal packages must be
   in the allowed table: plan "Inter-component interfaces" verbatim plus the three edges of D3
   item 9: `core -> contract`; `storage -> contract, platform, keylayout`; every server component
   -> `core`, `storage`, `contract`, `platform`, `api/op`; `api/op -> core, storage, contract`;
   `api -> api/op` and every server component (plus `core`, `storage`, `contract`, `platform`);
   `cli -> core, contract, platform, launcher`; `install -> storage, identity, cli, launcher,
   platform, contract`; `launcher -> contract`; `wake -> cli, launcher, contract`;
   `cmd/agent-bus -> api, cli, install, wake`.
4. Seeded-violation tests: each checker's pure function reports a violation on synthetic input
   (an over-budget count, a third `dep` line, a forbidden import, an edge outside the table).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.

**Edge cases**: the table is frozen here; never widen it silently. Any further edge goes in your
hand-in as an amendment for the orchestrator.

### Subtask T009: vectorgate and the registration gate test

**Purpose**: the acceptance gate that separates product failures from harness gaps (plan "Vector
acceptance", D-19) and the frozen security gate test (plan "Registration gate test").

**Steps**:
1. `internal/buildgate/vectorgate/` (package `main`, test tooling): flags `--bin PATH`,
   `--select http-only|all-ci`, `--require-zero-gaps`, the package directory last.
   - Load with `internal/contracttest/load.Load(dir)` (read-only import), select CI vectors (`ci`
     not false); `http-only` keeps vectors whose own steps have no `cli` step (fixtures may).
   - Run `go run ./cmd/contract-test run --cli <bin> --json --only <id,id,...> <pkg dir>` (package
     dir last). Parse the full JSON report (`run.Report`: `results[]` with `id`, `file`, `outcome`,
     `reason`) **before** the exit status (1 while any vector is pending); every id exactly once.
   - Classify: `passed`; **harness gap** = `pending` whose (id, reason) pair equals
     `run.Preflight(fixture chain, vector, run.Managed, runtime.GOOS)` for that vector;
     **product failure** = `failed`, or `pending` with any other reason.
   - Print the three lists with counts; exit 1 on any product failure, and with
     `--require-zero-gaps` also on any gap. Harness gaps never count as passes.
   - `vectorgate_test.go`: synthetic reports, incl. `pending: store` where the preflight reason is
     empty (a product failure) and a missing id.
2. `internal/api/gate_registration_test.go`, first line `//go:build wpgate`, test
   `TestRegistrationOpaque401`: through the real pipeline with real identity (`wire.go` on a temp
   store), `POST /v1/identity/register` with a valid body and (a) a valid operator bearer, (b) a
   valid base bearer, (c) a valid session bearer, (d) an unknown secret, (e) a revoked
   registration key each answers 401 with `WWW-Authenticate: Bearer` and a body byte-equal to the
   catalogue `unauthenticated` envelope for `identity.register` (`data` null, `next_step.command`
   null), identical across (a) to (e), nothing written (generation unchanged). It only compiles
   against the stubs now; WP10 runs it and WP15 drops the tag.

**Validation**: `go vet ./internal/buildgate/...`; `go vet -tags wpgate ./internal/api/`; `go test ./internal/buildgate/...`.

### Subtask T010: contract changes CR-1, CR-2, CR-5 and the freeze.md section

**Purpose**: apply the lead-approved contract changes so the package validates before any
implementation (C-002, SC-001, FR-019, FR-017).

**Steps**:
1. **CR-1** (`surfaces.md` "Join flow", `session.join` step 3): the `state_conflict` for a
   conversation that already has a live session carries `next_step.command`
   `agent-bus session leave --conversation <C>` (the request's conversation reference). In
   `vectors/join.json` change `next_step.command` from `null` in exactly three steps (0-based):
   `join-one-live-session` step 2 and `join-live-conflict` step 2 (`agent-bus session leave
   --conversation example-conv-worker`), `join-conversation-per-agent` step 4 (`... --conversation
   example-conv-shared`). `next_step.text` stays the catalogue text.
2. **CR-2** (`surfaces.md` "Retry keys", "What a refusal writes"): after the sentence about lease
   expiry and retirement transitions, add "Those transitions include the stall alerts that their
   claim stalls raise under Stall alerts."
3. **CR-5** (`vectors/identity.json`, new vector after `id-wrong-secret`): id
   `id-register-other-bearer`, cites as `id-wrong-secret` plus `CS-HTTP`, steps:
   (1) `identity.register` with `auth: {"bearer": "operator.bearer"}`, (2) the same with the
   worker's base bearer (`worker.base_bearer`, registered by the `project` setup), each with a
   valid body and its own `idempotency_key`, each expecting status 401, the exact
   `unauthenticated` body of `id-wrong-secret` and header `WWW-Authenticate: Bearer`; (3) a
   `store` check that the setup registration key's `uses` is unchanged (bucket `identity`, family
   `registration_keys`, `where` on the key id bound as `reg.id`; follow an existing `store` step
   such as those in `vectors/cli-attach.json`, and add the `harness: server_stop` step a store
   inspection needs before it). Not `ci: false`. Index row in `contract-tests.md` under
   "Registration keys and bare-agent registration":
   `| `id-register-other-bearer` | A valid operator or base bearer on identity.register is the same opaque 401 unauthenticated as a wrong secret | `unauthenticated` | CS-RV7, CS-HTTP |`.
4. **freeze.md**: add a new section `## Phase-4 contract changes (slice-1-walking-skeleton)` (a
   table like "Applied change requests": change request, target, result, reason) holding CR-1,
   CR-2 and CR-5 as contract edits, CR-3 (per-conversation policy cache with logged fallback,
   option (a); follow-up kentonium3/agent-bus#10) and CR-4 (`idle_since` in memory, reset at
   restart) as notes, plus two sentences: the slice-1 vector count goes from 213 to 214 (210 CI);
   mission B's C15 frozen-id list is reconciled by whichever mission merges second. No other row.
5. Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts` until it exits 0.

**Files and validation**: only the five owned docs/design files (`slice-1-contracts/README.md:49`
still says "213 vectors": not owned, report it). `validate` exits 0; `git diff --stat`
(read-only) shows only those five under docs/design.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate

# WP01's own (plan WP01 row, plus CR-5)
go build ./...
go test ./internal/contract/... ./internal/buildgate/...
go vet -tags wpgate ./internal/api/
go run ./cmd/contract-test validate docs/design/slice-1-contracts
GOOS=windows GOARCH=amd64 go vet ./internal/...
GOOS=darwin GOARCH=arm64 go vet ./internal/...
```

Then the two reviews (below).

## Size budget

Plan WP01 row: contract 350 + core 120 lines against the contract gate of 1,100 (the tightest
component, 86% at slice end). Stubs and `api.go` count under each component; keep them to
signatures. Paste the `go test -v -run TestSizeGate ./internal/buildgate` table in your hand-in.
A WP whose package passes 90% of its gate stops and reports before adding more (plan "Size gate").

## Definition of Done

- T001: catalogue copy byte-identical, constants equal its code set; envelope test reproduces
  the `id-wrong-secret` body byte for byte; `Refusal.Scope` renders. T002: every listed `core`
  type; `SessionView`, `IntentView`, `AgentView` equal the schema's; rule constants and order;
  imports only stdlib and `contract`. T003: `api/op` matches the plan exactly.
- T004: storage and platform `api.go` + stubs compile on Linux, macOS and Windows; both modules
  referenced; `x/sys` direct in `go.mod`; no module added, removed or upgraded.
- T005: seven server packages have `api.go` (D3 included), the table's stubs, `helpers_test.go`.
  T006: cli, install, launcher, wake `api.go` + stubs; `cmd/agent-bus` skeleton and test.
- T007: `Authenticator`, `SessionGate`, `Run`; `wire.go` compiles the two-way wiring, the
  Sweeper's `Broadcaster`, the compile-time assertions and one `Owner` call per component.
- T008: the three gates pass (D3 edges in the table), seeded violations fail. T009: `vectorgate`
  tests pass; the registration gate test vets with `wpgate`. T010: CR-1, CR-2, CR-5 applied,
  freeze.md section added, `validate` exits 0.
- All acceptance commands pass. The orchestrator records subtasks with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

- **Interface frozen wrong**: copy signatures from the plan table and D3; list in the hand-in
  every choice where the plan leaves argument lists open.
- **Hidden import cycle** (membership <-> messaging <-> manager): consumer-declared interfaces,
  `core` types only, wiring in `api`; `TestImportGraph` plus `go build`.
- **x/sys not linked**: `cmd/agent-bus -> cli -> platform` must reach the stub; check Windows too.
- **CR-5 vector rejected by `validate`**: copy `id-wrong-secret`'s shape; validate after each
  edit. Its `store` step is a harness gap under vectorgate until stopped-store access lands.
- **Behaviour creeping into stubs**: every stub body is one `return ...ErrNotBuilt`.

## Reviewer Guidance

WP01 gets **two separate reviews**; no WP from WP02 on is claimed until **both** pass (D5):

1. **Per-WP review** by Claude (Sonnet), at most 2 rounds (lean rule C-005: a finding blocks only
   if likely in normal use, or if it could lose or corrupt data, leak a secret or break security).
2. **Interface-gate review** by Codex (gpt-6.2-astra), checking items I-1 to I-15 one by one:

| Item | WP01 must show |
|---|---|
| I-1 | `storage.Create(root, meta, families, first func(*Store, *Tx) error)`; `PutRecord` and `PutIndex(key, target any)` with nil, string and unsigned-integer targets |
| I-2 | `Scan` with 0..n-1 prefix parts and `ScanTo(upper)` |
| I-3 | every cross-package signature uses `core` types; `TestImportGraph` table includes `component -> api/op`, `api/op -> core, storage, contract`, and exactly the added edges `install -> contract`, `launcher -> contract`, `wake -> contract` (no other); `wire.go` compiles membership <-> messaging <-> manager; `Store.Owner` once per owner |
| I-4 | `Policies.Roles` with limits (no `open`); `Members.Session/LiveInRole/Activity`; `Holds.HeldClaims`; roster `Sessions.Agent` and `Roles.Role` |
| I-5 | `Authenticator.Lookup(tx, route, bearer)`; `SessionGate.State`; `Principal.SessionState` |
| I-6 | `op.Op.Policy(body, principal) Policy{Header, Key, Renew}`, `Scope`, `Owner`, `Warnings`, `Replay` |
| I-7 | `RenewByHandler`; `Members.Activity` returns the complete session; `Call.Renewed` |
| I-8 | `core.SessionView` has every member of `common.schema.json` `session_view` (incl. `seat`, `last_notified_at`); `Notifications.LastNotified` |
| I-9 | `Leads.LiveLeadAt`; `Publisher.DeliveryState` with the episode number; `manager.PublishPending(tx, at)`; `Tx.OnCommitting` |
| I-10 | one `stub_wpNN.go` per later WP with exactly that WP's methods; `helpers_test.go`; WP07's internal `publish` signature frozen; `go.mod` with both modules direct; `TestLinkedModules` equality passes |
| I-11 | `vectorgate`: package dir passed last, full JSON parsed before the exit status, exact id/reason pairs from `run.Preflight`, `--require-zero-gaps` |
| I-12 | the registration gate test exists and compiles (`go vet -tags wpgate`) |
| I-13 | CR-1 on the three vectors and CR-2 applied, `validate` exits 0; freeze.md section holds CR-1 to CR-5 and touches no other row |
| I-14 | vector `id-register-other-bearer` exists in `vectors/identity.json`, its `contract-tests.md` row exists, `validate` exits 0 |
| I-15 | D3 items 1-9 frozen: `Intents.Intent`/`ApproveIntent` with `core.IntentView`; `StallHook.Stalled(tx, ref, rule, at)` and `DeliveryState` with `Consumption`, `Episode`, `Project`, `Request`; messaging `Policy` (`Role`, `Expiry`); `recipient_unknown`/`role_vacant` order documented; `AgentView.registered_at`; manager `Broadcaster` wired in `wire.go`; `Policies.Project`; `Refusal.Scope`; the three import edges. Shared session code in `stub_wp06.go`, shared delivery code in `stub_wp07.go`. Every other "Open point" in the later WP prompts resolved in `api.go` or recorded as deferred |
Also check: no stub contains behaviour; `Refusal.Commit` is set nowhere in WP01 code; no
docs/design file outside the five owned ones changed; no module added, removed or upgraded; no
environment dump or personal detail; the implementer's listed signature choices fit the plan.
