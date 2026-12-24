# Mission Specification: Seat restart and adoption (vertical slice 2)

**Mission Branch**: `feat/seat-restart` (spec-kitty working branch `kitty/mission-seat-restart-01MAGJTN`)
**Created**: 2026-12-23
**Status**: Draft
**Input**: Lead assignment m-nex8ud78szt1jzkr10fhmwgnpg (2026-12-23), vertical slice 2 "restart a seat" (journey 7 in the draft journey catalogue). The requirement set was confirmed by the lead on 2026-12-23 (m-khueahl3rxdytmpgdrlv2cmeif; decision 01MAGJVQ16FD4PHEQA63BBN37K), with the adoption questions decided in the same message (decisions 01MAGJVFMSFTNS0591688JZ25D, 01MAGJVJ292J9SS513CY7MNYA1, 01MAGJVMH18TG0JS9GQSZHHX9F).

## Intent Summary

**Primary actors**:
- **Operator**: the human who runs agents and makes decisions. Here the operator restarts seats and adopts existing sessions as seats.
- **Seat**: a configured place for an agent in a project with a role on a machine. It outlives its sessions.
- **Lead**: assigns the seat work and needs it back working.

**Trigger**: a seat's provider stopped: it was killed, it crashed, the machine slept with the lid closed, or the machine rebooted.

**Desired outcome**: the operator runs one command, `agent-bus start --seat S`, and the same seat comes back on its same conversation with the same agent identity, through mission B's resume. It needs no new identity, no hand-edited file and no pasted prompt. When the identity can't resume, the same command starts a fresh session on the same seat and says so. Separately, the operator can make an existing hand-started conversation into a seat with one command, keeping its identity, so that today's hand-started seats on Office4 can restart the same way at the Stage B rollout.

**Scope**: Linux, terminal (tmux) backend, on Office4. Everything else is deferred, with one line each below.

**Base**: main plus mission C (agent-bus#225 slice 1). Mission C's landing ref (`land/seat-entry-point-slice1`, d542d516) doesn't yet contain mission B's landing on main (5c2179a7). This mission is specified against the behaviour of main plus C and is rebased when C lands on main.

**Governing rules**:
- A restart never mints a new identity for a session that can resume. Mission B's resume decision is the only rule for whether it can (C-001).
- A session that can't resume never blocks its seat: the seat gets a fresh session and the operator is told. No work is handed over automatically (Kent, 2026-12-21).
- After adoption, only the seat's launch profile holds a usable credential for that session (deferred with adoption to agent-bus#338; see deferred.md).

```mermaid
flowchart LR
    dead[Provider stopped] --> start["start --seat S"]
    start -->|process proven absent| endold[End the old launch]
    start -->|process alive| running[already_running]
    start -->|probe unknown| refuse[Refuse could_not_check]
    endold --> decide{Mission B: can the session resume?}
    decide -->|yes: live, away, gone, or rule-retired within 7 days| resume[Same session id, new credential, same conversation]
    decide -->|no: past window, removed, revoked| fresh[Fresh conversation on the same seat, identity_resumed false]
    resume --> enrolled[Seat enrolled, gets work, wakes]
    fresh --> enrolled
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Restart a seat whose provider stopped (Priority: P1)

A seat's provider stops: it was killed, it crashed, or the machine slept or rebooted. The operator runs `agent-bus start --seat S`. The seat comes back on its recorded conversation with the same session identity and keeps its claims and assignments. The operator doesn't run a stop command first and doesn't look up a launch id or an epoch.

**Why this priority**: it is journey 7's promise. Today the command is refused right after a provider dies, while the old lease is still live, and the operator has to find and run a separate stop command first. Agent-bus#231 recorded a pause that ended with a new identity and lost claims.

**Independent Test**: on a scratch bus, add and start a seat and let it join. Kill the provider, then run `start --seat S` at once. Check that the session id is unchanged, that the seat reaches enrolled, and that assigned work wakes it.

**Acceptance Scenarios**:

1. **Given** an enrolled seat whose provider was killed while its lease is still live, **When** the operator runs `start --seat S`, **Then** the old launch is ended, and the seat resumes on the same conversation with the same session id, a new credential and its claims kept.
2. **Given** a seat whose session is away (lease lapsed during sleep), **When** the operator runs `start --seat S`, **Then** the seat resumes with the same session id and its held claims kept.
3. **Given** a seat whose session is gone, or retired by the inactivity rule within the 7-day resume window, **When** the operator runs `start --seat S`, **Then** the seat resumes with the same session id.
4. **Given** a seat whose provider is still running, **When** the operator runs `start --seat S`, **Then** nothing is launched and the reply says it is already running.
5. **Given** a seat whose launch can't be checked (probe unknown), **When** the operator runs `start --seat S`, **Then** nothing is launched, and the reply names the reason and the next step.

---

### User Story 2 - A seat whose identity can't resume starts fresh (Priority: P1)

When mission B says the session can't resume (rule-retired past the 7-day window, removed with `session remove`, or its credential revoked), the same command starts a fresh session on the same seat. The output says the old identity could not resume. Nothing is asked, and no work is handed over.

**Why this priority**: without it, a restart after a long absence or a deliberate removal is a dead end that needs a new seat name.

**Independent Test**: on a scratch bus, retire a seat's session by `session remove`, run `start --seat S`, and check that a new conversation is recorded on the same seat, that the seat reaches enrolled under a new session id, and that the output says the identity was not resumed.

**Acceptance Scenarios**:

1. **Given** a seat whose session was rule-retired more than 7 days ago, **When** the operator runs `start --seat S`, **Then** a fresh conversation is recorded on the same seat and started, and the output says the old identity could not resume.
2. **Given** a seat whose session was removed or whose credential was revoked, **When** the operator runs `start --seat S`, **Then** the same happens. The reply no longer tells the operator to add a new seat.
3. **Given** either case, **When** the fresh session enrols, **Then** the old identity's open work is not reassigned. The commitments ladder still shows it to the lead.

---

User Story 3 (adoption) moved unchanged to [deferred.md](deferred.md) on 2026-12-23 (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I4).

### Edge Cases

- **Restart while the provider is still starting.** A start inside the previous launch's join deadline answers busy. It never launches twice.
- **Two restarts at once.** At most one launch happens (the existing attempt and overlap rules).
- **Machine rebooted.** A reboot counts as proof the process is absent, so the restart proceeds without a stop.
- **Probe can't tell.** An unknown probe never ends a launch and never starts a second provider.
- **Seat on hold.** A held seat is left alone, as today.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | One command restarts a seat | As the operator, I want `agent-bus start --seat S` to bring a seat whose provider stopped back on its recorded conversation and session identity, whether its lease is still live, away, gone, or rule-retired within the resume window, with no stop command first: when the process is proven absent, start ends the old launch itself, so that a restart is one command. A live process still answers already running, and an unknown probe still refuses. | High | Open | [build] | no — on the same fixture today the command refuses `could_not_check` while the lease is live; the check requires the same session id after the restart |
| FR-002 | Seat resume follows mission B's rule | As the operator, I want a seat to resume every session that mission B's resume decision allows (away, gone, or rule-retired within the window), so that a seat's restart and a conversation's own return agree. | High | Open | [build] | no — an away seat's restart is refused `state_conflict` today; the check requires the same session id |
| FR-003 | A non-resumable seat starts fresh on the same seat | As the operator, I want `start --seat S` for a session past the window, removed or revoked to record a fresh conversation on the same seat, start it, and say the old identity could not resume, asking nothing and handing over no work, so that a seat is never a dead end. | High | Open | [build] | no — today a removed session's restart answers `state_conflict` naming a new seat; the check requires a fresh conversation on the same seat |
| FR-005 | Contracts for restart and adoption | As a maintainer, I want the restart and adoption contract vectors un-parked, corrected and run in CI, with their runner, catalogued codes and a freeze row for every changed reply, and with `start --seat` as the one restart command (no `seat restart` command), so that the behaviour is pinned before and after it is built. | High | Open | [build] | no — the vectors are parked and their runner is missing today; the check requires them to run and pass in CI |

**Amendments, 2026-12-23** (post-plan review round 1 and the lead's rulings m-dumnvqgipwzjopjoqoerjhej6e and m-lhtnei6f0jfmt0xc2prjqetzwr; the rows above are kept as first registered):

- **FR-001, claims.** A restart keeps the session's claims. The old launch is released with the session made away (B's claim hold), not gone. Acceptance claims a delivery before the kill and checks that the same delivery is still leased to the same session after the restart.
- **FR-003, revocation.** A revoked base credential doesn't start a fresh session directly. The restart refuses with the credential-recovery next step: register again on that machine, which makes a new agent. After that, `start --seat S` starts a fresh session on the same seat with the new base credential. A removed session starts fresh at once. The server decides which case applies and returns it with the exact next step. The client doesn't recompute the window.
- **FR-003, no overwrite.** A fresh start replaces the seat's conversation only if it is still the one the decision was made on.

**Scope split, 2026-12-23** (lead ruling m-kb1rtrgku9000s60w5rmab65w9, 2026-12-23): adoption is its own slice, agent-bus#338. **The adoption requirement is deferred to agent-bus#338**, along with User Story 3, its success criterion and its amendments, which moved to [deferred.md](deferred.md). The adoption decisions (adoption_entry_command, adoption_credential, adoption_live_session) are kept as history, and agent-bus#338 re-decides the credential design. This mission delivers FR-001, FR-002, FR-003 and FR-005 (restart contracts only).

**FR-005 amendment, 2026-12-23** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I4): this mission delivers the restart contracts only. The adoption contract wording of FR-005 is deferred with adoption to agent-bus#338 (see deferred.md).

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Steps | A restart takes 1 operator command and an adoption takes 1 operator command plus the printed launch line at most, with 0 hand-edited files and 0 pasted prompts. | Usability | High | Open |
| NFR-002 | Lean budget | The plan gives a size estimate in lines for each component it changes, and the shipped additions stay within the estimate plus 20%, or the overrun is recorded with its reason. | Maintainability | Medium | Open |
| NFR-003 | Restart time | On Office4, a restart from the command to the seat being enrolled takes under 60 seconds in each of 3 acceptance runs, excluding provider prompts the operator answers. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Restart reuses mission B | Restart and adoption use mission B's resume decision and rejoin only. This mission adds no identity, continuity or rejoin path of its own. | Architecture | High | Open |
| C-002 | Terminal backend, Linux | Restart and adoption are built and accepted for the terminal backend on Linux. The attended backend (and its operator-profile defect, agent-bus#328), macOS, Windows and hosted seats are deferred. | Scope | High | Open |
| C-004 | Contracts first | Every changed reply, command and refusal has its schema, catalogued code with next step, vectors and freeze row before it is implemented (charter P2, P6). | Governance | High | Open |
| C-005 | Restart before adoption | Restart (FR-001, FR-002, FR-003 and the restart vector) is in work packages built and accepted before adoption (FR-004 and the adoption vector), so that restart can ship without adoption. | Delivery | High | Open |
| C-006 | Everything ships in the Go binary | No host script, unit or hand-kept file is added or needed (agent-bus#237). | Architecture | High | Open |

### Key Entities

- **Seat**: the configured place for an agent. It holds its workspace, recorded conversation, backend, state and bound session.
- **Session**: an agent's membership on a conversation. It keeps its id across a resume, and gets a new credential and a higher incarnation.
- **Launch**: one start of a seat's provider, with its launch id and epoch. A restart ends the old launch before starting a new one.
- **Launch profile**: the seat's own credential store, from which its provider joins. It is the only place an adopted session's usable credential lives.

## Domain Language

| Canonical term | Meaning | Avoid |
|---|---|---|
| restart | the operator's one command that brings a seat back (`start --seat S`) | "seat restart" as a command name, "re-add" |
| resume | mission B's return of an existing session with the same id | "rejoin" for this flow |
| fresh session | a new conversation and session on the same seat when resume is not allowed | "new seat" |
| adopt | making an existing unseated conversation a seat with its identity kept | "import", "migrate" |
| proven absent | the backend's probe shows the launch's process is not running (or the machine rebooted) | "dead" without evidence |

## Success Criteria *(mandatory)*

- **SC-001**: In a live acceptance run on a scratch bus on Office4, a seat whose provider was killed comes back with the same session identity after 1 operator command, then receives assigned work and is woken by it, in 3 out of 3 runs. — [build] · no-op passable: no
- **SC-002**: In the same run, a seat whose session was removed comes back as a fresh session on the same seat after 1 operator command, and the output says the identity was not resumed. — [build] · no-op passable: no
- **SC-004**: 0 hand-edited files and 0 pasted prompts are needed across the whole run. — [build] · no-op passable: no

## Deferred to later slices

The adoption requirements, constraint, success criterion and amendments moved unchanged to [deferred.md](deferred.md) on 2026-12-23, by lead rulings m-kb1rtrgku9000s60w5rmab65w9 and m-wh8mrvm5r9ki7xrzyxe47ta6f1 (agent-bus#338). spec-kitty 4.0.0rc9 finalize-tasks counts every declared row in spec.md and has no deferred status.

### Other deferrals

One line each. Mission C's deferred rows stay where they are.

- Autostart at boot or login (mission seat-entry-point-01MACZKV#FR-006).
- `seat_unready` alerts and the status page (mission seat-entry-point-01MACZKV#FR-005).
- Numbered seat questions (mission seat-entry-point-01MACZKV#FR-009).
- The operator seat list (mission seat-entry-point-01MACZKV#FR-010).
- Skill and deployment docs for the flow (mission seat-entry-point-01MACZKV#FR-014). This slice updates only the CLI help for restart and adoption.
- macOS and Windows restart.
- The attended backend, and its operator-profile defect (agent-bus#328).
- Hosted seats.
- A stop run with a different HOME from start's (agent-bus#331). Acceptance uses one HOME.
- tmux in a group-writable directory (agent-bus#329). Acceptance pins the terminal program.

## Assumptions

- Mission B on main provides the resume decision (away, gone, rule-retired within 7 days, removal and revocation not resumable) and rejoin with the same session id. This mission builds on it unchanged.
- Mission C provides `seat add`, the seat record with its recorded conversation, the terminal backend's launch profile, `start --seat` with its launch probe, and the fresh-start path past the window. This mission corrects what C wrote before B landed.
- The resume window (7 days) and the claim hold (72 hours) are constants pending agent-bus#296. They don't appear on any everyday surface.
- `seat configure --conversation` (agent-bus#330) is fixed only if it is a one-condition change in the same area. Otherwise it is closed as superseded by `seat add --conversation`, with a comment.

## Out of Scope

- A lead asking for a seat as a bus decision.
- Adopting or restarting a seat from a different machine.
- Handing an old identity's work over to a fresh session.

## Dependencies

- Mission C landed on main (agent-bus#334 and its final PR) before implementation. Building also waits for a join-code slot (at most two parallel enrolment or join efforts).
- Context only: agent-bus#231, agent-bus#233, agent-bus#296, agent-bus#330.
