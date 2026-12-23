---
work_package_id: WP07
title: Commitments pause while away (IC-04)
dependencies: [WP04]
requirement_refs:
- FR-008
- C-003
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: d0d15ab5bf7539b30fbf23d853fa2f4be5cad16b
created_at: '2026-12-22T08:06:52.182520+00:00'
subtasks: [T030, T031, T032]
phase: Phase 3 — Behaviour on the foundation (parallel after WP04)
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [internal/manager/lifecycle.go, internal/manager/commitments.go, internal/manager/ladder.go, internal/api/wire.go, internal/membership/owner.go, internal/manager/api.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP07 – Commitments pause while away (IC-04)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP07 --note "..."` (stored in the status event log).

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

- [ ] When a session goes away, each active commitment owned by its seat, or by its role with no other live holder, and not already paused, is paused with source `away` from `away_since` (FR-008; R-7).
- [ ] On return, or when the session becomes `gone`, leaves or is removed, only a pause whose source is `away` is cleared. The ladder restarts only when one was actually cleared.
- [ ] An operator pause is never overwritten or cleared by the hook. An operator pause set during an away pause replaces the source with `operator`, and return leaves it alone. An operator `commitment.resume` during away clears the pause, and the hook doesn't pause it again until the owner's next lapse.
- [ ] A commitment created for an owner with an actual away holder starts paused with source `away`; a vacant owner keeps its owner-unreachable ladder (R-16 item 10).
- [ ] At 72 hours, the hold's end comes before `commitment_abandoned`: the away pause clears first, so the abandonment isn't due (R-14 finding 14).
- [ ] The seam (`SetAway`) changes only by accepting the second source, `away` (C-003).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md` (IC-04), `research.md` (R-7, R-14 finding 14, R-16 item 10), `data-model.md` ("Commitment", and the session transition table rows that clear the pause), `contracts/contract-deltas.md` (K-6, the K-15 `commitment-ladder.json` row), `quickstart.md` (row 10) and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when two artifacts differ: spec amendments A-n, then research.md R-17, then R-16, then R-14, then the rest.
- Go 1.27.4, existing modules only. No new dependency, no compatibility reader.
- Use temporary fixtures and generic references. Never print credentials or bearers in diagnostic evidence.
- **Rulings that touch this WP.** None of A-1..A-6 changes the commitment rule. NFR-001 does: `AwayHold` (72 h, `membership/windows.go`) and `commitment_away_limit_seconds` (default 259200, `ladder.go:22`) are separate settings with the same value. Never derive one from the other.
- **C-003 as read here.** "The only change to agent-bus#243's away seam is accepting a second pause source." `SetAway` (`lifecycle.go:196-215`) stays the one writer and only gains the source. The operator-precedence rule in `awayOp` is required by data-model.md "Commitment" (R-14 finding 14) and is superseded-guarantee text in D109 (`freeze.md:351`, K-14), so it's in scope. Name it in the hand-in so the reviewer can check it against C-003.
- **Directive 6.** The bus pauses and clears; no client or skill text decides it.
- **What WP04 gives you.** Read WP04's merged code first; these are its recommended names.
  - `AwayHook` declared in `internal/membership/expiry.go`: `SessionAway(tx, view core.SessionView, episode uint64, at time.Time) error` and `SessionBack(tx, view core.SessionView, at time.Time) error`.
  - Membership calls it when `s.deps.LeadHook` implements it. Manager is already wired as the lead hook (`internal/api/wire.go:121`).
  - `SessionAway` runs at the lapse with `at = away_since`.
  - `SessionBack` runs on return, at the hold's end (`at = held_until`), and at every away exit: a confirmed stop, `session remove`, base revocation and restore.
- **Code facts, verified on `main` at 218db550:**
  - `SetAway` is `internal/manager/lifecycle.go:196-215`; `Away{Source, Reason}` is `lifecycle.go:14`.
  - The operator op `awayOp` is `lifecycle.go:168-194`. It answers `unchanged` when `(r.Pause == nil) == resume` (`:181`), so today an operator pause over an existing pause is `unchanged`.
  - The stored pause source enum is `operator` only (`commitments.go:95-96`; documented `manager-commitments.schema.json:128-132`; public `common.schema.json:2149-2153`).
  - The owner is a role or a seat (`commitments.go:130-133`), and a role owner must have limit 1 (`commitments.go:287-288`).
  - `createCommitment` is `commitments.go:293-320`.
  - `nextStage` holds every stage except the away-limit abandon while paused (`ladder.go:56-77`).
  - `OwnerSession` (`internal/membership/owner.go:14-51`) returns only a **live** holder.
  - Matching by seat or role already exists in `Owned` (`manager/owned.go:28-40`).
  - The lead hook wiring is `wire.go:121`, and the assertion block is `wire.go:218-258`.
- **Other owners.**
  - WP04 owns the hook declaration and its call sites, and `core/due.go`, where `away_hold` sorts before `commitment_abandoned`.
  - WP01 owns the K-6 schemas. WP03 owns the format-5 frozen shapes (`storage/migrate/frozen.go`, including the commitment pause source) and `membership/api.go`.
  - WP03's expected out-of-map edit is the counter projection in `internal/api/wire.go:47-49`, your file. Expect it, and keep it if it has landed.
- **Expected out-of-map edits** (tasks.md lists none for WP07; these follow from the design, so record each):
  - the manager `Members` interface in `internal/manager/api.go:67-72` (no owner), if `owner.go` gains a method;
  - the `fakeMembers` test helper in `internal/manager/helpers_test.go`.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP07 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
  - Tests go in the existing manager tests (`internal/manager/steps_test.go`, `sweeper_test.go` or a sibling of `lifecycle.go`) and `internal/api/wiring_test.go`.
- **gofmt before every push.**
- This WP touches no freeze row (D109 is WP01's). If an edit does touch one, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare `#N` issue references: write `agent-bus#243`, never `#243`.
- Keep progress and completion evidence in the existing status event log.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP07 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T030 – `SessionAway` and `SessionBack` hook wiring; owner matching on an actual away holder

**Purpose**

The membership→manager hook pauses exactly the commitments the away session owns, and no others (R-7; plan.md IC-04).

**Steps**

1. Implement `SessionAway` and `SessionBack` on `manager.Service` in `lifecycle.go`, with WP04's final signatures.
2. **Matching for `SessionAway(view, at)`.** The active commitments in `view.Project` (`activeCommitments`, `manager/owned.go:13-24`) where either:
   - `r.Owner.Seat` is the session's seat (`view.Seat != nil && *view.Seat == r.Owner.Seat`); or
   - `r.Owner.Role == view.Role` **and** no other live holder of that role exists. Use `s.deps.Members.OwnerSession(tx, project, role, "", at)`, which returns only a live holder. The away session is no longer live, so `live == true` means another holder: skip.
3. For each match with `r.Pause == nil`, call `SetAway(tx, project, id, &Away{Source: "away", Reason: <fixed text>}, at)`. Skip a commitment with any existing pause, operator or `away`: the hook only sets a pause where none exists (data-model.md "Commitment").
   - `at` is `away_since`, so `pause.since + commitment_away_limit_seconds` coincides with `held_until` at the default values, and WP04's due order applies the hold's end first.
   - The fixed reason text isn't given in the artifacts. Use WP01's K-6 text if WP01 pinned one; otherwise recommended "Owner session is away." It must satisfy `statement` (`commitments.go:67`, 1–2000 characters).
4. **Matching for `SessionBack(view, at)`.** The same owner match, without the other-holder test: the pause being cleared is the one this session's absence caused. For each match with `r.Pause != nil && r.Pause.Source == "away"`, call `SetAway(tx, project, id, nil, at)`. Leave every other commitment untouched, so the ladder restarts only when an `away` pause was actually cleared (T031).
5. **Wiring.** Manager is already passed to `memberService.SetLeadHook` at `wire.go:121`, so the hook needs no new setter. Add a compile-time assertion `_ membership.AwayHook = (*manager.Service)(nil)` to the block at `wire.go:218-258`, so a renamed or missing method fails the build instead of silently skipping every pause.
   - If WP04 chose an explicit setter instead, call it beside `SetLeadHook`.
6. **Owner matching on an actual away holder** (`internal/membership/owner.go`). T032 needs to know whether an owner's holder is away, which `OwnerSession` can't tell: it returns only live holders.
   - Add a sibling, recommended `OwnerAwaySession(tx, project, role, seat string) (session string, away bool, err error)`. It uses the same seat and role resolution as `OwnerSession` and reports a holder whose state is `away`.
   - Add it to the manager `Members` interface (`manager/api.go:68-73`, out-of-map) and to `fakeMembers` (`helpers_test.go`).
   - Keep `OwnerSession`'s live-only answer unchanged: views and the quiet stage use it.

**Files**

- `internal/manager/lifecycle.go`, `internal/api/wire.go`, `internal/membership/owner.go`, `internal/manager/api.go` (out-of-map), `internal/manager/helpers_test.go` (out-of-map).

**Validation**

- [ ] A Go test with three commitments: a seat-owned one, a role-owned one with the session as its only holder, and a role-owned one with another live holder. Only the first two pause.
- [ ] `go build ./...` fails if `manager.Service` stops implementing the hook (the assertion).

**Edge cases / notes**

- Role owners must be limit-1 roles (`commitments.go:287-288`), so "another live holder" is rare. Still check it, because the spec names it ("Several holders of a role").

### Subtask T031 – `SetAway` source `away`; operator precedence; resume clears without re-pause; ladder restart only when cleared

**Purpose**

The second pause source must never take precedence over the operator (R-7; R-14 finding 14; R-16 item 10; tasks.md risk "never touch an operator pause").

**Steps**

1. Widen the stored pause source enum at `commitments.go:95-96` to `operator` and `away`, matching WP01's `manager-commitments.schema.json` and the public view in `common.schema.json`. Check first whether WP03's format-5 frozen shape already admits `away`: runtime, frozen and documented must agree. If WP03 already widened the runtime shape, leave it.
2. `SetAway` itself is unchanged apart from accepting the source (C-003). A non-nil away sets `{source, reason, since: at}`; nil clears the pause and restarts the ladder at `at` (`lifecycle.go:208-213`).
3. **Operator precedence in `awayOp`** (`lifecycle.go:170-194`):
   - **operator pause** (`resume = false`):
     - no pause: set an operator pause, as today;
     - `Pause.Source == "away"`: replace the source with `operator` through `SetAway(&Away{Source: operator, Reason: request.Reason})`, and answer `ok` rather than `unchanged`. This is the superseded guarantee at `freeze.md:351` (K-14);
     - `Pause.Source == operator`: `unchanged`, as today.
   - **operator resume** (`resume = true`) while paused, `away` or `operator`: clear through `SetAway(nil)`, as today. The hook won't pause it again until the owner's next lapse, because `SessionAway` runs only at a lapse.
4. Return (`SessionBack`) leaves an operator pause alone (T030 step 4): an operator pause set during away survives the return.
5. `nextStage` (`ladder.go:56-77`) needs no change. A pause of either source holds every stage but the away-limit abandon. Change `ladder.go` only if a test shows a need, and say why in the hand-in.
6. **The 72-hour tie.** Both deadlines are at `away_since + 72 h` at the defaults.
   - WP04's due order applies `away_hold` first; its `SessionBack` clears the `away` pause with `at = held_until`.
   - The sweeper then rechecks the commitment's due list in the same instant (`manager/sweeper.go:134-145`), finds no abandonment due, and the ladder restarts from `held_until` as for a gone owner.
   - Assert this in `commitment-away`.

**Files**

- `internal/manager/commitments.go`, `internal/manager/lifecycle.go`, `internal/manager/ladder.go` (only if needed).

**Validation**

- [ ] `commitment-away`:
  - away pauses, and return clears;
  - an operator pause set during away survives the return;
  - an operator resume during away isn't re-paused before the next lapse;
  - a commitment created while away starts paused;
  - the hold's end at 72 h comes before abandonment.
- [ ] A Go test: `SessionBack` over an operator pause writes nothing (record revision unchanged).

**Edge cases / notes**

- A non-default `commitment_away_limit_seconds` shorter than 72 h may abandon during the hold. That is the configured limit working as designed; don't add a guard.

### Subtask T032 – A commitment created while its owner is away starts paused; a vacant owner keeps its ladder

**Purpose**

A commitment made during an absence starts in the same state the hook would have put it in (R-14 finding 14; R-16 item 10).

**Steps**

1. In `createCommitment` (`commitments.go:293-320`), after `checkOwner`, ask `OwnerAwaySession` (T030 step 6) for the requested owner.
   - When the owner has an **actual away holder**, set `r.Pause = &commitmentPause{Source: "away", Reason: <the T030 text>, Since: c.Now}`. The artifacts don't fix `since`; `c.Now` is recommended because the commitment didn't exist before. Record the choice in the hand-in.
   - When the holder is live: no pause, as today.
   - **Vacant** (no holder, or the holder is gone, left or retired): no pause. The existing owner-unreachable ladder runs (`ladder.go:142-147`).
2. For a role owner, apply the same "no other live holder" rule as T030: a live holder of the role means no pause.
3. `openAbsence(tx, project, c.Now, false)` (`commitments.go:315`) is unchanged.
4. When that away holder later returns or reaches its hold's end, `SessionBack` clears this pause like any other `away` pause. No special case is needed.

**Files**

- `internal/manager/commitments.go`, `internal/membership/owner.go`.

**Validation**

- [ ] `commitment-away` (created while away → paused with source `away`).
- [ ] A Go test: a vacant owner gets no pause and reaches `quiet` with `owner_unreachable = true`.

**Edge cases / notes**

- A seat whose bound session is away counts as an actual away holder. A seat with no bound session is vacant.

## Test Strategy

- **Red first.** Write each Go test before its code and record the observed base failure in the commit message. Every test names the risk it guards; one owning test per behaviour.
- **Contract vectors this WP makes pass** (WP02 wrote them with pending markers; remove each marker that passes here):
  - `commitment-away` (K-6);
  - the K-15 reclassification of `commitment-ladder.json` (`:1328-1341`): now paused with source `away`, with the owner-unreachable half scheduled past the hold;
  - `commitment-end.json` rows that change with the pause source.
  Where a vector also needs WP06's note, leave its marker and name WP06.
- **Vectorgate** on a `contractclock` build:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Add WP02's format-4 historical secondary as CI passes it. The 72-hour crossing uses logical `schedule` steps, never a multi-day `wait` (R-10).
- **Targeted tests:** `go test -count=1 ./internal/manager/... ./internal/membership/... ./internal/api/...`.
- Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done-when checks are backed by evidence.
- [ ] Runtime, frozen and documented pause shapes agree (K-6).
- [ ] Reproduce-first cases keep their regression test, and the commit message records the observed base failure.
- [ ] Relevant package tests and the slice-1 vectorgate pass. Any vector still marked pending is named with its owning WP.
- [ ] No unrelated refactor, new module, compatibility shim or unrecorded out-of-map edit.
- [ ] `gofmt -l` is clean.
- [ ] The hand-in records the checks run, failures, limitations, the `awayOp` precedence change against C-003, the `since` choice in T032, and the exact review subject.

## Risks

- **Never touch an operator pause** (tasks.md). `SessionBack` must test `Source == "away"` before clearing.
- Calling `SetAway(nil)` when nothing was cleared restarts a ladder and hides a quiet commitment.
- A missing hook method would silently disable every away pause (the T030 assertion guards it).
- Pausing a role-owned commitment that another live session holds would hide real silence.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Fable 5.2, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort.

- tasks.md names no round-3 fix and no extra review-brief item for WP07. Its stated risk is the first check: **never touch an operator pause**.
- Check C-003: `SetAway` gains only the `away` source; the `awayOp` precedence change is the data-model rule and D109's superseded `freeze.md:351`.
- Check that the hook clears only `away` pauses, and restarts the ladder only when one was cleared.
- Check the 72-hour tie in `commitment-away` (hold end before abandonment).
- Check creation while away against an actual away holder, and that a vacant owner keeps its ladder.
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
