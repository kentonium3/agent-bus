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

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any network. Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Make the Slice-1 gate blocking on all three runners. On the discovery draft PR, prove with separate CI runs that a single product failure and a single non-OS harness gap each fail one named OS check. Prove a clean three-OS recovery after each seed and deliver final coverage evidence.

### T009: Blocking gate

- Remove job-level `continue-on-error` from the Slice-1 `vectors` job in `.github/workflows/ci.yml` as a recorded out-of-map edit. WP01 owns discovery wiring and WP03 removes tolerance once WP02 closes discovery.
- Verify that each named OS check retains `fail-fast: false`, both native binary builds, `all-ci`, `--require-zero-gaps`, Bash pipeline failure propagation and the unconditional summary.
- Leave branch protection outside the mission. Blocking means a red Slice-1 check required by convention when the managed gate fails.
- Hand the unseeded blocking workflow and WP02 fixes to the orchestrator for the draft PR branch.

### T010: Product failure and clean recovery

- On the draft discovery PR branch with the WP02 fixes and WP03 blocking workflow, ask the orchestrator to run one isolated and reversible temporary harness or candidate-binary change. Use one applicable vector on one OS, so the managed gate records a real product failure by vector ID.
- Preserve the frozen package and effective selection during the experiment. A build or setup error does not qualify. Verify that the named check is red from the managed gate, the classification shows the intended single product failure, and both sibling checks are green.
- Record the tested head and merge SHA, run ID and attempt, vector ID, reported classification, gate status and all three named check conclusions.
- Have the orchestrator remove the seed and verify an unseeded run with all three checks green. Record recovery using the same run and SHA fields. Finish this run before introducing the second seed.

### T011: Non-OS harness gap and clean recovery

- On the same draft PR branch with the blocking workflow and WP02 fixes, ask the orchestrator to run a distinct temporary harness or binary change for one applicable vector on one OS. Use a pending capability with a non-OS reason and a matching managed result so the vector is classified as a harness gap.
- Verify the gate reports exactly the intended non-OS gap and names the vector. The named leg must be red through `--require-zero-gaps` with both sibling checks green. A product failure, missing ID, unsupported OS exclusion or setup error does not satisfy this proof.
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
- On the final PR from `feat/89-slice1-3os` to `main`, have the orchestrator verify all three required-by-convention checks pass. Report each leg's totals and IDs with any relevant reasons. Passed vectors plus the exact pinned and justified exclusions must account for all selected IDs on each OS, with zero gaps and zero product failures.
- Keep the full mission diff available for the post-merge, read-only Codex Astra review on `feat/89-slice1-3os` before it reaches `main`. The orchestrator records review results, folds significant findings and coordinates the one Sonnet final judgment in the plan.

## Context

Read `kitty-specs/slice1-gate-3os-01M8SJ76/{spec.md,plan.md,research.md}`, especially post-plan fold B4. Use WP02's approved exclusions and native evidence as the clean baseline. Both seeded runs must exercise the actual draft PR workflow for SC-003. Clean final PR evidence closes SC-002.

## Branch strategy

The planning base and merge target are both `feat/89-slice1-3os`. The orchestrator allocates execution worktrees by computed lane in finalized `lanes.json` and supplies the assigned workspace. Never rebase. The temporary seeded and unseeded proof runs use the draft discovery PR branch managed by the orchestrator. The final PR uses `feat/89-slice1-3os` and targets `main`.

## Owned files

Use the frontmatter `owned_files`. Removing tolerance from `.github/workflows/ci.yml` is a recorded out-of-map edit because WP01 owns discovery wiring and WP03 activates blocking after WP02. Post the edit to the lead first and record that rationale. Any temporary harness or binary seed outside the ownership map belongs to the orchestrator and requires advance notice to the lead and a recorded rationale. Keep the frozen package intact. The orchestrator records CI evidence in the research log.

## Gates (per WP)

- Two separate hosted red-check proofs on the draft PR with product failure first and non-OS harness gap second, plus a three-green recovery after each.
- Focused classification and exit-status tests, exact exclusion and `ci:false` guards, and the applicable Go tests, freeze guards and `TestSizeGate`.
- Clean final PR evidence with zero product failures and gaps on Linux, macOS and Windows, and every selected ID reconciled.

## Definition of Done

- All Slice-1 legs are blocking and preserve the discovery diagnostics and independent execution.
- Each seeded run shows exactly the expected classification on a named red leg and two green siblings. Both recoveries show all three green.
- The landing diff contains the coverage wording and test-only support. Both temporary seeds are absent and the frozen package is intact.
- The orchestrator has recorded proof and recovery, the draft is closed unmerged, and the clean final PR evidence satisfies SC-002.

## Risks

A seed can fail setup, change selection or affect both siblings, invalidating the proof. A temporary change can leak into the landing diff. A red run conclusion alone does not establish the affected vector or failure class. Review the raw gate summary and confirm the head of each recovery.

## Reviewer guidance

Codex Astra verifies the removal of tolerance and traces each hosted run to the expected workflow, tested SHA, vector ID and failure class. Check that both recoveries ran after their respective seed removals, the clean final diff contains no seed, and the final three-OS results match the approved exact pin. Verify the unit checks and size/freeze evidence as well as the CI outcomes.
