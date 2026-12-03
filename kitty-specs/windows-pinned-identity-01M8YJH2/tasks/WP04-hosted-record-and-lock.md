---
work_package_id: WP04
title: Hosted record and lock
dependencies:
- WP01
requirement_refs:
- FR-006
- FR-007
- FR-008
- NFR-001
planning_base_branch: fix/125-windows-pinned-identity
merge_target_branch: fix/125-windows-pinned-identity
branch_strategy: Planning artifacts for this mission were generated on fix/125-windows-pinned-identity. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/125-windows-pinned-identity unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-pinned-identity-01M8YJH2
base_commit: d42f2631762933cf1bc114863a0f99b5db8f1c33
created_at: '2026-12-03T19:48:58.117071+00:00'
subtasks:
- T016
- T017
- T018
- T019
- T020
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/hosted_feature.go
create_intent:
- internal/install/hosted_feature_swap_test.go
- internal/install/hosted_feature_swap_fixture_windows_test.go
- internal/install/hosted_feature_swap_fixture_stub_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/hosted_feature.go
- internal/install/hosted_feature_test.go
- internal/install/hosted_feature_swap_test.go
- internal/install/hosted_feature_swap_fixture_windows_test.go
- internal/install/hosted_feature_swap_fixture_stub_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Hosted record and lock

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

Use coherent capture for the hosted feature record and lock. Refuse the observed replacement
and distinguish confirmed lock absence from any other unsafe capture failure.

Scope for this package is FR-006, FR-007, FR-008, NFR-001, SC-001 pairs 6–7.

### T016: Stage both hosted pairs at the legacy split-observation boundary

- Put `hostedFeatureSwapHook` in `hosted_feature.go`. Dispatch by path and boundary for the
  hosted record read and pre-acquire lock observation. Put both pairs in
  `hosted_feature_swap_test.go`. Reuse the existing hosted-read open callback to reach the
  real verifier.
- On the test-only head, run the hook inside the legacy `lstatPinned` flow after successful
  path `Lstat` and before the ignored self-comparison. Set up ordinary non-reparse files so
  the first stat uses the lazy path.
- Establish that identity is still deferred when the hook runs. Hold no fixture reader or
  verifier handle across the legacy reopen. Observe the self-comparison result without
  changing its effect on the caller.
- After the legacy comparison, verify its cached ID against independent handle-derived
  witnesses. The swap arm must cache B and the unchanged arm must cache A. Keep diagnostic
  comparisons off the baseline until its original self-comparison has run.
- Commit the instrumented legacy behavior and tests first. A hook after the old helper returns
  is too late for the required red proof.

### T017: Assert real record and lock outcomes with unchanged controls

- Pair 6 exercises the real hosted record verifier. With matching valid bytes and DACLs, the
  old swap arm must accept B and fail the unsafe assertion. The original-record control must
  read A successfully.
- Pair 7 swaps the existing lock before acquisition. Keep the lock fixture valid for the real
  acquisition path. The old swap arm must acquire against B and fail the refusal assertion.
  The no-swap control acquires A and releases it.
- Collect and release any unexpected lock acquired by the failing arm so it cannot poison
  subsequent tests. Compare the intended object IDs and record the actual old-head outcome for
  each boundary.
- Preserve the same fixture construction and refusal assertions after the fix. Relocate the
  hook to immediately after successful coherent capture has closed its handle.

### T018: Replace the hosted record capture and test unsafe and absent projections

- Replace the historical hosted-file observation near line 131 with the platform primitive.
  Pass that exact observation to the existing open callback.
- Use the existing `unsafe` health for mismatch or a Windows capture failure other than
  confirmed absence. Preserve the normal absent-record projection and existing content and
  size checks.
- Add a Windows regression through the normal hosted-record read and projection path. With
  the suite otherwise valid and current, force a deterministic initial record capture error
  and verify it does not match `os.ErrNotExist`. Require `unknown / feature_record / unsafe`.
  As the positive control, leave the record genuinely absent with the same valid suite and
  require the existing `off / default / ok` projection. Keep this regression separate from
  the eight swap/control pairs and the lock capture-error check.
- Keep the callback and record decoder on their normal path. Keep the wire shape and ordinary
  Unix behavior intact.
- Retire the legacy `lstatPinned` helper once all hosted users move to the shared platform
  function.

### T019: Fence lock acquisition on trusted capture and test absence

- Capture before locking. Only `errors.Is(err, os.ErrNotExist)` can take the absent-entry
  path. Any other initial capture error returns the existing unsafe config response before
  acquisition.
- On an existing baseline, check the post-acquire eager observation for identity,
  ordinary-file type and the existing suite-current guard. Release on refusal. Preserve the
  busy result from genuine lock contention.
- Test a deterministic capture failure on an existing entry and observe the lock acquisition
  call boundary. Require zero attempts as well as the expected unsafe result, since
  acquisition failure alone can yield that same result. Keep boundary instrumentation local to
  the owned file and serial test.
- Test confirmed absence separately and require the existing create-and-acquire path. Preserve
  lock-release cleanup in both tests. The open-existing/disappearance enhancement stays in
  #126.

### T020: Verify hosted behavior and capture both Windows heads

- Run hosted regressions and `go test -count=1 ./internal/install`,
  `GOOS=windows go vet ./internal/install`, and
  `go test -count=1 -run '^TestSizeGate$' ./internal/buildgate`.
- Report both cached-ID diagnostics and intended behavioral failure on the test-only Windows
  head, with both unchanged controls passing at that SHA. Confirm all four arms pass on the
  fixed head.
- Record the hosted-record unsafe and absent projections, the lock’s zero-acquisition and
  confirmed-absence outcomes, the install production count, and removal of the local helper
  for SC-003.
- If the Windows fixture never exercised lazy caching as required, record the evidence gap
  before review. Use the existing native Windows CI job and the evidence checklist in
  quickstart.

## Context

Depends on [WP01](WP01-platform-capture.md). Read [spec.md](../spec.md), including the
Amendments, [plan.md](../plan.md), [research.md](../research.md),
[data-model.md](../data-model.md), and [quickstart.md](../quickstart.md).

The legacy helper can appear to pin an ID while taking metadata from A and resolving identity
against B. The pre-fix seam intentionally runs before that resolution, and the fixed seam
follows the coherent observation. The lock's held handle denies delete sharing, so the lock
swap must run before acquisition.

The record and lock absence decisions are separate from the two swap/control pairs. The
acquisition-boundary observation distinguishes an early fail-closed result from a later lock
failure.

Before running either arm, use independent handle-derived witnesses to establish
distinct identities and equal type, contents, owner and DACL. Keep the original
available under a different name for a directory swap. Assert each rename or
replacement completes at the selected boundary before the caller resumes. Use
fresh, equivalent fixtures and the same caller and assertions in both arms,
with the control leaving the original in place. Avoid diagnostic comparisons
against an untouched legacy baseline before it reaches its real verifier.

`hostedFeatureSwapHook` is the hosted record and lock caller’s unexported package-level variable in `hosted_feature.go`. It
is nil in production. Dispatch it synchronously by boundary and fixture path,
with one nil guard per invocation, immediately after the caller's own capture
or at the specified identity handoff. Assign it only from a same-package
`_test.go` file. Tests and their ancestors stay serial, with no `t.Parallel`.
Wait for any hook users to finish and restore the previous value with
`t.Cleanup`. Keep the swap entry points in the portable `hosted_feature_swap_test.go`
and skip at runtime when `runtime.GOOS != "windows"`. If a fixture needs Windows-only
APIs, put those helpers in `hosted_feature_swap_fixture_windows_test.go` and provide matching
stubs in `hosted_feature_swap_fixture_stub_test.go` with a `//go:build !windows` constraint.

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

- Swap/TOCTOU detection on Windows refuses the hosted record and pre-acquire lock
  replacements. Both unchanged controls traverse the real verifier or lock.
- The test-only Windows evidence shows each legacy lazy reopen accepting the intended object
  ID in its respective arm. The fixed head uses one platform capture definition with
  `lstatPinned` removed.
- The record capture regression reports unsafe on a non-absence error and preserves the
  absent projection on confirmed absence. The lock capture regression records zero acquisition
  attempts on a non-absence error and still creates and acquires the lock on confirmed absence.
- Swap tests are written first and committed before the fix in this WP. Keep two commits, test
  then fix. The test-only SHA retains the legacy behavior so Windows CI can show the intended
  red swap assertion and the passing unchanged control. Both arms pass on the fix SHA.
- `go test -count=1 ./internal/install` and `GOOS=windows go vet ./internal/install` pass. The
  executable size gate passes under the 8,240-line package limit and the measured count is
  recorded.
- The hook is local to the owned caller file. The untagged Windows tests skip on other OSes
  and restore the hook in cleanup.

## Risks

A reader or lock handle held during the legacy lazy reopen can spoil the unchanged control. A
diagnostic comparison too early can resolve the ID before the swap. An unsafe result after a
failed acquisition can conceal entry into the forbidden absence branch.

## Reviewer guidance

Claude Sonnet reviews this WP for **swap/TOCTOU detection on Windows**. Cap review at two
rounds and route a remaining blocker to the lead. Verify the tested SHA, commands, outcomes
and evidence gaps. Claude Sonnet gives the final mission judgment after integrated review.

Inspect both old-head and fixed hook placements and the native lazy-cache evidence. Check
the record’s unsafe and absent projections. Require zero lock acquisition attempts for a
non-absence capture failure, verify that a post-acquire mismatch releases the lock, and check
the lock’s normal absence and busy outcomes.

Keep the review brief scoped to **swap/TOCTOU detection on Windows**. For
each assigned pair give the orchestrator the test-only and fixed SHAs, focused
test/subtest names, intended red assertion, and observed unchanged controls.
The orchestrator records the native Windows CI job links and logs. A build
failure or an unrelated refusal leaves the red evidence incomplete. Local
testing and Windows-targeted vet give build and regression evidence; the
existing native Windows CI job supplies the behavioral evidence.
