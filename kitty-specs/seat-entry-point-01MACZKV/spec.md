# Mission Specification: Seat entry point

**Mission Branch**: `feat/seat-entry-point` (spec-kitty working branch `kitty/mission-seat-entry-point-01MACZKV`)
**Created**: 2026-12-21
**Status**: Draft (cut to vertical slice 1 on 2026-12-22; see the note under Intent Summary)
**Input**: Lead assignment m-nszg37cmxon7ah3ly5us34azyf (2026-12-21), Mission C of the seat-lifecycle plan in agent-bus#225 (plan comment 7896025758). The requirement set was confirmed by the lead on the bus on 2026-12-21 (m-i3qjk9novth8dh2jh1fndulzgk, decision 01MAD09CK573RAZ3GE9XMST0YP). The lead decided the four scope questions in the same message (decisions 01MAD09GHHXYAWJMN5NWETFG64, 01MAD09MHKNVZN91J3Z9TX8PMX, 01MAD09RKWCMVQAWD9T57FG98P, 01MAD09WHMKZ3KJX41WABY9NJ7), and the operator can overrule them on the decisions page.

## Intent Summary

> **Scope cut to vertical slice 1 (2026-12-22).** By lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az, this mission delivers slice 1: the operator adds a seat with one command (`agent-bus seat add --project P --role R` on the seat's machine). That command creates the clone, the conversation, the wake config and the approval, and prints one launch line; running it brings the seat up joined, able to receive work and wake. The requirements that need autostart, alerts and the status page, questions and the seat list, restart, adoption or the provider channel boundary have moved, unchanged, to **Deferred to later slices** below. Acceptance does not require them.

**Primary actors**:
- The **operator**: the human who runs agents and makes decisions. The operator adds, starts and restarts seats and answers the questions they raise.
- The **seat**: an agent session enrolled in a project with a role.
- The **lead**: assigns the seat work and needs to see whether it is up.
- The **admin**: installs and configures the suite. The admin's settings stay off everyday surfaces (#252).

**Problem**: adding one worker seat took nine manual steps on 2026-12-15 (#225):
- a hand-generated conversation id;
- a hand-cloned checkout;
- a hand-written wake config;
- a hand-edited autostart manifest;
- launch sheets;
- a long launch line and a pasted enrol prompt;
- a workspace approval stop that needed an operator command printed with the wrong credential root;
- a health alert for a seat that had not started yet.

Restarting after a pause has been as bad: it meant a new identity and hand-edited files (#231). The functions that do this live in host scripts outside the product (#237).

**Desired outcome**: one operator command adds a seat and prints one launch line, and the bus does the rest. The bus can see where each seat is (requested, launched, enrolled), so nobody is alerted about a seat that was never started. Restart and re-enrolment go through the same flow, and the control suite serves the operator's decisions as numbered questions. Starting seats at boot is a component of the Go suite, not a host script.

**Governing rules**:
- A restart never mints a new identity for a seat whose session can resume. Mission B's resume is the only resume path (C-002). A session retired by `session remove` or credential revocation cannot resume (lead decision on mission B, relayed in m-f19zd39ku1129o8ikic8tzzhpx); its seat starts a fresh session through the same flow.
- No agent can submit an operator's answer. An operator-authority question is answered only by the operator running the exact operator command (lead decision Q2).
- Admin settings never appear on an everyday surface (C-001, #252).

```mermaid
stateDiagram-v2
    [*] --> requested : seat add
    requested --> launched : start (autostart or launch line)
    launched --> enrolled : seat joins and its channel is ready
    launched --> requested : launch abandoned (backend confirms nothing running)
    enrolled --> launched : restart (resume through mission B)
    enrolled --> paused : operator hold
    paused --> launched : start
    launched --> uncertain : evidence unclear
    uncertain --> requested : backend confirms nothing running
    requested --> retired : seat removed
```

The names requested, launched and enrolled are the operator-facing names of the existing seat states vacant, starting and ready (FR-004).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Add a seat with one command (Priority: P1)

On the machine where the seat will run, the operator runs one command naming the project and role. The command creates everything the seat needs and prints one launch line. Running that line (or the next boot, where autostart covers the machine) brings the seat to enrolled with nothing pasted and no further approval stop.

**Why this priority**: this is the nine-step problem in #225 and the reason the operator cannot start agents without the lead.

**Independent Test**: on a scratch bus, run `seat add` for a project that lists one repo; run the printed line against a stub provider; check that the seat reaches enrolled, that no workspace or approval choice was offered, and that no hand-written file was needed.

**Acceptance Scenarios**:

1. **Given** a project whose instructions list a repo, **When** the operator runs `seat add` with the project and role, **Then** the seat exists as requested, its workspace is a fresh clone of that repo under the admin-set root, its wake config and conversation id exist, its workspace is approved, and exactly one launch line is printed.
2. **Given** the same command with `--workspace` naming an existing directory, **When** it runs, **Then** that directory is the seat's workspace and nothing is cloned.
3. **Given** a printed launch line, **When** the operator runs it, **Then** the seat enrols, receiving its instructions and acknowledgement step over the channel, with no prompt pasted and no workspace or approval boundary.
4. **Given** a `seat add` that was interrupted, **When** the operator runs the same command again, **Then** it completes the same seat rather than creating a second one.

---

### User Story 2 - See where every seat is, and no false alerts (Priority: P1)

*Deferred to a later slice on 2026-12-22 (lead ruling m-yoiwkxeln7liathg6ne8opn3ji); kept unchanged below.*

The operator and the lead can see each seat's state: requested, launched, enrolled, paused, uncertain or retired. The operator also sees whether a seat is waiting on a question, and how to reach it. The health check alerts only on seats that should be up and are not.

**Why this priority**: the false "Unhealthy sessions" alert in #225, and the operator's report after a reboot (2026-12-17) of seeing no sign that anything was running.

**Independent Test**: add two seats and launch only one; reboot or restart the autostart component; check the seat list and that no alert names the seat that was never launched.

**Acceptance Scenarios**:

1. **Given** a seat that was added but never launched, **When** the health check runs, **Then** no alert names it.
2. **Given** a launched seat that misses its enrol deadline, **When** the health check runs, **Then** one alert names it and the next step.
3. **Given** several seats on several machines, **When** the operator lists seats from any machine holding the operator credential, **Then** each row shows the state, any pending question, and how to reach the seat.

---

### User Story 3 - Seats start themselves at boot (Priority: P2)

*Deferred to a later slice on 2026-12-22 (lead ruling m-yoiwkxeln7liathg6ne8opn3ji); kept unchanged below.*

On a Linux or macOS machine, seats marked for autostart start after a reboot or login without the operator doing anything. The Claude dev-channels startup prompt is confirmed for them.

**Why this priority**: it replaces the host Python autostart script, its user unit and the shell keystroke helper (#237), which the operator otherwise has to keep alive by hand.

**Independent Test**: with two autostart seats on a Linux scratch machine, restart the autostart component and check both reach launched and then enrolled against a stub provider, with the dev-channels prompt confirmed by the launcher.

**Acceptance Scenarios**:

1. **Given** autostart seats on a Linux or macOS machine, **When** the machine boots or the user logs in, **Then** each starts through the same start path as a manual start.
2. **Given** a provider that shows the dev-channels confirmation at startup, **When** the launcher starts the seat, **Then** the launcher confirms it, and no host script is involved.
3. **Given** a Windows machine, **When** the operator adds a seat, **Then** the seat gets its launch line and no autostart entry, and the output says so (Windows autostart is #254).

---

### User Story 4 - Restart and re-enrol through the same flow (Priority: P2)

*Deferred to a later slice on 2026-12-22 (lead ruling m-yoiwkxeln7liathg6ne8opn3ji); kept unchanged below.*

A seat that stopped (machine off, conversation gone, or retired after a long absence) is restarted through the same flow. Its identity, claims and assignments carry over through mission B's resume. When B needs the operator's confirmation (past the resume window), B raises it as the existing join approval intent, and the control suite asks it as a numbered question. A seat whose session was removed or revoked starts a fresh session instead.

**Why this priority**: #231 recorded a 1.5-hour shutdown that ended in a new identity and lost claims.

**Independent Test**: depends on mission B's resume. Stop a seat, run `seat restart`, and check that the same session identity comes back. Then age it past the resume window and check that the restart produces one numbered question whose operator answer completes the resume.

**Acceptance Scenarios**:

1. **Given** an enrolled seat whose session went gone within the resume window, **When** the operator runs `seat restart`, **Then** the seat resumes with the same identity and is launched again.
2. **Given** a seat past the resume window, **When** the operator runs `seat restart`, **Then** one numbered question is pending: mission B's join approval intent. Answering it with the operator command (`project configure --approve-intent`) completes the resume, and no new identity is minted.
4. **Given** a seat whose session was retired by `session remove`, **When** the operator runs `seat restart`, **Then** the seat starts a fresh session through the same start path, and the output says the old identity could not resume.
3. **Given** an existing unseated conversation (an estate seat enrolled before this mission), **When** the operator runs `seat add --conversation <it>`, **Then** it becomes a seat with its identity kept, and can restart through the same flow.

---

### User Story 5 - Answer the operator's questions where the operator is (Priority: P2)

*Deferred to a later slice on 2026-12-22 (lead ruling m-yoiwkxeln7liathg6ne8opn3ji); kept unchanged below.*

Every decision the flow needs from the operator is a numbered question served by the control suite. The operator can answer from the control-suite CLI, and the seat's session shows the same question. When an answer needs operator authority, the session shows the exact operator command and the operator runs it with the `!` prefix.

**Why this priority**: ruling #225 card 2 (2026-12-21). It also covers the step-8 trap in #225, where the printed operator command failed because the operator credential lives elsewhere.

**Independent Test**: create a pending question; list it from the CLI and from the seat's session; answer it from one side and check that the other side shows it answered. Check that a session credential cannot answer an operator-authority question.

**Acceptance Scenarios**:

1. **Given** a pending question, **When** the operator lists questions from the CLI, **Then** it shows numbered choices, the authority each choice needs, and the exact command for each.
2. **Given** the same question, **When** the seat's session shows it, **Then** it carries the same numbers and the exact operator command for operator-authority choices.
3. **Given** a session credential, **When** it tries to answer an operator-authority question, **Then** it is refused with a catalogued code.
4. **Given** an operator command printed by the flow, **When** it fails for want of the operator credential, **Then** the refusal names how to select the operator credential.

---

### User Story 6 - Launch print and project repos follow the seat record (Priority: P3)

`launch print` treats a seat's recorded workspace as authoritative. Project instructions list the project's repos with pointers to each repo's AGENTS.md and charter, and `seat add` takes the default workspace from that list.

**Why this priority**: #238 and the #232 decision. Both close gaps that would otherwise let a seat start in the wrong place or carry copied repo facts.

**Independent Test**: run `launch print --workspace <other>` for a seated conversation and expect `workspace_mismatch`. Publish instructions from a hand-written file with a repo list and no spec-kitty export, and check the list is readable.

**Acceptance Scenarios**:

1. **Given** a seat with a recorded workspace, **When** `launch print` gets an explicit `--workspace` that differs, **Then** it refuses with `workspace_mismatch`.
2. **Given** the same seat with no `--workspace`, **When** `launch print` runs, **Then** it uses the seat's workspace.
3. **Given** a hand-written instructions file with a repo list, **When** the operator publishes it, **Then** the repo list (repo, AGENTS.md path, charter path) is stored and readable, and no spec-kitty export was needed.

### Edge Cases

- **Workspace root already holds a directory of the seat's name.** `seat add` refuses with a catalogued code naming the path. It never reuses or overwrites a directory it did not create, unless `--workspace` names it.
- **Clone fails** (network, credentials). `seat add` reports the failure with its next step, and leaves the seat requested with no partial workspace counted as approved.
- **Project lists no repos and no `--workspace` is given.** `seat add` refuses, naming both ways forward.
- **Project lists several repos.** The operator names one with `--repo`. Without it, the command refuses with numbered choices.
- **Seat removed while a question is pending.** The question is closed, not left open.
- **Two answers to the same question** (CLI and session). The first wins. The second gets a refusal naming the answer already given.
- **Machine without tmux.** Autostart is refused for that seat with a clear code; the launch line still works.
- **Mission B's resume not yet available.** `seat restart` is built last and depends on B (FR-008). No interim restart path is built.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | One command adds a seat | As the operator, I want one command, run on the seat's machine with a project and role, that creates the seat record, a conversation id, the workspace, the wake config and (where supported) the autostart entry, records my workspace approval and prints one launch line, retry-safe, so that adding a seat stops being nine manual steps. | High | Open | [build] | no — on a fixture with no seat, the check requires all six effects and one printed line |
| FR-002 | The bus carries the enrol prompt | As the operator, I want a seat started from its record to enrol with nothing pasted: its first attach delivers its instructions and the acknowledgement step over the channel, so that I never write or paste an enrol prompt. | High | Open | [build] | no — the fixture starts a seat with an empty first prompt and requires it to reach enrolled |
| FR-003 | No workspace or approval stop | As the operator, I want a seat started from its record never to stop at a workspace or approval boundary, because `seat add` recorded the approval, so that enrolment does not wait on a second operator step. | High | Open | [build] | no — the same fixture without the recorded approval stops at a workspace boundary today (positive control) |
| FR-007 | Launcher confirms the dev-channels prompt | As the operator, I want the launcher to confirm the provider's dev-channels startup prompt for the seats it starts, so that no keystroke helper script is needed. | Medium | Open | [build] | no — the stub provider blocks on the prompt until it is confirmed |
| FR-011 | `launch print` refuses a mismatched workspace | As the operator, I want `launch print` to treat a seat's recorded workspace as authoritative and refuse an explicit `--workspace` that differs with `workspace_mismatch` (catalogued code, seat-slice vector, freeze row), so that a seat can't be launched in the wrong place (#238). | Medium | Open | [build] | no — a matching `--workspace` on the same fixture succeeds (positive control) |
| FR-012 | Structured repo list in project instructions | As the operator, I want project instructions to carry a list of the project's repos, each with the repo and the paths to its AGENTS.md and charter, authored by hand or from a file without spec-kitty, with the charter export optional and no repo facts copied, so that instructions hold only team-level rules and `seat add` knows which repo to clone (#232). | Medium | Open | [build] | no — the check publishes a hand-written file with no export and reads the list back |

**Amendments, 2026-12-21** (lead rulings on the plan-review report, m-2kmng21i8tyx2piimou66u3u1m; the rows above are kept as first registered):

- **FR-006.** The seat health check lives on the server, not in the autostart component: manager rule `seat_unready` (plan AD-8). FR-006 now reads "… to start every autostart seat on its Linux or macOS machine at boot or login through the same start path, with the seat health check on the server, so that …". FR-005's coverage is unchanged.
- **FR-007.** Applies to seats the launcher starts detached (the `terminal` backend). Attended seats are excluded: the operator is at that terminal and sees the prompt, and the start command prints a reminder line (plan AD-7). The lead records this decision on the decisions page.
- **FR-008, US story 2 scenario 2, SC-004 and the Dependencies line** (Kent's decision, relayed by the lead, 2026-12-21 (m-8ofdavaz5zp03r2ieemhz1ed69)). There is no past-window resume approval. A rule-retired session resumes within 7 days only. Past that, `seat restart` goes through the fresh-enrol path: a new conversation on the same seat, then a new start, and the output says the old identity could not resume. FR-008 serves no past-window confirmation question. Scenario 2 and the Independent Test are read that way: past the window, the restart enrols fresh and asks nothing.
- **FR-008, no work handover** (Kent's decision, relayed by the lead, 2026-12-21, m-w9m545t0rf9knkpwdfwzlaa69r). When a restart records a fresh conversation, the old identity's work is not handed over. Reassigning it is the lead's choice. This mission builds no handover step. Restart's report may list the old identity's open work, read-only, only if that is cheap. User story 4's "claims and assignments carry over" applies to a session that resumes.
- **FR-001, FR-006 and FR-008, start past the resume window** (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4, within Kent's decision that restart asks nothing). `start --seat` and autostart behave like `seat restart` when the seat's session is past the 7-day window: they record a fresh conversation on the same seat, ask nothing, start it, and say the old identity could not resume. A session retired by removal or revocation is still left alone by autostart, with a question.
- **FR-008, resume entry point** (mission B's published plan, m-2vj9lwpfnam4xyj2g85vcpf499). Resume is the existing `agent-bus session join --conversation <C>`; B adds no operation. A session that can't resume is refused `not_member` with `data.reason = "session_retired"` and the exact enrol command.
- **FR-014.** Also covers the channel boundary: seats that poll by hand get their own boundary, and `awaiting_prompt` replaces the placeholder command (lead direction m-5a5jup3wnrmsphmqvnc57cee7x; Directive 6 review #255, finding 11; plan AD-13).

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Steps to add a seat | Adding a seat takes 1 operator command plus at most 1 launch line, against 9 manual steps measured on 2026-12-15. | Usability | High | Open |
| NFR-003 | Lean budget | The plan gives a size estimate in lines for each component and records the host script lines the mission makes deletable (about 1,340 lines of the Python autostart script plus the keystroke helper); the shipped Go additions stay within the plan's estimate plus 20%, or the overrun is recorded with its reason. | Maintainability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Admin settings off everyday surfaces | No admin setting (workspace root, autostart and enrol deadlines, question expiry, the resume window, the claim hold) appears on `/agent-bus`, skill text, an MCP tool or an agent-facing CLI command. They are constants pending #252. Operator commands keep today's credential, shaped so a separate admin credential can be added later without reshaping commands or stores. | Governance | High | Open |
| C-002 | Restart reuses mission B | Restart and re-enrolment reuse mission B's resume. This mission adds no identity, continuity or rejoin path of its own. | Architecture | High | Open |
| C-003 | Everything ships in the Go binary | Every function in this mission ships as part of the Go suite. No host script, host unit or hand-kept file is added or required (#237). | Architecture | High | Open |
| C-004 | Contracts first | Every new or changed surface (commands, codes, store records, local files) has a schema, catalogued codes with next steps, vectors and freeze rows before it is implemented (charter P2, P6). | Governance | High | Open |
| C-005 | No agent self-approval | No path lets an agent submit an answer to an operator-authority question (lead decision Q2). | Security | High | Open |

### Key Entities

- **Seat**: a configured place for an agent in a project with a role on a machine. Holds its workspace, conversation, autostart flag, state and any bound session. Exists today (slice 4b); this mission makes it the record every seat starts from.
- **Seat state**: requested, launched, enrolled (operator names of vacant, starting, ready), plus paused, uncertain, retired.
- **Seat question**: a pending operator decision about a seat, with numbered choices. Each choice names its authority (operator or seat) and its exact command. It is answered once.
- **Workspace**: the directory the seat works in. Either cloned by `seat add` from the project's repo list into the admin-set root, or an existing directory the operator names.
- **Repo pointer**: an entry in project instructions naming a repo and the paths to its AGENTS.md and charter.
- **Autostart entry**: the mark on a seat that the machine's autostart component starts it at boot or login. Linux and macOS only.
- **Launch line**: the one command the operator runs to start a seat by hand.

## Domain Language

| Canonical term | Meaning | Avoid |
|---|---|---|
| operator | the human who runs agents and makes decisions | "admin" for decisions |
| admin | the role that installs, configures and maintains the suite; owns system settings | "operator-configurable" |
| seat | the configured place for an agent; outlives its sessions | "slot", "worker entry" |
| requested / launched / enrolled | operator-facing seat states (vacant / starting / ready) | "pending", "running" |
| resume | mission B's operation that brings back an existing seat's identity | "rejoin" for this mission's flow |
| restart | this mission's operator flow that relaunches a seat, using resume | "re-add" |

## Success Criteria *(mandatory)*

- **SC-001**: The operator adds a seat with 1 command and at most 1 launch line, with no file edited by hand. — [build] · no-op passable: no
- **SC-002**: A seat started from its record reaches enrolled with 0 pasted prompts and 0 workspace or approval stops. — [build] · no-op passable: no

## Deferred to later slices

Moved here on 2026-12-22 by lead ruling m-yoiwkxeln7liathg6ne8opn3ji (Kent's scope reset, 2026-12-22) and m-hyvm4zi38ahwpsn4q97898n8az. The text is unchanged. These belong to later slices (slice 2 is likely restart through mission B) and will be reused by later missions; this mission's acceptance does not require them. FR-004 is partly served already: WP05 serves `session_state` on the seat view. The list and the status page are deferred.

### Deferred functional requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-004 | Seat states the bus can see | As the operator or lead, I want seat status, the seat list and the status page to show requested, launched and enrolled (the operator-facing names of vacant, starting and ready) alongside paused, uncertain and retired, so that I can see where each seat is. | High | Open | [build] | no — the check reads each named state from three seats in three states |
| FR-005 | No alert for a never-launched seat | As the operator, I want the health check to alert only on a launched seat that missed its enrol deadline or an enrolled seat whose session went gone and was not resumed, never on a requested seat, so that alerts mean something is wrong. | High | Open | [build] | no — the same fixture has a launched-and-late seat that must alert (positive control) |
| FR-006 | Go autostart component | As the operator, I want a Go component of the suite, installed through the suite's service adapters, to start every autostart seat on its Linux or macOS machine at boot or login through the same start path, and to own the seat health check, so that the host Python autostart script and its unit can be deleted. | High | Open | [build] | no — the check restarts the component and requires the seats to reach launched |
| FR-008 | Restart through mission B's resume | As the operator, I want `seat restart` to resume an existing seat through mission B's resume entry point (seam agreed with lab-worker-b, m-08e3j00tjzqtnjtpypbjax6glt as corrected by m-f19zd39ku1129o8ikic8tzzhpx) with the same identity; when B needs my confirmation past the resume window, to serve B's join approval intent as a numbered question answered only through `project configure --approve-intent`; and, for a session retired by removal or revocation, to start a fresh session on the same seat, so that a pause never costs the seat its identity, claims or assignments. Built last; depends on mission B. | High | Open | [build] | no — the check compares the session identity before and after the restart |
| FR-009 | Numbered questions served by the control suite | As the operator, I want each pending decision for a seat served as numbered choices, each naming the authority it needs and its exact command, listable from the control-suite CLI and shown in the seat's session, with operator-authority answers only through the operator command, so that I can answer where I am without an agent self-approving. | High | Open | [build] | no — the check requires a session credential to be refused on an operator-authority answer and the operator command to succeed |
| FR-010 | Operator seat list | As the operator, I want to list seats from any machine holding the operator credential, showing state, any pending question and how to reach each seat, so that after a reboot I can see what is up without knowing tmux commands. | Medium | Open | [build] | no — the check lists seats in different states and requires a reach line for each |
| FR-013 | Adopt an existing conversation | As the operator, I want `seat add --conversation <existing>` to make an existing unseated conversation a seat without a new identity, so that today's seats can restart through the same flow. | Medium | Open | [build] | no — the check compares the session identity before and after adoption |
| FR-014 | Skill and docs follow the flow | As the operator, I want the `/agent-bus` skill to present seat questions and drop the hand steps, and the deployment docs to replace RESUME files, launch sheets and hand-kept wake configs with the flow, so that nobody needs the lead's private notes to start an agent. | Medium | Open | [build] | no — a skill-text test asserts the question instructions and the absence of the removed hand steps |

### Deferred non-functional requirement

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-002 | No false alerts across a reboot | Across a reboot test with at least 1 requested (never launched) seat and at least 1 autostart seat, 0 alerts name the requested seat and the autostart seat reaches enrolled within its enrol deadline. | Reliability | High | Open |

### Deferred success criteria

- **SC-003**: Across a reboot, 0 alerts name a seat that was never launched, and every autostart seat on a Linux or macOS machine reaches enrolled with no operator action beyond answering any pending question. — [build] · no-op passable: no
- **SC-004**: A seat restarted within the resume window comes back with the same identity in 100% of test runs. — [build] · no-op passable: no
- **SC-005**: From any machine with the operator credential, the operator can see every seat's state and pending question in 1 command. — [build] · no-op passable: no
- **SC-006**: 0 host scripts or hand-kept files are needed to add, start, restart or see a seat on Linux or macOS. — [build] · no-op passable: no

## Assumptions

- Mission B (lab-worker-b) provides the resume entry point (a widened `session.join` or a separate resume operation; named in B's plan) for gone, away and rule-retired sessions, attended or seated, with the same session id. Past the resume window it raises the existing join approval intent (`awaiting_approval`, refused as `choice_required` with numbered choices), approved by `project configure --approve-intent`. B adds no seat-record fields; away is a session state. Seam: m-08e3j00tjzqtnjtpypbjax6glt, corrected by m-f19zd39ku1129o8ikic8tzzhpx. FR-008 depends on it.
- The existing seat registry, managed start, launch proof and launch-bound readiness (slice 4b and 4e) are the base. This mission builds on them rather than replacing them.
- PR #251 (mission A) lands before implementation. This mission plans against its state: store format 4, advisory acknowledgement, `launch print` workspace resolution (published D101).
- `seat add` runs on the seat's machine with the operator credential available there. Adding a seat remotely comes later (lead decision Q3).
- The workspace root, enrol deadline and question expiry are code constants until #252's admin configuration file exists.

## Out of Scope

- A lead asking for a seat as a bus decision (later; #225).
- Adding a seat from a different machine (later; lead decision Q3).
- Autostart on Windows (#254).
- The admin configuration file and a separate admin credential (#252).
- Resume, the away state and the claim hold themselves (mission B).

## Dependencies

- Mission B (the resume entry point and the past-window join approval intent) for FR-008 and the past-window part of FR-009.
- PR #251 (mission A) merged before implementation.
- Context only: #231, #233, #237, #252, #162 (supervised hosted maintain), #222 (push identity per project).
