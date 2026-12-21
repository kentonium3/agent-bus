---
work_package_id: WP07
title: 'Wake supervisor: one prompt per process, timers, continuity (IC-08, IC-10 client, IC-03 client)'
dependencies: [WP01]
requirement_refs:
- FR-001
- FR-008
- FR-008a
- NFR-001
- SC-005
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: ae93728734b1d3e1910de067cc022691fe27e92c
created_at: '2026-12-21T04:00:43.182835+00:00'
subtasks: [T030, T031, T032, T033, T034]
phase: Phase 3 — Wake client and local surfaces
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [internal/wake/supervisor.go, internal/wake/confirm.go, internal/wake/timers.go, internal/cli/policycache.go, internal/wake/confirm_test.go, internal/wake/supervisor_test.go, internal/cli/policycache_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP07 – Wake supervisor: one prompt per process, timers, continuity (IC-08, IC-10 client, IC-03 client)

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

- [ ] Ten attended lapse/rejoin cycles and three launch deadlines with two rejoins leave exactly one unanswered prompt per process (FR-008, NFR-001, SC-005).
- [ ] Answering that prompt produces server-accepted readiness with the current launch challenge; wrong/late answers retain D93 behavior (FR-008a).
- [ ] Stale continuity resumes without an acknowledgement wait and leaves acknowledgement semantics to the server (FR-002, FR-004).
- [ ] Changed expiry refreshes the cache and heartbeat/observation/readiness workers without doubled heartbeat or dropped readiness report (FR-001, NFR-001).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-9/AD-10 plus AD-4 continuity govern IC-08/IC-10 client/IC-03 client; K-9/K-11/K-13 are the contracts.
- Repeated live creation is at `internal/wake/supervisor.go:130`, `internal/wake/supervisor.go:153`, `internal/wake/supervisor.go:660`; launch expiry re-prompt at `internal/wake/supervisor.go:666` and `internal/wake/supervisor.go:677`.
- Client stale wait is at `internal/wake/supervisor.go:221`; confirmation challenge at `internal/wake/confirm.go:44`, deadline handling at `internal/wake/confirm.go:84`.
- Timer cache reads are at `internal/wake/timers.go:75`, cache write/source at `internal/cli/policycache.go:81`; heartbeat lapse at `internal/wake/timers.go:117`; readiness reporter at `internal/wake/timers.go:171`.
- Fresh server challenges originate at `internal/membership/join.go:531`, `internal/membership/seat_join.go:233`; server-enforced readiness challenge check is at `internal/membership/seat_evidence.go:239`.
- Existing wrong/late-answer ratchets are at `internal/wake/confirm_test.go:31` and `internal/wake/confirm_test.go:59`. Keep D93's mismatched-answer discard and confirmed-state stability.
- AD-9 transitions: none + first check → one outstanding(handle); matching answer → confirmed; mismatched answer → outstanding; deadline → unchanged; rejoin → unchanged; confirmed stays confirmed for process life.
- A lost first prompt is a lean limitation: restart the seat; wake status shows fresh=false. Do not add resending machinery.
- **Other owners:** WP06 owns server join/refresh/standing; WP08 owns attach/mcp/poller and has one recorded supervisor_test.go assertion edit after this WP; WP01 owns contracts/tools/golden; WP03 owns stored shapes. Implement against WP01 contracts and fake bus; server end-to-end follows WP06 consolidation without adding a dependency.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP07 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP07 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T030 – Reproduce: prompts accumulate (attended rejoins; launch-bound deadlines)

**Purpose**

Reproduce both prompt accumulation paths before changing confirmation ownership (FR-008, NFR-001).

**Steps**

1. Extend `internal/wake/supervisor_test.go` with an attended fake-bus fixture that drives ten session_expired → continuity rejoin cycles without an answer.
2. Extend the launch-bound fixture to pass three launch deadlines and two rejoins, again with no answer.
3. Write these tests, run them on base commit `1e2e6f27` and see them fail because attended live restarts and launch deadlines each produce more than one prompt.
4. Record both observed base counts, commands and failure reasons in the commit message, then keep the same fixtures as regression tests.
5. Count outstanding prompts and emitted confirmation notifications separately so replacing a handle cannot hide accumulation.
6. After the cycles, answer the original outstanding handle and require readiness for the current binding, retaining wrong/late-answer controls.

**Files**

- `internal/wake/supervisor_test.go`, `internal/wake/confirm_test.go`.

**Validation**

- [ ] Both base mechanisms reproduce >1 prompt.
- [ ] Ten attended cycles run deterministically.
- [ ] Three launch deadlines and two rejoins run deterministically.
- [ ] The one retained answer can restore readiness after the fix.

**Edge cases / notes**

- Use fake clocks and controlled events; no long wall-clock sleep.
- A fixture without session.launch cannot reproduce the launch-bound deadline branch.

### Subtask T031 – Confirmation state at supervisor scope; AD-9 transition table

**Purpose**

Keep local confirmation for the supervisor process and implement AD-9 exactly (FR-008, SC-005).

**Steps**

1. Locate the fresh channelConfirmation construction in `internal/wake/supervisor.go` and lift the local state to supervisor scope.
2. On none plus first check, create one handle and prompt; retain outstanding(handle) until a matching answer.
3. On mismatched answer, discard it and retain outstanding; on launch deadline expiry, retain the handle with no new prompt.
4. On continuity rejoin, retain both outstanding and confirmed local states; confirmed stays confirmed for the process lifetime.
5. Update `internal/wake/confirm.go` only as needed to separate answer matching from per-binding reporting.
6. Extend confirm_test.go's transition rows and run T030's counted prompt fixtures against the new state ownership.

**Files**

- `internal/wake/supervisor.go`, `internal/wake/confirm.go`, `internal/wake/confirm_test.go`, `internal/wake/supervisor_test.go`.

**Validation**

- [ ] First process check emits one prompt.
- [ ] Deadline/rejoin emit none.
- [ ] Wrong answer preserves the outstanding handle.
- [ ] Confirmed state is not revoked by late answers.

**Edge cases / notes**

- The original spec edge-case text allowing a later prompt is superseded by AD-9's process-lifetime confirmed state.
- Do not persist confirmation across process restart; restarting is the documented lost-prompt recovery.

### Subtask T032 – Re-read the server launch challenge after each binding; restart the reporter

**Purpose**

Refresh server binding evidence independently of local confirmation (FR-008a; AD-9).

**Steps**

1. Locate the successful join and continuity binding paths in supervisor.go and the readiness reporter in timers.go.
2. After every successful binding, reread the session's current server launch challenge through the existing server read path.
3. Keep the local confirmation handle unchanged; a refreshed server challenge must never trigger an operator prompt.
4. When local state is confirmed, restart readiness reporting with the current session, credentials and newly read challenge.
5. Cancel the previous binding's reporter before its replacement can send stale evidence; preserve pending valid readiness work for the current binding.
6. Exercise attended and launch-bound rejoin then answer, and verify the server-enforced readiness check accepts the current challenge.

**Files**

- `internal/wake/supervisor.go`, `internal/wake/timers.go`, `internal/wake/supervisor_test.go`.

**Validation**

- [ ] Every binding rereads server challenge.
- [ ] Challenge refresh does not prompt.
- [ ] Old reporter cannot publish stale binding evidence.
- [ ] Current binding readiness is accepted by the server.

**Edge cases / notes**

- Local confirmation proves the channel; the server launch challenge proves the current binding. Do not reuse one as the other.
- Read membership code for its contract only; WP06 owns any needed server adjustment.

### Subtask T033 – Client continuity path: no acknowledgement wait on stale

**Purpose**

Remove the client's stale-continuity acknowledgement wait (FR-002, FR-004; AD-4, K-11).

**Steps**

1. Locate the rejoin result handling and acknowledgement wait around the cited supervisor.go continuity path.
2. Recognize successful continuity resume under WP01's response contract even when the server reports stale acknowledgement.
3. Continue live heartbeat/observation/readiness workers without presenting new instructions as a blocking join boundary.
4. Retain initial enrolment acknowledgement and any actual approval/workspace/credential refusal handling.
5. Add a fake-bus continuity response with stale standing and assert no governance acknowledgement wait/request is introduced.
6. Run the integrated stale-continuity case after WP06 consolidates, checking server acknowledgement remains stale until explicitly acknowledged.

**Files**

- `internal/wake/supervisor.go`, `internal/wake/supervisor_test.go`.

**Validation**

- [ ] Stale continuity resumes live workers.
- [ ] No implicit acknowledgement is sent.
- [ ] Initial enrolment still has its boundary.
- [ ] Server stale state is preserved end to end.

**Edge cases / notes**

- Do not infer current standing merely because the connection is live.
- Session-expired recovery remains distinct from terminal not_member handling owned by WP08.

### Subtask T034 – Apply refreshed timers; restart dependent workers

**Purpose**

Apply timer refresh atomically to cache and dependent workers (FR-001, NFR-001; AD-10, B2 client half).

**Steps**

1. Write fake-bus timer-only publish → heartbeat and → continuity tests; run on base commit `1e2e6f27` and observe the old cadence retained.
2. Record the base command and old-cadence failure reason in the commit message, then retain both paths as regression rows.
3. Update `internal/cli/policycache.go` from response expiry on any actual difference while preserving instruction content and acknowledgement standing.
4. Make supervisor.go/timers.go replace heartbeat, observation and readiness workers that consume changed expiry; cancel/join the previous owners before replacement can duplicate work.
5. Assert new heartbeat cadence and observation timing with a fake clock, plus fresh readiness and no doubled heartbeat or dropped readiness report during replacement.
6. Test unchanged expiry as a no-restart control and rejoin plus expiry-change interleaving with the current server challenge.

**Files**

- `internal/cli/policycache.go`, `internal/cli/policycache_test.go`, `internal/wake/timers.go`, `internal/wake/supervisor.go`, `internal/wake/supervisor_test.go`.

**Validation**

- [ ] Heartbeat and rejoin both refresh the cache.
- [ ] All three dependent worker types use new expiry.
- [ ] No doubled heartbeat or dropped readiness report.
- [ ] Unchanged expiry causes no worker churn.

**Edge cases / notes**

- No acknowledgement request may be used as the timer refresh mechanism.
- Keep one lifecycle owner for each worker; do not add a parallel timer loop to mask stale cache data.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: confirmation state-transition rows; fake-bus supervisor cycles and worker lifecycle tests; cache rows; integrated server-enforced readiness check after WP06.
- Quickstart rows proved here: ten attended rejoin cycles; launch-bound three deadlines/two rejoins then answer with current challenge; stale continuity; timer-only publish → heartbeat/rejoin cadence and fresh readiness.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/wake ./internal/cli` with deterministic fake clock/bus responses.
- For timer refresh, write the regression, run on base commit 1e2e6f27 and observe old cadence retained after timer-only publish/continuity; record the command and reason and retain the test.
- Use the real server-enforced challenge check for final readiness evidence after server consolidation; fake acceptance alone is insufficient.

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

- Persisting local confirmation with an old server launch challenge would keep readiness refused after a successful rejoin.
- Replacing timer workers without ordered cancellation can double heartbeat or lose readiness reporting.
- Conflating session binding with process lifetime can clear unanswered confirmation or prompt again at each deadline.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- **Finding B2 (client half, research.md R-11):** a changed expiry restarts heartbeat, observation and readiness workers without a doubled heartbeat or dropped readiness report.
- Compare implementation with every AD-9 transition, including outstanding deadline/rejoin and confirmed rejoin.
- Require ten attended cycles and the launch-bound deadline/rejoin/answer fixture; server accepts readiness with the fresh challenge.
- Check cancellation/worker ownership under expiry changes and rejoin; unchanged expiry must not churn workers.
- Check stale continuity skips only the acknowledgement wait and keeps initial enrolment acknowledgement behavior.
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
