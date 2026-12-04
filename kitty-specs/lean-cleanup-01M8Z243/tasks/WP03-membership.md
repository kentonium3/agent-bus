---
work_package_id: WP03
title: Membership renewal and record reads
dependencies:
- WP01
requirement_refs:
- FR-009
- FR-010
- SC-002
planning_base_branch: feat/136-lean-cleanup
merge_target_branch: feat/136-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/136-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/136-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-cleanup-01M8Z243
base_commit: 9a3692d3fbf2992764332d9316caabd64f46af5b
created_at: '2026-12-04T00:10:44.017635+00:00'
subtasks:
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/sessions.go
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/intents.go
- internal/membership/presence.go
- internal/membership/renew.go
- internal/membership/seat_join.go
- internal/membership/seats.go
- internal/membership/sessions.go
- internal/membership/sessions_test.go
- internal/membership/standing.go
- internal/membership/wiring.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Membership renewal and record reads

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

Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the fallback, Claude Opus implements and Claude Sonnet reviews. The two models must differ. Follow the plan's work package review rules for dispatch eligibility. Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any external network (loopback-only local tests are allowed; the orchestrator runs any loopback test the sandbox blocks). Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Consolidate the renewal sequence and typed record lookup, preserving transaction semantics and every
caller's record results.

Scope for this package is FR-009 and FR-010.

### T009: Pin the malformed session tuple on the existing reader

- Probe the existing renewal paths and point reads in all seven files named by FR-010. Record the two
  renewal writer paths and each point-read caller's missing and error policy.
- In sessions_test.go persist a row with a known field that decodes and a type error in a different
  field. Use baseline loadSession to assert the expected partial record, found=true and the decode error
  together. Use a fixture path that genuinely reaches decoding. Run the existing renewal pins as
  controls.
- Commit the passing test as **test(WP03): pin partial session decode results**.

### T010: Share renewal with explicit read and activity modes

- Unify live lookup and lease-window evaluation, optional presence updates, prewrite idle timestamp,
  deadline assignment, save, deadline-index replacement and post-commit idle tracking across RenewRead
  and Activity.
- Explicitly select PutRecordKeepingLastChange for reads and saveSession for activity, including
  activity with a nil presence operand. Preserve setter and error ordering and each return value. Track
  the previous UpdatedAt when staying idle, the activity time when entering idle and clearing when
  leaving idle.
- Keep idle tracking inside OnCommitted and preserve the indexed activity save and existing deadline
  index ordering. Run TestRenewReadKeepsLastChange, TestRenewKeepsWriteChange, TestActivityAndIdleSince,
  TestActivityLeaseWindow and TestRenewReadLeaseWindow.

### T011: Reuse typed point reads and preserve caller-specific results

- Put a private typed helper beside loadSession in sessions.go. Get from the existing membership bucket
  and decode only a found row without a lookup error. Return the possibly partial typed value, original
  found flag and error.
- Migrate the repeated point reads in intents.go, sessions.go, standing.go, seats.go, seat_join.go,
  wiring.go and presence.go. Preserve the full tuple for loadIntent, loadSession and acknowledgement
  lookup, seat's treatment of found, seatPrincipal's state conflict and the distinct missing-agent
  errors in intent creation, GovernanceScope and Agent. Keep scans and request decoding in their
  existing paths.
- Rerun the new malformed row test and TestGovernanceScope, TestIntentPendingTransitions,
  TestMarkStaleAndAcknowledge, TestAvailableAndAgent, TestConversationOfIntent and
  TestSeatStatusSessionScope.

### T012: Verify membership and report component sizes

- Commit the formatted implementation as **refactor(WP03): share membership renewal and typed reads**.
  Confirm only the shared renewal and point-read sequences remain at the designated production sites.
  Compile the affected callers and run the Definition of Done checks.
- Measure the refactor commit per quickstart. Record signed per-component savings and the tracking
  total against the WP entry commit. If WP02 was integrated after local implementation, verify the
  combined head as well. Keep existing limits.

## Context

Read [spec.md](../spec.md), including the Amendments, [plan.md](../plan.md), [research.md](../research.md), and [quickstart.md](../quickstart.md).

IC-03 is technically independent of WP02. Its private typed reads only cover membership point lookups.
The records and scans retain the existing data model.

## Branch strategy

The planning base and merge target are `feat/136-lean-cleanup`. Use the orchestrator-assigned
worktree from finalized `lanes.json`. Never rebase.

Depends on WP01. WP02 and WP03 can be developed independently after WP01. Integrate WP03 third under
C-001 and give WP04 the integrated head.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map
decisions. Raise a needed edit before touching a path outside this list.

WP03 owns sessions.go and seats.go. WP02 retains the applicable private constructor-name bindings in
rules.go, keeping these WP03 paths independent of the constructor migration.

## Definition of Done

- Behavior is preserved through the live entry points. The original production probes find the specified
  copies or declarations on the baseline and confirm their removal at the delivered sites. Trace any
  replacements to their shared implementation and compile affected callers. The named existing tests and
  new pinning cases are green.
- The green characterization commit `test(WP03): pin ...` precedes `refactor(WP03): ...`. Record both
  SHAs, the focused tests actually run and their before/after outcomes.
- At the module root on Linux, macOS (`darwin`) and Windows, use Go 1.27.4 and run
  `test -z "$(gofmt -l .)"`, `go build ./...` and `go vet ./...`. Run
  `go vet -tags contractclock ./...` and
  `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` for the
  affected tagged paths.
- Run `go test -count=1 ./internal/{membership,api,cli,wake,messaging,governance,manager,status}` on
  each native runner and run the requirement pins in their owning packages. Use the orchestrator for
  native or loopback runs unavailable in the local sandbox.
- Run the unchanged vectorgates for slices 1, 4, 4a, 5 and 6 using [quickstart.md](../quickstart.md) and
  CI parity for session, governance, messaging, seat and live service/store paths. Use `--logical-time`
  for candidate slices 1, 4, 4a and 5, the pinned historical slice-4 baseline on Linux and macOS without
  that flag, and the configured service-enabled native slice-6 checks with the normal binary. Retain
  existing selections, baselines, allowances and traces. Confirm zero new gaps or exclusions.
- `TestSizeGate`, `TestLinkedModules`, `TestImportGraph` and `TestEmbeddedContractImports` pass.
  Record measured line counts and signed net savings per component and the tracking total, including
  receiver costs, zero savings and growth.
- The read and activity save policies and the malformed session tuple pass through the shared
  implementations.

## Risks

A nil presence argument can still be an activity write. Changing prewrite timestamps, commit-hook timing
or the original found flag can change observable results even when the normal read succeeds.

## Reviewer guidance

Claude Sonnet independently reviews this WP. Cap implementation and review at two rounds and
bring unresolved findings to the lead. Check the test-only SHA, refactor SHA, expected assertions,
native commands actually run and any remaining evidence gaps.

Trace both writer modes, ordering before and after commit and all seven point-read files. Verify
independent absence paths and partial-decode preservation on the same row used for the baseline pin.
