# Research: Slice 3 work lifecycle

Read-only code map against `98388b5` (2026-12-12). Paths are relative to the repository root. Each decision is given as: decision, rationale, and alternatives considered.

## R-01 Store format 4

- **Decision:** add one store format, 4, with a `3→4` step under `internal/storage/migrate`. Every new persisted member is optional (`opt(...)`), and so is every new family, so the step only widens the shapes. Existing format-3 records are valid format-4 records unchanged.
- **Rationale:** records are strict (`st-format-2-unknown-member`). A new delivery or obligation member, a new alert rule value, a capacity family or a new expiry key is `record_corrupt` under format 3. `format3Changes` (`migrate/frozen.go:100`) shows how to add an optional member. C-002 and the P15 principle require an explicit migration.
- **Alternatives:** keeping format 3 and avoiding new members by deriving everything. Rejected: inactivity needs a stored last-activity time, and a cancellation request needs its requester and time.
- **Owning vector:** `st-migrate-format-3-to-4`. A format-3 store with a pending delivery and an open obligation upgrades with both intact. An invalid upgrade leaves the restorable snapshot (NFR-006), using the `st-migrate-slice1` pattern. `surfaces.md:1758–1764` ("format 3"; "Format 4 and later are newer") is updated, and so are `st-newer-format-3` and its siblings.

## R-02 Cooperative cancellation (O5) and cancelled finish (O3)

- **Decision:** `work.cancel` accepts `force: false` or an omitted `force`.
  - **Pending, never begun:** unchanged (D11/O4: withdrawn and cancelled).
  - **Leased or stalled:** record a cancellation request on the obligation (`cancel_requested` already exists on `obligationRecord`; add `cancel_requested_by`, `cancel_requested_at` and an optional `cancel_reason`). In the same transaction, publish a notice to the assignee: a message of kind `note`, with `relates_to` set to the request, from the caller. The obligation stays `open`.
  - **Repeat request:** a second request with a new retry key is `unchanged` and sends no new notice. A replay with the same key returns the first result.
  - **Force:** keeps its current guard and behaviour (O6/D10).
  - **`work.finish`:** the outcome enum gains `cancelled`, allowed only when `cancel_requested` is true. It uses the same holder or stalled-recovery guards as `failed`, and `failed`'s evidence rule applies to a stalled delivery. Otherwise the refusal is `state_conflict` with data reason `cancel_not_requested`.
- **Authority:** the caller holds the `assign` grant (the current lead), or the caller is the requesting session and is still current. A successor lead therefore can cancel its predecessor's work. A requester that has stepped down can cancel only while its session is current. Anyone else gets `forbidden`. This is documented in `surfaces.md`.
- **Rationale:** O3, O5 and D5 wording (`state-machines.md:454–456, 335`). The slice plan says the slice-1 `force` const becomes a positive vector. A `note` with `relates_to` reuses FR-005's two-party delivery, so the notice can never reach a third party, and it is an existing kind.
- **Alternatives:** a new `system` message kind. Rejected: it adds a kind the participants do not otherwise use.
- **Terminal race:** cancel and finish serialize in `messaging` (`state-machines.md:466`). A cancellation request against a terminal obligation is `state_conflict`.

## R-03 Holder defer (D5)

- **Decision:** add a new op, `work.defer`, with request `{delivery, no_external_effect: true}`. `no_external_effect` must be the literal `true`.
  - **Holder:** the caller is the holder of a `leased` delivery at its current claim epoch. Otherwise the refusal is `state_conflict`, including for a stalled delivery and for a session that holds no delivery (D6-L-09).
  - **Effect:** `leased→pending`, `PendingSince = now`. The delivery records `last_defer {at, by}`. The obligation and its capacity reservation are unchanged.
  - **Deadlines:** a new `not_begun` deadline is armed from the project threshold, and the `inactive` deadline is removed.
- **The episode problem:** `Apply` (`stall.go:189`) refuses a not-begun deadline when `ClaimEpoch != 0`. The episode is `ClaimEpoch+1` while pending (`stall.go:111`). So after a defer (epoch ≥1, pending), the guard must change: a not-begun deadline is current when the delivery is `pending`, the obligation is `open`, the assignee is live, and the deadline equals `PendingSince + threshold`. The episode stays `ClaimEpoch+1`, which is a new episode after each defer, so one alert per pending period. `manager/publish.go:128` (`episodeOpen`) is unaffected: not_begun is still tied to pending.
- **Alternatives:** resetting ClaimEpoch on defer. Rejected: the epoch guards stale holders and recovery evidence.

## R-04 Request relation on messages (M5)

- **Decision:** `message.send` gains optional `relates_to: {request: m-…}`, allowed only for kinds `question`, `progress` and `blocker`, plus `note` from the cancellation notice. With `relates_to` set:
  - **Parties:** the parties are the assignee's session and the requester side. The requester side is the requesting session if current, otherwise the current lead (successor behaviour).
  - **Caller:** must be one of the parties. **Recipient:** the other party, resolved by the bus.
  - **`to`:** may be omitted or name exactly the other party. Anything else is `request_invalid` (pointer `/to`, reason `relates_to_recipients`).
  - **Unknown request:** an unknown request, another project's request, or a caller that is not a party all give `not_found`, so nothing is revealed about requests outside the caller's scope.
  - **Closing:** a related message never closes an obligation (existing rule).
- **Activity:** a related `progress` message from the assignee while the delivery is `leased` sets `last_activity_at = now` on the delivery. It also increments `activity_seq` and re-arms the `inactive` deadline in the same transaction. Nothing else counts as activity: no heartbeats, reads, unrelated messages, or messages from other parties (lead ruling). Begin also sets `last_activity_at`, because begin is the start of activity.
- **Alternatives:** counting any assignee message. Rejected by the lead ruling.

## R-05 Stall rules `inactive` and `assignee_gone` (FR-007, FR-009)

- **Rules:** `core/due.go` gains `RuleInactive = "inactive"` and `RuleAssigneeGone = "assignee_gone"`. Both alerts key on the request's single delivery ID, so the alert subject stays `^d-` (`manager/alerts.go:21`) and no subject change is needed.
- **`inactive`:**
  - **Arming:** a deadline-index entry `[last_activity_at + threshold, inactive, delivery]` is armed at begin, re-armed on related progress, and deleted on finish, defer, stall or cancel-close.
  - **Apply:** re-checks that the delivery is `leased`, the epoch is the same, and `last_activity_at + threshold <= now`.
  - **Episode:** `activity_seq`. It increments on each reset and is set to 0 at begin with the epoch folded in, so (rule, delivery, episode) is unique per idle period.
  - **episodeOpen:** leased, and the same activity_seq.
  - **Threshold:** the new optional expiry key `stall_inactive_seconds` (1–31536000, default 3600 via `core.ExpirySeconds`).
- **`assignee_gone`:**
  - **Trigger:** raised from the same membership transitions that call `StallHeldBy` (`membership/expiry.go:87`, `remove.go:140`). A new sibling hook, `NoteAssigneeGone(tx, sessionID, at)`, visits the session's open obligations whose delivery is `pending`, and raises one alert each through the existing StallHook.
  - **Leased deliveries:** owned by `StallHeldBy` → `delivery_stalled`, so the two alerts are never doubled.
  - **Episode:** `ClaimEpoch+1`, the same as not_begun.
  - **episodeOpen:** the delivery is pending, the obligation is open, and the assignee is not current.
  - **not_begun:** its Apply already requires a live assignee, so it does not double-fire.
- **Retention and catch-up:** the existing manager episode, retention and publish machinery is reused (`alerts.go:68`, `publish.go:75–131`). The rule enums widen in `alerts.go:20`, `messages.go:48`, `common.schema.json` `$defs.alert`, `events/alert.schema.json` and `store/manager-alerts.schema.json`.
- **No automatic action:** no stall path writes any delivery, obligation or assignment (FR-009). The owning vectors assert unchanged state.

## R-06 Capacity proposals (FR-006)

- **Decision:** add new ops `capacity.request` and `capacity.read`, and a new family `messaging/capacity`, already listed as "later" in `data-model.md:241`.
  - **Record:** `{project, role, proposer, proposed_capacity (0–64), reason, at}`. There is one live proposal per (proposer, role); a new proposal replaces it, which keeps the family bounded.
  - **Authority:** write and read require a ready member of the project. Anyone outside the project gets `forbidden` or `not_found`, under the existing scope rules.
  - **No effect:** recording a proposal changes nothing that `roster/eligibility.go:46` reads. The existing configuration authority (governance policy) remains the only way to change capacity.
- **Alternatives:** routing the proposal as a message to the lead. Rejected: it would not be inspectable as state (P7).

## R-07 Work read projection (FR-008)

- **Decision:** `obligation_view` (`common.schema.json:1028`) gains optional members:
  - `cancellation {requested_by, requested_at, reason?}`;
  - `last_defer {at}`;
  - `stall {rule, since}`, the currently applicable rule computed from messaging's own facts and membership status: pending past not-begun, leased past inactive, stalled, or assignee gone.
- **Rationale:** messaging owns delivery and obligation (P3). The manager's alert records stay the manager's; the read shows the condition, not alert delivery. Successor-lead visibility is unchanged (`obligations.go:51`).
- **UX ruling:** the two-read flow stays, with no selector.

## R-08 Instructions and tool contracts (FR-010)

- **MCP tool descriptors:** `internal/wake/tools.go` `frozenToolDescriptors`, pinned by `TestToolDescriptors` against `slice-4a-contracts/schemas/local/mcp-tools.schema.json`, plus the tool-schema bundles. The changes:
  - `work_cancel`: `force` becomes an optional boolean;
  - `work_finish`: outcome gains `cancelled`;
  - `message_send`: gains `relates_to`;
  - a new `work_defer` tool, taking the count from 20 to 21.

  Capacity tools are not added to MCP; it is a CLI/HTTP surface for leads and operators.
- **Participation instructions:** no in-repo participation skill exists. Role instructions come from governance policy. So FR-010's in-repo scope is:
  - the MCP descriptions;
  - `internal/cli/help.go`;
  - `docs/design/.../surfaces.md`;
  - the README's work section, as a short table: read, begin, discuss, defer, finish, cancel.

  The external participation skill is outside this repository, and its update is a follow-up for the lead.

## R-09 Contracts and freeze

- **New schemas:** `work.defer`, `capacity.request` and `capacity.read`, as request and response files under http/ and cli/.
- **Changed schemas, each recorded as a dated freeze.md row with re-pinned `freeze-rows.txt`:**
  - `work.cancel.request`: `force` becomes boolean;
  - `work.finish.request`: outcome gains `cancelled`;
  - `message.send.request`: gains `relates_to`;
  - `common.schema.json`: `$defs.expiry` gains optional `stall_inactive_seconds`, `$defs.alert` rule gains `inactive` and `assignee_gone`, and `$defs.obligation_view` gains its optional members;
  - the event, store and governance-export schemas that reference these.
- **`work-cancel-begun`:** currently pins the refusal. It becomes the positive vector for cooperative cancellation, as the slice plan says.
- **Frozen vector IDs:** `frozen-vector-ids.txt` gains the new IDs.

## R-10 Size caps

- **Caps at their limit:** `contract` (1354) and `cli` (7199) are at cap. `messaging` has 70 lines of headroom, `manager` 16 and `api` 46.
- **Rule:** the standing amendment says a cap is raised by the measured delta, with the reason, in the same commit as the growth. So each WP raises the caps it grows.
- **Lesson from the Windows mission:** the parallel lanes that shared `internal/buildgate/gates_test.go` each caused a stale-lane reopen. So every WP that edits that file sits in one dependency chain, one lane, and the line merges forward with no conflict.

## Adversarial evidence / supply chain

No dependency is added, upgraded or removed, so DIRECTIVE_051 does not apply.

## Post-plan review folds (Codex gpt-6.1-sol, read-only, 2026-12-12)

All eight findings are folded. Where a decision above conflicts with this section, this section wins.

- **PP-1 (likely), migration initialization.**
  - **What the step does:** the `3→4` step sets `last_activity_at = migration time` and `episode_seq = 1` on every open `leased` delivery, and arms its `inactive` deadline using the project threshold in force at migration. Pending deliveries get `episode_seq = 1` and nothing else.
  - **Test:** `st-migrate-format-3-to-4` includes a begun delivery, and asserts that an `inactive` alert follows after the threshold with no further activity.
- **PP-2 (likely), default threshold.**
  - **The fix:** an omitted `stall_inactive_seconds` resolves explicitly to 3600 through a new helper. It does not use `core.ExpirySeconds`, because that helper returns the supplied zero when a policy exists.
  - **Digests:** existing policy digests are not rewritten.
  - **Test:** `work-inactive` covers a policy that omits the key.
- **PP-3 (likely) and PP-8 (plausible), episodes.**
  - **The counter:** the delivery gains a persisted, positive, never-reset `episode_seq`. It starts at 1 (set at assign, or by the migration) and increments on each of these: begin, defer, related progress from the assignee, and the assignee returning to a current session.
  - **Which rules use it:** both new rules take their episode from it, `inactive = episode_seq` and `assignee_gone = episode_seq`. The existing rules keep their current episode values (`not_begun = ClaimEpoch+1`, `delivery_stalled = ClaimEpoch`), so no frozen vector changes.
  - **Republication** (`manager/publish.go:128`) becomes rule-specific:
    - `not_begun`: pending, and the assignee is current;
    - `delivery_stalled`: stalled;
    - `inactive`: leased, at the same `episode_seq`;
    - `assignee_gone`: pending, the assignee is not current, at the same `episode_seq`.
  - **Effect:** a retained `not_begun` alert is no longer published once the assignee is gone. When the assignee returns, `episode_seq` increments and pending detection re-arms a fresh `not_begun` deadline. Going from gone to retired raises no second alert.
  - **Test:** the restart-with-retained-alert case is part of the `work-inactive` and `work-assignee-gone` vectors.
- **PP-4 (likely), cancelling deferred work.** A pending delivery that was begun and then deferred carries the holder's no-effect declaration, so cancelling it without force closes immediately, like D11: the delivery is `withdrawn` and the obligation `cancelled`. The guard becomes "pending", not "pending and ClaimEpoch==0". The `work-defer` vector owns this transition.
- **PP-5 (likely), cancellation notice.**
  - **Shape:** the notice is a `question` message, which is project-scoped, wakes the recipient, and carries a request relation (M5, `target-design.md:739`). The `work.cancel` owner composes it in the same transaction, with the canceller as sender and `relates_to` set to the request. It is addressed to the assignee only, and its text names `work finish` and the outcomes.
  - **What does not change:** ordinary `message.send` stays as M5 specifies. `note` is not used.
- **PP-6 (plausible, security), cancellation authority.**
  - **Who may cancel:** the requesting session while it is current, or the project's `CurrentLead`, the check the code already uses. Holding the `assign` grant alone is not enough.
  - **Test:** the authority vector includes a worker holding a delegated `assign` grant, which is refused `forbidden`.
- **PP-7 (plausible), not-begun guard.**
  - **Arming:** the threshold is captured when the deadline is armed. Nothing recomputes it later, and a policy change does not reschedule armed deadlines.
  - **The guard:** begin deletes the not-begun index entry, so any remaining entry belongs to the current pending period. The Apply guard is therefore "pending, obligation open, assignee current".
  - **What it fixes:** the guard no longer compares against `PendingSince + threshold`, which avoids the policy-change and `pendingAge()` pitfalls. The existing stored-deadline semantics are kept.
- **Review findings with no change needed:** the persisted-change inventory is complete. FR-010's scope is accepted (the participation skill moves to the cutover mission, lead 2026-12-12). The single-lane chain is reasonable.

## Amendment 2026-12-12: R-01 and PP-1 superseded (lead ruling)

R-01 (store format 4 with a `3→4` step) and fold PP-1 (migration initialization) are superseded by the lead's ruling of 2026-12-12 13:35Z ("option B, widen format 3 in place"). See the amendment at the end of `plan.md` for the decision, the reasons, the upgrade check, the downgrade behaviour (an older binary refuses with `record_corrupt`; apply snapshots first) and the PP-1 known limitation. Wherever this file says "format 4", read "format 3, widened in place".
