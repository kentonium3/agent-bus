---
work_package_id: WP08
title: Messaging work and obligations; roster
dependencies:
- WP07
requirement_refs:
- FR-009
- FR-010
- FR-017
- FR-020
- SC-006
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 902a03d9e16100bb7f88ba1eec92091276b6901e
created_at: '2026-11-29T09:46:29.570505+00:00'
subtasks:
- T046
- T047
- T048
- T049
- T050
- T051
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/messaging/work.go
- internal/messaging/work_test.go
- internal/messaging/obligations.go
- internal/messaging/obligations_test.go
- internal/messaging/stall.go
- internal/messaging/stall_test.go
- internal/roster/eligibility.go
- internal/roster/eligibility_test.go
- internal/roster/roster.go
- internal/roster/roster_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/messaging/work.go
- internal/messaging/work_test.go
- internal/messaging/obligations.go
- internal/messaging/obligations_test.go
- internal/messaging/stall.go
- internal/messaging/stall_test.go
- internal/roster/eligibility.go
- internal/roster/eligibility_test.go
- internal/roster/roster.go
- internal/roster/roster_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP08 - Messaging work and obligations; roster

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the work half of `messaging` (`work.assign`, `work.begin`, `work.finish`, `work.cancel`,
`work.read`, obligations, `not_begun` deadlines, the claim stall used by departures and expiry, and
the delivery state the manager reads) and the whole `roster` package (the one eligibility rule and
`project.roster`). Replace `internal/messaging/stub_wp08.go` and `internal/roster/stub_wp08.go`
with real code, so every method they held works against real temp stores and fakes of the
neighbours.

## Context

- **Why this WP exists.** FR-009 (work assign, begin, finish, cancel pending or forced, and read,
  with deliveries and obligations as surfaces.md states), FR-010 (`project.roster` and
  `work.assign` revalidation apply one eligibility rule with its reasons in the stated order,
  including the explicit wake-readiness override), FR-017 (N1: the claim stall of a request-time
  expiry raises its stall alert in the same transaction; your `StallHeldBy` is the messaging half
  of that path), FR-020 and SC-006 (`work_ref` is opaque: stored and returned byte-for-byte, never
  parsed or branched on). Plan IC-03 "Server components"; plan WP split row WP08.
- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat every `api.go`, `internal/core`, `internal/api/op` and every `helpers_test.go` as
  frozen. WP02 (decoder, shapes, `contract.Canonical`, `contract.IntentSHA256`, `shapetest`), WP03
  (`storage`) and **WP07** (the shared delivery code: message, delivery, inbox and cursor records
  and writers, `Families()` for every messaging family, read, ack, reconcile, Notifier and the
  internal `publish` helper) are merged into your base. Research D-24: "WP08 depends on WP07 and
  calls its frozen internal `publish` helper ... a second writer would break
  one-writer-per-record."
- **Who depends on you.** WP06 (membership) calls `Holds.HeldClaims` (removal preview) and
  `Holds.StallHeldBy` (lease expiry, leave, removal, retirement by agent). WP09 (manager) calls
  `Publisher.DeliveryState` and messaging's `RuleSource` (`Due`/`Apply` for `not_begun`). WP13
  and WP15 run the frozen `work` and `roster` vectors against the wired binary; a product failure
  they find comes back to this WP through the orchestrator.
- **Parallel siblings.** WP04 to WP10 run after WP03; you start after WP07. Never edit their files.

### Stub convention (plan "Stub convention", copied)

"WP01 writes, per package: `api.go` (exported types, interfaces, `Service`, constructor, `Ops`,
`Families`; **frozen**), and one `stub_wpNN.go` per later WP holding exactly the methods that WP
implements, each returning `contract.ErrNotBuilt`." Ownership is disjoint (orchestrator decision
D1): WP01 owns every file it creates, stubs included. Deleting your own two stubs is a
sanctioned out-of-plan edit (spec-kitty may print ACTIVE_WP_SCOPE_VIOLATION for it); record each
deletion in the hand-off. Every intermediate state still compiles.

WP01's stub table (WP01 prompt, T005 step 3):

| Package | Stub | Holds |
|---|---|---|
| messaging | `stub_wp08.go` | `HeldClaims`, `StallHeldBy`, `DeliveryState`, `OpenObligations`, `Due`, `Apply` (`not_begun`), work ops |
| roster | `stub_wp08.go` | `Check`, op `project.roster` |

**The methods in those two stub files are your exact scope** (including any unexported
`s.workOps()` / families function WP01 put there for `Ops()`/`Families()` to concatenate). A
change to a frozen `api.go`, to WP07's files or to any other WP's file is an interface amendment:
STOP and report to the orchestrator, who approves and records it in this WP. Never edit it
unilaterally. Where this prompt and WP01's `api.go` or `core` doc comments differ in a detail,
`api.go` wins; report the difference.

### Interfaces you implement (plan "Cross-component interfaces", copied)

All methods take `*storage.Tx` first and return `error` last; types come from `internal/core`.

| Consumer | Interface | Methods | Satisfied by |
|---|---|---|---|
| `membership` | `Holds` | `HeldClaims(tx, sessionID) ([]core.HeldClaim, error)` (read-only, request-sequence order, for the removal preview, round 1 #3); `StallHeldBy(tx, sessionID, at) ([]contract.Effect, error)` | `messaging.Service` |
| `roster` | `Load` (read) | `OpenObligations(tx, sessionID) (int, error)` | `messaging.Service` |
| `manager` | `Publisher` (your half) | `DeliveryState(tx, deliveryID) (core.DeliveryState, error)`: `Consumption`, `Episode` (the current stall/pending episode, so an alert is open only when its episode equals the current one, round 2 #9), `Project` and `Request` (the request message id, for `AlertEvent.request` and the lead-arrival selection) (D3.2). `PublishAlert` is WP07's | `messaging.Service` |
| `manager` | `RuleSource` (messaging's) | `Due(tx, upTo) ([]core.Due, error)`; `Apply(tx, core.Due)` (messaging: `not_begun`) | `messaging.Service` |
| `messaging` | `Eligibility` | `Check(tx, project, sessionID, opts) ([]string, error)` | `roster.Service` |

### Interfaces you consume (declared by WP01; fakes in the frozen `helpers_test.go`)

| Consumer | Interface | Methods | Satisfied by |
|---|---|---|---|
| `messaging` | `Members` | `Session(tx, id) (core.SessionView, bool, error)`; `LiveInRole(tx, project, role) ([]string, error)`; `Activity(tx, sessionID, presence *string, at) (core.SessionView, error)`: "the one membership operation that applies presence (begin -> `working`; the last claim released -> `idle`), lease renewal and the deadline-entry replacement once, in the claim transaction, and returns the complete session projection for the receipt (round 2 #7)" | `membership.Service` |
| `messaging` | `Eligibility` | `Check` (above) | `roster.Service` |
| `messaging` | `StallHook` | `Stalled(tx, ref core.DeliveryRef, rule string, at time.Time) error`, `rule` = `core.RuleDeliveryStalled` or `core.RuleNotBegun` (D3.2) | `manager.Service` |
| `messaging` | `Policy` | `Role(tx, project, role) (core.RoleEntry, bool, error)`; `Expiry(tx, project) (core.Expiry, bool, error)`: the current policy's timers, including `stall_not_begun_seconds` (D3.3) | `governance.Service` |
| `roster` | `Sessions` (read) | `Candidates(tx, project, role) ([]core.SessionView, error)`; `IdleSince(tx, sessionID) (*time.Time, error)`; `Available(tx, project) ([]core.AgentWaiting, error)`; `Agent(tx, agentID) (core.AgentView, error)` (`AgentView` includes `registered_at`, D3.5) | `membership.Service` |
| `roster` | `Roles` (read) | `Role(tx, project, role) (core.RoleEntry, bool, error)` (capacity and grants) | `governance.Service` |
| `roster` | `Load` (read) | `OpenObligations` (above; yours) | `messaging.Service` |
| `roster` | `Readiness` (read) | `Readiness(tx, sessionID, now) (core.ReadinessView, error)` | `status.Service` |

**WP07's shared delivery helpers (D2).** WP01 froze the record types and helper signatures in
`messaging/api.go`, with bodies in `stub_wp07.go`; WP07 implemented them in its own files. The main
one is `func (s *Service) publish(tx *storage.Tx, m core.NewMessage) (core.Published, error)`. Use
it for the work request (`work.assign`) and the reply (`work.finish`). It writes the message, its
sequence, its delivery and its inbox entry. Call WP07's other shared helpers (delivery load and
save, inbox removal, views) for every message, delivery, inbox or cursor write; you do not edit
WP07's files and never write a second encoder for those families. The obligations and
messaging-deadline record types are frozen in `api.go` too, and WP07's `Families()` already
registers them; their record writers (key, encode, put, delete) are yours, in `obligations.go`
and `stall.go`. A helper you need that does not exist goes in your own file.

### Key plan rules copied

- **Renewal rule** (plan "Request pipeline", round 1 #7, round 2 #7): "For operations that change
  presence and lease in their own transaction (`work.begin`, `work.finish`, `session.refresh`) the
  policy is `RenewByHandler`: the handler calls `Members.Activity` ... which applies presence,
  lease and deadline entry once and returns the complete session for the receipt, sets
  `Call.Renewed`, and the pipeline does not renew again." `work.assign` and `work.cancel` are
  `RenewOnSuccess`. Reads (`work.read`, `project.roster`) take the same `Policy` value WP07 gives
  `message.read`; the pipeline renews a session-bearer read at authorization.
- **Expiry** (plan "Expiry, rule sweeps and the restart floor"): "`messaging/deadlines` holds
  `not_begun` entries (written at `work.assign`, deadline = request time +
  `stall_not_begun_seconds`)." "`membership.expireLease(tx, s, at)` ... calls
  `Holds.StallHeldBy(tx, s.ID, at)`; messaging stalls each `leased` delivery (claim kept,
  `last_change` rule `holder_gone`) and calls `StallHook.Stalled`. The sweep and `Authorize` both
  call it (N1)." "**`not_begun`.** Applies only while the delivery is still `pending` and the
  assignee live; raises one alert per episode." Equal-deadline order: `session_lease`,
  `retirement`, `not_begun`, `delivery_stalled`, then subject id (constants in `core`).
- **Commit rule** (plan "The refusal and result types"): only `session_expired`/`not_member` from
  `SessionGate.Authorize` after a due transition, and `choice_required` from acknowledge mint guard
  5, set `Refusal.Commit`. **No WP08 refusal sets it.** Every WP08 refusal rolls the transaction
  back, but write nothing before your last refusal check anyway.
- **Opaque `work_ref`** (plan Charter Check, Boundary C-005; data-model "Opaque values"):
  "`work_ref` is stored on the message and returned unchanged; no code parses it."

### Operation descriptors (plan "Operation descriptor", surfaces.md "Transport")

| Operation | Route | Bearer | Grant | Keyed | `ok` | Policy `{Header, Key, Renew}` | Owner package |
|---|---|---|---|---|---|---|---|
| `work.assign` | `POST /v1/work/assign` | session | `assign` | yes | 201 | `{HeaderRequired, KeyFromHeader, RenewOnSuccess}` | messaging |
| `work.begin` | `POST /v1/work/begin` | session | `work` | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewByHandler}` | messaging |
| `work.finish` | `POST /v1/work/finish` | session | `work` | yes | 201 | `{HeaderRequired, KeyFromHeader, RenewByHandler}` | messaging |
| `work.cancel` | `POST /v1/work/cancel` | session | `assign` | yes | 200 | `{HeaderRequired, KeyFromHeader, RenewOnSuccess}` | messaging |
| `work.read` | `GET /v1/work/read` | session | (none) | no | 200 | as WP07's `message.read` | messaging |
| `project.roster` | `GET /v1/project/roster` | session | `roster` | no | 200 | as WP07's `message.read` | roster |

The grant in `Op.Grant` is checked by the pipeline (WP10, step 7) before your handler runs
(`forbidden`, `data.capability` the grant; vectors `work-guards` steps 2 and 5,
`work-assign-guards` step 0). `Scope` stays nil (session scope by default). `Replay` is set only
for `work.begin` (the `current` member). `Shape` is the request shape from
`schemas/http/<op>.request.schema.json`.

### Stored records you write (surfaces.md "Stored records"; `schemas/store/`)

| Family | Kind | Key parts | Record `id` | Writer here |
|---|---|---|---|---|
| `messaging/obligations` | Record (type in `api.go`, registered by WP07's `Families()`) | request id, assignee session id | `<request>/<assignee>` | assign, finish, cancel (schema `store.messaging.obligations:1`: `request`, `assignee`, `requester`, `state` open/completed/failed/cancelled, `delivery`, `cancel_requested` (always false in slice 1), `reply`) |
| `messaging/deadlines` | Index | deadline (unix ms), rule name, subject id | (index, `{"schema_version": 1}`) | assign writes `not_begun` with subject = delivery id; begin, cancel and `Apply` delete it |
| `messaging/deliveries` | Record (WP07 declares it) | delivery id | same | begin, finish, cancel, `StallHeldBy` change `consumption`, `claim`, `claim_epoch`, `evidence`, `external_effect` |
| `messaging/inbox` | Index (WP07 declares it) | recipient, sequence, delivery id | (index) | "present while consumption is not terminal": remove it when a delivery becomes `acknowledged` or `withdrawn` |

Records go through `owned.In(tx).PutRecord`, which stamps the common fields and `last_change`
from `Tx.Change`; set the change as storage's API says (by `command` with the operation name and
the acting session id; by `rule` with the rule name and actor null). Indexes go through
`PutIndex(key, nil)`. Field rules (surfaces.md): "A delivery's `claim` is set by `work begin` and
kept while it is `stalled`. The `handover`, `handover_lease` and `handover_epoch` members remain
`not_handed`, null and 0 in slice 1. ... `external_effect` is set only by a forced cancel."

Mission inputs to consult for detail: `plan.md` ("Inter-component interfaces", "Request
pipeline" and "Renewal rule", "Expiry, rule sweeps and the restart floor", "Size gate", WP split
row WP08, and the dated round 1/2 sections, which override earlier text), `research.md` D-04,
D-10, D-16, D-24, `data-model.md`, and `docs/design/slice-1-contracts/surfaces.md` sections
"Work" (line 740), "Roster" (839), "Stall alerts" (871), "Messages" (601; delivery views, effect
key, reconcile), "Expiry, rules and timing" (275), "Retry keys" (226), "Stored records" (1367).
Vectors: `vectors/work.json` (21) and `vectors/roster.json` (4).

## Owned files

Exactly the frontmatter `owned_files`, all of which you create:

- `internal/messaging/work.go`, `work_test.go`, `obligations.go`, `obligations_test.go`,
  `stall.go`, `stall_test.go`;
- `internal/roster/eligibility.go`, `eligibility_test.go`, `roster.go`, `roster_test.go` (request
  shapes and views go in `roster.go`).
- **Sanctioned deletions** (D1): `internal/messaging/stub_wp08.go` and
  `internal/roster/stub_wp08.go`, which are WP01's files. Record both in the hand-off.
- Test-file rule: each WP owns the `_test.go` of each source file it owns; the per-package
  `helpers_test.go` is WP01's. Put extra test helpers in your own `_test.go` files. A needed extra
  file in your own package is a small out-of-map edit: record it with a one-line rationale in the
  hand-off.

**Read but do not edit:** `internal/messaging/api.go`, `internal/messaging/helpers_test.go`, every
WP07 file in `internal/messaging/` (`messages.go`, `deliveries.go`, `read.go`, `ack.go`, `plan.go`,
`reconcile.go`, `notifier.go` and their tests), `internal/roster/api.go`,
`internal/roster/helpers_test.go`, `internal/core/*`, `internal/api/op/*`, `internal/contract/**`,
`internal/storage/**`, `internal/membership/api.go` (`Holds`), `internal/manager/api.go`
(`Publisher`, `RuleSource`), `internal/api/wire.go`, and everything under `docs/design/`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP08-specific additions:

- WP08 changes nothing under `docs/design/`.
- Imports: `messaging` and `roster` may import only `core`, `storage`, `contract`, `platform` and
  `api/op` among internal packages (plan "Inter-component interfaces"; `TestImportGraph` enforces
  it). Never import `membership`, `manager`, `status`, `governance`, `api` or each other; reach
  them through the consumer interfaces. Tests may import `internal/contract/shapetest`.
- `work_ref` is never parsed, trimmed, normalized, compared or logged: only copied.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- The orchestrator (not you) runs
  `spec-kitty agent action implement WP08 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`.
  The implementer runs no spec-kitty commands.

## Resolved points (orchestrator decision D3, frozen by WP01)

1. **`not_begun` alert.** `Apply` raises it with `StallHook.Stalled(tx, ref, core.RuleNotBegun,
   at)`; `StallHeldBy` passes `core.RuleDeliveryStalled`. Manager records one episode per
   (delivery, rule, episode).
2. **`stall_not_begun_seconds`.** From `Policy.Expiry(tx, project)`; when it returns ok false (no
   policy), use the 900 s default (surfaces.md "Expiry").
4. **`registered_at`.** `core.AgentView` carries it, filled by membership from the agent record;
   the roster reads it from `Sessions.Agent` and renders `agent_view` in full.
5. **Episode in `DeliveryState`.** `core.DeliveryState` carries `Consumption`, `Episode`,
   `Project` and `Request`. `messaging/deliveries` stores no episode member, so you derive it: for
   `stalled`, episode = `claim_epoch` (every stall stalls the claim with that epoch, and every
   later claim increments it, so stalls are numbered 1, 2, ... in order); for `pending`, episode =
   `claim_epoch + 1` (1 for a never-begun delivery, the only pending episode that gets a
   `not_begun` entry); for `leased`, `acknowledged`, `withdrawn`, episode 0. Manager treats an
   alert as open when the consumption is still in the alert's condition and the episodes are
   equal. All vectors use episode 1.

## Open points to confirm with the orchestrator before coding

Check WP01's `api.go` and `core` doc comments first; if they settle a point (WP01's I-15 item
requires each to be resolved there or recorded as deferred), follow them. If not, report the point
and use the stated default only once the orchestrator agrees. If the frozen API gives no way to do
one, STOP and report; do not invent a side channel into another owner's bucket.

3. **What `Eligibility.Check` receives.** Roster's `Sessions` has no lookup by session id, only
   `Candidates(tx, project, role)`, and `Roles.Role` needs the role. Default: the frozen `opts`
   type carries the assignee's role (and, if WP01 put it there, its `SessionView`), filled by
   messaging from `Members.Session`, plus `AllowNotWakeReady` and the roster filters (`machine`,
   `provider`, `capability`).
6. **`work.finish` receipt.** The plan's WP08 row says "receipts carry the full session", but
   `work.finish.response` `data` is exactly `reply`, `obligation`, `delivery` (no `session`). The
   finish handler still calls `Members.Activity` and sets `Call.Renewed`; it just does not put the
   session in `data`. Only `work.begin`'s `data` carries the session.
7. **Roster `revision`.** It is the store generation. Use the accessor WP03 exposes on the
   transaction (or the store); if none is reachable from a roster handler, report it.

## Subtasks

### Subtask T046: `work.assign` with roster revalidation

**Purpose**: assign one work request to one session in one transaction: message, delivery, open
obligation and `not_begun` deadline entry (surfaces.md "Work", `work.assign`).

**Steps**:
1. `internal/messaging/work.go`: the `work.assign` descriptor (table above) and a request struct
   for `{schema_version, assignee, subject, body, work_ref?, allow_not_wake_ready?}`; the shape
   from `schemas/http/work.assign.request.schema.json` (`work_ref` string 1..200, absent means
   null; `allow_not_wake_ready` absent means false).
2. Handler checks, in this order, everything before any write:
   1. **Lead.** Load the caller with `Members.Session(tx, c.Principal.SessionID)`. The caller must
      be the project's lead: role `lead` and state `idle`/`working`. Otherwise `forbidden` with
      `data` `{"capability": "lead"}`, before any assignee check (`work-assign-lead-only` step 6).
      The `assign` grant was already checked by the pipeline.
   2. **Self.** `assignee` equal to the caller's session is `request_invalid` with `data`
      `{"pointer": "/assignee", "reason": "self_address"}` (`work-assign-lead-only` step 7).
   3. **Target.** `Members.Session(tx, assignee)`: unknown, in another project, or `left`/`retired`
      is `recipient_unknown` with `data` `{"pointer": "/assignee"}` (`work-assign-guards` step 1).
      A `gone` assignee goes on to eligibility (it is refused there with `lease_expired`).
   4. **Eligibility.** `Eligibility.Check(tx, project, assignee, opts)` with
      `AllowNotWakeReady` from the body. Any reason is `state_conflict` with `data`
      `{"reasons": [...]}` in the rule's order, nothing written (`work-assign-guards` step 2:
      `["wake_unknown", "no_capacity", "requirement_unmet"]`; `work-assign-not-ready` step 3:
      `["wake_not_ready"]`; `work-assign-override-ineligible`: `["no_capacity",
      "requirement_unmet"]` and `["no_capacity"]` with the override).
3. Writes, in one transaction (the request transaction):
   1. `s.publish(tx, core.NewMessage{...})` with kind `request`, `to` `[<assignee>]`, the
      caller as sender, `subject`, `body`, `work_ref` copied as received (nil when absent),
      `reply_to`/`outcome`/`alert` null. It returns the message (id, sequence) and its one
      delivery.
   2. `messaging/obligations` record key `(request id, assignee)`, id `<request>/<assignee>`:
      `state` `open`, `requester` the caller's session, `delivery` the delivery id,
      `cancel_requested` false, `reply` null.
   3. `messaging/deadlines` index key `(unix_ms(c.Now + stall_not_begun_seconds), "not_begun",
      <delivery id>)`, the value from `Policy.Expiry(tx, project)` (900 s when ok false).
4. `data` (`work.assign.response`): `message` (the full message view WP07 renders), `delivery`
   `{id, recipient}`, `obligation` (an `obligation_view`: `request`, `assignee`, `requester`,
   `state`, `reply`, `delivery` `{id, consumption, handover}`), `effects` in this order:
   `{kind: "message", target: <request id>}`, `{kind: "delivery", target: <delivery id>}`,
   `{kind: "obligation", target: "<request id>/<assignee>"}`, each `result: "applied"`.
   HTTP 201.

**Files**: `work.go`, `obligations.go` (obligation record key, encode/decode, writer and view; the
record type is frozen in `api.go`), tests in `work_test.go` and `obligations_test.go`.

**Validation**: one table test per refusal above, each asserting the exact code, `data` and that
the store generation did not move; a success test asserting the three records, the deadline key
parts, and the `data` shape against `op.work.assign.response:1` via `shapetest` or
`schemacheck`-backed helpers.

**Edge cases**: a second assignment to the same worker is a new request id, so a new obligation
key; capacity is checked against open obligations before this one is written (`work-capacity`).
A `gone` lead is not authorized at all (the pipeline refuses first).

### Subtask T047: `work.begin` and `work.finish` through `Members.Activity`

**Purpose**: claim and discharge work, applying presence, lease and the deadline entry once
through `Members.Activity` (plan "Renewal rule"; surfaces.md "Work").

**Steps (`work.begin`)**:
1. Load the delivery. Not the caller's session's delivery (unknown id, or `recipient` is another
   session) is `not_found`, `data` null (`work-guards` step 6).
2. Its message must be kind `request` with an `open` obligation `(request, caller)`; else
   `state_conflict` (`work-guards` step 9 after finish).
3. By consumption:
   - `pending` -> `leased`, `claim_epoch` + 1, `claim` `{holder: caller, claim_epoch}`.
     Delete the `not_begun` deadline entry if present.
   - `leased` by the caller -> `unchanged` (`work-guards` step 4).
   - `stalled` with `claim.holder` equal to the caller's session (a rejoin with continuity keeps
     the session id) **and** `evidence` of kind `holder_no_effect`, `destination_absent` with the
     delivery's `effect_key`, or `destination_idempotent` with the `effect_key` **and** a
     `reference` -> `leased`, `claim_epoch` + 1, the evidence appended. Without such evidence, or
     another kind or key, `state_conflict` and the delivery stays `stalled`
     (`work-stalled-resume` steps 7 and 8).
   - `acknowledged` or `withdrawn` (or `stalled` held by someone else) -> `state_conflict`.
4. On `ok` and on `unchanged`: `sess, err := Members.Activity(tx, caller, &"working", c.Now)`;
   set `c.Renewed = &sess`. The pipeline does not renew again.
5. `data`: `delivery` (the party `delivery_detail`: id, message, recipient, consumption,
   handover, claim_epoch, handover_epoch, effect_key, evidence, external_effect, updated_at, as
   WP07 renders it), `session` (from `Activity`), `current` null.
6. `Op.Replay`: return the saved receipt with `current` set to
   `{"consumption", "claim_epoch", "holder"}` of the delivery now (holder null when no claim).

**Steps (`work.finish`)**:
1. `request` must name a work request whose obligation `(request, caller)` exists; else
   `not_found` (`work-guards` step 7). The obligation must be `open`; else `state_conflict`.
2. The delivery must be `leased` by the caller, or `stalled` with `claim.holder` the caller and
   evidence supporting the outcome: `completed` needs `recovered_result`; `failed` needs
   `holder_no_effect`, `destination_absent` with the `effect_key`, or `recovered_result` with the
   `effect_key` and the destination's failure receipt as `reference` (R-11). `pending` (`work-guards`
   step 1), `stalled` without such evidence (`work-stalled-finish` steps 5 and 6) or any other
   state is `state_conflict`.
3. One transaction: `s.publish` the reply (kind `reply`, `reply_to` the request id, `outcome`,
   `work_ref` **copied from the stored request** unchanged, `to` `[<requester>]`, `subject` null,
   `body` from the `work.finish` body, one delivery); obligation `state` = outcome, `reply` = reply id;
   the request's delivery becomes `acknowledged` (claim kept), evidence appended when given, its
   inbox entry removed.
4. Presence: `idle` when the caller holds no other claim (no other delivery `leased` or `stalled`
   with `claim.holder` = caller), else unchanged (`presence` nil). Call
   `Members.Activity(tx, caller, presence, c.Now)` once and set `c.Renewed`.
5. `data` (`work.finish.response`): `reply` (message view), `obligation` (view), `delivery`
   `{id, consumption, handover}`; HTTP 201. No `session` member (open point 6).

**Files**: `work.go`, `work_test.go`.

**Validation**: tests per transition and refusal with a fake `Members` that records every
`Activity` call: exactly one call per successful begin or finish (including `unchanged`), with the
right presence; none on a refusal. Finish with two claims leaves presence unchanged; finish of the
last sets `idle`. Replay of a begin returns `current` from the present state.

**Edge cases**: `work.begin` by a session without `work` never reaches you (pipeline). The
`effect_key` is WP07's (`SHA-256` of RFC 8785 `["handover", <delivery id>]`); compare evidence
keys to the stored value, never recompute differently.

### Subtask T048: `work.cancel`, `work.read` and obligations

**Purpose**: dispose of open work, pending or forced, and list obligations (surfaces.md "Work").

**Steps (`work.cancel`)**:
1. Find the obligation for `request` (scan `messaging/obligations` with prefix `[request]`; slice 1
   has one assignee per request). The caller must be its `requester`, **or** the project's current
   lead (caller role `lead` and live, in the request's project). Anyone else, or an unknown
   request, is `not_found` (`work-force-cancel` step 4).
2. Obligation not `open` -> `state_conflict` (`work-force-cancel` step 11).
3. Without `force`: allowed only when the delivery is `pending` and `claim_epoch` is 0; otherwise
   `state_conflict` (`work-cancel-begun` step 2).
4. With `force: true`: allowed when the delivery is `pending` with `claim_epoch` 0, **or** the
   assignee session is `gone`, `left` or `retired`, **or** the delivery is `stalled`; otherwise
   `state_conflict` (`work-force-cancel` step 2: leased by a live worker).
5. One transaction: obligation `state` `cancelled` (keeps its original `requester` and
   `assignee`); delivery `withdrawn`, `external_effect` `"unknown"` when `claim_epoch` > 0 else
   null; inbox entry removed; `not_begun` deadline entry deleted if present.
6. `data`: `obligation` (view), `delivery` (party `delivery_detail`), `effects`
   `[{kind: "obligation", target: "<request>/<assignee>"}, {kind: "delivery", target: <id>}]`,
   each `applied`. A withdrawn delivery can never be begun, finished, reconciled or cancelled again
   (`state_conflict`; `work-force-cancel` steps 9 to 11).

**Steps (`work.read`)**:
1. Query `view` (`requested` or `assigned`; shape from `work.read.request.schema.json`).
2. `requested`: obligations whose `requester` is the caller; and, when the caller is the project's
   current lead, also every obligation of the project whose requester session is no longer live
   (state not `idle`/`working`), each with its original `requester` (`work-successor-lead`
   step 11). `assigned`: obligations whose `assignee` is the caller. Both include every state
   (open and closed), ordered by the request's message sequence.
3. `data` `{"obligations": [...]}` of `obligation_view`; `Result.Scope` origin, project, session
   (fill it the way WP07 fills `message.read`).

**Steps (obligations)**: `OpenObligations(tx, sessionID) (int, error)`: the count of `open`
obligations whose `assignee` is the session. Read-only.

**Files**: `work.go`, `obligations.go`, tests.

**Validation**: refusal table for cancel (not_found, state_conflict without force on a begun
delivery, forced refused while leased by a live assignee, cancelled twice); forced cancel of a
stalled claim sets `external_effect` `unknown`; non-forced cancel of a never-begun delivery leaves
it null; `work.read` ordering and the successor-lead case through a fake `Members`.

**Edge cases**: the obligation's project is the request message's conversation. A successor lead
cancels work its departed predecessor requested; the stored `requester` does not change.

### Subtask T049: `HeldClaims`, `StallHeldBy`, `DeliveryState` and the `not_begun` RuleSource

**Purpose**: messaging's side of departures, expiry and alerts (plan "Expiry"; N1; D-04, D-16).

**Steps** (`internal/messaging/stall.go`):
1. `HeldClaims(tx, sessionID) ([]core.HeldClaim, error)`: every delivery `leased` with
   `claim.holder` = the session, as `{delivery id, request sequence}`, ordered by request
   sequence. Read-only (membership's removal preview turns these into `work_claim` `will_apply`
   effects; `work-remove-holder`).
2. `StallHeldBy(tx, sessionID, at) ([]contract.Effect, error)`: for each claim from step 1, in
   the same order: consumption `leased` -> `stalled`, `claim` kept, `last_change`
   `{"by": "rule", "name": "holder_gone", "actor": null}`; inbox entry kept (stalled is not
   terminal); then `StallHook.Stalled(tx, core.DeliveryRef{id, message id, sequence, recipient,
   request id, project}, core.RuleDeliveryStalled, at)`. Return one effect per stalled delivery
   `{Kind: "work_claim", Target: <delivery id>, Result: "applied"}` (`work-remove-holder` confirmed
   removal). A session with no leased claim returns an empty slice and writes nothing.
3. `DeliveryState(tx, deliveryID) (core.DeliveryState, error)`: `Consumption`, `Episode`
   (derived as resolved point 5), `Project` and `Request` (the request message id). Read-only.
4. `Due(tx, upTo) ([]core.Due, error)`: `ScanTo([unix_ms(upTo)])` over `messaging/deadlines`,
   each entry as `core.Due{Deadline, Rule: not_begun, Subject: <delivery id>, Owner: messaging}`
   in key order. Read-only.
5. `Apply(tx, core.Due)`: if the entry no longer exists, return nil (idempotent; the sweeper also
   re-checks). Delete the entry. Then, only if the delivery is still `pending` with
   `claim_epoch` 0, its obligation is `open`, and the assignee is live (`Members.Session` state
   `idle` or `working`; at an equal instant the frozen order already applied `session_lease`
   first), call `StallHook.Stalled(tx, ref, core.RuleNotBegun, due.Deadline)` once for the
   delivery. Because the entry is deleted, the alert is raised once per episode. Otherwise do
   nothing.

**Files**: `stall.go`, `stall_test.go`.

**Validation**: tests with a fake `StallHook` recording calls and their rule: two leased claims
and one pending delivery for one session -> two stalls in request order, two hook calls with
`core.RuleDeliveryStalled`, two effects, the pending
delivery untouched, `last_change` exactly as above, claim kept. FR-017 unit test: drive
`StallHeldBy` the way `Authorize` does in a committing refusal and assert the stall record and the
hook call happen inside the same transaction (the hook fake writes a marker through the same
`tx`). `Due` returns only entries at or before `upTo` (boundary case at exactly `upTo`). `Apply`
raises once with `core.RuleNotBegun`, then a second `Apply` of the same due raises nothing; no alert when begun, cancelled
or the assignee is `gone`.

**Edge cases**: `StallHeldBy` may run during a sweep, a request-time expiry, a leave, a removal or
an agent revocation; it never refuses and never touches the session record. The transition time
`at` is the rule's deadline on sweep paths, not wall time.

### Subtask T050: roster eligibility rule and `project.roster`

**Purpose**: the one eligibility rule, used by `work.assign` (through `Eligibility.Check`) and by
`project.roster` (surfaces.md "Roster").

**Steps** (`internal/roster/`):
1. Eligibility, every reason that applies, **in this order**:

| Reason | When |
|---|---|
| `lease_expired` | the session is `gone` |
| `wake_not_ready` | its readiness is fresh and `not_ready` |
| `wake_stale` | it has a readiness observation that is not fresh |
| `wake_unknown` | it has never reported readiness |
| `seat_paused` | reserved for slice 4; never produced in slice 1 |
| `no_capacity` | its role's `capacity` minus its `open` obligations is 0 or less |
| `requirement_unmet` | its role lacks the `work` grant, or a roster filter (`machine`, `provider`, `capability`) does not match its agent |

   The three wake reasons are mutually exclusive. With `AllowNotWakeReady` they are dropped and
   nothing else is waived ("`data.reasons` lists only the reasons not waived"). Freshness comes
   from `Readiness` (`fresh` = server time before `received_at` + 3 x `interval_seconds`); "no
   fresh observation reads as stale or unknown, never as `not_ready`". `capability` matches when
   it is in the agent's `capabilities_declared`. Inputs: `Roles.Role` (capacity, grants),
   `Load.OpenObligations`, `Readiness.Readiness(tx, session, now)`, `Sessions.Agent`.
2. `Check(tx, project, sessionID, opts) ([]string, error)`: the reason list (empty when eligible).
   Read-only.
3. `project.roster` op (descriptor in `roster`, table above): query `{role, machine?, provider?,
   capability?}` from `project.roster.request.schema.json`. A `role` not in the policy
   (`Roles.Role` ok false) is `not_found`. Candidates: `Sessions.Candidates(tx, project, role)`
   (states `idle`, `working`, `gone`).
   - `eligible`: candidates with no reason, ordered by open obligations (fewest first), then
     `idle_since` (earliest first; working sessions, whose `idle_since` is null, after idle ones),
     then session id. Each a `candidate`: `session`, `agent` (`agent_view`), `state`,
     `lease_deadline`, `open_work`, `capacity_available` (max(0, capacity - open)), `idle_since`
     (`agent` from `Sessions.Agent`, `registered_at` included)
     (from `Sessions.IdleSince`), `readiness` (`readiness_view`, or null when never reported),
     `seat` null.
   - `excluded`: the others as `{session, reasons}`, by session id.
   - `available`: `Sessions.Available(tx, project)` as `{agent, waiting_since}` (membership
     already orders it by `waiting_since`, then agent id; keep that order).
   - `revision` the store generation (open point 7), `observed_at` `c.Now`, `role`.
   - An empty `eligible` adds warning `no_eligible_candidate`. `Result.Scope`: origin, project.
4. `Ops()`/`Families()`: `project.roster` only; roster owns no store family.

**Files**: `internal/roster/eligibility.go`, `roster.go`, `shapes.go` and tests (names yours).

**Validation**: `roster-eligible`, `roster-requirement` and `roster-guards` shapes through fakes;
ordering test with three eligible sessions (open counts 1, 0, 0; idle_since order; a working one);
warning on empty `eligible`; response data validates against `op.project.roster.response:1`.

**Edge cases**: a `gone` candidate is always excluded (`lease_expired`, possibly with more
reasons). `requirement_unmet` appears once even when both the grant and a filter fail.

### Subtask T051: FR-020 `work_ref` round-trip, `work-two-open`, reason-order tests

**Purpose**: the ratchet tests the plan's WP08 row names as acceptance (`work_ref` round-trip,
FR-020; `work-two-open` shape; eligibility reason order).

**Steps**:
1. `TestWorkRefOpaqueRoundTrip` (`work_test.go`): for a table of `work_ref` values of 1..200
   characters, including leading and trailing spaces, mixed case, Unicode (multi-byte, combining
   marks), JSON-looking text (`{"a":1}`), a URL, a path-like string and something that looks like a
   mission state token, assign then finish against a real temp store (fakes for `Members`,
   `Eligibility`, `StallHook`). Assert byte equality of the stored request's `work_ref`, the assign
   `data.message.work_ref`, the reply's `work_ref` and the stored reply's. Also assert an absent
   `work_ref` stays null on both. This is FR-020's paired positive control for SC-006.
2. `TestWorkTwoOpen` (`obligations_test.go`): two assignments to one worker, begin both, finish
   the first: the first obligation is `completed` with its reply, the second stays `open` with
   its delivery `leased`; `OpenObligations` is 1; the worker's presence stays `working` (the
   `Activity` fake saw presence nil on the finish); `work.read view=assigned` lists both in
   request order with the right states. Mirror the `data` of vector `work-two-open`.
3. `TestEligibilityReasonOrder` (`internal/roster/eligibility_test.go`): a table covering every
   reason alone, the full combination (`gone` + never reported + capacity 0 + no `work` grant ->
   `["lease_expired", "wake_unknown", "no_capacity", "requirement_unmet"]`), stale vs not_ready vs
   unknown, the override dropping only the wake reasons, filters for machine, provider and
   capability, and that `seat_paused` never appears.

**Files**: `work_test.go`, `obligations_test.go`, `internal/roster/eligibility_test.go`.

**Validation**: `go test ./internal/messaging/... ./internal/roster/...` passes; the tests fail if
any code trims or rewrites `work_ref` (check by a temporary local mutation, then revert).

**Edge cases**: no production code may branch on `work_ref` content (SC-006); a reviewer greps for
it.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/messaging/... ./internal/roster/...
```

The WP-specific run covers, as the plan's WP08 row requires: the `work_ref` round-trip (FR-020),
the `work-two-open` shape and the eligibility reason order, plus shape conformance
(`shapetest.AssertMatches`) for the five work request shapes, `project.roster`'s query shape and
the `messaging/obligations` and `messaging/deadlines` store families. Also confirm
`go vet -tags wpgate ./internal/api/` still compiles.

## Size budget

- messaging: WP08 adds about 800 lines; WP07 + WP08 at most 1,800 against the 3,200 gate. roster:
  expected 250 lines, gate 500 (plan "Size gate per component"; raw lines of non-test `.go`
  files, including the frozen `api.go`).
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more. Going past the WP07 + WP08 total of 1,800 in messaging, or 400 in roster, is a
  reason to report and simplify.

## Definition of Done

- `internal/messaging/stub_wp08.go` and `internal/roster/stub_wp08.go` are deleted; every method
  they held is implemented; no `contract.ErrNotBuilt` remains in your code.
- T046: `work.assign` refusal order (lead, self, target, eligibility), one message, one delivery,
  one open obligation and one `not_begun` deadline entry in one transaction; effects in order.
- T047: `work.begin` transitions including the stalled resume with evidence; `work.finish` with
  the evidence rules; exactly one `Members.Activity` call per successful begin or finish,
  `Call.Renewed` set; the reply delivered through `publish`; `Replay` fills `current`.
- T048: `work.cancel` without and with force; `work.read` both views including the successor
  lead; `OpenObligations`.
- T049: `HeldClaims` in request order; `StallHeldBy` stalls with `holder_gone`, keeps the claim,
  calls `StallHook.Stalled` in the same transaction and returns `work_claim` effects;
  `DeliveryState` with the episode; `Due`/`Apply` raise one `not_begun` alert per episode only
  while pending and the assignee is live.
- T050: eligibility reasons in the stated order with the override; `project.roster` ordering,
  `available`, warning `no_eligible_candidate`, `not_found` for an unknown role.
- T051: the three named tests pass.
- No refusal in either package sets `Refusal.Commit`. No code parses or branches on `work_ref`.
- Every open point is settled with the orchestrator, and each amendment is recorded in this WP.
- Common acceptance and the WP commands pass; both packages are under 90% of their gates.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| Presence, lease or deadline written twice in begin or finish (round 2 #7) | Exactly one `Activity` call per success; the test fake counts calls; policy `RenewByHandler` |
| A stall raised outside the expiry transaction (breaks N1, FR-017) | `StallHeldBy` calls `StallHook.Stalled` with the same `tx`; never defer it to another transaction |
| The `not_begun` alert path or the policy value has no frozen interface (open points 1, 2) | Stop and report before writing T046 step 3.3 or T049 step 5; no side channel into another bucket |
| Duplicate alerts per episode | `Apply` deletes its entry first; begin and cancel delete it too; idempotent on a missing entry |
| Eligibility drift between roster and assign | One function in roster, used by both; table test of the order |
| Writing WP07's families with a second encoder | Reuse WP07's helpers and its family shapes; add only what is missing in your own files |
| Fakes hide integration faults | Follow the interface contracts literally; WP13's vector run returns product failures here |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:

1. Only owned files changed; both `stub_wp08.go` files deleted; no `api.go`, `helpers_test.go` or
   WP07 file edited; imports limited to `core`, `storage`, `contract`, `platform`, `api/op`.
2. `work.assign` check order and codes match surfaces.md "Work" and the vectors cited; nothing
   is written before the last refusal; the three records and the deadline key are exact.
3. `work.begin`/`work.finish`: transitions and evidence rules match surfaces.md exactly (begin
   from stalled needs the holder's own session and evidence; finish from stalled needs the
   outcome's evidence); one `Activity` call per success; `Call.Renewed` set; `current` only on
   replay.
4. `work.cancel` with and without force; `external_effect` only on a forced cancel of a begun
   delivery; a withdrawn delivery refuses everything after.
5. `StallHeldBy`: leased only, claim kept, `last_change` rule `holder_gone` actor null, hook
   called in the same transaction, effects `work_claim`/`applied`; `HeldClaims` read-only and in
   request order.
6. `Apply` raises at most one `not_begun` alert per episode, only while pending, never begun and
   the assignee is live; `Due` is read-only and bounded by `upTo`.
7. Eligibility reasons in the stated order; the override waives only the three wake reasons;
   roster ordering and `available` as specified.
8. `work_ref` is copied only: grep for `work_ref`/`WorkRef` in production code and confirm no
   comparison, parsing, trimming or logging (SC-006); the round-trip test covers awkward values.
9. No refusal sets `Commit`; how each open point was settled, and that the orchestrator agreed.
10. Measured sizes reported from `TestSizeGate`.
