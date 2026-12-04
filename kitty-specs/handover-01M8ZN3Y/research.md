# Research: 4f.1 wake handover

The [mission specification](spec.md) governs the cut. The [plan](plan.md) records where the current source and the parked draft differ.

## Service ownership

**Decision** — Implement H1–H5 on `messaging.Service`; wire the wake descriptors through `Ops` and let the API map them to the frozen paths. Keep dispatch at the receiver boundary.

**Rationale** — `internal/messaging/deliveries.go` already owns durable deliveries, effect keys and projections, and `api.wire` installs its operations. The controller can use the same transaction for delivery, index and receipt.

**Alternatives** — A standalone wake-owned service would require cross-owner delivery writes. An API-local implementation would put delivery rules in transport.

## Transactional seat hold and visibility

**Decision** — Claim loads the recipient delivery first, checks the effective wake grant and asks membership for the bound seat's hold and summary in the same write transaction. Reuse the binding validation of `membership.SeatHold`. Its current return values are state and hold, so a narrow owner projection may be needed for `data.seat`. Leave unseated recipients eligible under the grant and delivery checks.

**Rationale** — The current receiver's `held` is a separate status read for wake hints. The server write transaction serializes pause/release with H1. Plain descriptor grant evaluation in `invoke` precedes the handler, so use a handler-local claim check if needed for the specified visibility precedence. Recheck the wake grant on claim receipt replay and keep the original result historical.

**Alternatives** — A preflight HTTP status check races the claim. A messaging read of raw seat data crosses P3 ownership. An unconditional descriptor grant changes the refusal sequence for an invisible delivery without the grant.

## Lease epoch, timing and claim replay

**Decision** — Increment the persisted handover epoch on each fresh H1. Take the duration from `Policy.Expiry`, with the 300-second default, and persist the deadline with holder/epoch. H2 checks recipient visibility, current holder, matching delivery and lease epoch, and `Now.Before(deadline)` inside the write. Use the persisted millisecond precision for exact test equality. At equality H3 is due. In the tagged test, advance the clock without sending the sweep signal. Read the lease before issuing a fresh H2, assert `lease_not_held` and null data, then signal the sweep and read the uncertain state. Pair this with pre-deadline success and keyed replay after the lease is cleared. While expired `handing` awaits the sweep, a new claim receives `state_conflict`; H5 supplies the explicit return path to `not_handed`.

**Rationale** — Millisecond comparisons match the existing deadline index and store timestamp shape. Letting an expired `handing` delivery be claimed directly could repeat a provider effect of unknown outcome. The dated receipt remains recoverable on either side of the deadline. The receiver checks delivery, epoch, key and deadline before dispatch and treats a replayed claim as historical unless it has a current authority observation. For this cut, leave uncertain claim recovery to expiry and reconciliation.

**Alternatives** — Inclusive confirmation makes H2 and H3 eligible at equality. Basing expiry on an updated time or current policy can alter an already committed deadline. Authorizing dispatch solely from the original claim receipt cannot distinguish confirmation or expiry.

## Keyed receipt reuse

**Decision** — Reuse `writePolicy`, the default `["session", sessionID]` scope, `findRetry`, and the reservation lifecycle. A changed operation or body yields `retry_key_reused`. Use a focused replay callback for handover authorization on reconcile and any claim grant check needed because of visibility order. Confirm replay recovers the historical result after session authorization without rerunning lease validation.

**Rationale** — `invoke` checks committed receipts before calling handlers, and it reserves the result in the same transaction as the mutation. The CLI's `executeWriteMode` and attempt journal preserve the original request body/key across reply loss. Confirm recovery goes through this path with a separate key from H1.

**Alternatives** — A second receipt table repeats storage and conflict semantics. Fresh confirm after reply loss tries to use a cleared lease. Replaying reconcile by re-entering the action would append evidence again or reject a delivery whose state already changed.

## Sweep and OI-36

**Decision** — Reuse `messaging/deadlines` with `(deadline_ms, handover_uncertain, delivery ID)`. Treat that entry as a wake-up. Populate the handover due item from the matching current lease, carry its epoch through the existing single-instant collection/recheck, and compare it to the loaded lease on write. Keep the existing key layout and retire the entry on confirmation or expiry. Cover a stale sampled entry with a different epoch, including a forced same-deadline replacement control. Apply the specified rule order in `core.ruleOrder`: session lease, retirement, not begun, delivery stalled, then handover uncertainty, preserving the relative ordering of other rules. `CompareDue` orders subject IDs within a rule.

**Rationale** — The current index key layout is fixed at unsigned integer/string/string. Sweeping a current due lease is deterministic and survives restart. Existing `Sweeper.applyInstant` re-collects per instant and rechecks in the write transaction. H3 only updates its facet, lease, age baseline and record metadata. Inspect ordered mutation callbacks because the sweeper sorts the observation names. Current session expiry stalls held work inline. Cover the existing `delivery_stalled` priority with a comparator fixture and observe the inline stall separately in the real tied sweep.

**Alternatives** — Full delivery scans scale with all stored deliveries. A second scheduler introduces a second timing authority. Applying an old due candidate without reading the delivery can expire a confirmed or newer lease.

## Lead alert routing

**Decision** — When H3 expires the lease, publish a plain `handover_uncertain` alert through the existing `PublishAlert` path with the delivery and optional request link. Select the current live lead of the delivery's own project through the existing membership lead lookup.

**Rationale** — The existing publisher writes the alert in the sweep transaction and membership resolves the lead from current D42 standing. The lease epoch still fences H3 and supplies the existing alert payload's `episode` value. Verify the current lead reads an alert after expiry, with a pre-deadline sweep on the same fixture as the no-alert control.

**Deferral** — The 2026-12-04 cap cut defers manager per-episode alert deduplication, its delayed-publication epoch check and its tests to the follow-up on #138.

## Reconcile authority, evidence and disclosure

**Decision** — In the shared session-keyed `message.reconcile` handler branch on `facet`. For handover, require the delivery recipient or a live current lead of the parent message's project, plus the effective `reconcile` grant. Use D42 through `CurrentLead`. Use the existing evidence `reference` to resolve a trusted provider record through a controller-side verifier. Validate the evidence kind and the record’s effect key against the requested outcome and stored delivery. H4 requires a verified receipt. H5 requires a record of conclusive rejection for the disputed dispatch’s epoch, or a record of provider-enforced deduplication for the stable key. On a fresh H5 compare the provider record’s epoch to the current uncertain handover epoch. On keyed replay verify the original intent using the epoch in the saved delivery result and check current delivery identity, authority and redaction. Return that result without reapplying H5. Avoid including evidence or notes in nonparty results, including replays.

**Rationale** — Evidence kinds already exist in `reconcileShape`; facet selection and scoped validation are missing. The shared pipeline checks the operation grant on replay, and the operation hook adds delivery-specific checks. Sender/recipient party status governs evidence visibility separately from lead authority. A key proves correlation; provider evidence also has to establish the claimed fact. Give the controller a read-only verifier over provider records already available locally so the write transaction performs no provider network I/O. The tagged controller reads the same fixture-owned ledger that the double updates before returning a result. Keep that ledger available across fixture controller reopen so receipt replay can verify the original reference. The controller rejects an unresolved reference, unavailable verification, a caller assertion without provider backing, and an epoch mismatch as insufficient proof. Shared validation maps an omitted required `/evidence` to HTTP `request_invalid` and CLI `usage_invalid`. A well-formed object lacking the matching key or sufficient proof yields `state_conflict`.

**Alternatives** — Applying consumption's destination evidence helper would admit unrelated kinds. Using a caller-supplied project or treating operator status as standing broadens authority. Re-evaluating H4/H5 state during replay would make a successful write unrecoverable.

## Shared attempt recovery

**Decision** — In `internal/cli/recovery.go`, use the existing MCP tool replay binding to inspect the stored `message.reconcile` intent before dispatch. The `message_reconcile` tool can recover the consumption facet. Refuse a handover facet locally as `usage_invalid`, with zero HTTP calls. Test a successful consumption attempt on the same fixture. Keep the existing session, conversation and project checks. This enforces D51, and MCP parity remains deferred under #138.

**Decision** — Persist the confirm attempt before its first send. On receiver startup, after binding the session and before the poller can dispatch, use the existing journal reader to find unsettled `wake.handover_confirm` attempts for the bound origin, conversation, project and session. Read the delivery and epoch from the stored body. Replay unsettled attempts through the existing attempt lock with the original key. The round-2 first-send exception allows a zero-byte first-send failure after provider acceptance to settle the confirm intent. Recover that case through lease expiry to `handover_uncertain` and reconciliation with the provider receipt. In the separate WP04 committed-reply-loss case, restart only the receiver with the same controller and local journal and recover the committed H2 even if the inbox no longer shows a lease. The controller-reopen vector separately exercises durable server receipt replay.

**Rationale** — An in-memory attempt reference disappears with the receiver. The journal already holds the scope, operation, original key and body. Recovery of that intent performs only H2, so it needs no second H1 or provider dispatch.

## Pending-age compatibility

**Decision** — Read absent `pending_since` from `updated_at`. Materialize it before handover updates the record, initialize it on new pending rows, and reset it on actual re-entry to pending. Exercise the same pending-entry logic through live consumption reconciliation and the fixture-only D5 defer transition. Read back the preserved legacy age after a handover write and the reset age after strict reopen. Widen the live shape and format-3 override in `migrate/frozen.go`, preserving older shapes.

**Rationale** — `PendingBefore` currently reads `updated_at` and storage stamps it on every record write. An optional field separates pending age without a migration, following D51/D66. A rollback after population uses the pre-write snapshot. Current `work.defer` behavior exists only as a seeded D5 test fixture.

**Alternatives** — A bulk rewrite or format 4 breaks the approved cut. A read fallback alone loses legacy age on the first handover write. Using `created_at` loses pending re-entry age.

## Provider acceptance at the wake receiver

**Decision** — Add a small acceptance-bearing provider dispatch seam used by the production `supervisor` path. Supply the optional dispatcher at supervisor construction from the tagged attach fixture. Call the double only after a fresh validated H1, passing the delivery, epoch and committed effect key. Return explicit acceptance, conclusive rejection or ambiguity. Keep ordinary `mcpPeer.notify` hints independent. Read the existing inbox handover projection and evaluate handover candidates separately from the in-memory `hinted` set, so a hint cannot suppress an eligible H5 retry. With the acceptance seam unavailable, continue hint behavior and leave external handover disabled. Test tracing from the real receiver and keep the hosted seam closed. Start IC-04 by measuring one end-to-end receiver trace, including the ledger bridge and restart recovery, before allocating the rest of the concern.

**Rationale** — `supervisor.live` starts `poll`, which reads the inbox and emits idempotent hints. `mcpPeer.notify` only acknowledges writing to the channel. The harness `providerDouble` models effect counts and dedup, and its current `provider_handover` action is outside the receiver. Its `failed` flag models a job the provider accepted and later recorded as failed; the active Slice 1 vector (docs/design/slice-1-contracts/vectors/work.json, around line 9867) and double_test.go require one counted effect and a failure receipt for it, so keep that meaning unchanged. Add distinct dispatch outcomes for conclusive rejection and ambiguity, and count dispatch calls separately from applied effects. An accepted-then-failed job never supplies retry proof. Conclusive rejection applies zero effects. An ambiguous result can hide an applied effect, so it carries no conclusive rejection proof. A duplicate receipt is acceptance only when the provider explicitly confirms the original effect under the same key. Connect or mirror that ledger at the receiver boundary so independent gate-removal tests can observe claim-before-send and accepted-before-confirm. Use private receiver transport within the D51 boundary.

**Alternatives** — Treating a write as provider acceptance masks ambiguous outcomes. A vector that separately calls the HTTP endpoints and invokes the ledger proves server fencing and provider dedup, while a receiver integration check is needed to prove sequencing. Live hosted acceptance requires the deferred seam.

## Production logging

**Decision** — Register `lease_not_held` as a code and `handover_uncertain` as a rule in `internal/api/observe.go: serverLogger`. `internal/platform/log.go` renders values using those allowlists. Check both literal values from real controller output and validate the matching Slice 5 shapes, last-change projection and refusal counter. Platform starts at 1,901 lines against 1,910, with a 2-line contingency in the plan for any shared logger adjustment.

## Vector placement and pins

**Decision** — Promote the seven existing IDs from their parked states, preserving vector files. Use human one-based step 3 in `ho-uncertain` to advance to equality with sweep held, read the lease and submit the fresh confirm. Use step 4 to explicitly sweep and read back uncertainty. In the existing inbox read, assert that the current lead sees an alert matching the rule and delivery. Use step 11 in `ho-retry-same-key` for committed reply loss/reopen/replay with step 12 for exactly one applied provider effect, and step 9 in `ho-uncertain` for CLI reconcile and attempt-only recovery. Preserve the own-project HTTP lead success at step 17 in `ho-reconcile-scope`. Extend `seat-http-pipeline` on both paths, with lockout `busy` and null data. Update assertions, bindings and pins together. Activate `ho-guards` with the runtime catalogue and D44 delegation in IC-02. `checkCoverage` requires catalogue coverage and `LiteralCICodes` excludes parked vectors. IC-04 activates the remaining six.

**Rationale** — The parked vectors already hold case F, the scope fixtures and the durable evidence readback. The relay in `internal/contracttest/run/relay.go` can drop a response after upstream execution. Use its path-scoped behavior or the smallest fixture extension that can capture commit, restart and replay through the production paths inside the required step. Capture the controller clock and lease at equality before signaling the sweep. Reuse the tagged clock’s separate move and sweep controls instead of the parked wait action, which sweeps synchronously. CI trace pointers use zero-based indices.

**Alternatives** — Separate vector files duplicate setup and exceed the approved scenario placement. A retry with a different request key falsely tests a fresh write. A provider ledger success alone does not prove that the receiver observed it.
