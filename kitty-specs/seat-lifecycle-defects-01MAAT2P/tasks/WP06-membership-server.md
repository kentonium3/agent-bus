---
work_package_id: WP06
title: 'Membership server: continuity, timer refresh, stale list, warning (IC-03 continuity, IC-05 server, IC-10 server)'
dependencies: [WP01]
requirement_refs:
- FR-001
- FR-002
- FR-004
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: 102b5e83a6392e26c3e60d6b7dc465b861eba527
created_at: '2026-12-21T02:15:57.099808+00:00'
subtasks: [T025, T026, T027, T028, T029]
phase: Phase 2 — Server behaviour (parallel after WP01)
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: [internal/membership/continuity_stale_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/membership/join.go, internal/membership/sessions.go, internal/membership/standing.go, internal/api/pipeline.go, internal/membership/continuity_stale_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP06 – Membership server: continuity, timer refresh, stale list, warning (IC-03 continuity, IC-05 server, IC-10 server)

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

- [ ] An existing stale-project session resumes through continuity without acknowledgement wait, and its acknowledgement remains stale (FR-002, FR-004).
- [ ] Heartbeat and continuity responses carry current expiry after a timer-only publish with no acknowledgement (FR-001, NFR-001).
- [ ] Session status lists exact stale scope/inspect-command pairs; current sessions have an empty list (FR-004). *(Amended 2026-12-20, WP01 review round 1: for a current session `stale_acknowledgements` is OMITTED, not an empty list (schema `minItems: 1`, freeze D98).)*
- [ ] Successful session-authenticated reads by stale sessions carry fixed acknowledgement_stale text; current-session reads do not (FR-004, NFR-003).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-4/AD-6/AD-10, IC-03 continuity/IC-05 server/IC-10 server, K-6/K-11/K-13 govern this WP.
- Continuity wait is at `internal/membership/join.go:522`; server challenge at `internal/membership/join.go:531`; unconditional current write at `internal/membership/join.go:540`; policy-null continuity response at `internal/membership/join.go:586`.
- Session validation is at `internal/membership/sessions.go:218`; current-policy grant enforcement stays at `internal/api/pipeline.go:304` and `internal/api/pipeline.go:327`.
- Standing notice deduplication is at `internal/membership/standing.go:96`; fixed catalogue warning construction is at `internal/contract/envelope.go:42` (WP01 owned).
- R-11 B2 covers live sessions that do not rejoin as well as continuity sessions. Refresh expiry is operational data, not an acknowledgement side effect.
- Initial enrolment retains acknowledgement, approval, credential, workspace and role checks. A continuity resume must not write stale acknowledgements current.
- **Other owners:** WP03 owns membership/shapes.go and migration; WP02 owns membership/wiring.go and digests; WP04 owns shared write gates; WP05 owns program predicates; WP01 owns warning constants/schema/MCP mirrors; WP07 applies timers and resumes the client; WP08 renders reminders. Read but do not edit these owners' files.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP06 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP06 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T025 – Reproduce: continuity rejoin waits on stale acknowledgement

**Purpose**

Reproduce the stale continuity acknowledgement wait (FR-002, FR-004; K-11).

**Steps**

1. Create `internal/membership/continuity_stale_test.go` using existing membership fixtures with a successfully enrolled session.
2. Change instructions, keep the acknowledgement stale and lapse the lease in the controlled clock while retaining valid continuity credentials.
3. Write the continuity test, run it on base commit `1e2e6f27` and see it fail because join returns acknowledgement wait instead of resuming.
4. Record the base command and observed wait-state reason in the commit message, then keep this exact test as the regression test.
5. Assert the resumed session's stored acknowledgement still has stale standing and is not rewritten current.
6. Add initial-enrolment and invalid-credential controls so the fix cannot satisfy the test by bypassing admission.

**Files**

- `internal/membership/continuity_stale_test.go` (new).

**Validation**

- [ ] Base failure is an acknowledgement wait.
- [ ] Valid continuity resumes after the fix.
- [ ] Stored stale acknowledgement stays stale.
- [ ] Initial enrolment and invalid credentials retain their checks.

**Edge cases / notes**

- Do not turn a retired-seat recovery case into continuity; resuming retired seats is outside C-001.
- Use existing lease/clock fixtures rather than real sleeps.

### Subtask T026 – Continuity rejoin resumes; no unconditional "current" write

**Purpose**

Resume stale continuity without manufacturing acknowledgement (AD-4, K-11).

**Steps**

1. Locate continuity handling around the cited join.go wait and fast-path write sites.
2. Separate initial enrolment's mandatory acknowledgement from an existing session's stale-only continuity case.
3. Resume the continuity session when only acknowledgement differs; retain role, approval, workspace and credential validation.
4. Remove or condition the unconditional current write so only an actual acknowledgement can establish current standing.
5. Keep server session/challenge binding intact and expose the ordinary successful response for the client to consume.
6. Run T025 and unchanged enrolment/continuity tests; inspect the persisted record after resume.

**Files**

- `internal/membership/join.go`, `internal/membership/standing.go`, `internal/membership/continuity_stale_test.go`.

**Validation**

- [ ] Stale-only continuity avoids the wait state.
- [ ] No current write occurs on stale resume.
- [ ] All non-standing checks remain enforced.
- [ ] Session binding and challenge remain valid.

**Edge cases / notes**

- WP07 removes the matching client acknowledgement wait; do not edit supervisor.go here.
- Do not change actual governance acknowledgement semantics.

### Subtask T027 – Heartbeat and continuity responses carry current `expiry`

**Purpose**

Serve current operational timers on both refresh paths (FR-001; AD-10, K-13, B2 server half).

**Steps**

1. Locate session.refresh/heartbeat response construction in `internal/membership/sessions.go` and continuity response construction in join.go.
2. Write heartbeat and rejoin timer-only-publish regression rows; run them on base commit `1e2e6f27` and observe missing/new-expiry failure or the old policy-null path.
3. Record each observed base failure and reason in the commit message, then keep the tests as regressions.
4. Read current project expiry through the existing authenticated policy source and include it in both responses using WP01's K-13 shape.
5. Do not require acknowledgement, mark it stale for timers or change the approval digest; keep existing lease-refresh authorization.
6. Test a live session that never rejoins and a lapsed session that rejoins after the same timer-only change; hand response fixtures to WP07.

**Files**

- `internal/membership/sessions.go`, `internal/membership/join.go`, `internal/membership/continuity_stale_test.go`.

**Validation**

- [ ] Heartbeat returns new expiry without acknowledgement.
- [ ] Continuity returns new expiry without acknowledgement.
- [ ] Timer-only change leaves acknowledgement current.
- [ ] Credentials and lease refresh rules remain enforced.

**Edge cases / notes**

- Use a real changed expiry value, not simply a presence check.
- B2 is incomplete if only continuity or only heartbeat is covered.

### Subtask T028 – `session status` lists `stale_acknowledgements`

**Purpose**

Expose exact stale scope actions in session status (FR-004; AD-6, K-6).

**Steps**

1. Locate session status result assembly in `internal/membership/sessions.go` and the standing lookup in standing.go.
2. Collect all stale scopes for the authenticated caller using existing project/program standing sources.
3. Emit `stale_acknowledgements: [{scope, next_step}]` exactly as WP01's response schema declares.
4. Use the exact existing inspect command for project and each program scope; preserve stable ordering consistent with existing scope output.
5. Add rows for project-only, program-only, both stale and fully current status in the owned continuity/status fixture.
6. Check the result against the MCP/schema contract owned by WP01 and provide the response fixture expected by WP08's poller.

**Files**

- `internal/membership/sessions.go`, `internal/membership/standing.go`, `internal/membership/continuity_stale_test.go`.

**Validation**

- [ ] Every stale scope appears once.
- [ ] Each next_step is the exact scope inspect command.
- [ ] Current session has an empty stale list. *(Amended 2026-12-20, WP01 review round 1: for a current session `stale_acknowledgements` is OMITTED, not an empty list (schema `minItems: 1`, freeze D98).)*
- [ ] Status exposes no credential or challenge secret.

**Edge cases / notes**

- Scope details belong in status data, not variable warning messages.
- Do not edit tools.go or its golden; WP01 owns that mirror.

### Subtask T029 – `acknowledgement_stale` warning on authenticated reads

**Purpose**

Warn on successful session-authenticated reads while preserving normal processing (FR-004; AD-6).

**Steps**

1. Locate successful read response decoration in `internal/api/pipeline.go` and distinguish authenticated reads from writes and refusals.
2. Use the membership standing result to detect any stale project/program scope for the caller.
3. Append catalogued acknowledgement_stale with the exact fixed message from WP01; keep the warning shape code/message only.
4. Leave successful data and exit semantics unchanged, and preserve once-per-digest instruction_changed notice delivery.
5. Add focused successful-stale-read and current-read controls through the existing API fixture; use the new owned membership fixture when it can drive the same product path.
6. If an existing API test file must change, make only that assertion/test edit and record the path and rationale under the out-of-map rule.

**Files**

- `internal/api/pipeline.go`, `internal/membership/standing.go`, `internal/membership/continuity_stale_test.go`; any necessary existing API test edit is recorded out of map.

**Validation**

- [ ] Stale successful read warns with fixed text.
- [ ] Current-session read has no warning.
- [ ] Refusals remain refusals with their original authority checks.
- [ ] Repeated reads do not resend instruction_changed notices.

**Edge cases / notes**

- Do not broaden AD-6 into warning emission on every write.
- WP08 owns CLI warning validation and wake reminder lines; this WP serves the contract only.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: one real membership continuity/status fixture; response and pipeline-warning checks; fake-client handoff to WP07; K-6/K-11/K-13 vectors.
- Quickstart rows proved here: stale continuity resumes; acknowledgement remains stale; heartbeat/rejoin return timer-only changes; session status per-scope detail; current-session no-warning positive control.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/membership ./internal/api` and K-6/K-11/K-13 contract vectors.
- Timer-refresh rows must be written and seen failing on base commit 1e2e6f27 because heartbeat lacks refreshed expiry and continuity returns policy null/old cadence inputs; record the observed failure and retain the regression.
- End-to-end cadence and worker-restart evidence is owned by WP07; coordinate after consolidation without changing this WP's WP01-only dependency.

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

- The old continuity fast path can silently bless stale instructions if its current write survives.
- Serving expiry only on rejoin leaves continuously live clients on old timers; both responses are required.

- **Amended 2026-12-20 (WP01 review, orchestrator call reported to the lead):** WP01 left `expiry` OPTIONAL in the `session.refresh` and `session.join` response schemas (HTTP and CLI), because the Go client validates replies against them and today's server sends no `expiry`. The vectors pin it present. In T027, once the server sends it, make `expiry` required on refresh success (both schemas), and on a join returning a resumed session (`if: {session: object}` then `required: [expiry]`), in `docs/design/slice-1-contracts/schemas/{http,cli}/session.{refresh,join}.response.schema.json`. This is an out-of-map edit of WP01-owned files; record it. Slice-5 `retention.json` masks `/data/expiry` (presence required), so those vectors turn green with this change.
- Warning decoration must not replace refusals, change successful data or loosen current-policy grants.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- **Finding B2 (server half, research.md R-11):** a timer-only publish reaches a live session through the heartbeat response and a rejoining session through the continuity response, with no acknowledgement.
- Require stale continuity resume and the stored-still-stale assertion; initial enrolment still waits for acknowledgement.
- Check status lists all stale scopes with exact inspect commands; fixed warning text carries no invented variable fields.
- Check a current-session read has no warning and existing grant/credential/session checks still enforce authority.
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
