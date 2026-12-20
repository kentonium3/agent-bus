# Mission Specification: Stale wake confirmations no longer loop

**Mission Branch**: `kitty/mission-wake-confirm-stale-nonce-01MAAND1` (target `feat/wake-confirm-stale-nonce`)
**Created**: 2026-12-20
**Status**: Draft
**Input**: Lead assignment m-ora3goxmeuu0bvr62yxtn3b8ig (2026-12-20), the lead's vehicle ruling m-yzs0xaa8a4iqet3q3nhk2csoc1 (full mission, 2026-12-20) and the lead's confirmation of the requirement set m-a51pjvuyltdr04aqe9kv58i1d8 (added FR-009). Source issues: agent-bus#192 (recurrence comments of 2026-12-20) and agent-bus#197.

## Intent Summary

- **Primary actor**: a provider seat (an agent session such as Claude Code) whose wake listener asks it to confirm the wake channel.
- **Trigger**: the seat holds several "Confirm this wake channel" prompts at once, typically after its machine slept, and answers them oldest first.
- **Desired outcome**: the seat confirms its channel with a single answer to the newest prompt. Older answers are dropped silently and never produce more prompts. A confirmed seat stays confirmed when a late, outdated answer arrives.
- **Invariant**: only an answer equal to the listener's current outstanding prompt confirms the channel. A non-matching answer never produces readiness.
- **Boundary**: the listener process that holds the prompt is the only judge. A restarted, handed-over or rebound listener asks for its own fresh confirmation.

Observed failure (agent-bus#192, 2026-12-19/20, client `0.1.0-cutover.20261216-81e669b3e384`, macOS): after a lid-closed sleep, one seat received 16 prompts and another 37. Answering each in order produced one new prompt per answer, so the backlog never drained and readiness stayed stale for both seats until each was told to answer only the newest prompt.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A backlog of prompts drains with one answer (Priority: P1)

A seat returns from sleep holding many confirmation prompts. It answers some or all of them, oldest first, ending with the newest. The channel becomes confirmed once the newest answer is compared, and no further prompts are issued.

**Why this priority**: this is the reported defect; without it a sleeping laptop seat cannot recover its wake channel without manual help.

**Independent Test**: start a listener, collect its outstanding prompt, write several outdated answers one at a time and let each be compared, then write the current answer. Expect exactly one readiness report and no prompt after the first.

**Acceptance Scenarios**:

1. **Given** a listener with an outstanding prompt, **When** an answer for an older prompt is compared, **Then** no new prompt is issued and the outstanding prompt is still the one to answer.
2. **Given** a listener that has discarded N outdated answers, **When** the current answer arrives, **Then** the channel is confirmed, readiness is reported once, and no further prompt follows.

---

### User Story 2 - A confirmed seat stays confirmed (Priority: P1)

A seat confirms its channel. Later an outdated answer reaches the listener, for example because the seat answered prompts out of order. The listener keeps the channel confirmed and keeps reporting readiness.

**Why this priority**: otherwise an out-of-order answer would drop a working seat back to unconfirmed and restart the prompt cycle.

**Independent Test**: confirm a listener, then write an outdated answer; expect readiness reports to continue on schedule and no new prompt.

**Acceptance Scenarios**:

1. **Given** a confirmed listener, **When** any answer is compared, **Then** readiness continues and no prompt is issued.

---

### User Story 3 - Fresh confirmation is still required where it matters (Priority: P1)

A listener that starts, restarts, takes over a conversation, or rebinds still asks for its own confirmation, and a launch-bound prompt that expires is replaced by a new one.

**Why this priority**: the confirmation handshake authenticates the channel to the listener process. Dropping outdated answers must not let any seat skip it.

**Independent Test**: the existing restart, muted-replacement and launch-expiry tests continue to pass unchanged.

**Acceptance Scenarios**:

1. **Given** a newly started listener, **When** the session becomes live, **Then** it issues a fresh prompt.
2. **Given** a launch-bound listener whose outstanding prompt expired, **When** the next check runs, **Then** it issues a fresh prompt whether or not an answer is waiting.

---

### User Story 4 - Seats are told how to answer (Priority: P2)

The installed agent skill tells a seat to answer only the newest confirmation prompt, at once, then check wake status, skipping older prompts.

**Why this priority**: the listener fix removes the loop; the skill text removes the wasted answers and gives a recovery step.

**Independent Test**: the rendered Claude skill contains the rule.

**Acceptance Scenarios**:

1. **Given** the installed skill, **When** a seat reads the attach-channel section, **Then** it finds the newest-prompt-only rule and the wake-status check.

### Edge Cases

- Two answers are written before one comparison: only the last written answer is compared. If an outdated answer overwrote the current one, the prompt stays outstanding and no new prompt arrives; the skill's wake-status check tells the seat to answer the newest prompt again.
- An answer arrives after a launch-bound prompt expired: the listener issues a fresh prompt and does not confirm on the expired one (unchanged).
- The answer file cannot be read: the listener logs it and issues no prompt (unchanged).
- An outdated answer arrives while the listener is fetching a launch readiness challenge: it is compared at the next check like any other answer.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Outdated answer is discarded without a new prompt | As a seat, I want an answer to an older prompt dropped quietly so that answering a backlog does not create more prompts. | High | Open | [build] | no |
| FR-002 | Backlog drains on the newest answer | As a seat with N outstanding outdated answers, I want the current answer to confirm the channel with exactly one readiness report and no further prompt. | High | Open | [build] | no |
| FR-003 | Confirmed listener ignores later answers | As a confirmed seat, I want any later answer discarded without withdrawing readiness or issuing a prompt so that my channel stays confirmed. | High | Open | [build] | no |
| FR-004 | Non-matching answers never confirm | As the operator, I want a non-matching answer never to produce readiness so that the handshake still authenticates the channel. | High | Open | [ratchet] | yes — paired with FR-002's current answer on the same fixture as the positive control |
| FR-005 | Fresh prompt on start and on launch-bound expiry | As the operator, I want every new listener and every expired launch-bound prompt to ask for a fresh confirmation so that no listener skips the handshake. | High | Open | [ratchet] | yes — pinned by the existing restart, muted-replacement and launch-expiry tests |
| FR-006 | Every compared answer is removed | As the operator, I want the answer file removed after every comparison, including a discarded one, so that no answer is compared twice. | Medium | Open | [ratchet] | yes — paired with FR-001 on the same fixture |
| FR-007 | Frozen wake-channel text amended with a decision record | As a contract reader, I want the slice-1 wake-channel contract to state the new mismatch rule and a numbered decision row recording the change so that the frozen package matches the product. | High | Open | [build] | no |
| FR-008 | Skill tells seats to answer only the newest prompt | As a seat, I want the installed skill to say: answer only the newest confirmation prompt, at once, skip older ones; then allow time for reporting and check wake status for a new ready observation, and answer the newest prompt again only if none appears. | Medium | Open | [build] | no |
| FR-009 | An unanswered seat is never stranded silently | As a seat that is not launch-bound and never delivered the matching answer, I want the newest prompt to stay answerable with no expiry, as today, and the skill's wake-status step to be my recovery path. This is an accepted limit, not a new mechanism. A launch-bound seat that needs more than one expiry window per answer can still accumulate prompts, as today; the newest-only rule is its mitigation. | Medium | Open | [ratchet] | yes — pinned by FR-002's fixture, where the current answer still confirms after N discarded answers |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No confirmation without the current answer | Across the mission's tests, a non-matching answer never starts readiness reporting and never interrupts an existing reporter (0 cases). Handles appear only in the designated provider notification; the one-shot answer writer prints nothing; 0 handles or launch challenges appear in diagnostics or logs, and 0 launch challenges appear in MCP output. | Security | High | Open |
| NFR-002 | Confirmation latency unchanged | A current answer is confirmed by the same check and request sequence as before the change: it is compared at the next listener check (a quarter of the attach second), with no added wait or request. | Performance | Medium | Open |
| NFR-003 | Regression test cost | The backlog regression test completes in under 10 seconds on the CI runners. | Reliability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No CLI surface change | `attach --channel-nonce` keeps writing the answer and exiting 0 with no output. Reporting a stale or unconsumed answer from that command is a separate follow-up, because it changes the frozen CLI contract. | Technical | High | Open |
| C-002 | No bus, HTTP or store change | No route, schema, store format or vector changes. The frozen vector `attach-wrong-nonce` stays as it is and keeps passing. | Technical | High | Open |
| C-003 | One seam | Product changes are confined to the listener's confirmation check, its tests, the slice-1 contract text and freeze table, and the installed skill text. | Technical | High | Open |
| C-004 | Independent review | Reviews run on a different model from the implementer, preferably a different vendor, and each review brief names the security property in NFR-001 and User Story 3. | Process | High | Open |

### Key Entities

- **Confirmation prompt**: a channel notification carrying a one-time secret handle that the seat must echo back.
- **Outstanding handle**: the handle of the listener's most recent unanswered prompt, held only in that listener's memory.
- **Answer (candidate)**: the handle a seat writes back through `attach --channel-nonce` or an acknowledgement, kept in an owner-only local file until the listener compares it.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A seat holding a backlog of up to 50 confirmation prompts confirms its channel after answering the newest one, with 0 additional prompts issued. — [build] · no-op passable: no
- **SC-002**: After confirmation, 0 late answers withdraw readiness or cause a new prompt. — [build] · no-op passable: no
- **SC-003**: 100% of the existing wake-channel tests pass unchanged, including all three acknowledgement-nonce cases (matching, wrong, outside), except the three that pinned the old re-prompt rule (the wrong-nonce test, the held-inbox-read test and the launch-challenge privacy test), which are rewritten to the new rule. — [ratchet] · no-op passable: yes — paired with SC-001 on the same build

## Assumptions

- Handles are about 256 bits of randomness, so a blind match is negligible. A wrong answer grants no authority and yields no observable signal, and every new listener generates its own handle. Keeping the issued handle valid after a wrong answer deliberately keeps the outstanding prompt redeemable until confirmation or listener exit (post-plan reviews, 2026-12-20, confirmed S4).
- The trust boundary is the OS account (R-01, R-24, K-16). A same-account process can overwrite or delete a pending answer, which can delay confirmation (a denial of service, not a bypass); this was already outside the boundary.
- Accepted limit (lead, 2026-12-20, FR-009): a seat that is not launch-bound and whose current answer was overwritten or never written gets no new prompt; the newest prompt stays answerable indefinitely and the skill's wake-status step is the recovery path.
- Out of scope, tracked separately: an attach command that reports a stale or unconsumed answer (agent-bus#192's original point; follow-up agent-bus#234), and lid-close tolerance in general (see agent-bus#233).
