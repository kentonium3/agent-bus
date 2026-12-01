---
work_package_id: WP04
title: '#51 automatic continuity (CLI acknowledge, verified promote, deadline-bounded), #56 test-first, #65 cadence with a clock seam, #73 acceptance rewrite with finding 5'
dependencies:
- WP03
requirement_refs:
- FR-001
- FR-002
- FR-003
- NFR-002
planning_base_branch: feat/slice-4a-wake
merge_target_branch: feat/slice-4a-wake
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4a-wake. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4a-wake unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4a-wake-01M8RFMY
base_commit: f0bbd98d267754b478a26d32e309a1a9d67781a7
created_at: '2026-12-01T12:26:46.946314+00:00'
subtasks:
- T013
- T014
- T015
- T016
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- internal/wake/timers.go
- internal/wake/timers_test.go
- internal/wake/attach.go
- internal/wake/attach_test.go
- internal/wake/pin_test.go
- internal/wake/policy_wait_test.go
- internal/wake/fakes_test.go
- internal/cli/secrets.go
- internal/cli/bearers.go
- internal/cli/join.go
- internal/cli/recovery.go
- internal/cli/secrets_test.go
- internal/api/continuity_acceptance_test.go
- internal/api/attach_acceptance_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - #51 automatic continuity (CLI acknowledge, verified promote, deadline-bounded), #56 test-first, #65 cadence with a clock seam, #73 acceptance rewrite with finding 5

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

Implement #51, #56 and #65, and rewrite the #73 acceptance test.

### T013: #51 automatic continuity

- Attach stays up and shows the policy once with the exact CLI acknowledge command. Continuity acknowledgement is CLI-only (the deliberate 4a limit).
- Capture the original bound membership, scope, waiting intent and deadline once.
- Attach-specific verification on fresh and retained replies. Compare the captured intent id BEFORE promotion.
- Promote only on a verified `joined` for the original membership, then rebind from the parent context.
- The deadline bounds sleeps, in-flight calls and retries.
- Explicit terminal outcomes for expiry, cancellation and replacement.

### T014: #56, test first

- The first poll started after B commits selects B on the running poller, with no unnecessary `choice_required`. A restart also selects B.
- If both already pass on main, close #56 as fixed. Otherwise apply the position-preserving fix, and revisit `pin_test.go`'s stale-order expectation explicitly.

### T015: #65 cadence

- remaining/4, with a final bounded poll before the deadline and a stop at the deadline, using a clock seam in wake.
- The test uses one shared test clock and asserts the approval was observed before server expiry. Apply the deadline bound with a warm cache as well.

### T016: #73 rewrite

The rewrite follows the B5 and B2 folds:
- The verified replay precedes the first refresh. Keep the key, hash and receipt checks.
- Exactly one acknowledge-path request in the manual window: 200, ok, base bearer.
- The automatic subtest holds the acknowledgement through two waiting polls.
- Withhold the fresh-challenge echo through the rotated-bearer refresh: zero readiness reports, then a later one.
- Unrelated reads are allowed.

## Context

Read `kitty-specs/slice-4a-wake-01M8RFMY/{spec.md,plan.md}`. **The two "Post-plan review ... fold" sections at the end of plan.md are ruled and supersede everything above them**: D-1 (B), R1–R4, the continuity limit, the staged gates and the revised WPs. Also read the review reports: `/home/kgale/agent-bus-work/da71c6be/p1fix/s4a/postplan-r1.md` and `postplan-r2.md`. The rulings log is `/home/kgale/agent-bus-work/da71c6be/s2-rulings.md` (the "SLICE 4", "4a" and "4a POST-PLAN" sections).

The base is main fa4bdf7d (includes #73). The freeze row is **D43**, and its pins are regenerated with `-update-freeze-rows`.

Gates set in WP01's D43:
- membership 3,550;
- cli 4,450, shared with 6a;
- contract 1,200, shared;
- status 1,700.

If 6a has already merged the shared rows, keep them.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch strategy

The target is `feat/slice-4a-wake`. The implement command prints the workspace. Never rebase.

## Owned files

Only the frontmatter `owned_files`. The orchestrator must post any out-of-map file to the lead before it is edited, for example a vector's `ci` flag in another WP's file. STOP and report first.

## Gates (per WP)

- `go test -count=1 ./...` with loopback.
- vet on linux, darwin and windows; gofmt and hygiene.
- `contract-test validate` for slices 1, 4a and 5, plus slice 4 with `--deferred`.
- The managed vectorgates as staged: slices 1 and 5 always; 4a from WP02 on.
- `--secondary-bin`, built from FORMAT2_PIN.
- TestSizeGate.
- Revert evidence: each new test fails with its product change reverted.
