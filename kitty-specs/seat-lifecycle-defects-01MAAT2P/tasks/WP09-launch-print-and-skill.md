---
work_package_id: WP09
title: '`launch print` workspace and skill text (IC-07, IC-09)'
dependencies: [WP01]
requirement_refs:
- FR-007
- FR-009
- SC-004
- SC-006
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: 7176312977cc0103678aa9d602fe48240c304b56
created_at: '2026-12-21T02:16:07.113021+00:00'
subtasks: [T039, T040, T041, T042]
phase: Phase 3 — Wake client and local surfaces
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [internal/install/launchprint.go, internal/install/render.go, internal/install/wakeconfig.go, internal/install/launchprint_test.go, internal/install/skills/agent-bus/shared.md, internal/install/skills/agent-bus/claude.md, internal/install/skills/agent-bus/codex.md]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP09 – `launch print` workspace and skill text (IC-07, IC-09)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP09 --note "..."` (stored in the status event log).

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

- [ ] Launch print from an unrelated directory uses the authoritative seat workspace or recorded local workspace under AD-8 and never cwd (FR-007, SC-004).
- [ ] Mismatch/unknown/missing paths return catalogued refusals and next steps without a launch line; unavailable bus uses only the allowed recorded fallback with workspace_unverified (FR-007, NFR-003).
- [ ] Explicit workspace for a no-seat conversation is recorded in wake config; failed lookup is not mistaken for a successful no-seat result (FR-007).
- [ ] All three shipped skill variants tag progress on assigned work with --relates-to <request> (FR-009, SC-006).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-8 as revised in plan.md and accepted by R-12 ruling 3 governs IC-07/K-8; IC-09/K-10 covers the separate skill subtask.
- Current cwd binding starts at `internal/install/launchprint.go:23`; output path at `internal/install/launchprint.go:21`; command rendering at `internal/install/render.go:72` and `internal/install/launchprint.go:51`.
- Wake-config structure/read path is at `internal/install/wakeconfig.go:16` and `internal/install/wakeconfig.go:69`; bus seat Workspace is nullable at `internal/membership/seats.go:54`.
- Lookup uses the conversation's own session bearer (`internal/cli/bearers.go:150`, `internal/cli/client.go:114`); expired/missing session means unavailable (`internal/api/pipeline.go:276`, `internal/membership/sessions.go:218`), never no seat.
- Plain launch print uses TextOutput at `internal/cli/render.go:50`; emit workspace_unverified on stderr before the printed line, preserving --json as one document.
- Skill instructions are at `internal/install/skills/agent-bus/shared.md:88`, `internal/install/skills/agent-bus/claude.md:14`, `internal/install/skills/agent-bus/codex.md:6`.
- Only related progress by the recipient on a leased delivery resets inactivity (`internal/messaging/related.go:79`, `internal/messaging/related.go:110`, `internal/messaging/inactive.go:11`, `internal/messaging/inactive.go:56`). Change skill text, not timer semantics.
- **Other owners:** WP01 owns launch/wake schemas, catalogue and vectors; WP08 owns CLI warning acceptance/rendering; WP06 owns session status/lookup semantics; WP07 owns policycache. Do not edit those files or messaging inactivity code; use the existing client paths.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP09 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP09 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T039 – Reproduce: `launch print` binds the current directory

**Purpose**

Reproduce wrong-workspace printing from an unrelated directory (FR-007, SC-004).

**Steps**

1. Extend `internal/install/launchprint_test.go` with separate temporary directories for invocation and recorded seat workspace.
2. Use a resume wake-config fixture and a bus response with a distinct authoritative seat workspace; omit --workspace.
3. Write the test, run it on base commit `1e2e6f27` and see it fail because launch print binds the invocation current directory.
4. Record the base command, observed wrong workspace and failure reason in the commit message, then keep the test as the regression.
5. Add a no-seat/no-record case requiring workspace_unknown with no command line, so removing one cwd call cannot silently select another default.
6. Keep existing host renderer assertions for literal argv and a failing directory change; reuse their fixture rather than introducing a shell parser.

**Files**

- `internal/install/launchprint_test.go`.

**Validation**

- [ ] Base binds the distinct unrelated directory.
- [ ] Fixed command names the recorded seat workspace.
- [ ] No-seat/no-record refuses without command output.
- [ ] Existing rendering behavior remains literal.

**Edge cases / notes**

- Use temporary absolute paths generated by the fixture, never real host paths in committed evidence.
- Do not query a live bus or operator account for this reproduction.

### Subtask T040 – Workspace source order (AD-8) and wake-config `workspace`

**Purpose**

Choose and persist workspace using AD-8's authoritative order (FR-007; K-8).

**Steps**

1. Locate launch print workspace selection in launchprint.go and the wake-config read/write structure in wakeconfig.go.
2. Ask the bus with the conversation's own local session credential; a successful seat workspace is authoritative and an explicit different path must refuse.
3. When the bus successfully reports no seat, use explicit --workspace and record it in wake config, else use the recorded workspace, else refuse unknown.
4. When lookup is unavailable because credential/session is missing or expired, or bus unreachable, use recorded wake-config workspace only with workspace_unverified.
5. Add the optional workspace field to the existing wake-config representation and preserve it through ordinary read/write/publication paths.
6. Resolve and validate only a chosen source path; remove omitted-workspace cwd fallback while retaining existing command quoting in render.go.

**Files**

- `internal/install/launchprint.go`, `internal/install/wakeconfig.go`, `internal/install/render.go`, `internal/install/launchprint_test.go`.

**Validation**

- [ ] Bus seat workspace wins over local/explicit values.
- [ ] No-seat explicit value is recorded.
- [ ] Unavailable lookup uses recorded fallback and warning.
- [ ] Current directory is never a source.

**Edge cases / notes**

- Do not use an operator credential; reuse the existing conversation client/bearer API.
- The earlier R-6 explicit-first proposal is superseded by plan.md AD-8 and the spec amendment.

### Subtask T041 – Refusals `workspace_unknown`/`missing`/`mismatch`, warning `workspace_unverified` *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*

**Purpose**

Return honest workspace refusals and the unverified warning (FR-007, NFR-003; AD-8).

**Steps**

1. Map explicit mismatch against a known bus seat to workspace_mismatch with WP01's catalogue next step and no launch command.
   - **Amended 2026-12-20 (lead ruling m-260g0loit6brcmb0iiaslj71ih):** `workspace_mismatch` is dropped from this mission. Attended seats have `seat: null` until mission C creates seats, so the check could never fire, and mission C enforces it (agent-bus#238). An explicit `--workspace` is used as given. With the bus unreachable it carries no warning: `workspace_unverified` applies only to the fallback to the recorded workspace. Skip this step.
2. Map absent allowed workspace sources to workspace_unknown, including unavailable lookup with no recorded fallback.
3. Require the selected path to exist and be a directory; otherwise return workspace_missing without replacing it with cwd.
4. Return workspace_unverified for recorded fallback after unavailable lookup; plain TextOutput writes it to stderr before command output.
5. Add table rows for matching explicit path, conflicting explicit path, null seat, missing/expired credential, unreachable bus, deleted path and non-directory path.
6. Run launch vectors and JSON/human output checks; retain wake-config safety and secret-output ratchets using only fixtures.

**Files**

- `internal/install/launchprint.go`, `internal/install/render.go`, `internal/install/wakeconfig.go`, `internal/install/launchprint_test.go`.

**Validation**

- [ ] All three refusal codes carry next steps.
- [ ] Refusals print no launch line.
- [ ] Unverified warning precedes plain output.
- [ ] JSON remains one result document.

**Edge cases / notes**

- A failed lookup is not evidence that there is no seat.
- Do not add a fallback that searches nearby directories or infers workspace from invocation context.

### Subtask T042 – Skill text: progress on assigned work uses `--relates-to`

**Purpose**

Make reported assigned-work progress count under the existing inactivity rule (FR-009, SC-006; K-10).

**Steps**

1. Read every progress-on-assigned-work instruction/example in shared.md, claude.md and codex.md.
2. Replace the instruction to put only the request ID in body with an instruction to send progress using --relates-to <request>.
3. Update the matching progress command examples in all three variants while retaining any existing addressing/options needed by the command.
4. Keep unrelated unassigned messages and other message kinds unchanged; no messaging timer code change is needed.
5. Add or extend the owned install test assertion that all three shipped variants carry the assigned-work request tag at every relevant instruction/example.
6. Run install tests and read the rendered skill text to confirm the instruction is clear to an assignee.

**Files**

- `internal/install/skills/agent-bus/shared.md`, `internal/install/skills/agent-bus/claude.md`, `internal/install/skills/agent-bus/codex.md`, `internal/install/launchprint_test.go` for the K-10 assertion if no owned existing test covers it.

**Validation**

- [ ] Shared progress guidance uses --relates-to.
- [ ] Claude progress guidance uses --relates-to.
- [ ] Codex progress guidance uses --relates-to.
- [ ] No inactivity semantics or unrelated messages changed.

**Edge cases / notes**

- Do not invent a new inactivity timer or broaden what counts as progress.
- If an existing skill golden is outside owned files, use the smallest recorded out-of-map update.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: reproduce-first host launch-print fixture; source-selection/refusal table rows; existing rendering/secret-output ratchets; skill text assertion.
- Quickstart rows proved here: launch print --resume from unrelated directory; mismatch/unknown/missing/unreachable cases; all three --relates-to skill variants. *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go test -count=1 ./internal/install` and K-8 launch vectors through `./internal/contracttest/run`.
- Retain existing host-shell literal argv/failed-directory-change tests and secret-output checks; do not duplicate their coverage.
- Add the K-10 text assertion as a row in an existing owned install test file; do not create an undeclared new test file.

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

- Treating an expired session as no seat would incorrectly permit explicit workspace override of an unknown authoritative seat.
- Calling filepath.Abs on an omitted workspace recreates the original cwd guess.
- Persisted local workspace must survive existing wake-config read/write paths without weakening owner-only handling.
- Changing progress semantics rather than text would expand scope beyond IC-09.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Trace all AD-8 branches: authoritative bus workspace, explicit match/mismatch, confirmed no seat, unavailable lookup and recorded fallback. *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*
- Require unknown/missing/mismatch refusal code and next step, no printed launch line, and workspace_unverified before plain command output. *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*
- Check no operator credential is assumed and no bearer is printed; missing/expired conversation session is unavailable.
- Check every assigned-work progress instruction/example in shared/Claude/Codex text uses --relates-to and inactivity code remains unchanged.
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
