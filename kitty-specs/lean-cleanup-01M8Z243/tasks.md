# Work Packages: lean-cleanup-01M8Z243

**Inputs** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [quickstart.md](quickstart.md)

## Work Package WP01: Dead and test-only code

**Prompt**: [tasks/WP01-dead-and-test-only-code.md](tasks/WP01-dead-and-test-only-code.md) · **Depends on**: —

Remove unused production declarations, move three test conveniences out of production and measure receiving-component headroom.

**Subtasks**:

T001 Pin snapshot writer failure and aborted bearer mutation (WP01)
T002 Remove unused configure types, client recovery and index records (WP01)
T003 Move snapshot, restart and bearer conveniences into tests (WP01)
T004 Verify the removals and record contract and platform headroom (WP01)

## Work Package WP02: Contract shape constructors and wake schemas

**Prompt**: [tasks/WP02-contract-constructors-and-wake-schemas.md](tasks/WP02-contract-constructors-and-wake-schemas.md) · **Depends on**: WP01

Share shape construction and source wake's common definitions from the existing embedded contract.

**Subtasks**:

T005 Pin constructor semantics and every advertised schema bundle (WP02)
T006 Add the contract constructors and migrate their owned consumers (WP02)
T007 Read common definitions from the existing embed and preserve wake reachability (WP02)
T008 Verify contract and wake and hand off the remaining constructor sites (WP02)

## Work Package WP03: Membership renewal and record reads

**Prompt**: [tasks/WP03-membership.md](tasks/WP03-membership.md) · **Depends on**: WP01

Share membership renewal and typed point reads while preserving writer and caller policy.

**Subtasks**:

T009 Pin the malformed session tuple on the existing reader (WP03)
T010 Share renewal with explicit read and activity modes (WP03)
T011 Reuse typed point reads and preserve caller-specific results (WP03)
T012 Verify membership and report component sizes (WP03)

## Work Package WP04: Install and platform duplication and final size limits

**Prompt**: [tasks/WP04-install-platform-and-size-limits.md](tasks/WP04-install-platform-and-size-limits.md) · **Depends on**: WP01, WP02, WP03

Reuse the install and platform primitives, measure the integrated cleanup and apply each component's final cap.

**Subtasks**:

T013 Pin verification precedence, physical repair evidence and public lock behavior (WP04)
T014 Pin dispatch, digest, refusal and recovery behavior before refactoring (WP04)
T015 Share initial release verification and bounded manifest stages (WP04)
T016 Consolidate lock entry points before sharing the owner-only reader and store probe (WP04)
T017 Reuse handler bindings, generation comparison, approval digests and live status (WP04)
T018 Reuse migration refusal, restore hashing, rollback reads and journal validation (WP04)
T019 Measure the fully integrated result and apply the final cap formula (WP04)
T020 Verify the production changes and the final integrated matrix (WP04)

Integrate WP01 → WP02 → WP03 → WP04. WP02 and WP03 depend on WP01 and can be developed independently. WP04 starts with all three integrated. It owns the overlapping install and CLI source edits and the only cap changes. Each WP commits its legacy characterization tests green before its refactor, then reports signed per-component line savings.

The amendment supplies the final cap formula and the baseline characterization cases. Apply the [plan's round-2 folds](plan.md#post-plan-round-2-folds-codex-gpt-62-astra-medium-round-2-of-2-2026-12-03-folded-without-a-further-round-per-the-2-round-cap) to snapshot errors, removal replay, restore fallback and probe release errors. Follow [quickstart.md](quickstart.md) for the native matrix, vector commands and measurement checkpoints.

## Subtask index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Pin snapshot writer failure and aborted bearer mutation | WP01 | |
| T002 | Remove unused configure types, client recovery and index records | WP01 | |
| T003 | Move snapshot, restart and bearer conveniences into tests | WP01 | |
| T004 | Verify the removals and record contract and platform headroom | WP01 | |
| T005 | Pin constructor semantics and every advertised schema bundle | WP02 | |
| T006 | Add the contract constructors and migrate their owned consumers | WP02 | |
| T007 | Read common definitions from the existing embed and preserve wake reachability | WP02 | |
| T008 | Verify contract and wake and hand off the remaining constructor sites | WP02 | |
| T009 | Pin the malformed session tuple on the existing reader | WP03 | |
| T010 | Share renewal with explicit read and activity modes | WP03 | |
| T011 | Reuse typed point reads and preserve caller-specific results | WP03 | |
| T012 | Verify membership and report component sizes | WP03 | |
| T013 | Pin verification precedence, physical repair evidence and public lock behavior | WP04 | |
| T014 | Pin dispatch, digest, refusal and recovery behavior before refactoring | WP04 | |
| T015 | Share initial release verification and bounded manifest stages | WP04 | |
| T016 | Consolidate lock entry points before sharing the owner-only reader and store probe | WP04 | |
| T017 | Reuse handler bindings, generation comparison, approval digests and live status | WP04 | |
| T018 | Reuse migration refusal, restore hashing, rollback reads and journal validation | WP04 | |
| T019 | Measure the fully integrated result and apply the final cap formula | WP04 | |
| T020 | Verify the production changes and the final integrated matrix | WP04 | |

## Requirement coverage

| Requirement | Code or local checks | Mission evidence |
|---|---|---|
| FR-001 / FR-002 / FR-005 | WP01 · T001–T002, T004 | Separate absence probes and live configure, recovery and index paths. |
| FR-003 / FR-004 / FR-006 | WP01 · T001, T003–T004 | Snapshot metadata, sequence and writer error, retained restart command, and aborted bearer publication. |
| FR-007 | WP02 · T005–T006, T008 and WP04 · T016, T020 | Shared constructors and shape pins. WP04 closes the install/controller.go and cli/config.go handoff. |
| FR-008 | WP02 · T005, T007–T008 | Raw embedded definitions and equivalent bundled input and output for every advertised descriptor. |
| FR-009 / FR-010 | WP03 · T009–T012 | Both renewal writer modes, commit-only idle tracking, and all typed read outcomes. |
| FR-011 / FR-012 | WP04 · T013, T015, T020 | Post-probe precedence and manifest trust-check order under source and repair. |
| FR-013 / FR-014 / FR-015 | WP04 · T013, T016, T020 | Native shared locking, owner-only reads, probe release errors and platform headroom. |
| FR-016 / FR-017 / FR-018 / FR-019 | WP04 · T014, T017, T020 | Production dispatch, generation order, digest compatibility and live planning. |
| FR-020 / FR-021 / FR-022 / FR-023 | WP04 · T014, T018, T020 | Original refusal digest, restore cleanup and error, rollback short-circuit, and history versus repair behavior. |
| NFR-001 / NFR-002 / SC-003 | All WPs · final integrated head | Unchanged vectorgates and the full existing native CI matrix on the delivered revision. |
| NFR-003 / NFR-004 / SC-001 / SC-004 | All WPs · size checkpoints; WP04 · T019–T020 | Measured component counts, net savings, cap calculation and final passing size gate. |
| C-001 / C-002 / C-003 / SC-002 | All WPs · implementation and review | Prescribed integration order, behavior preservation, independent Sonnet reviews and separate baseline/delivered production probes. |
