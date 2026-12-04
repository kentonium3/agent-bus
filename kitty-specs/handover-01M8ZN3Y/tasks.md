# Work Packages: handover-01M8ZN3Y

**Inputs** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md), [contracts/README.md](contracts/README.md)

## Work Package WP01: Contract and storage foundations

**Prompt**: [tasks/WP01-contract-and-storage-foundations.md](tasks/WP01-contract-and-storage-foundations.md) · **Depends on**: —

Define the handover wire contracts and D75, preserve pending age in format 3 and raise the four approved build caps.

**Subtasks**:

T001 Pin pending-age compatibility and the contract changes (WP01)
T002 Raise the four approved build ceilings (WP01)
T003 Preserve pending age with the existing delivery writer (WP01)
T004 Stage D75 and widen the wire shapes (WP01)
T005 Verify the foundations and report the running budget (WP01)

## Work Package WP02: Claim, confirm and session receipt replay

**Prompt**: [tasks/WP02-claim-confirm-and-replay.md](tasks/WP02-claim-confirm-and-replay.md) · **Depends on**: WP01

Commit recipient-only H1 and H2 with transactional holds and receipt replay, then promote the refusal and activate ho-guards.

**Subtasks**:

T006 Pin claim and confirm through the routed controller (WP02)
T007 Pin keyed reopen, old age and live refusal observations (WP02)
T008 Register the keyed routes and commit H1 atomically (WP02)
T009 Fence H2 and recover historical route replies (WP02)
T010 Promote the literal refusal and activate ho-guards together (WP02)
T011 Verify claim and confirm and hand off expiry (WP02)

## Work Package WP03: Expiry, current-lead alert and scoped reconciliation

**Prompt**: [tasks/WP03-expiry-alert-and-scoped-reconciliation.md](tasks/WP03-expiry-alert-and-scoped-reconciliation.md) · **Depends on**: WP01, WP02

Expire the current lease, alert the live project lead and reconcile through HTTP and CLI with verified proof and scoped recovery.

**Subtasks**:

T012 Pin exact-deadline expiry, tied mutations and current-lead alert routing (WP03)
T013 Pin HTTP and CLI evidence, authority and MCP attempt boundaries (WP03)
T014 Apply H3 through the current deadline sweep and publish a plain alert (WP03)
T015 Implement H4/H5 and facet-scoped receipt replay (WP03)
T016 Widen CLI reconcile and guard the stored facet for MCP (WP03)
T017 Verify expiry and scoped recovery and report the running budget (WP03)

## Work Package WP04: Measured receiver trace, vector activation and final caps

**Prompt**: [tasks/WP04-receiver-vectors-and-final-caps.md](tasks/WP04-receiver-vectors-and-final-caps.md) · **Depends on**: WP01, WP02, WP03

Measure the receiver restart trace first, complete provider-double wiring, activate the remaining vectors and ratchet the final caps.

**Subtasks**:

T018 Run and measure the end-to-end receiver restart trace first (WP04)
T019 Complete receiver claim and explicit acceptance wiring (WP04)
T020 Complete scoped journal recovery and exercise the fixture bridge (WP04)
T021 Activate the remaining six IDs and place the three extra checks (WP04)
T022 Extend the shared pipeline checks and refresh CI and contract pins (WP04)
T023 Measure the formatted integrated candidate and lower the caps (WP04)
T024 Verify the complete integrated matrix and acceptance evidence (WP04)

Integrate WP01 → WP02 → WP03 → WP04. WP03 consumes WP01 and WP02. WP04 starts after all three merge. Commit the focused failures in each WP before implementation. Measure WP04’s production receiver restart trace before allocating the rest of WP04.

Follow [plan.md](plan.md), including its post-plan folds and manager dedup cut, and use [quickstart.md](quickstart.md) for the native matrix, vector commands and measurement checkpoints. Require 66 candidate passes after WP01, 67 after WP02 and WP03, and 73 after WP04. The literal refusal and `ho-guards` land together in WP02. Verify the pinned historical baseline at 60.

Each path is declared under a single `owned_files` owner. For an inseparable staged change, the dependent WP gives the orchestrator the exact patch and obtains the workflow-supported shared-path handoff before editing that path. Apply the dependent patch only after the owner merges, with the dependent WP's checks on the delivered revision. The handoffs in the prompts keep the staged schema reference, pin hashes, production checks and vector activation synchronized. If the ownership checker rejects a handoff, stop and report the exact rejected path, owner, dependent WP and workflow output so the orchestrator can resolve it through the workflow.

WP01 owns `internal/buildgate/gates_test.go` and applies all four build-cap raises before the dependent work. WP04 applies the final lowering to the same file after WP01 merges and the formatted integrated candidate is measured. This file has one manifest owner, with a serialized closeout edit requested by WP04.

## Subtask index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Pin pending-age compatibility and the contract changes | WP01 | |
| T002 | Raise the four approved build ceilings | WP01 | |
| T003 | Preserve pending age with the existing delivery writer | WP01 | |
| T004 | Stage D75 and widen the wire shapes | WP01 | |
| T005 | Verify the foundations and report the running budget | WP01 | |
| T006 | Pin claim and confirm through the routed controller | WP02 | |
| T007 | Pin keyed reopen, old age and live refusal observations | WP02 | |
| T008 | Register the keyed routes and commit H1 atomically | WP02 | |
| T009 | Fence H2 and recover historical route replies | WP02 | |
| T010 | Promote the literal refusal and activate ho-guards together | WP02 | |
| T011 | Verify claim and confirm and hand off expiry | WP02 | |
| T012 | Pin exact-deadline expiry, tied mutations and current-lead alert routing | WP03 | |
| T013 | Pin HTTP and CLI evidence, authority and MCP attempt boundaries | WP03 | |
| T014 | Apply H3 through the current deadline sweep and publish a plain alert | WP03 | |
| T015 | Implement H4/H5 and facet-scoped receipt replay | WP03 | |
| T016 | Widen CLI reconcile and guard the stored facet for MCP | WP03 | |
| T017 | Verify expiry and scoped recovery and report the running budget | WP03 | |
| T018 | Run and measure the end-to-end receiver restart trace first | WP04 | |
| T019 | Complete receiver claim and explicit acceptance wiring | WP04 | |
| T020 | Complete scoped journal recovery and exercise the fixture bridge | WP04 | |
| T021 | Activate the remaining six IDs and place the three extra checks | WP04 | |
| T022 | Extend the shared pipeline checks and refresh CI and contract pins | WP04 | |
| T023 | Measure the formatted integrated candidate and lower the caps | WP04 | |
| T024 | Verify the complete integrated matrix and acceptance evidence | WP04 | |

## Requirement coverage

| Requirement | Code or local checks | Mission evidence |
|---|---|---|
| FR-001 / FR-002 / FR-003 | WP02 · T006–T009; WP04 · T018–T021 | Recipient, transactional hold, exact deadline, work continuity and historical keyed receipts. |
| FR-004 / FR-005 | WP03 · T012, T014, T017; WP04 · T021 | Ordered production expiry and plain alert to the current lead. The approved dedup cut defers the per-epoch manager path to #138. |
| FR-006 | WP03 · T013, T015–T017; WP04 · T021 | HTTP/CLI authority, proof bound to key and disputed epoch, redacted replay and local MCP stored-facet refusal. |
| FR-007 | WP01 · T001, T003–T005; WP02 · T007–T009; WP03 · T014–T015; WP04 · T021, T024 | Live and frozen shapes, legacy age through H1–H5, reset on re-entry and strict reopen. |
| FR-008 | WP04 · T018–T020 | Measured production receiver restart trace and independent dispatch and acceptance gate checks. |
| FR-009 / FR-010 | WP01 · T004; WP02 · T007, T010; WP03 · T014, T017; WP04 · T024 | Shared lease refusal, live log/rule/last-change and status counter evidence. |
| FR-011 / FR-012 | WP01 · T001, T004; WP02 · T010; WP03 · T014–T017; WP04 · T021–T022, T024 | D75, freeze pins, seven active IDs, two route expansions and three existing step slots. |
| NFR-001 | All WPs · size checks; WP01 · T002; WP04 · T018, T023 | Raised ceilings per component, running growth, measured spike and final formula. |
| NFR-002 / NFR-003 | All WPs · verification; WP04 · T022, T024 | Candidate vectors, configured native CI, native tmux and zero candidate Slice 4 gaps or exclusions. |
| NFR-004 / NFR-005 | All WPs · fixtures and verification; WP04 · T018–T022, T024 | No live provider calls or hosted launches, shared table-driven fixtures and existing vector files. |
| SC-001 / SC-003 | WP02 · T006–T011; WP04 · T018–T021, T024 | Case F, hold/release, receiver restart, controller reopen and one applied provider effect. |
| SC-002 / SC-004 | WP02 · T006, T009–T010; WP03 · T012–T017; WP04 · T021, T024 | Fresh equality refusal then expiry and current-lead alert, scoped reconcile and attempt-only replay. |
| SC-005 / SC-006 | WP01 · T001, T003–T005; WP02 · T007, T010; WP03 · T014–T017; WP04 · T021–T022, T024 | Pending age and strict reopen, routed observation evidence, vectors and D75. |
| SC-007 / C-001–004 | All WPs · implementation and reviews; WP04 · T023–T024 | Integrated acceptance, verification, budgets, closed launch seam, independent review, D51 and format-3 compatibility. |
