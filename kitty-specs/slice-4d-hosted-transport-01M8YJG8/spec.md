# Mission Specification · Slice 4d hosted transport, create and recovery

**Mission** `slice-4d-hosted-transport-01M8YJG8`  
**Target branch** `feat/slice-4d-hosted-transport`  
**Created** 2026-12-03  
**Status** Draft  
**Input** Binding lead rulings of 2026-12-03 and [4c seam-flip work](../slice-4c-hosted-01M8XF22/research.md#seam-flip-work).

## Intent Summary

In the integration harness, Kent pairs one suite with its discovered T3 environment and verifies create-only dispatch for Claude Code and Codex. If T3 might have committed before the bus received its reply, the bus recovers the exact original thread or keeps the original reservation uncertain. The hosted launch seam stays **CLOSED** for shipped CLI and HTTP entry points.

The wire contract is T3 stable **v0.1.11**, pinned to source commit `59651c1761f6c63e9b6056839067066968e6a406` and orchestration protocol 2. The deployed binary exposes no build SHA. Its match to the pin rests on the reported version and release timing. [Pinned protocol](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/environment.ts#L13)

## User Scenarios & Testing

### Story 1 · Pair and create in the harness (P1)

Given an isolated suite and a live T3 runtime, when the operator supplies a fresh pairing code, the harness discovers the environment, pairs with the two grants, and creates one thread for the selected provider and model without starting a turn. Test both providers with a valid setup, then vary discovery inputs, pairing validity, protocol version, and provider eligibility. Each invalid case returns a symbolic refusal.

### Story 2 · Recover a create across interruption (P1)

Given an owned reservation, interrupt after caller identity is published, after T3 commits before its reply, and after the reply. Restart and verify exactly one thread with the saved identity. Repeat with concurrent identical replays. For changed target or payload, verify zero additional create calls. For an exact lookup miss or mismatched ID, verify the original reservation remains uncertain, pending deliveries are retained, and readiness and release decisions do not advance.

### Story 3 · Keep shipped hosted entry points closed (P1)

Given a safely enabled hosted suite, run fresh CLI and authenticated raw HTTP starts and resumes for both providers. The existing closed-policy refusal returns before a fresh reservation or child or T3 I/O. Re-run the existing 4c vectors unchanged. In the same test setup, a harness-only create reaches the T3 double as a positive control.

## Requirements

### Functional Requirements

| ID | Title | Requirement | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|
| FR-001 | Discover and bind T3 | Resolve the base in precedence order: explicit `--base-dir`, linked worktree `.t3`, `T3CODE_HOME`, then `~/.t3`. Try `userdata/server-runtime.json` before `dev/server-runtime.json` under that base. For each candidate, require a live PID and a successful origin probe, and bind the top-level `environmentId` from `GET /.well-known/t3/environment`. If neither candidate qualifies, return a symbolic refusal with no resolved path or value. | High | Open | [build] | no |
| FR-002 | Pair and protect the credential | Accept the operator's single-use 12-character code with a five-minute default lifetime through the integration-test path only. Kent obtains it with `t3 pair --scope orchestration:read --scope orchestration:operate`. Form-POST `/oauth/token` using `grant_type` for token exchange, the code as `subject_token`, environment-bootstrap as `subject_token_type`, access-token as `requested_token_type`, and both grants space-separated in `scope`. Omit `audience`. Verify the returned `scope` is exactly the two requested grants, `token_type` is `Bearer`, and `expires_in` is valid and positive (T3's default is 30 days). Use the returned lifetime to enforce expiry. Publish the bearer atomically as suite-local, owner-only secret material and use it only with its bound `environmentId`. An expired or refused pairing code or bearer returns the harness-only symbol `re_pair_required` with the fixed guidance “Re-pair with T3.” | High | Open | [build] | no |
| FR-003 | Use authenticated RPC | Upgrade with `GET /ws?orchestrationProtocol=2` and the bearer in the `Authorization` header. Return a symbolic protocol refusal on 426 and `re_pair_required` on 401. Bound each JSON-RPC call by a finite deadline. Demonstrate a successful call and a stalled call that reports timeout by its deadline without calling it a definite create failure. | High | Open | [build] | no |
| FR-004 | Select the configured provider | Call `server.getConfig` with `{}`. Eligible `providers[]` entries match the seat's `claude_code` or `codex` driver and requested `models[].slug`, are enabled and installed, have `status` `ready` or `warning`, and have `availability` absent or `available`. Require a unique eligible entry, then require `auth.status == authenticated` and route by its `instanceId`. Refuse symbolically before create when any selection check fails. Require `orchestration:read` for config and projection and `orchestration:operate` for launch. | High | Open | [build] | no |
| FR-005 | Create only | Send `orchestration.launchThread` with caller `commandId` and `threadId`, `projectId`, `title`, `modelSelection: {instanceId, model}`, `runtimeMode: "approval-required"`, `interactionMode: "default"`, and `workspaceStrategy: {type: "root"}`. Omit `initialMessage` and `reuseExistingThread`. Decode `{threadId, projection, resumed, sequence?}`. The create-only reply omits `sequence` and is accepted only if `threadId` equals the caller's ID. | High | Open | [build] | no |
| FR-006 | Recover the original create | Under the 4b attempt lock, run the hosted hook after `ownedReservation` and before the hosted `seatWrite` exits. `recovery.go` routes hosted replay back into that hook. Under the attempt and launch locks, validate the original reservation, approved local target and paired environment, reopen the original journal on retry, and atomically persist owner-only D74 **before** the first launch RPC. When D74 exists or the hook ran, return the hook's result in place of `settledStartReply` and `record("settled")`. Persist attempt state `pending_reconciliation` on hook entry and keep it for confirmed creates and uncertain outcomes, retaining D74 and the attempt's `dispatching` marker once published. If ownership or the hook is unavailable for D74, keep the attempt open and refuse without a create. Revalidate the saved environment and target fingerprint and compare the candidate `request_sha256` before retrying only the identical request with its original IDs. | High | Open | [build] | no |
| FR-007 | Verify the exact thread | After replay, call `orchestration.getThreadProjection({threadId})` for the persisted ID in the verified environment. Its direct projection must contain the same nested `thread.id`. A miss or mismatch leaves the original reservation uncertain, with zero replacement creates or releases. A match establishes thread identity only and confers no readiness, teardown or release authority. | High | Open | [build] | no |
| FR-008 | Freeze contracts and restore vectors | Add freeze row D74 for the v1 D63 journal amendment below, and add the suite-local pairing-record schema. Restore `hc-launch-lost-reply` and `hc-launch-lookup-reopen` against the production transport and recovery path. For both providers, exercise restart after durable writes, loss before and after T3 commit, concurrent identical replay, changed target and payload, exact projection and lookup miss. Reopen after the hook returns a confirmed create and after it returns an uncertain outcome following a possible commit. Assert the persisted open attempt reaches recovery and sends only the saved request, with no fresh create. Verify the four independent scanner plants per channel and successful database and operator restore with a bad pairing record per NFR-001. The double implements only the pinned v0.1.11 request and reply shapes in this spec, including command-ID deduplication and the direct projection. Vectors contain no credential values. | High | Open | [build] | no |
| FR-009 | Preserve closed admission | Keep `core.HostedLaunchAllowed()` false for both providers with no runtime override. Shipped CLI and HTTP paths keep existing 4c refusals before hosted I/O, with zero fresh hosted reservations or child or T3 calls. Authenticated historical receipt replay keeps its existing behavior. The new path is reachable only through tests or the live integration harness. | High | Open | [ratchet] | yes — use Story 3's same-fixture harness control |

#### D74 · D63 journal amendment

Add optional closed `hosted_create` to the version-1 launch-dispatch journal. When present it requires exactly `command_id`, `thread_id`, `environment_id`, `target_fingerprint`, and `request_sha256`. Verify that both original journal forms, with and without a terminal `target`, still reopen. D72 stays withdrawn. [Freeze ledger](../../docs/design/slice-1-contracts/freeze.md) · [D63 journal schema](../../docs/design/slice-4-contracts/schemas/local/launch-dispatch-journal.schema.json)

T3 deduplicates by `commandId` and returns `resumed: true` on an accepted create-only replay. The bus-local `request_sha256` is the request equality guard because T3 does not compare all request fields. It covers the provider instance and model in the create payload. D74 records `environment_id` separately. The target fingerprint covers only the normalized approved launch account/UID. A changed environment, fingerprint or digest refuses the retry and leaves the original reservation fenced. [Launch replay](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/orchestration-v2/ThreadLaunchService.ts#L1361) · [Atomic command receipt](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/orchestration-v2/EventSink.ts#L794)

#### Pinned wire evidence

| Surface | T3 v0.1.11 sources |
|---|---|
| Discovery | [Base precedence](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/cli/pair.ts#L277) · [Runtime checks](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/cli/pair.ts#L297) · [Environment endpoint](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/environmentHttp.ts#L586) · [Environment identity](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/environment.ts#L190) |
| Pairing | [Pairing CLI](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/cli/pair.ts#L481) · [Token endpoint](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/environmentHttp.ts#L607) · [Exchange and result schemas](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/auth.ts#L231) · [Session lifetime](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/auth/SessionStore.ts#L492) |
| Transport and configuration | [WebSocket upgrade](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/ws.ts#L3624) · [Config RPC](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/rpc.ts#L694) · [Provider configuration](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/server.ts#L274) · [RPC grants](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/auth/RpcAuthorization.ts#L62) |
| Create and projection | [Create request](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/orchestrationV2.ts#L3961) · [Create reply](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/orchestrationV2.ts#L3984) · [Projection request](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/packages/contracts/src/orchestrationV2.ts#L3998) · [Projection handler](https://github.com/pingdotgg/t3code/blob/59651c1761f6c63e9b6056839067066968e6a406/apps/server/src/ws.ts#L2159) |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|---|---|---|---|---|---|
| NFR-001 | Operator-bearer secret handling | Apply the operator bearer's owner-only storage, redaction, snapshot and restore rules to the T3 bearer. Self-test the scanner and collectors with four separate plants per channel: raw, JSON-escaped, URL-encoded and base64. Require every individual plant to be detected. With a distinct test secret that successfully authenticates, assert zero occurrences in stdout, stderr, logs, status, errors, the request log, runner evidence, vectors and snapshot artifacts (database and manifest). Exercise success and refusal. Restore must continue database and operator credential publication with an unsafe or corrupt pairing record that the loader rejects. A completed restore leaves the old T3 credential unusable by the bus and requires a fresh pairing. | Security | High | Open |
| NFR-002 | Component size gates | Measure touched components with the existing size gates. Set affected ceilings at measured size plus approximately 3% and pass those gates. | Maintainability | High | Open |

Suite provisioning writes the operator bearer atomically with mode 0600 and stores only its hash in the database. Request logs record operation, status, code and duration. Snapshots carry store data and a manifest, and restore publishes a fresh operator bearer. [Provisioning](../../internal/install/controller.go#L182) · [Request log](../../internal/api/observe.go#L14) · [Snapshot](../../internal/storage/migrate/snapshot.go#L50) · [Restore](../../internal/install/restore.go#L276)

### 2026-12-03 amendment · per lead rulings 2026-12-03 and post-plan review

- **FR-004** adds installation, health and availability gates to the original enabled driver/model selection. Eligibility and uniqueness precede the authentication check.
- **FR-006** replaces the original `dispatchSeat` replay-exit placement with the owned `seatWrite` hook and the hosted route from `recovery.go`. The second post-plan review (Claude Sonnet 5.5) identified likely fallthrough into settlement. `pending_reconciliation` keeps confirmed and uncertain hook results replayable in 4d.
- **D74 narrative** narrows the original account, executable, home and provider fingerprint to the launch account/UID under the 19:03Z ruling. D74's environment field and request digest cover environment and provider/model identity.
- **FR-008 and NFR-001** extend the original replay, redaction and restore checks with post-hook reopen in both outcomes, separate scanner plants in all four representations, and successful restore with a rejected pairing record.

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|---|---|---|---|---|---|
| C-001 | Closed seam and pinned scope | Use only the pinned v0.1.11 wire contract for the two hosted providers. Ship zero new CLI commands or HTTP routes, including operator probe or pairing commands. Every new path is exercised in 4d. Implement contract changes before behavior. | Scope | High | Open |
| C-002 | Live-run gate | Live acceptance requires Kent's explicit go at run time in the session. On Kent’s designated operator machine, use only a throwaway T3 v0.1.11 with an isolated `--base-dir`, loopback connectivity, and a throwaway bus suite root. Kent signs in to his personal Claude and Codex accounts, runs `t3 pair`, and enters the code directly in the harness. No agent sees or handles credentials. Keep the run short and create-only with zero messages. Record symbolic evidence, then delete the test threads, revoke the pairing and remove the throwaway T3 base. All other verification is offline. Cleartext transport is a recorded P11 exception (Kent, 2026-12-04): T3 loopback HTTP and WebSocket only, loopback IP literals, no proxy, no redirects followed, no downgrade; the T3 bearer follows NFR-001. | Security | High | Open |
| C-003 | Public evidence | Never print the process environment. Keep secrets, secret paths, absolute local paths, machine endpoints, tailnet names and IP addresses out of the public spec and evidence. | Security | High | Open |
| C-004 | Deferred scope | 4e owns attach, readiness, resume, stop, lost-reply closeout and the policy flip. Hosted queueing stays off. Defer `standing_seat_visibility` ([4c FR-002](../slice-4c-hosted-01M8XF22/spec.md#functional-requirements)), same-UID hardening (kentonium3/agent-bus#119, upstream drafts stay unfiled), terminal/Codex (kentonium3/agent-bus#118), worker A's platform identity fix (kentonium3/agent-bus#125), and delegated pairing approval with policy grants. D73's trust ruling stands. | Scope | High | Open |
| C-005 | Review scope | Codex implements and Sonnet reviews, with a two-round review cap and a lean slice-end audit. Rank findings likely, plausible or rare. Fold in likely findings and findings involving data loss or security. | Delivery | High | Open |

### Key Entities

- **Pairing record** holds one suite's protected T3 bearer, its environment binding, granted scopes and expiry.
- **Hosted create journal entry** binds a reservation to one caller command, one caller thread, the verified target and the original request digest.

## Success Criteria

- **SC-001**. Both providers pass authenticated create and interruption recovery. Each confirmed reservation resolves to exactly one thread with the original ID and zero messages. A lookup miss or mismatch preserves the uncertain reservation and its pending deliveries. — [build] · no-op passable: no
- **SC-002**. The credential used by the successful pairing control appears zero times in collected output, logs, status, errors, request logs or snapshots. The restored suite requires a fresh pairing. — [build] · no-op passable: no
- **SC-003**. All existing 4c vectors pass unchanged. Shipped start and resume produce zero new reservations and zero provider effects for both providers while the harness creates successfully in the same setup. — [ratchet] · no-op passable: yes, paired with the harness positive control
- **SC-004**. With Kent's run-time go, live acceptance demonstrates discovery, pairing, provider configuration and create for both providers, plus restart after caller-ID publication, after T3 commit before reply, and after reply. Each recovery yields one matching thread, the changed-payload case refuses, and teardown completes with symbolic evidence. Offline results leave this criterion pending. — [build] · no-op passable: no
  - *Amended (lead ruling 2026-12-04, scope split):* 4d proves the hosted path offline through the five managed vectors for both providers. The live harness source (no-echo TTY input, the live provider loop and the offline barrier rehearsal that only serves the live run) and Kent's live run move to Slice 4e, so SC-004 is satisfied in 4e, not 4d.

FR IDs — FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-009  
NFR IDs — NFR-001, NFR-002  
C IDs — C-001, C-002, C-003, C-004, C-005
