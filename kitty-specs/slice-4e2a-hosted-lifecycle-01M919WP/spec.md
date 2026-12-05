# Mission Specification · Slice 4e.2a hosted seat lifecycle and closeout (launch stays closed)

**Mission Branch**: `kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP` → `feat/slice-4e2a-hosted-lifecycle`  
**Created**: 2026-12-04  
**Status**: Draft  
**Input**: Lead order 2026-12-04 19:52Z: "specify 4e.2a (offline: attach, readiness, resume, stop and closeout; launch stays closed), per the 4e.2 split."

## Intent Summary

*Confirmed by the lead on 2026-12-04 at 19:54Z (Decision Moment 01M919XJDWVFGN7Q3FXHR8RTE0), with the change to the tool pre-allow scope call recorded below.*

Slice 4d creates exactly one T3 thread for a hosted reservation. Slice 4e.1 proved that create against real T3 v0.1.11 for both providers. Neither slice binds that thread to a bus seat or runs its lifecycle.

This slice adds the hosted seat lifecycle:
- **attach:** bind the thread to the exact reservation, seat and launch;
- **readiness:** prove a fresh, launch-bound readiness challenge;
- **resume:** continue the same conversation under a new launch binding;
- **stop:** stop the current run;
- **lost-reply closeout:** find out what happened after a lost reply.

It also adds two guards that keep one thread per reservation and bind the target:
- the **two-homes guard**: a second CLI home must never create a second thread;
- the **origin check**: the transport binds on origin as well as environment ID.

Everything is proven offline against the T3 double for both providers (Claude Code and Codex). Hosted launch stays closed in shipped builds, as in 4d: the lifecycle is reachable only through the tagged test hook. Opening launch, the shipped pairing command and every live proof belong to Slice 4e.2b.

**Primary actor:** the bus controller acting for the operator (Kent). The driver session builds and verifies it.  
**Trigger:** a hosted reservation has its one T3 thread from 4d, and the bus must turn it into a working seat and later resume, stop or close it out.  
**Rule that always holds:** a lifecycle step either reaches an affirmed state on affirmative evidence, or the reservation stays uncertain with its pending deliveries retained. Nothing reusable is ever sent into a T3 turn.

## User Scenarios & Testing

### Story 1 · Attach a hosted thread and prove fresh readiness (P1)

The controller has a reservation whose T3 thread exists. It binds that thread to the reservation's seat and to a new launch. It then obtains readiness evidence that answers a challenge minted for that launch alone. Only then does the seat count as ready and receive deliveries.

**Why this priority:** without attach and readiness, a hosted thread can never become a seat. Every later step depends on knowing which launch is live.

**Independent Test:** against the T3 double, for each provider, attach a seeded reservation and answer its fresh challenge, and the seat becomes ready. Repeat with a stale, replayed or mismatched challenge, or with another thread or launch, and readiness is refused with the seat not ready and nothing delivered.

**Acceptance Scenarios:**
1. **Given** a reservation with its one thread, **When** the controller attaches it and the thread answers the fresh challenge, **Then** the seat becomes ready, bound to that reservation, thread and launch.
2. **Given** a ready seat, **When** a challenge from an earlier launch is presented again (for example copied from a transcript), **Then** readiness is refused.
3. **Given** a challenge answered from a different thread, launch or reservation, **When** the controller checks readiness, **Then** it refuses and delivers nothing.
4. **Given** everything the bus sent to the thread during attach, **When** it is scanned, **Then** it holds no operator bearer, session bearer, pairing bearer or other reusable secret.

### Story 2 · A lost reply never releases a reservation on uncertainty (P1)

The controller sent a turn and lost the reply: a crash, a timeout or a dropped connection. On reopen it finds out what happened by matching the turn's own message identity against the thread's runs. It releases or resumes only when the evidence affirmatively shows the run ended and nothing remains. In every other case the reservation stays uncertain, its deliveries are kept, and the operator is told to reconcile.

**Why this priority:** releasing on a guess could lose deliveries or leave two live runs. This is the closeout half of the one-thread-per-reservation promise.

**Independent Test:** against the double, for each provider: lose the reply after the turn is recorded and before the reply arrives. The run is found by message identity, and the outcome follows the evidence. With missing, mismatched or still-active evidence, the reservation stays uncertain, the deliveries are retained, and there is no release.

**Acceptance Scenarios:**
1. **Given** the turn's message identity was recorded before dispatch, **When** the reply is lost and the controller reopens, **Then** it locates the matching run in the exact thread projection.
2. **Given** the matching run has ended and the post-end evidence shows nothing pending, **When** closeout runs, **Then** the reservation is released or resumed as the operation requires.
3. **Given** the run is still active, the projection misses or mismatches, or the evidence is ambiguous, **When** closeout runs, **Then** the reservation stays uncertain, its deliveries are retained, and operator reconciliation is reported.

### Story 3 · Exactly one thread per reservation, even across two CLI homes (P1)

The same operator and retry key used from two CLI homes must never produce two threads. The second home refuses before creating anything.

**Why this priority:** the 4d known limit ("two homes can each create a thread") breaks the core invariant once launch opens.

**Independent Test:** against the double, run the create from home A, then from home B with the same reservation and retry key. Home B refuses and the double records exactly one create.

**Acceptance Scenarios:**
1. **Given** home A has claimed the hosted create for a reservation, **When** home B attempts it, **Then** home B refuses with zero T3 creates.
2. **Given** no claim exists, **When** home A creates, **Then** the create proceeds exactly as in 4d.

### Story 4 · Resume keeps the conversation under a new launch (P2)

A seat that stopped or crashed resumes on the same thread and seat title. The provider conversation continues, the earlier context is kept, and the seat gets a new launch binding and fresh readiness. The old launch's binding and challenge stop working.

**Independent Test:** against the double, resume an attached seat. The same thread and title continue without fresh context, a new launch is bound, the old challenge is refused, and the new one is accepted.

**Acceptance Scenarios:**
1. **Given** an attached seat, **When** it resumes, **Then** the same thread continues, the conversation context is kept, and a new launch binding is created.
2. **Given** a resumed seat, **When** the previous launch's challenge or binding is presented, **Then** it is refused.

### Story 5 · Stop maps every non-final outcome to uncertain (P2)

The operator stops a seat. The controller stops the exact run. A stop is affirmed only when the exact projection shows that run in a terminal state. If T3 reports `releasing`, reports a shared or still-pending release, or the reply is lost, the result is uncertain and later lifecycle steps stay fenced.

**Independent Test:** against the double, stop a running seat. A terminal run gives an affirmed stop. A `releasing`, pending or lost-reply stop gives uncertain, and a following resume or release is refused until affirmative evidence arrives.

**Acceptance Scenarios:**
1. **Given** a running seat, **When** the stop is confirmed by a terminal run state, **Then** the stop is affirmed.
2. **Given** a stop whose outcome is `releasing`, shared-pending or unknown, **When** the controller records it, **Then** the reservation is uncertain and resume or release is refused until affirmative evidence arrives.

### Story 6 · A seat may call bus commands, and nothing else runs unasked (P2)

Each hosted seat is set up so the provider pre-allows exactly the bus commands. Any other tool still asks for approval. This is Kent's ruling of 2026-12-04, recorded in the Intent Summary change below.

**Independent Test:** against the double, for each provider, the exact allowlist the controller requests equals the declared bus-command set, with nothing added or missing.

**Acceptance Scenarios:**
1. **Given** a hosted seat for either provider, **When** it is set up, **Then** the requested pre-allowed set equals the declared bus-command set exactly.
2. **Given** a tool outside that set, **When** the seat setup is inspected, **Then** that tool is not pre-allowed. 4e.2b's live run proves it still prompts.

### Story 7 · The live harness gets its offline hardening (P3)

The 4e.1 post-merge reviews deferred five offline, test-only hardening items in the live harness. They land here, so 4e.2b's live run starts from a harness that already has them.

**Independent Test:** each item has an offline test that fails before the change and passes after it.

### Edge Cases

- A challenge answered twice, or answered after its launch was superseded by resume.
- A readiness answer that arrives after the challenge's validity window.
- A reply lost at each recorded point: after the journal records the turn, after T3 commits it, and after the reply.
- A run that is still `waiting` or `queued` at closeout time.
- A stop issued twice, a force-stop that re-runs on whatever is current, and a stop with a newer run (`superseded`).
- Two homes racing the create claim at the same moment.
- A T3 endpoint whose environment ID matches but whose origin differs.
- A provider with no per-tool pre-allow control at the pinned T3 version (see C-007).

## Requirements

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Attach binds one thread | As the controller, I want attach to bind a reservation's one T3 thread to that reservation's seat and to one new launch, and to refuse a thread, reservation or launch that does not match, before any delivery, so that a seat is never wired to the wrong conversation. | High | Open | [build] | no |
| FR-002 | Fresh launch-bound readiness | As the controller, I want readiness to require the answer to a challenge minted for this launch only, that is single-use and expires, so that a stale, replayed, copied or mismatched answer is refused and the seat is not ready. | High | Open | [build] | no — paired with the fresh-answer acceptance row on the same fixture |
| FR-003 | Nothing reusable enters a turn | As the operator, I want every payload the bus sends to a hosted thread to carry no operator bearer, session bearer, pairing bearer or other reusable secret, so that T3 persistence and provider-cloud forwarding never expose a usable credential. | High | Open | [build] | no — the canary scan is paired with a planted positive control |
| FR-006 | Lost-reply closeout | As the controller, I want the turn's caller message identity recorded before dispatch and matched to the run in the exact projection on reopen, and release or resume to happen only on affirmative post-end absence evidence, otherwise uncertain with deliveries retained and operator reconciliation reported, so that a lost reply never releases on a guess. | High | Open | [build] | no |
| FR-008 | Origin binding | As the operator, I want the transport to refuse a T3 target whose origin differs from the bound one even when its environment ID matches, so that an origin flip-flop cannot redirect a credential. | High | Open | [build] | no — paired with the matching-origin success row |
| FR-009 | Bus-commands-only pre-allow | As the operator, I want each hosted seat's provider to pre-allow exactly the declared bus-command set, with every other tool still asking for approval, and a vector to assert the exact set per provider, so that a seat can work unattended on the bus and nowhere else. The carrying mechanism is chosen in plan research (C-007). | High | Open | [build] | no |
| FR-010 | Launch stays closed | As the operator, I want hosted launch to stay closed in shipped builds, with the lifecycle reachable only through the tagged test hook and the existing closed-admission vectors unchanged, so that nothing in this slice opens hosted seats. | High | Open | [ratchet] | yes — paired with the tagged-hook lifecycle vectors on the same fixture |
| FR-011 | Double covers the lifecycle | As the driver, I want the T3 double to model, at the v0.1.11 shapes, turn dispatch into an existing thread, stop and interrupt, force-stop outcomes including `releasing`, and run projection with the run's user message identity, so that every lifecycle requirement is proven offline. No fault framework is added. | High | Open | [build] | no |
| FR-012 | Both providers | As the operator, I want every lifecycle requirement (FR-001 to FR-009) proven for both Claude Code and Codex, so that neither provider ships unproven. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Secrecy | 0 canary hits for the pairing code, operator bearer, session bearer and pairing bearer across every new channel. That covers output, logs, status, the request log, snapshots, turn payloads sent to the double, journal records and evidence. Each scan has a planted positive control that it detects. | Security | High | Open |
| NFR-002 | Bounded waits | Every new wait, poll and retry loop has an explicit bound no longer than the operation's existing deadline. A test that blocks the double's reply proves each operation returns within that bound plus 2 seconds. | Reliability | High | Open |
| NFR-003 | Offline only | 0 live T3 or provider calls in any test, CI step or rehearsal in this slice. | Security | High | Open |
| NFR-004 | Deterministic proofs | Every new vector and test passes 3 consecutive runs on each CI platform that runs it (linux, darwin, windows where applicable). | Reliability | High | Open |
| NFR-005 | Gate continuity | The Slice 4 vector gate keeps 0 gaps, 0 failures and 0 exclusions. Its pass count rises only by this slice's new vectors. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No policy flip | Hosted launch admission stays closed. The flip, the shipped pairing command, the shipped catalogue moves (D76/D77) and the hosted-launch isolation gate rewrite belong to Slice 4e.2b. | Scope | High | Open |
| C-002 | Frozen contracts | Contract changes are new superseding freeze rows only: D75 (caller turn identity in the lifecycle journal) and D78 (suite-scoped hosted-create claim on the reservation). D71, D73 and D74 are never reworded. Every changed pin is regenerated through the gate's own update path. | Technical | High | Open |
| C-003 | Single-user hosts | Hosted seats are supported on single-user machines only for now (Kent 2026-12-04). This is a temporary limit that lifts when kentonium3/agent-bus#119 adds the listener peer-identity check. It is stated where operators read it. | Security | High | Open |
| C-004 | T3 pin | The double and every shape assumption follow T3 v0.1.11, the source audited at `59651c17`. The 4e.2 attach audit (verified by Codex gpt-6.2-astra, 2026-12-04) supersedes earlier notes where they differ. | Technical | High | Open |
| C-005 | Attach design neutral | The spec requirements hold for both candidate attach designs: D1, a turn-carried one-time challenge, and D2, an agent-pulled secret. The plan review picks one (lead 2026-12-04). | Technical | High | Open |
| C-006 | Operator prompts | Any operator prompt follows the amended 4e.1 rule (slice-4e1-live-harness-01M90B4B#C-001, Kent 2026-12-04). Input echoes to the controlling tty only, never to captured output. This slice adds no operator prompt. | Security | Medium | Open |
| C-007 | Pre-allow mechanism | Plan research verifies against the T3 v0.1.11 source how a per-tool allowlist is carried for each provider. The candidates are a launch or turn field, a T3 runtime or approval mode, or the provider's own permission config in the seat's home. If a provider has no per-tool control at the pin, work stops and it is reported to Kent through the lead before designing around it (lead 2026-12-04 19:54Z). | Scope | High | Open |
| C-008 | Split thresholds | The plan sizes the slice per layer (security must-covers, one owning layer per behaviour, fixture floor). If the compression-minded estimate exceeds about 900 product lines or about 1,200 test lines, the plan splits the mission into a1 (attach, readiness, resume, origin) and a2 (stop, closeout, two-homes guard). | Scope | High | Open |

### Key Entities

- **Hosted reservation**: a bus reservation served by one T3 thread. It is created by 4d and now carries the suite-scoped create claim.
- **Hosted thread**: the one T3 thread for a reservation, with its seat title and provider conversation.
- **Launch binding**: the bus's record that ties one launch of a seat to its reservation and thread. A resume creates a new one, and the previous one stops being valid.
- **Readiness challenge**: a single-use, short-lived value minted for exactly one launch. A valid answer makes the seat ready.
- **Run**: one T3 execution on the thread. It has a state and carries the identity of the user message that started it.
- **Lifecycle journal**: the per-reservation record that, under D75, also holds the caller's turn identity before dispatch.

## Intent Summary change (lead 2026-12-04 19:54Z)

The lead confirmed the Intent Summary with these changes:
1. **Tool pre-allow.** The requirement is in this slice (FR-009). The carrying mechanism is not fixed here; plan research decides it under C-007.
2. **4e.1 carry items.** The offline, test-only items are in this slice (FR-013) and get their own line in the per-layer estimate. The live-only items stay in 4e.2b: whether `t3 serve` forks a child, and the stale-PID edge.
3. **One mission.** The plan applies the split thresholds in C-008.

## Success Criteria

### Measurable Outcomes

- **SC-001**: For both providers, a seeded reservation goes attach → ready → resume → stop → closeout entirely offline, and each step's outcome matches its evidence: affirmed only on affirmative evidence, uncertain otherwise. — [build] · no-op passable: no
- **SC-002**: Every refusal row (stale, replayed or mismatched challenge, old launch after resume, second home, origin mismatch, uncertain stop or closeout) refuses with zero unintended T3 writes. Each one is paired with its success row on the same fixture. — [build] · no-op passable: no
- **SC-003**: Secret scans of every new channel find 0 secrets, and the planted positive control is detected every time. — [build] · no-op passable: no
- **SC-004**: Shipped builds still refuse hosted launch exactly as before. Every existing closed-admission vector passes byte-unchanged. — [ratchet] · no-op passable: yes — paired with SC-001 on the tagged path
- **SC-005**: Each FR-013 hardening item has a test that fails on the pre-change harness and passes after it. — [build] · no-op passable: no

## Assumptions

- The 4e.1 live result (SC-002 passed, run 4) holds: the double's create and Lookup shapes match real T3 v0.1.11, so no double correction is needed before the lifecycle work.
- T3 provides no resume call. Resume is a turn on the existing thread without fresh context (attach audit §3).
- T3's per-thread credential is not launch-bound (attach audit §3), so the launch binding has to come from the bus.
- Turn text is persisted by T3, logged and forwarded to the provider cloud (attach audit §1, §7). That is why FR-003 allows only a single-use, launch-bound challenge into a turn.

## Out of Scope

- The policy flip, untagging, installing the hook in product `main`, and the shipped catalogue moves (D76/D77). These are Slice 4e.2b.
- The shipped pairing command and the product no-echo reader. These are Slice 4e.2b.
- Live kill/reopen at the three checkpoints, the worker protocol, the journal ledger, the commit barrier, live lifecycle conformance rows and live restore with re-pair (the retired 4e.1 FR-007). These are Slice 4e.2b, with about a dozen live turns per provider (Kent 2026-12-04).
- kentonium3/agent-bus#119 items: the listener peer UID and the publish/restore race (4e.2b prerequisites), and the same-UID hardening (its own slice).
- `standing_seat_visibility`, hosted queueing (stays off), terminal/Codex (kentonium3/agent-bus#118), and worker A's platform identity fix (kentonium3/agent-bus#125).
- Live-only 4e.1 carry items: whether `t3 serve` forks a child, and the stale or reused PID edge. These are Slice 4e.2b.

## Scope amendment: split under C-008 (lead 2026-12-04 21:16Z)

This note is added; nothing above it is rewritten. The grounded estimate (`research.md` R3) crossed the C-008 test threshold, so the lead split the slice.

- **This mission is a1.** It covers FR-001, FR-002, FR-003, FR-004, FR-008, FR-009 (parked for Kent's C-007 ruling) and FR-010. It also covers the turn and run-projection part of FR-011, FR-012 for these requirements, and the recording half of FR-006: the turn identity journaled before dispatch.
- **a2 is a separate mission**, specified after a1's post-plan review. It covers FR-005, the recovery and release half of FR-006, FR-007, FR-013, and the interrupt and force-stop part of FR-011. It also covers SC-005 and the stop and closeout parts of SC-001 and SC-002.
- **C-002 note.** D75 is already frozen (the Slice 4f.1 handover). Contract rows take the next free labels at each freeze commit, confirmed then. a1 adds one row, for the journal turn identity (expected D76). a2 adds the suite-scoped create claim. Where this spec says D75 or D78, read "the next free row".
- **FR-008 note.** The binding is in-process only. Binding across a reopen is a documented known limit, deferred with kentonium3/agent-bus#119 peer identity under C-003. It adds no row and no pairing-schema change.

## Scope amendment: resume moves to a2 (lead 2026-12-04 21:26Z)

This note is added; nothing above it is rewritten. A gone hosted session leaves the seat uncertain and bound, and only release clears it. Release depends on a2's stop and closeout evidence, so **FR-004 (resume) moves to a2**. a2's spec picks it up after a1.

The a1 scope is FR-001, FR-002, FR-003, FR-008, FR-009 (parked for Kent's C-007 ruling) and FR-010. It also covers the turn and run-projection part of FR-011, FR-012 for these requirements, and the recording half of FR-006.

**FR-003 clarification (lead 21:26Z).** T3 guest share and orchestration MCP readers can see a turn, so the only value a turn may carry is the single-use, expiring attach handle (`plan.md` R2-A).

## FR-002 clarification (lead 2026-12-04 21:29Z)

This note is added; nothing above it is rewritten. In FR-002, the "challenge minted for this launch only, that is single-use and expires" is the turn-delivered **attach handle** (`plan.md` R2-A). D66 and D65 readiness renewal stay session-bound and unchanged, as they are for terminal seats.

A refused redemption (wrong principal or wrong thread) leaves the handle usable until it expires, so a bad attempt cannot burn the agent's handle. A duplicate redemption after a success is refused, and so is an expired one.

## Moved to slice 4e.2a2 (Kent 2026-12-05)

Kent's ruling, relayed verbatim by the lead on 2026-12-05 01:21Z: "1. B" (option B: move these four out of the functional table into a dated appendix, text preserved word for word; a2's spec re-declares them). Under the split amendments above (21:16Z and 21:26Z), these four are a2 scope and are not declared by this mission. The original table rows follow, unchanged, each as one plain line (the cells in order: id, title, statement, priority, status, mode, pairing):

Moved row: FR-004 ‖ Resume under a new launch ‖ As the operator, I want resume to continue the same thread and seat title with the conversation context kept, under a new launch binding and fresh readiness, and the previous launch's binding and challenge refused, so that resume never forks the conversation or revives an old launch. ‖ High ‖ Open ‖ [build] ‖ no

Moved row: FR-005 ‖ Stop affirmed only on terminal evidence ‖ As the operator, I want a stop of the exact run to count as affirmed only when the exact projection shows that run terminal, and `releasing`, shared or pending release, `superseded` or a lost reply to leave the reservation uncertain with resume and release fenced, so that a stop never implies teardown it did not prove. ‖ High ‖ Open ‖ [build] ‖ no

Moved row: FR-007 ‖ Two-homes guard ‖ As the operator, I want a suite-scoped claim on the hosted create for a reservation, so that a second CLI home with the same reservation and retry key refuses with zero T3 creates. ‖ High ‖ Open ‖ [build] ‖ no — paired with the first-home create proceeding on the same fixture

Moved row: FR-013 ‖ Live-harness offline hardening ‖ As the driver, I want the five offline 4e.1 carry items in the live harness, each with a test that fails before the change: every expected controller log must be present; every capture read is bounded and fails closed; case-insensitive home aliases are refused on macOS; a drift test catches a new home source; the BSD EOF echo strip is anchored after the prompt. That way 4e.2b's live run starts from a hardened harness. ‖ Medium ‖ Open ‖ [build] ‖ no

## Analyze folds (lead 2026-12-05 01:27Z)

This note is added; nothing above it is rewritten. It records the lead's rulings on the analyze findings of 2026-12-05.

Pre-allow scope (analyze I1). Under Kent's C-007 ruling of 2026-12-05 ("2. A/C as recommended"), the pre-allow requirement and its both-providers requirement are met in this mission for Claude only: a dedicated instance with a settings file that allows the bus commands, checked offline (WP05). Codex's carrier and its vector are deferred to 4e.2b by Kent's option C, where a live probe settles them. Acceptance judges the pre-allow and both-providers requirements on that basis. Where the 21:16Z and 21:26Z amendments say the pre-allow requirement is parked for Kent's ruling, that ruling has now been made.

Freeze-row labels (analyze I2). The no-policy-flip constraint's row labels (written there as D76 and D77) mean the next free freeze rows at each freeze commit, confirmed then, in line with the 21:16Z C-002 note. This mission (a1) owns them, and the expected labels are D76 and D77.

Determinism on Windows (analyze U1). The deterministic-proofs requirement stays as written. WP04 adds a three-times repeat of the new tests on windows-latest in CI.


## FR-009 check form (lead 2026-12-05 05:28Z)

FR-009 asks for "a vector to assert the exact set per provider". For this mission's Claude carrier, that check is delivered as Go tests, not as a shipped vector:
- `TestHostedPreallowExactFile` and `TestHostedPreallowSelection` decode the written settings file and compare it with a literal seven-rule list. Extra, missing and overbroad rules, and rules on the wrong instance, all fail.
- The basis is the analyze fold above (I1: "checked offline (WP05)") and the WP04 vector-scope ruling (lead 2026-12-05 03:33Z, option b: exactly one new shipped vector, `hc-hosted-origin-mismatch`).
- Codex's carrier and any vector for it are deferred to 4e.2b (Kent's option C).
This note adds to FR-009's text and replaces nothing.
