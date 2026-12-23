---
work_package_id: WP06
title: The away note (IC-03)
dependencies: [WP04]
requirement_refs:
- FR-002
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: 8429ed3d05c6f1d72b84b233b3190418362d0cb5
created_at: '2026-12-22T08:06:43.049874+00:00'
subtasks: [T026, T027, T028, T029]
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
owned_files: [internal/manager/alerts.go, internal/manager/publish.go, internal/manager/absence.go, internal/messaging/messages.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP06 – The away note (IC-03)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP06 --note "..."` (stored in the status event log).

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

- [ ] Each away episode creates exactly one `session_away` alert record, keyed `(session_away, session id, away_episode)`, at the lapse. The record stores its own subject `{session, project, role, seat, since, held_until}` (FR-002; data-model.md "Alert").
- [ ] The note is published to the live lead at commit. With no live lead it is retained, and it is published on the next lead arrival, including when the worker has already returned or the lead itself was the away session. It closes only when its message is committed.
- [ ] The text is past tense, and the command is rendered at publication for the receiving lead (R-16 item 5).
- [ ] Lead absence opens once at a lead's lapse, and is not reopened at `held_until` (R-14 finding 13).
- [ ] A restart sends no second note (NFR-005).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md` (IC-03, AD-4), `research.md` (R-6, R-14 finding 13, R-16 item 5), `data-model.md` ("Alert", "Restart"), `contracts/contract-deltas.md` (K-5), `quickstart.md` (row 9) and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when two artifacts differ: spec amendments A-n, then research.md R-17, then R-16, then R-14, then the rest. The publication-driven lifecycle (R-14 finding 13; data-model.md "Alert") supersedes R-6's "closes on return or at the hold's end".
- Go 1.27.4, existing modules only. No new message kind (R-6 alternative, rejected) and no new decision-record family (C-005).
- Use temporary fixtures and generic references. Never print credentials or bearers in diagnostic evidence.
- **Rulings that touch this WP.** None of A-1..A-6 changes the note.
  - C-006 applies: this note is an alert, not a warning, so agent-bus#257's warning command field doesn't apply here.
- **Directive 6.** The bus renders the exact command for the lead who receives the note; the lead does not build it. The note is informational: no stall alarm, no action required (FR-002).
- **What WP04 gives you.** Read WP04's merged code first.
  - The lapse step in `internal/membership/expiry.go` (recommended name `lapse`), with the effective `away_since`, `held_until = away_since + AwayHold` and the incremented `away_episode`.
  - The away hook seam pattern: optional interfaces asserted on `s.deps.LeadHook`. Manager is already wired as the lead hook at `internal/api/wire.go:121`.
  - The return path, which calls `LeadHook.LeadArrived` when the returning session is its project's lead.
- **Code facts, verified on `main` at 218db550:**
  - The alert record shape is `internal/manager/alerts.go:17-27`. The rule enum is at `:21`, and the subject pattern at `:22` accepts only delivery ids. Records are keyed `(rule, subject, episode)` at `:42`.
  - Stall alerts queue for publication at commit through `OnCommitting` (`alerts.go:100-111`).
  - `publishQueued` (`publish.go:23-73`) checks a work delivery's episode with `DeliveryState` (`:47-59`) before publishing.
  - `LeadArrived` (`publish.go:90-95`) and `PublishOpenAlerts` (`:97-102`) call `publishOpen` (`:104-147`). It skips only `handover_uncertain`, and calls `DeliveryState(record.Subject)` for every other record, which fails for a session subject.
  - Startup runs catch-up, then the restart floor, then `PublishOpenAlerts` (`internal/api/run.go:248`).
  - Alert rendering is `messaging/messages.go:266-297` (`PublishAlert`); the stored-message alert shape is `messages.go:54-56`.
  - Lead absence: `LeadDeparted` → `openAbsence(replace = true)` at `absence.go:44-62`, ended by `LeadArrived` through `endAbsence` (`:65-72`).
  - The lapse calls `leadDeparted` once, and only for a live lead (`membership/api.go:60-68`, `leadCandidate` requires `live()`).
- **Other owners.**
  - WP01 owns the K-5 schemas: `manager-alerts.schema.json`, `schemas/events/alert.schema.json`, the embedded event in `schemas/store/messaging-messages.schema.json`, and the alert-rule table in `surfaces.md`.
  - WP03 owns the format-5 frozen shapes (`storage/migrate/frozen.go:176`, `:234-237`, `:357-360`) and `core/types.go` (`core.AlertEvent`).
  - WP04 owns `expiry.go`. WP07 owns `lifecycle.go` and `wire.go`.
- **Expected out-of-map edit** (tasks.md): the lapse hook call site in `internal/membership/expiry.go`, which WP04 owns.
  - Add one optional interface beside WP04's `AwayHook` (recommended `AwayNotes` with `OpenAwayNote(tx, view core.SessionView, episode uint64, since, heldUntil time.Time) error`).
  - Call it from the lapse step when `s.deps.LeadHook` implements it, exactly as WP04 calls `AwayHook`.
  - Manager is already the lead hook, so no wiring change is needed.
- **A likely second out-of-map edit:** `core.AlertEvent` (`internal/core/types.go:126-134`, WP03) gains the session-subject members if WP03 did not add them. Record it.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP06 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
  - Tests go in `internal/manager/alerts_test.go`, `publish_test.go` and `internal/messaging/messages_test.go`.
- **gofmt before every push.**
- This WP touches no freeze row (D109 is WP01's). If an edit does touch one, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare `#N` issue references: write `agent-bus#231`, never `#231`.
- Keep progress and completion evidence in the existing status event log.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP06 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T026 – `session_away` record with its own subject, created at the lapse; alert enums

**Purpose**

One durable record per away episode, keyed so that a restart or a repeated lapse can never duplicate it (AD-4, R-6, NFR-005).

**Steps**

1. In `alerts.go:17-27`, widen the stored alert shape to match WP01's `manager-alerts.schema.json` and WP03's format-5 frozen shape:
   - add `session_away` to the rule enum at `:21`;
   - let `subject` accept a session id for `session_away`;
   - add the subject members `{session, project, role, seat, since, held_until}`, optional for other rules.
   All three layers (runtime, frozen and documented) must agree. Read the other two before writing the runtime one.
2. Add the matching fields to `alertRecord` (`alerts.go:33-40`).
3. Implement `OpenAwayNote` on `manager.Service` in `alerts.go`:
   - build the record with `Rule = "session_away"`, `Subject = session id`, `Episode = away_episode` (≥ 1, because WP04 increments before the call), `RaisedAt = since`, and the subject members;
   - write it with `putAlert` under rule change `session_away`, unless that key already exists (a repeat is a no-op);
   - queue it for publication at commit, like `stall` does (`alerts.go:100-111`).
   `held_until` is `since + AwayHold`; take it from the caller, and don't recompute the hold in manager.
4. Add the call site in WP04's lapse step (the out-of-map edit above). Pass the effective `away_since`, never `tx.Now()`.
5. `messages.go:54-56`: add `session_away` to the stored-message alert enum, and the session-subject members WP01 put in the embedded event schema (`messaging-messages.schema.json`, K-5).
   - If `core.AlertEvent` lacks the members, add them (recorded out-of-map).
   - Keep `delivery` optional, since a `session_away` event has none.

**Files**

- `internal/manager/alerts.go`, `internal/messaging/messages.go`, `internal/membership/expiry.go` (out-of-map, call site only), `internal/core/types.go` (out-of-map if needed).

**Validation**

- [ ] A Go test: two calls for the same episode leave one record; a new episode makes a second.
- [ ] Strict reopen of a format-5 store holding a `session_away` record passes (runtime shape = frozen shape).

**Edge cases / notes**

- A session that lapses and returns in one request (an overdue stored-live row, WP04 T017) still gets its record; it is kept until published.

### Subtask T027 – Publication-driven lifecycle: retained, published on lead arrival, closed on message commit, no restart duplicate

**Purpose**

The lead hears of every absence exactly once, even if no lead is live at the time (FR-002; R-14 finding 13).

**Steps**

1. **At commit.** `publishQueued` (`publish.go:23-73`) runs the work-episode check (`:47-59`) for every queued record. Branch on `record.Rule == "session_away"` before that check: a note is published whatever the session's state now. Then publish it to `LiveLeadAt(project, at)` if there is a live lead; otherwise leave it retained (`Message == nil`).
2. **On lead arrival and at restart.** `publishOpen` (`publish.go:104-147`) calls `DeliveryState(record.Subject)` for every unpublished record. Branch on `session_away` first:
   - take the project from the record's own subject;
   - skip `DeliveryState`, `workStallState` and `episodeOpen`;
   - publish whenever `Message == nil` and the recipient is live.
   This covers a worker that has already returned, and a lead that was itself the away session: WP04's return calls `LeadArrived` for the returning lead.
3. **Closed on message commit.** `publish` (`publish.go:75-88`) sets `record.Message` in the same transaction as the message. That is the only close.
   - Return, hold end and the away exits never touch the record. WP04 T019 says so; check that nothing in manager deletes it.
4. **No restart duplicate.** The record is keyed by episode, and `PublishOpenAlerts` publishes only records with `Message == nil`. WP04 guarantees the lapse isn't replayed. Add one Go test across a simulated restart (`PublishOpenAlerts` twice) that sends one message.
5. `publish` passes the record's subject into `core.AlertEvent` so that `PublishAlert` can render the text and command (T028).

**Files**

- `internal/manager/publish.go`, `internal/manager/alerts.go`.

**Validation**

- [ ] The K-5 vectors: one note per episode; retained with no lead and published on lead arrival after the worker returned; the lead's own away note published when it returns; no second note after a restart.
- [ ] Existing stall-alert publication tests are unchanged (`manager/publish_test.go`, `alerts_test.go`).

**Edge cases / notes**

- Two leads in a project: `LiveLeadAt` picks one, as for every other alert.
- A note whose session was removed before any lead arrived is still published: it records that an absence happened.

### Subtask T028 – Past-tense text and a command rendered for the receiving lead

**Purpose**

The note is true when read later, and the lead gets a command it can run from its own profile (R-16 item 5; R-14 finding 21).

**Steps**

1. In `PublishAlert` (`messages.go:266-297`), add a `session_away` case. Text, from data-model.md "Alert" and the alert-rule table WP01 updated in `surfaces.md`:
   - body: "Session <S> (<role>, seat <seat or none>) went away at <T>; its claims are held until <T+hold>." `<T>` and `<T+hold>` are `contract.FormatTime` of `since` and `held_until`, and `<seat or none>` is the seat slug or `none`;
   - subject: the one WP01 put in the table. Don't invent wording if WP01 gave it.
2. Render the command at publication for the **receiving** lead: `agent-bus session status --project <P> --conversation <lead's C> --session <S> --include-departed`.
   - `<lead's C>` is the `to` session's `ConversationRef` (`s.deps.Members.Session(tx, to)`).
   - Put the command where WP01's K-5 schema places it. Read `schemas/events/alert.schema.json` and the stored-message schema; if WP01 kept it in the body text, append it there.
   - Check the flags against `cli/commands.go:211-217`.
3. No other alert's text changes.

**Files**

- `internal/messaging/messages.go`.

**Validation**

- [ ] The K-5 vector runs the rendered command from a **lead-only profile**, and it succeeds and shows the away (or returned) session.
- [ ] A Go test for the text: past tense, `none` for a seatless session.
- [ ] WP09's grammar test (`internal/cli/commandgrammar_test.go`) will parse this command. Keep it to the exact flags above.

**Edge cases / notes**

- `--include-departed` is there because the session may have been removed by the time the lead reads the note.

### Subtask T029 – Lead absence opens once at the lapse

**Purpose**

A lead that goes away opens one absence episode. Its hold end doesn't open a second (R-14 finding 13; IC-03 risk).

**Steps**

1. Confirm the path:
   - WP04's lapse calls `leadDeparted` for a live lead, decided before the state change;
   - `LeadDeparted` → `openAbsence(project, at = away_since, replace = true)` (`absence.go:44-62`);
   - `LiveLeadAt` uses `leadEligible`, which requires `live()` and `lease_deadline > at`, so the departing lead doesn't count as live.
2. At `held_until`, `leadCandidate` is false for an away session, so `leadDeparted` isn't called. Add a Go test that walks a lead through lapse → hold end with no other lead, and asserts one absence episode.
3. **On return**, WP04 calls `LeadArrived`, which ends the absence (`endAbsence`, `absence.go:65-72`) and publishes retained notes (T027). A second lapse opens a new episode, as today.
4. The absence ladder (`applyAbsence`, `absence.go:93-112`, and `owesWork`, `:115-121`) is unchanged. Open obligations of an away worker still count as owed work (plan.md IC-02 "Lead and work visibility").
5. If steps 1–3 need no code in `absence.go`, change nothing there; the test is the deliverable.

**Files**

- `internal/manager/absence.go` (test only unless needed), `internal/manager/publish.go`.

**Validation**

- [ ] One absence episode across lapse and hold end (Go test).
- [ ] A restart while the lead is away opens no second episode.

**Edge cases / notes**

- Lead absence from agent-bus#243 is otherwise unchanged (spec "A lead goes away").

## Test Strategy

- **Red first.** Write each Go test before its code and record the observed base failure in the commit message. Every test names the risk it guards; one owning test per behaviour.
- **Contract vectors this WP makes pass** (WP02 wrote them with pending markers; remove each marker that passes here):
  - the K-5 vectors: one note per episode; past-tense text; retained with no lead and published on lead arrival after the worker returned; the lead's own away note on its return; no second note after a restart;
  - the paired gone-path alarm on the same fixture (FR-002's "no-op passable: no" row).
  Where a vector also needs WP07's pause, leave its marker and name WP07.
- **Vectorgate** on a `contractclock` build:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Add WP02's format-4 historical secondary as CI passes it. Multi-day crossings use logical `schedule` steps, never a multi-day `wait` (R-10).
- **Targeted tests:** `go test -count=1 ./internal/manager/... ./internal/messaging/... ./internal/membership/...`.
- Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done-when checks are backed by evidence.
- [ ] Runtime, frozen and documented alert shapes agree (K-5).
- [ ] Reproduce-first cases keep their regression test, and the commit message records the observed base failure.
- [ ] Relevant package tests and the slice-1 vectorgate pass. Any vector still marked pending is named with its owning WP.
- [ ] No unrelated refactor, new module, new message kind or unrecorded out-of-map edit.
- [ ] `gofmt -l` is clean.
- [ ] The hand-in records the checks run, failures, limitations, every out-of-map edit, and the exact review subject.

## Risks

- `publishOpen` calling `DeliveryState` on a session subject would fail every lead arrival once a note exists (T027 step 2).
- Closing the note on return would lose it for a project with no live lead.
- Dating the note from the transaction clock would misreport "went away at" after a lazy lapse.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Fable 5.2, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort.

- tasks.md names no round-3 fix and no extra review-brief item for WP06. Review against its goal: exactly one `session_away` note per episode, retained until published, in past-tense text, with a command the receiving lead can run.
- Check the IC-03 risk: lead absence opens once at the lapse and isn't reopened at `held_until`.
- Check that the K-5 vector runs the rendered command from a lead-only profile.
- Check that runtime, frozen and documented shapes agree, and that the lapse call site is the only edit in `expiry.go`.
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
