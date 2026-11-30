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
2. **Approval decisions** (governance `project.go`):
   - `approve`: writes a scoped record (the intent's current project and role at approval time, from the membership intent view the handler already reads — this is recording the operator's decision, not inferring a legacy scope). A fresh approval for an intent that already has one deletes the old record and writes the new one in the same transaction (one record per intent).
   - `approvalFor` returns the single approval for the intent (with one-record-per-intent, key order no longer matters; if more than one exists — only possible in a pre-mission store — treat as legacy/insufficient and replace on the next approve).
   - `unchanged` only when the existing approval is scoped and matches id, intent, state approved, project and role of the intent's current scope; otherwise `awaiting_acknowledgement` + legacy or mismatched → the intent returns to `awaiting_approval` (see 4) and the approve proceeds as fresh.
3. **Mint guard** (membership `acknowledge.go` ~111): a fresh mint for an approval-required role requires a scoped approval matching the intent's current project and role; legacy or mismatched → no mint; the intent returns to `awaiting_approval` (see 4). The mint consumes only that matching approval.
4. **Re-evaluation** (membership; separate fresh-mint and continuity transitions, post-plan answer 3):
   - Fresh-mint decision function `needsApproval(intent, policy, approval)`: true when the effective policy's role needs approval and there is no matching scoped approval.
   - Entry points that re-present a policy for a fresh mint — the pending join read (`join.go` ~289), the old-digest acknowledgement (`acknowledge.go` ~98), automatic workspace resolution, offer acceptance, operator workspace approval (`intents.go` ~273) — call it; when true: clear `presented_digest`, persist `awaiting_approval`, return the operator/wait choices (the acknowledgement refusal's hard-coded read-policy choice becomes the operator/wait choices in this case).
   - Join read of an intent `awaiting_approval` whose role no longer needs approval: move to `awaiting_acknowledgement` with the current policy (FR-008).
   - Continuity (`join.go` ~498): unchanged; approval was consumed at the original mint.
5. **Contract text and frozen vectors** (WP01 for approval scope and legacy; WP02 for re-evaluation):
   - slice-1 `surfaces.md`: approval scope and replacement (around ~517 "if it already has an approval and is `awaiting_acknowledgement` the result is `unchanged`" → full-match rule); legacy rule; the re-evaluation transitions (~646, ~652 sentence that unconditionally promises `awaiting_acknowledgement`, ~682).
   - `freeze.md`: one row (next free D-number at integration) recording the schema widening, the two-form rule, the format decision (ii) with "a pre-S2 binary fails strict reopen once a scoped approval exists; the rollback is restore from snapshot", and "slice 5b's 2→3 step must accept both intent approval forms".
   - `join.json` `join-approval-kept-on-slot-failure` steps 8 and 9 (approved and consumed store rows ~3854, ~3902) gain `project` and `role`; narrow frozen-field exceptions for exactly those paths; the slot-race vector (~3303) extended (project-only change, role-only change, same-scope retry after the slot reopens).
   - New vectors: cross-scope offer (role-only, project-only) requires fresh approval; approve Y after X leaves one row; declined Y keeps X; legacy store (seeded unscoped approval, intent awaiting acknowledgement) → `awaiting_approval` → re-approve → mint; half-scoped store row refused at strict reopen; re-evaluation at the join read and at the acknowledgement (fresh retry keys, separate vectors); approval no longer needed → `awaiting_acknowledgement`. New ids pinned in `frozen-vector-ids.txt` first; contract-tests rows.

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Approval scope (FR-001..FR-006, FR-009 for scope and legacy): schema, shape, `ApprovalView`, projection, governance approve/lookup/replace, mint guard and legacy return-to-approval in membership, contract gate row, surfaces text and freeze row, amended frozen steps and new scope/legacy vectors, strict-reopen proofs. | none | a |
| WP02 | Re-evaluation (FR-007, FR-008, FR-009 for transitions): the fresh-mint decision at every entry point, the approval-no-longer-needed read, surfaces text, re-evaluation vectors. | WP01 | a |

Per-WP gate as in Technical Context. Codex gpt-6.2-sol implements; a Claude model reviews; Codex astra post-plan and post-merge.

## Size budget

Estimates are given after the post-plan review is folded (lead rule), not now. Measured per WP; overages reported.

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
