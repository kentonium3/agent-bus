---
work_package_id: WP12
title: "Provider channel boundary, skill, docs and acceptance"
dependencies: [WP06]
requirement_refs: [NFR-001, NFR-003, C-001, C-003, C-004, SC-001, SC-002]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
subtasks: [T057, T058, T059, T061]
phase: Phase 4 — Boundary, docs, acceptance and rollout
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: ["internal/cli/enroll_boundary_test.go","internal/wake/attach_boundary_test.go","internal/install/skill_seat_flow_test.go"]
execution_mode: code_change
model: ''
owned_files: ["internal/cli/enroll.go","internal/cli/enroll_boundary_test.go","internal/cli/help.go","internal/cli/help_test.go","internal/wake/attach.go","internal/wake/attach_boundary_test.go","internal/install/skills/agent-bus/*.md","internal/install/skill_seat_flow_test.go","docs/deployment.md","docs/concepts.md","docs/design/state-machines.md","internal/buildgate/gates_test.go"]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
## Slice-1 thinning (amendment, 2026-12-22)

By lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az. This section overrides anything below that conflicts with it.

- **WP12 is thin:** it depends on WP06 only. It covers the seat-add quickstart and user docs (T057), the size reconciliation (T058), the automated-row results (T059) and the lean audit and hand-in (T061). Acceptance is manual: a live run, with the lead, that adds one real Office4 seat with `agent-bus seat add` and the printed launch line, and shows the seat joined, able to receive work and wake.
- **Deferred with their WPs** (text kept below for reuse): T055 provider channel boundary (FR-014), T056 skill question relay, T060 real Windows flow. Don't touch internal/cli/enroll.go or internal/wake/attach.go for the boundary.
- **Original frontmatter, kept for reference:** `dependencies: [WP01, WP02, WP03, WP04, WP05, WP06, WP07, WP08, WP09, WP10, WP11]`; `requirement_refs: [FR-014, NFR-001, NFR-002, NFR-003, C-001, C-002, C-003, C-004, C-005, SC-001, SC-002, SC-003, SC-004, SC-005, SC-006]`; `subtasks: [T055, T056, T057, T058, T059, T060, T061]`.
- **Gates:** every gate passes CI-faithfully on the integrated tree before accept (m-tr32q95hwhwlfwmb3asokenc0x).

# Work Package Prompt: WP12 – Provider channel boundary, skill, docs and acceptance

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP12 --note "..."` (stored in the status event log).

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

- [ ] Provider channel boundary, skill, docs and acceptance is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-014, NFR-001, NFR-002, NFR-003, C-001, C-002, C-003, C-004, C-005, SC-001, SC-002, SC-003, SC-004, SC-005, SC-006 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 19, 21, 23 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 120 added non-test Go lines (144 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-11; AD-13 and all acceptance ADs; C-17; spec FR-014 amendment. Allocation: channel boundary 90 plus skill/help 30; docs/JSON/test lines excluded. WP03 owns confirm.go, WP10 owns supervisor.go; consume their recorded provider/prompt results and request corrections from those owners instead of editing them. External dependencies: mission B plus #256/#257 must have merged for final acceptance. M1/M4 belong to WP08, M3 to WP07; WP12 owns real Windows M2 and aggregates all evidence. Do not edit mission artifacts or add report files during implementation: hand-in/status evidence uses existing channels.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-m40ymt8a1dhhs470xg5uq3gdhx). In docs/deployment.md, record a known limitation: on macOS, `session stop` can't end a live attended provider; it reports unknown, and the operator closes the provider's terminal (follow-up #276).
- **Directive 6:** Select the channel boundary from the provider recorded on the join and mechanically verify all acceptance mappings and size; agents interpret real prompts only.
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
spec-kitty agent action implement WP12 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T055 – Replace placeholder command with provider-driven boundary

**Purpose**

Replace placeholder command with provider-driven boundary within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Update enroll advance and attach to read the provider recorded at join: launch-bound seat.provider, otherwise provider from wake configuration supplied at enrolment. codex gets the terminal polls-by-hand boundary; claude_code before first prompt gets awaiting_prompt with command null. Remove <from the prompt>. Preserve unseated enroll behaviour, mission A one-prompt rule and stale-ack continuity. Never infer hand polling from readiness.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/enroll.go`, `internal/wake/attach.go`, `internal/cli/enroll_boundary_test.go`, `internal/wake/attach_boundary_test.go`.

**Validation**

- [ ] Quickstart 23 owner: TestEnrollProviderBoundary covers Codex joined and Claude before first prompt, plus missing/stale readiness controls.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T056 – Reduce the skill to question relay and update CLI help

**Purpose**

Reduce the skill to question relay and update CLI help within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. In shared.md, claude.md and codex.md say seat questions arrive in wake notifications and agents never run operator choices. Remove wait/check/answer-once-more, pasted enrolment and hand-kept seat steps. Do not put state/deadline/credential inference or admin settings in the skill. Update help for new operator commands without exposing them through MCP.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/skills/agent-bus/*.md`, `internal/install/skill_seat_flow_test.go`, `internal/cli/help.go`, `internal/cli/help_test.go`.

**Validation**

- [ ] Quickstart 19 owner: TestSeatFlowSkillText asserts both positive sentences and absence of removed steps/admin settings.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T057 – Document the shipped flow and migration cutover

**Purpose**

Document the shipped flow and migration cutover within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Update deployment.md, concepts.md and state-machines.md for seat add/start/list/questions/restart/autostart, derived phase names and attended backend. Describe hand-written repos, exact command context, B resume/past-window approval, server health and unsupported Windows autostart. Replace RESUME files, launch sheets and manual wake configs; explain format-5 snapshot restore before first format-6 write, then forward fix. Record #197 superseded by D102; #234 attach-answer result remains separate.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/deployment.md`, `docs/concepts.md`, `docs/design/state-machines.md`.

**Validation**

- [ ] Docs agree with actual refusal codes/commands and FR-006/007/014 amendments; no copied host runbook or new helper script.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T058 – Reconcile component size gates to the R-17 ledger

**Purpose**

Reconcile component size gates to the R-17 ledger within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Measure added non-test Go against mission A baseline, separating B's additions and counting each owned line once. Use per-WP ledger and package allocations in tasks.md (total 3,460; 20% about 4,150). Update existing buildgate measured/exact package caps only with observed component totals; do not raise dependency gates or use obsolete 2,436/3,216 totals. Record justified overruns under NFR-003 rather than dropping required behaviour.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/buildgate/gates_test.go`.

**Validation**

- [ ] Quickstart 21 owner: existing TestSizeGate and measured ledger prove component allocation compliance or a reasoned overrun. Tests estimate is about 8,200 lines, tracked separately.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T059 – Collect native suite and every automated-row result

**Purpose**

Collect native suite and every automated-row result within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. After all behavioural WPs consolidate, run quickstart targeted suites, full suite, existing contract validator/gates/conformance and buildgate on Go 1.27.4 with native Linux/macOS/Windows CI or hosts. Use the tasks.md exact-one row-owner table and named tests/vectors; return failures to their owners. Run late WP06 adoption and WP04 unified-mode checks after WP11/B. This is evidence aggregation, not reassignment or duplicate tests.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `Read all owning tests`, `change only the owned help/docs/buildgate files when relevant.`.

**Validation**

- [ ] Every automated row 1–25 has its owning observed pass. Cross-compilation alone is not native evidence; missing evidence keeps acceptance incomplete.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T060 – Complete real Windows flow and aggregate manual checks

**Purpose**

Complete real Windows flow and aggregate manual checks within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Own M2: on Windows PowerShell run seat add, the sole start line and real provider, observe enrolled with no pasted prompt/approval stop, then requested after exit. Record exact binary/provider versions and results. Collect M1/M4 native survival from WP08 and M3 screen/keys/version from WP07; if M3 fails record FR-007 deferred rather than silently green. Lead runs manual checks before PR leaves draft.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `Read quickstart.md`, `evidence in existing hand-in/status channels only.`.

**Validation**

- [ ] M1–M4 observations are linked, with native reboot/login/survival matrices, Windows lifecycle and honest consent disposition.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T061 – Finish lean audit and review-ready rollout hand-in

**Purpose**

Finish lean audit and review-ready rollout hand-in within WP12's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Audit every addition for normal-use/tested purpose; remove unnecessary machinery through its owning WP. Record deletable ~1,340 host Python lines plus helper/unit/manual files, without deleting anything outside repo. Hand in exact review subject, all test/manual links, per-WP/component sizes, overruns and limitations. Respect two review rounds and distinct-model judgment review at author tier or higher; park if unavailable. Leave human PR landing/merge control intact.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/deployment.md`, `docs/concepts.md`, `docs/design/state-machines.md`, `internal/buildgate/gates_test.go`.

**Validation**

- [ ] No untested rare-case machinery; all contracts pass; acceptance remains incomplete for missing native/manual evidence. Planner validates/finalizes tasks before implementation.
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
- Quickstart ownership here is exactly rows 19, 21, 23. Aggregate evidence elsewhere does not create another owner.
- M2 needs a real Windows PowerShell/provider run. Aggregate M1/M3/M4 evidence from their owners.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 19 — sole owner WP12:** TestSeatFlowSkillText passes all clauses and controls of that row.
- [ ] **Quickstart 21 — sole owner WP12:** Existing TestSizeGate plus measured R-17 allocation ledger passes all clauses and controls of that row.
- [ ] **Quickstart 23 — sole owner WP12:** TestEnrollProviderBoundary passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 120 planned added non-test Go lines, with allowance 144 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.
- [ ] **Shared candidate test bus (lead grant, 2026-12-22, m-2m080dqva4x00ds7jy234uyu48):** the lean audit may move WP03's duplicated candidate test bus fixture (~127 lines in each of internal/governance/publish_test.go and internal/wake/confirm_test.go) into one new shared test-support file.

## Risks

- Readiness can be stale or missing and must never decide the provider boundary. Passing fake-provider tests cannot satisfy real Windows or native service-survival observations. A size overrun needs a reason, not removal of required behaviour.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Select the channel boundary from the provider recorded on the join and mechanically verify all acceptance mappings and size; agents interpret real prompts only.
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
