---
work_package_id: WP04
title: Install and platform duplication and final size limits
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-007
- FR-011
- FR-012
- FR-013
- FR-014
- FR-015
- FR-016
- FR-017
- FR-018
- FR-019
- FR-020
- FR-021
- FR-022
- FR-023
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/136-lean-cleanup
merge_target_branch: feat/136-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/136-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/136-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-cleanup-01M8Z243
base_commit: 9ef1cd21d13e642dfcaf2ddcd572405add6794e8
created_at: '2026-12-04T01:19:25.161685+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
- T019
- T020
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/controller_service.go
create_intent:
- internal/platform/lock.go
- internal/platform/owner_read.go
- internal/storage/lock_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/buildgate/gates_test.go
- internal/cli/attempts.go
- internal/cli/config.go
- internal/cli/connect.go
- internal/cli/join.go
- internal/cli/join_test.go
- internal/cli/policycache.go
- internal/cli/policycache_test.go
- internal/cli/renew.go
- internal/cli/root_status.go
- internal/cli/seat_attempt.go
- internal/cli/seat_evidence.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/install/approval.go
- internal/install/configure.go
- internal/install/controller.go
- internal/install/controller_service.go
- internal/install/controller_service_test.go
- internal/install/handlers.go
- internal/install/health.go
- internal/install/hosted_feature.go
- internal/install/issuance_cleanup.go
- internal/install/journal.go
- internal/install/journal_history.go
- internal/install/journal_history_test.go
- internal/install/journal_test.go
- internal/install/live.go
- internal/install/live_test.go
- internal/install/machine_apply_test.go
- internal/install/migratereport.go
- internal/install/migratereport_test.go
- internal/install/plan.go
- internal/install/plan_test.go
- internal/install/prune_test.go
- internal/install/records.go
- internal/install/register.go
- internal/install/register_test.go
- internal/install/release.go
- internal/install/remove.go
- internal/install/repair.go
- internal/install/repair_test.go
- internal/install/restore.go
- internal/install/restore_test.go
- internal/install/rollback.go
- internal/install/rollback_cmd.go
- internal/install/rollback_cmd_test.go
- internal/install/rollback_test.go
- internal/install/service_steps.go
- internal/install/service_steps_test.go
- internal/install/source.go
- internal/install/status_test.go
- internal/install/verify.go
- internal/install/verify_test.go
- internal/install/wakeconfig.go
- internal/install/wakeconfig_test.go
- internal/platform/lock.go
- internal/platform/lock_test.go
- internal/platform/lock_unix.go
- internal/platform/lock_windows.go
- internal/platform/owner_read.go
- internal/service/wait.go
- internal/storage/lock.go
- internal/storage/lock_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Install and platform duplication and final size limits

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

Consolidate compatible install, platform and store primitives at their existing ownership boundaries.
Preserve each caller's observations and refusals. Measure the fully integrated production tree before
setting any final caps.

Scope for this package is FR-011–023, SC-001 and SC-004, plus the FR-007 file handoff from WP02.

### T013: Pin verification precedence, physical repair evidence and public lock behavior

- Use a WP04 starting head that includes WP01, WP02 and WP03. Record its SHA and TestSizeGate counts.
  Before changing any source, record each original FR-011–023 duplication, both lock targets and the
  shared-file FR-007 baseline sites.
- FR-011 (verify_test.go): Use the live-probe fixture to create an open journal or change the pointer
  record with the pointer target fixed, independently. Make each live probe defer a busy error. Require
  the pending-install refusal for the journal case and release_invalid for the record case. Assert that
  each post-probe decision wins over deferred busy.
- FR-012 (repair_test.go): Give repair a valid physical current pointer to a correctly staged release as
  its sole evidence. Assert acceptance. Isolate a manifest-derived release-ID mismatch and altered
  staged bytes in separate cases with physical pointer resolution still valid.
- FR-013 (lock_test.go): Exercise public LockWithin in shared mode on an existing owned lock. Confirm a
  second shared lock succeeds concurrently and the bytes are unchanged. Also run
  TestExistingSharedLockOpensReadOnly and the existing shared-reader case of TestControllerMigratePlan.

### T014: Pin dispatch, digest, refusal and recovery behavior before refactoring

- FR-016 (controller_service_test.go): Invoke controller.start and controller.stop by key through
  production install.Handlers() in the existing fixture. Assert the same results and side effects as the
  direct handlers.
- FR-018 (rollback_cmd_test.go and status_test.go): Pin fixed baseline digests over rollback inputs with
  install_root and controller absent and present. Keep a fixed removal raw-plan/digest compatibility
  pair from the baseline. For end-to-end replay, render a baseline journal template with the actual test
  roots, exact resume arguments and both stored absolute paths. Compute the expected digest
  independently of the helper under test. Assert successful resume and journal closure.
- FR-020 (migratereport_test.go): Pass a missing relative root with literal spelling distinct from its
  normalized path. Assert root_not_found and scope digest SHA-256 of the original operand.
- FR-021 (restore_test.go): Exercise corrupt-live fallback with a failing hash after inspection fails.
  Assert the original inspection error, candidate cleanup, byte-identical live DB and no backup or
  publication. The baseline may remove stale temporary files and write the candidate before inspection.
- FR-022 (rollback_test.go): Fail the current-pointer read and pointer-record read in separate cases.
  Assert rollback_unverified with reason interrupted in both, and verify a pointer failure
  short-circuits record reading.
- FR-023 (journal_history_test.go and repair_test.go): Use a strictly decodable valid journal under a
  different valid operation filename and a strictly decodable journal that fails valid() under its
  matching filename. Require history to return an error matching os.ErrInvalid for each. Require repair
  to skip each and reach later valid evidence, isolated from other evidence sources.
- Run the FR-015 legacy caller pins as controls, including TestApplyPreflightBusy,
  TestWaitStoppedQuiescence, TestWaitReadyRefusesUncorrelatedEvidence and TestControllerStopRefusals.
  Run T013 and T014's cases green on the current implementation, using the existing seams or filesystem
  fixtures. Record actual test names and commit as
  **test(WP04): pin install trust ordering, locks and replay**.

### T015: Share initial release verification and bounded manifest stages

- FR-011: Extend serviceStartInstall to return the initial checked pointer and record for verify. Keep
  journal-first order, refusal parameter (release_invalid for start/verify, state_conflict for register)
  and release verification. Update register.go. Verify retains its own journal and pointer rereads, deep
  comparison and precedence after the executable or live probe.
- FR-012: Share the capped reader and manifest decode/host selection in the install package. In source,
  validate pin shape before constructing/opening a source, compare original raw bytes before decode, and
  retain read-error versus overflow refusals. Repair resolves the physical pointer, opens verified
  evidence, checks the derived release ID and then staged bytes, preserving its boolean decision.
  Preserve both callers' deferred-close handling.
- Run the FR-011 and FR-012 characterizations and the corresponding existing plan pins.

### T016: Consolidate lock entry points before sharing the owner-only reader and store probe

- FR-013: Measure the committed pre-helper platform count under the existing 1,910-line cap. Move the two
  identical wrappers to platform/lock.go under unix || windows. Keep Lock's false, -1 defaults and
  LockWithin's exact arguments. Preserve native shared-reader access, Unix EINTR and close-based unlock,
  and Windows lock flags, retries and joined unlock/close errors. Format and commit the wrapper changes.
  Measure that commit and pass the old platform cap before FR-014.
- FR-014: Add the whole-file reader to platform/owner_read.go on the same supported build targets. Use
  OpenOwnerOnly, io.ReadAll and the original deferred-close error treatment. Remove both wrapper bodies
  from install/controller.go and cli/config.go. Update all owned production and test callers, including
  the explicit caller list in IC-04. Keep a private CLI function binding to the platform reader for the
  existing WP01-owned bearers.go call, and verify it has no writes or wrapper body. Preserve the
  independently verified repair and hosted reads. Format and commit the reader changes, then measure
  that commit against the 1,910-line cap.
- Complete WP02's FR-007 handoff in controller.go, config.go and their owned callers. Remove both
  remaining duplicate constructor bodies and use the contract constructors. Keep private CLI bindings
  for the unchanged pattern/required calls in WP01-owned bearers.go, and verify they have no writes.
  Preserve shapes and keep issuance_cleanup.go edits confined to constructor substitution if applicable.
  Rerun FR-007 pins and verify the nine original constructor bodies are gone.
- FR-015: Put the exclusive nonwaiting acquire/release probe next to storage.LockRoot. Move both
  existing sequences and update all install and service callers. Preserve the complete acquire/release
  error, file-existence prerequisites and busy, unmanaged, readiness and quiescence policy. Test the
  shared path in storage/lock_test.go with a successful acquire whose unlock returns a sentinel. A probe
  that drops the unlock error must fail the new test. Keep the seam private and local to the probe. Add
  this test with the new shared probe and keep the legacy caller pins in the before/after evidence.

### T017: Reuse handler bindings, generation comparison, approval digests and live status

- FR-016: Bind controllerStart and controllerStop directly under the existing keys in install.Handlers()
  and remove controllerStartHandler and controllerStopHandler. Preserve replaceable remove/repair
  bindings and removal approval validation. Rerun both dispatcher cases.
- FR-017: Replace manual GenerationBefore comparison with cmp.Compare over the same unsigned values and
  keep equality. Run TestApplyCaptureSingleChainInGenerationOrder.
- FR-018: Share contract.Canonical followed by releaseDigest inside install. Preserve the typed apply
  plan, the rollback map with install_root and its optional controller, removal's freshly marshaled
  approval bytes and original entry.Plan raw bytes on replay. Preserve each error mapping including
  os.ErrInvalid on replay. Rerun fixed digest and replay cases.
- FR-019: Remove readLiveStamp and consume the same stamp and error from readLiveStatus in plan.go. Move
  both test callers in live_test.go and plan_test.go to the surviving path, preserving scope/origin and
  unreadable result cases. Run both live plan approval tests.

### T018: Reuse migration refusal, restore hashing, rollback reads and journal validation

- FR-020: Reuse serviceRootNotFound only on the existing bare missing-root path, passing the original
  operand including relative spelling. Rerun the refusal and digest pin.
- FR-021: Use rollbackFileHash in the corrupt-live fallback with the existing maintenance source and
  file. Preserve streaming and joined close errors, and return the original inspection error on hash
  failure. Rerun the corrupt-live recovery and hash failure cases.
- FR-022: Reuse readInstallPointer. Preserve pointer-first read, short-circuit behavior and rollback
  interruption mapping. Rerun both failures and TestRollbackReconcilesPublishedPointerOnStrictError.
- FR-023: Share only the filename/body ID and valid() predicate after decoding. Keep readJournal
  behavior, history's existing closed-tail decode recovery and rejection of decoded invalid entries, and
  repair's skip/continue behavior. Exercise both fixtures plus the existing journal/history and repair
  pins.

### T019: Measure the fully integrated result and apply the final cap formula

- Format and commit the remaining production edits under the old caps. With all four WPs' production
  changes present, save the full commit SHA and verbose TestSizeGate output outside the repo as described
  in quickstart. Keep this pre-cap measurement distinct from the post-WP01, pre-helper, intermediate
  platform and final measurements.
- Compare every component (contract, platform, storage, identity, governance, membership, messaging,
  roster, manager, status, api, cli, install, service, launcher and wake) with the freshly measured
  implementation baseline. Record baseline count, final count, signed baseline-minus-final savings, old
  cap, rounded 103% count and adopted cap. Include zeros, growth and shared-helper receiver costs.
  Report both the WP04-only delta and the integrated totals. The total is tracking only.
- In internal/buildgate/gates_test.go adopt min(old limit, round(measured × 1.03)) for each component
  using actual counts. Calculate round as floor(measured × 1.03 + 0.5). Keep the old cap without
  escalation where the rounded count meets or exceeds it. Use the plan size table as a cross-check on
  components and baseline caps. The planning estimates of 248 overall and 97 install are projections.
- Independently check the configured caps against the formula and commit the cap changes. Measure the
  final commit and compare its TestSizeGate counts with the pre-cap run. Report progress against SC-001's goals of about 300 overall and 150 in
  install, and report any shortfall within approved scope. SC-001 requires a nonzero net reduction.

### T020: Verify the production changes and the final integrated matrix

- Rerun all characterization cases, FR-011–023 named pins and the FR-007 handoff pins. Probe every
  original location and trace the replacement call sites on all relevant targets. Apply the Definition
  of Done to the final committed revision.
- Provide the orchestrator with the before/after evidence, cap table, exact tested SHA and all
  verification outcomes. Collect the full existing CI matrix on the same final revision for NFR-002 and
  SC-003, including all configured native jobs and full vectorgates. Compare the frozen schemas, vector
  definitions, expected results and wiring with the baseline and confirm no new gaps or exclusions.

## Context

Read [spec.md](../spec.md), including the Amendments, [plan.md](../plan.md), [research.md](../research.md), and [quickstart.md](../quickstart.md).

IC-04 is the final integration step. FR-013 must land in the formatted source before FR-014 is added,
with measured counts between the two changes. WP04 consumes WP01's platform checkpoint and WP02's shared
contract constructors. The amendment controls the cap calculation and the plan's round-2 folds control
the affected test oracles. Keep restore attempt-file cleanup and the other deferred #136 items outside
this WP.

## Branch strategy

The planning base and merge target are `feat/136-lean-cleanup`. Use the orchestrator-assigned
worktree from finalized `lanes.json`. Never rebase.

Start after WP01, WP02 and WP03 are merged into the integration base. Preserve the commits for the green
legacy pins, the two intermediate platform measurements, the integrated refactor under old caps, and the
final cap changes. Use a worktree containing all dependencies for the final ratchet and verification.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map
decisions. Raise a needed edit before touching a path outside this list.

WP04 owns controller.go and config.go for both their FR-014 edits and the FR-007 handoff, and leaves
WP01's bearers.go to WP01. Use create_intent for the tagged wrappers, owner reader and storage probe
test. The existing hash and status helpers in internal/install/rollback_store.go and
internal/install/status.go are reused by callers. Only the size cap constants change in the build gate.

## Definition of Done

- Behavior is preserved through the live entry points. The original production probes find the specified
  copies or declarations on the baseline and confirm their removal at the delivered sites. Trace any
  replacements to their shared implementation and compile affected callers. The named existing tests and
  new pinning cases are green.
- The green characterization commit `test(WP04): pin ...` precedes all refactor commits. Record the
  characterization, measurement and final commit SHAs, the focused tests actually run and their
  before/after outcomes.
- At the module root on Linux, macOS (`darwin`) and Windows, use Go 1.27.4 and run
  `test -z "$(gofmt -l .)"`, `go build ./...` and `go vet ./...`. Run
  `go vet -tags contractclock ./...` and
  `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` for the
  affected tagged paths.
- Run `go test -count=1 ./cmd/agent-bus ./internal/{install,platform,cli,service,storage/...,buildgate}`
  on each native runner and run the requirement pins in their owning packages. Use the orchestrator for
  native or loopback runs unavailable in the local sandbox.
- Run the unchanged vectorgates for slices 1, 4, 4a, 5 and 6 using [quickstart.md](../quickstart.md) and
  CI parity for install, repair and update, including shared lock and owner-read paths. Use
  `--logical-time` for candidate slices 1, 4, 4a and 5, the pinned historical slice-4 baseline on Linux
  and macOS without that flag, and the configured service-enabled native slice-6 checks with the normal
  binary. Retain existing selections, baselines, allowances and traces. Confirm zero new gaps or
  exclusions.
- `TestSizeGate`, `TestLinkedModules`, `TestImportGraph` and `TestEmbeddedContractImports` pass.
  Record measured line counts and signed net savings per component and the tracking total, including
  receiver costs, zero savings and growth.
- Integrated component measurements, signed savings, formula checks, final caps and same-revision native
  CI evidence satisfy SC-001 and SC-004 and support SC-002 and SC-003.

## Risks

A single broad helper can move a trust check or merge distinct caller errors. Keep pre-fetch and
pre-decode checks, post-probe observations, journal decode recovery and OS-specific lock behavior at
their original boundaries. Measuring before formatting, excluding a receiver's additions or substituting
a projected cap invalidates the final comparison.

## Reviewer guidance

Claude Sonnet independently reviews this WP. Cap implementation and review at two rounds and
bring unresolved findings to the lead. Check the characterization, measurement and final commit SHAs,
expected assertions, native commands actually run and any remaining evidence gaps.

Trace caller ordering and side effects through the shared helpers. Check the fixed digest values and
dynamic replay fixture against the actual baseline. Verify the probe's unlock-error case, both platform
measurements under the old cap and the full component calculation separately from the passing size gate.
Review all 23 production probes and the frozen vector diff on the final revision. The orchestrator
collects the final CI evidence and runs the whole-diff review after mission merge.
