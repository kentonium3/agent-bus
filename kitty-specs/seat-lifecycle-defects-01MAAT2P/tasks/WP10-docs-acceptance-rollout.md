---
work_package_id: WP10
title: Docs, cross-platform acceptance and rollout notes (IC-01..IC-10)
dependencies:
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
- WP08
- WP09
requirement_refs:
- NFR-004
- C-004
- C-005
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
subtasks:
- T043
- T044
- T045
- T046
phase: Phase 4 — Docs, acceptance and rollout
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- docs/concepts.md
- docs/architecture.md
- docs/collaboration.md
- docs/design/state-machines.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP10 – Docs, cross-platform acceptance and rollout notes (IC-01..IC-10)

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

- [ ] General docs describe project acknowledgement as advisory, program participation separately, and expiry as operational refresh data (FR-001..FR-005).
- [ ] All acceptance fixtures and full suite pass on Linux, macOS and Windows with explicit native/CI evidence per platform (NFR-004).
- [ ] The scratch-bus real Claude attach-refusal check records visible code/next step and the Claude Code version (FR-006, SC-003).
- [ ] PR rollout notes state the format-4 one-time instructions-changed wave, nonblocking stale state and autonomous re-acknowledgement (FR-001, NFR-002).
- [ ] Lean audit and branch/PR hand-in respect C-004/C-005; no claim of completion substitutes for missing evidence.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- All AD-1..AD-10, IC-01..IC-10 and K-1..K-13 apply to acceptance. R-12 ruling 2 specifically requires one-time upgrade-wave PR notes.
- Digest/approval baseline: `internal/governance/digest.go:10`, `internal/governance/publish.go:89`; strict migration reopen: `internal/storage/migration.go:224`, `internal/storage/store.go:144`.
- Advisory continuity: `internal/membership/join.go:522` and `internal/membership/join.go:540`; timer refresh gap fixed by the mission starts at `internal/membership/join.go:586` and `internal/cli/policycache.go:81`.
- Confirmation transition baseline is at `internal/wake/supervisor.go:666`; readiness challenge enforcement at `internal/membership/seat_evidence.go:239`; terminal attach baseline at `internal/wake/attach.go:157`.
- The mandatory manual check is quickstart.md Manual 1. Manual 2's optional lid-close exercise belongs to mission B and is not a substitute for automated prompt counts.
- Execution mode is code_change: `finalize-tasks` normalised it from planning_artifact because its files are outside `kitty-specs/` (lane topology; 2026-12-20). It has its own lane. Test execution and evidence go in hand-in/status history, not newly invented report files.
- C-005 lands through a PR from feat/seat-lifecycle-defects into main, with the lead merging only after every check is green. Do not push to main or take over the lead's merge.
- **Other owners:** WP01 owns the contract tree; WP02..WP09 own all implementation and regression files. Do not edit their code, contracts or tests to turn acceptance green; send defects to the owning WP and rerun the affected check after correction.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP10 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP10 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T043 – Concepts and state-machine docs

**Purpose**

Align general concepts and state machines with the shipped lifecycle rules (FR-001..FR-005, FR-008).

**Steps**

1. Read `docs/concepts.md`, `docs/architecture.md`, `docs/collaboration.md` and `docs/design/state-machines.md` for old acknowledgement gates and timer/confirmation descriptions.
2. Document project acknowledgement as advisory and list the remaining program caller gates: send, reply and history.
3. Explain admitted-recipient visibility, stale-scope status/reminders and nonblocking continuity without rewriting WP01's normative contracts.
4. Explain project approval digest versus instruction acknowledgement digest, format-4 stale marking and operational expiry refresh.
5. Update confirmation state transitions to AD-9: one process prompt, unchanged on deadlines/rejoins, fresh server challenge per binding and confirmed state retained.
6. Cross-check workspace/attach/progress descriptions against AD-7/AD-8 and K-10, linking to existing contracts for exact schemas and commands.

**Files**

- `docs/concepts.md`, `docs/architecture.md`, `docs/collaboration.md`, `docs/design/state-machines.md`.

**Validation**

- [ ] No project stale-standing blocking claim remains.
- [ ] Program receiving and participation are distinct.
- [ ] Operational timer refresh is documented.
- [ ] Local confirmation/server challenge distinction is explicit.

**Edge cases / notes**

- Do not bulk-edit terms mechanically; review each affected paragraph in its context.
- Do not edit the contract tree or add implementation work to this docs-only package.

### Subtask T044 – Full suite on three platforms and the quickstart checklist

**Purpose**

Close every automated quickstart row with native three-platform evidence (NFR-004).

**Steps**

1. After WP02..WP09 consolidate, run quickstart's targeted governance/membership/storage/messaging/roster/CLI/wake/install package command.
2. Run the full suite, contract validator and existing gate/conformance checks; no deliberate downstream reds remain.
3. Obtain the same full acceptance evidence on Linux, macOS and Windows using existing CI/native runs and record their immutable run references/results.
4. Map every Automated quickstart row to its owning test/vector and actual result, including program ratchet, grant control, B1 reopen and both B2 refresh paths.
5. Return failures to the code-owning WP with the precise failed assertion; rerun the affected checks after the fix, without changing owned implementation files here.
6. Record the completed checklist and platform evidence in existing status history/hand-in; keep T044 incomplete if any platform or required row is missing.

**Files**

- Read existing test/CI surfaces; only clarify acceptance descriptions in the four owned docs files if needed. Store run evidence in existing status history/hand-in.

**Validation**

- [ ] Targeted suite and full suite pass.
- [ ] Contract validator/gates/conformance pass.
- [ ] Native Linux/macOS/Windows evidence exists.
- [ ] Every automated quickstart row has an observed pass.

**Edge cases / notes**

- Do not label a cross-compile as a native execution.
- No CI file is owned here; a necessary workflow fix belongs to its owner under the out-of-map process, not an unrecorded edit.

### Subtask T045 – Manual attach-refusal check in a real Claude session

**Purpose**

Verify the final refusal is visible where the real operator looks (FR-006, SC-003).

**Steps**

1. Follow quickstart.md Manual 1 on a scratch bus copy, never the live root; prepare a disposable test conversation and its wake config.
2. Record the exact Claude Code version before the run, using the provider's version output rather than an assumed release.
3. Retire the scratch test session and start Claude with that conversation's wake config so attach receives its terminal refusal.
4. Observe the real Claude conversation and require a `<channel source="agent-bus">` message containing the refusal code and next step without opening logs.
5. Record the version, check date, visible text/result and stderr/exit evidence in status history/hand-in, with credentials and private references redacted.
6. If the notification is not visible, leave acceptance failed and report it to the lead; a refused-alive attach redesign needs a new decision rather than a speculative patch here.

**Files**

- No new test/report file; read `kitty-specs/seat-lifecycle-defects-01MAAT2P/quickstart.md` and record evidence in the existing status history/hand-in.

**Validation**

- [ ] Scratch copy used, live root untouched.
- [ ] Exact Claude Code version recorded.
- [ ] Conversation visibly shows code and next step.
- [ ] Failure, if any, remains an explicit acceptance failure.

**Edge cases / notes**

- A fake MCP client proves emission only; it cannot satisfy this manual check.
- The optional lid-close check is separate mission-B evidence and cannot replace this requirement.

### Subtask T046 – Rollout notes for the PR and the lean audit

**Purpose**

Hand off accurate rollout notes and finish the lean audit (C-004/C-005; R-12 ruling 2).

**Steps**

1. Draft the PR hand-in paragraph provided below: expected one-time instructions-changed wave from format 4, every project acknowledgement stale once, nothing blocks and seats re-acknowledge on their own.
2. State that program acknowledgements stay unchanged and later timer-only publishes use heartbeat/continuity timer refresh without acknowledgement.
3. Include the manual attach result with exact Claude Code version and native three-platform checklist references in the PR hand-in.
4. Audit untested/non-normal-use machinery across the completed mission and identify concrete cuts for the owning WP rather than adding defenses for rare faults.
5. Record each test/size/review overrun with its reason, any accepted lean limitation and the lead decision after a reached review cap.
6. Confirm the landing PR is feat/seat-lifecycle-defects → main, remains for the lead to merge after every check is green, and no extra report/release-note file was created.

**Files**

- `docs/concepts.md`, `docs/architecture.md`, `docs/collaboration.md`, `docs/design/state-machines.md` only for relevant final wording; PR draft and lean evidence in hand-in/status history.

**Validation**

- [ ] Upgrade wave is explicit and explained.
- [ ] Nonblocking autonomous re-acknowledgement is explicit.
- [ ] Versioned manual evidence and three-platform proof are linked.
- [ ] Lean audit lists cuts/limitations/overruns and reasons.

**Edge cases / notes**

- Do not omit a failed manual check from rollout notes to make the PR look ready.
- Program scope stays in this mission under R-12; do not defer its acceptance to another mission.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: existing package/contract suites on each native CI platform; full product quickstart checklist; real-provider manual attach visibility; documentation review and lean audit. No new test machinery.
- Quickstart rows proved here: every Automated quickstart row, plus Manual 1 attach-refusal visibility with Claude Code version; Manual 2 lid close remains optional and explicitly separate.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run quickstart's targeted package command and `go test -count=1 ./...` on Linux, macOS and Windows via the existing CI/native hosts.
- Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and existing contract gates/conformance checks; no expected implementation reds remain at this stage.
- Cross-compilation is useful evidence but does not count as native three-platform acceptance. Record missing runs as incomplete and obtain their results before closing T044.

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

- Native suites can expose lifecycle races not seen by fake-bus unit tests; return real failures to their owners without masking retries.
- Claude may drop a final notification close to shutdown; a passing transport test cannot replace the required manual observation.
- Rollout messaging that omits the one-time stale wave would surprise every upgraded seat/operator.
- Lean audit may find unused machinery; record concrete removal work for its owner rather than silently expanding this docs WP.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Check docs against the final implementation and every AD/K-row, including project advisory standing and the retained program participant gate.
- Inspect native/CI evidence for all three platforms and all quickstart rows; pending evidence is not a pass.
- Check B1's strict reopen evidence from WP03 and both B2 halves from WP06/WP07 are linked in hand-in.
- Require the real Claude scratch-bus transcript/observation and exact Claude Code version for FR-006.
- Check PR rollout notes explicitly describe the one-time instructions-changed wave, no blocking and seats re-acknowledging on their own; lean audit includes overruns/reasons.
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

## PR rollout notes

Use this paragraph in the PR hand-in (research.md R-12 ruling 2):

> After upgrade, expect a one-time "instructions changed" wave. The format 4 migration marks every project acknowledgement stale once while retaining its valid old digest. Nothing blocks: assignment, addressed messages and continuity keep working, and seats re-acknowledge on their own. Program acknowledgements are unchanged. Later timer-only publishes do not trigger this wave; timers refresh through heartbeat and continuity responses.

Record the mandatory manual check next to this paragraph: on a scratch bus copy, retire a test session and start Claude with that conversation's wake config; confirm a `<channel source="agent-bus">` message visibly contains the refusal code and next step. Record the exact Claude Code version, check date, observed result and any limitation. Never use the live root.

Leave the PR/manual check incomplete if the notification is not visible. Report the observed failure to the lead; keeping attach alive in a refused state would require the new design decision noted in research.md R-5.
