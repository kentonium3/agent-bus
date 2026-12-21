---
work_package_id: WP01
title: Contracts for every changed surface (IC-01..IC-10, contract side)
dependencies: []
requirement_refs:
- NFR-003
- C-002
planning_base_branch: feat/seat-lifecycle-defects
merge_target_branch: feat/seat-lifecycle-defects
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-defects. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-defects unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-defects-01MAAT2P
base_commit: df70f3bd7b67ca772b5457d7bdba24c8f3332b93
created_at: '2026-12-21T00:11:49.890313+00:00'
subtasks: [T001, T002, T003, T004, T005, T006, T007]
phase: Phase 1 — Contracts first
agent: claude
history:
- at: '2026-12-20T23:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [docs/design/slice-1-contracts/**, internal/contract/**, internal/contracttest/gates/testdata/**, internal/contracttest/run/**, internal/wake/tools.go, internal/wake/tools_test.go, internal/wake/testdata/tool-schema-bundles.json]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Contracts for every changed surface (IC-01..IC-10, contract side)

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

- [ ] All K-1..K-13 schema, catalogue, vector and freeze changes exist before their implementation (C-002, NFR-003).
- [ ] The contract validator and gate tests pass; expected behaviour failures are listed by vector ID and downstream WP (NFR-003).
- [ ] Project approval still binds expiry; program receiving and participant contracts are distinct (FR-001, FR-003, FR-005).
- [ ] Warnings, terminal output, workspace refusals, continuity and timer refresh have closed, explicit shapes (FR-004, FR-006, FR-007, FR-008).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-defects-01MAAT2P/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Later decisions in plan.md and research.md R-11/R-12 supersede the earlier marker-digest and workspace-precedence drafts in R-2/R-6.
- Implementation uses Go 1.27.4 and the standard library. No new dependency or compatibility reader.
- Use temporary fixtures and generic references. Never print credentials, launch proofs or confirmation handles in diagnostic evidence.
- AD-1..AD-10 govern this contracts-first WP; K-1..K-13 are its checklist. Include K-10's skill rule even though WP09 owns the shipped text.
- Digest pins: `internal/governance/digest.go:10`, `internal/governance/publish.go:89`, `docs/design/slice-1-contracts/surfaces.md:492` and `docs/design/slice-1-contracts/surfaces.md:645`.
- Store layers: `internal/membership/shapes.go:117`, `docs/design/slice-1-contracts/schemas/store/membership-acknowledgements.schema.json:63`, `internal/storage/migration.go:224`, `internal/storage/store.go:144`.
- Warning and MCP mirrors: `internal/contract/envelope.go:13`, `internal/contract/envelope.go:42`, `internal/wake/tools.go:519`, `internal/wake/tools_test.go:64`.
- Workspace and terminal surfaces: `docs/design/slice-1-contracts/surfaces.md:1878`, `docs/design/slice-1-contracts/surfaces.md:2085`; confirmation freeze at `docs/design/slice-1-contracts/freeze.md:340`.
- The contract size budget counts Go source under `internal/contract`; prefer the existing representations and minimal vectors.
- **Other owners:** WP02 owns digest implementation; WP03 owns migration and runtime stored shapes; WP04/WP05 own messaging and roster; WP06 owns membership and pipeline; WP07 owns supervisor state; WP08 owns attach/CLI reminders; WP09 owns launch/skills; WP10 owns general docs. Do not edit their files to make a future behaviour vector pass.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP01 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-defects`.
- Merge target: `feat/seat-lifecycle-defects`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP01 --agent claude --mission seat-lifecycle-defects-01MAAT2P
```

## Subtasks & Detailed Guidance

### Subtask T001 – Digest and republish contracts (K-1)

**Purpose**

Pin the timer-free acknowledgement formula and unchanged approval formula (FR-001, SC-001; AD-1/AD-2, K-1).

**Steps**

1. Locate D9/D39, `gov-export-v1-digest` and `gov-republish` in the owned contract tree; identify the existing role-digest assertions.
2. Update digest prose in `surfaces.md` so only role and effective digests omit the whole `expiry` object; keep project approval inputs unchanged.
3. Add a minimal timer-only republish vector with equal acknowledgement digests and zero `instruction_changed` notices.
4. Pair it with an instruction-text change using the same fixture: acknowledgement digest differs and exactly one notice is delivered.
5. Regenerate affected pinned role-digest values using the existing vector mechanism; retain project-digest assertions.
6. Index each changed vector in `contract-tests.md` and associate deliberately red behaviour with WP02.

**Files**

- `docs/design/slice-1-contracts/**` (digest prose, existing vector files, `contract-tests.md`).

**Validation**

- [ ] Timer-only and instruction-changing publishes have different expected outcomes.
- [ ] Operator approval still covers expiry.
- [ ] Effective role digest retains role/exception content.
- [ ] Every changed vector outcome is named for the freeze log.

**Edge cases / notes**

- Do not remove limit, capacity or needs_approval from acknowledgement input.
- Program digest is already timer-free; WP02 adds its ratchet without changing the formula.

### Subtask T002 – Store format 4 and migration contracts (K-2)

**Purpose**

Specify format 4 without introducing an invalid digest form (FR-001, NFR-002; AD-3, K-2, B1).

**Steps**

1. Read the acknowledgement store schema and compare its digest constraints with the runtime shape cited in Context.
2. Document the adjacent offline 3 → 4 transform: keep project digest, set state stale and clear notified_digest only in a shape-valid way.
3. Keep program acknowledgement records and unrelated families unchanged; require idempotence.
4. Pin migration-target and documented shape expectations; coordinate the runtime shape work with WP03 rather than editing its file.
5. Specify migrate → strict reopen → roster → snapshot/restore → acknowledge coverage and the corrupt-record `record_corrupt` negative.
6. Add the cutover-with-outstanding-deliveries expectation to contract tests and identify WP03 as execution owner.

**Files**

- `docs/design/slice-1-contracts/**` (store schema, migration vectors and contract-test index).

**Validation**

- [ ] No literal marker or new digest value form is allowed.
- [ ] Source/target/runtime constraints are explicitly compared.
- [ ] Strict reopen is a required assertion.
- [ ] Program acknowledgements and outstanding deliveries are preserved.

**Edge cases / notes**

- R-11 B1 supersedes the earlier R-2 marker-digest draft.
- Do not add a dual reader or depend on live authenticated inputs during migration.

### Subtask T003 – Standing, assignee, roster and continuity contracts (K-3, K-4, K-11, K-12)

**Purpose**

Pin advisory project standing across caller, assignee, roster and continuity surfaces (FR-002, FR-005; AD-4, K-3/K-4/K-11/K-12).

**Steps**

1. Locate D4, D17 and D34 plus existing stale-caller, stale-assignee and continuity vectors in the owned tree.
2. Flip project stale-caller outcomes for send, reply, assign, begin, finish, defer and replay to successful operation.
3. Add optional informational `notes` to the included-candidate shape in the common schema and update referencing response schemas.
4. Remove `acknowledgement_not_current` from exclusion reasons while retaining it as an informational candidate note.
5. Locate the exact freeze row pinning continuity wait, starting from D17/D34; specify resume while the stored acknowledgement stays stale.
6. Rewrite gated-write and standing prose to retain initial enrolment acknowledgement and current-policy authority checks.

**Files**

- `docs/design/slice-1-contracts/**` (common and roster/assignment schemas, standing prose, vectors, freeze rows).

**Validation**

- [ ] All six writes and relevant replay paths are represented.
- [ ] Candidate notes are allowed by closed schemas.
- [ ] Continuity success never implies acknowledging new instructions.
- [ ] Unrelated grant, lease and admission refusals remain pinned.

**Edge cases / notes**

- WP04 implements caller/roster; WP06 implements server continuity; WP07 implements client continuity.
- K-3's success-plus-warning description does not extend AD-6 beyond successful session-authenticated reads; pin reminders on the paired reads.

### Subtask T004 – Program access contracts (K-5)

**Purpose**

Separate program recipient visibility from active participation (FR-003, FR-005; AD-5, K-5).

**Steps**

1. Locate D84/D85, D41/D64 and the `msg-program-access`/`msg-program-inbox` vectors.
2. Specify admitted recipient as live lease plus admission, with no project or program acknowledgement condition.
3. Specify participant as admitted recipient plus current program acknowledgement for the caller of send, reply and history.
4. Add delivery/list/read/ack cases for messages sent after staleness via direct, qualified-role and broadcast addressing.
5. Pin remaining `acknowledgement_required` data as `stale: [{session, role, scope}]` and require the same party in the message. *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)*
6. Pin reply target concealment, the caller's own refusal exception and program-change notices to stale-project recipients.

**Files**

- `docs/design/slice-1-contracts/**` (program schemas, catalogue result data, vectors and freeze rows).

**Validation**

- [ ] Receiving is visible after the recipient becomes stale.
- [ ] Program sending/history still require current program acknowledgement.
- [ ] Reply to a stale original author succeeds for a current caller.
- [ ] Project standing is absent from both predicates.

**Edge cases / notes**

- The lead kept AD-5 and program scope in R-12 rulings 4/5.
- Do not turn inaccessible-parent failures into a side channel; preserve target concealment.

### Subtask T005 – Warning, session status and timer-refresh contracts (K-6, K-13)

**Purpose**

Freeze fixed warnings, per-scope status and operational expiry refresh (FR-001, FR-004; AD-6/AD-10, K-6/K-13).

**Steps**

1. Add catalogued `acknowledgement_stale` with fixed text: "Some of your instructions changed. Run agent-bus session status to see which to inspect and acknowledge."
2. Add `stale_acknowledgements: [{scope, next_step}]` to session status with exact inspect commands and an empty-current control.
3. Keep warning envelopes restricted to code/message; put scope details in status data rather than variable warning messages.
4. Extend heartbeat/session.refresh and continuity response schemas to carry current `expiry` without an acknowledgement.
5. Add timer-only publish → heartbeat and timer-only publish → continuity vectors, retaining acknowledgement standing and checking refreshed timers.
6. Specify wake notification reminder lines derived from status and document each implementation owner in the test index.

**Files**

- `docs/design/slice-1-contracts/**` (catalogue, status/refresh/continuity schemas, vectors and surface prose).

**Validation**

- [ ] Warning text is fixed and catalogued.
- [ ] Each stale scope has an exact next-step command.
- [ ] Both response paths carry expiry.
- [ ] No acknowledgement is needed for refreshed timers.

**Edge cases / notes**

- WP06 serves the warning/status/expiry; WP07 applies expiry; WP08 renders and forwards reminders.
- B2 covers running clients that never rejoin as well as continuity clients.

### Subtask T006 – Attach terminal, launch print and confirm-prompt contracts (K-7, K-8, K-9)

**Purpose**

Pin terminal attach output, workspace choice and one-prompt confirmation (FR-006/FR-007/FR-008; AD-7/AD-8/AD-9, K-7/K-8/K-9).

**Steps**

1. Extend attach surface prose and the existing channel payload definition with one final refusal containing code, message and next_step before exit 2.
2. Pin stderr to `agent-bus: <code>: <message> Next: <next_step>` and a bounded handshake wait.
3. Amend D83 and launch vectors: authoritative bus workspace, explicit mismatch refusal, local record only on the allowed branches, never current directory. *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*
4. Add optional wake-config workspace and catalogue workspace_unknown, workspace_missing, workspace_mismatch and workspace_unverified. *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*
5. Amend D93: first check prompts once; deadlines/rejoins do not prompt; matching answer confirms; wrong/late answers retain existing behaviour.
6. Document server launch challenge refresh after every binding independently from local channel confirmation.

**Files**

- `docs/design/slice-1-contracts/**` (launch/wake schemas, catalogue, attach metadata, D83/D93 and related vectors).

**Validation**

- [ ] Terminal output contains all three refusal fields.
- [ ] Workspace failure prints no launch line.
- [ ] Unavailable lookup is distinguished from a successful no-seat result.
- [ ] Deadline and rejoin transitions cannot emit a second prompt.

**Edge cases / notes**

- R-12 accepts AD-8 as revised in plan.md, not R-6's earlier explicit-first draft.
- Real Claude rendering remains WP10's manual acceptance; vectors cannot prove provider UI rendering.

### Subtask T007 – Code constants, MCP schema mirror, freeze change log and gate pins

**Purpose**

Make the executable contract mirrors and freeze gates agree with the published changes (C-002, NFR-003; all K-rows).

**Steps**

1. Locate existing warning/refusal constants and registries under `internal/contract`; add only the catalogued codes this mission needs.
2. Update the session-status MCP schema mirror in `internal/wake/tools.go` to match K-6 exactly.
3. Regenerate `internal/wake/testdata/tool-schema-bundles.json` using the mechanism located in `internal/wake/tools_test.go`; do not handcraft mirror hashes.
4. Add a freeze change-log entry naming every changed surface, breaking vector outcome and affected freeze row from T001..T006.
5. Update the required gate testdata pins through the repository's existing mechanism; extend `internal/contracttest/run` only for a concrete missing vector action.
6. Run validator, gates and owned mirror tests; record exact expected behaviour-red IDs and downstream owners before hand-in.

**Files**

- `internal/contract/**`, `internal/contracttest/gates/testdata/**`, `internal/contracttest/run/**`, `internal/wake/tools.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json`, `docs/design/slice-1-contracts/**`.

**Validation**

- [ ] Catalogue and code constants agree.
- [ ] MCP schema and golden agree.
- [ ] Validator and gate tests pass.
- [ ] Only named unimplemented behaviour vectors remain red.

**Edge cases / notes**

- Every test names the risk it guards; avoid speculative harness extensions.
- If a size-gate edit outside owned files is necessary, use the explicit out-of-map recording rule.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- Contracts and vectors define the surface first (P2). Do not duplicate shape checks in several packages.
- Budget layers before coding: schema validation and catalogue checks; minimal black-box vectors; freeze gates and MCP golden comparison.
- Quickstart rows proved here: all automated quickstart rows receive contract coverage or an explicit owning implementation test; the manual attach row remains WP10 acceptance.
- Use deterministic clocks and controlled fake responses for timers and interleavings. Do not add retries to hide failures.
- Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `go test -count=1 ./internal/contracttest/gates ./internal/wake` for the owned mirrors.
- Run `go test -count=1 ./internal/contracttest/run`; separate malformed vectors from deliberate behaviour reds. Record exact red IDs and expected owners, not a blanket waiver.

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

- A stale marker digest would violate stored SHA-256 shapes: B1 requires valid existing digests and agreement across all shape layers.
- An acknowledgement-free digest with no timer response would strand clients: K-13 must define both heartbeat and continuity expiry.
- Changing vector outcomes is a breaking change; name each affected freeze row instead of silently replacing expectations.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Counted reviewer: Codex `gpt-6.2-astra`, on the implementing host (research.md R-12 ruling 6).

- Check the requirement evidence and exact owned-file boundary against tasks.md.
- Check base-failure evidence for every reproduce-first case; passing only after the fix is insufficient.
- Check current-policy grants, admission and credential boundaries remain enforced where relevant.
- Trace every K-row to an edited schema, catalogue entry, vector, freeze/prose row or explicit downstream owning test.
- Check D4, D9, D17, D34, D39, D41, D64, D83, D84, D85 and D93 pins named in contract-deltas.md; locate any additional continuity row rather than inventing an ID.
- Check B1's valid-digest contract and B2's two timer response contracts are explicit for WP03, WP06 and WP07.
- Verify only documented downstream behaviours are red; schema, catalogue, gate and MCP mirror failures are not expected reds.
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
