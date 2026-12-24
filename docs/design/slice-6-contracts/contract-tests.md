# Slice-6a contract tests

Each row names the vector's suite, response codes and implementation owner.
Commands run under temporary roots. The unsafe-root vector uses the supported reason
`os:windows` for its POSIX mode step. The HTTPS redirect refusal is a WP07 Go test.

| Vector | Suite | Codes asserted | Owner |
|---|---|---|---|
| `in-plan-ok` | [install-plan](vectors/install-plan.json) | `ok` | WP08 |
| `in-plan-no-pin` | [install-plan](vectors/install-plan.json) | `approval_required` | WP08 |
| `in-plan-pin-mismatch` | [install-plan](vectors/install-plan.json) | `release_untrusted` | WP08 |
| `in-plan-pin-malformed` | [install-plan](vectors/install-plan.json) | `usage_invalid` | WP08 |
| `in-plan-pin-uppercase` | [install-plan](vectors/install-plan.json) | `release_untrusted` | WP08 |
| `in-plan-manifest-invalid` | [install-plan](vectors/install-plan.json) | `release_invalid` | WP08 |
| `in-plan-unsupported-platform` | [install-plan](vectors/install-plan.json) | `unsupported` | WP08 |
| `in-plan-source-not-allowed` | [install-plan](vectors/install-plan.json) | `usage_invalid` | WP08 |
| `in-plan-source-unreachable` | [install-plan](vectors/install-plan.json) | `source_unreachable` | WP08 |
| `in-install-root-unsafe` | [install-plan](vectors/install-plan.json) | `unsafe_location` | WP08 |
| `in-apply-first` | [install-apply](vectors/install-apply.json) | `ok` | WP09 |
| `in-apply-no-yes` | [install-apply](vectors/install-apply.json) | `ok`, `approval_required` | WP09 |
| `in-apply-stale` | [install-apply](vectors/install-apply.json) | `ok`, `approval_stale` | WP09 |
| `in-apply-stale-store` | [install-apply](vectors/install-apply.json) | `ok`, `approval_stale` | WP09 |
| `in-apply-stale-root` | [install-apply](vectors/install-apply.json) | `ok`, `approval_stale` | WP09 |
| `in-apply-unchanged` | [install-apply](vectors/install-apply.json) | `ok`, `unchanged` | WP09 |
| `in-apply-downgrade` | [install-apply](vectors/install-apply.json) | `ok`, `downgrade_refused` | WP09 |
| `in-apply-migrate` | [install-apply](vectors/install-apply.json) | `ok`, `restart_required` | WP09 |
| `in-apply-store-busy` | [install-apply](vectors/install-apply.json) | `ok`, `busy` | WP09 |
| `in-stage-artefact-mismatch` | [install-failures](vectors/install-failures.json) | `ok`, `staging_failed` | WP09 |
| `in-stage-io` | [install-failures](vectors/install-failures.json) | `ok`, `staging_io_failed`, `internal_error` | WP09 |
| `in-check-failed-flip` | [install-failures](vectors/install-failures.json) | `ok`, `restart_required`, `post_switch_check_failed` | WP10 |
| `in-check-failed-restore` | [install-failures](vectors/install-failures.json) | `ok`, `restart_required`, `post_switch_check_failed` | WP10 |
| `in-first-install-compensated` | [install-failures](vectors/install-failures.json) | `ok`, `post_switch_check_failed` | WP10 |
| `in-apply-interrupted` | [install-failures](vectors/install-failures.json) | `ok`, `restart_required`, `update_incomplete` | WP11 |
| `in-rollback-flip` | [install-rollback](vectors/install-rollback.json) | `ok`, `approval_required`, `no_previous_release` | WP11 |
| `in-rollback-restore` | [install-rollback](vectors/install-rollback.json) | `ok`, `restart_required`, `approval_required` | WP11 |
| `in-rollback-store-written` | [install-rollback](vectors/install-rollback.json) | `ok`, `restart_required`, `approval_required`, `rollback_unverified` | WP11 |
| `in-rollback-snapshot-altered` | [install-rollback](vectors/install-rollback.json) | `ok`, `restart_required`, `approval_required`, `rollback_unverified` | WP11 |
| `in-rollback-wrong-store` | [install-rollback](vectors/install-rollback.json) | `ok`, `restart_required`, `approval_required`, `rollback_unverified` | WP11 |
| `in-rollback-previous-altered` | [install-rollback](vectors/install-rollback.json) | `ok`, `restart_required`, `approval_required`, `previous_release_incomplete` | WP11 |
| `in-rollback-none` | [install-rollback](vectors/install-rollback.json) | `ok`, `no_previous_release` | WP11 |
| `in-rollback-no-yes` | [install-rollback](vectors/install-rollback.json) | `ok`, `approval_required` | WP11 |
| `in-rollback-interrupted` | [install-rollback](vectors/install-rollback.json) | `ok`, `restart_required`, `approval_required` | WP11 |
| `in-status-ok` | [install-status](vectors/install-status.json) | `ok` | WP11 |
| `in-verify-ok` | [install-status](vectors/install-status.json) | `ok`, `restart_required` | WP11 |
| `in-verify-altered` | [install-status](vectors/install-status.json) | `ok`, `release_invalid` | WP11 |

## Slice 6b

Real-manager vectors run in isolated, harness-owned roots with an injected
unit prefix and are proven on PR CI (WP12). Run local vectors with
`vectorgate --select all-ci-local --require-zero-gaps`. In CI,
`--require-opt-in` requires the harness opt-in. On macOS the only allowed
capability gap is a verified missing `gui/<uid>` domain.

PR CI acceptance in WP12 includes `svc-start-listener-in-use`. Start can
register the allocated unit before reaching the listener check.

| Vector | Suite | Codes asserted | Owner | Verification |
|---|---|---|---|---|
| `svc-start-stop` | [service](vectors/service.json) | `ok`, `unchanged` | WP09 | proven on PR CI (WP12) |
| `svc-start-other-install` | [service](vectors/service.json) | `ok`, `controller_unmanaged` | WP09 | proven on PR CI (WP12) |
| `svc-start-not-ready` | [service](vectors/service.json) | `ok`, `service_unverified` | WP09 | proven on PR CI (WP12) |
| `svc-start-unmanaged` | [service](vectors/service.json) | `ok`, `controller_unmanaged` | WP09 | Local |
| `svc-stop-unmanaged` | [service](vectors/service.json) | `controller_unmanaged` | WP09 | Local |
| `svc-stop-none` | [service](vectors/service.json) | `ok`, `unchanged` | WP09 | Local |
| `svc-start-manager-unavailable` | [service](vectors/service.json) | `ok`, `service_unavailable` | WP09 | Linux |
| `svc-start-update-open` | [service](vectors/service.json) | `ok`, `restart_required`, `update_incomplete` | WP09 | Local |
| `svc-start-no-release` | [service](vectors/service.json) | `ok`, `release_invalid` | WP09 | Local |
| `svc-start-root-missing` | [service](vectors/service.json) | `ok`, `root_not_found` | WP09 | Local |
| `svc-start-prefix-invalid` | [service](vectors/service.json) | `ok`, `usage_invalid` | WP09 | Windows install-root refusal. WP08 tests malformed prefixes with a counting manager. |
| `svc-start-wait-invalid` | [service](vectors/service.json) | `usage_invalid` | WP09 | Local |
| `svc-start-listener-in-use` | [service](vectors/service.json) | `ok`, `controller_unmanaged` | WP09 | proven on PR CI (WP12) |
| `svc-start-path-unrepresentable` | [service](vectors/service.json) | `ok`, `usage_invalid` | WP09 | Windows |
| `svc-run-listen-taken` | [service](vectors/service.json) | `ok`, `internal_error` | WP03 | Local |
| `svc-start-settings-missing` | [service](vectors/service.json) | `admin_settings_missing` | Admin settings WP08. Expected red until then. | PR CI |
| `svc-start-settings-invalid` | [service](vectors/service.json) | `admin_settings_invalid` | Admin settings WP08. Expected red until then. | PR CI |
| `svc-start-migration-required` | [service](vectors/service.json) | `migration_required` | Admin settings WP08: a store below format 7 is refused before the settings file is looked for, with the migrate command. Expected red until then. | PR CI |
| `in-plan-live` | [install-service](vectors/install-service.json) | `ok` | WP10 | proven on PR CI (WP12) |
| `in-apply-service-restart` | [install-service](vectors/install-service.json) | `ok` | WP10 | proven on PR CI (WP12) |
| `in-apply-service-unmanaged` | [install-service](vectors/install-service.json) | `busy` | WP10 | Local |
| `in-apply-binary-unit-active` | [install-service](vectors/install-service.json) | `ok` | D61 | Service CI |
| `in-apply-service-stale-store` | [install-service](vectors/install-service.json) | `ok`, `approval_stale` | WP10 | proven on PR CI (WP12) |
| `in-rollback-service-restart` | [install-service](vectors/install-service.json) | `ok`, `approval_required` | WP11 | proven on PR CI (WP12) |
| `in-verify-live` | [install-service](vectors/install-service.json) | `ok`, `restart_required` | WP11 | Local |

`in-apply-service-stale-store` checks the preflight refusal with the same
controller run still active. WP10 T042 covers the post-stop replacement under
the lock and verifies that the finalizer starts the controller before returning
`approval_stale`.

### Go-test vectors

| Go-test vector | Assertion | Owner |
|---|---|---|
| svc-golden-systemd | Render the systemd unit and compare it with the golden. | WP04 |
| svc-golden-launchd | Render the LaunchAgent and compare it with the golden. | WP04 |
| svc-golden-task | Render the scheduled task and compare it with the golden. | WP04 |
| svc-stop-unclean | A failed carry write leaves the run record and yields an unclean stop. | WP06 |

## Slice 6c

| Vector | Suite | Expected CLI codes | Execution |
|---|---|---|---|
| `in6c-register-none` | [install-register](vectors/install-register.json) | `ok`, `unchanged` | Service CI |
| `in6c-register-promote` | [install-register](vectors/install-register.json) | `ok`, `unchanged` | Service CI |
| `in6c-register-conflict` | [install-register](vectors/install-register.json) | `ok`, `state_conflict` | Service CI |
| `in6c-machine-three-suites` | [install-machine](vectors/install-machine.json) | `ok` | Service CI |
| `in6c-machine-store-actions` | [install-machine](vectors/install-machine.json) | `ok`, `downgrade_refused` | Local |
| `in6c-machine-foreign` | [install-machine](vectors/install-machine.json) | `ok`, `busy` | Local |
| `in6c-machine-stale` | [install-machine](vectors/install-machine.json) | `ok`, `approval_stale` | Local |
| `in6c-machine-resume` | [install-machine](vectors/install-machine.json) | `ok`, `update_incomplete` | Service CI |
| `in6c-machine-unready` | [install-machine](vectors/install-machine.json) | `ok`, `service_unverified` | Service CI |
| `in6c-remove-suite-resume` | [install-remove](vectors/install-remove.json) | `ok`, `update_incomplete` | Service CI |
| `in6c-remove-stale` | [install-remove](vectors/install-remove.json) | `ok`, `approval_stale` | Service CI |
| `in6c-remove-foreign` | [install-remove](vectors/install-remove.json) | `ok`, `busy` | Service CI |
| `in6c-repair-prune` | [install-repair](vectors/install-repair.json) | `ok`, `update_incomplete`, `approval_required` | Local |
| `in6c-repair-unsafe` | [install-repair](vectors/install-repair.json) | `ok`, `protected_path_unsafe` | Local |
| `in6c-status-closed-unreadable` | [install-recovery](vectors/install-recovery.json) | `ok`, `restart_required`, `update_incomplete` | Local |
| `in6c-apply-damaged-previous` | [install-recovery](vectors/install-recovery.json) | `ok`, `restart_required`, `previous_release_incomplete` | Local |
| `in6c-apply-intact-previous` | [install-recovery](vectors/install-recovery.json) | `ok`, `restart_required`, `post_switch_check_failed` | Local |

The D61 vector retains its ID and asserts the machine plan, one switch, a fresh ready run and a closed journal. The scoped live-plan, update, stale-store and rollback vectors retain their existing expectations.

The suite roots and fixture paths resolve beneath the vector allocation. The
runner verifies the allocation before using a path. It records test unit
mutations only in the service CI allocation.

- `install_fixture` arranges typed input state. For `partial_remove`, capture
  the approved inventory, verify its digest and record the specified scope's
  completed effects. Suite scope reaches unit removal before registration
  removal. Install scope reaches registration removal before deleting the
  remaining assets. Replay goes through the CLI.
- `install_command` runs a displayed command directly using its verified
  executable and arguments, then checks the operation schema and code. Validate
  the executable and command operands within the allocation and apply the
  service CI guard when the command can change a test unit.
- `install_inspect` checks allocation-local records and files. Compare named
  file digests using `same_files_as`. Under `roots`, address registrations,
  scoped journal steps and readiness by suite. `fresh_from` compares with the
  corresponding run in an earlier inspection. `fresh_from_journal` compares
  with the recorded start intent's prior run. Check target kinds in a captured
  inventory and use the fixture's named paths for retention checks.
- `run_until_marker` with `phase: "binary_probe"` interrupts the real installer
  at its post-stop probe. The runner waits for both processes before querying
  status.

## Seat entry point (D110)

| Vector | What the test asserts | Behaviour owner |
|---|---|---|
| `entry-autostart-unit` | Render a one-shot unit for the client profile. | WP08 (active in CI, D125) |
| `entry-autostart-run` | Reconcile every state from observable evidence. | WP08 (active in CI, D125) |
| `entry-autostart-refusals` | Report the missing operator profile and a timed-out endpoint. | WP08 (active in CI, D125) |
