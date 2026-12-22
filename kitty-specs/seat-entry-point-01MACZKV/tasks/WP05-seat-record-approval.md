---
work_package_id: WP05
title: "Seat records, IssueSeatGrant and conversation uniqueness"
dependencies: [WP01, WP02, WP04]
requirement_refs: [FR-001, FR-003, FR-004, FR-013, C-004, C-005, NFR-003]
planning_base_branch: feat/seat-entry-point
merge_target_branch: feat/seat-entry-point
branch_strategy: Planning artifacts for this mission were generated on feat/seat-entry-point. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-entry-point unless the human explicitly redirects the landing branch.
subtasks: [T021, T022, T023, T024, T025]
phase: Phase 2 — Store, launch and provisioning
agent: claude
history:
- at: '2026-12-21T20:15:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: ["internal/membership/seat_grant_test.go","internal/membership/conversation_unique_test.go","internal/governance/seat_grant.go","internal/governance/seat_grant_test.go","internal/api/seat_entry_wiring.go","internal/membership/seats_test.go","internal/membership/seat_start_test.go"]
execution_mode: code_change
model: ''
owned_files: ["internal/membership/seats.go","internal/membership/seat_start.go","internal/membership/intents.go","internal/membership/api.go","internal/membership/join.go","internal/membership/seat_evidence.go","internal/membership/seats_test.go","internal/membership/seat_start_test.go","internal/membership/seat_grant_test.go","internal/membership/conversation_unique_test.go","internal/governance/api.go","internal/governance/seat_grant*.go","internal/api/wire.go","internal/api/seat_routes_test.go","internal/api/seat_entry_wiring.go"]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – Seat records, IssueSeatGrant and conversation uniqueness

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

- [ ] Seat records, IssueSeatGrant and conversation uniqueness is implemented against the frozen contract, with the concrete outcomes below.
- [ ] FR-001, FR-003, FR-004, FR-013, C-004, C-005, NFR-003 have evidence at the owning layer, without duplicate tests.
- [ ] Automated quickstart rows 6 pass in the tests assigned in Definition of Done.
- [ ] The R-17 allocation is 380 added non-test Go lines (456 with 20% allowance), or a justified overrun is recorded.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `spec.md` (including dated amendments), `plan.md` (AD-1..AD-13, Directive 6, IC-01..IC-11), `research.md` (especially R-14..R-18), `data-model.md`, `contracts/contract-deltas.md` (C-1..C-17) and `quickstart.md`.
- The authoritative decomposition is `kitty-specs/seat-entry-point-01MACZKV/tasks.md`. Keep its subtask boundaries, dependencies and exclusive file ownership. The planner validates/finalizes these prompts before runtime execution.
- Use Go 1.27.4 and the standard library only. Reuse existing packages, owner APIs and harnesses. Git and tmux are external product tools where the plan requires them, not new Go dependencies.
- R-16/R-17/R-18 dispositions and plan amendments supersede older research proposals: no launch_mode field, proof-free binding, seat:<id> grant or pre-clone-only final seat write. R-18 fixes were folded without another review round; their named regression checks are mandatory.
- IC-05; AD-1/AD-3/AD-4/AD-10; C-1..C-4. Allocation: membership 270 of 400 plus governance grant 110. WP02 owns membership/shapes.go and governance/shapes.go declarations; WP11 alone owns seat_join.go (including resumeSeat). Keep the configured conversation immutable through configure/save/reservation guards here; WP11 completes bindSeat's explicit equality guard in its file. Do not change B's continuity/away logic in join.go: only add the narrow IssueSeatGrant call on the new launch-bound intent path, after rebasing on B's merged implementation. External dependency: mission B's session/resume contract; no alternate C resume implementation.
- **Mission B's seam, 2026-12-21** (research.md R-19). `seatSlot(reclaim=true)` subtracts only occupancy actually held: a rule-retired session has already released its slot, and an away session still holds its own.
- **Amendment, 2026-12-21** (lead ruling, 2026-12-21, m-hwm3znt7ftwogezw8l6ibx7nni). WP05 makes the one-time contract edit: `seat_view` gains `session_retirement {cause, at}` from mission B's record, with the schema mirrors, pins and a D110 note. It serves the field to operator-authorized readers and switches WP04's single start-decision point (`internal/cli/start_decision.go`) to read it. That is its one permitted edit to WP04's files. Add the vectors: a rule-retired session past the window starts fresh; a deliberately removed session is left alone with the seat questions command.
  - Reuse mission B's `session_retirement` $def (B WP01, ec2c8af7), don't duplicate it: null or {cause: rule|deliberate, at}. Per B (m-gy12pydc5jr5fmh8v8srkfh4um), format-4 retired rows migrate as deliberate (A-5), base revocation turns rule into deliberate, and a resume clears the field to null. A null retirement on a retired session is read as deliberate (leave the seat).
- **Directive 6:** Enforce operator-only configuration, transactional conversation ownership and seat-scoped ordinary grant issuance; phase remains a derived name.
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
spec-kitty agent action implement WP05 --agent claude --mission seat-entry-point-01MACZKV
```

## Subtasks & Detailed Guidance

### Subtask T021 – Configure persisted fields and derive phases

**Purpose**

Configure persisted fields and derive phases within WP05's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Extend seat.configure for autostart, role_approval flag, operator_profile and conversation_ref. Stamp by from authenticated operator credential id and at from the server clock; clear approval on project/role change. Reject autostart on non-terminal with usage_invalid, bound conversation changes with state_conflict. Use runtime fields supplied by WP02; derive requested/launched/enrolled without storing phase. Add a narrow read helper for WP09/WP10 projections. Reuse the existing configureHostedReport-style narrow package hook pattern for the concrete question/menu op and projection registration that WP10 supplies; do not create placeholder commands or another state store.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seats.go`, `internal/membership/seats_test.go`, `internal/membership/api.go`.

**Validation**

- [ ] TestSeatConfigureApprovalAndFields checks no session principal can stamp approval and phase does not add a stored state.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T022 – Reserve only the recorded unique conversation

**Purpose**

Reserve only the recorded unique conversation within WP05's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Check conversation_ref against other non-retired seats and outstanding reservations in configure and again in startSeat's transaction. Adoption may refer to an existing session; a normal new seat may not. start --new uses the never-joined recorded conversation, refuses joined conversation state_conflict, and never silently replaces it. Preserve/validate equality in save/bind preconditions until WP11's explicit bind guard lands.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seats.go`, `internal/membership/seat_start.go`, `internal/membership/conversation_unique_test.go`.

**Validation**

- [ ] TestConversationUniqueAtConfigureAndReserve includes competing configure/reserve transactions, joined-new refusal and a legitimate adoption.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T023 – Issue a governance-owned ordinary seat grant

**Purpose**

Issue a governance-owned ordinary seat grant within WP05's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Add governance IssueSeatGrant in seat_grant.go with narrow dependency wiring in governance/api.go, membership/api.go and api/wire.go. In the current transaction validate seat/project/role, reservation launch id, conversation and stored role_approval before writing an approved intent-bound p-… grant. approved_by = role_approval.by; basis = {seat, launch_id, approved_at}. Reuse existing grant owner/storage and consumption rules.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/governance/seat_grant*.go`, `internal/governance/api.go`, `internal/membership/api.go`, `internal/api/wire.go`.

**Validation**

- [ ] TestIssueSeatGrantBasisAndAuthority rejects wrong seat/role/launch/conversation and verifies top-level approved_by and normal grant reference.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T024 – Use seat approval only on the permitted launch-bound joins

**Purpose**

Use seat approval only on the permitted launch-bound joins within WP05's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Lift the startSeat role-approval refusal only for a matching recorded approval. On the new intent admission path call IssueSeatGrant and store its returned reference; leave join-intent shape and acknowledge.go consumption unchanged. Apply only to new joins and in-window resumes, explicitly excluding B's past-window operator approval intent. No proof-free binding or forged approval reference.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seat_start.go`, `internal/membership/intents.go`, `internal/membership/join.go`, `internal/membership/seat_grant_test.go`.

**Validation**

- [ ] Quickstart 6 owner: TestSeatRoleApprovalGrant includes successful ordinary grant, no-approval positive control, and a grant issued for a fresh conversation recorded after the window.
- [ ] The changed surface matches its WP01 schema, catalogue and vector, including a meaningful refusal/control case where applicable.

**Edge cases / notes**

- Keep one owning test per behaviour. Use deterministic clocks/interruption hooks for normal-use failures; do not introduce retries or machinery for rare cases.
- A shared-file correction goes back to its named owner; this subtask does not expand `owned_files`.

### Subtask T025 – Enforce server launch pins and return complete seat views

**Purpose**

Enforce server launch pins and return complete seat views within WP05's contract and owner boundary.

**Steps**

1. Read the named existing seam and its WP01 contract/vector before changing behaviour.
2. Validate optional expected launch/epoch on seat.start resume and session.stop before mutation, returning state_conflict for stale pins; preserve the current explicit-stop evidence path. Accept the optional top-level `launch_id` and `hold_epoch` members of the seat.start request; until this lands, the closed request shape refuses every pinned start with `request_invalid`/`unknown_member`. A `hold_epoch` without `launch_id` is an epoch-only fence: inside the reservation transaction, refuse `state_conflict` unless the seat is vacant at that hold epoch. Test this against the real server (lead ruling, 2026-12-22, m-rmfn07trkg87jtos3naq4np1sl). Expose autostart/profile/phase/session-state inputs through membership's read API for later list/questions consumers; do not add a second store or broaden session read authority. Prepare the direct seat-alert/status owner adapters and concrete registration call sites in api/wire.go for WP09/WP10, using the current owner hook pattern so each WP compiles before later implementations register. These few integration lines count in this WP; no generic registry framework.
3. Run the owning checks below on the implementation host; record exact outcomes and any dependency not yet consolidated.

**Files**

- `internal/membership/seat_start.go`, `internal/membership/seat_evidence.go`, `internal/membership/seats.go`, `internal/api/seat_routes_test.go`.

**Validation**

- [ ] TestPinnedSeatMutation checks stale/current pins; WP10 owns the end-to-end question command stale-stop check. Contract vectors run against both layers after consolidation.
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
- Quickstart ownership here is exactly rows 6. Aggregate evidence elsewhere does not create another owner.
- Native manual evidence is assigned in tasks.md; do not replace it with a fake-provider pass.

## Definition of Done

- [ ] Every listed subtask and Objective check has implementation and verification evidence.
- [ ] Relevant contract vectors pass; schemas, catalogue, embedded/golden mirrors and freeze pins agree. Unconsolidated downstream behaviour vectors, if any, are explicitly named with owner and remain incomplete acceptance until they pass.
- [ ] **Quickstart 6 — sole owner WP05:** TestSeatRoleApprovalGrant passes all clauses and controls of that row.
- [ ] Authority and identity controls remain intact: no agent self-approval, no unverified launch release, no second resume implementation.
- [ ] **Lean audit before the PR:** remove untested/non-normal-use machinery; no machinery for rare cases. Record any retained limitation and test/size overrun with its reason.
- [ ] **R-17 size:** at most 380 planned added non-test Go lines, with allowance 456 (+20%), or a recorded justified overrun under NFR-003. Count shared component lines once; use tasks.md's allocation ledger.
- [ ] No unrelated refactor, new dependency, compatibility reader, host script or ownership overlap.
- [ ] Hand-in records exact checks, failures, late integration results, limitations and review subject; missing native/manual evidence stays incomplete.
- [ ] Judgment review is by a distinct model at the author's tier or higher, preferably cross-vendor (Codex for Claude implementation). A cheaper model does not count; if unavailable park and inform the lead.
- [ ] **Format-6 seat members (lead ruling, 2026-12-22, m-dxkq1w0rrl9wjrql457me311ee):** WP05 writes `autostart`, `role_approval` and `operator_profile` on every seat it writes. One-time grant: the stored seat schema's root (WP01's file) requires them; the live-shape exception for those three `Required` flags is removed from `TestFrozenCurrentFormatMatchesLiveFamilies` and `internal/membership/shapes.go`; the stored seat bodies in the vectors are updated. Acceptance: **exception removed**. Add a test that fails while the exception is still listed.
- [ ] **entry-format-six (lead ruling, 2026-12-22, m-uah7qj89nzea85g2y0gvkhpzfj):** public `seat.status` reports `autostart`, `role_approval` and `operator_profile`. WP05 extends TestFormat6MigrateReopenRestore/migrate to assert `false`, `null` and `null` through seat.status, turns `entry-format-six` on (removes it from `parkedSliceFourVectors`, drops the note) and regenerates pins.
- [ ] **Hosted exemption from WP04 F1 (lead ruling, 2026-12-22, m-yqiipxlhdx20lrcjo37b47t4uf):** when seat.status serves `session_state`, remove `&& !view.hosted()` from the unknown-history refusal in `internal/cli/start_decision.go` (one-time edit in WP04's file), so no seat defaults an implicit start to new when its history is unknown. Add a test that fails while the exemption is still there. Acceptance: **exemption removed**.
- [ ] **Narrow WP04's fail-safe stop rule (lead ruling, 2026-12-22, m-w0j6s0gvzpqstegtox7la5g0l0):** once seat views serve `session_state`, start's completed-and-absent case sends the explicit stop when the bound session is known not live (for example `away` or `gone`), and still refuses when it is `idle` or `working`. Add a test that a ready seat with a lapsed lease and a served non-live state is released without the operator running seat status.
- [ ] **T025 must-fixes, blocking WP05 approval (lead ruling, 2026-12-22, m-sctk3mp9fdeabejfta9ahz7120).** Each needs a test against the real server that fails first:
  1. An unwitnessed explicit stop carries the expected binding: the bound session the CLI decided on, or none. The server refuses `state_conflict` if the binding changed by commit. The attended launcher's witnessed foreground-exit stop keeps its current-lease bypass. This closes D110 limit (h).
  2. On an unwitnessed report, seat status on an `uncertain` seat must not release a seat whose bound session's lease is still current.
  3. A served `idle` session state gets no stop (reviewer-renata K3).

## Risks

- A grant that bypasses governance, uses seat:<id> as an approval reference, trusts supplied operator identity or extends to another seat's conversation breaks authority. Conversation uniqueness must be checked within the same transaction as configure and reservation.
- Triage findings as likely, plausible or rare under the posture. Data loss, secret exposure and authority failures remain blockers; rare internal faults get one limitation line.
- A contract checkpoint or platform gap must be reported honestly; do not substitute an inferred pass or silently weaken a required behaviour.

## Reviewer Guidance

- Verify requirements, exact exclusive ownership, dependencies and the latest R-16..R-18 dispositions against tasks.md and the source inputs.
- Trace each claimed quickstart row to its sole owning test/vector and observed result, including controls. New names in this prompt must resolve to actual tests in the hand-in.
- Check Directive 6: Enforce operator-only configuration, transactional conversation ownership and seat-scoped ordinary grant issuance; phase remains a derived name.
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
