---
work_package_id: WP07
title: Visible-pane consent confirmation for detached seats
dependencies: [WP01]
requirement_refs: [FR-007, C-003, NFR-003]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-entry-point-01MACZKV
base_commit: 2b6ada30720ae55762c9c9d6636afd7b8931563e
created_at: '2026-12-21T23:01:52.963536+00:00'
subtasks: [T032, T033, T034, T035]
phase: Phase 2 — Store, launch and provisioning
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/launcher/
create_intent: [internal/launcher/consent.go, internal/launcher/consent_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/launcher/consent*.go, internal/contracttest/fakeprovider/**]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP07 – Visible-pane consent confirmation for detached seats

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP07 --note "..."` (stored in the status event log).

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

- [ ] Visible-pane consent confirmation for detached seats is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-007, C-003, NFR-003 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 7 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 140 added non-test Go lines (168 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-07; AD-7; C-15; spec FR-007 amendment excludes attended seats. R-10's exact screen/keys remain an implementation fact to read from the existing Office4 confirm-dev-channels helper and verify against installed Claude Code. Do not invent this exchange. WP04 owns backend.go and journal representation; this WP implements the narrow consent method in consent.go, and WP04 calls it at Terminal.Start consolidation. External dependencies do not include mission B for detector work. Keep fakeprovider extensions here, not in WP01's runner tree.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-zazey8ilgr720tl5ycu23xpvtg; lead ruling, 2026-12-21, m-ceju4v447o9tbx5d0iawt9op8v). WP08, not WP04, wires the Consent call and the journal field, because WP04 and WP07 are parallel lanes. `entry-consent` stays parked until WP08. M3 is run by the lead at acceptance, so FR-007 is built and not yet live-verified.
- **Directive 6:** Match only the exact live tmux pane's supported consent screen, send the pinned keys once, or send nothing.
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
spec-kitty agent action implement WP07 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T032 – Verify and pin the supported real consent exchange

**Purpose**

Verify and pin the supported real consent exchange within WP07's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. On the implementation host read the existing helper, observe the installed Claude Code consent text and key sequence, and record the version. Encode only verified text/keys as constants and a fixture in consent_test.go. Do not add or modify a host helper. If unavailable, report the exact missing evidence to the planner/lead and defer FR-007 explicitly.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/launcher/consent.go`, `internal/launcher/consent_test.go`.

**Validation**

- [ ] Manual M3 is owned here: exact installed version and observation must be recorded before FR-007 is claimed delivered.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T033 – Poll the visible pane and confirm at most once

**Purpose**

Poll the visible pane and confirm at most once within WP07's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Implement Terminal's consent helper using capture-pane on the exact target, visible pane only, 30-second bound at one-second intervals. Match the pinned screen and send-keys once, returning confirmed; otherwise not_seen, with no keys. Keep the attended reminder in WP04; do not automate attended terminal input. After sending the keys, check the visible screen has gone before reporting confirmed.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/launcher/consent.go`, `internal/launcher/consent_test.go`.

**Validation**

- [ ] TestConsentVisiblePaneOnly checks exact target, bounded no-screen path and a stale-scrollback negative.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T034 – Extend fake provider with screen and key consumption

**Purpose**

Extend fake provider with screen and key consumption within WP07's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Add a fakeprovider screen mode that renders the pinned screen and blocks until the expected keys arrive, rather than toggling consent_pending without testing detection. Preserve existing fake modes and use the current clock/process harness.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/contracttest/fakeprovider/**`.

**Validation**

- [ ] TestFakeProviderConsentScreen verifies that readiness is impossible until the expected keys are consumed.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T035 – Consolidate terminal dispatch and consent journal evidence

**Purpose**

Consolidate terminal dispatch and consent journal evidence within WP07's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Coordinate WP04's call site and journal consent field without editing backend.go/seat_attempt.go here. Run C-15 vectors against tmux plus fake provider and inspect confirmed/not_seen outcomes. No prompt means zero key sends, and stale scrollback is ignored.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/launcher/consent_test.go`, `internal/contracttest/fakeprovider/**`.

**Validation**

- [ ] Quickstart 7 owner: TestConsentScreenHandshake covers confirmation and both no-key controls; M3 remains independent real-provider evidence.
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
- Quickstart ownership here is exactly rows 7. Aggregate evidence elsewhere does not create another owner.
- M3 needs the real provider version/exchange; a fake screen proves detector mechanics only.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 7 — sole owner WP07:** TestConsentScreenHandshake passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 140 planned added non-test Go lines, with allowance 168 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- Matching stale scrollback sends unintended keys. If real screen/keys cannot be verified, record FR-007 deferred with the installed version; a fake match cannot substitute for M3.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Match only the exact live tmux pane's supported consent screen, send the pinned keys once, or send nothing.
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
