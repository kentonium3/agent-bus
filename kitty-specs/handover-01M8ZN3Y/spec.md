# Mission Specification: 4f.1 wake handover claim, confirm and reconcile

**Mission Branch**: `kitty/mission-handover-01M8ZN3Y`  
**Created**: 2026-12-04  
**Status**: Draft  
**Input**: Confirmed lead brief, authority and cap rulings, and approved cut at `927d0916` for Slice 4f's handover requirement (FR-005 in the parent slice).

## Intent Summary

- **Actors.** The wake receiver acts for the recipient session to hand a delivery to an external provider. The recipient can continue to act on the message and can resolve an uncertain handover. The current lead of the delivery's project receives alerts and can also resolve uncertainty.
- **Trigger and outcome.** When a delivery is eligible for external handover, the receiver claims a timed lease before sending and confirms after the provider accepts. The delivery remains available for normal acknowledgement or work actions. If the lease ends without confirmation, the sweep marks the handover uncertain and raises an alert. The recipient or lead can then record completion or make a verified retry possible.
- **Rules.** The recipient needs the wake grant and a clear seat hold to claim. Confirmation is fenced by holder, epoch and deadline. Reconciliation requires current authority and proof tied to the original effect key. The same effect key follows the delivery across attempts.
- **Boundary.** This mission delivers Slice 4f.1 with HTTP and CLI recovery and provider doubles. Hosted launch stays closed.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Claim and confirm a handover (Priority: P1)

The wake receiver hands a message to the external provider for the recipient. The recipient can still begin and finish an assigned request after the handover.

**Why this priority**: A persisted claim gives the receiver authority to send and a matching confirmation records that the provider accepted the delivery.

**Independent Test**: Run the wake receiver with a recipient, a pending work delivery and a provider double. Trace the committed claim, provider acceptance and confirmation, then run work begin and finish.

**Acceptance Scenarios**:

1. **Given** an eligible recipient and a pending work delivery, **When** the receiver claims and the provider accepts, **Then** the trace shows the claim before dispatch and confirmation after acceptance, the handover is `handed`, and the recipient can begin and finish the work.
2. **Given** the same seated fixture with a committed operator hold, **When** the receiver tries to claim, **Then** the route returns `operator_stopped` and there is no provider call. Release the hold and verify a claim and provider call on that fixture.

---

### User Story 2 - Expire an unconfirmed handover and alert the lead (Priority: P2)

The lead learns that a delivery may have reached the provider when its confirmation never committed. The recipient's session and work claim are preserved by handover expiry.

**Why this priority**: The lead needs a recovery signal before anyone considers sending the delivery again.

**Independent Test**: Seed a committed handover lease, keep the recipient's session live and advance a controlled clock to the deadline. Observe the production sweep, delivery and lead inbox.

**Acceptance Scenarios**:

1. **Given** a current unconfirmed lease and live lead, **When** time reaches the deadline and the sweep runs, **Then** a fresh confirm at equality receives `lease_not_held`, the handover becomes `handover_uncertain` and the lead receives an alert identifying the delivery. The handover rule preserves consumption, work claim and session. A matching fresh confirm strictly before the deadline succeeds on the same fixture.

---

### User Story 3 - Reconcile with provider evidence (Priority: P3)

The recipient or current project lead resolves uncertainty using proof of the original provider effect. The recipient can recover a lost command reply through the same attempt.

**Why this priority**: Recovery lets authorized parties finish the handover or retry it safely after an ambiguous outcome.

**Independent Test**: Seed an uncertain delivery and run HTTP and CLI recovery with the same evidence and authority fixtures. Lose the initial CLI reply after commit and recover by attempt reference.

**Acceptance Scenarios**:

1. **Given** an uncertain handover, **When** an authorized caller provides a matching receipt, **Then** the handover becomes `handed` and recovering the committed CLI attempt records no second reconciliation. With matching rejection or provider-enforced deduplication proof, `safe_to_retry` makes the same delivery claimable under its original effect key. Repeat on the same fixture with invalid proof and with ineligible callers to verify refusal.

---

### Edge Cases

- A second fresh claim during an active lease is busy. A stale epoch or fresh confirm at or after the exact deadline cannot complete the handover. An already-committed confirm remains recoverable by its original request key after restart.
- A committed claim receipt can outlive the dispatch authority it describes. A hold racing a new claim is decided in the claim write transaction, and an expired or superseded receipt grants no new dispatch authority.
- Session expiry and handover expiry can share a deadline. Session and consumption changes caused by their own rules are distinguishable from the handover rule's effects.
- A provider can accept a dispatch while the response is lost. A successful channel write alone supplies no acceptance. Process exit and absent provider history supply no retry proof.
- A lead can lose standing or a caller can lose `reconcile` before a replay. A lead with authority to reconcile can still be a nonparty to the delivery.
- A legacy delivery can lack `pending_since`. A handover write must preserve its original pending age even when that write changes `updated_at`.

## Requirements *(mandatory)*

Each check exercises the production entry point or the active contract gate. Use a success control on the same fixture for any refusal, absence or preservation check. For a check spanning independent changes, disable each change in turn and show that its corresponding assertion fails. These checks apply the acceptance-criteria non-vacuity tactic.

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Claim an eligible handover | As the wake receiver, I need keyed `POST /v1/wake/handover-claim` (`wake.handover_claim`) to commit H1 for the recipient session with `wake`. Check the bound seat's operator hold in the same write transaction, before dispatch. A successful claim moves `not_handed` to `handing`, advances the existing epoch, sets the holder and policy deadline, and returns delivery, epoch, deadline and the existing stable effect key. Missing or nonrecipient delivery returns `not_found`, missing `wake` returns `forbidden`, a hold returns `operator_stopped` with seat data, an active lease returns `busy` with remaining seconds, and terminal consumption or ineligible handover returns `state_conflict`. **Check.** Observe a persisted HTTP claim, then vary caller, grant, hold and state on the same fixtures. Verify release permits the previously held claim. | High | Open | [build] | no |
| FR-002 | Confirm provider acceptance | As the wake receiver, I need keyed `POST /v1/wake/handover-confirm` (`wake.handover_confirm`) after provider acceptance. A fresh H2 confirmation requires `handing`, the current recipient lease holder, a matching epoch, and server time strictly before the deadline. Success returns the delivery as `handed` and clears the lease while preserving consumption. Missing or nonrecipient delivery returns `not_found` under the route's visibility guard. On a visible delivery, absent, stale, mismatched or expired lease authority returns `lease_not_held`. **Check.** On the same fixture, prove a committed pre-deadline confirm and refusal on holder/epoch mismatch and at exact deadline equality, with durable readback and case F work begin/finish. | High | Open | [build] | no |
| FR-003 | Replay keyed writes | As the wake receiver, I need the shared session-scoped request-key contract on both routes. Identical committed requests recover the original result with `replayed: true`, without a second lease acquisition or confirmation. A key reused with a different operation or intent returns `retry_key_reused`. A committed confirm reply can be recovered even after the lease is cleared or its deadline has passed. A claim receipt represents the original epoch and deadline. **Check.** Repeat a committed claim and compare epoch/deadline, then suppress a committed confirm reply, reopen and recover by the same key and epoch. Exercise changed intent and operation with the original key. | High | Open | [build] | no |
| FR-004 | Sweep expired handovers | As the recipient, I need the rule sweep to apply H3 once an unconfirmed current lease is due. It writes `handover_uncertain` and clears the active lease while preserving the delivery, effect key, consumption, work claim, pending age and session. A stale deadline cannot expire a newer epoch or a confirmed delivery. Amend OI-36 so equal deadlines run `session_lease`, `retirement`, `not_begun`, `delivery_stalled`, then `handover_uncertain` in their relative order, with subject ID as the within-rule tie-breaker and the other existing rules retaining their relative order. **Check.** Exercise the actual sweep at equality, including a tied batch with opposite subject order and an active work claim. Compare against matching confirmed and unexpired controls. | High | Open | [build] | no |
| FR-005 | Alert the current lead | As the delivery project's current lead, I need a plain `handover_uncertain` alert when a lease expires into uncertainty. Evaluate current lead standing at publication. **Check.** Change lead standing before publication and require the delivery-correlated alert in the current lead's inbox. See the [2026-12-04 amendment](#amendments). | High | Open | [build] | no |
| FR-006 | Reconcile uncertain handovers | As the recipient or live current lead of the delivery's own project, I need keyed `message.reconcile` with `facet=handover` through HTTP and `agent-bus message reconcile --facet handover`. Both actors need `reconcile` and matching provider evidence on execution and receipt replay, with current lead standing under D42. Operators and runners have no independent delivery authority. H4 `done` records `provider_received` for the delivery's effect key and sets `handed`. H5 `safe_to_retry` records matching `provider_rejected` proof that the original can no longer take effect or `provider_idempotent` proof of deduplication enforced by the provider under that key, and sets `not_handed`. Wrong or insufficient proof returns `state_conflict`. The authorized replay of committed success returns the saved decision without reapplying the transition, including CLI recovery with only `--attempt`. R-36 omits evidence and its notes in nonparty views and results, including replay. Consumption reconciliation retains its existing behavior. **Check.** Observe both outcomes, retained evidence for parties and redaction for a nonparty current lead. Exercise missing, wrong-key and wrong-kind proof, same-project/wrong-project and former lead cases, lost grant before replay, and lost CLI reply after commit. | High | Open | [build] | no |
| FR-007 | Preserve pending age in format 3 | As a lead tracking pending work, I need pending age to reflect entry to `pending`. Add optional `pending_since` to the live and frozen format-3 delivery shapes and `messaging-deliveries.schema.json`. Interpret absence as `updated_at`, preserve that age before claim, confirm, expiry or reconcile updates the record, and reset it on re-entry to `pending`, including work defer and consumption reconciliation. Keep format 3 and the existing migration path. **Check.** Reopen a legacy row, observe its original age through the pending reader after a handover write advances `updated_at`, then drive a real re-entry to pending and verify the new age after another reopen. Validate the populated record with both format-3 shapes. | High | Open | [build] | no |
| FR-008 | Wire the wake receiver to the lease | As the recipient, I need the actual wake receiver to obtain a current committed claim before making any external provider dispatch, use the claim's stable delivery effect key on every dispatch and submit the matching confirm only after provider acceptance. A refused, unverified or stale claim yields zero dispatches. A provider rejection, ambiguous result or successful channel write without observed acceptance yields zero confirms. Recovery of a lost confirm uses its existing request intent and does not redispatch. Idempotent wake hints keep their existing behavior. **Check.** Trace the production receiver with a provider double for success, claim failure and missing acceptance on the same fixture. Independently remove the claim gate and the acceptance gate and verify each removal fails its own assertion. | High | Open | [build] | no |
| FR-009 | Promote the lease refusal code | As a caller, I need `lease_not_held` in the live catalogue and shared envelope as `refused`, HTTP 409, exit 2, `data: null`. Delegate literal coverage to Slice 4 under D44 and synchronize the wake envelope mirror and golden. **Check.** Route an invalid-lease confirm and validate its literal result, catalogue mapping, ownership and live envelope, including the mirror and golden, with a valid confirm as control. | High | Open | [build] | no |
| FR-010 | Extend log and status enums | As a lead diagnosing delivery state, I need the D52 log and status contracts to admit `wake.handover_claim` and `wake.handover_confirm` in the operation and last-change names, `handover_uncertain` in the rule and last-change names, and `lease_not_held` in the log code and status code counter. **Check.** Drive claim, confirm, refusal and sweep through live paths, then require each emitted operation, rule and last-change name and a counted refusal to validate at the relevant log or status surface. | Medium | Open | [build] | no |
| FR-011 | Activate and extend contract vectors | As a maintainer, I need active CI coverage for the seven named parked vectors and both HTTP routes in `seat-http-pipeline`, including shared method, version, size, auth and lockout guards with `busy` and null data on lockout. Use the three existing step slots below, synchronize schema and fixture expectations and refresh vector index, parked-ID gate and contract pins. Repin approval and provider proof and preserve R-31 acknowledgement effects. **Check.** Require the seven IDs and both route extensions to execute, including exact deadline, restart and CLI attempt steps. Validate live-contract results and the one-effect count in the gate. | High | Open | [build] | no |
| FR-012 | Record frozen-contract amendment D75 | As a contract maintainer, I need `freeze.md` to record the handover change under D75, after the D74 allocation to 4d. Amend D42 and R-36 for scoped reconciliation and redaction on execution and replay, D44 for delegated refusal coverage, D52 for log/status enums, D63 and D64 for promoted handover contracts and pipeline and lockout coverage, and OI-36 for rule order. Record HTTP and CLI facet widening, the two keyed HTTP schema pairs, and the optional format-3 delivery member. Preserve R-31, D51 and the format-4 refusal pinned by `st-newer-format-3`. Cite D51 and D66 as precedent for additive format-3 fields and treat D69's delivery statement as specific to its slice. **Check.** Require the numbered row and every affected contract and gate to match the live amendments. | High | Open | [build] | no |

**Vector placement for FR-011**

| Existing vector file | Active coverage |
|---|---|
| `handover.json` | `ho-case-f`, `ho-guards`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`. Keep the own-project lead HTTP success in `ho-reconcile-scope` (step 17 as drafted; step 19 after the 2026-12-04 WP04 fix inserted two follow-up join steps, see Amendments). |
| `store.json` | `st-i` verifies the winning epoch, original effect key and persisted evidence. |
| `seat-ready.json` | `sr-claim-paused` verifies the transactional hold refusal. |
| `seat-pipeline.json` | Extend `seat-http-pipeline` to the claim and confirm paths. |

| Extra case | Placement and observation |
|---|---|
| Confirm at expiry | `ho-uncertain` steps 3–4. Set the fixture clock at exact deadline equality, attempt the confirm before the read, and check refusal and the swept state. |
| Lost confirm and restart | `ho-retry-same-key` step 11. Suppress the committed reply, reopen and replay the identical key and epoch. Step 12 counts exactly one provider effect. |
| CLI attempt replay | `ho-uncertain` step 9. Run recipient CLI reconcile, drop the committed reply and recover with only `--attempt`. |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Go line budget and final caps | Limit net growth in formatted Go lines to 700 product, 1,300 test/support and 2,000 total. See the [2026-12-04 amendment](#amendments) for the counting rule. JSON, goldens and Markdown are outside the Go count. The four approved build-gate ceilings are messaging 2,450, wake 2,310, manager 550 and contract/core 1,320. Keep all other caps during the build. The current estimate reflects the approved manager dedup cut. Inform the lead before exceeding any cap. Any cap increase beyond the four approved ceilings requires the lead's ruling. At closeout set each touched cap to `min(build cap, floor(measured × 1.03 + 0.5))`. | Maintainability | High | Open |
| NFR-002 | All vector gates green | All existing vectorgates pass on their configured OS matrix. The candidate Slice 4 gate on Linux and macOS runs all seven activations and the extended pipeline with zero harness gaps and zero declared OS exclusions. Refresh expected counts to reflect active coverage. | Verification | High | Open |
| NFR-003 | Full CI matrix green | Every required CI job passes, including the configured Linux, macOS and Windows matrix legs and the existing native tmux checks. | Verification | High | Open |
| NFR-004 | Closed hosted launch | All handover acceptance runs use terminal fixtures and provider doubles with the hosted-launch seam closed. Observe zero live hosted provider calls and zero launches through the closed seam. | Operational | High | Open |
| NFR-005 | Reuse table-driven fixtures | Cover the guard, evidence and deadline variants with table-driven tests reusing the reconcile and stall fixtures. Place all three added scenarios in the existing vector steps with zero new vector files. | Maintainability | Medium | Open |

The original approved component estimate at `927d0916` is 415–683 product and 725–1,285 test Go lines, for 1,140–1,968 overall. Gated components account for 670–1,165 test lines and ungated support for 55–120. The estimate includes 19–40 Go lines for manager deduplication, split into 4–10 product and 15–30 test lines. The split below records the original sizing baseline. Use the [plan’s running budget](plan.md#size-and-running-budget) for the current estimate.

| Component | Product Go lines added | Test Go lines added | Approved build cap |
|---|---:|---:|---:|
| Messaging | 290–415 | 360–560 | 2,450 (+359) |
| Wake | 82–145 | 135–215 | 2,310 (+110) |
| Manager | 8–18 | 25–60 | 550 (+11) |
| Contract/core | 8–18 | 10–25 | 1,320 (+20) |
| Storage | 4–12 | 15–35 | 3,350 |
| API | 5–18 | 80–145 | 2,125 |
| CLI including cmd | 18–42 | 45–95 | 5,889 |
| Membership | 0–12 | 0–20 | 4,925 |
| Status | 0–3 | 0–10 | 1,700 |
| Platform, identity, governance, roster, install, service, launcher | 0 | 0 | Existing caps |
| Ungated support | 0 | 55–120 | Ungated, included in the total |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Lean review | Use the lean rules. Cap reviews at two rounds per checkpoint and fold in only findings likely in normal use or involving data loss, corruption, secret leakage or security. Escalate remaining blockers to the lead. | Process | High | Open |
| C-002 | Implementation and review roles | Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the Claude fallback for implementing a WP (Claude Opus implements), Codex reviews that WP (the most capable Codex model, read-only). If no qualifying reviewer (a different model at the implementer's tier or higher) can complete the review, the WP parks until one is available; there is no degraded-review branch. Each review record names the models actually used (Kent ruling 2026-12-04; lead ruling 2026-12-04 06:42Z). | Process | High | Open |
| C-003 | D51 MCP boundary | Keep MCP untouched under D51. The 4a MCP reconcile facet and attempt behavior retain their current scope. Synchronizing the shared wake envelope mirror and golden is contract maintenance under FR-009. | Compatibility | High | Open |
| C-004 | Store format boundary | Keep store format 3, with no migration step for `pending_since`. For rollback to a pre-change strict reader after the member has been populated, use a pre-write snapshot under the existing fix-forward and snapshot-restore policy. The restore proof is recorded in the [Charter Check](plan.md#charter-check). | Compatibility | High | Open |

### Key Entities *(include if the mission involves data)*

- **Delivery** — recipient session, project through the parent message, separate handover and consumption facets, original effect key, evidence and pending age.
- **Handover lease** — holder session, ordered epoch and absolute deadline for one claim. The epoch fences confirmation and identifies an uncertain episode.
- **Keyed receipt and attempt** — the original result for a session-scoped request key and intent. The CLI attempt retains the original reconcile intent for recovery.
- **Provider evidence** — receipt, conclusive rejection or provider-enforced deduplication proof bound to the original delivery effect key.
- **Uncertain episode and alert** — an unconfirmed lease expiry correlated by delivery and epoch, with an alert routed to the delivery project's current lead.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001** — Case F records one committed claim before the provider call and one confirmation after acceptance. The same delivery can complete work begin and finish. The same fixture under hold records zero provider calls and can dispatch after release - [build] · no-op passable: no
- **SC-002** — At exact deadline equality, a fresh confirm produces HTTP 409 with `lease_not_held` and null data and the sweep records the delivery as uncertain. A pre-deadline confirm succeeds on the same fixture. A tied batch follows the amended order and readback shows that handover expiry preserved consumption, work claim and session. The delivery project's current lead at publication receives the plain `handover_uncertain` alert. See the [2026-12-04 amendment](#amendments). - [build] · no-op passable: no
- **SC-003** — After suppression of a committed confirm reply and restart, the same key and epoch yield the original confirmation with `replayed: true`. The provider double counts exactly one applied effect across both dispatches under the original key. Claim replay keeps the original epoch, and conflicting reuse returns `retry_key_reused` - [build] · no-op passable: no
- **SC-004** — The HTTP own-project lead reconciliation and CLI recipient reconciliation both succeed with matching proof. Recovery with only `--attempt` returns the CLI decision with one stored evidence entry. The same fixtures demonstrate both outcomes, reject wrong-scope callers and invalid proof, reject replay after loss of authority, and show evidence to a party while omitting it for an authorized nonparty - [build] · no-op passable: no
- **SC-005** — A legacy format-3 pending delivery retains the original age after handover writes advance its update time. One re-entry to pending resets the age, which survives strict candidate reopen. The populated live and frozen shapes validate, and the format-4 refusal control still passes - [build] · no-op passable: no
- **SC-006** — The active vector run executes all seven newly enabled IDs, both route additions and all three named extra steps with zero gaps. Live log and status observations validate the handover operations, expiry rule and refusal counter, and D75 records the corresponding frozen amendments - [build] · no-op passable: no
- **SC-007** — The delivered candidate passes SC-001 through SC-006 with zero hosted launches or live provider calls. Every configured vector and CI job passes. Measured Go growth meets all three hard limits, and every touched final cap equals the approved closeout formula - [build] · no-op passable: no

## Assumptions

- The mission's creation date uses UTC from its metadata. The approved estimate is based on `927d0916`. The earlier 4f draft is background.
- The H1–H5 lifecycle and published project policy supply the handover duration, with the 300-second default. Fixtures can advance the clock to exact equality while keeping the recipient live and can suppress a reply after commit.
- The parked confirmation request carries the delivery ID and handover epoch. The wake receiver observes provider acceptance before invoking it. Provider evidence for recovery uses the existing reconciliation evidence shape.
- The approved cut calls for a deterministic OI-36 extension. This spec places the new rule after `delivery_stalled` while preserving the existing rules' relative order.
- Provider doubles can distinguish acceptance, rejection, ambiguous delivery and duplicate suppression under a stable key. Terminal fixtures and provider doubles can exercise the production receiver with the hosted seam closed.
- D75 is the lead's assigned amendment number. If merge order creates a collision, the second merger renumbers its row.

## Out of Scope

- Slice 4f.2 review runs, the `work.assign` review trigger and hosted reviewer execution. That work waits for 4e.
- Issue #138 MCP parity, including the 4a MCP facet widening, `ho-mcp-parity` and a D51 amendment.
- Issue #138 store format 4 and a strict migration for `pending_since`. Reconsider only with a future incompatible store change.
- Hosted launch, opening the hosted seam and live hosted acceptance.


## Amendments

### 2026-12-04

This amendment records the "lead ruling 2026-12-04" at 05:15Z.

- **FR-005 and SC-002.** The original spec required a held alert's epoch to remain uncertain at publication and described per-epoch manager deduplication as the default. The lead's 04:30Z rule cut both manager deduplication and the held-alert epoch freshness check. Publish a plain `handover_uncertain` alert and evaluate current-lead routing at publication.
- **NFR-001.** The binding measure for the product, test/support and total limits is net growth from `927d0916` in formatted physical Go lines, using the same line count as `TestSizeGate` for product, tests and support, including ungated fixture-only support. The three limits remain 700, 1,300 and 2,000 respectively. Record gross added and deleted lines and the net change in the ledger.
- **2026-12-04 (Kent ruling, via the lead 05:29Z).** C-002 now keeps reviews cross-provider: Codex implements and Claude Sonnet reviews; if the OpenAI filter forces the Claude fallback (Opus implements), Codex reviews that WP read-only; if no qualifying reviewer (different model, implementer's tier or higher) can complete the review, the WP parks until one is available, with no degraded-review branch (lead ruling 2026-12-04 06:42Z, resolving analysis finding C3 against the charter's reviewer-tier rule). This replaces the lead's earlier 2026-12-04 park ruling.
- **2026-12-04 (acceptance, orchestrator).** FR-011's step reference: WP04's fix round (8605558) repinned `ho-reconcile-scope`'s joins to the live workspace-first-use shape and inserted two follow-up join steps, so the own-project lead HTTP reconcile success moved from step 17 to step 19 (CI checks zero-based index 18). The covered behaviour is unchanged.
- **2026-12-04 (lead ruling 09:06Z, WP04 budget).** NFR-001's limits are rebalanced within the unchanged 2,000 overall: product <= 560 and test/support <= 1,440 (net formatted Go lines from `927d0916`, as A1 defines). The leased/stalled H5 poller retry is deferred to #138. Later, the second merger after 4d set the contract cap to its exact measured 1,321 (lead ruling 11:25Z).
- **2026-12-04 (lead ruling 13:14Z, pre-merge).** The post-merge round folded finding 4 (H1 now checks terminal consumption and handover state before the active lease, matching surfaces.md) and a Windows fix (the receiver trace skips on a declared `os:` exclusion). The lead allowed test/support up to 1,455 for these. Final mission net growth: product +517 of 560, test/support +1,444 of 1,455, overall +1,961 of 2,000.
