# Work Packages: lean-sweep-2-01M90QTQ

**Inputs** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [quickstart.md](quickstart.md)

## Work Package WP01: Dead code, CLI, install and contract consolidation

**Prompt**: [tasks/WP01-dead-code-cli-install-contract.md](tasks/WP01-dead-code-cli-install-contract.md) · **Depends on**: —

Remove unused declarations and consolidate rotation, configuration, hosted launch and catalogue paths before adding shared rules.

**Subtasks**:

T001 Pin rotation, configuration, refusal and hosted behaviour (WP01)
T002 Pin hosted-seat wire compatibility and adapter results (WP01)
T003 Move rotation retry and share the configuration decoder (WP01)
T004 Remove dead helpers and narrow the hosted and wake calls (WP01)
T005 Consolidate the catalogue and record the saved headroom (WP01)
T006 Share the hosted-seat snapshot only with measured savings (WP01)
T007 Verify the cuts and hand off measured headroom (WP01)

## Work Package WP02: Messaging persistence and deadline consolidation

**Prompt**: [tasks/WP02-messaging-persistence-and-deadlines.md](tasks/WP02-messaging-persistence-and-deadlines.md) · **Depends on**: WP01

Share messaging writes, stored deadline keys and qualifying lookups while preserving redaction and failure order.

**Subtasks**:

T008 Pin save order, returned timestamps and evidence visibility (WP02)
T009 Pin exact deadline bytes and lookup precedence (WP02)
T010 Share save then stamp and matching response tails (WP02)
T011 Unify writers, sweepers and cleanup on one deadline key (WP02)
T012 Share the three qualifying lookup families (WP02)
T013 Record FR-008 disposition and verify messaging before handoff (WP02)

## Work Package WP03: Cross-slice rules and measured receiver caps

**Prompt**: [tasks/WP03-cross-slice-rules-and-receiver-caps.md](tasks/WP03-cross-slice-rules-and-receiver-caps.md) · **Depends on**: WP01, WP02

Share launch-account selection, handover effect keys, wake recovery and expiry rules, and handle actual receiver-cap crossings.

**Subtasks**:

T014 Pin account selection and authenticated revalidation (WP03)
T015 Pin handover effect-key bytes and suppressed effects (WP03)
T016 Pin startup recovery and expiry eligibility before refactoring (WP03)
T017 Share launch-account selection beside the launcher check (WP03)
T018 Share the effect key and policy expiry selectors (WP03)
T019 Make wake recovery an explicit dependency and verify it (WP03)
T020 Measure receiver crossings and hand the cap evidence to WP04 (WP03)

## Work Package WP04: Test support consolidation and final caps

**Prompt**: [tasks/WP04-test-support-and-final-caps.md](tasks/WP04-test-support-and-final-caps.md) · **Depends on**: WP01, WP02, WP03

Share store, certificate and managed hosted test setup, then measure and reconcile the integrated production caps.

**Subtasks**:

T021 Pin store metadata, callbacks and cleanup (WP04)
T022 Pin TLS trust shapes and managed hosted setup (WP04)
T023 Replace twelve local tempStore declarations with one fixture (WP04)
T024 Share certificate issuance and keep fixture-specific trust (WP04)
T025 Share managed 4d fixture setup and prove each case ran (WP04)
T026 Record the Windows swap disposition and ratchet final caps (WP04)
T027 Verify the integrated revision and report acceptance (WP04)

Integrate WP01 → WP02 → WP03 → WP04. Commit each WP's characterization green as `test(WPnn): pin ...`, then land the cleanup as `refactor(WPnn): ...`. Keep the conditional measurement boundaries in WP01 and WP02 reproducible. Keep baseline-positive source probes, final checks that reject a no-op, same-fixture success/refusal controls and isolated evidence for independently revertible changes. Record formatted net line change per component and in total, with production and test support separate at every checkpoint.

Follow [plan.md](plan.md), including the 14:52Z size ruling, round-1 pin folds, round-2 cap clarification and FR-019 seam accounting, and use [quickstart.md](quickstart.md) for the native matrix and vectorgates. Slice 4 retains 60 baseline and 78 candidate passes on Linux/macOS, with the 4d helpers for the candidate and zero gaps and exclusions. WP04 records the provisioned tagged fence, ownership and create evidence and the full matrix on the same final revision.

Each exact path has one manifest owner. For a staged shared-path change, supply the orchestrator with the exact patch and obtain the workflow-supported handoff before editing. Apply dependent patches after the owner merges. For the compile-critical WP04-owned companion paths in WP01, obtain an early serialized handoff before applying the pin additions or the matching production and caller refactor. WP04 retains manifest ownership and begins its own fixture refactor after its dependencies merge. Keep one active writer and verify the dependent checks on the delivered SHA. If the ownership checker rejects a handoff, stop and report the path, owner, dependent WP and workflow output to the orchestrator.

WP03 owns `internal/buildgate/gates_test.go`. Compare each formatted checkpoint with the then-current contract/core cap. Each actual crossing within 1,327 gets the pre-edit diagnostic, exact measured cap and green rerun in the crossing WP. If the count fits, record the passing result with the cap unchanged. If an earlier WP crosses, use an explicit serialized patch through WP03’s ownership before that WP integrates. Handle any authorized early launcher raise in the same manifest owner. WP04 edits the file via a documented post-merge handoff after measuring the fully formatted candidate with the caps actually received, sets the exact measured receiver caps and applies the formula to other touched production components. It records unchanged caps where the formula yields equality.

## Subtask index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Pin rotation, configuration, refusal and hosted behaviour | WP01 | |
| T002 | Pin hosted-seat wire compatibility and adapter results | WP01 | |
| T003 | Move rotation retry and share the configuration decoder | WP01 | |
| T004 | Remove dead helpers and narrow the hosted and wake calls | WP01 | |
| T005 | Consolidate the catalogue and record the saved headroom | WP01 | |
| T006 | Share the hosted-seat snapshot only with measured savings | WP01 | |
| T007 | Verify the cuts and hand off measured headroom | WP01 | |
| T008 | Pin save order, returned timestamps and evidence visibility | WP02 | |
| T009 | Pin exact deadline bytes and lookup precedence | WP02 | |
| T010 | Share save then stamp and matching response tails | WP02 | |
| T011 | Unify writers, sweepers and cleanup on one deadline key | WP02 | |
| T012 | Share the three qualifying lookup families | WP02 | |
| T013 | Record FR-008 disposition and verify messaging before handoff | WP02 | |
| T014 | Pin account selection and authenticated revalidation | WP03 | |
| T015 | Pin handover effect-key bytes and suppressed effects | WP03 | |
| T016 | Pin startup recovery and expiry eligibility before refactoring | WP03 | |
| T017 | Share launch-account selection beside the launcher check | WP03 | |
| T018 | Share the effect key and policy expiry selectors | WP03 | |
| T019 | Make wake recovery an explicit dependency and verify it | WP03 | |
| T020 | Measure receiver crossings and hand the cap evidence to WP04 | WP03 | |
| T021 | Pin store metadata, callbacks and cleanup | WP04 | |
| T022 | Pin TLS trust shapes and managed hosted setup | WP04 | |
| T023 | Replace twelve local tempStore declarations with one fixture | WP04 | |
| T024 | Share certificate issuance and keep fixture-specific trust | WP04 | |
| T025 | Share managed 4d fixture setup and prove each case ran | WP04 | |
| T026 | Record the Windows swap disposition and ratchet final caps | WP04 | |
| T027 | Verify the integrated revision and report acceptance | WP04 | |

## Requirement coverage

| Requirement | Code or local checks | Mission evidence |
|---|---|---|
| FR-001 | WP03 · T014, T017, T020 | Numeric and named account modes, independent journal fingerprint, trust and fresh resolution before authenticated writes. |
| FR-002 / SC-003 | WP03 · T015, T018 | Shared literal key at mint, readback, validation and dispatch, and independent wrong-key controls with zero dispatch and confirm. |
| FR-003 / FR-004 | WP03 · T016, T018–T019 | Bound startup recovery before polling, log-and-continue, and caller-specific expiry eligibility and errors. |
| FR-005 / FR-006 | WP02 · T008–T011 | Save/stamp and evidence order, T1/T2 response proof, redaction and independent index bytes. |
| FR-007 / FR-008 | WP02 · T009, T012–T013 | Independent FR-007 savings with refusal/replay controls, or scoped omission. FR-008 omitted with zero formatted saving and unchanged #142 precedence. |
| FR-009 / FR-017 | WP01 · T001, T003 | Bound rotation and retry, single shape-then-typed decoder, and unchanged state-conflict ordering. |
| FR-010–012 / FR-014–016 | WP01 · T001, T004, T007 | Removed declarations, error-only launch, unchanged hosted guards and one attach path. |
| FR-013 / FR-018 | WP01 · T001, T005, T007 | Test-only status export gone, single lookup, ordinary and tagged POSIX/Windows keysets. |
| FR-019 | WP01 · T002, T005–T007 | Measured standalone saving including the command seam, five wire keys, blocker compatibility and nil/error/empty paths, or scoped omission. |
| FR-020 / FR-021 | WP04 · T021–T024 | Twelve fixture declarations removed, eight suites and distinct trust fixtures using shared issuance. |
| FR-022 / FR-023 | WP04 · T022, T025–T026 | Managed tagged fence/ownership and create runs. Windows fixture merge omitted with #125 observations preserved. |
| NFR-001 / NFR-002 / SC-004 | All WPs · verification; WP04 · T025, T027 | Affected vectorgates and native selections at each checkpoint, full matrix and managed execution on the final SHA. |
| NFR-003 / NFR-004 / SC-001 | All WPs · measurement; WP01 · T005–T007; WP03 · T020; WP04 · T026–T027 | Exact intermediate receiver raises on actual crossings, separate product and support counts, strict reductions under the amended ruling. |
| NFR-005 / SC-002 | All WPs · characterization, refactor and verification; WP04 · T027 | Frozen compatibility, baseline-positive and final no-op checks, independent controls and tested entry-point wiring. |
| SC-005 | WP03 · T020; WP04 · T026–T027 | Final exact receiver caps, lesser-of cap formula for other touched components, gate and recorded equality. |
| SC-006 | WP01 · T006–T007; WP02 · T012–T013; WP04 · T026–T027 | Evidence-backed dispositions for FR-007, FR-008, FR-019 and FR-023. |
| C-001–004 | All WPs · execution, review and measurement | Lead-approved scope, green pins first, independent review pairing and materiality with two rounds, measured cap limits and escalation. |
