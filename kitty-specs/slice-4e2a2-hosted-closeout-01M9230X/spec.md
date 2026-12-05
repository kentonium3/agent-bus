# Mission Specification · Slice 4e.2a2 hosted stop, closeout, release and resume (launch stays closed)

**Mission Branch**: `kitty/mission-slice-4e2a2-hosted-closeout-01M9230X` → `feat/slice-4e2a2-hosted-closeout`  
**Created**: 2026-12-05  
**Status**: Draft  
**Input**: Lead order 2026-12-05 03:11Z: "specify slice 4e.2a2 as its own mission, SPEC ONLY for now." The sources are worker B's a2 seed note and the 4e.2a1 mission (`slice-4e2a-hosted-lifecycle-01M919WP`): its spec, its "Moved to slice 4e.2a2" appendix, its plan and its research.

## Intent Summary

*Confirmed by the lead as the discovery gate on 2026-12-05 at 03:14Z (Decision Moment 01M9232CZECDJT8P81RHCB6TNK), with three corrections that are folded in below.*

Slice 4e.2a1 (a1) binds a hosted T3 thread to a seat. It proves readiness with a single-use attach handle and journals the first turn's identity before dispatch. All of this is offline and reachable only through the tagged test hook.

a1 cannot do any of the following:
- stop a run and know that it stopped;
- settle a lost reply;
- release a reservation that is stranded unbound;
- resume the conversation under a new launch.

a1 pins the refusal for the stranded reservation and documents that it has no recovery. Two CLI homes can still each create a thread for one reservation, and a1's in-memory attach records are never pruned.

This slice adds the missing steps:
- **Stop:** stop the exact run, and count it as stopped only on terminal evidence.
- **Lost-reply closeout:** the recovery and release half.
- **Release:** clear an unbound hosted reservation. Stop or closeout evidence backs the release. So does an operator release of a seat whose handle was never redeemed.
- **Record pruning:** release and closeout delete that launch's in-memory attach records.
- **Resume:** continue the same thread under a new launch, behind a fence that needs positive evidence.
- **The two-homes guard.**
- **The 4e.1 live-harness offline hardening.**

Everything is proven offline against the T3 double for both providers. Hosted launch stays closed in shipped builds.

**Primary actor:** the bus controller acting for the operator (Kent). The driver session builds and verifies it.  
**Trigger:** an attached hosted seat must be stopped, closed out after a lost reply, released, or resumed; or a second CLI home tries to create a thread for the same reservation.  
**Rule that always holds:** a lifecycle step is affirmed only on affirmative evidence from the exact thread projection. Otherwise the reservation stays uncertain, its pending deliveries are kept, and the operator is told to reconcile. Nothing reusable enters a turn. The bus never re-sends a turn to find out what happened.

**Order:** a1, then a2, then 4e.2b. a2 provides the release path and the stop and closeout evidence that 4e.2b's live run needs before it can risk a reserved seat.

## User Scenarios & Testing

### Story 1 · Stop counts only when the exact run is shown ended (P1)

The operator stops a hosted seat. The controller interrupts the exact current run. The stop is affirmed only when the exact projection shows that run in a terminal state. Any other report leaves the reservation uncertain, and resume and release stay fenced:
- `releasing`;
- a shared or still-pending release;
- `superseded`;
- `killed` or `released` without a terminal run;
- a lost reply.

**Why this priority:** release and resume both rest on stop evidence. A stop that is assumed rather than proven could leave two live runs, or lose deliveries.

**Independent Test:** against the double, for each provider, stop a running seat. A terminal run gives an affirmed stop. Every other outcome gives uncertain, and a following release or resume is refused until affirmative evidence arrives.

**Acceptance Scenarios:**
1. **Given** a running seat, **When** the controller interrupts its exact run and the projection shows that run terminal, **Then** the stop is affirmed.
2. **Given** a stop reported as `releasing`, shared, pending or `superseded`, or a stop whose reply was lost, **When** the controller records it, **Then** the reservation is uncertain and release and resume are refused.
3. **Given** a thread with a newer run than the one being stopped, **When** the stop completes, **Then** only the exact run's state counts, and the newer run is never stopped by mistake.

### Story 2 · A lost reply is settled only on affirmative evidence (P1)

A turn was sent and its reply was lost. On reopen, the controller looks for the run whose user-message identity matches the identity journaled before dispatch. It releases or resumes only when that run is terminal and the thread has no other non-terminal run. Every other result leaves the reservation uncertain and keeps its deliveries:
- a miss;
- a mismatch;
- pruned rows;
- a duplicate match;
- a queued or waiting run;
- an unknown database continuity.

**Why this priority:** this is the closeout half of the one-thread-per-reservation promise. Releasing on a guess could lose work or leave a live run behind.

**Independent Test:** against the double, for each provider, lose the reply at each recorded point. The outcome follows the evidence exactly, and every non-affirmative case retains deliveries and reports reconciliation.

**Acceptance Scenarios:**
1. **Given** a journaled turn identity and a lost reply, **When** the controller reopens, **Then** it finds the matching run in the exact projection.
2. **Given** the matching run is terminal and the thread has no non-terminal run, **When** closeout runs, **Then** the reservation may be released or resumed.
3. **Given** any non-affirmative result, **When** closeout runs, **Then** the reservation stays uncertain, deliveries are retained, and the operator gets a reconciliation report. No turn is re-sent to probe state.

### Story 3 · Release clears a stranded hosted reservation (P1)

A hosted seat can end up reserved but unbound in two ways. Either its run was stopped or closed out, or its attach handle was never redeemed: the handle was lost, the agent never joined, or the controller restarted. Today the seat can only be paused, and a new start is refused. Release clears the unbound hosted reservation so that the seat becomes vacant and can be started again.

**Why this priority:** a1 documents this as having no recovery until a2. Without release, a lost handle or a restart strands the seat for good.

**Independent Test:** against the double, release a stopped seat, a closed-out seat and a seat whose handle was never redeemed. Each becomes vacant and can start again. Releasing without the required evidence is refused, and the seat stays as it was.

**Acceptance Scenarios:**
1. **Given** an unbound hosted reservation whose run has an affirmed stop or an affirmative closeout, **When** the operator releases the seat, **Then** the reservation is cleared, the seat is vacant, and a new start is admitted.
2. **Given** an unbound hosted reservation whose attach handle was never redeemed (the lost-handle case), **When** the operator releases the seat, **Then** the reservation is cleared, the never-redeemed handle stops working, the seat is vacant, and a new start is admitted.
3. **Given** a reservation whose stop or closeout is uncertain, or whose handle was redeemed but has no stop or closeout evidence, **When** the operator releases the seat, **Then** the release is refused, the reservation stays as it was, and its deliveries are retained.

### Story 4 · Release and closeout leave no attach records behind (P2)

Every launch's in-memory attach handle and redeemed-proof records are removed when that launch is released or closed out.

**Independent Test:** release or close out a launch. Then inspect the in-memory attach records: none remain for that launch, and other launches' records are untouched.

**Acceptance Scenarios:**
1. **Given** a launch with attach records, **When** it is released or closed out, **Then** no record for that launch remains.
2. **Given** two launches, **When** one is released, **Then** the other launch's records are unchanged.

### Story 5 · Resume keeps the conversation under a new launch (P2)

A seat whose earlier launch was stopped, closed out, or released on evidence resumes on the same thread and seat title. The provider conversation continues with its context kept. The seat gets a new launch binding, a new attach handle and fresh readiness. The old launch's binding and proof stop working.

Resume starts only from one of two points:
- a release backed by this slice's evidence;
- a defined tagged transition off the actual bound seat.

It never starts by reseeding state.

Before it sends the resume turn, resume needs positive evidence about the predecessor's journaled message:
- a terminal match;
- no non-terminal run on the thread;
- no missing or unresolved work.

**Why this priority:** resume is the useful outcome of a clean stop. It depends on Stories 1 to 3.

**Independent Test:** against the double, for each provider, resume a seat twice in a row using the retained session credential. Each time:
- the same thread continues without fresh context;
- a new launch and handle are bound;
- the old proof and binding are refused;
- the new one is accepted.

**Acceptance Scenarios:**
1. **Given** a seat stopped on affirmative evidence, **When** it resumes, **Then** the same thread continues, the context is kept, and a new launch binding and handle are created.
2. **Given** a resumed seat, **When** the previous launch's proof or binding is presented, **Then** it is refused.
3. **Given** the predecessor's journaled message has no positive terminal match, **When** resume is attempted, **Then** it is refused with zero turns sent. This covers an empty projection, a projection cut off by its bounds, a mismatch, a missing journaled identity and a queued or waiting run.
4. **Given** a resume succeeds, **When** it is repeated from the new launch, **Then** the second resume also succeeds under its own new launch.

### Story 6 · A resume turn cannot silently release older queued work (P2)

A user turn from the web client can release older work that T3 is holding in its queue. After the resume turn is sent, the controller confirms that the run it started is the resume turn's own run, in an eligible state, before delivery opens. Otherwise the seat stays uncertain.

**Independent Test:** against the double, place one intervening T3 write between the projection check and the resume dispatch. Delivery does not open unless the resume turn's own run is the initiating, eligible run.

**Acceptance Scenarios:**
1. **Given** the resume turn's own message started the new run, **When** the controller checks after dispatch, **Then** delivery opens after readiness.
2. **Given** an intervening write, or older queued work that the dispatch released, **When** the controller checks after dispatch, **Then** the seat stays uncertain and nothing is delivered.

### Story 7 · Exactly one thread per reservation, even across two CLI homes (P1)

The same operator and retry key used from two CLI homes must never produce two threads. The second home refuses before creating anything.

**Independent Test:** against the double, create from home A, then attempt the create from home B with the same reservation and retry key. Home B refuses, and the double records exactly one create. A legacy reservation without the new claim field still reopens.

**Acceptance Scenarios:**
1. **Given** home A holds the create claim for a reservation, **When** home B attempts the create, **Then** home B refuses with zero T3 creates.
2. **Given** no claim exists, **When** home A creates, **Then** the create proceeds as it does today.
3. **Given** a reservation record written before this slice, **When** it is reopened, **Then** it is read without error.

### Story 8 · The live harness gets its offline hardening (P3)

The five offline hardening items deferred from the 4e.1 reviews land here, together with the guard for the hosted provider sequence test. That way 4e.2b's live run starts from a hardened harness.

**Independent Test:** each item has an offline test that fails before the change and passes after it.

### Edge Cases

- A stop issued twice; a force-stop that re-runs on whatever run is current; a stop with a newer run (`superseded`).
- A reply lost at each recorded point: after the journal records the turn, after T3 commits it, and after the reply.
- A T3 database that was replaced or reset, so that a stored receipt cannot be trusted. The outcome is uncertain.
- Release requested twice; release racing a late readiness answer; release of a seat whose handle expired without being redeemed.
- Resume attempted while a stop or closeout is still uncertain.
- Two resumes in a row, and a resume after a release.
- Two homes racing the create claim at the same moment.
- A controller restart between handle redemption and acknowledgement, which a1 documents as recoverable only by a2's release.

## Requirements

### Functional Requirements

IDs FR-004 to FR-013 keep a1's numbering so the trace to a1's appendix is direct. FR-014 to FR-016 are new to this slice.

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-004 | Resume under a new launch | As the operator, I want resume to continue the same thread and seat title with the conversation context kept, under a new launch binding and fresh readiness, and the previous launch's binding and challenge refused, so that resume never forks the conversation or revives an old launch. (Text carried verbatim from a1's appendix.) Resume starts only from a release backed by this slice's evidence or from a defined tagged transition off the bound seat, never by reseeding state. It joins with the gone session's retained credential. It finds the thread through the predecessor launch identity it carries explicitly, never by scanning. Each resume gets its own new handle. Two successive resumes are proven. | High | Open | [build] | no |
| FR-005 | Stop affirmed only on terminal evidence | As the operator, I want a stop of the exact run to count as affirmed only when the exact projection shows that run terminal, and `releasing`, shared or pending release, `superseded` or a lost reply to leave the reservation uncertain with resume and release fenced, so that a stop never implies teardown it did not prove. (Text carried verbatim from a1's appendix.) | High | Open | [build] | no — paired with the terminal-stop success row on the same fixture |
| FR-006 | Lost-reply closeout: recovery and release | As the controller, I want to match the journaled turn identity to the run's user-message identity in the exact projection on reopen. I release or resume only when that run is terminal and the thread has no non-terminal run. Anything else leaves the reservation uncertain, with deliveries retained and an operator reconciliation report. That covers a miss, a mismatch, pruned rows, a duplicate match, a queued or waiting run, and an unknown database continuity. This way, a lost reply never releases on a guess. | High | Open | [build] | no — paired with the affirmative-closeout row on the same fixture |
| FR-007 | Two-homes guard | As the operator, I want a suite-scoped claim on the hosted create for a reservation, so that a second CLI home with the same reservation and retry key refuses with zero T3 creates. (Text carried verbatim from a1's appendix.) The claim is a new superseding freeze row at the next free label at this slice's freeze commit (expected D77), plus an additive reservation field that leaves earlier records readable. | High | Open | [build] | no — paired with the first-home create proceeding on the same fixture |
| FR-010 | Launch stays closed | As the operator, I want hosted launch to stay closed in shipped builds, with this slice's lifecycle reachable only through the tagged test hook, so that nothing in this slice opens hosted seats. | High | Open | [ratchet] | yes — paired with the tagged lifecycle rows on the same fixture |
| FR-011 | Double covers interrupt and force-stop | As the driver, I want the T3 double to model, at the v0.1.11 shapes, interrupting a run by its exact identity, a thread stop, and the force-stop outcomes `killed`, `released`, `releasing` and `shared`, so that every stop and closeout requirement is proven offline. No fault framework is added. | High | Open | [build] | no |
| FR-012 | Both providers | As the operator, I want every requirement in FR-004 to FR-016 proven for both Claude Code and Codex, so that neither provider ships unproven. | High | Open | [build] | no |
| FR-013 | Live-harness offline hardening | As the driver, I want the five offline 4e.1 carry items in the live harness, each with a test that fails before the change: every expected controller log must be present; every capture read is bounded and fails closed; case-insensitive home aliases are refused on macOS; a drift test catches a new home source; the BSD EOF echo strip is anchored after the prompt. That way 4e.2b's live run starts from a hardened harness. (Text carried verbatim from a1's appendix.) It also adds a skip with a stated reason to the hosted provider sequence test, taken only when the harness-provisioned executables are absent, so that a provisioned failure still fails CI. | Medium | Open | [build] | no |
| FR-014 | Release clears an unbound hosted reservation | As the operator, I want releasing a hosted seat to clear its unbound hosted reservation and return the seat to vacant in exactly two cases. One is when its run has an affirmed stop or an affirmative closeout. The other is when its attach handle was never redeemed (the lost-handle case); that release also makes the handle unusable. In every other case the release is refused, the reservation stays unchanged, and its deliveries are kept. This gives a stranded seat the recovery a1 documents as missing. | High | Open | [build] | no — each release row is paired with the refused-without-evidence row on the same fixture |
| FR-015 | Release and closeout prune attach records | As the operator, I want release and closeout to delete that launch's in-memory attach handle and redeemed-proof records, leaving other launches' records untouched, so that no stale attach state outlives its launch. | High | Open | [build] | no — paired with an untouched second launch on the same fixture |
| FR-016 | Resume cannot silently release queued work | As the controller, I want to confirm after a resume dispatch that the run it started is the resume turn's own message, in an eligible state, before delivery opens, and otherwise leave the seat uncertain. A user-attributed turn can release older work held in T3's queue, so a resume could otherwise start someone else's run. | High | Open | [build] | no — paired with the clean-resume row on the same fixture |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Secrecy | 0 canary hits for the pairing code, the attach handle and proof, and the operator, session and pairing bearers across every new channel: output, logs, status, the request log, snapshots, turn payloads sent to the double, journal records and evidence. Each scan has a planted positive control that it detects. | Security | High | Open |
| NFR-002 | Bounded waits | Every new wait, poll and retry loop has an explicit bound no longer than the operation's existing deadline. A test that blocks the double's reply proves each operation returns within that bound plus 2 seconds. | Reliability | High | Open |
| NFR-003 | Offline only | 0 live T3 or provider calls in any test, CI step or rehearsal in this slice. | Security | High | Open |
| NFR-004 | Deterministic proofs | Every new vector and test passes 3 consecutive runs on each CI platform that runs it: Linux, macOS, and Windows where applicable. | Reliability | High | Open |
| NFR-005 | Gate continuity | The Slice 4 vector gate keeps 0 gaps, 0 failures and 0 exclusions. Its pass count rises only by this slice's new vectors. | Reliability | High | Open |
| NFR-006 | Shipped builds unchanged | In a shipped (untagged) build, hosted launch stays closed and hosted create behaves exactly as before. 100% of the existing closed-admission and create vectors pass byte-unchanged, and a shipped-build test shows that none of this slice's lifecycle steps is reachable. | Security | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No policy flip | Hosted launch admission stays closed. The flip, the shipped pairing command and the shipped catalogue moves belong to Slice 4e.2b. | Scope | High | Open |
| C-002 | Frozen contracts | Contract changes are new superseding freeze rows only. The label is the next free label at this slice's freeze commit, confirmed then. a1 takes one row (expected D76), so the two-homes claim is expected at D77. Existing rows are never reworded. Every changed pin is regenerated through the gate's own update path. | Technical | High | Open |
| C-003 | Single-user hosts | Hosted seats are supported on single-user machines only (Kent 2026-12-04), and the D73 same-UID boundary is unchanged. The limit lifts with the listener peer-identity work tracked in kentonium3/agent-bus#119. | Security | High | Open |
| C-004 | T3 pin | The double and every shape assumption follow T3 v0.1.11, the source audited at `59651c17`. | Technical | High | Open |
| C-005 | Closeout evidence rule | This is the lead's ruling of 2026-12-04 21:16Z (OD-6). Affirmative post-end evidence means the exact projection shows the run whose user-message identity is the journaled one as terminal, **and** the thread has no non-terminal run. Anything else is uncertain, with deliveries retained. | Technical | High | Open |
| C-006 | Deduplication scope | Research R5 from a1, as qualified. Re-sending a turn with its journaled command identity is idempotent only while T3's stored receipt survives in the same T3 database. An absent receipt takes the ordinary dispatch path, and its public reply carries only a sequence number. When database continuity cannot be established, the outcome is uncertain. The bus never re-sends a turn to probe state. | Technical | High | Open |
| C-007 | Stop evidence | From the 4e.2 attach audit, sections 2 and 10. An ordinary thread stop may pick another run, so the stop interrupts the exact run identity. `killed` or `released` alone never counts as teardown. Submitting a stop is not the same as observing it complete. Force-stop has no deduplication and no generation fence; the durable receipt and fence are upstream items tracked on kentonium3/agent-bus#119. | Technical | High | Open |
| C-008 | Split thresholds | The plan sizes the slice per layer, covering the security must-covers, one owning layer per behaviour and the fixture floor. If the compression-minded estimate exceeds about 900 product lines or about 1,200 test lines, the plan splits the mission. Every membership-layer estimate carries a 1.5× margin before the comparison. | Scope | High | Open |
| C-009 | Size-cap rule | Under Kent's measured-recalibration rule of 2026-12-01, size-cap raises are measured deltas at work-package approval. They land in the same commit as the code, with the number in the commit message. Ceilings are set per slice by the lead. | Scope | High | Open |
| C-010 | Depends on a1; refresh needs Kent | This slice builds on a1's deliverables: turn dispatch; typed runs with user-message identity; the journaled turn identity; attach handle mint and redemption; the per-suite origin binding; and the capture channels. This mission's branch was cut from `main` (`ab0dc65`), before a1 consolidated. Once a1 consolidates, a1's code has to be brought into this mission's branch. That refresh needs Kent's OK at the time, as a1's own refresh did. It is flagged here, not planned around, and planning waits for it. | Scope | High | Open |
| C-011 | No state reseeding | A gone hosted session leaves its seat uncertain and bound. Lifecycle steps move a seat only through defined transitions backed by evidence, and never reseed or rewrite its state. | Technical | High | Open |
| C-012 | Attach is opt-in and tagged | a1 made the attach phase opt-in at install time, through the hosted-attach install step recorded in a1's plan note on its mission branch. The flow needs a controller built with the hosted-integration tag. If this slice's stop, closeout, release or resume flow extends the attach hook, it uses the same opt-in. 4e.2b's live harness therefore needs the tagged controller plus that opt-in, unlike 4e.1's untagged one, and the 4e.2b runbook must say so (lead 2026-12-05 03:15Z). | Technical | High | Open |

### Key Entities

- **Hosted reservation**: a bus reservation served by one T3 thread. This slice adds the suite-scoped create claim, and makes the reservation clearable by release.
- **Launch binding**: the record tying one launch of a seat to its reservation and thread. Resume creates a new one, and the old one stops being valid.
- **Attach handle and redeemed proof**: a1's single-use, expiring, in-memory records for one launch. Release and closeout remove them.
- **Run**: one T3 execution on the thread, with a state and the user-message identity that started it.
- **Lifecycle journal**: the per-reservation record holding the turn identity, written before dispatch.
- **Stop evidence**: the exact projection's state for the exact run that was interrupted.
- **Closeout evidence**: the evidence defined in C-005.

## Success Criteria

### Measurable Outcomes

- **SC-001**: For both providers, a seeded reservation goes through attach, ready, stop, closeout, release, resume and ready again entirely offline. Every step's outcome matches its evidence: affirmed only on affirmative evidence, uncertain otherwise. — [build] · no-op passable: no
- **SC-002**: Every refusal row refuses with zero unintended T3 writes, and each one is paired with its success row on the same fixture. The refusal rows are an uncertain stop, an uncertain closeout, a release without evidence, an old launch after resume, a second home, a resume fence miss, and a resume whose started run is not its own. — [build] · no-op passable: no
- **SC-003**: Secret scans of every new channel find 0 secrets, and the planted positive control is detected every time. — [build] · no-op passable: no
- **SC-004**: Shipped (untagged) builds keep hosted launch closed and hosted create unchanged. Every existing closed-admission and create vector passes byte-unchanged. — [ratchet] · no-op passable: yes — paired with SC-001 on the tagged path
- **SC-005**: Each FR-013 hardening item has a test that fails on the pre-change harness and passes after it. — [build] · no-op passable: no
- **SC-006**: After a release or closeout, 0 in-memory attach records remain for that launch, and another launch's records are unchanged. — [build] · no-op passable: no
- **SC-007**: A seat whose handle was never redeemed becomes vacant after an operator release, and a new start is admitted. A redeemed seat with no stop or closeout evidence stays reserved after the same release. — [build] · no-op passable: no

## Assumptions

- a1 delivers what C-010 lists, as its plan describes. If a1's consolidated shape differs, this spec is checked against it at the refresh.
- T3 has no resume call. Resume is a turn on the existing thread without fresh context, as the attach audit says.
- The web-client attribution that a1 chose for its turns (`user` / `web`) is kept. FR-016 exists because of that choice.
- Release is an operator action on an existing seat command. The plan decides its exact surface.

## Out of Scope

- The policy flip, untagging, the shipped pairing command, the product no-echo reader and the shipped catalogue moves. These are Slice 4e.2b.
- Live kill and reopen, live lifecycle conformance, and live restore with re-pairing. These are Slice 4e.2b.
- Tool pre-allow for either provider: Claude's is in a1, and Codex's is in 4e.2b.
- The listener peer identity, the publish and restore race, and same-UID hardening (kentonium3/agent-bus#119).
- An upstream durable force-stop receipt and generation fence. These are T3-side, tracked on kentonium3/agent-bus#119.
- Live-only 4e.1 carry items: whether `t3 serve` forks a child, and the stale or reused PID edge.

## Open for plan

- The exact freeze label for the two-homes claim, confirmed at the freeze commit (expected D77).
- Whether resume needs operator-visible output beyond `uncertain` and the reconcile report.
- Whether resume starts from release first, or from a defined tagged transition off the bound seat.

## Plan-time amendments (2026-12-05)

These are additions. The text above is unchanged.

- **A1, 2026-12-05: Kent's ruling on queue unhold (A-prime, plain; lead relay 14:18Z).** FR-016 and Story 6 gain a pre-dispatch refusal. If any queued item on the thread is paused (T3 `queueHeld`), resume refuses with zero turns. The refusal is `state_conflict` with `data.reason = "t3_paused_work"`, `data.paused` listing the paused items' message IDs, and a next step telling the operator to release or cancel them in T3 and then resume. Resume never releases paused work. Story 6 acceptance scenario 3: **Given** a thread with paused queued work, **When** resume is attempted, **Then** it refuses with zero turns and names the paused items.
- **A2, 2026-12-05: the post-dispatch own-run check is kept (lead condition 14:19Z).** FR-016's existing check stays: deliver nothing and leave the seat uncertain unless the started run is the resume turn's own. The resume handle is minted unarmed and is armed only after the check passes; otherwise it is abandoned (lead 14:20Z).
- **A3, 2026-12-05: SC-002 gains a row (lead 14:19Z).** Add "a resume into a thread with paused work" to SC-002's refusal rows. "A resume whose started run is not its own" stays.
- **A4, 2026-12-05: Story 6's independent test is narrowed by the ruling (14:18Z).** The intervening-write test is dropped. The same-instant pause race (work paused in T3 between the last read and the resume dispatch, which a `user`/`web` turn then unholds) is a documented known limit, not a test. The 4e.2b runbook gains a live check that work released in T3 runs cleanly in a thread the bus has stopped.
- **A5, 2026-12-05: "Open for plan" answered (plan PD-1 to PD-3).** The freeze label is D77, reconfirmed at the freeze commit. Resume needs no operator output beyond `uncertain`, the reconcile report and the A1 refusal. Resume starts from release first.
- **A6, 2026-12-05: C-010 is satisfied.** Kent approved the refresh (lead relay 14:18Z). `main` at `7c2539bb`, which carries a1, was merged into this mission's branch with a merge commit (`2ddbcb99`).

## Mission record

- **2026-12-05 16:15Z, spec-kitty build change (before plan).** The specify phase ran on build
  `7d4680135` (line `spec-kitty/spec-kitty`). Office4 is now on build
  `538f41cfcfec932069fdd65816f4958124aeda9b` (line `spec-kitty/spec-kitty`, installed by a pinned
  `uv tool` install from git; `direct_url.json` records that commit as both `commit_id` and
  `requested_revision`). The lead confirmed the install at 16:08Z and lifted the hold, Kent-approved,
  at 16:09Z. Plan and every later step run on `538f41cfc`. The project upgrade
  (`spec-kitty upgrade --project`) is deferred until this mission consolidates.
- **2026-12-05 16:3xZ, tasks: spec-kitty/spec-kitty#7744 recurred on `538f41cfc`; registered workaround applied** (registry row 125 in spec-kitty-qa `docs/spec-kitty-issues.md`; lead ruling 16:29Z). `finalize-tasks --validate-only` previewed one `lane-planning` lane for six code WPs while `topology_decision.settled_topology` was `lanes_with_coord` with 6 code lanes. Per the registry, `lanes_preview` was ignored. The real `finalize-tasks` (commit `f5b181e`) wrote six code lanes, lane-a to lane-f, one per WP, with no planning lane. A first real run refused with `TOPOLOGY_SETTLEMENT_REFUSED` because the driver's own scratch worktree had `feat/slice-4e2a2-hosted-closeout` checked out; that worktree was detached, and the rerun succeeded.
- **2026-12-05 17:3xZ, review approvals: spec-kitty/spec-kitty#5011 / #7745 recurred on `538f41cfc`; registered workaround applied** (registry rows 120 and 126; lead ruling 17:24Z). Approval of WP06 and WP01 refused with `issue-matrix.json is required before approval` (citing `#14`, `#10`), and the file had not been scaffolded. `finalize-tasks` was not re-run. The driver recorded a verdict with `agent issue-verdict` for every bare `#NNN` the mission cites: `#14` fixed (WP01, `fa34fcc`); `#10` and `#7` in-mission (WP03); `#154`, `#88` and `#155` not-applicable (context). `#7`, `#10` and `#14` are a1 post-merge review-finding numbers, not GitHub issues; later text writes such ids as `R<n>-<k>`.
- **2026-12-05 21:2xZ, accept and consolidate on `538f41cfc`.** All six WPs approved by reviewer-renata (Claude Sonnet 5.5) at round 1. Acceptance matrix: a per-FR verdict with test evidence for FR-004 to FR-016 (registry row 71: an authoring step); NFR and SC evidence is recorded in the PR body, because the matrix covers FRs only (registry row 103, spec-kitty/spec-kitty#7958). `accept` refused `path_violations` (`src/`, `tests/` expected) on this Go repo: spec-kitty/spec-kitty#2330 recurred on `538f41cfc`; registered workaround applied (`--waive-path-conventions`, registry row 150). Acceptance commit `e2fc9746`. Consolidate: dry run clean (squash, six lanes, no window gaps); merge `a32629a` into `feat/slice-4e2a2-hosted-closeout`; reconciliation verified; no stale assertions.
