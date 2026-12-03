# Verification — Tier-B cleanup

## Baseline and each work package

1. Record the pre-cleanup revision after integrating the slice-4b mainline. Use Go 1.27.4 and the existing CI platform matrix.
2. Add the characterization cases for each retained item and run the WP package command from [plan.md](plan.md) with production code still at baseline. Save the green pre-refactor result. Apply the consolidation and rerun the same command with the same tests and fixtures.
3. Verify the integrated result with the full test suite and unchanged contract checks. Use temporary stores, fixture credentials and dedicated CI runners for service tests.

Run from the module root at both the integrated baseline and final head:

```sh
go test -count=1 ./...
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate
```

Save the emitted component rows. Record baseline lines, final lines, and final minus baseline for every component. The test counts physical lines in non-test Go files, including comments, blank lines and both OS implementations, with the configured exclusions. Count touched non-test files under `internal/contracttest` and `internal/buildgate/vectorgate` separately with the same convention. Require at least one net production line removed. Report ceilings with potential for a downward adjustment and any budget failures. Keep gate limits fixed.

## CI rehearsals and contract vector gates

On each baseline and final CI revision, build that revision's `./cmd/agent-bus` to an absolute temporary path and set `tierb_bin` to it. Set `tierb_format2_bin` to the same compatible secondary binary for both comparisons, built at the CI `FORMAT2_PIN` (`7e40c52ca0e811e298ecc13864478b6ed42851e0` at planning time). Use `.exe` on Windows. Run on the corresponding CI job's isolated runner and capture stdout, stderr and exit status for each invocation.

For the existing slice-5 and slice-6 rehearsals in `.github/workflows/ci.yml`, build the same pinned pre-6b binary for both revisions at `PRE6B_PIN` (`70f03056b482ba30ddbc0edbf721338e241dd0e9` at planning time) and set `tierb_pre6b_bin` to its absolute path. After building `tierb_bin`, ensure all three binaries are executable and export the CI variables before the Go rehearsal tests and vector gates:

```bash
set -e
go build -o "$tierb_bin" ./cmd/agent-bus
test -x "$tierb_format2_bin"
test -x "$tierb_bin"
test -x "$tierb_pre6b_bin"
export AGENT_BUS_FORMAT2_BIN="$tierb_format2_bin"
export AGENT_BUS_FORMAT3_BIN="$tierb_bin"
export AGENT_BUS_PRE6B_BIN="$tierb_pre6b_bin"
export AGENT_BUS_SERVICE_SMOKE=1
```

Run each row as `go test -count=1 -v -run '<selector>' ./internal/e2e` on both revisions. Use GitHub Actions (`GITHUB_ACTIONS=true`) and the workflow's service-manager setup for the service and mixed-version row.

| CI tests | Runners | Selector |
|---|---|---|
| Slice-5 restore, migration rollback and compaction | CI matrix | `^(TestRestoreRehearsals\|TestMigrationRollbackRehearsal\|TestCompactRehearsal)$` |
| Slice-5 OI-56 strict reopen and migration | Linux CI | `^(TestOI56StrictReopen\|TestOI56MigrationRehearsal)$` |
| Slice-6 install rollback | CI matrix | `^TestInstallRollbackRehearsal$` |
| Slice-6 OI-56 install apply timing | Linux CI | `^TestInstallApplyTiming$` |
| Slice-6 service smoke and mixed-version compatibility | CI matrix | `^(TestServiceSmoke\|TestInstallCompat)$` |

Require a named `PASS` for every listed test and for `TestInstallRollbackRehearsal/a`, `TestInstallRollbackRehearsal/b` and `TestInstallRollbackRehearsal/negative_b` on both revisions. For `TestServiceSmoke` and `TestInstallCompat` on macOS, accept a skip only when both revisions log `--- SKIP: <test name> (` and the matching `capability_absent: gui_domain (<test name>)` for that test. Require the named `PASS` when the GUI domain is available. Reject all other skips. Run OI-56 tests only on Linux. Compare named results and skip reasons by OS and flag any change between baseline and final.

On Windows, run the existing **Audit Windows install ACLs** step in `.github/workflows/ci.yml` on both revisions. Include its `./cmd/contract-test` provider build and its `./cmd/agent-bus` installer build with `-tags install_acl_rehearsal`. Require `--- PASS: TestInstallACLWindows (` in both logs.

### Four contract vector gates

```bash
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps docs/design/slice-5-contracts

tierb_service_flags=()
if [[ "${RUNNER_OS:-}" == macOS ]]; then
  tierb_service_flags+=(--allow-capability=service-manager)
fi
go run ./internal/buildgate/vectorgate --bin "$tierb_bin" --secondary-bin "$tierb_format2_bin" --select all-ci --require-zero-gaps --require-opt-in "${tierb_service_flags[@]}" docs/design/slice-6-contracts
```

Run slice 6 with the existing CI service-manager setup and opt-in in `.github/workflows/ci.yml`. Its macOS allowance covers missing GUI domain only. Compare the exit status, vector IDs by classification, reasons, and counts per slice and OS. Require matching results and zero failures and harness gaps. Keep schemas, vectors, freeze rows and capability handling unchanged.

## Delivery record

Report both characterization runs per retained item, every risk-based drop and its reason, the named CI rehearsal results, all four vector comparisons, and measured production deltas by component with a separate harness total.
