---
work_package_id: WP03
title: Service registration
dependencies:
- WP01
requirement_refs:
- FR-004
- FR-008
- FR-011
- NFR-001
planning_base_branch: fix/125-windows-pinned-identity
merge_target_branch: fix/125-windows-pinned-identity
branch_strategy: Planning artifacts for this mission were generated on fix/125-windows-pinned-identity. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/125-windows-pinned-identity unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-pinned-identity-01M8YJH2
base_commit: 5e36031f4b673e3061b250d118efdba3760fbd44
created_at: '2026-12-03T19:48:47.043012+00:00'
subtasks:
- T011
- T012
- T013
- T014
- T015
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/service/record.go
create_intent:
- internal/service/record_swap_export_test.go
- internal/service/record_swap_test.go
- internal/service/record_swap_fixture_windows_test.go
- internal/service/record_swap_fixture_stub_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/service/record.go
- internal/service/record_test.go
- internal/service/record_swap_export_test.go
- internal/service/record_swap_test.go
- internal/service/record_swap_fixture_windows_test.go
- internal/service/record_swap_fixture_stub_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Service registration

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

Fail closed when either verified open cannot establish the captured `units` directory.
Propagate the existing registration read error to repair before it can rely on an invalid
exclusion inventory.

Scope for this package is FR-004, FR-008, FR-011, C-001, SC-001 pairs 4–5.

### T011: Build the two through-repair Windows pairs on legacy behavior

- Put `registrationSwapHook` in `record.go`. Invoke it after the first `units` observation
  before the first verified open, and after the first handle's identity is established before
  the rooted open.
- Keep the assignment and cleanup for the unexported variable in a same-package test-only
  bridge in `record_swap_export_test.go`. Use `package service_test` in `record_swap_test.go` for the through-repair tests so
  they can import `internal/install` without an internal test import cycle.
- Call the real `install.Handlers()["install.repair"]` entry point with an explicit fixture
  root. Scope `XDG_CONFIG_HOME` and `XDG_STATE_HOME` to temporary fixtures with `t.Setenv`.
  Capture and restore the real diagnostic output serially. Keep the hook setter entirely
  in the test build.
- Build matching, populated `units` twins with a valid nested-bus registration. At the second
  boundary, retain the first verified handle and assert that the renames really complete under
  the existing sharing mode.
- Commit the swap and control tests with the original implementation intact. For the
  second-open red run assert the missing untrusted report, because the legacy code may already
  refuse and stop the walk.

### T012: Assert the report, error and walk behavior for both boundaries

- Require both swaps to emit the untrusted report for the `units` directory itself and return
  the existing unsafe repair refusal. A report for an individual record alone is insufficient.
- Observe the walk boundary with a repairable sentinel outside the excluded bus root. Its DACL
  must stay unchanged on refusal and be repaired in the unchanged control. Place it where only
  the tree walk can repair it.
- Also verify that a repairable entry inside the registered bus root keeps its original DACL.
  In each unchanged control, repair must succeed, reach the walk and respect the exclusion
  from the unchanged registration.
- Keep any displaced directory outside the install walk's fixture scope if it could supply an
  unrelated refusal. Compare fixture metadata before the operation and preserve the same
  fixture layout in both arms.

### T013: Bind the first directory open and its owner-only decision

- Capture the `units` directory eagerly at the historical `record.go:242` site and use that
  observation at the first verified open.
- On Windows, when the first verifier cannot establish the captured directory's identity,
  report `units` and return its existing registration read error. Check the separate
  owner-only fast path so it cannot report a successful empty result for a replacement.
- Preserve legitimate absence handling and established Unix behavior. Preserve reporting and
  exclusion of individual untrusted registration records.
- Use the report and read-error conventions already consumed by install repair. Keep
  production edits in `record.go`.

### T014: Verify the rooted second open before reading the inventory

- Tie the second opened root's identity to the first verified handle before listing entries.
  Dispatch the second boundary hook using that handle-derived baseline.
- On Windows mismatch, report `units` and return the existing read error before enumeration.
  Close opened resources on refusal. Preserve the existing rooted per-record baseline at
  `record.go:286`.
- Confirm that the repair caller aborts on the propagated error and that staging's existing
  cleanup consumer sees the same read error/report semantics. Share those semantics with WP05.
- Keep the second-open replacement-junction hardening and carry from repair's earlier `units`
  fix in #126.

### T015: Verify service and repair and hand off the registration result

- Run `go test -count=1 ./internal/service ./internal/install`,
  `GOOS=windows go vet ./internal/service ./internal/install`, and
  `go test -count=1 -run '^TestSizeGate$' ./internal/buildgate`.
- Record the service production count, the error plus report assertions, and walk and
  exclusion evidence for each boundary. If the second old-head arm already returns unsafe,
  show that its directory report assertion fails.
- Supply the WP head and both native Windows runs to the orchestrator. Give WP05 the stable
  `RegisteredBusRoots` success, report and error behavior used by its cleanup safety check.

## Context

Depends on [WP01](WP01-platform-capture.md). Read [spec.md](../spec.md), including the
Amendments, [plan.md](../plan.md), [research.md](../research.md),
[data-model.md](../data-model.md), and [quickstart.md](../quickstart.md).

Repair already handles a registration read error before calling the tree walk. The
implementation changes the authority that produces the inventory, and the test drives the
regular repair dispatch so the error and diagnostic are both verified.

The external service test and internal test-only bridge keep this WP's files disjoint from
WP02. The walk-only sentinel provides an observable control without a production repair hook.
The registered subtree probe covers the exclusion independently of the walk sentinel.

Before running either arm, use independent handle-derived witnesses to establish
distinct identities and equal type, contents, owner and DACL. Keep the original
available under a different name for a directory swap. Assert each rename or
replacement completes at the selected boundary before the caller resumes. Use
fresh, equivalent fixtures and the same caller and assertions in both arms,
with the control leaving the original in place. Avoid diagnostic comparisons
against an untouched legacy baseline before it reaches its real verifier.

`registrationSwapHook` is the registration caller’s unexported package-level variable in `record.go`. It
is nil in production. Dispatch it synchronously by boundary and fixture path,
with one nil guard per invocation, immediately after the caller's own capture
or at the specified identity handoff. Assign it only from a same-package
`_test.go` file. Tests and their ancestors stay serial, with no `t.Parallel`.
Wait for any hook users to finish and restore the previous value with
`t.Cleanup`. Keep the swap entry points in the portable `record_swap_test.go`
and skip at runtime when `runtime.GOOS != "windows"`. If a fixture needs Windows-only
APIs, put those helpers in `record_swap_fixture_windows_test.go` and provide matching
stubs in `record_swap_fixture_stub_test.go` with a `//go:build !windows` constraint.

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

- Swap/TOCTOU detection on Windows reports `units` and returns a registration read error at
  each verified open.
- Both swap arms observe unsafe repair refusal before traversal and preserve the bus-root
  probe's DACL. Each unchanged control uses the registration, reaches the walk and excludes
  the registered subtree.
- The test-only service hook bridge compiles with the external test, and registration callers
  retain the established distinction between unsafe directory and individual record exclusion.
- Swap tests are written first and committed before the fix in this WP. Keep two commits, test
  then fix. The test-only SHA retains the legacy behavior so Windows CI can show the intended
  red swap assertion and the passing unchanged control. Both arms pass on the fix SHA.
- `go test -count=1 ./internal/service` and `GOOS=windows go vet ./internal/service` pass. The
  executable size gate passes under the 2,140-line package limit and the measured count is
  recorded.
- The hook is local to the owned caller file. The untagged Windows tests skip on other OSes
  and restore the hook in cleanup.

## Risks

The owner-only shortcut can return a successful empty inventory for a replacement. An
error-only second-open assertion can pass on the legacy head. A probe only inside the
registered subtree cannot distinguish a stopped walk from a walk that excluded that subtree.

## Reviewer guidance

Claude Sonnet reviews this WP for **swap/TOCTOU detection on Windows**. Cap review at two
rounds and route a remaining blocker to the lead. Verify the tested SHA, commands, outcomes
and evidence gaps. Claude Sonnet gives the final mission judgment after integrated review.

Trace both opens from capture to directory error and reporting. Check that WP05 can consume
the result unchanged and that the external tests use the actual repair handler, test-only
service bridge, and an outside sentinel whose control demonstrates traversal.

Keep the review brief scoped to **swap/TOCTOU detection on Windows**. For
each assigned pair give the orchestrator the test-only and fixed SHAs, focused
test/subtest names, intended red assertion, and observed unchanged controls.
The orchestrator records the native Windows CI job links and logs. A build
failure or an unrelated refusal leaves the red evidence incomplete. Local
testing and Windows-targeted vet give build and regression evidence; the
existing native Windows CI job supplies the behavioral evidence.
