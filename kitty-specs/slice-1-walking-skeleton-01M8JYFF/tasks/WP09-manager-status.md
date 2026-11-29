---
work_package_id: WP09
title: Manager (alerts, sweeper, scheduler, catch-up) and status (observations, readiness)
dependencies:
- WP03
requirement_refs:
- FR-005
- FR-011
- FR-012
- FR-017
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: fc62cd069b038d8b703c67510e5e32789f56043e
created_at: '2026-11-29T09:32:33.207878+00:00'
subtasks:
- T052
- T053
- T054
- T055
- T056
- T057
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/manager/alerts.go
- internal/manager/alerts_test.go
- internal/manager/publish.go
- internal/manager/publish_test.go
- internal/manager/sweeper.go
- internal/manager/sweeper_test.go
- internal/manager/catchup.go
- internal/manager/catchup_test.go
- internal/status/observations.go
- internal/status/observations_test.go
- internal/status/readiness.go
- internal/status/readiness_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/manager/alerts.go
- internal/manager/alerts_test.go
- internal/manager/publish.go
- internal/manager/publish_test.go
- internal/manager/sweeper.go
- internal/manager/sweeper_test.go
- internal/manager/catchup.go
- internal/manager/catchup_test.go
- internal/status/observations.go
- internal/status/observations_test.go
- internal/status/readiness.go
- internal/status/readiness_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP09 - Manager (alerts, sweeper, scheduler, catch-up) and status (observations, readiness)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the two small server components that own time-driven behaviour and wake evidence:
`internal/manager` (stall-alert records and episodes, deferred alert publication to the lead live
at the transition time, lead-arrival publication, the rule sweeper by deadline instant behind the
`Scheduler` seam, and the startup catch-up) and `internal/status` (`observation.report`, the
readiness view with freshness, `LastNotified` and `Readiness`). Delete both `stub_wp09.go` files.

## Context

**Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
I-15); treat its `api.go` files as frozen. WP03
(storage) is merged, so `storage.Create`, `Update`/`View`, owner-bound handles, `PutRecord`,
`Scan`/`ScanTo`, `Tx.Now`/`SetNow`/`Change` and `Tx.OnCommitting` are real.

**Who depends on this WP.**
- `membership` (WP05, WP06) calls `LeadHook.LeadArrived` (mint in the lead role, continuity rejoin
  of a gone lead) and `Notifications.LastNotified` (session views' `last_notified_at`).
- `messaging` (WP08) calls `StallHook.Stalled` with `core.RuleDeliveryStalled` from `StallHeldBy`
  (every leased delivery a departure or expiry stalls) and with `core.RuleNotBegun` from its
  `not_begun` `Apply`.
- `roster` (WP08) calls `Readiness.Readiness` for the `wake_*` eligibility reasons.
- `api` (WP10) calls the startup catch-up inside `api.Run`'s startup transaction and mounts
  `status.Ops()` (`observation.report`).
- WP13 and WP15 run the vectors; any product failure there comes back to this WP.

**Interfaces you consume** (declared in `manager/api.go` by WP01; types from `internal/core`;
every method takes `*storage.Tx` first and returns `error` last; fakes are in the frozen
`helpers_test.go`). Copied from plan "Cross-component interfaces":

| Interface | Methods | Satisfied by |
|---|---|---|
| `Publisher` | `PublishAlert(tx, project, to string, core.AlertEvent, at) (messageID, error)`; `DeliveryState(tx, deliveryID) (core.DeliveryState, error)`: `Consumption`, `Episode` ("so an alert is open only when its episode equals the current one", round 2 #9), `Project` and `Request` (the request message id) (D3.2) | `messaging.Service` (WP07 `PublishAlert`, WP08 `DeliveryState`) |
| `Leads` | `LiveLeadAt(tx, project, at) (sessionID string, ok bool, error)`: "live means state `idle`/`working` **and** `lease_deadline > at`" (round 1 #9) | `membership.Service` (WP06) |
| `RuleSource` x2 | `Due(tx, upTo) ([]core.Due, error)`; `Apply(tx, core.Due)` (membership: `session_lease`, `retirement`, `intent_deadline`; messaging: `not_begun`) | `membership`, `messaging` |
| `Scheduler` (seam) | `Ticks(ctx) <-chan time.Time`, with `platform.Clock` | `manager.Ticker` (250 ms), yours |
| `Broadcaster` | `Broadcast()`, passed to the Sweeper's constructor; WP01 wires it in `wire.go` (D3.6) | `messaging.Notifier` (WP07) |

`status` consumes no peer interface.

**Interfaces you implement** (declared in the consumer packages):

| Consumer | Interface | Method |
|---|---|---|
| `membership` | `LeadHook` | `LeadArrived(tx, project, sessionID, at)` |
| `messaging` | `StallHook` | `Stalled(tx, ref core.DeliveryRef, rule string, at time.Time) error`, `rule` = `core.RuleDeliveryStalled` or `core.RuleNotBegun` (D3.2) |
| `membership` | `Notifications` | `LastNotified(tx, sessionID) (*time.Time, error)` ("the accepted `wake_notification` observation's `received_at`", round 1 #10) |
| `roster` | `Readiness` | `Readiness(tx, sessionID, now) (core.ReadinessView, error)` |

Plus `manager.PublishPending(tx, at)`, the `Sweeper`, `Ticker` and the startup catch-up function,
with the exact names and signatures WP01 froze in `manager/api.go` and `stub_wp09.go`. Shared
types: `core.DeliveryRef` (id, message id, sequence, recipient session, request id or null,
project), `core.DeliveryState` (consumption, episode, project, request), `core.AlertEvent` (rule, delivery, request, episode),
`core.ReadinessView`, `core.Due` (deadline, rule, subject, owner), rule-name constants
(`session_lease`, `retirement`, `intent_deadline`, `not_begun`, `delivery_stalled`,
`session_lease_floor`, `holder_gone`) and the frozen equal-deadline order function. Use the core
order function; never re-implement the order.

**Key plan decisions, quoted** (plan "Expiry, rule sweeps and the restart floor"):

- "**Alert publication is deferred to the end of the transaction** (round 1 #9). `Stalled` records
  the alert episode (`manager/alerts`, `message` null) and queues it on the transaction
  (`Tx.OnCommitting(fn)`, a storage hook run once, last, before commit, on request paths; the
  sweeper and the startup catch-up instead call `manager.PublishPending(tx, at)` explicitly
  **after each deadline instant**, so during startup each missed deadline's alerts are resolved
  and published at that deadline, before the restart floor moves any lease; round 2 #9). The
  publication resolves the recipient with `Leads.LiveLeadAt(tx, project, at)`, where `at` is the
  transition time and a lead whose `lease_deadline <= at` is not live, and publishes through
  `Publisher.PublishAlert`; with no live lead the alert stays undelivered. So a lead whose lease
  falls due at the same instant never receives the alert, whichever subject is visited first, and
  N1's single transaction is kept."
- "**Sweeper** (`manager.Sweeper`): on each `Scheduler` tick, collect due entries from both
  `RuleSource`s and group them by deadline instant. Each instant is one write transaction that
  applies its entries in the frozen order (`session_lease`, `retirement`, `not_begun`,
  `delivery_stalled`, then subject id; `intent_deadline` after them, D-10), re-checking each entry
  still exists, then runs the end-of-transaction publication. The transition time is the
  deadline. The 250 ms ticker meets 'within 1 s'." (Research D-09 still says "each in its own
  transaction"; the round 1 text above and D-16 override it: one transaction per instant.)
- "**Lead arrival.** `LeadArrived` ... publishes every undelivered alert of the project whose
  episode is still open, checked with `Publisher.DeliveryState` (the delivery is still in the
  alert's condition). Test: lead and worker expire at one instant (restart floor), the alert stays
  undelivered, a successor lead joins and receives it."
- "**`not_begun`.** Applies only while the delivery is still `pending` and the assignee live;
  raises one alert per episode." (The condition check is messaging's `Apply`, WP08.)
- "**Startup.** `api.Run` opens the store, then one `Update` at R (sampled after the transaction
  is acquired): catch-up of every due rule except `session_lease`, each at **its missed deadline**
  as the transition time, in deadline order and the frozen equal-deadline order (a `gone` session
  retires if its retirement passed); then `membership.RestartFloor(tx, R)` ... Only after that
  commit does the server listen and `health.ready` answer." Your catch-up function does the first
  half; `api.Run` (WP10) calls it and then `RestartFloor` in the same transaction.
- **N1** (confirmed by the lead 2026-11-29; FR-017): "A request-time expiry raises its
  `delivery_stalled` alerts in the refused request's transaction through the shared transition
  function." The refusals that commit are only `session_expired`/`not_member` from
  `SessionGate.Authorize` after a due transition and `choice_required` from acknowledge mint guard
  5 (`Refusal.Commit`; plan "The refusal and result types"). WP03's `OnCommitting` runs on those
  committing refusals too, so your hook covers N1. None of your own code returns a committing
  refusal.

**Contract rules, quoted** (surfaces.md "Stall alerts"): "The manager raises an alert as one
message of kind `alert` from the system sender ..., `to` the project's **lead** (the live session
in the role `lead`), one delivery, with the `alert` event (`rule`, `delivery`, `request`,
`episode`). ... **No live lead:** the alert record is kept undelivered (`manager/alerts` with
`message` null); when a session is minted in the lead role, **or a `gone` session in the lead role
rejoins with continuity** ..., every undelivered alert whose episode is still open is published to
it in that transaction ... One alert per rule and delivery per episode; an episode ends when the
delivery leaves the condition, and the next episode's number is the previous one plus 1." Rules:
`not_begun` (delivery still `pending` the stall window after its request, assignee live) and
`delivery_stalled` (delivery becomes `stalled`). `handover_uncertain` is never raised. "Alerts
never assign, reassign or change any other record." The message itself (subject, body, system
sender, `intent_sha256` null) is built by messaging's `PublishAlert` (WP07); you pass the event.

surfaces.md "Expiry, rules and timing": rules due at the same instant apply in the order above;
"The order is independent of the deadline keys' byte order, which sorts rule names
alphabetically." "Freshness. A wake readiness observation is fresh while the server time is
before its `received_at` plus three times its `interval_seconds`. No fresh observation reads as
stale or unknown, never as `not_ready`."

surfaces.md "Observations" (`observation.report`, session bearer, grant `observe`, keyed by
`observation_id` in the caller's scope): "`wake_readiness`, value `ready` or `not_ready`: stored
(`applied: true`) only if `observed_at` is later than the stored readiness observation's for the
same session; otherwise kept only as its reservation (`applied: false`). `readiness` in the result
is the stored readiness view after the report. `wake_notification`, value `notified` ... Stored by
the same rule; it sets the session's `last_notified_at`. `readiness` in the result is the current
readiness view, or null." The operation never renews the lease.

**Stored records you own** (surfaces.md "Stored records"; schemas under
`docs/design/slice-1-contracts/schemas/store/`):

| Family | Kind | Key parts | Record `id` | Schema |
|---|---|---|---|---|
| `manager/alerts` | Record | rule (string), delivery id (string), episode (uint) | `<rule>/<delivery>/<episode>` | `store.manager.alerts:1`: `rule`, `subject` (delivery id), `episode` (>= 1), `raised_at`, `message` (null or message id) |
| `status/observations` | Record | source (session id), subject | `<source>/<subject>` | `store.status.observations:1`, `oneOf` by subject: `wake_readiness`, `wake_notification` (`source`, `subject`, `observation_id`, `observed_at`, `received_at`, `interval_seconds`, `value`, `content_sha256`) and `seat_report` (slice 4, never written, but strict reopen must decode it) |
| `status/counters` | Record | name | name | `store.status.counters:1`; reserved for slice 5, never written |

"An observation's `content_sha256` is the SHA-256 of the RFC 8785 form of the request body that
produced it" (`contract.Canonical`). Common fields (`schema_version`, `id`, `revision`,
`generation`, `created_at`, `updated_at`, `last_change`) are stamped by `PutRecord`; you set
`last_change` with `Tx.Change` before writing.

**Stub convention** (plan "Stub convention"): WP01 wrote `manager/api.go` and `status/api.go`
(frozen) and one `stub_wp09.go` in each package holding exactly your methods, each returning
`contract.ErrNotBuilt` (manager: `LeadArrived`, `Stalled`, `PublishPending`, Sweeper, `Ticker`,
startup catch-up; status: `LastNotified`, `Readiness`, op `observation.report`). Ownership is
disjoint (D1): WP01 owns both stubs; deleting them is a sanctioned out-of-plan edit (spec-kitty
may print ACTIVE_WP_SCOPE_VIOLATION), recorded in the hand-in. A change to a frozen `api.go` or
`helpers_test.go` (or any other WP's file) is an interface amendment: STOP and report to the
orchestrator, who approves and records it here. Never edit it unilaterally.

### Resolved points (orchestrator decision D3, frozen by WP01)

1. **Broadcast after sweep commits.** The Sweeper's constructor takes a `Broadcaster`
   (`Broadcast()`, satisfied by `messaging.Notifier`; WP01 wires it in `wire.go`). The Sweeper
   calls `Broadcast()` after each deadline-instant transaction commits, never inside it. Alerts
   published inside a request (the `OnCommitting` path) are broadcast by the api pipeline after
   that request's commit (committing refusals included); catch-up runs before listening and needs
   none.
2. **`not_begun` reaches the manager through `Stalled`.** `Stalled(tx, ref, rule, at)` names the
   rule: `core.RuleDeliveryStalled` from `StallHeldBy`, `core.RuleNotBegun` from messaging's
   `Apply` (which decides whether `not_begun` holds). Record one episode per (delivery, rule,
   episode). No derivation from consumption.
3. **Project and request of an undelivered alert.** `core.DeliveryState` carries `Project` and
   `Request`, filled by WP08. `LeadArrived` selects the project's undelivered alerts with
   `DeliveryState.Project`, and a later publication fills `AlertEvent.request` from
   `DeliveryState.Request`. Nothing is kept in memory; undelivered alerts survive a restart
   (`work-successor-lead`, `lx-restart-floor`).

If WP01's `api.go` or `core` lacks any of these, STOP and report. Any other point you find goes to
the orchestrator before coding.

## Owned files

Exactly the frontmatter `owned_files`, all of which you create (each `_test.go` is yours):

- `internal/manager/alerts.go` (record shape, family, episodes, `Stalled`, queue),
  `publish.go` (`PublishPending`, `LeadArrived`), `sweeper.go` (Sweeper, `Ticker`),
  `catchup.go` (startup catch-up), with `alerts_test.go`, `publish_test.go`, `sweeper_test.go`,
  `catchup_test.go`.
- `internal/status/observations.go` (shapes, families, `observation.report`), `readiness.go`
  (readiness view, freshness, `Readiness`, `LastNotified`), with `observations_test.go`,
  `readiness_test.go`.
- **Sanctioned deletions** (D1): `internal/manager/stub_wp09.go` and
  `internal/status/stub_wp09.go`, WP01's files; record both in the hand-in. Each package's
  `api.go` and `helpers_test.go` are WP01's and frozen. A needed extra file in your own package is
  a small out-of-map edit, recorded with a one-line rationale in the hand-in.

**Read but do not edit:** every other package (notably `internal/core`, `internal/api/op`,
`internal/storage`, `internal/contract`, `internal/membership`, `internal/messaging`),
`internal/api/wire.go`, `docs/design/**` (notably `slice-1-contracts/surfaces.md`, `schemas/**`,
`vectors/lease-expiry.json`, `vectors/observation.json`, `vectors/work.json`), and the mission's
`kitty-specs/` files.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP09 additions:

- This WP changes nothing under `docs/design/`.
- `manager` and `status` import only `core`, `storage`, `contract`, `platform` and `api/op`
  (`TestImportGraph`). Never import `membership`, `messaging`, `roster` or `api`; reach them only
  through the consumer interfaces above.
- Never read or write another owner's bucket; only `owned.In(tx)`.
- No transaction is held across a wait: the sweeper waits for ticks outside any transaction.
- Tests use real temp bbolt stores (the frozen temp-store helper) and the frozen fakes; no
  network, no sleeps longer than a few hundred milliseconds (drive time with a fake clock and a
  fake `Scheduler`).

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP09 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

### Subtask T052: manager/alerts records and episodes; `Stalled`

**Purpose**: record one alert per rule, delivery and episode, with `message` null until
published, and queue it for the end-of-transaction publication (plan "Expiry", round 1 #9).

**Steps**:
1. Declare the `manager/alerts` family (`Record`) with a Go shape literal matching
   `urn:agent-bus:contract:store.manager.alerts:1` (members in schema order; `rule` enum
   `delivery_stalled`, `handover_uncertain`, `not_begun`; `episode` integer >= 1; `message`
   nullable message id). `Families()` returns it through the per-WP function the frozen `api.go`
   calls.
2. `Stalled(tx, ref, rule, at)`:
   - read `Publisher.DeliveryState(tx, ref.ID)` for the current episode; `rule` is the caller's;
   - key `[rule, ref.ID, episode]`; if a record exists, do nothing (one alert per episode, also
     when `Stalled` is called twice in one transaction or across a replayed path);
   - otherwise write the record: `rule`, `subject` = delivery id, `episode`, `raised_at` = `at`
     (the transition time, not `Tx.Now`), `message` null, `last_change`
     `{"by": "rule", "name": <rule>, "actor": null}` via `Tx.Change`;
   - queue the alert for publication (T053) with its `at`, project and request (from `ref`).
3. `last_change` discipline: `Stalled` runs in the middle of another owner's transition
   (membership's `expireLease` -> messaging's `StallHeldBy` -> you). If WP03's `Tx` lets you read
   the current change, save it, set yours for the alert write, and restore it. If it does not,
   you may instead keep the alert in the queue only and write the record at publication time
   (still in the same transaction, before commit, with `message` set or null): observable
   behaviour is identical. Choose one and note it in the hand-in.
4. The queue (one writer at a time is guaranteed by bbolt, but a rolled-back transaction must
   leave nothing behind): keep it per transaction, for example a small map keyed by `*storage.Tx`
   guarded by a mutex, or a closure captured by the `OnCommitting` registration. A queue tagged
   with a transaction that never committed must never be published by a later transaction; clear
   stale entries when a new transaction is first seen. Register at most one `OnCommitting` hook
   per transaction, and only when the transaction is not a sweep or catch-up transaction (those
   call `PublishPending` explicitly; T054, T055). Mark sweep/catch-up transactions inside your own
   code before applying their entries.

**Files**: `internal/manager/alerts.go`, `alerts_test.go`.

**Validation**:
- shape conformance: `shapetest.AssertMatches(t, alertShape, "urn:agent-bus:contract:store.manager.alerts:1")`;
- two `Stalled` calls for one delivery and episode leave exactly one record; a later episode
  (fake `DeliveryState` episode + 1) adds a second record `<rule>/<delivery>/2`;
- **N1 / FR-017**: inside `Store.Update`, call `Stalled` and then return a committing refusal
  (a `session_expired` refusal made committing with WP01's `Committing` helper); after `Update`
  returns, the alert record exists (and is published when the fake lead is live). The same with a
  non-committing error leaves no record and publishes nothing.

**Edge cases**: `ref.Request` null (alert `request` null); `handover_uncertain` is never written.

### Subtask T053: deferred publication, `PublishPending`, `LeadArrived`

**Purpose**: publish each queued alert to the lead live at its transition time, or leave it
undelivered; publish open undelivered alerts when a lead arrives (FR-011).

**Steps**:
1. Publication of one alert at time `at`: `Leads.LiveLeadAt(tx, project, at)`. If `ok`,
   `Publisher.PublishAlert(tx, project, lead, core.AlertEvent{Rule, Delivery, Request, Episode},
   at)` and update the alert record's `message` to the returned id (`last_change` by rule, the
   alert's rule name, actor null). If not `ok`, leave `message` null. Never publish to a session
   other than the one `LiveLeadAt` returns.
2. `PublishPending(tx, at)`: publish this transaction's queued alerts whose transition time is
   `at` (sweep and catch-up call it after each instant; T054, T055), in queue order, then drop
   them from the queue.
3. The `OnCommitting` hook (request paths): publish every queued alert of the transaction at its
   own `at`. Because the hook runs last, every transition of the transaction (for example a lead
   expiring in the same `Authorize`) has already been applied, and `LiveLeadAt` excludes any lead
   whose `lease_deadline <= at` anyway.
4. `LeadArrived(tx, project, sessionID, at)`: scan `manager/alerts` (empty-prefix `Scan`) for
   records with `message` null; for each, `Publisher.DeliveryState` decides whether the episode is
   still open: the record's `episode` equals the current episode **and** the delivery is still in
   the alert's condition (`not_begun`: consumption `pending`; `delivery_stalled`: `stalled`), and
   `DeliveryState.Project` equals `project` (resolved point 3); the event's `request` is
   `DeliveryState.Request`. Publish each open one to `sessionID`
   directly (the caller is the arriving lead; do not re-resolve with `LiveLeadAt`, the arriving
   session may not be indexed as live yet inside the mint transaction), in key order. Closed
   episodes stay as they are (history).

**Files**: `internal/manager/publish.go`, `publish_test.go`.

**Validation** (fakes for `Leads` and `Publisher`, real store):
- live lead at `at` -> one `PublishAlert` call with the exact event, record `message` set;
- no live lead -> no call, `message` null; then `LeadArrived` publishes it to the arriving
  session (`work-successor-lead`, `work-lead-rejoin-alert` semantics);
- `LeadArrived` skips an alert whose episode is no longer current or whose delivery left the
  condition, and alerts of another project;
- a second `LeadArrived` publishes nothing new (records already carry `message`).

**Edge cases**: `PublishAlert` error -> return it (the transaction rolls back; on a request path
the request answers `internal_error`).

### Subtask T054: Sweeper by deadline instant; `Scheduler` seam and `Ticker`

**Purpose**: apply every due rule within 1 s of its deadline, one write transaction per deadline
instant, in the frozen order (FR-005; plan "Sweeper"; lead ruling: timing behind a seam).

**Steps**:
1. `Ticker` (implements `Scheduler`): `Ticks(ctx)` returns a channel that receives
   `clock.Now()` every 250 ms (`time.NewTicker`), with a non-blocking send (a busy sweeper skips
   ticks, never queues them), and is closed when `ctx` is done. A later `rule_sweep_hold` hook
   will wrap the `Scheduler`; build nothing for it (D-13).
2. Sweeper run loop (name and constructor as frozen): for each tick value `t` until the channel
   closes, run one sweep with `upTo = t`.
3. One sweep:
   - collect: in a `View`, call `Due(tx, upTo)` on both `RuleSource`s; group the entries by
     `Deadline`; sort the distinct instants ascending;
   - for each instant `d`: one `Store.Update`. First `Tx.SetNow(clock.Now())` (record times are
     the real time; the transition time is `d`). Mark the transaction as a sweep transaction
     (T052 step 4). Re-collect `Due(tx, d)` from both sources and keep the entries whose deadline
     equals `d`; sort them with the frozen core order (`session_lease`, `retirement`,
     `not_begun`, `delivery_stalled`, then subject id; `intent_deadline` after); before each
     `Apply`, re-check that the entry is still due (an earlier `Apply` in the same instant may
     have removed or replaced it); `Apply(tx, due)` on the owning source (`core.Due` names its
     owner). After the last entry, `PublishPending(tx, d)`. Commit.
   - an error in an instant's transaction rolls that instant back; stop this sweep there (later
     instants must not overtake an earlier one) and retry on the next tick. Do not print bearers
     or record contents; surface the error through whatever error sink the frozen API offers
     (else keep the last error for tests).
   - after each committed instant, call `Broadcaster.Broadcast()` (resolved point 1); never
     inside the transaction, and not after a rolled-back instant.
4. Deadline semantics: an entry is due when its deadline `<= upTo` (consistent with "live means
   `lease_deadline > at`").

**Files**: `internal/manager/sweeper.go`, `sweeper_test.go`.

**Validation** (fake `Scheduler` that sends chosen times, fake clock, fake `RuleSource`s that
record `Apply` order and can call `Stalled`):
- entries at two instants -> two transactions, ascending; generation advances once per instant
  with writes;
- equal-deadline order: entries `intent_deadline`, `not_begun`, `retirement`, `session_lease`
  (two subjects) at one instant are applied `session_lease` (subject order), `retirement`,
  `not_begun`, `intent_deadline`;
- an entry removed by an earlier `Apply` in the same instant is not applied;
- a fake `Broadcaster` sees one `Broadcast()` per committed instant, after the commit, and none
  for a rolled-back instant;
- `Ticker` closes its channel on cancel and never blocks when nobody reads.

### Subtask T055: startup catch-up

**Purpose**: before the server listens, apply every rule other than `session_lease` whose
deadline passed while the server was stopped, each at its missed deadline (FR-005; surfaces.md
"Catch-up and the restart floor").

**Steps**:
1. The catch-up function (name as frozen, for example `CatchUp(tx, r)`) runs inside `api.Run`'s
   startup `Update`, at R. It does not call `RestartFloor`; `api.Run` (WP10) calls that after
   catch-up returns, in the same transaction.
2. Mark the transaction as a catch-up transaction (no `OnCommitting` registration). Loop: collect
   `Due(tx, r)` from both sources, drop every `session_lease` entry (they stay in the index for
   the floor and the sweep), take the earliest remaining instant `d`; apply its entries in the
   frozen order with the same re-check as T054; `PublishPending(tx, d)`; repeat until no entry
   other than `session_lease` is due. Re-collecting after each instant covers entries the
   previous instant created.
3. The transition time is each entry's missed deadline, never R. A `gone` session retires at
   catch-up if its retirement deadline passed (membership's `Apply`).

**Files**: `internal/manager/catchup.go`, `catchup_test.go`.

**Validation**: entries at T1 < T2 < R plus a `session_lease` entry at T1: the `session_lease`
entry is never applied; T1's entries are applied and published (`PublishPending` with T1) before
T2's; `LiveLeadAt` is asked at T1 and T2, not R; an alert raised at T1 while the fake lead's
`lease_deadline <= T1` stays undelivered.

**Edge cases**: an empty store; a catch-up with nothing due writes nothing.

### Subtask T056: status `observation.report`

**Purpose**: store wake readiness and wake notification observations only when newer (FR-012;
surfaces.md "Observations").

**Steps**:
1. Shapes (Go literals, WP02 DSL): the request
   `urn:agent-bus:contract:op.observation.report.request:1` (`schema_version` 1,
   `observation_id`, `subject` enum `wake_readiness`/`wake_notification`, `value` enum
   `ready`/`not_ready`/`notified`, `observed_at` time, `interval_seconds` 1..3600, all required),
   with a `Shape.Check` hook: `wake_notification` requires `notified`, `wake_readiness` requires
   `ready` or `not_ready` (pointer `/value`, the reason the conformance test agrees with the
   schema on). Store shapes for `status/observations` (three `oneOf` branches selected by
   `subject`, including `seat_report` with its `value` object) and `status/counters`.
2. The op descriptor in `Ops()`: `Name` `observation.report`, `Method` POST, `Bearers` session,
   `Policy` always `{HeaderForbidden, KeyFromObservationID, RenewNever}`, default session scope,
   `Owner` `status`, `Grant` `observe` (who checks the grant follows WP01's `api/op` doc; the
   refusal is `forbidden` with `data` `{"capability": "observe"}`, vector `obs-forbidden`), `OK`
   200, `Shape`, `Handle`. No `Replay` or `Warnings` (the pipeline returns the saved receipt).
3. `Handle(c)`: source = `c.Principal.SessionID`; read the stored record for `[source, subject]`;
   apply when none exists or the new `observed_at` is strictly later than the stored one. Applied:
   `PutRecord` with `observation_id`, `observed_at`, `received_at` = `c.Now`,
   `interval_seconds`, `value`, `content_sha256` = hex SHA-256 of `contract.Canonical(body)`,
   `last_change` `{"by": "command", "name": "observation.report", "actor": <session id>}`. Not
   applied: write nothing (the pipeline still reserves the `observation_id` with this result).
4. Result `ok`, `data` `{"observation": {"id": <observation_id>, "applied": <bool>},
   "readiness": <view or null>}`: for `wake_readiness` the stored readiness view after the report
   (never null); for `wake_notification` the current readiness view, or null when the session has
   never reported readiness.

**Files**: `internal/status/observations.go`, `observations_test.go`.

**Validation**:
- conformance: `AssertMatches` for the request schema and both store schemas;
- `obs-older` semantics: newer `ready` applied; then an older `not_ready` returns
  `applied: false`, readiness still `ready`, record and generation unchanged by the handler;
- an equal `observed_at` is not applied; the two subjects are independent records;
- `content_sha256` equals the SHA-256 of the canonical body.

### Subtask T057: readiness view, `LastNotified`, `Readiness`; WP tests

**Purpose**: the read side used by roster and membership, and the WP's acceptance tests.

**Steps**:
1. Readiness view from the `wake_readiness` record: `value`, `observed_at`, `received_at` (contract
   time format) and `fresh` = `now < received_at + 3 * interval_seconds` (strict).
2. `Readiness(tx, sessionID, now) (core.ReadinessView, error)`: the view at `now`, or the
   "never reported" form `core.ReadinessView` provides (roster maps it to `wake_unknown`; stale to
   `wake_stale`; fresh `not_ready` to `wake_not_ready`). If the frozen type cannot express "never
   reported", STOP and report (amendment).
3. `LastNotified(tx, sessionID) (*time.Time, error)`: the stored `wake_notification` record's
   `received_at`, or nil.
4. The plan's WP tests (in `internal/manager/*_test.go`):
   - **equal-deadline lead + worker** (plan "Lead arrival"): lead and worker sessions' leases fall
     due at one instant T; the worker holds a leased delivery. Fake membership `RuleSource` applies
     both `session_lease` entries in subject order and, for the worker, calls `Stalled` (as
     `StallHeldBy` would); fake `Leads` answers live only for sessions with `lease_deadline > at`.
     Run it twice with the lead's subject id ordered before and after the worker's: in both runs
     the alert stays undelivered (`message` null). Then `LeadArrived` for a successor lead
     publishes it, once.
   - **one alert per episode** (`work-not-begun-alert` semantics): `not_begun` for one delivery
     across two sweeps raises one record; a new episode raises a second.
   - the startup catch-up across distinct deadlines (T055).
5. In `internal/status/*_test.go`: freshness boundary (exactly `received_at + 3*interval` is not
   fresh), `LastNotified` nil then set, the older-observation test (T056).

**Files**: `internal/status/readiness.go`, `readiness_test.go`; manager test files above.

**Validation**: `GOTOOLCHAIN=go1.27.4 go test ./internal/manager/... ./internal/status/...`.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/manager/... ./internal/status/...
```

The WP-specific run must cover, as the plan's WP09 row requires: the equal-deadline lead+worker
case, one alert per episode, and an older observation reserved but not applied (the handler half
here; the reservation itself is the pipeline's and is checked end to end by `obs-older` in WP13's
vector run). The vectors that later exercise this WP through the real binary: `lx-gone`,
`lx-retired`, `lx-restart-floor`, `lx-restart-floor-live`, `lx-wake-stale`, `obs-replay`,
`obs-older`, `obs-forbidden`, `work-not-begun-alert`, `work-stalled-resume`,
`work-successor-lead`, `work-lead-rejoin-alert`, `work-assign-not-ready` (part of every CI vector,
210 with CR-5).

## Size budget

- manager: about 400 lines; gate 700. status: about 250 lines; gate 1,600 (plan WP09 row; raw
  lines of non-test `.go` files per package, including the frozen `api.go`).
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan, Size gate): a WP whose package passes 90% of its gate stops and reports before
  adding more (manager: 630 lines).

## Definition of Done

- Both `stub_wp09.go` files are deleted (recorded in the hand-in); no `contract.ErrNotBuilt` remains in your files;
  `api.go` and `helpers_test.go` of both packages are untouched.
- T052: `manager/alerts` family and shape (conformance passes); one record per rule, delivery and
  episode; `raised_at` is the transition time; the N1 committing-refusal test passes.
- T053: publication to `LiveLeadAt(at)` only, `message` set on publish, null otherwise;
  `PublishPending` and the `OnCommitting` hook; `LeadArrived` publishes open undelivered alerts of
  the project once.
- T054: one write transaction per deadline instant in ascending order, frozen equal-deadline
  order from `core`, re-check before each `Apply`, `PublishPending` after each instant; `Ticker`
  at 250 ms on `platform.Clock`, closes on cancel; `Broadcast()` after each committed instant.
- T055: catch-up skips `session_lease`, applies each instant at its missed deadline, publishes
  after each instant, never calls the floor.
- T056: `observation.report` op with the frozen policy, applied only when strictly newer,
  `content_sha256` canonical, result data exact; conformance for request and store schemas.
- T057: freshness strict; `Readiness` and `LastNotified`; the equal-deadline and
  one-alert-per-episode tests pass.
- Resolved points 1 to 3 followed as frozen; any other point settled with the orchestrator and
  noted in the hand-in (with any approved amendment recorded in this WP).
- Common acceptance and the WP command pass; the measured sizes are reported.
- Per-subtask completion is recorded by the orchestrator with `spec-kitty agent tasks mark-status
  <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| An alert reaches a lead expiring at the same instant | Publication runs last and asks `LiveLeadAt` at the transition time; the test runs both subject orders |
| A rolled-back transaction's queued alert is published later | Per-transaction queue; stale entries cleared; test with a non-committing error |
| Undelivered alerts cannot be matched to a project after a restart | `DeliveryState.Project` (resolved point 3); never rely on memory for it |
| `not_begun` and `delivery_stalled` confused | `Stalled` takes the rule from the caller; one record per (rule, delivery, episode) |
| Long-polling leads see sweep alerts late | `Broadcast()` after each committed instant (resolved point 1); spurious broadcasts are harmless |
| Sweep overtakes an earlier instant after an error | Stop the sweep at the failing instant; retry next tick |
| Equal-deadline order taken from key byte order | Always sort with the core order function; dedicated test |
| Observation compared on `received_at` instead of `observed_at` | Test the delayed-older case explicitly |
| Fakes hide integration faults | Follow surfaces.md literally; WP13's vector run returns product failures to this WP |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it is
likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:

1. Only owned files changed; both stubs deleted and recorded in the hand-in; `api.go` and `helpers_test.go` untouched; no
   import of `membership`, `messaging`, `roster` or `api`; only `owned.In(tx)` buckets.
2. `Stalled` writes one record per rule, delivery and episode with `message` null and
   `raised_at` = transition time; nothing else is changed by an alert.
3. Publication happens only at the end of the transaction (hook) or after each instant
   (`PublishPending`), with `LiveLeadAt` at the transition time; a lead with
   `lease_deadline <= at` never receives it; the equal-deadline test covers both subject orders.
4. `LeadArrived` publishes only open episodes (episode equal, condition held) of the given
   project, each once.
5. Sweeper: one transaction per instant, ascending, frozen order from `core`, re-check before
   `Apply`, no transaction held across a tick wait, `Broadcast()` only after a commit; `Ticker`
   never blocks and closes on cancel.
6. Catch-up: no `session_lease` applied, missed deadlines as transition times, publication per
   instant, no floor call.
7. `observation.report`: strictly-newer rule on `observed_at`, per subject; `applied: false`
   writes nothing; `readiness` null only for a notification with no readiness record; no lease
   renewal; `content_sha256` over the canonical body; freshness strict at
   `received_at + 3 * interval_seconds`.
8. No refusal sets `Refusal.Commit`; errors are not printed with record contents or bearers.
9. Resolved points 1 to 3 followed; any other point answered and any amendment recorded; sizes reported against
   manager 700 and status 1,600.
