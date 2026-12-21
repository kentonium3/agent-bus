---
work_package_id: WP04
title: Project standing gates nothing (IC-03, gates and roster)
dependencies: [WP01]
requirement_refs:
- FR-002
- FR-005
- NFR-002
- SC-002
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: 5640ecffe11948069435fd4c8991b9d83dd57ca3
created_at: '2026-12-21T02:15:37.538896+00:00'
subtasks: [T016, T017, T018, T019]
phase: Phase 2 — Server behaviour (parallel after WP01)
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent: [internal/messaging/stale_standing_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/messaging/gate.go, internal/messaging/work.go, internal/messaging/defer.go, internal/api/retry.go, internal/roster/eligibility.go, internal/roster/roster.go, internal/messaging/work_test.go, internal/roster/roster_test.go, internal/messaging/stale_standing_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – Project standing gates nothing (IC-03, gates and roster)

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

- [ ] A stale lead assigns to a stale worker without acknowledgement refusal (FR-002, NFR-002, SC-002).
- [ ] A stale worker sends, replies, begins, finishes and defers; replay does not reintroduce project standing checks (FR-002, FR-005).
- [ ] Roster includes stale candidates with informational notes; current-policy revoked grants still refuse (FR-002, NFR-002).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-4, IC-03 gates/roster, K-3/K-4/K-12 govern this WP. K-11 continuity is split to WP06/WP07.
- `requireStanding` begins at `internal/messaging/gate.go:10`; affected work callers are at `internal/messaging/work.go:69`, `internal/messaging/work.go:153`, `internal/messaging/work.go:294`; defer at `internal/messaging/defer.go:27`.
- Replay rechecks at `internal/api/retry.go:95`; assignee eligibility is at `internal/roster/eligibility.go:82` and the pinned assignment test at `internal/messaging/work_test.go:550`.
- Roster included/excluded handling is at `internal/roster/roster.go:58` and `internal/roster/roster.go:107`.
- Current-policy grant checks remain at `internal/api/pipeline.go:304` and `internal/api/pipeline.go:327`; read them, do not remove them.
- Project inbox already includes stale sessions (`internal/messaging/read.go:70`): retain that as a ratchet, not a claimed base failure.
- **Other owners:** WP05 owns messages.go, program_access.go, read.go and program delivery paths; WP06 owns pipeline.go and membership continuity; WP01 owns schemas/vector pins. This WP changes shared caller-gate behavior through gate.go, without editing WP05's message files.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP04 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP04 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T016 – Reproduce: stale caller and stale assignee refusals

**Purpose**

Reproduce the caller and assignee failures with one real lifecycle fixture (FR-002, NFR-002, SC-002).

**Steps**

1. Create `internal/messaging/stale_standing_test.go` using existing messaging fixtures; enroll a lead and worker with initially current acknowledgements.
2. Change project instructions and leave the lead and worker stale; keep grants and leases otherwise valid.
3. Write the assignment and caller-operation tests, run them on base commit `1e2e6f27` and see stale assignee fail with acknowledgement_not_current and stale caller fail with acknowledgement_required.
4. Record the base commands and both observed refusal reasons in the commit message, then keep these cases as regression tests.
5. Exercise stale worker send, reply, begin, finish and defer using valid work/delivery preconditions so failures isolate standing.
6. Add the existing-success project inbox ratchet and a revoked-current-grant negative to the same owning fixture.

**Files**

- `internal/messaging/stale_standing_test.go` (new), reusable fixture reads from existing messaging tests.

**Validation**

- [ ] Base reproduces each refusal for its stated reason.
- [ ] Both-stale assignment is exercised.
- [ ] Each caller operation reaches its real handler.
- [ ] Revoked grant still refuses independently of standing.

**Edge cases / notes**

- Do not fake a stale-only failure by expiring the lease or revoking admission.
- Warning assertions belong on successful reads per AD-6; do not add warnings to every write to satisfy an overbroad test.

### Subtask T017 – `requireStanding` stops checking project standing (incl. replay, defer)

**Purpose**

Remove project standing from shared writes and replay without weakening authority (AD-4, K-3).

**Steps**

1. Locate requireStanding in `internal/messaging/gate.go` and identify which state checks are specifically project acknowledgement checks.
2. Stop refusing on project standing while retaining any separate admission/session checks required by the existing contracts.
3. Trace work.go's assign/begin/finish calls and defer.go's entry path to ensure they inherit the advisory rule.
4. Locate replay standing rechecks in `internal/api/retry.go`; remove the project-acknowledgement condition for the same operations.
5. Read the unchanged current-policy grant checks in pipeline.go and exercise the revoked-grant row from T016.
6. Run the focused stale-standing rows and receipt replay tests, retaining idempotent operation outcomes and refusal concealment outside this concern.

**Files**

- `internal/messaging/gate.go`, `internal/messaging/work.go`, `internal/messaging/defer.go`, `internal/api/retry.go`.

**Validation**

- [ ] No caller write refuses for stale project standing.
- [ ] Replay does not restore the removed gate.
- [ ] Defer follows the same rule.
- [ ] Current-policy grant revocation still refuses.

**Edge cases / notes**

- Program participant gates stay in WP05; removing the project check is not permission to remove program acknowledgement.
- Do not edit pipeline.go, which WP06 owns.

### Subtask T018 – Assignee eligibility and roster: informational `notes`, no exclusion

**Purpose**

Make stale assignees eligible while keeping their status visible (FR-002, NFR-002; K-4).

**Steps**

1. Locate the stale acknowledgement exclusion in `internal/roster/eligibility.go` and separate it from all other exclusion reasons.
2. Remove acknowledgement_not_current from reasons that make a candidate ineligible for assignment.
3. Add it as an informational notes entry on included candidates using WP01's K-4 schema.
4. Update `internal/roster/roster.go` to serialize stale candidates as included entries with notes rather than excluded entries with only reasons.
5. Check `internal/messaging/work.go` uses the resulting eligibility without requiring allow_not_wake_ready as a stale-acknowledgement override.
6. Run roster and assignment rows with stale-only candidates and candidates that still have a genuine exclusion.

**Files**

- `internal/roster/eligibility.go`, `internal/roster/roster.go`, `internal/messaging/work.go`, `internal/roster/roster_test.go`.

**Validation**

- [ ] Stale-only candidate is included and assignable.
- [ ] Included notes match the closed schema.
- [ ] Other exclusion reasons remain effective.
- [ ] Wake-readiness override semantics are unchanged.

**Edge cases / notes**

- Notes inform the lead; they cannot become another assignment gate.
- Keep output deterministic using the existing roster ordering conventions.

### Subtask T019 – Flip the pinned stale-caller and stale-assignee tests

**Purpose**

Update pinned old-behaviour tests deliberately and verify the integrated package (FR-002, FR-005; K-3/K-4).

**Steps**

1. Locate old stale-assignee expectations in `internal/messaging/work_test.go` and stale excluded-candidate expectations in `internal/roster/roster_test.go`.
2. Change only the acknowledgement-driven outcomes to success/included notes; preserve unrelated refusal rows.
3. Run the new stale-standing regression through all six writes and relevant replay paths.
4. Execute K-3/K-4 conformance vectors from WP01 and distinguish pending server-read warning work from this WP's write success.
5. After WP05 consolidation, rerun messaging tests to catch accidental shared predicate effects without adding a dependency.
6. Record which old assertions changed, why, and the command/results for the grant negative and project inbox ratchet.

**Files**

- `internal/messaging/work_test.go`, `internal/roster/roster_test.go`, `internal/messaging/stale_standing_test.go`.

**Validation**

- [ ] Only obsolete standing expectations are flipped.
- [ ] All caller operations and replay pass.
- [ ] Roster information remains visible.
- [ ] Program and grant refusals outside scope remain unchanged.

**Edge cases / notes**

- Do not blanket-replace acknowledgement_required expectations across the repository.
- Any required test edit owned elsewhere follows the recorded out-of-map rule.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: one reproduce-first stale-standing integration test; existing work/roster tests; K-3/K-4 contract vectors.
- Quickstart rows proved here: stale lead assigns to stale worker; stale worker sends/replies/begins/finishes/defers; project inbox visibility ratchet. The paired read warning is served by WP06.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/messaging ./internal/roster ./internal/api` and the affected conformance vectors.
- After consolidation with WP05, rerun the messaging package because the disjoint files share program/caller checks.
- Own the revoked-grant negative here; do not duplicate the pipeline's general authorization suite.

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

- Removing stale checks too broadly could bypass grants or live-session requirements; retain the revoked-grant control.
- Roster's closed included-candidate schema requires WP01's optional notes change before implementation.
- Receipt replay and defer can retain hidden project-standing gates if only the main assignment path is changed.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Trace every requireStanding caller and receipt replay path; project acknowledgement must never refuse these writes.
- Check stale caller and stale assignee are independently tested, including both stale at once.
- Check acknowledgement_not_current moves from exclusion reasons to informational notes only.
- Require the revoked-current-policy-grant refusal and no unrecorded edits to WP05/WP06 files.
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
