---
work_package_id: WP02
title: Repair
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- FR-008
- SC-002
- NFR-001
- C-002
planning_base_branch: fix/125-windows-pinned-identity
merge_target_branch: fix/125-windows-pinned-identity
branch_strategy: Planning artifacts for this mission were generated on fix/125-windows-pinned-identity. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/125-windows-pinned-identity unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-pinned-identity-01M8YJH2
base_commit: 97199253dfca9d9eff45878334cf994e2e808e90
created_at: '2026-12-03T19:48:35.808844+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/repair.go
create_intent:
- internal/install/repair_swap_test.go
- internal/install/repair_swap_fixture_windows_test.go
- internal/install/repair_swap_fixture_stub_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/repair.go
- internal/install/repair_test.go
- internal/install/repair_swap_test.go
- internal/install/repair_swap_fixture_windows_test.go
- internal/install/repair_swap_fixture_stub_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Repair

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

Bind the repair permission write and evidence read to their captured objects, and carry the
install root's accepted identity into the initial root fix.

Scope for this package is FR-002, FR-003, FR-008, SC-001 pairs 1–3, SC-002.

### T006: Add the repair hook and three Windows pairs on legacy behavior

- Put `repairSwapHook` in `repair.go`. Select the entry/DACL write, evidence read, or
  accepted-root handoff by boundary and path. Add the runtime-skipped tests in
  `repair_swap_test.go`.
- Pair 1 uses an entry routed through the verified DACL write, with a repairable DACL on both
  objects. Save the twin's original DACL bytes. Require unsafe-location refusal and unchanged
  bytes on the swap arm, and verify the original is repaired by the control.
- Pair 2 uses valid equivalent repair evidence and the real verified read. Require rejection
  of the twin bytes. When exercising the enclosing evidence check, isolate its fallback
  fixtures so independent valid evidence cannot cause a successful result. Require acceptance
  of the original in the control.
- Pair 3 swaps the install root after evidence succeeds and before `fix(root)`. Make the twin
  independently look eligible and repairable. Require unsafe refusal and no repair of the
  replacement root. The control accepts evidence and repairs the original root.
- Commit this compilable test-first change with legacy captures intact. A swap must reach the
  permission or trust decision and fail the behavioral assertion for that branch.

### T007: Pass the eager entry baseline through the DACL write

- Replace the historical observation around `repair.go:80` with the WP01 primitive and invoke
  the entry hook immediately after that capture.
- Feed that exact info into `RepairOwnerOnly` or `RepairPointerOwnerOnly`. The existing
  verified-handle implementation compares before changing a DACL.
- Keep optional-entry behavior and existing refusal and permission-reporting behavior. Keep
  the explicit pointer policy and distinguish an entry's type from the target's type.
- Correct the existing repair test oracle in `repair_test.go` only if its lazy path baseline
  would mask the regression. Use an independent handle-derived oracle for the new pairs.

### T008: Verify evidence bytes against their eager baseline

- At `readRepairEvidence` around `repair.go:263`, capture eagerly, invoke the hook at the
  boundary, and pass the captured regular-file info to `OpenVerifiedOwner`.
- Read only from the verified matching handle and retain the existing close and evidence
  fallback order.
- Keep individual evidence rejection and the enclosing no-evidence outcome distinct. The
  repair entry point keeps its current behavior if another legitimate evidence source
  succeeds.
- Preserve existing current-release and journal evidence formats and the accepted enumeration
  boundary.

### T009: Carry the accepted install root into its initial fix

- Capture the root at the initial directory check before `hasInstallEvidence`. Keep the
  existing root-missing and unsafe classifications.
- After evidence succeeds, invoke the root-handoff hook immediately before the first root fix.
  Pass the original observation through that `fix(root)` call instead of taking a new baseline
  there.
- Route the observed root through the same verified DACL write path and preserve optional
  capture behavior for other entries. Check the root mismatch before lock setup or traversal
  proceeds.
- Keep the managed-file metadata branch, journal binding, and traversal-parent work in #126.
  The root handoff here is the specific FR-003 carry.

### T010: Verify repair locally and collect the Windows evidence handoff

- Run focused repair regressions and `go test -count=1 ./internal/install`, then
  `GOOS=windows go vet ./internal/install` and
  `go test -count=1 -run '^TestSizeGate$' ./internal/buildgate`.
- Provide the three swap/control outcomes on each Windows head, the DACL byte comparison, the
  evidence rejection, and the root-handoff result. Keep a separate record of the expected
  refusal codes.
- Identify the converted repair observations and any deliberately deferred lines for the final
  SC-003 audit. Report install production line counts at the WP head and leave the integrated
  count to the mission check.

## Context

Depends on [WP01](WP01-platform-capture.md). Read [spec.md](../spec.md), including the
Amendments, [plan.md](../plan.md), [research.md](../research.md),
[data-model.md](../data-model.md), and [quickstart.md](../quickstart.md).

The caller's initial root check precedes evidence acceptance, while the original root fix
gains a fresh observation. The carried value ties these stages together. The evidence arm
demonstrates that a pathname replacement cannot make unobserved bytes eligible through the
original check.

The repair entry scenarios cover the DACL write and accepted-root handoff. The evidence read
can be exercised directly where that is the clearest way to assert that no bytes are accepted.
The narrower enumeration assumption from 18:45Z governs the deferred paths.

Before running either arm, use independent handle-derived witnesses to establish
distinct identities and equal type, contents, owner and DACL. Keep the original
available under a different name for a directory swap. Assert each rename or
replacement completes at the selected boundary before the caller resumes. Use
fresh, equivalent fixtures and the same caller and assertions in both arms,
with the control leaving the original in place. Avoid diagnostic comparisons
against an untouched legacy baseline before it reaches its real verifier.

`repairSwapHook` is the repair caller’s unexported package-level variable in `repair.go`. It
is nil in production. Dispatch it synchronously by boundary and fixture path,
with one nil guard per invocation, immediately after the caller's own capture
or at the specified identity handoff. Assign it only from a same-package
`_test.go` file. Tests and their ancestors stay serial, with no `t.Parallel`.
Wait for any hook users to finish and restore the previous value with
`t.Cleanup`. Keep the swap entry points in the portable `repair_swap_test.go`
and skip at runtime when `runtime.GOOS != "windows"`. If a fixture needs Windows-only
APIs, put those helpers in `repair_swap_fixture_windows_test.go` and provide matching
stubs in `repair_swap_fixture_stub_test.go` with a `//go:build !windows` constraint.

## Branch strategy

The planning base and merge target are `fix/125-windows-pinned-identity`. Use the
orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Keep the instrumented test-only commit and the fix commit distinct so the orchestrator can run
the existing Windows job on each SHA and retain both outcomes.

## Owned files

Use the frontmatter `owned_files`. The paths in `create_intent` cover the portable test
and reserve the fixture helper and stub if needed. The orchestrator owns shared evidence
and out-of-map ownership decisions. Raise an out-of-map edit before making it.

## Definition of Done

- Swap/TOCTOU detection on Windows refuses the DACL entry, evidence file and accepted-root
  replacements at their named boundaries.
- SC-002 compares the replacement DACL byte for byte, and the no-swap control demonstrates
  that repair changes the original entry as intended.
- All three positive controls exercise the intended repair, evidence or root path, with the
  original evidence fallback and refusal codes preserved.
- Swap tests are written first and committed before the fix in this WP. Keep two commits, test
  then fix. The test-only SHA retains the legacy behavior so Windows CI can show the intended
  red swap assertion and the passing unchanged control. Both arms pass on the fix SHA.
- `go test -count=1 ./internal/install` and `GOOS=windows go vet ./internal/install` pass. The
  executable size gate passes under the 8,240-line package limit and the measured count is
  recorded.
- The hook is local to the owned caller file. The untagged Windows tests skip on other OSes
  and restore the hook in cleanup.

## Risks

A fresh root observation inside the fix accepts the wrong object. A false control can succeed
through alternate evidence or through the managed-file early return. A lazy test oracle can
validate the replacement against itself. Snapshot the twin's DACL before the call and observe
the DACL after it returns.

## Reviewer guidance

Claude Sonnet reviews this WP for **swap/TOCTOU detection on Windows**. Cap review at two
rounds and route a remaining blocker to the lead. Verify the tested SHA, commands, outcomes
and evidence gaps. Claude Sonnet gives the final mission judgment after integrated review.

Trace the first root capture into `fix(root)` and through the same handle that can write its
DACL. Trace the evidence capture into the actual read handle. Verify that the entry fixture
exercises the write path and that the root swap happens only after accepted evidence.

Keep the review brief scoped to **swap/TOCTOU detection on Windows**. For
each assigned pair give the orchestrator the test-only and fixed SHAs, focused
test/subtest names, intended red assertion, and observed unchanged controls.
The orchestrator records the native Windows CI job links and logs. A build
failure or an unrelated refusal leaves the red evidence incomplete. Local
testing and Windows-targeted vet give build and regression evidence; the
existing native Windows CI job supplies the behavioral evidence.
