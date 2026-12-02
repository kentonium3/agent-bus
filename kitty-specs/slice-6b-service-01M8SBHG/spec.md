# Mission Specification: Slice 6b: controller service, start and stop

**Mission Branch**: minted at create (`kitty/mission-slice-6b-service-01M8SBHG`), landing on `feat/slice-6b-service` (cut from `main` at 70f03056), then one PR to `main`
**Created**: 2026-12-01
**Status**: Draft
**Input**:
- the phase-5 mission input for slice 6b (the operator's answer to every discovery question), with the lead's rulings E1 to E9 of 2026-12-01 17:40Z;
- `docs/design/slice-plan.md` "Slice 6";
- `docs/design/target-design.md` (component install :494-511, the command catalogue :853-884, the renamed-command table :946-959), `docs/design/research-brief.md` (:356-392, service supervision), `docs/design/contract-standard.md` (:284-290, exit codes; the catalogue rows);
- the slice-6 contract package as 6a froze it (`docs/design/slice-6-contracts/`), and slice 1 (`docs/design/slice-1-contracts/`, frozen; `freeze.md`).

## Intent Summary (confirmed)

Brief-intake mode: the mission input is the brief. The operator is not asked in session, by standing rule. Each discovery answer is recorded as a resolved Decision Moment (`decisions/`).

- **Primary actor:** the bus operator, who runs a bus (one bus root) on a machine and wants it kept running by the operating system.
- **Trigger:** the operator has installed a release with `install apply` (slice 6a) and configured a bus root; they run `controller start`, later `controller stop`, and later update the release with `install apply` while the bus runs.
- **Outcome:**
  - `controller start` registers (or refreshes) a per-user service unit for the bus root, starts it, and reports success only when the running controller answers as ready.
  - `controller stop` stops the unit and reports success only when the bus store is free.
  - A store-scoped `install apply` or `install rollback` stops our running controller, does its work, starts it again and checks it is ready, with every step journalled, so a crash at any point leaves a resumable operation and never a silently stopped bus.
  - `install verify` works on a running bus by asking the running controller for its store format and generation.
  - On Linux, `install status` says whether the user's services survive logout (linger), with the exact command to enable it.
- **Invariants:**
  - The unit always runs the installed binary through the install pointer (`<install-root>/current/agent-bus controller run --root <bus>`), never through PATH, never daemonized, with an owner-only file-creation mask or its Windows equivalent.
  - A permanent start-up refusal (exit 2, including a held store lock) is never restarted by the service manager where the platform can filter it; a transient failure (exit 3) is restarted with a delay and a rate limit (E1).
  - Install stops only a controller it can prove is its own (our unit exists and is active). Any other holder of the store gets today's `busy` refusal (E4).
  - Install never enables linger (E3), never installs a Windows service and never needs administrator rights (E2).
  - Tests never touch a real unit: they use a test-only unit-name prefix (E6, E9) and temporary roots.
- **Boundaries:**
  - 6b builds no `install repair`, `install remove`, D6-L-11 suite registration, kentonium3/agent-bus#21 or abs_path widening (slice 6c), and no `endpoint move` (slice 7). It leaves the seams 6c needs: a unit lookup by suite (bus root) and the stop, start and remove primitives.
  - No live installs or live units: every test uses temporary roots and test-prefixed units. A live check comes later under Kent's go.

### Discovery answers (from the mission input)

| Decision | Answer |
|---|---|
| Scope boundary | 6b: the per-suite unit on 3 OSes, `controller start`, `controller stop`, stop and start around store-scoped apply and rollback, `install verify` on a live bus. 6c: repair, remove, suite registration, kentonium3/agent-bus#21, abs_path widening. Slice 7: `endpoint move`. |
| Service backends (E2, E6) | Linux systemd `--user` unit; macOS launchd LaunchAgent; Windows per-user Scheduled Task from task XML (no Windows service, no admin, no stored password). Unit name `agent-bus-controller-<sha12 of the bus root>`. |
| Exit codes (E1) | Start-up `busy` stays refused (exit 2) and is not restarted; transient failures exit 3 and are restarted. The conflict with research-brief.md:376-392 is recorded in a freeze row. |
| Update integration (E4) | Our active controller is stopped, the step runs, the controller is started and checked; every step journalled. A controller that is not ours keeps the `busy` refusal. Scoped apply stops returning `restart_required`; the binary-only case is decided by precedent in the plan. |
| Live verify (E5) | On a running bus, `install verify` reads format and generation from `controller status` (operator bearer, local HTTPS); otherwise the strict read-only open as today. |
| Linger (E3) | `install status` reports linger on Linux with `loginctl enable-linger <user>`; install never enables it. |
| Contracts and CI (E7, E8) | New codes in the slice-1 catalogue, coverage delegated to slice 6; a CI vector per new code; golden unit-file vectors for 3 formats on every OS; a real register/start/stop smoke per runner; an impossible smoke is a recorded gap. |

```mermaid
flowchart LR
  OP[operator] -->|controller start| ST[register or refresh unit] --> SS[service manager starts unit] --> RD{ready?}
  RD -- yes --> OK[ok]
  RD -- no, within the wait --> UV[uncertain: not confirmed]
  OP -->|install apply, store in scope| A{our unit active?}
  A -- yes --> STOP[stop unit, wait for store] --> STEP[6a update steps] --> START[start unit, readiness] --> DONE[result]
  A -- no, store held --> BUSY[busy: stop it first]
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Start and stop the bus as a supervised service (Priority: P1)

An operator starts the bus once and the operating system keeps it running: restarted after a transient crash, not restarted after a permanent refusal, started again at login.

**Why this priority**: it is the slice's core; every other story uses the unit.

**Independent Test**: on each CI runner, with a test-prefixed unit and temporary roots: configure a bus, install a release, `controller start` returns `ok` and `controller status` answers; `controller stop` returns `ok` and the store is free; a second `controller stop` is `unchanged`.

**Acceptance Scenarios**:
1. **Given** an installed release and a configured bus root with no unit, **When** the operator runs `controller start`, **Then** a unit named for the bus root is registered, started through the service manager, and the result is `ok` only after the running controller answers its readiness read.
2. **Given** a running unit whose definition is current, **When** the operator runs `controller start` again, **Then** the result is `unchanged` and nothing is restarted.
3. **Given** a unit registered for an older install root or older content, **When** the operator runs `controller start`, **Then** the unit is refreshed before it starts.
4. **Given** a running unit, **When** the operator runs `controller stop`, **Then** the unit is stopped through the service manager and the result is `ok` only after the bus store is free; it does not start again at the next login until `controller start`.
5. **Given** a unit that is not running, **When** the operator runs `controller stop`, **Then** the result is `unchanged`.
6. **Given** a started unit whose controller never becomes ready within the wait, **When** `controller start` returns, **Then** the result is uncertain (exit 3), names the unit and what the manager last reported, and tells the operator where to look.
7. **Given** a machine whose user service manager cannot be reached (for example no user session on Linux), **When** the operator runs `controller start` or `controller stop`, **Then** the result is a refusal naming the manager and nothing is registered.

### User Story 2 - Install never fights a controller it does not own (Priority: P1)

**Why this priority**: stopping a process install did not start could stop someone else's bus or a debugging session.

**Independent Test**: with a controller started outside the service manager (the harness's own server), `controller start`, `controller stop` and a store-scoped `install apply` each refuse without changing anything.

**Acceptance Scenarios**:
1. **Given** a controller running for the bus root outside the service manager, **When** the operator runs `controller start` or `controller stop`, **Then** the result is a refusal saying the controller is not managed by install, and nothing is registered, stopped or started.
2. **Given** the same, **When** the operator runs a store-scoped `install apply` or `install rollback`, **Then** the result is `busy`, telling the operator to stop that controller, and no release, pointer or store effect happens.
3. **Given** an `install apply` operation left open, **When** the operator runs `controller start`, **Then** the result is `update_incomplete` with the operation's resume command, and the unit is not started.

### User Story 3 - Updating a running bus (Priority: P1, E4)

**Why this priority**: an update is the normal reason to stop the bus; doing it by hand is how buses get left down.

**Independent Test**: CI vectors and Go crash tests for a store-scoped apply and rollback with our unit active.

**Acceptance Scenarios**:
1. **Given** our unit active and a store-scoped plan that the operator approved, **When** the operator runs `install apply`, **Then** install stages the release, stops the unit, waits for the store, switches, migrates if needed, checks, starts the unit, confirms readiness, and the result is `ok` (not `restart_required`).
2. **Given** the same, **When** the new release fails its check and the update is rolled back, **Then** the unit is started again on the restored release and the result is the 6a failure result, with the controller's restart outcome in its data.
3. **Given** an apply that died after stopping the unit and before starting it, **When** the operator runs `install status`, **Then** it shows the open operation with its effects (including the stopped controller) and the original resume command; **When** the operator re-runs that command, **Then** the operation finishes and the unit is started.
4. **Given** an update that completed but whose restarted controller does not become ready, **When** apply returns, **Then** the result is uncertain (exit 3) with the `controller start` command as the next step; the update itself stays applied.
5. **Given** a binary-only apply while one of our units is active, **When** apply finishes, **Then** the result tells the operator the running controller still runs the old binary and gives the exact restart command (the plan's precedent decision).
6. **Given** our unit active, **When** the operator runs a store-scoped `install rollback`, **Then** the same stop, step, start and readiness sequence applies.

### User Story 4 - Verify a running bus (Priority: P2, E5)

**Acceptance Scenarios**:
1. **Given** a running controller for the recorded bus root, **When** the operator runs `install verify`, **Then** the result reports the store format and generation read from the running controller's status, and `ok` when they agree with the active release.
2. **Given** a stopped controller, **When** the operator runs `install verify`, **Then** it opens the store read-only as today.
3. **Given** a running controller whose status cannot be read, **When** the operator runs `install verify`, **Then** the result is `busy` as today.

### User Story 5 - Know whether the bus survives logout (Priority: P2, E3)

**Acceptance Scenarios**:
1. **Given** a Linux machine, **When** the operator runs `install status`, **Then** it reports whether linger is enabled for the user and, when it is not, the exact command `loginctl enable-linger <user>`; install changes nothing.
2. **Given** macOS or Windows, **When** the operator runs `install status`, **Then** no linger member is reported.

### User Story 6 - Restart intent follows the exit code (Priority: P2, E1)

**Acceptance Scenarios**:
1. **Given** a store held by another opener, **When** a controller starts, **Then** it exits 2 with `busy`, and a Linux unit does not restart it.
2. **Given** a transient start-up failure (for example the listen address is taken), **When** a controller starts, **Then** it exits 3 and the unit restarts it after a delay, within a rate limit.

### Edge Cases

- A bus root or install root path containing spaces, quotes, `%`, `$` or non-ASCII characters is quoted correctly for each unit format; a path with a control character or newline is refused before anything is written.
- Two install roots claim the same bus root: the unit name is per bus root, so the last `controller start` refreshes the unit to its own install root, and the refresh is reported.
- The service manager reports a unit active before the controller listens (simple-type units): readiness is the controller's own status answer, not the manager's state.
- A unit that crashes repeatedly reaches the manager's rate limit and stays down; `controller start` reports it as not confirmed and names the manager's state.
- A crash between stop and start, followed by a reboot: the unit must not be started by the manager against a half-updated store; the open operation resumes and starts it.
- `controller stop` on Windows ends the task's process without a graceful signal; the store's crash-safe open covers it, and stop still waits for the store lock.
- A Linux runner or machine without lingering: the unit runs while the user is logged in; `install status` says so.
- The operator's client is configured for a different bus, so the operator bearer cannot read this bus's status: live verify cannot be checked and returns `busy` as today, rather than claiming success.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Contracts first | As a maintainer, I want the slice-6 package extended with the `controller.start` and `controller.stop` response schemas, the unit record schema, the golden unit files for the 3 formats, surfaces text and vectors, and the new codes in the slice-1 catalogue delegated to slice 6, before any product code. | High | Open | [build] | no — `contract-test validate` on slices 1 and 6 and the delegation gate |
| FR-002 | Unit per bus root | As an operator, I want one unit per bus root, named `agent-bus-controller-<sha12 of the bus root>`, that runs `<install-root>/current/agent-bus controller run --root <bus>` with the E6 restart policy, rate limit and owner-only mask for each OS. | High | Open | [build] | no — golden-file comparison for each format on every OS |
| FR-003 | `controller start` | As an operator, I want `controller start` to register or refresh the unit, start it through the service manager, and report `ok` only after a readiness poll of the running controller; `unchanged` when it is already running and current. | High | Open | [build] | no — a real start on each CI runner |
| FR-004 | `controller stop` | As an operator, I want `controller stop` to stop the unit, keep it from starting at the next login, and report `ok` only after the store lock is free; `unchanged` when it is not running. | High | Open | [build] | no — a real stop on each CI runner reads the store lock |
| FR-005 | Ownership | As an operator, I want install to stop or start only a controller whose unit it registered and which the manager reports active; any other holder of the store is refused (`busy` for apply and rollback, a "not managed" refusal for start and stop). | High | Open | [build] | no — the harness-server vectors |
| FR-006 | Stop and start around store-scoped updates (E4) | As an operator, I want store-scoped `install apply` and `install rollback` to stop our active controller, run the step, start it and check readiness, journalling intent before each effect, never leaving it stopped without saying so. | High | Open | [build] | no — a Go crash test between stop and start, and the apply vector with our unit active |
| FR-007 | Binary-only apply with a running unit | As an operator, I want a binary-only apply to tell me when one of our running controllers still runs the old binary, with the exact restart command. | Medium | Open | [build] | no — a Go test with an active fake unit |
| FR-008 | Live verify (E5) | As an operator, I want `install verify` on a running bus to read format and generation from the controller's status, and to fall back to the strict read-only open when the controller is down. | Medium | Open | [build] | no — a verify vector with the controller running |
| FR-009 | Linger report (E3) | As an operator on Linux, I want `install status` to report linger and the exact enable command, without install enabling it. | Medium | Open | [build] | no — a Go test with linger on and off |
| FR-010 | Exit-code restart intent (E1) | As an operator, I want a start-up `busy` to exit 2 without restart and transient failures to exit 3 with restart, recorded in a freeze row that resolves research-brief.md:376-392. | High | Open | [ratchet] | no — a vector that holds the store and reads exit 2 |
| FR-011 | Test isolation (E6, E9) | As a maintainer, I want every test and vector to use a test-only unit-name prefix that can never equal a real unit name, and temporary roots, and to remove its units afterwards. | High | Open | [build] | no — a test that a non-test prefix is refused |
| FR-012 | Seams for 6c | As the slice-6c author, I want a unit lookup by bus root and stop, start and remove primitives behind one small interface. | Medium | Open | [build] | no — `Remove` used by the smoke's cleanup |
| FR-013 | Help text | As an operator, I want the help text to tell `agent-bus start` (an agent) apart from `controller start` (the bus service). | Low | Open | [build] | no — a CLI help test |
| FR-014 | CI (E7) | As a maintainer, I want the golden vectors on every OS and a real register, start and stop smoke per runner, with any impossible smoke recorded as a gap and never faked. | High | Open | [build] | no — the job requires a named PASS line per runner or a recorded gap |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | No regression | Every slice-1, slice-5 and slice-6a vector still passes; `go test ./...` passes; gofmt is clean. | Reliability | High | Open |
| NFR-002 | 3-OS CI | CI is green on Linux, macOS and Windows. | Reliability | High | Open |
| NFR-003 | Every code has a vector | 100% of the codes 6b adds have a catalogue entry and at least one CI vector. | Reliability | High | Open |
| NFR-004 | Readiness bound | `controller start` returns within its wait (default 30 s, settable down to 1 s) plus 5 s; `controller stop` within its wait plus 5 s. | Performance | Medium | Open |
| NFR-005 | Downtime bound | In a store-scoped apply with no migration, the controller is stopped for at most the time of the switch and check plus 10 s on CI runners. | Performance | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Lead rulings | E1 to E9 are binding and are not reopened. | Business | High | Open |
| C-002 | Size gates | Each component stays within its gate (install 5,200; cli 4,450 shared with 4a; platform 1,500). Where one will not fit, measured numbers are reported for a lead ruling; code is not squeezed. The total is tracking only and is reported. | Business | High | Open |
| C-003 | Modules | The product binary links only bbolt and golang.org/x/sys. | Technical | High | Open |
| C-004 | Public repo | No machine, host or account names, private repository names, personal paths, emails, session ids, IPs or secrets in any artefact; issues cited repo-qualified. | Regulatory | High | Open |
| C-005 | No live units | Tests use temporary roots and test-prefixed units; nothing touches the live suite or a real install. | Business | High | Open |
| C-006 | 6c and slice-7 boundary | No `install repair`, `install remove`, suite registration, kentonium3/agent-bus#21, abs_path widening or `endpoint move`. | Business | High | Open |
| C-007 | Frozen contracts | Frozen slice-1 and slice-6a contracts change only through recorded change requests (freeze rows with their pin). | Technical | High | Open |
| C-008 | No admin, no linger change | Nothing needs administrator rights; install never enables linger; no Windows service. | Technical | High | Open |

## Success Criteria *(mandatory)*

- **SC-001**: On each of the 3 CI operating systems, a test-prefixed unit is registered, started to a ready controller, and stopped to a free store, or the runner's gap is recorded with its reason — [build] · no-op passable: no
- **SC-002**: The 3 golden unit files match the rendered units byte for byte on all 3 operating systems — [build] · no-op passable: no
- **SC-003**: In 100% of the crash points between stop and start in a store-scoped update, the operation stays open with its resume command and the controller is started when it finishes — [build] · no-op passable: no
- **SC-004**: 0 controllers that install did not register are stopped by install — [build] · no-op passable: no
- **SC-005**: The operator restarts a stopped bus in 1 command, the one install returns — [build] · no-op passable: no
- **SC-006**: The suite is green on 3 of 3 operating systems — [build] · no-op passable: no

## Key Entities

- **Service unit**: the per-user, per-bus-root definition the OS service manager runs (systemd user unit, launchd LaunchAgent, Scheduled Task).
- **Unit record**: install's record of a unit it registered: unit name, manager, bus root, install root, the unit's file and the digest of its rendered content. It is the lookup by suite that 6c uses.
- **Readiness**: the running controller's own readiness answer, read over local HTTPS against the bus root's own endpoint and trust root (no credential needed).
- **Update journal steps for the controller**: the intent and completion records of stopping and starting our controller inside an apply or rollback.

## Assumptions

- GitHub's ubuntu runner can run a systemd user manager for the runner user once linger is enabled in the CI job; the macOS runner has a `gui/<uid>` launchd domain; the Windows runner can register a per-user task (its admin token means the ordinary-user check stays manual).
- For live verify (E5), the operator's client configuration (from `install configure`) holds the operator credential for the bus being verified; a machine with several buses arrives with 6c suite registration.
- The controller listens only after its store is open and its start-up rules ran, so a ready status answer means the bus can serve.

## Amendments (2026-12-01, post-plan R1 and lead rulings of 18:01Z and 18:05Z)

Source: the Codex gpt-6.2-astra post-plan review, round 1 (REVISE, 10 high and 3 medium findings), and the lead's rulings of 18:01Z and 18:05Z. These amendments govern where they differ from the text above.

- **C-002 (lead ruling 18:01Z):** gates are service 1,200 (new, `internal/service`) and install 5,800, with the reason "lead recalibration 2026-12-01 (7): 6b after plan". cli 4,450 (shared), platform 1,500 and api 1,750 are unchanged. The total is tracking only.
- **FR-007 (lead ruling 18:01Z, Q2):** a binary-only apply with our unit active returns `restart_required`, lists the units, names `controller start` and restarts nothing.
- **CR-1 to CR-4 (lead ruling 18:01Z):** accepted, each recorded in a freeze row with its pin. The Windows controller log and the macOS log rotation are follow-up kentonium3/agent-bus#88.
- **Contract paths (lead ruling 18:01Z, F2 refined):** a contract member carrying a path that the OS consumes (the unit file, the task XML copy, the macOS log) uses the `native_abs_path` schema definition from kentonium3/agent-bus#87. `abs_path` stays slash-rooted, and `platform.ToContractPath` stays the contract encoding. 6b does not define its own path type.
- **FR-006 (R1-1):** an approval made while our controller runs binds the store generation from the authenticated `controller status` as a floor. After the stop, under the store lock, the format, hat and origin must be equal and the generation at least the approved one. Otherwise the result is `approval_stale`, and the controller is started again first. Writes by the running bus between approval and stop are expected and accepted.
- **FR-006 (R1-2, R1-4):** the stop disables the unit before stopping it. It is complete only when the manager reports the unit quiescent (no pending restart) and the store lock is free. One finalizer owns every terminal result after a stop: it records the decision durably, starts the controller, then closes the operation. A crash at any point resumes to the same end.
- **FR-003, FR-004, FR-006 (R1-3, lead ruling 18:05Z):** `controller start` and `controller stop` hold the install lock for the whole mutation and its confirmation. That serializes them with apply and rollback. The store lock is never held during a manager wait.
- **FR-004 (R1-8):** a stop is graceful on every OS: the manager's SIGTERM on Linux and macOS, and on Windows a stop request the controller honours by shutting down cleanly, so its counters are kept. A Windows stop that is not honoured within the wait is forced, and the result says `data.stop: "forced"`.
- **FR-003 (R1-9):** readiness needs all of these: no listener answered on the endpoint before the launch; then `health.ready` answers with the bus's origin; the store lock is held; and the manager reports the unit active after the probe succeeded.
- **FR-005 (R1-5, lean):** install refuses with `controller_unmanaged` (`data.reason: "other_install"`) when the manager's registered unit runs an executable other than this install root's `current` binary, or when the unit exists and this install root has no record. Moving a unit between install roots is a documented limit: remove it first (`install remove`, slice 6c).
- **Edge case replaced (R1-5):** "Two install roots claim the same bus root: the last `controller start` refreshes the unit" is withdrawn. The second install root is refused.
- **Mixed versions (R1-6, lean):** journals gain no new members, only step names and a result value, so a pre-6b installer still reads closed history. A rollback retains its own writer as the resume executable. Restart commands name the retained 6b installer, not `current`. Rolling back to a pre-6b release while our unit is active is a documented limit: the unit keeps running `current/agent-bus controller run`, but the older installer cannot stop or start it.
- **Windows paths (R1-7):** an install root or bus root containing `%` is refused on Windows (`usage_invalid`, `data.reason: "unrepresentable_path"`), because Task Scheduler expands it. PowerShell receives data only through its environment, never through script text.
- **FR-011, FR-014 (R1-10, lead ruling 18:05Z, a secrets rule):** a test prefix is accepted only with harness-owned temporary roots, the CI opt-in and a prefix the harness injects explicitly. Missing any of these fails closed. Each run removes exactly the units it created. Service-manager output and environment values never reach results, logs or CI output, and a test proves it.
- **FR-014 (R1-12):** a missing service manager on a runner counts as a recorded gap only when the harness's prerequisite probe verifies it before any step runs. Any failure after that probe fails CI.
- **NFR-004 (R1-13):** one deadline (`--wait-seconds` plus 5 s) bounds every manager call and poll.
- **E1 guarantees (note):** systemd does not restart on exit 2. launchd spaces restarts by 30 s. Task Scheduler retries 5 times, 1 minute apart. The freeze row states these, not more.

## Amendments (2026-12-01, post-plan R2 and the lead's ruling of 18:10Z)

These amendments govern where they differ from the text above.

- **FR-006, approval (lead ruling 18:10Z; R2-1 rejected):**
  - The generation floor stands. An ordinary bus write between approval and stop is accepted by design.
  - The approval covers the release, the scope, the store format and the store identity (hat, origin, a generation not below the approved one). It does not promise that no ordinary writes happen in between.
- **Documented limits (lead ruling 18:10Z, no machinery):**
  - a replacement store with a higher generation put in place in the middle of an apply;
  - moving a unit between install roots (slice 6c);
  - rolling back to a pre-6b release while our unit is active. Manual step: run `controller stop` with the 6b installer before `install rollback`, and `controller start` after it.
- **Contract paths (lead ruling 18:10Z, Q1):**
  - In this mission, OS-consumed path members use the existing contract encoding and are marked "native_abs_path after kentonium3/agent-bus#87".
  - They switch at integration, with a freeze note. No WP depends on kentonium3/agent-bus#87.
- **C-002 (lead ruling 18:10Z):**
  - New gates: service 1,300, platform 1,550 and api 1,800, with the reason "lead recalibration 2026-12-01 (8): 6b after the R1 fold".
  - Unchanged: install 5,800 and cli 4,450 (shared).
- **FR-005, FR-006 (R2-2):** a recorded unit whose activation is pending counts as ours and active, and is quiesced before any update effect. Activation pending means systemd `auto-restart` or `activating`, or a Windows task that is `Queued`.
- **FR-004 (R2-4):**
  - A stop request names the run it is for. The controller ignores a request for another run.
  - A stop counts as graceful only when that run wrote its counters and exited cleanly.
- **FR-003 (R2-5):**
  - Readiness requires a fresh run record written by the controller after it began listening, whose process matches the manager's running instance.
  - The occupied-listener refusal applies only to a fresh launch. Recovery confirms an already-running instance that matches.
- **FR-011 (R2-6):** a test prefix is honoured only for roots that carry the harness's own per-run allocation marker. A run never mutates or removes a unit outside its allocation.
- **FR-014 (R2-8):**
  - Local runs use a selection that excludes the real-manager vectors.
  - In CI on macOS, a missing GUI domain is a recorded gap; a missing opt-in is a failure.

## Amendments (2026-12-01, post-plan R3 (final), lead ruling 18:13Z)

- **FR-005, FR-006 (R3-1):** a loaded, owned launchd job that is waiting for its throttled retry (loaded, with no running pid) counts as activation pending and is quiesced before any update effect. If the adapter cannot distinguish that state, the update is refused before any effect.
- **FR-003, FR-006 (R3-2):** the readiness baseline (the prior run id, or its absence) is recorded durably before a start, and a replay reuses it. This applies to the start in `controller start` and to the start in an update. A healthy instance that started before a crash is confirmed, not rejected.
