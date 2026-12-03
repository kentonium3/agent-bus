---
work_package_id: WP02
title: Membership and API
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- FR-011
- FR-016
- NFR-001
- C-001
- C-005
- SC-001
- SC-002
- SC-003
- SC-004
- SC-005
planning_base_branch: feat/slice-4b-seats
merge_target_branch: feat/slice-4b-seats
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4b-seats. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4b-seats unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4b-seats-01M8TFHR
base_commit: 43d1102f82c5d27824a0ffa140885e132f42feaa
created_at: '2026-12-02T06:21:13.780341+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/seat_lifecycle_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/*.go
- internal/api/*.go
- internal/api/op/*.go
- internal/storage/*.go
- internal/status/*.go
- internal/core/*.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Membership and API

## ⚡ Do This First: Load Agent Profile

- **Profile ID** — implementer-ivan
- **Name** — Implementer Ivan
- **Role** — implementer
- **Source layer** — built-in
- **Initialization** — I am Implementer Ivan. I write clean, tested, maintainable code that fulfills specifications and architectural guidance. I translate design documents and task descriptions into working software, writing unit tests alongside production code. I collaborate with reviewers to improve quality and with architects to understand constraints. I do not make architectural or product decisions.
- **Primary focus** — Feature implementation, bug fixes, unit tests, code refactoring
- **Secondary awareness** — System architecture constraints, design patterns, performance implications
- **Avoidance boundary** — Architectural decisions, product roadmap, managing other agents
- **Success definition** — Working code that passes all tests, adheres to coding standards, implements the specified requirements, and is reviewed and approved by a reviewer
- **Handoff to** — reviewer
- **Handoff from** — architect, planner, designer
- **Works with** — reviewer, curator
- **Canonical verbs** — implement, fix, refactor, test, debug
- **Mode defaults** — implementation, debugging, refactoring
- **Directive refs** — 010, 043, 044, 045, 051
- **Tactic refs** — dependency-hygiene

The orchestrator has resolved this profile; do not run the profile or charter commands yourself.

## Execution constraints

The implementer runs on Codex. Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any external network (loopback-only local tests are allowed; the orchestrator runs any loopback test the sandbox blocks). Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Make membership authoritative for seat configuration, hold, launch and lease transitions. Expose the frozen HTTP operations and the narrow transactional ports for WP04.

### T007: Wire authorized seat operations and pure status

- Register the four keyed operator seat mutations and keyed `session.stop` using the API transaction pipeline. Validate project, role, machine, terminal/Claude pair and approved workspace. Create vacant, allow first workspace approval while vacant, replay identical configuration as unchanged, and refuse incompatible changes or removal of occupied seats. Reject retired seats for start.
- Implement the unkeyed read-only seat status projection and operator-only discovery mode. Cover operator, same-project roster session, own bound session and denied callers, including cross-project and unrelated same-project sessions. Keep the conversation filter and restricted data view within the frozen scope.
- Test route/method, scope, request key requirements, wire shapes and catalogue codes. Compare state before and after status and menu reads. Keep probe and keyed report in WP03's operator CLI.

### T008: Reserve starts and preserve keyed replay transactionally

- Create the launch reservation and owner’s in-progress receipt atomically. Scope the key by operator principal and seat and persist the launch ID, conversation, deadline, proof digest and original hold epoch through existing records where possible.
- Implement the plan's occupied-seat decision table. The unresolved owner remains busy with its owner hint, a competing key on starting is busy without owner rights, fresh held start is `operator_stopped`, and a fresh key on uncertainty returns `could_not_check`. Preserve settled replay precedence and project the historical result, current seat view and changed-state warning.
- Evaluate a fresh occupied start's inline observation in the write transaction. Require live outcome, matching launch and epoch, WP01's freshness bound, current lease and current-launch readiness. Fresh negative yields `channel_not_ready`; stale/unreadable readiness or missing, stale, mismatched, absent or unknown observation yields `could_not_check`.
- Recheck role capacity with the existing concurrency rules, allow multiple seats per role and enforce one reservation per seat. At role limit one, authenticated resume may use its own `gone` slot. An unrelated new start still gets the wait choice.
- Exercise competing starts, settlement racing replay, replay with a ready replacement, and boundaries on probe time, lease and hold epoch. Expose the receipt contract for WP03 rather than making CLI infer completion from status.

### T009: Apply holds, stop and recovery evidence against the pinned launch

- Increment epoch on each fresh pause/release instruction and preserve it on same-key replay. Ready and paused follow the hold; vacant, starting and uncertain retain their state. Release while uncertain clears only the hold.
- Confirm reports against launch ID and hold epoch in the write that applies them. Persist stale reports as unapplied observations, return `state_conflict`, and leave the replacement untouched. Keep timeout, expiry and leave uncertain with the reservation intact when evidence is incomplete.
- Require dispatch completion or abandonment and absence observed after it in one matching report. After launcher failure, accept dispatch end only from the journal or explicit operator report. Reject standalone absence, time-based inference and combinations assembled across independent reports.
- On confirmed stop use the continuity-retaining `gone` transition, end the lease, preserve hold, epoch and conversation, and honor existing end-time retirement and held-claim cleanup. Free the seat and settle any pending start in the same write as historical `state_conflict` (409, CLI exit 2). Apply this to confirmed abandonment, stop-before-join and any conclusive release before readiness.
- A verified live launch recovers only with a current lease and fresh positive readiness and goes ready or paused according to the current hold. Test absence before/after dispatch end, stale stop/report and epoch mismatch, old claim cleanup, and both paths to the refused owner receipt.

### T010: Bind launches and gate settlement on current readiness

- Validate launch-bound join against the reserved conversation, seat machine principal and child-private proof digest. At mint require the same eligible unbound launch and recheck approvals, policy digest, role capacity and binding in the write. Reject late acknowledgement for a released or replaced launch.
- For resume validate saved continuity including origin/hat, principal, project, role, workspace and digest as applicable. Reclaim the authenticated conversation's `gone` slot at mint or revival. When reviving the same session ID, bind the fresh launch and invalidate old readiness in the same transaction. Invalid continuity cannot open a replacement conversation.
- Use scoped status/readiness inputs and an injected transactional transition for WP04. Settle success only with verified join, current lease and fresh positive readiness confirmed by the current launch's nonce. A fresh-looking prior observation cannot settle revival. A hold during readiness produces paused state with the current epoch.
- Wire typed roster/hold and readiness ports in the server using existing import directions. Define error and scope behavior for unreadable hold, stale launch and ordinary reconnect. Keep conversation-only rejoin and ordinary 4a continuity available without redeeming an old launch proof.
- Verify mismatched proof, principal and late acknowledgement, fresh prior positive followed by resume without a new nonce, and settlement only after current confirmation.

### T011: Prove strict format-3 compatibility

- Close and strictly reopen before/after seat writes, then verify epoch, conversation, binding, reserved launch, uncertainty and replay of in-progress and settled receipts. Exercise rollback or failed-write cases where state and receipt could diverge.
- Preserve format 3 and use conservative semantics for missing optional members. If widening is essential, notify the lead before landing, agree the exact schema/shape delta with WP01, and give WP05 the freeze and cross-build reopen obligations. Keep affected strict decoding and shape tests green.

### T012: Collect local transaction and API evidence

- Run focused membership, API, storage, status and core tests and applicable WP01 vectors with local doubles. Record exact IDs, failures and gaps, test commands and the WP head. Measure actual component deltas and report any proposed overage to the lead.
- Give WP03 the keyed receipt and pure-read evidence and give WP04 the bound-launch/readiness port behavior. Record pending vector assertions by ID where full integration requires a dependent WP.

## Context

Depends on [WP01](WP01-contract-cut-and-feasibility.md). Read [spec.md](../spec.md), [plan.md](../plan.md), including both post-plan folds, and [research.md](../research.md). The integration base is `129ba4e`.

## Branch strategy

The planning base and merge target are `feat/slice-4b-seats`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Definition of Done

- Operator mutation, scoped pure read, dispatch evidence and replay use the frozen interfaces.
- Reservation, launch binding and receipt settlement share their respective writes. Release cannot erase the original pending result or affect a replacement.
- Focused transition, guard, shape and format-3 reopen evidence is available for review.

## Risks

A detached receipt write can allow double dispatch or report a replacement's outcome to the original caller. A stale positive observation can survive session-ID revival. Late acknowledgement or cleanup can target a replacement if the write omits its launch or epoch guard.

## Reviewer guidance

WP approval requires independent Codex Astra (`gpt-6.2-astra`) code review at medium effort and LOCAL evidence against the WP head. Use the [evidence model](../plan.md#native-terminal-and-evidence-model). Record the tested commit, commands and outcomes, focused tests, vector IDs and gaps. Rank findings by likelihood and apply the plan’s lean blocker rule. Cap review at two rounds and route any remaining blocker to the lead. Hosted CI on the actual candidate head is the final PR gate.

Inspect atomicity, auth scope, pending-versus-settled precedence, single-report release, stop-before-join and abandonment replay, capacity on resume, mint and revival guards, and strict reopen.
