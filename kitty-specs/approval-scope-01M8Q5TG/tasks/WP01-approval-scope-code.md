---
work_package_id: WP01
title: Scoped approvals, approve-with-role, legacy recovery and approval re-evaluation (code, schemas, tests)
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-010
- FR-011
- NFR-001
- C-001
- C-002
- C-003
- C-005
- SC-001
- SC-002
- SC-003
planning_base_branch: fix/approval-scope
merge_target_branch: fix/approval-scope
branch_strategy: Planning artifacts for this mission were generated on fix/approval-scope. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/approval-scope unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/membership/approval_scope_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/governance/project.go
- internal/governance/shapes.go
- internal/governance/policies.go
- internal/governance/project_test.go
- internal/governance/shapes_test.go
- internal/governance/policies_test.go
- internal/governance/helpers_test.go
- internal/core/types.go
- internal/membership/acknowledge.go
- internal/membership/intents.go
- internal/membership/join.go
- internal/membership/offer.go
- internal/membership/choices.go
- internal/membership/acknowledge_test.go
- internal/membership/intents_test.go
- internal/membership/join_test.go
- internal/membership/offer_test.go
- internal/membership/choices_test.go
- internal/membership/workspace_test.go
- internal/membership/standing_test.go
- internal/membership/helpers_test.go
- internal/membership/approval_scope_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/grammar_test.go
- internal/api/reset_integration_test.go
- internal/api/reset_slice2_integration_test.go
- internal/e2e/path_test.go
- internal/e2e/restore_test.go
- scripts/live-check.sh
- internal/buildgate/gates_test.go
- docs/design/slice-1-contracts/schemas/store/governance-approvals.schema.json
- docs/design/slice-1-contracts/schemas/http/project.configure.request.schema.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Scoped approvals, approve-with-role, legacy recovery and approval re-evaluation

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement R2-1 and R1-22 in the product code with Go tests: scoped intent approvals (two accepted store forms), approve naming the expected role, atomic replacement with a full-match `unchanged`, legacy recovery, the mint guard, and approval re-evaluation for fresh mints. Contract prose, the freeze row and the JSON vectors are WP02's.

## Context

Read `kitty-specs/approval-scope-01M8Q5TG/spec.md` and `plan.md` in full — "Engineering Alignment" 1-8 are ruled (lead 21:29Z, 21:43Z, 21:52Z), and the two post-plan review reports are the file:line trace: `/home/kgale/agent-bus-work/da71c6be/p1fix/s2/postplan-r1.md` and `postplan-r2.md`. The base now includes S1 (#55): preserve S1's published-lead check on offers, acceptance of an already-issued offer after the issuer loses lead, and continuity based on recorded and current digests. Line numbers in the plan are from before S1; re-locate them.

Size (estimated after review, lead rule): membership 3,097 → about 3,142-3,182 of 3,200 (tight); governance about 1,220-1,255 of 1,600; contract 1,099 → up to about 1,114 (gate row moves to 1,150 in this WP: `internal/buildgate/gates_test.go`, reason "lead recalibration 2026-11-30"); cli a few lines (4,000 gate on main unless #29 merged first: report). If any component would exceed its gate, finish correctly and report the number; never golf.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch Strategy

Planning base and merge target `fix/approval-scope`; the workspace the implement command prints is authoritative. Never move the mission branch by hand; never rebase.
Implementation command (orchestrator): `spec-kitty agent action implement WP01 --agent codex --mission approval-scope-01M8Q5TG`

## Owned files

Only frontmatter `owned_files`. Anything else: STOP and report first.

### Subtask T001: Store schema, runtime shape, view, gate row
Plan alignment 7 and 1: `role` optional (common slug); `kind: intent` accepts exactly {neither project nor role} or {both}; half-scoped refused; base/workspace_ref forbidden on intent; workspace mapping unchanged (role forbidden there); `approvalRecord` and `core.ApprovalView` gain Project and Role; the governance projection fills them; contract gate row 1,150. Tests: shape cases for both forms, each half form refused (approved and consumed), workspace mapping unchanged.

### Subtask T002: Approve request names the role (B1)
Plan alignment 2: `project.configure` approve requires the expected `role` (HTTP request schema, `configureShape`, CLI command and argv, displayed approve choice templates in `choices.go`). Inside the transaction, refuse `state_conflict` before replacing anything when the intent's role differs (cross-project keeps the existing `not_found`). Update the pinned CLI and choice tests and the helpers in `internal/api`, `internal/e2e` and `scripts/live-check.sh` (real and dry-run commands) to pass the role.

### Subtask T003: Full match and atomic replacement (B2)
Plan alignment 3: membership owns the full-match decision (or governance gets private access to the intent's approval pointer) — pick the cleaner ownership and say which in your report. Replace by collecting every `kind=intent` row bound to the intent, deleting them, writing the scoped row and moving the pointer in one transaction; preserve workspace mappings sharing `bound_to`; a failed replacement leaves X intact. `unchanged` only on a full match. Remove `ApproveIntent`'s early return for mismatch and legacy.

### Subtask T004: Legacy recovery and refreshed choices (B3, final rule)
Plan alignment 4: agent-side first contact (acknowledgement; scoped join read including an unchanged digest) on a mapped fresh intent whose current role needs approval and whose approval is legacy or mismatched commits `awaiting_approval`, clears `presented_digest`, returns the operator/wait choices. An operator approve naming the current role replaces a legacy or mismatched row directly and idempotently (no demotion on approve). Refresh role-less stored choices at the pending join read, the premature-acknowledgement refusal and the stale-menu refusal. State boundaries per alignment 4.

### Subtask T005: Mint guard (B4)
Plan alignment 5: a fresh mint for an approval-required role needs the full match; otherwise no session, no consumption, recovery state. Consume only the verified id. Optional-role scopes mint on policy alone and leave unrelated approvals unconsumed.

### Subtask T006: Re-evaluation (R1-22)
Plan alignment 6: `needsApproval` at `prepareScopedIntent` (all its callers), `afterWorkspace`, the pending join read and the changed-digest acknowledgement (fresh-mint only); requirement dropped → `awaiting_acknowledgement` with the current policy; continuity untouched; the ordinary optional-role wrong-state refusal stays.

### Subtask T007: Tests (`internal/membership/approval_scope_test.go` and restated existing tests)
- Cross-scope: role-only and project-only re-offer of the losing intent id into a genuinely open slot with an approval-required Y → awaiting_approval; approve Y after X → exactly one `kind=intent` row bound to the intent with Y's scope and id, X removed, Y consumed on mint; declined Y keeps X; same-scope retry after the slot reopens keeps X.
- Stale approve command for X after the intent moved to Y (same project) → `state_conflict`, X's row and Y's waiting state intact.
- Handler-level `unchanged` table: correct request project and role, fresh retry key, one stored mismatch per case (pointer id, bound intent, state, project, role) plus a full-match control.
- Independent mint proof: mapped fresh intent, current presented digest, open slot, a grant whose only defect is its scope → no session, no consumption, recovery state.
- Legacy: seeded unscoped row; first contact at acknowledgement and at join read (separate tests, fresh keys) → awaiting_approval, null digest, operator/wait choices; operator approve replaces directly; duplicate approve delivery idempotent; strict reopen with legacy and scoped rows together.
- R1-22: requirement added (read and acknowledgement separately; assert stored state, null digest, choices); requirement removed (read → awaiting_acknowledgement).
- Restate: `intents_test.go` (~165, different id ignored), `acknowledge_test.go` (~348, unscoped mint after workspace resolution), `project_test.go` (~17, nil-scope fake `unchanged`), keeping digest-change and continuity controls with scoped fixtures.
- Each positive test fails on the base code (the reviewer revert-tests).

## Definition of Done

- T001-T007 recorded done via `spec-kitty agent tasks mark-status`.
- `go test ./...` green except the JSON vector runs WP02 updates (list their ids), vet on 3 OSes, gofmt, hygiene; contract validate passes (schemas changed).
- Sizes measured and reported.

## Risks

- membership size; frozen vectors red until WP02 (expected, listed).

## Reviewer Guidance

- No path mints for an unapproved scope; scope never inferred from the intent (C-002).
- Approve replay is idempotent; no grant without an operator approve naming the role.
