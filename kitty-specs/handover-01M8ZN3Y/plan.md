# Implementation Plan: 4f.1 wake handover claim, confirm and reconcile

**Branch**: `kitty/mission-handover-01M8ZN3Y` | **Date**: 2026-12-04 (mission UTC date) | **Spec**: [Handover specification](spec.md)  
**Input**: The spec, project charter, approved cut estimate at `927d0916`, frozen contracts, and current source at `57c9ae8`. The spec assigns D75 and controls where the estimate or parked text differs.

Post-plan review folded 2026-12-04 (Codex gpt-6.2-astra round 1)

Manager dedup cut 2026-12-04 under the lead's cap rule

## Summary

Give the wake receiver a committed handover lease before an external send and record confirmation after explicit provider acceptance. Messaging owns H1–H5 and shares the existing API transaction and receipt pipeline. Expiry leaves consumption alone and asks manager to alert the current project lead. HTTP and CLI reconciliation require current standing and verified provider evidence bound to the original effect key, with rejection proof also bound to the disputed handover epoch. Exercise the receiver with terminal fixtures and a provider double while hosted launch stays closed. The [research](research.md) records the design choices and the [data model](data-model.md) defines the state and persistence rules.

## Technical Context

**Language/Version**: Go 1.27.4.  
**Primary Dependencies**: Go standard library, bbolt v1.4.3 for persistence, jsonschema/v6 v6.0.3 for contract validation and x/sys v0.29.0 for platform support.  
**Storage**: Local bbolt format 3. Strict live and frozen shapes gain optional `pending_since`; keyed receipts and the existing messaging deadline index serve the lifecycle.  
**Testing**: Table-driven Go regressions, strict reopen, tagged logical-clock tests, black-box contract vectors, and native tmux checks in CI.  
**Target Platform**: Linux, macOS and Windows, with the configured Slice 4 and native terminal gates on Linux and macOS.  
**Project Type**: One Go module and `agent-bus` binary with controller HTTP, CLI and attach receiver entry points.  
**Performance Goals**: One keyed write transaction per claim, confirm or reconcile; bounded indexed expiry via the existing sweep; one provider effect under enforced deduplication. No numerical latency target is specified.  
**Constraints**: Apply NFR-001's three line limits and four approved ceilings. Keep D51 MCP behavior and format 3. Use fixture-only provider acceptance with hosted launch closed.  
**Scale/Scope**: Five transitions, two HTTP routes, one HTTP/CLI facet, one additive store member, seven vector activations and one extended pipeline vector.

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Before research and after design |
|---|---|
| P1 | Pipeline, sweep, scope checks and measurements are deterministic. Authority, evidence semantics and review remain judgment work. Token estimates follow below. |
| P2, P6, P9 | Define live and frozen shapes and red black-box checks before handlers. HTTP and CLI share the envelope and keyed pipeline. `lease_not_held` has one live definition, an actionable next step and null data. |
| P3, P4, P8 | Messaging is the sole delivery writer. Membership answers seat and lead questions, manager owns alert records and wake consumes the HTTP contract. The design retains one service and one transition model. |
| P5 | Session receipts fence changed intent and recover committed results. Epoch, deadline and stable effect key fence external work. |
| P7, P14 | The production sweep expires active leases. Delivery readback, current-lead inbox, logs, last-change names and refusal counters verify the outcome. |
| P10, P11 | Use a receiver-local provider result seam with explicit acceptance and a double. Bound-session authority, transactional hold, current grants and lead standing protect writes and replay. Redact nonparty evidence and use private fixture endpoints. |
| P12, P13 | Use existing modules and the existing binary on all configured OS legs. |
| P15 | Additive format-3 handling follows D51 and D66. Legacy rows read through the fallback and materialize age in the relevant write. Verify strict candidate reopen and format-4 refusal. Recovery after a populated write is fix-forward or restore from a pre-write snapshot. Existing snapshot-restore proof is `rs-operator-after-restore` (confirmed publication and backup) and `rs-open-work-stalled` (readback of the restored delivery, effect key and obligation). WP01 separately checks that the pre-change frozen format-3 validator rejects the populated record and accepts the pre-write snapshot copy. [Slice 5 restore vectors](../../docs/design/slice-5-contracts/vectors/restore.json) |
| P16 | Record expected production growth and existing code reused below. |
| Review and lean rules | Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the Claude fallback for implementing a WP (Claude Opus implements), Codex reviews that WP (the most capable Codex model, read-only). If no qualifying reviewer (a different model at the implementer's tier or higher) can complete the review, the WP parks until one is available; there is no degraded-review branch. Each review record names the models actually used (Kent ruling 2026-12-04; lead ruling 2026-12-04 06:42Z). Apply C-001 and C-002. The orchestrator owns the independent post-plan review before tasks and the independent complete-diff review after mission merge. Cap each checkpoint at two rounds and escalate remaining blockers to the lead. |

Rechecked against the [data model](data-model.md) and [contract index](contracts/README.md). The format-3 read fallback and snapshot restore are the explicit data-change and recovery path. The source gaps and adopted post-plan decisions below are inputs to task decomposition.

### P1 token estimates

| Agent-facing step | Classification | Estimated tokens |
|---|---|---:|
| Source inspection, contracts, plan and task decomposition | Judgment | 9,000 |
| Implement IC-01 / IC-02 / IC-03 / IC-04 | Judgment | 5,000 / 8,000 / 10,000 / 12,000 |
| First independent WP review, IC-01 / IC-02 / IC-03 / IC-04 | Judgment | 3,000 / 5,000 / 6,000 / 7,000 |
| Independent post-plan Codex review, per round | Judgment | 6,000 |
| Independent complete-diff review and acceptance evidence, per round | Judgment | 7,000 |
| Additional WP review where warranted | Judgment | Same per-round estimate, two rounds maximum at each checkpoint |
| Builds, formatting, vet, tests, vectors, pin and line counts, workflow transitions | Mechanical | 0 for command execution |

### P16 deletion budget

Predecessor Python baseline is 61,572 production lines. This mission touches zero and claims zero predecessor deletions. Expect 411–689 product Go lines and 741–1,300 test/support Go lines of growth (1,152–1,989 overall), after the manager dedup cut. Reusing the session receipt pipeline, deadline family, alert queue, attempt journal, provider double and table-driven fixtures offsets parallel mechanisms and duplicate fixtures. IC-04 records actual growth and any incidental deletions. Transitional production code is outside the design. [Predecessor inventory](../slice-4b-seats-01M8TFHR/research.md#predecessor-deletion-inventory-p16)

## Project Structure

### Documentation (this mission)

```text
kitty-specs/handover-01M8ZN3Y/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/
    └── README.md
```

### Source Code (repository root)

```text
cmd/agent-bus/                   command entry
internal/
├── api/                         shared HTTP pipeline and integration tests
├── cli/                         HTTP client and durable command attempts
├── contract/ and core/           envelope, rule names and owner-facing types
├── manager/                     timed sweep and lead alert publication
├── membership/                  transaction-scoped seat and lead lookups
├── messaging/                   delivery ownership, transitions and deadlines
├── status/                      refusal counters and status projection
├── storage/migrate/             frozen format validation
├── wake/                        terminal attach receiver and provider boundary
├── schemacheck/                 schema checks
├── contracttest/                vector runner, doubles and freeze gates
└── buildgate/                   line caps and vectorgate
docs/design/slice-{1,4,4a,5}-contracts/
.github/workflows/ci.yml
```

**Structure Decision**: Register the new commands through messaging's existing operation set. Preserve the current controller, CLI, receiver and storage package boundaries. Use Slice 4 for handover vectors and the inherited contracts for shared shapes.

## Complexity Tracking

No charter departures identified. Use the existing format-3 precedent and snapshot policy and record the amendment under D75.

## Implementation Concern Map

These four concerns are the proposed WP boundaries for task decomposition. Write or run focused red checks before implementation. Activate `ho-guards` in IC-02 with the live catalogue and delegation because the freeze gate requires a literal CI-active owner vector. IC-04 activates the remaining six and verifies all seven together. The last concern owns receiver transport because the current attach client dispatches through CLI metadata and response validation, and it owns the harness because explicit provider acceptance must be observable there. IC-03 owns the reconcile CLI grammar and the shared tool recovery guard. Sequence edits to shared files through the dependencies below.

### IC-01 — Contract and storage foundations

- **Purpose**: Establish the validated wire, format and pending-age rules before new writes.
- **Relevant requirements**: FR-007, FR-009, FR-010, FR-012 and the schema portion of FR-011.
- **Affected surfaces**: Own Slice 1 reconcile, delivery store and D75 authoring, Slice 4 handover schema preparation, Slice 5 log and status schemas; `internal/messaging/{api,deliveries,pending,reconcile}.go` for the pending-age foundation and the existing consumption return to pending; `internal/storage/migrate/frozen.go`, schema/freeze checks and the four approved build ceilings in `internal/buildgate/gates_test.go`.
- **Sequencing/depends-on**: None. Publish shapes before implementations, then synchronize affected pins with each owning change. Prepare the catalogue/envelope patch with the schemas for red checks. Land the live catalogue and envelope, the counter registration that refers to its code constant, D44 delegation and the `ho-guards` activation together in IC-02 so both the base catalogue coverage and the repo-wide delegation gates pass. Record the staged amendments in D75 and advance its pins as they land.
- **Risks and verification**: Keep older frozen shapes strict and validate populated format 3 in the live and frozen tables. Run messaging, migrate, contract, status, wake, schemacheck and contract gate tests. Run Slice 1, 4, 4a and 5 vectors. IC-02 supplies the delegated literal refusal and live claim/confirm log checks. IC-03 adds the live rule registration and observation. IC-04 verifies the integrated coverage.

### IC-02 — Claim, confirm and session receipt replay

- **Purpose**: Commit H1/H2 with same-transaction visibility, grant, seat and lease checks and recover historical replies.
- **Relevant requirements**: FR-001–003, FR-009, the first FR-011 activation and production support for FR-007/010.
- **Affected surfaces**: Own new `internal/messaging/handover.go`, including deadline insertion/removal through the current messaging index. Use WP01’s `internal/messaging/api.go` handoff for operation registration and the member hold port. Own `internal/membership/seat_evidence.go` if seat data needs a narrow owner projection, and API route, pipeline, replay and tagged clock regressions. Own live `lease_not_held` promotion in Slice 1 catalogue/envelope/delegation and `internal/contract/{codes,catalogue}.go`, the wake mirror and golden, the refusal counter registration in `internal/status/counters.go`, the server log code allowlist in `internal/api/observe.go`, and removal of Slice 4's duplicate catalogue entry and parked confirm envelope reference. Activate `ho-guards` and update its pins and interim CI count (67) in the same package. `api.wire` already includes `messageService.Ops()`; only adapt wiring where necessary.
- **Sequencing/depends-on**: IC-01. Define the deadline entry contract for IC-03.
- **Risks and verification**: A fresh claim must establish visibility before the wake grant refusal and hold before mutation. Shared route lockout precedes these domain checks. Confirm must use transactional server time and the exact epoch. Check HTTP errors, no-write refusals, work continuity and controller reopen after reply loss. Cover receiver-only restart in IC-04. Run messaging, API, membership and tagged API/clockwire tests, and Slice 1, 4, 4a and 5 vectors.

### IC-03 — Expiry, alert and scoped recovery

- **Purpose**: Apply H3–H5 and expose actionable, evidence-bound recovery and current-lead alerts.
- **Relevant requirements**: FR-004–007, FR-010 and production support for FR-011.
- **Affected surfaces**: Own `internal/messaging/{stall,handover_reconcile,messages}.go`, including the H3 helper in `stall.go`, `internal/core/{due,types}.go`, `internal/manager/{alerts,sweeper}.go` and catch-up coverage, the controller-side proof verifier and API integration, and `internal/cli/{commands,grammar,attempts,recovery,help}.go` for facet and attempt behavior. Use WP01’s `internal/messaging/reconcile.go` handoff for the keyed reconcile hook. Use WP02’s `internal/api/observe.go` handoff for the sweep rule in the server log allowlist. Reuse membership D42 and the shared pending-entry helper.
- **Sequencing/depends-on**: IC-01 and IC-02.
- **Risks and verification**: Re-read the lease in the write transaction, observe rule ordering at the mutation boundary, keep claim and handover epochs independent, and recheck current authority, provider proof and redaction on receipt replay. Resolve the existing evidence reference against a trusted provider record. Fresh H5 rejection proof must match the current disputed epoch. Cover the verifier in IC-03’s reconcile fixture and wire the shared tagged ledger for cross-process vectors in IC-04. Keyed H5 replay checks the saved decision’s epoch and returns that decision with no delivery write. In shared CLI recovery, check the stored reconcile facet for MCP before tool replay can make an HTTP request. D51 and deferred #138 retain their scope. Verify that the delivery project's current lead reads the expiry alert and that a pre-deadline sweep produces no matching alert. Run core, messaging, manager, API, CLI and cmd tests plus tagged API/clockwire. Run Slice 1, 4, 4a and 5 vectors.

### IC-04 — Wake receiver, contract activation and closeout

- **Purpose**: Connect the lease to real receiver execution against the provider double, activate the remaining six parked IDs, verify the complete seven-ID set and measure the candidate.
- **Relevant requirements**: FR-008, FR-011, integrated FR-009/010/012 and NFR-001–005.
- **Affected surfaces**: Own `internal/wake/{attach,supervisor,poller,notify}.go` and receiver-local handover dispatch seam, receiver tests and private CLI transport/response handling in `internal/cli/{client,shapes}.go`. Use WP03’s `internal/cli/commands.go` handoff if private receiver metadata requires it. Own the Slice 4 seat-pipeline, seat-ready and store vectors and surfaces, plus `internal/contracttest/run` fixture/relay support. Use WP02’s handoff for `handover.json`, `contract-tests.md`, `move_test.go` and CI count and trace assertions. Use WP01’s handoff for the pin ledger and final build caps. Run the existing `internal/contracttest/gates/slice4b_pins_test.go` and freeze-row checks against the refreshed pins.
- **Sequencing/depends-on**: IC-01, IC-02 and IC-03. First spike one end-to-end production receiver trace from tagged attach through a fresh H1, provider acceptance, persisted H2, dropped reply and receiver-only restart with confirm replay. Measure its formatted product and test/support lines, including the child-process ledger bridge, and project the remaining work against mission and component caps before allocating it. Run the full matrix against the integrated candidate.
- **Risks and verification**: `mcpPeer.notify` only reports a channel write. Inject the provider double at supervisor construction from the tagged attach fixture. Invoke it after a fresh validated H1 and return explicit acceptance, rejection or ambiguity. Keep the double’s existing `failed` result unchanged (a job the provider accepted and later recorded as failed, with its accepted effect and failure receipt); add separate dispatch outcomes for conclusive rejection and ambiguity, and count dispatch calls separately from applied effects. Evaluate handover eligibility independently of the hint cache. Persist H2 under a separate key before sending. After session binding and before poll dispatch on receiver startup, recover scoped unsettled confirm intents from the local attempt journal using their original keys and bodies. Test receiver-only restart against the same controller separately from controller reopen. Keep ordinary idempotent hints and the closed hosted seam exercised. Run wake, CLI, cmd, contract runner, schema and gate suites, tagged API/clockwire and all configured vector jobs including Slice 6 at closeout.

### Functional requirements and first failing checks

New test names below are planning names. Run the named check red against its current behavior or disable each independent change in a test build when a combined pre-implementation run stops earlier. Every refusal, preservation or zero-effect assertion has a success control on the same fixture.

| FR | Current anchor and planned landing | First failing check and control |
|---|---|---|
| FR-001 | `messaging/messages.go: messageOps, writePolicy` and new `handoverClaim`; `membership/seat_evidence.go: SeatHold`; `api/routes.go: routes` automatically maps the descriptor. Policy through `governance/policies.go: Expiry`. | `TestHandoverClaimHTTP`: the valid POST currently has no handler. Then read durable epoch, deadline and key. Vary visibility, wake grant, hold, same-seat release, terminal consumption, active busy with remaining seconds and ineligible handover. Race a committed hold against H1 and assert transaction ordering. |
| FR-002 | New `messaging/handover.go: handoverConfirm`; `deliveries.go: loadDelivery, saveDelivery, deliveryDetail`; `api/pipeline.go: snapshot` provides transaction time. | `TestHandoverConfirmFence` with contract clock: before-deadline success persists. Advance to equality with sweep held, read back the still-present lease, issue a fresh confirm and assert 409/`lease_not_held` with null data, then sweep and read back `handover_uncertain`. Check post-deadline, stale-epoch and wrong-holder refusals and missing/nonrecipient `not_found`. Confirm the same case F work begin and finish. |
| FR-003 | `api/pipeline.go: invoke`; `api/retry.go: findRetry, retryScope, replay, reserve`; shared receipts in `storage/receipts.go`. | `TestHandoverKeyedHTTPReopen`: original claim epoch/deadline replay, then commit confirm and discard its response, reopen and replay past expiry. Changed operation and body yield `retry_key_reused`; compare revision, epoch and lease to the initial writes. |
| FR-004 | `messaging/stall.go: Due, Apply`; `core/due.go: CompareDue, ruleOrder`; `manager/sweeper.go: applyInstant` and `catchup.go: CatchUp`. | `TestSweepHandoverAtDeadline`: drive production sweep with a live session and active work claim, inspect durable H3 and ordered mutations on tied subjects. Current `Due` enumerates only `not_begun`. Assert the comparator sequence using synthetic `delivery_stalled` entries and inspect inline consumption changes separately in a real tied batch. Test confirmed, unexpired and stale/newer epoch controls; a tied session-expiry fixture explains independent work/session changes. |
| FR-005 | On H3, send a plain `handover_uncertain` alert through the existing `messaging/messages.go: PublishAlert` path. Route it to the delivery project's current live lead through membership's existing D42 lead lookup. | `TestHandoverExpiryAlertsCurrentLead`: expire the lease and read the matching alert in the current lead's inbox. On the same fixture, sweep before the deadline and require no matching alert. |
| FR-006 | `messaging/reconcile.go: reconcile, retryEvidence.supportsRetry, reconcileShape`; add facet-scoped replay through `messages.go: messageOps` and `api/retry.go: replay`; `membership/lead.go: CurrentLead`; `deliveries.go: deliveryDetail`; `cli/commands.go: define` and `attempts.go: executeWriteMode, recordIntent, finish`. | `TestHandoverReconcileHTTPAndReplay` and `TestHandoverReconcileAttempt`: current shape rejects the facet. Prove valid receipt, rejection and enforced dedup proof, scope and grant failures including lost standing before replay, wrong key/kind and missing proof, party evidence and nonparty redaction, and one committed evidence entry after CLI recovery. After H5 and a new H1, replay the original H5 and read back the newer lease, work claim and evidence count. Then expire the newer epoch and submit the old rejection under a fresh request key. Require `state_conflict` and unchanged state. Test absent required `/evidence` as HTTP `request_invalid` and CLI `usage_invalid`, and a well-formed object lacking a matching key or sufficient proof as `state_conflict`. In the existing tool recovery fixture require local refusal of a stored handover attempt with zero HTTP calls and successful replay of a consumption attempt. |
| FR-007 | `messaging/api.go: deliveryRecord`; `deliveries.go: deliveryStoreShape, createDelivery, saveDelivery`; `pending.go: PendingBefore`; `reconcile.go: reconcile`; `storage/migrate/frozen.go: format1Families, format3Changes, widen`. | Extend `TestPendingBeforeAgesFromDefer` coverage with `TestPendingSinceHandoverReopen`: old row ages by `updated_at`, H1/H2/H3/H4/H5 materialize and preserve age, live consumption reconciliation resets it through shared pending-entry logic and strict reopen retains the reset. The D5 `work.defer` fixture exercises that same logic. Both shapes accept populated rows and the existing format-4 refusal passes. |
| FR-008 | `wake/supervisor.go: live, replayable`; `wake/poller.go: poll, readInbox`; `wake/mcp.go: mcpPeer.notify` remains the hint path; private transport through `cli/client.go: Client.Call` and keyed attempts or equivalent existing client plumbing. | `TestReceiverHandoverTrace`: current receiver only emits hints. Verify durable claim → provider call with original key → accepted → confirm. Refused, replayed/unverified or elapsed claim gives zero dispatch. Rejection, ambiguity and channel write without acceptance give zero confirm. Remove each gate independently. Restart the receiver alone after the controller commits H2 and drops the reply. Require journal lookup and replay of the original attempt, key and epoch, with an unchanged dispatch count. Keep controller reopen and committed-confirm replay as a separate check. |
| FR-009 | `contract/codes.go`, `catalogue.go: loadCatalogue`, `envelope.go: RefusalEnvelope, HTTPStatus`; Slice 1 catalogue/envelope/D44 and Wake schema mirror plus golden. | Invert the obsolete absence assertion in `schemacheck.TestCatalogueEnvelope`; require runtime mapping and real bad confirm with `data: null`. `TestCoverageDelegation`, `ho-guards` and wake `TestToolSchemaBundles` / `TestToolSchemaDefinitionsMatchContracts` guard ownership and synchronization. |
| FR-010 | `api/pipeline.go: commandChange`, request logging, `internal/api/observe.go: serverLogger`, `internal/platform/log.go: logValue`, and `status/counters.go: registeredCounter`, `controller.go: statusAccounting`. Add `lease_not_held` to the server code registry and `handover_uncertain` to its rule registry, and amend both Slice 5 log/status enums. | Extend `api.TestRoutedOperationLogSchema` and add live status readback after the real sweep and invalid confirm. The new names and code are currently absent from validation and the counter registry. Assert literal `"code":"lease_not_held"` and `"rule":"handover_uncertain"` in production server log output. Require operation and last-change stamps and a refusal count increment. |
| FR-011 | Four named Slice 4 vectors, runner `double.go: doubleActions.handover, doubleActions.assert`, `relay.go`, clock `timing.go`, `gates/move_test.go: TestMoves` and CI trace checks. | Unpark and trace all seven IDs and both route expansions in a red gate run. Require the split advance/confirm/sweep equality trace, commit/drop/restart, attempt-only recovery, active pins, correct approval/provider proof, R-31 effects and exactly one applied provider effect. Require pinned baseline 60 and candidate counts of 66 after WP01, 67 after WP02 and WP03, and 73 after WP04. |
| FR-012 | Slice 1 `freeze.md`; `gates/freeze_rows_test.go: TestFreezeRows`, `slice4b_pins_test.go: TestSlice4bContractPins`, `freeze_test.go: TestFreeze`. | Require D75 plus all affected references and schemas in the amendment and freeze gates; D75 is absent today. Preserve R-31 effects, D51 MCP, D66 precedent and the `st-newer-format-3` refusal. Amend D42, R-36, D44, D52, D63, D64 and OI-36, with D69 scoped to its slice. |

### Size and running budget

The baseline `TestSizeGate` passed at the current checkout and matched the approved `927d0916` cut. Current numbers are measured product lines. The ranges estimate net growth from `927d0916` in formatted physical Go lines. Apply the `TestSizeGate` line-counting method to product, tests and support, including ungated fixture-only Go files. Use net growth for all three NFR-001 limits and record gross additions, gross deletions and net growth in the ledger. For each touched component compute **F = min(build cap, floor(final measured product lines × 1.03 + 0.5))** and require exact equality with the configured cap.

| Component | Current / old cap | Net product growth | Net test/support growth | Cap during build | Final cap rule |
|---|---:|---:|---:|---:|---|
| Contract/core | 1,298 / 1,300 | 8–18 | 10–25 | 1,320 | F |
| Platform | 1,901 / 1,910 | 0–2 | 0 | 1,910 | F if touched |
| Storage | 3,330 / 3,350 | 4–12 | 23–43 | 3,350 | F |
| Identity | 950 / 979 | 0 | 0 | 979 | 979 |
| Governance | 1,264 / 1,302 | 0 | 0 | 1,302 | 1,302 |
| Membership | 4,776 / 4,925 | 0–12 | 0–20 | 4,925 | F if touched |
| Messaging | 2,030 / 2,091 | 290–419 | 360–560 | 2,450 | F |
| Roster | 347 / 357 | 0 | 0 | 357 | 357 |
| Manager | 523 / 539 | 4–8 | 10–30 | 550 | F |
| Status | 1,678 / 1,700 | 0–3 | 0–10 | 1,700 | F |
| API | 2,071 / 2,125 | 5–20 | 95–165 | 2,125 | F |
| CLI including cmd | 5,710 / 5,889 | 18–48 | 45–101 | 5,889 | F |
| Install | 8,029 / 8,240 | 0 | 0 | 8,240 | 8,240 |
| Service | 2,104 / 2,140 | 0 | 0 | 2,140 | 2,140 |
| Launcher | 785 / 809 | 0 | 0 | 809 | 809 |
| Wake | 2,157 / 2,200 | 82–147 | 135–215 | 2,310 | F |
| Ungated test/support | — | 0 | 63–131 | — | Included in NFR-001 |

| WP concern | Component allocation, product / test | WP product / test / total | Running product / 700 | Running test / 1,300 | Running total / 2,000 |
|---|---|---|---|---|---|
| IC-01 | Messaging 20–34 / 30–50; storage 4–12 / 23–43; ungated 0 / 10–20 | 24–46 / 63–113 / 87–159 | 24–46 | 63–113 | 87–159 |
| IC-02 | Messaging 150–208 / 170–265; contract/core 5–10 / 5–15; status 0–3 / 0–10; API 3–12 / 55–103; platform 0–2 / 0; membership 0–12 / 0–20 | 158–247 / 230–413 / 388–660 | 182–293 | 293–526 | 475–819 |
| IC-03 | Messaging 120–177 / 160–245; manager 4–8 / 10–30; core 3–8 / 5–10; API 2–8 / 40–62; CLI 8–22 / 30–64 | 137–223 / 245–411 / 382–634 | 319–516 | 538–937 | 857–1,453 |
| IC-04 | Wake 82–147 / 135–215; CLI 10–26 / 15–37; ungated 0 / 53–111 | 92–173 / 203–363 / 295–536 | 411–689 | 741–1,300 | 1,152–1,989 |

At the upper estimate the cumulative remaining product/test/total headroom after each WP is **654/1,187/1,841**, **407/774/1,181**, **184/363/547** and **11/0/11**. Tight component projections are messaging 2,449/2,450, wake 2,304/2,310, platform 1,903/1,910, storage 3,342/3,350 and contract/core 1,316/1,320. Gated tests total 678–1,169, plus 63–131 ungated. The analysis folds budget 8 additional net test lines for the WP01 frozen validator control, 15 for the WP03 replay check in the existing HTTP table, and 8 ungated support lines for the WP04 cap comparison. Reuse the existing replay setup and readbacks to absorb 4 lines from the roughly 35-line estimate.

Relative to the approved baseline, the post-plan review added 3 product and 3 test lines in IC-02, 9 product and 6 test lines in IC-03, and 4 product and 5 test lines in IC-04 at the upper estimates. The manager cut removes 4–10 product and 15–30 test lines from IC-03. IC-02/03 put both log entries in the server allowlists and share existing API log tests. IC-02 carries a 2-line platform contingency within the existing 1,901/1,910 baseline and cap. IC-03 fits the verifier and historical epoch into the planned messaging branch and reconcile fixture, and adds facet coverage to the existing shared CLI recovery test. IC-04 uses its existing wake/CLI allocation for journal lookup and replay and its existing ungated support allocation for the attach-to-ledger bridge. The estimates depend on sharing setup, reusing the provider double and extending existing test tables and vector slots.

If the IC-04 spike or any earlier measurement trends over, share test setup and put each assertion at the lowest existing layer that observes the required behavior. Retain the required vector slots, production receiver trace and production log assertions. Tell the lead about the projection and cuts before passing any mission or component cap. Seek a lead ruling if the measured projection still exceeds a cap.

### Verification cadence

For **each WP**, save the focused failure and success results, run `gofmt -l .` and require empty output, and run `go build ./...` and `go vet ./...` for Linux, macOS (darwin) and Windows. Use native test runners or the configured CI legs for `go test` on the packages named in the concern. Run `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire` for changes to those packages or their affected clock paths. Run the concern's CI-style vectorgates with zero harness gaps, plus zero exclusions on Slice 4, and record cumulative Go counts and component cap headroom. Use the stage-specific Slice 4 counts in the quickstart. [Commands and matrix](quickstart.md)

At closeout run the full configured CI matrix, including all vector gates, native tmux, `TestSizeGate`, import and linked module gates. Verify candidate Slice 4 on Linux and macOS with 73 passed vectors, zero gaps and zero exclusions while retaining the separately pinned baseline's 60. Retain the existing pipeline traces and capture the new route coverage. For Slice 4a retain its configured Windows exclusions. Record zero live hosted provider calls and zero hosted launches. Re-run size checks after applying F to every touched cap; treat JSON, goldens and Markdown separately from Go growth.

### Current-code findings for the orchestrator

- **FR-004** names `delivery_stalled` in the due-order contract. Today it has a comparator slot, while session expiry calls `StallHeldBy` inline and messaging enumerates only `not_begun`. Prove comparator order including `delivery_stalled` with synthetic due entries and use the real tied sweep to prove the existing inline stall and H3 effects. A new scheduled stall rule requires a separate scope decision.
- **FR-007**. D5 remains fixture-only. Exercise shared pending-entry logic through the defer fixture and live consumption reconciliation. Verify legacy age survives a handover write and reset age survives reopen.
- **FR-008**. The tagged attach fixture supplies the optional provider dispatcher at supervisor construction. The dispatcher runs only after a fresh validated H1. The existing provider action and receiver fixture share the corrected double and dispatch/effect accounting.
- **FR-011** uses one-based steps and CI logs zero-based JSON pointers. In `ho-uncertain`, step 3 advances to equality with sweep held, reads back the lease and issues the fresh confirm. Step 4 explicitly sweeps and reads back uncertainty. In the existing inbox read, assert that the current lead sees an alert matching the rule and delivery. Keep CLI reconcile and attempt recovery at step 9. Keep controller reopen and confirm replay at `ho-retry-same-key` step 11, exactly one applied provider effect at step 12 and own-project HTTP success at `ho-reconcile-scope` step 17.
- **FR-012** follows the assigned D75. The cut estimate says D74, and the current checked-in freeze ends at D73. The spec reserves D74 for 4d. Check the merge order/pins with the orchestrator while retaining D75 in this design.
- **FR-006**. Use shared validation for an absent required `/evidence` member (HTTP `request_invalid`, CLI `usage_invalid`). A well-formed object missing the matching key or sufficient proof yields `state_conflict`.

### Review notes

Post-plan review round 2 folded 2026-12-04 (Codex gpt-6.2-astra round 2, the last): finding 1 (keep the provider double's accepted-then-failed `failed` result) and finding 3 (P16 totals) folded; finding 2 is the note below.


- **Finding 4.** A delayed sweep can outlast the standing of the lead who held the role at the lease deadline. Route the plain alert using the delivery project's current D42 lead standing at publication.
- **Deferred** — manager per-episode alert dedup; follow-up row on #138. This defers the per-epoch key, delayed-publication epoch check and dedup tests.
- **Round 2, finding 2 (note).** A transient first-send failure after provider acceptance (an H2 dial failure writing zero bytes, `sent=false`) can settle the receiver's attempt and drop its confirm intent (internal/cli/attempts.go:484, 509). The handover then expires to `handover_uncertain` and is recovered by reconcile with the provider receipt, so no effect is lost or duplicated. Retaining the intent on that branch is a follow-up candidate.
- **Finding 5, poller eligibility.** The poller currently drops leased and stalled deliveries, both eligible for H1. Follow up on eligibility and a poller-driven H5 retry after `work.begin` with the work claim intact.
