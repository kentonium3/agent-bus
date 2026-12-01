---
work_package_id: WP01
title: Three-OS discovery and baseline exclusion pin
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- NFR-001
- C-001
- C-002
- C-003
- SC-001
planning_base_branch: feat/89-slice1-3os
merge_target_branch: feat/89-slice1-3os
branch_strategy: Planning artifacts for this mission were generated on feat/89-slice1-3os. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/89-slice1-3os unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice1-gate-3os-01M8SJ76
base_commit: 2841e1ae48d4a1581f0a012119f0ca32e9c3c78d
created_at: '2026-12-01T20:30:52.993458+00:00'
subtasks:
- T001
- T002
- T003
- T004
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: .github/workflows/
create_intent:
- internal/buildgate/vectorgate/slice1_exclusions_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- internal/buildgate/vectorgate/slice1_exclusions_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Three-OS discovery and baseline exclusion pin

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

Extend the existing Slice-1 vectors job to three OSes with visible discovery outcomes, and pin the exact 13 active baseline OS exclusions.

### T001: Discovery matrix and native builds

- Extend the existing `vectors` job in `.github/workflows/ci.yml` following the Slice-4a/5/6 matrix pattern. Name each check with its OS and use `fail-fast: false`.
- Run on `ubuntu-latest`, `macos-latest` and `windows-latest`. Keep Ubuntu blocking. Set job-level `continue-on-error` for macOS and Windows only, pending WP03.
- Build the candidate from the tested checkout and the format-2 secondary from `FORMAT2_PIN` on each OS. Use explicit Bash and append `.exe` to both binary names on Windows in their build and gate paths.
- Run managed vectorgate with `--bin`, `--secondary-bin`, `--select all-ci` and `--require-zero-gaps` against `docs/design/slice-1-contracts`. Keep existing CI permissions and other slices' jobs intact.
- Check that each gate leg uses the intended executable paths and the same selection. The managed gate uses loopback on all three runners.

### T002: Evidence in the job summary

- Assign separate step IDs to the candidate build, format-2 build and managed gate. Emit their raw step outcomes in an `always()` summary keyed to the OS. Include skipped steps when an earlier build fails.
- Run the gate with Bash pipeline failure propagation and capture both streams with `2>&1 | tee`. Include that captured output in the summary when available. Represent absent output explicitly so a skipped gate cannot resemble an empty success.
- Capture candidate-build, secondary-build and gate durations, with build and gate minutes available by OS. Preserve the actual gate status while recording timing and writing the summary.
- Include the passed, declared OS exclusion, product failure and harness gap counts and the corresponding IDs, with reasons where present. Provide enough output to reconcile each selected ID exactly once and trace the format-2 probe vector. Capture whether the built secondary was invoked for that vector, including when the vector fails.
- A setup error, cancelled job, empty output or incomplete result reconciliation is incomplete discovery evidence. Keep raw errors and elapsed time available for that diagnosis.

### T003: Exact active exclusion pin

- Add `internal/buildgate/vectorgate/slice1_exclusions_test.go` under the existing vectorgate Go package. Use the Slice-4a `wantExclusions` check in `internal/contracttest/gates/active_ids_test.go` as the assertion pattern.
- Load the real Slice-1 package, use the same `all-ci` selection and fixture resolution as vectorgate, and evaluate managed `run.PendingReasons` for `darwin`, `linux` and `windows`. Effective setup uses the suite default or the vector override, including an explicit empty override. Visit fixture parents before children and include nested setup and vector steps. Reuse `selectVectors` and its fixture resolution where possible.
- Count exact `os:<goos>` exclusions with the same semantics as the live gate. Keep a mixed OS and non-OS result visible as a gap. Preserve existing checks for other pending reasons, missing or duplicate IDs, and malformed fixture chains.
- Compare sorted actual pairs to a literal sorted baseline from the research audit. Expect 13 active pairs, distributed as 0 on Linux, 1 on macOS and 12 on Windows. Keep exact equality valid for an empty approved set in the future. Preserve the separate exact pin of the four `ci:false` IDs.
- Prove that an added unpinned vector/OS pair is rejected. Use a synthetic package or an in-memory copy with one added unsupported OS case so the negative control leaves the frozen package untouched. Show the guard participates in the standard `go test ./...` job.

### T004: Collect local review evidence

Record the local checks in the [evidence model](../plan.md#evidence-model), including the baseline pin’s passing result and negative control.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md) and the [exclusion inventory](../research.md#current-os-declarations).

## Branch strategy

The planning base and merge target are `feat/89-slice1-3os`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Definition of Done

- The workflow defines three independent OS legs with both builds, raw outcomes, timings and captured gate output.
- The exact baseline pin matches the audit and rejects an unpinned pair. Preserve the frozen contract, the `ci:false` pin and other slice gates.
- The local checks in T004 pass.

## Risks

Job-level tolerance can mask failures in the overall run conclusion. Inspect step outcomes and summaries. Host-native paths and quoting matter on Windows. A preflight OS reason can coexist with a separate unsupported step.

## Reviewer guidance

Codex Astra approves on code review and the local checks in the [evidence model](../plan.md#evidence-model). Check the matrix, native binary paths, failure propagation and summary capture, and exact exclusion equality across all three GOOS values.
