---
work_package_id: WP03
title: Cross-slice rules and measured receiver caps
dependencies:
- WP01
- WP02
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- SC-003
- SC-005
planning_base_branch: feat/143-lean-cleanup
merge_target_branch: feat/143-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/143-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/143-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-sweep-2-01M90QTQ
base_commit: 1e666d740f23c3065bd3a6832d745932f01daa7a
created_at: '2026-12-04T17:13:29.955324+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
- T019
- T020
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/launcher/hosted_paths.go
create_intent:
- internal/contracttest/handoverkey/vector.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/buildgate/gates_test.go
- internal/cli/connect.go
- internal/cli/launch_child.go
- internal/contract/intent.go
- internal/contracttest/handoverkey/vector.go
- internal/contracttest/run/hosted.go
- internal/core/types.go
- internal/launcher/hosted_paths.go
- internal/membership/intents.go
- internal/membership/intents_test.go
- internal/messaging/deliveries.go
- internal/messaging/deliveries_test.go
- internal/wake/attach_test.go
- internal/wake/handover.go
- internal/wake/policy_wait_test.go
- internal/wake/poller_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Cross-slice rules and measured receiver caps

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

Deliver IC-01 and FR-001–004 after both upstream packages merge. Own the sole build-gate manifest entry and the expected first contract/core cap crossing.

### T014: Pin account selection and authenticated revalidation

- Through `HostedTargetAccess.Check` without a `LaunchUID` override, pin numeric EUID fallback independently of a named entry, matching configured account, absent or mismatched config, lookup/trust failures and non-POSIX short circuit. Retain the explicit UID override control. Run tagged `TestHostedCreateRecovery`, `TestHostedCreateRefusals` and 4d hosted vectors.
- Seed a pending launch journal with its independently computed lowercase SHA-256 fingerprint over compact JSON with keys `Account` and `UID` in that order. Verify recovery uses the known username and UID. In a separate case change the configured account after preflight and before authenticated socket preparation. Assert `state_conflict` and zero launch writes. The unchanged-account case must launch. Coordinate WP01's test-file handoff.

### T015: Pin handover effect-key bytes and suppressed effects

- Use one test-support literal vector in `internal/contracttest/handoverkey/vector.go`: ID `d-abcdefghijklmnopqrstuvwxyz`, UTF-8 preimage `["handover","d-abcdefghijklmnopqrstuvwxyz"]` (43 bytes, no newline) and lowercase ASCII hex `4fc9fbf881d84394422bdc082eafe6a27830661bf4414f71953d29600f6c35a9`. Cover messaging creation through the real mint with a serial, restored test random reader as described in research. Assert the same literal expected key in `TestHandoverClaimHTTP` readback and through `TestReceiverHandoverGates` validation and actual dispatch, independently of any production digest helper. Mutate each claim key field separately and require zero dispatch and zero confirmation. Include the valid dispatch-and-confirm control, invalid delivery ID refusal, replay and elapsed-lease suppression.

### T016: Pin startup recovery and expiry eligibility before refactoring

- Use `TestFirstJoinAndResume` and `TestRotationReplayOnRestart` and the production client path with a retained matching H2 attempt. Assert recovery exactly once after successful startup check on the bound session and before inbox polling. Use the recovery-only `attempts/candidate.json` directory to force the logged error and continuing poll, plus startup refusal with zero recovery. An ordinary replay HTTP failure is swallowed and does not prove the log branch.
- Run `TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange`, `TestHandoverClaimHTTP`, `TestSweepHandoverAtDeadline` and `TestIntentDeadline`. Pin handover missing-policy 300 seconds and a present-policy control on the same fixture, found-zero messaging values, scoped/unscoped and zero join policies, and read-error propagation. Record baseline-positive probes for each old rule and commit T014–T016 green.

### T017: Share launch-account selection beside the launcher check

- Place the OS resolver beside `launcher.CheckHostedTarget`; take eligible configuration and an explicit numeric or named mode. Preserve install's early non-POSIX and explicit UID paths, endpoint/config read and trust order, same hat/origin matching, missing-config fallback, lookup/refusal mapping and downstream path checks. Use account-agnostic CLI primitives for validated inputs where needed and remove `cli.HostedTargetUID`. Keep tagged create's effective named lookup, configured selection, fingerprint and re-resolution before writing, and the harness's named effective user and own error. Probe every former derivation and measure launcher with the receiver procedure below.

### T018: Share the effect key and policy expiry selectors

- Implement `contract.HandoverEffectKey` with the existing digest and exact minted-ID JSON bytes. Route messaging creation and wake through it. Keep invalid request-ID refusal and both wake key comparisons plus recipient, epoch, replay, deadline and acceptance-before-confirm gates. Prove the literal golden stays independent of the helper.
- Share the default selector beside `core.Expiry`; pass each caller's value, default and override eligibility. Keep original read-error branches, clocks and deadline construction. Defaults are 900 seconds for NotBegun, 300 for handover and 1800 for join. Found zero is an override in messaging; join overrides only when scoped and nonzero. Land both WP02-owned expiry call-site changes with the helper. Measure contract/core after each helper and apply T020 at an actual crossing.

### T019: Make wake recovery an explicit dependency and verify it

- Extend private `attachClient` with `RecoverHandoverConfirms(context.Context) error`. Call after successful initial check with the bound context and before inbox polling. Retain the diagnostic and continuation on error and existing heartbeat and readiness timing. Update affected fakes deliberately. Repeat the success, logged-error and startup refusal pins through supervisor startup with a recovery-capable fake and verify the old concrete `*cli.Client` assertion is gone.

### T020: Measure receiver crossings and hand the cap evidence to WP04

- Apply the receiver procedure below during each formatted helper checkpoint. Record every actual contract/core cap crossing, exact measured intermediate cap and passing rerun, or the passing unchanged gate if there was no crossing. Handle any authorized launcher raise in this same file owner. Record both component counts, report per-component production and support deltas and send WP04 the cap patch history and passing revision.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md) and [quickstart.md](../quickstart.md). Apply the spec's amendments, the plan's round-1 pins and round-2 actual-crossing rule and FR-019 note. Follow the approved #143 scope, existing allowed imports and frozen compatibility surfaces.

## Branch strategy

The planning base and merge target are `feat/143-lean-cleanup`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start after WP01, WP02 have merged. Record the starting, green pin and verified refactor SHAs. Use separate commits **test(WP03): pin account selection, effect-key bytes, startup recovery and expiry** and **refactor(WP03): share cross-slice rules and apply measured cap crossings** in that order.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise any needed edit before touching a path outside this list or using a handoff.

After WP01 and WP02 merge, request exact serialized patches for FR-001 in WP01's `internal/cli/hosted_create_integration.go`, `internal/cli/hosted_create_integration_test.go`, `internal/install/hosted_feature.go`, `internal/install/hosted_feature_test.go`; and for FR-002/004 in WP02's `internal/api/handover_test.go`, `internal/api/handover_sweep_clock_test.go`, `internal/messaging/stall_test.go`, `internal/messaging/handover.go`, `internal/messaging/stall.go`. Stage existing-behaviour pins before the new helpers. Include compile-critical dependent wiring in the same refactor. WP03 owns `internal/buildgate/gates_test.go` and passes it to WP04 after merge for final formula and receiver cap updates. See [tasks.md](../tasks.md).

## Definition of Done

- The named behavioural pins pass on the existing entry points and are committed as `test(WP03): pin account selection, effect-key bytes, startup recovery and expiry` before implementation. The refactor preserves behaviour and the same pins pass afterward. Check same-fixture positive controls and add explicit wiring pins when the seam exists.
- For every delivered FR, record baseline-positive source probes and final declaration, build or call-site checks that reject a no-op. A final absence check must fail when the old declaration, duplicate or return shape is restored. A shared-rule wiring check must fail when any independently revertible site bypasses the surviving source. Verify isolated reversions or mutations against their own checks so an earlier failure cannot mask a missed assertion.
- With Go 1.27.4 at module root, require empty `gofmt -l .` output. Run `go build ./...`, `go vet ./...` and `go test -count=1` for `./cmd/agent-bus ./internal/api ./internal/cli ./internal/contract ./internal/contracttest/run ./internal/core ./internal/install ./internal/launcher ./internal/membership ./internal/messaging ./internal/wake ./internal/buildgate` on native Linux, macOS (`darwin`) and Windows. Repeat the build and vet matrix and applicable tests with `-tags contractclock` and `-tags hostedintegration` where touched. For touched clock paths run `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` plus applicable tagged pins. Run touched hosted integration tests on Linux/macOS and build and vet `-tags hostedintegration,contractclock` on Linux/macOS and Windows.
- Run vectorgates for slices 1, 4, 4a, 5 and 6 on their configured runners per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate 1, 4, 4a and 5. Slice 4 on Linux/macOS includes the pinned format-3 baseline (60 passes), then the candidate with 4d product and combined-tag hosted test helpers (78 passes), retaining CI's active/parked IDs, exact trace assertions, zero product failures, gaps and OS exclusions. Keep the format-2 secondary, selections and allowances, and Slice 6's opt-in and platform capability policy. Have the orchestrator run unavailable native or loopback legs and record tested SHAs.
- Run `go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate` and the existing build, import, linked-module and hygiene checks. Record the full SHA, scope and formatted counts at the baseline `c6253109fd6e80b502952965d83dcd26c51e4f46`, WP entry, pin and refactor checkpoints, and any receiver-helper checkpoints. Report baseline, final and net line changes per component and in total with production and test support separate. Count all tagged Go variants by the gate's existing rules. Use the same physical-line convention and `git diff --no-renames --numstat` for support, including excluded fixture packages, fake binaries' source and shared pin additions once. Report the paths and cap values with the counts.
- Measure contract/core against its then-current cap at each formatted checkpoint before changing it. For each actual crossing within 1,327, capture the full `TestSizeGate` failure (projected `contract: 1327 lines exceeds budget 1321`), set the cap to the exact measured count in this WP and rerun the gate green before integration. If the count fits, retain the cap at this checkpoint and capture the passing result. Launcher is measured against baseline 785 (maximum 797, +12) and the existing cap of 809, so no early raise is projected. Apply any authorized early launcher raise in this same owner, with actual diagnostic, measured cap and green rerun. Refer a receiver overage to the lead under C-004 before accepting growth or expanding scope. Hand off the actual incoming cap values for WP04 closeout, along with each crossing’s diagnostic, exact measured cap and green rerun, and each passing result with an unchanged cap. WP04 reconciles both receiver caps to the exact integrated count.
- Record preserved results, refusals, ordering, replay, security checks and frozen wire, store, envelope and vector surfaces with zero differences. Preserve existing CI wiring and hygiene.

## Risks

Cached account selection can launch under stale identity; dropping the username can hide journal drift. A shared digest can make both paths agree on wrong bytes. A generic zero rule can change deadlines, and moving recovery can race polling.

## Reviewer guidance

Apply C-002's independent model pairing and record the actual models. Cap each checkpoint at two rounds under C-003. Fold findings likely in normal use or that could lose or corrupt data, leak a secret or cause a security failure. Record a one-line disposition for other findings and refer remaining blockers to the lead. Check green pin and refactor SHAs, no-op evidence, measured deltas and serialized handoffs.

Independently check exact effect-key preimage and bytes through mint, readback, validation and dispatch. Observe each bad key and invalid, replayed and elapsed claims suppressing dispatch and confirm, with success on the same fixture. Trace account resolution through endpoint trust, named versus numeric mode, the journal fingerprint and fresh revalidation before write, with no stale account reuse. Check refusal codes and ordering, bound startup recovery, policy errors and found-zero overrides. Recheck evidence redaction and unchanged snapshot wire keys through the shared-path tests. Confirm the actual cap crossings and handoff evidence.
