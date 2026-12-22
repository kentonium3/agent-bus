---
work_package_id: WP04
title: Attended Foreground protocol and unified start decision
dependencies: [WP01]
requirement_refs: [FR-001, FR-002, FR-003, FR-013, C-003, NFR-003, SC-002]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-entry-point-01MACZKV
base_commit: d87341ac89a3ab983632123cf2f91e2d006420dc
created_at: '2026-12-21T23:01:44.156934+00:00'
subtasks: [T015, T016, T017, T018, T019, T020]
phase: Phase 2 — Store, launch and provisioning
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/launcher/
create_intent: [internal/launcher/foreground.go, internal/launcher/foreground_test.go, internal/launcher/process_identity_windows.go, internal/launcher/process_identity_unix.go, internal/launcher/owner_windows.go, internal/cli/start_decision.go, internal/cli/start_decision_test.go, internal/cli/attended_start_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/launcher/api.go, internal/launcher/backend.go, internal/launcher/child.go, internal/launcher/owner_other.go, internal/launcher/backend_test.go, internal/launcher/terminal_test.go, internal/launcher/provider_test.go, internal/launcher/foreground*.go, internal/launcher/process_identity*.go, internal/launcher/owner_windows.go, internal/cli/seat.go, internal/cli/seat_attempt.go, internal/cli/seat_evidence.go, internal/cli/launch_child.go, internal/cli/commands.go, internal/cli/grammar.go, internal/cli/seat_start_test.go, internal/cli/seat_evidence_test.go, internal/cli/launch_child_test.go, internal/cli/start_decision*.go, internal/cli/attended_start_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – Attended Foreground protocol and unified start decision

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP04 --note "..."` (stored in the status event log).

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

- [ ] Attended Foreground protocol and unified start decision is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-001, FR-002, FR-003, FR-013, C-003, NFR-003, SC-002 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 4, 5, 22, 24 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 620 added non-test Go lines (744 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-04; AD-2 and AD-6; C-3/C-4; R-17 B2/B3 and R-18 B3/N5. Budget is attended 560 plus 60 of the shared CLI 360. External dependency: B's frozen resume eligibility is an input, not a C-owned replacement path. Work on launcher protocol can precede B; end-to-end rows 4/5/22 need WP05 and B before final acceptance. Register all changed existing seat.configure/start/stop options here; later new CLI commands register in their own owned files with existing command/Handler maps. No new routing framework. This WP owns the journal representation and Terminal.Start call site; expose the direct consent method call for WP07 via its planned implementation, coordinating consolidation without giving WP07 backend.go.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4). The shared decision also returns `fresh` for a session past the 7-day window. This package implements that effect once, for start, autostart (WP08) and restart (WP11): record a fresh conversation with `seat.configure`, start new, and say the old identity could not resume. A removed or revoked session isn't covered: `start` refuses or asks as planned.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-94rga4swe1t2pljjfk9168brb9). WP04 makes three edits outside its files: the render.go seam (attended-preflight refusals to stderr, with a stdout regression test), the journal schema's identity requirement scoped to attended targets, and surfaces.md's pre-upgrade rule scoped to attended journals. D110 notes the correction. The reviewer checks that only those lines change.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-hwm3znt7ftwogezw8l6ibx7nni). On session_retired, WP04 leaves the seat and refuses with the seat questions command. It doesn't fresh-start, because B's refusal can't tell removal from expiry. WP05 later switches the single decision point to the seat view's retirement cause.
- **Directive 6:** Use one start-mode decision for manual start and autostart, and classify verified provider identity as alive, absent or unknown.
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
spec-kitty agent action implement WP04 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T015 – Share one deterministic start-mode decision

**Purpose**

Share one deterministic start-mode decision within WP04's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Implement StartSeat/start-decision use for never-joined new, resumable resume and verified live provider already_running (exit 0 with reach). Check explicit --new/--resume against that result, refuse session_live for live adoption, state_conflict for --new on joined conversations, and keep unknown evidence as a question/refusal. Prepare typed status fields for WP05/WP10 without storing phase. WP08 must call the same decision.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/start_decision*.go`, `internal/cli/seat.go`, `internal/cli/seat_attempt.go`, `internal/cli/commands.go`, `internal/cli/grammar.go`.

**Validation**

- [ ] Quickstart 22 owner: proposed TestStartSeatModeDecision covers both mode defaults and duplicate-conversation refusals against WP05's server controls.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T016 – Refuse attended output/terminal conflicts before reservation

**Purpose**

Refuse attended output/terminal conflicts before reservation within WP04's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Before seat.start, proof creation or journal reservation, refuse --json with JSON usage_invalid and the exact plain command; refuse noninteractive stdin or stdout with unsupported reason terminal_required. Plain output is a reservation line, consent reminder before handover and result after exit. Keep stdout owned by the provider during its run.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/seat_attempt.go`, `internal/cli/attended_start_test.go`.

**Validation**

- [ ] Quickstart 24 owner: TestAttendedPreflightNoReservation asserts zero reservation calls/local effects for both refusals.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T017 – Run the attended provider through Foreground

**Purpose**

Run the attended provider through Foreground within WP04's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Add Foreground separate from Child's 45-second JSON protocol. Under the launch lock reserve, write proof/private MCP under config and journal outstanding under state; release before spawn. Inherit stdin/stdout/stderr (Windows console), spawn provider and durably write completed with provider pid/start/boot. Wait without Child timeout; on known exit submit absent+completed+stop:true pinned by launch/epoch even with a current lease.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/launcher/foreground*.go`, `internal/launcher/api.go`, `internal/cli/launch_child.go`, `internal/cli/seat_attempt.go`.

**Validation**

- [ ] Quickstart 4 owner: TestAttendedSeatLifecycle proves starting → ready → vacant, no pasted prompt and no workspace/approval boundary using the fake provider.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T018 – Probe and stop the provider on each OS

**Purpose**

Probe and stop the provider on each OS within WP04's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Add process identity helpers for pid plus creation/start time plus boot id; terminal journals also gain boot_id. Windows uses syscall OpenProcess/GetProcessTimes, boot time from GetTickCount64 and verified TerminateProcess. PID reuse or different boot means absent, access/probe failure unknown. Route Windows trust/atomic files through existing platform owner-only primitives; add Windows provider lookup/environment forms rather than Unix owner checks.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/launcher/process_identity*.go`, `internal/launcher/owner_windows.go`, `internal/launcher/owner_other.go`, `internal/launcher/child.go`, `internal/launcher/backend.go`, `internal/cli/seat_evidence.go`.

**Validation**

- [ ] TestProviderIdentitySurvivesLauncher guards quickstart 24's killed-launcher case; TestProviderIdentityMismatch covers reused pid/boot and unknown probe.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T019 – Keep tmux dispatch and recorded conversation intact

**Purpose**

Keep tmux dispatch and recorded conversation intact within WP04's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Preserve Terminal.Start, Child JSON timeout and lock protocol for detached launches; carry the seat's recorded conversation and boot identity through dispatch/probe. Keep hosted behaviour unchanged. Reserve a narrow Terminal consent method call and journal result field for WP07, with no speculative plug-in layer.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/launcher/backend.go`, `internal/launcher/child.go`, `internal/cli/seat_attempt.go`, `internal/cli/launch_child.go`.

**Validation**

- [ ] Quickstart 5 owner: proposed TestTerminalRecordedConversation proves the terminal fake-provider path and recorded conversation.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T020 – Wire pins and consolidate native protocol evidence

**Purpose**

Wire pins and consolidate native protocol evidence within WP04's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Accept optional launch_id/hold_epoch (--launch/--epoch) in existing start/stop CLI handling; carry them to server operations and refuse mismatches there through WP05. Consolidate launcher/CLI suites and contract C-3/C-4 vectors with WP05 before closing. Obtain Windows native CI and preserve M2 for real PowerShell evidence; cross-compile alone is insufficient.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/seat.go`, `internal/cli/seat_evidence.go`, `internal/cli/seat_attempt.go`, `internal/cli/seat_start_test.go`, `internal/cli/attended_start_test.go`.

**Validation**

- [ ] Rows 4, 5, 22, 24 are owned here once their server dependencies pass; do not report end-to-end green from a launcher-only fake.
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
- Quickstart ownership here is exactly rows 4, 5, 22, 24. Aggregate evidence elsewhere does not create another owner.
- Native manual evidence is assigned in tasks.md; do not replace it with a fake-provider pass.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 4 — sole owner WP04:** TestAttendedSeatLifecycle passes all clauses and controls of that row.
- [ ] **Quickstart 5 — sole owner WP04:** TestTerminalRecordedConversation passes all clauses and controls of that row.
- [ ] **Quickstart 22 — sole owner WP04:** TestStartSeatModeDecision (after WP05/WP11) passes all clauses and controls of that row.
- [ ] **Quickstart 24 — sole owner WP04:** TestAttendedPreflightNoReservation; TestProviderIdentitySurvivesLauncher passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 620 planned added non-test Go lines, with allowance 744 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- Holding the launch lock while waiting for the provider deadlocks probes and restarts. Using launcher identity loses evidence when it dies. Unknown evidence must never release the launch.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Use one start-mode decision for manual start and autostart, and classify verified provider identity as alive, absent or unknown.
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
