# Implementation Plan: Seat entry point

**Branch**: `feat/seat-entry-point` (working branch `kitty/mission-seat-entry-point-01MACZKV`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-entry-point-01MACZKV/spec.md`

## Summary

Adding a seat takes nine manual steps today, and the functions behind them live in host scripts (#225, #237). The bus already has most of the machinery: a seat registry, a managed tmux start whose attach joins and enrols with no pasted prompt, and launch-bound readiness and deadlines ([research.md](research.md) R-1). This mission connects that machinery into one flow and closes the gaps around it:

1. **`seat add`.** One operator command, run on the seat's machine, clones the workspace from the project's repo list, records the seat with its conversation, pinned base, workspace and autostart mark, writes the wake config, and prints one launch line (AD-4).
2. **One seat, two launch modes.** Managed seats keep the tmux path (Linux and macOS). Attended seats (any OS, including Windows) bind to their seat by recorded conversation and pinned base, with the workspace the operator approved in `seat add`. Neither mode pastes a prompt or stops for approval (AD-2, AD-3).
3. **Phases.** requested, launched and enrolled are the operator-facing names of vacant, starting and ready (AD-1).
4. **A server alert.** `seat_unready` fires only for a launch that missed its enrol deadline (AD-8).
5. **Autostart.** A one-shot `autostart run` unit starts the machine's autostart seats at boot or login on Linux and macOS, and the launcher confirms the dev-channels consent screen itself (AD-6, AD-7).
6. **Questions and the seat list.** Questions are a derived read over records membership already owns; an answer is the choice's exact command, so authority stays with the target operation. `seat list` shows phase, session state, pending questions and how to reach each seat (AD-9).
7. **Restart.** `seat restart` widens `resumeSeat` onto mission B's resume entry point. It is built last and depends on B (AD-10).
8. **Repos and workspace.** Project policy carries a repo list (AD-11), and `launch print` refuses `workspace_mismatch` (AD-12).
9. **One store-format step** (format 6, after mission B's format 5) carries the new seat and policy fields (AD-5).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12). `git` and `tmux` are invoked as external programs, as the launcher already does for tmux. No new modules.
**Storage**: the bus store (bbolt, `internal/storage`; format 4 after PR #251, 5 after mission B, **6 in this mission**); seat-owned local files (the attended wake config, the workspace marker); service unit files through `internal/service`
**Testing**: `go test ./...`; contract vectors, schemas, catalogue and freeze rows in `docs/design/slice-1-contracts/` and `docs/design/slice-4-contracts/` (seats) and `docs/design/slice-6-contracts/` (service units) (charter P2); migration positive and negative vectors with a tested restore of the format-5 snapshot; the fake provider's `consent_pending` mode; CI on Linux, macOS and Windows; one manual reboot check on a Linux machine (quickstart)
**Target Platform**: the `agent-bus` CLI, controller, wake channel and launcher. Managed seats and autostart run on Linux and macOS; attended seats on Linux, macOS and Windows.
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: `autostart run` starts a machine's seats concurrently (bounded by a constant), so the last seat is not delayed by the readiness wait of the others. No hot paths change.
**Constraints**: contracts first (P2); every new refusal catalogued with a next step (P6); one explicit migration with no dual reader (P15, contract standard 9.15); admin settings are constants that never appear on an everyday surface (C-001, #252); nothing on the host outside the Go binary (C-003, #237)
**Scale/Scope**: about 2,030 non-test Go lines across `storage`, `governance`, `membership`, `manager`, `status`, `install`, `cli`, `launcher`, `service` and `wake`, plus contracts and docs (research.md R-15)

**Implementation host**: Office4 (Go 1.27.4, tmux, a live Claude Code for the consent screen). This plan was written on Office3, which has no Go toolchain.

**Order with other missions**: PR #251 (mission A) lands first. Mission B lands before the work packages that need it: the format-6 step builds on B's format 5, and restart needs B's resume entry point. Everything else is independent of B and can proceed in parallel with it.

## Engineering Alignment (decisions)

The lead asked that calls be made here where the record settles them (assignment m-nszg37cmxon7ah3ly5us34azyf). Each decision cites its source. **AD-3, AD-6 and AD-8 are planner's calls that the lead confirms or amends at the plan-review report; AD-8 also amends the wording of FR-005 and FR-006.**

- **AD-1 Phases are names (R-3).**
  - `seat.status`, the menu read and the status page add a derived `phase` member: requested for `vacant`, launched for `starting`, enrolled for `ready`; `paused`, `uncertain` and `retired` keep their names.
  - The stored `state` and its transitions are unchanged.
  - Source: FR-004; charter P4 (one state machine, enforced in one place).
- **AD-2 Launch modes (R-4).**
  - The seat record gains `launch_mode` (`managed` | `attended`).
  - `seat add` chooses managed when the machine supports the tmux backend and the provider; otherwise it chooses attended. `--attended` forces attended.
  - The **launch line** is mode-specific:
    - managed: `agent-bus start --seat <S>`;
    - attended: the provider command that `launch print` builds from the seat's wake config.
  - Source: lead decision Q1 (Windows gets the launch line).
- **AD-3 Attended binding without a launch proof (R-5, R-6). Planner's call, security property named.** `seat add` records `conversation_ref`, the pinned `base` (the base credential id of the local client profile that will run the seat) and the `workspace_ref` of the approved workspace.
  - **Binding.** An ordinary join whose authenticated base and conversation match the seat binds its intent to that seat. Project and role come from the seat, and the workspace and role choices are skipped. The guards: the seat is not retired, not held, and not bound to another live session; and the join's `workspace_ref` equals the seat's, otherwise the join is refused with `workspace_mismatch`.
  - **Readiness.** The server records an attended reservation (no dispatch, process or proof; the existing join deadline), so the seat goes `starting`. The existing readiness rule makes it `ready`, and the deadline rule makes it `uncertain`.
  - **Leaving `uncertain`.** An attended seat goes back to `vacant` when its session leaves or is retired by removal, or on the operator's `seat report` with absent evidence.
  - **Security.** Only an operator-authority write pins the base, so another principal or another machine's profile can't claim the seat. The conversation id is not treated as a secret. Same-UID hostile code stays out of scope (D73, #119). Managed seats keep the stronger launch-proof requirement.
  - Source: FR-002, FR-003; lead decision Q3.
- **AD-4 `seat add` (R-7).**
  - **Where it runs.** Client-side orchestration in `internal/install`, on the seat's machine, with the operator credential: `seat add --project P --role R [--seat S] [--repo owner/name | --workspace DIR] [--attended] [--no-autostart] [--conversation C]`.
  - **Steps**, each idempotent:
    1. Resolve the repo from the project's repo list. With several repos and no `--repo`, refuse `choice_required` with numbered choices. With none and no `--workspace`, refuse `repo_unknown`.
    2. Clone into `<seats root>/<project>/<seat>` and write a marker file naming the seat. A directory without that marker is refused with `workspace_exists`.
    3. `seat.configure` with the new fields, using a retry key derived from the seat id.
    4. Write the attended wake config at a seat-owned path.
    5. Set the autostart mark.
    6. Print the launch line. Under `--json`, the line goes in `data.launch_line`.
  - **Defaults.** The seat id is `<project>-<role>-<machine>-<n>` unless `--seat` is given. A re-run with the same `--seat` completes the same seat (spec US1 scenario 4).
  - **Errors.** A failed clone leaves the seat `vacant`, with no workspace recorded, and names the next step.
  - **Constants.** The seats root, clone depth and deadlines are code constants, never flags (C-001).
  - Source: FR-001; lead decisions Q3 and Q4.
- **AD-5 Store format 6 (one step).** Seat records gain `launch_mode`, `base`, `workspace_ref` and `autostart`, and may carry `conversation_ref` before any binding. Policy documents may carry `repos`.
  - The step from 5 to 6 fills existing seats with `launch_mode: managed`, `base: null`, `workspace_ref: null`, `autostart: false`.
  - It takes a format-5 snapshot. Its vectors run migrate, strict reopen, seat status and snapshot restore to format 5, with a corrupt-record negative.
  - Format 5 belongs to mission B (m-mdqc074flwnearqyq67nxrd3j3). If B needs no step, this step is 4 to 5.
  - Source: contract standard 9.15; charter P15.
- **AD-6 Autostart as a second service kind (R-9). Planner's call.**
  - `internal/service` gains a closed `Kind` (`controller` | `autostart`). Names, argv, ownership comparison, records and installer steps become kind-aware, and existing controller names are unchanged.
  - The autostart unit runs `agent-bus autostart run`, a one-shot job. It lists this machine's autostart seats through the operator menu read, starts each never-joined seat with `--new`, and restarts each seat whose session is away or gone through AD-10, concurrently up to a constant bound. Then it exits.
  - `autostart enable` and `autostart disable` register and remove the unit (systemd user unit; launchd agent). On Windows they refuse with `unsupported`, naming #254.
  - The unit uses client calls only and never takes the controller's store lock.
  - Source: FR-006; #237.
- **AD-7 Consent confirmation (R-10).** After `Terminal.Start`, the tmux backend polls `capture-pane` on the exact target for a bounded time. If it finds the provider's development-channels consent screen, it sends the confirming keys once with `send-keys` and records `consent: confirmed` in the dispatch journal. Otherwise it changes nothing.
  - The screen text and keys are pinned constants. The first task reads them from the Office4 host helper and checks them against the supported Claude Code version.
  - If they cannot be verified, the existing manual consent choice stays the fallback, and that is reported.
  - Source: FR-007.
- **AD-8 Seat alert on the server (R-8). Planner's call; amends FR-005 and FR-006.** A manager rule, `seat_unready`, fires once per launch when a seat goes from `starting` to `uncertain` on its join deadline. It routes to the project lead like existing alerts.
  - A requested seat has no launch, so it can't fire.
  - An enrolled seat whose session lapses is left to mission B's away state and the existing session and work alerts, so a closed lid raises no seat alert.
  - The autostart component holds no health logic.
  - **Spec wording to amend after the lead confirms.** FR-006: "and to own the seat health check" becomes "with the seat health check on the server". FR-005: "or an enrolled seat whose session went gone and was not resumed" is dropped, with the reason recorded.
  - Rationale: one alert source covers both modes and every machine, including machines without autostart.
- **AD-9 Questions and the seat list (R-11).**
  - **`seat questions`** (operator; a session may read its own seat) derives pending questions:
    - a join intent for the seat's conversation in `awaiting_approval`, including mission B's past-window resume approval;
    - an intent in `choosing_workspace`;
    - a seat `uncertain` after a missed join deadline, with these choices: answer the consent prompt in the terminal (the existing attach command), restart, or stop;
    - a seat `uncertain` with its session away or gone, with these choices: restart, or stop.
  - **Question shape.** Each question has a stable id (the intent id, or `<seat>:<launch id>`). Its choices carry `{number, label, command, approver}`, as join-intent choices already do.
  - **Answering.** An answer is running the command. The target operation enforces authority and takes the first answer; a late answer gets its `state_conflict`.
  - **In the seat's session.** `attach` appends the seat's pending questions to its wake notification. For an operator choice, it adds "the operator runs this with `!`". There is no MCP tool or other path for an agent to answer.
  - **`seat list`** (operator) extends the menu read. Each row shows the seat, project, role, machine, phase, the bound session's state (including mission B's `away`), the number of pending questions and a reach line:
    - managed: `agent-bus seat attach --seat <S>` on `<machine>`, a new local wrapper over the existing `launch-child --attach` command;
    - attended: "attended terminal on `<machine>`".
  - **The status page** gains the same table.
  - Source: FR-009, FR-010; lead decision Q2; ruling #225 card 2.
- **AD-10 Restart through mission B (R-14). Built last.**
  - **`seat restart --seat S`:**
    - **Managed:** widened `start --resume`. `resumeSeat` accepts a seat whose bound or recorded conversation has a session that mission B's resume entry point accepts, replacing today's "prior launch-bound joined intent" guard.
    - **Attended:** prints the attended launch line with `--resume`, and attach performs B's resume.
    - **Past the resume window:** B's join approval intent appears as a question (AD-9).
    - **Session retired by removal or revocation:** restart mints a new conversation on the same seat, then starts as for a new seat, and says the old identity could not resume.
  - **`seat add --conversation C` (adoption, FR-013).** Records the existing conversation and its session's base on a new seat. A live or away session in the same project, role and base is bound to the seat in the same write (`vacant` to `ready`). Otherwise the seat waits for that conversation's next join or resume.
  - Mission B owns the session side; C owns `resumeSeat` and its seat guards (m-mdqc074flwnearqyq67nxrd3j3).
  - Source: FR-008, FR-013; C-002.
- **AD-11 Repos in project policy (R-12).** The version-2 export gains an optional, closed, sorted project-level `repos` list: `[{repo, agents_md, charter?}]`.
  - The list enters the project approval digest, not any acknowledgement digest. `governance inspect` returns it.
  - The export format is documented as the hand-written format. No spec-kitty is required, and no repo facts are copied.
  - Source: FR-012; #232 decision.
- **AD-12 `workspace_mismatch` (R-13).** `launch print` looks up the seat even when `--workspace` is given, and refuses a different normalised path with `workspace_mismatch`. The same code is used for the attended join (AD-3). Source: FR-011; #238.
- **AD-13 Skill and docs.**
  - The shared skill text tells agents how seat questions appear and that they never answer operator choices.
  - The deployment guide replaces the hand-kept steps with `seat add`, `seat list`, `seat restart` and `autostart enable`.
  - `docs/design/state-machines.md` gains the attended reservation and the phase names.
  - Source: FR-014.

## Directive 6 split by flow

Added 2026-12-21 under Kent's instruction relayed by the lead (m-q9l8dlvwuskbt61h6t1chrdp3u): kg-automation Directive 6, "Deterministic Detection, AI Interpretation". The bus decides everything checkable mechanically and returns it as state, codes and exact commands. Agents and the operator interpret.

| Flow | Deterministic: the bus owns it (Go, stored state, catalogue codes, exact commands) | Judgment: who owns it |
|---|---|---|
| Add a seat | The repo choice (one repo, or numbered choices when there are several), the seat id, clone, marker check, workspace reference, launch mode, wake config, autostart mark, launch line and every refusal with its next step (AD-4) | The operator: which project, role and repo, and whether the seat runs attended |
| Start and enrol | Dispatch, consent confirmation (AD-7), join and seat match (AD-3), deadline, readiness, phase | The agent: reads its served instructions and acknowledges the shown digest. That command is returned by attach, not composed by the agent. |
| Autostart | Which seats to start and how (new or restart), from seat state (AD-6) | None |
| Health | `seat_unready` from the join deadline (AD-8) | The lead: what to do about the alert. The alert carries the seat's question. |
| Questions | Which questions exist, their choices, approvers and exact commands, derived from records (AD-9). Authority is enforced by the target operation. | The operator picks a choice. The agent only relays the question to the operator and never chooses for them. |
| Restart | Resumable or not, past the window or not, removed or not: decided by `resumeSeat` and mission B's entry point, and returned as a result or a question (AD-10) | The operator: approve a past-window resume, or stop the seat |
| Launch print | The workspace source and `workspace_mismatch` (AD-12) | None |
| Repos | Validation, ordering and the digest split (AD-11) | The operator authors the list |

**What the skill text may say.** It says only that seat questions arrive in the wake notification and that agents never run an operator choice. It carries no rules about states, deadlines or which command comes next: the bus returns those (AD-13).

**Inference this plan removes.** Today the operator or the lead works out the enrol prompt, the workspace approval command and the right credential root from notes (#225 steps 6–8). After this mission the bus returns each of them.

**Nothing already designed leans on agent inference.** The one place an agent shows bus output to a human is the question relay. It copies the returned choices verbatim.

## Charter Check

*GATE: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | Seat binding, phases, questions, alerts, autostart and consent are decided by the system. Agent-facing steps are classified, with their token cost, below. |
| P2 Contracts first | Every new or changed surface is listed in [contracts/contract-deltas.md](contracts/contract-deltas.md), and its schema, catalogue entries, vectors and freeze rows come before or with its code. |
| P3 One writer | Seats, intents and reservations stay owned by membership, policy by governance, alerts by the manager, and units by service. `seat add` writes only through those owners and its own local files. |
| P4 State machines | No new seat states (AD-1). The attended reservation reuses the existing `starting`, `ready` and `uncertain` transitions in one place (AD-3). |
| P5 Idempotent | `seat add` retries with a key derived from the seat id, and every local step checks its marker (AD-4). `autostart run` is safe to rerun: a started seat is not restarted. |
| P6 Honest results | New refusals (`workspace_mismatch`, `workspace_exists`, `repo_unknown`) are catalogued with next steps. Unsupported platforms say `unsupported` and name #254. |
| P7 Nothing hidden | Phase, session state, questions and reach are readable through `seat list`, `seat questions` and the status page. |
| P8 Small surfaces | Questions are a derived read with no new store. Answers are existing commands. Autostart is a one-shot job. |
| P10 Seams | The service `Kind` and the launch mode are closed enumerations with only the implementations this slice needs. |
| P11 Least privilege | Only operator writes pin a seat's base and workspace. Agents can't answer operator choices (C-005). The autostart unit uses the operator credential that already lives on autostart machines today, with no new secret. |
| P12 Few dependencies | Standard library only; `git` and `tmux` run as external programs. |
| P13 One binary | The autostart unit runs the same `agent-bus` binary (C-003). |
| P15, 9.15 | One explicit format step (5 to 6) with a tested restore of the format-5 snapshot. After the first format-6 write, recovery is a forward fix. |
| P16 Deletion | No transitional code. Once the estate cuts over, the mission makes deletable about 1,340 lines of the host Python autostart script, its user unit, the `confirm-dev-channels` helper and the hand-kept seat files. That cutover is an operator task outside this repository (#237). |
| Review rule | The Office4 implementer is Claude. Per-WP review is Codex, cross-vendor. The post-plan review is Codex `gpt-6.1-sol` at top effort, read-only. |
| Lean rule | Rare faults get notes with one-line handling (spec edge cases). Remote add, lead-requested seats and Windows autostart are out of scope. |

## Agent-facing steps and token cost

The estimates cover the agent-visible response and any follow-up call. They are planning estimates for a JSON envelope and a short command; message and instruction text are extra. Binding, phases, alerts, autostart, consent and question derivation are server, launcher or supervisor work: mechanical, zero model tokens.

| Agent-facing step | Classification | Estimated response | Estimated follow-up |
|---|---|---:|---|
| First attach of a seat started from its record: instructions plus the acknowledgement command (existing for managed seats; new for attended seats) | Judgment (read the instructions); the acknowledgement is mechanical | Unchanged: the instruction text plus 60–100 tokens | 1 `governance acknowledge` (50–80); 1 channel confirmation |
| Pending seat questions in a wake notification | Mechanical; the operator reads them | 60–150 tokens per question | 0 for the agent; the operator runs the shown command |
| `session status` or `seat questions` read of its own seat | Mechanical | 80–200 tokens | 0 |
| Operator-choice instruction ("run this with `!`") | Mechanical relay | +20–40 tokens on the notification | 0 |
| Removed today: pasted multi-paragraph enrol prompt and the `enroll advance` boundary loop (workspace, approval) for a seat started from its record | No longer needed | Saves the pasted prompt (~400–800 tokens) and 2–4 boundary round trips (~100–200 tokens each) | Saves the operator-approval detour |

Operator-only commands (`seat add`, `seat list`, `seat questions`, `seat restart`, `seat attach`, `autostart enable`/`disable`) are not agent-facing and carry no MCP tool.

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-entry-point-01MACZKV/
├── spec.md
├── plan.md
├── research.md          # code findings and decisions R-1..R-15
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
├── checklists/requirements.md
└── decisions/
```

### Source Code (repository root)

```
internal/
├── storage/      # format.go, migrate/ (format 5 → 6 step)
├── governance/   # source.go, shapes.go, digest.go (repos), inspect.go
├── membership/   # seats.go, shapes.go, seat_start.go, seat_join.go (resumeSeat), join.go and acknowledge.go (attended seat match only), seat_evidence.go, choices.go, questions.go (new)
├── manager/      # alerts.go (seat_unready)
├── status/       # page.go, controller.go (seat table)
├── install/      # seatadd.go (new), launchprint.go (mismatch), wakeconfig.go, autostart.go (new), controller_service.go, service_steps.go, skills/agent-bus/*.md
├── service/      # unit.go, render.go, name.go, record.go, manager.go, launchd.go, systemd (Kind)
├── cli/          # commands.go, grammar.go, seat.go (list, questions, restart, attach), seat_attempt.go (StartSeat), autostart run
├── launcher/     # backend.go (capture-pane, send-keys), child.go
└── wake/         # supervisor.go or poller.go (questions in notifications)
docs/design/slice-1-contracts/   # catalogue.json, freeze.md, governance export schema, launch.print schema, cli vectors
docs/design/slice-4-contracts/   # seat schemas, seat vectors, store-seat
docs/design/slice-6-contracts/   # service-unit schema, service vectors
docs/                            # deployment.md, concepts.md, design/state-machines.md
```

**Structure Decision**: single Go module; changes stay in the existing packages above. No new package: questions live in membership, and the autostart runner lives in cli behind an injected handler, so no new buildgate edge is needed (survey 2, Q12).

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Contracts
- **Purpose**: every new or changed surface has its schema, catalogue entry, vector and freeze row first.
- **Relevant requirements**: C-004; all FRs
- **Affected surfaces**: `docs/design/slice-1-contracts/`, `slice-4-contracts/`, `slice-6-contracts/`, `internal/contract/codes.go`
- **Sequencing/depends-on**: none
- **Risks**: freeze-row numbers follow whatever main holds at the time, after missions A and B.

### IC-02 — Store format 6
- **Purpose**: carry the new seat and policy fields through one explicit migration with a tested restore.
- **Relevant requirements**: FR-001, FR-012; C-004
- **Affected surfaces**: `internal/storage/format.go`, `internal/storage/migrate/`, seat and policy shapes
- **Sequencing/depends-on**: IC-01; mission B's format-5 step
- **Risks**: B's step must land first; a rebase onto it.

### IC-03 — Repos in project policy
- **Purpose**: project instructions carry repo pointers, authored by hand or from a file.
- **Relevant requirements**: FR-012
- **Affected surfaces**: `internal/governance/source.go`, `shapes.go`, `digest.go`, `inspect.go`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: the repo list must stay out of acknowledgement digests.

### IC-04 — Seat record, attended binding and adoption
- **Purpose**: a seat started from its record binds and enrols in both modes, with no workspace stop, and an existing conversation can be adopted.
- **Relevant requirements**: FR-002, FR-003, FR-004, FR-013; C-005
- **Affected surfaces**: `internal/membership/seats.go`, `shapes.go`, `seat_start.go`, `join.go`, `acknowledge.go`, `seat_evidence.go`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: authority of the proof-free bind (AD-3 security note); `join.go` and `acknowledge.go` are also edited by mission B, so C limits itself to the seat-match branch and rebases on B.

### IC-05 — `seat add` and `launch print`
- **Purpose**: one command creates everything and prints one launch line; `launch print` refuses a mismatched workspace.
- **Relevant requirements**: FR-001, FR-011
- **Affected surfaces**: `internal/install/seatadd.go`, `launchprint.go`, `wakeconfig.go`; `internal/cli` command table
- **Sequencing/depends-on**: IC-03, IC-04
- **Risks**: interrupted provisioning across the filesystem and server; the marker and the retry key make it resumable.

### IC-06 — Consent confirmation
- **Purpose**: the launcher clears the provider's consent screen itself.
- **Relevant requirements**: FR-007
- **Affected surfaces**: `internal/launcher/backend.go`, `child.go`; dispatch journal
- **Sequencing/depends-on**: IC-01
- **Risks**: the screen text and keys must be verified on the real provider; the fallback is the existing manual choice.

### IC-07 — Autostart
- **Purpose**: seats start at boot or login on Linux and macOS through a Go unit.
- **Relevant requirements**: FR-006
- **Affected surfaces**: `internal/service/*` (Kind), `internal/install/autostart.go`, `controller_service.go`, `service_steps.go`; `internal/cli` (`autostart run`, `StartSeat`)
- **Sequencing/depends-on**: IC-04, IC-05, IC-06
- **Risks**: service records and ownership checks were built for one unit kind; existing controller units must be untouched.

### IC-08 — Alert, questions, seat list and status page
- **Purpose**: the bus shows where every seat is, alerts only on a launch that never enrolled, and serves the operator's questions in both places.
- **Relevant requirements**: FR-004, FR-005, FR-009, FR-010
- **Affected surfaces**: `internal/manager/alerts.go`, `internal/membership/questions.go`, `internal/status/page.go`, `internal/cli/seat.go`, `internal/wake/` notification text
- **Sequencing/depends-on**: IC-04
- **Risks**: duplicate questions for one condition (a late launch and the `uncertain` state it causes); the stable ids prevent that.

### IC-09 — Restart through mission B
- **Purpose**: a stopped seat comes back with its identity, or asks the operator.
- **Relevant requirements**: FR-008
- **Affected surfaces**: `internal/membership/seat_join.go` (`resumeSeat`), `internal/cli/seat.go` (`seat restart`)
- **Sequencing/depends-on**: IC-04, IC-08; mission B merged
- **Risks**: B's entry-point name and refusals are provisional until B's plan.

### IC-10 — Skill, docs and acceptance
- **Purpose**: nobody needs private notes to start an agent, and every quickstart row has an owning test.
- **Relevant requirements**: FR-014; NFR-001 to NFR-003; SC-001 to SC-006
- **Affected surfaces**: `internal/install/skills/agent-bus/*.md`, `docs/deployment.md`, `docs/concepts.md`, `docs/design/state-machines.md`
- **Sequencing/depends-on**: all others
- **Risks**: the reboot check needs a real Linux machine.
