# Mission Specification: One live bus listener per conversation

**Mission Branch**: `feat/single-attach-per-conversation`
**Created**: 2026-12-16
**Status**: Draft
**Input**: Lead work request m-bg8nxc94tdvyd3mbfrmaqdwy5y (Kent's ruling, 2026-12-16), and issue agent-bus#226.

## Background

On 2026-12-15 Claude Code's fork-to-background copied a running project lead into a new background
session. The fork inherited the lead's provider configuration, so it started its own bus listener on
the lead's conversation. Both listeners received every wake. Whichever read first consumed the
delivery, and the real lead was told "deliveries pending" with nothing left to read. The fork could
also acknowledge, send and finish work as the lead. Nobody asked for the second session.

Today nothing stops this. The bus cannot tell a listener from any other process of the same
conversation, because both present the same session credential.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| **Listener** | The long-running bus process a provider session starts for its conversation (`agent-bus attach`). It receives wakes and serves the bus tools. | "attach channel" for the process; "MCP server" |
| **Holder** | The one live listener for a conversation on this machine and client profile. | "owner", "lock owner" |
| **Holder's session** | The provider process that started the holder, and every process it starts (its tool commands). | "the seat" when a process is meant |
| **Duplicate** | Any other provider session or process acting as the same conversation while a holder is live. | "fork" (a fork is one way to get a duplicate) |
| **Client profile** | The local configuration and state that the client uses (its config and state directories). | "hat" in requirements |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A duplicated session cannot listen (Priority: P1)

A lead is running with a live listener. A second provider session for the same conversation starts,
for example a fork that inherited the lead's configuration, and tries to start a listener.

**Why this priority**: This is the reported failure. A second listener steals wakes the real lead
was promised.

**Independent Test**: Start a listener for a conversation, then start a second one for the same
conversation on the same machine and profile. The second refuses; the first keeps receiving wakes.

**Acceptance Scenarios**:

1. **Given** a live holder for conversation C, **When** a second listener for C starts, **Then** it
   refuses with the catalogued "conversation held" code, prints one line naming C and saying another
   session already holds it, and exits nonzero, so the provider shows the bus tools as failed. The
   operator can find that line where the provider shows a failed tool server's output; the operator
   guide says where for each supported provider.
2. **Given** the same refusal, **When** the holder is inspected afterwards, **Then** it is unchanged: it
   still receives the next wake and its session, lease and credentials are untouched.

---

### User Story 2 - Recovery and restarts need no cleanup (Priority: P1)

**Why this priority**: A guard that leaves stale state after a crash would lock a seat out, which is
worse than the defect.

**Independent Test**: Kill a holder without warning, then start a listener for the same conversation.

**Acceptance Scenarios**:

1. **Given** a holder that crashed or was killed, **When** a new listener for the same conversation
   starts, **Then** it becomes the holder with no manual step.
2. **Given** a machine that rebooted while a holder was live, **When** a listener starts after the
   reboot, **Then** it becomes the holder.
3. **Given** a deliberate restart or resume of the same seat (relaunch, resume, autostart restart,
   launch-id listener), **When** the new listener starts while the old one is still shutting down,
   **Then** it waits a short bounded time and becomes the holder once the old one is gone.

---

### User Story 3 - A duplicate cannot act as the lead (Priority: P2) — DEFERRED to agent-bus#227

> **Split 2026-12-16 (lead ruling m-pn1vlixo5scsh2i0mmfm7ac0lz, which the request allowed).** Write-gating
> (this story, the three write-gating rows listed under "Deferred to agent-bus#227", and SC-004) moved to agent-bus#227 with its design. Reason: a
> process-tree check alone would have let the 2026-12-15 fork through, because the fork's daemon ran
> under the lead's provider process; the reliable distinguisher is provider-specific and has an open
> question. The story is kept below for #227.

**Why this priority**: Even without a listener, a duplicate session could read the lead's inbox and
acknowledge, send or finish work in the lead's name.

**Independent Test**: With a live holder, run a bus write for the conversation from a process that is
not part of the holder's session. Then run the same write from a tool command of the holder's session.

**Acceptance Scenarios**:

1. **Given** a live holder for C, **When** a process outside the holder's session runs a write for C
   (acknowledge, send, reply, work begin, work finish, or any other write as that conversation),
   **Then** the write is refused with the catalogued "not the holder" code, and nothing reaches the
   bus.
2. **Given** a live holder for C, **When** a tool command of the holder's session runs the same write,
   **Then** it behaves exactly as today.
3. **Given** no live holder for C, **When** any process runs a write for C, **Then** it behaves
   exactly as today.
4. **Given** a live holder, **When** the client cannot determine whether the caller belongs to the
   holder's session, **Then** the write fails closed with its own catalogued code, and its message says how to recover: close
   the duplicate session, or restart the seat.

---

### User Story 4 - The operator knows what to do (Priority: P3)

**Acceptance Scenarios**:

1. **Given** either refusal, **When** the operator or agent reads the operator guide or the agent skill,
   **Then** it says what the refusal means and that the fix is to close the duplicate session.

### Edge Cases

- Two listeners start at the same instant: exactly one becomes the holder.
- The holder's provider exits but the listener lingers: the listener exits when its provider closes
  its input, as today, and releases the hold.
- A listener for a different conversation on the same machine: unaffected.
- The same conversation on another machine or under another client profile: out of scope (C-003).
- A one-shot listener invocation that only hands over a channel nonce and exits: not a listener; it
  neither takes nor needs the hold.
- A refused write that carried a retry key: it is refused before any attempt is recorded, so the key is
  not consumed.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | One holder per conversation | As a lead, I want a second listener for my conversation refused with a catalogued code, a one-line message naming the conversation, and a nonzero exit, so that a duplicate session cannot take my wakes. | High | Open | [build] | no — a two-listener test on the same fixture shows the second refused and the first still receiving a wake |
| FR-002 | Refusal leaves the holder untouched | As a lead, I want the refused listener to make no bus call and change no shared state, so that my session keeps working. | High | Open | [build] | yes — paired with FR-001's fixture: the holder receives a wake after the refusal |
| FR-003 | No stale hold | As an operator, I want a crashed, killed or rebooted holder to release the hold automatically, so that no manual cleanup is ever needed. | High | Open | [build] | no — kill the holder, start a new listener, it becomes the holder |
| FR-004 | Restarts keep working | As an operator, I want relaunch, resume, autostart restart and launch-id listeners to keep working, waiting a bounded time for an exiting holder, so that legitimate restarts are never refused. | High | Open | [ratchet] | no — overlapping restart test where the old listener exits during the wait |
| FR-007 | No holder, no change | As any user, I want every command to behave as today when no listener holds the conversation. | High | Open | [ratchet] | yes — paired with FR-001's fixture with the holder stopped (a free conversation behaves as today) |
| FR-008 | Catalogued codes | As a contract owner, I want each new refusal in the frozen contract with its message, next step and vectors, so that the refusals are part of the contract. | High | Open | [build] | no — the vector suite runs the new vectors with zero gaps |
| FR-009 | Documented remedy | As an operator, I want the operator guide and the agent skill to explain both refusals and the remedy (close the duplicate session). | Medium | Open | [build] | no — doc checks name each new code |

### Deferred to agent-bus#227

> **Moved 2026-12-16** under the lead's split ruling (m-pn1vlixo5scsh2i0mmfm7ac0lz). spec-kitty requires every
> functional requirement in this table to map to a work package, so the three write-gating rows were moved
> here, with their text unchanged, and the old IDs written without the hyphen. They are not requirements of
> this mission.

- *Writes only from the holder's session* (was FR 005): As a lead, I want bus writes for my conversation from outside my session refused while I hold it, so that a duplicate cannot act in my name.
- *Unknown caller fails closed* (was FR 006): As a lead, I want a write refused with its own code when the client cannot tell whether the caller is in my session, so that a lookup failure never lets a duplicate through.
- *Out-of-tree writers keep a path* (was FR 010): As an operator, I want every writer that sends as a seat's conversation from outside the seat's process tree (the Office4 autostart health alert, the local-agent-bus watchdog, any cron or service, and other machines' equivalents) inventoried and moved to a path that still works, preferably a dedicated conversation with no listener, before the client is rolled out, so that no alert goes silent.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Platforms | FR-001 to FR-004 and FR-007 hold on Linux, macOS and Windows, each with tests at its platform layer that run in that platform's CI job. | Portability | High | Open |
| NFR-002 | Restart wait bound | A new listener waits at most 10 seconds for an exiting holder before refusing. | Reliability | High | Open |
| NFR-003 | Write overhead | The holder check adds at most 50 ms to a write at the 95th percentile on a developer machine. | Performance | Medium | Deferred to agent-bus#227 (lead ruling 2026-12-16) |
| NFR-004 | No server state | No new state on the bus server; the guard lives in the client. | Simplicity | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No provider-settings workaround | Do not change any seat's provider settings (for example turning off background sessions); Kent rejected that option on 2026-12-16. | Business | High | Open |
| C-002 | No live changes | No live controller, bus-root or install changes in this mission. Rolling the client out to Office4, Office3 and Mac is a separate step that needs Kent's go-ahead. | Operational | High | Open |
| C-003 | Local scope | The guard covers duplicates on the same machine and client profile. A duplicate on another machine or another client profile is out of scope and is filed as a follow-up. | Technical | High | Open |
| C-004 | Frozen contract | Any new refusal code or request field is added inside this mission, with vectors, following the contract standard. | Technical | High | Open |
| C-005 | Size and lean | The size gates and the lean-delivery posture apply. Rare internal-fault edge cases are accepted and documented, not engineered around. | Technical | Medium | Open |
| C-006 | CI | No metered GitHub Actions in local-agent-bus; agent-bus CI runs as usual. | Operational | High | Open |

### Key Entities

- **Hold**: the claim one listener has on a conversation on this machine and client profile. It exists
  only while the holding listener is alive.
- **Holder record**: what a write needs to know about the holder to decide whether the caller belongs
  to the holder's session. It is meaningful only while the hold is live.
- **Refusal codes**: "conversation held" (second listener), "not the holder" (write from outside the
  holder's session), "holder unverifiable" (the caller could not be checked).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a replay of the 2026-12-15 failure (a second listener started from a duplicate session),
  the duplicate gets no listener and the lead receives 100% of its wakes. — [build] · no-op passable: no
- **SC-002**: After a killed holder, a new listener for the conversation becomes the holder on the first
  try in 100% of test runs on each platform. — [build] · no-op passable: no
- **SC-003**: Every existing restart and resume test passes unchanged. — [ratchet] · no-op passable: yes
- **SC-004** (deferred to agent-bus#227): A write from outside the holder's session is refused in 100% of test runs, and the same
  write from inside it succeeds. — [build] · no-op passable: no

## Assumptions

- A duplicate on the same machine uses the same client profile as the session it copies (a fork
  inherits its environment). The 2026-12-15 case did.
- A provider starts its listener and its tool commands as descendants of one provider process. This
  was observed on Office4 for Claude Code; the plan verifies it for each supported provider and OS.
- An operator who wants to write as a held conversation closes that seat first. The operator's `op`
  helper uses its own client profile, so it is unaffected (C-003).
- Known out-of-tree writer (lead, 2026-12-16): the Office4 autostart health check
  (`deploy/autostart` in local-agent-bus, `go_send_alert`) sends its "Unhealthy sessions" blocker as
  a seat's conversation from systemd. #227 covers it; its change can be a companion PR in
  local-agent-bus.

## Out of Scope

- **Remaining gap, stated plainly.** This mission removes wake theft and the duplicate's wake signal. It
  does not remove CLI access: a duplicate session with no listener can still run bus reads and writes as
  the conversation if something prompts it. Closing that gap is agent-bus#227.

- Duplicates on another machine or client profile (C-003); filed as a follow-up.
- Changing provider behaviour or settings (C-001).
- Rolling the client out to live machines (C-002). (The out-of-tree writer rollout gate moved to agent-bus#227 with
  write-gating; this mission refuses no writes, so no live writer is cut off.)
