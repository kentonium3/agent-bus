---
work_package_id: WP02
title: Acknowledgement digest without timers (IC-01)
dependencies: [WP01]
requirement_refs:
- FR-001
- SC-001
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: cfa78dd3a1aeeb8d55f956114f834e2735f20f47
created_at: '2026-12-21T02:15:18.162906+00:00'
subtasks: [T008, T009, T010, T011]
phase: Phase 2 — Server behaviour (parallel after WP01)
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [internal/governance/digest.go, internal/governance/source.go, internal/governance/exceptions.go, internal/governance/publish.go, internal/membership/wiring.go, internal/governance/digest_test.go, internal/governance/publish_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Acknowledgement digest without timers (IC-01)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP02 --note "..."` (stored in the status event log).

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

- [ ] A timer-only publish leaves all role/effective acknowledgement digests equal and emits no instruction_changed notice (FR-001, SC-001).
- [ ] An instruction-text change changes acknowledgement digests and emits exactly one notice on the paired fixture (FR-001).
- [ ] ProjectDigest still changes for expiry and still binds approved_digest; program digest formula is unchanged (FR-001).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-1 and AD-2, IC-01, K-1 govern the implementation; AD-3/AD-10 are coordinated release obligations, not added WP dependencies.
- `policyDigests` includes expiry today at `internal/governance/digest.go:10`; effective inputs flow through `internal/governance/source.go:23`, `internal/governance/exceptions.go:32`, `internal/membership/wiring.go:32`.
- Approval comparison is at `internal/governance/publish.go:89`; republish/notice logic is at `internal/governance/publish.go:135` and `internal/membership/standing.go:96`.
- Timer fields are the whole expiry object at `internal/core/types.go:69`. Program digest inputs are at `internal/governance/programs.go:24`. *(Citation correction 2026-12-20: the `Expiry` type is at `internal/core/types.go:77`.)*
- **Other owners:** WP01 owns schemas/vectors/freeze and contract constants; WP03 owns format 4 and stored shapes; WP05 owns programs.go; WP06/WP07 own expiry delivery/application. Do not edit those files to implement this digest change.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP02 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP02 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T008 – Reproduce: timer-only republish changes role digests and notifies

**Purpose**

Prove the timer-only publish defect before changing the formula (FR-001, SC-001).

**Steps**

1. Extend the owning row in `internal/governance/publish_test.go` with current acknowledgements for at least two roles and capture their digests/notices.
2. Change only expiry in the fixture; assert role and effective digests remain equal and no instruction_changed delivery appears.
3. Write the test, run it on the base commit `1e2e6f27` and see it fail because timer-only publication changes acknowledgement digests and notifies.
4. Record the base command, failing assertion and stated failure reason in the commit message, then keep this exact test as the regression test.
5. Add an instruction-text change to the same fixture and require a different acknowledgement digest with exactly one notice.
6. Check the project approval digest differs for the timer-only publish, so the positive result cannot come from ignoring the new policy entirely.

**Files**

- `internal/governance/publish_test.go`, `internal/governance/digest_test.go`.

**Validation**

- [ ] Base failure is observed, not inferred.
- [ ] Timer-only operation reaches the real republish path.
- [ ] Instruction-change control still notifies once.
- [ ] Approval digest still covers changed expiry.

**Edge cases / notes**

- Use temporary fixtures and no live bus.
- Name the row for the risk: timer settings incorrectly invalidate instruction acknowledgement.

### Subtask T009 – Drop `expiry` from role and effective digests; keep the project digest

**Purpose**

Remove only expiry from role and effective acknowledgement inputs (FR-001; AD-1/AD-2).

**Steps**

1. Locate `policyDigests` in `internal/governance/digest.go` and distinguish its project and per-role canonical inputs.
2. Keep the project input unchanged, including expiry and the existing version-2 exceptions/programs rules.
3. Exclude expiry only from the per-role acknowledgement input; retain schema_version, project and the role's current fields.
4. Trace effective digest construction in `internal/governance/source.go` and `internal/governance/exceptions.go`; exclude expiry while preserving live exception changes.
5. Check `internal/membership/wiring.go` serves the timer-free effective digest and continues removing program content as today.
6. Run the digest tests with a changed grant/exception control as well as each timer field listed in the expiry object.

**Files**

- `internal/governance/digest.go`, `internal/governance/source.go`, `internal/governance/exceptions.go`, `internal/membership/wiring.go`, `internal/governance/digest_test.go`.

**Validation**

- [ ] All expiry members are excluded from acknowledgement input.
- [ ] Role fields remain included.
- [ ] Project digest formula is unchanged.
- [ ] Effective digest still reflects applicable exceptions.

**Edge cases / notes**

- Do not create old/new formula readers or translate persisted acknowledgements here.
- Do not remove capacity, limit or needs_approval; AD-2 deferred those questions.

### Subtask T010 – Republication compares the new digests; regenerate pinned digests

**Purpose**

Use the new digests throughout republish and update only the necessary pins (FR-001, SC-001; K-1).

**Steps**

1. Locate the per-session effective-digest comparison in `internal/governance/publish.go` and trace its MarkStale call.
2. Make republication compare the new acknowledgement digests consistently for standing and notice decisions.
3. Keep the existing once-per-digest notice deduplication semantics and preserve approved_digest comparison against ProjectDigest.
4. Update owned assertions in digest_test.go/publish_test.go for the new role/effective values.
5. Run WP01's regenerated `gov-export-v1-digest` and `gov-republish` vectors; if a remaining pin must change, coordinate with WP01 and record the smallest out-of-map edit.
6. Verify repeated instruction publication emits no duplicate notice, while a mixed timer/instruction change emits one notice for the instruction change.

**Files**

- `internal/governance/publish.go`, `internal/governance/publish_test.go`, `internal/governance/digest_test.go`.

**Validation**

- [ ] Timer-only republish leaves standing current.
- [ ] Mixed change still invalidates acknowledgement.
- [ ] Repeated unchanged publish does not duplicate notices.
- [ ] Pinned role values agree with K-1.

**Edge cases / notes**

- Do not edit membership/standing.go, which WP06 owns.
- An incorrect approval digest must still refuse publication; passing fixtures must use the matching project digest.

### Subtask T011 – Program digest ratchet test

**Purpose**

Ratchet the already timer-free program directive digest (FR-001 program half).

**Steps**

1. Read the program digest input at `internal/governance/programs.go:24` without editing the file owned by WP05.
2. Locate a reusable program fixture in the owned governance digest/publish tests.
3. Reconfigure operational policy without changing program, projects, directives or role_filter.
4. Assert the program acknowledgement digest remains equal and no directive-change notice is caused by that timer-only change.
5. Change a directive as the paired control and require a changed program digest.
6. Run the owned governance suite and record this row as a ratchet, separate from T008's required base failure.

**Files**

- `internal/governance/digest_test.go`, `internal/governance/publish_test.go`.

**Validation**

- [ ] Unchanged directive content retains its digest.
- [ ] Timer-only change does not notify the program scope.
- [ ] Directive control changes the digest.
- [ ] No program digest implementation change was needed.

**Edge cases / notes**

- Do not invent program timer fields: use the existing fixture's operational-policy change.
- If the owning fixture requires programs_test.go, coordinate the minimal out-of-map edit with WP05 and record why.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: governance digest/publish unit and integration rows, plus WP01's K-1 black-box vectors.
- Quickstart rows proved here: timer-only versus instruction-text republish; program reconfiguration without directive change (ratchet). Timer cadence is proved by WP06/WP07.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/governance ./internal/membership` and K-1 conformance vectors through `./internal/contracttest/run`.
- Reuse existing fixture/test owners. Program-ratchet coverage belongs in the owned digest or publish test files; programs_test.go belongs to WP05.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] Changed surfaces match WP01's schemas, catalogue, vectors and freeze entries.
- [ ] Reproduce-first cases retain their regression test and record the observed base failure in the commit message.
- [ ] Relevant package tests and contract checks pass; any deliberate downstream red vector is named and assigned to its owning WP.
- [ ] No unrelated refactor, new module, compatibility shim or unrecorded out-of-map edit.
- [ ] Security and authority controls in this WP's negative cases still hold.
- [ ] Hand-in records checks run, failures, limitations and the exact review subject.
- [ ] Counted review is Codex `gpt-6.2-astra` on the implementing host. If unavailable, park the WP and tell the lead; a cheaper-model review alone does not count.

## Risks

- Removing expiry from ProjectDigest would weaken the operator's approval binding; preserve the paired approval assertion.
- Effective digests can diverge from role digests under live exceptions; exercise both paths.
- Do not release timer-free acknowledgements without WP03 migration and WP06/WP07 timer refresh.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Verify T008's base failure changes role digests and sends a notice for an expiry-only change.
- Compare project-digest assertions before/after; only acknowledgement digests change formula.
- Trace effective exception handling and program removal in source/wiring without dropping instruction-relevant fields.
- Check regenerated pins came through WP01's contract ownership or a recorded minimal out-of-map correction.
- Apply the two-round cap. If Codex is unavailable, park and tell the lead; do not substitute a cheaper-model approval.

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
