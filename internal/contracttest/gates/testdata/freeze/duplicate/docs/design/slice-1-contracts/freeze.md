## Freeze table

| Id | Status | Disposition | Location |
|---|---|---|---|
| R-01 | closed | Headless launch is deferred, and K-16 sets the OS-account trust boundary (FR-004). | surfaces.md "Identity operations" |
| R-01 | closed | Headless launch is deferred, and K-16 sets the OS-account trust boundary (FR-004). | surfaces.md "Identity operations" |
| R-02 | closed | A send carries its expected session and project. A retry under different membership is refused before recipient resolution. | surfaces.md "Messages"; `msg-send-membership-switch` |
| R-04 | closed | A muted replacement cannot confirm its channel and its predecessor's readiness ages out while refresh continues. | surfaces.md "The wake channel: agent-bus attach", vector `attach-muted-replacement` |
| R-05 | closed | An unauthenticated rejoin or attach restart replays a matching pending rotation first and keeps the same session. | surfaces.md Sessions and CLI Which bearer; cli-recovery.json rec-rejoin-rotation-lost and rec-attach-rotation-lost; local.bearer-store replaces_session |
| R-06 | closed | The non-deduplicating destination accepts the effect once, issues a failure receipt and applies the effect once. | surfaces.md "Work", vector `work-destination-no-dedup` |
| R-08 | closed | `install configure` refuses an operator bearer whose provisioning tuple differs from the bearer store before any write. | surfaces.md "Local operations" (Provisioning tuple) and vector `cl-install-tuple` |
| R-10 | closed | The replay contract uses the retained nonce. Nullable `local.channel_nonce` cannot prove the nonce was retained. | surfaces.md CLI Attempts; local.attempt local.channel_nonce; cli-recovery.json rec-ack-nonce-lost |
| R-11 | closed | A stalled delivery can finish as `failed` with `recovered_result` evidence carrying the destination's failure receipt. | surfaces.md "Work" (`work.finish`), vector `work-destination-no-dedup` |
| R-13 | closed | The CLI runs the displayed menu command verbatim. | vector `cli-join-menu-verbatim` |
| R-15 | retired | A reply to a work request is refused with the `agent-bus work finish` command. OI-54 covers the same rule. | OI-54; `msg-reply-work` |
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
| R-36 | closed | A nonparty delivery view contains receipt metadata. Evidence and its notes are absent. | surfaces.md "Messages"; `msg-delivery-nonparty-evidence` |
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
| OI-36 | closed | Equal-deadline order is session_lease, retirement, not_begun, delivery_stalled, then subject id. | surfaces.md “Expiry, rules and timing” |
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
| OI-54 | retired | Accepted. A reply to a work request is refused with the `agent-bus work finish` command. | `message.reply` in surfaces.md "Messages"; `msg-reply-work` |
| OI-55 | retired | A sender who loses its local record asks the recipient. Sent-history read is deferred. | `message.send` in surfaces.md "Messages"; later slice |
| OI-56 | closed | A strict reopen-time bound is the phase-4 load test's pass criterion. | contract-tests.md “Strict reopen of the store at server start” |
| OI-57 | retired | Outside the contract scope. | outside this repository |
| OI-58 | closed | After the worker leaves, the lead can still read the full reply through its acknowledged delivery. | surfaces.md "Messages"; `msg-reply-after-leave` |
| OI-60 | closed | K-16 sets the OS-account trust boundary (FR-004). | surfaces.md "Identity operations" |
| OI-61 | closed | K-17 (FR-005) uses one effective deadline, max(lease deadline, ready + one session lease), for every session not yet gone at startup. | surfaces.md “Expiry, rules and timing”; vectors lx-restart-floor, lx-restart-floor-live, st-c1 |
| OI-62 | closed | A pending delivery that was never begun is cancelled without force and withdrawn with no external effect. | surfaces.md "Work" (`work.cancel`), vectors `work-cancel-pending` and `work-cancel-begun` |
| OI-63 | closed | K-19 (FR-007) uses the provider floor in `install configure` (WP04), the assignment override (WP08) and readiness after nonce confirmation (WP03). Phase 4 measures the real floor. | surfaces.md "Local operations" (Provider floor) and vector `cl-provider-floor` |
