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
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
agent: codex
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

The implementer runs on Codex. Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any network. Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Extend the existing Slice-1 vectors job to three OSes with visible discovery outcomes, and pin the exact 13 active baseline OS exclusions. Prepare the evidence handoff for the lead check-in after WP01 approval.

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

### T004: Discovery handoff after approval

- Hand the workflow, guard test result and baseline counts to the reviewer. WP01 approval is based on the wiring, summary and evidence capture, and exact baseline pin.
- After approval the orchestrator resolves the WP01 lane from the finalized lane manifest and creates `discovery/89-slice1-3os` at the approved lane head SHA. Before the initial push, the orchestrator runs `go run ./cmd/hygiene` and `go run ./cmd/hygiene --range origin/main..HEAD` on that revision and records both passing results. The lead opens the draft PR from that dedicated branch with explicit base `main`. Hold discovery pushes during the evidence run.
- For SC-001, the orchestrator records the approved WP01 lane branch and SHA, discovery head SHA, base SHA, tested PR merge SHA, run ID and attempt. The research log receives each OS's step outcomes, build and gate minutes, and summary references, with explicit zero entries where applicable.
- Reconcile `executed + excluded + failed + gaps = 321` on each OS. Executed counts passing vectors. The discovery baseline is 963 selected OS/vector pairs, 950 expected to execute and 13 expected exclusions before discovery findings. On each OS, record the successful secondary build and evidence that `st-migrate-format-2` invoked that binary, alongside the vector’s classified outcome. A genuine migration failure with invocation proved belongs in the WP02 findings. A missing build or invocation makes discovery evidence incomplete. Use actual timings for timeout and cost estimates.
- If discovery is cancelled, empty or otherwise incomplete, including a setup failure before vectors on any OS, the orchestrator reruns failed or affected jobs and records each attempt. If a WP01 wiring defect caused the incomplete run, reopen WP01 through a review-cycle rejection, fix the wiring and obtain re-approval. Run both hygiene checks before publishing the replacement and repeat discovery against the new approved SHA. WP02 starts after the check-in with complete discovery evidence or a recorded lead waiver.
- At the check-in, the lead rules KEEP or RUN NATIVELY on all 13 active and three out-of-selection pairs from the research inventory and sets WP02 scope. Keep the draft open through WP03 proof. The orchestrator records the check-in and adds the concrete findings and rulings to WP02.

## Context

Read `kitty-specs/slice1-gate-3os-01M8SJ76/{spec.md,plan.md,research.md}`. The post-plan review folds B1 and B2 govern the baseline, approval and evidence handoff. The stub conformance suite can allow managed-only pending on non-Linux hosts. Use the native managed gate for discovery coverage.

## Branch strategy

The planning base and merge target are both `feat/89-slice1-3os`. The orchestrator allocates execution worktrees by computed lane in finalized `lanes.json` and supplies the assigned workspace. Never rebase. The discovery draft uses `discovery/89-slice1-3os` as its head and `main` as its base. Consolidation uses the finalized lane branches as usual. Seeds and recovery commits belong only on the discovery branch.

## Owned files

Use the frontmatter `owned_files`. The orchestrator owns updates to the research log and other evidence records. Post any out-of-map source edit to the lead before it is made and record the rationale.

## Gates (per WP)

- Focused vectorgate tests, including the baseline guard, its negative control and the existing mixed/nested pending checks.
- Standard Go tests, formatting and repository hygiene. The hosted discovery run follows approval.
- Preserve the Slice-1 frozen format and expectations, the existing `ci:false` pin and the other slices' gates.

## Definition of Done

- The discovery matrix independently builds and runs on each named OS with raw outcomes, timings and both gate streams available.
- The baseline pin matches research, and a new unpinned pair fails the assertion.
- The orchestrator has the approved WP01 handoff for complete SC-001 evidence and the lead check-in before WP02 implementation.

## Risks

Job-level tolerance can mask failures in the overall run conclusion. Inspect step outcomes and summaries. Host-native paths and quoting matter on Windows. A preflight OS reason can coexist with a separate unsupported step.

## Reviewer guidance

Codex Astra reviews the workflow and test before discovery. Check job naming and failure tolerance, both native builds, failure propagation through the summary capture, and exact exclusion equality across all three GOOS values. Check that SC-001 is assigned to the post-approval handoff, that both initial hygiene results are recorded, and that WP02 waits for lead dispositions and complete evidence or a recorded waiver.
