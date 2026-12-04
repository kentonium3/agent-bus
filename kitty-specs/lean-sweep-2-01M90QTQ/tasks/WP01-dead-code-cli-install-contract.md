---
work_package_id: WP01
title: Dead code, CLI, install and contract consolidation
dependencies: []
requirement_refs:
- FR-009
- FR-010
- FR-011
- FR-012
- FR-013
- FR-014
- FR-015
- FR-016
- FR-017
- FR-018
- FR-019
planning_base_branch: feat/143-lean-cleanup
merge_target_branch: feat/143-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/143-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/143-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-sweep-2-01M90QTQ
base_commit: 1349b50edf972123ea45f9eae25b956efd0a570a
created_at: '2026-12-04T15:17:51.478487+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contract/catalogue.go
create_intent:
- internal/contract/catalogue_base_test.go
- internal/contract/catalogue_hostedintegration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
- internal/api/hosted_admission_test.go
- internal/api/reset_integration_test.go
- internal/api/run_test.go
- internal/cli/client.go
- internal/cli/config.go
- internal/cli/config_test.go
- internal/cli/hosted_create_integration.go
- internal/cli/hosted_create_integration_test.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/remove.go
- internal/cli/remove_test.go
- internal/contract/api.go
- internal/contract/catalogue.go
- internal/contract/catalogue_base_test.go
- internal/contract/catalogue_hostedintegration.go
- internal/contract/catalogue_hostedintegration_test.go
- internal/contract/codes_test.go
- internal/core/hosted_launch.go
- internal/hostedtransport/create.go
- internal/hostedtransport/hostedtransport_test.go
- internal/hostedtransport/t3double/double.go
- internal/install/controller.go
- internal/install/controller_test.go
- internal/install/hosted_feature.go
- internal/install/hosted_feature_swap_test.go
- internal/install/hosted_feature_test.go
- internal/install/live.go
- internal/install/migratereport_test.go
- internal/install/register.go
- internal/install/restore.go
- internal/install/restore_test.go
- internal/install/t3_pairing_integration.go
- internal/install/t3_pairing_integration_test.go
- internal/install/t3_pairing_secret.go
- internal/install/wakeconfig.go
- internal/messaging/api.go
- internal/wake/attach.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Dead code, CLI, install and contract consolidation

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

Deliver IC-03 and FR-009–018. Include FR-019 only if its standalone formatted result preserves behaviour and saves production lines. Bank the catalogue/status deletions first and report the contract/core count at the WP01 checkpoint.

### T001: Pin rotation, configuration, refusal and hosted behaviour

- Pin `TestUnkeyedRotationRecoveryTLS` and `TestRemoveVerificationTLS` at their actual callers, including a bound-session control and unavailable-bearer-store first reply. Pin `TestControllerConfigure`, `TestHostedFeatureRead`, tagged `TestT3Pairing` and `TestClientConfigShape`. For FR-017 prefill the destination, prove plain unmarshal would modify it with the otherwise-decodable shape-invalid fixture, then require the production decoder to refuse `state_conflict` with the destination intact. Use a valid shape with an incompatible destination for the typed-failure check and include a valid control.
- Pin `TestHostedRefusalCatalogue`, `TestCatalogueCodes`, `TestCanaryChannels`, `TestHandoverExpiryRejectsSampledEpochAfterReplacement`, `TestAttachPolicyWait`, `TestPollNeverDelaysHeartbeat`, and `TestFirstJoinAndResume`. Compare effective baseline catalogue keys across both maps against a fixed test-owned base list, plus literal `re_pair_required` only on tagged POSIX. Pin all tagged row fields, ordinary and Windows absence, and the unknown-code panic.
- Exercise `TestHostedCreateVector` (create-only case), tagged `TestHostedCreateRecovery`, `TestHostedCreateRefusals`, and `TestRPCRefusals`. Pin a valid create-reply control and individually invalid cases for matching projection, non-nil slices, present `Resumed` and absent `Sequence`, keeping the promised thread ID and checking the `MayHaveWritten` mapping in those cases. Add a reply that changes only the top-level `ThreadID` from the valid control, keeping the nested ID and all other fields valid. Require `ResponseInvalid` with `MayHaveWritten` set. Verify that removing only the top-level comparison makes this pin fail. Capture the managed create run. Record baseline-positive probes for each cut and commit these and T002's behaviour pins together before the refactor.

### T002: Pin hosted-seat wire compatibility and adapter results

- Use `TestHostedSeatSnapshotRunningAndStopped` and `TestHostedFeatureDisableFence`. Pin exactly `ID`, `Backend`, `Live`, `Outstanding`, and `Unresolved` from an emitted row. Feed independent old-format rows into the running reader, with `Outstanding: true` and `Unresolved: true` in separate cases, and assert each decoded flag. Exercise cancellation, successful nonempty rows and non-nil empty results at the command adapter. Pin existing error propagation and nil output. Exercise populated rows paired with a stopped-store close error at the command boundary as soon as the T006 seam exists.

### T003: Move rotation retry and share the configuration decoder

- Move `callWithRotation` from `cli/recovery.go` onto `writeRun` and route both `cli/client.go` and `cli/remove.go` through it. Preserve the retry destination, bound-session bypass, first reply when the bearer store is unavailable and successful run-only session and bearer updates.
- Expose the existing shape-then-typed CLI decoder at the existing install-to-CLI edge. Route every former install decode site through it with `CodeStateConflict`, using a thin refusal-binding adapter only if smaller. Probe for one surviving implementation and the original refusal at both failure points.

### T004: Remove dead helpers and narrow the hosted and wake calls

- Delete `CleanCapture` and `deadlineRecord`. Verify declaration absence across build selections, live `CleanText` and `RequestLog` use, and preserved deadline index behaviour. Delete `ControllerConfigure` and switch every API and install caller, including restore, migration and swap setup, to `ControllerConfigureWithHosted(families, nil, CheckHostedTarget)` with the package-appropriate qualification.
- Replace `install.T3RePairRequired` at both production sites and all tagged tests with `contract.CodeRePairRequired`. Make `Environment.Launch` return only `error`, remove exported `CreateResult`, and keep private reply decoding with its checks and failure classification. Update both Launch callers. Route `wake.Main` through `MainWithTiming` with zero options and the old scaled test directly through `attachWithTiming`. Coordinate the WP04-owned companion edits in the same green change.

### T005: Consolidate the catalogue and record the saved headroom

- Remove `HTTPStatuses` and the clone import if unused. Keep same-package assertions reading `lookup(code).HTTP` without mutation. Register the unchanged tagged row directly in the initialized base catalogue, remove the second map and fallback, and verify the effective keyset and all surviving map keys against the independent build-selected expectations. Keep the embedded base catalogue frozen. Measure the formatted count after the cuts, before applying the isolated FR-019 patch.

### T006: Share the hosted-seat snapshot only with measured savings

- Use one five-field struct in contract and aliases in core and install. Remove command-side per-row conversion and use `Outstanding` and `Unresolved` for install blockers. Preserve context cancellation, read-error and close-error propagation with nil outward rows, and non-nil empty success. Keep existing API and membership production callers through the aliases. Choose the smallest command-local injection seam for `api.HostedSeatSnapshot` in `dispatch.go`; use populated rows plus a close error and require the original error and nil outward rows. Keep success controls and charge the seam to FR-019's standalone production delta. Record the formatted states immediately before and after applying only the FR-019 patch, their affected paths, production counts and delta. Use a separate FR-019 commit or preserve the exact isolated patch against a named revision. If the standalone saving is zero, the count increases, or behaviour verification fails, omit all FR-019 implementation changes and record the evidence.

### T007: Verify the cuts and hand off measured headroom

- Run the package, vector and size checks below. Record baseline and final probes for every removed symbol, return shape and implementation, including all former sites and independent reverts. Report the WP's exact contract/core count, the then-current cap and gate result, and FR-019’s standalone measurement and disposition. Send the verified CLI/install surfaces and count to WP03.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md) and [quickstart.md](../quickstart.md). Apply the spec's amendments, the plan's round-1 pins and round-2 actual-crossing rule and FR-019 note. Follow the approved #143 scope, existing allowed imports and frozen compatibility surfaces.

## Branch strategy

The planning base and merge target are `feat/143-lean-cleanup`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start from the orchestrator-assigned base. Record the starting, green pin and verified refactor SHAs. Use separate commits **test(WP01): pin rotation, config, catalogue and hosted entry points** and **refactor(WP01): remove dead code and consolidate entry points** in that order. Record the distinct formatted FR-019 before and after states using a separate conditional refactor commit or an exact isolated patch against a named revision.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise any needed edit before touching a path outside this list or using a handoff.

WP04 owns `cmd/agent-bus/hosted_create_test.go` and `internal/wake/fakes_test.go`. Through the orchestrator, include their baseline test additions in the green pin checkpoint where needed. At the refactor checkpoint include the command alias/Launch caller migration and the scaled attach caller migration atomically with FR-014–016. After WP01 merges, hand `internal/cli/hosted_create_integration.go`, `internal/cli/hosted_create_integration_test.go`, `internal/install/hosted_feature.go` and `internal/install/hosted_feature_test.go` to WP03 for FR-001 pins and wiring. After WP01 merges, hand `internal/api/run_test.go` to WP04 for FR-020 fixture migration. Each patch follows the serialized procedure in [tasks.md](../tasks.md).

## Definition of Done

- The named behavioural pins pass on the existing entry points and are committed as `test(WP01): pin rotation, config, catalogue and hosted entry points` before implementation. The refactor preserves behaviour and the same pins pass afterward. Check same-fixture positive controls and add explicit wiring pins when the seam exists.
- For every delivered FR, record baseline-positive source probes and final declaration, build or call-site checks that reject a no-op. A final absence check must fail when the old declaration, duplicate or return shape is restored. A shared-rule wiring check must fail when any independently revertible site bypasses the surviving source. Verify isolated reversions or mutations against their own checks so an earlier failure cannot mask a missed assertion.
- With Go 1.27.4 at module root, require empty `gofmt -l .` output. Run `go build ./...`, `go vet ./...` and `go test -count=1` for `./cmd/agent-bus ./internal/api ./internal/cli ./internal/contract ./internal/core ./internal/hostedtransport/... ./internal/install ./internal/messaging ./internal/wake ./internal/buildgate` on native Linux, macOS (`darwin`) and Windows. Repeat the build and vet matrix and applicable tests with `-tags contractclock` and `-tags hostedintegration` where touched. For touched clock paths run `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` plus applicable tagged pins. Run touched hosted integration tests on Linux/macOS and build and vet `-tags hostedintegration,contractclock` on Linux/macOS and Windows. Run `go test -count=1 -tags hostedintegration ./internal/contract ./internal/cli ./internal/install ./internal/hostedtransport/...` on Linux/macOS and `GOOS=windows go test -count=1 -tags hostedintegration ./internal/contract` on native Windows. Require `re_pair_required` only on tagged Linux/macOS, with ordinary and native Windows tagged absence.
- Run vectorgates for slices 1, 4, 4a, 5 and 6 on their configured runners per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate 1, 4, 4a and 5. Slice 4 on Linux/macOS includes the pinned format-3 baseline (60 passes), then the candidate with 4d product and combined-tag hosted test helpers (78 passes), retaining CI's active/parked IDs, exact trace assertions, zero product failures, gaps and OS exclusions. Keep the format-2 secondary, selections and allowances, and Slice 6's opt-in and platform capability policy. Have the orchestrator run unavailable native or loopback legs and record tested SHAs.
- Run `go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate` and the existing build, import, linked-module and hygiene checks. Record the full SHA, scope and formatted counts at the baseline `c6253109fd6e80b502952965d83dcd26c51e4f46`, WP entry, pin and refactor checkpoints, and any receiver-helper checkpoints. Report baseline, final and net line changes per component and in total with production and test support separate. Count all tagged Go variants by the gate's existing rules. Use the same physical-line convention and `git diff --no-renames --numstat` for support, including excluded fixture packages, fake binaries' source and shared pin additions once. Report the paths and cap values with the counts.
- WP03 owns `internal/buildgate/gates_test.go`. Run the gate after the catalogue cuts and after the independently measured FR-019 checkpoint. If WP01 unexpectedly crosses the then-current contract/core cap within 1,327, coordinate a serialized edit via WP03's manifest ownership before integration. Record the actual pre-edit diagnostic, set exactly the measured count in the same checkpoint and rerun green; pass the new cap and evidence to WP03. Refer a larger count under C-004. If no crossing occurs, retain the current cap and record the passing result.
- Record preserved results, refusals, ordering, replay, security checks and frozen wire, store, envelope and vector surfaces with zero differences. Preserve existing CI wiring and hygiene.

## Risks

Rotation can replay against the wrong session or destination. Shape-invalid input can mutate the target before refusal. A typed round trip can conceal a snapshot wire-key rename, and a tagged keyset assertion can hide a second lookup.

## Reviewer guidance

Apply C-002's independent model pairing and record the actual models. Cap each checkpoint at two rounds under C-003. Fold findings likely in normal use or that could lose or corrupt data, leak a secret or cause a security failure. Record a one-line disposition for other findings and refer remaining blockers to the lead. Check green pin and refactor SHAs, no-op evidence, measured deltas and serialized handoffs.

Trace binding and refusal codes and ordering through both rotation callers, shape validation, hosted replies and tagged registration. Check snapshot wire keys, separate blockers, cancellation and nil/error handling at the adapter. Verify hosted recovery still uses the selected account without stale account reuse and that no account/trust fallback was changed. Check unchanged handover effect-key bytes and evidence redaction through the deadline and wake controls. Compare the FR-019 standalone count with its seam included.
