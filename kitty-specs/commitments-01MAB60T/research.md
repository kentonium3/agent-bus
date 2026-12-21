# Research: Commitments and the absence ladder

Read-only survey of `main` at `e7ddbda` (checkout `kitty/mission-commitments-01MAB60T`, 2026-12-21). Kent's 2026-12-20 rulings on agent-bus#114 and the lead rulings recorded in [spec.md](spec.md) are authoritative (C-001). Background: the #114 research (`promises-and-waits.md`, `stall-detection-114.md`; "promise" now reads **commitment**). Where those documents differ from this file, this file records the call and why. Line numbers are approximate and were checked on the survey date.

Each finding states the decision, the code evidence and the alternatives rejected. Findings marked **CHANGED** depart from the orchestrator's starting decisions; F-20 lists them together.

## F-01 Ownership: three additive manager families

- **Decision:** manager owns three new record families, all `Additive: true`, so the store stays format 3 and needs no migration step (NFR-006):
  - `manager/commitments`, key `[project, id]`;
  - `manager/operator_steps`, key `[project, id]`;
  - `manager/lead_absence`, key `[project]`.
- **Evidence:** `storage.Family.Additive` "May be absent in older stores; never set for a frozen format-3 family" (`internal/storage/api.go:24`); `store.go:139` accepts a missing additive family; `messaging/capacity` is the precedent (`internal/messaging/api.go:84-88`). Manager's only family today is `manager/alerts` (`internal/manager/alerts.go:27-29`). `internal/storage/families.go:12` already lists `manager` as an owner.
- **Key choice:** `[project, id]` lets every session-bearer lookup be a direct `Get(caller.Project, id)`. A commitment of another project is then simply absent, so cross-project access returns `not_found` without a separate check (NFR-003). Project-scoped scans (work progress, roster, lead-absence watch) use the key prefix. Operator ops that name only an id scan the family; they are rare.
- **Alternatives:** keying by id only (rejected: every session op would need a project comparison after load, which is the check that gets forgotten); putting commitments in messaging (rejected: P3, the ladder and its alerts are manager state, and messaging has zero size headroom).

## F-02 Identifiers: `cm-` and `os-`, minted in manager — **CHANGED**

- **Decision:** commitment ids are `cm-` + 26 characters; operator-step ids are `os-` + 26. Both are minted inside manager from the random part of `contract.NewID`, as `cp-` is (`internal/messaging/capacity.go:69-77`).
- **Why not `c-`:** `c` is already the bearer (credential) id prefix: `contract.validPrefix` (`internal/contract/ids.go:35-41`) lists `'a','r','c','j','s','m','d','l','o','p'`, `ValidBearerID` is `validID(id,'c')` (`ids.go:56`), and `^c-[0-9a-z]{26}$` is the bearer pattern in `common.schema.json:46`, `governance/shapes.go:32`, `membership/shapes.go:86` and `cli/bearers.go:51`. A commitment id would be indistinguishable from a bearer id in output, logs and the hygiene scan, which works against NFR-003. Every free single letter would need a `contract` edit, and `contract` has an exact budget.
- **Alternatives:** a new one-letter prefix in `contract` (rejected: exact budget and shared `validPrefix`); UUIDs (rejected: every other id is prefix + 26).

## F-03 The commitment record and owner identity

- **Decision:** the record holds `owner` as `{role}` or `{seat}` (never a session id), `statement`, `tracks` (0–32 unique opaque strings of 1–200 characters, the `work_ref` bound from `internal/messaging/work.go:16`), `state` (`active | kept | withdrawn`), an optional `pause`, `last_progress_at`, the `ladder` and an optional `end`. Shapes are in [data-model.md](data-model.md).
- **A role owner must be structurally unique:** creation accepts a role only when its current policy entry has `limit` 1 (`core.RoleEntry.Limit`, `internal/core/types.go:69-76`). "Held by exactly one member" (spec edge case) is then guaranteed by membership's role limit rather than by a live count that changes with every lease. A worker role (limit 3 in the fixture policy) is refused with `request_invalid` `/owner_role` `role_not_unique`, so a worker needs a named seat, as the spec says.
- **A seat owner** must be a seat whose configured project is the commitment's project (`seatConfiguration.Project`, `internal/membership/seats.go:54-61`). An unknown seat and a seat of another project get the same `request_invalid` `/owner_seat` `unknown`, so no other project's seat names leak.
- **Resolution at each check:** there is no exported seat-to-live-session resolver (seat reads are private in `seats.go:94-111`; `LiveInRole`, `presence.go:116`, does not check the lease). Membership gains one exported read, `OwnerSession(tx, project, role, seat, at) (session string, live, known bool, err)`:
  - role: the session in the project with that role whose state is idle or working and whose lease deadline is after `at` (the same test as `leadEligible`, `membership/lead.go:23-29`);
  - seat: the seat's `bound_session` (`seats.go:90`), when that session is live with an unexpired lease;
  - `known` is false for an unknown seat or a seat of another project.
  The owner is never stored as a session, so a seat resumed by a new session (rebinding) keeps the commitment (Kent Q2).
- **Alternatives:** live-count uniqueness (rejected: flaps with leases, and a role that is unique now may not be later); storing the session at creation (rejected: Kent Q2; stale after every restart).

## F-04 Authority (lead ruling 2026-12-21 folded)

| Op | Bearer | Who | Grant |
|---|---|---|---|
| `commitment.create` | session or operator | the project's current lead; the operator (names `project`); **any acknowledged member creating a commitment owned by its own seat** (`owner_seat` equals the caller's `seat`) **or its own role** (`owner_role` equals the caller's role; whether that role is unique is a validity check, below) | none (checked for sessions only by the op framework, `internal/api/op/op.go:107`) |
| `commitment.read` | session or operator | any acknowledged member of the project; the operator with `project` | none |
| `commitment.keep` | session | the owner: the caller holds the owner role, or the caller's `seat` is the owner seat | none |
| `commitment.withdraw` | session or operator | the project's current lead; the operator | none |
| `commitment.pause`, `commitment.resume` | operator only | the operator | n/a |

- **Lead** means `CurrentLead(tx, session, project, at)` (`internal/membership/lead.go:57`), the check `work.assign` uses (`internal/messaging/work.go:62-68`).
- **Standing:** every session op calls the standing check (`acknowledgement_required`), the `requireStanding` pattern in `internal/messaging/gate.go:10-22`. Manager reads standing through `EffectiveStanding(tx, session) (current, grants, err)`, which membership already exposes to roster (`internal/roster/api.go:30-33`).
- **Order of checks:** membership of the project (`not_member`), standing (`acknowledgement_required`), authority (`forbidden` with `capability`), then the request's own validity. A member naming another seat or another role is `forbidden` with `capability: "lead"`; it is not told whether that seat exists. Role uniqueness (limit 1) is part of the request's validity, not of authority: a worker naming its own non-unique `worker` role gets `request_invalid` `/owner_role` `role_not_unique`, as F-03, WP02 T011 and the `commitment-create` vector say (analysis fold I1, 2026-12-21).
- **Replay:** each keyed op registers a `Replay` hook that re-runs the membership, standing and authority checks before returning the saved result, as `capacity.request` does after slice 3 follow-up PP-2 (`internal/messaging/capacity.go:41`). A member whose acknowledgement went stale, or a lead that lost lead authority, cannot replay a create, keep or withdraw.
- **Operator identity in records:** `created_by`, `end.by` and the pause carry the literal `"operator"` for operator actions, never the operator credential id (NFR-003).
- **Size:** the member self-create rule adds one branch to the create authority check and one to its replay (about 10 manager lines). It is not material to the estimate in the plan.
- **Alternatives:** a new `commit` grant (rejected: a governance schema change and a policy republish for every project, for a check that ownership already expresses); letting workers create any commitment (rejected: research §6.2 and the lead ruling limit it to one's own seat or role).

## F-05 Ops are manager's

- **Decision:** `manager.Service.Ops()` (today `return nil`, `internal/manager/api.go:79`) returns the six ops. Routes are derived from the op name (`/v1/commitment/create` and so on; `internal/cli/commands.go:68` builds the same path). The route table grows 54 → 60 (`internal/api/routes_test.go:15`).
- Keyed writes use the `writePolicy` shape (`HeaderRequired, KeyFromHeader, RenewOnSuccess`, `internal/messaging/messages.go:162-164`); the read uses `readPolicy` (`HeaderForbidden, KeyNone, RenewNever`).
- `controller.status` lists every family with its read op (`internal/status/controller.go:36-60`): `manager/commitments` → `commitment.read`; `manager/operator_steps` and `manager/lead_absence` → `controller.status`, like `manager/alerts`.
- **No MCP tools** for commitment ops (scope decision); only `message_send`'s `relates_to` widens (F-08).

## F-06 Away seam (FR-015) — record member renamed — **CHANGED**

- **Decision:** the pause is held by one exported manager function, `SetAway(tx, project, id string, away *Away, at time.Time) error`, where `Away{Source, Reason string}` and `nil` resumes. `commitment.pause` and `commitment.resume` are its only callers in this mission. The record member is `pause {source, reason, since}` with `source` an enum holding only `"operator"`.
- **Why `source` instead of the orchestrator's `by`:** the only pauser in this mission is the operator, so `by` would always be the literal `"operator"`. `source` names which absence source holds the clock, which is what #225 (closed lid) needs to add a second value. One record member serves both purposes.
- **Semantics:** a pause holds the clock and never touches work, claims, seats or sessions (C-002). Past `since` + away limit, the commitment is presumed abandoned. Resume sets `clock_start` to the resume time and ends any episode (stage `none`).
- **Distinct from `seat.pause`** (`internal/membership/seats.go:48`), which is a seat hold for launches and never touches commitments.
- **Alternatives:** an `AwaySource` interface with a registry (rejected: P10 says name the seam, build only what this slice needs; one function is the seam).

## F-07 Work-step progress seam

- **Decision:** messaging gains `Deps.Commitments` (setter `SetCommitments`, wired in `internal/api/wire.go` beside `SetStallHook`, `wire.go:123`):

  ```go
  type Commitments interface {
      WorkProgress(tx *storage.Tx, project, workRef string, at time.Time) error
      Tagged(tx *storage.Tx, project, commitment string, at time.Time) error
  }
  ```

  A messaging helper loads the request message and calls `WorkProgress` only when its `WorkRef` is non-nil. It is called at these points:
  - `work.assign`, after the obligation is saved (`work.go:103-106`);
  - `work.begin`, only when the code is `ok` (a repeated begin that returns `unchanged` is not a step; `work.go:175-193`);
  - `work.defer` (`defer.go:22`);
  - `work.finish` (`work.go:286`);
  - `work.cancel`, both the cooperative request and the closing cancel (`cancel.go:12`, `cancel.go:109`).
- `work_ref` lives on the request message, not the obligation (`messageRecord.WorkRef`, `internal/messaging/api.go:120`; set at `work.go:100`; finish copies it, `work.go:336`).
- **Matching:** manager scans the project's active commitments (key prefix `[project]`) and restarts the clock of each whose `tracks` contains `workRef` exactly. It never parses either string (C-003). A tracked ref that is a substring of a `work_ref` does not match.
- **Replays** never reach `Handle` (they run `Replay`), so a replay never counts as progress.
- **Effect of progress** (also for F-08): `last_progress_at = at`; if the commitment is not paused, `clock_start = at`; if the stage is not `none`, the episode ends (stage `none`, alert members cleared). Progress while paused is recorded but the clock stays held until resume.
- **Alternatives:** a manager observer on the delivery record (rejected: messaging owns deliveries, and the only observer today is `StallHook.Stalled`, `internal/messaging/api.go:48-52`); storing `work_ref` on the obligation (rejected: a frozen-shape change with no benefit).

## F-08 `relates_to` widened to a commitment

- **Decision:** `relates_to` is either `{request: m-…}` (unchanged) or `{commitment: cm-…}`, exactly one member.
- **Evidence and the edits:**
  - `requestRelation` (`internal/messaging/api.go:124-126`) gains `Commitment string json:"commitment,omitempty"`, and `Request` becomes `omitempty`. Existing records always carry `request`, so their bytes are unchanged.
  - The send shape (`messages.go:64-69`), the runtime store shape (`messages.go:56-60`) and the frozen format-3 shape (`internal/storage/migrate/frozen.go:342`) take an object with two optional members. A `Check` (runtime) and a `oneOf` (JSON schema) require exactly one.
  - `checkSendAddresses` (`messages.go:76-92`) already lets `to` be omitted when `relates_to` is present, and already refuses `relates_to` with `program`.
- **Send path:** `send` (`messages.go:~310`) branches to `sendRelated` (`related.go:77`). A commitment relation takes a new branch:
  1. The kind must be `question`, `progress` or `blocker` (`sendKinds`); otherwise the existing `request_invalid` `/relates_to` `kind`.
  2. `Commitments.Tagged(tx, caller.Project, id, at)` validates and records progress in the same transaction. An unknown id, or one in another project, is `not_found`. A kept or withdrawn commitment is `state_conflict`.
  3. Recipients:
     - with `to`: the existing `resolveRecipients` rules;
     - without `to`: `to = ["role:lead"]` and the current live lead (`LiveLeadAt`);
     - when the sender is that lead, or no lead is live: `to = []` and no recipients. The message is recorded without delivery, and the progress still counts.
- **Zero recipients is allowed:** the store's `to` and `recipients` arrays have no minimum (`messages.go:133-135` `array()`; `store/messaging-messages.schema.json`), and the `message.send` response `deliveries` array has no minimum. The only `Deliveries[0]` index in messaging is `publishWork` (`work.go:140`), which never sees a tagged message.
- **Recording without delivery when no lead is live** is the smallest honest choice: refusing with `role_vacant` would make a worker's progress uncountable exactly when the lead is away, which is the #114 incident. The result's empty `deliveries` says no one was told.
- **CLI:** `--relates-to` today writes `relates_to.request` (`internal/cli/commands.go:110-111`, `grammar.go:247-248`). It now chooses the member by prefix: `cm-` gives `commitment`, anything else gives `request`. **MCP:** `message_send.relates_to` is a flat id mapped to `--relates-to` (`internal/wake/tools.go:~522`). Its `$ref` widens from `message_id` to a new common definition `relates_to_id` (`anyOf` message_id, commitment_id), so the same CLI rule applies. The wake common-definition pin moves by the measured count (slice 3 follow-up PP-5).
- **Alternatives:** a separate `--commitment` flag and MCP member (rejected: two ways to do one thing, P8); keeping recipients mandatory (rejected above).

## F-09 Ladder engine: manager is the third rule source

- **Decision:** `manager.Service` implements `RuleSource` (`Due`, `Apply`; `internal/manager/api.go:54-57`). `Sweeper.collectDue` (`sweeper.go:~102-114`) iterates `membership, messaging, manager`, and `ruleOwner` (`sweeper.go:~148-157`) gains `case "manager": return s.manager, nil`. `NewSweeper`'s signature is unchanged; the manager is already a sweeper field.
- **Deadlines are computed from records, not indexed.** `Due(tx, upTo)` reads the active commitments and the lead-absence records and returns entries whose computed deadline is at or before `upTo`. Rules `commitment_quiet`, `commitment_unresponsive`, `commitment_abandoned` and `lead_absent`; subject the commitment id or the project; owner `"manager"`.
  - stage `none`, not paused: quiet at `clock_start + W`;
  - stage `quiet`: unresponsive at `entered_at + N × W`;
  - stage `unresponsive`: abandoned at `entered_at + A`;
  - paused, stage not `abandoned`: abandoned at `pause.since + L`.
  - W, N, A and L are the effective thresholds (F-12), read at `Due` time. This satisfies the spec edge case "thresholds changed while a stage is pending: the next check uses the new values" without rewriting any deadline. The cost is a few record reads per active commitment per sweep (250 ms, `sweeper.go`), which is fine at tens to hundreds of commitments. A deadline index (the messaging pattern, `messaging/stall.go:159-183`) would have to be rewritten on every policy publish.
- **Apply always changes state.** `applyInstant` re-checks `Due(tx, at)` and the sweep loop re-reads after every instant (`sweeper.go` `Sweep`). An `Apply` that declined to write would loop. So the stage condition depends only on the record and the thresholds, and `Apply` always advances the stage. Liveness affects only who is told.
- **Stage time (amended 2026-12-21, post-plan review finding 5):** the record keeps both `due_at` (the computed deadline) and `entered_at` (the transaction time at which the stage was applied and its alerts published, `messaging/messages.go:266`). Later stages anchor to `entered_at`, never to `due_at`, so shortening W after a long silence cannot publish quiet and unresponsive together: the owner and lead always get N full windows after they were told. The vectors assert NFR-007 against `due_at`.
- **Alternatives:** the shared `manager/episodes` family from `stall-detection-114.md` §6.1 (rejected for this mission: request-rule episodes stay in `manager/alerts`, and Kent's rulings do not ask for one shared ladder; the ladder is per commitment and lives in its record); a separate liveness component (rejected by the research itself, Option B).

## F-10 Stages, recipients and exactly-once (NFR-002)

- **Quiet** (FR-005): resolve the owner session (F-03) and the live lead (`Leads.LiveLeadAt`, `internal/manager/api.go:50-52`) at the due instant.
  - The owner session is the lead session (an owner role `lead`, or a seat bound to the lead's session): one alert to that session (Kent: "once, not twice").
  - Otherwise, the owner is live: one prompt to the owner (`owner_prompt` = message id).
  - The owner is not live: no prompt, and the record sets `owner_unreachable: true`. The prompt is never held (Kent Q9).
  - Lead: one alert. If no lead is live, `lead_alert.message` stays null (retained, F-11). The lead alert carries `owner_unreachable` when set.
- **Unresponsive** (FR-006): at `entered_at(quiet) + N × W`. One `operator_steps` record (cause `commitment_unresponsive`, subject the commitment id, the episode), then `OperatorChannel.Step` (F-14), then one lead alert, retained through the step record.
- **Abandoned** (FR-007): at `entered_at(unresponsive) + A`, or at `pause.since + L`. One lead alert, a reassignment proposal phrased as a decision. Nothing else changes (C-002, SC-002).
- **"Three windows after the owner and lead were told"** (spec assumption) counts from the quiet stage's `entered_at`. That is when the alerts were raised, whether the lead alert was delivered then or retained. It does not wait for a late delivery, so an absent lead cannot stop the escalation.
- **Exactly once:** the stage, the episode and each alert's message id are written in the same transaction that publishes the alerts. A restart re-reads the stage and computes the next deadline from it. No stage is re-entered, so no alert repeats. The restart vector owns this (SC-004).
- **Episodes:** `episode` increments each time the ladder leaves `none` (entering quiet, or abandoned directly from a pause). Progress or resume returns it to `none`.
- **Alerts to a worker:** `PublishAlert` does not restrict the recipient's role (`messages.go:250-276`), so a worker owner can be prompted (Kent Q6).

## F-11 Retention of lead alerts — not `manager/alerts`

- **Decision:** commitment and lead-absence alerts do **not** use `manager/alerts`. A lead alert retained for a missing lead is held in exactly one place:
  - quiet and abandoned: the commitment's `ladder.lead_alert {rule, message: null}`;
  - unresponsive and lead_absent: the operator step's `lead_message: null`.
- **Why not `manager/alerts`:** its key is `(rule, delivery id, episode)` and its subject pattern is `^d-` (`alerts.go:17-24`). More decisively, `publishOpen` calls `Publisher.DeliveryState(tx, record.Subject)` for every undelivered record (`publish.go:~112-120`), and `publishQueued` does the same. A commitment or project subject would fail there. Widening that path would change the slice 3 request-rule code, which FR-001 protects.
- **Delivery of retained alerts:** `LeadArrived` and `PublishOpenAlerts` (`publish.go:90-100`; called at acknowledge, `membership/acknowledge.go:251`, and at start, `internal/api/run.go:248`) also publish the project's retained commitment and step alerts. A retained alert is current only while its stage still holds:
  - a commitment lead alert: the commitment is active and its stage and episode are unchanged;
  - an unresponsive step: the commitment is still `unresponsive` in that episode;
  - a lead_absent step: always current, because it waits for the next lead by design.
- **A late lead gets the current stage only.** An earlier stage's undelivered alert is superseded, because the record holds one lead alert at a time. This is honest (P6): the current alert names the stage.
- **Known limitation (unchanged class):** as for today's retained alerts, a lead returning through a continuity rejoin without acknowledging does not trigger `LeadArrived`. The retained alert goes at the next acknowledgement or start. One README line.

## F-12 Thresholds and program floors

- **Decision, policy:** five optional `expiry` members, the template set by `stall_inactive_seconds`:
  - `core.Expiry` fields with `omitempty` (`internal/core/types.go:77-87`), so existing policy digests are unchanged;
  - optional members of `expiryShape` (`internal/governance/shapes.go:36-39`);
  - `opt(...)` in `frozen.go`'s `governance/policies` change (`frozen.go:344`);
  - the common `expiry` definition (`common.schema.json:~188`);
  - the `governance-policies` store schema.

  | Member | Range | Default |
  |---|---|---|
  | `commitment_window_seconds` | 1–31536000 | 3600 |
  | `commitment_unresponsive_windows` | 1–100 | 3 |
  | `commitment_abandoned_seconds` | 1–31536000 | 86400 |
  | `commitment_away_limit_seconds` | 1–31536000 | 259200 |
  | `lead_absent_seconds` | 1–31536000 | 600 |

  Defaults live at the use site (manager), as `stall_inactive_seconds`'s default lives in messaging (`messaging/inactive.go:20`).
- **Decision, floors:** the program record (`governance/programs`, written only by `program.configure`, `internal/governance/programs.go:23-70`) gains an optional `floors {commitment_unresponsive_windows?, lead_absent_seconds?}`. That is the smallest shape that names only the two operator-facing thresholds (FR-011, #495 Q5).
  - The request struct and `ProgramView` add `Floors` with `omitempty`, so `digestOf(req)` is unchanged for every existing program and no holder is notified spuriously.
  - The frozen `governance/programs` change (`frozen.go:108`) gains `opt("floors", …)`.
- **Effective value:** governance adds one read, `ProgramFloors(tx, project) (unresponsiveWindows, leadAbsentSeconds int, err)`: the maximum floor of each kind over every program whose `projects` contains the project (0 when none). Manager computes `effective = max(policy value or default, floor)`. Governance owns policy and programs, and manager owns the defaults (P3).
- **Alternatives:**
  - program-level default values (rejected: Kent asked for floors on the operator-facing pair only);
  - floors on all five thresholds (rejected: FR-011 names two);
  - floors in the governance export (rejected: programs are configured by `program.configure`, not by the project export).

## F-13 Lead absence (FR-010) — observation point **CHANGED**

- **Finding:** "observed by the sweep" cannot work alone. `Due` runs in a read transaction (`sweeper.go` `Sweep`: `store.View` → `collectDue`), so it cannot record when an absence began. Nothing in the store says when a project's lead stopped being live:
  - a voluntary leave keeps a future `lease_deadline` (`membership/remove.go:119-148`);
  - only a lease expiry rewrites it (`expiry.go:60-91`).
- **Decision:** membership's `LeadHook` (`internal/membership/api.go:60-62`, implemented by manager, `wire.go:120`) gains `LeadDeparted(tx, project string, at time.Time) error`. Membership calls it beside the existing `noteAssignee` departure calls when the departing session's role is `lead`:
  - `depart` for leave, remove and retire (`remove.go:144`);
  - the lease-expiry gone path (`expiry.go:91`, called from the sweep at the lease deadline).
- **The `manager/lead_absence` record** `{project, episode, since, outcome: null | raised | ended, step}` is written as follows:
  - **Departure:** if no live lead remains at `at`, write `since = at`, `episode + 1`, `outcome = null`.
  - **One record per continuous absence (amended 2026-12-21, post-plan review finding 1):** a departure or a create opens an absence only when the project has no absence with `outcome` `null` **or `raised`**; a raised absence stays attached to the same continuous absence and is closed (`ended`) only when a lead session goes live again (`LeadArrived`, `publish.go:90-94`). Repeated departure observations are idempotent: removal of an already-gone session (`membership/remove.go:122`) and a lease expiry of a session that already left do not open or advance an episode. `lead-absent` adds a second commitment created after the first raise and asserts still one operator step.
- **Create:** `commitment.create` also opens an absence (`since = now`) when no lead is live and no absence is open. This covers a project whose lead never existed, which can only happen through an operator-created commitment; an obligation needs a lead to exist.
  - **Due:** an entry at `since + T` for each record with `outcome == null`, where T is the effective `lead_absent_seconds`.
  - **Apply at that instant:** if no lead is live at `at` and the project has an active commitment or an open obligation, the record is `raised`, with one operator step (cause `lead_absent`, subject the project) and one lead alert retained for the next lead. Otherwise it is `ended`, so nothing is raised when the lead came back in time (US5 scenario 2). Apply always writes (F-09).
- **"Open obligations"** comes from a new messaging read, `OpenWork(tx, project) (bool, error)`. It scans `messaging/obligations` for an open record whose request is in the project, and runs only when an absence deadline is due (rare).
- **Why a separate family:** an absence is keyed by project and is mutable (since, episode, outcome). An operator step is an immutable log entry. Folding absence state into steps would make the step family carry both kinds.
- **Known limitation:** a store whose lead was already gone before this binary started has no absence record, so it is raised only after the next lead departure, or the next commitment create without a live lead. The live store's lead is normally live at an upgrade. One README line.
- **Alternatives:** deriving `since` from lead sessions' lease deadlines (rejected: wrong for a voluntary leave by up to a lease length); a membership-owned absence record (rejected: the ladder, operator steps and alerts are manager's, P3).

## F-14 Operator seam (Kent Q5)

- **Decision:** manager declares

  ```go
  type OperatorChannel interface {
      Step(tx *storage.Tx, step OperatorStep) error
  }
  ```

  `OperatorStep` is the stored step (id, project, cause, subject, episode, created_at). Manager calls it after writing each step. The default implementation does nothing: the record is the delivery, and leads are told over the bus. No ntfy, page or quiet hours (C-005). `Deps.Operator` is optional; nil means the default.
- **Alternatives:** no interface until a channel exists (rejected: P10 and the spec's operator-step definition name the seam now).

## F-15 Alert event widening

- **Decision:**
  - `core.AlertEvent` (`internal/core/types.go:114-119`) gains `Commitment string json:"commitment,omitempty"`, `Project string json:"project,omitempty"` and `OwnerUnreachable bool json:"owner_unreachable,omitempty"`.
  - `Delivery` becomes `omitempty`. Existing alerts always set it, so their bytes are unchanged.
  - `Request` stays without `omitempty` and is `null` on the new rules, so every alert keeps the same member set.
  - The alert rule enum gains four values in the event schema (`schemas/events/alert.schema.json`), the message alert shape (`messages.go:54`), the frozen message alert shape (`frozen.go:337-342`) and the messaging-messages store schema.
  - The event schema becomes a `oneOf`:
    - delivery rules: `delivery` required, as today;
    - commitment rules: `commitment` required, `owner_unreachable` optional, only on `commitment_quiet`;
    - `lead_absent`: `project` required.
- `PublishAlert` (`messages.go:250-276`) gains four subject/body pairs. One body per rule; the recipient tells an owner prompt from a lead alert.
- **`manager/alerts`'s rule enum is not widened** (F-11).
- Rule constants go in `internal/core/due.go`. `ruleOrder`'s default (8) orders them after the existing rules.
- **Freeze:** a dated D95 note in `freeze.md`. The widening is additive for every existing alert.

## F-16 Roster fact (FR-013)

- **Decision:** `roster.Deps` gains `Commitments interface { Owned(tx, project string, session core.SessionView) ([]string, error) }`, implemented by manager: the active commitment ids in the project whose owner is `{seat: session.Seat}` or `{role: session.Role}`. The roster `candidate` (`internal/roster/roster.go:41-51`) gains `commitments []string json:"commitments,omitempty"`, present only when non-empty, so existing roster vector bodies are unchanged.
- The roster is built before the manager in `wire.go` (`~103` vs `~107`). The manager is constructed first (its deps already exist at that point), so no setter is needed.
- Roster never alerts or excludes on a commitment; it is a fact (#495 Q4).

## F-17 Skill text (FR-014)

- **Decision:** one section in `internal/install/skills/agent-bus/shared.md`, "Commitments", after "Project work and discussion" (`shared.md:71`). It covers:
  - creating a commitment (the lead, or for your own seat);
  - tagging with `--relates-to cm-…`;
  - why untagged progress goes quiet;
  - keeping with `--evidence-ref`;
  - withdrawing (the lead).

  Commands in the section must parse (`internal/cli/agent_instructions_test.go:13-18`, minimum command count for `shared.md` raised by the measured count). No provider-specific text is needed in `claude.md` or `codex.md`.

## F-18 Size gate facts

- Measured on the survey date (`go test ./internal/buildgate -run TestSizeGate -v`): contract 1370/1370 (exact), storage 3409/3409, governance 1380/1396, membership 5330/5346, messaging 3568/3568, roster 347/357, manager 601/603, status 1734/1734, api 2137/2137, cli 8015/8015, wake 2404/2404.
- `contract` counts `internal/contract`, `internal/core` and the embedded contracts package (`gates_test.go:31`). The core constants and `Expiry` fields therefore move the **exact** contract budget, which every WP that touches `internal/core` sets to the measured value.
- Caps are raised only by measured deltas with their reason, in the commit that grows (NFR-004). The plan gives estimates per component. Per the project's own lesson, estimates made before review run low; re-estimate after the post-plan review folds.

## F-19 Freeze and contract bookkeeping

- The next freeze row is **D95** (`freeze.md:341` is D94; no D95 exists in `docs/design`).
- Every WP appends its schemas to D95 with a dated clause, as slice 3 did on D89. That covers freeze pins regenerated with `-update-freeze-rows`, `frozen-vector-ids.txt` edited by hand, and the `contract-tests.md` index.
- `catalogue.json` lists codes only; no new refusal code is needed (contract budget).
- Slice-5 surfaces change in place: the controller.status family rows (3 new), the `read` enum (`commitment.read`), and the `last_change.name` and log-line `operation` enums (6 ops, 4 rules). The slice-5 status vectors gain the three family rows. These are freeze deltas listed on D95.

## F-20 Orchestrator decisions changed

1. **Ids:** `cm-`/`os-` instead of `c-` (F-02): `c-` is the bearer id prefix.
2. **Lead-absence observation:** at lead departure through `LeadHook.LeadDeparted`, plus commitment create, then raised by the sweep (F-13). The sweep's read-only `Due` cannot record when an absence began.
3. **Retention:** in the commitment ladder and the step record, not `manager/alerts` (F-11). `publishOpen` dereferences every alert subject as a delivery.
4. **Pause member:** `{source, reason, since}` instead of `{by, reason, since}` (F-06). The only pauser is the operator; `source` is the away seam's discriminator.
5. **"told {owner_at, lead_at}"** becomes `entered_at` plus the message ids (`owner_prompt`, `lead_alert.message`, step `lead_message`), with the unresponsive clock counted from the quiet `entered_at` (F-10). The told times equal `entered_at` by construction; a retained alert has no told time and must not stall the ladder.
6. **Role uniqueness** comes from the policy role `limit == 1`, not a live count (F-03).
7. **Create request shape:** flat `owner_role` / `owner_seat` (exactly one) instead of a nested `owner` object. The stored record keeps `owner {role} | {seat}`. The flat form needs no new CLI nesting rule (the only nesting rule is `relates_to.`, `grammar.go:247`).
8. **A tagged message with no live lead and no `to`** is recorded without delivery (F-08); the orchestrator's rule covered only the lead self-tag case.
9. **Lead-absence record:** its own family, keyed by project (F-13), as the orchestrator allowed.

## Calls recorded (Kent away until 2027-01-04; no open question blocks planning)

- **Controller downtime counts as silence.** After a long stop, `CatchUp` applies overdue stages at their past instants, so a restart after more than a day can raise quiet, unresponsive and abandoned together. Request rules behave the same today. README known limitation; not designed for (lean rule: rare in production).
- **Ended commitments are kept, not pruned.** `Due` skips them after decoding. Fine at the expected tens to hundreds of records; pruning is on the roadmap.
- **A blocker tagged to a commitment is progress** (Kent Q7: tagging is the signal; the lead decides what a blocker means).
- **`commitment.read` returns all of the project's commitments, ended included,** ordered by `created_at` then id, or one with `commitment`. No paging until the count warrants it.

## Post-plan review folds (2026-12-21)

Codex (gpt-6.1-sol, reasoning medium, read-only), verdict ready-with-fixes. Evidence: `~/agent-bus-work/da71c6be/i114/postplan-review.md` (outside the repository). All six findings are folded:

1. **Likely — lead absence could raise twice for one continuous absence.** Folded in F-13 above: one record per continuous absence (null or raised blocks a new one), closed only by a lead going live; repeated departure observations idempotent; `lead-absent` vector gains the second-create case.
2. **Likely — commitment-tagged messages break the response projections.** `common.schema.json:737` and `:839` require `relates_to.request` with no additional properties. Both projections (send/read and delivery) are widened to one shared `$defs/relates_to` union `{request} | {commitment}` in WP04, and the `commitment-progress` vector reads and acknowledges its tagged message.
3. **Likely — operator writes would carry the credential id in record metadata.** `internal/api/pipeline.go:311` sets operator `last_change.actor` from `CredentialID`, and `storage/records.go:132` stamps it independently of `created_by`. Manager's operator-bearer handlers (create, withdraw, pause, resume) run their writes under a change whose actor is `"operator"` and restore the previous change afterward; the `commitment-create` and `commitment-end` assertions check `last_change.actor`. The credential id is an identifier, not bearer material, but the contract promises `"operator"`.
4. **Likely — floors missing from `program.status`.** Membership keeps its own `ProgramView` (`membership/standing.go:20`), populated by the adapter at `api/wire.go:197`, and `program.status` returns it (`standing.go:268`) under a schema that duplicates the program shape. WP01 now owns these propagation points and the `program.status` HTTP/CLI response schemas, and `program-floors` reads the configured floors back through `program.status`.
5. **Plausible — shortening thresholds could erase the response window.** Folded in F-09 above: `due_at` and `entered_at` are distinct; later stages anchor to `entered_at`. The `commitment-ladder` vector adds a case that shortens W after a long silence.
6. **Plausible — downgrade refusal not guaranteed for commitment-only writes.** `storage/store.go:136` validates registered families only, so an older binary may silently ignore the new manager families until a widened existing-family record is written. Plan Technical Context qualifies the recovery note: reopening under an older binary does not establish compatibility; restoring the pre-candidate snapshot is the only supported rollback (fix-forward rule, Kent 2026-11-28; tracked with #82). No compatibility machinery is added.
