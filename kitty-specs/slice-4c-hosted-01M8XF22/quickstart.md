# Quickstart · Offline Slice 4c verification

Run from the repository root after the implementation packages land. Use both Linux and macOS CI legs, a local Go toolchain with cached modules, isolated suites and offline doubles. Supply the pinned format-2 binary and the genuine 4b format-3 baseline binary and contract directory from separate local inputs.

```sh
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
work4c="$(mktemp -d /tmp/agent-bus-4c.XXXXXX)"
bin4c="$work4c/agent-bus"
format2_bin='/absolute/path/to/agent-bus-format2-7e40c52'
base4c_bin='/absolute/path/to/agent-bus-4c-base-8a5cd96'
base4c_contracts='/absolute/path/to/base-source/docs/design/slice-4-contracts'
export AGENT_BUS_4C_BASE_BIN="$base4c_bin"
go build -o "$bin4c" ./cmd/agent-bus
```

## WP1 contract and baseline gate

Capture the pinned 60-case baseline before changing expectations. With amended fixtures and the first candidate binary, record expected failing IDs and reasons separately from fixture failures. Require every control and zero harness gaps or exclusions. WP0's [source verdict](research.md#wp0-verdict) informs the contract cut.

```sh
go run ./internal/buildgate/vectorgate --bin "$base4c_bin" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  "$base4c_contracts" | tee "$work4c/slice4-baseline.txt"
rg -Fx 'passed (60)' "$work4c/slice4-baseline.txt"

early_rc=0
go run ./internal/buildgate/vectorgate --bin "$bin4c" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  docs/design/slice-4-contracts | tee "$work4c/slice4-first-candidate.txt" || early_rc=$?
rg -Fx 'harness gaps (0)' "$work4c/slice4-first-candidate.txt"
rg -Fx 'declared OS exclusions (0)' "$work4c/slice4-first-candidate.txt"
printf 'First candidate exit %s\n' "$early_rc"
```

Append approved freeze rows after the current tip and extend the existing Slice 4 pin generator for amended/new IDs and journal, configure/status and refusal schemas. Use `go test ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows` and `go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins` during implementation. Then repeat the gates without update flags. WP1 updates the `internal/wake` embedded envelope for D70 and runs `go test -count=1 ./internal/wake -run '^TestToolSchemaDefinitionsMatchContracts$'`.

## Targeted cases

```sh
run4c() {
  go run ./cmd/contract-test run --cli "$bin4c" --secondary-bin "$format2_bin" \
    --only "$1" docs/design/slice-4-contracts
}

# WP2 switch and status
run4c 'hc-switch-disabled,hc-switch-refused,hc-switch-unsafe,hc-status-reopen'
go test -count=1 ./internal/install ./internal/status

# WP3 admission and replay
run4c 'seat-configure,hc-seat-configure-reopen,hc-hosted-preflight,seat-http-pipeline,seat-report-guards'
go test -count=1 ./internal/api ./internal/membership

# WP4 closed policy and ordinary terminal controls
run4c 'hc-hosted-preflight,start-attempt,accept-resume-capacity-and-title'
go test -count=1 ./internal/launcher ./internal/cli
```

- **Off and unsafe**. Run CLI and raw authenticated HTTP start/resume for both configured pairs. Seed saved conversation continuity for eligible resume cases. Test first-use and configured off guidance. Check wrong owner, modes and links, and link replacement of executable and home after enable. Exercise separate owner and launch UIDs. Use safe counterparts that reach the closed policy. Assert no private paths or credentials in redacted responses and no calls through rejected targets.
- **Fence and switch**. Use the real shared/exclusive lock. For admission-first, hold a shared fence and verify configure cannot take the exclusive fence. For disable-first, verify start cannot pass the lock, then retries as disabled. Live and unresolved blockers come from seeded membership state. Verify ordered guidance with hosted stop marked deferred, rerun after the fixture clears blockers, interruption before/after publication, second-suite isolation and preservation of threads, rosters and deliveries. The public product never reserves a new hosted launch in these tests.
- **Workspace approval**. In `hc-seat-configure-reopen`, start a seat awaiting workspace approval for each hosted pair. Run the returned command with the approved workspace and verify that it approves the workspace and preserves the saved backend and provider.
- **Closed policy**. Exercise CLI and raw authenticated HTTP start and eligible resume without check-only for both configured pairs. Assert the scoped `could_not_check` refusal, zero child and T3 invocations, and no fresh reservations or receipts. Check historical and pending replay, legacy join/readiness/report/stop refusals and retained hosted rejoin with unchanged continuity. Verify the equivalent terminal rejoin succeeds.
- **Reopen**. Use the baseline binary to provision a genuine format-3 suite with terminal seat, receipts and pending delivery. Reopen it with the candidate. Write both approved hosted configurations, switch state, and code/log evidence and then reopen with the same candidate. Revalidate the old receipt, delivery and candidate data. Validate both original D63 forms against the journal schema. Validate the CLI/HTTP status projections and disabled code enums against the owning schemas.

## Integrated acceptance

Rebuild `bin4c` before the final gate. Match all 60 existing active IDs and the six added IDs against the pinned list, with zero Slice 4 gaps or exclusions. Keep the seven parked 4d IDs inactive. Keep the existing D64 step coverage in Slice 4 CI.

```sh
go build -o "$bin4c" ./cmd/agent-bus
for slice in 1 4a 4 5
do
  go run ./cmd/contract-test validate "docs/design/slice-$slice-contracts"
done
go test -count=1 ./internal/contracttest/gates
go test -count=1 -v -run '^(TestSizeGate|TestImportGraph|TestLinkedModules|TestEmbeddedContractImports)$' ./internal/buildgate
go test -count=1 ./...

go run ./internal/buildgate/vectorgate --bin "$bin4c" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  docs/design/slice-4-contracts | tee "$work4c/slice4-final.txt"
rg -Fx 'passed (66)' "$work4c/slice4-final.txt"
for id in seat-configure hc-seat-configure-reopen hc-switch-disabled hc-switch-refused \
  hc-switch-unsafe hc-status-reopen hc-hosted-preflight
do
  rg -F "  $id (" "$work4c/slice4-final.txt"
done

go run ./internal/buildgate/vectorgate --bin "$bin4c" --secondary-bin "$format2_bin" \
  --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
go run ./cmd/contract-test run --cli "$bin4c" --secondary-bin "$format2_bin" \
  --only 'attach-wake-hint,attach-restart,attach-restart-expired,attach-wrong-nonce,attach-channel-unconfirmed,st-c1,work-reconcile-destination' \
  docs/design/slice-1-contracts
```

Where CI already provides tmux, require the existing production launcher smoke to pass with its stub provider.

```sh
go test -count=1 -timeout=1m -v -run '^TestNativeTerminalSmoke$' ./internal/cli | tee "$work4c/tmux.txt"
rg '^--- PASS: TestNativeTerminalSmoke \(' "$work4c/tmux.txt"
```

Record exact variant counts, closed-policy refusals, unchanged ordinary inbox behavior, and measured component line counts. There is no production hosted dispatch, attach, visibility, closeout or queue success case in this scope.
