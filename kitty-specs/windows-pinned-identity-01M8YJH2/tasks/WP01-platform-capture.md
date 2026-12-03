---
work_package_id: WP01
title: Platform capture
dependencies: []
requirement_refs:
- FR-001
- NFR-003
- C-001
- C-003
- C-004
planning_base_branch: fix/125-windows-pinned-identity
merge_target_branch: fix/125-windows-pinned-identity
branch_strategy: Planning artifacts for this mission were generated on fix/125-windows-pinned-identity. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/125-windows-pinned-identity unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-pinned-identity-01M8YJH2
base_commit: f12bfa100069eeff323a12ee3e3e8bf235cba4de
created_at: '2026-12-03T19:09:41.871343+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/platform/
create_intent:
- internal/platform/identity_capture_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/platform/owner_windows.go
- internal/platform/owner_unix.go
- internal/platform/identity_capture_test.go
- internal/platform/owner_windows_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Platform capture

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

Implement one platform API that captures a file or directory's metadata and identity at the
first observation. Give every caller an `os.FileInfo` it can compare with `os.SameFile` after
the Windows handle closes.

Scope for this package is FR-001, C-001, C-003, NFR-003.

### T001: Define the shared eager capture contract

- Use a single exported entry point (for example `platform.CaptureIdentity`). Tell WP02–WP05
  the chosen signature and the error and handle-lifetime contract.
- Return an `os.FileInfo` usable directly by the existing owner and pointer verifiers.
  Preserve error classification needed by callers, including the distinction between confirmed
  absence and other failures.
- Specify the final-component behavior for pointers and junctions. The observation identifies
  the named object itself. Caller policy decides whether that object type is admissible.
- Use the existing Go and Windows dependencies. Keep rooted captures that already carry
  identity anchored at their existing roots.

### T002: Implement the Windows one-handle capture and Unix equivalent

- In `owner_windows.go`, reuse `openWindowsObject` with `FILE_READ_ATTRIBUTES` and
  `shareReplace`. Confirm `OPEN_EXISTING`, `FILE_FLAG_OPEN_REPARSE_POINT` and
  `FILE_FLAG_BACKUP_SEMANTICS` through the existing helper.
- Require a disk-file handle. Obtain mode, attributes and identity together with one
  `f.Stat()` on that handle. Close it on every path before returning. Keep the existing
  extended-path handling.
- Keep the capture free of owner or DACL policy. Existing verified opens and DACL checks
  remain responsible for their respective decisions.
- In `owner_unix.go`, delegate directly to `os.Lstat`. Preserve final-link semantics, path
  errors, and device/inode identity.

### T003: Prove eager identity on files, directories and reparse points

- Exercise a regular file and a real directory. Verify the observed type and compare to an
  independent handle-derived identity. The directory case must exercise backup semantics.
- Establish independent distinct IDs for the original and twin. Capture the original before
  the name changes and make the first comparison afterward. Compare with the original under
  its new name and reject the twin now at the old name.
- Include a plain `os.Lstat` Windows control on an ordinary entry. Leave the returned baseline
  untouched until the name changes so that the lazy ID lookup can resolve the twin.
- Exercise a junction using existing Windows fixture support, and a symlink where fixture
  creation is supported. Show the captured entry has an identity distinct from its target
  and exercise refusal by the ordinary file or directory verifier.
- Preserve the explicit install-pointer junction path. Use the existing pointer regression to
  check the supported junction policy separately from ordinary verifier refusal.

### T004: Prove compatibility with existing and subsequent opens and renames

- Capture while a compatible caller handle is live. Release the fixture handle at the intended
  boundary and verify the captured info still identifies the original independently of the
  pathname.
- On return from capture, exercise a separate caller-style open and a rename or replace of the
  object. Assert both operations succeed and that the captured info still compares to the
  original after the rename.
- Use a no-swap positive control for the original-object comparison and verified open.
  Validate the fixture's rename and access conditions independently of the identity assertion.
- Keep Windows-only API use in the existing Windows test file. Shared portable coverage can
  live in the new capture test file. Platform fixtures are separate from the eight caller
  pairs.

### T005: Apply the approved gate and hand off initial audit evidence

- In `internal/buildgate/gates_test.go` change the platform limit from 1,870 to 1,910 with the
  comment `// #125 Windows eager identity primitive`. Measure production lines using the
  executable gate.
- Run `go test -count=1 ./internal/platform`, `GOOS=windows go vet ./internal/platform`, and
  `go test -count=1 -run '^TestSizeGate$' ./internal/buildgate`. Obtain a native Windows run
  of the capture cases for review.
- Record the command, tested SHA, result and platform production line count. Hand the
  orchestrator the primitive API, error contract, test evidence and affected caller inventory.
- For SC-003, give the orchestrator the platform portion of the production audit and the
  baseline tracing method. The integrated audit belongs on the final head after the caller WPs
  land.

## Context

Read [spec.md](../spec.md), including the Amendments, [plan.md](../plan.md),
[research.md](../research.md), [data-model.md](../data-model.md), and
[quickstart.md](../quickstart.md).

The Windows path-stat fast path can defer identity until the first comparison. A
self-comparison can consequently cache a replacement's ID while leaving the original object's
metadata in the observation. Use the coherent handle observation and existing owner
verification separately.

The mission's guarantee compares endpoint identities. The fixtures establish distinct IDs in
their own interval. File ID reuse after deletion and namespace changes restored before
re-check are outside the acceptance property.

Give the caller WPs the API before they commit their fixes. Their test-first
commits can still exercise legacy capture while the platform package builds
with the new primitive. WP01 provides platform-positive and lazy-control
evidence in addition to the caller pair inventory.

When tracing `SameFile` on the final head, distinguish first observations
from current-side pathname checks. The audit acceptance covers historical
baselines retained by the 18:45Z ruling, including staging and root carry.
The orchestrator owns the complete audit and the final PR matrix.

## Branch strategy

The planning base and merge target are `fix/125-windows-pinned-identity`. Use the
orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The paths in `create_intent` are planned new files. The
orchestrator owns the shared evidence and any out-of-map ownership decisions. Raise an
out-of-map edit before making it.

## Definition of Done

- FR-001 uses the same public platform contract on both OS implementations. Windows uses one
  short-lived no-follow metadata handle and Unix uses one `os.Lstat`.
- Windows evidence covers the regular file, directory, junction or symlink refusal,
  same-object positive control, lazy `os.Lstat` control, live compatible handle, subsequent
  open and rename.
- Focused platform tests and Windows-targeted vet pass. The approved 1,910-line platform gate
  passes and the measured count is recorded.
- WP02–WP05 have the capture contract and the orchestrator has the WP01 inputs for SC-003 and
  SC-004.

## Risks

A final-link-following open can record the target as the baseline. A retained or restrictive
handle can block a caller's later work. A control that compares a lazy baseline before
renaming can preload the identity and miss the relevant failure. A type change along with the
ID change can let unrelated verifier policy hide a faulty comparison.

## Reviewer guidance

Claude Sonnet reviews this WP for **swap/TOCTOU detection on Windows**. Cap review at two
rounds and route a remaining blocker to the lead. Verify the tested SHA, commands, outcomes
and evidence gaps. Claude Sonnet gives the final mission judgment after integrated review.

Check handle access, flags, disk-file validation, explicit junction behavior, the close on
stat errors and the success close before return. Confirm that the capture stays valid across a
rename and that the lazy control resolves the post-swap path only when the comparison runs.

Native Windows evidence must exercise the documented sharing and rename conditions. Check the
executable size-gate edit and the line count at the tested head. Final CI and the
retained-site audit are mission checks.
