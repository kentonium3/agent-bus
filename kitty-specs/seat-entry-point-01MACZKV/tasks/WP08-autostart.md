---
work_package_id: WP08
title: "Autostart service kind and one-shot reconciliation"
dependencies: [WP04, WP05, WP06, WP07]
requirement_refs: [FR-006, C-001, C-003, NFR-002, NFR-003, SC-003, SC-006]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
subtasks: [T036, T037, T038, T039, T040]
phase: Phase 2 — Store, launch and provisioning
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/service/
create_intent: ["internal/install/autostart.go","internal/install/autostart_test.go","internal/cli/autostart.go","internal/cli/autostart_test.go"]
execution_mode: code_change
model: ''
owned_files: ["internal/service/**","internal/install/autostart*.go","internal/install/controller_service.go","internal/install/controller_service_test.go","internal/install/service_steps.go","internal/install/service_steps_test.go","internal/cli/autostart*.go"]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP08 – Autostart service kind and one-shot reconciliation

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP08 --note "..."` (stored in the status event log).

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

- [ ] Autostart service kind and one-shot reconciliation is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-006, C-001, C-003, NFR-002, NFR-003, SC-003, SC-006 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 13, 14 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 420 added non-test Go lines (504 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-08; AD-6; C-14; R-17 B7/N1 and R-18 B1/N1. External dependency: mission B's away/resume eligibility and format 5 (through WP05). Kind work alone may precede B, but the runner cannot land against pre-B gone-on-lapse semantics. WP04 owns StartSeat decision and process journal, WP06 owns install/handlers.go; add handlers through its existing-map seam from autostart.go, not by editing their files. No autostart health loop: FR-006 amendment locates seat_unready on the server.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4). WP04 implements the fresh start past the 7-day window once. Autostart uses it for a past-window seat, with one fixture row in TestAutostartReconcileTable. A removed or revoked session is left alone, with a question.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-ceju4v447o9tbx5d0iawt9op8v). WP08 wires WP07's consent, with one permitted edit outside its files:
  - call `Terminal.Consent` after terminal dispatch, and record the journal consent field, in `internal/launcher/backend.go` and `internal/cli/seat_attempt.go`;
  - enable `entry-consent` in ci.yml's `native-tmux-slice4` job, drop its "Expected red until WP08." note, and update the parked list and pins under the standing allowance.
  Add one test that fails if Consent is never called after terminal dispatch. The reviewer checks the edit covers only these.
- **Directive 6:** Apply the AD-6 state/hold/dispatch/boot/process table through the shared start decision, rereading after pinned stop; never infer readiness or wait for it.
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
spec-kitty agent action implement WP08 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T036 – Add a closed service Kind while preserving controllers

**Purpose**

Add a closed service Kind while preserving controllers within WP08's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Extend existing service unit/name/record/manager/ownership/rendering for controller|autostart. Keep controller names, argv and records unchanged. Autostart names are <prefix>autostart-<hash>, argv agent-bus autostart run, profile selected by XDG_CONFIG_HOME/XDG_STATE_HOME environment; --root remains endpoint selection.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/service/**`.

**Validation**

- [ ] TestAutostartKindControllerRatchet compares existing controller golden outputs byte-for-byte and rejects unknown kinds.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T037 – Enable and disable native user units

**Purpose**

Enable and disable native user units within WP08's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Render systemd Type=oneshot, RemainAfterExit=yes, KillMode=process with explicit lingering check; render launchd RunAtLoad and AbandonProcessGroup. Disable removes only the unit and leaves seats running. On Windows enable/disable refuse unsupported with #254. Add CLI/install wiring in new owned files and kind-aware service installer steps.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/install/autostart*.go`, `internal/install/controller_service.go`, `internal/install/service_steps.go`, `internal/cli/autostart.go`, `internal/service/**`.

**Validation**

- [ ] Quickstart 13 owner: TestAutostartUnitRendering covers both units, lingering, controller ratchet and Windows unsupported.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T038 – Wait for the endpoint and enumerate local marked seats

**Purpose**

Wait for the endpoint and enumerate local marked seats within WP08's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. autostart run waits at most five minutes, polling each five seconds through an injected clock; then reads only this machine's autostart seats. Return per-seat action results and precise endpoint failure. Start dispatch does not wait for readiness and one seat's refusal does not strand the others.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/autostart*.go`.

**Validation**

- [ ] TestAutostartEndpointWait covers a late controller and timeout without real sleeps or a new polling framework.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T039 – Implement each reconciliation table row with hold first

**Purpose**

Implement each reconciliation table row with hold first within WP08's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Use WP04's shared decision: any hold leaves; vacant/never-joined new; vacant away/gone/rule-retired resume; starting/ready/uncertain with live process leave. Completed journal with old boot or verified absent same-boot process reports absent+completed+stop:true with pins, then rereads seat and reapplies the table (new for never joined, resume for joined). Missing/outstanding journal or unknown probe leaves/raises a question; removed/revoked session leaves the seat alone and its session_lost question asks the operator; only the explicit WP11 restart path creates a fresh conversation. Retired/unmarked/wrong-machine seats are not started. (Amended 2026-12-22, lead ruling m-0tu18oufish3f7eoh9t8wz3bvm: WP04's shared decision refuses the explicit stop when the bound session is live or its state is unknown; it reports absent+completed+stop:true only when the session is known not live, no session is bound, or a boot-id change proves absence. A live session with the process reading absent, for example a vanished tmux socket, leaves the seat and raises the operator question naming `session stop --seat S --launch L --epoch E`, with the warning to check the terminal first.)
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/cli/autostart*.go`.

**Validation**

- [ ] Quickstart 14 owner: TestAutostartReconcileTable has one named subcase per AD-6 row, including hold in starting/uncertain, quick reboot/current lease, missing journal, launcher crash, stop/reread new versus resume and removed session left alone.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T040 – Prove native survival and hand in rollout instructions

**Purpose**

Prove native survival and hand in rollout instructions within WP08's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Before claiming autostart complete obtain M1 Linux lingering/reboot and M4 macOS logout/login evidence: seat survives runner exit, unit stop, disable and a rerun leaves it alone. Include requested-only seat/no-alert control and remote list in M1. Reuse WP09/WP10 outputs after consolidation, recording run/version evidence in hand-in rather than adding host units or scripts to the repo.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/service/**`, `internal/install/autostart_test.go`, `internal/cli/autostart_test.go`.

**Validation**

- [ ] M1/M4 owner is WP08; WP12 checks evidence exists. Unit goldens cannot replace native survival checks.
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
- Quickstart ownership here is exactly rows 13, 14. Aggregate evidence elsewhere does not create another owner.
- M1/M4 need native Linux/macOS survival observations, not unit goldens.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 13 — sole owner WP08:** TestAutostartUnitRendering; TestAutostartKindControllerRatchet passes all clauses and controls of that row.
- [ ] **Quickstart 14 — sole owner WP08:** TestAutostartReconcileTable; TestAutostartEndpointWait passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 420 planned added non-test Go lines, with allowance 504 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.

## Risks

- Service manager process-group teardown can kill detached seats despite a passing unit rendering test. Missing/outstanding journals and unknown probes cannot justify release.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Apply the AD-6 state/hold/dispatch/boot/process table through the shared start decision, rereading after pinned stop; never infer readiness or wait for it.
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
