# Mission Specification: Seat list and seat questions

**Mission Branch**: `feat/seat-questions` (spec-kitty working branch `kitty/mission-seat-questions-01MAK6B2`)
**Created**: 2026-12-24
**Status**: Draft
**Input**: Lead assignment m-5uf5t4eu7y3kstrvgebh9o5hsa: build CAP-SEAT-LIST and CAP-SEAT-QUESTIONS from the frozen slice-4 seat-entry contract (agent-bus#361), the work cancelled from mission C's WP10 (seat-entry-point-01MACZKV). The requirement set and rulings Q1 to Q4 were confirmed by the lead on 2026-12-24 04:54Z (m-ajdkq6vcw32nxdoxztrq77ueso). Base: origin/main b00198d5 (seat restart, D121, is on main).

## Intent Summary

**Primary actors**:
- **Operator**: the human who runs agents and answers the decisions they can't make. Holds the operator credential.
- **Seat**: a configured place for an agent in a project with a role on a machine. It outlives its sessions.
- **Bound session**: the agent session currently enrolled on a seat. It may read its own seat's questions, never answer an operator one.

**Trigger**: the operator wants to know what each seat is doing and what it is waiting on. Today there is no `seat list` and no `seat questions` command, and D121's restart prints `agent-bus seat questions --seat S` as the next step for one case, a command the CLI does not parse (agent-bus#361).

**Desired outcome**: `agent-bus seat list [--all]` shows every seat with its phase, bound session state, pending question count and how to reach it. `agent-bus seat questions --seat S` shows each pending question with numbered choices, each with a command the operator can run as printed. The seat's own session sees the same questions on its wake channel and has no way to answer an operator one. `agent-bus seat attach --seat S` opens the seat's running terminal.

**Scope**: Office4, Linux, terminal (tmux) backend. Everything else is deferred with one line each below.

**Governing rules**:
- Questions are derived on each read from records the bus already keeps. There is no question record and no new store format (C-001).
- A question's choices only point at existing commands. Each command keeps its own authority check; reading a question grants nothing (C-005).
- Evidence the server does not hold is reported as unknown, never guessed (charter P6).

```mermaid
flowchart LR
    rec[Existing records: intents, seats, sessions, deadlines] --> derive[Derive on read]
    derive --> q[seat questions --seat S]
    derive --> count[question count in status, menu, list]
    q --> op[Operator runs the printed command]
    q --> wake[Wake channel relays to the bound session, read-only]
    list[seat list --all] --> reach{reach}
    reach -->|detached, running| attach[seat attach --seat S on the seat's machine]
    reach -->|attended, live| term[names machine and terminal, null command]
    reach -->|otherwise| start[agent-bus start --seat S on the seat's machine]
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read a seat's pending questions and answer them (Priority: P1)

The operator runs `agent-bus seat questions --seat S`. Each pending question shows its kind, a prompt, when it was raised and numbered choices. Each choice names where it runs, its shell, its profile prefix, who may approve it and the exact command. The operator runs a printed command and the question is gone on the next read. The seat's own session can read the same list but cannot carry out an operator choice.

**Why this priority**: it is the capability agent-bus#361 asks for, and the read that every other story builds on.

**Independent Test**: on a scratch bus, create a pending approval intent for a seat, read its questions twice as the operator and once as the seat's session, run the printed operator command, and read again.

**Acceptance Scenarios**:

1. **Given** a join intent awaiting approval for seat desk, **When** the operator and then desk's bound session read desk's questions twice each, **Then** each read returns one `approval` question whose id is the intent id and whose `since` is identical across all four reads.
2. **Given** that question, **When** desk's session runs the operator choice's command, **Then** it is refused `forbidden`. **When** the operator runs it, **Then** the intent is approved and the next read returns `questions: []`.
3. **Given** an intent choosing a workspace for desk, **When** the operator reads questions, **Then** one `workspace` question with the intent id is returned, and every choice has number, label, command, runs_on, shell, profile_prefix, approver and navigation.
4. **Given** launch L of desk missed its join deadline and its probe is unknown, **When** the operator reads questions, **Then** exactly one `late_launch` question with id `desk:L` is returned, it says the cause is unknown, attach is a navigation choice, the restart and stop choices carry `--launch L --epoch E`, and no consent prompt is described.
5. **Given** desk's bound session left the away hold and the seat is uncertain, **When** the operator reads questions, **Then** one `session_lost` question is returned whose restart and stop choices are pinned to the current launch and epoch.
6. **Given** a POSIX seat with a recorded operator profile, **When** a CLI on another machine with a different profile reads the question, **Then** each choice carries the seat-machine form with the recorded profile prefix and a `local` form with the reader's own profile prefix, both naming runs_on and shell.

---

### User Story 2 - List every seat with its state and reach (Priority: P1 for state and counts, P2 for reach)

The operator runs `agent-bus seat list` and sees every seat that isn't retired, each with its phase, bound session state, number of pending questions and reach. `--all` adds retired seats. `seat status --seat S` and the status menu show the same phase, count and reach for a seat.

**Why this priority**: one command shows what every seat is doing and which ones are waiting on the operator (mission C SC-005). Reach is the next most useful part: it says how to get to the seat.

**Independent Test**: on a scratch bus, put seats in each phase, run `seat list` and `seat list --all`, and compare with `seat status` for each seat.

**Acceptance Scenarios**:

1. **Given** seats in vacant, starting, ready, paused, uncertain and retired states, **When** the operator runs `seat status`, `seat list` and `seat list --all`, **Then** they show the phases requested, launched, enrolled, paused, uncertain and retired, the default list leaves out the retired seat, `--all` includes it, and every row has `session_state` and a question count equal to the length of that seat's `seat questions` answer.
2. **Given** a detached (terminal) seat with a running launch on machine node, **When** the operator lists seats, **Then** its reach is `agent-bus seat attach --seat S` to run on node, with node's shell and the recorded profile prefix.
3. **Given** an attended seat whose recorded process is alive, **When** the operator lists seats, **Then** its reach names node and its terminal and has a null command. **Given** an attended seat that is stopped, **Then** its reach is the plain start command on node.
4. **Given** a session credential, **When** it runs `seat list`, **Then** it is refused `forbidden`. *Corrected 2026-12-24 (post-merge review, F5): through the CLI, a profile that holds only a session credential is refused `credential_missing` before any request is sent, because the menu read selects the operator credential only (consistent with KL-3). `forbidden` with capability `operator` is the HTTP-level refusal of a session bearer.*

---

### User Story 3 - The restart's dead next step works end to end (Priority: P1)

D121 sends the operator to `agent-bus seat questions --seat S` when a vacant seat's session is retired and the bus does not record why (only an older store reaches this). That read now returns a `session_lost` question with id `<seat>:<retired session id>`, and its choices take the seat back to a working session.

**Why this priority**: it is agent-bus#361's last done-when and the first real consumer of the command.

**Independent Test**: on a scratch bus, retire a seat's session with no recorded cause, run `start --seat S`, follow its printed next step, and run the chosen command.

**Acceptance Scenarios**:

1. **Given** a vacant seat whose session is retired with no recorded cause, **When** the operator runs `start --seat S`, **Then** it refuses `state_conflict` with the command `agent-bus seat questions --seat S`, as today.
2. **Given** the same seat, **When** the operator runs that command, **Then** it returns one `session_lost` question with id `<seat>:<retired session id>`, a prompt that says the cause is unknown, and the fresh-start and enrol choices as numbered operator choices.
3. **Given** that question, **When** the operator runs its fresh-start choice, **Then** the seat gets a fresh session on the same seat and reaches enrolled, and the next read of questions returns `[]`. Running a choice never leads back to the same `state_conflict`.

---

### User Story 4 - The seat's session sees its questions on the wake channel (Priority: P2)

Before enrolment, the wake channel relays the numbered choices of the pending join. After enrolment, it relays the bound seat's questions. Operator choices say "the operator runs this with `!`". No tool on the channel answers a question.

**Why this priority**: the agent can tell the operator exactly what to run, which saves a lookup, but the operator can already get the same answer from `seat questions`.

**Independent Test**: on a scratch bus, read the notification stream of a seat with a pending join, then of the enrolled seat with a pending question, answer through the operator CLI and read the stream again.

**Acceptance Scenarios**:

1. **Given** a pending join that returned `choice_required`, **When** the notification stream is read before enrolment, **Then** it shows the same numbered choices and rendered commands, and every operator choice says the operator runs this with `!`.
2. **Given** an enrolled session whose seat has a pending question, **When** the stream is read, **Then** it shows the same id, numbers, approvers and commands as the session's own `seat questions` read. **When** the operator answers through the CLI and the stream is read again, **Then** the question is no longer relayed.
3. **Given** any of these, **When** the agent's tool list is inspected, **Then** no tool answers a seat question.

---

### User Story 5 - Attach to a running terminal seat (Priority: P2)

The operator runs the printed `agent-bus seat attach --seat S` on the seat's machine and lands in the seat's existing tmux target. Nothing is typed into the session, no launch is created and no authority is added.

**Why this priority**: reach and the late_launch question both print this command; without it they are dead hints.

**Independent Test**: on a scratch bus, start a terminal seat, run `seat attach --seat S` on its machine, check the terminal is the running target, and check the seat's launch id and epoch are unchanged.

**Acceptance Scenarios**:

1. **Given** an occupied detached seat on this machine, **When** the operator runs `seat attach --seat S`, **Then** it attaches to the current target, sends no input, and the seat's launch id and epoch are unchanged.
2. **Given** the same seat, **When** the command runs on another machine, **Then** it refuses and names the seat's machine. Nothing is attached or changed.
3. **Given** a seat with no live target (no launch, a stopped provider, or a journal without a target), **When** the operator runs it, **Then** it refuses with the next step (`agent-bus start --seat S` or `agent-bus seat status --seat S`).

---

### User Story 6 - A seat's session finds the operator command when it lacks the credential (Priority: P3, conditional)

A seat's session that holds only its session credential invokes an operator choice. The reply is `credential_missing`, names the profile it searched and the seat's operator profile, and gives the exact prefixed command to run instead. Built only if it stays small (ruling Q3); otherwise deferred with one line.

**Why this priority**: helpful, but the operator choice already names its runs_on and prefix, so the operator is not stuck without it.

**Independent Test**: on a scratch bus, invoke an operator choice from a seat's launch profile with a non-default operator profile, and from a profile with no seat credential.

**Acceptance Scenarios**:

1. **Given** a seat session with only its session credential and a non-default operator profile, **When** it invokes an operator choice, **Then** the reply is `credential_missing` naming the searched profile and `seat_operator_profile`, with the exact prefixed next command, and no provisioning checkpoint is needed.
2. **Given** a profile with no seat credential, **When** it invokes an operator choice, **Then** `credential_missing` names only the searched profile.

### Edge Cases

- **Unbound worker.** A session in the same project that is not the seat's bound session is refused `forbidden` with `data.capability: "session"`, even if it holds the roster grant that lets it read `seat status` (questions are stricter than status).
- **Unknown seat.** The operator reading `?seat=missing` gets `not_found` with null data.
- **Lockout.** Questions use the same bearer mask, and so the same authentication lockout, as `seat.status`: after five failed authentications from a peer, an operator read of questions answers `busy` with `retry_after_seconds` and a `Retry-After` header.
- **Repeated reads.** A question keeps its id and `since` across reads, readers and restarts of the controller, as long as its source record is unchanged.
- **Late launch wins.** A seat that missed its join deadline yields only the `late_launch` question, even when its session is also lost.
- **Unknown cause.** The server reports the late_launch cause as unknown. A CLI on the seat's machine adds what its local launch journal shows; on any other machine the answer stays unknown.
- **Retired seats.** Only `seat list --all` lists a retired seat. Its question count is still derived.
- **Remote read.** A CLI read from a machine other than the seat's adds the `local` form rendered with its own authenticated profile; the seat-machine form is unchanged.
- **Attach off-machine or with no target.** Refused with the seat's machine or the next step; never a new launch and never input to the pane.
- **No questions.** A seat with nothing pending returns `questions: []`, and its count is 0.
- **Join "Wait" choices.** A join intent's "Wait" choice has no command and is not carried into a question; reading again is the refresh.
- **Answer race.** If two people answer the same question, the target command's own check decides; the second sees that command's refusal, and the next read no longer shows the question.

**Correction 2026-12-24 (lead ruling Q5, m-asif6kql1r8g4nru8ktl4uhccy):** where US3 and the vacant-retired requirement say "the fresh-start and enrol choices", the question offers one operator choice, `agent-bus start --seat S --new`, which records a fresh conversation on the same seat and enrols. Its prompt says the recorded conversation is replaced and the old one is not resumed. Only an explicit operator `--new` takes this path: never implicit, never autostart, never a seat's own credential. The server enforces operator authority. A plain `start --seat S` keeps D121's refusal.

**Correction 2026-12-24 (analysis C1, I1, I2, A1, A2, I4; plan F4 and F6, research R-14):**
- **Remote reads.** On a remote read, only portable server-only operator choices (`project configure --approve-intent` and `--approve-workspace`) get a `local` form. This overrides US1 scenario 6, FR-003 and the Remote read edge case, which say every choice gets one. Machine-bound choices (`start`, `session stop`, `seat attach`) and reach keep only the seat-machine form. A remote reader can never replace history and then fail.
- **Reach.** Hosted reach is an explicit `null`; main sets none today, so this is what "as today" means. The seat-machine/local pair form of reach in Key Entities stays unused.
- **Seat session running an operator choice.** Through the CLI it gets `credential_missing`, not `forbidden` (known limit KL-3). `forbidden` is pinned at the HTTP level only.
- **What "uncertain" means.** In US1 scenario 5 it means a bound session that is gone or retired (F6). A missed deadline while unbound is `late_launch`.
- **US6.** Deferred by the entry-credential correction under Out of Scope; no WP builds it.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Seat questions command and route | As the operator, I want `agent-bus seat questions --seat S` to call `GET /v1/seat/questions?seat=S` and return `questions`, the operator reading any seat and the bound session only its own, anyone else refused `forbidden` (capability `session`), with the same bearer mask and lockout as `seat.status`, so that I can read what a seat is waiting on. | High | Open | [build] | no — today the command is `usage_invalid` and the route doesn't exist; entry-question-access requires 200 for the operator and bound session and 403 for an unbound worker on one fixture |
| FR-002 | Four question kinds derived on read | As the operator, I want approval and workspace questions from a pending intent (id = intent id), late_launch from a missed join deadline and session_lost from a lost or removed bound session (id = `<seat>:<launch_id>`), derived from existing records on each read, with id and `since` stable across reads and an unknown cause reported as unknown, so that each question means the same thing every time I look. | High | Open | [build] | no — entry-questions requires one question of each kind with a fixed id and equal `since` across reads; with nothing pending the same fixture must return `[]` |
| FR-003 | Runnable numbered choices | As the operator, I want each choice to carry label, number, command, runs_on, shell, profile_prefix, approver (`operator` or `seat`) and navigation, rendered with D107's menu format, seat mutations pinned to the launch and epoch, attach marked as navigation, and a `local` form added on a remote read, so that I can run any printed command as is. | High | Open | [build] | no — entry-questions' late, lost and remote cases require pinned `--launch L --epoch E`, attach as navigation and both rendered forms |
| FR-004 | Seat list | As the operator, I want `agent-bus seat list [--all]` to read the status menu (`--all` sends `all=true` and includes retired seats) and show each seat's phase, `session_state`, pending question count and reach, refusing a session credential, so that one command shows every seat's state and what it waits on. | High | Open | [build] | no — `seat list` doesn't parse today and the server refuses `all`; entry-list requires the retired seat absent by default and present with `--all` on one fixture |
| FR-005 | Count and reach in status and the menu | As the operator, I want `seat status --seat S` and the status menu rows to fill `questions` (equal to that seat's questions read) and `reach` (detached: `seat attach` on the recorded machine; live attended: machine and terminal with a null command; otherwise the plain start command on that machine; hosted reach as today), so that every seat view agrees. | Medium | Open | [build] | no — the fields are never set on main; entry-list requires the three reach shapes on one fixture |
| FR-006 | Vacant retired seat's next step works | As the operator, I want the D121 next step for a vacant seat whose session was retired with no recorded cause to return one `session_lost` question with id `<seat>:<retired session id>`, whose numbered operator choices are the fresh-start and enrol commands and lead to an enrolled seat without returning the same refusal, so that agent-bus#361 is done. | High | Open | [build] | no — today the next step is `usage_invalid`; the check follows the printed command to an enrolled seat, and a seat with a recorded cause on the same fixture keeps its own reply |
| FR-007 | Wake relay of questions | As a seat's agent, I want the wake channel to relay the pending join's numbered choices before enrolment and the bound seat's questions after it, with the same id, numbers, approvers and commands, "the operator runs this with `!`" on operator choices and no answering tool, so that I can tell the operator exactly what to run. | Medium | Open | [build] | no — no after-enrolment relay and no `!` text exist today; entry-wake-questions requires both and a reread after the answer showing the question gone |
| FR-008 | Thin seat attach | As the operator, I want `agent-bus seat attach --seat S` to attach to the seat's existing private tmux target on the recorded machine, sending no input and adding no launch or authority, and to refuse clearly off that machine or with no live target, so that the printed reach works. | Medium | Open | [build] | no — the command doesn't exist; entry-list's attach case requires an attach with the launch id and epoch unchanged, paired with the off-machine refusal on the same seat |
| FR-010 | Contracts first, then vectors on | As a maintainer, I want the D126 contract amendment (FR-006's question, and the reconciliation of D107's menu format and warning command that D110 left to WP10) written with its schema and vector changes before code, and entry-questions, entry-list, entry-question-access, entry-question-busy (slice 4) and entry-wake-questions (slice 4a) set to `ci: true` with counts, pins and the D126 freeze row updated, following D121's pattern, so that the behaviour is pinned in CI. | High | Open | [build] | no — the five vectors are parked today; the gates require them active and passing |
| FR-011 | Design status updated | As a maintainer, I want `docs/design/state-machines.md` to stop listing seat questions and the seat list as deferred, so that the design matches what is built. | Low | Open | [build] | no — the line exists today; the check reads the file |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Read latency | On Office4, on a scratch bus with 20 seats and 10 pending intents, the p95 of 100 `GET /v1/seat/questions` reads is under 200 ms and at most 1.5 times the p95 of 100 `seat.status` reads on the same fixture; `seat list --all` for 50 seats completes in under 1 second. | Performance | Medium | Open |
| NFR-002 | No new store | The number of membership record families stays at 4 (`seats`, `join_intents`, `sessions`, `deadlines`) and the store format number is unchanged. 0 records are written by a questions read, a list read or an attach. | Reliability | High | Open |
| NFR-003 | Measured size caps | Every package size cap raised (membership 6936, api 2485, cli 11411, wake 3227 today) is raised by exactly the measured non-test line count added, with the reason in the cap's comment. Total additions stay within the plan's estimate plus 20%, or the overrun is recorded with its reason. | Maintainability | Medium | Open |
| NFR-004 | No authority leak | 0 paths let a credential other than the operator or the seat's bound session read a seat's questions, and 0 commands are executed or keys sent by a questions read, a wake relay or `seat attach`. | Security | High | Open |
| NFR-005 | Steps | From `start`'s dead next step (FR-006) to an enrolled seat takes at most 2 operator commands after `start`, with 0 hand-edited files. | Usability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No new store format | Questions, counts and reach are derived on each read from existing records. No question record family and no new stored member; consent and cause not held by the server are reported unknown (ruling Q4). | Architecture | High | Open |
| C-002 | Scope | Built and accepted on Office4, Linux, terminal (tmux) backend. Attended and hosted reach are rendered from existing records only. The flipped vectors must still pass on every OS their CI gate runs on (slice 4: Linux and macOS with zero exclusions; slice 4a: Linux, macOS and Windows, or a declared OS exclusion). | Scope | High | Open |
| C-003 | Fix bar | Later reviews fix only findings normal operation reaches, or that lose data, kill a live provider, or overwrite a conversation or credential. Everything else is a one-line known limit. | Governance | High | Open |
| C-004 | Contracts first | Every changed reply, command and question shape has its schema, vector and freeze row before it is implemented (charter P2, P6). | Governance | High | Open |
| C-005 | No new authority | A question only points at existing commands, each keeping its own authority check. `seat attach` adds no authority. No agent path approves its own operator question (mission C C-005). | Security | High | Open |
| C-006 | Freeze row D126 | One new dated row D126 is appended after D124 in the slice-2 phase-5 table of `docs/design/slice-1-contracts/freeze.md`. The D110 row is not edited. | Governance | High | Open |
| C-007 | Size caps at their limit | All four packages are exactly at their cap on b00198d5, so every added line needs a measured, recorded raise (NFR-003). | Maintainability | High | Open |
| C-008 | Everything ships in the Go binary | No host script, unit or hand-kept file is added or needed (agent-bus#237). | Architecture | High | Open |

### Key Entities

- **Seat question**: a decision a seat waits on, derived on each read. It has id (the intent id, or `<seat>:<launch_id>`, or `<seat>:<retired session id>` for a vacant retired seat), seat, kind (`approval`, `workspace`, `late_launch`, `session_lost`), prompt, numbered choices and `since` (the source record's time). It is never stored.
- **Choice**: one numbered answer to a question: label, the exact command, the machine it runs on, its shell and profile prefix, who may approve it (`operator` or `seat`) and whether it only navigates (attach). A remote read adds a `local` form.
- **List row**: a seat view with its derived phase, nullable bound session state, pending question count and reach.
- **Reach**: how to get to a seat: a command on the seat's machine, a pair of seat-machine and local commands, or a named live terminal with a null command.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The five vectors entry-questions, entry-list, entry-question-access, entry-question-busy and entry-wake-questions are `ci: true` and pass in the CI-faithful vector gate with 0 product failures, 0 harness gaps and 0 slice-4 OS exclusions. — [build] · no-op passable: no
- **SC-002**: Every done-when of agent-bus#361 is true: the command parses and calls the route, the server implements it, entry-questions runs in CI, and the next step for a seat removed with unknown history leads, by the printed commands, to an enrolled seat. — [build] · no-op passable: no
- **SC-003**: In a live acceptance run on a scratch bus on Office4, one `seat list --all` shows every seat's phase, session state and pending question count, and each count equals the length of that seat's `seat questions` answer, in 3 out of 3 runs. — [build] · no-op passable: no
- **SC-004**: In the same run, every printed command (each question choice, each reach command and `seat attach`) runs as printed on its named machine, with 0 hand edits. — [build] · no-op passable: no

## Domain Language

| Canonical term | Meaning | Avoid |
|---|---|---|
| seat question | a derived, pending decision for a seat | "alert", "prompt record" |
| choice | one numbered answer with its exact command | "option" for this |
| reach | how the operator gets to a seat's running agent | "connect" |
| attach | open the seat's existing terminal; answers nothing | "resume", "join" |
| restart | `agent-bus start --seat S` (D121) | "seat restart" as a command |

## Assumptions

- Only an older store's retirement reaches FR-006's case; a normal retirement records a cause (agent-bus#361).
- The intent's `created_at`, the reservation's `join_deadline`, and the session's `away_since` or `retirement.at` are stable enough to serve as `since`; the plan names the source for each kind.
- An intent choice with approver `agent` is carried as approver `seat`, and join "Wait" choices are dropped (lead, no-ruling call accepted 2026-12-24).
- The launch journal and probe that describe a late launch exist only on the seat's machine; only a CLI there can add that evidence (ruling Q4).
- Rendering attended and hosted reach from records needs no attended or hosted build work; it is required because entry-list checks it.

## Out of Scope

- **entry-credential deferred (dated 2026-12-24, ruling Q3, m-ajdkq6vcw32nxdoxztrq77ueso):** `credential_missing` naming the seat's operator profile (`seat_operator_profile`) is not small (about 70 CLI lines plus three schema edits, plan R-14), so the former requirement row for it is removed and the vector entry-credential stays parked. Through the CLI a seat's session that runs an operator choice gets plain `credential_missing` (known limit KL-3).

One line each.

- macOS and Windows behaviour beyond passing the CI vector gates (C-002).
- The attended backend's start, stop and attach paths, and its operator-profile defect (agent-bus#328).
- Hosted seats beyond keeping their existing reach.
- The status page and the `seat_unready` alert (mission seat-entry-point-01MACZKV#FR-005).
- Autostart (mission seat-entry-point-01MACZKV#FR-006).
- Adoption of a hand-joined conversation (agent-bus#338).
- A stored consent result or launch cause on the server (ruling Q4).
- An MCP or agent tool that answers a seat question (slice-4a surfaces, D110).
- Removing the stale `cli/seat.restart.response.schema.json` left over from before D121.

## Dependencies

- Seat restart (D121, agent-bus#376) on main at b00198d5. No other mission is required first.
- Context only: agent-bus#256 and agent-bus#257 (closed, landed as D107), agent-bus#361.
