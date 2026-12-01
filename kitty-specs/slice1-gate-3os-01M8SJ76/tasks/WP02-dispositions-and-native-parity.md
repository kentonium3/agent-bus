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
base_branch: kitty/mission-slice1-gate-3os-01M8SJ76
base_commit: eea71a5d5c2fb91ccd30a32cee9bb6a9e78a591e
created_at: '2026-12-01T21:07:30.531754+00:00'
subtasks:
- T005
- T006
- T008
- T007
agent: codex
history: []
agent_profile: implementer-ivan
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

The implementer runs on Codex. Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any external network (loopback-only local tests are allowed; the orchestrator runs any loopback test the sandbox blocks). Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Apply the exclusion-audit rulings, resolve every lead-scoped discovery failure or gap, and update the exact active pin. The orchestrator appends the concrete scope from Check-in A before implementation.

### T005: Apply the exclusion-audit dispositions

- Start after Check-in A. Use the appended findings and rulings as the scope of work.
- Account for every pair in the audit inventory, including all 13 active pairs and the three declared pairs outside `all-ci`. Retain each lead-approved KEEP with the specific reason the contract cannot apply on that OS. Apply RUN NATIVELY with the frozen behavior intact. Keep the out-of-selection pairs in the audit and preserve the exact four `ci:false` IDs.
- If a lead ruling calls for a targeted `ci:false` run, implement the conditional selector below. The run uses `vectorgate --select <id>`, both binaries and `--require-zero-gaps`, with results recorded at Check-in B.
- Confirm that retained declarations affect only the intended vector/OS pairs and preserve any independent non-OS gap. Preserve owner-only permissions and contract expectations.

#### Conditional subtask within T005 — Define and test the exact-ID selector first

- Activate only when a lead ruling requires exact-ID selection. The current CLI accepts only `http-only` and `all-ci`. Coordinate the out-of-map files with the lead, and have the orchestrator record the contract through the mission workflow. [Flag inspection](../research.md#exact-id-selection)
- Before implementing the selector, define the versioned JSON Schema for its CLI contract and add a black-box test that invokes the gate through its CLI and fails on the current baseline. Specify and test that `--select <id>` runs exactly the named vector even with `ci:false`, rejects unknown IDs, and preserves the behavior of `http-only`, `all-ci` and the existing `ci:false` pin.
- Implement the selector only after the contract and fail-first test are in place. Verify the black-box test passes before collecting the targeted evidence.

### T006: Fix or exclude each discovery failure or gap by OS

- For each appended finding, retain the OS, vector ID, observed failure class and fail-first evidence from discovery. Group confirmed common causes while retaining all associated IDs.
- Fix the narrowest existing harness, client or platform seam that owns the observed behavior. Keep server changes bounded to Slice-1 behavior exercised by a vector and route work outside the ownership map to the lead first.
- For a case that genuinely cannot apply on the OS, obtain the lead's ruling for a specific `os:<goos>` exclusion and record the reason. Keep other OSes runnable and retain checks for non-OS gaps.
- Preserve the frozen format and expectations. Apply the freeze procedure in Owned files for any authorized JSON change.

### T008: Update the exact active exclusion pin

- Update `internal/buildgate/vectorgate/slice1_exclusions_test.go` as a recorded out-of-map edit. Pin dispositions follow the lead check-in, so WP01 owns the baseline file and WP02 updates it after the rulings.
- Pin the sorted exact set of retained and newly approved active `vector-id/goos` pairs, including an empty set if all active exclusions are retired. Keep the out-of-selection audit separate from the active pin.
- Validate exact equality and rejection of an unpinned pair.

### T007: Collect local review evidence

Run the local checks in the [evidence model](../plan.md#evidence-model) after T008. Record the audit and pin diff with the local results. Include the selector’s black-box results if implemented.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), the [exclusion inventory](../research.md#current-os-declarations) and the appended findings and rulings.

Use the plan's component baselines and production-line estimates, refined at the check-in, to review the actual fix diff. Preserve D51's native executable-path contract and owner-only state or fixtures wherever the findings touch those behaviors.

## Branch strategy

The planning base and merge target are `feat/89-slice1-3os`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase. Start from the approved WP01 dependency state after Check-in A.

## Owned files

Use the frontmatter `owned_files`. The WP01 exclusion pin is a recorded out-of-map edit because final pin dispositions follow the lead check-in. Post it to the lead before editing and record that rationale.

Slice-1 vector or fixture JSON is out of map and may be edited only after posting the proposed change to the lead and receiving a ruling. A lead-approved change needs the next available freeze row after D52 in `docs/design/slice-1-contracts/freeze.md`, regenerated pins and passing freeze guards. Arrange the freeze-row and regenerated-pin edits with the lead before touching those files and record their rationale. Post any other out-of-map source edit to the lead before editing. The orchestrator records evidence in the research log.

## Definition of Done

- The diff applies every audit disposition and fixes each lead-scoped finding or applies a lead-approved OS exclusion.
- The guard matches the exact active set. Any authorized freeze change has a ruling, freeze row, regenerated pins and passing guards.
- The local checks in T007 pass, including size and freeze guards on the actual diff.

## Risks

Mode, ACL, path and process behavior can differ by host. A broad preflight change can remove extra cases or hide a mixed-reason gap.

## Reviewer guidance

Codex Astra approves on code review and the local checks in the [evidence model](../plan.md#evidence-model). Match fixes and the exact pin to the appended rulings. Check any selector contract and fail-first test, out-of-map edits, freeze controls, component budgets and scope.

## Check-in A: discovery results and lead rulings (appended by the orchestrator, 2026-12-01 21:07Z)

Discovery: draft PR #94, run 46742343749 attempt 1, head 7fe179de, base main.
- ubuntu: 321 passed. macOS: 320 passed + 1 excluded. Windows: 308 passed + 12 excluded + 1 failed. Zero harness gaps; st-migrate-format-2 passed on all three.
- **The only failure:** windows `msg-role` (docs/design/slice-1-contracts/vectors/messaging.json, /vectors/8/steps/0) got HTTP 401 `session_expired` where 201 was expected, on the vector's first step. Fix the ROOT CAUSE: the fixture's session lease against the runner's speed (find where the lease is set and how long setup takes before step 0). NEVER weaken the vector. Changing a vector expectation needs a lead ruling and a freeze row (post it first). Prefer a harness or fixture-timing fix, or a product fix if the product is wrong.

Lead dispositions (each change updates the exclusion pin in internal/buildgate/vectorgate/slice1_exclusions_test.go, with the reason recorded):
- RUN NATIVELY on Windows: cl-provider-floor, cl-install-conversation, rec-attach-rotation-lost (explicit 0700 dirs; the harness already creates owner-only dirs on Windows, files.go:108, so narrow the explicit-mode preflight at internal/contracttest/run/registry.go:136); cli-discard, cli-retry-key-file, cli-register-wrong (explicit 0600 files; write owner-only through the platform ACL path, platform.WriteAtomic).
- RUN NATIVELY on Windows: cl-configure and cl-install, mapping the harness's "loosen" (0775 or loosen_config_dir) to a non-owner-only DACL (for example, add a grant for another well-known SID such as Everyone or Users), so the product's Windows owner-only check is really exercised. This is a security property and in scope. If it turns out truly expensive, STOP and report: the lead decides KEEP.
- KEEP (reason recorded in the pin): cl-run, cli-interrupted, rh-durable-publication (timed CLI signal; no portable Windows signal delivery); cli-kill-after-send and rh-power-loss on darwin and windows (the relay needs Linux socket ownership).
- rec-ack-nonce-lost/windows: investigate the "nonce-aware channel candidate assertion" reason (internal/contracttest/run/provider.go:37-43). If a small harness change makes it portable, RUN NATIVELY; otherwise KEEP, with the reason.
- Resulting expected pin: Linux 0; darwin 1 (cli-kill-after-send); Windows: cl-run, cli-interrupted, cli-kill-after-send, plus rec-ack-nonce-lost if kept (rh-* are outside all-ci and stay pinned in the ci:false-aware record as the plan describes).

## Windows re-run addendum (lead ruling 2026-12-01 21:20Z)

The re-run (run 46742343749 attempt 2, job 142993030415) gave 307 passed, 12 excluded, 0 gaps, 2 failed. msg-role passed this time. The NEW failures were attach-restart and attach-restart-expired (docs/design/slice-1-contracts/vectors/cli-attach.json, step 11 in both): "fake_provider_assert: notification_deliveries_include not found". Both passed in attempt 1. Both are now in WP02 scope under the same root-cause rule as msg-role.
- For EACH of msg-role, attach-restart and attach-restart-expired, classify the cause with evidence as either **harness timing** (a fixed wait or a lease too short for the runner) or **product latency** (a notification actually delivered late on Windows).
- If it's product latency, fix the product and say so prominently in your final message. The lead must be told, because it would also explain the #85 Windows wake flakes.
- Never weaken a vector. A vector change needs a lead ruling plus a freeze row.
- Check-in B bar: 3 consecutive green Windows slice-1 runs on the same head, plus green Linux and macOS.
