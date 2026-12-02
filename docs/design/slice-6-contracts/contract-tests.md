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
| `in-plan-live` | [install-service](vectors/install-service.json) | `ok` | WP10 | proven on PR CI (WP12) |
| `in-apply-service-restart` | [install-service](vectors/install-service.json) | `ok` | WP10 | proven on PR CI (WP12) |
| `in-apply-service-unmanaged` | [install-service](vectors/install-service.json) | `busy` | WP10 | Local |
| `in-apply-binary-unit-active` | [install-service](vectors/install-service.json) | `ok`, `restart_required` | WP10 | proven on PR CI (WP12) |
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
