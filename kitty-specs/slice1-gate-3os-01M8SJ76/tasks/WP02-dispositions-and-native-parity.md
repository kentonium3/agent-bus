---
work_package_id: WP02
title: OS client and harness gaps (all three OSes; Windows and macOS focus)
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- NFR-001
- NFR-002
- C-001
- C-002
- C-003
- SC-002
planning_base_branch: feat/89-slice1-3os
merge_target_branch: feat/89-slice1-3os
branch_strategy: Planning artifacts for this mission were generated on feat/89-slice1-3os. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/89-slice1-3os unless the human explicitly redirects the landing branch.
subtasks:
- T005
- T006
- T008
- T007
history: []
agent_profile: implementer-ivan
agent: codex
authoritative_surface: internal/contracttest/run/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/**
- internal/platform/**
- internal/install/**
- internal/cli/**
- internal/wake/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - OS client and harness gaps (all three OSes; Windows and macOS focus)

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

Apply the exclusion-audit rulings, resolve every lead-scoped discovery failure or gap on Ubuntu, macOS and Windows, and prove native coverage on all three OSes with the exact approved active exclusions. The fix scope is TBD from WP01's discovery data. The orchestrator will append the concrete failure list and the lead's dispositions to this prompt before implementation.

### T005: Apply the exclusion-audit dispositions

- Start after WP01 approval and the lead check-in, with complete SC-001 discovery evidence for all three OSes or a recorded lead waiver. Use the appended findings and rulings as the scope of work.
- Account for every pair in the audit inventory, including all 13 active pairs and the three declared pairs outside `all-ci`. Retain each lead-approved KEEP with the specific reason the contract cannot apply on that OS. Apply RUN NATIVELY with the frozen behavior intact. Keep the out-of-selection pairs in the audit and preserve the exact four `ci:false` IDs.
- For any RUN NATIVELY vector that discovery excluded, capture the first native outcome after enabling it. Retain the OS, vector ID and outcome whether it passes or uncovers a failure. For a `ci:false` vector, use a targeted native managed run with `vectorgate --select <id>`, both binaries and `--require-zero-gaps`. Keep the result separate from the 321-ID `all-ci` reconciliation. A `ci:false` RUN NATIVELY ruling activates the conditional subtask below.
- Confirm that retained declarations affect only the intended vector/OS pairs and preserve any independent non-OS gap. Preserve owner-only permissions and contract expectations.

#### Conditional subtask within T005 — Define and test the exact-ID selector first

- Activate only when a lead ruling requires exact-ID selection. The current CLI accepts only `http-only` and `all-ci`. Coordinate the out-of-map files with the lead, and have the orchestrator record the contract through the mission workflow. [Flag inspection](../research.md#exact-id-selection)
- Before implementing the selector, define the versioned JSON Schema for its CLI contract and add a black-box test that invokes the gate through its CLI and fails on the current baseline. Specify and test that `--select <id>` runs exactly the named vector even with `ci:false`, rejects unknown IDs, and preserves the behavior of `http-only`, `all-ci` and the existing `ci:false` pin.
- Implement the selector only after the contract and fail-first test are in place. Verify the black-box test passes before collecting the targeted evidence.

### T006: Fix or exclude each discovery failure or gap by OS

- For each appended finding on Ubuntu, macOS or Windows, retain the OS, vector ID, observed failure class and fail-first evidence. Include any failures found when enabling a RUN NATIVELY case. Group findings only when a common cause has been confirmed, and retain all associated IDs.
- Fix the narrowest existing harness, client or platform seam that owns the observed behavior. Keep server changes bounded to Slice-1 behavior exercised by a vector and route work outside the ownership map to the lead first.
- For a case that genuinely cannot apply on the OS, obtain the lead's ruling for a specific `os:<goos>` exclusion and record the reason. Keep other OSes runnable and retain checks for non-OS gaps.
- When an affected case is fixed, capture its native post-fix result on the affected OS and pair it with the prior evidence. Preserve the frozen format and expectations. Apply the freeze procedure in Owned files for any authorized JSON change.
- If discovery has zero failures or gaps, record that explicitly and complete the audit and all three native reruns.

### T008: Update the exact active exclusion pin

- Update `internal/buildgate/vectorgate/slice1_exclusions_test.go` as a recorded out-of-map edit. Pin dispositions follow the lead check-in, so WP01 owns the baseline file and WP02 updates it after the rulings.
- Pin the sorted exact set of retained and newly approved active `vector-id/goos` pairs, including an empty set if all active exclusions are retired. Keep the out-of-selection audit separate from the active pin.
- Keep the guard strict. Validate equality and the rejection of an unpinned pair. Update and validate the final approved pin alongside the fixes before starting T007. Earlier native runs are exploratory.
- Hand off the approved pin diff and audit dispositions with the T007 evidence to WP03.

### T007: Re-run the native managed gate on Ubuntu, macOS and Windows

- After T008, hand the WP02 candidate lane head with its completed fixes and final pin to the orchestrator before approval. The orchestrator merges that candidate into `discovery/89-slice1-3os`, runs and records both passing hygiene checks from WP01 T004, then pushes it for native managed `all-ci` reruns on Ubuntu, macOS and Windows. Use the candidate and `FORMAT2_PIN` secondary, loopback and `--require-zero-gaps`. Verify the tested revision contains the exact candidate code and pin, and hold discovery pushes during the evidence run.
- Reconcile all selected IDs exactly once for each OS. Report passes, exclusions, failures and gaps, including zeros, with vector IDs and reasons for non-passes. Match exclusions to authorized pairs and capture the passing format-2 migration probe.
- The orchestrator records the same fields as for WP01: candidate lane branch and SHA, discovery head SHA, base SHA, tested PR merge SHA, CI run ID and attempt, and per-OS step outcomes, build and gate minutes, ID reconciliation and summary references. Use the raw step outcomes to distinguish a successful gate from an allowed job failure. Complete all three native reruns even with zero discovery findings.
- For any `ci:false` RUN NATIVELY ruling, also capture its targeted native result on the final pin and code using `vectorgate --select <id>`. Record it in the audit outside the `all-ci` totals.
- Astra approves only the candidate lane SHA recorded against the complete passing evidence and exact pin. If the candidate changes, the orchestrator merges and publishes the replacement and repeats the evidence run, including all three native legs and any required targeted evidence.

## Context

Read `kitty-specs/slice1-gate-3os-01M8SJ76/{spec.md,plan.md,research.md}`, especially post-plan folds B1 and B3, the audit inventory and the orchestrator's appended findings. The platform-risk table lists hypotheses. The native discovery results and lead rulings determine the work.

Use the plan's component baselines and production-line estimates, refined at the check-in, to review the actual fix diff. Preserve D51's native executable-path contract and owner-only state or fixtures wherever the findings touch those behaviors.

## Branch strategy

The planning base and merge target are both `feat/89-slice1-3os`. The orchestrator allocates execution worktrees by computed lane in finalized `lanes.json` and supplies the assigned workspace. Never rebase. Start from the approved WP01 dependency state after the check-in.

## Owned files

Use the frontmatter `owned_files`. The WP01 exclusion pin is a recorded out-of-map edit because final pin dispositions follow the lead check-in. Post it to the lead before editing and record that rationale.

Slice-1 vector or fixture JSON is out of map and may be edited only after posting the proposed change to the lead and receiving a ruling. A lead-approved change needs the next available freeze row after D52 in `docs/design/slice-1-contracts/freeze.md`, regenerated pins and passing freeze guards. Arrange the freeze-row and regenerated-pin edits with the lead before touching those files and record their rationale. Post any other out-of-map source edit to the lead before editing. The orchestrator records evidence in the research log.

## Gates (per WP)

- Native managed Ubuntu, macOS and Windows reruns with zero product failures and gaps, plus the approved declared exceptions. Keep per-vector fail-first and post-fix results with their host OS.
- Exact Slice-1 exclusion guard, the existing `ci:false` pin, and freeze guards. Preserve tests for mixed and nested pending reasons, unexpected pending and missing IDs.
- Run the applicable Go tests and `TestSizeGate` on the actual diff. Keep production components within their budgets and report production deltas separately from test and CI changes.
- Keep other slices' gates and the frozen format intact. Exclude Slice-4b seats and terminal launch, new client features, and Slice-6c packaging and install-update from the fix scope.

## Definition of Done

- Every audit pair has a recorded lead disposition and rationale. Every discovery failure or gap has a native fix or an approved OS-specific exclusion.
- Ubuntu, macOS and Windows native reruns are complete, use both binaries, and reconcile every selected ID with zero product failures or gaps. Each `ci:false` RUN NATIVELY ruling has separate targeted native evidence.
- The guard matches the exact approved active set. Any approved freeze changes have a ruling, freeze row and regenerated pins, with passing guards.
- The actual diff passes the size gates and the orchestrator has the evidence for WP03.

## Risks

Mode, ACL, path and process behavior may differ between systems. Verify the observed cause on the affected host and check shared changes on all affected hosts. An allowed job conclusion alone can conceal failures. A broad preflight shortcut can remove multiple cases or hide a mixed-reason gap.

## Reviewer guidance

Codex Astra checks the appended list against SC-001 evidence or the recorded lead waiver, and the lead's 16-pair audit. Trace findings to native before-and-after results or approved OS exclusions, then match the candidate SHA and final pin to all three native reruns before approving that SHA. If the selector was needed, check that its versioned contract and failing black-box test preceded implementation. Verify recorded out-of-map edits, the freeze controls, component budgets and mission scope.
