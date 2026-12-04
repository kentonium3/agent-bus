# Quickstart: verify 4f.1 handover

Run from the repository root with Go 1.27.4. Use temporary fixture roots, loopback controller endpoints, terminal fixtures and provider doubles. Keep hosted launch closed. This is an implementation verification recipe; the current checkout predates the handover routes.

## Per-WP checks

Use the packages and affected slices listed in the [plan](plan.md#implementation-concern-map). First run each focused regression and capture the intended failure. Then run the success controls and the same-fixture refusal or preservation checks after implementation. Run the Bash blocks as scripts with the pinned toolchain already present.

```bash
set -e
export PATH="$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
unformatted=$(gofmt -l .)
test -z "$unformatted"
for target in linux darwin windows; do
  GOOS="$target" GOARCH=amd64 go build ./... || exit
  GOOS="$target" GOARCH=amd64 go vet ./... || exit
done
go test ./internal/messaging ./internal/api ./internal/membership
go test -tags contractclock ./internal/api ./internal/contracttest/clockwire
go test ./internal/schemacheck ./internal/contracttest/gates
```

Use the analogous locally installed toolchain on other hosts. The example package selection is for the claim/confirm concern. For the other WPs, substitute or add the packages from the plan, including `./internal/storage/migrate`, `./internal/contracttest/run` and `./cmd/agent-bus` as applicable. Run native tests on the configured CI legs. The cross-OS build and vet commands do not run the foreign test binaries. Run `go test ./...` and the native tmux job at closeout.

## Post-plan regression checks

- **Confirm at equality.** In `ho-uncertain` step 3, move the tagged clock to the persisted deadline without triggering the sweep. Read back `handing` with the same lease and epoch, then use a fresh confirm key and require HTTP 409, `lease_not_held` and null data. Step 4 triggers the sweep explicitly and reads back `handover_uncertain` with the lease cleared. Keep a pre-deadline success on the same fixture and replay the committed confirm after lease clearance.
- **Current-lead alert.** Sweep before the deadline and verify there is no matching alert in the inbox of the delivery project's current lead. Expire the lease, then read that inbox and require a `handover_uncertain` alert for the delivery.
- **Provider proof and H5 replay.** Use a verified rejection record for epoch 1 to commit H5, then claim epoch 2. Replay the original H5 key and body and require the saved result with `replayed: true`. Read back the unchanged epoch-2 lease, work claim and evidence count. Sweep epoch 2, submit the epoch-1 rejection with a fresh request key and require `state_conflict` with no state change. On a fresh request, check HTTP `request_invalid` for absent `/evidence` and CLI `usage_invalid` for omitted evidence. Check `state_conflict` for a well-formed object missing the matching key or proof.
- **MCP attempt scope.** Through `message_reconcile` with only an attempt reference, replay a stored CLI handover intent and require a local refusal and zero HTTP calls. Replay a stored consumption intent successfully on the same fixture. Keep the HTTP/CLI handover recovery controls.
- **Receiver restart.** Inject the double from the tagged attach fixture at supervisor construction. Trace a fresh validated H1, the provider call and explicit acceptance, and H2 persisted in the local attempt journal. Drop the committed H2 reply and restart only the receiver with the same local journal and controller. Require journal lookup before poll dispatch, replay with the same request key and epoch, and no additional dispatch call or applied effect. Exercise explicit rejection and ambiguity as separate outcomes with no confirm. Count dispatch calls separately from applied effects. Separately use `ho-retry-same-key` step 11 for controller reopen and receipt replay and step 12 for exactly one applied effect.
- **Pending age.** Read legacy age after a handover write. Exercise the shared pending-entry helper from the fixture-only D5 defer case and through live consumption reconciliation. Reopen and read back the reset age.
- **Production logs.** Capture real server output from the refused confirm and subsequent sweep. Require exact values `lease_not_held` in the log `code` field and `handover_uncertain` in the log `rule` field, and verify last-change and refusal counter readback.

## Local vector gates

Use the same locally available fixture binaries as CI. Build the format-2 secondary from the pinned source at `7e40c52ca0e811e298ecc13864478b6ed42851e0`. For Slice 4 use the pinned format-3 source at `8a5cd96cbad2478d309cbda7bc40f8cc616a75a1`. The paths below point to existing local read-only source checkouts. On Windows use the applicable `.exe` paths and run only the configured slice legs. Set `wp` to the completed stage before running the vector script.

| Completed stage | Candidate Slice 4 passes | Pinned baseline passes |
|---|---:|---:|
| WP01 | 66 | 60 |
| WP02 | 67 | 60 |
| WP03 | 67 | 60 |
| WP04 | 73 | 60 |

```bash
set -e
: "${wp:?set wp to the WP stage being verified, e.g. wp=WP02}"
case "$wp" in
  WP01) candidate_passes=66 ;;
  WP02|WP03) candidate_passes=67 ;;
  WP04) candidate_passes=73 ;;
  *) printf 'Unknown WP stage: %s\n' "$wp" >&2; exit 2 ;;
esac

scratch=$(mktemp -d)
repo_root=$(pwd)
format2_src=/path/to/local/pinned-format2-source
format3_src=/path/to/local/pinned-format3-source
(cd "$format2_src" &&
  go build -o "$scratch/agent-bus-format2" ./cmd/agent-bus) || exit
(cd "$format3_src" &&
  go build -o "$scratch/agent-bus-format3" ./cmd/agent-bus) || exit
go build -tags contractclock -o "$scratch/agent-bus" ./cmd/agent-bus || exit

for slice in 1 4a 5; do
  go run ./internal/buildgate/vectorgate --logical-time \
    --bin "$scratch/agent-bus" --secondary-bin "$scratch/agent-bus-format2" \
    --select all-ci --require-zero-gaps "$repo_root/docs/design/slice-$slice-contracts" || exit
done

export AGENT_BUS_4C_BASE_BIN="$scratch/agent-bus-format3"
go test -count=1 -run '^TestMoves$' ./internal/contracttest/gates || exit
go run ./internal/buildgate/vectorgate \
  --bin "$AGENT_BUS_4C_BASE_BIN" --secondary-bin "$scratch/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  "$format3_src/docs/design/slice-4-contracts" > "$scratch/slice4-baseline.log" 2>&1
grep -Fx 'passed (60)' "$scratch/slice4-baseline.log"
go run ./internal/buildgate/vectorgate --logical-time \
  --bin "$scratch/agent-bus" --secondary-bin "$scratch/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  "$repo_root/docs/design/slice-4-contracts" > "$scratch/slice4.log" 2>&1 || exit
grep -Fx "passed ($candidate_passes)" "$scratch/slice4.log"
grep -Fx 'harness gaps (0)' "$scratch/slice4.log"
grep -Fx 'declared OS exclusions (0)' "$scratch/slice4.log"
```

At WP04 closeout, verify the split advance/confirm and sweep/readback at `ho-uncertain` steps 3–4, the matching alert in the existing current-lead inbox read, and CLI attempt recovery at step 9. After full activation inspect the trace for all seven new IDs, both paths in `seat-http-pipeline`, the one-based steps mapped to their zero-based trace pointers, explicit commit/restart evidence and exactly one applied provider effect. The production receiver trace is also required for the claim and acceptance gates. Retain the existing Slice 4a Windows exclusions and run the Slice 6 non-logical gate with its CI binaries and options at closeout. [CI workflow](../../.github/workflows/ci.yml)

## Measure the Go budget

Run the size gate on the baseline and after each WP. It counts physical product Go lines in its component roots, omits `*_test.go` and the gate's explicit excluded roots, and prints installed limits. Capture the baseline of 38,953 gated product lines at `927d0916` and the per-component rows in the plan.

```bash
set -e
go test -count=1 ./internal/buildgate -run '^TestSizeGate$' -v
git diff --numstat 927d0916 HEAD -- '*.go'
git diff --numstat HEAD -- '*.go'
git ls-files --others --exclude-standard -- '*.go'
```

Use the candidate worktree diff against `927d0916` as the final ledger once files are tracked (`git diff --numstat 927d0916 -- '*.go'`). Include any untracked Go additions by counting their lines exactly once. Classify product, `*_test.go` and fixture-only support by file; count fixture-only support in the test budget even when it builds into a helper binary. Apply the hard limits of 700 product, 1,300 test/support and 2,000 total to net growth in formatted physical Go lines from `927d0916`. Use the `TestSizeGate` line count for each class, including test and support Go files. Record gross added and deleted lines and net growth in the ledger. Exclude JSON, Markdown and goldens. Compare each gate measurement against its build cap. Platform starts at 1,901/1,910 with 2 product lines reserved. After the manager cut and analysis folds, the high estimates are 689 product, 1,300 test/support and 1,989 overall, leaving 11, 0 and 11 lines of headroom respectively.

As IC-04’s first step, run the end-to-end receiver restart trace above and measure the formatted implementation and harness lines, including the tagged attach-to-ledger bridge. Project the remaining work against every cap before allocating it. If trending over, reuse setup and move assertions to the leanest existing test layer that proves their behavior, preserving the required live checks and vector steps. Tell the lead before passing any cap and obtain a ruling if the projection still exceeds one.

Set every touched component's final cap to `min(build cap, floor(measured × 1.03 + 0.5))` using the final formatted product count. In the T023 ledger, require the configured integer reported by `TestSizeGate` to equal that value for every touched component. Re-run the gate and the full configured CI after recording the final ledger.
