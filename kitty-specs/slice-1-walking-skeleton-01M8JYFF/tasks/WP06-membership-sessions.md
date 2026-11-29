---
work_package_id: WP06
title: Membership sessions, expiry rules and restart floor
dependencies:
- WP03
requirement_refs:
- FR-005
- FR-008
- FR-017
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 3758990f276af418792e1bdfd8bfe85c6912beee
created_at: '2026-11-29T09:32:30.590877+00:00'
subtasks:
- T034
- T035
- T036
- T037
- T038
- T039
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/sessions.go
- internal/membership/sessions_test.go
- internal/membership/expiry.go
- internal/membership/expiry_test.go
- internal/membership/floor.go
- internal/membership/floor_test.go
- internal/membership/remove.go
- internal/membership/remove_test.go
- internal/membership/rules.go
- internal/membership/rules_test.go
- internal/membership/presence.go
- internal/membership/presence_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/sessions.go
- internal/membership/sessions_test.go
- internal/membership/expiry.go
- internal/membership/expiry_test.go
- internal/membership/floor.go
- internal/membership/floor_test.go
- internal/membership/remove.go
- internal/membership/remove_test.go
- internal/membership/rules.go
- internal/membership/rules_test.go
- internal/membership/presence.go
- internal/membership/presence_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP06 - Membership sessions, expiry rules and restart floor

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the session half of `internal/membership`: the `SessionGate` the request pipeline calls
(`Authorize`, `Renew`, `Grants`, `State`), the operations `session.refresh`, `session.leave`,
`session.status` and `session.remove`, the `session_lease` and `retirement` transitions shared by
the sweep and request-time authorization (N1), membership's `RuleSource`, the restart floor, and
the read and presence methods other components consume (`Members`, roster `Sessions`, `Leads`,
`Agents.RetireAgentSessions`), and the **shared membership session code** WP05 calls (session
record writes, the complete `core.SessionView` builder, the `sessions` and
`session_by_conversation` writers, the `session_lease` deadline-entry writer, and `Families()`
registration of every membership family). Delete `internal/membership/stub_wp06.go` and replace
it with working code.

## Context

- **Why.** FR-005 (rules applied within 1 s of their deadlines, at authorization as well as by
  sweep, and the restart floor max(lease deadline, R + one lease) in the startup transaction),
  FR-008 (session operations as surfaces.md states, removal bound to its preview) and FR-017 (the
  N1 decision: a request-time expiry raises its stall effects in the refused request's
  transaction). Plan IC-03 "Server components".
- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat every `api.go`, `internal/core`, `internal/api/op` and every `helpers_test.go` as
  frozen. WP02 (decoder, shapes, `contract.Canonical`, `shapetest`, `platform`) and WP03
  (`storage`) are merged into your base.
- **WP05 (join flow, same package) depends on you and runs after you merge.** It mints sessions
  and rejoins with continuity **by calling your shared session helpers** (below), and owns the
  `intent_deadline` apply hook, which stays in `stub_wp05.go` (returning `contract.ErrNotBuilt`)
  in your lane. Your tests must not call any `stub_wp05.go` method. Create the sessions your tests
  need through your own helpers.
- **Who depends on you.** WP05 calls your shared session helpers; WP10 (`api`) calls `SessionGate`; WP08 (messaging work) calls
  `Members.Activity`, `Members.Session`, `Members.LiveInRole`; WP08's roster calls `Sessions`;
  WP09 (`manager`) calls `Leads.LiveLeadAt`, your `RuleSource` and `RestartFloor`; WP04
  (`identity.revoke` by agent) calls `RetireAgentSessions`. They all build against fakes of you
  until WP13 wires the real thing, so match the interface contracts below exactly.

### Stub convention (plan "Stub convention")

WP01 wrote `internal/membership/api.go` (frozen) and `stub_wp06.go`, which holds exactly the
methods this WP implements, each returning `contract.ErrNotBuilt`: `Authorize`, `Renew`, `Grants`,
`State`, `Activity`, `Session`, `LiveInRole`, `Candidates`, `IdleSince`, `Available`, `Agent`,
`RetireAgentSessions`, `LiveLeadAt`, `Due`, `Apply`, `RestartFloor`, and the unexported
`s.sessionOps()` that returns the descriptors of `session.refresh`, `session.leave`,
`session.status`, `session.remove` (nil until built), **and the bodies of the shared session
helpers** whose package-internal signatures WP01 froze in `api.go` (session record load/write,
the `core.SessionView` builder, the `sessions` and `session_by_conversation` writers, the
`session_lease` deadline-entry writer, and the families function behind `Families()`; the record
types of every membership family are in `api.go`). **Those are your exact scope**; implement each
with exactly the frozen signature. Deleting `stub_wp06.go` is a sanctioned out-of-plan edit (it is
WP01's file; spec-kitty may print an ACTIVE_WP_SCOPE_VIOLATION warning; record it in the
hand-off). Add your own files so every intermediate state compiles. A change to the
frozen `api.go` (or to any WP05 file, or any other WP's file) is an interface amendment: STOP and
report to the orchestrator, who approves and records it in this WP. Never edit it unilaterally.

### Interfaces you implement (plan "Inter-component interfaces", copied)

All methods take `*storage.Tx` first and return `error` last; types come from `internal/core`.
Where this table and WP01's `api.go` differ in a detail, `api.go` wins.

| Consumer | Interface | Methods |
|---|---|---|
| `api` | `SessionGate` | `Authorize(tx, sessionID, now) (core.SessionView, error)` (3c, applies due expiry, committing refusal); `Renew(tx, sessionID, now) (core.SessionView, error)`; `Grants(tx, sessionID) ([]string, error)`; `State(tx, sessionID) (state string, ok bool, error)` (read-only, same transaction, fills `Principal.SessionState` before 3b). (`ConversationOfIntent` is WP05's.) |
| `messaging` | `Members` | `Session(tx, id) (core.SessionView, bool, error)`; `LiveInRole(tx, project, role) ([]string, error)`; `Activity(tx, sessionID, presence *string, at) (core.SessionView, error)`: "the one membership operation that applies presence (begin -> `working`; the last claim released -> `idle`), lease renewal and the deadline-entry replacement once, in the claim transaction, and returns the complete session projection for the receipt" |
| `roster` | `Sessions` | `Candidates(tx, project, role) ([]core.SessionView, error)`; `IdleSince(tx, sessionID) (*time.Time, error)`; `Available(tx, project) ([]core.AgentWaiting, error)`; `Agent(tx, agentID) (core.AgentView, error)` (fills `registered_at` from the agent record) |
| `membership` (WP05) | package-internal helpers | session record writes, `core.SessionView` builder, `sessions` and `session_by_conversation` writers, `session_lease` deadline-entry writer, `Families()` (signatures frozen in `api.go`) |
| `manager` | `Leads` | `LiveLeadAt(tx, project, at) (sessionID string, ok bool, error)`: live means state `idle`/`working` **and** `lease_deadline > at` |
| `manager` | `RuleSource` | `Due(tx, upTo) ([]core.Due, error)`; `Apply(tx, core.Due)` (membership: `session_lease`, `retirement`, `intent_deadline`) |
| `identity` | `Agents` | `RetireAgentSessions(tx, agentID, at) ([]contract.Effect, error)` (`CreateAgent` is WP05's) |
| (startup) | `membership.RestartFloor(tx, R)` | called by `api.Run` / manager's startup catch-up, after catch-up, in the same transaction |

### Interfaces you consume (declared in `membership/api.go`; fakes in the frozen `helpers_test.go`)

| Interface | Methods | Satisfied by |
|---|---|---|
| `Policies` | `Current(tx, project) (core.PolicyView, bool, error)` (its `Expiry` gives the lease and retirement); `Role(tx, project, role) (core.RoleEntry, bool, error)` (grants); `Project(tx, project) (exists bool, err error)` (for `session.status`) | governance |
| `Holds` | `HeldClaims(tx, sessionID) ([]core.HeldClaim, error)` (read-only, request-sequence order, for the removal preview); `StallHeldBy(tx, sessionID, at) ([]contract.Effect, error)` | messaging |
| `Notifications` | `LastNotified(tx, sessionID) (*time.Time, error)` (the accepted `wake_notification` observation's `received_at`) | status |
| `Credentials` | not needed by WP06 (see D-23 below) | identity |

Production defaults when a project has no published policy (surfaces.md "Expiry, rules and
timing"): session lease 90 s, retirement 7 days.

### Key plan decisions you must follow (quoted, with their sections)

- **One transition function per rule** (plan "Expiry, rule sweeps and the restart floor"):
  "`membership.expireLease(tx, s, at)` sets `gone`, `retire_deadline = lease_deadline +
  retirement`, swaps the deadline entry, and calls `Holds.StallHeldBy(tx, s.ID, at)`; messaging
  stalls each `leased` delivery (claim kept, `last_change` rule `holder_gone`) and calls
  `StallHook.Stalled`. The sweep and `Authorize` both call it (N1, confirmed by the lead
  2026-11-29)." Alerts are deferred by manager to `Tx.OnCommitting`; you do nothing for them
  beyond calling `StallHeldBy` inside the transaction.
- **Pipeline step 3c** (plan "Request pipeline"): "session routes only: apply a due
  `session_lease` or `retirement` transition (the shared transition function, at the stored
  deadline), then `session_expired` (command `agent-bus session join`, `WWW-Authenticate:
  Bearer`) or `not_member`, both with `Commit`."
- **Commit rule** (plan "The refusal and result types"): only `session_expired`/`not_member`
  from `SessionGate.Authorize` after a due transition, and `choice_required` from acknowledge
  mint guard 5 (WP05), set `Refusal.Commit`. No other WP06 refusal sets it.
- **Renewal rule** (plan, round 1 #7 and round 2): `RenewNever` for `observation.report`, a
  `session.remove` dry run and every operator- or base-bearer call; `RenewIfStillLive` for
  `session.leave` and `session.remove`; `RenewOnSuccess` for the rest; `RenewByHandler` for
  `work.begin`, `work.finish`, `session.refresh`: "the handler calls `Members.Activity`
  (messaging) or membership's own refresh path, which applies presence, lease and deadline entry
  once and returns the complete session for the receipt, sets `Call.Renewed`, and the pipeline
  does not renew again". "Reads by a session bearer renew at authorization, in the read's
  transaction" (WP10 calls your `Renew` for that).
- **Startup** (plan "Expiry"): one `Update` at R: catch-up of every due rule except
  `session_lease` at its missed deadline (manager drives it through your `Due`/`Apply`), then
  `membership.RestartFloor(tx, R)`: "every `idle` or `working` session gets `lease_deadline =
  max(lease_deadline, R + lease)` and its entry replaced, with `last_change` rule
  `session_lease_floor` when it moved."
- **D-23** (research.md): "Only a continuity rejoin sets `revoked_at` on the old session
  credential; leave, removal and revocation by agent end access through the session state, so the
  departed session's current bearer resolves to the session kind and answers `forbidden` or
  `not_member`." So `session.leave`, `session.remove` and `RetireAgentSessions` **do not** call
  `Credentials.RevokeSession`; their `access` effect is applied by the state change.
- **`last_notified_at`** is projected from `Notifications.LastNotified`; the session record has
  no such member. **`idle_since`** (CR-4, accepted for slice 1) lives in memory in membership,
  seeded at restart from each idle session's `updated_at`; a read just after restart shows it
  reset to that value.
- **`core.SessionView` is the complete `session_view`** (every member incl. `seat` and
  `last_notified_at`), always built by membership, so every receipt that embeds a session
  carries the full projection (round 2 new blocker 3).

### Stored records you touch (surfaces.md "Stored records"; `schemas/store/`)

| Family | Kind | Key parts | Notes |
|---|---|---|---|
| `membership/sessions` | Record | session id | `agent`, `conversation_ref`, `project`, `role`, `state` (idle/working/gone/left/retired), `presence` (idle/working), `restriction` "none", `lease_deadline`, `retire_deadline` (null or time), `incarnation`, `seat` (null in slice 1); no `last_notified_at`, no `idle_since` |
| `membership/deadlines` | Index | deadline (uint64 Unix ms), rule name, subject id | value exactly `{"schema_version": 1}`; "exactly one `session_lease` entry exists per live session"; the first key part is the subject's deadline at capture (`lease_deadline` for `session_lease`, `retire_deadline` for `retirement`) |
| `membership/session_by_conversation` | Index | agent, conversation ref, project, role | target session id; your writer, which WP05 calls at mint and rejoin |
| `membership/agents`, `membership/join_intents`, `membership/acknowledgements`, `membership/seats` | Record | id | WP05 writes them; you register their families and shapes, and read agents and intents for `Agent` and `Available` |

Records go through `owned.In(tx).PutRecord(family, key, rec)`, which stamps `generation`,
`revision`, `created_at`, `updated_at` (`Tx.Now`) and `last_change` from `Tx.Change`; indexes go
through `PutIndex(family, key, nil)`. Set `last_change` with `(*Tx).Change(...)`: rule writes use
`{"by": "rule", "name": <rule>, "actor": null}`; operation writes inherit the change the pipeline
set for the request. Restore the previous change after a rule write inside a request
transaction, so the request's own later writes keep their command attribution. Times are UTC
RFC 3339 with exactly three fractional digits; **truncate every computed deadline to whole
milliseconds** so the record's time and the key's `unix_ms` part agree.

## Owned files

Exactly these twelve new files (the frontmatter's `owned_files`):

- `internal/membership/sessions.go`, `internal/membership/sessions_test.go`
- `internal/membership/expiry.go`, `internal/membership/expiry_test.go`
- `internal/membership/floor.go`, `internal/membership/floor_test.go`
- `internal/membership/remove.go`, `internal/membership/remove_test.go`
- `internal/membership/rules.go`, `internal/membership/rules_test.go`
- `internal/membership/presence.go`, `internal/membership/presence_test.go`

Sanctioned out-of-plan edit: **delete `internal/membership/stub_wp06.go`** (WP01's file; record it
in the hand-off). A further file in this package is a small out-of-map edit, recorded with a
one-line rationale in the hand-off. No other edit to a WP01 file is allowed.

- The package's `api.go` and `helpers_test.go` are WP01's and frozen. Use the temp-store helper
  and neighbour fakes in `helpers_test.go`; put extra test helpers in your own `_test.go` files.
- WP05's future files (`join.go`, `acknowledge.go`, `intents.go`, `choices.go`, their tests) and
  `stub_wp05.go` are not yours.

**Read but do not edit:** `internal/membership/api.go`, `stub_wp05.go`, `helpers_test.go`,
`internal/core/*`, `internal/api/op/*`, `internal/contract/**`, `internal/storage/**`,
`internal/messaging/api.go` (`Members`), `internal/roster/api.go` (`Sessions`),
`internal/manager/api.go` (`Leads`, `RuleSource`), `internal/identity/api.go` (`Agents`),
`internal/api/api.go` (`SessionGate`), `internal/api/wire.go`, and everything under
`docs/design/`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP06-specific additions:

- WP06 changes nothing under `docs/design/`.
- Imports: `membership` may import only `core`, `storage`, `contract`, `platform` and `api/op`
  among internal packages (`TestImportGraph`). Never import `messaging`, `roster`, `manager`,
  `status`, `identity`, `governance` or `api`; reach them through the consumer interfaces.
  Tests may import `internal/contract/shapetest`.
- Test fixtures use generic ids of the vectors' form (`s-example...`, `a-example...`,
  `example-project`), never real values.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- The orchestrator (not you) runs
  `spec-kitty agent action implement WP06 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`.
  The implementer runs no spec-kitty commands.

## Open points to confirm with the orchestrator before coding

The plan leaves these open. Check WP01's `api.go` doc comments first; if they settle a point,
follow them. If not, report the point and use the stated default only once the orchestrator
agrees.

Settled by the orchestrator (2026-11-29), no longer open: WP06 owns the shared session code and
registers every membership family (signatures and record types frozen in `api.go`; WP05 depends
on you and calls them); `session.status` tells an unknown project from another through
`Policies.Project`.

1. **Envelope `scope.origin`.** `session.status` returns `scope` {origin, project}; membership has
   no origin. Default: set `contract.Scope{Project: ...}` and let `api` fill the origin, if
   WP01's `contract.Scope` or `op` doc comment says so; otherwise report.
2. **Removal of a `left` session.** The state machine allows removal from any non-terminal state;
   `left` is terminal, and surfaces.md names only "an already retired session returns
   `unchanged`". Default: a `left` target also answers `unchanged` with `effects` `[]`.
3. **`session_by_conversation` on departure.** Default: leave and remove keep the index entry
   (the record is kept, and WP05's join decides by the indexed session's state; its mint replaces
   a departed session's target through your writer).
4. **`Op.Grant` for `session.remove`.** The route is "session (grant `remove`) or operator". If
   WP01's `op` doc comment says the pipeline applies `Op.Grant` to session principals only, set
   `Grant: "remove"`; otherwise leave it empty and check the grant first thing in `Handle` (a
   session principal without `remove` is `forbidden`, `data` `{"capability": "remove"}`).

## Subtasks

### Subtask T034: SessionGate: Authorize, Renew, Grants, State

**Purpose**: the pipeline's session checks (step 3c and read renewal) with request-time expiry
committed alongside the refusal (N1).

**Steps**:
1. In `sessions.go`, the shared helpers with the signatures frozen in `api.go` (names here are
   illustrative): session load and write over the frozen record type
   (`store.membership.sessions:1`), the `session_by_conversation` writer (put or replace the
   target for a tuple), and the view builder, which fills every `session_view` member and sets
   `last_notified_at` from `Notifications.LastNotified(tx, id)`. Use the builder for every receipt
   and read in this WP; WP05 uses it for mint and rejoin.
   In `rules.go` (or `sessions.go`), the families function behind `Families()`: **every**
   membership family (`agents`, `join_intents`, `acknowledgements`, `seats`, `sessions`,
   `session_by_conversation`, `deadlines`) with its kind and a Go shape literal matching
   `schemas/store/membership-*.schema.json` member for member. Test each with
   `shapetest.AssertMatches` against `store.membership.<family>:1`.
2. `expiryFor(tx, project) (lease, retirement time.Duration, error)`: from
   `Policies.Current(...).Expiry`; defaults 90 s and 7 days when no policy exists.
3. `State(tx, id)`: the stored `state`; `ok` false for an unknown id; read-only.
4. `Authorize(tx, id, now)`:
   - unknown session: return an error that is not a refusal only if `api.go` says so; otherwise
     treat it as `not_member` without `Commit` (Lookup already made the bearer known, so this is
     a corrupt-state path).
   - `idle`/`working` with `lease_deadline > now`: return the view; write nothing.
   - `idle`/`working` with `lease_deadline <= now`: `expireLease(tx, s, s.LeaseDeadline)`; then if
     the new `retire_deadline <= now`, `retire(tx, s, s.RetireDeadline)` and refuse
     `not_member`; else refuse `session_expired` with command `agent-bus session join`, header
     `WWW-Authenticate: Bearer`. Both with `Commit` set.
   - `gone`: if `retire_deadline <= now`, `retire(...)` at `retire_deadline` and refuse
     `not_member`; else `session_expired` as above. Both with `Commit`.
   - `left`, `retired`: `not_member` (with `Commit`; nothing was written, so the commit is empty).
   Build refusals with `contract.Refuse(code)` and its `WithCommand`/`Committing` helpers (or
   whatever WP01 named them).
5. `Renew(tx, id, now)`: only for a live session; sets `lease_deadline = trunc_ms(now + lease)`,
   replaces the `session_lease` entry, saves (the request's own `last_change`), returns the view.
   Share the lease-and-entry code with `Activity` (T039) and refresh (T035).
6. `Grants(tx, id)`: the grants of the session's role from `Policies.Role(tx, project, role)`;
   no role entry gives an empty list.

**Files**: `sessions.go`, `sessions_test.go`.

**Validation** (real temp store through `helpers_test.go`; fakes for `Policies`, `Holds`,
`Notifications`):
- `TestAuthorizeExpiredLeaseCommits` (the N1 path through fakes, FR-017): a `working` session past
  its lease, holding one claim in the fake `Holds`. Run `Authorize` inside `Store.Update`; assert
  the returned error is a `*contract.Refusal` with code `session_expired`, `Commit` true,
  command `agent-bus session join` and `WWW-Authenticate: Bearer`; that the fake's `StallHeldBy`
  was called once with the session id and `at` equal to the stored `lease_deadline`, inside that
  transaction; and that after `Update` returns, the store shows the session `gone`,
  `retire_deadline = lease_deadline + retirement`, `last_change` rule `session_lease`, no
  `session_lease` entry and one `retirement` entry keyed by `unix_ms(retire_deadline)`.
- Gone past retirement gives `not_member` with `Commit` and state `retired`; a live session
  writes nothing (generation unchanged); `left`/`retired` give `not_member`.
- `Renew` moves the deadline and leaves exactly one `session_lease` entry.

**Edge cases**: `lease_deadline == now` is due (live means `lease_deadline > at`). A single
`Authorize` may apply both transitions (lease then retirement) in order.

### Subtask T035: session.refresh, session.leave, session.status; the SessionView builder

**Purpose**: the three ordinary session operations (surfaces.md "Sessions"; vectors
`ses-refresh`, `ses-status`, `ses-status-unknown`, `ses-status-other`, `dep-leave`).

**Steps**:
1. `s.sessionOps()` returns four `op.Op` descriptors (this subtask three, T036 the fourth). Routes
   and policies (surfaces.md "Transport"; plan "Renewal rule"):

| Operation | Route | Bearers | `OK` | `Policy(body, p)` |
|---|---|---|---|---|
| `session.refresh` | `POST /v1/session/refresh` | Session | 200 | `{HeaderRequired, KeyFromHeader, RenewByHandler}` |
| `session.leave` | `POST /v1/session/leave` | Session | 200 | `{HeaderRequired, KeyFromHeader, RenewIfStillLive}` |
| `session.status` | `GET /v1/session/status` | Session or Operator | 200 | session principal: `RenewOnSuccess`; operator: `RenewNever`; `KeyNone`; the header rule WP01's `op` docs give for GET reads |
| `session.remove` | `POST /v1/session/remove` | Session or Operator | 200 | T036 |

   `Owner` is `"membership"`; `Scope` nil (default session or operator scope).
2. Shapes as Go literals for `op.session.refresh.request:1` (`schema_version`, optional
   `presence` enum idle/working), `op.session.leave.request:1` (`schema_version` only) and
   `op.session.status.request:1` (query: `project` slug required, `session` pattern
   `^s-[0-9a-z]{26}$`, `include_departed` enum "true"/"false").
3. **refresh** (RenewByHandler): one internal path shared with `Activity`: apply `presence` when
   given (state follows presence while live; no `presence` keeps the current one), renew the
   lease, replace the entry, update `idle_since` (T039), save once, build the view, set
   `c.Renewed = &view`, return `Result{Code: ok, Data: {"session": view}}`.
4. **leave**: state `left` (`presence`, `lease_deadline` kept; `retire_deadline` unchanged),
   delete the `session_lease` entry, clear `idle_since`, then
   `Holds.StallHeldBy(tx, id, c.Now)`. `effects` in this order: `session_record` (`applied`),
   `access` (`applied`), `addressed_mail` (`kept`), each with the session id as target, then the
   `work_claim` effects `StallHeldBy` returned. Data `{"session": view, "effects": [...]}`. No
   `RevokeSession` (D-23).
5. **status**: `Policies.Project(tx, project)` false is `not_found`, data null
   (`ses-status-unknown`); a session principal whose session is in another, existing project is
   `not_member` (`ses-status-other`, a created project with no policy); the operator sees any
   existing project. Never read governance's bucket. List the project's sessions ordered by role
   then session id; `left` and `retired` appear only with `include_departed=true` (`gone` is always
   listed); `session` narrows to that one. Data `{"sessions": [...]}`; set `Result.Scope` (open
   point 1).
6. Shape conformance: `shapetest.AssertMatches(t, shape, "urn:agent-bus:contract:op.session.refresh.request:1")`
   and the same for leave and status.

**Files**: `sessions.go`, `sessions_test.go`.

**Validation**:
- refresh with `presence` working, without presence, then idle, matching `ses-refresh`'s three
  views; `c.Renewed` is set and equals the returned session; one entry per live session.
- leave on a session holding a claim reproduces `dep-leave` step 2's data shape and effect order;
  afterwards `Authorize` answers `not_member`.
- status: `not_found` for an unknown project, `not_member` for another project, order by role
  then id, departed filtering, operator access.

### Subtask T036: session.remove with preview and digest

**Purpose**: destructive removal bound to its preview (surfaces.md "Sessions", R-30; vectors
`ses-remove`, `ses-remove-preview-bound`, `ses-remove-forbidden`, `ses-remove-unknown`,
`ses-remove-dry-key`).

**Steps**:
1. `Policy(body, p)`: `dry_run` true gives `{HeaderForbidden, KeyNone, RenewNever}`; false gives
   `{HeaderRequired, KeyFromHeader, RenewIfStillLive}` for a session principal and
   `RenewNever` for the operator. Parse only `dry_run` from the already validated body.
2. Shape for `op.session.remove.request:1` (`schema_version`, `session` session id, `dry_run`
   boolean, optional `expected_effects_sha256` sha256) with the `Check` hook: `dry_run` false
   without `expected_effects_sha256` is pointer `/expected_effects_sha256`, reason `missing`;
   `dry_run` true with it is the same pointer, reason `not_allowed`. Unit-test both exact
   pointers and reasons, plus `AssertMatches`.
3. `Handle`, in this order: grant check (open point 4) -> target lookup (unknown, or not in the
   caller session's project, is `not_found`, data null; the operator may target any project) ->
   already `retired` (or `left`, open point 2) is `unchanged` with `{"session": view, "effects":
   []}` -> build the preview -> on a dry run return `{"session", "effects", "effects_sha256"}`
   and write nothing -> else compare `hex(sha256(contract.Canonical(previewEffects)))` with
   `expected_effects_sha256`; a mismatch is `approval_stale` (data null) with command
   `agent-bus session remove --session <id> --dry-run`, rolled back (no `Commit`) -> else apply.
4. Preview effects: `session_record` (`will_apply`), `access` (`will_apply`), `addressed_mail`
   (`will_keep`) targeting the session id, then one `work_claim` (`will_apply`, target the
   delivery id) per `Holds.HeldClaims(tx, id)` in their request-sequence order.
5. Apply: state `retired` (record kept, `presence` and deadlines kept), delete its
   `session_lease` or `retirement` entry, clear `idle_since`, `Holds.StallHeldBy(tx, id,
   c.Now)`. `effects`: `session_record`, `access` (`applied`), `addressed_mail` (`kept`), then
   `work_claim` (`applied`) in the same order as the preview. No `RevokeSession` (D-23).

**Files**: `remove.go`, `remove_test.go`.

**Validation**:
- `TestRemovePreviewWritesNothing`: a dry run inside `Update` leaves `storage/meta.generation`
  unchanged and writes no record (plan acceptance "preview leaves generation unchanged").
- Preview -> remove with the digest -> `retired`; the same request again is `unchanged` with
  `effects` `[]` (`ses-remove` steps 0-2).
- A claim added between preview and removal (fake `HeldClaims` returns one more) gives
  `approval_stale` with the exact command, and the session is unchanged afterwards
  (`ses-remove-preview-bound`).
- Missing grant gives `forbidden` with `{"capability": "remove"}`; unknown target `not_found`.
- The digest is computed over the effects array exactly as returned (RFC 8785, lowercase hex).

### Subtask T037: expiry.go: one transition function per rule

**Purpose**: the single `session_lease` and `retirement` transitions used by `Authorize`, the
sweep (`Apply`) and startup catch-up, so request-time and sweep expiry are the same code (N1, P7).

**Steps**:
1. `expireLease(tx, s, at) ([]contract.Effect, error)`: precondition state `idle`/`working`. Set
   state `gone`, `retire_deadline = trunc_ms(s.LeaseDeadline + retirement)`; with
   `Tx.Change` set to rule `session_lease` (actor null), save the record, delete the
   `session_lease` entry `[unix_ms(lease_deadline), "session_lease", id]`, put the `retirement`
   entry `[unix_ms(retire_deadline), "retirement", id]`, clear `idle_since`, then call
   `Holds.StallHeldBy(tx, s.ID, at)` and return its effects. Restore the previous change.
2. `retire(tx, s, at) error`: precondition state `gone`. State `retired` with `last_change` rule
   `retirement`; delete the `retirement` entry; no stall (its claims stalled when it went gone).
3. Deadline-entry helpers: `deadlineKey(at time.Time, rule, subject) []any` with `uint64`
   Unix-millisecond first part; `replaceDeadline(tx, rule, subject, old, new)`; and the shared
   `session_lease` deadline-entry writer with its frozen `api.go` signature (WP05 calls it at mint
   and, replacing the `retirement` entry, at rejoin). Use the rule-name constants from
   `internal/core`.
4. No transition function publishes alerts or touches messaging records except through
   `Holds.StallHeldBy`.

**Files**: `expiry.go`, `expiry_test.go`.

**Validation**: table tests of both transitions on real temp stores: stored state, deadlines,
`last_change` (`{"by": "rule", "name": "session_lease", "actor": null}`), entry keys by exact
`unix_ms`, `StallHeldBy` called once with `at`; a request change set before the transition is
still in effect for a record written after it.

**Edge cases**: a lease deadline with sub-millisecond precision must never produce a key that
differs from the stored time; precondition violations return an error, never a silent write.

### Subtask T038: rules.go (RuleSource) and floor.go (RestartFloor)

**Purpose**: membership's side of the sweeper and the startup transaction (plan "Expiry, rule
sweeps and the restart floor"; vectors `lx-gone`, `lx-retired`, `lx-restart-floor`,
`lx-restart-floor-live`).

**Steps**:
1. `Due(tx, upTo)`: `ScanTo("deadlines", []any{unix_ms(upTo)}, ...)`; for each key build
   `core.Due{Deadline, Rule, Subject, Owner: "membership"}`. Collect first, then return (never
   write during a scan). Return them in deadline order, then the frozen equal-deadline order from
   `core` (`session_lease`, `retirement`, then subject id; `intent_deadline` after them).
2. `Apply(tx, d)`: re-check that the entry still exists (absent: no-op, nil); then
   - `session_lease`: load the session; apply `expireLease(tx, s, d.Deadline)` only if it is
     `idle`/`working` and `unix_ms(lease_deadline) == unix_ms(d.Deadline)`; otherwise delete the
     stale entry and return.
   - `retirement`: `retire(tx, s, d.Deadline)` only if `gone` with the matching
     `retire_deadline`.
   - `intent_deadline`: delegate to WP05's apply hook declared in `stub_wp05.go` (read its exact
     name there). Do not test this branch's outcome in your lane (it returns `ErrNotBuilt` until
     WP05 lands); WP05 tests it.
   - another rule: an error.
   The transition time is the deadline, never `Tx.Now`. Do not publish alerts: manager runs
   `PublishPending` after each instant.
3. `RestartFloor(tx, R)` in `floor.go`: scan every session (empty prefix), collect, then for each
   `idle`/`working` session compute `floor = trunc_ms(R + lease)` with its project's lease; when
   `floor > lease_deadline`, set `lease_deadline = floor`, replace its `session_lease` entry,
   save with `last_change` rule `session_lease_floor`. A session whose deadline is already later
   is left untouched (no write). Seed `idle_since` for each idle session from its stored
   `updated_at` read **before** any floor write (CR-4). No `session_lease` transition runs here.

**Files**: `rules.go`, `rules_test.go`, `floor.go`, `floor_test.go`.

**Validation**:
- `TestRestartFloorValues` (plan acceptance "floor values"): several sessions: one expired while
  stopped (moved to R + lease), one with time left but less than one lease (moved, as in
  `lx-restart-floor-live`), one with more than R + lease (unchanged, not rewritten), one `gone`
  (untouched). Assert deadlines, entries (exactly one per live session), `last_change` and that
  nobody became `gone`.
- `Due` across several distinct deadlines returns key order; an entry exactly at `upTo` is
  included, `upTo + 1 ms` excluded.
- `Apply` on a stale `session_lease` entry (session renewed since) is a no-op that removes the
  stale entry; `Apply` twice is idempotent.

### Subtask T039: presence.go: Activity, reads, LiveLeadAt, RetireAgentSessions, IdleSince

**Purpose**: the membership methods messaging, roster, manager and identity call.

**Steps**:
1. `Activity(tx, id, presence, at)`: the same path as refresh (T035 step 3): presence when
   non-nil, lease `trunc_ms(at + lease)`, entry replaced, one save, `idle_since` updated, returns
   the complete view. Precondition: the session is live (the pipeline authorized it).
2. `idle_since` (CR-4): a mutex-guarded map in `Service` (add it inside your own files, for
   example a package-level registry keyed by `*Service` if `Service` has no field for it; adding a
   field to `Service` is an `api.go` change, so report it instead). Set to `at` on a transition
   to `idle` (refresh working -> idle, last claim released); unchanged by idle -> idle; cleared
   when working, gone, left or retired. Update it only from inside a successful write path, via
   `Tx.OnCommitting` when that is available, so a rolled-back transaction does not leave a wrong
   value. `IdleSince(tx, id)`: the map value, else, for an `idle` session, its stored
   `updated_at` (this covers sessions WP05 minted), else nil.
3. `Session(tx, id)`: the complete view, `ok` false for unknown. `LiveInRole(tx, project, role)`:
   ids of `idle`/`working` sessions in that role, by id.
4. `Candidates(tx, project, role)`: sessions in that role that are `idle`, `working` or `gone`
   (surfaces.md "Roster"), by session id. `Agent(tx, agentID)`: `core.AgentView` from
   `membership/agents`, every member including `registered_at` (from the agent record: its
   `created_at` unless WP01's doc comment names another field). `Available(tx, project)`: bare agents with an `available` join intent for
   the project, one per agent (its oldest such intent), by `waiting_since` then agent id, where
   `waiting_since` is the intent's `updated_at` while `available` (confirm with WP05 that every
   write into `available` is the only write while it stays there).
5. `LiveLeadAt(tx, project, at)`: the session in role `lead` of the project with state
   `idle`/`working` and `lease_deadline > at`; with more than one, the lowest id.
6. `RetireAgentSessions(tx, agentID, at)`: every session of the agent that is `idle`,
   `working` or `gone`, in session-id order: state `retired`, its deadline entry deleted,
   `idle_since` cleared, `Holds.StallHeldBy(tx, id, at)`; effects per session `session_record`
   (`applied`), `access` (`applied`), `addressed_mail` (`kept`), then its `work_claim` entries
   (`dep-revoke` step 3; identity prepends its `credential` effect). `left` and `retired`
   sessions are skipped. An agent with none returns `[]`. Scan the sessions family (not
   `session_by_conversation`, which holds only the latest session per tuple).

**Files**: `presence.go`, `presence_test.go`.

**Validation**: `Activity` writes the session once and returns a view equal to the stored record
plus `last_notified_at`; `idle_since` set, kept and cleared as stated; `LiveLeadAt` excludes a
lead whose `lease_deadline == at` (the equal-deadline lead+worker case) and includes one at
`at + 1 ms`; `RetireAgentSessions` order and effects match `dep-revoke`; `Candidates` omits
`left`/`retired`; `Agent` carries `registered_at`.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/membership/...
```

The WP-specific run must include, as the plan's WP06 row requires: the N1 path through fakes
(`TestAuthorizeExpiredLeaseCommits`), the floor values (`TestRestartFloorValues`) and the
preview leaving generation unchanged (`TestRemovePreviewWritesNothing`), plus shape conformance
for the four request schemas and all seven membership store families.

## Size budget

- WP06: 800 lines; membership gate 3,200, with WP05 + WP06 at most 2,000 (plan WP row; slice-1
  expectation for membership 1,700). Raw lines of non-test `.go` files, including the frozen
  `api.go`.
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more. Going far beyond 800 lines is a reason to report and simplify.

## Definition of Done

- `internal/membership/stub_wp06.go` is deleted (recorded in the hand-off); every method and
  shared helper it held is implemented with its frozen signature; `Families()` registers all
  seven membership families; no `contract.ErrNotBuilt` remains in your files.
- T034: `Authorize` applies due `session_lease`/`retirement` at the stored deadline and refuses
  `session_expired` (command, `WWW-Authenticate`) or `not_member`, both with `Commit`; `Renew`,
  `Grants`, `State` work; the N1 test passes.
- T035: refresh (RenewByHandler, `Call.Renewed`), leave (effects order, no credential revoke),
  status (order, departed filter, `not_found`/`not_member` via `Policies.Project`, scope); every receipt uses the
  complete view with `last_notified_at`.
- T036: remove with dry-run policy, Check hook, preview, digest, `approval_stale`, `unchanged`;
  the preview writes nothing.
- T037: one `expireLease` and one `retire` used by both `Authorize` and `Apply`.
- T038: `Due`/`Apply` with re-check and idempotence; `RestartFloor` floors live sessions only,
  with `session_lease_floor`, and seeds `idle_since`.
- T039: `Activity`, reads, `LiveLeadAt` (`lease_deadline > at`), `RetireAgentSessions`,
  `IdleSince` as specified; `Agent` fills `registered_at`.
- The only refusals that set `Commit` are `Authorize`'s.
- Open points were settled with the orchestrator, and the outcome is recorded in the hand-in.
- Common acceptance and the WP commands pass; membership is under 90% of its gate.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| Two transition paths drift (request-time vs sweep) | One `expireLease`/`retire`; `Authorize` and `Apply` both call them; a test drives both and compares stored results |
| A refusal commits writes it should not | Only `Authorize` sets `Commit`; `approval_stale` and every handler refusal check before writing; tests assert generation unchanged after them |
| More than one `session_lease` entry per session, or a key that disagrees with the record | Millisecond truncation; one replace helper; tests count entries after every write path |
| A lead whose lease ends at the alert's instant still counted as live | `LiveLeadAt` uses strict `lease_deadline > at`; test the equal-deadline case |
| WP05 cannot mint or rejoin with your helpers | Implement exactly the frozen `api.go` signatures; test each helper (record, index, one lease entry, complete view) so WP05 builds on proven code |
| In-memory `idle_since` diverges after a rollback | Update via `Tx.OnCommitting`; it is informational (CR-4; every vector ignores it) |
| Fakes hide integration faults | Follow the interface contracts literally; WP13's vector run returns product failures to this WP |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:

1. Only the twelve owned files changed plus the sanctioned `stub_wp06.go` deletion; `api.go`,
   `helpers_test.go` and `stub_wp05.go` untouched; no import of a peer component; the shared
   helpers match their frozen signatures and `Families()` registers all seven families.
2. `Authorize`: due checks use `lease_deadline <= now` and `retire_deadline <= now`; transitions
   run at the stored deadline through the shared functions; `session_expired` carries the command
   and `WWW-Authenticate: Bearer`; `Commit` only here.
3. `expireLease` sets `gone`, `retire_deadline = lease_deadline + retirement`, swaps the entry and
   calls `StallHeldBy` in the same transaction (N1); `last_change` names the rule with a null
   actor.
4. Exactly one `session_lease` entry per live session after renew, refresh, `Activity` and the
   floor; departed sessions have none.
5. Restart floor: max(lease_deadline, R + lease), entry replaced, `session_lease_floor` only when
   moved, no session goes `gone`.
6. Removal: dry run unkeyed and write-free; digest over the RFC 8785 effects; order grant ->
   lookup -> retired `unchanged` -> digest; `approval_stale` command exact; effects order.
7. Leave, removal and `RetireAgentSessions` never set `revoked_at` (D-23) and keep the record.
8. Every receipt's session is the complete view with `last_notified_at` from `Notifications`;
   `session.status` uses `Policies.Project`; `Agent` fills `registered_at`.
9. How the open points were settled, and that the orchestrator agreed.
10. Measured sizes reported from `TestSizeGate`.
