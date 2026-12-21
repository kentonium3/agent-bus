---
work_package_id: WP01
title: Contracts for every changed surface (C-1..C-17)
dependencies: []
requirement_refs: [C-004, C-005, NFR-003]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-entry-point-01MACZKV
base_commit: cf84985bca7e126ead068d342d6819a4d7849258
created_at: '2026-12-21T20:45:20.966539+00:00'
subtasks: [T001, T002, T003, T004, T005, T006]
phase: Phase 1 — Contracts first
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: [docs/design/slice-4-contracts/schemas/cli/seat.add.response.schema.json, docs/design/slice-4-contracts/schemas/local/seat-provision.schema.json, docs/design/slice-4-contracts/schemas/local/seat-workspace-marker.schema.json]
execution_mode: code_change
model: ''
owned_files: [docs/design/slice-1-contracts/**, docs/design/slice-4-contracts/**, docs/design/slice-4a-contracts/**, docs/design/slice-6-contracts/**, internal/contract/**, internal/core/types.go, internal/contracttest/gates/**, internal/contracttest/run/**, internal/wake/tools.go, internal/wake/tools_test.go, internal/wake/testdata/tool-schema-bundles.json, docs/design/slice-5-contracts/schemas/local/log-line.schema.json, docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Contracts for every changed surface (C-1..C-17)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP01 --note "..."` (stored in the status event log).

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

- [ ] Contracts for every changed surface (C-1..C-17) is implemented against the frozen contract, with the concrete outcomes below.
- [ ] C-004, C-005, NFR-003 have evidence at the owning layer, without duplicate tests.
- [ ] Every changed surface has a schema/catalogue/vector/freeze contract; downstream behavioural vectors have named owners.
- [ ] The R-17 allocation is 180 added non-test Go lines (216 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-01; all ADs and C-1..C-17. Main's alert contract already has conditional delivery, commitment and project branches. Add a seat branch without weakening those branches. C-17 appears before C-16 in the delta file; neither may be omitted. The opening C-1..C-15 sentence is stale. External dependencies: mission B's frozen resume/format-5 contract, #256 menu formatter and #257 envelope command field must be reconciled before their final pins. Do not invent their operation names or redefine them here.
- **Amendments, 2026-12-21** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4). This package also owns `docs/design/slice-4a-contracts/**` (C-9, C-11, C-17). Freeze every surface now except the shapes delegated to #256 (menu formatter) and #257 (envelope `command` field): WP10 adds those to the contract files and to D110. Mission B's seam is published (research.md R-19), so C-16 uses `session join --conversation` and `not_member` with `data.reason = "session_retired"`. Contracts include the fresh start past the window for `start --seat` and autostart.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-lmwp3vsdpyg5ef7e6nqqz5jyrp). This package also owns two slice-5 schemas with closed lists: `log-line.schema.json` (`operation`, `rule`) and `controller.status.response.schema.json` (`last_change.name`). It adds `seat_unready` and `seat.questions` to them, regenerates the pins and names slice 5 in D110.
- **Directive 6:** Close codes, shapes, authority, command context and vector outcomes for each mechanical decision; D110 is one append-only freeze row.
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
spec-kitty agent action implement WP01 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T001 – Seat records, format 6 and governance grant contracts

**Purpose**

Seat records, format 6 and governance grant contracts within WP01's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. C-1, C-2 and grant part of C-3: extend common backend, seat_view and reservation_view; membership-seats and governance-approvals schemas; policy repos and grant basis; strict defaults and nullability. Keep membership-join_intents unchanged. approved_by is role_approval.by; basis is seat, launch_id, approved_at. Specify migrate/reopen/status/restore/corruption vectors and the ordinary p-… grant, including the past-window exclusion.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/design/slice-1-contracts/**`.

**Validation**

- [ ] Contract schema validation covers store records and approved_by; vectors identify WP02/WP05 as behaviour owners.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T002 – Unified start, process identity, launch pins and restart contracts

**Purpose**

Unified start, process identity, launch pins and restart contracts within WP01's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. C-3, C-4, C-16: close attended response/journal forms with provider pid, process_start and boot_id on both backends. Pin Foreground versus Child and pre-reservation --json/no-terminal refusals; catalogue session_live. Include duplicate/concurrent conversation, --new on joined, explicit stop with live lease, pid reuse, changed boot and unknown probe cases. Freeze B's resume entry point from its published contract, not a guessed name.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/design/slice-4-contracts/**`, `internal/contract/**`.

**Validation**

- [ ] Vectors name already_running, session_live, usage_invalid, terminal_required and state_conflict with exact next steps.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T003 – Provisioning, profile rendering and workspace mismatch contracts

**Purpose**

Provisioning, profile rendering and workspace mismatch contracts within WP01's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. C-5, C-6, C-7: schema seat.add data (seat, workspace, backend, autostart, launch_line, conversation, machine), provision checkpoint with two retry keys, staging/workspace markers; freeze marker-before-rename recovery. Add POSIX and PowerShell golden commands with runs_on, shell and profile_prefix, including remote local forms. Catalogue workspace_exists, repo_unknown and workspace_mismatch; update launch.print refusal schema and seat-slice positive control.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/design/slice-4-contracts/**`, `docs/design/slice-1-contracts/**`.

**Validation**

- [ ] No shape admits unprefixed operator commands for a non-default profile. Checkpoint and both markers have explicit schemas.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T004 – Repo pointers, questions, list and alert contracts

**Purpose**

Repo pointers, questions, list and alert contracts within WP01's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. C-8..C-13: repos are sorted/closed and change only the project approval digest. Specify attach pointers outside acknowledged text; question kinds, stable ids, runs_on/shell/profile_prefix, approver/navigation, pinned mutations and own-seat read authority. Specify seat list --all and backend-dependent reach; live attended reach has no invented attach command. Add seat_unready to the existing conditional event/store/catalogue and key episodes by (seat, launch_id, cause).
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/design/slice-1-contracts/**`, `docs/design/slice-4-contracts/**`.

**Validation**

- [ ] Vectors cover pre/post-enrol questions, forbidden cross-seat reads, phase names, retired list and both alert causes.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T005 – Service, consent and provider boundary contracts

**Purpose**

Service, consent and provider boundary contracts within WP01's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. C-14, C-15, C-17: Kind-dependent names/argv/XDG environment, controller ratchet, Windows #254 refusal, endpoint wait and every AD-6 row including held starting and stop/reread. Consent journal is confirmed|not_seen; visible-screen fake-provider vectors include no screen and stale scrollback. Boundary predicate is recorded provider: codex hand polling, claude_code awaiting_prompt with null command; never readiness.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `docs/design/slice-6-contracts/**`, `docs/design/slice-4-contracts/**`, `docs/design/slice-1-contracts/**`.

**Validation**

- [ ] Pin Linux/macOS survival matrix and distinguish deterministic vectors from manual M1/M3/M4 observations.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T006 – Catalogue, mirrors, runners and one D110 freeze row

**Purpose**

Catalogue, mirrors, runners and one D110 freeze row within WP01's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Update catalogue delegation, internal/contract codes/shapes, embedded and golden schemas, internal/wake/tools.go and tool-schema-bundles.json where mirrors require it. Extend existing internal/contracttest/run adapters only as required to execute the new vectors. Update slice4b_pins_test.go and frozen IDs/fields. Append one D110 row at the end of freeze.md even if a higher label exists; never renumber or allocate C-n freeze rows. List expected downstream red vector IDs by owning WP. Runtime buildgate source is owned only by WP12: publish the allocation ledger now and let WP12 reconcile measured caps; do not edit internal/buildgate/gates_test.go here.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/contract/**`, `internal/core/types.go`, `internal/contracttest/gates/**`, `internal/contracttest/run/**`, `internal/wake/tools*`, `docs/design/slice-1-contracts/**`.

**Validation**

- [ ] Test names: existing contract validator and gate suites; proposed TestSeatEntryContractCoverage ratchets C-1..C-17 and D110 without duplicating behaviour tests.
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
- This WP owns contract coverage, not automated acceptance rows; implementation row owners remain unique in tasks.md.
- Native manual evidence is assigned in tasks.md; do not replace it with a fake-provider pass.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. At this contracts-first checkpoint only exact named downstream behavioural reds may remain, each assigned to its owner; no schema/gate red is waived.

- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 180 planned added non-test Go lines, with allowance 216 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- Contract breadth can hide a missing mirror. Use the C-1..C-17 checklist, one D110 row and explicitly assigned downstream behavioural vectors. Keep the prompt below 700 lines; split only with planner-approved disjoint ownership.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Close codes, shapes, authority, command context and vector outcomes for each mechanical decision; D110 is one append-only freeze row.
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
