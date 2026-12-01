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
