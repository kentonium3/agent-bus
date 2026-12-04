---
work_package_id: WP02
title: Claim, confirm and session receipt replay
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- SC-003
planning_base_branch: feat/4f1-handover
merge_target_branch: feat/4f1-handover
branch_strategy: Planning artifacts for this mission were generated on feat/4f1-handover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/4f1-handover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-handover-01M8ZN3Y
base_commit: f22e67a370191e04d4543ed0063fcb3a737dd916
created_at: '2026-12-04T06:44:32.014959+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/handover.go
create_intent:
- internal/api/handover_clock_test.go
- internal/api/handover_test.go
- internal/messaging/handover.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-4-contracts/catalogue.json
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-4-contracts/vectors/handover.json
- internal/api/handover_clock_test.go
- internal/api/handover_test.go
- internal/api/logops_test.go
- internal/api/observe.go
- internal/contract/catalogue.go
- internal/contract/codes.go
- internal/contracttest/gates/move_test.go
- internal/membership/seat_evidence.go
- internal/messaging/handover.go
- internal/schemacheck/check_test.go
- internal/status/counters.go
- internal/wake/testdata/tool-schema-bundles.json
- internal/wake/tools.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Claim, confirm and session receipt replay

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

Commit H1/H2 through the existing keyed HTTP pipeline with recipient visibility, a transactional seat hold and historical receipt replay. Deliver FR-001–003 and FR-009, exercise FR-007 and FR-010 in production, and activate the first FR-011 vector. Provide the server evidence for SC-001–003, SC-005 and SC-006.

### T006: Pin claim and confirm through the routed controller

- `TestHandoverClaimHTTP` first fails on the missing route. Exercise a durable claim and its epoch, deadline and effect key, alongside missing/nonrecipient visibility, no wake grant, held/released seat, active busy with remaining seconds, terminal consumption and other ineligible states. Verify shared lockout maps to `busy` with null data. Serialize a committed hold racing H1 and prove the claim outcome follows transaction order.
- `TestHandoverConfirmFence` uses the tagged clock and persisted milliseconds. Confirm before the deadline as a success control. Hold the sweep, advance to exact equality, read the unchanged lease and use a fresh key for the refused confirm. Assert HTTP 409, `lease_not_held` and null data. Cover wrong holder, stale epoch and after-deadline refusal, and absent/nonrecipient `not_found`. Pin case F work begin and finish. WP03 adds the explicit sweep/readback after the equality refusal.

### T007: Pin keyed reopen, old age and live refusal observations

- In `TestHandoverKeyedHTTPReopen`, recover the original claim epoch/deadline, suppress a committed H2 reply, reopen the controller and replay the identical key and epoch past expiry. On key reuse across changed body or operation require `retry_key_reused`. Compare durable lease, epoch and delivery revision to the original writes. Exercise a real H1/H2 on a legacy delivery to prove the pending age survives `updated_at` advancing.
- Pin the live literal envelope and counter, the routed operation schema and the wake mirror with the existing schema checks. Invert the obsolete absence assertion in `TestCatalogueEnvelope`. Capture focused failures and commit **test(WP02): pin handover routes, transactional hold and receipt replay** before production or active-vector edits.

### T008: Register the keyed routes and commit H1 atomically

- Register `wake.handover_claim` and `wake.handover_confirm` under messaging's existing Ops, shared `writePolicy` and session retry scope; existing API route generation supplies `POST /v1/wake/handover-claim` and `POST /v1/wake/handover-confirm`. Keep pipeline lockout before domain checks. Add the Ops and hold port through the WP01 handoff.
- Load the recipient-visible delivery before evaluating the wake grant. Check the bound seat's hold in the write transaction via membership’s `SeatHold` binding validation, exposing only the narrow seat summary needed for `operator_stopped`. An eligible unseated recipient can claim. Active lease gives `busy` and remaining seconds; expired `handing` awaits H3. Use project `Policy.Expiry` (default 300 seconds), advance the handover epoch, materialize pending age, save the holder and millisecond deadline, and index `(deadline_ms, handover_uncertain, delivery ID)` with the original effect key. Save the receipt in the same transaction. Hand the index contract to WP03.

### T009: Fence H2 and recover historical route replies

- Require `handing`, the recipient holder, delivery and lease epochs matching the request, and transaction time strictly before the deadline. Set `handed`, clear the lease and index, and preserve consumption, work claim and age. A visible invalid lease gives `lease_not_held`.
- Use shared `invoke`, `findRetry`, `retryScope`, `replay` and `reserve`. Recheck claim replay's wake grant after current visibility where needed. Keep claim replies historical. Return a committed confirm's original response on replay after session authorization, including after expiry or lease clearance. Preserve the operation/body mismatch rules.

### T010: Promote the literal refusal and activate ho-guards together

- Land live catalogue, envelope, D44 delegation, runtime code (refused, HTTP 409, exit 2, `data: null`), wake mirror and golden, status counter and server log allowlist in one integration change. Remove the Slice 4 duplicate and switch the confirm response off the parked envelope. Register both live operation names and validate last-change, literal log `"code":"lease_not_held"` and counted refusal; the sweep rule and its real log assertion land in WP03.
- Activate `ho-guards` as the literal CI owner. Update the parked-ID expectation, vector index, CI target to 67 and affected pins in the same change. Run `TestCoverageDelegation`, `TestCatalogueEnvelope`, `TestToolSchemaBundles` and `TestToolSchemaDefinitionsMatchContracts`.

### T011: Verify claim and confirm and hand off expiry

- Record the successful routed controls, post-reopen replay, legacy age and count/trace results. Give WP03 the deadline entry contract, the pre-sweep equality fixture and the shared log observation pattern.
- Report formatted product/test-support/total against the WP allocation of **158–247 / 230–413 / 388–660** and the cumulative allocation of **182–293 / 293–526 / 475–819**. Upper-estimate remaining headroom is **407 / 774 / 1,181**. Check messaging, contract/core, API and any platform contingency against their build caps.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md), [data-model.md](../data-model.md), [quickstart.md](../quickstart.md) and [contracts/README.md](../contracts/README.md). IC-02 consumes WP01's age helper and staged schemas. Controller reopen here proves durable receipts. WP04 separately proves receiver-only restart.

## Branch strategy

The planning base and merge target are `feat/4f1-handover`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start after WP01 merges. Keep the red commit separate from the implementation. Land literal refusal promotion, live contract changes and `ho-guards` activation together on the verified revision.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise a needed edit before touching a path outside this list or using a handoff.

Use WP01's handoffs for `internal/messaging/api.go`, the confirm response schema and affected pin rows. This WP owns `internal/api/observe.go`; WP03's dependent edit adds only the rule registration. WP04's dependent edits to `handover.json`, `contract-tests.md`, `move_test.go` and `.github/workflows/ci.yml` complete activation. Keep the handover implementation in its declared path and expose the deadline helpers to H3 in WP03's `stall.go`.

## Definition of Done

- Commit the failing tests as `test(WP02): ...` before implementation. Record the red commit SHA, intended assertion failures and each green control. Use the same fixture for success and refusal, preservation or zero-effect checks. If an earlier assertion masks an independent failure, disable the independent change in a test build and capture its assertion separately.
- Use Go 1.27.4 at module root. Require `gofmt -l .` to report no files. Run `go build ./...` and `go vet ./...` for Linux, macOS (`darwin`) and Windows with the quickstart's target matrix. For touched tagged paths run the build and vet matrix with `-tags contractclock` as well, plus native `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` and any touched tagged packages.
- Run `go test -count=1 ./internal/messaging ./internal/api ./internal/membership ./internal/contract ./internal/status ./internal/wake ./internal/schemacheck ./internal/contracttest/gates ./internal/buildgate` on the configured native runners. Use the orchestrator for native or loopback checks unavailable locally. Record exact tested SHAs and outcomes.
- Run the affected vectorgates on their configured OS legs per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate slices 1, 4, 4a and 5, require zero harness gaps, and retain existing selections and allowances. Run candidate Slice 4 at 67 passes with zero exclusions after `ho-guards` activation. Keep the pinned Slice 4 baseline at 60 on Linux and macOS.
- Run `go test -count=1 ./internal/buildgate -run '^TestSizeGate$' -v` and record each component's measured product count and cap. Compare WP and cumulative formatted growth with the plan's allocation using `927d0916`. Use net growth in formatted physical Go lines for the 700 product, 1,300 test/support and 2,000 total limits. Apply the `TestSizeGate` line count to all three, including ungated fixture code, and record gross added, gross deleted and net lines. Exclude JSON, goldens and Markdown. Check the approved component caps separately.
- If trending over after the approved manager dedup cut, reuse fixture setup and move assertions to the leanest existing test layer that proves the behavior. Preserve required vector slots, production receiver trace and production log checks. Tell the lead the projection and cuts before passing any mission or component cap. Obtain a lead ruling if the projection still exceeds a cap.
- Satisfy NFR-004 through terminal fixtures, loopback and provider doubles. Record zero hosted launches and zero live provider calls.
- Verify FR-001–003 and FR-009 through live HTTP, durable readback and the literal owner vector. Preserve case F work continuity and demonstrate the FR-007/010 and SC-001–003/005–006 evidence from this package.

## Risks

A descriptor grant ahead of visibility leaks the wrong refusal. A preflight hold races H1. A historical claim receipt cannot itself authorize a dispatch. A fresh H2 at equality races expiry unless the write uses the strict transactional deadline.

## Reviewer guidance

For the Codex implementation path, Sonnet independently reviews this WP. Cap implementation and review at two rounds. Apply C-001's materiality rule and bring unresolved blockers to the lead. Review the red and green evidence, the tested revisions, the budget and the authorized scope of any shared-path edit.

Trace recipient-only claim, hold in the write transaction, epoch fencing and the strict deadline through live entry points. Check that an old receipt grants no provider dispatch and that WP04 inherits no dispatch without a claim and no confirm without acceptance. Respect D42 authority and nonparty redaction, evidence bound to effect key and disputed epoch, and the MCP facet guard as WP03's boundary. Review the paired red/green controls, log and counter readback, D44 and the active-vector count.
