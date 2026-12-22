---
work_package_id: WP10
title: Skill text, documentation and acceptance
dependencies: [WP02, WP05, WP06, WP07, WP09]
requirement_refs:
- FR-014
- NFR-002
- NFR-003
- C-002
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
subtasks: [T042, T043, T044]
phase: Phase 4 — Next steps and polish
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills/agent-bus/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [internal/install/skills/agent-bus/**, docs/concepts.md, README.md, docs/diagrams/e-a-sessions-life.svg]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP10 – Skill text, documentation and acceptance

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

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

- [ ] The skill text describes away and resume in one line each, carries no rule the bus decides or returns, and its pause and enrolment lines point to the returned action (FR-014, C-004, NFR-001).
- [ ] `docs/concepts.md` and `README.md` describe away, resume, the format-5 rollback and the status-line consequence, matching the merged behaviour (FR-014, NFR-004).
- [ ] Linux, macOS and Windows CI pass with 0 product failures, and each slice gate passes with 0 harness gaps in the CI that enables it (NFR-003).
- [ ] Every quickstart automated row (1–23, with 6a, 11a and 11b) is checked against its owning test, and the result is recorded.
- [ ] The M-1 lid-close handoff (NFR-002, SC-001) and the rollout notes, including the seam with mission C (C-002), are ready for the lead.
- [ ] agent-bus#257's state is recorded. It is merged in if it has landed, and the WP does not wait for it (C-006).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Where artifacts differ, the newest ruling wins: an A-n amendment, then research.md R-17, then R-16, then R-14, then the rest. Document what was built, not superseded drafts. In particular, there is no past-window approval (A-1), so spec scenario 4's approval wording, R-3's "join intent" seam and the `purpose_context` in `meta.json` are out of date.
- **Rulings that the documentation must state correctly:**
  - **A-1:** a rule-retired session resumes automatically within 7 days; past that, it enrols fresh. No approval.
  - **A-2:** a resume from rule retirement also needs the role slot and the conversation to be free.
  - **A-3:** SC-005 is per command: a forced cancel withdraws the named delivery; `session remove` ends the session and its claims stall as today.
  - **A-4:** an explicit `session join` on an away session rotates the credential and bumps incarnation; only an ordinary call returns in place.
  - **A-5:** every session already retired before the upgrade counts as deliberately retired, so none resumes.
  - **A-6:** a non-resumable retired session is refused `not_member` with `data.reason = "session_retired"` and the exact enrol command; a revoked base or stale epoch goes to credential recovery.
- **Directive 6 (C-004):** the bus decides and returns exact commands. The skill text carries no logic and no rule: it tells the agent to run what the bus returns.
- **NFR-001:** the away hold (72 hours) and the resume window (7 days) are admin settings listed for agent-bus#252. They are code constants with no flag, policy member, skill text or MCP tool. The skill text must not name either value. The concepts and README may.
- **C-006:** agent-bus#257 (warnings carry an exact next-step command, freeze D107) was open at planning time. Merge it in when it lands; do not wait for it.
- **Code and doc facts on `main` at 218db550 (verified):**
  - Skill lines named by K-13: `internal/install/skills/agent-bus/shared.md:36` (lead first call), `:48-52` (enrolment boundaries), `:120` ("Only the operator can pause a commitment while its owner is away", now false). Also review `:63` (session standing) and `:189` (program `not_member`). `claude.md` and `codex.md` are 20 and 17 lines.
  - The owning skill test is `TestAgentInstructionCommandsParse` (`internal/cli/agent_instructions_test.go:13`). It parses every command in the skill files and requires at least 43 in `shared.md`. Quickstart row 22 calls it "the skill golden test", but no golden file exists on 218db550.
  - `docs/concepts.md` "A session's life" (`:41-58`): the state table (`:47-52`), the Expiry, Rejoin and Server restart bullets (`:56-58`); the force-cancel row (`:107`); the stall-alert rows `delivery_stalled` and `assignee_gone` (`:124-125`); the footer (`:138`). The image at `:43` is `docs/diagrams/e-a-sessions-life.svg`, which shows gone at the lapse.
  - `README.md`: force cancel (`:54`); known limitations (`:76-93`), including the format-4 rollback bullet (`:89`).
  - The status line reads `wake.self` (`docs/roadmap.md:25`), which now returns an away session (AD-2; data-model.md "Return").
- **Mission C** (`seat-entry-point-01MACZKV`) restarts and re-enrols through `agent-bus session join --conversation <C>` and runs the returned enrol command on `session_retired`. It builds store format 6 on this mission's format 5.
- **Other owners:** WP01 owns `docs/design/state-machines.md`, `surfaces.md`, `freeze.md` and schemas; WP02 owns vectors and `.github/workflows/ci.yml`; WP03–WP09 own the code. This WP documents and verifies. It does not fix code. A failing check goes back to its owning WP through the lead.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP10 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- tasks.md lists no expected out-of-map edit for WP10. Likely ones, each smallest and recorded, and the lead told:
  - `internal/cli/agent_instructions_test.go`, if the minimum command count or a new assertion changes;
  - `docs/diagrams/e-a-sessions-life.svg`, which this WP now owns (tasks.md D-3). Redraw it with the `away` state and the hold.
- Run `gofmt -l` on any changed Go file before every push.
- If a change touches a freeze row or `TestFreezeRows` reports pin drift, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare issue references: write `agent-bus#257`, never the number alone after a hash. In Markdown docs, follow each file's existing link style, for example `[issue 225](../../../issues/225)` in concepts.md.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP10 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T042 – Skill text: one line each for away and resume; pause and enrolment lines point to the returned action

**Purpose**

Give the agent the minimum it needs to follow the bus through an absence. The skill names no rule and no duration (FR-014; K-13; C-004; NFR-001).

**Steps**

1. In `shared.md` "Session standing" (`:61-70`), add **one line for away** and **one line for resume**. Draft wording (adjust to the house tone, but keep the substance and add no condition):
   - away: "If your host sleeps or loses its network, the bus marks your session away and holds your claims; your next bus call continues the same session."
   - resume: "If a call is refused with a `next_step.command`, run that command exactly. It resumes the same session or enrols you fresh, as the bus decides."
2. Replace `:120`'s last sentence ("Only the operator can pause a commitment while its owner is away") so it no longer states a pause rule. Point to what the bus returns, for example: "The bus reports a commitment's pause in `commitment` reads; follow the command it returns." Check the actual commitment read surface (WP07) before writing.
3. Review `:36` and `:48-52` against K-13. Each enrolment branch must point to the returned `next_command` or `data.choices`, with no rule of its own. Keep the lead first-call command (`:38-40`) and the agent-bus#186 reference.
4. Review `:63` and `:189`. A `not_member` with `session_retired` is handled by "run the returned command". Don't add a special case.
5. Check `claude.md` and `codex.md` for any lifecycle wording that now contradicts away or resume. Change only what contradicts.
6. Every command block must still parse. `TestAgentInstructionCommandsParse` requires at least 43 commands in `shared.md`.

**Files**

- `internal/install/skills/agent-bus/shared.md`, `claude.md`, `codex.md`.

**Validation**

- [ ] `go test -count=1 -run 'TestAgentInstruction|TestSkill' ./internal/cli ./internal/install` passes.
- [ ] Exactly one added line for away and one for resume. Neither names 72 hours, 7 days, or a condition the bus decides.
- [ ] No line still says only the operator can pause a commitment while its owner is away.
- [ ] Quickstart row 22: the owning check is `TestAgentInstructionCommandsParse` plus the no-rule assertion above.

**Edge cases / notes**

- **Required (analyze F6, D-6):** one assertion in the existing test that the skill files name neither the hold nor the window value (no `72`-hour or `7`-day rule, no `AwayHold`/`ResumeWindow`). No WP owns `agent_instructions_test.go`; record the out-of-map edit. Write it red first.

### Subtask T043 – Concepts and README: away, resume, rollback note, the status-line consequence

**Purpose**

The human-facing description matches the merged behaviour (IC-07; K-14 consumers outside `docs/design`; NFR-004's rollback note).

**Steps**

1. `docs/concepts.md` "A session's life":
   - state table (`:47-52`): add `away` ("The lease lapsed; claims are held until the hold ends; the next call returns the same session"). `gone` now begins at the hold's end or on a confirmed stop. `retired` distinguishes rule retirement (resumable within 7 days, if its role slot and conversation are free) from deliberate retirement (`session remove`, base revocation or restore; never resumable). Pre-upgrade retirements count as deliberate (A-5);
   - Expiry bullet (`:56`): lapse → `away` with no stall; at the hold's end (72 hours, an admin setting, agent-bus#252) today's gone effects apply; the retirement window counts from the hold's end;
   - Rejoin bullet (`:57`) becomes Resume: an ordinary call during the hold returns in place with the same credential; `session join --conversation <C>` resumes away, gone and rule-retired-within-window sessions with a rotated credential and a bumped incarnation; otherwise the bus refuses with `session_retired` and the enrol command;
   - Server restart bullet (`:58`): stored away rows keep their hold; catch-up applies the hold's end and retirement before readiness; the restart floor still applies only to live rows;
   - force-cancel row (`:107`): also accepts an away assignee;
   - stall-alert rows (`:124-125`): `delivery_stalled` and `assignee_gone` fire at the hold's end, not at the lapse. Add the one informational `session_away` note to the lead per away episode, retained until a lead is live. It is not a stall alert;
   - the image alt text (`:43`) and the footer (`:138`): update to this mission. Redraw the diagram itself (D-3).
2. `README.md`:
   - force cancel (`:54`): add the away assignee;
   - known limitations (`:76-93`): add the format-5 migration and rollback note. State that `controller migrate` moves the store to format 5, an older binary then refuses it with `migration_required`, and rollback restores the format-4 snapshot the migration takes (NFR-004). Keep or replace the format-4 bullet (`:89`) so the two don't contradict;
   - the status-line consequence: the status line reads `wake.self`, a genuine request, so it returns an away session (AD-2);
   - the plan's rare cases, one line each (Charter Check "Lean rule"): handover expiry during away (`handover_uncertain` may fire while away); a retirement window shorter than the hold (the hold still runs to its end first); receipts a resumed session may have lost to retention (K-15 `retention.json` note).
3. Write from the merged code and vectors, not from the planning drafts. If the code and this list disagree, the code and its vectors win; tell the lead.

**Files**

- `docs/concepts.md`, `README.md`.

**Validation**

- [ ] Every statement traces to a vector, a freeze row (D109) or merged code. List the trace in the hand-in.
- [ ] No mention of a past-window approval.
- [ ] Links follow each file's existing style. No bare issue numbers in new text.

**Edge cases / notes**

- `docs/design/state-machines.md` is WP01's. Do not edit it here.
- Keep README's maintainer shorthand style in the known-limitations list.

### Subtask T044 – Full suite on three platforms, every vectorgate, the quickstart checklist, the M-1 handoff and rollout notes

**Purpose**

Show the whole mission is green before the post-merge review, and hand the manual acceptance to the lead (NFR-002, NFR-003, SC-001, C-002).

**Steps**

1. **Full suite.** On the integrated branch, run untagged `go test ./...` locally on Office4. Confirm CI is green on Linux, macOS and Windows with 0 product failures (NFR-003).
2. **Every vector gate,** as `.github/workflows/ci.yml` runs it, with the format-2 secondary and the format-4 secondary WP02 added:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
```

   Run slice 4 as its CI job does (Linux and macOS, `--require-zero-exclusions`, exact pass counts). Run `go run ./cmd/contract-test validate` on slices 1, 4, 4a, 5 and 6. Run slice-5 vectors where CI enables them.
3. **No pending marker left.** Every marker WP02 placed must have been removed by its owning WP. List any that remain, with the owning WP, and tell the lead. Do not remove another WP's marker yourself.
4. **Quickstart checklist.** For each automated row (1–23, with 6a, 11a and 11b), record the owning check, where it ran, and its result. Use a table in the hand-in that the lead can paste into the PR body.
5. **M-1 handoff (NFR-002, SC-001).** Write the handoff for the lead or the operator, from quickstart.md "Manual". It runs after the final PR's CI is green:
   - on a MacBook seat, against an isolated scratch bus with its own root, hat and port, never the live root;
   - the scratch controller and the observing lead run on another machine and stay awake throughout; only the MacBook seat sleeps;
   - steps: assign a work request and let the seat begin it (claim leased); close the lid for 8 to 72 hours; open it;
   - expect: no rejoin and `wake status` shows `fresh=true`; no prompt is expected, and the pass criterion is at most one confirm prompt (NFR-002); `work read` shows the claim still `leased` by the same session id; the lead's inbox has exactly one `session_away` note and no stall alarm;
   - record the client and server builds (line, SHA, how installed) and the timestamps in the PR body.
   You prepare it. You do not run it.
6. **Rollout notes.** Draft them for the PR body:
   - the format-4 → 5 migration and its snapshot;
   - A-5's consequence: every session retired before the upgrade enrols fresh;
   - the status-line consequence;
   - the admin settings and their pointer to agent-bus#252;
   - the seam with mission C (C-002): the resume entry point is `agent-bus session join --conversation <C>`; `session_retired` means run the returned enrol command; mission C takes store format 6 on top of format 5.
7. **agent-bus#257 (C-006).** Check its state with `gh issue view 257 -R kentonium3/agent-bus` and the linked PR. If it has landed on `main`, ask the lead to merge `main` into `feat/seat-lifecycle-resume`. Rerun step 1 and the gates afterwards. Confirm this mission added no warning that should use the new field. If it has not landed, record that the merge-in is pending and carry on.

**Files**

- None in the repository beyond T042 and T043. The checklist, handoff and rollout notes go in the hand-in for the PR body.

**Validation**

- [ ] CI green on three platforms; every gate passes with 0 harness gaps.
- [ ] Quickstart rows 1–23 (with 6a, 11a and 11b) each have an owning check and a recorded result.
- [ ] The M-1 handoff names an isolated scratch bus and never the live root.
- [ ] agent-bus#257's state is recorded.

**Edge cases / notes**

- A red check belongs to its owning WP. Report it with the vector or test id and the owning WP. Do not patch around it.
- Never print environment variables or credentials in evidence.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- This WP adds no behaviour. Its owning test is the skill command-parse test (quickstart row 22). Write the required no-rule assertion (T042) red first against a skill line that names the rule.
- **Vectors:** this WP makes none pass itself. It verifies that every vector WP02 wrote passes with no pending marker left, across slices 1, 4, 4a and 5.
- Vector gates: as in T044 step 2.
- Targeted: `go test -count=1 ./internal/cli ./internal/install`. Then one untagged `go test ./...`, and CI on all three platforms, before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] The skill text names no rule and no duration; concepts and README match the merged behaviour and the A-1..A-6 rulings.
- [ ] Full suite and every gate green on three platforms; no pending marker left, or each remaining one reported with its owner.
- [ ] The quickstart checklist, the M-1 handoff and the rollout notes are in the hand-in, ready for the PR body.
- [ ] No unrelated refactor, code fix or unrecorded out-of-map edit.
- [ ] Hand-in records checks run, failures, limitations and the exact review subject.

## Risks

- The skill text drifts into a rule (a duration, a condition) and breaks Directive 6 and NFR-001.
- Documentation copied from superseded drafts (past-window approval, a gone-only rejoin).
- A deferred red vector in another WP surfaces only here. Report it to the lead with its owner; do not fix it.
- agent-bus#257 lands late and changes the envelope. Rerun the gates after the merge-in.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Reviewer: **Fable 5.2**, or **Opus 5.5** if Fable is unavailable. Never the implementing model. The review record names the reviewing model and the effort used.

- tasks.md names no round-3 fix and no security property for WP10. Review against its goal ("skill lines with no rule; the concepts and README prose; the full suite on three platforms and the quickstart checklist; the M-1 handoff") and its independent test ("the skill golden test; CI green").
- Check the exact owned-file boundary against tasks.md, and every recorded out-of-map edit.
- Check the two new skill lines: one each, no rule, no duration, pointing to the returned command. Check that the pause and enrolment lines point to the returned action.
- Check concepts and README against D109, the merged code and the A-1..A-6 rulings. No past-window approval anywhere.
- Check the quickstart table, the M-1 handoff (isolated scratch bus, awake controller and lead on another machine) and the rollout notes, including the mission C seam.
- Check that agent-bus#257's state is recorded.
- Apply the two-round cap.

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
