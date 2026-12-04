---
work_package_id: WP02
title: Discovery, pairing exchange and pinned WS RPC
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-007
- FR-008
- FR-009
- NFR-001
- NFR-002
- C-002
- C-001
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-4d-hosted-transport
merge_target_branch: feat/slice-4d-hosted-transport
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4d-hosted-transport. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4d-hosted-transport unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4d-hosted-transport-01M8YJG8
base_commit: 041e7d58c402c2b571f616f07fd4d471baecd6b4
created_at: '2026-12-04T03:40:00.846079+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/hostedtransport/
create_intent:
- internal/hostedtransport/discovery.go
- internal/hostedtransport/exchange.go
- internal/hostedtransport/rpc.go
- internal/hostedtransport/create.go
- internal/hostedtransport/hostedtransport_test.go
- internal/hostedtransport/t3double/double.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/hostedtransport/discovery.go
- internal/hostedtransport/exchange.go
- internal/hostedtransport/rpc.go
- internal/hostedtransport/create.go
- internal/hostedtransport/hostedtransport_test.go
- internal/hostedtransport/t3double/double.go
- go.mod
- go.sum
role: implementer
tags: []
tracker_refs: []
---

# WP02: Discovery, pairing exchange and pinned WS RPC

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md), [data-model.md](../data-model.md) and [quickstart.md](../quickstart.md). WP01 provides the frozen contract. Use the supplied evidence for T3 stable v0.1.11 at source pin `59651c1761f6c63e9b6056839067066968e6a406`, orchestration protocol 2, and the lead's 19:03Z scope ruling.

## Standing rules (binding for this WP)

- **Lean rule.** Implement only the plan's named transport behavior. Line budgets are ceilings. Use minimal typed structs and direct calls. Keep the double to the RPCs actually used, minimal JSON literals, one fault hook and one command-ID map. Omit speculative abstraction and a fault framework.
- **Owned files.** Stay within the transport and double files, `go.mod` and `go.sum` listed in the frontmatter. WP01 alone changes the contracts and freeze rows. The WP01 update commands are `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows` and `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`, followed by reruns without the update flags. Refer changes to WP01.
- **Secret rule (NFR-001, C-003).** The pairing Bearer token is owner-only. It never appears in output, logs, status, errors or the request log. Keep the code and token in memory only as needed in this package and assert absence with authenticated synthetic canaries and a scanner self-test. WP03 owns the protected disk record, and WP05 checks all real collection channels.
- Never print the process environment. Use isolated loopback fixtures, the staged verified module cache and the local toolchain. Keep private fixture values, paths, endpoint addresses, upstream payloads and error detail out of evidence. Pairing against live T3 and account access belong to the explicitly authorized operator run.
- Run `gofmt` on owned Go files before finishing and require empty `gofmt -l` output for them. Use `kentonium3/agent-bus#N` for issue references in commit text. Never use bare `#N`.
- Codex implements and Sonnet reviews in at most two rounds, with a lean slice-end audit (C-005). Rank findings likely, plausible or rare. Address likely findings and findings involving data loss or security.

## Objective

Deliver the tagged, test-reachable T3 client and shared loopback double. On WP01 alone, prove bound discovery, scoped exchange, bounded authenticated Effect RPC, exact provider selection, create-only wire encoding and exact projection handling for Claude Code and Codex.

## Context

- Tag all transport sources for `hostedintegration` on Linux/macOS. The standalone transport and the tagged non-test double import no other internal packages. WP04 translates transport-owned typed errors in its CLI bridge. WP05 installs the harness hook and enforces build-graph isolation.
- WP03 owns suite locks and record reads and writes. Keep shared safe-header validation and lifetime arithmetic in the transport. WP03 accepts the exchange and descriptor checks through its tagged integration boundary and remains independently testable atop WP01. Accept only the credential bound to the verified environment, and recheck that binding before authenticated I/O.
- Use no new command, flag, HTTP route, setting, hook installer or runtime policy override. Shipped `core.HostedLaunchAllowed()` remains false. The transport is create-only and 4e owns attach, readiness, resume, stop, lost-reply closeout and the seam flip. Hosted queueing stays off (FR-009, C-001, C-004).

## Detailed Subtasks

### Subtask T006: Pin the dependency and discover one bound environment

**Purpose**: Establish a reproducible tagged client and a verified local address before any credential use (FR-001, FR-009, C-001, C-003).

**Steps**:

1. Pin the direct module `github.com/coder/websocket v1.8.15` using the independently confirmed checksum-database entries in research. These are the two planned additions:

   ```text
   github.com/coder/websocket v1.8.15 h1:6B2JPeOGlpff2Uz6vOEH1Vzpi0iUz20A+lPVhPHtNUA=
   github.com/coder/websocket v1.8.15/go.mod h1:NX3SzP+inril6yawo5CQXx8+fk145lPDC6pumgx0mVg=
   ```

2. Review staged registry, advisory and dependency evidence per DIRECTIVE_051 and the dependency section of research. Check provenance, first-publication and update timing when supplied, incident-window overlap, license, transitive graph and build-path behavior. Record findings and dispositions for credential access, other network calls, execution and persistence. Identify any missing staged evidence. Keep module resolution offline.
3. Resolve exactly one base from explicit `--base-dir`, linked worktree `.t3`, `T3CODE_HOME` or the user's home `.t3`, in that order. Parse the nearest `.git` marker just far enough to identify a linked worktree and its local directory. Both failed runtime candidates under a selected base lead to discovery refusal.
4. Try `userdata/server-runtime.json` before `dev/server-runtime.json`. Require v1 runtime data, a positive PID with successful signal-zero or permission-denied liveness result, and a bounded successful `GET /.well-known/t3/environment` containing a nonempty top-level `environmentId`.
5. Validate a loopback HTTP origin with an IP literal. Reject hostnames, non-loopback addresses, HTTPS and redirects. Use a direct dial to the exact validated address, `Proxy: nil` and `CheckRedirect` returning `http.ErrUseLastResponse`. Reuse that client for descriptor, exchange and upgrade. Bound discovery at 2.5 seconds per candidate or the caller's earlier deadline. On exhaustion return a fixed typed error without the resolved path or value.

**Files**: `go.mod`, `go.sum`, `internal/hostedtransport/discovery.go`.

**Validation**: Exercise every base precedence outcome, selected-base exhaustion, valid user data, stale PID and failing origin with dev fallback, invalid runtime and descriptor shape, wrong nested identity, rejected origins and redirects. Verify credential-bearing I/O never starts on refused candidates.

### Subtask T007: Exchange once and validate credential binding and expiry

**Purpose**: Issue an in-memory scoped bearer on the verified origin and supply the checks the suite record uses (FR-002, NFR-001).

**Steps**:

1. Accept a 12-character pairing code from the pinned T3 alphabet on the integration path. Send it once in `subject_token` with form-encoded `POST /oauth/token` and the following fields. Omit `audience`. T3 owns single-use consumption and its five-minute default code lifetime. WP05 owns the no-echo TTY helpers and the driver delivers the live prompt.

   ```text
   grant_type=urn:ietf:params:oauth:grant-type:token-exchange
   subject_token_type=urn:t3:params:oauth:token-type:environment-bootstrap
   requested_token_type=urn:ietf:params:oauth:token-type:access_token
   scope=orchestration:read orchestration:operate
   ```

2. Require a successful body with safe nonempty `access_token`, access-token `issued_token_type`, literal `Bearer` `token_type`, a valid positive `expires_in` and exactly two unique returned grants. Normalize the grants to read then operate for suite publication. Use a five-second exchange cap or the caller's earlier deadline.
3. Use one safe-header validator for both exchanged and loaded bearers. Derive absolute UTC expiry conservatively from the exchange start wall time using overflow-checked lifetime arithmetic. The 30-day default describes T3 policy. Enforcement uses the actual returned lifetime. Check expiry against UTC wall time before each authenticated dial and RPC, including when the bus clock is logical.
4. Re-probe the descriptor before credential use and require the bound `environmentId`. Hand the verified binding and absolute expiry to WP03 for publication, which re-verifies the descriptor before commit. Return typed expiry or auth/grant refusal for `re_pair_required`, bad successful exchange body for `response_invalid`, and binding mismatch for `state_conflict`. WP04 owns the symbol translation and fixed “Re-pair with T3.” guidance.

**Files**: `internal/hostedtransport/exchange.go`, direct-client reuse from `discovery.go`.

**Validation**: Verify the exact form and no retry, successful scoped exchange, code reuse and expiry refusal, wrong/missing/duplicate scopes, wrong token types, nonpositive/overflowing expiry, unsafe bearer, and wrong-environment and expired-bearer refusal before authenticated dial or RPC.

### Subtask T008: Implement authenticated, deadline-bounded Effect RPC

**Purpose**: Keep auth on the validated address and classify wire outcomes accurately (FR-003, NFR-001, C-003).

**Steps**:

1. Upgrade with `GET /ws?orchestrationProtocol=2` using the Bearer `Authorization` header only. Disable compression and reuse the direct client. Distinguish upgrade 401 and 426 for the bridge's `re_pair_required` and `version_unsupported` results. Do not expose an upstream body or challenge. Never downgrade: after a 426 make no retry with another protocol version, scheme, host or address, and test that exactly one upgrade request was sent (P11 exception, Kent 2026-12-04).
2. Use one outstanding RPC at a time. Emit Effect JSON `Request` with `id`, `tag`, `payload` and `headers: []`. Use exclusively decimal-string `id` and correlate `Exit.requestId` to it. Read a tagged success value or failure cause. Leave WebSocket control framing to the library. Omit an Effect ping handler.
3. Apply one shared 16 MiB limit to HTTP response bodies and WS messages. Cap upgrade, config and projection at five seconds each and launch at 15 seconds, honoring earlier caller deadlines. Use real monotonic I/O deadlines. Send at most one launch per invocation and never resend implicitly.
5. Own the write-before-read checkpoint (analysis run 2 U2, 2026-12-04). In the `hostedintegration` non-test source define one package-level checkpoint callback, nil by default, invoked after the complete launch frame is written and before the reply is read. Only a tagged `_test.go` harness may install it. Release builds have no such symbol. Test it offline against the double: the callback fires once per launch, after the complete write and before any reply byte is read, and a nil callback changes nothing. Do not assume the double has committed when the callback fires; while the callback blocks, confirm the exact thread independently within a finite deadline, as T029 does (analysis run 3 I3, 2026-12-04).
4. Return transport-owned typed errors with fixed messages for refusal, recognized RPC failure, malformed/wrongly correlated replies, timeouts and disconnections. Preserve the write stage so WP04 can report `could_not_check` before create versus `outcome_unknown` with a fixed timeout reason after a possible launch write. Filter raw upstream bodies, URLs, headers, close reasons and underlying errors.

**Files**: `internal/hostedtransport/rpc.go`.

**Validation**: Check header-only auth, 401/426, successful matching Exit, malformed correlation and response, message bounds, earlier deadlines and transport caps, stalled config and stalled or dropped launch after possible write. Verify no duplicate writes and test actual typed errors.

### Subtask T009: Select the provider and encode create and exact lookup

**Purpose**: Keep the request deterministic for the durable coordinator and give it exact thread proof (FR-004, FR-005, FR-007, C-001, C-004).

**Steps**:

1. Send `server.getConfig({})` with read grant and require its environment readback to match the verified bound environment. Match Claude Code (`claude_code`) to `claudeAgent` and `codex` to `codex` using the precise requested `models[].slug`.
2. Establish eligibility using enabled, installed, status `ready` or `warning`, and availability absent or `available`. Require exactly one eligible match before inspecting auth. Require `auth.status == authenticated` and nonempty `instanceId` on selection. Supply enough typed distinction for WP04 to map missing driver/model to `not_found`, disabled-only match to `disabled`, unavailable or unhealthy and unknown auth to `could_not_check`, unauthenticated to `unauthenticated`, ambiguous to `state_conflict`, and malformed config to `response_invalid`. Refusals write zero launches.
3. Encode a stable typed payload with caller `commandId`, `threadId`, `projectId`, `title`, `modelSelection: {instanceId, model}`, `runtimeMode: "approval-required"`, `interactionMode: "default"` and `workspaceStrategy: {type: "root"}`. Omit `initialMessage`, `reuseExistingThread` and other optional fields. Let WP04 marshal, hash and persist the intent before write, then send exactly those payload bytes via the RPC envelope.
4. Require operate grant for `orchestration.launchThread`. Decode `threadId`, `projection` and `resumed`, require the caller's thread ID and reject any `sequence` member for create-only. Keep only used projection fields in memory.
5. Require read grant for `orchestration.getThreadProjection({threadId})`. Check the direct projection's nested `thread.id` against the supplied saved ID. Recognize the correlated missing-thread reply as `exit._tag: "Failure"` with cause `[{_tag: "Fail", error: {_tag: "OrchestrationV2GetThreadProjectionError", threadId, message}}]`, permitting its optional error `cause`. Suppress the upstream message and classify exact miss/mismatch for the bridge's `outcome_unknown` result. Keep the message/run fields needed for empty checks. WP04 owns replay order and reservation transitions.

**Files**: `internal/hostedtransport/create.go`.

**Validation**: Exercise both drivers, warning and omitted availability positives, disabled, error, unavailable, not installed, malformed config, wrong environment, ambiguity before auth and selected auth failures. Assert wire grants, exact serialized payload and omitted launch fields, accepted create-only reply, sequence/ID refusal, direct projection match, real Effect Failure miss and nested-ID mismatch.

### Subtask T010: Implement the shared tagged T3 double

**Purpose**: Give WP02, WP04 and WP05 one pinned wire fixture with trustworthy observations (FR-007, FR-008, FR-009, NFR-001, NFR-002).

**Steps**:

1. Provide one tagged non-test package at `internal/hostedtransport/t3double`. Implement only the descriptor, exchange, upgrade, config, launch and projection surfaces above. Use minimal valid config and projection JSON literals with empty message and run arrays.
2. Check exact two-grant exchange, header auth, protocol version and RPC-specific grants. Simulate one-use and expired codes with the fixture state needed for those checks. Keep all fixture operands private.
3. Use one command-ID map to model atomic commit of the thread and accepted receipt, and one `Fault func(stage)` hook for drop before commit, drop after commit, stall, wrong ID and miss. On repeated command ID return the original thread and `resumed: true`. The double accepts that replay regardless of changed request fields, letting WP04/WP05 prove bus-side request equality with zero additional launch calls.
4. Support assertions of call counts, comparison of launch payload bytes in the private test oracle and exact identity. Keep raw auth headers, bootstrap codes, bearers and raw request bodies out of request logs and public evidence. Keep direct projection and correlated Failure response shape faithful to the pin.

**Files**: `internal/hostedtransport/t3double/double.go`.

**Validation**: Exercise the double through the real tagged client, including distinct pre-commit and post-commit loss, dedup of the original command and direct lookup. Reuse it in WP04 and WP05. Ordinary tagged non-test command builds must never import it.

### Subtask T011: Prove the wire, redaction and build-graph boundaries

**Purpose**: Complete focused acceptance on WP01 and hand the shared fixture to its consumers (FR-003, FR-008, FR-009, NFR-001, NFR-002, C-003, C-005).

**Steps**:

1. Exercise the T006–T010 cases in the owned transport tests against the tagged double. Pair with a distinct in-memory synthetic code and bearer and require successful authentication before asserting absence.
2. Self-test the scanner on the actual capture/read path for the owned channels. Reset between four distinct raw, JSON-escaped, URL-encoded and base64 plants per channel and require each plant to be detected. Check clean captures from success and refusal, including an upstream error echoing the canary. Assert absence in output, logs and request log, returned errors and any result evidence. Status, vectors, runner evidence and real snapshot channels are covered by WP05's integrated scan. Fail by channel and case only.
3. Verify offline module integrity and import graphs. Report measured product Go lines separately from the tagged double and test files. Keep ceiling changes for WP05. Retain only symbolic results, counts and evidence booleans.
4. Hand off the stable payload and error stage contract to WP04 and the single shared double to WP05. Acceptance for this package must complete with WP02 on top of WP01 alone.

**Files**: `internal/hostedtransport/hostedtransport_test.go` and the owned transport and double sources.

**Validation**: Run the acceptance commands below. Ensure the tagged transport selects the dependency, and default and logical-clock shipped graphs exclude it and the transport.

## Exact vector ids

- `hc-hosted-transport-pairing` is the integrated transport case. WP05 runs it using WP02's real client and double. WP02 passes the focused equivalent on WP01 alone.
- `hc-launch-lost-reply` and `hc-launch-lookup-reopen` consume the double for commit/drop, dedup and exact lookup. `hc-hosted-pairing-restore` and `hc-hosted-create-closed-control` consume it for auth and same-fixture controls. WP05 runs all five managed vectors.

## Definition of Done

- Discovery binds one verified loopback environment. Exchange and RPCs honor binding, exact scopes, wall-clock bearer expiry and bounded I/O.
- Focused tests pass both provider selections and the pinned create-only and exact projection wire contracts. Typed errors retain enough stage detail to preserve an uncertain create.
- The double sticks to the pinned six surfaces and provides meaningful zero-additional-launch assertions. Authenticated synthetic canaries are absent and each scanner self-test plant is detected.
- Module verification, shipped dependency exclusions and owned formatting pass. Report measured Go lines by product and test support. Record T006–T011 through the task runtime.

## Acceptance commands

Run on Linux or macOS from the repository root with the staged dependencies. No vector runner is required at the WP02 checkpoint.

```bash
set -euo pipefail
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
work4d="$(mktemp -d)"

gofmt -w internal/hostedtransport
test -z "$(gofmt -l internal/hostedtransport)"
go mod verify

go list -mod=readonly -tags hostedintegration -deps ./internal/hostedtransport > "$work4d/transport-deps.txt"
rg -Fx 'github.com/coder/websocket' "$work4d/transport-deps.txt"
go test -mod=readonly -count=1 -tags hostedintegration ./internal/hostedtransport

go list -mod=readonly -deps ./cmd/agent-bus > "$work4d/release-deps.txt"
go list -mod=readonly -tags contractclock -deps ./cmd/agent-bus > "$work4d/contractclock-deps.txt"
go list -mod=readonly -tags hostedintegration -deps ./cmd/agent-bus > "$work4d/hostedintegration-deps.txt"
if rg -q '(/internal/hostedtransport(/|$)|^github\.com/coder/websocket(/|$))' \
  "$work4d/release-deps.txt" "$work4d/contractclock-deps.txt"; then
  exit 1
fi
if rg -q '/internal/hostedtransport/t3double(/|$)' "$work4d/hostedintegration-deps.txt"; then
  exit 1
fi
```

## Size

Ceilings from the plan are 475 added transport product Go lines and 20 added focused test Go lines, plus about 350 added Go lines for the tagged double as test support. The transport allocation is 125 for discovery/direct client, 80 for exchange/shared credential checks, 115 for upgrade/codec/bounds and 155 for config/create/projection/typed errors. Report the actual sizes. WP05 sets separate build-gate rows for product transport and the double based on measured size plus about 3%.

## Risks

- A redirect, proxy or fallback to another base can misdirect credentials. Verify one selected base, exact-address direct dial and environment checks at use and authenticated config readback.
- An Effect envelope mismatch or a retry after a write can mask a real committed create. Check string-ID correlation, typed Failure shape and the write stage separately from pre-create errors.
- A double that enforces request equality can hide a bus bug. Keep the map deduplicating on command ID only and retain the zero-additional-launch control.

## Reviewer Guidance

- Check the dependency pin and the staged provenance/advisory disposition. Inspect the tagged and shipped import graphs.
- Trace deadlines, grant checks, environment rebinding refusal and fixed typed error messages. Check unique eligibility before auth and both provider wire names.
- Inspect the exact create payload marshaling boundary and the direct projection Failure decoding. Verify the one-hook, one-map fixture and independent scanner plants, including the request log.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-4d-hosted-transport-01M8YJG8`. They consolidate into `feat/slice-4d-hosted-transport`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Let the workflow select the lane and base.

Implementation command:

```bash
spec-kitty agent action implement WP02 --agent <name> --mission slice-4d-hosted-transport-01M8YJG8
```
