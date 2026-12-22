---
work_package_id: WP04
title: The admission rule, the lapse, the hold's end and the away exits (IC-02 core)
dependencies: [WP03]
requirement_refs:
- FR-001
- FR-003
- FR-004
- FR-010
- NFR-001
- NFR-005
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: d4d1244e58ab50e7239a87cdef8ecad6f4e008e2
created_at: '2026-12-22T03:49:17.578368+00:00'
subtasks: [T016, T017, T018, T019, T020, T021]
phase: Phase 2 — Foundation (mission C waits on WP03)
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: [internal/membership/windows.go]
execution_mode: code_change
model: ''
owned_files: [internal/membership/expiry.go, internal/membership/rules.go, internal/membership/sessions.go, internal/membership/floor.go, internal/membership/choices.go, internal/membership/remove.go, internal/membership/presence.go, internal/membership/reset.go, internal/membership/seat_evidence.go, internal/membership/windows.go, internal/api/pipeline.go, internal/api/renew.go, internal/api/longpoll.go, internal/core/due.go, internal/manager/catchup.go, internal/api/api.go, internal/api/observe.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – The admission rule, the lapse, the hold's end and the away exits (IC-02 core)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP04 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] A lapse makes a live session `away` at its lease deadline, with no stall, no `assignee_gone` and no seat change; claims stay `leased` (FR-001, D6 as amended by D109).
- [ ] One membership function, `advance(session, now)`, applies every due transition (lapse → `away`, `held_until` → `gone`, `retire_deadline` → `retired`) at its own effective time, for both the request path and the sweeper (AD-11; data-model.md "Admission").
- [ ] An away session's next external session-authenticated call before `held_until` returns it in place: same id, credential and incarnation, state and presence `idle`, then any supplied presence (FR-003, AD-2). A call at or after `held_until` takes the gone path (FR-004, NFR-005).
- [ ] A business refusal of the returning call commits the return and does not commit the refused work.
- [ ] Held-poll rescans, every post-wait snapshot (including a quiet timeout) and the write-rollback re-auth are internal rechecks that never return a session (round-3 fix 1).
- [ ] `session remove`, base revocation, restore and a confirmed stop all act on an away session at once (FR-010); a restart neither shortens nor extends a hold and replays no transition twice (NFR-005).
- [ ] `AwayHold` (72 h) and `ResumeWindow` (7 days) are code constants in `windows.go` with no flag, policy member, skill text or MCP tool (NFR-001).
- [ ] Every retire site records `retirement {cause, at}`; removing or revoking a rule-retired session sets `deliberate` as an effect, and the removal readback shows the cause.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when two artifacts differ: spec amendments A-n, then research.md R-17, then R-16, then R-14, then the rest. data-model.md "Admission" and the session transition table are the single source for this WP (charter P4).
- Go 1.27.4, existing modules only. No new dependency, no compatibility reader, no test-only override of the two admin constants (R-10).
- Use temporary fixtures and generic references. Never print credentials, bearers or launch proofs in diagnostic evidence.
- **Mission C.** `seat-entry-point-01MACZKV` (lab-worker-c) calls this WP's `advance`: its `resumeSeat` consumes B's same-session eligibility, built on the states this WP produces. Keep `advance` exported or reachable by name, and tell the lead its final name and signature. `internal/membership/seat_join.go` and `seat_start.go` are mission C's: do not edit them.
- **Rulings that touch this WP.**
  - A-3: SC-005 is per command. A forced cancel withdraws the named delivery; `session remove` ends the session and its claims stall as today.
  - A-4: an explicit `session join` on an away session rotates and bumps (WP08 does the rotation). Only the ordinary-call return keeps the credential, which is this WP.
  - A-5: every pre-cutover retirement is deliberate (WP03 migrates it); this WP never reads `last_change` to infer a cause.
  - A-6: a non-resumable retired session is refused `not_member` with `data.reason = "session_retired"` (WP08 decides). The join gate this WP widens must pass that refusal through.
  - A-1 and A-2 are WP08's, but this WP's retirement record carries the `at` that the 7-day window counts from.
- **Directive 6.** The bus decides away, the hold's end and the return, and returns exact commands; skill text carries no logic. Do not add client-side inference anywhere.
- **Code facts, verified on `main` at 218db550 (the checkout's tree):**
  - `endLease` (`internal/membership/expiry.go:49-96`) is the only place a lapse takes effect; `retire` is `expiry.go:98-108`.
  - The sweeper rule switch is `rules.go:28-58`; the lease and retirement match is `rules.go:47-52`.
  - `Authorize` is `sessions.go:189-228`; `expiredSession()` is `sessions.go:230-234` (research cites `:232-236`).
  - The pipeline: `snapshot` is `internal/api/pipeline.go:30-187`, `writable` is `:48`, the rollback defer is `:60-86`, `authorize` is `:193-319`, and the join gate is `:266-301` (plan cites `:256-289`).
  - Long poll: `internal/api/longpoll.go:29-67`; the loop's snapshot is `:62`, called with `scanning = !expired`, so a quiet timeout runs as a first admission today.
  - The write-rollback re-auth is `internal/api/renew.go:13-27` (`writeRenewalTime`), which calls `Authorize` at the old deadline inside a `storage.RollbackThen`.
  - `storage.RollbackThen` (`internal/storage/tx.go:13-26`) discards the update and runs a fresh one under the same writer lock; a `*contract.Refusal` with `Commit` set commits its transaction (`tx.go:54-62`).
  - Due ordering: `core.CompareDue` and `ruleOrder` (`internal/core/due.go:21-58`). Catch-up: `manager/catchup.go:11-26` skips only `session_lease`; the restart floor is `membership/floor.go:11-37` and reads `sessionRecord.live` only.
  - Occupancy: `choices.go:26-36` counts `live() || gone`.
  - Retire sites: `remove.go:76-78` (already departed is `unchanged`), `depart` `remove.go:119-151`, `RetireAgentSessions` `presence.go:155-169` (base revocation from `identity/ops.go:165`), `RetireAll` `reset.go:12-25` (restore from `api/reset.go:49`), confirmed stop `seat_evidence.go:111-125` (`releaseLaunch` calls `endLease(..., true)` only for a live session).
- **Other owners.**
  - WP03 owns the format-5 record fields, `core.SessionView`, `membership/api.go` (`Deps`, `Holds`, `LeadHook`) and `shapes.go`.
  - WP05 owns messaging's stall and inactive side, roster and the reader sweep, and consumes this WP's effective-state reader.
  - WP06 owns the away note, and adds its lapse call site in `expiry.go` (its listed out-of-map edit).
  - WP07 owns the commitments side of the away hook, and wires it in `wire.go`.
  - WP08 owns the continuity join, the resume decision and `join.go`.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP04 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
  - Tests go in the existing `_test.go` siblings of owned files (`expiry_test.go`, `sessions_test.go`, `rules_test.go`, `floor_test.go`, `remove_test.go`, `reset_test.go`, `choices_test.go`, `internal/api/pipeline_test.go`, `longpoll_test.go`, `renew_test.go`, `internal/manager/catchup_test.go`).
  - This WP owns `internal/api/api.go` and `observe.go` (tasks.md). One out-of-map edit is possible: `membership/api.go` (WP03), only if you choose a `Deps` field over the type-assertion seam in T016. Record either.
- **gofmt before every push** (`gofmt -l` must print nothing).
- This WP touches no freeze row (WP01 owns D109). If any edit does touch one, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare `#N` issue references anywhere: write `agent-bus#231`, never `#231`.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP04 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T016 – `windows.go`; `advance(session, now)`; split `endLease`; rule `away_hold`; due ordering

**Purpose**

One deadline function for the request path and the sweeper (AD-3, AD-11), and the two admin constants (AD-8, NFR-001).

**Steps**

1. Create `internal/membership/windows.go` with `AwayHold = 72 * time.Hour` and `ResumeWindow = 7 * 24 * time.Hour`. Add a comment saying they are deliberately code constants that the agent-bus#252 admin settings file (package `internal/adminsettings`) does not hold, and noting that `AwayHold` equals the commitment away limit's default but is a separate setting (NFR-001). Nothing else reads them from configuration.
2. Add a rule name `away_hold` (data-model.md "Session record": deadline index entry `[unix_ms, "away_hold", sessionID]`). Use the constant WP01 put in `internal/contract` if it exists; otherwise add `RuleAwayHold = "away_hold"` beside `RuleSessionLease` in `internal/core/due.go:3-19`.
3. In `ruleOrder` (`due.go:37-58`), give `away_hold` an order below the default `8` that `commitment_abandoned` takes, so it sorts first at equal times (R-14 finding 14). Recommended: just after `RuleRetirement`, shifting no existing relative order.
4. Split `endLease` (`expiry.go:49-96`) into two steps. The names are yours; recommended `lapse` and `holdEnd`.
   - **lapse(tx, r, at = lease deadline):**
     - set `state = away`, `away_since = at` and `away_episode++`;
     - delete the `session_lease` deadline and write `away_hold` at `at + AwayHold`;
     - record the rule change `session_lease` (as `ruleChange` does today);
     - call `leadDeparted` once, decided before the change, exactly as `expiry.go:53` and `:95` do now;
     - `recordIdle(tx, id, zero, false)`;
     - call the away hooks (step 6).
     - It does **not** call `StallHeldBy`, `noteAssignee` or `seatSessionEnded`.
   - **holdEnd(tx, r, at = held_until):** today's effects at `at`, under rule change `away_hold`:
     - set `state = gone`;
     - `retire_deadline = at + retirement_seconds` (`expiryFor`, `sessions.go:172-182`);
     - delete `away_hold`. `retirement` stays null: a hold end makes the session gone, not retired. The rule sets `retirement {cause: rule, at: retire_deadline}` only when it later retires the gone session (data-model.md);
     - `seatSessionEnded`, `StallHeldBy(tx, id, at)`, `noteAssignee(tx, id, at, false)`;
     - clear `away_since`;
     - call `SessionBack` (the pause clears at hold end; data-model row `away → gone`);
     - **no** `leadDeparted`, because lead absence is not reopened (R-14 finding 13).
   - **stopped = true** keeps today's direct path to `gone` from live, and gains the away branch in T019.
5. Write `advance(tx, r *sessionRecord, now)`. It loops while a transition is due, applying each at its own effective time:
   - live with `lease_deadline <= now` → lapse at the lease deadline;
   - away with `held_until <= now` → holdEnd at `held_until`;
   - gone with `retire_deadline <= now` → `retire` at `retire_deadline`.
   It returns whether anything was due. In a read-only transaction it must not write: give it a check-only mode that only reports the effective state and whether a transition is due. The same function serves `Apply` (step 7), `Authorize` (T017) and the effective-state reader (step 8). Boundary: `held_until` itself is not "before" the hold's end, so a call at exactly `held_until` sees `gone` (`lx-away-hold-boundary`).
6. **The away hook seam.** Commitments are written only through manager (P3), so the lapse and every away exit reach manager and messaging through hooks. Declare both in `expiry.go`; the names are yours, and these are recommendations.
   - `AwayHook` with `SessionAway(tx, view core.SessionView, episode uint64, at time.Time) error` and `SessionBack(tx, view core.SessionView, at time.Time) error` (R-7). Call it only when `s.deps.LeadHook` also implements it: manager is already wired as the lead hook (`internal/api/wire.go:121`), so no new `Deps` field or wiring is needed. WP07 implements it and adds the compile-time assertion in `wire.go`.
   - `AwayHolds` with `HoldAway(tx, sessionID, at)` and `HoldReturn(tx, sessionID, at)`. Call it when `s.deps.Holds` implements it, the same pattern as `noteAssignee` (`membership/api.go:49-58`). WP05 implements it in messaging.
   - Call `SessionAway`/`HoldAway` at the lapse. Call `SessionBack`/`HoldReturn` on return. Call `SessionBack` at hold end and at every away exit (T019).
   - Pass effective times, never `tx.Now()`: the pause's `since` must equal `away_since` so that the abandon deadline and `held_until` tie, and `away_hold` wins.
   - Both hooks are no-ops until the owning WP lands. Your Go tests use a fake lead hook and a fake holds that implement them.
7. In `Apply` (`rules.go:28-58`), handle `away_hold` the way `session_lease` is handled: load the session, match the captured deadline against `away_since + AwayHold`, and call `advance`, or `holdEnd` directly. A stale index entry is deleted. `Due` needs no change: it already scans every membership deadline.
8. Export a read-only effective-state reader for other owners. Recommended: `EffectiveSession(tx, id string, now time.Time) (core.SessionView, bool, error)`, which runs `advance` in check-only mode on a copy and writes nothing. WP05 uses it for roster, assignment and forced cancel (data-model.md "Effective state of another session"). A lead's request never counts as the target's return.
9. `sessionView` (`sessions.go:155-170`) fills the view's `away {since, held_until}` and `retirement` from WP03's record fields. Check first whether WP03 already did this; if it did, leave it.

**Files**

- `internal/membership/windows.go` (new), `expiry.go`, `rules.go`, `sessions.go`, `internal/core/due.go`.

**Validation**

- [ ] `advance` is the only code that decides lapse, hold end and retirement times.
- [ ] A lapse writes no stall, no `assignee_gone`, no seat change; the hold end writes exactly today's effects, dated `held_until`.
- [ ] `away_hold` sorts before `commitment_abandoned` at equal times (a `due.go` table test).
- [ ] Check-only `advance` writes nothing (a test with a read-only transaction).

**Edge cases / notes**

- The retirement window shorter than the hold (spec edge case): the hold still runs to its end; retirement counts from `held_until`.
- A handover lease keeps its own expiry; `handover_uncertain` may fire while away (R-14 finding 15). Don't suppress it.

### Subtask T017 – Pipeline admission: writable rerun on due transitions; call kinds; return survives a business refusal; presence on return; join gate widened

**Purpose**

Apply the admission rule to every session-authenticated call (AD-2, AD-11; R-14 finding 9; R-16 item 2; R-17 note 1n).

**Steps**

1. **Call kinds.** `Authorize` must tell three kinds apart (data-model.md "Admission").
   - **first external admission:** any session-authenticated operation; an away caller with `now < held_until` returns in place;
   - **continuity join:** an away caller is eligible but is **not** returned here, because WP08's join returns it with rotation (A-4). Answer as the gone path does today, `session_expired`, so the join handler runs;
   - **internal recheck:** never returns a session.
   Carry the kind either as a parameter to `Authorize` or as a sibling method. Either way the `SessionGate` interface in `internal/api/api.go:22-28` changes (owned by this WP).
2. **The return** (sessions.go, in `Authorize`, after `advance`), in this order:
   - `state = idle`, `presence = idle`;
   - start a lease from `now` (`leaseWindow`/`writeLease`);
   - delete `away_hold` and clear `away_since`;
   - set `returned_at = now` (tasks.md D-2; WP05's inactivity baseline);
   - call `HoldReturn` and `SessionBack`;
   - call `LeadHook.LeadArrived` when the session is its project's lead (data-model row `away → idle`; `acknowledge.go:251` shows the call).
   Same credential, same incarnation. The operation's own presence (for example `session.refresh` with `presence`) is applied afterwards by its handler through `Activity`, so a plain return reads presence `idle` and a supplied one reads `working` (R-17 note 1n).
3. **The writable rerun.** `snapshot` runs a pure read (`wake.self`, `seat.status`) and the status operation read-only (`pipeline.go:48-52`). When check-only `advance` reports a due transition, **or** an away caller that a first admission would return, return a sentinel error from `Authorize` (recommended `membership.ErrAdmissionWrite`). On the sentinel, `snapshot` runs one `h.store.Update`:
   - it calls `beforeWrite`, sets the time and the command change, authenticates again, runs `Authorize` writable as a first admission, and commits;
   - then it reruns the read-only view once. A second sentinel is an internal error, not a loop.
   This replaces `sessions.go:206-208`, which returns `session_expired` from a read-only transaction. Writable runs (every other GET and every POST) already authorize in a write transaction, and need no rerun.
4. **A return survives a business refusal.** Today a non-committing refusal rolls back the whole update, return included. Mirror the existing `lockoutWrite` pattern (`pipeline.go:33`, `:60-86`, `:196-209`):
   - when `Authorize` applied any due transition or a return, record `admissionWrite func(*storage.Tx) error`, which reapplies `advance` and the return on a fresh transaction at the same `now` and the same change;
   - in the rollback defer, when the error is a non-committing `*contract.Refusal`, or a handler's `storage.RollbackThen`, and `admissionWrite != nil`, compose a `storage.RollbackThen`: `beforeWrite`, then `lockoutWrite` if set, then `admissionWrite`, then the original fallback, or `refusal.Committing()`.
   - `Store.Update` holds the writer lock across both transactions (`tx.go:18-26`), so the fresh transaction sees the same pre-state and the replay is deterministic. The rejected work is never replayed.
   - A committing refusal already commits everything, the return included.
   - An internal (non-refusal) error rolls back everything; the next call returns the session again. That's acceptable.
5. **The join gate** (`pipeline.go:266-276`). Admit a session bearer whose stored state is `away`, `gone` or `retired`; today only `gone` passes. Membership then decides.
   - A `not_member` refusal carrying `data.reason = "session_retired"` (WP08's resume decision) passes through unchanged, as a committing refusal.
   - Any other `not_member` stays `forbidden("base").Committing()` (`:293-294`).
   - Update the comment at `:288`.
   - Keep `IsLaunchChannelConfirmation` excluded, as now.
6. A first admission of an overdue stored-live row applies the lapse at the lease deadline and then returns the session in the same transaction. This is the `lx-away-overdue-pure-read` path. The `session_away` record that WP06 creates at that lapse is kept until published (data-model row `away → idle`).

**Files**

- `internal/membership/sessions.go`, `internal/api/pipeline.go`, `internal/api/api.go` (interface only).

**Validation**

- [ ] `lx-away-return-read`, `lx-away-return-pure-read` and `lx-away-return-write` pass; no session-authenticated call returns `session_expired` within the hold.
- [ ] `lx-away-business-refusal`: the session is live afterwards, and the refused work left no record (a pipeline Go test asserts both).
- [ ] `lx-away-overdue-pure-read` asserts the effective lapse and retirement timestamps.
- [ ] A join from away, gone or rule-retired reaches the join handler; a plain `not_member` still maps to `forbidden(base)`.

**Edge cases / notes**

- The hosted second pass (`longpoll.go:35-37`) reruns the same external request after suite admission; any return already committed in the first pass. Treat it as a first admission.
- `RenewIfStillLive` (`renew.go:59-64`) keeps reading the stored state; an away caller is never renewed by it because admission already returned it.

### Subtask T018 – Held polls and rollback re-auth are internal rechecks (round-3 fix 1)

**Purpose**

No internal snapshot returns a session; a held poll that meets an away caller ends empty (R-17 item 1; R-14 finding 9).

**Steps**

1. Add a call-kind argument to `snapshot` (recommended `recheck bool`), separate from `scanning`. `scanning` keeps controlling read renewal of a live caller; `recheck` controls whether an away caller may return.
2. In `execute` (`longpoll.go:29-67`), the first snapshot (`:41`) and the non-wait path (`:31`, `:36`) are first admissions. **Every** snapshot in the loop at `:62` is a recheck, including the timeout snapshot where `expired` is true: today that one runs with `scanning = false`, which is the round-3 blocker.
3. In a recheck, `advance` still applies a due lapse (it commits as a committing refusal), but the caller is not returned. The snapshot then reports "not live". `execute` ends the hold with the **empty page from the first snapshot** and no error, and the client's next external request returns the session (data-model "Admission", third row). Recommended: `Authorize` in recheck mode returns `expiredSession().Committing()`, and `execute` maps that refusal, on a recheck only, to the held empty reply.
4. The write-rollback re-auth (`renew.go:13-27`) runs `Authorize` at the old deadline as a recheck: it applies the lapse at that deadline and never returns.
   - The artifacts don't name the refusal the write then gets. Keep today's committing `session_expired` (with WP09's command once it lands), and say so in the hand-in.
   - quickstart row 6 owns this with a pipeline Go test.
5. A recheck of a still-live caller behaves exactly as today: an intermediate empty rescan doesn't renew, and the final snapshot renews (`api.go:31-36` contract on `requestNotifier`).

**Files**

- `internal/api/longpoll.go`, `internal/api/pipeline.go`, `internal/api/renew.go`, `internal/membership/sessions.go`.

**Validation**

- [ ] `msg-held-read` (extended by WP02): a held read crossing a lapse ends empty after a notification **and** on a quiet timeout, and an independent reader sees the session still `away` until its next request.
- [ ] A pipeline Go test drives a write whose renewal time passes its deadline, and asserts the session is `away`, not returned.
- [ ] A long-poll Go test asserts the timeout snapshot is a recheck (red on today's `scanning=false` path).

**Edge cases / notes**

- Don't make the loop return a refusal to the client for a recheck of an away caller; the reply is the empty page.

### Subtask T019 – Away exits: confirmed stop dated from evidence; remove, revoke, restore; occupancy while away

**Purpose**

Every way out of `away` is one transaction, and the lead can end a hold at once (FR-010, SC-005 per A-3; R-14 finding 12; R-16 item 10).

**Steps**

1. **Confirmed stop** (`seat_evidence.go:111-125`). `releaseLaunch` calls `endLease(..., true)` for a live **or away** bound session. From away:
   - the gone effects and `retire_deadline` are dated from the accepted stop evidence time (`c.Now`), not the old lease deadline;
   - remove `away_hold`, clear `away_since` and call `SessionBack` in the same transaction.
   Launch, epoch and evidence checks are unchanged.
2. **`depart`** (`remove.go:119-151`), used by `session remove`, revocation and restore. From away:
   - the deadline to remove is `away_hold` at `away_since + AwayHold` (today it picks `session_lease` or `retirement`);
   - call `SessionBack`, and keep today's `StallHeldBy`, `noteAssignee` and `seatSessionEnded` at `at`;
   - `leadDeparted` is decided by `leadCandidate`, which requires `live()`, so an away lead is not reported twice.
3. `session remove` on an away session works at once. Its preview (`remove.go:79-91`) lists the held claims as today.
4. `RetireAgentSessions` (`presence.go:155-169`) and `RetireAll` (`reset.go:12-25`) already select non-departed rows, so away rows are included; check them with a test.
5. **Occupancy** (`choices.go:26-36`): count `live() || away || gone` (data-model.md "Occupancy"). The conversation index is untouched by the lapse, so an away session keeps it.
6. The data-model's "close the note episode" at exits (R-14 finding 12) is superseded by the publication-driven note (R-14 finding 13; data-model.md "Alert"): exits do not touch the alert record. WP06 owns it.

**Files**

- `internal/membership/seat_evidence.go`, `remove.go`, `presence.go`, `reset.go`, `choices.go`, `expiry.go`.

**Validation**

- [ ] `ses-remove` (away variant) and `work-force-cancel-away` see an away holder removed or released at once (the cancel guard itself is WP05's).
- [ ] A confirmed stop during away dates `retire_deadline` from the stop evidence (Go test).
- [ ] Occupancy counts an away session; a menu offers no slot that an away session holds.

**Edge cases / notes**

- Restore advances the identity epoch before retiring (IC-02 reader table), so old bearers fail authentication; no extra check is needed here.

### Subtask T020 – Restart: catch-up applies `away_hold` and `retirement` before readiness; the floor only for live rows

**Purpose**

A restart neither shortens nor extends a hold, and sends no second note (NFR-005; R-14 finding 8).

**Steps**

1. `CatchUp` (`manager/catchup.go:11-26`) skips only `session_lease`, so `away_hold` and `retirement` that fell due during downtime are applied in deadline order, each at its deadline, through `Apply` → `advance`. Keep that. If `away_hold` needs no special case, the only change here is a test; don't add code for its own sake.
2. Confirm the order at startup (`internal/api/run.go:248`: catch-up, then `RestartFloor`, then `PublishOpenAlerts`). The floor (`floor.go:11-37`) reads `sessionRecord.live`, so stored away rows keep `away_since` and are never floored. A stored live row keeps today's restart grace. A lapse after the floor follows the new path to `away`.
3. A retirement due after the hold's end during the same downtime is applied in the same catch-up loop, because `collectDue` is re-read per instant (`catchup.go:12-25`).
4. Write a Go test with a store holding one away row whose hold and retirement both fell due during downtime, and one live row. After restart, the away row is `retired` with `retirement.at` equal to its stored `retire_deadline`, and the live row is floored.

**Files**

- `internal/manager/catchup.go` (test only unless a change is needed), `internal/membership/floor.go`, `internal/membership/rules.go`.

**Validation**

- [ ] `lx-away-restart` (downtime crossing the hold and retirement) passes.
- [ ] No transition is applied twice after a restart (the `rules.go` captured-deadline match makes a second application a no-op).

**Edge cases / notes**

- The note's no-duplicate rule is WP06's; this WP only guarantees that the lapse isn't replayed.

### Subtask T021 – Retirement cause at every retire site; deliberate supersedes rule; removal readback shows the cause

**Purpose**

An explicit cause replaces inference from `last_change` (R-2, P16), and a deliberate removal sticks (R-14 finding 3).

**Steps**

1. `retire` (`expiry.go:98-108`) sets `retirement = {cause: "rule", at: retire_deadline}`: the effective instant, not the transaction clock.
2. `depart(..., "retired", at)` sets `retirement = {cause: "deliberate", at}`. `left` sets no retirement.
3. `remove` on a retired session (`remove.go:76-78`):
   - with `retirement.cause = "rule"`: set `deliberate`, keep `at`, save, and answer `ok` with a `session_record` effect `applied`;
   - with `deliberate`: `unchanged` as today.
   Recompute the dry-run digest so it lists that one effect.
4. `RetireAgentSessions` (base revocation): also select rule-retired rows and set `deliberate` on them, with an effect.
5. The removal readback (`departureResult`, `remove.go:153-159`) returns the session view with `retirement` (the cause and `at`), via T016 step 9. Only an authorized reader gets it: the existing project check at `remove.go:67-75` stays.
6. No code reads `last_change` to decide a cause. Search for any such read and remove it.

**Files**

- `internal/membership/expiry.go`, `remove.go`, `presence.go`, `sessions.go`.

**Validation**

- [ ] The removal half of `join-resume-after-removal` (the effect, then the readback `rule → deliberate`) passes. The refusal half is WP08's.
- [ ] `ses-remove`, `cli-remove-confirm` and `cli-remove-unknown-effect` still pass, or have WP02's reclassification.
- [ ] A revocation over a rule-retired session reports an effect.

**Edge cases / notes**

- A-5: format-4 retirements arrive already `deliberate` (WP03). Don't special-case them.

### Join gate pass-through (tasks.md, WP04)

The widened join gate (`internal/api/pipeline.go:266-301`) must pass a `not_member` refusal that carries `data.reason = "session_retired"` through unchanged. Today the gate turns `not_member` into `forbidden` `base` (`:293-294`), which would hide the tag WP08 adds. Add a pipeline test that a tagged `not_member` from membership reaches the client intact. An untagged `not_member` keeps today's mapping.

### NFR-001: the windows stay constants (analyze F4, D-6)

Add one small Go test beside `windows.go`: no CLI flag, MCP tool schema member or policy type member names or reads `AwayHold` or `ResumeWindow`. Match names and references, not values: the 72-hour commitment away limit (`internal/manager/ladder.go:23` `defaultAwayLimitSeconds`, `commitment_away_limit_seconds`) is a separate, configurable setting and must stay unchanged (NFR-001; analyze N1). A source scan over `internal/cli`, `internal/wake/testdata/tool-schema-bundles.json` and the policy types is enough; no framework (lead m-uu656s921ouznn5o1yuj3u1hje). Write it red first by temporarily naming one in a flag. Quickstart row 23.

Also owned here: `internal/api/api.go` (`SessionGate`) and `internal/api/observe.go:53-54` (the log rule allowlist, which gains `away_hold`). D-2: an in-place return writes the session's `returned_at`.

## Test Strategy

- **Red first.** Write each Go test before its code and record the observed base failure in the commit message. Every test names the risk it guards, with one owning test per behaviour:
  - `advance` ordering and boundaries: membership;
  - the business-refusal survival and the rollback re-auth: pipeline;
  - the windows stay constants (quickstart row 23, NFR-001): the small source-scan test beside `windows.go`;
  - the timeout recheck: long poll;
  - restart: catch-up.
- **Contract vectors this WP makes pass** (WP02 wrote them with pending markers; remove the marker for each one that passes here):
  - `lx-away`, `lx-away-return-read`, `lx-away-return-pure-read`, `lx-away-return-write`, `lx-away-hold-boundary`, `lx-away-restart`, `lx-away-business-refusal`, `lx-away-overdue-pure-read`;
  - the reclassified `lx-gone`, `lx-retired`, `lx-expired-before-sweep`, `lx-restart-floor`, `lx-restart-floor-live`;
  - the extended `msg-held-read`;
  - the K-15 rows whose only missing behaviour is the lapse and hold split: `st-request-expiry`, `program-standing-gone`, `join-workspace` (check only), `cli-lost-begin`, `gov-republish`, slice-4 `seat-ready`, slice-5 `retention.json`;
  - the `ses-remove` away variant.
  Where a vector also needs WP05–WP08 behaviour, leave its marker and name the WP in the hand-in.
- **Vectorgate** on a `contractclock` build:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-5-contracts
```

  Add WP02's format-4 historical secondary as CI passes it. Multi-day crossings use logical `schedule` steps, never a multi-day `wait` (R-10).
- **Targeted tests:** `go test -count=1 ./internal/membership/... ./internal/api/... ./internal/core/... ./internal/manager/...`, plus `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire` (`ci.yml:46`).
- Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done-when checks are backed by evidence.
- [ ] Changed surfaces match WP01's schemas, catalogue, freeze row D109 and WP02's vectors.
- [ ] Reproduce-first cases keep their regression test, and the commit message records the observed base failure.
- [ ] Relevant package tests and the three vectorgates pass. Any vector still marked pending is named with its owning WP.
- [ ] No unrelated refactor, new module, compatibility shim, test-only constant override or unrecorded out-of-map edit.
- [ ] `gofmt -l` is clean.
- [ ] The hand-in records the checks run, failures, limitations (including the rollback re-auth refusal choice in T018), `advance`'s final name for mission C, and the exact review subject.

## Risks

- **A business refusal must not roll back the return, and rejected work must not commit** (tasks.md). The replay in T017 step 4 reapplies only admission; review it line by line.
- A recheck that returns a session would let a background rescan mask an absence (round-3 fix 1).
- Dating any gone effect from `tx.Now()` instead of `held_until` or the stop evidence would shift alarms and the retirement window.
- Hooks called with the transaction clock would break the 72-hour tie with `commitment_abandoned`.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Fable 5.2, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort. **The post-merge whole-diff reviewer starts with this WP's admission rule** (AD-11; data-model.md "Admission").

- **Round-3 fix 1 (research.md R-17 item 1):** a quiet held poll's timeout snapshot used `scanning=false`, like first admission. Check that every post-wait snapshot, including a quiet timeout, is an internal recheck that never returns a session.
- **R-17 note 1n:** the writable rerun fires on **any** due transition, not only for an away caller. Check with `lx-away-overdue-pure-read`. Check presence `idle` on a plain return and `working` when supplied.
- **The tasks.md risk:** a business refusal must not roll back the return, and rejected work must not commit. Inspect the `RollbackThen` composition and its Go test.
- Check `advance` applies each transition at its effective time and is the single decision point for the request path, the sweeper and the effective-state reader.
- Check the away exits: confirmed stop dated from evidence, remove, revoke and restore remove `away_hold` and call `SessionBack` in one transaction.
- Check the restart: catch-up before the floor, and no live-only floor on away rows.
- Check the retirement cause at every site, and that `rule → deliberate` is an effect with readback.
- Check the owned-file boundary against tasks.md, and every out-of-map edit has an `add-history` note.
- Apply the two-round cap.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.
