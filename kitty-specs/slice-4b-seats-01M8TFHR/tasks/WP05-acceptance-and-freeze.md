---
work_package_id: WP05
title: Acceptance and freeze
dependencies:
- WP04
requirement_refs:
- FR-003
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- FR-011
- FR-012
- FR-013
- FR-014
- FR-015
- FR-016
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-003
- C-004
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
base_commit: 872bcbe5141aca575200892ab0321ae00bf30928
created_at: '2026-12-02T13:23:05.286002+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
- T029
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/gates/
create_intent:
- internal/contracttest/gates/slice4b_pins_test.go
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/e2e/slice4b_reopen_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- internal/contracttest/gates/*.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/testdata/slice4b-*.txt
- internal/contracttest/validate/*_test.go
- internal/buildgate/vectorgate/*.go
- internal/buildgate/vectorgate/README.md
- internal/buildgate/gates_test.go
- internal/e2e/*.go
- docs/design/slice-1-contracts/freeze.md
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - Acceptance and freeze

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

Add the strict repository and native acceptance gates, using the exact contract and version handoffs from WP01 and the integrated WP02–WP04 implementation.

### T024: Switch the repository to strict validation and pin exact ID sets

- Replace the deferred Slice-4 validator in the repository integration test and CI with `go run ./cmd/contract-test validate docs/design/slice-4-contracts`. Check closure, catalogue, schema refs, fixture inheritance, typed matches and the full vector/index contract. An absent package fails.
- Reconcile exact 34 original active IDs plus the exact added acceptance set from WP01. Require the five `ho-*`, `st-i` and `sr-claim-paused` IDs to stay indexed and inactive. Check exact set equality so a same-count replacement is detected.
- Update `internal/contracttest/gates/move_test.go` to allow the exact new acceptance IDs and preserve existing moved-ID and fixture checks. Verify the four live Slice-1 missing-proof HTTP steps can exercise HTTP 400 `request_invalid` without a positive request schema assertion. Preserve the matching CLI refusal and all unaffected IDs.
- Keep managed gate result classification strict. Missing runner output, incomplete selection or an undeclared gap must fail as incomplete evidence.

### T025: Append freeze rows and regenerate deterministic contract pins

- Append after D53, beginning at D54. Use the plan's proposed grouping for seat/menu, stop/resume, join/wake, host/child/attempt, store, catalogue/shared deltas and activation/acceptance. Split rows where needed to trace each artifact to rationale and evidence.
- Include the live Slice-1 join refusal steps, revised launch-account cases, and changed `sr-unchanged`, `sr-negative-wake` and `sr-stale-wake` expectations. Include any optional format-3 member with absent semantics and reopen evidence.
- Regenerate row pins using `go test ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows`. Extend the frozen-vector and active-ID guards and generate canonical hashes for approved changed/activated vectors and contract artifacts with a deterministic generator.
- Test a removed ID, same-count rename, content-only drift and silent activation using controlled test copies. Verify repeat generation on the approved inputs is stable and land strict checks, rows and pins together.

### T026: Rehearse cross-build format-3 reopen and preserve restore coverage

- Create a format-3 store using the integration base `129ba4e` with local build artifacts. Strictly open it with the candidate, write a seat/hold, reservation and in-progress retry receipt, close and strictly reopen with the candidate.
- Verify epoch, conversation, binding and idempotent replay after reopen. Model dispatch that may still occur and show that absence alone leaves uncertainty. Confirm released pending starts replay historical refusal after replacement.
- Exercise old records without optional widening and new records with it if used. Keep the existing strict reopen and restore regression paths. Use fixture data and local or orchestrator-run loopback evidence.

### T027: Wire independently blocking native Linux and macOS checks

- Add separate blocking legs in `.github/workflows/ci.yml`. Provision tmux through Ubuntu apt and verify or install the official Homebrew tmux formula on macOS. Use the resolved executable and report host/image, package identity/source and full version. Enforce the WP01 tested floor even when tmux is already installed.
- Run the real stub-provider dispatch, probe and stop smoke through the production private socket with no user config, using the invoking user. Include exact target and neighbor survival, and prove the default-server sentinel is absent in the private-socket child. Preserve optional account switch coverage information where available.
- Run managed `vectorgate --select all-ci --require-zero-gaps` on the native candidate against Slice 4. Reconcile the original 34 IDs and all acceptance IDs per host with zero gaps, failures or exclusions, capturing both streams and raw native step outcomes. Missing setup, smoke or vector evidence fails the leg.
- Preserve existing Slice-1, 4a, 5 and 6 legs and repository hygiene, size and import checks. The workflow describes hosted package provisioning. The orchestrator owns hosted execution and publication.

### T028: Apply approved size limits and collect full local acceptance

- Update membership 4,050, CLI 4,900, API 1,850 and wake 2,200 in `internal/buildgate/gates_test.go`, using the lead's limits as refined by the WP01 exit evidence. Use the exact reason `lead recalibration 2026-12-02 (13): 4b after post-plan`. Keep seat state in membership and bring further changes to the lead.
- Run full local Go acceptance and strict contract validation, managed vectors, pin checks, cross-build reopen, restore, repository hygiene, and `TestImportGraph|TestLinkedModules|TestSizeGate`. Record actual production counts and relevant platform regressions. Record exact commands, WP head, vector IDs and counts, and restricted checks handed to the orchestrator.
- Verify the integrated behavioral evidence includes one dispatch, joined but unconfirmed remains pending, hold race and release, scoped stop versus stale replacement, saved resume/title, invalid menu input and original-receipt exit 2. Use local doubles for controlled interleavings and native tmux for the backend smoke.

### T029: Hand off the final PR gate and attended acceptance

- Give the orchestrator local review evidence and the exact per-leg hosted acceptance checklist. For the final PR, use CI against the actual candidate head after consolidation, complete-diff Codex review and material fixes. Preserve the lead checkpoint and one Sonnet final judgment.
- After merge and with Kent's go, the orchestrator coordinates one attended Claude Code start, verified wake and stop on each supported OS. Record host and tmux versions, launch outcome, wake confirmation and stop evidence. Keep macOS baseline independent of optional switch availability and record any switch gaps.
- Require a separate verified consent-free run before claiming unattended launch. Hand the bus lead the post-cutover retirement checkpoint after both attended runs, with zero predecessor Python lines removed in this PR and up to 607 candidates for later caller review.

## Context

Depends on [WP04](WP04-wake-integration.md). Read [spec.md](../spec.md), [plan.md](../plan.md), including both post-plan folds, and [research.md](../research.md). The integration base is `129ba4e`.

## Branch strategy

The planning base and merge target are `feat/slice-4b-seats`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Definition of Done

- Strict contract, exact active/parked IDs, freeze and drift pins, and the cross-build reopen rehearsal pass locally.
- Blocking Linux and macOS legs require both real tmux smoke and exact managed vector evidence. Existing regression gates are preserved.
- The orchestrator has the actual-head final PR checklist and the post-merge attended evidence checklist.

## Risks

A green job can omit an ID, lose captured output or skip native smoke. A stale snapshot can hide format-3 incompatibility. A stable count alone misses a rename or content drift.

## Reviewer guidance

WP approval requires independent Codex Astra (`gpt-6.2-astra`) code review at medium effort and LOCAL evidence against the WP head. Use the [evidence model](../plan.md#native-terminal-and-evidence-model). Record the tested commit, commands and outcomes, focused tests, vector IDs and gaps. Rank findings by likelihood and apply the plan’s lean blocker rule. Cap review at two rounds and route any remaining blocker to the lead. Hosted CI on the actual candidate head is the final PR gate.

Check strict mode, deterministic canonical pins and drift controls, cross-build versus same-build reopen, lead-approved limits and final per-host evidence completeness.

## Carried forward from the WP02/WP03 review caps (orchestrator, 2026-12-02)

Fix these test false greens as part of acceptance (each is test or vector work, not product):
- internal/launcher/terminal_test.go:143/350: the native smoke substitutes a dispatch callback and checks only the tmux HOME/XDG. Run it through LaunchChildMain and assert the environment the provider ACTUALLY receives (the launch account's HOME and the per-seat XDG set at internal/cli/launch_child.go:125).
- docs/design/slice-4-contracts/vectors/cli-start.json:4125: the consent vector binds the whole returned command to a variable that is never checked. Assert the helper mode (launch-child --attach), the seat and the launch against fixture values, or execute the emitted choice and verify its target. This is a mission-internal vector amendment, recorded in the provisional freeze row.
- D55 runtime: exercise the ten HTTP/CLI lockout cases in seat-http-pipeline under a loopback-capable managed run, not only static validation.
- Plausible note: internal/cli/seat_attempt.go:143 skips preflight when the workspace is unset. If it's approved between the status read and the POST, the reservation saves an empty endpoint and every retry refuses dispatch. Cover it or note it.
- Size: membership 4,607 vs the provisional 4,800; CLI about 5,277+ vs the provisional 5,250. Apply the final gates from the post-cut measurement and report to the lead.
