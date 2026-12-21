---
work_package_id: WP03
title: Store format 4 migration (IC-02)
dependencies: [WP01]
requirement_refs:
- FR-001
- NFR-002
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: 10abe3c242059d2219f161c121170744bf06b725
created_at: '2026-12-21T02:15:27.894854+00:00'
subtasks: [T012, T013, T014, T015]
phase: Phase 2 — Server behaviour (parallel after WP01)
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent: [internal/storage/migrate/step4.go, internal/storage/migrate/step4_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/storage/format.go, internal/storage/migrate/**, internal/membership/shapes.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – Store format 4 migration (IC-02)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP03 --note "..."` (stored in the status event log).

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

- [ ] The explicit adjacent format 3 → 4 step preserves old valid project digests, marks state stale and handles notified_digest within the shape (FR-001, NFR-002).
- [ ] Program acknowledgements and unrelated delivery records remain unchanged; rerunning changes nothing (NFR-002).
- [ ] Migrate → strict reopen → roster → snapshot/restore → acknowledge passes; corrupt input refuses with record_corrupt (FR-001, NFR-003).
- [ ] The cutover rehearsal preserves outstanding deliveries and records the one-time stale state for rollout (NFR-002, SC-002).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-3 as revised after R-11 B1 and accepted by R-12 governs IC-02/K-2. The older marker-digest draft in R-2 is superseded.
- Current format is at `internal/storage/format.go:11`; adjacent-step validation is at `internal/storage/migrate/step.go:43`.
- Runtime acknowledgement shapes are at `internal/membership/shapes.go:117`; documented shape is at `docs/design/slice-1-contracts/schemas/store/membership-acknowledgements.schema.json:63`.
- Strict validation after migration is at `internal/storage/migration.go:224` and `internal/storage/store.go:144`; current standing compares served and stored digests at `internal/membership/wiring.go:41`.
- Offline migration cannot reconstruct old effective digests requiring live inputs (`internal/governance/exceptions.go:32`, `internal/membership/wiring.go:12`). No translation or dual reader.
- Inspect notified_digest's optional SHA-256 member: omit it only if the target shape allows absence; never write an empty string unless that exact value is allowed.
- **Other owners:** WP01 owns documented schemas and contract vectors; WP02 owns digest computation; WP06 owns standing.go and server continuity; WP07 owns client timer refresh. This WP owns runtime stored shapes and all migration files, including the two declared new step files.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP03 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP03 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T012 – Format 4 constant and acknowledgement shapes

**Purpose**

Declare format 4 and align runtime acknowledgement registration with K-2 (FR-001, NFR-002).

**Steps**

1. Read `internal/storage/format.go` and locate the current-format constant and the migration family registrations under `internal/storage/migrate`.
2. Set the supported current format to 4 only alongside the adjacent step and complete target registration in this WP.
3. Inspect `internal/membership/shapes.go` acknowledgement fields: keep digest SHA-256 validation and current/stale state values.
4. Compare runtime shape with WP01's documented store schema and the frozen migration-target shapes; preserve the valid optional notified_digest representation.
5. Extend the existing migration target/family registration in the owned migrate tree so format 4 strict opening uses the intended shape.
6. Add target-shape assertions in the new step4_test.go and existing owned family tests where appropriate.

**Files**

- `internal/storage/format.go`, `internal/membership/shapes.go`, `internal/storage/migrate/**`.

**Validation**

- [ ] Current format is 4 with a complete adjacent chain.
- [ ] No new digest value form is accepted.
- [ ] All three shape layers agree.
- [ ] Historical format-3 inputs remain readable by the migration step.

**Edge cases / notes**

- A persisted meaning change needs a migration even if a field's JSON type is unchanged.
- Do not widen digest patterns just to accept the discarded marker proposal.

### Subtask T013 – The 3 → 4 migration step

**Purpose**

Implement the offline idempotent project-only transform (AD-3, K-2).

**Steps**

1. Create `internal/storage/migrate/step4.go`; follow the existing step3.go registration pattern and use Register with an adjacent 3 → 4 Step.
2. Locate the membership acknowledgement family in the migration bucket and decode each record using its source shape.
3. For project scope, preserve the old digest and acknowledged time, set state stale and omit notified_digest only where the target permits absence; otherwise retain it.
4. Leave program-scope acknowledgement bytes and every unrelated family unchanged.
5. Validate each changed record against the target shape before writing through the existing migration transaction; reject undecodable records with record_corrupt.
6. Preserve ordinary record metadata under the established migration conventions and make an already transformed record unchanged on rerun.

**Files**

- `internal/storage/migrate/step4.go` (new), existing migration registration/target files under `internal/storage/migrate/**`.

**Validation**

- [ ] Only project acknowledgements change.
- [ ] All stored digest values remain valid.
- [ ] Target decoding succeeds before commit.
- [ ] Corruption aborts rather than partially repairing records.

**Edge cases / notes**

- No live exception evaluation, authenticated policy lookup or digest translation is available offline.
- Use existing migration error/result construction; locate the helper rather than inventing an alternate protocol.

### Subtask T014 – Migration vectors: migrate, reopen, roster, restore, acknowledge; negative

**Purpose**

Prove strict reopen and the full acknowledgement lifecycle after upgrade (FR-001, NFR-002; B1).

**Steps**

1. Create `internal/storage/migrate/step4_test.go` with valid format-3 project/program acknowledgement fixtures using the existing migration test style.
2. Run the new step, inspect valid retained digests and stale project state, then close and strictly reopen the upgraded store through the production path.
3. Read roster state from the upgraded store and verify acknowledgements are stale without record_corrupt.
4. Snapshot and restore that store using the existing migration snapshot helpers; strictly reopen the restored result.
5. Acknowledge the new served project digest through the existing lifecycle fixture and assert current standing; rerun the step on a transformed fixture and assert no change.
6. Add a corrupt source-record row requiring record_corrupt and no partial upgraded store; execute WP01's matching K-2 vector sequence.

**Files**

- `internal/storage/migrate/step4_test.go` (new), existing test fixtures and tests under `internal/storage/migrate/**`.

**Validation**

- [ ] Upgrade reopens strictly before any acknowledgement.
- [ ] Snapshot/restore reopens strictly too.
- [ ] Program acknowledgement bytes remain unchanged.
- [ ] Corrupt input refuses and rerun is idempotent.

**Edge cases / notes**

- One owning lifecycle test can hold table rows for these stages; every row names its risk.
- Do not claim nonblocking roster behavior before WP04 is integrated; distinguish storage validity from assignment acceptance.

### Subtask T015 – Cutover rehearsal with outstanding deliveries

**Purpose**

Rehearse the format cutover with real pending delivery state (FR-001, NFR-002, SC-002).

**Steps**

1. Prepare a temporary format-3 store containing current project/program acknowledgements and outstanding deliveries using owned migration fixtures.
2. Record relevant delivery IDs, recipient references, consumption state and acknowledgement values before cutover.
3. Run the 3 → 4 migration through the normal orchestration and strictly reopen the result.
4. Compare outstanding-delivery state before/after and use the existing lifecycle harness to read the preserved deliveries.
5. Record that every project acknowledgement is stale once with its valid old digest, programs are unchanged, and later re-acknowledgement restores current standing.
5a. **Restore to the pre-cutover state (charter P15; added 2026-12-20, analyze C2).** Run the migration with a snapshot destination and require a format-3 snapshot in the result. Copy that snapshot back over the store, strictly reopen it as format 3 and assert that the acknowledgement records (digest, state, `notified_digest`) and the outstanding deliveries from step 2 are unchanged. Follow `TestFormat2SnapshotRestoresToFormat1` (`internal/storage/migrate/step2_test.go:103`). Name the test after the risk it guards: a bad cutover can be undone before the first format-4 write.
6. Provide WP10 with rehearsal evidence and the expected one-time instructions-changed wave; do not edit WP10's documentation files.

**Files**

- `internal/storage/migrate/step4_test.go`, reusable cutover fixtures/tests under `internal/storage/migrate/**`.

**Validation**

- [ ] Delivery identity and consumption state survive cutover.
- [ ] No project digest is rewritten into a marker.
- [ ] Reopened store remains usable before acknowledgement.
- [ ] Rollout evidence names the one-time stale state.
- [ ] The format-3 snapshot restores and strictly reopens as format 3 with acknowledgements and outstanding deliveries unchanged (P15).

**Edge cases / notes**

- Never rehearse against the live store root; use a temporary copy.
- The PR rollout note is owned by WP10; this subtask supplies evidence, not a new release-note file.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: adjacent-step and strict-store migration tests; product lifecycle fixture; K-2 contract vectors; isolated cutover rehearsal.
- Quickstart rows proved here: format 3 migrated to 4, strict reopen, roster, snapshot/restore, acknowledge; program unchanged, rerun unchanged and corrupt record negative.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/storage/... ./internal/membership/...` and K-2 vectors through `./internal/contracttest/run`.
- Read roster output in the migration lifecycle fixture without taking ownership of roster implementation tests; AD-4's nonblocking behavior is independently owned by WP04.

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

- B1: a literal digest marker or empty-string notified digest can make a migrated store corrupt on strict reopen.
- Snapshot/restore may exercise a different frozen target registration than initial migration; test both.
- Migration must not rewrite unrelated records or discard outstanding deliveries during cutover.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- **Finding B1 (research.md R-11):** no new digest value form enters stored shapes. Runtime `internal/membership/shapes.go`, migration-target and documented shapes agree, and an upgraded store reopens strictly.
- Inspect the actual transformed project record bytes: digest remains valid and unchanged; state is stale; notified_digest is omitted/retained only as allowed.
- Require migrate → reopen → roster → restore → acknowledge evidence, program-record preservation, idempotence and the record_corrupt negative.
- Check no live-policy lookup, runtime dual reader or silent repair was introduced; inspect outstanding-delivery cutover evidence.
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
