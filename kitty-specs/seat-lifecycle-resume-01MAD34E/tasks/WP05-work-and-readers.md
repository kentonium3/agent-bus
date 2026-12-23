---
work_package_id: WP05
title: Work while away, effective target state and the reader sweep (IC-02 messaging and roster)
dependencies: [WP04]
requirement_refs:
- FR-001
- FR-004
- FR-009
- FR-010
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: 0f5b5d684b2f7ea787159f6c48fdd0dc98acd85e
created_at: '2026-12-22T06:18:12.240711+00:00'
subtasks: [T022, T023, T024, T025]
phase: Phase 3 — Behaviour on the foundation (parallel after WP04)
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [internal/messaging/stall.go, internal/messaging/inactive.go, internal/messaging/obligations.go, internal/messaging/cancel.go, internal/messaging/work.go, internal/messaging/program_access.go, internal/messaging/related.go, internal/messaging/pending.go, internal/roster/**, internal/cli/shapes.go, internal/membership/standing.go, internal/membership/lead.go, internal/membership/seats.go, internal/install/hosted_feature.go, internal/messaging/api.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – Work while away, effective target state and the reader sweep (IC-02 messaging and roster)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP05 --note "..."` (stored in the status event log).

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

- [ ] While a holder is away, its leased claims stay leased with no alarm, and its pending assignments raise no `not_begun` or `assignee_gone`. Both alarms fire only after `held_until`, as today (FR-001, FR-004, SC-001).
- [ ] At the lapse, the active `inactive` stall on each leased claim ends (its published message stays as history), and open unpublished absence-derived episodes close. On return, both clocks re-arm from a return-time baseline in a new episode, writing no work progress (R-16 item 4).
- [ ] Assignment and forced cancel judge the target's **effective** state at `now` without advancing it. A forced cancel of an away holder's claim succeeds at once and leaves the target's lease unchanged (FR-010, D10 as amended by D109).
- [ ] The roster excludes an away candidate first (reason `lease_expired`) with `away {since, held_until}` detail. The operator roster carries the away-only projection on HTTP and the CLI (FR-009, round-3 fix 2).
- [ ] Every IC-02 reader row owned here has its disposition applied or confirmed by a test, and existing positive authority checks stay.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md` (the IC-02 reader table), `research.md` (R-5, R-8, R-14 findings 10, 11, 15 and 22, R-16 items 3, 4 and 11, R-17 item 2 and note 2n), `data-model.md` ("Effective state of another session", "Delivery", "Views and readers"), `contracts/contract-deltas.md` (K-4, K-9, K-15, K-16), `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when two artifacts differ: spec amendments A-n, then research.md R-17, then R-16, then R-14, then the rest.
- Go 1.27.4, existing modules only. No new dependency, no compatibility reader.
- Use temporary fixtures and generic references. Never print credentials or bearers in diagnostic evidence.
- **Rulings that touch this WP.**
  - A-3: SC-005 is per command. A forced cancel withdraws the named delivery; `session remove` ends the session, and its claims stall as today.
  - A-2 and A-6 don't change any reader here.
- **Directive 6.** The bus decides eligibility and exclusion; the roster and refusals return facts and exact commands. No client inference.
- **What WP04 gives you.** Use its final names; these are its recommendations.
  - `advance` and a read-only effective-state reader, recommended `EffectiveSession(tx, id, now)` in `internal/membership/sessions.go`.
  - The `AwayHolds` seam in `internal/membership/expiry.go`: `HoldAway(tx, sessionID, at)` at the lapse, and `HoldReturn(tx, sessionID, at)` on return. Membership calls them when `s.deps.Holds` implements them.
  - Hold end calls today's `StallHeldBy` and `NoteAssigneeGone` at `held_until`.
  Read WP04's merged code before starting.
- **Code facts, verified on `main` at 218db550:**
  - `StallHeldBy` is `internal/messaging/stall.go:56-88`; `not_begun` application is `stall.go:185-229`.
  - `armInactive`, `deleteInactive` and `applyInactive` are `inactive.go:24-82`. `applyInactive` recomputes the deadline from `LastActivityAt` at `:59`.
  - `NoteAssigneeGone` and `NoteAssigneeReturn` are `inactive.go:99-151`; `WorkStallState` is `:155-164`.
  - The forced-cancel guard is `cancel.go:71-80`; it accepts only `stalled`, or an assignee `gone|left|retired`.
  - The assignment target lookup is `work.go:72`, and its eligibility check `work.go:79-80`. `liveSession` is `work.go:41-43`.
  - Roster `evaluate` is `internal/roster/eligibility.go:28-97`: `lease_expired` only for `gone` at `:53-55`, and `SeatHold` at `:66-78` for any seated non-gone session.
  - The operator branch is `roster/roster.go:97-99` → `waitingRoster` `:148-169`.
  - The CLI operator validator rejects `eligible` and `excluded` at `internal/cli/shapes.go:73-78`.
  - Hosted disable blocks on `seat.Live || seat.Outstanding || seat.Unresolved` at `install/hosted_feature.go:376`; the row is built at `membership/seats.go:306-316`, with `row.Live = session.live()`.
  - `contract.HostedSeat` lives in `internal/contract` (WP01).
- **Other owners.**
  - WP04 owns membership transitions and `presence.go` (`Session`, `Candidates`).
  - WP06 owns `messaging/messages.go` and every `manager/` alert and publication file.
  - WP07 owns commitments.
  - WP01 owns schemas and `internal/contract`.
  - WP03 owns `core/types.go` and `membership/api.go`.
- **Expected out-of-map edits** (tasks.md lists none for WP05; these follow from the design, so record each):
  - adding the effective-state method to the `Members` interface in `internal/messaging/api.go` (no owner);
  - an away-occupancy member on `contract.HostedSeat` in `internal/contract` (WP01), only if WP01 did not add it.
  `internal/roster/api.go` is yours (`internal/roster/**`).
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP05 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
  - Tests go in the existing `_test.go` siblings of owned files (`messaging/stall_test.go`, `work_test.go`, `obligations_test.go`, `pending_test.go`, `program_access_test.go`, `internal/roster/*_test.go`, `membership/standing_test.go`, `lead_test.go`).
- **gofmt before every push.**
- This WP touches no freeze row. If an edit does touch one, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare `#N` issue references: write `agent-bus#231`, never `#231`.
- Keep progress and completion evidence in the existing status event log.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP05 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T022 – No stall at the lapse; end the active inactive stall; re-arm with a return-time baseline and a new episode

**Purpose**

Nothing blames an away agent, and an episode that opened before the lapse doesn't surface later (R-5; R-14 finding 11; R-16 item 4).

**Steps**

1. Implement WP04's `AwayHolds` on `messaging.Service`; `HoldAway` and `HoldReturn` are the recommended names. Put the leased side beside `StallHeldBy` in `stall.go`, and the pending side beside `NoteAssigneeReturn` in `inactive.go`.
2. **`HoldAway(tx, sessionID, at)`**, called at the lapse:
   - For each claim held by the session (`visitHeldClaims`, `stall.go:25-43`) with `Consumption == "leased"`:
     - `deleteInactive`;
     - if `d.Stall` is an `inactive` stall, end it: clear `Stall` and advance the episode so the unpublished `inactive` alert for the old episode no longer matches (the manager drops records whose episode differs, `manager/publish.go:56` and `:128`);
     - leave `Consumption` as `leased` (D6 amended).
   - For each pending assignment (`pendingWork`, `inactive.go:84-97`):
     - `deleteNotBegun`;
     - if `d.Stall` is `not_begun`, clear it and advance the episode the same way.
   - Write no work activity, and call no `StallHook`.
3. **`HoldReturn(tx, sessionID, at)`**, called on return:
   - re-arm the leased `inactive` clock and the pending `not_begun` clock from `at`, in a new episode, writing no `LastActivityAt`;
   - the pending half is what `NoteAssigneeReturn` (`inactive.go:125-151`) already does; reuse it.
4. **The return-time baseline must survive rule application.** `applyInactive` recomputes the deadline from `LastActivityAt` (`inactive.go:59`) and would stall the claim at once after a long sleep.
   - **Decided (tasks.md D-2):** the baseline is the holder session's nullable `returned_at`, set on every in-place return (WP04 writes it; WP01 and WP03 add it). Deliveries keep no new field. The earlier note follows for context: data-model.md says deliveries have **no field changes**, yet the baseline has to be stored somewhere that `applyInactive` reads. Before coding, check what WP01 and WP03 put in the delivery store schema and the frozen shapes.
   - With D-2, read the holder's `returned_at` through membership. If WP01 and WP03 didn't add it, stop and tell the orchestrator.
   - `applyInactive` must use `max(LastActivityAt, holder.returned_at)`.
5. **At `held_until`**, `StallHeldBy` and `NoteAssigneeGone` run exactly as today, dated `held_until` (WP04 calls them). `NoteAssigneeGone` must still skip a delivery whose `assignee_gone` episode already exists (`inactive.go:105-109`).
6. `WorkStallState` (`inactive.go:155-164`) reports `live` from `liveSession`, so an away assignee reads not-live. Keep that.
   - The manager's `episodeOpen(assignee_gone)` needs `pending && !live` (`publish.go:149-160`). No `assignee_gone` record exists for an away session, because none is raised at the lapse.

**Files**

- `internal/messaging/stall.go`, `internal/messaging/inactive.go`.

**Validation**

- [ ] `work-away-no-alarm`: one leased and one pending item, no alarm before `held_until`, and both `delivery_stalled` and `assignee_gone` after it in the same fixture.
- [ ] A Go test: an `inactive` stall active at the lapse ends, its message stays, and the unpublished one never publishes.
- [ ] A Go test: after a return following a sleep longer than the inactive window, the claim isn't stalled before `return + window`.

**Edge cases / notes**

- Handover keeps its own lease and epoch; `handover_uncertain` may fire while away (R-14 finding 15). Don't touch it.

### Subtask T023 – Effective state of a target for assignment and forced cancel; D10 accepts away

**Purpose**

A lead's request judges the target as it is now, never stored staleness, and never returns the target (R-16 item 3; R-17 note 2n; K-9).

**Steps**

1. Add WP04's effective-state reader to the `Members` interface in `internal/messaging/api.go:17-24` (out-of-map; record it).
2. **Forced cancel** (`cancel.go:71-80`):
   - read the assignee through the effective-state reader at `c.Now`;
   - accept `away`, `gone`, `left` or `retired`; `stalled` stays accepted;
   - change nothing about the target session. Its lease, state and record are untouched: the reader is read-only.
   - The rest of the forced path (`:82-100`) is unchanged: withdrawn, `external_effect = unknown` for a claimed delivery, `not_begun` deleted.
3. The cooperative cancel (`requestCancellation`, `cancel.go:112-135`) may notify an away assignee: direct session-addressed mail may reach an away session (IC-02 table). Keep its `left|retired` refusal.
4. **Assignment** (`work.go:72-80`):
   - resolve the assignee with the effective-state reader;
   - pass that view to `Eligibility.Check`, so an overdue stored-live target is judged `away` (or `gone`, or `retired`) and refused as an excluded candidate. Today's refusal shape is unchanged (data-model.md "Views and readers").
5. `work.begin` by the holder after a return is unchanged (`work.go:168-188`). A stalled begin keeps its evidence guard.

**Files**

- `internal/messaging/cancel.go`, `internal/messaging/work.go`, `internal/messaging/api.go` (out-of-map, interface only).

**Validation**

- [ ] `work-force-cancel-away`: a still-leased delivery and an overdue, unswept target; the delivery is withdrawn and the target's stored lease is byte-for-byte unchanged.
- [ ] Quickstart row 21's assignment half: an assignment to an overdue stored-live target is refused as excluded.

**Edge cases / notes**

- Forced cancel may skip the target lookup for a `stalled` delivery, as today; the round-3 note is about the leased path.

### Subtask T024 – Roster: exclude away first; away detail; operator away-only projection (round-3 fix 2)

**Purpose**

The roster shows away and never offers it (FR-009; R-14 finding 10; R-16 item 3; R-17 item 2).

**Steps**

1. In `roster.go` (`:100-113`), map each candidate from `Candidates` through the effective-state reader at `c.Now` before `evaluate`. Add the method to `roster.Sessions` (`roster/api.go:12-15`).
2. In `evaluate` (`eligibility.go:53-78`):
   - treat effective `away` like `gone`: reason `lease_expired`, added **before** any seat check;
   - skip `SeatHold` for `away` as well as `gone` (`:66`), so no live-only seat check runs on an away session;
   - fill the excluded row's optional `away {since, held_until}` from the view.
   The `exclusion` struct in `internal/roster/` gains the member; its schema is WP01's widened `common.schema.json` exclusion (`:1452-1478`).
3. **The operator roster** (`roster.go:97-99`, `waitingRoster` `:148-169`): add the away-only projection that WP01 defined in both operator response schemas, HTTP and CLI `project.roster.response.schema.json` (K-16). Read the exact member name and shape from WP01's schema; don't invent them. Populate it from the role's candidates whose effective state is `away`.
4. **The CLI validator** (`internal/cli/shapes.go:73-78`) rejects `eligible` and `excluded` on operator responses. Allow the new projection member and keep rejecting the other two.
5. Direct assignment to an away session refuses as an excluded candidate does today (T023).

**Files**

- `internal/roster/**`, `internal/cli/shapes.go`.

**Validation**

- [ ] Quickstart row 21: a roster vector with one seated away candidate, for the lead, and through the **operator CLI** with one away and one live peer.
- [ ] `go test ./internal/roster/...`, including a test that `SeatHold` is never called for an away candidate.
- [ ] The CLI operator validator accepts the projection and still rejects `eligible`/`excluded`.

**Edge cases / notes**

- An away candidate's readiness may be fresh; `lease_expired` still excludes it first.

### Subtask T025 – Reader sweep per the IC-02 table

**Purpose**

Every reader of liveness gives the answer the plan recorded. Readers whose answer changes are changed, and existing positive authority checks stay (plan.md IC-02; R-14 finding 22; R-16 item 11).

**Steps**

Apply this table. "Keep" means no code change, with an existing or added test proving an away session gets the recorded answer. Rows in files other WPs own are listed so nothing is lost; the owner is named.

| Reader (plan.md IC-02) | Disposition | Sites | Action here |
|---|---|---|---|
| Rules, consumption and handover | Membership applies the new due rule. Messaging keeps the independent handover expiry and its epoch checks. A leased `work.begin` by its holder after a return is unchanged. A stalled begin or reconcile keeps its evidence guard | `membership/rules.go:41-56` (WP04), `manager/sweeper.go:118-147` (no owner, unchanged), `messaging/stall.go:159-190`, `:231-268`, `messaging/handover.go:91-101`, `:142-152` (unchanged), `messaging/work.go:168-188`, `messaging/reconcile.go:62-79` (unchanged) | Keep; test the post-return begin |
| Program eligibility, standing and mail | Program fan-out and policy-change notices require live authority. Historical project and program standing include nondeparted sessions. Role-addressed project mail uses live recipients. Direct session-addressed mail, including a cancellation notice, may reach an away session | `membership/standing.go:135-175`, `:294-325`, `membership/wiring.go:57-81` (unchanged), `governance/programs.go:91-109` (unchanged), `messaging/program_access.go:46-55`, `messaging/messages.go:446-475`, `:505-525` (WP06, unchanged), `messaging/cancel.go:115-132` | Keep. `ProgramHolders` and `MarkStale` read `live()`, so away is excluded from fan-out and notices; program status lists nondeparted rows, so away is included. K-15 `program-standing-gone` adds the away-window check |
| Lead and work visibility | Keep the lease and published-role checks for the current lead. Related-work routing may fall back to a successor, and the successor's requested-work view uses the original requester's liveness. Open obligations and pending-live-assignee counts answer different questions | `membership/lead.go:19-53`, `messaging/related.go:31-58`, `messaging/obligations.go:79-87`, `:128-145`, `messaging/pending.go:38-45`, `manager/absence.go:98-120` (WP06) | Keep. `OpenObligations` counts an away assignee's work; `PendingBefore` groups only live recipients |
| Seat evidence, readiness and hosted disable | Observation freshness measures age. Verified readiness also checks the bound launch and current lease. Launcher-authenticated `seat.renew` doesn't count as the session's return. A starting reservation keeps its own deadline. Hosted disable gets a separate away-occupancy indication, because `row.Live` stays false | `status/readiness.go:28-45`, `membership/seat_evidence.go:154-190` (WP04), `membership/seat_start.go:212-245` (mission C; don't edit), `membership/hosted_renew.go:27-43` (unchanged), `membership/seats.go:306-316`, `install/hosted_feature.go:371-377` | **Change**: the hosted row reports away occupancy, and `checkDisable` blocks on it (R-14 finding 22) |
| Restore, retention, compaction and status | Restore advances the epoch and stalls work before retiring sessions. `EndedSessions` drives retention. Compaction copies and verifies the digest. Away is added to counters, the wake-status projection and MCP bundles without widening live authority | `api/reset.go:36-52`, `membership/reset.go:15-24` (WP04), `membership/summary.go:10-43` (WP03), `status/retention.go:111-125`, `:133-171`, `install/compact.go:43-49`, `status/types.go:10-15`, `status/wake.go:109-119` (WP03), `wake/tools.go:534`, `:569`, `:572` (WP01) | Keep here; owned elsewhere |
| Roster, assignment, cancel | Judge a target's effective state with read-only `advance`. The operator roster includes away candidates | T023, T024 | Changed in T023 and T024 |

1. **Hosted disable.** In `membership/seats.go:306-316`, set the away-occupancy member on the row when the bound session is `away`. In `install/hosted_feature.go:376`, block on it as on `Live`.
   - The row type is `contract.HostedSeat` (WP01's `internal/contract`). If WP01 didn't add the member, add it as a recorded out-of-map edit.
   - Name it as WP01's schema does, if it has one; otherwise recommended `Away bool`.
2. For each "Keep" row in an owned file, add or point to one test that shows an away session gets the recorded answer. Don't add a test where an existing one already pins it (posture rule 2).
3. Record in the hand-in any reader that you found outside this table and its disposition, as contract-deltas.md asks after K-15.

**Files**

- `internal/membership/standing.go`, `lead.go`, `seats.go`, `internal/install/hosted_feature.go`, `internal/messaging/program_access.go`, `related.go`, `obligations.go`, `pending.go`.

**Validation**

- [ ] A held hosted seat blocks hosted disable while its session is away (Go test in `install`).
- [ ] Program fan-out and policy notices skip an away session; program status lists it.
- [ ] No positive authority check was removed (`git diff` shows no loosened `live()`).

**Edge cases / notes**

- `liveSession` (`work.go:41-43`) and `live()` stay `idle || working`; don't widen them.

## Test Strategy

- **Red first.** Write each Go test before its code and record the observed base failure in the commit message. Every test names the risk it guards.
- **Contract vectors this WP makes pass** (WP02 wrote them with pending markers; remove the marker for each one that passes here):
  - `work-away-no-alarm`, `work-force-cancel-away`, and the roster vectors (quickstart row 21, lead and operator CLI);
  - the K-4 reclassifications `work-assignee-gone`, `work-not-begun-return`, `work-stalled-resume`, `work-successor-lead`, `work-lead-rejoin-alert`, `work-stalled-alert-lead-unpublished`, and the `work.json`, `work-read-facts.json` and `work-related.json` stall rows of K-15.
  Where a vector also needs WP06's note or WP07's pause, leave its marker and name the WP.
- **Vectorgate** on a `contractclock` build:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Add WP02's format-4 historical secondary as CI passes it. Multi-day crossings use logical `schedule` steps, never a multi-day `wait` (R-10).
- **Targeted tests:** `go test -count=1 ./internal/messaging/... ./internal/roster/... ./internal/membership/... ./internal/install/... ./internal/cli/...`.
- Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done-when checks are backed by evidence.
- [ ] Changed surfaces match WP01's schemas (K-9, K-16) and WP02's vectors.
- [ ] Reproduce-first cases keep their regression test, and the commit message records the observed base failure.
- [ ] Relevant package tests and the slice-1 vectorgate pass. Any vector still marked pending is named with its owning WP.
- [ ] No unrelated refactor, new module, compatibility shim or unrecorded out-of-map edit; no loosened positive authority check.
- [ ] `gofmt -l` is clean.
- [ ] The hand-in records the checks run, failures, limitations, the T022 baseline decision, any extra reader found, and the exact review subject.

## Risks

- A reader that treats `away` as live would act as if the agent were present (R-5).
- A reader that treats `away` as gone would stall or reassign held work.
- Re-arming `inactive` from `LastActivityAt` would stall a returning claim at once (T022 step 4).
- Judging a target by stored state would let an overdue stored-live target be assigned, or block a forced cancel.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Fable 5.2, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort.

- **Round-3 fix 2 (research.md R-17 item 2):** the operator roster has its own branch and schemas, and the CLI rejected `excluded` in operator responses. Check that the away-only projection is served and that the operator CLI accepts it (`cli/shapes.go:73-78`), through quickstart row 21 with one away and one live peer.
- **The force-cancel note (R-17 note 2n):** forced cancel may skip the target lookup. Check that `work-force-cancel-away` uses a still-leased delivery and an overdue, unswept target, and that the target's lease is unchanged by the lead's cancel.
- Check that the lapse ends the active `inactive` stall and closes unpublished episodes, and that return re-arms from a return-time baseline without writing work progress.
- Walk the T025 table row by row against the diff, and check no positive authority check was loosened.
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
