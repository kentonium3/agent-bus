---
work_package_id: WP05
title: Program eligibility split (IC-04)
dependencies: [WP01]
requirement_refs:
- FR-003
- FR-005
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: 52c9e26cf3bb54969cfc0e3417c211bc6c5b3678
created_at: '2026-12-21T02:15:47.250259+00:00'
subtasks: [T020, T021, T022, T023, T024]
phase: Phase 2 — Server behaviour (parallel after WP01)
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent: [internal/messaging/program_stale_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/messaging/program_access.go, internal/messaging/messages.go, internal/messaging/deliveries.go, internal/messaging/ack.go, internal/messaging/read.go, internal/governance/programs.go, internal/api/wire.go, internal/messaging/program_stale_test.go, internal/governance/programs_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – Program eligibility split (IC-04)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP05 --note "..."` (stored in the status event log).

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

- [ ] Messages sent after program staleness by direct, qualified-role and broadcast addressing are delivered/listed/read/acknowledged (FR-003, NFR-002, SC-002).
- [ ] Program send, reply and history callers still need current program acknowledgement; refusals name the stale session, role and scope (FR-005).
- [ ] A current caller can reply to a stale original author; inaccessible targets remain concealed (FR-003, FR-005).
- [ ] Program-change notices reach seats whose project acknowledgement is stale (FR-003, FR-004).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-4/AD-5, IC-04 and K-5/K-12 govern this WP. R-12 kept program scope and the participant gate.
- Existing combined eligibility starts at `internal/messaging/program_access.go:36` and `internal/messaging/program_access.go:82`; project standing is checked at `internal/messaging/program_access.go:54`.
- Recipient resolution is at `internal/messaging/messages.go:398` and `internal/messaging/messages.go:446`; delivery visibility at `internal/messaging/deliveries.go:135`; acknowledgement at `internal/messaging/ack.go:38` and `internal/messaging/ack.go:55`.
- Reply concealment is at `internal/messaging/messages.go:547`; original-author access at `internal/messaging/messages.go:559`; project inbox ratchet at `internal/messaging/read.go:70`.
- Program notice filtering is at `internal/governance/programs.go:91` and `internal/api/wire.go:174`; keep the program directive digest at `internal/governance/programs.go:24` unchanged.
- **Other owners:** WP04 owns gate.go, work/defer and roster, and runs in parallel on disjoint files; WP06 owns project standing/warnings and pipeline.go; WP02 owns digest tests/formula; WP01 owns program contract schemas/vectors/freeze. Do not edit those files except a recorded minimal out-of-map necessity.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP05 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP05 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T020 – Reproduce: program messages to a stale recipient and program-change notices

**Purpose**

Prove program recipient loss and notice suppression before the split (FR-003, FR-004).

**Steps**

1. Create `internal/messaging/program_stale_test.go` with admitted current senders and recipients, then make only the recipient's program acknowledgement stale.
2. Send new messages after staleness by direct, qualified-role and broadcast addressing; assert delivery, listing, read and acknowledgement all work.
3. Write these tests, run them on base commit `1e2e6f27` and see failure as recipient_unknown or an omitted recipient/delivery.
4. Add the program directive-change case in `internal/governance/programs_test.go` with both project and program acknowledgements stale; observe the base notice suppression.
5. Record each base command, observed refusal/omission and stated reason in the commit message, then keep the same rows as regression tests.
6. Add controls for a current participant and a non-admitted seat so later success cannot result from bypassing program admission.

**Files**

- `internal/messaging/program_stale_test.go` (new), `internal/governance/programs_test.go`.

**Validation**

- [ ] Messages are created after recipient staleness.
- [ ] All three address forms reproduce the defect.
- [ ] Program notice suppression is reproduced.
- [ ] Admission-negative fixture remains refused/hidden.

**Edge cases / notes**

- Messages queued before staleness cannot prove recipient resolution was fixed.
- Project inbox visibility is already true; retain it as a ratchet rather than a fabricated red case.

### Subtask T021 – Split admitted-recipient and participant predicates

**Purpose**

Separate recipient admission from active program participation (AD-5, K-5).

**Steps**

1. Locate the combined program eligibility predicate in `internal/messaging/program_access.go` and enumerate its callers before changing it.
2. Define the admitted-recipient path using live lease and program admission for the project/role, with no acknowledgement requirement.
3. Define the participant path as admitted recipient plus a matching current program acknowledgement.
4. Remove project standing from both paths while preserving program admission and live-session checks.
5. Classify each caller as recipient, delivery reader/acknowledger or active caller; wire it through the appropriate path in the owning files.
6. Run focused admission, stale-recipient and stale-participant rows to ensure the split is observable rather than two aliases for the same check.

**Files**

- `internal/messaging/program_access.go`, owning callers in `internal/messaging/messages.go`, `internal/messaging/deliveries.go`, `internal/messaging/ack.go`, `internal/messaging/read.go`.

**Validation**

- [ ] Admitted recipient ignores both standing scopes.
- [ ] Participant adds only program acknowledgement standing.
- [ ] No project-standing requirement remains.
- [ ] Expired/non-admitted recipients remain excluded.

**Edge cases / notes**

- Locate existing helper names; choose names consistent with the package instead of assuming a planned API already exists.
- The lead can later remove a participant gate by a predicate change; do not implement that unrequested change now.

### Subtask T022 – Send, delivery, read and acknowledge use admitted recipient

**Purpose**

Carry admitted recipients through send resolution and the full delivery lifecycle (FR-003, NFR-002).

**Steps**

1. Update direct recipient resolution in `internal/messaging/messages.go` to use the admitted-recipient path.
2. Apply the same path to qualified-role and broadcast expansion, retaining existing deterministic recipient ordering and deduplication.
3. Update program delivery listing/visibility in `internal/messaging/deliveries.go` and read.go so stale recipients see addressed messages.
4. Update `internal/messaging/ack.go` to permit delivery acknowledgement by the admitted stale recipient.
5. Keep send's caller on the participant path; a stale sender must not become eligible merely because recipients are admitted.
6. Run T020's full lifecycle for each address form and verify delivery acknowledgement settles the intended addressed delivery only.

**Files**

- `internal/messaging/messages.go`, `internal/messaging/deliveries.go`, `internal/messaging/read.go`, `internal/messaging/ack.go`, `internal/messaging/program_stale_test.go`.

**Validation**

- [ ] All three recipient forms resolve after staleness.
- [ ] Delivery is listed and readable.
- [ ] Recipient can acknowledge its delivery.
- [ ] Stale program sender still refuses.

**Edge cases / notes**

- A stale seat does not gain visibility into unrelated conversations.
- Preserve existing recipient identity and receipt semantics; change only standing eligibility.

### Subtask T023 – Participant refusal names the stale party; reply concealment exception

**Purpose**

Retain honest participant refusals and precise reply concealment (FR-005; AD-5).

**Steps**

1. Locate program send/reply/history participant checks in `internal/messaging/program_access.go`, messages.go and read.go.
2. Return acknowledgement_required with the stale session, role and program scope named in both the message and `data.stale`. *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)*
3. Keep inaccessible reply parent failures concealed as reply_target_invalid under the existing rules.
4. Return the caller's own acknowledgement refusal unconcealed when replying to an accessible parent, preserving the stale party details. *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)*
5. Check the original author through admitted-recipient eligibility, allowing a current participant to reply after that author's program acknowledgement becomes stale.
6. Add paired stale-caller/current-author, current-caller/stale-author and inaccessible-parent rows to the owning regression fixture.

**Files**

- `internal/messaging/program_access.go`, `internal/messaging/messages.go`, `internal/messaging/read.go`, `internal/messaging/program_stale_test.go`.

**Validation**

- [ ] Refusal identifies the actual stale party. *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)*
- [ ] Accessible-parent stale caller sees acknowledgement_required.
- [ ] Current caller can reply to stale admitted author.
- [ ] Inaccessible parent remains concealed.

**Edge cases / notes**

- Do not wrap every refusal as reply_target_invalid; the own-caller exception is deliberate.
- Keep program history gated for the caller; receiving addressed messages does not imply history access.

### Subtask T024 – Program-change notices without project standing

**Purpose**

Deliver program-change notices regardless of project standing (FR-003, FR-004; AD-4/AD-5).

**Steps**

1. Locate the notice recipient filter in `internal/governance/programs.go` and the eligibility callback in `internal/api/wire.go`.
2. Remove project-standing requirements from the notice path and use the admitted-recipient semantics.
3. Keep program admission, live lease and existing once-per-directive-digest notice deduplication.
4. Run the both-scopes-stale notice case added in T020 and confirm the notice reaches the intended recipient.
5. Republish the same directive and confirm no duplicate notice; change the directive again and confirm one new notice.
6. Run messaging/governance/API tests and provide integration evidence for WP10's stale-read/reminder acceptance.

**Files**

- `internal/governance/programs.go`, `internal/api/wire.go`, `internal/governance/programs_test.go`.

**Validation**

- [ ] Stale project standing does not suppress notices.
- [ ] Program stale standing does not suppress receiving a notice.
- [ ] Admission and lease still select recipients.
- [ ] Repeated unchanged directive does not duplicate notices.

**Edge cases / notes**

- Do not change the directive digest formula; WP02 owns its timer-free ratchet.
- The ongoing warning/status reminder is WP06/WP08's responsibility, separate from one-time notices.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: one reproduce-first program lifecycle fixture; governance notice rows; K-5 black-box vectors.
- Quickstart rows proved here: post-staleness direct/qualified-role/broadcast delivery; current reply to stale author; program notice while both scopes stale; participant refusal with own-caller exception; project inbox ratchet.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/messaging ./internal/governance ./internal/api` and K-5 conformance vectors.
- After WP04 consolidation, rerun the messaging package to verify shared caller-gate effects despite disjoint ownership.
- Security rows prove non-admission and expired leases still exclude; inaccessible parents remain concealed.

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

- Using participant eligibility for recipients would retain hidden delivery loss despite fixing read filters.
- Returning every reply failure unconcealed could reveal inaccessible parents; preserve the own-caller refusal exception only.
- Program-change notices can remain suppressed if either governance or wiring retains project standing.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Trace every recipient-resolution path, including qualified role and broadcast, to admitted-recipient eligibility.
- Check participant eligibility is used for callers of send/reply/history only and carries precise data.stale details.
- Require the current-caller/stale-author reply row and inaccessible-parent negative.
- Check both program notice filters and verify the original directive digest formula remains unchanged.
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
