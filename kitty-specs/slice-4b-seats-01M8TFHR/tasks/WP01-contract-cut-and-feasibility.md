---
work_package_id: WP01
title: Contract cut and feasibility
dependencies: []
requirement_refs:
- FR-001
- FR-003
- FR-004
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
- C-001
- C-002
- C-003
- C-004
- C-005
- SC-001
- SC-003
- SC-004
- SC-005
planning_base_branch: feat/slice-4b-seats
merge_target_branch: feat/slice-4b-seats
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4b-seats. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4b-seats unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4b-seats-01M8TFHR
base_commit: e2bcf19e494976ba4b30e3a692b7ca6d01745514
created_at: '2026-12-02T04:44:43.244377+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4-contracts/
create_intent:
- docs/design/slice-4-contracts/package.json
- docs/design/slice-4-contracts/schemas/http/session.stop.request.schema.json
- docs/design/slice-4-contracts/schemas/http/session.stop.response.schema.json
- docs/design/slice-4-contracts/schemas/cli/session.stop.response.schema.json
- docs/design/slice-4-contracts/vectors/seat-acceptance.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-4-contracts/*.md
- docs/design/slice-4-contracts/catalogue.json
- docs/design/slice-4-contracts/package.json
- docs/design/slice-4-contracts/schemas/**/*.json
- docs/design/slice-4-contracts/vectors/**/*.json
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/http/session.join*.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.acknowledge*.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.join.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/vector.schema.json
- docs/design/slice-1-contracts/schemas/store/membership-*.schema.json
- docs/design/slice-1-contracts/schemas/store/storage-retry_keys.schema.json
- docs/design/slice-1-contracts/schemas/store/status-observations.schema.json
- docs/design/slice-1-contracts/schemas/local/attempt.schema.json
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/cli-join.json
- docs/design/slice-4a-contracts/schemas/**/*.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/vector.schema.json
- internal/contract/catalogue*.go
- internal/contract/codes*.go
- internal/contracttest/run/*.go
- internal/contracttest/fakeprovider/*.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Contract cut and feasibility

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

Reconcile the parked package against the live contracts at `129ba4e`. Give the implementation WPs stable wire, state and fixture interfaces, runnable black-box expectations and a native tmux handoff.

### T001: Inventory the parked schemas and reconcile live bases

- Inventory the 72 parked schemas by ID and map each to an inherited definition, a launch-specific definition or a 4c-only definition. Resolve shared references against the live 4a → Slice-1 chain using the package base pattern where inheritance works.
- Use a single sibling base and preserve unique inherited IDs. Apply an explicit vector schema extension where required. Edit the owning live schema for any shared change and use distinct names for genuinely new local fixtures.
- Preserve D51 nonce, continuity, preferences and MCP tools, and the #89 fixture and exclusion controls. Inspect Slice-5 last-change and operation logging enums and keep their accepted values aligned with new operations.
- Verify schema, fixture and catalogue closure on the prepared package. Hand off the changed artifact inventory and impact on existing consumers for WP05's strict gate and freeze rows.

### T002: Freeze seat, stop, launch and persistence interfaces

- Define the four keyed operator seat writes, pure unkeyed seat status GET and five CLI envelopes. Define a deterministic operator-only menu read for ambiguous or invalid project/role input while preserving the normal scoped status read. Specify the selection, fallback and typed next actions.
- Add keyed `session.stop` HTTP request and response and the CLI response envelope. Freeze launch-bound join and acknowledgement, install, conversation-local wake, attempt and dispatch journal, relevant format-3 shapes and catalogue codes or warnings.
- Freeze the inline fresh occupied-start probe with ID, epoch, outcome and observation time. Specify its freshness bound and a way to test its boundaries. Freeze the reservation owner result, hold/epoch dispatch fence, and original keyed receipt resolution including historical result, current view and `seat_state_changed`.
- Freeze `state_conflict` as HTTP 409 and CLI exit 2 when an unsettled start is conclusively released. Sketch the receipt linkage and crash cases with WP02 and WP03. Prefer existing format-3 fields and flag any proposed optional widening to the lead before landing it.
- Freeze missing launch proof as HTTP 400 `request_invalid` at `/launch_proof` and CLI `request_invalid` at exit 2. In live Slice-1 update the three HTTP steps of `join-launch-and-scope`, the one HTTP step of `join-unknown-launch`, and the one CLI step of `cli-join-launch-id-unsupported`. Preserve IDs and remove the positive `request_schema` assertions from all four HTTP steps so strict validation reaches the refusal.

### T003: Prepare the exact vector cut and acceptance cases

- Activate all seven seat cases, eight seat-ready cases through `sr-remove-busy-seat`, 16 CLI start cases, `st-h`, `st-c2` and `join-launch-wrong-principal` in place. Leave five `ho-*` cases, `st-i` and `sr-claim-paused` indexed and inactive for 4c. Amend launch-account cases including the old mandatory second-account case and the resume in `seat-report-guards`, preserving counted IDs.
- Amend `sr-unchanged` to confirm the current launch nonce and pass a fresh live probe for the fresh key. Supply the same kind of matching fresh probe in `sr-negative-wake` and `sr-stale-wake` so readiness determines the result. Expect `channel_not_ready` and `could_not_check` respectively. Include all amendments in the handoff for the freeze rows.
- Add indexed blocking cases for scoped stop, late stop after replacement, saved-conversation resume and title, and deterministic menu selection and invalid-input fallback. Cover at-capacity resume, old fresh readiness with no new nonce, and a process exiting after an earlier alive report.
- For abandonment and stop-before-join, arrange a ready replacement before the waiting original CLI resolves by keyed replay. Assert that the waiting CLI and `start --attempt` both exit 2 with the historical `state_conflict` and zero dispatches during resolution or replay. Also assert absence without dispatch end leaves a reservation in place.
- Cross-check every original and added ID against its index, expected environment, fixture and assertion. Hand WP05 the exact acceptance ID set for `move_test.go` and pins.

### T004: Add launch-only harness actions and provider doubles

- Add deterministic held dispatch, stop/replacement barriers, account-boundary and consent controls to the existing contract harness and fake provider. Assert actions reach the intended test seam and use synthetic inputs.
- Keep evidence for dispatch end separate from process observation and allow fake dispatch to finish after an earlier absence. Support fresh positive, negative, stale and withheld nonce cases. Track actual spawn counts and conversation IDs.
- Verify existing fixture parents, actions and provider doubles continue to work. Show representative black-box checks reach the expected missing runtime behavior at the base or record the precise unmet assertion. Fixture, schema, match and harness gaps need their own disposition.

### T005: Record native tmux feasibility and the version floor

- Run the isolated native matrix from research on Linux and macOS, with the orchestrator coordinating host access. Record host/image, exact executable, full version, package source and outcome for each version tested. Hand off the oldest common passing version. If evidence supports separate floors, document each and ask the lead to resolve the enforcing contract before WP03 or WP05 pins it.
- Exercise detached working directory and argument boundaries, including spaces and metacharacters, and exact-target probe, stop and attach. A neighboring session must survive. Check cold server, last-session shutdown, denied or failed commands and timeouts. Treat ambiguous failure as unknown.
- Verify private socket and no user tmux config. Use a harmless sentinel on the default server and a stub provider to verify isolation without exposing real environment contents. Record switch coverage where non-interactive switching is available. Keep baseline invoking-user evidence independent on both OSes.
- Treat the sandbox's recorded `Operation not permitted` as a feasibility gap. Hand the exact local steps to the orchestrator for native execution. Record host evidence and package provenance through the orchestrator. Do not infer a passing floor from an installed version alone.

### T006: Check component estimates and deliver the contract handoff

- Compare touched component estimates and import edges to `129ba4e`, including storage if optional fields are needed. Record measured counts and refine the lead's recalibrated limits at WP01 exit. Hand those numbers to WP05, which owns the gate edit.
- Hand off the frozen HTTP/CLI types and test IDs to WP02 and WP03, and the launch attach and hold/readiness expectations they must expose to WP04. Include occupied-seat freshness and pending receipt settlement explicitly.
- Record the WP head, closure checks and focused harness tests, applicable black-box results and remaining runtime gaps in the plan's evidence model. Send the approved change inventory and native evidence to the orchestrator for WP05.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), including both post-plan folds, and [research.md](../research.md). The integration base is `129ba4e`.

## Branch strategy

The planning base and merge target are `feat/slice-4b-seats`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Definition of Done

- Live-base closure and extension ownership are explicit. The exact 34 original activations, seven parked IDs and new acceptance IDs reconcile with the index.
- Contract expectations cover original receipt resolution, request-scoped probes, all four HTTP missing-proof changes and the CLI refusal.
- Native feasibility has an evidence-backed handoff and measured component limits are recorded for WP05.

## Risks

Inherited IDs can hide stale copies. An assertion that prevalidates a deliberate refusal can hide the server behavior. Sandbox denial, version suffixes and cold tmux endpoints can distort native feasibility results.

## Reviewer guidance

WP approval requires independent Codex Astra (`gpt-6.2-astra`) code review at medium effort and LOCAL evidence against the WP head. Use the [evidence model](../plan.md#native-terminal-and-evidence-model). Record the tested commit, commands and outcomes, focused tests, vector IDs and gaps. Rank findings by likelihood and apply the plan’s lean blocker rule. Cap review at two rounds and route any remaining blocker to the lead. Hosted CI on the actual candidate head is the final PR gate.

Check wire/schema parity, old consumer compatibility, exact vector selection, the original-receipt and occupied-probe round-2 edits, and whether native evidence actually supports the floor. Check that WP05 has all changed artifacts and active IDs.
