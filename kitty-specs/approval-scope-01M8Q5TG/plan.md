# Implementation Plan: Scoped join approvals and approval re-evaluation

**Branch**: `kitty/mission-approval-scope-01M8Q5TG` → target `fix/approval-scope` → PR to `main` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #31 R2-1 and R1-22; lead rulings 2026-11-30 (19:36Z, 19:44Z, 21:28Z, 21:29Z); worker B's handover `~/agent-notes/agent-bus-go-p5/gs/HANDOVER-S2-S3.md` and post-plan answer `postplan.answer.md` (findings 1, 2, 3, 7 are this mission's). The mission is created on main 9637d86; the target and mission branches merge main after #55 (S1) before tasks (C-003). File:line references below are from main 9637d86 and are re-checked after the merge.

## Summary

Intent approvals gain an optional scope (project and role) with exactly two accepted forms (legacy unscoped, scoped); new approvals are scoped; mint and `unchanged` require a full scoped match; replacement is atomic with one approval per intent; legacy approvals never mint and send their intent back to `awaiting_approval`. Re-presentation of a changed policy re-evaluates approval for fresh mints at every entry point. Contract text, the store schema, a freeze row and two frozen vector steps record it. No store format bump.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`), standard library.
**Primary Dependencies**: none added.
**Storage**: bbolt, format 2 unchanged (ruling (ii)); `governance/approvals` record schema_version 1 widened by one optional member.
**Testing**: `go test ./...`, vet (linux, darwin, windows), gofmt, hygiene, `contract-test validate` (slice-1, slice-5), managed vectorgates `--select all-ci --require-zero-gaps` (slice-1, slice-5), `TestSizeGate`, the frozen-field and freeze gates.
**Target Platform**: Linux, macOS, Windows.
**Project Type**: single Go module.
**Performance Goals**: no measurable change (one approval scan per decision, as today).
**Constraints**: C-001..C-005; contract gate 1,150 (row carried in WP01, reason "lead recalibration 2026-11-30"); membership 3,083/3,200, governance 1,217/1,600, storage 2,597/2,600 at 9637d86 (re-measured after #55).
**Scale/Scope**: 2 WPs; about 8-10 new vectors plus 2 amended frozen steps.

## Charter Check

| Rule | How met |
|---|---|
| P2 Contracts first | Schema, shape, surfaces text, freeze row and vectors land with the code in the same PR (WP01 owns the contract package). |
| P3 One writer | Approvals stay governance's; intents and their state machine stay membership's; cross-owner effects use existing owner interfaces in one transaction. |
| P4 Explicit state machines | The join-intent transitions added (awaiting_acknowledgement → awaiting_approval on re-evaluation and on legacy; awaiting_approval → awaiting_acknowledgement when approval is no longer needed) are written into the surfaces text. |
| P11 Least privilege | No mint for an unapproved scope; scope never inferred (C-002). |
| P15 Fix forward | No format bump by ruling; snapshot restore is the rollback; stated in the freeze row and upgrade note. |
| Lean rule | R2-1 and R1-22 only. |

No violation.

## Engineering Alignment (ruled)

1. **Store and runtime shape** (WP01):
   - `schemas/store/governance-approvals.schema.json`: add `role` (common slug); for `kind: intent`, allow exactly {neither project nor role} or {both}; keep `base` and `workspace_ref` forbidden on intent records; workspace_mapping unchanged (role forbidden there).
   - `internal/governance/shapes.go` `approvalShape`: same rules (half-scoped → `invalid`); `approvalRecord` gains `Project`, `Role` (omitempty).
   - `internal/core/types.go` `ApprovalView`: `Project`, `Role`; the governance projection (`policies.go` ~93) fills them.
   - `internal/buildgate/gates_test.go`: contract row 1,100 → 1,150 with the lead's reason.
2. **Approve names the role (B1, ruling (a))**: the `project.configure` approve request gains a required expected `role` for intent approval (HTTP and CLI request schemas, the CLI command, the displayed approve choice templates in `internal/membership/choices.go`). The handler, inside its transaction, refuses with `state_conflict` before replacing anything when the intent's current role (or project) differs from the request. A role-less request (legacy client) is refused for granting (it may still trigger legacy recovery, item 4). Tests: a stale approve for X after the intent moved to Y in the same project leaves X's approval and Y's waiting state intact.
3. **Full match and atomic replacement (B2)**: membership owns the full-match decision (it holds the intent's approval reference; `IntentView` does not expose it) via a membership method called by governance in the same transaction, or governance gets private access to the reference — the implementer picks the one that keeps ownership clean and reports it. Replacement: collect every `kind=intent` approval row bound to the intent, delete them, write the scoped row, move the intent's approval pointer, all in one transaction; workspace-mapping rows sharing `bound_to` are preserved; a failed replacement leaves X and its pointer intact. `unchanged` requires the pointer's id, intent, state approved, project and role to match the request. `ApproveIntent`'s early return for any non-nil reference is removed for the mismatch and legacy cases. The mint consumes only the verified id.
4. **Legacy recovery (B3; round 2: approve replaces directly)**: for a mapped fresh intent awaiting acknowledgement whose CURRENT role requires approval and whose approval is legacy (unscoped) or mismatched, the agent-side first contact — a valid acknowledgement or a scoped join read (including with an unchanged digest) — commits `awaiting_approval`, clears `presented_digest`, and returns the operator/wait recovery choices. An operator approve naming the intent's current project and role is itself the informed decision: it replaces the legacy or mismatched row directly and atomically with a scoped row (no demotion, no `choice_required` on approve, so a lost reply and `--attempt` replay cannot grant without a decision; a duplicate delivery is idempotent). Stored role-less choices on upgraded waiting intents are refreshed at the pending join read, the premature-acknowledgement refusal and the stale-menu refusal. An `awaiting_approval` legacy intent accepts a fresh scoped approval despite the old row; an `offered` intent keeps its offer and old row until acceptance or decline; an unmapped legacy intent resolves its workspace first. When `needs_approval` drops (item 6), or a re-offer goes to an optional role, a legacy or unrelated reference is ignored (not consumed) and acknowledgement can mint on policy alone. Cross-project mismatch keeps the existing `not_found`; a same-project role mismatch is `state_conflict`.
5. **Mint guard and unchanged (B4)**: a fresh mint for an approval-required role requires the full match; otherwise no session, no consumption, and the recovery state of item 4. Proven independently with a mapped fresh intent, a current presented digest, an open slot and a grant whose only defect is its scope. A handler-level `unchanged` table uses the correct request project and role, a fresh retry key and one stored mismatch per case (pointer id, bound intent, approval state, project, role) plus a full-match control; only the control answers `unchanged`. An optional-role scope mints on policy alone and leaves an unrelated approval unconsumed.
6. **Re-evaluation (R1-22)**: the fresh-mint decision `needsApproval` runs at every entry point that re-presents a policy for a fresh mint: `prepareScopedIntent` (initial scoped join, automatic mapping resolution, explicit workspace selection, accepted offers — WP01 covers the scope check there for the cross-scope vectors), `afterWorkspace` (operator workspace approval — WP01), the pending join read and the changed-digest acknowledgement (WP02, guarded on fresh-mint status). When true: clear `presented_digest`, persist `awaiting_approval`, return the operator/wait choices. A join read of an `awaiting_approval` intent whose role no longer needs approval moves it to `awaiting_acknowledgement` with the current policy (WP02). Continuity is unchanged (it copies the previous reference and reaches the digest branch before `acknowledgeContinuity`); the existing wrong-state refusal for an ordinary optional-role intent stays.
7. **Store and runtime shape** (WP01): as before — `role` optional, two intent forms, half-scoped refused; `approvalRecord` gains Project/Role; `ApprovalView` gains them; contract gate row 1,150.
8. **Contract text, freeze row, frozen vectors** (WP01 for scope/legacy/approve-role; WP02 for re-evaluation):
   - slice-1 surfaces.md: the approve request's role; the refusal-write rule, the pending-read promise, the mint guard and the unconditional digest-mismatch sentence (~308, ~633, ~659, ~681; S1 already rewrote the acknowledgement sentence — integrate with it); the legacy rule; the re-evaluation transitions.
   - freeze.md: one row in the Phase-5 changes table (next free number at integration; D35 is expected to go to #29, so likely D36) recording the schema widening and two-form rule, the approve-role wire change and its frozen footprint, store format 2 unchanged (ruling (ii)), "a pre-S2 binary fails strict reopen once a scoped approval exists; the rollback is restore from a snapshot taken before the first scoped write (a current-format migrate takes no automatic snapshot)", and "slice 5b's 2→3 step must accept both intent approval forms".
   - Frozen footprint (narrow frozen-field exceptions per path): approve requests gain `role` at join.json `join-approval-gate` steps 2,3, `join-approval-kept-on-slot-failure` steps 1,3, `project.json` `prj-approve-unknown` step 0 and `prj-approve-wrong-state` step 1 (role `worker`, so the wrong-state proof is not masked by the role guard), `messaging.json` `msg-delivery-other-project`, `msg-recipient-project-scope`, `msg-send-membership-switch` step 6 each, `work.json` `work-successor-lead` step 8, `fixtures/team.json` step 1, slice-5 `restore.json` `rs-open-work-stalled` step 25 and `rs-old-attempt` step 20; the matching displayed approve choice templates at the choice steps listed in the review (join-stale-choice 1,2; join-approval-gate 0,1; join-approval-kept-on-slot-failure 0,2; the three messaging vectors step 5; work-successor-lead 7; team.json 0; restore 24 and 19); `join-approval-kept-on-slot-failure` steps 8 and 9 store rows gain exactly `project = example-project` and `role = lead` (step count unchanged). The baseline mutation is applied in memory with a neighbouring-field mutation test kept. New race branches get new vector ids, pinned first with contract-tests rows.
   - New vectors (non-vacuous per the review table): role-only and project-only re-offers using a genuinely open target slot and the losing intent id with an approval-required Y; approve Y after X counted by kind=intent and bound_to with Y's scope and id asserted, X removed, Y consumed on mint; stale-command refusal; legacy first contact at acknowledgement, join read and approve (separate vectors); strict reopen with legacy and scoped rows together (approved and consumed forms, each half-form refused, workspace mapping unchanged); R1-22 added (read and acknowledgement, fresh keys, asserting stored state, null digest and choices) and removed.
   - Other request and choice pins that change: CLI option inventory, argv and JSON tests (`commands_test.go`, `grammar_test.go`), membership choice tests (`choices_test.go`), API helpers (`reset_integration_test.go`, `reset_slice2_integration_test.go`), e2e helpers (`path_test.go`, `restore_test.go`), and `scripts/live-check.sh` (real and dry-run commands). The deferred slice-4 contract keeps its old schema and vectors under warning-only validation (untouched; noted in the freeze row).
   - Existing Go tests that pin today's behaviour and change: a different approval id being ignored (`intents_test.go` ~165), an unscoped approval minting after workspace resolution (`acknowledge_test.go` ~348), the nil-scope governance fake returning `unchanged` (`project_test.go` ~17); ordinary digest-change and continuity controls kept with scoped fixtures.

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Approval scope (FR-001..FR-006, FR-009 for scope and legacy): schema, shape, `ApprovalView`, projection, governance approve/lookup/replace, mint guard and legacy return-to-approval in membership, contract gate row, surfaces text and freeze row, amended frozen steps and new scope/legacy vectors, strict-reopen proofs. | none | a |
| WP02 | Re-evaluation (FR-007, FR-008, FR-009 for transitions): the fresh-mint decision at every entry point, the approval-no-longer-needed read, surfaces text, re-evaluation vectors. | WP01 | a |

Per-WP gate as in Technical Context. Codex gpt-6.2-sol implements; a Claude model reviews; Codex astra post-plan and post-merge.

## Size budget

After the post-plan review (lead rule), with ruling (a), on S1's base:

| Component | After S1 | Estimate | Projected / gate |
|---|---|---|---|
| contract | 1,099 | +5 to +15 | 1,104-1,114 / 1,150 (row carried in WP01) |
| governance | 1,185 | +35 to +70 | 1,220-1,255 / 1,600 |
| membership | 3,097 | +45 to +85 | 3,142-3,182 / 3,200 (tight; overage reported, not squeezed) |
| cli | 4,149 after #29 | +3 to +10 | / 4,200 |

Measured per WP.

## Implementation Concern Map

### IC-01 — Approval scope and legacy compatibility
- **Purpose**: R2-1.
- **Relevant requirements**: FR-001..FR-006, FR-009; C-001, C-002.
- **Affected surfaces**: `internal/governance/{project.go,shapes.go,policies.go}`, `internal/core/types.go`, `internal/membership/acknowledge.go` (mint guard), slice-1 store schema, surfaces, freeze, `join.json`, frozen-field gate exceptions, `internal/buildgate/gates_test.go`.
- **Sequencing/depends-on**: none.
- **Risks**: contract size; frozen-field exceptions must be narrow.

### IC-02 — Approval re-evaluation
- **Purpose**: R1-22.
- **Relevant requirements**: FR-007, FR-008, FR-009.
- **Affected surfaces**: `internal/membership/{join.go,acknowledge.go,intents.go}`, offer acceptance, slice-1 surfaces, new vectors.
- **Sequencing/depends-on**: IC-01.
- **Risks**: continuity must stay untouched; membership size.

## Risks

- #55 (S1) changes membership; line references are re-checked after the merge.
- The approve handler records the intent's current scope at approval time; if the intent's scope can change between the operator reading it and approving, the approve must bind to the scope it validated in the same transaction.

## Post-plan review disposition

### Round 1 (Codex gpt-6.2-astra, max, read-only, 2026-11-30): NOT READY
Report: `~/agent-bus-work/da71c6be/p1fix/s2/postplan-r1.md`.
- B1 (approve could grant an unreviewed role in the same project): lead ruling (a) — approve carries the expected role; alignment 2.
- B2 (full match not implementable through IntentView; non-atomic replacement): alignment 3.
- B3 (legacy recovery not observable; response schema): alignment 4, FR-011.
- B4 (mint guard proven only through routing): alignment 5.
- Notes: entry points and WP ownership (afterWorkspace in WP01), state boundaries, vector non-vacuity table, frozen footprint, prose and Go tests, S1 integration: alignment 6 and 8.

### Round 2 (Codex gpt-6.2-astra, max, read-only; the last): NOT READY, B1/B2 closed
Report: `~/agent-bus-work/da71c6be/p1fix/s2/postplan-r2.md`.
- B3 (a committing recovery refusal on approve plus `--attempt` replay grants without a decision): approve now replaces a legacy or mismatched row directly (the role-bearing approve is the decision); demotion stays for acknowledgement and join read; no response-schema change (alignment 4; told the lead).
- B4: handler-level `unchanged` table and scope-only mint proof (alignment 5).
- Notes folded: state boundaries, refreshed choices at all response sites, `prj-approve-wrong-state` role worker, other pins, cross-project `not_found`, slice-4 untouched.
