---
work_package_id: WP01
title: Contract and storage foundations
dependencies: []
requirement_refs:
- FR-007
- FR-009
- FR-010
- FR-012
- SC-005
planning_base_branch: feat/4f1-handover
merge_target_branch: feat/4f1-handover
branch_strategy: Planning artifacts for this mission were generated on feat/4f1-handover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/4f1-handover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-handover-01M8ZN3Y
base_commit: f4ae87195629496297289a7cfb64874f2b90eb2d
created_at: '2026-12-04T05:22:14.764837+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/deliveries.go
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/schemas/cli/message.reconcile.response.schema.json
- docs/design/slice-1-contracts/schemas/http/message.reconcile.request.schema.json
- docs/design/slice-1-contracts/schemas/http/message.reconcile.response.schema.json
- docs/design/slice-1-contracts/schemas/store/messaging-deliveries.schema.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-4-contracts/schemas/http/wake.handover_claim.request.schema.json
- docs/design/slice-4-contracts/schemas/http/wake.handover_claim.response.schema.json
- docs/design/slice-4-contracts/schemas/http/wake.handover_confirm.request.schema.json
- docs/design/slice-4-contracts/schemas/http/wake.handover_confirm.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- internal/buildgate/gates_test.go
- internal/contracttest/gates/freeze_rows_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/messaging/api.go
- internal/messaging/deliveries.go
- internal/messaging/pending.go
- internal/messaging/pending_test.go
- internal/messaging/reconcile.go
- internal/storage/migrate/frozen.go
- internal/storage/migrate/frozen_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Contract and storage foundations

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

Establish the wire contracts, D75 and format-3 pending age before H1–H5 land. Own FR-007 foundations, FR-009 preparation, FR-010 schemas, FR-011 schema preparation and FR-012 authoring. Lay the groundwork for SC-005 and SC-006.

### T001: Pin pending-age compatibility and the contract changes

- Measure the baseline at `927d0916` and record this WP's starting SHA. Start `TestPendingSinceHandoverReopen` in the existing messaging fixture. Demonstrate the old age using legacy `updated_at`, then exercise the pending-age write primitive and strict reopen. Extend `TestPendingBeforeAgesFromDefer` and cover real stalled-to-pending consumption reconciliation using the same fixture setup.
- Pin the populated format-3 row against live and frozen validators and check the format-4 refusal. In the existing frozen-validator table, require the pre-change frozen format-3 delivery shape from `927d0916` to reject the same record with populated `pending_since`, then validate the copy of that record taken in the pre-write snapshot. Share the existing fixture and allow 8 net test lines within the storage allocation. Require D75 and the new contract properties in the affected schema/freeze checks. Capture the individual expected failures and working legacy controls. Commit as **test(WP01): pin pending age and handover contract foundations** before editing implementation or raising caps.

### T002: Raise the four approved build ceilings

- In `internal/buildgate/gates_test.go`, raise messaging to 2,450, wake to 2,310, manager to 550 and contract/core to 1,320. Apply all four after the red commit and before any dependent implementation. Keep every other build cap at its existing value. Record the raised-cap SHA for WP02–WP04.

### T003: Preserve pending age with the existing delivery writer

- Add optional millisecond UTC `pending_since` to the delivery record, store schema and live and frozen format-3 validators. Leave the earlier frozen format validators and the storage version strict. Read absent age through `updated_at`; avoid writing on read. Initialize age on creation and reset on actual entry to pending using the shared helper, including live consumption reconciliation and the fixture-only D5 defer.
- Provide the shared age materialization used before H1–H5 update record metadata. Pin the primitive and the real consumption reset here. Pass WP02/WP03 the legacy-row fixture and helper so their live H1–H5 paths supply the remaining readback. Confirm strict candidate reopen, and record the pre-write snapshot restore policy for pre-change readers. Cite `rs-operator-after-restore` and `rs-open-work-stalled` as existing restore proof. [Slice 5 restore vectors](../../../docs/design/slice-5-contracts/vectors/restore.json)

### T004: Stage D75 and widen the wire shapes

- Use the [contract index](../contracts/README.md) for the Slice 1 reconcile HTTP request/response, CLI response and grammar, format-3 delivery, Slice 4 claim/confirm schema pairs and Slice 5 log/status enums. Document D42 and R-36 authority and redaction, D44 delegation, D52 names and counters, D63/D64 keyed HTTP and lockout, and OI-36 order. Preserve R-31, D51, D66 and the `st-newer-format-3` refusal. Keep D69 slice-local. Reserve D74 for 4d. Confirm merge order with the orchestrator and follow the spec's second-merger rule if needed.
- Prepare the catalogue/envelope changes for WP02's red checks and land the code, live envelope, literal owner vector and counter registration together in WP02. Stage the confirm response contract while leaving the parked envelope reference swap to that same activation. Update the freeze-row and contract pins for the bytes actually landed. Make the staged implementation/activation milestones explicit in D75.

### T005: Verify the foundations and report the running budget

- Prove legacy age, timestamp materialization and re-entry age reset against the committed source. Report D75, the staged pin changes and the interfaces and fixtures used by the dependent packages.
- Record formatted WP and cumulative growth against **24–46 / 63–113 / 87–159** (product/test-support/total). Check component counts against the build caps. Upper-estimate remaining headroom is **654 / 1,187 / 1,841**.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md), [data-model.md](../data-model.md), [quickstart.md](../quickstart.md) and [contracts/README.md](../contracts/README.md). The spec controls the D75 allocation and snapshot compatibility. The plan's staged activation is required by the literal-code coverage gate.

## Branch strategy

The planning base and merge target are `feat/4f1-handover`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start from the orchestrator-assigned base. Record the red, raised-cap and verified foundation revisions. WP02 starts after this WP merges.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise a needed edit before touching a path outside this list or using a handoff.

This WP owns the sole manifest entries for the build gate, shared pin ledger, messaging API and consumption reconciliation files. WP02 adds its hold and operation registration to `internal/messaging/api.go`, switches the confirm response reference and refreshes impacted pin rows after WP01 merges. WP03 adds its scoped handover branch to `internal/messaging/reconcile.go` after WP02 merges; any verifier port addition to `internal/messaging/api.go` uses the same handoff. WP04 refreshes the final pin rows and lowers the build caps after the earlier WPs merge. These are serialized edits governed by the owner handoff in [tasks.md](../tasks.md). WP02 owns runtime counter registration.

## Definition of Done

- Commit the failing tests as `test(WP01): ...` before implementation. Record the red commit SHA, intended assertion failures and each green control. Use the same fixture for success and refusal, preservation or zero-effect checks. If an earlier assertion masks an independent failure, disable the independent change in a test build and capture its assertion separately.
- Use Go 1.27.4 at module root. Require `gofmt -l .` to report no files. Run `go build ./...` and `go vet ./...` for Linux, macOS (`darwin`) and Windows with the quickstart's target matrix. For touched tagged paths run the build and vet matrix with `-tags contractclock` as well, plus native `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` and any touched tagged packages.
- Run `go test -count=1 ./internal/messaging ./internal/storage/migrate ./internal/contract ./internal/status ./internal/wake ./internal/schemacheck ./internal/contracttest/gates ./internal/buildgate` on the configured native runners. Use the orchestrator for native or loopback checks unavailable locally. Record exact tested SHAs and outcomes.
- Run the affected vectorgates on their configured OS legs per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate slices 1, 4, 4a and 5, require zero harness gaps, and retain existing selections and allowances. Run candidate Slice 4 at 66 passes with zero exclusions. Keep the pinned Slice 4 baseline at 60 on Linux and macOS.
- Run `go test -count=1 ./internal/buildgate -run '^TestSizeGate$' -v` and record each component's measured product count and cap. Compare WP and cumulative formatted growth with the plan's allocation using `927d0916`. Use net growth in formatted physical Go lines for the 700 product, 1,300 test/support and 2,000 total limits. Apply the `TestSizeGate` line count to all three, including ungated fixture code, and record gross added, gross deleted and net lines. Exclude JSON, goldens and Markdown. Check the approved component caps separately.
- If trending over after the approved manager dedup cut, reuse fixture setup and move assertions to the leanest existing test layer that proves the behavior. Preserve required vector slots, production receiver trace and production log checks. Tell the lead the projection and cuts before passing any mission or component cap. Obtain a lead ruling if the projection still exceeds a cap.
- Satisfy NFR-004 through terminal fixtures, loopback and provider doubles. Record zero hosted launches and zero live provider calls.
- The two format-3 validators accept a populated row, the older validators stay strict and reset age survives strict reopen. D75 and the staged checked-in pins pass the freeze checks. Record FR-007, FR-009–012 foundation evidence and the SC-005/006 handoff.

## Risks

Stamping `updated_at` before materialization loses legacy age. A catalogue promotion without an active D44 owner breaks the freeze gate. A populated record needs a pre-write snapshot for restore to the older strict reader.

## Reviewer guidance

For the Codex implementation path, Sonnet independently reviews this WP. Cap implementation and review at two rounds. Apply C-001's materiality rule and bring unresolved blockers to the lead. Review the red and green evidence, the tested revisions, the budget and the authorized scope of any shared-path edit.

Review pending-age ordering at the shared writer, strict format compatibility and the D75 and pin staging. Trace the contract for recipient-only claim, the hold in the write transaction, the epoch fence and strict deadline, D42 authority and nonparty redaction, evidence bound to effect key and disputed epoch, the MCP facet guard, no dispatch without a claim and no confirm without acceptance. Verify these are preserved as constraints for the dependent code and tests.
