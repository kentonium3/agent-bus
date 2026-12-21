---
work_package_id: WP10
title: "Derived seat questions, operator commands, list and wake relay"
dependencies: [WP05, WP06, WP09]
requirement_refs: [FR-004, FR-009, FR-010, C-001, C-005, NFR-003, SC-005]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
subtasks: [T045, T046, T047, T048, T049, T050]
phase: Phase 3 — Operator surfaces and restart
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: ["internal/membership/questions.go","internal/membership/questions_test.go","internal/membership/seat_menu.go","internal/cli/seat_questions.go","internal/cli/seat_list.go","internal/cli/seat_attach.go","internal/cli/seat_questions_test.go","internal/cli/seat_list_test.go","internal/wake/seat_questions.go","internal/wake/seat_questions_test.go","internal/api/seat_questions_test.go","internal/api/seat_questions_wiring.go"]
execution_mode: code_change
model: ''
owned_files: ["internal/membership/questions*.go","internal/membership/seat_menu*.go","internal/cli/seat_questions*.go","internal/cli/seat_list*.go","internal/cli/seat_attach*.go","internal/cli/attempts.go","internal/cli/attempts_test.go","internal/wake/supervisor.go","internal/wake/supervisor_test.go","internal/wake/seat_questions*.go","internal/api/seat_questions_test.go","internal/api/seat_questions_wiring.go"]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP10 – Derived seat questions, operator commands, list and wake relay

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP10 --note "..."` (stored in the status event log).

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

- [ ] Derived seat questions, operator commands, list and wake relay is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-004, FR-009, FR-010, C-001, C-005, NFR-003, SC-005 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 8, 10, 11, 12 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 400 added non-test Go lines (480 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-09 questions/list half; AD-9; C-4/C-6/C-10..C-12; R-17 N2/N3 and R-18 B2/N5. Allocation: membership 130, CLI 180, wake 90. External dependencies: mission B's away state (no past-window approval intent exists, seam change 2026-12-21); #256 menu formatter; #257 envelope command field. These are not WP dependencies and must be merged/frozen before their consumers finalize. WP06 supplies core operator-profile rendering, WP05 owns Ops registration in membership/api.go and seat status in seats.go: it must wire the question/menu helpers defined in this WP with no ownership overlap. WP04 owns existing CLI start/stop pins; new list/questions/attach commands register additively in their own files. Server commands use seat profile; remote CLI local form uses the profile just authenticated, never a checkpoint.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4). Once #256 and #257 are on main, this package adds their shapes to the contract files and to row D110, with the pins regenerated. This is its only permitted edit outside `owned_files`.
- **Directive 6:** Derive one stable question per source condition and return exact profile-prefixed, machine/shell-labelled, launch-pinned commands; answers stay with existing authorized operations.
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
spec-kitty agent action implement WP10 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T045 – Derive stable questions from existing membership records

**Purpose**

Derive stable questions from existing membership records within WP10's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Implement questions.go and read-only seat.questions route via WP05's Ops seam: operator any seat, session own seat only. Derive approval/workspace from pending intents, late_launch from join_deadline uncertain, session_lost from away/gone/retired/removed. Stable id is intent id or seat:launch_id; since is source transition. Late launch wins over other derived conditions; removal closes questions by removing the source. No question record family.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/questions*.go`, `internal/api/seat_questions_test.go`, `internal/api/seat_questions_wiring.go`.

**Validation**

- [ ] TestSeatQuestionsKindsAndAuthority covers four kinds, stable rereads, no duplicates, removal closure and forbidden cross-seat session reads.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T046 – Render exact commands on the server with execution context

**Purpose**

Render exact commands on the server with execution context within WP10's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Use WP06's core formatter for operator_profile {config_home,state_home}; choices carry runs_on, shell, profile_prefix, prefixed command, approver and navigation. Pin all mutating seat choices with --launch/--epoch. late_launch reports observed consent confirmed/not_seen, absent or unknown; no consent inference from lateness. terminal inspection is seat attach on that machine; attended inspection names its live terminal, or pinned stop if it is gone. Use #256 formatting and #257 command field where surfaced as an envelope warning.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/questions.go`, `internal/membership/questions_test.go`, `internal/cli/seat_questions*.go`.

**Validation**

- [ ] Quickstart 10 owner: TestSeatQuestionCommandsAndPins proves session forbidden on operator choice and stale stop state_conflict after a newer launch, with current-pin control.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T047 – List seats and provide backend-specific reach and attach

**Purpose**

List seats and provide backend-specific reach and attach within WP10's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Implement seat list [--all] over operator menu read; add seat_menu.go projection with phase, session_state, question count and reach. Exclude retired by default, include with --all. Terminal reach is exact rendered seat attach --seat S; attended live reach is machine/terminal information with no command, otherwise rendered start --seat S. seat attach wraps launch-child --attach locally. Remote list/questions adds local command form with locally authenticated profile, alongside seat-machine form.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seat_menu*.go`, `internal/cli/seat_list*.go`, `internal/cli/seat_attach*.go`, `internal/cli/seat_questions.go`.

**Validation**

- [ ] Quickstart 8 owner: TestSeatListAndStatusPhases uses requested/launched/enrolled plus retired --all and both backend reach forms, asserting WP09's status page agrees.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T048 – Discover the seat operator profile for credential_missing

**Purpose**

Discover the seat operator profile for credential_missing within WP10's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Update operator-operation refusal in attempts.go: name data.profile and data.seat_operator_profile when known, return the exact rendered next command. In a launch profile read its own seat with the session credential; do not require the missing operator credential to discover the profile. Outside a seat name only the searched profile; do not read the provisioning checkpoint for discovery.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/attempts.go`, `internal/cli/attempts_test.go`.

**Validation**

- [ ] Quickstart 12 owner: TestOperatorCredentialMissingSeatProfile proves discovery with only the seat session credential, default/non-default shell rendering and no-checkpoint control.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T049 – Relay pending questions before and after enrolment

**Purpose**

Relay pending questions before and after enrolment within WP10's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Update supervisor awaiting_approval/choosing_workspace path to relay choice_required data before enrolment; after enrolment read own-seat questions. Use #256 rendering and fully prefixed commands from the server; operator choices say the operator runs this with !. Emit read-only notifications with no answer tool. Preserve mission A's one-process confirmation, launch challenge and refreshed timer logic.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/wake/supervisor.go`, `internal/wake/seat_questions*.go`, `internal/wake/supervisor_test.go`.

**Validation**

- [ ] Quickstart 11 owner: TestWakeSeatQuestionsBeforeAndAfterEnroll asserts choices, prefix and ! instruction on both paths without adding another confirmation prompt.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T050 – Consolidate authority, first-answer and launch-race checks

**Purpose**

Consolidate authority, first-answer and launch-race checks within WP10's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Exercise existing target operations: operator approval completes the pending intent, session approval is forbidden; repeated idempotent approval may return unchanged, other stale revisions/pins state_conflict. Ensure no public answer endpoint or MCP operator tool was introduced. Integrate status question count/reach with WP09 and B's past-window intent with WP11.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/questions_test.go`, `internal/api/seat_questions_test.go`, `internal/cli/seat_questions_test.go`.

**Validation**

- [ ] TestSeatQuestionCommandsAndPins and TestSeatQuestionsKindsAndAuthority are the single behaviour owners; integration adds cases rather than cloning tests at each layer.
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
- Quickstart ownership here is exactly rows 8, 10, 11, 12. Aggregate evidence elsewhere does not create another owner.
- Native manual evidence is assigned in tasks.md; do not replace it with a fake-provider pass.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 8 — sole owner WP10:** TestSeatListAndStatusPhases passes all clauses and controls of that row.
- [ ] **Quickstart 10 — sole owner WP10:** TestSeatQuestionCommandsAndPins; TestSeatQuestionsKindsAndAuthority passes all clauses and controls of that row.
- [ ] **Quickstart 11 — sole owner WP10:** TestWakeSeatQuestionsBeforeAndAfterEnroll passes all clauses and controls of that row.
- [ ] **Quickstart 12 — sole owner WP10:** TestOperatorCredentialMissingSeatProfile passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 400 planned added non-test Go lines, with allowance 480 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- The ! instruction relays operator authority and cannot grant it. A second question store, generic answer endpoint or stale unpinned stop creates a competing authority path. A foreground terminal cannot be attached remotely.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Derive one stable question per source condition and return exact profile-prefixed, machine/shell-labelled, launch-pinned commands; answers stay with existing authorized operations.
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
