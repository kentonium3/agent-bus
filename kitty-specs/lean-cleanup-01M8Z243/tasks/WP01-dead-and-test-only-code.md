---
work_package_id: WP01
title: Dead and test-only code
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- SC-002
planning_base_branch: feat/136-lean-cleanup
merge_target_branch: feat/136-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/136-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/136-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-cleanup-01M8Z243
base_commit: 3cb7740c6d30c98577ae11ed4a9d93bd9f5e7ac6
created_at: '2026-12-03T23:32:08.678714+00:00'
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/migration.go
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/api.go
- internal/cli/recovery.go
- internal/storage/migration.go
- internal/storage/migrate/frozen_test.go
- internal/storage/migrate/migrate_test.go
- internal/install/restart.go
- internal/install/restart_test.go
- internal/membership/api.go
- internal/messaging/api.go
- internal/cli/bearers.go
- internal/cli/bearers_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Dead and test-only code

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

Remove the dead declarations and keep snapshot, restart and bearer coverage through the existing live
implementations.

Scope for this package is FR-001–006.

### T001: Pin snapshot writer failure and aborted bearer mutation

- Save the implementation baseline SHA and verbose TestSizeGate output, including every count and old
  cap, outside the repository. Run and record the per-symbol baseline probes described in quickstart,
  following live configure, attach, index and restart paths.
- In migrate_test.go call the original MigrationStore.WriteSnapshot on a valid fixture with known
  metadata and a known nonzero last message sequence. Accept both bbolt metadata pages and return a
  sentinel on the first data-page write. Assert the write reached that point, errors.Is(err, writerErr),
  and the metadata and last sequence returned together. The metadata-page error path loses sentinel
  identity under bbolt v1.4.3.
- In bearers_test.go seed a valid store, save its bytes, mutate the in-memory state inside updateBearers
  and return a sentinel. Assert sentinel propagation and byte-identical persisted content.
- Run the new cases on legacy production, then commit them green as
  **test(WP01): pin snapshot failure and aborted bearer updates**.

### T002: Remove unused configure types, client recovery and index records

- Remove ControllerConfig and ClientConfig independently from install/api.go. Retain its Configure
  handler assertion and trace Configure through cli.LocalHandlers in cmd/agent-bus/dispatch.go and the
  existing CLI options and contract endpoint.
- Delete only (*Client).Recover in cli/recovery.go. Preserve AttachRecover in cli/join.go,
  replayRotation, keyed retry and wake's live attach recovery.
- Remove deadlineRecord from membership/api.go and inboxRecord from messaging/api.go. Probe both
  packages separately and trace the active lease, expiry and inbox writers.

### T003: Move snapshot, restart and bearer conveniences into tests

- Remove MigrationStore.WriteSnapshot. In migrate_test.go provide a same-package test helper using
  WithSnapshot, capturing meta and last sequence before invoking the writer inside the read transaction.
  Migrate all three callers across frozen_test.go and migrate_test.go and keep the failure pin through
  the helper.
- Remove unitRestartEntry and its unused imports. In restart_test.go keep the unit and bus-root
  assertions, retained installer path and the explicit --restart command argument. Test the live restart
  result independently.
- Move (*Local).updateBearers into bearers_test.go. Delegate through withBearersLocked with the existing
  true, mutate(st) callback. Keep update publication, error propagation, locking and existing test
  callers. Leave the bearer read and shape expressions in place for WP04's shared CLI bindings.

### T004: Verify the removals and record contract and platform headroom

- Rerun both new pins and the existing FR-001–006 pins in the plan. Run TestHostedConfigureDispatch on
  Linux and macOS with an executable fixture and working loopback where needed. Confirm each focused
  test ran.
- Verify separate baseline and delivered probes for each deleted symbol on the applicable targets.
  Exclude test files from production absence probes, then inspect the new test delegates.
- Commit the formatted implementation as **refactor(WP01): remove dead and test-only production code**.
  Run the Definition of Done checks and measure that commit per quickstart. Record signed net savings per
  gate component and the tracking total, including zeros and growth. Record actual contract and platform
  headroom for WP02 and WP04. The planning counts give 11 and 19 lines and predict no extra headroom from WP01.

## Context

Read [spec.md](../spec.md), including the Amendments, [plan.md](../plan.md), [research.md](../research.md), and [quickstart.md](../quickstart.md).

IC-01 owns the implementation baseline and the first headroom checkpoint. Keep the original size caps in
place. The baseline adapters are part of the characterization setup until the first commit is green.

## Branch strategy

The planning base and merge target are `feat/136-lean-cleanup`. Use the orchestrator-assigned
worktree from finalized `lanes.json`. Never rebase.

Use the WP01 worktree from the orchestrator. Hand off the headroom logs to WP02 and WP04 and the merged
result to WP02 and WP03.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map
decisions. Raise a needed edit before touching a path outside this list.

WP01 owns internal/cli/bearers.go. WP04 routes that file's existing shape bindings and owner-only read
to the shared implementations from its own CLI files.

## Definition of Done

- Behavior is preserved through the live entry points. The original production probes find the specified
  copies or declarations on the baseline and confirm their removal at the delivered sites. Trace any
  replacements to their shared implementation and compile affected callers. The named existing tests and
  new pinning cases are green.
- The green characterization commit `test(WP01): pin ...` precedes `refactor(WP01): ...`. Record both
  SHAs, the focused tests actually run and their before/after outcomes.
- At the module root on Linux, macOS (`darwin`) and Windows, use Go 1.27.4 and run
  `test -z "$(gofmt -l .)"`, `go build ./...` and `go vet ./...`. Run
  `go vet -tags contractclock ./...` and
  `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` for the
  affected tagged paths.
- Run `go test -count=1 ./cmd/agent-bus ./internal/{install,cli,storage/...,membership,messaging,wake}`
  on each native runner and run the requirement pins in their owning packages. Use the orchestrator for
  native or loopback runs unavailable in the local sandbox.
- Run the unchanged vectorgates for slices 1, 4, 4a, 5 and 6 using [quickstart.md](../quickstart.md) and
  CI parity for configuration, client attach, migration, index and retained restart paths. Use
  `--logical-time` for candidate slices 1, 4, 4a and 5, the pinned historical slice-4 baseline on Linux
  and macOS without that flag, and the configured service-enabled native slice-6 checks with the normal
  binary. Retain existing selections, baselines, allowances and traces. Confirm zero new gaps or
  exclusions.
- `TestSizeGate`, `TestLinkedModules`, `TestImportGraph` and `TestEmbeddedContractImports` pass.
  Record measured line counts and signed net savings per component and the tracking total, including
  receiver costs, zero savings and growth.
- Post-WP01 contract and platform headroom is measured against the old caps and available to WP02 and
  WP04.

## Risks

A test writer failing on a metadata page cannot demonstrate error identity. A restart fixture that
bypasses the retained binary or a bearer pin that never mutates the callback state can pass while
missing the intended behavior.

## Reviewer guidance

Claude Sonnet independently reviews this WP. Cap implementation and review at two rounds and
bring unresolved findings to the lead. Check the test-only SHA, refactor SHA, expected assertions,
native commands actually run and any remaining evidence gaps.

Check that the writer failure occurs inside the snapshot write and all three results survive. Trace the
live configure and attach wiring and check the original restart and bearer assertions. Compare the
post-WP01 contract and platform margins with the actual baseline.
