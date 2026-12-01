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
- SC-002
- SC-003
planning_base_branch: feat/89-slice1-3os
merge_target_branch: feat/89-slice1-3os
branch_strategy: Planning artifacts for this mission were generated on feat/89-slice1-3os. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/89-slice1-3os unless the human explicitly redirects the landing branch.
subtasks:
- T009
- T010
- T011
- T012
- T013
history: []
agent_profile: implementer-ivan
agent: codex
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

The implementer runs on Codex. Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any network. Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Make the Slice-1 gate blocking on all three runners. On the discovery draft PR, prove with separate CI runs that a single product failure and a single non-OS harness gap each fail one named OS check. Prove a clean three-OS recovery after each seed and hand off the coverage records for the lead’s final PR check.

### T009: Blocking gate

- Remove job-level `continue-on-error` from the Slice-1 `vectors` job in `.github/workflows/ci.yml` as a recorded out-of-map edit. WP01 owns discovery wiring and WP03 removes tolerance once WP02 closes discovery.
- Verify that each named OS check retains `fail-fast: false`, both native binary builds, `all-ci`, `--require-zero-gaps`, Bash pipeline failure propagation and the unconditional summary.
- Leave branch protection outside the mission. Blocking means a named red check that maintainers honor by convention when the managed gate fails.
- Hand off the unseeded WP03 lane revision for code review. The orchestrator verifies the discovery branch contains the WP02 SHA approved against its candidate evidence, then merges and publishes the approved WP03 head after both hygiene checks pass.

### T010: Product failure and clean recovery

- On `discovery/89-slice1-3os` after the orchestrator merges the approved WP03 lane head atop the approved WP02 evidence revision, ask the orchestrator to run one isolated and reversible temporary harness or candidate-binary change. Use one applicable vector on one OS, so the managed gate records a real product failure by vector ID.
- Preserve the frozen package and effective selection during the experiment. A build or setup error does not qualify. Verify that the named check is red from the managed gate, the classification shows the intended single product failure, and both sibling checks are green.
- Before each seed or recovery push, the orchestrator runs `go run ./cmd/hygiene` and `go run ./cmd/hygiene --range origin/main..HEAD` on the exact discovery revision and records both passing results.
- Record the discovery head, base and tested PR merge SHAs, run ID and attempt, vector ID, reported classification, gate status and all three named check conclusions.
- Have the orchestrator remove the seed and verify an unseeded run with all three checks green. Record recovery using the same run and SHA fields. Finish this run before introducing the second seed.

### T011: Non-OS harness gap and clean recovery

- On the same draft PR branch with the blocking workflow and WP02 fixes, ask the orchestrator to run a distinct temporary harness or binary change for one applicable vector on one OS. Use a pending capability with a non-OS reason and a matching managed result so the vector is classified as a harness gap.
- Verify the gate reports exactly the intended non-OS gap and names the vector. The named leg must be red through `--require-zero-gaps` with both sibling checks green. A product failure, missing ID, unsupported OS exclusion or setup error does not satisfy this proof.
- Before pushing either the second seed or its recovery, the orchestrator runs and records both passing hygiene checks from T010 on that revision.
- Record the same run, SHA, vector and check evidence as the first proof. Remove the second seed and record a second unseeded run in which all three checks are green.
- Ensure both temporary changes are absent from the work package landing diff. The orchestrator coordinates any temporary out-of-map seed changes with the lead before applying them.

### T012: Supporting classification and exit-status checks

- Add the Go test helper `internal/buildgate/vectorgate/slice1_seed_test.go` for the two seed cases and recovery. Exercise the existing `classify` and `exitCode` paths with synthetic results matching the red-check runs. Keep the helper test-only.
- Assert that a product failure is classified as such and exits with status 1. Assert that a matching non-OS pending capability yields a harness gap and status 1 with zero gaps required.
- Assert that the recovered result passes without failures or gaps and has status 0. Keep existing mixed, nested, unexpected-pending and missing-ID controls. Use these checks to verify the seed design and support the hosted results.
- Collect the focused unit-test results alongside both hosted red runs and both hosted clean recoveries.

### T013: OS coverage and final evidence

- Update the OS coverage text in `docs/design/slice-1-contracts/README.md` to describe the three native managed legs, candidate and format-2 binaries, and how the exact approved OS exclusions are accounted for.
- Hand off both seeded results and both clean recoveries so the orchestrator can record them and the lead can close the draft unmerged after proof. The draft stays open through the second recovery.
- For the post-mission lead check after consolidation and any review fixes, the orchestrator verifies all three required-by-convention checks on the actual final PR head from `feat/89-slice1-3os` to `main`. Report each leg's totals and IDs with any relevant reasons. Passed vectors plus the exact pinned and justified exclusions must account for all selected IDs on each OS, with zero gaps and zero product failures.
- Keep the full mission diff available for the post-merge, read-only Codex Astra review on `feat/89-slice1-3os` before it reaches `main`. The orchestrator records review results, folds significant findings and coordinates the one Sonnet final judgment in the plan.

## Context

Read `kitty-specs/slice1-gate-3os-01M8SJ76/{spec.md,plan.md,research.md}`, especially post-plan fold B4. Use WP02's approved exclusions and native evidence as the clean baseline. Both seeded runs must exercise the actual draft PR workflow for SC-003. WP02 provides SC-002 native evidence. The post-mission lead check verifies it again on the final PR.

## Branch strategy

The planning base and merge target are both `feat/89-slice1-3os`. The orchestrator allocates execution worktrees by computed lane in finalized `lanes.json` and supplies the assigned workspace. Never rebase. The orchestrator started `discovery/89-slice1-3os` at WP01’s approved lane SHA and merged the WP02 candidate before review. Verify that the WP02 candidate on discovery is the SHA Astra approved against its evidence run before merging the approved WP03 lane head. Record the approved lane branches and SHAs and the resulting discovery head SHA. Run and record both hygiene checks before pushing the WP03 integration. Commit both seeds and both recoveries only on discovery. Consolidation consumes the finalized lane branches as usual. The final PR uses `feat/89-slice1-3os` and targets `main`.

## Owned files

Use the frontmatter `owned_files`. Removing tolerance from `.github/workflows/ci.yml` is a recorded out-of-map edit because WP01 owns discovery wiring and WP03 activates blocking after WP02. Post the edit to the lead first and record that rationale. Any temporary harness or binary seed outside the ownership map belongs to the orchestrator and requires advance notice to the lead and a recorded rationale. Keep the frozen package intact. The orchestrator records CI evidence in the research log.

## Gates (per WP)

- Two separate hosted red-check proofs on the draft PR with product failure first and non-OS harness gap second, plus a three-green recovery after each.
- Focused classification and exit-status tests, exact exclusion and `ci:false` guards, and the applicable Go tests, freeze guards and `TestSizeGate`.

## Definition of Done

- All Slice-1 legs are blocking and preserve the discovery diagnostics and independent execution.
- The two seeded red runs on `discovery/89-slice1-3os` use the workflow as WP03 leaves it. Each shows exactly the expected classification on a named red leg and two green siblings. The recovery after each seed, including the final clean recovery, shows all three green on that same workflow.
- The landing diff contains the coverage wording and test-only support. Both temporary seeds are absent and the frozen package is intact.
- The orchestrator has recorded both proofs, their clean recoveries, and pre-push hygiene results, and the lead closes the draft unmerged after proof.

## Risks

A seed can fail setup, change selection or affect both siblings, invalidating the proof. A temporary change can leak into the landing diff. A red run conclusion alone does not establish the affected vector or failure class. Review the raw gate summary and confirm the head of each recovery.

## Reviewer guidance

Codex Astra reviews the unseeded lane diff before the orchestrator merges the approved revision into discovery for proof. Astra verifies the removal of tolerance and traces each hosted run to the expected workflow, tested SHA, vector ID and failure class. Check both clean recoveries against the workflow as WP03 leaves it and the approved exact pin. Confirm the final recovery follows the second seed removal and the WP03 landing diff contains no seed. Check the publisher’s hygiene results for every seed and recovery revision. The final mission PR’s CI belongs to the post-mission lead check. Verify the unit checks and size/freeze evidence as well as the CI outcomes.
