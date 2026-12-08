# Mission Specification · Slice 4e.2b hosted live proof and admission flip

**Mission Branch**: `kitty/mission-slice-4e2b-hosted-live-flip-01M94920` → `feat/slice-4e2b-hosted-live-flip`
**Created**: 2026-12-05
**Status**: Draft
**Input**: Lead order 2026-12-05 23:03Z: "run /spec-kitty.specify … for mission slice-4e2b … using your brief as the brief-intake source plus my 22:12Z gate rulings." The brief is worker B's 4e.2b mission brief (2026-12-05). It draws on the 4e.2 scope note, the 4e.2a1 and 4e.2a2 known limits and post-merge triage, and the 4e.2b live-run runbook draft with its pre-run T3 source research.

## Intent Summary

*Confirmed by the lead as the discovery gate on 2026-12-05 at 23:37Z (Decision Moment 01M9492PWZPFKWRJYAQ2VB0KKW), with five changes that are folded in below. Kent's intent is already recorded:*
- *the same-UID option (2), 2026-12-03;*
- *single-user hosts only, 2026-12-04;*
- *pre-allow options A/C, 2026-12-05;*
- *L2 ruling (a), 2026-12-05.*

Slice 4e.2a (missions `slice-4e2a-hosted-lifecycle-01M919WP` and `slice-4e2a2-hosted-closeout-01M9230X`) built the whole hosted seat lifecycle:
- attach and readiness;
- resume;
- stop;
- closeout and release.

All of it sits behind a closed admission seam and has been proven only against a T3 double.

This slice does three things, in this order:
1. **Proves the lifecycle once against real T3**, at the pinned release (v0.1.11, 59651c17), within Kent's turn budget.
2. **Supplies what an open admission needs:**
   - the predecessor link on resumed reservations;
   - the create claim on every hosted create;
   - the Claude pre-allow;
   - role-instruction delivery to the hosted agent;
   - a shipped pairing command.
3. **Opens hosted admission per provider**, each provider gated on its own green live run.

**Primary actor.** The operator, Kent, on a single-user host. He starts, resumes and closes hosted Claude Code and Codex seats through T3 with the shipped `agent-bus` binary.

**Rule that always holds.**
- A provider's admission opens only after that provider's live run is green. A red live run leaves that provider closed.
- Once admission is open, every guarantee that 4e.2a keyed on closed admission still holds for hosted seats:
  - only the launcher releases a redeemed seat;
  - a join without an attach handle refuses;
  - the pairing code, bearers, attach handle and proof never reach output.

**Boundaries.**
- Single-user hosts only. Peer-UID checking stays deferred (follow-up: kentonium3/agent-bus#119).
- These same-UID limits stay known limits under D73 and Kent's rulings:
  - the self-arm with the operator bearer;
  - the copied-home resume claim;
  - the pre-allow file inputs.
- This mission does not design a Codex pre-allow. Kent chooses the Codex carrier after the probe.

## Spec Risk

**R-PREALLOW: the Claude pre-allow may be shadowed.**
- At the pinned build, T3 merges the instance's `--settings` beneath its own selection settings (`ClaudeAdapterV2.ts:2323-2325` at 59651c17).
- If T3's settings shadow the pre-allow's allowed-command list, the pre-allow has no effect.
- The live checks C1–C4 decide this.
- **Conditional Kent gate:** only if C1–C4 show the allow is shadowed does Kent choose between two outcomes:
  - flip Claude Code with the hosted agent's bus calls prompting the operator; or
  - hold Claude Code closed until a different carrier exists.

  If the allow is not shadowed, there is no gate. This mission does not design a fallback.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Start a hosted Claude Code seat from the shipped binary (Priority: P1)

The operator pairs the shipped binary with T3 once. He then starts a hosted Claude Code seat. The hosted agent attaches and reads its role instructions. Its bus commands run without prompting him. Any other tool still asks for approval. When he stops the seat, it is released.

**Why this priority**: this is the outcome the whole of slice 4e exists for. It is the first hosted provider that can open.

**Independent Test**: on a shipped (untagged) build against the T3 double, start, attach, become ready, stop and release a Claude Code seat. Then repeat once live against T3 v0.1.11 within the turn budget.

**Acceptance Scenarios**:

1. **Given** a shipped build whose Claude Code admission has flipped, **When** the operator starts a hosted Claude Code seat, **Then** the seat is admitted, the agent attaches with its handle, and the seat becomes ready.
2. **Given** a hosted Claude Code seat, **When** the agent runs a bus command that its role needs, **Then** it runs without prompting the operator, and a tool outside that list still prompts (live C1–C4).
3. **Given** a redeemed hosted seat, **When** an operator other than the launcher presents release evidence, **Then** the seat is not released.
4. **Given** a shipped build with Claude Code admission still closed (before the flip commit), **When** the operator starts a hosted seat, **Then** it is refused with the current closed-admission refusal.

---

### User Story 2 - Resume a hosted seat safely (Priority: P1)

The operator resumes a seat whose earlier launch ended. The new reservation records which launch it continues. If the thread still holds paused work, the resume refuses without sending a turn. This includes a queued run that the operator held with T3's Stop. Once the work is cleared, retrying succeeds.

**Why this priority**: resume is the normal way back into a conversation. A resume that dispatched into paused work would act on work the operator had stopped.

**Independent Test**: offline against the T3 double: a resume with a held queued run refuses with no turn sent; clear it, retry, and the resume succeeds. Live on Codex: the A-prime sequence.

**Acceptance Scenarios**:

1. **Given** a resumed hosted seat, **When** the operator reads seat status, **Then** the reservation shows the predecessor launch before the resume dispatches.
2. **Given** a thread with a held queued run, **When** the operator resumes, **Then** the resume refuses with paused work and no turn is sent.
3. **Given** that refusal, **When** the operator clears the held work and retries at once, **Then** the resume succeeds.

---

### User Story 3 - Pair the shipped binary without exposing the code (Priority: P2)

The operator pairs the shipped binary with a T3 environment. He types the pairing code without it being echoed. Neither the code, the bearer nor a token path appears in any output.

**Why this priority**: without shipped pairing, an opened admission cannot be used. It ranks P2 because it serves Stories 1 and 2.

**Independent Test**: the pairing command, run under a pseudo-terminal with planted secret values, prints none of them in any captured stream.

**Acceptance Scenarios**:

1. **Given** a terminal, **When** the operator pairs, **Then** the code is read without echo and no secret appears in output.

---

### User Story 4 - Probe Codex and flip it on Kent's decision (Priority: P3)

The live run answers how a hosted Codex seat behaves under T3's approval and sandbox settings. Kent chooses the Codex carrier from those answers. Codex admission opens only after that choice, possibly in a follow-up commit.

**Why this priority**: Codex is not usable until its carrier is decided, so its flip trails Claude Code's.

**Independent Test**: the live run records an answer to each probe question. Codex admission stays refused until Kent's decision is recorded.

**Acceptance Scenarios**:

1. **Given** the live run, **When** the Codex probe completes, **Then** each probe question has a recorded answer.
2. **Given** no recorded carrier decision, **When** the operator starts a hosted Codex seat on a shipped build, **Then** it is refused with the closed-admission refusal.

### Edge Cases

- **A red live run.** The provider's flip does not land. Findings are reported, and nothing is fixed at the desk.
- **The pre-allow is shadowed.** R-PREALLOW's conditional Kent gate applies.
- **A copied CLI home.** Same operator credential, attempt and predecessor journal. Each copy can mint a handle, and one copy's cleanup can demote a seat the other redeemed. This is a known limit inside D73.
- **Path whitespace.** A pre-allow settings path with leading or trailing whitespace is altered, because T3 trims the value. All other characters round-trip.
- **Controller restart mid-lifecycle.** A redeemed new-mode seat still binds after the restart.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Per-provider admission flip | As the operator, I want shipped builds to admit hosted seat starts (new and resume) per provider. Claude Code opens after its live run is green (C1–C4 plus the lifecycle). Codex opens only after Kent's carrier decision, possibly in a follow-up commit. Until its flip, a provider is refused with the current closed-admission refusal. | High | Open | [build] | no |
| FR-002 | Closeout and join guarantees keyed on hosted seats (SECURITY MUST-COVER) | As the operator, I want a hosted seat's release and join rules to hold because the seat is hosted, not because admission is closed: (a) only the launcher's evidence releases a redeemed hosted seat; (b) a stop still releases an unbound placeholder reservation; (c) a hosted join without an attach handle refuses. Each half is shown on an opened-admission build. | High | Open | [ratchet] | no — each half pairs with a same-fixture positive control (launcher release succeeds; handled join succeeds) |
| FR-003 | Predecessor link on resumed reservations | As the operator, I want a resumed hosted reservation to record the launch it continues and seat replies to show it, with the public reservation view widened by a superseding freeze row in the same change. | High | Open | [build] | no |
| FR-004 | Create claim on every hosted create | As the operator, I want every hosted create to carry the claim derived from its journaled create command, so a second CLI home cannot dispatch a turn under another home's launch. | High | Open | [build] | no |
| FR-005 | Claude Code pre-allow wired | As the operator, I want a hosted Claude Code seat to launch on the dedicated pre-allow instance, so the bus commands its role needs run without prompting and every other tool still prompts. | High | Open | [build] | no |
| FR-006 | Role instructions shown to the hosted agent | As the operator, I want the hosted agent shown its role instructions before the acknowledgement is recorded, replacing the launcher-side acknowledgement (kentonium3/agent-bus#154). | High | Open | [build] | no |
| FR-007 | Shipped pairing command | As the operator, I want a shipped pairing command that reads the code without echo and never prints the code, the bearer or a token path. Its name follows the existing CLI noun-verb pattern and is settled at plan. | High | Open | [build] | no |
| FR-008 | Paused work refuses resume, including a held queue (MUST-COVER) | As the operator, I want a resume into a thread that holds paused work, including a held queued run, to refuse with no turn sent, and an immediate retry after clearing to succeed. An offline test proves that the paused-work check treats a held queued run as paused. | High | Open | [ratchet] | no — paired with the cleared-thread retry on the same fixture |
| FR-009 | Windows still refuses | As the operator, I want Windows builds to keep refusing hosted launch after the flip. | Medium | Open | [ratchet] | no — paired with the same start admitted on Linux |
| FR-010 | First-contact launch-argument check fails closed | As the operator, I want a hosted launch to refuse when the T3 instance's launch arguments differ from what the bus installed. | High | Open | [ratchet] | no — paired with the matching-arguments start on the same fixture |
| FR-011 | Codex probe answered | As Kent, I want the live run to record answers to the Codex probe questions, so I can choose the Codex carrier: does attach prompt under the untrusted approval policy, does the bus call work in the read-only sandbox, and does a prefix allow suppress the prompt? | Medium | Open | [build] | no |
| FR-012 | Known limits reconciled at the flip | As the operator, I want every 4e.2a known limit that the flip affects either restated in the flip PR citing its ruling, or retired with a test, plus a one-line note to Kent. | Medium | Open | [build] | yes — reviewed against the full known-limit list, with each limit named and dispositioned |
| FR-013 | Settings-path quoting round-trips | As the operator, I want the pre-allow launch argument's quoting to round-trip any absolute path through T3's argument parsing. One offline vector covers `$`, backticks, a newline, a backslash before `$`, and a double quote. The related known limit narrows to "T3 trims leading and trailing whitespace". | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Live turn budget | The live run uses at most 11 turns on Claude Code and at most 10 on Codex, counted from the run log. | Cost | High | Open |
| NFR-002 | Own-run detection bound | The observed maximum own-run detection time is recorded. The 2 s bound is raised only if that maximum exceeds 1.5 s. | Reliability | Medium | Open |
| NFR-003 | No secret in output | Zero occurrences of the planted pairing code, bearer, attach handle or proof in every captured output stream of the shipped build. | Security | High | Open |
| NFR-004 | Size within re-grounded caps | Product and test line counts stay within the caps set at plan. Tests are re-grounded from the fixture floor, and each component stays within its high estimate. | Maintainability | Medium | Open |
| NFR-005 | Restart resilience | A redeemed new-mode seat binds after one controller restart in 1 of 1 live trials. | Reliability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Flip last, per provider | Each provider's flip commit lands only after that provider's green live run, which Kent explicitly approved. Codex also waits for Kent's carrier decision. A red run means no flip for that provider and no fixing at the desk. | Process | High | Open |
| C-002 | Single-user hosts | Hosted seats run on single-user hosts only. Peer-UID checking is deferred (Kent, 2026-12-04). | Security | High | Open |
| C-003 | Same-UID limits stay known limits | The self-arm, the copied-home resume claim and the pre-allow file inputs stay known limits under D73, Kent's 2026-12-03 option (2) and his 2026-12-05 ruling (a). No new defence and no Kent gate. | Security | High | Open |
| C-004 | No Codex pre-allow design | This mission does not design a Codex pre-allow. The Codex carrier is Kent's decision after the probe. | Scope | High | Open |
| C-005 | Pinned T3 and harness safety | T3 is pinned at v0.1.14 (c0eed7328db2609e5a535be704e90638aef1c111). Amended 2026-12-08 from v0.1.11 (59651c17) by lead ruling, on Kent's rule that live runs use stable releases only; `OrchestrationV2RunStatus` is at `packages/contracts/src/orchestrationV2.ts:792` at that pin. The harness deletes nothing. Credentials go only to the bound origin. The attach handle comes from stdin only. The proof file is mode 0600. | Security | High | Open |
| C-006 | Lean posture | lean-delivery@1 applies: one owning test per behaviour, and tests reuse the 4e.2a lifecycle fixture and the 4e.1 live harness. | Process | Medium | Open |
| C-007 | Fold A16 for headroom | Fold the cli cleanup A16 from kentonium3/agent-bus#160 (about −7 lines, expiry bounds derived from field names) as headroom within the cli cap. | Scope | Medium | Open |

### Key Entities

- **Hosted reservation**: a seat's pending hosted launch. It gains a link to the predecessor launch when it is a resume.
- **Create claim**: the digest that ties a hosted create to the journaled create command of the CLI home that made it.
- **Pre-allow instance**: the dedicated T3 Claude Code instance whose launch settings list the commands that run without prompting.
- **Held queued run**: a T3 queued run that the operator's Stop marked held. It counts as paused work.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The operator completes one full hosted Claude Code lifecycle live (pair, start, attach, ready, stop, release, resume) within 11 turns. — [build] · no-op passable: no
- **SC-002**: A shipped build admits Claude Code hosted starts only after the flip commit, and refuses before it. — [build] · no-op passable: no
- **SC-003**: Zero secret values appear across all captured output of the live run and the shipped-build tests. — [ratchet] · no-op passable: no
- **SC-004**: Every Codex probe question has a recorded answer, delivered to Kent for his carrier decision. — [build] · no-op passable: no
- **SC-005**: Every 4e.2a known limit affected by the flip is restated or retired, with none left undispositioned. — [build] · no-op passable: yes — reviewed against the named list

## Assumptions

- T3 v0.1.11 behaves live as its source at 59651c17 reads. The pre-run research covers the held queue, launch-argument parsing and settings resolution. What only a live instance can show is checked in the live run.
- Kent's desk time is available for one live session per provider.
- The 4e.2a lifecycle fixture and the 4e.1 live harness can be reused without a new fixture.

## Mission record

- **2026-12-05 23:5xZ, tasks on spec-kitty `538f41cfc`.** Seven WPs, serial (WP01 to WP07), finalized in `b17d1e07`: seven code lanes, no planning lane. Success criteria all referenced. The first real `finalize-tasks` refused with `TOPOLOGY_SETTLEMENT_REFUSED: create_return_branch 'feat/slice-4e2b-hosted-live-flip' does not exist`, because the mission was created from another checkout and the driver's checkout had only `origin/feat/slice-4e2b-hosted-live-flip` (`12bcbf2`). Following the message, the local branch was created tracking the remote, and the rerun succeeded. No state was changed by the refusal.
