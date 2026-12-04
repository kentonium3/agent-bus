# Quickstart: Verify lean cleanup

## 1. Save the baseline and verify each WP

Use Go 1.27.4 at the module root. The commands use Bash, including Git Bash on Windows. Use native runners for OS behavior. On each runner at each WP, run the following checks. Run tagged vet and tests when tagged files or their dependency paths are affected. All four WPs touch those paths.

```bash
set -euo pipefail
test -z "$(gofmt -l .)"
go build ./...
go vet ./...
go vet -tags contractclock ./...
go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire
go test -count=1 -v -run '^(TestSizeGate|TestLinkedModules|TestImportGraph|TestEmbeddedContractImports)$' ./internal/buildgate
```

Run the row for the current WP. Run each [named test pin](plan.md#current-code-evidence-and-acceptance-pins) in its package, especially `TestHostedConfigureDispatch` in `cmd/agent-bus` on Linux and macOS. Confirm the intended tests ran when using `-run`; a no-match run can exit successfully.

```bash
# WP1
go test -count=1 ./cmd/agent-bus ./internal/{install,cli,storage/...,membership,messaging,wake}
# WP2
go test -count=1 ./internal/{contract,install,cli,membership,storage/...,identity,governance,messaging,status,manager,wake}
# WP3
go test -count=1 ./internal/{membership,api,cli,wake,messaging,governance,manager,status}
# WP4
go test -count=1 ./cmd/agent-bus ./internal/{install,platform,cli,service,storage/...,buildgate}
```

For each FR, first prove the declaration or duplicated sequence exists in the baseline at the specified sites. Save the search and results. For example:

```bash
rg -n '^type (ControllerConfig|ClientConfig) struct' internal/install/api.go
rg -n '^func (Lock|LockWithin)\(' internal/platform --glob '*.go' --glob '!**/*_test.go'
```

Apply the same per-symbol and per-site probes after implementation, including both lock build targets. For moves to tests, exclude `*_test.go` when checking production and separately inspect the new tests' delegation. For functions whose names survive at a shared site, verify the original copies are gone and trace every production caller to the surviving implementation. Review refusal, error and ordering branches that lack direct coverage.

Before each associated refactor, add the characterization cases listed for the owning WP in the [implementation concern map](plan.md#implementation-concern-map). Run the exact cases on the current implementation and commit them green. Record the test names and results, then run the same cases again after the refactor.

For WP2, save each advertised tool's bundled input and output schemas keyed by descriptor name before changing the definition reader. Compare both final bundles for each descriptor with the baseline, including reachable definitions, numeric literals and rewritten references. Run standalone compilation and argument validation as well. Compile direct test callers with the FR-007 constructor moves and the FR-008 definition reader move.

For WP4, update and compile the direct test callers listed in the [IC-04 FR-014 caller check](plan.md#ic-04--install-platform-and-final-size-limits) with the owner-only reader move.

The planning baseline size test passed at commit `2423cd491bc83eab276f520a455210e23621db9a`. The focused Linux pin run was incomplete: sandbox loopback binds failed in the install and service suites, and the hosted command test returned `unsafe_location` while enabling its hosted program. Recheck these pins on the native runners with working loopback and executable test fixtures.

## 2. Run the unchanged vector gates

Follow the [CI workflow](../../.github/workflows/ci.yml) for the native runner matrix and pinned sources, using work directories and binaries outside the source tree. From the three CI-pinned source directories, build the regular binaries for format 2, the slice-4 baseline and pre-6b. Use the CI `FORMAT2_PIN`, slice-4 job's pinned format-3 source, and `PRE6B_PIN` respectively. In the commands below, `FORMAT2_BIN` and `BASE4_BIN` are absolute paths to the first two binaries, and `BASE4_SOURCE` is the absolute path to the pinned format-3 checkout. Use `.exe` for Windows outputs. The pre-6b binary is used by the slice-6 native rehearsals in CI.

```bash
scratch="$(mktemp -d)"
suffix=
if [[ "$(go env GOOS)" == windows ]]; then suffix=.exe; fi
clock_bin="$scratch/agent-bus-clock$suffix"
normal_bin="$scratch/agent-bus$suffix"
go build -tags contractclock -o "$clock_bin" ./cmd/agent-bus
go build -o "$normal_bin" ./cmd/agent-bus

for slice in 1 4a 5; do
  go run ./internal/buildgate/vectorgate --logical-time \
    --bin "$clock_bin" --secondary-bin "$FORMAT2_BIN" \
    --select all-ci --require-zero-gaps "docs/design/slice-${slice}-contracts"
done

# Slice 4 runs on Linux and macOS.
export AGENT_BUS_4C_BASE_BIN="$BASE4_BIN"
go run ./internal/buildgate/vectorgate --bin "$BASE4_BIN" --secondary-bin "$FORMAT2_BIN" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  "$BASE4_SOURCE/docs/design/slice-4-contracts" | tee "$scratch/slice4-baseline.txt"
go run ./internal/buildgate/vectorgate --logical-time --bin "$clock_bin" --secondary-bin "$FORMAT2_BIN" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  docs/design/slice-4-contracts | tee "$scratch/slice4-candidate.txt"
grep -Fx 'passed (60)' "$scratch/slice4-baseline.txt"
grep -Fx 'passed (66)' "$scratch/slice4-candidate.txt"

# Local slice-6 check without a managed service runner.
go run ./internal/buildgate/vectorgate --bin "$normal_bin" --secondary-bin "$FORMAT2_BIN" \
  --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
```

Slice 4 also checks exact active/parked IDs (`TestMoves`) and the CI trace assertions. For the required slice-6 gate, use the CI service runner setup with `AGENT_BUS_SERVICE_SMOKE=1` and `GITHUB_ACTIONS=true` supplied by Actions, `--select all-ci --require-zero-gaps --require-opt-in`, and the existing macOS `--allow-capability=service-manager` allowance for missing GUI domain. Local slice 6 excludes service-only cases. Compare reported coverage and exclusions to CI's baseline using the same selection and runner. On the final revision, collect the full matrix, including contract validation, native tmux, Windows ACL, service/mixed-version, and rollback and timing jobs as configured.

## 3. Measure and apply the ratchet in WP4

Measure only committed trees. Save a separate log for the implementation baseline, each WP's entry and delivery, and each receiving-component checkpoint. Record headroom after WP1 and before adding helpers to contract or platform. Measure WP2's formatted constructors under the existing contract cap. In WP4, format and commit the FR-013 wrappers before adding the FR-014 reader. Format and commit the reader separately, then measure both commits under the old platform cap. Format and commit all integrated production changes under the old caps before the pre-ratchet measurement. Commit the cap changes before the final measurement.

Set `size_revision` to the commit or ref for the checkpoint and `size_log` to a distinct absolute path outside the repository. Resolve the full commit SHA and run the gate from a fresh snapshot of that commit.

```bash
set -euo pipefail
size_commit="$(git rev-parse --verify "${size_revision}^{commit}")"
(
  size_tree="$(mktemp -d)"
  trap 'rm -rf -- "$size_tree"' EXIT
  git archive "$size_commit" | tar -xf - -C "$size_tree"
  printf '%s\n' "$size_commit" | tee "$size_log"
  cd "$size_tree"
  go test -count=1 ./internal/buildgate -run '^TestSizeGate$' -v | tee -a "$size_log"
)
```

The gate counts physical production Go lines across all OS files in its configured directories. It skips `*_test.go` and the defined excluded directories. The final unterminated line counts as a line. The total is tracking only.

For each component, subtract the final count from the baseline and record the original cap, final count, signed net saving, rounded 103% count and adopted cap. Report the sum and savings goals alongside the results. In WP4, set the cap in `internal/buildgate/gates_test.go` to `min(old limit, round(measured × 1.03))`. The rounded count is `floor(measured × 1.03 + 0.5)`. When it meets or exceeds the old limit, retain that limit without escalation. Compare every configured cap to the formula, then rerun the gate to verify the counts fit. The post-ratchet counts must agree with the pre-ratchet counts, and the gate and final CI must pass.
