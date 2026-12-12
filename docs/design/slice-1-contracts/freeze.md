# Slice-1 freeze table

The table covers 17 MUST-CLOSE residuals, 11 of the 14 phase-3-open residuals
and 33 open slice-1 items. WP18 already resolved R-07, R-22 and R-37 in
`work-lead-rejoin-alert`. Each listed item is closed or retired at the freeze. Retirement
with a reason counts as frozen. Locations refer to this contract package unless
they name a later slice or an external record.

D68 records the Slice 1 wake-channel instructions formatting change.

## Freeze table

| Id | Status | Disposition | Location |
|---|---|---|---|
| R-01 | closed | Headless launch is deferred, and K-16 sets the OS-account trust boundary (FR-004). | surfaces.md "Identity operations" |
| R-02 | closed | A send carries its expected session and project. A retry under different membership is refused before recipient resolution. | surfaces.md "Messages"; `msg-send-membership-switch` |
| R-04 | closed | A muted replacement cannot confirm its channel and its predecessor's readiness ages out while refresh continues. | surfaces.md "The wake channel: agent-bus attach", vector `attach-muted-replacement` |
| R-05 | closed | An unauthenticated rejoin or attach restart replays a matching pending rotation first and keeps the same session. | surfaces.md Sessions and CLI Which bearer; cli-recovery.json rec-rejoin-rotation-lost and rec-attach-rotation-lost; local.bearer-store replaces_session |
| R-06 | closed | The non-deduplicating destination accepts the effect once, issues a failure receipt and applies the effect once. | surfaces.md "Work", vector `work-destination-no-dedup` |
| R-08 | closed | `install configure` refuses an operator bearer whose provisioning tuple differs from the bearer store before any write. | surfaces.md "Local operations" (Provisioning tuple) and vector `cl-install-tuple` |
| R-10 | closed | The replay contract uses the retained nonce. Nullable `local.channel_nonce` cannot prove the nonce was retained. | surfaces.md CLI Attempts; local.attempt local.channel_nonce; cli-recovery.json rec-ack-nonce-lost |
| R-11 | closed | A stalled delivery can finish as `failed` with `recovered_result` evidence carrying the destination's failure receipt. | surfaces.md "Work" (`work.finish`), vector `work-destination-no-dedup` |
| R-13 | closed | The CLI runs the displayed menu command verbatim. | vector `cli-join-menu-verbatim` |
| R-15 | closed | A reply to a work request is refused with the `agent-bus work finish` command. OI-54 covers the same rule. | OI-54; `msg-reply-work` |
| R-16 | closed | closed externally (private design record) | outside this repository (audit document) |
| R-17 | closed | Sending to `role:operator` requests an explicit human handoff and writes nothing. | surfaces.md "Messages"; `msg-operator-handoff` |
| R-19 | closed | A stale answer returns the exact read command before asking for acknowledgement. | surfaces.md "Join flow", vector `join-stale-awaiting-ack` |
| R-20 | closed | The lost acknowledgement and its replay keep the nonce out of stderr and use the same attempt. | surfaces.md CLI Attempts; local.attempt local.channel_nonce; cli-recovery.json rec-ack-nonce-lost |
| R-21 | closed | A successful nonce comparison confirms only the comparing process. Every reconnect requires a fresh comparison. | surfaces.md "The wake channel: agent-bus attach", vector `attach-wrong-nonce` |
| R-24 | closed | K-16 sets the OS-account trust boundary (FR-004). | surfaces.md "Identity operations" |
| R-25 | closed | The CLI refuses a provisioning tuple that conflicts with the existing bearer store before any write. | surfaces.md "Local operations" (Provisioning tuple) and vector `cl-install-tuple` |
| R-26 | closed | Replay uses the retained issuance path or registration file and promotes the committed secret. | surfaces.md CLI Attempts; local.attempt local.secret_out, registration_secret_file and registration_secret_sha256; cli-recovery.json rec-issue-lost and rec-register-lost |
| R-28 | closed | A wrong nonce is discarded and leaves no readiness observation even when acknowledgement mints a session. | vector `attach-wrong-nonce` |
| R-29 | closed | The finish CLI accepts the effect key, and the retry vector uses the job reference issued by the destination. | surfaces.md "CLI" row `agent-bus work finish`, vector `work-reconcile-destination` |
| R-30 | closed | Confirmed removal requires the preceding preview digest; replay keeps it. | surfaces.md Sessions and CLI Destructive commands; session.json ses-remove and ses-remove-preview-bound; cli.json cli-replay-not-ok; schemas/http/session.remove.request.schema.json |
| R-31 | closed | Acknowledgement results use the standard `{kind,target,result}` effects form. | `op.message.ack.response`, `cli.message.ack.response`; `msg-send-read-ack` |
| R-32 | closed | The original lost send and its replay exclude the retry key from stderr; the unkeyed read excludes its supplied path. | cli.json cli-lost-reply and cli-root-not-found; schemas/vector.schema.json label and stderr_assert |
| R-33 | closed | A conflicting operator bearer cannot replace an existing provisioning tuple. | surfaces.md "Local operations" (Provisioning tuple) and vector `cl-install-tuple` |
| R-35 | closed | A repeated join returns the saved continuity result, then reads using the promoted bearer. | surfaces.md Sessions and CLI Which bearer; cli-recovery.json rec-rejoin-rotation-lost and rec-attach-rotation-lost |
| R-36 | closed | A nonparty delivery view contains receipt metadata. Evidence and its notes are absent, including from authorized handover reconcile results and receipt replay under D75. | surfaces.md "Messages"; `msg-delivery-nonparty-evidence` |
| R-38 | closed | Request-time expiry applies the whole lease transition in one transaction: session gone, held claims stalled. | surfaces.md “Expiry, rules and timing”; vector st-request-expiry |
| R-40 | closed | Before acknowledgement, the vector checks the exact renewed deadline key and the absence of the old key. | vector st-b |
| OI-1 | closed | Session status returns the stored notification observation's exact server receipt time. | vector `attach-last-notified` |
| OI-5 | closed | The deadline-index key part equals the captured deadline in Unix milliseconds. | surfaces.md “Stored records”; vectors st-b, st-e, st-g, st-c1, st-request-expiry |
| OI-19 | closed | The harness clock base is monotonic. `offset_seconds` may go back. | README.md "The harness" (Harness clock) and "Timing" |
| OI-20 | closed | A crash may leave recorded or sent; replay resolves either. | surfaces.md CLI Attempts; local.attempt state; cli.json cli-kill-after-send |
| OI-22 | closed | Attach reports readiness immediately after confirmation and then at the observation interval. | surfaces.md "The wake channel: agent-bus attach", vector `attach-readiness-timing` |
| OI-27 | closed | Check bearer kind first, then return `session_expired` or `not_member` on session routes only. | surfaces.md "The request pipeline"; vectors `hc-bearer-kind-gone`, `hc-bearer-kind-left` |
| OI-29 | closed | A fresh key and different prospective hash on a pending same-scope intent return `state_conflict` with `data.intent`. | vector `join-pending-hash-conflict` |
| OI-31 | closed | Successful mint consumes the approval and a failed slot check leaves it approved. | vector `join-approval-kept-on-slot-failure` |
| OI-32 | closed | Live-session exclusivity is keyed by (agent, conversation) and `install configure` mints the reference locally (F4). | vector `join-conversation-per-agent` |
| OI-36 | closed | Equal deadlines order session_lease, retirement, not_begun, delivery_stalled, then handover_uncertain under D75. Other rules retain their relative order. Break ties within a rule by subject ID. | surfaces.md “Expiry, rules and timing” |
| OI-37 | closed | `waiting_since` restarts on each return to `available`. | surfaces.md "Roster", vector `roster-available` |
| OI-38 | closed | The session's `last_notified_at` equals the stored notification observation's `received_at`. | vector `attach-last-notified` |
| OI-39 | closed | The schema caps both intervals at 3600 seconds and the readiness report uses the observation interval independently of refresh. | common.schema.json `$defs.expiry`, vector `attach-readiness-timing` |
| OI-42 | closed | One request byte keeps the attempt unknown; retry performs the first commit. | surfaces.md CLI Attempts; cli.json cli-partial-write; schemas/vector.schema.json partial_write |
| OI-43 | closed | A write uses the configured response deadline and a long poll adds its wait; a read timeout is bus_unreachable. | surfaces.md CLI Connection; cli.json cli-response-deadline and cli-long-poll-deadline; local.client-config response_timeout_seconds |
| OI-44 | closed | The literal `example` infix is reserved for vector placeholders and never minted by a conforming implementation. | README.md "Variables" |
| OI-45 | closed | Refuse a duplicate array item as `request_invalid` with the second occurrence's pointer and reason `duplicate_item`. | surfaces.md "The request pipeline"; vector `hc-duplicate-item` |
| OI-46 | closed | Check POST media type after method and before body; refuse with `request_invalid` and reason `content_type`. | surfaces.md "Transport", "The request pipeline"; vector `hc-content-type` |
| OI-47 | retired | Help writes human-readable text even with --json and has no schema (F12, FR-019). | CLI help, outside the envelope contract |
| OI-48 | closed | A hash belonging to a different credential returns `state_conflict` and the existing mapping remains intact. | vectors `id-hash-taken`, `join-hash-taken` |
| OI-50 | retired | Counters belong to slice 5. Slice 1 writes no status/counters record. | slice 5 |
| OI-51 | closed | The message intent digest equals its keyed write reservation's digest and is null on rule-created messages. | schema store.messaging.messages:1; vector st-a1 |
| OI-52 | retired | Slice 2 handles machine binding and the grant ceiling with `identity configure`. K-16 defines the slice-1 boundary. | slice 2 |
| OI-53 | closed | The lead re-reads the roster and assignment rechecks project, grant, lead, capacity and readiness, with an override for readiness alone. | surfaces.md "Work" and "Roster", vector `work-assign-override-ineligible` |
| OI-54 | closed | A reply to a work request is refused with the `agent-bus work finish` command. | `message.reply` in surfaces.md "Messages"; `msg-reply-work` |
| OI-55 | retired | A sender who loses its local record asks the recipient. Sent-history read is deferred. | `message.send` in surfaces.md "Messages"; later slice |
| OI-56 | closed | A strict reopen-time bound is the phase-4 load test's pass criterion. | contract-tests.md “Strict reopen of the store at server start” |
| OI-57 | retired | Outside the contract scope. | outside this repository |
| OI-58 | closed | After the worker leaves, the lead can still read the full reply through its acknowledged delivery. | surfaces.md "Messages"; `msg-reply-after-leave` |
| OI-60 | closed | K-16 sets the OS-account trust boundary (FR-004). | surfaces.md "Identity operations" |
| OI-61 | closed | K-17 (FR-005) uses one effective deadline, max(lease deadline, ready + one session lease), for every session not yet gone at startup. | surfaces.md “Expiry, rules and timing”; vectors lx-restart-floor, lx-restart-floor-live, st-c1 |
| OI-62 | closed | A pending delivery that was never begun is cancelled without force and withdrawn with no external effect. | surfaces.md "Work" (`work.cancel`), vectors `work-cancel-pending` and `work-cancel-begun` |
| OI-63 | closed | K-19 (FR-007) uses the provider floor in `install configure` (WP04), the assignment override (WP08) and readiness after nonce confirmation (WP03). Phase 4 measures the real floor. | surfaces.md "Local operations" (Provider floor) and vector `cl-provider-floor` |

## Applied change requests

| Change request | Target (owner) | Result | Reason |
|---|---|---|---|
| CR-WP01-1 | README.md Layout (WP14) | applied | Counted 37 catalogue codes. |
| CR-WP02-1 | surfaces.md Transport (WP09) | applied by owner WP09 | Removed moved routes and the launch proof bullet. |
| CR-WP02-2 | surfaces.md Retry keys (WP09) | applied by owner WP09 | Removed launcher scope and launch-specific reservation and replay rules. |
| CR-WP02-3 | surfaces.md The request pipeline (WP09) | applied by owner WP09 | Uses launch-free request examples. |
| CR-WP02-4 | surfaces.md CLI (WP05) | applied by owner WP05 | Removed both deferred operations from the no-command paragraph. |
| CR-WP02-5 | surfaces.md Join flow (WP06) | applied by owner WP06 | Replaced launch redemption and mint guards with the unsupported refusal. |
| CR-WP02-6 | surfaces.md Stored records (WP10) | applied by owner WP10 | Removed the deferred operation from the hash example and kept the store seam. |
| CR-WP02-7 | README.md harness and fixture sections (WP01) | applied by owner WP01 | Replaced launch-only setups and actions with the per-conversation harness. |
| CR-WP03-2 | README.md provider actions (WP14) | applied | Specified restart mode, confirmation notifications and binding availability. |
| CR-WP05-1 | surfaces.md The wake channel (WP03) | applied by owner WP03 | Reconnect points to the Sessions rotation recovery rule. |
| CR-WP05-2 | README.md Matching an expectation (WP14) | applied | Elapsed minimum also applies to CLI completion. |
| CR-WP05-4 | vectors/cli-recovery.json (WP05) | applied | The install step now names the merged install response schema. |
| CR-WP06-1 | surfaces.md CLI (WP05) | applied at freeze review | Slice 1 sends the launch id alone to reach the server refusal. |
| CR-WP07-1 | vectors/store.json st-b (WP10) | applied by owner WP10 | Effect uses kind, target and result with the target binding. |
| CR-WP07-2 | vectors/store.json st-c1 (WP10) | applied by owner WP10 | The operator's nonparty delivery view omits evidence. |
| CR-WP07-3 | surfaces.md Contents (WP14) | applied | Rebuilt the contents after removing the deferred section. |
| CR-WP08-1 | surfaces.md Not in slice 1 (WP02) | applied | Defers cooperative cancellation of begun work. |
| CR-WP10-1 | data-model.md Record families (WP14) | applied | Counters are deferred to slice 5. |
| CR-WP14-1 | vectors/cli.json (WP05) | applied | Exercises a valid replay envelope with the uncovered shared CLI code `could_not_check`. |

## Harness limits

The freeze review found 54 pending vectors even with a managed target.
Phase 4 needs the actions below before it can claim conformance for the
affected behaviour, including the security and attach paths.

| Limit | Handling | Owner |
|---|---|---|
| No fake provider program or attach lifecycle | Implement provider version and channel modes, MCP startup, menu and instruction checks, notification assertions and `attach_restart`. This covers all nine `attach-*` vectors, `cl-provider-floor`, `cl-install-conversation` and `rec-attach-rotation-lost`. | phase-4 harness |
| No relay or proxy | Implement relay response, fault and count actions, relay-triggered interruption, and the CONNECT proxy assertions. The review counted 24 vectors, including `cli-bearer-bound`, `cli-insecure-endpoint` and `cli-proxy`. | phase-4 harness |
| No stopped-store access | Implement bbolt inspection and fixture writes for `store` and `store_write`. The review counted 12 store-inspection vectors. | phase-4 harness |
| No sweep, crash or destination controls | Implement `rule_sweep_hold`, `fault_injector`, `reboot_client`, `attempt_files_assert`, `provider_handover` and `provider_assert`. | phase-4 harness |
| No retained-nonce comparison | Compare the retained nonce with the original notification during acknowledgement replay. | phase-4 harness |
| No confirmation-file inspection | Check the channel confirmation file after acknowledgement replay. | phase-4 harness |
| Shared bearer-store concurrency | Run concurrent continuity rejoins from separate processes under one OS account and verify both replacement bearers persist and work. | phase-4 harness |

## Deferred review findings

| Finding | Disposition | Tracking |
| --- | --- | --- |
| Post-merge review C17: `validate` accepts `replayed: false`, `retry_after_seconds` on a non-`busy` envelope, and either 200 or 201 for an `ok` route | Resolved by slice-1-harness WP07. The envelope schema requires `replayed` to be `true` when present and allows `retry_after_seconds` only with `busy`. Validation checks each `ok` HTTP step against its operation's single Transport-table success status. WP07 required no frozen vector fixes. | https://github.com/kentonium3/agent-bus/issues/4 |

## Phase-4 contract changes (slice-1-harness)

This section records the slice-1-harness contract changes and freeze-note dispositions with their reasons.

| Item | Change | Location | Reason |
| --- | --- | --- | --- |
| C15 | Commit the frozen vector ID list and test for missing or unlisted IDs. The list is test data outside the contract package. | `internal/contracttest/gates/testdata/frozen-vector-ids.txt` | Validation alone accepted a vector removed together with its index row. |
| C17 | Tighten the envelope schema and check each operation's single success HTTP status (WP07). | `schemas/envelope.schema.json`, `validate` | agent-bus#4 recorded gaps in envelope and HTTP status validation. |
| Harness arguments | WP04 adds optional `channel_nonce` to `read_attempt` and defines `channel_candidate_assert`. WP08 documents both, including the `absent: true` form. WP04 uses both in `rec-ack-nonce-lost`. | `schemas/vector.schema.json`, `README.md` | Cover the retained-nonce comparison and confirmation-file inspection listed under Harness limits. |
| N2 | Name `menu.choice` as the only variable exempt from the minted-value check. | `README.md`, Variables | The join-menu command can echo caller-supplied values. |
| N3 | Document that `fake_provider_assert` checks the most recently started provider. | `README.md`, Harness actions | `cl-install-conversation` checks each provider immediately after starting it. |
| N5 | Replace the precheck wording in the `cli-join-launch-id-unsupported` note. | `vectors/cli-join.json` | The CLI sends `launch_id` without `launch_proof` and passes through the server's refusal. |
| Post-merge finding #4 | Add optional `connections` to `relay_assert` and assert zero accepted connections in `cli-bearer-bound`. | `schemas/vector.schema.json`, `README.md`, `vectors/cli.json` | Zero decoded HTTP requests alone cannot prove the CLI refused before connecting. Lead approval, 2026-11-29. |
| Post-merge finding N4 | Reject unknown `relay_assert` arguments. | `schemas/vector.schema.json`, runner `relay_assert` | An unknown argument silently skipped the connection count check. Lead approval, 2026-11-29. |
| OI-57 | OI-57 asked for the Directive 6 token-cost estimate to be recalculated (review notes D6-L-16 and XV-26). It concerns the design audit's cost figures, not any schema, vector or surface, so it is outside the contract package. The recalculation is owed against measured behaviour, and is carried to slice 1's measured-size and cost recalibration (done criterion 4). | Freeze table | Lead ruling, 2026-11-29. |

WP04 strengthens `rec-ack-nonce-lost` in `vectors/cli-recovery.json` (lead approval,
2026-11-29). `read_attempt` compares the retained nonce. `channel_candidate_assert`
checks that the candidate file is absent before acknowledgement replay and holds
the retained nonce with owner-only permissions after replay. These checks cover
the two harness limits above.

## Notes for the freeze review

- Confirm the fixture provider floor of `1.0.0` in Local operations and `cl-provider-floor`. The phase-4 conformance run establishes the real-provider floor.
- Decide whether live-session confirmation via `agent-bus attach --conversation C --channel-nonce N` needs a positive harness vector before phase 4.
- Decide whether to retain the reserved `seat_paused` and `handover_uncertain` values, delivery and obligation `handover` members, session and envelope `seat` members and Transport `wake` grant.
- Confirm the `status/counters` Slice 1 cell reads `no (slice 5)`.
- Confirm that the list of deferred features specifies cooperative cancellation of begun work.
- Confirm the rebuilt Contents omit Handover and the catalogue count is 37.
- Decide whether the restart floor `session_lease_floor` should be stored or computed.
- Confirm that read timeouts return `bus_unreachable`, the long-poll margin equals `response_timeout_seconds`, and an already retired session returns `unchanged` before digest comparison.
- Confirm R-19 returns the read command, R-17 returns `choice_required` with the operator as approver and R-02 uses `not_member`.
- Confirm that “not held” means still `pending` and that the OI-46 media type check precedes size and authentication.

## Phase-4 contract changes (slice-1-walking-skeleton)

| Change request | Target | Result | Reason |
|---|---|---|---|
| CR-1 | Join flow and three join vectors | Live-session conflicts include a leave command for the requested conversation. | Give callers the exact way to leave the existing session. |
| CR-2 | What a refusal writes | Due lease and retirement transitions include the alerts their claim stalls raise. | Keep the entire transition in the refusal transaction. |
| CR-3 | Policy cache | Option (a) stores expiry policy per conversation and logs a fallback to the state-machine defaults. Follow-up: kentonium3/agent-bus#10. | A replacement attach process needs timers before it can read current policy. |
| CR-4 | Roster idle time | Keep `idle_since` in memory and reset it at restart. | The frozen session record has no durable idle timestamp. |
| CR-5 | Identity vectors and index | `id-register-other-bearer` asserts the opaque 401 for valid operator and base bearers and checks registration uses. | Verify the registration route discloses no bearer-kind distinction. |
| CR-6 | Choice `command` length | `$defs/choice/properties/command` maxLength rises from 300 to 400. The longest composed menu command is 324 characters (conversation 128, project 48, role 48, intent 28 plus the fixed text), so 400 leaves headroom. | The composed menu command must always fit its schema. |
| CR-7 | Vector `rec-rejoin-rotation-lost`, step 6 actor | The actor changes from `worker3` to `worker`. | Step 6 reads the worker's own conversation after the worker's rotation recovery (see the vector title), so its actor must be the worker; `worker3` has no CLI state in `team_cli`. Lead approval 2026-11-29. |

Implementation decision: a rejoin supersedes pending join intents in the same conversation, so a later acknowledge cannot mint a second live session. The surfaces text is silent on this and no vector contradicts it.

The slice-1 vector count rises from 213 to 214 (210 CI).
Whichever mission merges second reconciles mission B’s C15 frozen-id list.

**Readings of silent contract text**

1. Non-join rotation recovery with no match: `unauthenticated`, entry kept (no vector; agent-bus#12).
2. A read renewal keeps `last_change` (vector st-e).
3. `install configure` creates a missing wake-config parent owner-only (the 9 cli-attach vectors).
4. A rejoin without `--project` reuses the pending unscoped intent (vector attach-wake-hint).
5. A rejoin supersedes pending intents (the Implementation decision line above).

| Finding | Disposition |
| --- | --- |
| N1 | A request-time `session_lease` expiry raises its `delivery_stalled` alerts in the refused request's transaction through the same transition function as the sweep. The lead confirmed this and CR-2 records it in surfaces.md. |
| N4 | `bearers.json.lock` is created owner-only (0600 on POSIX and an owner-only DACL on Windows) and checked like the store. A wrong mode returns `unsafe_location` with role `bearer_store`. |
| N6 | The step-3 `state_conflict` on `session.join` carries `agent-bus session leave --conversation <C>` (CR-1). The CLI's stderr line remains only for a session-bearer `forbidden` join when status confirms the exact stored session is live. |

CR-4 note: A status or roster read just after a restart shows `idle_since`
reset to the idle session's `updated_at`. Membership keeps `idle_since`
in memory and seeds it at restart. Every vector ignores `idle_since`.

## Phase-5 contract changes (migrate seam)

The minimal offline `controller migrate --root P` command adds
`urn:agent-bus:contract:cli.controller.migrate.response:1` to the slice-1
package so the migration seam can ship before slice 5 expands the operator
surface. Format 1 remains current. The command reuses the existing catalogue
codes, including `state_conflict` for a rolled-back step.

The new vectors `cl-migrate-busy` and `cl-migrate-current` pin the offline
lock refusal and the unchanged result for a current store after server stop.
The package now has 216 vectors, with 212 in CI.

## Phase-5 contract changes (slice-5)

Slice 5 adds the [status and operations contract package](../slice-5-contracts/README.md).
The slice-1 contract stays frozen. Slice 5 supersedes no frozen vector.

| Change request | Scope | State |
|---|---|---|
| CR-S5-1 | Exclusive offline maintenance with `LockRoot` | Approved |
| CR-S5-2 | In-memory status heartbeats | Approved |
| CR-S5-3 | Credential journal, superseded by the identity epoch reset | Withdrawn |
| CR-S5-4 | Restore retires sessions and stalls open work by rule `restore`, with `controller compact` added | Approved |
| CR-S5-5 | Structured log lines on `controller run` stderr | Approved |
| CR-S5-6 | Content-hash snapshot names | Approved, in the migration seam |
| CR-S5-7 | Stored identity epoch member | Approved for 5b |

Seam check at `8df45d9f` matches the plan. `storage.LockRoot` is
non-blocking and returns `ErrServerRunning` (`busy`, retry after 1 s) when
held. `migrate.Step`, `Register`, `Steps`, `Validate`, `ReadFormat`,
`Manifest` and its JSON tags, `Snapshot`, `SnapshotStore`, `Migrate`,
`MigrateContext`, `Result`, `AppliedStep`, `Families` and `api.Migrate`
match the planned signatures and types. The snapshot basename is
`store-f<format>-g<generation>-<sha256[:12]>.db` with a matching
`<name>.manifest.json`. `storage.CurrentFormat` is 1.

### Slice-5 vector notes

- D-C, controller.snapshot `busy` (kentonium3/agent-bus#26): resolved by the CI vector `snap-busy-lockout`. Five failed bearer presentations from one peer cause the next snapshot request from that peer to return `busy` with `retry_after_seconds` even with the valid operator bearer. This retires the `ci: false` placeholder `snap-busy-rehearsal`.
- cmp-ok step s33: the generation is ignored at that step because the post-compaction reopen timing is fixture-dependent; TestCompactRehearsal asserts the reopened generation is unchanged.
- design recalibration: cli 4,200, api 1,750, contract 1,150 (lead, 2026-11-30), re-measured at integration and each later slice

## Phase-5 contract changes (slice-2)

| Item | Change | Location | Reason |
| --- | --- | --- | --- |
| D1 | Replace `gov-publish-second` with `gov-republish` to cover an accepted revision 2. | Governance vectors, publish response enums and index | `gov-publish-stale` and `gov-publish-forbidden` also send expected revision 1 but are refused earlier, so they do not change. |
| D2 | Replace `gov-publish-key-reuse` with `gov-republish-key-reuse`. Commit export A under key K, refuse B under K without changing revision or notification count, then publish B under a fresh key. Check that `approval_stale` leaves a refused key free. | Governance vectors and index | The old ending cannot prove same-operation, different-export detection. |
| D3 | Replace `st-newer-format` with `st-newer-format-3`, covering both server start and `controller migrate`. Add `st-format-2-unknown-member` beside `st-corrupt`. The future-format vector also checks that the migration journal stays empty. | Store reopen vectors and pending snapshot | `st-corrupt` also has invalid timestamps. |
| D4 | Add `acknowledgement_required` (refused, exit 2, HTTP 409) to the catalogue, envelope and ten gated-write responses. Pin it with a CLI write vector. | Catalogue, schemas and CLI vectors | Every catalogue code needs a vector. The enums are closed. The CLI would otherwise report `outcome_unknown` (N2-2). |
| D5 | Add `offered` and `choosing_workspace`, nullable offer and workspace members, and disjoint `project` and `program:<id>` acknowledgement scopes. Keep record schema version 1 and the choice command limit at 400 characters. Workspace mapping uses a separate approval of kind `workspace_mapping`. | Join intent, acknowledgement and approval schemas | The baseline already defines `cancelled` and `stale`; the new intent fields and scope need closed representations. |
| D6 | Add readiness to the caller's own `session.status` item. Peer readiness stays in `project.roster` behind the `roster` grant. Own-session readiness is added only in `attach-channel-unconfirmed`, `lx-lead-reads-renew`, `lx-retired`, `st-e`. | Status schemas, surfaces and vectors | `session.status` data is closed and `readiness_view` exists. |
| D7 | Reword `wake_not_observed` to name `project.roster`. Replace 29 vector literals and three fixture literals. Affected IDs are `attach-ack-out-of-band`, `attach-last-notified`, `attach-muted-replacement`, `attach-readiness-timing`, `attach-restart`, `attach-restart-expired`, `attach-wake-hint`, `attach-wrong-nonce`, `cli-join-lost-first-reply`, `cli-replay-not-ok`, `join-approval-gate`, `join-approval-kept-on-slot-failure`, `join-conversation-per-agent`, `join-live-conflict`, `join-one-live-session`, `join-pending-hash-conflict`, `join-slot-full`, `msg-delivery-other-project`, `msg-recipient-project-scope`, `msg-send-membership-switch`, `rec-ack-nonce-lost`, `rec-attach-rotation-lost`, `rec-register-lost`, `roster-available`, `work-assign-lead-only`, `work-remove-holder`, `work-successor-lead`. | Catalogue, envelope, surfaces and vectors | Validation forces each literal to equal the catalogue text. |
| D8 | Add the `governance/programs`, `governance/exceptions` and `identity/lockouts` record families. | Store schemas and key layouts | Each family has a closed record schema and a defined key layout. “A second peer stays admitted” is not a vector assertion. WP04 covers it in a Go test in `internal/identity` (R1-7). |
| D9 | Accept export v2 beside the byte-identical v1 schema. Verify the unchanged v1 digest independently. | Governance export and policy schemas and vectors | R1-6 preserves the slice-1 digest for an unchanged v1 policy. |
| D10 | Declare store format 2 and keep the migration journal contract. | Storage meta schema and surfaces | The migration seam is already merged. |
| D11 | Record items 1 to 6 from agent-bus#12, including the retained entry and `unauthenticated` response for non-join recovery with no match. | Surfaces and CLI recovery vectors | Pin the narrower reading with a vector. |
| D12 | Add eight HTTP operations, increasing the Transport table from 28 to 36 routes. | Transport, README and route table test | R1-1 requires the route and count pins to land together. |
| D13 | `controller.migrate`: seam, unchanged. `st-migrate-slice1` runs the command offline from format 1 to 2, then finds the same pending delivery and open obligation by key after strict reopen. | `vectors/store-migrate.json` | The migration seam is already merged. |
| D14 | Recount vectors and CI participation after replacing three frozen vectors and adding the slice-2 suites. | README, index, frozen IDs and pending snapshot | R1-16 requires baseline, unchanged, measured and unexecuted counts. |
| D15 | Add workspace references to four join requests in `team.json` and to joins in `attach-ack-out-of-band`, `attach-channel-unconfirmed`, `attach-last-notified`, `attach-muted-replacement`, `attach-readiness-timing`, `attach-restart`, `attach-restart-expired`, `attach-wake-hint`, `attach-wrong-nonce`, `cli-join-launch-id-unsupported`, `cli-join-lost-first-reply`, `cli-join-menu-verbatim`, `cli-lost-begin`, `cli-replay-not-ok`, `dep-revoke`, `hc-bearer-kind`, `hc-bearer-kind-left`, `join-approval-gate`, `join-approval-kept-on-slot-failure`, `join-stale-choice`, `lx-rejoin`, `msg-delivery-nonparty-evidence`, `msg-delivery-other-project`, `msg-recipient-project-scope`, `msg-send-membership-switch`, `rec-ack-nonce-lost`, `rec-attach-rotation-lost`, `rec-register-lost`, `rec-rejoin-rotation-lost`, `roster-available`, `st-a2`, `work-assign-lead-only`, `work-destination-no-dedup`, `work-force-cancel`, `work-lead-rejoin-alert`, `work-reconcile`, `work-reconcile-destination`, `work-remove-holder`, `work-stalled-finish`, `work-stalled-resume`, `work-successor-lead`. Persist mappings as `workspace_mapping` approvals bound to authenticated base, project and reference. D21 allows the first reference for a base and project to create that mapping. Machine labels are self-declared and never the binding. | Team fixtures, join vectors and workspace mapping approval | An omitted reference always requires a workspace choice and cannot mint a session. |
| D16 | Add `busy` to the 26 existing authenticated responses without it at `8df45d9f`: `governance.acknowledge`, `governance.plan`, `governance.publish`, `identity.issue`, `identity.register`, `identity.revoke`, `message.ack`, `message.delivery`, `message.plan`, `message.read`, `message.reconcile`, `message.reply`, `message.send`, `observation.report`, `project.configure`, `project.roster`, `session.join`, `session.leave`, `session.refresh`, `session.remove`, `session.status`, `work.assign`, `work.begin`, `work.cancel`, `work.finish`, `work.read`. Set `Retry-After` equal to `retry_after_seconds`. | HTTP response schemas and Transport | Lockout answers on every authenticated route and the enums are closed. |
| D17 | Add a waiting-agent selection handle consumed by `session.offer` and bind it in `roster-available`. Add the typed roster exclusion `acknowledgement_not_current`. | Common schema, offer and roster, including `roster-available` | The lead must be able to name the intent from its own read. |
| D18 | Document `load_store_fixture` and use it to load the format-1 store written by the `860db905` build. Record the generation recipe, SHA-256 and record IDs alongside the database. | README, `vectors/fixtures/store-slice1.README` and `vectors/store-migrate.json` | The managed runner needs the checksum-verified action to load a binary store. |
| D19 | Keep `cl-migrate-current` and set `data.from_version` and `data.to_version` to 2. | `vectors/cli-local.json` and frozen-field gate | The binary's current store format is 2. |
| D20 | Add optional `storage/meta.last_restore_generation`. Base-scoped allow exceptions become inert after restore until republication. Deny exceptions stay in force until expiry. | Storage meta schema and effective policy | A restored base ID may be reused. |
| D21 | Approve the first supplied workspace reference for an authenticated base and project in the join transaction with `approved_by: first_use`. An unmatched reference with an existing mapping or an omitted reference requires a workspace choice. Add references to these 12 frozen vectors and preserve their response expectations. The vectors are `join-approval-gate`, `join-approval-kept-on-slot-failure`, `join-conversation-per-agent`, `join-live-conflict`, `join-one-live-session`, `join-pending-hash-conflict`, `join-replay`, `join-slot-full`, `join-stale-awaiting-ack`, `join-stale-choice`, `join-superseded` and `prj-approve-wrong-state`. | Scoped join, workspace mapping approvals and join vectors | Kent's ruling (2026-11-30), shape (ii). A base bearer holder can bind the first workspace without operator review. |
| D22 | Retire `governance/exceptions` and its `st-exception-record` vector. | Store schemas, key layout, format-2 migration and store vectors | Exceptions live in the published policy and its digest covers them. |
| D23 | See “design recalibration” in [Slice-5 vector notes](#slice-5-vector-notes). | | |
| D24 | R1-20 adds `session_expired` and `not_member` to acknowledgement responses, and `not_member` to renewal and offer responses. The two frozen acknowledgement allowances cover only `/allOf/1/properties/code/enum`. | `schemas/http/governance.acknowledge.response.schema.json`, `schemas/cli/governance.acknowledge.response.schema.json`, `schemas/http/identity.renew.response.schema.json`, `schemas/cli/identity.renew.response.schema.json`, `schemas/http/session.offer.response.schema.json`, `schemas/cli/session.offer.response.schema.json` | The session gate can refuse gone and departed callers before the operation runs. |
| D25 | The CLI derives the workspace reference from the clone root's real path, and `attach-wake-hint` step 6 restores the menu read. | `internal/cli/join.go`, `vectors/cli-attach.json` | CLI and attach share the derived reference. |
| D25 · J-3 | An offer acceptance without a workspace reference reuses the waiting intent's reference. | `internal/membership/offer.go`, `vectors/session-offer.json` | The displayed accept command omits the flag. |
| D25 · J-1 | Write authorization, retry replay and roster eligibility use effective grants, including live allows and denies and their expiry. | `internal/membership/wiring.go`, `internal/api/retry.go`, `internal/roster/eligibility.go`, `vectors/governance-republish.json` | A role's published grants alone can give the wrong answer for a base. |
| D25 · D20 | Only base-scoped allows become inert after restore, and base-scoped denies remain effective until expiry. | `internal/governance/exceptions.go` | Restore preserves restrictions while withholding grants for potentially reused base IDs. |
| D25 · R1-3 | An unmapped carried-over intent goes to `choosing_workspace` before it can mint. | `internal/membership/acknowledge.go` | Mint requires a workspace mapping even when an older intent already has a separate approval. |
| D25 · R1-4 | Continuity rejoin resolves the submitted workspace mapping again, including at acknowledgement. | `internal/membership/join.go`, `internal/membership/acknowledge.go` | Continuity retains the session while checking the current binding. |
| D25 · R1-12 | Republication notifies live members of a removed role and leaves their acknowledgement non-current. | `internal/governance/publish.go`, `internal/membership/wiring.go` | Removing the role changes the instructions and invalidates standing. |
| D25 · R1-5 | Approval binds the displayed reference, and a different reference supersedes the choosing intent with a new id. | `internal/membership/join.go`, `vectors/join-workspace.json` | An operator approves the clone they were shown. |
| D25 · R1-10 | A digest change preserves approvals and offers a read of the replacement policy before acknowledgement. | `internal/membership/acknowledge.go`, `vectors/join-workspace.json` | Mint waits for the current digest. |
| D25 · frozen CLI setup | Permit two setup steps before `cli-join-menu-verbatim` and the actor change from `worker` to `worker3` in both original CLI steps. | `vectors/cli-join.json`, `internal/contracttest/gates/frozen_fields_test.go` | A fresh base exercises first-use mapping without pinning its workspace hash. Both original response expectations stay frozen. |
| D26 | Encode the real clone root's SHA-256 as unpadded base64url, with real cwd as the fallback. R2-7 uses the conversation and issuing intent to match the pending bearer for either displayed answer. R2-13 checks the effective grant before standing on replay, including after role removal. R2-14 derives the reference for new pinned attach polls. R2-15 preserves the reference on decline and resolves it again on acceptance. J2-1/R2-18 reject invalid exception dates in plan and publish. Cancelled joins return the cancelled intent and a fresh join command, and the CLI clears the matching pending bearer. | `surfaces.md` (The request pipeline, Governance and project operations, Join flow), `vectors/session-offer.json`, `vectors/governance-republish.json`, `internal/wake/supervisor_test.go` | Extends existing vectors and aligns the acknowledgement bearer text with D24. |
| D27 | Carry the D7 catalogue wording into three slice-5 restore warning messages. | `rs-open-work-stalled` steps 21 and 27 and `rs-old-attempt` step 22, at `/expect/body/warnings/0/message` (zero-based steps). | Validation requires the literal to equal the merged catalogue message. |
| D28 | Update slice-5 current store-format expectations from 1 to 2. | See the [slice-5 format audit](#slice-5-format-audit-d28) for every vector, step and path. | D10 sets the current store format. The unsupported snapshot control stays at 9999. |
| D29 | Regenerate the slice-5 status family arrays from the merged registry, including the lists embedded in other suites and the CLI relay stub. Add `governance/programs` at index 3 and `identity/lockouts` at index 8. Rebase the four indexed count masks and the retry-family count comparison. | The exact vector steps and paths are pinned by the D29 gate. Both `controller.status` response schemas pin the 30 ordered name/owner/kind/read entries with `minItems: 30` and `items: false`, and retain their version 1 URNs. The HTTP family-name enum uses the same registry. | The registry is authoritative for status. `governance/exceptions` was retired in D22. |
| D30 | Add D15-style workspace references to five post-restore joins so D21 creates a workspace mapping with `approved_by: first_use` on each base’s first join for the project. Later joins use the same reference for that base. | Slice-5 `vectors/restore.json`: `rs-open-work-stalled` steps 20, 24 and 26, and `rs-old-attempt` steps 19 and 21, each at `/http/body/workspace_ref` (zero-based steps). | The restore reset (094633b) clears base-scoped workspace mappings, so the first join after a restore is first use again. |
| D31 | R2-4: a live deny that applies removes its grant even when a live allow of the same grant applies, whatever the export order. Allows are applied, then denies. Conflict-free policies keep their effective grants and digest. | `internal/governance/exceptions.go`, `surfaces.md` (Governance and project operations), `vectors/governance-republish.json` (`gov-exception-deny-first`, `gov-exception-allow-first`) | Live exceptions remain in export order in the digest input. |
| D32 | Key authentication lockout by peer and route class. Known unusable hashes are exempt, renewal reserves the predecessor hash under a retired marker, and successful authentication of an accepted kind clears the counter even if the request is then refused. Document the local never-valid bearer and read-view concurrency limits. | `identity-lockout-expiry` replaces both peer-only fixture keys with operator-class keys in active and expired writes. Its `busy` and `ok` expectations are preserved. `identity-lockout-all-routes` keeps all operator-only `busy` checks and moves the prior 409 checks at zero-based steps 7, 12–32, 34–35 and 37–39 to their registration, agent or shared class vectors. Those checks now expect `busy` only after their own class is locked. Accepted bearers in the other classes are admitted. | lockout-key-01M8PPBS FR-001–FR-008, FR-012, agent-bus #32 and #44. New vectors: `identity-lockout-class-operator`, `identity-lockout-class-agent`, `identity-lockout-class-shared`, `identity-lockout-class-registration`, `identity-lockout-known-expired`, `identity-lockout-known-renewed`, `identity-lockout-retired-reissue`, `identity-lockout-durable-clear`, `identity-lockout-wrong-kind`, `rs-retired-hash-after-restore`, `cmp-retired-hash-row`. |
| D33 | Bind 46 current-format fields to `current_format`: 32 in status (including two synthetic relay values), 10 in retention (including two stopped-store reads), two in logs and two in `cl-migrate-current`. Replace the D19 and D28 numeric rewrites for these sites with a single rule scoped to the vector ID, step, pointer and binding form. | [Current store format in vectors](../contract-standard.md#current-store-format-in-vectors) and `internal/contracttest/gates/frozen_fields_test.go` | The store-meta schema's `format_version` const supplies the value, and a startup probe checks that the binary writes it. The remaining D28 transitions pin historical examples for fields that are ignored, captured, or already read from another variable. |
| D34 | Governance staleness S1 (#31: R2-9, J2-2, J-8, R2-5; #45). Program standing and rejoin continuity derive from the acknowledged and current digests instead of stored flags; program reconfiguration writes no staleness. `session.offer` and its receipt release require a `lead` role in the current published policy (refusal `forbidden` with capability `lead`), with no standing gate; an already-issued offer stays acceptable after its issuer loses lead. `message.plan` offers `work assign` only to role lead with the effective `assign` grant, role checked first. | `surfaces.md` (rejoin outcomes, program standing, session.offer, message.plan); vectors `join-rejoin-restored-digest`, `program-standing-gone`, `program-standing-readd`, `session-offer-removed-lead`, `session-offer-removed-lead-replay`, `session-offer-stale-lead`, `session-offer-issuer-removed-accept`, `msg-plan-assign-denied` | Standing gates only the five messaging writes (lead ruling 2026-11-30); R2-1, R1-22 and R1-23 follow in later missions. |
| D35 | Document main-worktree workspace references, fallback on unreadable or ambiguous metadata, one-time approval for older linked-worktree mappings, and directory selection outside a clone. Document standing-only continuity acknowledgement and the follow-up join to rotate the bearer. | `surfaces.md` (Workspace choices, Rotation recovery), `schemas/cli/governance.acknowledge.response.schema.json` | `worktree-workspace-01M8PZTV` FR-005, agent-bus #29. |
| D36 | Scoped join approvals (R2-1) and approval re-evaluation (R1-22). Widen the version-1 approval record schema and runtime shape. An intent approval has either both `project` and `role` (scoped) or neither (legacy). Both forms support `approved` and `consumed`. Either half form is refused. Workspace mappings keep their existing shape. New intent approvals are scoped. `project.configure` with `approve_intent` requires the expected `role`, and its CLI command and displayed choices carry `--role`. | `surfaces.md`, the slice-1 approve request and approval record schemas, and the exact frozen changes in `internal/contracttest/gates/frozen_fields_test.go`. Across slices 1 and 5 the changes cover 13 approve requests, 13 choice templates, and seven concrete sample command strings. Four store fields pin `project=example-project` and `role=lead` on `join-approval-kept-on-slot-failure` steps 8 and 9 (zero-based). The managed HTTP twins are `join-approval-reoffer-role-http`, `join-approval-reoffer-project-http`, `prj-approve-stale-role-http`, `join-approval-required-read-http`, and `join-approval-required-ack-http`. The HTTP Go test `TestLegacyIntentApprovalDeliveryIsIdempotent` in `internal/api/reset_slice2_integration_test.go` covers operator-first legacy replacement and replay in place of a declarative vector. The deferred slice-4 contract keeps its old shape under warning-only validation. | approval-scope-01M8Q5TG FR-001–FR-011. Store format remains 2. A binary from before this release fails strict reopen once a scoped approval exists. Rollback requires restoring a snapshot taken before the first scoped write. A current-format migrate takes no automatic snapshot. Slice 5b’s 2→3 format step must accept both intent approval forms. |
| D37 | CR-S5-7 advances the store to format 3. The offline 2→3 step uses frozen per-format definitions and stamps epoch 1 on store metadata, credentials and registration keys. Epoch-mismatched credentials and keys are refused as known hashes for lockout. Restore uses `max(live, snapshot) + 1`, falls back to the snapshot epoch plus one when the live epoch is unreadable, and refuses overflow. | Migration vectors `st-migrate-slice1`, `st-migrate-format-2`, `st-migrate-format-3-unchanged`, `st-migrate-corrupt-identity-rollback`, `st-migrate-legacy-approval`, `st-migrate-scoped-approval`, `st-format-2-binary-refuses-format-3`, `st-older-format`, `st-newer-format-3`, `mig-plan-format-1`, `mig-plan-format-2`, `mig-journal-applied`. Epoch vectors `id-epoch-stale-bearer`, `id-epoch-stale-key-replay`, `id-epoch-stale-locked`, `id-epoch-stale-renew`, `id-epoch-stale-wrong-kind`, `rs-epoch-fallback`, `rs-epoch-monotonic`, `rs-epoch-overflow`. | The two-binary harness independently probes the format-2 binary at the S2 pin `7e40c52ca0e811e298ecc13864478b6ed42851e0`. The rollback rehearsal begins migrated work, then uses a confirmed format-2 snapshot restore to verify the stalled delivery, alert and fresh reconciliation. The storage gate is 3,150 production Go lines. See [Slice 5b](#slice-5b-store-format-3). |
| D38 | A no-choice `session.join` pin re-evaluates the caller's own newest waiting fresh intent when the base and prospective hash match. Newest includes terminal records, and a different supplied workspace reference keeps the conflict response. The read creates or supersedes no intent. Attach pins its reads once it knows an intent ID. | `surfaces.md`, `contract-tests.md`, and six new HTTP vectors: `join-pinned-read-after-approval`, `join-pinned-read-requirement-drops`, `join-pinned-read-slot-loss`, `join-pinned-read-other-base`, `join-pinned-read-older-id`, and `join-pinned-read-continuity`. Three S2 HTTP twins now expect `200 ok` with approval choices and null policy and session at zero-based steps 4 (`join-approval-required-read-http` and `join-approval-required-ack-http`) and 13 (`prj-approve-stale-role-http`). The only frozen-field exceptions are `/expect/status` and the `/expect/body` paths `/status`, `/code`, `/message`, `/next_step`, `/data/policy`, and `/data/session` at those steps. | attach-pinned-read-01M8QGPS FR-001, FR-002, FR-003, FR-004, FR-006. The three twins stay HTTP-only and in all-ci. The persistence evidence for the three twins lives in the store-bearing originals and pinned_read_test.go. Size gate recalibration is cli 4,250, membership 3,300 (lead 2026-12-01). |
| D39 | R1-23 (a). Each committed republication notifies a live session when its effective digest differs from both its acknowledged digest and its optional `notified_digest`. It records the notified digest and stale mark in the same transaction. | `surfaces.md` (governance publication and gated writes), `schemas/store/membership-acknowledgements.schema.json`, and the live and frozen format-3 record shapes add optional `notified_digest`. The store format stays at 3 and the format-2 shape stays intact. | `gov-republish-key-reuse` expects both notices at step 11, as in the pre-S3 vector from `1f523809`. Membership uses the lead-approved 3,300-line budget shared by #62 and S3. |
| D40 | The operator reads waiting selections through `project.roster` with a required `project`. Roster enters the shared lockout class and sessions retain their `roster` grant and project scope. The CLI requires exactly one of `--conversation` or `--project`. The operator can inspect a stored base's effective governance policy with `base` or CLI `--base`, including applicable exceptions. Sessions cannot supply either operator selector. | `identity-lockout-class-agent` zero-based step 26 changes from `409 busy` to a scoped operator roster `200 ok` with empty waiting selections, warnings and exclusions. The request now specifies the project and role. The five new WP01 HTTP vectors cover the narrow roster, empty roster, project refusals, no-lead offer and shared lockout. The per-base inspect vectors cover effective grants and digest, scope and base-parameter guards. | operator-surfaces-01M8QSKD FR-001–FR-006. Measured at integration with main 184b0d5a (production Go lines): roster 324/500 (+24), CLI 4,212/4,250 (+25), governance 1,296/1,600 (+24 here), identity 979/1,700 (+8), API 1,690/1,750 (+1); membership 3,306/3,350 and storage 3,151/3,250 are unchanged by this row. |
| D41 | Renewal checks differ by credential kind. The CLI checks the returned `kind` for both kinds; for a base it also requires a non-empty id equal to the stored base id, and for a session it relies on bearer continuity, with the reply bound to the session's current or pending bearer. The `program.configure` record (operator-only, keyed) is authoritative for `governance.inspect scope=program:<id>` and for program standing. An export's `programs` entries contribute only to its published project and role digests, and `governance.publish` never writes a program record. The CLI derives its intent and standing wire shapes for `governance.acknowledge` from its own embedded CLI schema, with no HTTP-schema substitution; value constraints such as `state` are enforced by the full schema rather than by the wire-shape check. | The `identity.renew` text no longer says the CLI verifies the saved id for both kinds, and no renewal code changes. Surfaces now states the program directive authority in the export and `program.configure` descriptions. Program-directive mismatch reporting on plan or publish is not built; option (b), a mismatch note on `governance.plan`, is recorded as a P3 follow-up on #34. The CLI `init` that swapped in the HTTP acknowledge schema is removed. The CLI schema already covers the intent and standing (`project` and `program:<id>`) forms, so behaviour is unchanged, and a differential test fails if the CLI schema drops a form. | agent-bus #34 (R1-26, R1-27, J2-8). Measured at integration with main 5cde97b (production Go lines): CLI 4,206/4,250 (-6); governance 1,296/1,600, identity 979/1,700, API 1,690/1,750 and roster 324/500 are unchanged; total 23,914/30,000 (was 23,920). |
| D42 | Membership's `LeadStanding` and its boolean projection `CurrentLead` require a live, unexpired session in the target project with stored role `lead` and a currently published `lead` role. The rule covers `session.offer` and receipt replay, `LiveLeadAt` alert routing, lead arrival, `work.assign`, non-requester `work.cancel`, non-recipient `message.reconcile`, `message.plan` with `assign_work`, and the departed-requester branch of `work.read?view=requested`. | `internal/buildgate/lead_guard_test.go` guards against direct lead-role comparisons, switches and lookups outside the membership decision's named functions. `surfaces.md` documents that held alerts for open episodes deliver on a lead mint, continuity rejoin, or startup after catch-up and the session lease floor. Republication alone delivers nothing. Additive HTTP vectors in `vectors/work.json`: `work-requested-current-lead` and `work-stalled-alert-lead-unpublished`. | agent-bus #50. Membership gate raised to 3,400 production Go lines (lead recalibration 2026-12-01 (3): #50 estimate 3,324-3,344 after the post-plan review). Measured production Go lines: membership 3,364/3,400, messaging 2,064/3,200, API 1,691/1,750, manager 546/700. |
| D43 | D6 operation-name erratum. The example `update.apply` becomes `install.apply`. | `../contract-standard.md:77` | 6a uses the `install.*` names. |
| D44 | CR-1 (b). Add the 13 delegated install codes to the slice-1 runtime catalogue and envelope enum. Keep the slice-6 catalogue empty and use test-only `{code, owner}` delegation metadata. | `catalogue.json`, `schemas/envelope.schema.json`, `coverage-delegation.json` and the repo-level coverage gate | Each package validates independently. The repo gate requires a literal CI vector in the single declared owner package for each delegated code (lead ruling 2026-12-01, 10:22Z). |
| D45 | CR-2 contract-standard errata. Frozen text at :314 and :450 now names four reasons in its re-run guidance, one more than CR-2's three. The added reason, `store_busy`, is under `interrupted` and calls for the identical command. For `snapshot_unusable`, repair the snapshot first, then re-run. For `store_written`, apply a forward fix. | `../contract-standard.md:314` and `:450`, the slice-1 catalogue and envelope and [slice-6 surfaces](../slice-6-contracts/surfaces.md#resume-rollback-and-restart) | Lead delegation (2026-12-01, 10:33Z). `install.status` and `install.verify` report an open operation with a resume command as `update_incomplete` because `ok` requires `next_step` null. `install.rollback` treats `store_busy` as resumable and ambiguous chain evidence as `store_written` with a forward fix (R3-1, lead ruling 10:29Z). |
| D46 | CR-3. Add registered warning event `carry_unknown_counters` from component `status` with numeric `count`. An older reader retains known counters and drops unknown names, logging their count only. | `../slice-5-contracts/schemas/local/log-line.schema.json` and `../slice-5-contracts/surfaces.md` | kentonium3/agent-bus#38 item 1. |
| D47 | CR-5. The fixed `post_switch_check_failed` message is “The new release failed its check; the state before the update was restored and verified.” | `../contract-standard.md:313` and `:449`, the slice-1 catalogue and envelope | The same guarantee covers first-install compensation (lead ruling 2026-12-01, 10:25Z). |
| D48 | `release_untrusted` erratum. The fixed message is “The release's digest does not match the operator's pin.” The next step is “Check the pin with the release's publisher out of band; do not bypass it.” | `../contract-standard.md:444`, the slice-1 catalogue and envelope | R2-13. A disallowed source gives `usage_invalid`. An insecure redirect gives `source_unreachable` with reason `insecure_redirect`. |
| D49 | Freeze the slice-6a package and vector IDs after independent validation and the delegation gate. | [Slice-6a package](../slice-6-contracts/README.md), [vector index](../slice-6-contracts/contract-tests.md) | R3-5. The new package inherits slice 1 and owns the coverage delegated in D44. Lead ruling 2026-12-01 11:51Z changed `in-plan-pin-malformed` to use a 63-character hex pin and added `in-plan-pin-uppercase` to check that an uppercase pin reaches digest comparison and returns `release_untrusted` on mismatch. Lead ruling 2026-12-01 12:27Z: `in-apply-store-busy` binds the `controller configure` outputs (trust root, operator bearer and endpoint files, operator id) that its `server_start` step needs, instead of ignoring them. Lead ruling 2026-12-01 12:45Z: `in-check-failed-restore` and `in-first-install-compensated` assert the snapshot-exact put-back (the migration snapshot's manifest, format and generation) and stamp equality with the pre-update store, not pre-update byte identity, because the snapshot writer does not copy bytes. Lead ruling 2026-12-01 12:45Z, applied to the WP11 rollback vectors: `in-rollback-restore` and `in-rollback-interrupted` assert the snapshot-exact put-back and stamp equality, not pre-update byte identity. Post-merge fixes, 2026-12-01 (lead rulings 14:11Z and 14:40Z): the update-journal v1 result enum adds `source_unreachable`, so that an apply refused on a missing release asset closes its journal with no effect (PM-8). The `restart_required` envelope entry added by D44 now allows `next_step.command` to be null with the text "Run the restart command in data.restart.command." when the restart command is over 300 characters. In that case the full command is in `data.restart.command`, following the resume precedent (RC-2). The restart command now runs the binary through the install's `current` pointer (PM-7). |
| D50 | The repository total in the build size gate becomes a tracked figure, not a gate. Component gates still apply. | `internal/buildgate/gates_test.go` | Kent 2026-12-01: total tracking-only. Component gates keep recalibrating from measurements. |
| D51 | Add the live slice-4a-contracts package based on slice 1 (R1). Widen format-3 membership/sessions with an optional wake object whose conduct, wake and wake_group_progress members are all required. Upgrade note: an older binary refuses once a preference is stored; restore from snapshot. The first explicit declaration, including defaults, is stored and returns ok with wakes_for.source membership. An identical declaration under a fresh key returns unchanged. R2 limits derived wakes_for to wake.configure and wake.status results and one attach stderr line at readiness. | R3 limits MCP acknowledge to enrollment with the agent-supplied nonce for the current presentation, blocks in-flight and uncertain duplicates, and returns a CLI attempt command when uncertain. Other attempts are bound to tool, conversation and membership. Continuity acknowledgement stays CLI-only, and attach resumes automatically after the verified join. For #56, a menu poll keeps its pending entry at the matched intent's position so it cannot shadow a newer scoped entry. For #65, cold approval polling uses a quarter of the intent's remaining lifetime, bounded by a one-second floor and the 30-second fallback heartbeat, with a final poll bounded by the deadline. R4 uses last-known preferences for transient failures, emits no hints without a cache, and logs once per failure episode. common.schema.json adds native_abs_path: an absolute path in POSIX, drive-letter (`X:\` or `X:/`) or UNC (`\\server\...`) form, with abs_path's 4096 limit and line-break exclusions. The wake-config command uses it because the provider launches that command directly; abs_path stays slash-rooted everywhere else, and platform.ToContractPath remains the contract encoding. install configure --wake-config therefore publishes the native executable path on Windows (kentonium3/agent-bus#21, wake-config part; lead ruling 2026-12-01 18:00Z). The parked slice-4 package stays deferred. CI has 28 active vectors, with two declared Windows exclusions (wake-cli-interrupted and wake-prefs-cli-unsafe). Configure follows session.refresh for keyed writes and renewal, refuses empty declarations with an object pointer and missing reason, and uses the agent lockout class, which also covers base bearers. Status follows session.status for project mismatch on explicit self, unknown operator listings, sorting, departed listing filters, lease renewal, and ignoring Idempotency-Key on reads, with the current-lead and operator selector rules in the slice-4a surfaces. Both commands use standard pipeline refusals, POST envelopes and GET scope, CLI transport behavior, and MCP input members named for the wire. | slice-4a-wake-01M8RFMY FR-001 through FR-008. Membership 3,650, status 1,700, wake 2,100, CLI 4,450 and contract 1,250 production Go lines. CLI and contract ceilings are shared with 6a. CLI reason: lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan. Contract reason: lead recalibration 2026-12-01 (6): 4a and 6a combined. Membership reason: lead recalibration 2026-12-01 (6): 4a after WP02, measured 3,507. Wake reason: lead recalibration 2026-12-01 (7): 4a after WP03, measured 1,748. The repository total is tracked, not gated (D50). |
| D52 | Add `governance.inspect`, `governance.status`, `identity.list`, `identity.renew`, `program.configure`, `program.status`, `session.cancel`, `session.offer`, `wake.configure` and `wake.status` to both the slice-5 log-line operation enum and the `controller.status` `last_change.name` enum. Also add `instruction_changed` to `last_change.name`. | `../slice-5-contracts/schemas/local/log-line.schema.json`, `../slice-5-contracts/schemas/http/controller.status.response.schema.json` | Additive. The enums had lagged the names emitted by the request logger and record writers. Authenticated routes can stamp a record through their operation or through lockout bookkeeping, and governance notifications stamp records as `instruction_changed`. `TestRoutedOperationLogSchema` checks every route's log line and covers `last_change.name` for authenticated routes and rule and maintenance producers. Agent-bus #92 Tier A item 1 (lead rulings 2026-12-01 19:03Z and 19:07Z). |
| D53 | Increase the session lease from 6 s to 84 s for `lx-gone`, `lx-rejoin`, `lx-retired`, `lx-wake-stale`, `lx-begin-before-expiry`, `lx-expired-before-sweep`, `lx-lead-reads-renew`, `lx-restart-floor` and `lx-restart-floor-live`. Waits in step order, in seconds: gone, rejoin and expired-before-sweep 8 to 88, retired 22 to 133, wake-stale 7 to 88, begin-before-expiry 4/3 to 46/46, lead-reads-renew 4/4/4/4 to 46/46/46/46 (including the held read and its elapsed minimum), restart-floor 10/2/2/4 to 88/3/43/46, restart-floor-live 3/4/4 to 46/46/46. The dedicated fixtures publish and expect an 84 s session lease, a 45 s retirement window (up from 12 s) and an 84 s not-begun deadline (up from 8 s). | `vectors/lease-expiry.json`, `vectors/fixtures/lease-expiry-project.json`, `vectors/fixtures/lease-expiry-team.json` | Windows CI runner latency (#89, lead ruling 2026-12-02 00:33Z). Before-expiry checks get at least 35 s of planned margin and after-expiry checks at least 3 s. At 88 s, 4 s past the unrenewed lease deadline, the worker has only the `wake_stale` exclusion, confirming that refresh-only heartbeats kept its session live. |
| D54 | E1 (CR-3, lead ruling 2026-12-01 17:40Z). A controller that finds its store lock held at startup returns `busy` (refused, exit 2). Other transient startup failures exit 3. Systemd restarts on failure with `RestartPreventExitStatus=2`. Launchd cannot filter exit codes and spaces restarts by 30 seconds with `ThrottleInterval`. Task Scheduler retries failures five times, one minute apart. | [Slice-6b surfaces](../slice-6-contracts/surfaces.md), `cl-run`, `svc-run-listen-taken` | Resolves research-brief.md:376-392. Lock contention signals another controller owns the store. |
| D55 | CR-2. Add `service_unavailable`, `service_unverified` and `controller_unmanaged` to the slice-1 catalogue and envelope. Delegate CI coverage of all three to `slice-6-contracts`. | [Catalogue](catalogue.json), [envelope](schemas/envelope.schema.json), [delegation](coverage-delegation.json) | The delegated vectors pin the manager, readiness and ownership refusals. |
| D56 | CR-1. Add five journal step names (`controller_stopping`, `controller_stopped`, `finalizing`, `controller_starting`, `controller_started`) and the `controller` effect, with no new journal step or top-level members. Complete the journal result enum from the apply, rollback and compensation close sites and the service finalizer. Apply and rollback plans gain optional `controller`. Apply plan `store.generation` remains required and is a floor when the plan identifies a controller (lead ruling 18:10Z). Only `finalizing` can have an empty outcome, when the terminal decision has no reason. Apply and rollback gain `service_unverified`, optional `data.controller`, optional `data.restart.units`, and the `controller_running` and `status_unreadable` busy reasons. Apply can preserve `previous_release_incomplete` from automatic rollback and return its restart evidence. For either operation, a `service_unverified` recovery command over 300 characters goes in `data.command`. Status gains optional `data.linger` on `ok` and `update_incomplete`. Verify gains optional `data.live` on `ok`. | [Slice-6 schemas](../slice-6-contracts/README.md), R1-1, R1-6, R2-3, R3-2 | The existing journal members carry terminal intent and restart evidence, and the approved generation tolerates ordinary writes before the stop. |
| D57 | CR-4. `restart_required` names the retained installer's `controller start --root <bus> --install-root <root>` command. A binary-only update lists active units with `--restart` commands. With two or more units, `next_step.command` is null and the text directs the operator to `data.restart.units`. | [Restart seam](../slice-6-contracts/surfaces.md#restart-seam), `in-apply-migrate`, `in-verify-ok`, `in-apply-binary-unit-active` | Existing 6a vectors bind the command dynamically. |
| D58 | Q1 (lead ruling 18:10Z). The shared service response's `unit.file` and `unit.exec`, its macOS `log`, and the service-unit record's `file` and `exec` use `native_abs_path`. On Windows, `file` points to the Task Scheduler XML copy. | [Paths](../slice-6-contracts/surfaces.md#paths), [service unit record](../slice-6-contracts/schemas/local/service-unit.schema.json) | The renderer passes native paths to the OS. |
| D59 | Freeze the slice-6b package additions after independent validation and the delegation gate. The additions are the start and stop responses, the service-unit and controller-run record schemas, the three unit goldens and the 22 JSON vector IDs. | [Slice-6 package](../slice-6-contracts/README.md), [vector index](../slice-6-contracts/contract-tests.md#slice-6b) | WP12 proves the real-manager vectors on PR CI. Lead ruling 2026-12-01 20:38Z adds `unsafe_location` to the [controller.run response code enum](schemas/cli/controller.run.response.schema.json) so a planted link yields a refusal with exit 2. Worker B ruling, 2026-12-01, adds `busy` with standard retry metadata to the controller start and stop response enums for R1-3 serialization by refusal. Worker B ruling, 2026-12-01, makes `unit.file` optional only in the shared controller `service_unverified` refusal. Omit it when the location is unverified (R1-10). Worker B ruling, 2026-12-01, aligns `in-apply-store-busy` with `in-apply-service-unmanaged` by expecting `data.reason: "controller_running"`. The shared renderer adds the schema-defined recovery text for multiple restart units and for commands over 300 characters in `service_unverified`. Worker B ruling (CR-1): the `in-status-ok` and `in-apply-interrupted` status expectations accept the optional Linux `data.linger` member without matching its host-specific value. Worker B ruling: `install verify` reports the controller's version string in `data.live.version`. `data.live.current` is null (unknown) for `0.0.0-dev` or a version the installer cannot compare. Otherwise it reports whether the running version equals the installed manifest version. Release version stamping is tracked with kentonium3/agent-bus#76. Lean audit (Kent 2026-12-01 23:24Z): allocation marker in one root; hard-link check removed (same-user, not a boundary). At 6b integration after kentonium3/agent-bus#87, the shared service response and service-unit record switched the OS-consumed paths listed in D58 to `native_abs_path`. CI round 1 applies RC-2 in the scoped restart vectors. They require and bind `data.restart.command` and validate both schema-defined `next_step` forms against the response schema. Over 300 characters, `next_step.command` is null and the guidance points to `data.restart.command`. The status vectors accept absent `data.linger` and still match release identities and versions. Windows scheduler probe refusals may carry the PowerShell `exit_code` and a fixed `detail` with `reason: scheduler_unavailable`. |
| D60 | Freeze the slice-6c register, remove and repair responses, machine plan/apply/status extensions, manager-none registration, removal journal steps and closed-history markers. Amend G3 per the 07:08Z ruling. Scoped removal is journalled and resumable from status. Whole-install removal is completable by re-running the plan, with the install root removed last. Add CLI-only `protected_path_unsafe` for the install root tree and credential store and delegate coverage to slice 6. | Slice-6 schemas and surfaces, contract standard, slice-1 catalogue, envelope and coverage delegation | G1–G7, D6-L-11 and D6-L-15 as applied to updates and scoped removal. Pin the new vector IDs, including the whole-install rerun case. |
| D61 | CR-1 (lead approved). Supersede D57’s `restart_required` outcome for rootless apply with a running owned unit. Apply stops the running owned controllers, switches once, restarts them and checks readiness. Scoped D57 outcomes and the empty-registry wire form stay pinned. | Slice-6 surfaces and `vectors/install-service.json`, retain vector ID `in-apply-binary-unit-active`. | G2. Zero-based step 7 expects machine suites and stop/start steps. Step 8 expects `ok` with a ready suite result. Assert one switch, a fresh ready run and a closed journal. A rooted preview offers the same machine approval where available, or just the scoped choice when blocked. |
| D62 | Amend D60 and G3 to scoped `install remove --root` only (lead cut 3, 2026-12-02). Whole-install removal is deferred to kentonium3/agent-bus#103. Journal closure lives in the record. A record damaged from byte 0 is treated as open. Strict Windows writes require write-through `MoveFileEx`. The nonstrict `Root.Rename` fallback flushes the replacement file and attempts to flush the directory. Some filesystems reject the directory flush, which leaves rename durability unconfirmed. | Slice-6 removal and journal recovery, Slice-6 Windows CI, `internal/buildgate/gates_test.go` | G3, G5, G6 and G8. The Windows CI ACL audit reports the owner-only paths checked by stage for kentonium3/agent-bus#21. Component gates set from the measured slice-6c size plus about 3% (lead ruling). The numbers are in `internal/buildgate/gates_test.go`. |
| D63 | WP01 promotes the Slice 4b seat, stop, launch binding, attempt, dispatch journal and persisted-record contracts, including request-scoped liveness, historical replay, the menu and current-launch readiness. The 34 original cases and new acceptance and pipeline guards are indexed in Slice 4. Seven named handover cases remain parked for 4c. The four HTTP missing-proof cases and one CLI refusal now assert request_invalid at /launch_proof; the deliberately invalid HTTP requests carry no positive schema assertion. Non-additive join change: require launch_proof when the HTTP session.join request supplies launch_id, and retire unsupported from both join response enums. The occupied starts in sr-unchanged, sr-negative-wake and sr-stale-wake now carry a fresh alive probe for the current launch and hold epoch. WP03 amends start-consent-pending to use the account-switch helper in interactive attach mode for the selected seat, pinned launch and private endpoint. WP05 asserts the emitted launch-child --attach command against the fixture account, seat and launch. The launch-account vectors keep the invoking-user baseline and exercise an optional synthetic switch. The dispatch journal admits an optional target that pins the account, switch program and private endpoint for recovery. WP04 amends `seat-cli-usage` to name the resolved help path, `seat-decisions` to use the approval choice command from Slice 4 Surfaces, and `seat-http-pipeline` to require Allow GET and to test the 8192-byte request target limit on the GET route. The shared pipeline defines the 262144-byte body limit for POST. Fresh negative readiness in `sr-negative-wake` returns channel_not_ready, and stale readiness in `sr-stale-wake` returns could_not_check. The historical replay in `sr-unchanged` resends the fixture start proof hash to match the keyed request. For FR-006, the settled unchanged replay includes the current seat view even for an identical seat. Readiness value or freshness changes can trigger seat_state_changed. For FR-005, unreadable readiness projects as null and cannot authorize an unchanged start. For FR-013, the optional Agent-Bus-Seat-Start-Check-Only HTTP header allows seat decisions and replays while fencing reservations for CLI attempts without a usable preflight result. Recovery preserves the original request body and key. If the seat becomes reservable, the write returns an actionable retry choice and creates no reservation. Per the 2026-12-02 11:46Z lead ruling and Slice 4 Surfaces, `start-attempt` now asserts that recovering `start --attempt` retains the historical seat and launch when waiting through settlement, with the current seat and the `seat_state_changed` warning when the views differ. Post-merge amendment: `seat-decisions` matches the approval choice command with a template and binds its freshly minted UUIDv4 `--conversation` argument for the OI-44 check. The CLI parser regression verifies the offered command. | Slice 4 contracts and vector index, Slice 1 join request and response schemas and vectors, envelope and catalogue, coverage-delegation.json, local attempt and wake-config schemas, Slice 5 log-line and controller.status schemas. | The non-additive join retirement is pre-cutover, under Kent’s no-backward-compatibility rule with no Go client deployed (lead ruling 2026-12-02 04:52Z). Catalogue coverage of unsupported moves to Slice 4 seat.configure. The two new lifecycle codes delegate literal coverage to Slice 4. Authorized out-of-map widenings: live wake config accepts both attach argument forms and retains D51 native_abs_path, the live envelope admits the lifecycle codes, both Slice 5 operation enums admit seat.* and session.stop including authenticated-read lockout stamps, and Slice 5 log-line.code adds operator_stopped and channel_not_ready. WP04 adds the seat rule join_deadline to the Slice 5 controller.status last_change.name and log-line.rule enums. No format bump. |
| D64 | Accept the shared authentication lockout response on the new Slice 4b routes and their CLI envelopes. The start busy response also accepts null data when no reservation ownership information is available. A nonce-confirmed seated readiness publisher supplies launch_id and launch_confirmation query members on its observation POST and uses the credential pinned to the nonce exchange. The confirmation is an HMAC-SHA256 over the launch ID and canonical observation body keyed by the hex digest of the child-private launch proof. Missing, stale or unverifiable confirmation leaves seated positive readiness unapplied. | Slice 4 HTTP and CLI response schemas, transactional observation and seat readiness ports, and the ten managed lockout cases in seat-http-pipeline on Linux and macOS. | Additive auth lockout enum and data widening. The readiness request body and format number stay the same. Format-3 positive readiness records may carry an optional launch_id. An older binary refuses records containing this field. Legacy positives without it cannot settle a seat start. No new result code. |
| D65 | Add the optional launch_nonce query member to seated readiness reports. The confirmation authenticates the current launch ID, bound session ID, echoed channel nonce and canonical observation body with the existing child-private proof key. An old proof-only confirmation or a mismatched nonce leaves positive readiness unapplied. A refused attempt to reuse the exact launch proof for its already bound, expired session may include the existing redacted data.launch view so attach can retry through ordinary continuity. | The observation POST query decoder, launch readiness verification and session join refusal projection. | The approved WP04 readiness correction. Conversation-only readiness and the request body keep their existing shapes. The change adds no durable field and keeps store format 3. |
| D66 | Add the optional private format-3 reservation member `readiness_challenge`. Mint it at binding and rotate it on revival or fresh channel confirmation. Only the live bound session may obtain the additive `data.readiness_challenge` field through the launch-bound `session.join` channel confirmation form with its launch proof. Post-merge amendment: attach retains the challenge in memory and presents a separate single-use, expiring handle through the existing MCP nonce exchange. The command and provider transcript carry only the handle. Only the attach instance bound to the session and launch can redeem it. Settlement checks the private nonce returned by that attach against the stored challenge for the current launch and live session before verifying the existing MAC. Missing or mismatched challenges leave the start receipt busy. | Slice 4 surfaces and the inherited join and seat record schemas. The challenge is secret and excluded from logs, receipts, errors, status and all other responses. ST-H step 4 checks the private seat record directly. It requires the challenge member and ignores its generated value, with the store schema still validating the value. | WP04, lead ruling 2026-12-02 11:48Z. Format 3 stays current. Older records without the member reopen and cannot settle via a missing challenge. New records round-trip across a strict candidate restart. Pre-change strict readers refuse records that contain it. |
| D67 | A seated AttachRejoin omits workspace_ref so the reserved workspace applies. A non-seated AttachRejoin includes the current clone reference under D25. | The local bearer-store schema adds optional seat to session entries. The client saves the seat returned by the server when it promotes a session bearer. | WP04 final review. Existing entries remain readable. |
| D68 | Render the header `agent-bus: your instructions as <role> in <project> are quoted below, one "> " prefix per line.` followed by the role instructions. Split on CRLF (one break), CR, LF, U+0085, U+2028 and U+2029. Prefix each nonempty line with `> ` and render empty lines as `>`, including an empty line after a trailing break. Use LF between lines and one unquoted blank line before `(end of instructions)`. Enrollment appends LF, `Acknowledge them by running:`, LF and `agent-bus governance acknowledge --conversation <C> --intent <intent id> --digest <role digest> --channel-nonce <nonce>` on its own final line. Continuity stops at the end marker and prints its command on stderr. Neither notification has a trailing newline. | [Wake channel](surfaces.md#the-wake-channel-agent-bus-attach), steps 2 and 3. | agent-bus #120. The metadata keys stay `intent`, `digest`, `channel_nonce` for enrollment and `intent`, `digest` for continuity. Store and wire schemas are unchanged. |
| D69 | Configure terminal/Claude, hosted/Claude and hosted/Codex. Terminal/Codex remains `unsupported` (kentonium3/agent-bus#118). The existing view and menu project the actual stored pair. Workspace approval uses both saved operands. | Slice 4 seat configure request description and surfaces. Amend and repin `seat-configure` in place and add `hc-seat-configure-reopen`. | Strict old-to-candidate and candidate-to-candidate format-3 reopen retains the original terminal seat and keyed receipt. Format-3 delivery remains unchanged. |
| D70 | Add closed owner-protected v1 `hosted-feature.json` with the suite tuple, enabled setting and trusted program and home. Configure supports the mutually exclusive hosted grammar, retains paths on disable and returns a closed hosted projection, or ordered `state_conflict.data.choices` when blocked. Status optionally includes the same three fields for a suite with a feature record. For status, absent = never configured; equivalent to off; not unknown. Safe records expose explicit on/off and degraded reads expose unknown with health. | Slice 1 configure response, local feature-record schema, and shared envelope projection. Slice 5 HTTP and CLI status consume the closed projection, HTTP adds `codes.disabled` to the counter/carry enum, and log-line.code adds `disabled`. Repin those shared schemas and add `hc-status-reopen` and `hc-switch-refused`. | Bootstrap grammar and result stay compatible. Operation and rule enum values and Slice 5 vectors are unchanged. Status exposes neither paths, credentials nor capabilities. |
| D71 | Register `disabled` with refused status, exit 2, HTTP 409, no retry, owner any, null data and fixed literals. Admit it in both start schemas. CR-4C-2 explicitly maps `unsafe_location` to HTTP 500 and closes the HTTP refusal data to an existing symbolic role. Preserve its existing message and CLI exit. Safe on-but-policy-refused admission is `could_not_check`/503 with inspection. | Update the Go catalogue, shared catalogue and envelope, owned Slice 4 start response schemas and wake embedded envelope. Delegate literal coverage through `coverage-delegation.json` to `hc-switch-disabled`. Add `hc-switch-unsafe` for raw HTTP and CLI redaction. | First-use and configured-off commands pin the enable guidance. HTTP and CLI guidance use the ROOT placeholder, never a resolved path (lead no-path ruling 2026-12-03). Terminal unsafe-path refusal compatibility carries forward. |
| D72 | Withdrawn 2026-12-03 (lead): re-added with lost-create recovery in the seam-flip work. | | |
| D73 | Hosted seats attach through T3's per-thread bearer. The bus and hosted seats adopt T3's documented same-UID boundary, which excludes attackers already running code as the same OS user. The boundary protects against other users and accidental crosstalk. | Seam-flip work. T3 `SECURITY.md:91` at `0775dc450fcf`. Follow-up hardening in kentonium3/agent-bus#119. | Kent chose option 2 on 2026-12-03. Lost-reply closeout degrades to uncertain, and the operator reconciles. Hosted queueing stays off. |
| D74 | Amend the D63 version-1 launch-dispatch journal with optional closed `hosted_create`. When present, it requires exactly `command_id`, `thread_id`, `environment_id`, `target_fingerprint` and `request_sha256`. Publish it durably and owner-only before launch. Recovery verifies the original environment, target fingerprint and request digest before replaying with the original IDs. Add the closed version-1 suite-local T3 pairing record for the bound bearer, grants and expiry. Restore requires fresh pairing. | Slice 4 journal and pairing schemas, managed vector action and index, restored `hc-launch-lost-reply` and `hc-launch-lookup-reopen`, and the pairing, restore and closed-control vectors. | Both original D63 journal forms reopen with or without terminal `target`. Journal version 1 and store format 3 carry forward. D72 remains withdrawn. D69–D73 stay in force. |
| D75 | Slice 4f.1 stages the keyed HTTP handover claim and confirm schemas under D63/D64. Both use the shared method, version, size, auth and lockout guards. Lockout returns `busy` with null data. Claim checks recipient visibility, `wake` and the bound seat hold in its write transaction before dispatch. Confirm requires provider acceptance, the current holder and epoch, and server time strictly before the deadline. OI-36 adds `handover_uncertain` after `delivery_stalled`. | HTTP and CLI `message.reconcile` add `facet=handover`. D42 requires the recipient or live current lead of the delivery's project, plus `reconcile` and verified provider proof bound to the effect key on execution and replay. Rejection proof also binds the disputed epoch. R-36 redacts evidence and notes from nonparty results, including replay. R-31 acknowledgement effects and D51 MCP scope carry forward. Format 3 adds optional millisecond UTC `pending_since` following D51 and D66. Legacy reads use `updated_at`; writes preserve that age before changing record metadata and reset it on actual re-entry to pending. D69's delivery statement applies to its own slice. Keep the format-4 refusal `st-newer-format-3`. A pre-change strict reader needs a pre-write snapshot once the member is populated. Existing restore proof is `rs-operator-after-restore` and `rs-open-work-stalled`. | D74 is reserved for 4d. WP01 lands the schema pairs, reconcile and store amendments, and D52 log/status enums for claim, confirm, expiry and lease refusal. WP02 promotes `lease_not_held` from the parked catalogue to the shared catalogue and envelope as refused, HTTP 409, exit 2, null data. It switches the confirm reference to the shared envelope, updates the wake mirror/golden, registers the refusal counter and delegates literal coverage to Slice 4's CI-active `ho-guards` together under D44. WP03 activates handover reconciliation and expiry. WP04 activates the other six parked cases and adds both paths to `seat-http-pipeline`. Add `busy` with null data to the confirm response with its literal lockout vector. Refresh affected pins at each stage. |
| D76 | Supersede D63/D74 for the version-1 launch-dispatch journal with optional closed `hosted_turn`. It requires exactly `command_id` and `message_id`. Publish both fresh IDs durably and owner-only before hosted dispatch. | Slice 4 launch-dispatch journal schema. Slice 4e.2a2 closeout uses the turn identity to correlate the dispatch with the exact run projection. | Both D63 journal forms and the D74 journal form reopen. Journal version 1 carries forward. |
| D77 | Supersede D63/D66 for the format-3 seat reservation by adding optional `hosted_create_claim` (SHA-256 hex) and `predecessor_launch_id` (launch ID). | Membership seat store schema and frozen migration schema. The tagged claim guards hosted create, and the predecessor identifies the prior launch journal for resume. | Store format 3 carries forward. Records without the fields reopen. |
| D78 | Widen the public reservation view with optional `predecessor_launch_id` (launch ID). | Seat replies expose the prior launch recorded when a hosted resume reserves the seat. | New starts and legacy reservations carry no predecessor. |
| D79 | Promote the hosted attachment request and reply variants for seat reporting and `session.join`, plus the `re_pair_required` catalogue entry and first-contact start guidance. | A launcher claims its journaled create command, mints a handle for the thread, and can arm or abandon a resumed attach. The agent redeems the handle with its launch and thread IDs. | The first mint and redemption return their private handle and proof respectively. Stored outcomes and replay output must omit both secrets. Shipped admission stays closed for both providers. With admission closed, shipped seat reporting validates the D79 `hosted_step` and `claim` shape and accepts the launcher's own claim on an existing eligible reservation. Slice 4 owns literal catalogue coverage through `hc-hosted-re-pair-required`, bringing its active count from 79 to 80. |
| D80 | Widen the D78 reservation view on the individual hosted seat-status response (CLI and HTTP) with an optional boolean `reservation.redeemed`. Lead ruling 2026-12-06 10:41Z (W1). | Status derives redemption from the stored launch proof digest. The CLI returns the controller's starting status without sending evidence when a hosted reservation explicitly reports `redeemed: false`. **2026-12-07 addition (lead ruling 05:18:35Z, live runs r5/r6).** The CLI skips evidence for either `starting` or `uncertain` when the hosted reservation explicitly reports `redeemed: false`. | The field is optional on the wire for older controllers. The evidence gate still refuses a direct report for an unredeemed reservation. |
| D81 | Add keyed operator POST `seat.renew` for a redeemed hosted reservation. The request carries `schema_version`, `seat`, `launch_id` and `thread_id`. The server does not check the `thread_id` attestation. Success returns `lease_deadline`, `heartbeat_seconds` and `session.id` for the bound session. | Require the stored launcher credential, the current launch, a ready or paused seat and a live reciprocal binding with a lease strictly after server time. The launcher renews only after a fresh projection confirms the journaled thread exists and is unarchived. An inconclusive probe skips renewal. After expiry, the existing CLI reconcile path treats definitive missing or decoded archived threads as abandoned with the process absent on redeemed seats. Transport failures and other inconclusive reads remain unknown. The terminal-turn rule carries forward. | The deadline is the later of its current value and server time plus the project lease. Exact replay rechecks eligibility and returns the stored deadline without extending it. An inconclusive stop keeps the seat uncertain and ineligible. The slice-5 `controller.status` response operation enum and log-line operation enum gain `seat.renew`. `settled_reservation` also covers `seat.renew` receipts. Store format 3 carries forward. |
| D82 | Add optional `reservation.hosted_create_claim` to the individual hosted seat-status response for the stored launcher credential. The value is the stored lowercase SHA-256 of the journaled create command ID. | Session calls, other operators, menu reads and unclaimed reservations omit the field. Resume omits it from both `seat.reservation` and `launch` in the seat-start reply. The common reservation schema and store format 3 carry forward. | O4 measures from the start of the 4 s poll to the first own run seen starting or running. It reports whole milliseconds only on local CLI stderr. |
| D83 | Publish attended `launch.print` and `enroll.advance` v1 response schemas and their surfaces.md sections; successful commands remain in `data.command` / `data.next_command` with null `next_step`. Extend install.configure unsafe-location roles with `wake_config`. An unscoped session.join adopts a pending scoped intent on the same prospective hash; a different hash keeps the existing path. | `schemas/cli/launch.print.response.schema.json`, `schemas/cli/enroll.advance.response.schema.json`, `schemas/cli/install.configure.response.schema.json`, `surfaces.md`; vectors `cl-launch-new`, `cl-launch-resume`, `cl-launch-unsafe`, `cl-enroll-wait-range`, `cl-enroll-boundary`, `join-late-unscoped-same-hash`. | Contracts before handlers: enrollment vectors go green in WP03, same-hash adoption in WP04, launch success in WP05 and unsafe-file refusal in WP06. No new result codes or secret-bearing fields. WP01 review cycle 1: provider executable comparisons accept contract paths, argv checks use the native wake-file variable with an absent parent for owner-only creation, busy uses shared refusal data and the top-level retry hint, and launch.print admits internal_error. |

R1-1 covers the atomic test and count pins. R1-2 covers the exact warning
substitution, R1-6 the unchanged v1 digest, R1-7 the peer lockout and R1-9 the
pending-bearer replay for both eligible bearer kinds. R1-10 covers workspace
binding, R1-17 receipt-key reuse, R1-18 the additive operator-role handoff
vector and R1-19 strict reopen controls.

The widened join, project configure and acknowledgement requests carry the
workspace reference, choice, mapping approval and acknowledgement scope.
The HTTP acknowledgement response adds the live-session form. The plan and
publish requests accept either export version.

The D6 planning list has 21 IDs. Four contain a caller-owned status item,
and the other 17 already assert peer or operator views with no readiness.
D6 and D7 therefore change 31 distinct frozen IDs and have no overlap.
D7 replaces 29 suite literals and three team fixture literals.
D15 uses an opaque reference per actor. A CLI `--attempt` replay reuses
the saved join request and carries no additional join arguments.

N2-1 compares frozen fields against the pre-slice-2 snapshot. N2-2 pins the
refused CLI write, N2-3 the authenticated-route lockout responses, N2-4 the
roster-based offer, N2-5 the checksummed store fixture and N2-6 own-session
readiness visibility.

The D16 check read each HTTP response code enum and the Transport table from
`8df45d9f`. The authenticated routes lacking `busy` were exactly the 26
listed above, and comparison with the edited schemas found `busy` added to
that same set. The Transport test checks coverage for the new routes as well.

The baseline has 37 codes, 28 routes, 28 store families and 216 vectors
(212 in CI). The slice-2 package has 38 codes, 36 routes, 30 store families
and 261 vectors (257 in CI) across 27 suites. Of the 216 baseline vectors,
159 are unchanged, 54 retain their IDs with recorded changes, and three are
retired and replaced. The package adds 45 vectors beyond those replacements.
The four existing rehearsal vectors remain outside CI.

- Add `embed.go` beside the unchanged schemas and catalogue (option d) because
  `go:embed` cannot reach `docs/` from `internal/`.
- Delete `internal/contract/catalogue.json` and read the canonical catalogue
  from the shared embed package.
- Allow CLI and contract imports of `docs/design/slice-1-contracts`, count it
  in the contract budget, and assert that the package imports only `embed`.

### Slice 5b (store format 3)

- The storage gate is 3,150 production Go lines (lead recalibration 2026-11-30). Slice 5b with S2 measures 3,138.

CR-S5-7 is approved. Format 3 requires positive integers in
`storage/meta.identity_epoch`, `identity/credentials.epoch` and
`identity/registration_keys.epoch`. The meta schema's `format_version`
const advances to 3 and supplies the D33 anchor. The 2→3 step initializes
the epoch to 1 using frozen per-format definitions. Authentication treats
epoch-mismatched identity hashes as known for lockout.
Restore sets the epoch to the larger of the readable live and snapshot
epochs, plus one. It uses the snapshot epoch plus one when the live epoch
is unreadable and refuses overflow.
Governance approvals accept the legacy and scoped intent forms from D36
and retain the workspace-mapping form.
The restore result reports an unreadable live epoch with
`data.identity_epoch_fallback: true`. Controller status keeps its existing shape.

Frozen-field allowances apply to these exact zero-based steps. Each member
is added with value 1 and every sibling remains subject to comparison.

| Vector | Step | Member added |
|---|---:|---|
| `id-register-other-bearer` | 3 | `/store/records/0/body/epoch` |
| `identity-lockout-known-expired` | 1 | `/store_write/record/epoch` |
| `ret-idle` | 7 | `/store/records/0/body/identity_epoch` |
| `ret-idle` | 11 | `/store/records/0/body/identity_epoch` |

`st-older-format` adds one step, applying the existing format-0 refusal to
`controller migrate`. `st-newer-format-3` keeps its historical ID and changes
only the title, the format in step 1's raw meta and the expected
`/data/from_version` in steps 2 and 3. `st-format-2-unknown-member` keeps its
historical ID and updates its title to reflect the current store used by setup.
`st-migrate-slice1` updates the title and step 2's expected report to end at
the current format, asserts both step names and consecutive generations, and
binds the snapshot path for two new keyed journal assertions. The WP05
harness checks the snapshot manifest and journal membership and compares the
store file digest before and after the future-format refusals.
The checked-in `store-slice1.db` retains SHA-256
`9ee4101802e31d038d9c2ad9c231ce0185419c193a765d9a99e7b60c53838ba3`.
The stopped-store format test includes an epoch in its synthesized current meta.

The format-3 vectors run in CI, including `st-migrate-scoped-approval`.
It checks that migration refuses a half-scoped row, then preserves the
legacy and scoped approval bytes and strictly reopens the migrated store.

The two-binary vector selects the baseline with
`cli.secondary_executable: "format_2"`. CI builds it from S2 merge commit
`7e40c52ca0e811e298ecc13864478b6ed42851e0`. The harness supplies the separate
executable and verifies that it writes format 2 without using the
current-format probe.
The format-2 fixture action configures the same endpoint with that binary
and preserves matching operator authority for post-migration checks.
`store_record_members`, `store_record_replace_member` and
`store_record_digest` operate on stopped-store records.
`migration_snapshot_inspect` checks the manifest against the snapshot bytes
and compares the specified source records inside the snapshot.

The rollback rehearsal begins the original delivery after migration,
then restores the format-2 snapshot with the pinned binary. It verifies
the same delivery ID and effect key, one stalled alert and reconciliation
by a newly registered lead. The [rollback runbook](../slice-5-contracts/surfaces.md#roll-back-an-upgrade)
includes the optional live check.

### Slice-5 format audit (D28)

Paths are relative to the zero-based step. For snapshot filenames whose
values are bound or substituted, the runtime name comes from the snapshot.
The missing-snapshot and store-busy controls use a deliberately synthetic
filename.

| File | Vector ID | Step | JSON path | Old | Result |
| --- | --- | ---: | --- | ---: | --- |
| `compact.json` | `cmp-ok` | 24 | `/expect/body/data/store/format` | 1 | 2 |
| `compact.json` | `cmp-ok` | 24 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `compact.json` | `cmp-ok` | 33 | `/expect/body/data/store/format` | 1 | 2 |
| `compact.json` | `cmp-ok` | 33 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `logs.json` | `log-rule-applied` | 2 | `/expect/body/data/store/format` | 1 | 2 |
| `logs.json` | `log-rule-applied` | 2 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `migrate-report.json` | `mig-plan-current` | 2 | `/expect/body/data/store/format` | 1 | 2 |
| `migrate-report.json` | `mig-plan-current` | 2 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `migrate-report.json` | `mig-plan-current` | 5 | `/expect/body/data/from_version` | 1 | 2 |
| `migrate-report.json` | `mig-plan-current` | 5 | `/expect/body/data/to_version` | 1 | 2 |
| `restore.json` | `rs-unsafe-mode` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-missing` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-invalid` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-snapshot-hash` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-generation` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-generation` | 7 | `/harness/args/expect_manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-last-sequence` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-hat` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-origin` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-format` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-format` | 7 | `/harness/args/expect_manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-manifest-format` | 9 | `/harness/args/value` | 9999 | kept (intentional unsupported snapshot format) |
| `restore.json` | `rs-manifest-format` | 12 | `/expect/body/data/from_version` | 9999 | kept (intentional unsupported snapshot format) |
| `restore.json` | `rs-confirmation` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-operator-after-restore` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-old-bearers` | 6 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-revocation-kept` | 5 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-open-work-stalled` | 6 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `restore.json` | `rs-old-attempt` | 8 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `retention.json` | `ret-superseded-observation` | 23 | `/expect/body/data/store/format` | 1 | 2 |
| `retention.json` | `ret-superseded-observation` | 23 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `retention.json` | `ret-replay-receipt` | 23 | `/expect/body/data/store/format` | 1 | 2 |
| `retention.json` | `ret-replay-receipt` | 23 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `retention.json` | `ret-settled-reservation` | 16 | `/expect/body/data/store/format` | 1 | 2 |
| `retention.json` | `ret-settled-reservation` | 16 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `retention.json` | `ret-idle` | 7 | `/store/records/0/body/format_version` | 1 | 2 |
| `retention.json` | `ret-idle` | 11 | `/store/records/0/body/format_version` | 1 | 2 |
| `retention.json` | `ret-idle` | 13 | `/expect/body/data/store/format` | 1 | 2 |
| `retention.json` | `ret-idle` | 13 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `snapshot.json` | `snap-ok` | 3 | `/expect/body/data/store/format` | 1 | 2 |
| `snapshot.json` | `snap-ok` | 3 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `snapshot.json` | `snap-ok` | 4 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `snapshot.json` | `snap-ok` | 5 | `/harness/args/expect_manifest/format_version` | 1 | 2 |
| `snapshot.json` | `snap-ok` | 6 | `/expect/body/data/store/format` | 1 | 2 |
| `snapshot.json` | `snap-ok` | 6 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `snapshot.json` | `snap-repeat` | 3 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `snapshot.json` | `snap-repeat` | 4 | `/expect/body/data/manifest/format_version` | 1 | 2 |
| `status.json` | `stat-ok` | 0 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-ok` | 0 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-cli-ok` | 0 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-cli-ok` | 0 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-messages-page-two` | 2 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-messages-page-two` | 2 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-messages-page-two` | 3 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-messages-page-two` | 3 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-index-refused` | 1 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-index-refused` | 1 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-retry-family-refused` | 1 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-retry-family-refused` | 1 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-heartbeat-unknown` | 2 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-heartbeat-unknown` | 2 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-heartbeat-stale` | 3 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-heartbeat-stale` | 3 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-heartbeat-failing` | 2 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-heartbeat-failing` | 2 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-pending-old` | 5 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-pending-old` | 5 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-pending-young` | 5 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-pending-young` | 5 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-counters` | 0 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-counters` | 0 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-counters` | 6 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-counters` | 6 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-counter-carry` | 9 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-counter-carry` | 9 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-counter-carry` | 12 | `/expect/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-counter-carry` | 12 | `/expect/body/data/store/binary_format` | 1 | 2 |
| `status.json` | `stat-cli-invalid-response` | 0 | `/harness/args/response/body/data/store/format` | 1 | 2 |
| `status.json` | `stat-cli-invalid-response` | 0 | `/harness/args/response/body/data/store/binary_format` | 1 | 2 |

### Slice 6a (release, update and rollback)

The [slice-6 package](../slice-6-contracts/README.md) freezes the five install
command responses, the release manifest, the pointer record, the update journal
and the vector extension. Its [surfaces](../slice-6-contracts/surfaces.md) and
[vector index](../slice-6-contracts/contract-tests.md) record the command and
test contracts. The base catalogue delegates 13 codes to slice 6 for CI
coverage (D44). The frozen ID list records all 37 slice-6a vectors (D49).

### Slice 4b (seats and terminal launch)

D63–D67 and D69–D73 cover the [Slice 4 contract package](../slice-4-contracts/README.md) and its [vector index](../slice-4-contracts/contract-tests.md).
The repository validates it in strict mode. The [vector index](../slice-4-contracts/contract-tests.md)
records the 34 original and 26 added active cases and the seven inactive 4c cases.
The gate pins the active vector contents, suite setup, package artifacts and
shared contract amendments. Linux and macOS run the managed vectors and a
separate native tmux smoke through the production helper and a stub provider.
The format-3 rehearsal starts at `129ba4e` and reopens with the candidate.
