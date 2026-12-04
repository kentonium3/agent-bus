# Quickstart · Slice 4d verification

Run offline from the repository root on Linux or macOS. Use the local toolchain, staged verified module cache, genuine format-2 executable at `7e40c52ca0e811e298ecc13864478b6ed42851e0` and 4c reopen's format-3 executable at `8a5cd96cbad2478d309cbda7bc40f8cc616a75a1`. Set `format2_bin` and `format3_bin` to those prebuilt inputs. Keep raw artifacts private. Never dump the process environment.

```bash
set -euo pipefail
: "${format2_bin:?set the pinned format-2 executable}"
: "${format3_bin:?set the pinned 4b format-3 executable}"
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
export AGENT_BUS_4C_BASE_BIN="$format3_bin"
work4d="$(mktemp -d)"
candidate="$work4d/agent-bus"
release="$work4d/agent-bus-release"
integration="$work4d/hosted-integration.test"
contracts=docs/design/slice-4-contracts

go build -mod=readonly -tags contractclock -o "$candidate" ./cmd/agent-bus
gate4d() {
  go run -mod=readonly ./internal/buildgate/vectorgate --logical-time \
    --bin "$candidate" --secondary-bin "$format2_bin" --select all-ci \
    --require-zero-gaps --require-zero-exclusions --trace-steps "$contracts"
}
```

## WP01 · Contract and early real-binary gate

Run `gate4d` on the existing 66-vector checkout first. Require 66 passes and zero failures, gaps and exclusions. Then publish D74, the schemas, the action and all five vector definitions. Keep existing vector objects unchanged. Regenerate and verify the pin files.

```bash
go run -mod=readonly ./cmd/contract-test validate "$contracts" | tee "$work4d/validate-dry-run.txt"
rg ' errors=0$' "$work4d/validate-dry-run.txt"
go test -mod=readonly ./internal/contracttest/validate -run '^TestHosted(CreateSchemas|SchemaClosure)$'
go test -mod=readonly ./internal/contracttest/gates -run '^TestFreezeRows$' -update-freeze-rows
go test -mod=readonly ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins
go test -mod=readonly -count=1 ./internal/contracttest/gates

early_status=0
gate4d | tee "$work4d/contract-first.txt" || early_status=$?
test "$early_status" -eq 1
rg -Fx 'passed (66)' "$work4d/contract-first.txt"
rg -Fx 'product failures (0)' "$work4d/contract-first.txt"
rg -Fx 'declared OS exclusions (0)' "$work4d/contract-first.txt"
rg -Fx 'harness gaps (5)' "$work4d/contract-first.txt"
awk '/^harness gaps / {gaps=1; next} /^product failures / {gaps=0} gaps && /^  / {print $1}' \
  "$work4d/contract-first.txt" | sort | diff -u <(printf '%s\n' \
  hc-hosted-create-closed-control hc-hosted-pairing-restore hc-hosted-transport-pairing \
  hc-launch-lookup-reopen hc-launch-lost-reply) -
```

The strict validate dry run must report zero errors before runner registration. At the early execution gate the five new `hosted_create_check` actions are pending harness gaps. If validation needs action recognition, WP01 owns the validator-only change in `internal/contracttest/validate/vars.go`. Any existing failure, missing switch/reopen prerequisite, wrong gap, or exclusion fails the checkpoint. WP01 stages the final CI count and tagged helper build in the existing Slice 4 job for the integrated train.

## WP02–WP04 · Focused checks

```bash
go mod verify
go list -mod=readonly -tags hostedintegration -deps ./internal/hostedtransport > "$work4d/transport-deps.txt"
go test -mod=readonly -count=1 -tags hostedintegration ./internal/hostedtransport
go test -mod=readonly -count=1 -tags hostedintegration ./internal/install -run '^(TestT3Pairing.*|TestRestore.*)$'
go test -mod=readonly -count=1 -tags hostedintegration ./internal/cli -run '^(TestHostedCreate.*|Test.*DispatchJournal.*)$'
```

WP02 checks auth, deadlines, loopback IP-literal discovery, provider eligibility and the pinned Effect codec with decimal-string IDs, including the projection Failure. Assert transport-owned typed errors and check their symbolic mappings in the WP04 CLI bridge. WP04 uses the same WP02-owned tagged `internal/hostedtransport/t3double` to verify journal compatibility, durable-write boundaries, original reservation ownership, non-blocking fence refusal, saved-request equality and both post-hook reopen outcomes. WP03 verifies owner and mode, UTC wall-clock expiry and restore/snapshot handling, including continued restore with an unsafe or corrupt pairing record. Use the independently confirmed checksum-database pins in [research](research.md#dependency-evidence). These focused tests supplement the managed vectors.

## WP05 · Integrated offline acceptance

Build the normal release, the logical-time candidate and the tagged test executable from the same implementation checkout. The managed action uses a fixed test name and passes the real candidate as the bus binary. `AGENT_BUS_4D_TEST_BIN` is a local runner input for the tagged executable. Keep `contractclock` for managed bus deadlines, UTC wall time for `expires_at` and monotonic I/O deadlines. The callback and the two install closures are installed only by `TestMain` in the tagged command test. For the closed-control vector, the managed test builds the ordinary `hostedintegration` command from the same checkout into its temp directory and passes its path to the case.

```bash
go build -mod=readonly -o "$release" ./cmd/agent-bus
go build -mod=readonly -tags contractclock -o "$candidate" ./cmd/agent-bus
go test -mod=readonly -c -tags hostedintegration,contractclock -o "$integration" ./cmd/agent-bus
export AGENT_BUS_4D_TEST_BIN="$integration" AGENT_BUS_4D_PRODUCT_BIN="$release"

run4d() {
  go run -mod=readonly ./cmd/contract-test run --logical-time \
    --cli "$candidate" --secondary-bin "$format2_bin" --only "$1" "$contracts"
}
run4d 'hc-hosted-transport-pairing'
run4d 'hc-hosted-pairing-restore'
run4d 'hc-launch-lost-reply,hc-launch-lookup-reopen'
run4d 'hc-hosted-create-closed-control,hc-hosted-preflight,hc-switch-disabled,hc-switch-refused,hc-switch-unsafe,hc-status-reopen,hc-seat-configure-reopen'
run4d 'seat-configure,seat-http-pipeline,start-attempt'
go run -mod=readonly ./cmd/contract-test validate "$contracts"
go test -mod=readonly -count=1 ./internal/contracttest/gates
go test -mod=readonly -count=1 -v ./internal/buildgate \
  -run '^(TestSizeGate|TestImportGraph|TestLinkedModules|TestEmbeddedContractImports|TestHostedIntegrationIsolation)$' \
  | tee "$work4d/buildgate.txt"
rg '^--- PASS: TestHostedIntegrationIsolation \(' "$work4d/buildgate.txt"
go test -mod=readonly -count=1 ./...

gate4d | tee "$work4d/final.txt"
rg -Fx 'passed (71)' "$work4d/final.txt"
rg -Fx 'product failures (0)' "$work4d/final.txt"
rg -Fx 'harness gaps (0)' "$work4d/final.txt"
rg -Fx 'declared OS exclusions (0)' "$work4d/final.txt"
for id in hc-hosted-create-closed-control hc-hosted-pairing-restore hc-hosted-transport-pairing \
  hc-launch-lost-reply hc-launch-lookup-reopen
do
  rg -F "  $id (" "$work4d/final.txt"
done
for step in {25..40}
do
  rg -Fx "step seat-http-pipeline /vectors/0/steps/$step passed" "$work4d/final.txt"
done
```

Require both providers' mandatory cases per new ID. Run one case where the hook returns after a confirmed create and one where it returns an uncertain outcome after T3 commits. Before reopening either hook-return case in a new CLI process, read back top-level `pending_reconciliation` and the `dispatching` marker. Exercise explicit attempt replay through `recovery.go` and reuse of the original retry key. Require observed recovery with the original command ID, thread ID and byte-identical launch before exact lookup. Require `hc-launch-lost-reply` thread counts of 0 → 1 after caller-ID publication, marker publication or a pre-commit drop, and 1 → 1 after a post-commit drop, a kill after valid reply or either post-commit hook return. Every recovered case ends with exactly one thread and zero messages.

**Layer assignment (lead size ruling round 3, 2026-12-04; analysis run 8 I8).** This supersedes the paragraph above where they conflict. WP04 T022's focused tests prove the full interruption, hook-return and replay matrix above and the full lookup and reopen matrix. The managed `hc-launch-lost-reply` vector, per provider, covers only a kill after valid reply (1 → 1) and one pre-commit drop (0 → 1), each reopened in a new CLI process via the attempt reference and via retry-key reuse, plus two concurrent reopens, ending with exactly one thread and zero messages. The managed `hc-launch-lookup-reopen` vector covers one lookup mismatch persisting `uncertain` after the logical-clock deadline, one changed-payload refusal with zero additional launches, and a changed-executable-identity reopen.

Representative coverage (lead ruling 2026-12-04, T022 acceptance amendment; analysis run 10 I15) supersedes "every"/"full" in this note where they conflict: T022 proves one interruption point per committed-thread transition and representative changed-input rows (environment, payload), with individual rows kept for the account/UID change, the three epoch-pin rows, the shared fence, terminal 426, the typed lookup miss and the transferred WP02 wire rows; the WP05 process rows above are unchanged.

In closed control, run CLI and authenticated raw HTTP start and resume against both the untagged release and the `contractclock` candidate for both providers. Require the existing refusal and zero fresh reservations, child launches and T3 calls. For each provider, require zero hosted writes from the ordinary tagged command and a successful create from the managed test executable on the same seeded fixture. Require `TestHostedIntegrationIsolation` to pass. It builds the ordinary `hostedintegration` command, verifies zero hook installation sites in its non-test source selection, and asserts its `go list -deps -tags hostedintegration ./cmd/agent-bus` graph excludes `t3double`. Retain the default and `contractclock` dependency exclusions. Measure CLI, install, product transport and the double separately with the recursive non-test Go count. Exclude the `t3double` subtree from product transport, give the double its own gate row and set each ceiling at measured size plus about 3%. Report product and test Go lines, counting the double once as test support, against the round-3 ceilings (lead ruling 2026-12-04): product at most 920, tests at most 1,460, overall at most 2,380 (step-3 ruling, 2026-12-04). Superseded by the final measured ruling (2026-12-04; analysis run 11 I13): product 914 within 920; tests and support and overall at the measured totals recorded in WP05's "Final measured size"; component build gates at min(cap, measured x 1.03). Report 71 active results, the existing parked IDs and zero additional create calls on changed inputs.

Before absence assertions, self-test the scanner and real collectors for stdout, stderr, logs, status, errors, the request log, runner evidence, vectors and each snapshot member. Plant four distinct values per channel in separate captures, one raw, one JSON-escaped, one URL-encoded and one base64. Require every individual plant to be detected. Then report absence as a boolean for each class under success and refusal. Never print captured bodies, private fixture values or canary encodings.

Require database and operator credential publication with a rejected unsafe or corrupt pairing entry. Verify safe removal where possible and symbolic pairing-step failure where an already rejected entry cannot be removed. In both cases verify fresh pairing is required before authenticated T3 I/O. After live restore, privately identify the old session with `t3 auth session list` against the same isolated base, revoke it with `t3 auth session revoke <session-id>`, and pair again. Local restore invalidation leaves that session valid on T3 until revocation or expiry, up to 30 days under the default lifetime. [Bearer lifetime](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/auth/SessionStore.ts#L492) · [Session list and revoke](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/cli/auth.ts#L328-L385)

## Kent's live run · after WPs, before accept

*Moved to Slice 4e (lead ruling 2026-12-04; analysis run 11 I16; kentonium3/agent-bus#139).* This section no longer gates 4d acceptance: 4d proves the hosted path offline through the five managed vectors (amended SC-004), and the live harness source and Kent's live run are 4e work. The procedure below is kept as the 4e starting point.

Wait for Kent's explicit live go in the session. In his private terminal, Kent starts disposable T3 stable v0.1.11 with the isolated `--base-dir`, loopback only, signs in to both personal provider accounts, and prepares a root project. Use an untagged real bus executable and build the tagged test executable without `contractclock` for this operator run. The harness privately prompts for the explicit T3 base, disposable project and model selections, then prompts separately for the code with echo disabled. Neither credentials nor code go in shell history, arguments, files shared with agents, terminal transcripts or reports.

```bash
go test -mod=readonly -c -tags hostedintegration -o "$integration" ./cmd/agent-bus
# Kent runs these privately against the same throwaway base.
t3 project add "$t3_workspace" --base-dir "$t3_base"
t3 pair --scope orchestration:read --scope orchestration:operate \
  --base-dir "$t3_base" --label 'agent-bus slice 4d live'
AGENT_BUS_4D_PRODUCT_BIN="$release" "$integration" \
  -test.run '^TestHostedLive$' -test.v -test.timeout 15m
```

The explicitly named live test requires a private local TTY and interactive confirmation of the isolated run. Kent pastes the fresh code directly into the harness. The planned test uses no initial message. For each provider, require the three kill/reopen cases, one exact thread per original reservation, zero messages and one changed-payload refusal with zero extra launch calls. Kent performs T3 inventory, deletion and revocation privately before the cleanup checkpoint. Keep only outcome symbols, counts and teardown confirmations. See the [live gate](plan.md#live-gate--c-002).
