---
work_package_id: WP04
title: Wake integration
dependencies:
- WP02
- WP03
requirement_refs:
- FR-002
- FR-007
- FR-010
- FR-011
- NFR-001
- C-005
- SC-001
- SC-002
- SC-003
planning_base_branch: feat/slice-4b-seats
merge_target_branch: feat/slice-4b-seats
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4b-seats. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4b-seats unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4b-seats-01M8TFHR
base_commit: 3ff27de8d1d6cd38211c85c2cb4460cb82f5762f
created_at: '2026-12-02T04:36:52+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/launch_attach_test.go
- internal/roster/seat_hold_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/wake/*.go
- internal/roster/*.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Wake integration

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

Use the membership and CLI ports supplied by WP02 and WP03 to prove launch readiness and enforce the latest hold at both delivery seams.

### T019: Connect launch-bound attach through the local wake configuration

- Bind launch-mode attach to its reserved conversation and launch identity using WP03's launch-local config and join helpers. Keep proof scoped to the child. Route join and acknowledgement through WP02's membership checks and preserve machine principal and conversation context.
- Keep a fresh launch distinct from ordinary reconnect or conversation-only attach. Reconnect and ordinary rejoin continue through the 4a refresh and continuity path. Reuse of the old launch proof is refused.
- Verify wrong principal, wrong proof, lost/repeated attach and late acknowledgement after release. Verify wake preferences and the agent-only MCP tool surface still work in conversation-only mode. Keep diagnostics off MCP stdout.

### T020: Require a fresh positive nonce for the bound launch

- Carry the current launch and session through nonce confirmation and the transactional readiness callback. Confirm against the active lease and bound launch. A title, heartbeat, join alone or MCP handshake leaves the receipt unsettled.
- Verify expired or mismatched nonces, fresh negative readiness, stale readiness and joined-but-unconfirmed consent paths. Exercise the race between confirmation and release or replacement.
- Resume immediately with the old positive observation still fresh, revive the same session ID, withhold the fresh nonce and verify the pending receipt remains in progress. Confirm the current nonce and check settlement. A concurrent hold chooses paused on settlement according to the current epoch.

### T021: Check the current hold before emitting a wake hint

- Query the scoped hold view immediately before any hint, even with cached wake preferences. Suppress on held or unreadable state and leave the eligible delivery pending.
- Preserve the existing preference and timer behavior for other sessions. After release, demonstrate that the pending eligible delivery can emit its hint.
- Use deterministic barriers to set the hold after reading cached preferences and before emission. Assert zero hints while held or unreadable and the expected hint after release.

### T022: Recheck seat eligibility inside assignment

- Use the WP02 transaction-scoped membership read through roster eligibility. Keep the existing messaging write-path hook and use that write's view to recheck hold. Preserve role capacity and other eligibility criteria.
- Test reading a candidate before hold and assigning after hold. Assert zero new assignments and pending work after refusal, then successful eligible assignment after release. Exercise an unreadable view and verify it cannot authorize assignment.
- Keep messaging edits outside WP04. If an existing seam fails to carry the transaction, surface the concrete caller and proposed ownership change to the lead.

### T023: Run integrated wake and hold evidence

- Run focused wake and roster tests and applicable integrated WP01 vectors. Record nonce, revival, reconnect, unreadable-hold and hold-race evidence with tested IDs, actual counts and WP head. Compare existing 4a wake behavior against the regression gate.
- Measure wake and roster deltas and verify planned import edges. Give WP05 the remaining full-gate obligations and any local gaps requiring orchestrator execution.

## Context

Depends on [WP02](WP02-membership-and-api.md) and [WP03](WP03-launcher-and-install.md). Read [spec.md](../spec.md), [plan.md](../plan.md), including both post-plan folds, and [research.md](../research.md). The integration base is `129ba4e`.

## Branch strategy

The planning base and merge target are `feat/slice-4b-seats`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Definition of Done

- Launch attach uses child authority, preserves ordinary 4a paths and requires fresh nonce-confirmed readiness.
- Cached preferences and stale roster reads cannot bypass hold. Pending work becomes eligible after release.
- Local tests and vector evidence cover late acknowledgement, revival, unreadable hold and both timing races.

## Risks

A session ID reused by revival can still have a fresh old positive. Cached wake settings can outlive operator intent. A read before the assignment write is insufficient for the race.

## Reviewer guidance

WP approval requires independent Codex Astra (`gpt-6.2-astra`) code review at medium effort and LOCAL evidence against the WP head. Use the [evidence model](../plan.md#native-terminal-and-evidence-model). Record the tested commit, commands and outcomes, focused tests, vector IDs and gaps. Rank findings by likelihood and apply the plan’s lean blocker rule. Cap review at two rounds and route any remaining blocker to the lead. Hosted CI on the actual candidate head is the final PR gate.

Trace launch scope and nonce confirmation through the current lease, check ordinary reconnect and MCP compatibility, and verify the timing and fail-closed behavior of both hold checks.

## Carried forward from the WP02 review cap (orchestrator, 2026-12-02)

WP02's round-2 review (p1fix/s4b/WP02-review2.md) found one LIKELY readiness false green. It was carried here rather than reviewed a third time, because WP04 owns the nonce exchange:
- The seated `ready` confirmation (internal/core/launch_readiness.go:15, verified in internal/membership/seat_evidence.go:212) authenticates the observation with the launch proof the child already used to join. It carries NO evidence that the channel nonce exchange happened, so a child that never confirms its nonce can still settle start.
- Fix in WP04: bind the confirmation to the confirmed channel nonce. For example, derive it from the launch proof AND the nonce the channel presented and the agent echoed, and have the server verify that. Then a start settles only after the real nonce round-trip. Add a regression: computing the confirmation from the proof alone, without the nonce exchange, leaves the owner receipt `busy` (adapt internal/api/seat_lifecycle_test.go:228/296).
- AUTHORIZED out-of-map edits for this item: internal/core/launch_readiness.go, internal/membership/seat_evidence.go, the related internal/status readiness code, and their tests.
- Plausible note (fix only if cheap): a second resume of the same conversation under unchanged policy reuses an already-consumed approval (internal/membership/join.go:421/458/502). Decide whether the approval should carry over.
