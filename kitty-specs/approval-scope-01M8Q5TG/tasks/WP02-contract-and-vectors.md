---
work_package_id: WP02
title: Contract text, freeze row D36, frozen-vector amendments and new vectors
dependencies:
- WP01
requirement_refs:
- FR-009
- NFR-002
- C-004
planning_base_branch: fix/approval-scope
merge_target_branch: fix/approval-scope
branch_strategy: Planning artifacts for this mission were generated on fix/approval-scope. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/approval-scope unless the human explicitly redirects the landing branch.
subtasks:
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/project.json
- docs/design/slice-1-contracts/vectors/messaging.json
- docs/design/slice-1-contracts/vectors/work.json
- docs/design/slice-1-contracts/vectors/store.json
- docs/design/slice-1-contracts/vectors/fixtures/team.json
- docs/design/slice-5-contracts/vectors/restore.json
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_fields_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Contract text, freeze row D36, frozen-vector amendments and new vectors

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Record WP01's behaviour in the slice-1 contract: surfaces text, the freeze row D36, the frozen footprint (approve requests, choice templates, store rows) with narrow frozen-field exceptions, and new non-vacuous vectors pinned before zero gaps is judged.

## Context

Read `kitty-specs/approval-scope-01M8Q5TG/{spec.md,plan.md}` (alignment 8 is the exact list) and both review reports (`/home/kgale/agent-bus-work/da71c6be/p1fix/s2/postplan-r1.md`, `postplan-r2.md`: the vector non-vacuity table and the 28-step frozen footprint). Use WP01's merged code. The base includes S1 (#55, row D34) and #48 (D33); #29 takes D35; this mission's row is **D36** (renumber at merge if needed).

## Branch Strategy

Planning base and merge target `fix/approval-scope`; workspace per the implement command. Never rebase. Implementation command (orchestrator): `spec-kitty agent action implement WP02 --agent codex --mission approval-scope-01M8Q5TG`

## Owned files

Only frontmatter `owned_files`. Anything else: STOP and report first.

### Subtask T008: Pin new ids, contract-tests rows
New vector ids first in `frozen-vector-ids.txt`; rows in `contract-tests.md` citing `approval-scope-01M8Q5TG` FRs and D36.

### Subtask T009: Surfaces text and freeze row
slice-1 `surfaces.md`: the approve request's role and mismatch refusal; scoped approvals, atomic replacement and full-match `unchanged`; the legacy rule (agent-side demotion, operator approve replaces directly); the mint guard; re-evaluation transitions; amend the refusal-write rule, the pending-read promise and the unconditional digest-mismatch sentence (integrate with S1's rewrite). `freeze.md` row D36 in the Phase-5 changes table: schema widening and two-form rule; approve-role wire change and its frozen footprint; store format 2 unchanged; "a binary from before this release fails strict reopen once a scoped approval exists; the rollback is restore from a snapshot taken before the first scoped write (a current-format migrate takes no automatic snapshot)"; "slice 5b's 2→3 format step must accept both intent approval forms"; the deferred slice-4 contract keeps its old shape under warning-only validation.

### Subtask T010: Frozen footprint and new vectors
- Approve requests gain `role` and choice templates gain the role at exactly the steps in plan alignment 8 (13 + 13), including the seven concrete sample command strings; `prj-approve-wrong-state` uses role `worker`.
- `join-approval-kept-on-slot-failure` steps 8 and 9: add exactly `project = example-project` and `role = lead` to the store rows (step count unchanged).
- `frozen_fields_test.go`: narrow exceptions for exactly those paths, applying the changes to the historical baseline in memory and keeping a neighbouring-field mutation test.
- New vectors (separate ids, non-vacuous per the review table): role-only and project-only cross-scope re-offers (open target slot, losing intent id, approval-required Y); approve Y after X (one row by kind and bound_to, Y's scope and id, X removed, Y consumed); stale approve refused; legacy first contact at acknowledgement and at join read (seeded legacy store); strict reopen with legacy and scoped rows (and each half form refused, in `store.json` if that is the suite); R1-22 requirement added (read, acknowledgement) and removed.

### Subtask T011: Gates
Both contract validates; `go test ./...` (frozen ids, frozen fields, freeze gates); both managed vectorgates `--select all-ci --require-zero-gaps`; non-vacuity: run the new vectors against a binary built from the mission base (before WP01) and list which fail.

## Definition of Done

T008-T011 recorded done; all gates green; non-vacuity evidence listed.

## Reviewer Guidance

The frozen-field exceptions are exact (no broad allowances); every new vector's decisive observation differs with and without WP01.
