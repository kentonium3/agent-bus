# Mission Specification: Attach handshake bound and channel-answer report

**Mission Branch**: `kitty/mission-attach-bounds-01MAD1TY` (lands on `feat/attach-bounds`, PR into `main`)
**Created**: 2026-12-21
**Status**: Draft
**Input**: Lead request m-w3zdwsyvutadvajisgrlk3827y (2026-12-21): "Two small attach fixes, as one full mission (they change the frozen wake contract): agent-bus#241 and #234." Lead triage ruling for #241: https://github.com/kentonium3/agent-bus/issues/241#issuecomment-7904176405. Intent confirmed through decision DM-01MAD1VR755D2S56BH4HSW1KD7.

## Context

`agent-bus attach` is the per-conversation wake channel: an MCP stdio server that a provider (Claude Code) starts for a seat. Two gaps remain in its frozen slice-1 contract.

1. **No handshake bound (#241).** After the provider sends `initialize`, attach waits for `notifications/initialized` with no time limit. A provider that never sends it holds attach, and the conversation lock, forever. The contract's step 6 (published D100) says attach waits "at most the provider handshake bound", but the bound is not defined. A seat that was revoked or retired therefore never gets its terminal report.
2. **Silent channel answers (#234).** `attach --conversation C --channel-nonce N` writes the answer to a local file and exits 0 with no output, whatever happens next. The listener may discard N because it is stale, may already be confirmed, or may not be running at all, and the seat can't tell any of these from success. Its only signal is a later `wake status` reading, and the seat has to work out what that reading means.

Directive 6 (Kent, 2026-12-21, relayed by the lead), "deterministic detection, AI interpretation", applies. Both fixes move a decision the seat currently has to infer into fixed code. Attach decides the outcome and returns a catalogue code with an exact next step. The seat only runs that step.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A broken provider cannot hold attach forever (Priority: P1)

The operator's provider starts attach for a seat and sends `initialize`, but never sends `notifications/initialized`, because of a provider bug, a hung client or a half-closed transport. Within a fixed bound, attach gives up. It exits with a non-zero status and writes one diagnostic line naming a catalogue code. It does not contact the bus, and it releases the conversation so that a restarted seat can take it at once.

**Why this priority**: A held conversation blocks every later attach for that seat with `conversation_held`, and a revoked seat never learns it was cut off. This is a silent, unbounded hang.

**Independent Test**: Run attach against a scripted provider that sends `initialize`, answers nothing else and keeps stdin open. Measure the exit time, exit status and stderr. Then start a second attach for the same conversation and confirm that it gets the conversation without waiting.

**Acceptance Scenarios**:

1. **Given** a provider that sends `initialize` and never sends `notifications/initialized`, **When** the bound passes, **Then** attach exits 2 with one stderr line carrying the handshake-bound catalogue code, has made no bus request, and has written nothing to stdout after the `initialize` answer.
2. **Given** that same provider, **When** attach has exited, **Then** a new attach for the same conversation takes the conversation without a `conversation_held` wait.
3. **Given** a provider that sends `notifications/initialized` promptly, **When** attach runs, **Then** behaviour is unchanged: no handshake diagnostic, and the session proceeds as before. This is the positive control for scenario 1.

---

### User Story 2 - A seat learns at once whether its channel answer was taken (Priority: P1)

A seat answers a "Confirm this wake channel" prompt by running `attach --channel-nonce N`. The command tells it, within a short fixed bound, which of these happened:
- the listener accepted the answer, so the channel is confirmed;
- the answer was stale, because it was not the listener's current prompt;
- the listener was already confirmed, so nothing more is needed;
- no listener took the answer.

Each outcome other than accepted names its catalogue code and the exact next step, so the seat follows the step instead of inferring state from `wake status`.

**Why this priority**: This is the last part of the 2026-12-19/20 prompt-loop incident (#192, #233). Seats could not see that their answers were going nowhere.

**Independent Test**: With a running listener holding a known outstanding handle, run the writer with the current handle, with an older handle, after confirmation, and with no listener running. Check the exit status, stderr and timing for each.

**Acceptance Scenarios**:

1. **Given** a live, unconfirmed listener whose outstanding handle is H, **When** the seat runs `attach --channel-nonce H`, **Then** the channel is confirmed, and the command exits 0 with no output, as today.
2. **Given** that listener, **When** the seat answers with a different, well-formed handle, **Then** the command exits non-zero with the stale-answer catalogue code. The next step tells the seat to answer only the newest confirm prompt. No readiness starts, and the listener issues no new prompt.
3. **Given** a listener that is already confirmed, **When** the seat answers again with any handle, **Then** the command reports the already-confirmed outcome, and confirmation and readiness are unaffected.
4. **Given** no listener running for the conversation, **When** the seat answers, **Then** the command returns within the bound with the not-consumed catalogue code. The next step tells the seat to check wake status.

---

### User Story 3 - The frozen contract says exactly what attach does (Priority: P2)

A contract reader, or a second implementation, finds the handshake bound's value and the channel-answer outcomes stated in the slice-1 contract. Each change carries a numbered decision row, and the vectors or tests pin the behaviour.

**Why this priority**: Both behaviours change frozen CLI surfaces, and the project's contracts-first rule (charter P2) needs the text and the decision row before the code.

**Independent Test**: Read the amended contract text and freeze table, run contract validation and the vector gate, and confirm that every new outcome is pinned.

**Acceptance Scenarios**:

1. **Given** the amended contract, **When** a reader looks up the provider handshake bound, **Then** they find a fixed value in seconds and the exact exit behaviour.
2. **Given** the amended contract, **When** a reader looks up `attach --channel-nonce`, **Then** they find each outcome with its exit status, catalogue code and next step.

### Edge Cases

- **Provider never sends `initialize` at all:** this is outside #241. The bound covers the wait for `notifications/initialized` once `initialize` has been answered. The stdin-close rule still ends attach when the provider exits.
- **Provider closes stdin during the bounded wait:** the existing exit-0-on-stdin-close rule applies. The bound must not turn a clean close into exit 2.
- **Handshake completes just before the bound:** the session proceeds normally. There is no partial state.
- **Two writers answer at once, or a later write replaces an earlier one before the listener reads it:** the replaced answer reports not consumed. This race is not reported separately (lean scope, per the lead).
- **Listener running but not yet live** (still joining or reconnecting), so it is not comparing answers yet: the answer stays on disk and the writer reports not consumed. A later listener check may still accept it. The next step, check wake status, covers this.
- **Enrolment answer written by `governance acknowledge --channel-nonce`:** unchanged. Only the `attach --channel-nonce` writer reports outcomes.
- **Unwritable or unsafe answer file:** unchanged. The existing local-state refusals apply before any wait.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Handshake bound ends a stalled attach | As the operator, I want attach to stop waiting for `notifications/initialized` after a fixed bound of 60 seconds so that a broken provider cannot hold the seat forever. | High | Open | [build] | no |
| FR-002 | Bound expiry is a catalogued, local-only exit | As the operator, I want a bound expiry to exit 2 with one stderr line naming a catalogue code and message, with no bus request and no further stdout, so that the failure is visible and cheap. | High | Open | [build] | no |
| FR-003 | Bound expiry frees the conversation | As the operator, I want the conversation released when the bound expires so that a restarted attach takes it at once. | High | Open | [build] | no — paired with the existing `conversation_held` refusal on the same fixture as the positive control |
| FR-004 | Prompt handshakes are unaffected | As a seat, I want a provider that completes the handshake inside the bound to see no change in behaviour or timing. | High | Open | [ratchet] | yes — positive control for FR-001 on the same scripted-provider fixture |
| FR-005 | Accepted answer stays silent | As a seat, I want an answer that confirms the channel to exit 0 with no output, as today. | High | Open | [ratchet] | yes — positive control for FR-006 to FR-008 on the same listener fixture |
| FR-006 | Stale answer is reported | As a seat, I want an answer the listener compared and rejected to exit non-zero with a catalogue code and a next step naming the newest-prompt rule so that I stop answering old prompts. | High | Open | [build] | no |
| FR-007 | Already-confirmed answer is reported as harmless | As a confirmed seat, I want an answer after confirmation to exit 0 with one stderr note saying the channel is already confirmed, without disturbing it (lead ruling (b)). | Medium | Open | [build] | no |
| FR-008 | Unconsumed answer is reported within a bound | As a seat, I want an answer that no listener compares within a short fixed bound to report a catalogue code and a next step to check wake status so that I learn of a missing or not-yet-live listener. | High | Open | [build] | no |
| FR-009 | Listener behaviour on answers is otherwise unchanged | As the operator, I want the listener's comparison rules from #192 kept: only equality confirms, mismatches never start readiness or a new prompt, and every compared answer is removed. | High | Open | [ratchet] | yes — pinned by the existing #192 tests and the `attach-wrong-nonce` vector |
| FR-010 | Contract text and decision row | As a contract reader, I want slice-1 surfaces.md steps 3 and 6 amended, with the bound's value, the outcomes, codes and next steps, plus one numbered freeze row recording both changes. The row takes the next free number at PR time (lead ruling). | High | Open | [build] | no |
| FR-011 | Skill follows the reported outcome | As a seat, I want the installed agent-bus skill to tell me to act on the outcome attach reports, instead of inferring state from wake status. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Bound timing | On a stalled handshake, attach exits between 60 s and 62 s after it answered `initialize` (tests may scale the attach second, as existing tests do). | Reliability | High | Open |
| NFR-002 | Answer report latency | Every `attach --channel-nonce` call returns within 3 seconds in every outcome. | Performance | High | Open |
| NFR-003 | No secret leakage | 0 handles or launch challenges appear on stdout, stderr or in logs in any new outcome, the stale outcome included. | Security | High | Open |
| NFR-004 | Test cost | Each new test finishes in under 10 seconds on the CI runners, using a scaled attach second. | Reliability | Medium | Open |
| NFR-005 | Three platforms | New tests pass on Linux, macOS and Windows CI. | Portability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Fixed bound | The handshake bound is a fixed constant of 60 s, written into the contract text. It is not a policy, client.json or flag setting (lead ruling on #241). | Technical | High | Open |
| C-002 | No bus contact on bound expiry | A bound expiry makes no bus request and no membership check (lead ruling on #241). | Technical | High | Open |
| C-003 | No server change | No HTTP route, schema, store format or server behaviour changes. Changes are confined to the attach process, the local answer file handling, the catalogue, the contract text, tests and vectors, and the skill text. | Technical | High | Open |
| C-004 | Lean | No machinery for rare cases: no new flags (no `--wait`; the report is on by default, lead ruling (a)), no separate report for the overwrite race, no retries inside the writer. | Technical | High | Open |
| C-005 | Independent review | Codex gpt-6.2-astra implements at high effort. Fable 5.2 reviews, with Opus 5.5 as fallback, and Codex runs the post-plan review at top effort. Review briefs include a Directive 6 check and the NFR-003 security property. | Process | High | Open |
| C-006 | Directive 6 | The plan classifies each step of both flows as deterministic (attach decides) or judgment (the seat decides). No outcome is left for the seat to infer from prose. | Process | High | Open |

### Key Entities

- **Provider handshake bound**: a fixed number of seconds that attach waits for `notifications/initialized` after answering `initialize`.
- **Channel answer**: the handle a seat writes with `attach --channel-nonce`, kept in an owner-only local file until the listener compares it.
- **Answer outcome**: the listener's verdict on one answer (accepted, stale or already confirmed). If the listener gives no verdict within the bound, the writer concludes not consumed.

## Success Criteria *(mandatory)*

- **SC-001**: A stalled provider handshake ends attach in at most 62 seconds and frees the conversation, in 100% of test runs — [build] · no-op passable: no
- **SC-002**: A seat gets one of four distinct, named outcomes for every channel answer within 3 seconds; no outcome other than accepted exits silently — [build] · no-op passable: no
- **SC-003**: The 2026-12-20 prompt-loop scenario (a backlog of old prompts) is visible from the answers alone: every old answer reports stale, and the newest reports accepted — [build] · no-op passable: no
- **SC-004**: Existing attach behaviour for healthy providers and current answers is unchanged: the existing wake tests and slice-1 vectors pass unmodified, except where a contract row changes them — [ratchet] · no-op passable: yes — paired with SC-001 and SC-002 on the same fixtures

## Assumptions

- The listener's answer check runs only while its session is live, about four times per attach second (current code). A short bound of a few seconds is enough for a live listener.
- Today Claude Code always sends `notifications/initialized`, so the bound never fires for healthy seats.
- Exit status 2 and catalogue codes follow the existing CLI refusal convention. The plan names each code after checking existing catalogue codes first; for example, `channel_not_ready` may already fit the not-consumed outcome. New codes are added only where no existing code means the same thing (lead ruling (c), DM-01MAD1VR755D2S56BH4HSW1KD7).

## Out of Scope

- A provider that never sends `initialize`.
- Any change to `governance acknowledge --channel-nonce`.
- Lid-close tolerance beyond these two fixes (#233), and rejoin after a pause (#231).

## Addition (2026-12-21, plan alignment)

Lead ruling in the plan alignment (decision DM-01MAD28TF4TY0J2W4HGQBNYFXH, message m-n9sxjqvtrfoj7yarzpdakivxsd): the 60 s handshake bound is timed **from when attach holds the conversation lock**, not from its `initialize` answer. This changes two things above:
- NFR-001's start point. The exit window becomes 60–62 s from when attach holds the lock.
- The edge case "Provider never sends `initialize` at all", which the bound now covers.

Such a provider also gets `handshake_timeout` and exit 2. Nothing else in the spec changes.

## Addition (2026-12-21, post-plan review)

Lead rulings after the Codex post-plan review (message m-fcb6wk663jb57mu3tbj25gv917):
- **FR-006:** the stale next step is conditional: answer a different, newer confirm prompt if one is visible; otherwise stop and report it. A stale answer does not prove that a newer prompt exists.
- **FR-008:** the outcome has its own local code, `channel_answer_not_consumed`. Its next step is the wake status command with the real conversation filled in.
- **NFR-004:** the 10-second limit exempts one vector, `attach-handshake-timeout`, which waits the real 60 s.
- **User Story 2 and SC-002:** the already-confirmed outcome is reported by a fixed note, not a catalogue code (FR-007).
