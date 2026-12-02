---
work_package_id: WP03
title: Launcher and install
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
- FR-012
- FR-013
- NFR-001
- NFR-002
- C-001
- C-002
- C-003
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
base_commit: 8bcb15101c717a3d334dec504654003d1145a79a
created_at: '2026-12-02T06:21:23.905431+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/launcher/
create_intent:
- internal/launcher/terminal_test.go
- internal/cli/seat_start_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/launcher/*.go
- internal/install/*.go
- internal/cli/*.go
- cmd/agent-bus/*.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Launcher and install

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

Build the terminal launch and operator CLI path from WP01’s frozen interfaces. Work in parallel with WP02 using those interfaces and local doubles until the server is available.

### T013: Implement native tmux launch-child modes and process observation

- Wire `launch-child` at the binary entry point for detached dispatch, `--check`, `--probe`, `--stop`, `--attach` and `--sign-in`. Limit terminal launch to Linux/macOS with Claude Code. Exercise argv and cwd boundaries without shell interpolation from workspace or title.
- Dispatch to exact `ab-<launch-id>` using an explicit private bus socket in an owner-only directory. Start the production server with a sanitized environment and user config disabled. Use the same endpoint, identity and exact target for the existing-session controls, using exact matching for probe/kill/attach.
- Apply WP01's tested floor in `--check`. Cover upstream suffixes, older and unrecognized versions, cold server and last-session shutdown. Only native-verified missing-session or expected no-server diagnostics on the owned endpoint establish absence. Denied, ambiguous, failed switch and timeout cases are unknown.
- Test a neighboring name survives stop and a harmless default-server sentinel never reaches the stub provider on the production private endpoint. Capture scoped observations without exposing child proof or dumping the process environment.

### T014: Configure prerequisites and isolate provider authority

- Add `install configure --terminal-program`, `--launch-account` and `--account-switch-program` and preserve old conversation-only config. Default to tmux and direct invocation under the invoking user.
- Check tmux/version, provider login, probe access and workspace read/write/enter under the launch identity before attempting reservation. Require any configured account switch to be non-prompting for the programmatic modes. Keep operator attach and sign-in interactive.
- Use an explicit private input and owner-only conversation launch material with child-only authority. Scope child-local wake config to the launch. Keep proof and operator authority out of argv, unrelated config, output and MCP stdout, including same-user launch.
- Test missing workspace/configure, interactive join approval, unavailable switch, unavailable provider and full-role wait choices before a reservation is made. Record optional switch gaps independently of baseline acceptance.

### T015: Implement operator selection and the public seat CLI

- Wire seat configure, pause, report and status through the frozen HTTP operations and a single CLI envelope. Keep typed choices executable and preserve refusal versus uncertainty and their exit codes.
- Resolve an explicit seat or get the deterministic numbered operator menu for ambiguous or invalid project/role input. Include separately selectable seats sharing the same project and role. Invalid input reoffers the menu and creates no reservation. Send a valid selection through the ordinary start path.
- For a fresh attempt against an occupied seat, pin launch and epoch and probe on the seat's own machine/account. Send the new observation with its launch ID, epoch, outcome and time in the keyed start request. Preserve the historical result for settled replay.
- Supply the join/status helpers and launch-bound entry-point wiring for WP04. Keep their shared interfaces at the WP01 boundary and prove normal conversation-only commands still work.

### T016: Persist the attempt and fence dispatch across retry and crash

- Publish the local attempt and private proof durably before posting `seat.start`. Preserve the key and local attempt across a lost reply. Reuse the existing attempt lock and serialize dispatch, stop and recovery evidence for the same launch journal.
- Immediately before dispatch require the owning attempt, undispatched journal, matching launch in starting state, original epoch and clear hold. Persist dispatch intent before invoking the child. Only that owner may dispatch once. An invocation whose completion was lost remains possibly dispatched and cannot be reissued.
- In new and resume modes, use the reserved conversation and seat title. Resume uses saved continuity under a fresh launch and refuses invalid or missing continuation without creating a conversation.
- Test competing attempts, hold/epoch change before dispatch, crash after intent and crash after spawn with no completion recorded, late fake launch after an earlier absence, and a lost server reply. Assert exact spawn and conversation counts.

### T017: Resolve the original receipt and reconcile pinned stop and status

- Treat a reservation as intermediate. While waiting, replay the original keyed request with the saved attempt. Derive the result from that receipt. A ready replacement cannot turn a previously released launch into success. Keep the reservation and ID across the join deadline, and offer consent attach when dispatch ended, the process is alive and join has not arrived.
- For confirmed abandonment and stop-before-join, make the replacement ready before resolution. Assert that both the waiting CLI and `start --attempt` return historical `state_conflict` at exit 2, with zero dispatches on resolution or replay. Exercise changed-state warning and current view without replacing the historical result.
- For stop, pin launch ID and hold epoch, invoke scoped stop, probe that launch, then send the keyed stop report. For operator status, read scope, probe unresolved launch, send any supported keyed report and read back. Keep the pure GET side-effect-free.
- Report genuine dispatch completion or abandonment from the journal or an explicit operator report following failure. Establish absence only from a later scoped observation. Denied probes and absence without dispatch end keep the reservation. Test late stop against replacement and incomplete dispatch evidence.

### T018: Collect CLI, launcher and native review evidence

- Run focused launcher, install, CLI and binary tests, applicable WP01 vectors with doubles, and the isolated native tmux smoke where available. Record WP head, vectors, dispatch counts and gaps. Pass restricted loopback runs to the orchestrator.
- Capture the exact resolved version and native classification observations. Hand WP05 the smoke entry point, evidence capture expectations and the version floor from WP01.
- Measure actual deltas at the component gates, including binary entry counted with CLI. Bring an overage or out-of-map need to the lead before editing another surface.

## Context

Depends on [WP01](WP01-contract-cut-and-feasibility.md). Read [spec.md](../spec.md), [plan.md](../plan.md), including both post-plan folds, and [research.md](../research.md). The integration base is `129ba4e`.

## Branch strategy

The planning base and merge target are `feat/slice-4b-seats`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Definition of Done

- Native modes operate on the exact private target and preserve child authority boundaries.
- Preflight and menu selection are pure until a valid choice reaches reservation. Journaled replay creates at most one process.
- Waiting and explicit replay return the original refusal even after replacement, and local focused evidence covers both crash windows.

## Risks

Default tmux server state, quoting, and exit-code-only probes can yield incorrect targeting or evidence. A fresh status view can obscure an original refusal. A recorded dispatch intent is already enough to prevent automatic reissue.

## Reviewer guidance

WP approval requires independent Codex Astra (`gpt-6.2-astra`) code review at medium effort and LOCAL evidence against the WP head. Use the [evidence model](../plan.md#native-terminal-and-evidence-model). Record the tested commit, commands and outcomes, focused tests, vector IDs and gaps. Rank findings by likelihood and apply the plan’s lean blocker rule. Cap review at two rounds and route any remaining blocker to the lead. Hosted CI on the actual candidate head is the final PR gate.

Inspect private endpoint and subprocess inputs, version and probe diagnostics, non-prompting account switching, durable dispatch ordering, both original-receipt paths, and stop/recovery evidence from the pinned target.
