# Mission Specification: Adopt an existing session into a seat (vertical slice 3)

**Mission Branch**: `feat/seat-adoption` (spec-kitty working branch `kitty/mission-seat-adoption-01MAHM91`)
**Created**: 2026-12-23
**Status**: Draft
**Input**: Lead assignment m-w0gf4sa14xkmqrpord4bjir0fu (2026-12-23): agent-bus#338, "adopt an existing session into a seat", with its two scope comments. The requirement set was confirmed by the lead on 2026-12-23 (m-0d3xlko14z159qsld7jmn83sn3; decision 01MAHMGY152JR1WZPHDY2K6M20), with freeze row D122 assigned to this mission. Inputs:
- the adoption material deferred from slice 2 (mission `seat-restart-01MAGJTN`): `deferred.md` (FR-004, C-003, SC-003) and research R-10 (AD-8 to AD-14);
- both slice-2 post-plan reviews, in particular round 2's findings 4 to 7;
- the lead's earlier rulings Q1 (`seat add --conversation`), Q3 (a live adopted session is recorded and left running, and start refuses `session_live`) and D2(a) (`--provider-exited` applies only to a seat with no launch journal).

## Intent Summary

**Primary actors**:
- **Operator**: the human who runs agents. Here the operator turns a hand-started session into a seat.
- **Seat**: a configured place for an agent in a project, with a role, on a machine. It outlives its sessions.
- **Hand-started session**: a session that joined from the operator's default client profile with `join`, not through a seat. Today's long-running seats on Office4 started this way.

**Trigger**: the operator wants a hand-started session to be restartable with `start --seat S`, keeping its conversation history and identity.

**Desired outcome**: one command, `agent-bus seat add --project P --role R --conversation C --workspace W`, makes the conversation a terminal seat on this machine with the same session identity. The seat's launch profile then holds the session's only usable credential. From then on `start --seat S` restarts it like any other seat.

**Scope**: Linux, terminal (tmux) backend, on Office4. Windows and macOS are deferred.

**Base**: main at 0e6b638b, which includes slice 1 (`seat add`, `start --seat`, the launch profile). Adoption's first start uses slice 2's restart path (mission `seat-restart-01MAGJTN`: the server's resume decision and the launch-bound join first), which isn't on main yet. This mission is specified and planned now, and built after slice 2 lands on main (C-002).

**Governing rules**:
- After the credential step, only the seat's launch profile holds a usable credential for the adopted session. No secret is ever returned by the server, written to a journal, log, checkpoint or retry receipt, replayed, or printed (C-003). This includes the session's current bearer, which the CLI reads from the source profile to authenticate the adoption (FR-002).
- A provider that may still be running never loses its credential. The credential step runs only once the session is proven not to be running, or the operator declares that its provider has exited (FR-006).
- Pending adoption is not seating. Until the seat's first launch joins, nothing treats the adopted session as an active seat (FR-004).

```mermaid
flowchart LR
    hand[Hand-started session on conversation C] --> add["seat add --conversation C --workspace W"]
    add --> check{Operator, current bearer, same bus/machine/project/role, unseated?}
    check -->|no| refuse[Catalogued refusal, nothing changed]
    check -->|yes| seat[Seat recorded, pending adoption of the session]
    seat --> running{Is the session proven not running?}
    running -->|gone, retired, or away + --provider-exited| rotate[Credential moved to the seat profile; old copy refused]
    running -->|live, or away without the flag| wait[Provider left running; start refuses session_live / names --provider-exited]
    wait -->|provider exits| startx["start --seat S"] --> rotate
    rotate --> first["start --seat S: same session id"]
    first --> seated[Launch-bound join consumes the pending adoption; seat enrolled]
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Adopt a stopped hand-started session (Priority: P1)

On the seat's machine, the operator stops a hand-started session's provider, then runs `seat add --project P --role R --conversation C --workspace W`. The conversation becomes a terminal seat with the same session identity. Its credential moves into the seat's launch profile, and the old profile's copy stops working. `start --seat S` then resumes it.

**Why this priority**: it is how today's hand-started seats on Office4 become managed seats at the Stage B rollout, without losing their conversations.

**Independent Test**: on a scratch bus, join a session by hand on conversation C, then stop its provider. Adopt it with the operator's `--provider-exited` declaration and run `start --seat S`. Check that the session id is unchanged, that the old profile's bearer is refused, that the seat reaches enrolled, and that no bearer appears in any output.

**Acceptance Scenarios**:

1. **Given** an unseated conversation of project P and role R on this machine whose session is gone or retired, **When** the operator runs `seat add --project P --role R --conversation C --workspace W`, **Then**:
   - a terminal seat exists on conversation C, with its workspace approved and its wake configuration written;
   - only the seat's launch profile holds a usable credential for the session;
   - exactly one launch line is printed.
2. **Given** such a session that is away (its lease lapsed), **When** the operator adopts it without `--provider-exited`, **Then**:
   - the seat is recorded with the adoption pending;
   - the credential is unchanged;
   - the reply names `--provider-exited` as the step to take once the provider has exited.

   With `--provider-exited`, the credential step runs as in scenario 1.
3. **Given** an adopted seat whose credential step has run, **When** the operator runs `start --seat S`, **Then**:
   - it resumes with the same session id;
   - the seat reaches enrolled;
   - the pending adoption is consumed.
4. **Given** the old profile, **When** it uses its copy of the bearer after the credential step, **Then** the call is refused and names the credential-recovery step. It never gets a second usable credential.

---

### User Story 2 - Adopt a session whose provider is still running (Priority: P2)

The operator adopts a session that is live (idle or working). The seat is recorded and the running provider is left alone, keeping its credential and its work. When the provider later stops, `start --seat S` runs the credential step and resumes it.

**Why this priority**: operators will often adopt a seat they are using. Cutting off a live provider would lose its in-flight work.

**Independent Test**: on a scratch bus, adopt a live session. Check that it keeps working and that `start --seat S` refuses `session_live`. Stop the provider, run `start --seat S`, and check that it resumes with the same session id and that the old bearer is then refused.

**Acceptance Scenarios**:

1. **Given** an unseated live session, **When** the operator adopts it, **Then** the seat is recorded with the adoption pending, the provider keeps working, and its credential is unchanged.
2. **Given** that seat while the session is live, **When** the operator runs `start --seat S`, **Then** it refuses `session_live` with the step to stop the provider or wait.
3. **Given** that seat after the provider stops, **When** the operator runs `start --seat S` (with `--provider-exited` if the session is only away), **Then** the credential step runs, the seat resumes with the same session id, and the old bearer is refused.

---

### User Story 3 - Refusals and reruns (Priority: P2)

**Why this priority**: adoption changes who holds a session's credential, so every wrong case has to be refused with nothing changed, and an interrupted run has to complete without a second seat or a lost credential.

**Independent Test**: each refusal case on a scratch bus. Check that the code is catalogued, that the seat, session and both profiles are byte-unchanged, and that an interrupted adoption rerun completes the same seat.

**Acceptance Scenarios**:

1. **Given** a conversation of another project or role, one already bound or pending for a seat, one unknown to the bus, or one whose session isn't in this machine's default profile, **When** the operator adopts it, **Then** the command refuses with a catalogued code and changes nothing.
2. **Given** a caller without the operator credential, or without the session's current bearer, **When** it adopts, **Then** it is refused and nothing changes.
3. **Given** an adoption interrupted at any step, including after the server accepted the new credential but before the reply arrived, **When** the operator runs the same command again, **Then**:
   - it completes the same seat;
   - it creates no second seat;
   - it mints no further credential;
   - the seat profile ends holding the session's one usable credential.
4. **Given** an adoption of C1 in the checkpoint, **When** the operator adopts C2 for the same seat, **Then** C1's completed result is never returned.
5. **Given** a resumed `seat add` (new or adoption) whose seat another operator profile completed in between with a different conversation, **When** the resume reaches its final configure, **Then** it refuses `state_conflict` and doesn't replace that conversation.

### Edge Cases

- **Missing `--workspace`**: the command refuses `choice_required`, with the exact rerun that adds `--workspace <path>`.
- **`--workspace` that differs from the session's recorded workspace reference**: refused `workspace_mismatch`.
- **A workspace path that no longer exists**: refused, naming the `--workspace` flag.
- **`--provider-exited` on a seat that has a launch record, or on a session whose lease is live**: refused. The flag is only a declaration for an adopted seat with no launch journal (D2(a)). It never bypasses a launch fence or a live lease.
- **A lost reply after the server accepted the new credential**: the rerun reconciles. It tries the staged bearer first, then the old one, and never asks the server to mint again or to return a secret.
- **The old session entry changed between read and delete** (for example the hand provider renewed): the entry isn't deleted, and the command reports it. The server-side credential is already the seat's, so the stale entry is refused on use.
- **A conversation already taken by an attended seat** (agent-bus#330's attended adoption): refused as already seated. The attended path is unchanged (C-005).

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Adopt a conversation as a seat | As the operator, I want `seat add --project P --role R --conversation C --workspace W` to make an unseated conversation of that project and role on this machine a terminal seat with the same session id, with its wake configuration and workspace approval written and exactly one launch line printed, so that a hand-started seat restarts through `start --seat S`. | High | Open | [build] | no — the check compares the session id before adoption and after the first start |
| FR-002 | Authority and ownership | As the operator, I want adoption to require both the operator credential and the session's current bearer (a real bearer, not its digest), and the server to check bus, machine, provider, project, role and that the session is unseated, so that no one can adopt another agent's session. Any other case is refused with a catalogued code and nothing changes. The CLI's read of the current bearer is a secret path under NFR-001. | High | Open | [build] | no — each refusal case must fail against a mutant that drops its check |
| FR-003 | Workspace check | As the operator, I want adoption to check `--workspace W` against the session's recorded workspace reference, so that the seat starts in the session's own workspace. A missing flag refuses `choice_required` with the exact rerun, a mismatch refuses `workspace_mismatch`, and a missing path names the flag. | Medium | Open | [build] | no — a mismatched workspace must be refused |
| FR-004 | Pending adoption is not seating | As the operator, I want an adoption that hasn't launched yet to be a pending mark of its own, which wake, readiness and ordinary rejoin don't treat as an active seat binding, and which the seat's first successful launch-bound join consumes, so that the hand provider isn't disturbed before the seat takes over. | High | Open | [build] | no — a live adopted provider must keep working and waking until it stops |
| FR-005 | Client-generated credential handover | As the operator, I want the client to generate the replacement credential, stage it locked and owner-only in the seat's launch profile before the server call, and send only its digest, with the server activating it and revoking the predecessor in one step. No response, retry receipt, journal, log, checkpoint or rendered output may contain a bearer. A lost reply is reconciled without minting again, and the old profile's entry is deleted only after reconciliation shows the seat profile's copy is the live one. | High | Open | [build] | no — the secret scan (NFR-001) and the one-credential count (NFR-002) must fail against a mutant that returns or keeps a bearer |
| FR-006 | Exit proof before the credential step | As the operator, I want the credential step to run only for a session that is gone or retired, or away with my explicit `--provider-exited` declaration. For a live session, the seat is recorded, the provider keeps running and `start --seat S` refuses `session_live`, and the step runs at the first start after the provider stops. The flag never bypasses a launch fence or a live lease. | High | Open | [build] | no — a live session's bearer must still work after adoption |
| FR-007 | First start keeps the identity | As the operator, I want the first `start --seat S` after the credential step to resume the same session id through slice 2's restart path, with the old profile's bearer refused and given the credential-recovery step. | High | Open | [build] | no — the old bearer must be refused after the first start |
| FR-008 | Reruns complete the same seat | As the operator, I want an interrupted adoption, rerun with the same command, to complete the same seat without a second seat or a second credential, and the checkpoint to pin the adoption mode and the conversation, so that adopting C2 never returns C1's result. | High | Open | [build] | no — a rerun after each interruption point must end with one seat and one usable credential |
| FR-009 | Re-read the seat on resume (#338 comment) | As the operator, I want every resumed `seat add`, new or adoption, to re-read the seat before its final configure and refuse `state_conflict` when the seat's conversation is set and differs from the checkpoint's, so that a second operator profile's completed seat is never overwritten. | Medium | Open | [build] | no — the interleaved second-profile case must be refused |
| FR-010 | Documentation | As the operator, I want `seat add` help, the guide and the contract surfaces to describe adoption as a terminal seat with the credential handover, and to correct `surfaces.md`, which says adoption uses attended. | Medium | Open | [build] | no — the help test must find the adoption usage and the corrected text |

**FR-006 amendment, 2026-12-23** (lead ruling m-1sey3ugtvul93g8jz8fxf5ydg3): a hand-started session's credential step always needs the operator's `--provider-exited` declaration, whatever its bus state, gone and retired included. The bus can't see a hand provider. A `gone` reached by the 72-hour timer can belong to a provider that is only asleep, and cutting it off is in the review bar's destructive class. Without the flag, an adoption of any non-live session records the seat with the adoption pending and names `--provider-exited`. A live session is still recorded and left running, and the flag refuses `session_live` for it. This supersedes FR-006's "gone or retired" wording and User Story 1 scenario 1, where the operator now adopts with `--provider-exited`.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No secret in any output | Across an adoption and first-start run, a scan of every server response, retry receipt, journal, log, checkpoint, and text and JSON render finds 0 occurrences of the old or new bearer, in each of the acceptance cases, including the lost-reply rerun. | Security | High | Open |
| NFR-002 | One usable credential | After the credential step, exactly 1 client profile on the machine holds a bearer the bus accepts for the adopted session, checked by presenting each profile's copy. | Security | High | Open |
| NFR-003 | Steps | An adoption takes 1 operator command, plus `start --seat S` and at most 1 `--provider-exited` rerun, with 0 hand-edited files. | Usability | High | Open |
| NFR-004 | Lean budget | The plan gives a size estimate in lines for each component it changes, and the shipped additions stay within the estimate plus 20%, or the overrun is recorded with its reason. | Maintainability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Terminal backend, Linux | Adoption is built and accepted for the terminal backend on Linux, on Office4. Windows and macOS are deferred. | Scope | High | Open |
| C-002 | Built after slice 2 | Building starts only after slice 2 (`seat-restart-01MAGJTN`) lands on main and a join-code slot is free. This request is the spec and plan only. | Delivery | High | Open |
| C-003 | Security property | After the credential step, only the seat's launch profile holds a usable credential for the adopted session, and nothing secret is ever returned, journaled, replayed or printed. A named security review checks this at the post-plan review and at the pre-merge review, and the operator decides the credential design before the build. | Security | High | Open |
| C-004 | Contracts first | Every changed reply, command and refusal has its schema, catalogued code with next step, vectors and freeze row (D122) before it is implemented (charter P2, P6). | Governance | High | Open |
| C-005 | Attended adoption unchanged | The existing attended adoption in `seat.configure` (agent-bus#330) is unchanged. | Scope | Medium | Open |
| C-006 | Everything ships in the Go binary | No host script, unit or hand-kept file is added or needed (agent-bus#237). | Architecture | High | Open |

**C-003 scope, decided 2026-12-23.** Kent decided 2026-12-23 (relayed by the lead, m-xy0l1ytzegceei1memz5pmxgc7): the narrow scope below, as recommended. Anything good design needs beyond it is parked in kentonium3/agent-bus#352 (launch proof and readiness challenge) and does not widen this slice. **Original proposal, kept as written:** (post-plan round 1, finding 3; lead m-lq3ox77mj24g3krpsrm3y6gn8l). C-003 and NFR-001 cover the adopted session's bearers: the source bearer the CLI reads to prove possession, the staged replacement, and the bearer after the seat's first launch-bound join rotates it again. The existing launch protocol's own secrets are unchanged by this mission. They are the launch proof in the launch-bound join's body and attach's readiness challenge, both slice-1 contract. The alternative is a literal C-003 that also changes the launch protocol, with its own budget (research R-2). Until Kent decides, the plan follows the proposed reading.

### Key Entities

- **Seat**: the configured place for an agent. It holds its workspace, recorded conversation, backend, state and bound session.
- **Session**: an agent's membership on a conversation. Adoption keeps its id.
- **Pending adoption**: the seat's record that it will take over a named session at its first launch. It is not an active seat binding.
- **Launch profile**: the seat's own client credential store, from which its provider joins. After the credential step it is the only place the adopted session's usable credential lives.
- **Source profile**: the operator's default client profile, from which the hand-started session joined.

## Domain Language

| Canonical term | Meaning | Avoid |
|---|---|---|
| adopt | make an existing unseated conversation a seat with its identity kept | "import", "migrate" |
| credential step | the move of a session's usable credential from the source profile to the seat's launch profile | "rotation" without saying which side holds it |
| pending adoption | the seat's mark naming the session it will take over, before its first launch | "seated", "bound" |
| provider exited | the operator's declaration that a hand-started provider has stopped | "kill", "stop" (the bus can't stop a hand provider) |

## Success Criteria *(mandatory)*

- **SC-001**: In a live acceptance run on a scratch bus on Office4, a hand-joined conversation adopted with 1 command restarts with the same session identity, and its old profile's credential is refused. — [build] · no-op passable: no
- **SC-002**: In the same run, the secret scan of every output finds 0 bearers. — [build] · no-op passable: no
- **SC-003**: A live adopted provider keeps answering bus work until it stops, and then resumes on the seat with the same identity. — [build] · no-op passable: no

## Deferred to later slices

- Windows and macOS adoption.
- Adopting from a different machine, or from a profile other than the machine's default client profile.
- Attended adoption changes (agent-bus#330) and hosted seats.

## Assumptions

- Slice 2 provides the server's resume decision for a seat and the launch-bound join first. Adoption's first start goes through that path unchanged.
- `--provider-exited` is accepted on both `seat add` and `start --seat`, so an away session can be adopted and moved in one step.
- The default client profile is the source profile, as for a hand join.

## Out of Scope

- Stopping a hand-started provider. The bus can't, so the operator stops it or declares that it has exited.
- Handing an identity's work to a different session.

## Dependencies

- Slice 2 (`seat-restart-01MAGJTN`) landed on main before implementation. Building also waits for a join-code slot (at most two parallel enrolment or join efforts).
- Context only: agent-bus#330, agent-bus#296.
