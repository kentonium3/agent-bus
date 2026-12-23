---
work_package_id: WP06
title: "Retry-safe seat add, operator rendering and launch print"
dependencies: [WP03, WP05]
requirement_refs: [FR-001, FR-011, NFR-001, NFR-003, C-001, C-003, SC-001]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
subtasks: [T026, T027, T028, T029, T030, T031]
phase: Phase 2 — Store, launch and provisioning
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent: ["internal/install/seatadd.go","internal/install/seatadd_test.go","internal/install/seatadd_recovery_test.go","internal/cli/seat_add.go","internal/cli/operator_profile.go","internal/cli/operator_profile_test.go","internal/core/operator_profile.go","internal/core/operator_profile_test.go"]
execution_mode: code_change
model: ''
owned_files: ["internal/install/seatadd*.go","internal/install/launchprint.go","internal/install/launchprint_test.go","internal/install/wakeconfig.go","internal/install/wakeconfig_test.go","internal/install/handlers.go","internal/cli/seat_add*.go","internal/cli/operator_profile*.go","internal/core/operator_profile.go","internal/core/operator_profile_test.go"]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
## Slice-1 cut (amendment, 2026-12-22)

By lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az. This section overrides anything below that conflicts with it.

- **Autostart:** slice 1 records `autostart: false` on seat.configure. There is no `--no-autostart` flag and no Windows "autostart unsupported" message. The field stays for the deferred WP08.
- **Adoption deferred (FR-013):** no `--conversation` flag. The adoption parts of T028 and T031, Quickstart 17 (TestSeatAddAdoptionSameIdentity) and the entry-live-adoption vector are deferred with restart (slice 2). T031 keeps the launch-print workspace mismatch (FR-011, Quickstart 15).
- **T030:** drop the "reusable golden formatting for server question consumers" (that was for WP10's derived questions). Keep the launch-line formatter in internal/core/operator_profile.go.
- **Vectors WP06 must turn green:** entry-repo-unknown, entry-foreign-directory and entry-seated-mismatch (slice 4), and cl-launch-seat-workspace (slice 1). Gate CI-faithfully.
- **Review bar:** fix a finding only if normal operation reaches it, or if it loses data, kills a live provider, or overwrites a conversation or credential (m-ywlkz1akmpvh03a56882yv79wt). Everything else is a one-line known limit.
- The original requirement_refs listed FR-013 too; it moved to spec.md's "Deferred to later slices".
- **Grant (lead ruling m-fcgvgnb88rfkay1mje9o59vgmo, 2026-12-22):** WP06 parks entry-live-adoption (docs/design/slice-4-contracts/vectors/seat-entry.json): `ci: false` with the reason "adoption deferred to slice 2 (scope reset 12-22, FR-013)", plus the matching update to TestMoves' exact active/parked list (internal/contracttest/gates), in the same commit. This is an approved expectation change, not a test weakening.

# Work Package Prompt: WP06 – Retry-safe seat add, operator rendering and launch print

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

- [ ] Retry-safe seat add, operator rendering and launch print is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-001, FR-011, FR-013, NFR-001, NFR-003, C-001, C-003, SC-001 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 1, 2, 3, 15, 17, 25 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 640 added non-test Go lines (768 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-06; AD-4/AD-9/AD-12; C-5..C-7; R-17 B4..B6 and R-18 N6. All 640 lines are the R-17 provisioning/rendering component; backend/mode logic is WP04's. Register seat.add through existing CLI command and install Handler maps in owned files. In handlers.go expose the minimal existing-map extension needed for WP08's additive autostart handlers so WP08 need not edit this file. operator_profile rendering belongs here, with its server-safe deterministic representation available without importing CLI into membership; coordinate via WP01's core data types and membership's existing shapes. No new package or forbidden buildgate dependency. External dependency on mission B flows through WP02/WP05; adoption's final resume is proved after WP11.
- **Directive 6:** Resolve prerequisites before checkpointing, checkpoint before effects, create requested seat before clone, verify and mark before rename, and render one exact profile-prefixed launch line.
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
spec-kitty agent action implement WP06 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T026 – Resolve the add recipe without side effects

**Purpose**

Resolve the add recipe without side effects within WP06's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Implement seat add CLI/local orchestration with project, role, optional seat/repo/workspace/attended/no-autostart/conversation. Resolve default <project>-<role>-<machine>, repo choices and backend first. Refuse choice_required with numbered repos, repo_unknown, workspace_exists, or separate launch account unsupported with --workspace. Use terminal only where tmux/provider supports it; otherwise attended, including Windows. Explicit --workspace skips clone.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/seatadd.go`, `internal/cli/seat_add.go`, `internal/install/handlers.go`.

**Validation**

- [ ] Quickstart 3 owner: TestSeatAddResolveRefusals asserts no checkpoint or seat writes on prerequisite refusals and covers existing workspace/no clone.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T027 – Lock and checkpoint the resolved identity

**Purpose**

Lock and checkpoint the resolved identity within WP06's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Take <client state>/seats/<S>/provision.lock exclusively; recheck under the lock before writing provision.json with origin, complete resolved recipe, conversation, operator profile, two retry keys and step. Identical recipe resumes; changed recipe returns state_conflict and exact seat add --seat S --discard command. Discard only while requested and never launched, and delete only this seat's owned local material.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/seatadd.go`, `internal/install/seatadd_recovery_test.go`.

**Validation**

- [ ] TestSeatAddCheckpointIdentity covers identical/changed recipe and safe discard; TestSeatAddConcurrentLock proves a second add waits.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T028 – Record the requested seat before preparing its workspace

**Purpose**

Record the requested seat before preparing its workspace within WP06's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Use retry key 1 to seat.configure with backend, conversation, autostart, operator_profile and role approval but no workspace. Adopt --conversation on an attended seat, verify the invoking profile holds its session credential, and leave the existing identity untouched. Write the seat-owned wake config using existing owner-only primitives. On Windows print that autostart is unsupported (#254) while still yielding one launch line.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/seatadd.go`, `internal/install/wakeconfig.go`, `internal/install/wakeconfig_test.go`.

**Validation**

- [ ] Quickstart 1 owner: TestSeatAddLocalRepoAndRetry asserts all required fields, private wake config, exactly one launch line and stable seat/conversation/retry identity.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T029 – Clone into owned staging and publish with marker before rename

**Purpose**

Clone into owned staging and publish with marker before rename within WP06's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Create .<S>.staging/.agent-bus-staging for this origin/seat and clone into its empty repo child. On failure leave requested without approved workspace. Under the lock remove only an incomplete owned staging tree and clone again; verify git rev-parse HEAD and remote URL, add marker exclusion to .git/info/exclude, then write .agent-bus-seat in the verified child before atomic rename to <seats root>/<project>/<S>. On checkpoint recovery validate the final marker before fresh-path existence checks.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/seatadd.go`, `internal/install/seatadd_recovery_test.go`.

**Validation**

- [ ] Quickstart 2 owner: TestSeatAddInterruptedClone and TestSeatAddConcurrentLock. Quickstart 25 owner: TestSeatAddRenameRecovery has deterministic interruption immediately before and after rename; neither recovery gives workspace_exists.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T030 – Approve the workspace and render the operator launch line

**Purpose**

Approve the workspace and render the operator launch line within WP06's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Use retry key 2 only after verified clone or explicit existing workspace; checkpoint completion. Render agent-bus start --seat S using the recorded profile, XDG assignments for POSIX or PowerShell $env assignments with exact quoting. Null profile gives no prefix. Provide data.launch_line/data.machine under --json and the same one-line plain command; keep settings/constants off agent surfaces. Supply reusable golden formatting for server question consumers through allowed existing seams. Put the shell/profile-only formatter in internal/core/operator_profile.go so membership can render on the server without importing cli; keep client credential discovery outside core.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/seatadd.go`, `internal/cli/operator_profile*.go`, `internal/core/operator_profile*.go`.

**Validation**

- [ ] TestSeatAddLocalRepoAndRetry proves workspace approval after clone, no approval on failure and exact output; TestOperatorProfileRendering covers POSIX/PowerShell quoting and default profile.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T031 – Refuse launch print workspace mismatch and prove adoption

**Purpose**

Refuse launch print workspace mismatch and prove adoption within WP06's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Make chooseWorkspace look up the seat even with --workspace; compare normalized paths, return workspace_mismatch with path/seat_workspace and exact next step, and accept the same path. Use the seat workspace when no explicit flag. For adopted conversation preserve session identity and credential selection; final first-start --resume assertion runs only after WP11's B integration.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/launchprint.go`, `internal/install/launchprint_test.go`, `internal/install/seatadd_test.go`.

**Validation**

- [ ] Quickstart 15 owner: TestLaunchPrintSeatWorkspaceMismatch with same-path control. Quickstart 17 owner: TestSeatAddAdoptionSameIdentity includes first resume binding after WP11; this is an explicit late integration check, not a second test owner.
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
- Quickstart ownership here is exactly rows 1, 2, 3, 15, 17, 25. Aggregate evidence elsewhere does not create another owner.
- Native manual evidence is assigned in tasks.md; do not replace it with a fake-provider pass.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 1 — sole owner WP06:** TestSeatAddLocalRepoAndRetry; TestSeatAddCheckpointIdentity passes all clauses and controls of that row.
- [ ] **Quickstart 2 — sole owner WP06:** TestSeatAddInterruptedClone; TestSeatAddConcurrentLock passes all clauses and controls of that row.
- [ ] **Quickstart 3 — sole owner WP06:** TestSeatAddResolveRefusals passes all clauses and controls of that row.
- [ ] **Quickstart 15 — sole owner WP06:** TestLaunchPrintSeatWorkspaceMismatch passes all clauses and controls of that row.
- [ ] **Quickstart 17 — sole owner WP06:** TestSeatAddAdoptionSameIdentity (after WP11) passes all clauses and controls of that row.
- [ ] **Quickstart 25 — sole owner WP06:** TestSeatAddRenameRecovery passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 640 planned added non-test Go lines, with allowance 768 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- A checkpoint written before repo choice prevents the prescribed retry. A marker written after rename loses crash recovery. A foreign directory must never be deleted or adopted implicitly.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Resolve prerequisites before checkpointing, checkpoint before effects, create requested seat before clone, verify and mark before rename, and render one exact profile-prefixed launch line.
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
