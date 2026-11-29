---
work_package_id: WP07
title: Messaging messages, deliveries, read and notifier
dependencies:
- WP03
requirement_refs:
- FR-009
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: fc62cd069b038d8b703c67510e5e32789f56043e
created_at: '2026-11-29T09:32:33.363501+00:00'
subtasks:
- T040
- T041
- T042
- T043
- T044
- T045
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/messages.go
- internal/messaging/messages_test.go
- internal/messaging/deliveries.go
- internal/messaging/deliveries_test.go
- internal/messaging/read.go
- internal/messaging/read_test.go
- internal/messaging/ack.go
- internal/messaging/ack_test.go
- internal/messaging/plan.go
- internal/messaging/plan_test.go
- internal/messaging/reconcile.go
- internal/messaging/reconcile_test.go
- internal/messaging/notifier.go
- internal/messaging/notifier_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/messaging/messages.go
- internal/messaging/messages_test.go
- internal/messaging/deliveries.go
- internal/messaging/deliveries_test.go
- internal/messaging/read.go
- internal/messaging/read_test.go
- internal/messaging/ack.go
- internal/messaging/ack_test.go
- internal/messaging/plan.go
- internal/messaging/plan_test.go
- internal/messaging/reconcile.go
- internal/messaging/reconcile_test.go
- internal/messaging/notifier.go
- internal/messaging/notifier_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP07 - Messaging messages, deliveries, read and notifier

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement the message half of `internal/messaging` behind the API WP01 froze: message and
delivery records with the store-wide sequence, the internal `publish` helper (frozen signature,
called by WP08), the operations `message.send`, `message.reply`, `message.read`, `message.ack`,
`message.plan`, `message.delivery` and `message.reconcile`, the inbox and cursors, the read
`Notifier` for the long poll, `PublishAlert` for the manager, and the **shared delivery code**
(message, delivery, inbox and cursor records and writers; `Families()` for every messaging family,
obligations and deadlines included). Delete `internal/messaging/stub_wp07.go` when every method it
held is real.

## Context

- **Why.** FR-009 (spec.md): "send, reply, read (with wait), ack, plan, delivery, reconcile ...
  with deliveries, obligations, inbox and cursors as surfaces.md states." This WP builds
  everything in that list except the work operations and obligations, which are WP08's.
- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat its `api.go` files as frozen.
  WP03 (storage) is merged, so `storage.Create`, transactions, owner handles, `PutRecord`,
  `PutIndex`, `Scan`/`ScanTo` and `OnCommitting` are real.
- **Who depends on you.** WP08 (same package, after you) calls your `publish` helper for work
  requests and replies and reuses your delivery and inbox code; it must not write a second message
  writer (research D-24: "a second writer would break one-writer-per-record"). WP09 (manager)
  calls `PublishAlert` and `DeliveryState` through its `Publisher` interface. WP10 (api) runs the
  long poll with your `Notifier` and your `message.read` `Op.Wait`. WP13 and WP15 run the frozen
  vectors; a product failure they find comes back to this WP.
- **Other WPs** run in their own lanes; you never edit their files.

### Stub convention (plan "Stub convention")

WP01 wrote `internal/messaging/api.go` (exported types, consumer interfaces, `Service`,
constructor, `Ops`, `Families`; **frozen**), `stub_wp07.go` (your methods) and `stub_wp08.go`
(WP08's methods), each body returning `contract.ErrNotBuilt`. Per WP01's stub table, `stub_wp07.go`
holds: "`publish`, `PublishAlert`, `Notifier`, ops message send/reply/read/ack/plan/delivery/
reconcile", plus the bodies of the shared delivery helpers (message, delivery, inbox and cursor
writers) and the families function behind `Families()`. The record types of **every** messaging
family (WP08's obligations and deadlines included) and these helpers' package-internal signatures
are frozen in `api.go`. `stub_wp08.go` holds `HeldClaims`, `StallHeldBy`, `DeliveryState`,
`OpenObligations`, `Due`, `Apply` (`not_begun`) and the work ops: **not yours; do not touch it.**
WP08 depends on you and calls your helpers. Implement your op descriptors, the helpers and the
families in your own files. **What `stub_wp07.go` holds is your exact scope.** Deleting it is a
sanctioned out-of-plan edit (it is WP01's file; spec-kitty may print an
ACTIVE_WP_SCOPE_VIOLATION warning; record it in the hand-off). A change to the frozen `api.go`
(or to any other WP's file) is an interface amendment: STOP and report to the orchestrator, who
approves and records it in this WP. Never edit it unilaterally.

### The frozen publish helper (plan "Shared types"; WP01 T005; I-10)

```go
func (s *Service) publish(tx *storage.Tx, m core.NewMessage) (core.Published, error)
```

`core.NewMessage` and `core.Published` are WP01's types in `internal/core`; use their fields as
delivered. `publish` takes **already resolved** recipients (WP08's `work.assign` resolves its
assignee through roster, `message.send` resolves `to` itself) and writes, in one transaction: the
message at the next store-wide sequence, its `message_ids` index, one `pending` delivery per
recipient in the given order with duplicates removed, and one inbox entry per delivery. It returns
the message id, sequence and the deliveries (`id`, `recipient`). Keep it the only code that creates
messages and deliveries.

### Interfaces you consume (declared in `messaging/api.go` by WP01; fakes in `helpers_test.go`)

| Interface | Methods | Satisfied by |
|---|---|---|
| `Members` | `Session(tx, id) (core.SessionView, bool, error)` (caller's project and role for lead authority and party views); `LiveInRole(tx, project, role) ([]string, error)` (refuses nothing; an empty result is a vacant role); `Activity(...)` (WP08's use, not yours) | `membership.Service` |
| `Policy` | `Role(tx, project, role) (core.RoleEntry, bool, error)` (yours: unknown role); `Expiry(tx, project) (core.Expiry, bool, error)` (WP08's use) | `governance.Service` |
| `StallHook` | `Stalled(tx, ref core.DeliveryRef, rule string, at time.Time) error` (WP08's use) | `manager.Service` |
| `Eligibility` | `Check(...)` (WP08's use) | `roster.Service` |

### Interfaces you implement (plan "Cross-component interfaces")

| Consumer | Interface | Your methods |
|---|---|---|
| `manager` | `Publisher` | `PublishAlert(tx, project, to string, core.AlertEvent, at) (messageID, error)`. (`DeliveryState` is in the same interface but is WP08's.) |
| `api` | (struct) | `Notifier`: "generation-counted subscribe and `Broadcast`, called after commit" (WP01 T005) |
| `manager` | `Broadcaster` | `Broadcast()` on `Notifier` (WP01 wires it into the Sweeper's constructor in `wire.go`) |

### Operation descriptor (plan "Operation descriptor (`internal/api/op`)")

Fill one `op.Op` per operation: `Name`, `Method`, `Bearers`, `Policy func(body, p) Policy`,
`Scope` (nil: default by principal kind, `["session", id]`), `Owner` `"messaging"`, `Grant`, `OK`,
`Shape`, `Handle`, and `Wait` for `message.read` only. `Replay` and `Warnings` stay nil except
`message.send` (its `kind_synonym` warning must be rebuilt on replay, below). `Call` carries `Tx`,
`Now` (sampled after the write transaction is acquired), `Principal` (`Kind`, `CredentialID`,
`AgentID`, `SessionID`, `SessionState`, `Grants`), `Body` (validated by `contract.Decode` with
your `Shape`), `Query` (GET; built after duplicate-parameter validation).

Routes (surfaces.md "Transport") and policies (plan "Renewal rule": `RenewOnSuccess` for session
writes; reads renew at authorization in `api`, so reads use `RenewNever` here unless WP01's
`api.go` comments say otherwise):

| Operation | Route | Bearer | Keyed | `ok` | Grant | Policy `{Header, Key, Renew}` |
|---|---|---|---|---|---|---|
| `message.send` | `POST /v1/message/send` | session | yes | 201 | `send` | `{HeaderRequired, KeyFromHeader, RenewOnSuccess}` |
| `message.reply` | `POST /v1/message/reply` | session | yes | 201 | `respond` | `{HeaderRequired, KeyFromHeader, RenewOnSuccess}` |
| `message.read` | `GET /v1/message/read` | session | no | 200 | none | `{HeaderForbidden, KeyNone, RenewNever}` |
| `message.ack` | `POST /v1/message/ack` | session | yes | 200 | none | `{HeaderRequired, KeyFromHeader, RenewOnSuccess}` |
| `message.plan` | `GET /v1/message/plan` | session | no | 200 | none (own checks) | `{HeaderForbidden, KeyNone, RenewNever}` |
| `message.delivery` | `GET /v1/message/delivery` | session or operator | no | 200 | none (visibility) | `{HeaderForbidden, KeyNone, RenewNever}` |
| `message.reconcile` | `POST /v1/message/reconcile` | session | yes | 200 | `reconcile` | `{HeaderRequired, KeyFromHeader, RenewOnSuccess}` |

Pipeline step 7 (plan "Request pipeline"): "grant check (`forbidden`, `data.capability` the
grant), then the operation's own checks." If `api` performs the `Op.Grant` check itself (read
WP01's `op` comments), do not repeat it; otherwise check `Principal.Grants` first in the handler.

### Refusals and the commit rule (plan "The refusal and result types")

Handlers return `(contract.Result, error)`; an error that `errors.As` to `*contract.Refusal` is
rendered from the catalogue, any other is `internal_error` and rolls back. **No WP07 refusal sets
`Refusal.Commit`**: only `session_expired`/`not_member` from `SessionGate.Authorize` after a due
transition, and `choice_required` from acknowledge mint guard 5, set it. In particular the
`choice_required` of a send to `role:operator` writes nothing and does **not** commit.
Prefer check-then-write so no refusal follows a write.

### Stored records you own (surfaces.md "Stored records"; schemas under `schemas/store/`)

| Family | Kind | Key parts | Record `id` | Schema |
|---|---|---|---|---|
| `messaging/messages` | Record | sequence (uint) | message id `m-...` | `messaging-messages` (`sequence`, `conversation`, `kind`, `sender`, `to`, `recipients`, `subject`, `body`, `reply_to`, `outcome`, `work_ref`, `alert`, `intent_sha256`) |
| `messaging/message_ids` | Index | message id | (index: `target` sequence, a JSON integer >= 1) | `messaging-message_ids` |
| `messaging/deliveries` | Record | delivery id | `d-...` | `messaging-deliveries` (`message`, `recipient`, `consumption`, `handover`, `effect_key`, `claim`, `claim_epoch`, `handover_lease`, `handover_epoch`, `evidence`, `external_effect`) |
| `messaging/inbox` | Index | recipient session id, sequence, delivery id | (index, no target) | `messaging-inbox`; "present while consumption is not terminal" |
| `messaging/cursors` | Record | session id | same | `messaging-cursors` (`sequence`) |

You also **register** `messaging/obligations` and `messaging/deadlines` in `Families()` (kind and
shape from `api.go`'s types and `schemas/store/`); WP08's files write their records. Field
rules (surfaces.md, quoted): "A delivery's `claim` is set by `work begin` and kept while it is
`stalled`. The `handover`, `handover_lease` and `handover_epoch` members remain `not_handed`, null
and 0 in slice 1." "`external_effect` is set only by a forced cancel." "A message's
`intent_sha256` is the digest of the keyed write that created it, equal to the digest in its
retry-key reservation. A message created by a rule, such as a stall alert ... carries null."

## Owned files

Exactly these fourteen new files (the frontmatter's `owned_files`):

- `internal/messaging/messages.go`, `internal/messaging/messages_test.go`
- `internal/messaging/deliveries.go`, `internal/messaging/deliveries_test.go`
- `internal/messaging/read.go`, `internal/messaging/read_test.go`
- `internal/messaging/ack.go`, `internal/messaging/ack_test.go`
- `internal/messaging/plan.go`, `internal/messaging/plan_test.go`
- `internal/messaging/reconcile.go`, `internal/messaging/reconcile_test.go`
- `internal/messaging/notifier.go`, `internal/messaging/notifier_test.go`

Sanctioned out-of-plan edit: **delete `internal/messaging/stub_wp07.go`** (WP01's file; record it
in the hand-off). A further file in this package is a small out-of-map edit, recorded with a
one-line rationale in the hand-off. No other edit to a WP01 file is allowed.

- Each WP owns the `_test.go` of each source it owns. `internal/messaging/helpers_test.go` (temp
  store, fakes of `Members`, `Eligibility`, `StallHook`) and `internal/messaging/api.go` are
  WP01's and frozen: use them, never edit them. If a fake lacks a behaviour you need, build a
  local fake type inside your own `_test.go`.
- Split: `messages.go` (records, sequence, `publish`, `PublishAlert`, message views, the
  families function with every messaging family's shape); `deliveries.go` (delivery records, effect key, inbox index,
  delivery views); `read.go`, `ack.go` (incl. cursors), `plan.go`, `reconcile.go`, `notifier.go`;
  send and reply handlers in `messages.go`.

**Read but do not edit:** `internal/messaging/api.go`, `stub_wp08.go`, `helpers_test.go`;
`internal/core/*`; `internal/api/op/*`; `internal/contract/*`; `internal/storage/*`;
`internal/api/wire.go`; `docs/design/slice-1-contracts/{surfaces.md,catalogue.json,schemas/,vectors/messaging.json,vectors/work.json,contract-tests.md}`;
this mission's `plan.md`, `spec.md`, `research.md`, `data-model.md`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP07-specific:

- This WP changes nothing under `docs/design/`.
- Never import `membership`, `roster`, `manager`, `status` or `api`; reach them only through the
  consumer interfaces in `messaging/api.go` (`TestImportGraph` enforces this).
- No transaction is held across a wait: the `Notifier` is used outside any transaction, and
  `Broadcast` is never called inside one (plan "Long poll").

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP07 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

## Open points to confirm with the orchestrator before coding

Settled by the orchestrator (2026-11-29), no longer open:

- **Unknown vs vacant role**: check `Policy.Role` first (not in the policy: `recipient_unknown`
  at `/to/<i>`), then `Members.LiveInRole` (empty, after excluding the sender, for a known role:
  `role_vacant`). `LiveInRole` refuses nothing.
- **Who calls `Broadcast`**: `api` after every committed request (committing refusals included),
  and the Sweeper after each deadline-instant transaction commits, through manager's
  `Broadcaster` interface that WP01 wires in `wire.go`. Startup catch-up needs none. You call it
  nowhere; keep it cheap, goroutine-safe and harmless when spurious.
- **Reconcile and obligations**: you register `messaging/obligations` from the start (type frozen
  in `api.go`). `reconcile.go` reads the record by key `[request id, assignee session id]` and
  uses its `state`; WP08 writes it. Tests write an obligation record directly through the
  registered family.

1. **`last_change` for alert writes.** `Tx.Change` sets the `last_change` for the next record
   writes. `PublishAlert` must write its message and delivery with `{"by": "rule", "name":
   <event rule>, "actor": null}` while the surrounding request transaction is a command. Set the
   rule change for the alert writes and restore the previous change afterwards if WP03's API lets
   you read it back; if it does not, report (publication runs last, through `OnCommitting` or
   `PublishPending`, so no handler write follows it).

## Subtasks

### Subtask T040: message records, sequence, `message_ids`, internal `publish`

**Purpose.** The single writer of messages and deliveries, with the frozen signature WP08 calls.

**Steps.**
1. Families (your families function behind `Families()`): the five in the table above plus
   WP08's `messaging/obligations` and `messaging/deadlines`, each with its `Record`/`Index` kind
   and a Go shape literal for strict reopen, using the record types frozen in `api.go`.
2. Next sequence: one store-wide sequence starting at 1 (surfaces.md: "the message (next
   store-wide sequence)"). Find the highest key in `messaging/messages` (keys are 8-byte
   big-endian, so key order is sequence order) with the existing `Scan`/`ScanTo` and add 1. Slice
   volume makes a scan acceptable. Do not add a storage method; if one is missing, report.
3. `publish(tx, m core.NewMessage) (core.Published, error)`: allocate the message id (`m-` plus 26
   lowercase alphanumerics, with WP01's `contract` id helper), write the message with
   `PutRecord(messages, [seq])`, then `PutIndex(message_ids, [id], seq)` (unsigned integer target,
   written as a JSON integer: plan "Store transaction model", round 2 #1). Then, per recipient in
   order with duplicates removed: a delivery (`d-` id) and its inbox entry (T041 step 6).
   `recipients` on the message is that deduplicated list; `to` is the addresses as sent.
4. Message fields: `conversation` the project; `sender` `{"kind": "session", "agent", "session",
   "role"}` or the system sender `{"kind": "system", "component": "manager"}`; `subject` null when
   absent; `reply_to`, `outcome`, `work_ref` (opaque string, stored and returned unchanged: FR-020,
   C-005), `alert` null except for alerts; `intent_sha256` from the request
   (`contract.IntentSHA256(op, body)`, the same digest the reservation holds) or null for a rule.
5. `PublishAlert(tx, project, to, ev core.AlertEvent, at)` (surfaces.md "Stall alerts"): kind
   `alert`, system sender, `to` `[<lead session>]`, one delivery, `alert` `{rule, delivery,
   request, episode}`, `intent_sha256` null, subject and body exactly from the table:
   `not_begun`: `Work not begun` / `Assigned work has not been begun within the stall window.`;
   `delivery_stalled`: `Stalled delivery` / `A work delivery stalled because its holder lost live
   authority. Let the assignee resume or finish it, reconcile it, or cancel the work.` Returns the
   message id. Recipient resolution (live lead at `at`) is the manager's, not yours.
6. Views: `message_view` (`id`, `sequence`, `conversation`, `kind`, `sender`, `to`, `subject`,
   `body`, `reply_to`, `outcome`, `work_ref`, `alert`, `created_at`) and `message_header` (the same
   without `subject` and `body`), as unexported helpers WP08 can reuse.

**Files.** `messages.go`, `messages_test.go`.

**Validation.** Two publishes give sequences 1 and 2; `message_ids` bytes equal exactly
`{"schema_version":1,"target":1}`; a duplicate recipient yields one delivery; an arbitrary
`work_ref` (including unicode and JSON-looking text) round-trips byte-for-byte (FR-020 paired
positive control); an alert carries `intent_sha256` null and the exact subject and body; strict
reopen of the store after a first publish succeeds (shape conformance below).

**Edge cases.** Sequence after a restart continues from the stored maximum, never from memory.

### Subtask T041: `message.send` and `message.reply`

**Purpose.** The two discussion writes, with recipient resolution and kind rules.

**Steps (`message.send`, in this order; surfaces.md "Messages").**
1. Grant `send` (`forbidden`, `data.capability` `send`; `msg-forbidden`).
2. Membership expectation: body `session` and `project` must equal the caller's session id and
   its project (`Members.Session`), else `not_member` (403) `data` `{"reason":
   "membership_changed"}`, before the kind rule and before any `to` entry; nothing written
   (`msg-send-membership-switch`).
3. Kind rule: `question`, `progress`, `blocker` accepted; `blocked` stored as `blocker` with
   warning `kind_synonym` (`msg-synonym`); `request` is `request_invalid` `data` `{"pointer":
   "/kind", "reason": "kind_not_allowed", "valid_kinds": ["question", "progress", "blocker"]}`
   with command `agent-bus work assign`; `reply` and `response` the same with command `agent-bus
   message reply`; `note`, `proposal`, `decision`, `alert`, `instruction_changed` the same with
   command null (`msg-kind-request`, `msg-kind-reply`, `msg-kind-program`). Kinds outside the
   schema list are the decoder's (`/kind`, `format`). Set `Op.Warnings` so a replay rebuilds
   `kind_synonym` from the same body.
4. Resolve each `to` entry in order (at most 32), inside the sender's own project only:
   `role:operator` is reserved: `choice_required` (409) `data` `{"pointer": "/to/<i>",
   "choices": [{"number": 1, "label": "Ask the operator directly; the bus has no verified route
   to a human in slice 1", "command": null, "approver": "operator"}]}`, nothing written, no commit
   (`msg-operator-handoff`). `role:<role>`: `Policy.Role(tx, project, role)` not ok is
   `recipient_unknown`, `data.pointer` `/to/<i>`; otherwise `Members.LiveInRole`, and an empty
   result once the sender is excluded is `role_vacant`; else those sessions (`msg-role`). A session id: the caller's own `request_invalid`
   (pointer `/to/<i>`, reason `self_address`; `msg-self`); unknown, other project, `left` or
   `retired` `recipient_unknown` (`msg-recipient-unknown`, `msg-recipient-project-scope`); a
   `gone` session still receives.
5. `publish` with role expansions by session id, duplicates removed, in `to` order.
6. Deliveries (shared with WP08, in `deliveries.go`): `consumption` `pending`, `handover`
   `not_handed`, `claim` null, `claim_epoch` 0, `handover_lease` null, `handover_epoch` 0,
   `evidence` `[]`, `external_effect` null, `effect_key` = hex SHA-256 of the RFC 8785 form of
   `["handover", <delivery id>]` (`contract.Canonical`). Inbox entry key `[recipient, sequence,
   delivery id]`, `PutIndex` with nil target.
7. `data`: `{"message": <message_view>, "deliveries": [{"id", "recipient"}]}`, `ok` 201.

**Steps (`message.reply`).** Grant `respond` (`msg-reply-no-respond`). `reply_to` must name a
message the caller holds a delivery of (else `reply_target_invalid`, command null;
`msg-reply-not-addressed`); a work request (kind `request`) is `reply_target_invalid` with command
`agent-bus work finish` (`msg-reply-work`); an alert is `reply_target_invalid`, command null. The
reply: kind `reply`, `to` `[<original sender's session>]`, `subject` null, one delivery; it closes
nothing (`msg-reply`). Same `data` shape, 201.

**Files.** `messages.go`, `deliveries.go` and tests.

**Validation.** One test per vector named above through the handler with the `Members` and `Policy` fakes (local ones if `helpers_test.go` lacks them),
asserting code, `data`, command and that refused sends leave generation unchanged; `msg-reorder`
(a reordered `to` is the same intent) holds because the digest is `contract.IntentSHA256`'s, so
test only that you pass it through.

### Subtask T042: `message.read`, `Notifier`, `Op.Wait`

**Purpose.** The inbox read and the wake-up channel for the long poll.

**Steps.**
1. Query (all strings, decoded by the shape): `kind` (enum), `limit` (default 50, 1 to 200),
   `wait_seconds` (0 to 60), `after` (a sequence). Bounds per the request schema
   `op.message.read.request:1`.
2. Items: scan `messaging/inbox` with prefix `[caller session]` (key order is sequence order),
   keep deliveries whose consumption is `pending`, `leased` or `stalled`, apply `kind`, keep only
   message sequence > `after`, take `limit`, set `more` if another match exists. Each item
   `{"delivery": {"id", "consumption", "handover"}, "message": <message_view>}`. `cursor` is the
   caller's cursor record's `sequence`, 0 when unset. `scope`: origin, project, session (set what
   `contract.Result.Scope` needs for a GET).
3. Reading changes no delivery, cursor or message. Renewal is `api`'s (at authorization); the
   handler writes nothing, so it is safe to run again on every long-poll re-read.
4. `Op.Wait` returns `wait_seconds` as a `time.Duration` (0 when absent).
5. `Notifier` (as WP01 declared it; plan "Long poll"): a generation counter and a channel.
   Subscribe returns the current generation and a channel that is closed by the next
   `Broadcast`; `Broadcast` closes the current channel, increments the generation and installs a
   new one. A subscriber whose generation is older than the current one must see an
   already-closed channel, so a commit racing a subscription is never lost. Goroutine-safe
   (`sync.Mutex`); no goroutine leaks; nothing persisted (data-model "In-memory state").
   `Broadcast()` takes no arguments and returns nothing, so `Notifier` satisfies manager's
   `Broadcaster`; `api` and the Sweeper call it after their commits, never you.

**Files.** `read.go`, `notifier.go` and tests.

**Validation.** `msg-filtered-read`: a `kind` filter returns only matches and leaves the others
pending and readable; `msg-read-pages`: paging with `after` reaches a later delivery while earlier
ones stay pending; `msg-limit`: `limit` and `more`; `msg-send-read-ack`: read returns the item and
changes nothing (generation unchanged). Notifier: subscribe then broadcast closes; broadcast then
subscribe gives an open channel; an old-generation subscription after a broadcast is closed; 100
concurrent subscribers and broadcasters under `-race` (run `go test -race ./internal/messaging/`
locally if the toolchain supports it on your OS).

**Edge cases.** `msg-wait-empty` and `msg-held-read` are answered by WP10's loop; your read must
return `ok` with empty `items` when nothing matches, and must not fail for a session with no
inbox entries.

### Subtask T043: `message.ack`, cursors, inbox removal

**Steps (surfaces.md, quoted).** "Every named delivery must be the caller's: an unknown or another
session's delivery is `not_found`, and nothing changes. A work request is `state_conflict` with
command `agent-bus work begin`. Each `pending` delivery becomes `acknowledged` (`applied`); an
already acknowledged one is `kept`. `cursor`, when given, raises the caller's cursor and never
lowers it. `unchanged` when nothing was applied and the cursor did not rise. `effects` are `{kind:
"delivery", target: <delivery id>, result}` in request order."

1. Validate every named delivery first (all-or-nothing): any `not_found` or work-request
   `state_conflict` refuses before any write (`msg-ack-other`, `msg-ack-work`).
2. `pending` → `acknowledged`, `PutRecord` the delivery, **delete its inbox entry** (acknowledged
   is terminal). A delivery in `leased` or `stalled` can only be a work delivery (already refused).
3. Cursor: write `messaging/cursors` only when the new value is greater than the stored one.
4. `data` `{"effects": [...], "cursor": <current cursor>}`; code `ok` or `unchanged`.

**Files.** `ack.go`, `ack_test.go`.

**Validation.** Cursor never lowered (ack with 5, then 3: stays 5, second call `unchanged` with
nothing written and generation unchanged); a repeated id in one request (if the shape allows it)
gives `applied` then `kept`; an acked delivery no longer appears in `message.read`.

### Subtask T044: `message.plan` and `message.delivery`

**`message.plan` (surfaces.md, quoted mapping).** `assign_work` `request` `agent-bus work
assign`; `finish_work` `reply` `agent-bus work finish`; `ask` `question` `agent-bus message send`;
`report_progress` `progress` `agent-bus message send`; `report_blocker` `blocker` `agent-bus
message send`; `reply_discussion` `reply` `agent-bus message reply`. `data` `{"intent", "kind",
"command", "scope_kind": "project"}`. "`assign_work` from a session that is not the project's lead
is `forbidden` with `data.capability` `lead`", and an intent needing a grant the caller's role
lacks (`work` for `finish_work`, `send` for the three send intents, `respond` for
`reply_discussion`) is `forbidden` naming that grant. Any other intent is `request_invalid` `data`
`{"pointer": "/intent", "reason": "unknown_intent", "valid_intents": [the six, in this order]}`.
Lead = the caller's session role is `lead` (`Members.Session`). Test: `msg-plan`.

**`message.delivery` (surfaces.md).** Query `message` (id). Deliveries in creation order. Visible
to: the sender; the operator; sessions with grant `roster` **in the message's own project** (all
deliveries); a recipient (only its own). Anyone else, or an unknown message, is `not_found`
(`msg-delivery-hidden`, `msg-delivery-other-project`).
- A **party** (the sender for every delivery, or the recipient for its own) gets the full
  `message_view` and the full `delivery_detail` (party branch: `id`, `message`, `recipient`,
  `consumption`, `handover`, `claim_epoch`, `handover_epoch`, `effect_key`, `evidence`,
  `external_effect`, `updated_at`).
- A **nonparty** for a visible delivery gets the nonparty branch, which omits `evidence` and its
  notes. The operator and a roster reader who is neither sender nor recipient get the
  `message_header` (no `subject`, no `body`) (`msg-delivery-party-view`,
  `msg-delivery-nonparty-evidence`).
- "A party's departure (leave, removal, retirement or `gone`) changes no visibility. A recipient
  still gets the full message of its delivery at any consumption state" (`msg-reply-after-leave`):
  decide party status by stored ids, never by the party's current session state.
- `scope`: origin, project.

**Files.** `plan.go`, `deliveries.go` (views) and tests.

**Validation.** Table tests for every intent and grant combination; party, nonparty roster
reader, operator, other-project roster reader (`not_found`) and stranger views; a JSON test that
the nonparty delivery has no `evidence` member at all.

### Subtask T045: `message.reconcile`; shape conformance; tests

**Steps (surfaces.md, in order).**
1. Grant `reconcile` (else `forbidden`, `data.capability` `reconcile`).
2. Delivery exists (else `not_found`).
3. The caller is the delivery's recipient or the lead of the delivery's own project (else
   `forbidden`, `data` null).
4. `facet` is `consumption` (other values are the decoder's). Only `safe_to_retry` is in the
   table; required state: consumption `stalled` and the obligation record (key `[request id,
   assignee session id]`) in state `open`; any
   other state or outcome is `state_conflict`, changing nothing.
5. Evidence: `holder_no_effect` only from the holder's conversation (the caller's session equals
   `claim.holder`); `destination_absent` with the delivery's `effect_key`; `destination_idempotent`
   with the `effect_key` **and** a `reference`, from either caller. Missing key, another key or
   the wrong kind is `state_conflict` ("bare `destination_idempotent` is never enough").
6. Accepted: append the evidence item to `evidence`, consumption `pending`, claim null,
   `claim_epoch` kept (the `work-reconcile` vector expects `claim_epoch` 1), same delivery id; the
   inbox entry stays (stalled was already non-terminal). `data` `{"delivery":
   <delivery_detail, party view>}`.

Vectors: `work-reconcile`, `work-reconcile-destination` (`vectors/work.json`), and
`msg-delivery-nonparty-evidence` for the evidence view.

**Shape conformance.** In each `_test.go`, `shapetest.AssertMatches(t, shape, schemaID)` for:
`op.message.{send,reply,read,ack,plan,delivery,reconcile}.request:1` and the store families
`store.messaging.{messages,message_ids,deliveries,inbox,cursors,obligations,deadlines}:1` (use the exact schema ids
from the files' `$id`).

**Files.** `reconcile.go`, `reconcile_test.go`.

**Validation.** Each refusal path in step order; accepted holder evidence; destination evidence
with and without key and reference; a refused reconcile leaves generation unchanged.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/messaging/...
```

The WP-specific run must cover, as the plan's WP07 row requires: the filtered read, the cursor
never lowered, and the nonparty view omitting evidence; plus shape conformance and the
`work_ref` round trip. `stub_wp08.go` still compiles beside your files (WP08 replaces it later).

## Size budget

- messaging: WP07 about 900 lines; gate 3,200 for the package; WP07 + WP08 together at most 1,800
  (plan WP07 and WP08 rows; raw lines of non-test `.go` files, including the frozen `api.go`).
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more. Exceeding about 1,000 lines for WP07 alone leaves WP08 too little room: report and
  simplify.

## Definition of Done

- `internal/messaging/stub_wp07.go` is deleted (recorded in the hand-off); every method and
  shared helper it held is implemented with its frozen signature; no `contract.ErrNotBuilt`
  remains in your files; `stub_wp08.go`, `api.go` and `helpers_test.go` are untouched.
- T040: all seven messaging families (obligations and deadlines included) with shapes; store-wide sequence from the stored maximum; `publish` with the
  frozen signature writing message, `message_ids` (integer target), deliveries and inbox entries;
  `PublishAlert` with the exact subjects and bodies and `intent_sha256` null; `work_ref` round
  trip.
- T041: send in the quoted check order (grant, membership, kind, recipients), the operator
  handoff, role and session resolution (`recipient_unknown` via `Policy.Role`, `role_vacant` via
  an empty `LiveInRole`), `kind_synonym` warning rebuilt on replay; reply targets.
- T042: read with `kind`, `after`, `limit`, `more`, `cursor`; writes nothing; `Op.Wait`; Notifier
  generation semantics tested, race-free.
- T043: ack all-or-nothing, `applied`/`kept`, inbox entry removed, cursor never lowered,
  `unchanged`.
- T044: plan mapping, lead and grant refusals, unknown intent; delivery visibility, party and
  nonparty views, header for nonparties, departure changes nothing.
- T045: reconcile refusal order, evidence rules, accepted requeue; shape conformance for every
  request and store schema listed.
- No refusal sets `Refusal.Commit`. Open point 1 settled with the orchestrator and noted in the
  hand-in.
- Common acceptance and the WP command pass; the measured size is reported.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| WP08 needs `publish` or delivery helpers to behave differently | The signature is frozen; keep record writing in `publish` and delivery creation in `deliveries.go` so WP08 only adds work fields (`outcome`, `work_ref`, claims) |
| Unknown and vacant roles conflated | `Policy.Role` first, then `LiveInRole`; one test each; never read membership's or governance's buckets |
| A lost wake-up in the Notifier (commit races subscribe) | Generation comparison on subscribe; dedicated test |
| Nonparty view leaks evidence or the body | Separate view builders per branch; JSON tests assert absent members |
| A refused send writes (for example a partial delivery set) | Resolve every `to` entry before `publish`; tests assert generation unchanged after each refusal |
| Sequence computed from memory diverges after restart | Always derive from the stored maximum in the transaction |
| Fakes hide integration faults | Follow surfaces.md literally; WP13's vector run returns product failures to this WP |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it is
likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:

1. Only the fourteen owned files changed plus the sanctioned `stub_wp07.go` deletion; `api.go`,
   `stub_wp08.go`, `helpers_test.go` untouched; no import of `membership`, `roster`, `manager`,
   `status` or `api`; `Families()` registers all seven messaging families.
2. `publish` has exactly the frozen signature and is the only creator of messages and deliveries;
   `message_ids` target is a JSON integer; deliveries carry the slice-1 handover defaults and the
   effect key over `["handover", <id>]`.
3. Send check order: grant, membership expectation, kind rule, then recipients; the operator
   handoff and every refusal write nothing and none sets `Commit`.
4. Read writes nothing and is deterministic for repeated long-poll re-reads; `after` is a page
   token only.
5. Ack: all-or-nothing validation, inbox entry removed on acknowledge, cursor never lowered.
6. Delivery visibility and the nonparty branch (no `evidence`), header for the operator and
   nonparty roster readers; party status by stored ids.
7. Reconcile order and evidence rules, `claim_epoch` kept on requeue.
8. Notifier: no lost wake-up, no goroutine leak, `Broadcast` never inside a transaction.
9. `recipient_unknown` (via `Policy.Role`) and `role_vacant` (empty `LiveInRole`) are distinct;
   how open point 1 was settled, and that the orchestrator agreed.
10. Measured size reported from `TestSizeGate`; WP07 leaves room for WP08 under 1,800.
