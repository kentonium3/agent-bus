---
work_package_id: WP05
title: Staging
dependencies:
- WP01
- WP03
requirement_refs:
- FR-005
- FR-008
- FR-010
- SC-001
- SC-003
- SC-004
- NFR-001
- NFR-002
planning_base_branch: fix/125-windows-pinned-identity
merge_target_branch: fix/125-windows-pinned-identity
branch_strategy: Planning artifacts for this mission were generated on fix/125-windows-pinned-identity. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/125-windows-pinned-identity unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-pinned-identity-01M8YJH2
base_commit: 4ec824806e9e6c46953150f7061ba6b7dd8619a8
created_at: '2026-12-03T21:08:19.970471+00:00'
subtasks:
- T021
- T022
- T023
- T024
- T025
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/stage.go
create_intent:
- internal/install/stage_swap_test.go
- internal/install/stage_swap_fixture_windows_test.go
- internal/install/stage_swap_fixture_stub_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/stage.go
- internal/install/stage_test.go
- internal/install/stage_swap_test.go
- internal/install/stage_swap_fixture_windows_test.go
- internal/install/stage_swap_fixture_stub_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - Staging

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

Bind `stageRelease` verification and discard eligibility to the existing final directory's
first observation. Preserve valid reuse and the recovery path for verified corrupt contents.

Scope for this package is FR-005, FR-008, FR-010, SC-001 pair 8.

### T021: Add the through-stageRelease Windows swap and recovery control

- Put `stageReleaseSwapHook` in `stage.go` and invoke it after the first successful
  existing-final observation. Use `stage_swap_test.go` for the Windows swap and
  no-swap pair.
- Build equivalent owner-only final directories with corrupt contents eligible for the
  existing discard policy. Keep the original under a different name and swap in its equivalent
  twin before verification. Supply a valid replacement release source so legacy recovery can
  complete.
- Drive both arms through `stageRelease`. On legacy behavior the swap can fall through to
  discard and publish, failing the unsafe assertion. The same-fixture control recovers the
  unchanged corrupt original through the existing path.
- Assert fixed behavior with the existing unsafe-location refusal, the twin's identity and
  contents still at the final name, and zero final-directory discard and publication attempts.
- Commit the compilable test and legacy hook placement first. Keep the unchanged valid-release
  reuse regression separate from the corrupt recovery pair.

### T022: Carry the existing final directory's identity into rooted verification

- Capture the first existing-final observation near `stage.go:101` and pass it through to the
  verification around `stage.go:192`. Verify the opened root against that original observation
  before accepting any contents.
- Use the platform eager capture when the verifier needs its own baseline. Retain the existing
  rooted and handle-based checks for release files and verify the release's ownership and
  modes.
- Distinguish verified valid, verified corrupt, and identity unsafe or unestablished. Keep the
  boolean behavior of existing verifier callers through the shared checks.
- Keep first-observation absence behavior for staging a new release. Use the existing
  unsafe-location refusal for a mismatch through `stageRelease`.

### T023: Stop cleanup and publication on an unsafe final identity

- Return on identity refusal before final cleanup or publication can run. Preserve the
  verified-valid reuse path and only route verified corrupt contents into its existing
  recovery path.
- Compare the final directory at the cleanup re-check to the original observation before any
  discard of known corrupt content. Refuse when identity cannot be established. Leave the
  existing rooted cleanup and content allowlist policy in place.
- Keep the WP03 registration inventory as a prerequisite for cleanup. Honor its existing
  error/report outcome and overlap refusal. Preserve the fresh-staging and apply handoff scope
  assigned to #126.
- Use the existing publication checkpoint and a narrow observation of entry to the
  final-discard call to prove zero attempts. Validate the observers in the recovery control
  and also verify the twin and contents directly.

### T024: Verify valid reuse, corrupt recovery and shared staging behavior

- Exercise an unchanged valid final release and require reuse. Exercise the no-swap corrupted
  final as the positive control for cleanup and fresh publication.
- Confirm that the original size, manifest, hash, permission and owner checks still run.
  Exercise the existing registered-bus-root cleanup refusal with the WP03 result.
- Keep the dedicated cleanup re-check pair with #126. Pair 8 covers the first existing-final
  observation through verifier refusal at the normal staging entry point.
- Check unchanged callers of the boolean wrapper through package regressions. Preserve
  existing refusal codes and source handling for unmodified paths.

### T025: Collect native staging evidence and final audit inputs

- Run staging regressions and `go test -count=1 ./internal/install`,
  `GOOS=windows go vet ./internal/install`, and
  `go test -count=1 -run '^TestSizeGate$' ./internal/buildgate`.
- Record Windows red and green for the staging pair, the unchanged valid reuse result, and the
  direct identity/content and branch-attempt evidence for refusal.
- Trace the first observation and verifier-only observation for the SC-003 audit. Record the
  install production count and the WP03 cleanup dependency evidence.
- Hand off the final combined install count and evidence inventory to the orchestrator for the
  final audit, Windows all-pairs run, and SC-004 matrix.

## Context

Depends on [WP01](WP01-platform-capture.md) and [WP03](WP03-service-registration.md). Read
[spec.md](../spec.md), including the Amendments, [plan.md](../plan.md),
[research.md](../research.md), [data-model.md](../data-model.md), and
[quickstart.md](../quickstart.md).

A new verifier observation can accept a replacement installed after the existing-final check.
A boolean false also lets the outer caller treat an unsafe identity as corrupt content. The
carried observation and distinct unsafe result close those two paths.

WP03 is a direct dependency because final-directory cleanup consumes the registration
inventory. Keep the cleanup safety check and its WP03 error behavior in the normal staging
path.

Before running either arm, use independent handle-derived witnesses to establish
distinct identities and equal type, contents, owner and DACL. Keep the original
available under a different name for a directory swap. Assert each rename or
replacement completes at the selected boundary before the caller resumes. Use
fresh, equivalent fixtures and the same caller and assertions in both arms,
with the control leaving the original in place. Avoid diagnostic comparisons
against an untouched legacy baseline before it reaches its real verifier.

`stageReleaseSwapHook` is the staging caller’s unexported package-level variable in `stage.go`. It
is nil in production. Dispatch it synchronously by boundary and fixture path,
with one nil guard per invocation, immediately after the caller's own capture
or at the specified identity handoff. Assign it only from a same-package
`_test.go` file. Tests and their ancestors stay serial, with no `t.Parallel`.
Wait for any hook users to finish and restore the previous value with
`t.Cleanup`. Keep the swap entry points in the portable `stage_swap_test.go`
and skip at runtime when `runtime.GOOS != "windows"`. If a fixture needs Windows-only
APIs, put those helpers in `stage_swap_fixture_windows_test.go` and provide matching
stubs in `stage_swap_fixture_stub_test.go` with a `//go:build !windows` constraint.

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

- Swap/TOCTOU detection on Windows refuses the swapped final directory through `stageRelease`,
  leaves the twin's identity and bytes intact and records zero discard and publication
  attempts.
- The unchanged corrupt fixture recovers through discard and publication. The unchanged valid
  fixture is reused.
- Verified corrupt cleanup rechecks the original identity and still consumes the WP03
  registration inventory. Existing verifier clients retain their boolean interface behavior.
- Swap tests are written first and committed before the fix in this WP. Keep two commits, test
  then fix. The test-only SHA retains the legacy behavior so Windows CI can show the intended
  red swap assertion and the passing unchanged control. Both arms pass on the fix SHA.
- `go test -count=1 ./internal/install` and `GOOS=windows go vet ./internal/install` pass. The
  executable size gate passes under the 8,240-line package limit and the measured count is
  recorded.
- The hook is local to the owned caller file. The untagged Windows tests skip on other OSes
  and restore the hook in cleanup.

## Risks

Recapturing at the verification boundary can silently replace the original baseline.
Collapsing an unsafe result into content corruption can authorize discard. Merely checking the
final contents can miss a cleanup or publish attempt that failed independently.

## Reviewer guidance

Claude Sonnet reviews this WP for **swap/TOCTOU detection on Windows**. Cap review at two
rounds and route a remaining blocker to the lead. Verify the tested SHA, commands, outcomes
and evidence gaps. Claude Sonnet gives the final mission judgment after integrated review.

Trace one existing-final observation through verification and cleanup re-check. Inspect the
unsafe return ordering, both attempt observations, twin checks, verified corrupt recovery and
valid reuse. Check that the inventory dependency uses WP03's established refusal semantics.

Keep the review brief scoped to **swap/TOCTOU detection on Windows**. For
each assigned pair give the orchestrator the test-only and fixed SHAs, focused
test/subtest names, intended red assertion, and observed unchanged controls.
The orchestrator records the native Windows CI job links and logs. A build
failure or an unrelated refusal leaves the red evidence incomplete. Local
testing and Windows-targeted vet give build and regression evidence; the
existing native Windows CI job supplies the behavioral evidence.
