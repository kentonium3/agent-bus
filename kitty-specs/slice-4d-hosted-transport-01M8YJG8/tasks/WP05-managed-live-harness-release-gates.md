---
work_package_id: WP05
title: Managed and live harness, release and size gates
dependencies:
- WP01
- WP02
- WP03
- WP04
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- NFR-001
- NFR-002
- C-001
- C-002
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-4d-hosted-transport
merge_target_branch: feat/slice-4d-hosted-transport
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4d-hosted-transport. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4d-hosted-transport unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4d-hosted-transport-01M8YJG8
base_commit: f3c057a3ee8b772bfca8a43d5670f9c7c869545d
created_at: '2026-12-04T06:19:57.104708+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
- T028
- T029
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/hosted_create.go
- internal/contracttest/run/hosted_create_test.go
- cmd/agent-bus/hosted_create_test.go
- cmd/agent-bus/hosted_live_test.go
- cmd/agent-bus/hosted_tty_linux_test.go
- cmd/agent-bus/hosted_tty_darwin_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/registry.go
- internal/contracttest/run/hosted.go
- internal/contracttest/run/hosted_create.go
- internal/contracttest/run/hosted_create_test.go
- cmd/agent-bus/hosted_create_test.go
- cmd/agent-bus/hosted_live_test.go
- cmd/agent-bus/hosted_tty_linux_test.go
- cmd/agent-bus/hosted_tty_darwin_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: Managed and live harness, release and size gates

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read the mission [specification](../spec.md), [plan](../plan.md), [data model](../data-model.md), [research](../research.md) and [quickstart](../quickstart.md).
Use WP01's D74 contract and five vector definitions, WP02's tagged T3 client and double, WP03's credential/restore adapters and WP04's owned hosted callback. The 19:03Z lead ruling sets the size and double limits, superseded by the round-3 ceilings in Size (lead size ruling round 3, 2026-12-04; analysis run 9 I13).

## Standing rules (binding for this WP)

- Implement only what the plan names. The size budget is a ceiling. Reuse existing fixtures, subprocess barriers, capture and symbolic subcase checks. Avoid speculative abstraction and keep one shared double from WP02, with one fault hook, one map and JSON literals. The double covers only the RPCs actually used and has no fault framework.
- The pairing Bearer token is owner-only and never appears in output, logs, status, errors or the request log. Test its absence and self-test the scanner and real collectors with independent canary plants (NFR-001).
- The live harness (`hosted_live_test.go`) is delivered and run only by the driver with the operator's explicit go at run time. The implementer never runs it, never pairs and never touches account credentials. Implementer verification uses synthetic offline exchange and restore fixtures only (C-002).
- Stay within the frontmatter's `owned_files`. Contract and freeze-row changes belong exclusively to WP01. WP01 runs `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows` and `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`, then re-runs both without the flags. Escalate a contract or CI mismatch to WP01.
- Run `gofmt` on owned Go files and check formatting before finishing. Use `kentonium3/agent-bus#N` in commit text. No bare `#N`.
- Never print the process environment. Allowlist test-process inputs. Keep secrets, secret paths, machine endpoints, tailnet names, IPs and absolute local paths out of evidence (C-003). Use only the pinned wire contract and preserve closed admission and C-004 deferrals.
- Under C-005, Codex implements and Sonnet reviews in at most two rounds per WP. Rank findings likely, plausible or rare. Apply likely findings and findings involving security or data loss. Preserve the independent post-plan and post-merge reviews and the lean slice-end audit.

## Objective

Execute all five D74 hosted vectors against a real bus binary and the separately tagged test executable, with exact reopen evidence and same-fixture controls.
Prove the release and ordinary tagged command stay closed and pass measured build gates. Give the driver the offline evidence required before operator-gated live delivery and acceptance.

## Context

WP01's contract-first gate intentionally showed 66 passes and five new gaps before runtime registration. The final managed gate requires 71 passes.
Only the tagged command test `TestMain` installs the nil-by-default hosted callback. It also injects the two install-side closures into the CLI bridge.
Use logical bus time for contract deadlines, UTC wall time for credentials and monotonic deadlines for transport and subprocess I/O.

## Detailed Subtasks

### Subtask T023: Register the managed action and install the test-only seam

**Files.** `internal/contracttest/run/{registry.go,hosted.go,hosted_create.go,hosted_create_test.go}` and `cmd/agent-bus/hosted_create_test.go` (FR-008, FR-009, C-001).

- Register `hosted_create_check` as one managed action, accepting exactly empty args. Select a fixed test and mandatory named subcases by the five admitted vector IDs. The vector input supplies no executable, path, credential, RPC name or arbitrary argument. Use Linux and macOS as in the existing Slice 4 CI matrix.
- From the managed runner, select the locally supplied tagged test executable via `AGENT_BUS_4D_TEST_BIN` and pass the real candidate as the bus binary. The ordinary release helper is `AGENT_BUS_4D_PRODUCT_BIN`. The subprocess selection is fixed and bounded. It can never run the live test.
- Reuse the existing runner lifecycle and symbolic evidence checks. Add runner tests for invalid action shape, unknown ID, unfulfilled mandatory subcases and successful fixed dispatch. Missing helper, wrong selection or missing evidence must fail closed and give a fixed symbolic diagnostic.
- Install the WP04 hook exactly once in the tagged command test `TestMain`. Adapt WP03's non-blocking shared `AcquireHostedFeature` and pairing loader using the two injected closures. The pairing loader runs while the shared fence is held and `install` → `cli` stays the dependency direction.
- Restrict harness code to tagged test files. Ordinary tagged source may contain a setter and bridge, with zero installation sites, and no release flag, route, command, environment switch or policy override.

### Subtask T024: Use genuine hosted reservations for exact replay

**Vectors.** `hc-launch-lost-reply`, `hc-launch-lookup-reopen` (FR-005–FR-008, SC-001).

- Provision the real bus and configure hosted Claude Code and Codex seats from the outset. With the isolated controller stopped, seed a consistent 4b starting reservation, join deadline and pending keyed receipt with `storage.Tx.ReservePending` and existing stopped-suite fixture tooling. Use the exact hosted start body with its empty-input SHA-256 placeholder, original retry key and operator principal. Restart the controller. Exercise `prepareSeatWrite` and the genuine authenticated owned receipt, and assert hosted digest and backend from the first invocation.
- For both providers, reopen after durable caller-ID publication and after the attempt `dispatching` marker. Use the double to drop before commit and after commit before reply. Kill and reap the CLI worker after valid reply. Include an ordinary hook return after confirmed create and another after uncertainty following T3 commit. Read back `pending_reconciliation` and `dispatching` before reopening those two completed invocations.
- Exercise a new CLI process through explicit attempt recovery in `recovery.go` and through original retry-key reuse. They must reopen the same attempt and re-enter the genuine hosted `seatWrite` hook. Observe the same command ID, thread ID and byte-identical launch before the independent exact lookup. Two concurrent reopens serialize and resolve the original thread. Require committed-thread counts of 0 → 1 after caller-ID publication, after marker publication and after a pre-commit drop. Require 1 → 1 after a post-commit drop, a kill after valid reply and confirmed or uncertain post-commit hook return. Every recovered case ends with exactly one thread and zero messages.
- Verify direct projection, the pinned RPC Failure miss and a projection with the wrong nested ID. On miss or mismatch, assert immediate symbolic uncertainty and advance the existing 4b join deadline with the logical clock to observe persisted `uncertain`. Preserve the original reservation, pending keyed receipt and deliveries, with zero readiness advance, releases or replacements.
- Use the changed-input controls for environment, normalized account/UID, provider instance, model and candidate payload. Require zero additional launch calls, even though the double accepts the same command ID. Reopen across a changed bus executable identity with the same launch account/UID and exact payload. Cover both legacy D63 forms and malformed/unsafe D74, with zero create on refused inputs.
- **Layer assignment (lead size ruling round 3, 2026-12-04; analysis run 6 I6).** This supersedes the bullets above where they conflict; see the plan's layer note under the managed-vector table. Here, looped over both providers: for `hc-launch-lost-reply`, a kill after valid reply (1 → 1) and one pre-commit drop (0 → 1), each reopened in a new CLI process via the attempt reference and via retry-key reuse, plus two concurrent reopens; for `hc-launch-lookup-reopen`, one mismatch persisting `uncertain` after the logical-clock deadline with reservation, receipt and deliveries preserved, one changed-payload refusal with zero additional launches, and a changed-executable-identity reopen. The remaining matrices are WP04 T022's. WP01 owns the matching amendment to these two vectors' notes in `hosted.json` and the pin regeneration (analysis run 7 I7); WP05 does not edit those files.

### Subtask T025: Verify the transport, the pairing lifecycle and the secret collectors

**Vectors.** `hc-hosted-transport-pairing`, `hc-hosted-pairing-restore` (FR-001–FR-004, FR-008, NFR-001, SC-002).

- Use WP02's double for base precedence, stale PID and failed origin fallback to dev, malformed descriptor, hostname/non-loopback/HTTPS/redirect refusals, code single-use and expiry, exact grant/type/expiry, upgrade 401 and 426 (on 426 assert exactly one protocol-2 upgrade request and zero retries on another version, scheme, host or address (analysis run 2 C3, 2026-12-04)), config success and stalled deadline, both providers and provider-selection refusals. Cover the typed create-only reply guard and keep a stalled possibly written launch uncertain.
- Generate distinct synthetic code and bearer canaries in memory, and authenticate successfully using the bearer as a positive control. Use the real collectors for stdout, stderr, each log class including the request log, CLI/HTTP status, errors, runner evidence, vectors and each snapshot member (database and manifest).
- Self-test every channel by planting raw, JSON-escaped, URL-encoded and base64 forms separately through its real collection/read path. Use distinct values or force escaping so representations are distinguishable. Reset the capture between plants, require detection of each individual plant and fail if any is missed.
- Then check clean captures for absence in success and refusal, including a synthetic upstream error echoing the canary. Scan private bytes before emitting evidence. Emit only channel/case, pass booleans and counts. Never print captured bodies, fixture values or canary encodings.
- Run actual snapshot and restore. Check that the restored suite refuses the old credential locally before authenticated T3 I/O while the same old credential remains valid on the double. Fresh exchange succeeds. Cover wrong-environment substitution, interruption at invalidation and at DB publication, and unsafe/corrupt pairing. Verify DB and fresh operator credential publication despite an already-rejected pairing entry. Verify safe leaf removal when possible or a fixed pairing-step failure when removal fails. The loader continues to refuse that entry.
- Moved from WP02 and WP03 (lead size ruling round 2, 2026-12-04): base precedence and selected-base exhaustion, exchange binding and expiry refusals, provider-selection refusals, and the shared 16 MiB message bound (as a row) come from WP02; the pairing interruption test (at invalidation and at DB publication) comes from WP03 as a row of `hc-hosted-pairing-restore`. Add them as rows, not new subcases. Measure before starting whether WP05 still fits its caps with them and report the number to the driver.

### Subtask T026: Prove the shipped and ordinary tagged paths stay closed

**Vector.** `hc-hosted-create-closed-control` (FR-009, C-001, C-004, SC-003).

- Use the same safe enabled disposable suite and double for both providers. Before seeding the owned reservation, exercise eligible start and resume via CLI and authenticated raw HTTP against a controller started from the `contractclock` candidate and one started from the untagged release. Require existing 4c symbols and zero fresh hosted reservations, child launches and T3 calls. Verify authenticated historical receipt replay separately.
- When selected for closed control, the managed test builds the ordinary command once from the same checkout with a bounded `go build -mod=readonly -tags hostedintegration -o <temp-binary> ./cmd/agent-bus` under the runner's existing offline Go settings. Pass the temporary executable's absolute path to both provider cases. For each provider use the same seeded genuine hosted reservation to require zero hosted writes from that command followed by a positive create through the integration test executable's callback. Keep the production policy false in all builds.
- Add `TestHostedIntegrationIsolation`. Build the ordinary tagged command and inspect selected non-test sources for zero hook installation sites. Verify selection of the sole tagged test installer in `TestMain` and check that `go list -mod=readonly -deps -tags hostedintegration ./cmd/agent-bus` excludes `t3double`. Inspect the release and `contractclock` graphs for exclusion of both the transport and WebSocket module. Require the verbose PASS line and the managed vector's same-fixture behavioral result. Keep the existing linked-module, import and embedded-contract checks.

- **Transferred receipt controls (WP04 step-3 cut, lead ruling 2026-12-04; analysis run 10 C4).** With the hook INSTALLED, add end-to-end rows for both providers in which an unowned receipt and a failed receipt reach the ownership check, and require zero creates, zero launches and zero T3 calls for each, alongside the existing nil-hook control on the ordinary tagged command and the same-fixture successful create. These rows are now the only proof of those two controls.

### Subtask T027: Measure and enforce component ceilings

**File.** `internal/buildgate/gates_test.go` (NFR-002).

- Measure CLI, install, tagged transport and tagged double using the existing recursive non-test Go count. Record product and test-support deltas separately. The 19:03Z lead ruling gives product code at most about 900 added Go lines, with 800 allocated by the plan across CLI, install and transport. Superseded (lead size ruling round 3, 2026-12-04; analysis run 9 I13): measure against the final ceilings of product 920 (target 900), tests 1,460 and overall 2,380 (raised to tests 1,460 and overall 2,380 by the WP04 step-3 ruling, 2026-12-04; analysis run 10 I13), with component gates at measured size plus about 3%.
- Give `internal/hostedtransport/t3double` its **own build-gate budget row** as test support, separate from the transport product ceiling. The existing recursive walker counts the tagged non-test double. Count it once under its own row and skip that subtree in the transport product row. Retain both in aggregate accounting.
- Set each of the four component ceilings from its measured size plus about 3%. Use the existing gate mechanism and avoid a second size framework.
- Allow the CLI-to-hosted-transport edge only in the tagged graph. Keep the transport and double free of internal imports and the double absent from all non-test command graphs. Preserve the existing release module set.

### Subtask T028: Run the integrated offline gate

Run the commands below from one integrated checkout, with WP01's definitions and the WP02–WP04 implementation present.
Require both mandatory provider cases per vector. Compare fingerprints, request identities, reservation identities and counts privately, then report symbolic outcomes only.
Retain the 66 old passes and the seven parked IDs: `ho-case-f`, `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, `st-i` and `sr-claim-paused`. The full logical-time gate requires 71 passes with no product failures, harness gaps or OS exclusions, plus D64 steps 25–40.
Keep offline results separate from C-002 evidence. Offline success leaves the live success criterion pending.

**Scope split (lead ruling 2026-12-04).** T029 moves to Slice 4e: the live harness source (no-echo TTY input, the live provider loop and the offline barrier rehearsal that only serves the live run) and Kent's live run. WP05 keeps T023-T028; the five managed vectors stay whole, for both providers, built on the shared fixture with one table per vector family. Tagged command tests and the mission tests ceiling rise by the measured remaining gap, hard cap +200 (mission tests at most 1,660, overall at most 2,580, product at most 920); the measured numbers are recorded below when the WP completes.

**Sanctioned cross-WP file (lead ruling 2026-12-04).** WP05 adds one new `hostedintegration`-tagged file in `internal/install` (at most 10 lines) that exposes the existing private restore hook to the T025 managed test, so the "after durable unlink" interruption is exercised exactly rather than approximated. The default and release builds are unchanged, and a build-graph assertion checks the default build does not contain it.

**Final measured size (lead ruling 2026-12-04, measured).** Accepted as measured after two implementers and an independent audit converged on the managed-fixture floor. Added Go lines against the merge base: product 914 (non-test `internal/cli`, `internal/install`, `internal/hostedtransport`; the double excluded) within the 920 ceiling; tests and test support 2,147 (including the 350-line double, the 10-line tag-only install hook, the extracted `internal/contracttest/fixture` package net of the code moved out of `internal/contracttest/run` and `cmd/agent-bus/dispatch_hosted_test.go`, and the 871-line tagged managed test); overall 3,061. These are the final 4d ceilings; build gates are set at min(cap, measured x 1.03).

**Implementers and sanctioned cross-WP edits.** Codex gpt-6.2-sol implemented the runner action, validation negatives and build gates; Claude Opus 5.5 implemented the final compression and completed the extraction (lead ruling 2026-12-04). Files outside WP05's owned set: new `internal/contracttest/fixture/` (controller start, readiness, authenticated HTTP, store root and hosted provisioning helpers moved from `internal/contracttest/run/{server,server_*,http,store}.go` and `cmd/agent-bus/dispatch_hosted_test.go`); `internal/contracttest/run/{server,http,store}.go` now delegate to it, with the runner's `_test.go` files unchanged; `internal/install/restore_hostedintegration.go` (tag-only hook); `internal/contracttest/run/hosted_test.go` (temporary skip removed); `internal/contracttest/validate/validate_test.go` (T002 negatives).

**Dropped check.** Restore contending on the shared fence and returning `busy` with the pairing leaf still present is uncovered end to end. The fence's redacted `busy` under contention is proven by `internal/install/hosted_feature_test.go`, and the coordinator's restore-contention handling by WP04's `restore-contention` row against a simulated fence.

**Final measured size after review fixes (lead ruling 2026-12-04).** Review cycle 1 fixes (B1, B2, N1-N3) added 73 lines and the bounded B2 capture-window fix added 5, so the tagged managed test is 949 lines. Final totals against the merge base: product 914; tests and test support 2,225; overall 3,139. Reviews: Claude Sonnet 5.5 approved the Codex gpt-6.2-sol parts in cycle 1; Codex gpt-6.2-astra rejected the Claude Opus 5.5 parts in cycles 1 and 2 and approved the bounded fix in a focused cycle 3 allowed by the lead for the secrecy finding. Known limits accepted by the reviewer: the T3 request log renders only integer counts, so it gets a reader-presence check instead of string plants; the proxy row cannot detect a regression to Go's loopback-exempt environment proxy, whose structural guard is the transport client's nil `Proxy`.

### Subtask T029: Driver-only live delivery and operator gate

**Authority.** The driver alone delivers and runs `hosted_live_test.go` with Kent's explicit go at run time. The Linux/macOS no-echo TTY helpers are in WP05's ownership; keep input private and restore echo on every exit, including cancellation. The implementer hands off the reusable offline create/reopen harness and never runs the live test, handles a live code, pairs to T3 or touches account credentials.

- After the offline gates and before acceptance, the driver obtains Kent's explicit go in the session. Kent starts disposable T3 stable v0.1.11 on the designated operator machine with the explicit isolated base, direct loopback and a disposable root project. Kent signs in privately to both personal provider accounts and obtains a fresh code with the two exact grants. Kent enters it himself via the no-echo TTY prompt. The live test requires private TTY and interactive confirmation. Worker args, IPC, environment and output carry no credentials. Workers reload the suite secret privately.
- Use an untagged bus and build the live tagged executable without `contractclock`. For each provider verify discovery, exchange and config, then create three fresh owned reservations at the plan's checkpoints: after durable caller-ID publication, after complete launch write before reply read, and after validated reply before exact lookup. At the middle barrier the parent proves commit by polling exact thread projection on a separate read-grant connection within a finite deadline, then kills and reaps the blocked child. The child harness installs WP02's write-before-read and WP04's reply-before-lookup checkpoints from its `TestMain` and blocks there after signalling the parent; the durable caller-ID barrier uses WP04's journal boundary. Exercise the same barrier handoff offline against the double in the managed `hc-launch-lost-reply` harness, so the live run uses it unchanged. Round 3 (lead size ruling round 3, 2026-12-04; analysis run 9 I11): run that offline barrier rehearsal as a separate tagged command test outside the `hc-launch-lost-reply` vector, inside the 280-line tagged share; all three operator-gated live checkpoints stay (analysis run 2 U2, 2026-12-04).
- Reopen through the same suite and attempt, confirm the original thread and zero messages/runs, and refuse a changed payload with zero extra launch writes. When doing the live restore check, Kent privately revokes the previous T3 session on the isolated base before pairing again. Local restore does not revoke the still-valid T3 session.
- Kent privately inventories and deletes the scoped test threads, verifies absence, revokes the test session and unused grant, stops disposable T3 and removes its base. Stop the test controller and remove the suite root after verification. Driver evidence includes only provider, checkpoint, symbolic outcome, match/dedup, counts and teardown booleans.
- The driver uses the command shapes in [Quickstart](../quickstart.md#kents-live-run--after-wps-before-accept): build with `go test -mod=readonly -c -tags hostedintegration -o "$integration" ./cmd/agent-bus` and select only `-test.run '^TestHostedLive$' -test.v -test.timeout 15m` on that binary after the authorized private setup. Leave acceptance pending until driver readback confirms SC-004 and teardown.

## Exact vector ids

- `hc-hosted-transport-pairing`
- `hc-hosted-pairing-restore`
- `hc-launch-lost-reply`
- `hc-launch-lookup-reopen`
- `hc-hosted-create-closed-control`

## Definition of Done

- All managed cases execute with both providers and required subcases, including post-hook confirmed and uncertain reopens, scanner self-test and same-fixture controls. Round 3 (lead size ruling round 3, 2026-12-04; analysis run 9 I10): the post-hook reopens and the other recovery-matrix rows are WP04 T022 evidence; the managed recovery vectors are complete with the process rows in the plan's layer note.
- The 71-vector gate, D64 steps and verbose isolation PASS are present. Component rows include the separately budgeted double and all measured ceilings pass.
- Implementer hands off an offline-only result to the driver. Final live acceptance requires driver-delivered harness, Kent's run-time go and symbolic teardown evidence under C-002.

## Acceptance commands

Bash commands for implementer offline acceptance. Supply the genuine format-2 binary at `7e40c52ca0e811e298ecc13864478b6ed42851e0` and pinned format-3 binary at `8a5cd96cbad2478d309cbda7bc40f8cc616a75a1`.
Retain raw artifacts privately. For T026, require the closed-control vector to report the existing refusals and zero fresh reservations, child launches and T3 calls on CLI and authenticated raw HTTP start/resume for both providers on both controllers. Require the managed test's ordinary tagged command to make zero hosted writes and its harness to create successfully on the same seeded fixture for each provider. Require this behavioral evidence alongside the isolation PASS below.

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
go test -mod=readonly -count=1 ./internal/contracttest/run
go test -mod=readonly -count=1 -v ./internal/buildgate \
  -run '^(TestSizeGate|TestImportGraph|TestLinkedModules|TestEmbeddedContractImports|TestHostedIntegrationIsolation)$' \
  | tee "$work4d/buildgate.txt"
rg '^--- PASS: TestHostedIntegrationIsolation \(' "$work4d/buildgate.txt"
go test -mod=readonly -count=1 ./...

go run -mod=readonly ./internal/buildgate/vectorgate --logical-time \
  --bin "$candidate" --secondary-bin "$format2_bin" --select all-ci \
  --require-zero-gaps --require-zero-exclusions --trace-steps "$contracts" | tee "$work4d/final.txt"
rg -Fx 'passed (71)' "$work4d/final.txt"
rg -Fx 'product failures (0)' "$work4d/final.txt"
rg -Fx 'harness gaps (0)' "$work4d/final.txt"
rg -Fx 'declared OS exclusions (0)' "$work4d/final.txt"
for id in hc-hosted-create-closed-control hc-hosted-pairing-restore hc-hosted-transport-pairing \
  hc-launch-lost-reply hc-launch-lookup-reopen
do
  rg -F "  $id (" "$work4d/final.txt"
done
for step in {25..40}; do
  rg -Fx "step seat-http-pipeline /vectors/0/steps/$step passed" "$work4d/final.txt"
done
```

## Size

Superseded (lead size ruling round 3, 2026-12-04): managed runner at most 65 (implementation plus tests), tagged command tests at most 280 including the live harness, shared validation and build-gate tests at most 55. One layer per behaviour: each managed vector asserts at most one end-to-end smoke row for behaviour WP04 already proves and never re-runs the WP04 matrix. The live run is one table or loop over both providers; closed controls are one table with one row per cell; no SC-004 or FR-009 assertion is dropped. Come back to the driver before crossing a share.

The plan allocates 45 Go lines to managed contract-runner test support, bringing the ungated runner to an illustrative 14,735 non-test lines. Tagged command tests, including driver-delivered live, have 130 lines. The contract validation and build gate tests share a 15-line allocation across WP01 and WP05.
Measure actual deltas, including the tagged non-test double as test support. Set each affected gate from measured size plus about 3%. The plan's mission allocation is 1,400 total Go lines, with 800 product and 600 test/harness. Product code has the lead's upper bound of about 900 lines. Superseded (lead size ruling round 3, 2026-12-04; analysis run 9 I13): product 920 (target 900), tests 1,460, overall 2,380 (raised to tests 1,460 and overall 2,380 by the WP04 step-3 ruling, 2026-12-04; analysis run 10 I13).

## Risks

- A test with no selected subcases can look green. Require executed mandatory case evidence and the same-fixture positive control.
- Post-hook settlement, a terminal fixture or an omitted persisted-state readback can bypass actual hosted replay. Inspect the genuine hosted intent, both persisted states, RPC ordering and counts.
- A single positive scanner plant can mask a missing encoding or collector. Require four separate detections per real channel before absence assertions.
- Build tags alone cannot prove reachability. Inspect ordinary and test source selections and check the graphs and runtime effects.
- A crash after the transport write is insufficient evidence of T3 commit. The driver needs the bounded exact-projection proof at that barrier.

## Reviewer Guidance

Trace each action to a fixed case on the real candidate, and audit the actual post-hook reopens, changed-input zero-write cases, restore readback and collectors. Round 3 (lead size ruling round 3, 2026-12-04; analysis run 9 I10): audit post-hook reopens and changed-input cases in WP04 T022's evidence and the managed recovery vectors against the plan's layer note.
Verify the dependency graphs and separate double budget row, the 71-vector and D64 evidence and the verbose isolation PASS. Check that driver/operator live evidence remains gated and symbolic.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4d-hosted-transport-01M8YJG8`, consolidating into `feat/slice-4d-hosted-transport` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane and let the workflow select the base.

Implementation command:

```bash
spec-kitty agent action implement WP05 --agent <name> --mission slice-4d-hosted-transport-01M8YJG8
```
