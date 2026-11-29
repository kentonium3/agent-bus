---
work_package_id: WP04
title: Identity and governance
dependencies:
- WP03
requirement_refs:
- FR-006
- FR-007
- FR-016
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 8df45d551fbc15b2a52f9d04d86b70cf2f3448b7
created_at: '2026-11-29T09:32:37.970682+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
- T028
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/identity/issuer.go
- internal/identity/issuer_test.go
- internal/identity/credentials.go
- internal/identity/credentials_test.go
- internal/identity/ops.go
- internal/identity/ops_test.go
- internal/identity/shapes.go
- internal/identity/shapes_test.go
- internal/governance/source.go
- internal/governance/source_test.go
- internal/governance/digest.go
- internal/governance/digest_test.go
- internal/governance/publish.go
- internal/governance/publish_test.go
- internal/governance/project.go
- internal/governance/project_test.go
- internal/governance/policies.go
- internal/governance/policies_test.go
- internal/governance/shapes.go
- internal/governance/shapes_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/identity/issuer.go
- internal/identity/issuer_test.go
- internal/identity/credentials.go
- internal/identity/credentials_test.go
- internal/identity/ops.go
- internal/identity/ops_test.go
- internal/identity/shapes.go
- internal/identity/shapes_test.go
- internal/governance/source.go
- internal/governance/source_test.go
- internal/governance/digest.go
- internal/governance/digest_test.go
- internal/governance/publish.go
- internal/governance/publish_test.go
- internal/governance/project.go
- internal/governance/project_test.go
- internal/governance/policies.go
- internal/governance/policies_test.go
- internal/governance/shapes.go
- internal/governance/shapes_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Identity and governance

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement the two server components that own credentials and policy: `internal/identity` (the
credential issuer seam `identity.Issuer`, the bus token store, and the operations `identity.issue`,
`identity.register`, `identity.revoke`) and `internal/governance` (the governance source seam with
its spec-kitty export implementation, role and project digests, `governance.plan`,
`governance.publish` and `project.configure`). Replace both packages' `stub_wp04.go` with working
code that satisfies the frozen interfaces WP01 declared, and prove it with unit tests and shape
conformance tests.

## Context

- **Why this WP exists.** FR-006 (identity: registration keys, agents registered with base
  credentials, revocation by agent or key, hash uniqueness across every credential kind), FR-007
  (governance and project: `governance.plan`, `governance.publish` first publication only,
  `project.configure` create and approve intent, over the spec-kitty charter JSON export, with role
  and project digests) and FR-016 (two of the five seams: credential issuer and governance source,
  each an interface with one slice-1 implementation). Plan IC-03 "Server components".
- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat every
  `api.go`, `internal/core`, `internal/api/op` and every `helpers_test.go` as frozen. WP02
  (decoder, shapes, `contract.Canonical`, `shapetest`, `platform`) and WP03 (`storage`) are merged
  into your base.
- **Who depends on you.** WP05 and WP06 (membership) call `Credentials` and `Policies`; WP07 and
  WP08 (messaging) call `Policy.Role` and `Policy.Expiry`; WP08 (roster) calls `Roles.Role`; WP10 (api) calls `Authenticator.Lookup` and runs the registration
  gate test `TestRegistrationOpaque401` against real identity; WP13 (install, `controller
  configure`) writes the operator credential through your code inside `storage.Create`'s first
  callback; WP13 and WP15 run the frozen vectors. All of them work against fakes of you until WP13
  wires the real thing, so your behaviour must match the interface contracts below exactly.
- **Parallel siblings.** WP04 to WP10 run at once after WP03. You never edit their files.

### Stub convention (plan "Stub convention")

WP01 wrote, per package, `api.go` (exported types, interfaces, `Service`, constructor, `Ops`,
`Families`; frozen) and one `stub_wp04.go` holding exactly the methods this WP implements, each
returning `contract.ErrNotBuilt`. You delete `internal/identity/stub_wp04.go` and
`internal/governance/stub_wp04.go` (sanctioned out-of-plan deletions, see Owned files) and add
your own files, so every intermediate state compiles.
**The methods in those two stub files are your exact scope.** A change to a frozen `api.go` (or to
any other WP's file) is an interface amendment: STOP and report to the orchestrator, who approves
and records it in this WP. Never edit it unilaterally.

### Interfaces you implement (plan "Cross-component interfaces", copied)

All methods take `*storage.Tx` and return `error`; types come from `internal/core`. The consumer
package declares the interface; your concrete `Service`/`Issuer` satisfies it; `api/wire.go`
(WP01's) connects them. Where this table and WP01's `api.go` differ in a detail, `api.go` wins.

| Consumer | Interface | Methods | Satisfied by |
|---|---|---|---|
| `api` | `Authenticator` (credential issuer seam) | `Lookup(tx, route op.BearerKind, bearer) (op.Principal, error)`: hash -> credential -> kind and subject. Opaque `unauthenticated` for unknown, revoked base, or superseded session credential (`revoked_at` set when a rejoin replaces it; a departure does **not** set it, so a departed session's current bearer still resolves to the session kind). **On the registration route only registration keys are looked up: any other bearer, valid or not, is `unauthenticated` with `WWW-Authenticate: Bearer`** (surfaces.md:155-158). A registration key authenticates while active and unexpired regardless of remaining uses | `identity.Issuer` |
| `membership` | `Credentials` | `HashTaken(tx, hash) (bool, error)`; `CreateSession(tx, hash, agent, sessionID) (credID, error)`; `ReplaceSession(tx, oldCredID, hash) (credID, error)`; `RevokeSession(tx, credID)` | `identity.Service` |
| `membership` | `Policies` | `Current(tx, project) (core.PolicyView, bool, error)`; `Role(tx, project, role)`; `Roles(tx) ([]core.ProjectRole, error)` (every project's roles by id then name, with `limit`; membership computes open slots); `Approval(tx, intentID) (core.ApprovalView, bool, error)`; `ConsumeApproval(tx, id)`; `Project(tx, project) (exists bool, err error)` (D3 point 7: WP06's `session.status` tells `not_found` from `not_member`) | `governance.Service` |
| `roster` | `Roles` (read) | `Role(tx, project, role) (core.RoleEntry, bool, error)` (capacity and grants) | `governance.Service` |
| `messaging` | `Policy` | `Role(tx, project, role) (core.RoleEntry, bool, error)` (the same method roster uses; WP07 tells `recipient_unknown` from `role_vacant` with it); `Expiry(tx, project) (core.Expiry, bool, error)` (the current policy's timers, `stall_not_begun_seconds` included; WP08's `not_begun` deadline) (D3 point 3) | `governance.Service` |

### Interfaces you consume (declared in your packages by WP01; fakes in your `helpers_test.go`)

| Consumer | Interface | Methods | Satisfied by |
|---|---|---|---|
| `identity` | `Agents` | `CreateAgent(tx, core.AgentSpec) (agentID, error)`; `RetireAgentSessions(tx, agentID, at) ([]contract.Effect, error)` | `membership.Service` |
| `governance` | `Intents` | `Intent(tx, project, intentID) (core.IntentView, bool, error)` (read, no move); `ApproveIntent(tx, project, intentID, approvalID) (core.IntentView, error)` (moves the intent and sets its `presented_digest`; D3 point 1) | `membership.Service` |

### Operation descriptor (plan "Operation descriptor", `internal/api/op`)

Each component exports `Ops() []op.Op` and `Families() []storage.Family` from its `api.go`. You fill
the descriptors' function fields and shapes. The fields that matter here: `Name`, `Method`,
`Bearers` (a `BearerKind` mask: Operator, Registration, Base, Session), `Policy func(body
json.RawMessage, p Principal) Policy` returning `{Header, Key, Renew}`, `Scope` (leave nil to take
the default by principal kind), `Owner` (`"identity"` or `"governance"`), `Grant` (empty for these
operator and registration routes), `OK` (HTTP status), `Shape` (`*contract.Shape`), `Handle func(c
*op.Call) (contract.Result, error)`. `Replay`, `Warnings` and `Wait` stay nil for WP04's operations.
`Call` carries `Tx`, `Now` (sampled after the write transaction is acquired), `Principal`, `Body`
(already validated by `contract.Decode` with your `Shape`).

Routes (surfaces.md "Transport"):

| Operation | Route | Bearer | Keyed | `ok` | Policy `{Header, Key, Renew}` |
|---|---|---|---|---|---|
| `identity.issue` | `POST /v1/identity/issue` | operator | yes | 201 | `{HeaderRequired, KeyFromHeader, RenewNever}` |
| `identity.register` | `POST /v1/identity/register` | registration secret | yes | 201 | `{HeaderRequired, KeyFromHeader, RenewNever}` |
| `identity.revoke` | `POST /v1/identity/revoke` | operator | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewNever}` |
| `governance.plan` | `POST /v1/governance/plan` | operator | no | 200 | `{HeaderForbidden, KeyNone, RenewNever}` |
| `governance.publish` | `POST /v1/governance/publish` | operator | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewNever}` |
| `project.configure` | `POST /v1/project/configure` | operator | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewNever}` |

`RenewNever` because the plan's renewal rule gives `RenewNever` to "every operator- or base-bearer
call"; a registration-secret call has no session either.

### Refusals and the commit rule (plan "The refusal and result types")

Handlers return `(contract.Result, error)`. An error that `errors.As` to `*contract.Refusal` is
rendered from the catalogue; any other error is `internal_error` and rolls back. **No WP04 refusal
sets `Refusal.Commit`**: only `session_expired`/`not_member` from `SessionGate.Authorize` after a
due transition, and `choice_required` from acknowledge mint guard 5, set it. Every refusal here
rolls the transaction back, so you can write first and refuse later only if a refusal can never
follow a write you want to keep; prefer check-then-write.

### Stored records you own (surfaces.md "Stored records"; schemas under `schemas/store/`)

| Family | Kind | Key parts | Record `id` | Schema |
|---|---|---|---|---|
| `identity/credentials` | Record | credential id | credential id (`c-...`) | `store.identity.credentials:1` (`kind` base/session/operator, `subject`, `hash`, `capabilities`, `audience` {origin, hat}, `issued_at`, `expires_at`, `revoked_at`) |
| `identity/credential_by_hash` | Index | hash | (index: `target` credential id, pattern `^c-`) | `store.identity.credential_by_hash:1` |
| `identity/registration_keys` | Record | registration key id | same (`r-...`) | `store.identity.registration_keys:1` (`hash`, `status` active/revoked, `expires_at`, `max_registrations`, `uses`) |
| `governance/projects` | Record | project | project | `store.governance.projects:1` (`enabled`) |
| `governance/roles` | Record | project, role | `<project>/<role>` | `store.governance.roles:1` (`project`, `role` = role entry) |
| `governance/policies` | Record | project, revision | `<project>/<revision>` | `store.governance.policies:1` (`project`, `project_digest`, `roles` = role digests, `policy` = the export) |
| `governance/policy_current` | Index | project | (index: `target` revision, a JSON integer >= 1) | `store.governance.policy_current:1` |
| `governance/approvals` | Record | approval id | same (`p-...`) | `store.governance.approvals:1` (`kind` "intent", `bound_to`, `approved_by`, `approved_at`, `state` approved/consumed) |

Records go through `owned.In(tx).PutRecord(key, rec)`, which stamps `generation`, `revision`,
`created_at`, `updated_at` and `last_change`; never set those yourself. Indexes go through
`PutIndex(key, target)` (target a string, or an unsigned integer for `policy_current`). Values are
marshalled with `contract.Canonical`. Reach your bucket only through the owner-bound handle your
constructor received.

## Owned files

Exactly the frontmatter's `owned_files`, all new:

- `internal/identity/issuer.go` (Lookup), `credentials.go` (credential and registration-key
  records, `Credentials`, the operator-credential writer), `ops.go` (`identity.issue`,
  `identity.register`, `identity.revoke` handlers and `Ops()`), `shapes.go` (request and store
  family shapes), each with its `_test.go`.
- `internal/governance/source.go` (`Source`, `SpecKittyExport.Compile`), `digest.go`,
  `publish.go` (`governance.plan` and `governance.publish`, `policy_current`), `project.go`
  (`project.configure`), `policies.go` (`Policies`, `Roles`, messaging `Policy` reads),
  `shapes.go`, each with its `_test.go`.

Use the fakes and temp-store helpers in the frozen `helpers_test.go`; put extra test helpers in
your own `_test.go` files.

**Sanctioned out-of-plan deletions** (spec-kitty may print ACTIVE_WP_SCOPE_VIOLATION; record each
in the hand-off): delete `internal/identity/stub_wp04.go` and `internal/governance/stub_wp04.go`,
which WP01 created. No other edit to a WP01 file is sanctioned; a change to an `api.go` is an
interface amendment: STOP and report.

**Extra files.** A file not listed above in either package is a small out-of-map edit: add it only
if needed, and record it in the hand-off with a one-line rationale.

**Read but do not edit:** `internal/identity/api.go`, `internal/governance/api.go`, both
`helpers_test.go`, `internal/core/*`, `internal/api/op/*`, `internal/contract/**`,
`internal/storage/**`, `internal/membership/api.go` (the `Credentials` and `Policies`
declarations), `internal/roster/api.go` (`Roles`), `internal/messaging/api.go` (`Policy`), `internal/api/api.go` (`Authenticator`),
`internal/api/wire.go`, `internal/api/gate_registration_test.go`, and everything under
`docs/design/`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP04-specific additions:

- WP04 changes nothing under `docs/design/`.
- Never log, print or store a raw bearer or registration secret. Only SHA-256 hashes reach the
  store; test fixtures use obviously fake values (`example-...`).
- Imports: `identity` and `governance` may import only `core`, `storage`, `contract`, `platform`
  and `api/op` among internal packages (plan "Inter-component interfaces"; `TestImportGraph`
  enforces it). Never import `membership`, `roster` or `api`; reach them through the consumer
  interfaces above. Tests may import `internal/contract/shapetest`.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- The orchestrator (not you) runs
  `spec-kitty agent action implement WP04 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`.
  The implementer runs no spec-kitty commands.

## Open points to confirm with the orchestrator before coding

The plan leaves these open. Check WP01's `api.go` doc comments first; if they settle a point,
follow them. If not, report the point and use the stated default only once the orchestrator
agrees.

1. **Resolved (D3 point 1): the intent view.** WP01 froze `Intents.ApproveIntent` returning
   `core.IntentView` (the complete `intent_view`: id, state, scope, deadline, launch_id and the
   rest) and `Intents.Intent` for the read without a move on the `unchanged` path. T028 step 3
   uses both; nothing to confirm.
2. **Registration keys have no hash index.** `credential_by_hash.target` must match `^c-` (a
   credential id), and registration key ids are `r-...`, so registration keys cannot be indexed
   there. Default: find a registration key by scanning `identity/registration_keys` (slice-1
   volume is tiny) and compare hashes.
3. **Session credential subject.** `identity/credentials` has one `subject` string, yet
   `CreateSession` takes both the agent and the session id, and `op.Principal` has `AgentID` and
   `SessionID` for session bearers. Default: base subject = agent id; session subject =
   `<agent id>/<session id>` (the schema allows any string); operator subject = the operator
   credential id. Lookup splits it.
4. **`identity.register` rule order.** The Identity operations section says "after the retry-key
   registry: if `uses` equals `max_registrations`, `unauthenticated`", and says hash uniqueness
   runs "before any other rule". Default: uses check first, because it is the same opaque 401 as
   a wrong secret (an authentication outcome), then hash uniqueness. That way an exhausted key
   cannot probe which hashes are taken.

## Subtasks

### Subtask T023: `identity.Issuer.Lookup(tx, route, bearer)`

**Purpose.** Step 3a of the request pipeline: turn a presented bearer into an `op.Principal` or
into the one opaque `unauthenticated` refusal. This is security-critical (plan round 2 new
blocker 1).

**Steps.**

1. Hash the bearer: lowercase hex SHA-256 of the bearer bytes. An empty bearer is unknown.
2. **Registration route** (`route` is the registration mask, i.e. `identity.register`'s
   `Bearers`): look up **only** registration keys (open point 2). The key authenticates when
   `status` is `active` and `expires_at > tx.Now`, **whatever `uses` is** (plan step 3a: "A
   registration key authenticates while active and unexpired even with its uses exhausted; the
   uses check is `identity.register`'s own, after the registry, so a committed registration
   replays"). Return `Principal{Kind: Registration, CredentialID: <key id>}`. Every other outcome
   is unknown: no match, revoked, expired, **and any operator, base or session bearer even if
   valid**.
3. **Other routes:** `credential_by_hash` -> credential. `revoked_at` set -> unknown (a revoked base
   credential, or a session credential superseded by a continuity rejoin). Non-null `expires_at`
   at or before now -> unknown. Otherwise:
   - `operator` -> `Principal{Kind: Operator, CredentialID}`;
   - `base` -> `Principal{Kind: Base, CredentialID, AgentID: subject}`;
   - `session` -> `Principal{Kind: Session, CredentialID, AgentID, SessionID}` (open point 3).
     `SessionState` and `Grants` are not yours: api fills them from `SessionGate.State` and
     `SessionGate.Grants`. A departed (`gone`, `left`, `retired`) session's **current** bearer
     still resolves here, because departures do not set `revoked_at` (research D-23).
   - A valid registration secret on a non-registration route: resolve it as `Kind: Registration`
     so api's step 3b answers `forbidden` with the needed capability (surfaces.md 3b: "a valid
     bearer of a kind the route does not accept is `forbidden`"). Report this to the reviewer as
     an inference; no frozen vector covers it.
4. Unknown -> `contract.Refuse(unauthenticated)` with header `WWW-Authenticate: Bearer`, `data`
   nil, command "" (null). Every unknown case returns the identical refusal (no cause leaks). If
   WP01's `Authenticator` doc says api adds the header, follow it.
5. Lookup is read-only: it writes nothing, so a refused request leaves `generation` unchanged.

**Files.** `internal/identity/issuer.go`, `issuer_test.go` (record helpers live in
`credentials.go`).

**Validation.** Table-driven test over a temp store: on the registration route, (a) valid
operator, (b) valid base, (c) valid session, (d) unknown secret, (e) revoked registration key,
(f) expired key all return the same refusal value (compare code, data, command and header), and
(g) an active key with `uses == max_registrations` **authenticates**. On an operator route: a
revoked base credential and a superseded session credential (`revoked_at` set) are
`unauthenticated`; a session credential whose session left (no `revoked_at`) resolves to `Session`
with its ids. Assert `generation` unchanged after every case. This mirrors WP01's gate test
`TestRegistrationOpaque401` (cases a to e, run by WP10) and CR-5's vector
`id-register-other-bearer` (operator and base bearers on `identity.register`).

**Edge cases.** A hash that matches both a credential and a registration key cannot occur (hash
uniqueness, T025), but Lookup must not depend on that: the route decides which store it reads.

### Subtask T024: identity operations `identity.issue`, `identity.register`, `identity.revoke`

**Purpose.** The three identity operations of surfaces.md "Identity operations", with their
request shapes held to the schemas.

**Steps.**

1. **Shapes.** Go literals for `op.identity.issue.request:1` (`schema_version`, `bearer_sha256`
   sha256 pattern `^[0-9a-f]{64}$`, `max_registrations` 1..100, `expires_in_seconds`
   60..2592000; all required), `op.identity.register.request:1` (`bearer_sha256`, `machine` slug
   `^[a-z][a-z0-9-]{0,47}$`, `provider` enum `claude_code`/`codex`, `model`
   `^[A-Za-z0-9._-]{1,64}$`, `capabilities_declared` array of slugs, max 16, unique; all
   required), `op.identity.revoke.request:1` (`schema_version` required; `agent` `^a-[0-9a-z]{26}$`
   and `registration_key` `^r-[0-9a-z]{26}$` optional) with a `Shape.Check` hook for "exactly one
   of `agent` and `registration_key`". The frozen contract does not fix the hook's pointer and
   reason. Default: neither -> pointer `/agent`, reason `missing`; both -> pointer
   `/registration_key`, reason `not_allowed` (as the `session.remove` rule does). Unit-test the
   exact pointer and reason (plan "Owner checks the schemas express as branches").
2. **`identity.issue`** (operator, keyed, 201). Hash uniqueness first (T025 `HashTaken`; taken ->
   `state_conflict`, `data` null, nothing changes). Then create the registration key: new id
   (`r-` + 26, WP01's id helper), `hash`, `status` `active`, `uses` 0, `max_registrations`,
   `expires_at` = `Now + expires_in_seconds` in the contract time format (millisecond `Z`).
   Result `ok`, `data` `{"registration": {id, max_registrations, uses, expires_at, status}}`.
3. **`identity.register`** (registration secret, keyed, 201). The api pipeline has already done
   the registry (step 6), so a replay never reaches you. Then: (a) load the key by
   `Principal.CredentialID`; if `uses >= max_registrations` -> the same opaque `unauthenticated`
   refusal as Lookup (with `WWW-Authenticate: Bearer`); (b) hash uniqueness (`state_conflict`,
   open point 4); (c) `Agents.CreateAgent(tx, core.AgentSpec{...})` with machine, provider,
   model and capabilities_declared; (d) write the base credential: kind `base`, subject agent id,
   `hash`, `capabilities` `[]` (no grant ceiling in slice 1), `audience` {origin, hat} of this bus
   (from the configuration WP01's constructor gives identity), `issued_at` now, `expires_at` null,
   `revoked_at` null, and its `credential_by_hash` index; (e) `uses + 1` on the key. Result `ok`,
   `data` `{"agent": <agent_view: id, machine, provider, model, capabilities_declared,
   registered_at>, "base": {"id", "audience": {"origin", "hat"}}}`.
4. **`identity.revoke`** (operator, keyed, 200).
   - `registration_key`: unknown -> `not_found`. Active -> set `status` `revoked`; result `ok`,
     `data` `{"registration": <view>, "effects": [{"kind": "registration_key", "target": <key
     id>, "result": "applied"}]}`. Already revoked -> `unchanged`, same view, `effects` `[]`.
     Agents it registered keep their base credentials.
   - `agent`: unknown agent (no base credential with that subject) -> `not_found`. Already
     revoked -> `unchanged`, `data` `{"agent": <id>, "effects": []}`. Else set the base
     credential's `revoked_at`, then call `Agents.RetireAgentSessions(tx, agentID, Now)` and
     append its effects: `data` `{"agent": <id>, "effects": [{"kind": "credential", "target":
     <base credential id>, "result": "applied"}, ...membership's effects in its order]}`.
     **Do not** set `revoked_at` on the agent's session credentials: surfaces.md says the
     revocation "revokes their bearers", but research D-23 rules that departures, including
     revocation by agent, end access through the session state, so the departed bearer answers
     `not_member` (`dep-revoke`, `hc-bearer-kind-left`).
5. `Ops()` returns the three descriptors per the route table in Context.

**Files.** `internal/identity/ops.go` (the three handlers and `Ops()`), `shapes.go`, and their
tests.

**Validation.** Unit tests against a temp store with the frozen fake `Agents`: issue writes one key
with the stated fields; register increments `uses`, writes credential and index, and calls
`CreateAgent` once; register with exhausted uses is the opaque 401 and writes nothing; revoke by
key, then a second revoke is `unchanged` with `effects` `[]`; revoke by agent orders
`credential` first and then the fake's effects verbatim. `shapetest.AssertMatches` for the three
request schemas. Vectors these must pass later (WP13/WP15): `id-issue-forbidden`,
`id-register-replay`, `id-wrong-secret`, `id-revoke-registration-key`, `id-hash-taken`,
`id-register-other-bearer` (CR-5), `dep-revoke`.

**Edge cases.** `id-register-replay`: a key with `max_registrations` 1 registers once, and the
retry with the same key and body still replays (the api registry answers before your uses check;
Lookup must still authenticate the exhausted key). `id-revoke-registration-key`: after revocation
both a new registration and a replay of an earlier one are 401 (Lookup refuses the revoked key).

### Subtask T025: `identity.Service` for membership (`Credentials`) and the `Agents` consumer

**Purpose.** Session credentials are identity's records; membership creates and replaces them
through `membership.Credentials`, in the same transaction as its own writes.

**Steps.**

1. `HashTaken(tx, hash) (bool, error)`: true when the hash belongs to **any** credential kind,
   revoked ones included: a `credential_by_hash` entry, or a registration key with that hash
   (scan, open point 2). A pending intent's prospective hash is not a credential (that is
   membership's OI-29 case).
2. `CreateSession(tx, hash, agent, sessionID) (credID, error)`: new `c-` credential, kind
   `session`, subject per open point 3, `capabilities` `[]`, audience of this bus, `issued_at`
   now, `expires_at` and `revoked_at` null; write its `credential_by_hash` index. The caller has
   already checked `HashTaken`; still return an error (not a silent overwrite) if the hash index
   exists.
3. `ReplaceSession(tx, oldCredID, hash) (credID, error)`: the continuity rejoin. Set the old
   credential's `revoked_at` to now (this is the **only** path besides `RevokeSession` that sets
   it on a session credential, D-23), then create the new credential for the same subject as in
   step 2. Keep the old hash's index entry: the old bearer then resolves to a revoked credential
   and is `unauthenticated` (`lx-rejoin`), and its hash stays taken.
4. `RevokeSession(tx, credID)`: set `revoked_at` if unset; idempotent.
5. Whatever operator-credential writer WP01 declared in `stub_wp04.go` for WP13's `controller
   configure` (it runs inside `storage.Create`'s first callback, store generation 1): kind
   `operator`, `credential_by_hash` index, same field rules.
6. Use `Agents` only as T024 says: `CreateAgent` from register, `RetireAgentSessions` from revoke.

**Files.** `internal/identity/credentials.go`, `credentials_test.go`.

**Validation.** Tests: `HashTaken` true for an operator, base, session (live and revoked) hash and
for a registration key hash, false otherwise; `ReplaceSession` leaves the old credential with
`revoked_at` set and the new one live, both found by their hashes; Lookup after `ReplaceSession`
refuses the old bearer and accepts the new one; `RevokeSession` twice is not an error.

### Subtask T026: `governance.Source` seam and `SpecKittyExport.Compile`; digests

**Purpose.** The governance source seam (plan "Seams": `governance.Source`: `Compile(export
json.RawMessage) (Compiled, error)`; slice-1 implementation `governance.SpecKittyExport`; none
other) and the digest rules both plan and publish depend on.

**Steps.**

1. Export shape for `input.governance-export:1`: `schema_version`; `source` {`name`
   `^[a-z][a-z0-9-]{0,63}$`, `revision` `^[A-Za-z0-9._-]{1,64}$`}; `project` slug; `roles` array
   1..16 of role entries {`role` slug, `limit` 1..64, `capacity` 0..64, `needs_approval` bool,
   `instructions` string 1..32768, `grants` unique array of the grant enum `send`, `respond`,
   `assign`, `roster`, `remove`, `work`, `observe`, `wake`, `reconcile`}; `expiry` with all eight
   integer members (`session_lease_seconds`, `heartbeat_seconds`, `retirement_seconds`,
   `observation_interval_seconds`, `handover_lease_seconds`, `join_intent_seconds`,
   `launch_join_seconds`, `stall_not_begun_seconds`, each with its schema's range). The plan and
   publish request shapes embed it as member `export`, so `gov-export-invalid` (`/export/roles/0/
   limit`, `format`) is the decoder's job given your shape.
2. `Compile` returns the compiled policy: project, source, the role entries, expiry, each role's
   digest and the project digest. Two entries with the same `role` -> `request_invalid`, pointer
   `/export/roles/<i>/role` of the **second**, reason `format` (`gov-duplicate-role`). The pointer
   as seen by the client is under `/export`; build it however you like but test the final value.
3. Digests (surfaces.md "Governance and project operations", quoted): "A role's **policy** is
   `{"schema_version": 1, "project": <id>, "role": <role entry>, "expiry": <expiry>}`; its
   **digest** is the lowercase hex SHA-256 of that object's RFC 8785 form. The **project digest**
   is the SHA-256 of the RFC 8785 form of `{"schema_version": 1, "project": <id>, "roles": <role
   entries sorted by role>, "expiry": <expiry>}`. Roles are listed by role name everywhere." Use
   `contract.Canonical`. `source` is not part of either digest. Do not reorder or normalize
   anything inside a role entry (keep `grants` in export order; RFC 8785 keeps array order).
4. Role digests in every result are listed by role name.

**Files.** `internal/governance/source.go`, `digest.go`, `shapes.go` (the export shape), and
tests.

**Validation.** Digest examples: in the test, take the project fixture's export
(`docs/design/slice-1-contracts/vectors/fixtures/project.json`, the `governance/plan` step:
roles `lead`, `reviewer`, `worker`; read it from the file or copy it), write the expected
canonical bytes of one role policy and of the project object as **literal strings** in the test,
and assert `Compile`'s digests equal `sha256` of those literals. Also: reordering the export's
roles leaves the project digest unchanged; changing one instruction changes that role's digest
and the project digest only. Shape conformance for `input.governance-export:1`.

### Subtask T027: `governance.plan` and `governance.publish`; `policy_current`

**Purpose.** The operator previews digests, then publishes the first revision of a project's
policy (surfaces.md "Governance and project operations").

**Steps.**

1. Request shapes `op.governance.plan.request:1` (`schema_version`, `export`; both required) and
   `op.governance.publish.request:1` (`schema_version`, `export`, `approved_digest` sha256,
   `expected_revision` integer >= 0; all required).
2. **`governance.plan`** (operator, **not keyed**: policy `{HeaderForbidden, KeyNone, RenewNever}`,
   so an `Idempotency-Key` header is `not_allowed` at step 5; no effect, writes nothing). After
   decoding: the duplicate-role rule; the project must exist in `governance/projects`
   (`not_found`). Result `ok`, `data` `{"project", "project_digest", "roles": [{"role",
   "digest"}...], "expected_revision": <current revision, 0 when none>}`.
3. **`governance.publish`** (operator, keyed). Checks in this order: duplicate-role rule;
   project exists (`not_found`); recompiled project digest equals `approved_digest`, else
   `approval_stale`; `expected_revision` equals the current revision, else `state_conflict`; the
   project has no published revision yet, else `unsupported` with `data`
   `{"supported": ["first_publication"]}`. Then apply revision 1: `governance/policies`
   key (project, 1), record id `<project>/1`, members `project`, `project_digest`, `roles` (role
   digests), `policy` (the export); one `governance/roles` record per role, key (project, role), id
   `<project>/<role>`, members `project`, `role` (the entry); `governance/policy_current` key
   (project) `PutIndex` with target **unsigned integer** 1 (it must serialise as a JSON integer,
   not a string; plan "Store transaction model", round 2 #1). Result `ok`, `data` `{"project",
   "revision": 1, "project_digest", "roles"}`.
4. The current revision is `policy_current.target` (0 when absent).

**Files.** `internal/governance/publish.go` (both operations), `shapes.go` (their request shapes),
and tests.

**Validation.** Unit tests for every refusal in order, each asserting nothing was written: unknown
project (`gov-plan-unknown-project`, `gov-publish-unknown`), stale digest with `expected_revision`
1 still answers `approval_stale` first (`gov-publish-stale`), wrong revision (`gov-publish-revision`),
second publication (`gov-publish-second`); a successful publish writes exactly the records above,
and the stored `policy_current` value is the bytes `{"schema_version":1,"target":1}`. Shape
conformance for both request schemas and for the store families `governance-policies`,
`governance-roles`, `governance-policy_current`. A plan after publish reports `expected_revision`
1.

**Edge cases.** `gov-publish-key-reuse`: a refused publish leaves no reservation (the api's
concern, but your refusal must not write). `gov-forbidden-first` (bearer kind before decoding) is
api's step 3b; nothing for you to do beyond `Bearers: Operator`.

### Subtask T028: `project.configure` and the `Policies`/`Roles` reads

**Purpose.** Project creation and operator approval of a join intent, plus the read interfaces
membership and roster use.

**Steps.**

1. Shape `op.project.configure.request:1`: members `schema_version`, `action` (enum `create`,
   `approve_intent`), `project` slug, `intent` (`^j-[0-9a-z]{26}$`, optional in the member list)
   and a `Shape.Check` hook: `action: create` refuses `intent` (it is an unknown member of that
   branch: pointer `""`, reason `unknown_member`); `action: approve_intent` requires it (pointer
   `/intent`, reason `missing`). Unit-test both pointers and reasons.
2. **`action: create`**: existing project -> `unchanged`; else write `governance/projects` (key
   and id the project, `enabled: true`) -> `ok`. Both: `data` `{"project": {"id", "enabled"}}`
   (`prj-create-unchanged`, `prj-key-reuse`).
3. **`action: approve_intent`** (surfaces.md, quoted): "the intent must exist in that project
   (`not_found`); if it is `awaiting_approval` it gets an approval bound to it and moves to
   `awaiting_acknowledgement`; if it already has an approval and is `awaiting_acknowledgement`
   the result is `unchanged` with the same approval; any other state is `state_conflict`. An
   approval stays `approved` until the mint that consumes it." Implementation through `Intents`
   (D3 point 1): `Intents.Intent(tx, project, intentID)`; not found -> `not_found`. Find an
   existing approval bound to the intent (scan `governance/approvals` by `bound_to`). State
   `awaiting_approval` with no approval: allocate a `p-` id, call `Intents.ApproveIntent(tx,
   project, intentID, approvalID)` (it returns the moved `core.IntentView` and sets
   `presented_digest`), write the approval record (`kind` `intent`, `bound_to`, `approved_by` =
   `Principal.CredentialID`, `approved_at` now, `state` `approved`) -> `ok`. State
   `awaiting_acknowledgement` with an approval -> `unchanged`, the same approval, the view from
   `Intent`, nothing written. Anything else -> `state_conflict`. A refusal from `ApproveIntent`
   is returned as is. `data` `{"approval": {"id", "intent", "state"}, "intent": <intent_view>}`. Vectors: `prj-approve-unknown` (`not_found`), `prj-approve-wrong-state` (an
   `awaiting_acknowledgement` intent with no approval -> `state_conflict`), team fixture approval
   (`ok`).
4. **`Policies`** (for membership): `Current(tx, project)` and `Role(tx, project, role)` read the
   published policy (`policy_current` -> `policies` record -> role entry, role digest, expiry) into
   `core.PolicyView`, with `ok` false when unpublished or unknown; `Roles(tx)` returns every
   published project's roles ordered by project id then role name as `core.ProjectRole`
   (project, role, limit, needs_approval; **no** open-slot count: membership computes it from its
   own sessions); `Approval(tx, intentID)` returns the approval bound to the intent as
   `core.ApprovalView`; `ConsumeApproval(tx, id)` sets `state` `consumed` (called at mint). Exact
   return types are those in WP01's `api.go`. `Project(tx, project) (bool, error)` reports
   whether `governance/projects` holds the project (published policy or not).
5. **`Roles.Role`** (for roster) and messaging's **`Policy`**: `Role(tx, project, role)
   (core.RoleEntry, bool, error)` with capacity and grants, `ok` false for a role not in the
   current policy (WP07 maps that to `recipient_unknown`); `Expiry(tx, project) (core.Expiry,
   bool, error)` returns the current policy's `expiry`, `ok` false when unpublished.

**Files.** `internal/governance/project.go`, `policies.go`, `shapes.go` (the configure shape and
the store family shapes), and tests.

**Validation.** Unit tests with the frozen fake `Intents`: create then create again is `ok` then
`unchanged`; approve on an `awaiting_approval` intent writes one approval and returns
`awaiting_acknowledgement`; approving again returns `unchanged` with the same approval id and
writes nothing; unknown intent `not_found`; other states `state_conflict`; `ConsumeApproval` moves
the state to `consumed` and `Approval` reports it. `Roles` ordering across two projects.
`Project` true for a created but unpublished project and false for an unknown one; `Expiry`
returns the eight timers after publish and `ok` false before. Shape
conformance for `op.project.configure.request:1` and the families `governance-projects` and
`governance-approvals`.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/identity/... ./internal/governance/...
```

The WP-specific run covers, as the plan's WP04 row requires: shape conformance
(`shapetest.AssertMatches` for every request, export and store-family schema you own), the digest
examples, and the test that an exhausted registration key still authenticates (so a committed
registration replays). Also confirm the frozen gate test still compiles:
`go vet -tags wpgate ./internal/api/`.

## Size budget

- identity: expected 550 lines, gate 1,700. governance: expected 500 lines, gate 1,600 (plan "Size
  gate per component"; raw lines of non-test `.go` files, including the frozen `api.go`).
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more. Going far beyond the expectation (for example over 1,000 lines in either package)
  is a reason to report and simplify.

## Definition of Done

- `internal/identity/stub_wp04.go` and `internal/governance/stub_wp04.go` are deleted and recorded
  in the hand-off; every method they held is implemented; no `contract.ErrNotBuilt` remains in either package.
- T023: Lookup returns one identical `unauthenticated` refusal (with `WWW-Authenticate: Bearer`)
  for operator, base, session, unknown, revoked and expired bearers on the registration route; an
  exhausted active key authenticates; departed sessions' current bearers resolve to the session
  kind; superseded ones do not; Lookup writes nothing.
- T024: the three identity operations, their shapes (with the revoke Check hook), `Ops()`
  descriptors and tests as listed; revoke by agent never sets `revoked_at` on session credentials.
- T025: `HashTaken` across every credential kind including registration keys and revoked ones;
  `CreateSession`, `ReplaceSession` (sets `revoked_at` on the old), `RevokeSession`, and the
  operator-credential writer work and are tested.
- T026: `governance.Source` with `SpecKittyExport.Compile`; digest tests against literal
  canonical bytes; duplicate-role refusal at the exact pointer.
- T027: plan (unkeyed, writes nothing) and publish (refusal order, first publication only,
  `policy_current` integer target) with tests.
- T028: `project.configure` create and approve_intent (through `Intents.Intent` and
  `ApproveIntent`), its Check hook, `Policies` (with `Project`), `Roles.Role` and messaging's
  `Policy` (`Role`, `Expiry`) with tests.
- Shape conformance tests pass for every request, input and store-family schema of both packages.
- No refusal in either package sets `Refusal.Commit`.
- Common acceptance and the WP commands above pass; both packages are under 90% of their gates.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| Lookup leaks which bearers are valid on the registration route (a security property) | One refusal value for every unknown case; the table test compares whole refusals; WP10 runs `TestRegistrationOpaque401` against your code |
| `approve_intent` reads membership state some other way | Use only `Intents.Intent` and `ApproveIntent` (D3 point 1); never a side channel into membership's bucket |
| Digest drift from the clients' and vectors' expectations | Literal canonical-bytes tests; no normalization inside role entries; `source` excluded |
| Writes before a later refusal | Every WP04 refusal rolls back, but tests still assert generation unchanged after each refusal |
| `policy_current` target written as a string | Test the stored bytes; strict reopen in WP03 decodes it with your family shape |
| Fakes hide integration faults | Follow the interface contracts literally; WP13's vector run returns product failures to this WP |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:

1. Only owned files changed; both `stub_wp04.go` files deleted; `api.go` and `helpers_test.go`
   untouched; no import of `membership`, `roster` or `api`.
2. Lookup on the registration route: only registration keys are consulted; operator, base and
   session bearers (valid or not), unknown, revoked and expired keys give the identical refusal
   with `WWW-Authenticate: Bearer`; an exhausted active key authenticates. Nothing is written.
3. `revoked_at` on session credentials is set only by `ReplaceSession`/`RevokeSession`, never by
   `identity.revoke` by agent (D-23).
4. Hash uniqueness covers registration keys and revoked credentials, and runs before any write
   in issue and register; register's uses check gives the opaque 401.
5. Publish refusal order matches surfaces.md exactly; `unsupported` carries
   `{"supported": ["first_publication"]}`; `policy_current` holds a JSON integer.
6. Digests follow the quoted objects, roles sorted by role in the project digest, `source`
   excluded; tests compare against literal canonical bytes.
7. Shape conformance covers every request, input and store schema; Check hooks have exact
   pointer and reason tests.
8. No refusal sets `Commit`. No secret or bearer is logged or stored; only hashes.
9. How the open points were settled, and that the orchestrator agreed.
10. Measured sizes reported from `TestSizeGate`.
