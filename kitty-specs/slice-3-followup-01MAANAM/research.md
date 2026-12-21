# Research: Slice 3 follow-up

Slice 3's research (`kitty-specs/slice-3-work-lifecycle-01M9MWX3/research.md`), including its post-plan folds and amendments, stands (C-001). This file records only the decisions this mission had to make, from a read-only code survey of `main` at `2fa2914` (2026-12-20). Where slice 3's cancelled WP07 prompt is out of date, F-08 lists the corrections.

## F-01 Proposal identity and key

- **Decision:** key `(project, role, proposer)`, one live proposal per key; a new proposal replaces the old one with a new ID. The ID is `cp-` plus 26 characters, minted inside messaging from `contract.NewID`'s random part.
- **Rationale:** the family's registered shape already requires `^cp-[0-9a-z]{26}$`. `contract.NewID` takes a one-byte prefix and `internal/contract` has an exact size budget, so changing it would cost more than reusing its output.
- **Alternatives:** a new prefix in `contract` (rejected: exact budget, and `validPrefix` is shared by every ID); keeping every proposal (rejected: unbounded family; slice 3 R-06 chose replacement).

## F-02 Authority

- **Decision:** `capacity.request` requires the `send` grant and current standing (`requireStanding`); `capacity.read` takes no grant, like `work.read`, and requires a current member of the project. Both are scoped to `caller.Project`; there is no project parameter, so another project's proposals cannot be named.
- **Rationale:** `send` is the least grant held by both workers and leads in the fixture grant table; it lets any participating member propose (slice 3 US5) while a reviewer-style role with no grants cannot. The read follows P7 and slice 3 R-06.
- **Alternatives:** `assign` (rejected: workers could not propose); a dedicated grant (rejected: needs a governance schema change for a low-priority feature).

## F-03 Effective capacity source

- **Decision:** add a governance read returning the current policy's role entries for one project (`[]core.RoleEntry`), and expose it through messaging's `Policy` interface. `capacity.request` checks role existence with the existing `Role` method; `capacity.read` returns `effective: [{role, capacity}]` for the project's roles.
- **Rationale:** the only public role list (`Roles`) omits capacity and spans all projects.
- **Edge:** a proposal whose role was later removed still reads; it simply has no `effective` entry.

## F-04 Stall `since` (FR-005)

- **Finding:** only `inactive` has a derivable `since` today (`last_activity_at + threshold`). The not-begun deadline is deleted when it fires, `pending_since` is not reset by an assignee's return, `delivery_stalled` and `assignee_gone` record no time, and `handover_uncertain` clears its lease.
- **Decision:** add an optional delivery member `stall {rule, since}`. Messaging stamps it where each work rule applies (not_begun Apply, inactive Apply, `StallHeldBy`, `NoteAssigneeGone`) with the same `at` the alert carries, and clears it at begin, defer, related activity, assignee return, restore from stalled and obligation close. The read shows it only while the live condition also holds:
  - `not_begun`: pending, obligation open, assignee current, `stall.rule == not_begun`;
  - `inactive`: leased, `stall.rule == inactive`;
  - `delivery_stalled`: consumption `stalled`;
  - `assignee_gone`: pending, assignee not current.
- **`handover_uncertain`:** not produced as `stall`. It is a handover state, already shown as `delivery.handover`, and can coexist with the other rules; showing one `stall` would need a precedence the manager does not have.
- **Alternatives:** estimating `since` from `pending_since`, `updated_at` or the lease deadline (rejected: P6, it would be wrong after a return or a later update); reading manager alert records (rejected: P3 and slice 3 R-07).

## F-05 Cancellation and defer facts

- **Decision:** `cancellation {requested_by, requested_at, reason?}` from the obligation's `cancel_requested_by/at`, `cancel_reason`, shown while the obligation is open or closed; `last_defer {at}` from the delivery's `last_defer.at`. The defer's `by` is the assignee and is not repeated.
- **Rationale:** the schema members were frozen by slice 3 WP01; this fills them.

## F-06 Retained not_begun alert (FR-008)

- **Finding:** the alert key is `[rule, subject, episode]` and `not_begun`'s episode is `ClaimEpoch+1`, which an assignee's return does not change. A retained (never published) record therefore passes the republish check when a lead arrives, and the restarted deadline later dedupes on the same key.
- **Decision:** two small changes, no alert-record member:
  1. `WorkStallState` reports a `not_begun` episode as current only while the delivery's `stall.rule` is `not_begun` (the return clears it, so the retained alert stops being current);
  2. manager `stall()` refreshes an existing record whose `Message` is nil (new `RaisedAt`, queued again) instead of deduping it, as `RestoreStalled` already resets a record.
- **Remaining limit:** if the earlier `not_begun` alert was already published, the restarted deadline still dedupes on the same key. Fixing that needs a new alert-record member and key, which is out of proportion for a rare case; the README keeps one line for it (C-004).

## F-07 MCP descriptors (FR-006, FR-007)

- **Decision:**
  - `work_defer`: input `delivery` + `no_external_effect` (`const: true`), output `cli.work.defer.response`; `toolArgv` emits `--no-external-effect` as a bare flag.
  - `work_cancel`: `force` becomes an optional boolean (false or absent means cooperative), plus optional `reason`; old `force: true` calls behave as before.
  - `work_finish`: outcome gains `cancelled`.
  - `message_send`: gains `relates_to` as a flat message ID (mapped to `--relates-to`); `to` becomes optional through `anyOf: [{required: [to]}, {required: [relates_to]}]` inside the primary branch, because the in-process validator does not support `allOf`, `not` or `if`.
  - Descriptions name the action class (reads / begins / discusses / defers / finishes / cancels) and say which close an obligation (finish, and a cancel that closes pending work).
  - Tool count 21 → 22. No capacity tools (slice 3 R-08).
- **Rationale:** slice 3 R-08; the survey found the CLI side complete, so MCP only needs descriptors and argv mapping.

## F-08 Corrections to slice 3's WP07 prompt

- The slice 3 freeze row is **D89**, not D83.
- The transport table has 38 rows and the route table 51 (not "39 after this WP").
- The wake common-definition pin is 68, not 63.
- The capacity family is already appended in messaging `Families()`; `messagingFamilies` is not edited.
- `catalogue.json` lists codes only; no operation entry is added.

## Post-plan review folds (Codex gpt-6.1-sol, read-only, medium effort, 2026-12-20)

Record: `~/agent-bus-work/da71c6be/i182/postplan-review.md` (outside the repo). All eight findings are folded. Where a decision above conflicts with this section, this section wins.

- **PP-1 (likely), rule-specific currency.** `WorkStallState` returns one membership flag that `assignee_gone` also uses. The not_begun currency check (F-06) is applied to `not_begun` only: the seam returns membership and stall currency separately (or takes the rule), and `assignee_gone`, `inactive` and `delivery_stalled` keep their current checks.
- **PP-2 (plausible, security), standing on replay.** `capacity.request` registers a replay hook that calls `requireStanding`, as `work.defer` does (`internal/messaging/defer.go`), so a stale acknowledgement cannot replay a proposal. The owning vector includes a stale-acknowledgement replay step.
- **PP-3 (plausible, security), standing on read.** `capacity.read` also calls `requireStanding` and publishes `acknowledgement_required` (F-02 said "acknowledged member"; copying `work.read` would only check membership). Covered in the capacity vector.
- **PP-4 (likely), runtime delivery shape.** The registered runtime `deliveryStoreShape` in `internal/messaging/deliveries.go` gains the optional `stall` member, alongside the Go struct, the frozen format-3 shape and the store JSON schema.
- **PP-5 (likely), wake definition pin.** `TestToolSchemaDefinitionsMatchContracts` counts every common definition, so adding `capacity_proposal` moves the pin from 68 to the measured count (69) even though no tool refers to it.
- **PP-6 (plausible), snapshot-restore set point.** `StallOpenWork` (`internal/messaging/reset.go`) stalls deliveries without `StallHeldBy`; it stamps `stall {delivery_stalled, restore time}` too.
- **PP-7 (plausible), clears and the read guard.** The read guard is not an independent safeguard against a missed clear (progress leaves consumption `leased`, a return leaves it `pending`). So clearing happens inside the existing episode-reset points (the places that increment `episode_seq` or re-arm a deadline), not as separate calls, and an unchanged repeated `begin` (replay) does not clear. The owning vectors exercise clearing after related progress and after an assignee return. The claim in plan IC-02 that the guard protects against a missed clear is withdrawn.
- **PP-8 (plausible), pre-upgrade stalls.** Deliveries already stalled when this binary is installed carry no `stall` member, and their consumed deadlines will not stamp it later, so the read shows no `stall` for them until their next episode. This is a README known limitation; `since` is never inferred from `updated_at`. Production impact is small: the live store started empty at cutover (2026-12-15) and stalls clear on the next begin, progress or return.
- **No change needed:** F-03 (effective-capacity source), F-07 (validator/argv strategy, `force: true` compatibility) and the controller.status inventory. Refreshing only never-published (`Message == nil`) records keeps already-published dedupe as stated in F-06.
