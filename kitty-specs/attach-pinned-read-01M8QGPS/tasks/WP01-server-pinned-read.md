---
work_package_id: WP01
title: Server pinned read of the caller's own newest waiting intent, contract and vectors
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-006
- C-002
- C-003
- C-004
planning_base_branch: fix/attach-pinned-read
merge_target_branch: fix/attach-pinned-read
branch_strategy: Planning artifacts for this mission were generated on fix/attach-pinned-read. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/attach-pinned-read unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-pinned-read-01M8QGPS
base_commit: b15b38a417fca26c15a6c3c8b86161cce7150b64
created_at: '2026-12-01T01:02:52.854521+00:00'
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/membership/pinned_read_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/approval_scope_test.go
- internal/membership/pinned_read_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/project.json
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/run/registry_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Server pinned read of the caller's own newest waiting intent

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make a pinned `session.join` read (no choice) of the caller's own newest waiting intent return the re-evaluated pending-join result, with every guard of plan alignment 1; record it in the contract with vectors, including negatives and the three changed S2 twin steps.

## Context

Read `kitty-specs/attach-pinned-read-01M8QGPS/{spec.md,plan.md}` (alignment 1 and 4 are ruled) and both review reports (`/home/kgale/agent-bus-work/da71c6be/p1fix/p62/postplan-r1.md`, `postplan-r2.md`). The base is main 7e40c52 (includes S2). Membership gate: 3,200 now; the lead set 3,250 ("lead recalibration 2026-12-01; #62 estimate after review: cli 4,163-4,183, membership 3,175-3,190") — the gate row lands in WP02 (`internal/buildgate/gates_test.go` is WP02's); if WP01 alone crosses 3,200, STOP and report. The freeze row's recalibration line (both values) is written here.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch Strategy

Target `fix/attach-pinned-read`; the implement command prints the workspace. Never rebase. Implementation command (orchestrator): `spec-kitty agent action implement WP01 --agent codex --mission attach-pinned-read-01M8QGPS`

## Owned files

Only frontmatter `owned_files`. Anything else: STOP and report first.

### Subtask T001: Server branch
`internal/membership/join.go` `join`: before `checkMenuAnswer`, the richer path exactly as plan alignment 1 (base principal matching the intent's base; no session on the intent; matching prospective hash; exact newest across all of the agent's records for the conversation, terminal included; waiting state; changed-clone `workspace_ref` keeps `choiceConflict`) returns `s.pendingJoinResult(c, newest)`; never `newJoin`. Everything else unchanged.

### Subtask T002: Unit tests (`internal/membership/pinned_read_test.go`)
Positive: own-newest `awaiting_acknowledgement` read returns ok with the current policy after an approval; own-newest `awaiting_approval` read after the requirement drops returns `awaiting_acknowledgement` with policy; no intent created. Negatives (each keeps today's answer): base bearer on a continuity intent; gone-session bearer on a fresh intent; another base with the same conversation text and the target's correct hash (`not_found`, no data); an older id (newest's choices, no policy); own-newest with a different unused hash; a choice present; `available`/`offered`/`choosing_workspace`; a changed-clone `workspace_ref`. Advance the clock between creations. Update `TestRefreshStoredApprovalChoices/stale menu` in `approval_scope_test.go`. Revert-test: removing the branch fails the positives.

### Subtask T003: Contract text and freeze row
slice-1 `surfaces.md`: the pinned-read rule for one's own newest waiting intent, the resume rule (~630, ~1524), and that attach pins reads once an intent id is known. `freeze.md`: a new row (next free number after D36) recording the rule, the three changed S2 twin steps, the new vectors, and the recalibration line "cli 4,250, membership 3,250 (lead 2026-12-01)".

### Subtask T004: Vectors
- Changed: `join-approval-required-read-http` step 4, `join-approval-required-ack-http` step 4, `prj-approve-stale-role-http` step 13 now expect `200 ok` with the approval choices and null policy/session. Each asserts the stored record's state and cleared `presented_digest` BEFORE that read (these are store-bearing additions only if unavoidable — prefer a separate non-mutating observation so the twins stay runnable in all-ci; if a store step is needed, report it before adding because it moves them into the pending snapshot). Narrow frozen-field exceptions for exactly those paths.
- New (pinned first, contract-tests rows): own-newest read after approval returns the policy; after the requirement drops; slot-loss pinned read keeps the menu and creates no intent; negatives: another base, older id, continuity intent. Prefer HTTP-only so they run in all-ci; any store-bearing one goes into `TestFrozenPendingSnapshot` with reason `store`.
- Gates: both validates, `go test ./...`, both managed vectorgates zero gaps; non-vacuity against a base binary (main 7e40c52) for each new or changed vector.

## Definition of Done

T001-T004 done; all gates green; membership measured and reported; non-vacuity listed.

## Reviewer Guidance

No path creates or supersedes an intent; every negative keeps today's answer; the three twins still prove persistence.
