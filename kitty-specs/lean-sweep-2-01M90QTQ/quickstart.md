# Quickstart: Verify and measure the lean sweep

## 1. Pin the baseline

Use a clean checkout of `c6253109fd6e80b502952965d83dcd26c51e4f46` with the Go 1.27.4 toolchain. Save the full SHA and the following baseline output. Use the same toolchain and counting rules for every checkpoint.

```sh
git rev-parse HEAD
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate
```

In each WP, capture the FR's positive source probes and commit the green characterization before consolidating the code. Run the named operations with positive controls and check that each independently revertible behavior or wiring change is detectable. Repeat the same tests after refactoring and record final probes for deleted declarations and former call sites. See the [FR matrix](plan.md#current-code-evidence-and-acceptance-pins).

## 2. Verify each WP

Run these commands on native Linux, macOS and Windows. Use the touched package sets in the [per-WP matrix](plan.md#wp-verification) for early test runs. The final revision must pass the full suite and every configured CI job. The shell snippets use Bash, including on Windows.

```sh
test -z "$(gofmt -l .)"
go build ./...
go vet ./...
go test -count=1 ./...
go test -count=1 -v -run 'Test(SizeGate|LinkedModules|ImportGraph|HostedIntegrationIsolation|EmbeddedContractImports|SeededViolations)$' ./internal/buildgate
```

For affected dependency paths, run the following tagged checks as well as the applicable named package tests. On Windows verify the tagged selection with build and vet, retain the native ordinary tests, and run the tagged contract package explicitly. On Linux and macOS exercise the tagged cases and the combined-tag managed command driver.

```sh
go build -tags contractclock ./...
go vet -tags contractclock ./...
go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire
go build -tags hostedintegration ./...
go vet -tags hostedintegration ./...
go build -tags hostedintegration,contractclock ./...
go vet -tags hostedintegration,contractclock ./...
```

On Linux and macOS, run the tagged packages and require the contract catalogue to include `re_pair_required`.

```sh
go test -count=1 -tags hostedintegration ./internal/contract ./internal/cli ./internal/install ./internal/hostedtransport/...
```

On native Windows, execute the tagged contract package and require the frozen base keyset with `re_pair_required` absent. The ordinary tests use the same base expectation on every runner.

```sh
GOOS=windows go test -count=1 -tags hostedintegration ./internal/contract
```

Use the existing buildgate and CI hygiene checks, including the worktree scan and PR-range scan. The fixture helpers remain excluded from production counts and unavailable as product dependencies.

### Vector gate parity

Run from the module root with pre-existing local checkouts of CI's format-2 pin `7e40c52ca0e811e298ecc13864478b6ed42851e0` and, for Slice 4, format-3 pin `8a5cd96cbad2478d309cbda7bc40f8cc616a75a1`. Set `bin_dir` to an absolute temporary directory, `format2_src` and `format3_src` to those checkout paths, and `exe` to `.exe` on Windows or empty on POSIX. Build the secondary and candidate on each runner.

```sh
(cd "$format2_src" && go build -o "$bin_dir/agent-bus-format2$exe" ./cmd/agent-bus)
go build -mod=readonly -tags contractclock -o "$bin_dir/agent-bus-clock$exe" ./cmd/agent-bus
go build -mod=readonly -o "$bin_dir/agent-bus-release$exe" ./cmd/agent-bus
```

Use each affected logical-time gate (1, 4a and 5 in the loop) on all configured runners. Keep existing CI selection and expectation checks, including replays and rehearsals.

```sh
for slice in 1 4a 5; do
  go run ./internal/buildgate/vectorgate --logical-time \
    --bin "$bin_dir/agent-bus-clock$exe" --secondary-bin "$bin_dir/agent-bus-format2$exe" \
    --select all-ci --require-zero-gaps "docs/design/slice-${slice}-contracts" || exit 1
done
```

Slice 4 uses Linux/macOS. Build the tagged driver and run the baseline with the historical fixtures, then run the logical-time candidate. Retain CI's active and parked ID checks, passed counts (60 baseline, 78 candidate), zero product failures, gaps and OS exclusions, and the exact trace checks in the workflow.

```sh
(cd "$format3_src" && go build -o "$bin_dir/agent-bus-format3" ./cmd/agent-bus)
go test -mod=readonly -c -tags hostedintegration,contractclock \
  -o "$bin_dir/hosted-integration.test" ./cmd/agent-bus
go test -count=1 -run '^TestMoves$' ./internal/contracttest/gates
export AGENT_BUS_4C_BASE_BIN="$bin_dir/agent-bus-format3"
go run ./internal/buildgate/vectorgate --bin "$AGENT_BUS_4C_BASE_BIN" \
  --secondary-bin "$bin_dir/agent-bus-format2" --select all-ci --require-zero-gaps \
  --require-zero-exclusions --trace-steps "$format3_src/docs/design/slice-4-contracts"
export AGENT_BUS_4D_PRODUCT_BIN="$bin_dir/agent-bus-release"
export AGENT_BUS_4D_TEST_BIN="$bin_dir/hosted-integration.test"
go run -mod=readonly ./internal/buildgate/vectorgate --logical-time \
  --bin "$bin_dir/agent-bus-clock" --secondary-bin "$bin_dir/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts
```

For FR-022, record managed execution of `TestHostedSwitchFenceVector/hc-switch-refused` and its `switch-holds-fence` and `admission-holds-fence` controls. Also record `TestHostedOwnershipVector/hc-switch-unsafe` with `safe-control`, `configure`, `cli-start`, and `raw-http`, and the actual `TestHostedCreateVector` results. The standard gate provisions the fence root and operator config in `internal/contracttest/run/hosted.go` and runs fence/ownership without tags. For the additional spec-required tagged evidence, provision the same inputs in an isolated suite and invoke the tests explicitly with `-tags hostedintegration`. Provide the managed `AGENT_BUS_4C_FENCE_ROOT`, operator config/state paths and stopped controller for fence, and the managed UID and path inputs for ownership. Alternatively use a temporary local Go wrapper that adds the tag exclusively to the two fixed managed test commands and delegates every other invocation. Run the unchanged normal CI gate independently. Check JSON run/pass events or verbose subtest output. A skipped fence does not satisfy FR-022.

For the explicit tagged invocation with provisioned inputs, use these selectors. Run each with the corresponding fixture inputs set as above.

```sh
go test -json -count=1 -tags hostedintegration \
  -run '^TestHostedSwitchFenceVector$/^hc-switch-refused$' ./cmd/agent-bus
go test -json -count=1 -tags hostedintegration \
  -run '^TestHostedOwnershipVector$/^hc-switch-unsafe$' ./cmd/agent-bus
```

For Slice 6 use the regular candidate, and mirror CI's service setup, macOS allowance and opt-in on each native runner.

```sh
extra=()
if [[ "$(uname -s)" == Darwin ]]; then extra+=(--allow-capability=service-manager); fi
AGENT_BUS_SERVICE_SMOKE=1 go run ./internal/buildgate/vectorgate \
  --bin "$bin_dir/agent-bus-release$exe" --secondary-bin "$bin_dir/agent-bus-format2$exe" \
  --select all-ci --require-zero-gaps --require-opt-in "${extra[@]}" docs/design/slice-6-contracts
```

Use [the CI workflow](../../.github/workflows/ci.yml) for exact runner setup, including native tmux, native Windows, service capability evidence, and mixed-version and restore jobs. Preserve all existing expected exclusions and skips.

For SC-004, compare the frozen inputs byte-for-byte between main `c6253109` and the final CI SHA. The inputs are the `docs/design/*-contracts` directories (slice 1, 4, 4a, 5 and 6), including their `schemas/`, `vectors/` and `catalogue.json` files, and `internal/contracttest/gates/testdata/`, including the pins `freeze-rows.txt`, `frozen-vector-ids.txt` and `slice4b-contract-pins.txt`. The schemas include `slice-1-contracts/schemas/envelope.schema.json`, `slice-4-contracts/schemas/parked-4c-envelope.schema.json` and `slice-1-contracts/schemas/store/`, all under `docs/design/`. Set `final_ci_sha` to the full SHA used for final CI, then run from the repository root.

```bash
git diff --exit-code --no-ext-diff --no-textconv c6253109 "$final_ci_sha" -- \
  ':(glob)docs/design/*-contracts/**' internal/contracttest/gates/testdata
```

Record both SHAs and the zero exit status. An isolated change to any frozen expectation fails this check even if its vector passes. Approved fixture-support changes may edit test helper source, test setup and callers, and fake CLI fixture source outside those paths while preserving fixture behaviour and independent expectations. Frozen files permit zero fixture-support edits.

## 3. Measure production and test support separately

1. Record full SHAs and `TestSizeGate` results for the baseline and each formatted checkpoint, including receiver counts after the early cuts and each helper. Compare contract/core with its then-current cap before any edit. For every actual crossing within 1,327, record the diagnostic, set the cap to the exact measured count through WP03 ownership, and record a green rerun before integration. If the count fits, retain the cap and record the passing result. Route an overage beyond the ruling to the lead under C-004.
2. For production, use the exact gate component paths and exclusions from `internal/buildgate/gates_test.go`. Count all build-tag variants, excluding `_test.go`. Keep transport and t3double separate, and count contract plus core and CLI plus command dispatch together. Allow growth of up to +12 in launcher and +6 in contract/core. Require a strictly positive saving `baseline - final` in every other touched production component. Sum the 18 `TestSizeGate` per-component lines at baseline and closeout and require the final sum to be smaller. The gate's total line is tracking-only.
3. For test support, diff the same revisions with `git diff --no-renames --numstat <baseline> <final> -- '*.go'`. Group test files by their owning components. Also include shared support source in `storage/storagetest` and `contracttest`, the fake CLI, and new pins and vectors expressed as test code. Count baseline and final physical lines per file with the gate's newline rule, including entirely added or removed files. Report support per component and in total. Count the shared packages once and omit all files already counted as production by the gate. Provide the included paths with the report so both totals are reproducible.
4. Measure FR-007 and FR-019 from distinct formatted states immediately before and after each conditional patch. Use a separate commit for each patch, or retain an exact isolated patch against a named revision. Record the revisions or patch, affected paths, before and after counts, and standalone production delta. Charge the command injection seam to FR-019. Drop an item with zero savings, a line increase, or failed behaviour verification. Record each disposition, including the reasons for the zero-change dispositions of FR-008 and FR-023. Run the frozen-surface `git diff --exit-code` above against main `c6253109` and run final source probes on the same final SHA as the CI evidence.

## 4. Set final caps in IC-04

1. Run `TestSizeGate` on the fully formatted cleanup with the cap values actually received from the preceding checkpoints. Record the final production counts and their sum. Apply the checkpoint evidence procedure above to the contract/core count. After verifying the two growth allowances, set each receiver cap to its exact final measured count (projected launcher 797 and contract/core 1,327). For every other touched production component, require shrinkage and use `min(old cap, floor(measured × 1.03))`, with the pre-mission cap as `old cap`. Integer arithmetic `measured * 103 / 100` gives the floor. Keep untouched production cap values and retain the counting rules and exclusions.
2. Change the applicable cap values in `internal/buildgate/gates_test.go` via WP03’s post-merge handoff. Rerun `TestSizeGate` and independently check every changed component's configured cap against the recorded calculation, including caps retained by formula. Verify the full final CI revision after the cap edit.
3. Include baseline lines, final lines, net savings, old and final caps, and the applicable calculation in the PR. Include the diagnostic, exact measured cap and green rerun for each actual contract/core crossing, and the passing result and unchanged cap for each checkpoint that fits. Include the summed production total and its reduction, separate test-support counts, and the conditional-item dispositions.
