---
work_package_id: WP03
title: Expiry, current-lead alert and scoped reconciliation
dependencies:
- WP01
- WP02
requirement_refs:
- FR-004
- FR-005
- FR-006
- SC-002
- SC-004
planning_base_branch: feat/4f1-handover
merge_target_branch: feat/4f1-handover
branch_strategy: Planning artifacts for this mission were generated on feat/4f1-handover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/4f1-handover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-handover-01M8ZN3Y
base_commit: 3e10dce077bfd4d358b8cfe4d42b7e499c086507
created_at: '2026-12-04T08:05:57.965552+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
- T017
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/stall.go
create_intent:
- internal/api/handover_reconcile_test.go
- internal/api/handover_sweep_clock_test.go
- internal/messaging/handover_reconcile.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/handover_reconcile_test.go
- internal/api/handover_sweep_clock_test.go
- internal/api/run.go
- internal/api/wire.go
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/commands.go
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/cli/help.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/core/due.go
- internal/core/types.go
- internal/core/types_test.go
- internal/manager/alerts.go
- internal/manager/alerts_test.go
- internal/manager/catchup_test.go
- internal/manager/sweeper.go
- internal/manager/sweeper_test.go
- internal/messaging/handover_reconcile.go
- internal/messaging/messages.go
- internal/messaging/reconcile_test.go
- internal/messaging/stall.go
- internal/messaging/stall_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Expiry, current-lead alert and scoped reconciliation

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

Apply H3–H5. Deliver FR-004–006, extend FR-007 and FR-010 through real transitions and support FR-011's expiry and recovery vectors. Provide SC-002 and SC-004 evidence and contribute to SC-005 and SC-006.

### T012: Pin exact-deadline expiry, tied mutations and current-lead alert routing

- Start `TestSweepHandoverAtDeadline` on the production timed sweep. At exact equality observe WP02's fresh refusal on the still-active lease and then signal the sweep. Pin current lease expiry and same-fixture pre-deadline and confirmed controls. Build stale and newer-epoch controls, including a forced same-deadline replacement.
- Assert comparator order using synthetic `delivery_stalled` entries, and inspect ordered writes in a real tied batch with reverse subject order, active work and live session controls. Separately demonstrate session-expiry's own inline stall effect. Pin `TestHandoverExpiryAlertsCurrentLead`: the current lead sees no matching alert before expiry, then reads the delivery-correlated alert after expiry. Include changed lead standing by publication.

### T013: Pin HTTP and CLI evidence, authority and MCP attempt boundaries

- Start `TestHandoverReconcileHTTPAndReplay` and `TestHandoverReconcileAttempt`. Verify authorized recipient and own-project lead success, lost lead standing, lost grant before replay, wrong project, and no independent authority for operators or runners. Check party disclosure and nonparty redaction including notes and replay. Cover matching receipt, conclusive rejection and enforced dedup, and reject absent/insufficient proof, wrong key and kind, and untrusted references.
- Commit H5 for epoch 1, claim epoch 2 and replay the old H5. Require the saved result and unchanged epoch-2 lease, work claim and evidence count. Expire epoch 2 and submit the old rejection with a fresh key; require `state_conflict` and unchanged state. Drop an initial committed reconcile reply and recover with only `--attempt` and one stored evidence entry. Assert HTTP `request_invalid` and CLI `usage_invalid` on omitted evidence.
- In the existing HTTP replay table, commit a valid H4/H5 decision. Make the trusted provider proof unavailable and replay with the same caller, key and request bytes under unchanged authority. Require refusal and unchanged delivery, work claim, saved decision and evidence count. Restore the proof and require the original saved decision with `replayed: true` and exactly one stored evidence entry. Share the existing replay setup and readbacks within the 15-net-line API allowance for this check.
- In shared tool recovery prove locally refused stored handover intent with zero HTTP calls and a successful stored consumption replay on the same fixture. Save the intended failures before implementation and commit **test(WP03): pin expiry, scoped evidence and reconcile recovery**.

### T014: Apply H3 through the current deadline sweep and publish a plain alert

- Reuse indexed messaging `Due`/`Apply`, manager `applyInstant` and catch-up. Treat the index row as a wake-up, carry the sampled current epoch through collection and recheck the current lease and deadline before the write. Clear lease and scheduling, materialize age and set `handover_uncertain` while preserving consumption, work claim, session, epoch and effect key.
- In `core.ruleOrder`, preserve the relative order of existing rules and ensure `session_lease`, `retirement`, `not_begun`, `delivery_stalled`, `handover_uncertain` in that order, with subject ID ties. Leave the existing inline stall mechanism in place.
- Use messaging's existing `PublishAlert` and D42 membership lookup for the delivery project's current live lead at publication. Use the plain alert with delivery, lease epoch as episode and optional request link. The approved manager cut defers per-epoch deduplication, its delayed-publication epoch recheck and associated tests to #138. Register the sweep rule in the server log via WP02’s handoff. Require literal `"rule":"handover_uncertain"` and live last-change/status readback after H3.

### T015: Implement H4/H5 and facet-scoped receipt replay

- Widen the live shared `message.reconcile` handler and schema, with a replay hook on the existing operation descriptor. Require recipient or live current lead of the parent message's project under D42, plus effective `reconcile` on execution and replay. Keep consumption semantics. Separate acting authority from sender/recipient party status and apply R-36 to evidence and notes in results, views and replay.
- Resolve an evidence reference against a trusted, local, controller-side provider verifier through the owned fixture/configuration. Verify proof kind and the original delivery effect key. H4 requires `provider_received` and sets `handed`. H5 requires conclusive `provider_rejected` for the current disputed epoch or provider-enforced `provider_idempotent` under the stable key, then sets `not_handed`. Save evidence once and preserve consumption, work claim and age. An absent required `/evidence` is a validation error. Well-formed insufficient proof returns `state_conflict`. Refuse unverifiable, unavailable or mismatched proof without provider I/O.
- On replay, recheck current identity, authority, proof and redaction, using the saved disputed epoch for H5 rejection. Return the saved decision with `replayed: true` and zero delivery writes. Give WP04 the verifier contract for its cross-process ledger.

### T016: Widen CLI reconcile and guard the stored facet for MCP

- Support `agent-bus message reconcile --facet handover` in existing CLI metadata, grammar, help and keyed attempt flow. Preserve attempt-only recovery using the original body and key. Add the missing-evidence CLI classification and prove the HTTP and CLI outcomes agree with their contracts.
- Inspect the stored reconcile facet in the existing MCP tool replay binding before sending HTTP. Refuse stored handover intent locally with `usage_invalid`. Keep existing MCP consumption recovery and session/conversation/project checks under D51. Leave #138 parity deferred.

### T017: Verify expiry and scoped recovery and report the running budget

- Save production sweep, log, inbox, strict age and reconcile replay evidence, including the same-fixture controls and the absence of an HTTP request for stored MCP handover intent.
- Report formatted product/test-support/total against the WP allocation of **137–223 / 245–411 / 382–634** and the cumulative allocation of **319–516 / 538–937 / 857–1,453**. Upper-estimate remaining headroom is **184 / 363 / 547**. Confirm the plain-alert cut against the manager allocation and pass the fixture contracts to WP04.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md), [data-model.md](../data-model.md), [quickstart.md](../quickstart.md) and [contracts/README.md](../contracts/README.md). Use the post-plan epoch and MCP folds and the manager cut. The delivery lease is the authority for H3; the stored reconcile decision supplies the historic disputed epoch for replay.

## Branch strategy

The planning base and merge target are `feat/4f1-handover`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start with WP01 and WP02 merged. Keep the red fixtures before H3–H5 and CLI changes. Pass the verifier, attempt and sweep fixture contracts to WP04 on the verified revision.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise a needed edit before touching a path outside this list or using a handoff.

Use the WP01 handoff for `internal/messaging/reconcile.go` and any verifier port in `internal/messaging/api.go`. Keep H3 in owned `stall.go` and H4/H5 and their verifier logic in the owned reconcile files. Use WP02's `internal/api/observe.go` handoff for the one rule entry. WP04 consumes the settled CLI transport and journal interfaces. If its private receiver operations need command metadata, the `internal/cli/commands.go` handoff is scoped to those operations and keeps the reconcile grammar here.

## Definition of Done

- Commit the failing tests as `test(WP03): ...` before implementation. Record the red commit SHA, intended assertion failures and each green control. Use the same fixture for success and refusal, preservation or zero-effect checks. If an earlier assertion masks an independent failure, disable the independent change in a test build and capture its assertion separately.
- Use Go 1.27.4 at module root. Require `gofmt -l .` to report no files. Run `go build ./...` and `go vet ./...` for Linux, macOS (`darwin`) and Windows with the quickstart's target matrix. For touched tagged paths run the build and vet matrix with `-tags contractclock` as well, plus native `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` and any touched tagged packages.
- Run `go test -count=1 ./internal/core ./internal/messaging ./internal/manager ./internal/api ./internal/cli ./cmd/agent-bus ./internal/contracttest/gates ./internal/buildgate` on the configured native runners. Use the orchestrator for native or loopback checks unavailable locally. Record exact tested SHAs and outcomes.
- Run the affected vectorgates on their configured OS legs per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate slices 1, 4, 4a and 5, require zero harness gaps, and retain existing selections and allowances. Run candidate Slice 4 at 67 passes with zero exclusions. Keep the pinned Slice 4 baseline at 60 on Linux and macOS.
- Run `go test -count=1 ./internal/buildgate -run '^TestSizeGate$' -v` and record each component's measured product count and cap. Compare WP and cumulative formatted growth with the plan's allocation using `927d0916`. Use net growth in formatted physical Go lines for the 700 product, 1,300 test/support and 2,000 total limits. Apply the `TestSizeGate` line count to all three, including ungated fixture code, and record gross added, gross deleted and net lines. Exclude JSON, goldens and Markdown. Check the approved component caps separately.
- If trending over after the approved manager dedup cut, reuse fixture setup and move assertions to the leanest existing test layer that proves the behavior. Preserve required vector slots, production receiver trace and production log checks. Tell the lead the projection and cuts before passing any mission or component cap. Obtain a lead ruling if the projection still exceeds a cap.
- Satisfy NFR-004 through terminal fixtures, loopback and provider doubles. Record zero hosted launches and zero live provider calls.
- Provide the production equality sweep, tied order, current-lead inbox and FR-010 log/status evidence. Provide both authorized reconcile outcomes, strict proof, nonparty redaction, newer-lease preservation on old replay, and CLI and MCP attempt controls.

## Risks

A stale sampled deadline can expire a replacement lease unless the sampled epoch is checked. Resolving the lead at the deadline can route to a former lead. Testing proof by key alone permits reuse of stale rejection. Verifying replay against the live epoch loses the original decision after H1. A stored MCP attempt bypasses input facet checks unless recovery checks its body.

## Reviewer guidance

For the Codex implementation path, Sonnet independently reviews this WP. Cap implementation and review at two rounds. Apply C-001's materiality rule and bring unresolved blockers to the lead. Review the red and green evidence, the tested revisions, the budget and the authorized scope of any shared-path edit.

Trace D42 authority, party-only evidence and nonparty redaction at execution, readback and replay. Check trusted evidence bound to the effect key and disputed epoch, and the MCP facet guard before HTTP. Check the H3 epoch fence and strict deadline alongside WP02's recipient-only claim and hold in the write transaction. Verify H5 leaves the next dispatch subject to a new claim and preserves no dispatch without a claim and no confirm without acceptance. Review current-lead alert routing and absence of deferred dedup logic.
