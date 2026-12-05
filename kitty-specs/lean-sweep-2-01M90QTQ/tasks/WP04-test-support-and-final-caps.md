---
work_package_id: WP04
title: Test support consolidation and final caps
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-020
- FR-021
- FR-022
- FR-023
- SC-001
- SC-002
- SC-004
- SC-006
- SC-005
planning_base_branch: feat/143-lean-cleanup
merge_target_branch: feat/143-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/143-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/143-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-sweep-2-01M90QTQ
base_commit: 13de3f44146113d8c7de14e1e6b2a64c1301bd00
created_at: '2026-12-04T18:44:27.194707+00:00'
subtasks:
- T021
- T022
- T023
- T024
- T025
- T026
- T027
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/storagetest/space.go
create_intent:
- internal/contracttest/certs/certs.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- cmd/agent-bus/dispatch_hosted_test.go
- cmd/agent-bus/hosted_create_test.go
- internal/api/gate_registration_test.go
- internal/api/helpers_test.go
- internal/api/lockout_test.go
- internal/api/logops_test.go
- internal/api/observe_test.go
- internal/api/page_test.go
- internal/api/pipeline_test.go
- internal/api/renew_test.go
- internal/api/retry_test.go
- internal/api/routes_test.go
- internal/api/server_test.go
- internal/api/wiring_test.go
- internal/cli/client_test.go
- internal/cli/helpers_test.go
- internal/contracttest/certs/certs.go
- internal/contracttest/fixture/http.go
- internal/contracttest/run/selftest_test.go
- internal/contracttest/run/testdata/fakecli/main.go
- internal/governance/exceptions_test.go
- internal/governance/helpers_test.go
- internal/governance/inspect_test.go
- internal/governance/mappings_test.go
- internal/governance/policies_test.go
- internal/governance/programs_test.go
- internal/governance/project_test.go
- internal/governance/publish_test.go
- internal/governance/reset_test.go
- internal/governance/source_test.go
- internal/identity/credentials_test.go
- internal/identity/helpers_test.go
- internal/identity/issuer_test.go
- internal/identity/list_test.go
- internal/identity/lockout_test.go
- internal/identity/ops_test.go
- internal/identity/renew_test.go
- internal/identity/reset_test.go
- internal/install/helpers_test.go
- internal/manager/alerts_test.go
- internal/manager/helpers_test.go
- internal/membership/helpers_test.go
- internal/membership/reset_test.go
- internal/membership/sessions_test.go
- internal/messaging/helpers_test.go
- internal/messaging/messages_test.go
- internal/platform/helpers_test.go
- internal/roster/eligibility_test.go
- internal/roster/helpers_test.go
- internal/roster/operator_test.go
- internal/roster/roster_test.go
- internal/roster/seat_hold_test.go
- internal/roster/selection_test.go
- internal/status/helpers_test.go
- internal/status/observations_test.go
- internal/status/readiness_test.go
- internal/status/wake_test.go
- internal/storage/storagetest/space.go
- internal/storage/storagetest/space_test.go
- internal/wake/fakes_test.go
- internal/wake/helpers_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Test support consolidation and final caps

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

Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the Claude fallback for implementing a WP (Claude Opus implements), Codex reviews that WP (the most capable Codex model, read-only). If no qualifying reviewer (a different model at the implementer's tier or higher) can complete the review, the WP parks until one is available; there is no degraded-review branch. Each review record names the models actually used (Kent ruling 2026-12-04; lead ruling 2026-12-04 06:42Z). Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any external network (loopback-only local tests are allowed; the orchestrator runs any loopback test the sandbox blocks). Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Deliver IC-04 and FR-020–022, record zero FR-023 implementation changes, and verify the integrated NFRs, success criteria and final caps.

### T021: Pin store metadata, callbacks and cleanup

- Capture all twelve declarations and the eight live caller inventories. Pin initial metadata, first-write callback success and failure, attribution and close-error handling on existing fixtures where uncovered. Exercise `TestAckIsAtomicAndCursorNeverLowers` and `TestStalledCommittingRefusalAndRollback`. Retain the out-of-scope in-package storage fixture as a control.

### T022: Pin TLS trust shapes and managed hosted setup

- Run `TestUnkeyedRotationRecoveryTLS`, `TestTLSTransport`, `TestFirstJoinAndResume`, `TestFakeCLICertificate` and `TestExternalRun`. Pin the issuer/trust shapes, hostname success and rejection, validity windows and artifact loading while retaining API protocol negotiation; assert the API certificate template separately. Record managed baseline fence, ownership and create runs with their full controls. Characterize ready, timeout, early exit and close error, plus the distinct read, release and shut-down order where uncovered. Capture baseline-positive probes and commit T021–T022 together green before migrating fixtures.

### T023: Replace twelve local tempStore declarations with one fixture

- Extend `internal/storage/storagetest` using `testing.TB`; preserve metadata, first-write callbacks, `t.Helper` attribution and close-error reporting. Delete four unused copies in install, platform, wake and CLI. Migrate every live caller in API, governance, identity, manager, membership, messaging, roster and status and delete all eight surviving package-local declarations. Use the WP01 and WP02 handoffs for `api/run_test.go` and `messaging/reconcile_test.go`. Keep the in-package storage fixture and current import, linkage and hygiene rules. Probe all twelve old declarations and eight consumer sets and run each suite.

### T024: Share certificate issuance and keep fixture-specific trust

- Factor common P-256/key and DER issuance into the standard-library-only `internal/contracttest/certs` leaf. Migrate CLI's CA/leaf, API's self-signed server, wake's self-signed CA-capable server and the fake CLI's actual `newCertificates`. Keep caller templates, hostnames, trust, expiry, verification, artifacts and cleanup. Keep `run` launching the fake CLI and loading its artifacts. Confirm all remaining issuance sites, test-only linkage and no import cycle.

### T025: Share managed 4d fixture setup and prove each case ran

- Reuse `fixture.HostedClient` or its transport constructor with the fence's dial override and 10-second client timeout; preserve the default five seconds and pinned TLS. Share readiness polling mechanics with TCP probe semantics for the fence (1-second dial, 20-second parent) and ownership (100ms dial, 15-second parent), both with 10ms retry. Preserve HTTP readiness's `/v1/health/ready`, 10-second bound and 50ms cadence. Keep close failures and early server exit distinct and ownership cleanup from receiving the exit result twice.
- Share file reads and free-address reservation with explicit release and close errors. Preserve fence bearer-before-trust and ownership/create trust-before-bearer, read/trim semantics, create's hold until setup/clock validation, host choice, leak/reply assertions and cleanup. Verify every former TLS, poll, read and reservation site goes through shared support.
- Run the unchanged Slice 4 gate, then run the explicit `hostedintegration` selections under CI-equivalent, isolated provisioning from [quickstart.md](../quickstart.md). Include `AGENT_BUS_4C_FENCE_ROOT`, managed operator state, stopped controller and ownership UID/path inputs. Record actual run/pass output for `TestHostedSwitchFenceVector/hc-switch-refused` including `switch-holds-fence` and `admission-holds-fence`; `TestHostedOwnershipVector/hc-switch-unsafe` including `safe-control`, `configure`, `cli-start` and `raw-http`; and `TestHostedCreateVector`. Skips do not count.

### T026: Record the Windows swap disposition and ratchet final caps

- Record FR-023 as omitted with zero implementation changes: independent hosted handles, named stage/service security with their own no-follow IDs, and repair's no-follow owner, raw DACL and content observations do not have a qualifying common replacement. Preserve #125 assertions, stubs, hooks and failure paths. Keep native Windows coverage including `TestHostedFeatureRecordSwap`, `TestHostedFeatureLockSwap`, `TestStageReleaseFinalSwap`, `TestStageReleaseCleanupSwap`, `TestRepairSwapEntry`, `TestRepairSwapEvidence`, `TestRepairSwapAcceptedRoot`, `TestRepairRegistrationDirectorySwap`, and `TestRegisteredBusRootsOwnerOnlyShortcutSwap`.
- Apply the final cap procedure below to the formatted candidate after the fixture refactor. Verify each cap independently, including formula equality, and rerun the gate. Report production and support by component and in total.

### T027: Verify the integrated revision and report acceptance

- Run the entire existing CI matrix and all configured vectors on the same final SHA as the frozen-surface comparison, no-op checks and measured-cap verification. Record all four conditional dispositions, the actual managed fixture runs, per-FR acceptance evidence and the final production reduction. Include the diagnostic, exact measured cap and green rerun for each actual cap crossing and the passing result with the unchanged cap for each checkpoint that fits. For SC-004, compare the frozen inputs byte-for-byte between main `c6253109` and the final CI SHA. The inputs are the `docs/design/*-contracts` directories (slice 1, 4, 4a, 5 and 6), including their `schemas/`, `vectors/` and `catalogue.json` files, and `internal/contracttest/gates/testdata/`, including the pins `freeze-rows.txt`, `frozen-vector-ids.txt` and `slice4b-contract-pins.txt`. Include the Slice 1 envelope and store schemas and Slice 4 parked envelope schema. Set `final_ci_sha` to the full final CI SHA and run from the repository root.

  ```bash
  git diff --exit-code --no-ext-diff --no-textconv c6253109 "$final_ci_sha" -- \
    ':(glob)docs/design/*-contracts/**' internal/contracttest/gates/testdata
  ```

  Record both SHAs and the zero exit status. A change to a frozen expectation fails the comparison independently of vector results. Hand the integrated revision and evidence to the orchestrator for independent full-diff review.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md) and [quickstart.md](../quickstart.md). Apply the spec's amendments, the plan's round-1 pins and round-2 actual-crossing rule and FR-019 note. Follow the approved #143 scope, existing allowed imports and frozen compatibility surfaces.

## Branch strategy

The planning base and merge target are `feat/143-lean-cleanup`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start after WP01, WP02, WP03 have merged. Record the starting, green pin and verified refactor SHAs. Use separate commits **test(WP04): pin store, certificate and managed hosted fixtures** and **refactor(WP04): share test fixtures and reconcile final caps** in that order.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise any needed edit before touching a path outside this list or using a handoff.

WP04 owns `cmd/agent-bus/hosted_create_test.go` and `internal/wake/fakes_test.go`. Provide early serialized pin and compile-critical patches for WP01's FR-014–016 checkpoints without starting the IC-04 fixture refactor. After WP01/WP02 merge, obtain the FR-020 fixture patches for their `internal/api/run_test.go` and `internal/messaging/reconcile_test.go`, respectively. After WP03 merges and the integrated candidate is formatted and measured, obtain the serialized final edit to its `internal/buildgate/gates_test.go`. Retain WP03 as sole manifest owner. Follow [tasks.md](../tasks.md) for the exact-patch procedure.

## Definition of Done

- The named behavioural pins pass on the existing entry points and are committed as `test(WP04): pin store, certificate and managed hosted fixtures` before implementation. The refactor preserves behaviour and the same pins pass afterward. Check same-fixture positive controls and add explicit wiring pins when the seam exists.
- For every delivered FR, record baseline-positive source probes and final declaration, build or call-site checks that reject a no-op. A final absence check must fail when the old declaration, duplicate or return shape is restored. A shared-rule wiring check must fail when any independently revertible site bypasses the surviving source. Verify isolated reversions or mutations against their own checks so an earlier failure cannot mask a missed assertion.
- With Go 1.27.4 at module root, require empty `gofmt -l .` output. Run `go build ./...`, `go vet ./...` and `go test -count=1` for `./cmd/agent-bus ./internal/api ./internal/cli ./internal/contracttest/... ./internal/governance ./internal/identity ./internal/install ./internal/manager ./internal/membership ./internal/messaging ./internal/platform ./internal/roster ./internal/service ./internal/status ./internal/storage/... ./internal/wake ./internal/buildgate` on native Linux, macOS (`darwin`) and Windows. Repeat the build and vet matrix and applicable tests with `-tags contractclock` and `-tags hostedintegration` where touched. For touched clock paths run `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` plus applicable tagged pins. Run touched hosted integration tests on Linux/macOS and build and vet `-tags hostedintegration,contractclock` on Linux/macOS and Windows. Rerun the FR-018 tagged contract checks on Linux/macOS and native Windows on the final SHA with the platform-specific keysets.
- Run vectorgates for slices 1, 4, 4a, 5 and 6 on their configured runners per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate 1, 4, 4a and 5. Slice 4 on Linux/macOS includes the pinned format-3 baseline (60 passes), then the candidate with 4d product and combined-tag hosted test helpers (78 passes), retaining CI's active/parked IDs, exact trace assertions, zero product failures, gaps and OS exclusions. Keep the format-2 secondary, selections and allowances, and Slice 6's opt-in and platform capability policy. Have the orchestrator run unavailable native or loopback legs and record tested SHAs.
- Run `go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate` and the existing build, import, linked-module and hygiene checks. Record the full SHA, scope and formatted counts at the baseline `c6253109fd6e80b502952965d83dcd26c51e4f46`, WP entry, pin and refactor checkpoints, and any receiver-helper checkpoints. Report baseline, final and net line changes per component and in total with production and test support separate. Count all tagged Go variants by the gate's existing rules. Use the same physical-line convention and `git diff --no-renames --numstat` for support, including excluded fixture packages, fake binaries' source and shared pin additions once. Report the paths and cap values with the counts.
- Measure the formatted integrated candidate with the incoming cap values. Verify launcher ≤797 and contract/core ≤1,327, and set both receiver caps to their exact measured counts. Carry forward each interim crossing’s diagnostic, exact measured cap and green rerun, and each passing result with an unchanged cap. Compare each formatted closeout checkpoint against the then-current contract/core cap and record the same evidence for each result. For each other touched production component require strict reduction and set `min(pre-mission cap, measured * 103 / 100)` using integer division. Keep untouched caps and existing counting/exclusion rules. Require the 18-row production sum below 40,826. Record baseline, final, saving, old/final cap and formula or exact receiver count, including equal caps, then rerun `TestSizeGate` and verify all CI at the delivered SHA.
- Record preserved results, refusals, ordering, replay and security checks. Require T027’s byte-for-byte comparison to pass for the named contract directories and pin files against main `c6253109` on the final CI SHA. Approved fixture-support changes may edit test helper source, test setup and callers, and fake CLI fixture source outside those paths while preserving fixture behaviour and independent expectations. Frozen files permit zero fixture-support edits. Preserve existing CI wiring and hygiene.

## Risks

Shared fixtures can hide checks by changing trust, readiness or transaction setup. A skipped fence produces misleading success. Counting support as product, using interim caps in the formula or missing a native leg can invalidate closeout.

## Reviewer guidance

Apply C-002's independent model pairing and record the actual models. Cap each checkpoint at two rounds under C-003. Fold findings likely in normal use or that could lose or corrupt data, leak a secret or cause a security failure. Record a one-line disposition for other findings and refer remaining blockers to the lead. Check green pin and refactor SHAs, no-op evidence, measured deltas and serialized handoffs.

Review fixture equivalence at each caller: issuer/trust and hostname, TCP probe versus HTTP readiness, error and cleanup order, native identity, and managed subtest execution. Compare reply refusal codes, ordering and redaction with the original tests. Verify the integrated pins still cover exact effect-key bytes, fresh account resolution with no stale account reuse, and the snapshot's five wire keys. Recompute both receiver counts, the other cap formulas and the 18-component total from the tested revision. Check zero FR-023 implementation changes and unchanged frozen surfaces.
