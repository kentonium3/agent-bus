# Mission Specification: Seat autostart

**Mission Branch**: `kitty/mission-seat-autostart-01MAK5TT` (lands on `feat/seat-autostart`, then a PR into `main`)
**Created**: 2026-12-24
**Status**: Draft
**Input**: Lead request m-7kb7hldrky9e00x5h8t4tjy296 (2026-12-24): "New mission: seat autostart (CAP-SEAT-AUTOSTART, the autostart package cancelled from mission C / #225; see #237 and local-agent-bus#513). After a reboot, the product itself starts or resumes each seat once, so no host script is needed. Linux and macOS; Windows stays #254. Start from the frozen slice-6 seat-entry contracts (entry-autostart-unit, -run, -refusals, ci:false today) and mission C's spec for that package. Use start --seat (slice 2, PR #376) for the start/resume decision … Freeze row D125. No new store format without telling me first. Stop only if the contracts and main disagree in a way that changes operator behaviour. This does not install anything on the live host."

## Intent Summary

Discovery is minimised by the lead's instruction ("work straight through … do not wait on me unless a ruling is really needed"). The brief is comprehensive: the lead's request, mission C's deferred autostart package (`seat-entry-point-01MACZKV`: spec FR-006, NFR-002, SC-003, plan AD-6 and AD-7, WP08), and the three frozen contract vectors. The requirement set below is taken from those inputs and was sent to the lead for visibility.

- **Primary actor:** the operator of a Linux or macOS machine that hosts agent seats.
- **Trigger:** the machine boots, or the user logs in (macOS), or the operator runs the autostart pass by hand.
- **Outcome:** each seat marked for autostart on this machine is started or resumed **once**, through the same start decision as a manual `start --seat`. Nothing else is started, and a seat that is already running is left alone.
- **Invariant:** autostart never starts a second process for a seat, never resumes a session the operator removed or revoked, and never releases a seat whose state it cannot prove.
- **Boundary:** the host Python autostart script, its user unit and the keystroke helper become deletable. Windows autostart stays agent-bus#254. Nothing is installed on a live host by this mission.

```mermaid
flowchart LR
  boot[Boot or login] --> unit[Native user unit, one shot]
  unit --> wait{Bus reachable within 5 min?}
  wait -- no --> fail[Report bus_unreachable, exit]
  wait -- yes --> seats[This machine's autostart seats]
  seats --> decide[Shared start decision per seat]
  decide --> leave[leave]
  decide --> new[start new]
  decide --> resume[resume]
  decide --> q[leave and ask the operator]
  new & resume --> done[Dispatch, don't wait for readiness]
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Seats come back after a reboot (Priority: P1)

On a Linux or macOS machine, the operator turns autostart on once. After every later reboot or login, each seat marked for autostart starts or resumes on its own conversation, without the operator typing anything, and the provider's dev-channels prompt is confirmed by the launcher.

**Why this priority**: it is the whole value of the mission. Today the host Python script, its unit and the keystroke helper do this and must be kept alive by hand (agent-bus#237, local-agent-bus#513).

**Independent Test**: on a Linux scratch machine with lingering, with two autostart seats and one seat not marked for autostart, enable autostart and reboot (or stop and start the user manager). Both marked seats reach launched and then enrolled against a stub provider; the unmarked seat stays requested and no alert names it.

**Acceptance Scenarios**:

1. **Given** autostart is enabled and two seats are marked, **When** the machine boots, **Then** each seat is started once through the shared start decision, and the run exits without waiting for readiness.
2. **Given** a marked seat whose session is away or gone within the 7-day resume window, **When** autostart runs, **Then** the same session is resumed.
3. **Given** a marked seat whose session is past the 7-day window, **When** autostart runs, **Then** a fresh conversation is recorded on the same seat and started, with no question, and the result says the old identity could not resume.
4. **Given** a marked seat whose conversation was never joined, **When** autostart runs, **Then** it is started new on its recorded conversation.
5. **Given** the provider shows the dev-channels confirmation at startup, **When** the launcher starts a detached seat, **Then** the launcher confirms it and records that it did.

---

### User Story 2 - A second run, or a running seat, changes nothing (Priority: P1)

Autostart can run again (a manual rerun, a user-manager restart, a quick reboot) without starting duplicate processes or disturbing seats that are working.

**Why this priority**: a duplicate seat or a killed live session is worse than no autostart.

**Independent Test**: with a live seat, run autostart twice; there is one process and both results say leave. Then stop the unit and disable autostart; the seat process is still running.

**Acceptance Scenarios**:

1. **Given** a seat whose process is alive, **When** autostart runs twice, **Then** both runs leave it, and there is one process.
2. **Given** a held seat in any state, **When** autostart runs, **Then** it is left, even if it looks vacant or uncertain.
3. **Given** a seat with a completed launch from an earlier boot, **When** autostart runs, **Then** the old launch is closed with the explicit stop, the seat is reread, and it is started new or resumed by the same table.
4. **Given** missing or corrupt launch evidence, a launch still outstanding after a launcher crash, or a process probe that cannot answer, **When** autostart runs, **Then** the seat is left and its result says the evidence is unknown. (Seat questions are not on `main`; they stay with the deferred questions package.)
5. **Given** a seat whose session was retired by deliberate removal or by revocation, **When** autostart runs, **Then** the seat is left with nothing recorded or started, and its result says so. A manual `start --seat` keeps its own behaviour (it may start fresh, because the operator is present).
6. **Given** a completed launch whose process reads absent on this boot while its session is idle or working, **When** autostart runs, **Then** the launch is closed with the restart release, which leaves the session away with its claims, and the seat is reread and resumed. A bound session whose state is not served is left unless another boot proves the process gone.

---

### User Story 3 - Turn autostart on and off safely (Priority: P1)

The operator enables and disables autostart with one command each. The machine's controller unit, if any, is not touched, and running seats are not stopped by disabling.

**Why this priority**: the operator must be able to try autostart on a machine that already runs the bus controller without risk to it.

**Independent Test**: on a fixture with an existing controller unit and record, enable then disable autostart; the controller unit's name, command line, environment, record and ownership are unchanged, and the autostart unit appears and then disappears.

**Acceptance Scenarios**:

1. **Given** Linux with user lingering, **When** the operator enables autostart, **Then** a one-shot user unit is registered that survives its own exit without killing the seats it started.
2. **Given** Linux without lingering, **When** the operator enables autostart, **Then** the command reports the missing lingering prerequisite and its remedy.
3. **Given** macOS, **When** the operator enables autostart, **Then** a user agent is registered that runs at load and does not take the seats' process group down with it.
4. **Given** Windows, **When** the operator enables or disables autostart, **Then** both refuse as unsupported, naming agent-bus#254, and no unit is created or removed.
5. **Given** autostart is enabled and seats are running, **When** the operator disables it, **Then** only the unit is removed, and the seats keep running.

---

### User Story 4 - Clear refusals when autostart cannot act (Priority: P2)

When the machine has no credential for the bus, or the bus stays unreachable, the run says so precisely and exits without changing anything.

**Why this priority**: at boot the operator is not watching; the unit's log must say what to fix.

**Independent Test**: run the autostart pass with no credential, then with the bus stopped.

**Acceptance Scenarios**:

1. **Given** no credential is provisioned for this bus, **When** autostart runs, **Then** it refuses with `credential_missing`, exit 2, naming the setup step.
2. **Given** the bus is unreachable, **When** autostart runs, **Then** it waits, polling every 5 seconds; if the bus appears it dispatches once; if the bus is still unreachable after 5 minutes it reports `bus_unreachable`, exit 3, and checks nothing.

### Edge Cases

- **Controller starts after the autostart unit.** The run waits up to 5 minutes for the endpoint, so a late controller is not missed.
- **One seat refuses.** The others are still reconciled; the result lists an action per seat.
- **Seat on another machine, retired seat or unmarked seat.** Never started by this machine's run.
- **Seat whose backend is not terminal.** Cannot be marked for autostart (existing seat rule); nothing to start.
- **Machine without tmux.** A marked terminal seat is refused with a clear code; other seats proceed; the manual launch line still works.
- **Reboot before the server saw the old lease end.** The boot id differs, which proves locally that the old process is gone, so the explicit stop is used even with a current lease.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Enable autostart on Linux and macOS | As the operator, I want one command that registers this machine's native one-shot user unit (Linux: with a lingering check that names its remedy; macOS: a user agent that runs at load) for the selected client profile, so that every boot or login runs the autostart pass once. | High | Open | [build] | no — the check requires the rendered unit's one-shot, survival and profile-selection properties and the lingering refusal on the same fixture |
| FR-002 | Disable autostart | As the operator, I want one command that removes only the autostart unit and leaves running seats alone, so that I can turn autostart off without disturbing work. | High | Open | [build] | no — the check requires the unit gone and a started seat still running |
| FR-003 | Windows refuses autostart | As the operator on Windows, I want enable and disable to refuse as unsupported, naming agent-bus#254, and change nothing, so that I am not misled. | Medium | Open | [build] | no — the check requires the refusal and no unit created or removed |
| FR-004 | Controller unit unchanged | As the operator, I want enabling and disabling autostart to leave any controller unit's name, command line, environment, record and ownership byte-for-byte unchanged, so that autostart cannot break the bus. | High | Open | [ratchet] | yes — paired with FR-001's positive check on the same fixture |
| FR-005 | Wait for the bus, then reconcile once | As the operator, I want the autostart pass to wait up to 5 minutes for the bus (every 5 seconds), then reconcile each autostart seat on this machine once, dispatching without waiting for readiness, so that a late controller is not missed and boot is not blocked. | High | Open | [build] | no — the check exposes the endpoint late and requires exactly one dispatch |
| FR-006 | Reconciliation table through the shared start decision | As the operator, I want each seat handled by the same start decision as `start --seat`: hold first leaves; never-joined starts new; resumable resumes; past the 7-day window records a fresh conversation and starts it; alive leaves; a launch from an earlier boot (or a proven-absent same-boot process with no live session) is closed with the explicit stop and the seat reread; unknown evidence leaves; deliberately removed or revoked sessions are left with nothing recorded, so that autostart and manual start never disagree. | High | Open | [build] | no — one subcase per row, each with its own expected action |
| FR-007 | Per-seat results, independent seats | As the operator, I want the run to report one action per seat with its reason, and one seat's refusal not to stop the others, so that the unit log says what happened to each seat. | High | Open | [build] | no — the check has a refusing seat and a starting seat in one run |
| FR-008 | Precise refusals | As the operator, I want `credential_missing` (exit 2) when no credential is provisioned and `bus_unreachable` (exit 3) when the bus never answers, both in the frozen response shape, so that a boot-time failure says what to fix. | Medium | Open | [build] | no — the frozen refusal vector requires both bodies |
| FR-009 | Dev-channels consent for detached seats | As the operator, I want the launcher to confirm the provider's dev-channels prompt for a seat it starts detached, and record that in the launch evidence, so that an autostarted seat does not stall at the prompt. | High | Open | [build] | no — a test fails if consent is never attempted after terminal dispatch |
| FR-010 | Contracts enabled in CI | As the maintainer, I want the three frozen autostart vectors (and the consent vector, if it is still parked) run in CI, with freeze row D125 recording the change, so that the behaviour stays pinned. | High | Open | [ratchet] | no — the vectors were red until this mission; the gate requires them green |
| FR-011 | Marking a seat for autostart | As the operator, I want to mark and unmark a terminal seat for autostart with the existing seat-configure command, and see the mark in seat status, so that I choose which seats come back. | Medium | Open | [ratchet] | yes — paired with FR-005's check, which only starts marked seats on the same fixture |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No duplicates | Across 2 consecutive runs with a live seat, and across a unit stop and a disable, the number of provider processes per seat is exactly 1. | Reliability | High | Open |
| NFR-002 | Native survival evidence | Before the mission claims autostart complete, native observations exist on Linux (lingering, reboot or user-manager restart) and macOS (logout/login): seat survives runner exit, unit stop and disable, and a rerun leaves it alone. Unit-rendering tests do not count as this evidence. | Reliability | High | Open |
| NFR-003 | No false alerts across a reboot | Across a reboot test with at least 1 unmarked seat and at least 2 marked seats, 0 alerts name the unmarked seat, and every marked seat reaches launched within 5 minutes of the bus becoming reachable. | Reliability | High | Open |
| NFR-004 | Lean budget | Added non-test Go lines stay within the plan's estimate plus 20%, or the overrun is recorded with its reason. The plan records the host lines made deletable (about 1,340 lines of the Python autostart script plus the keystroke helper). | Maintainability | Medium | Open |
| NFR-005 | Bounded wait | The pass never waits longer than 5 minutes for the endpoint and never waits for seat readiness. With the bus up and the consent prompt shown, it finishes within 60 seconds for 10 seats on the stub provider; a seat whose prompt never appears adds at most the 30-second consent bound. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No new store format | No store format change without the lead's prior agreement. The seat's existing autostart field is used. | Technical | High | Open |
| C-002 | One start decision | Autostart uses the shared start decision that `start --seat` uses; no second resume or start implementation. | Technical | High | Open |
| C-003 | Client calls only | The autostart pass uses client calls only and never takes the controller's store lock, run record or readiness wait. | Technical | High | Open |
| C-004 | Windows out of scope | Windows autostart stays agent-bus#254. | Business | High | Open |
| C-005 | No live install | Nothing is installed on a live host by this mission; native evidence is gathered on scratch fixtures. | Governance | High | Open |
| C-006 | Admin settings off agent surfaces | The 5-minute wait, the 5-second interval and the 7-day window are constants or admin settings and appear on no agent-facing surface. | Governance | High | Open |
| C-007 | Frozen contracts first | Behaviour follows the frozen slice-6 vectors; any change to them goes through freeze row D125. A disagreement between the contracts and main that changes operator behaviour stops the mission for a lead ruling. | Governance | High | Open |
| C-008 | Lean delivery | The project's lean-delivery posture applies, quoted verbatim in every reviewer and test-author brief. | Governance | High | Open |

### Key Entities

- **Seat**: a configured place for an agent in a project with a role on a machine; holds its conversation, backend, state, hold, the autostart mark and any bound session.
- **Autostart unit**: the native user service (systemd user unit or launchd user agent) that runs the autostart pass once per boot or login for one client profile.
- **Launch evidence**: the local record of a seat launch (dispatched or completed, process identity, boot id, consent) and the local process probe (alive, absent, unknown).
- **Autostart result**: the per-seat list of actions (leave, new, resume, fresh) with reasons, plus the run's overall status.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After a reboot of a Linux scratch machine, 100% of marked seats are started or resumed within 5 minutes of the bus becoming reachable, with no operator keystroke. — [build] · no-op passable: no
- **SC-002**: Over two consecutive autostart runs, 0 duplicate seat processes and 0 stops of a live seat. — [build] · no-op passable: no
- **SC-003**: 0 alerts name a seat that was never marked or launched across the reboot test. — [build] · no-op passable: no
- **SC-004**: The host autostart script, its unit and the keystroke helper (about 1,340 lines) are no longer needed for any Linux or macOS seat; the rollout note says how to retire them. — [build] · no-op passable: no

## Assumptions

- `start --seat` (PR #376) lands on `main` before implementation; the lead confirms, and the mission rebases then. Planning is against #376 as it stands.
- Mission B's away and resume eligibility (format 5) and the seat format 6 fields are on `main`.
- Marking a seat uses the existing `seat configure … autostart`; `seat add` keeps recording autostart false.
- The client profile used by the unit is the machine's operator profile, selected by its configuration and state homes.
