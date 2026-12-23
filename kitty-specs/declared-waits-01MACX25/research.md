# Research: Declared waits

Code facts are from `feat/commitments` at 20b91b0 (part 1, PR #243), surveyed read-only on 2026-12-21. Line numbers refer to that commit and will move when `feat/waits` takes `main`.

## Decisions

### R-01 — A commitment's hold is derived from open waits

- **Decision:** the commitment record is unchanged. The ladder treats a commitment as **held** while `pause != nil` or any open wait has it as subject (lead, `commitment_hold`, option A).
- **Rationale:**
  - **Clearing:** `SetAway(nil)` (`internal/manager/lifecycle.go:199-215`) clears `pause` whatever its source, and resets the ladder. A shared field would let an operator resume end a wait's hold.
  - **Coexisting:** a derived hold lets a wait and a pause coexist (spec edge case).
  - **No record change:** it adds no field to `common#commitment_view` beyond a `waits` id list, and touches no `commitment.*` response shape.
- **Required change to part 1:** `awayOp` resume calls `SetAway(nil)`, which resets the ladder to `none`. While an open wait still holds, resume must clear `pause` **without** resetting the ladder. `SetAway` takes a "still held" check: if a wait holds, it clears `pause` only. Owned by IC-03.
- **Alternatives:** widen `pause.source` to `operator|wait` (option B). One hold at a time, the record and view change, and a wait on a paused commitment is refused. Rejected by the lead.

### R-02 — Resume keeps the stage and re-bases its time

- **Decision:** when a hold ends without the event (clear, expiry, failure), handle it by the episode's stage:
  - **quiet or unresponsive:** keep the stage, and set `entered_at` to the resume time, so the next stage is due a full interval after the resume. Held time is not charged to the owner.
  - **none:** expiry and failure enter quiet **now**, with the existing quiet alerts (Kent: "an expired wait enters at quiet"). A clear sets `clock_start` to now, a fresh window.
  - **Met:** progress (`noteProgress`). The episode closes.
- **Rationale:**
  - **Due times:** `nextStage` (`ladder.go:56-75`) computes unresponsive from the quiet `entered_at`. Without re-basing, a 20-hour wait would make unresponsive due the instant the hold ends.
  - **No de-escalation:** "no later than quiet" (spec assumption) keeps escalation monotonic within an episode.
- **Alternatives:** drop back to quiet on every expiry. That de-escalates an unresponsive episode and repeats a stage's alerts.

### R-03 — The away limit spans the whole held spell

- **Decision:** while held, the only due stage is abandonment, at `spell_start + away_limit`. `spell_start` is the earliest `pause.since` or `declared_at` among the current holds, and is recomputed when holds change. *(Superseded by post-plan fold 1: each wait stores its `spell_start`, so a replacement keeps the original start.)*
- **Rationale:** part 1's away limit bounds known absence (Kent Q3, 72 h). Waits must not escape it by replacement. The operator extends waits, not the limit.
- **Tie:** an operator wait at the 72 h cap equals the default limit. If expiry and abandonment fall at the same instant, abandonment wins: the rule order in `core/due.go` places `wait_expired` after the commitment rules. Recorded as a note; the cap stays at or below the limit by default.

### R-04 — `event.report` is a new manager op, with exact matching

- **Decision:** new op `event.report {project, ref}` (session bearer, any member of the project).
  - It meets every open wait in that project whose `awaited.kind == external` and whose `awaited.ref == ref`, compared byte for byte.
  - There is no prefix, case-folding or partial matching (lead, 2026-12-21; C-003).
  - The response lists the met wait ids (possibly empty).
- **Rationale:** `observation.report` is the wrong fit:
  - it is owned by status;
  - it is session-only with grant `observe`, which agents hold for liveness;
  - it is latest-wins per `{source, subject}`;
  - its subject is a closed, frozen enum (`internal/status/observations.go:85-144`).
- **Refs:** the skill recommends ref forms such as `pr:<repo>#<n>` and `ci:<run-id>`. The bus treats them as opaque strings.
- **Alternatives:** widen `observation.report`. That would change a frozen enum and mix telemetry with work.

### R-05 — No new alert rules

- **Decision:** expiry and failure reuse existing alerts:
  - a commitment enters quiet (`commitment_quiet` prompt plus lead alert);
  - a request raises `inactive` in a new episode.
- The only new rule is the **internal** sweep rule `wait_expired` (`core/due.go`), which is never stored as an alert.
- **Rationale:** a new alert rule means changes in about six mirrors: the alert schema, the messaging stored shape and texts, `frozen.go`, the embedded MCP alert copy, the logger allow-list, and the slice-5 enums. The reads show why (`state: expired|failed`, the reason, the ending).
- **Alternatives:** `wait_expired` and `dependency_failed` as alert rules (#496 §5.3). Deferred; recorded under *Not in this mission*.

### R-06 — Request hold through a messaging seam

- **Decision:** `messaging.Waits` interface, set in `api/wire.go` like `SetCommitments`:
  - `Held(tx, delivery) bool`;
  - `Closed(tx, request, outcome)`, called from `closeWork` (`internal/messaging/work.go:393`).

  Messaging behaviour:
  - **On declare,** manager calls a messaging seam to delete the delivery's inactive deadline (`inactive.go:35-39`).
  - **While held,** `armInactive` returns without arming (`inactive.go:24-33`, reached from `onActivity`, `related.go:125-132`), so activity cannot re-arm it.
  - **On clear,** re-arm from now.
  - **On expiry or failure,** bump `EpisodeSeq` and raise the stall and alert directly, through `markStalled` and `StallHook.Stalled`. This does not write a deadline key at now: `applyInactive` re-checks `last_activity + window` and would re-arm instead of alerting.
- **Rationale:** messaging owns `inactive` and cannot import manager (`internal/buildgate/gates_test.go:198-221`). A fresh episode stops the `(rule, delivery, episode)` de-dup (`internal/manager/alerts.go:42`) from swallowing the alert at expiry.

### R-07 — Caps are per-project policy members

**Superseded 2026-12-21 (Kent's ruling on agent-bus#252, relayed by the lead 2026-12-21).** The caps are not policy members. They are named constants in `internal/manager/waits.go` (86400 s, 259200 s for operator waits, 1 renewal), commented as admin settings pending the #252 config file. No core.Expiry fields, no governance shape or digest change. Post-plan fold 5 (`*int`) no longer applies. The text below is kept as history.

*(Terminology, 2026-12-21, agent-bus#252: these members are **admin**-configurable; the admin role uses today's operator credential.)*

- **Decision:** `expiry` gains `wait_max_seconds` (default 86400), `wait_operator_max_seconds` (default 259200) and `wait_renewals` (default 1). All are `omitempty`, so existing digests do not change. There are no program floors: a floor raises a minimum, which is right for alert thresholds and wrong for caps.
- **Spec amendment:** FR-010 is reworded to match (2026-12-21, plan alignment point 5).
- **Validation:** `wait_operator_max_seconds` should not exceed the effective away limit. If it does, the away limit still applies; this is documented, not refused.

### R-08 — No MCP tools; CLI and skill only

- **Decision:** no wait tools on MCP. The frozen slice-4a tool list stays unchanged, as part 1 did for commitments. The skill teaches the CLI.

### R-09 — #244 under the lean rule

**Fold into the files this mission touches:**
- **Validator:** the shared exactly-one validator for the commitments request side and messaging, keeping migration's `record_corrupt` separate;
- **Scan and decode:** one commitment scan, decode and filter helper, which waits can reuse for their own scans;
- **Named read:** reuse `loadCommitment` for the named read;
- **SetAway comment:** keep and withdraw clear `pause` as a terminal exception;
- **CLI `oneOf`:** narrow handling, because WP02 adds CLI shapes there anyway.

**Coverage, likely in normal use:**
- the seat-owner branch of `commitment-end`;
- the roster role-owner branch.

**Kept as notes:**
- C-002 snapshot evidence;
- the lead-absence live-at-deadline branch;
- the leave and remove departure hooks;
- the withdraw replay after losing lead;
- retained-scan cost.

#244 closes from the PR, with those notes restated.

## Calls recorded (lean rule notes)

- **Overlapping waits:** each wait expires on its own. A commitment held by two waits enters quiet at the first expiry only if no other hold remains; otherwise the expired wait is recorded and the hold continues. This is a note: an expiry alert fires only when the hold actually ends.

  ⚠ This refines the spec's "an expiry raises at once, even while other waits stay open". The spec is amended to match (2026-12-21): raising while still held would prompt an owner who is legitimately waiting on something else.
- **Event before wait:** not stored; the reporter reports again.
- **Report from a lost member:** refused by standing like any write. A replay re-checks.
- **Restart:** deadlines are absolute. The first sweep after a reopen applies each passed expiry once (`catchup.go`).

## Post-plan review folds

Codex (gpt-6.1-sol, medium effort, read-only, against `feat/commitments` 20b91b0) reviewed the plan on 2026-12-21. Verdict: ready-with-fixes, with seven findings, all folded (lean rule: the four likely ones must be fixed; the three plausible ones are cheap, and two occur in normal use). Review text: worker evidence `i114w/postplan-review.md`.

1. **Likely: the away spell could be reset by replacement waits.** *Fold:* each wait stores `spell_start`.
   - At declare, if the commitment is already held, `spell_start` is the current spell's start: the earliest `spell_start` of its open waits and its `pause.since`. Otherwise it is `declared_at`.
   - The spell start is always the minimum over current holds, so handing over from wait A to overlapping wait B keeps A's start.
   - An operator pause set while waits hold records `pause.since` = the current spell start, so a wait-to-pause handover keeps it too. That is a one-line change in `SetAway`.
   - This supersedes R-03's "recomputed from current holds". Owned by `commitment-wait`, in an overlap, replacement and tie sequence.
2. **Plausible: renewal inheritance could be bypassed by parallel waits.** *Fold:* drop inheritance. The renewal budget is the **sum** of non-operator renewals over every wait, whatever its state, with the same `{project, subject, awaited.kind, awaited.ref}`. It is computed by a scan inside the declaring or renewing transaction. A renew is refused when the sum reaches `wait_renewals`. Owned by `wait-end`, with the A/B/C interleaving.
3. **Likely: a request expiry ignored remaining holds.** *Fold:* the last-hold rule applies to deliveries as it does to commitments.
   - Each wait becomes terminal at once.
   - `inactive` is re-armed (clear or met) or raised (expiry or failure) only when no open wait still holds the delivery.
   - `work.read` returns `waits`, an array of all open waits, not a single `wait`.
   - Owned by `work-wait`, with an overlap step.
4. **Plausible: a release left waits attached.** *Fold:* when the holder releases a request (`work.defer`, reconciliation's `enterPending`), messaging calls `Waits.Released(tx, delivery)` in the same transaction, which clears that delivery's open waits with no alert. Every expiry, met or failure callback first checks that the obligation is open and the delivery is leased to the wait's declarer; otherwise the wait is cleared. Owned by `work-wait`, with a defer and re-begin step.
5. **Likely: an explicit `wait_renewals: 0` would be erased.** *Fold:* `core.Expiry.WaitRenewals` is `*int`. nil means the default 1; an explicit 0 means no renewals. The governance digest rows cover omission against an explicit 0, through publication and reload.
6. **Plausible: historical retry receipts lack `waits`.** *Fold:* `commitment_view.waits` is `omitempty`, absent when empty, so replayed pre-upgrade receipts still validate. The NFR-006 rehearsal includes one retained receipt replay.
7. **Likely: the seam was one-way and was declared after its first caller.** *Fold:* two narrow, error-returning, in-transaction interfaces, both declared and wired in **WP01**:
   - **manager → messaging, `manager.Requests`:**
     - `Holder(tx, request) (delivery, seat, leasedOpen bool, err)`, which validates a request subject;
     - `Suspend(tx, delivery) error`, which deletes the inactive deadline;
     - `Resume(tx, delivery, from time.Time) error`, which arms `inactive` at `from + window`. It takes an explicit start because `armInactive` uses `LastActivityAt`, so a clear re-arms from now;
     - `Raise(tx, delivery) error`, which does `EpisodeSeq++`, marks the stall and raises the alert.
   - **messaging → manager, `messaging.Waits`:**
     - `Held(tx, delivery) bool`;
     - `Closed(tx, request, outcome) error`;
     - `Released(tx, delivery) error`.

   WP02's close hook and WP04's suspension use these. No other lifecycle machinery is added.
