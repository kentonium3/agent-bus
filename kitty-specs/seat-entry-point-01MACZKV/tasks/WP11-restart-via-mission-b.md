---
work_package_id: WP11
title: "Widen resumeSeat and restart exclusively through mission B"
dependencies: [WP05, WP09, WP10]
requirement_refs: [FR-008, FR-013, C-002, C-005, NFR-003, SC-004]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
subtasks: [T051, T052, T053, T054]
phase: Phase 3 — Operator surfaces and restart
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: ["internal/membership/seat_restart_test.go","internal/cli/seat_restart.go","internal/cli/seat_restart_test.go","internal/api/seat_restart_test.go"]
execution_mode: code_change
model: ''
owned_files: ["internal/membership/seat_join.go","internal/membership/seat_restart*.go","internal/cli/seat_restart*.go","internal/api/seat_restart_test.go"]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP11 – Widen resumeSeat and restart exclusively through mission B

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP11 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `<div>`, `<script>`.
Use language identifiers in code blocks.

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

- [ ] Widen resumeSeat and restart exclusively through mission B is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-008, FR-013, C-002, C-005, NFR-003, SC-004 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 20 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 120 added non-test Go lines (144 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-10; AD-10; C-16; R-14 seam as corrected. External dependency: mission B merged with frozen operation name, refusal codes, format-5 step and resume window (7 days); do not invent an interim resume path. B owns rejoin/joinSession in join.go, API session-state gate, acknowledge continuity retirement guards and expiry away transition. C owns resumeSeat in seat_join.go. This is the last behavioural feature WP; WP12 is acceptance/docs. Allocation: 120 of shared CLI 360; seat guard edits replace code rather than add a new membership component. WP05 already enforces conversation uniqueness; final bindSeat explicit equality guard belongs here. WP06 retains ownership of quickstart 17 and runs its adoption integration after this WP.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4). WP04 implements the fresh start past the 7-day window once. `seat restart` calls it for a past-window, removed or revoked session.
- **Directive 6:** Resumability within the 7-day window comes from mission B's entry point; removal, revocation or a session past the window selects a fresh conversation on the same seat, and no question is asked (no past-window resume approval exists (Kent's decision, relayed by the lead, 2026-12-21, m-8ofdavaz5zp03r2ieemhz1ed69): past the 7-day window the restart enrols fresh).
- **Ownership:** only the frontmatter `owned_files` entries may be changed. New files are declared in `create_intent`; no `kitty-specs/` path is owned. A cited context path outside ownership is read-only. Shared-file owners prepare concrete call-site seams; later WPs add implementation in their disjoint files. Do not make an out-of-map edit even if the earlier mission's model allowed it: ask the planner to reallocate first.
- New helper/test names below are planned names, not claims they already exist. Existing paths were checked at authoring; `create_intent` identifies planned-new paths. Preserve existing behavioural tests unless this contract deliberately changes their outcome.
- Keep credentials, launch proofs and confirmation handles out of diagnostics. Use scratch fixtures, generic origins and existing owner-only platform primitives.
- Keep execution evidence in existing hand-in/status channels, not this prompt's history and not new report files.

## Branch Strategy

- Planning base: `feat/seat-entry-point`.
- Merge target: `feat/seat-entry-point`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP11 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T051 – Replace the prior launch-bound intent guard with B eligibility

**Purpose**

Replace the prior launch-bound intent guard with B eligibility within WP11's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Widen resumeSeat from gone-only/prior launch-bound joined intent to the recorded conversation's session accepted by B (away/gone/rule-retired as B defines). Call B's frozen entry point; preserve identity, claims and assignments. Retain project/role/principal and launch-proof checks; do not duplicate B's window/continuity calculation.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seat_join.go`.

**Validation**

- [ ] TestSeatRestartUsesMissionB asserts a previously unseated adopted conversation can resume and ordinary seated continuity retains session id.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T052 – Bind only the recorded conversation; past-window restart enrols fresh

**Purpose**

Bind only the recorded conversation; past-window restart enrols fresh within WP11's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. In bindSeat reject a different conversation rather than overwrite the recorded value; allow the matching unbound recorded conversation. Past the 7-day window B refuses resume; seat restart then records a fresh conversation on the same seat with seat.configure and runs start --new, printing that the old identity could not resume. No question is raised (no past-window resume approval exists (Kent's decision, relayed by the lead, 2026-12-21, m-8ofdavaz5zp03r2ieemhz1ed69): past the 7-day window the restart enrols fresh).
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seat_join.go`, `internal/membership/seat_restart_test.go`.

**Validation**

- [ ] TestSeatRestartPastWindowFresh verifies no question is raised, a fresh conversation is recorded on the same seat, the new start succeeds and the output names the lost identity.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T053 – Implement seat restart with launch pins and explicit fresh-session branch

**Purpose**

Implement seat restart with launch pins and explicit fresh-session branch within WP11's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Add CLI seat restart --seat S [--launch L --epoch E] using StartSeat --resume. If B says session was removed/revoked, report old identity could not resume, configure a fresh unique conversation on that same seat and use start --new. Rule retirement stays with B resume. Check pins before mutation and never use this branch for an ambiguous/unknown failure.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/seat_restart*.go`, `internal/membership/seat_restart_test.go`.

**Validation**

- [ ] TestSeatRestartRemovedFreshConversation proves same seat/new conversation/new session after removal and revocation, and stale pin refusal.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T054 – Run identity and adopted-seat integration after B

**Purpose**

Run identity and adopted-seat integration after B within WP11's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Run frozen C-16/B vectors, CLI and API integration for in-window identity equality, past-window fresh enrolment and removed fresh session. Ask WP06 to execute its owning TestSeatAddAdoptionSameIdentity without editing its tests. Finalize the automatic StartSeat resume path consumed by autostart; removed autostart sessions still leave and ask, never silently start fresh.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/api/seat_restart_test.go`, `internal/cli/seat_restart_test.go`, `internal/membership/seat_restart_test.go`.

**Validation**

- [ ] Quickstart 20 owner: TestSeatRestartUsesMissionB, TestSeatRestartPastWindowFresh and TestSeatRestartRemovedFreshConversation. Quickstart 17 remains WP06's single owner.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

## Test Strategy

- Every test names the risk it guards; one owning test per behaviour at the lowest useful layer. The named test families are proposed additions to existing suites unless explicitly marked existing.
- Contracts/vectors come first. Use existing package tests, contract validator/gates and the fake provider; no new test framework, package or module.
- Budget the layers before coding: contract schema/catalogue checks, the specific owner tests above, and native/platform integration only where needed. Mission test estimate is about 8,200 lines, separate from non-test size.
- During implementation run relevant owned-package tests with `go test -count=1`, then the affected existing vectors and contract gates. WP12 runs the native three-platform/full acceptance pass.
- At the contract checkpoint schema/catalogue/gate checks must pass; any intentionally not-yet-implemented behaviour vector is listed by exact vector ID and downstream WP. At final acceptance every vector passes.
- Quickstart ownership here is exactly rows 20. Aggregate evidence elsewhere does not create another owner.
- Native manual evidence is assigned in tasks.md; do not replace it with a fake-provider pass.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 20 — sole owner WP11:** TestSeatRestartUsesMissionB; TestSeatRestartPastWindowFresh; TestSeatRestartRemovedFreshConversation passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 120 planned added non-test Go lines, with allowance 144 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- Treating rule retirement like operator removal loses a resumable identity. Treating removal/revocation as resumable defeats an explicit operator action. Past the window there is no approval path; the restart enrols fresh.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Resumability within the 7-day window comes from mission B's entry point; removal, revocation or a session past the window selects a fresh conversation on the same seat, and no question is asked (no past-window resume approval exists (Kent's decision, relayed by the lead, 2026-12-21, m-8ofdavaz5zp03r2ieemhz1ed69): past the 7-day window the restart enrols fresh).
- Inspect the normal-use failure paths in this WP's subtasks and its Risks section; preserve identity, current authority and owner boundaries.
- Require relevant contract-vector passes, the pre-PR lean audit, measured R-17 size/overrun reasoning and honest native/manual evidence.
- Keep the two-round cap. Judgment reviewer must differ from Claude implementer and be at least the author's tier; do not import a cheaper substitute or an unrequested fixed reviewer model from the older mission.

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
