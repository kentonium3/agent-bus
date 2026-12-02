---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T11:46:39Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

## Blocking findings

1. **Likely — an old approval can stop a newly started controller.** `internal/install/remove.go:135` hashes only `plan.Remove`. If an operator previews an already-managed, stopped suite and that same unit starts before apply, its target paths stay identical. The old digest passes, and line 202 stops a controller the preview showed as stopped. Hash the complete canonical plan, including scope, registration, activity and sorted inventories. On replay, verify that digest against the saved plan. Add a regression that starts the same managed unit after preview and expects `approval_stale` with the controller still running.

2. **Likely — a local vector queries the host service manager outside CI opt-in.** `docs/design/slice-6-contracts/vectors/install-remove.json:1873` invokes `install register` in `in6c-remove-foreign`. Even when registration produces `manager: none`, `registerSuite` calls `CheckUnitSlot`, which queries the native manager. The catalogue explicitly selects this vector for local execution. Mark it `service:ci-only` and update `contract-tests.md:112`, or seed a manager-independent fixture. The added Go removal tests use synthetic records or an injected runner.

3. **Likely — every successful removal omits the required journal intent steps.** `internal/install/remove.go:202` stops the controller before recording a step, and line 215 begins deleting targets with only the original plan persisted. A routine completed journal therefore lacks `controller_stopping`, `unit_removing` and `registration_removing` for the effects it performed. Persist each applicable typed intent with `outcome: pending` before its effect, then record the observed completion. Assert the ordered steps in a successful scoped removal.

## Notes

- **Plausible — a changed unit file is detected after the controller has stopped.** `internal/install/remove.go:217` reaches `service.RemoveUnit`’s content verification after quiescence. An edited on-disk unit whose loaded command still matches can pass preview, stop the controller, then refuse deletion. Verify the unit file before retaining the installer or stopping the controller, and keep the immediate pre-unlink check.
- **Rare — the protected inventory omits endpoint-referenced paths outside bus roots.** `internal/install/remove.go:265` collects registration roots, pointer roots and CLI paths, but never reads the known endpoints’ credential references. Include those paths in overlap checks and test an external reference that resolves onto a selected target.
- **Plausible — the recorded ownership exception is narrower than the diff.** `surfaces.md`, `internal/cli/commands_test.go`, `internal/install/register_test.go` and `internal/schemacheck/check_test.go` are outside WP05’s owned list and the files explicitly named by lead cut 3. Their edits follow the scoped-only decision. Record them as sanctioned collateral.
- The supplied checks show zero validation errors for slices 1, 5 and 6. The size gate remains red for platform, CLI, install and service. The log contains no execution result for the scoped service vectors. I found no raw manager-output or environment dump in the changed Go paths, and no public-hygiene violation in the reviewed diff.

REJECT
