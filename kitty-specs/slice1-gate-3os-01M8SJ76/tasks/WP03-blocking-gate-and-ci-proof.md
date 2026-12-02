---
work_package_id: WP03
title: Blocking gate and native CI proof
dependencies:
- WP02
requirement_refs:
- FR-004
- NFR-001
- NFR-002
- C-001
- C-002
- C-003
- SC-003
planning_base_branch: feat/89-slice1-3os
merge_target_branch: feat/89-slice1-3os
branch_strategy: Planning artifacts for this mission were generated on feat/89-slice1-3os. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/89-slice1-3os unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice1-gate-3os-01M8SJ76
base_commit: 38779dbf8c877b4f4965b64a532c1167e4af508b
created_at: '2026-12-02T00:03:55.128503+00:00'
subtasks:
- T009
- T012
- T013
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- internal/buildgate/vectorgate/slice1_seed_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/README.md
- internal/buildgate/vectorgate/slice1_seed_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Blocking gate and native CI proof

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

Make the Slice-1 gate blocking on all three runners, add local classification and exit-status tests, and document OS coverage.

### T009: Blocking gate

- Remove job-level `continue-on-error` from the Slice-1 `vectors` job in `.github/workflows/ci.yml` as a recorded out-of-map edit. WP01 owns discovery wiring and WP03 removes tolerance once WP02 closes discovery.
- Verify that each named OS check retains `fail-fast: false`, both native binary builds, `all-ci`, `--require-zero-gaps`, Bash pipeline failure propagation and the unconditional summary.
- Leave branch protection outside the mission. Blocking means a named red check that maintainers honor by convention when the managed gate fails.

### T012: Classification and exit status

Add test-only cases in `internal/buildgate/vectorgate/slice1_seed_test.go` that exercise the existing `classify` and `exitCode` paths. Assert status 1 and the expected classification for a product failure and for a non-OS harness gap under `--require-zero-gaps`, and status 0 for a clean result. Keep existing mixed, nested, unexpected-pending and missing-ID controls.

### T013: Document OS coverage

Update `docs/design/slice-1-contracts/README.md` to describe the three native managed legs, both binaries and accounting for the approved OS exclusions.

## Context

Read [spec.md](../spec.md) and [plan.md](../plan.md). Use WP02’s approved pin as the baseline.

## Branch strategy

The planning base and merge target are `feat/89-slice1-3os`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. Removing tolerance in WP01’s `.github/workflows/ci.yml` is a recorded out-of-map edit. Notify the lead before editing and record the rationale. Preserve the frozen package.

## Definition of Done

- Every Slice-1 leg is blocking and preserves the diagnostics and independent execution.
- The diff includes the coverage wording and test-only cases. The frozen package stays intact.
- The local checks in the [evidence model](../plan.md#evidence-model) pass.

## Reviewer guidance

Codex Astra approves on code review and the local checks in the [evidence model](../plan.md#evidence-model). Check removal of tolerance, preserved matrix diagnostics, classification and exit status, and the coverage wording.
