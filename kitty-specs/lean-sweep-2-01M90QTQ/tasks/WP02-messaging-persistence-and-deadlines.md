---
work_package_id: WP02
title: Messaging persistence and deadline consolidation
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-006
- FR-007
- FR-008
planning_base_branch: feat/143-lean-cleanup
merge_target_branch: feat/143-lean-cleanup
branch_strategy: Planning artifacts for this mission were generated on feat/143-lean-cleanup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/143-lean-cleanup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lean-sweep-2-01M90QTQ
base_commit: 09fd09aecab16df8eb4075f77b2fbdf1a55788ee
created_at: '2026-12-04T16:14:16.592528+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
- T013
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/handover.go
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/handover_reconcile_test.go
- internal/api/handover_sweep_clock_test.go
- internal/api/handover_test.go
- internal/messaging/ack.go
- internal/messaging/ack_test.go
- internal/messaging/handover.go
- internal/messaging/handover_reconcile.go
- internal/messaging/reconcile.go
- internal/messaging/reconcile_test.go
- internal/messaging/reset_test.go
- internal/messaging/stall.go
- internal/messaging/stall_test.go
- internal/messaging/work.go
- internal/messaging/work_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Messaging persistence and deadline consolidation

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

Deliver IC-02, FR-005 and FR-006. Deliver FR-007 only with independent formatted savings and preserved behaviour. Record FR-008 as omitted because its simplification removes zero formatted lines.

### T008: Pin save order, returned timestamps and evidence visibility

- Run `TestSuccessorLeadMutationRedactsEvidence`, `TestHandoverReconcileHTTPAndReplay`, `TestHandoverClaimHTTP` and `TestWorkTransitionsAndReplay`. Set the loaded row to T1 and the mutation clock to a distinct T2. For every response tail that returns a delivery, assert returned `delivery.updated_at` is T2 separately from durable readback. Pin persisted evidence, omitted reconciliation evidence versus empty nonparty cancellation evidence, and save failure suppressing later effects. Exercise successful and refused paths on the same fixture and assert the original obligation, delivery, deadline, inbox and activity order where applicable.

### T009: Pin exact deadline bytes and lookup precedence

- Use `TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange` and `TestHandoverExpiryRejectsSampledEpochAfterReplacement`. Compare stored and deleted keys against independent literal bytes or tuples passed directly to the existing encoder. Pin the unsigned Unix millisecond value, rule and delivery ID in that order. Cover stale scanning after policy drift, exact equality and sampled-epoch rejection after replacement.
- Pin `TestWorkTransitionsAndReplay`, `TestAckIsAtomicAndCursorNeverLowers`, `TestHandoverClaimHTTP`, `TestReconcileRefusals` and `TestHandoverReconcileHTTPAndReplay`. Add missing required-message rows and present controls through ack, stall and nonrecipient reconcile. Cover storage errors and their order, wrong recipient, stored-ID mismatch and replay proof where uncovered. Capture the baseline sources for T010–T013 and commit T008 and T009 green before refactoring.

### T010: Share save then stamp and matching response tails

- Apply FR-005 to the five sites in `handover.go`, `handover_reconcile.go`, `reconcile.go` and the two `work.go` paths. Keep evidence append before the save and stamp the response only on successful save. Use explicit party visibility for common OK projections. Preserve handover claim lease/effect data and work-specific tails. Keep obligation save before delivery save in closeWork, inbox deletion afterward, and begin-work deadline deletion before activity recording. Demonstrate each independently reverted wiring path fails the applicable source or behaviour check.

### T011: Unify writers, sweepers and cleanup on one deadline key

- Replace `notBegunKey` and `handoverDeadlineKey` with one rule-parameterized constructor for all writers, readers, deletion paths and tests, including confirm, sweep, reset, stall and work. Preserve tuple bytes and existing scans of stored NotBegun rows. Preserve the H3 sampled epoch recheck. Use independent baseline encodings for the byte oracle and final source checks for every former site.

### T012: Share the three qualifying lookup families

- Consolidate narrow recipient-owned lookups in handover, both work paths and ack; delivery/party lookups in both reconcile paths; and required-message checks in handover reconcile, stall and ack. Preserve the row returned on error where applicable, storage error order, missing-row/wrong-recipient refusals, stored-ID checks, proof, grants and historical receipts at their original caller. Record the formatted states immediately before and after applying only the FR-007 patch, their affected paths, production counts and delta. Use a separate FR-007 commit or preserve the exact isolated patch against a named revision. Drop all FR-007 implementation changes if the standalone saving is zero, the count increases, or behaviour verification fails. Record one source per rule and evidence for every former site when delivered.

### T013: Record FR-008 disposition and verify messaging before handoff

- Show the proposed handed/uncertain predicate deletion saves zero formatted lines. Keep those checks and #142 acknowledged/withdrawn precedence over a live lease. Record zero FR-008 implementation changes. Run the affected gates, capture the FR-007 standalone measurement and disposition, and hand off formatted messaging counts plus the FR-002 and FR-004 pin and call-site files.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md) and [quickstart.md](../quickstart.md). Apply the spec's amendments, the plan's round-1 pins and round-2 actual-crossing rule and FR-019 note. Follow the approved #143 scope, existing allowed imports and frozen compatibility surfaces.

## Branch strategy

The planning base and merge target are `feat/143-lean-cleanup`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start after WP01 has merged. Record the starting, green pin and verified refactor SHAs. Use separate commits **test(WP02): pin messaging timestamps, order, deadlines and refusals** and **refactor(WP02): share messaging writes and deadline keys** in that order. Record the distinct formatted FR-007 before and after states using a separate conditional refactor commit or an exact isolated patch against a named revision.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise any needed edit before touching a path outside this list or using a handoff.

WP02 retains manifest ownership of `internal/messaging/handover.go`, `internal/messaging/stall.go`, `internal/messaging/stall_test.go`, `internal/api/handover_test.go` and `internal/api/handover_sweep_clock_test.go`. After WP02 merges, provide WP03 the serialized FR-002 claim/readback and FR-004 expiry pin edits first, then the expiry call sites with the shared helper in the same refactor. `internal/api/handover_reconcile_test.go` stays with WP02. Hand `internal/messaging/reconcile_test.go` to WP04 after merge for the FR-020 fixture migration. Follow [tasks.md](../tasks.md) for the exact-patch handoff.

## Definition of Done

- The named behavioural pins pass on the existing entry points and are committed as `test(WP02): pin messaging timestamps, order, deadlines and refusals` before implementation. The refactor preserves behaviour and the same pins pass afterward. Check same-fixture positive controls and add explicit wiring pins when the seam exists.
- For every delivered FR, record baseline-positive source probes and final declaration, build or call-site checks that reject a no-op. A final absence check must fail when the old declaration, duplicate or return shape is restored. A shared-rule wiring check must fail when any independently revertible site bypasses the surviving source. Verify isolated reversions or mutations against their own checks so an earlier failure cannot mask a missed assertion.
- With Go 1.27.4 at module root, require empty `gofmt -l .` output. Run `go build ./...`, `go vet ./...` and `go test -count=1` for `./internal/api ./internal/messaging ./internal/buildgate` on native Linux, macOS (`darwin`) and Windows. Repeat the build and vet matrix and applicable tests with `-tags contractclock` and `-tags hostedintegration` where touched. For touched clock paths run `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` plus applicable tagged pins. Build and use the combined-tag 4d helper drivers for Slice 4.
- Run vectorgates for slices 1, 4, 4a and 5 on their configured runners per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate 1, 4, 4a and 5. Slice 4 on Linux/macOS includes the pinned format-3 baseline (60 passes), then the candidate with 4d product and combined-tag hosted test helpers (78 passes), retaining CI's active/parked IDs, exact trace assertions, zero product failures, gaps and OS exclusions. Keep the format-2 secondary, selections and allowances. Have the orchestrator run unavailable native or loopback legs and record tested SHAs.
- Run `go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate` and the existing build, import, linked-module and hygiene checks. Record the full SHA, scope and formatted counts at the baseline `c6253109fd6e80b502952965d83dcd26c51e4f46`, WP entry, pin and refactor checkpoints, and any receiver-helper checkpoints. Report baseline, final and net line changes per component and in total with production and test support separate. Count all tagged Go variants by the gate's existing rules. Use the same physical-line convention and `git diff --no-renames --numstat` for support, including excluded fixture packages, fake binaries' source and shared pin additions once. Report the paths and cap values with the counts.
- Carry forward WP01's measured contract/core checkpoint and record messaging headroom before WP03. `internal/buildgate/gates_test.go` belongs to WP03, with final edit by WP04 after merge. If a newly scoped counted change would cross a cap, bring the measured result to the orchestrator before integration and apply the round-2 actual-crossing rule only within the approved bounds.
- Record preserved results, refusals, ordering, replay, security checks and frozen wire, store, envelope and vector surfaces with zero differences. Preserve existing CI wiring and hygiene.

## Risks

A persisted timestamp can mask a missing response stamp. Sharing tails can reorder writes or reveal evidence. Recomputing keys from current policy can leave stale rows. Generic lookups can collapse distinct refusal or replay checks.

## Reviewer guidance

Apply C-002's independent model pairing and record the actual models. Cap each checkpoint at two rounds under C-003. Fold findings likely in normal use or that could lose or corrupt data, leak a secret or cause a security failure. Record a one-line disposition for other findings and refer remaining blockers to the lead. Check green pin and refactor SHAs, no-op evidence, measured deltas and serialized handoffs.

Compare T1/T2 on returned and durable fields separately. Trace error, obligation, inbox, deadline and activity order and literal refusal codes. Inspect omitted versus empty evidence and successor-lead redaction. Check unsigned deadline millisecond encoding, exact equality, sampled epoch, #142 precedence and unchanged effect-key bytes. The snapshot wire keys and hosted account freshness remain protected by the existing integration checks.
