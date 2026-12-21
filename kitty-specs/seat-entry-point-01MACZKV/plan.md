# Implementation Plan: Seat entry point

**Branch**: `feat/seat-entry-point` (working branch `kitty/mission-seat-entry-point-01MACZKV`) | **Date**: 2026-12-21 (revised the same day after post-plan review round 1) | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-entry-point-01MACZKV/spec.md`

## Summary

Adding a seat takes nine manual steps today, and the functions behind them live in host scripts (#225, #237). The bus already has most of the machinery: a seat registry; a managed start whose attach joins with a launch proof and enrols over the channel with no pasted prompt; launch-bound readiness; and launch deadlines ([research.md](research.md) R-1). This mission connects that machinery into one flow.

The revision after round 1 makes the flow simpler and stronger (research.md R-16). **Every seat, on every OS, starts with the same command, `agent-bus start --seat S`.** The command reserves a launch and writes the launch proof. It then runs the provider in one of two ways:
- detached in tmux, the existing `terminal` backend, on Linux and macOS;
- in the operator's own terminal, a new `attended` backend, on any OS including Windows.

So every seat joins with a launch proof, and no proof-free binding exists. The existing readiness, deadline and process-evidence rules cover both backends.

1. **`seat add`.** One operator command, run on the seat's machine:
   - checkpoints its inputs locally;
   - clones the workspace from the project's repo list;
   - records the seat with its conversation, backend, autostart mark and the operator's role approval;
   - prints one launch line, `agent-bus start --seat S`, rendered for that machine's operator profile (AD-4).
2. **Approval up front.** The operator's `seat add` is both the workspace approval and, for roles that need it, the role approval for that seat's conversation (AD-3).
3. **Phases.** requested, launched and enrolled are names for vacant, starting and ready (AD-1).
4. **A server alert, `seat_unready`.** It fires for a launch that never enrolled, and for an enrolled seat whose session has gone beyond mission B's away hold (AD-8).
5. **Autostart.** A one-shot unit reconciles and starts the machine's autostart seats from seat state and local process evidence, on Linux and macOS (AD-6). The launcher confirms the dev-channels consent screen (AD-7).
6. **Questions.** Pending questions are derived from records membership already owns. Each choice is an exact, launch-pinned command, rendered with the operator's profile. Questions reach the seat's session before and after enrolment (AD-9).
7. **Restart.** `start --resume` is widened onto mission B's resume entry point (AD-10).
8. **Repos and workspace.** Repo pointers live in project policy and are served at attach (AD-11). `launch print` refuses `workspace_mismatch` (AD-12).
9. **One store-format step** (format 6, after mission B's format 5).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12). `git` and `tmux` run as external programs, as the launcher already does for tmux. No new modules.
**Storage**: the bus store (bbolt, `internal/storage`; format 4 after PR #251, 5 after mission B, **6 in this mission**); seat-owned local files (the provisioning checkpoint, the workspace marker, and launch material as today); service unit files through `internal/service`
**Testing**: `go test ./...`; contract vectors, schemas, catalogue and freeze rows. Seat and store schemas live in `docs/design/slice-1-contracts/` (for example `schemas/store/membership-seats.schema.json`, `schemas/common.schema.json`), the seat slice in `docs/design/slice-4-contracts/`, and service units in `docs/design/slice-6-contracts/` (charter P2). Also: migration vectors with a tested restore of the format-5 snapshot; a fake provider that shows a consent screen and consumes keys; CI on Linux, macOS and Windows; manual checks on Linux, Windows and the real Claude Code consent screen (quickstart).
**Target Platform**: the `agent-bus` CLI, controller, wake channel and launcher. The `terminal` backend and autostart run on Linux and macOS; the `attended` backend runs on Linux, macOS and Windows.
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: `autostart run` dispatches without waiting for readiness, so boot never blocks on one seat. No hot paths change.
**Constraints**: contracts first (P2); every new refusal catalogued with an exact next step (P6, Directive 6); one explicit migration with no dual reader (P15, contract standard 9.15); admin settings are constants that never appear on an everyday surface (C-001, #252); nothing on the host outside the Go binary (C-003, #237)
**Scale/Scope**: about 2,600 non-test Go lines across `storage`, `governance`, `membership`, `manager`, `status`, `install`, `cli`, `launcher`, `service` and `wake`, plus contracts and docs (research.md R-15, revised)

**Implementation host**: Office4 for most work packages (Go 1.27.4, tmux, a live Claude Code). The `attended` backend on Windows needs a Windows check (Office3 has no Go toolchain, so the Windows CI job is the build and test host, plus manual check M2).

**Order with other missions**: PR #251 (mission A) lands first. Mission B's format-5 step and its resume contract must be frozen before the format-6 step. The format step comes before every work package that touches seats or policy, which is most of this mission (review round 1, note 19). Only the contracts, the launcher consent work and the service `Kind` can proceed before B lands.

## Engineering Alignment (decisions)

The lead asked that calls be made here where the record settles them (assignment m-nszg37cmxon7ah3ly5us34azyf). Each decision cites its source. Several are planner's calls that the lead confirms or amends at the plan-review report:
- **AD-2**, the unified start with an `attended` backend;
- **AD-3**, approval recorded at `seat add`;
- **AD-6**, the one-shot reconciling autostart;
- **AD-8**, the health check on the server.

AD-8 also amends one phrase of FR-006.

- **AD-1 Phases are names (R-3).**
  - `seat.status`, the menu read and the status page add a derived `phase`: requested = `vacant`, launched = `starting`, enrolled = `ready`; `paused`, `uncertain` and `retired` keep their names.
  - The stored `state` and its transitions are unchanged.
  - `seat list --all` includes retired seats.
  - Source: FR-004; charter P4.
- **AD-2 One start command, two backends (R-4, R-16). Planner's call.**
  - The seat's existing `backend` enum (`terminal` | `hosted`, `docs/design/slice-1-contracts/schemas/common.schema.json:135`) gains `attended`.
  - `agent-bus start --seat S` is the launch line for every seat. For an `attended` seat it reserves the launch, writes the launch proof and private MCP config as today, then runs the provider **in the invoking terminal**, in the foreground, from the workspace. The attended backend:
    - uses the invoking profile rather than a seat copy, so an adopted conversation's session credential is already there;
    - reports dispatch completed and the process alive while the provider runs;
    - reports the process absent when the provider exits, which moves the seat back to `vacant` through the existing evidence rule.
  - **Choosing the backend.** `seat add` chooses `terminal` when the machine supports tmux dispatch, otherwise `attended`. `--attended` forces attended.
  - **Platform work.** `internal/launcher` and `launch-child` are gated to Linux and macOS today (`internal/launcher/child.go:42`, `backend.go:48`). The attended backend lifts that gate for itself only. On Windows, the private launch files rely on the per-user profile directory's ACL. The same-UID boundary (D73, #119) is unchanged.
  - **Effect.** A seat's join is always launch-bound. It bypasses workspace resolution as today (`internal/membership/join.go:318`). It gets launch-bound readiness, a challenge and reconnect handling as today (`internal/wake/supervisor.go:187`, `internal/membership/seat_join.go:260`), and the policy join deadline (`internal/membership/seat_start.go:132`). That replaces the round-1 design's proof-free bind (round 1, blockers 2–4).
  - Source: FR-001, FR-002; lead decision Q1; round 1, blocker 3.
- **AD-3 Approval recorded at `seat add` (round 1, blocker 1). Planner's call.**
  - **Workspace approval.** The operator's `seat add` is the workspace approval. A launch-bound join never reaches the workspace boundary.
  - **Role approval.** For a role whose policy requires approval, `seat.configure` (operator authority) records `role_approval: {by: "operator", at}` on the seat. Then:
    - `start --new` stops refusing such roles (`internal/membership/seat_start.go:91`) when the seat carries that approval;
    - a launch-bound join for the seat's reserved conversation records its intent's approval as `seat:<id>`, in the same write that admits it, so the grant checks at join and acknowledgement (`internal/membership/intents.go:200`, `internal/membership/acknowledge.go:118`) see an approved intent.
  - The approval covers that seat's conversations only. It is cleared when `seat.configure` changes the seat's project or role. A policy change to the role keeps it, because the operator approved the seat, not a digest. A role without an approval requirement is unaffected.
  - Source: FR-003; round 1, blocker 1.
- **AD-4 `seat add` (R-7).** Client-side orchestration in `internal/install`, on the seat's machine, with the operator credential:

  `seat add --project P --role R [--seat S] [--repo owner/name | --workspace DIR] [--attended] [--no-autostart] [--conversation C]`

  - **Identity first** (round 1, blocker 6). The seat id defaults to `<project>-<role>-<machine>`. A second seat for the same tuple needs `--seat`.
    1. Before any effect, the command writes a local provisioning checkpoint, `<client state>/seats/<S>/provision.json`. It holds the inputs, the minted conversation and the retry key.
    2. A re-run with the same inputs resumes from the checkpoint. A re-run with different inputs refuses `state_conflict` and names the checkpoint.
  - **Workspace.**
    - **One repo:** clone it into a staging directory `<seats root>/<project>/.<S>.partial` that carries a marker. Rename it to `<seats root>/<project>/<S>` on success.
    - **Several repos and no `--repo`:** refuse `choice_required` with numbered choices.
    - **None, and no `--workspace`:** refuse `repo_unknown`.
    - **A foreign target directory:** refuse `workspace_exists`. A partial directory carrying the seat's own marker is resumed.
    - **A separate launch account** (`internal/launcher/child.go:51`): the default clone is refused with `unsupported` and the next step `--workspace` (round 1, blocker 8). The existing start prerequisites check that workspace as today.
  - **Server write.** One `seat.configure` with every field, after the workspace exists, so a failed clone records nothing on the server.
  - **Output.** One launch line: `agent-bus start --seat <S>`, prefixed with the operator profile selection when the operator ran `seat add` outside the default profile (AD-9 rendering). Under `--json` it goes in `data.launch_line`.
  - **Adoption** (`--conversation C`, FR-013): records that conversation on an `attended` seat in the invoking profile. The seat stays requested, and `seat list` shows the conversation's live session state beside it. The next `start --seat S --resume` binds it through mission B's resume (round 1, blocker 7). No direct `vacant`→`ready` jump is made.
  - **Constants** (C-001): the seats root and clone settings.
  - Source: FR-001, FR-013; lead decisions Q3 and Q4.
- **AD-5 Store format 6.**
  - **Seat records gain:** `autostart`, `role_approval`, and `operator_profile` (a non-secret profile path used only to render commands, or null for the default profile). `backend` may be `attended`. `conversation_ref` may be set before any binding, and new starts use it (AD-10).
  - **Policy documents** may carry `repos`.
  - **The step from 5 to 6** fills existing seats with `autostart: false`, `role_approval: null`, `operator_profile: null`. It takes a format-5 snapshot. Its vectors: migrate, strict reopen, seat status, snapshot restore, and a corrupt-record negative.
  - **Numbering.** Format 5 belongs to mission B (m-mdqc074flwnearqyq67nxrd3j3). If B needs no step, this step is 4 to 5.
  - Source: contract standard 9.15; charter P15.
- **AD-6 Autostart: a one-shot reconciling unit (R-9, round 1 blockers 11–12). Planner's call.**
  - **Service kind.** `internal/service` gains a closed `Kind` (`controller` | `autostart`). Names, argv, ownership comparison, records and installer steps become kind-aware, and controller names are unchanged.
  - **`autostart enable`** registers:
    - a systemd user unit with `Type=oneshot`, `RemainAfterExit=yes` and `KillMode=process`, so the tmux servers it dispatches survive the runner's exit and a later stop of the unit; it requires user lingering, which the command checks and names;
    - a launchd agent with `RunAtLoad` and `AbandonProcessGroup`.
  - **`autostart disable`** removes the unit and leaves running seats alone. On Windows both commands refuse with `unsupported`, naming #254.
  - **`autostart run`** reconciles each autostart seat on this machine, using the seat state, the hold, local process evidence (the existing journal and probe, `internal/cli/seat_evidence.go`) and mission B's resume eligibility:

    | Seat condition | Action |
    |---|---|
    | Held (`paused`) | leave |
    | `vacant`, conversation never joined | `start --new` (uses the recorded conversation) |
    | `vacant`, its session away, gone or rule-retired | `start --resume` |
    | `starting`, `ready` or `uncertain`, local process alive | leave |
    | `starting`, `ready` or `uncertain`, local process absent | report the absent evidence (the existing `seat.report`, which moves the seat to `vacant`), then resume as above |
    | Session retired by removal or revocation | leave; the `session_lost` question asks the operator (AD-10) |

    It dispatches without waiting for readiness: the server's deadline and `seat_unready` cover a seat that never enrols. Then it exits.
  - The unit uses client calls only and never takes the controller's store lock. It also never uses the controller's run record or `WaitReady` (`internal/service/wait.go:100`).
  - Source: FR-006; #237.
- **AD-7 Consent confirmation (R-10, round 1 note 18).**
  - After `Terminal.Start`, the tmux backend polls `capture-pane` on the exact target for a bounded time. It looks for the consent screen in the **current visible pane**, not in scrollback. It sends the confirming keys once with `send-keys`, records `consent: confirmed` in the dispatch journal, and checks that the screen has gone.
  - The screen text and keys are pinned from the real exchange: the first task reads the Office4 host helper and checks it against the supported Claude Code version (manual check M3).
  - The fake provider gains a mode that prints the screen and waits for the keys. Tests cover a stale-screen negative and a no-screen negative.
  - In the attended backend the operator is at the terminal, so nothing is automated there.
  - If the exchange cannot be verified, FR-007 is reported as deferred, not done.
  - Source: FR-007.
- **AD-8 Seat alert on the server (R-8, round 1 blocker 13). Planner's call; amends FR-006 only.**
  - **The rule.** A manager alert rule, `seat_unready`, fires once per launch on either of these:
    - **A launch that never enrolled.** `starting` → `uncertain` on its join deadline.
    - **An enrolled seat whose absence is exhausted.** The seat is bound and not held, and its session leaves mission B's `away` hold for `gone` or rule retirement. A normal lapse (`away`) and a closed lid don't alert.
  - **Never alerts.** A requested seat has no launch, so it can't fire.
  - **Routing.** Alerts go to the project lead like existing alerts. The alert schema gains a seat-scoped form, because alerts require delivery ids today (`docs/design/slice-1-contracts/schemas/events/alert.schema.json:17`).
  - **Autostart.** The autostart component holds no health logic.
  - **Spec wording.** FR-005's coverage is kept in full. FR-006's phrase "and to own the seat health check" becomes "with the seat health check on the server", after the lead confirms.
  - **Before mission B.** A lapse goes straight to `gone`, so the second trigger would fire on a closed lid. This work package therefore lands after B (it depends on the format step anyway).
- **AD-9 Questions, rendering and the seat list (R-11; round 1 blockers 9–10, notes 15 and 20).**
  - **What `seat questions` derives** (operator; a session may read its own seat), from records membership owns:
    - **`approval` and `workspace`.** A join intent for the seat's conversation in `awaiting_approval` or `choosing_workspace`. This includes mission B's past-window resume approval.
    - **`late_launch`.** A seat `uncertain` after a missed join deadline. Choices: answer consent in the terminal (navigation, not an answer); restart; or stop.
    - **`session_lost`.** A seat `uncertain` whose session is away, gone or retired, or a seat whose session was removed. Choices: restart (resume, or a fresh conversation after removal); or stop.
  - **Pinned commands.** Every mutating choice carries the expected launch id and hold epoch (`--launch L --epoch E`). The target operation refuses `state_conflict` when the current launch or epoch differs, so an old "stop" can't affect a newer launch. `session stop`, `start --resume` and `seat restart` gain these optional pins. An idempotent approval may still answer `unchanged`, as `project configure` does today (`internal/governance/project.go:76`).
  - **Rendering for the operator** (Directive 6; #225 step 8). Every operator choice and every printed operator command is rendered with the profile that holds the operator credential on that machine:
    - the seat's `operator_profile`, recorded by `seat add`, gives the exact prefix: `XDG_CONFIG_HOME=… XDG_STATE_HOME=…` on POSIX, `$env:XDG_CONFIG_HOME='…'; $env:XDG_STATE_HOME='…';` in PowerShell, or nothing for the default profile;
    - `credential_missing` on an operator operation gains the exact next step, naming the profile it looked in and the profile recorded for the seat.

    No one reconstructs environment variables.
  - **In the seat's session.** `attach` relays questions read-only, through two paths:
    - **Before enrolment:** from the pending-join response, whose choices already ride the `choice_required` refusal. Today the supervisor's `awaiting_approval` branch emits nothing (`internal/wake/supervisor.go:499`); it will emit them.
    - **After enrolment:** from `seat questions` on its own seat.

    Operator choices show the rendered command and "the operator runs this with `!`". The `!` text is not an authorization mechanism. Authority stays with the target operation (C-005). There is no MCP tool or other answer path.
  - **`seat list`** (operator) extends the menu read with `--all`. Each row shows the phase, the bound session's state (including `away`), the number of pending questions and an exact reach line for that machine:
    - `terminal` backend: `agent-bus seat attach --seat <S>`, a new local wrapper over the existing `launch-child --attach`;
    - `attended` backend: `agent-bus start --seat <S> --resume` to run it in a terminal there.

    The status page gains the same table.
  - Source: FR-009, FR-010; lead decision Q2; ruling #225 card 2.
- **AD-10 Restart through mission B (R-14). Built after B.**
  - **New starts use the recorded conversation** (round 1, blocker 5). `start --new` on a seat whose recorded `conversation_ref` has never joined uses it, instead of minting one (`internal/membership/seat_start.go:128`). Binding no longer overwrites it.
  - **`start --resume`** (`resumeSeat`, `internal/membership/seat_join.go:18`) accepts a seat whose recorded conversation has a session that mission B's resume entry point accepts: away, gone, or rule-retired within the window. That replaces today's "prior launch-bound joined intent" guard. Past the window, B's join approval intent appears as an `approval` question.
  - **`seat restart --seat S [--launch L --epoch E]`** is `start --resume`, or, for a session retired by removal or revocation, a fresh conversation on the same seat followed by `start --new`. The output says the old identity could not resume.
  - **Ownership.** Mission B owns the session side; C owns `resumeSeat` and its seat guards (m-mdqc074flwnearqyq67nxrd3j3).
  - Source: FR-008; C-002.
- **AD-11 Repos in project policy (R-12, round 1 note 17).**
  - The version-2 export gains an optional, closed, sorted `repos` list: `[{repo, agents_md, charter?}]`.
  - The list enters the project approval digest, not any acknowledgement digest. `governance inspect` returns it.
  - The attach instructions notification appends the repo pointers after the quoted instructions (`internal/wake/confirm.go:26`), outside the acknowledged text.
  - The export format is documented as the hand-written format. No spec-kitty is required, and no repo facts are copied.
  - Source: FR-012; #232.
- **AD-12 `workspace_mismatch` (R-13).**
  - `launch print` looks up the seat even when `--workspace` is given, and refuses a different normalised path with `workspace_mismatch`.
  - `start --seat` always uses the seat's workspace, so it needs no check.
  - Source: FR-011; #238.
- **AD-13 Skill and docs.**
  - The shared skill text says only two things: seat questions arrive in wake notifications, and agents never run operator choices.
  - The deployment guide replaces the hand-kept steps with `seat add`, `agent-bus start --seat`, `seat list`, `seat restart` and `autostart enable`.
  - `docs/design/state-machines.md` gains the attended backend and the phase names.
  - Source: FR-014.

## Directive 6 split by flow

Added 2026-12-21 under Kent's instruction relayed by the lead (m-q9l8dlvwuskbt61h6t1chrdp3u): kg-automation Directive 6, "Deterministic Detection, AI Interpretation". The bus decides everything checkable mechanically and returns it as state, codes and exact commands. Agents and the operator interpret.

| Flow | Deterministic: the bus owns it (Go, stored state, catalogue codes, exact commands) | Judgment: who owns it |
|---|---|---|
| Add a seat | The checkpoint, seat id, repo choice (numbered choices when there are several), clone, marker, backend, approval record, launch line and the operator-profile rendering of that line; every refusal with its next step (AD-4) | The operator: which project, role and repo, and whether the seat runs attended |
| Start and enrol | Reservation, launch proof, dispatch or foreground run, consent confirmation, launch-bound join, approval from the seat, deadline, readiness, phase (AD-2, AD-3, AD-7) | The agent: reads its served instructions and acknowledges the shown digest with the command attach returns |
| Autostart | The per-seat action from state, hold, local process evidence and resume eligibility (AD-6) | None |
| Health | `seat_unready` from the join deadline or exhausted absence (AD-8) | The lead: what to do about the alert |
| Questions | Which questions exist, their choices, approvers, launch pins and operator-profile rendering (AD-9). Authority is enforced by the target operation. | The operator picks a choice. The agent relays the question verbatim and never chooses. |
| Restart | Resumable or not, past the window or not, removed or not: decided by `resumeSeat` and mission B's entry point, and returned as a result or a question (AD-10) | The operator approves a past-window resume, or stops the seat |
| Launch print | The workspace source and `workspace_mismatch` (AD-12) | None |
| Repos | Validation, ordering, the digest split, serving at attach (AD-11) | The operator authors the list |

**What the skill text may say.** It says only that seat questions arrive in wake notifications and that agents never run operator choices. It carries no rules about states, deadlines, credentials or which command comes next.

**Inference this plan removes.** Today the operator or the lead works out the enrol prompt, the workspace and role approval commands, and the operator credential root from notes (#225 steps 6–8). Round 1, blocker 10 showed the round-1 plan still left the credential root to inference. AD-9's rendering now returns it.

## Charter Check

*GATE: passes. Re-checked after the round-1 revision: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | Binding, approval, phases, questions, alerts, autostart actions, consent and command rendering are decided by the system. Agent-facing steps are classified, with their token cost, below. |
| P2 Contracts first | Every new or changed surface is listed in [contracts/contract-deltas.md](contracts/contract-deltas.md). Its schema, catalogue entries, vectors and freeze rows come before or with its code. |
| P3 One writer | Seats, intents and reservations stay owned by membership, policy by governance, alerts by the manager, and units by service. `seat add` writes only through those owners and its own local files. |
| P4 State machines | No new seat states (AD-1). The attended backend reuses the existing reservation, readiness, deadline and evidence transitions (AD-2). |
| P5 Idempotent | `seat add` checkpoints its identity before any effect and resumes from it (AD-4). `autostart run` acts only on the condition table and is safe to rerun. Question commands are pinned to a launch and epoch (AD-9). |
| P6 Honest results | New refusals (`workspace_mismatch`, `workspace_exists`, `repo_unknown`) are catalogued with exact next steps. `credential_missing` names the profiles. Unsupported platforms say `unsupported` and name #254. FR-007 is reported as deferred if the consent exchange can't be verified. |
| P7 Nothing hidden | Phase, session state, questions and reach are readable through `seat list`, `seat questions` and the status page. |
| P8 Small surfaces | Questions are a derived read with no new store. Answers are existing commands. One start command serves both backends. Autostart is a one-shot job. |
| P10 Seams | The service `Kind` and the seat `backend` are closed enumerations, with only the implementations this slice needs. |
| P11 Least privilege | Every seat joins with a launch proof. Role approval is recorded only by an operator write. Agents can't answer operator choices (C-005). The `operator_profile` is a path, never a secret. The autostart unit uses the operator credential already on autostart machines today. |
| P12 Few dependencies | Standard library only; `git` and `tmux` run as external programs. |
| P13 One binary | The autostart unit and the attended backend run the same `agent-bus` binary (C-003). |
| P15, 9.15 | One explicit format step (5 to 6) with a tested restore of the format-5 snapshot. After the first format-6 write, recovery is a forward fix. |
| P16 Deletion | No transitional code. Once the estate cuts over, the mission makes deletable about 1,340 lines of the host Python autostart script, its user unit, the `confirm-dev-channels` helper and the hand-kept seat files. That cutover is an operator task outside this repository (#237). |
| Review rule | The Office4 implementer is Claude. Per-WP review is Codex, cross-vendor. The post-plan review is Codex `gpt-6.1-sol` at xhigh effort, read-only (rounds recorded in research.md R-16). |
| Lean rule | Rare faults get notes with one-line handling. Remote add, lead-requested seats, Windows autostart and separate-account auto-clone are out of scope. |

## Agent-facing steps and token cost

The estimates cover the agent-visible response and any follow-up call. They are planning estimates for a JSON envelope and a short command; message and instruction text are extra. Binding, approval, phases, alerts, autostart, consent, rendering and question derivation are server, launcher or supervisor work: mechanical, zero model tokens.

| Agent-facing step | Classification | Estimated response | Estimated follow-up |
|---|---|---:|---|
| First attach of a seat started from its record: instructions, repo pointers and the acknowledgement command | Judgment (read the instructions); the acknowledgement is mechanical | The instruction text plus 60–100 tokens, plus 20–40 per repo pointer | 1 `governance acknowledge` (50–80); 1 channel confirmation |
| Pending seat questions in a wake notification, before or after enrolment | Mechanical; the operator reads them | 60–150 tokens per question | 0 for the agent; the operator runs the shown command |
| `session status` or `seat questions` read of its own seat | Mechanical | 80–200 tokens | 0 |
| Removed today: pasted multi-paragraph enrol prompt and the `enroll advance` boundary loop (workspace, approval) | No longer needed | Saves the pasted prompt (~400–800 tokens) and 2–4 boundary round trips (~100–200 tokens each) | Saves the operator-approval detour |

Operator-only commands (`seat add`, `start --seat`, `seat list`, `seat questions`, `seat restart`, `seat attach`, `autostart enable`/`disable`) are not agent-facing and carry no MCP tool.

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-entry-point-01MACZKV/
├── spec.md
├── plan.md
├── research.md          # code findings and decisions R-1..R-16 (R-16: review round 1 dispositions)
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
├── membership/   # seats.go, shapes.go, seat_start.go (approval, recorded conversation), seat_join.go (resumeSeat), seat_evidence.go, intents.go (seat approval), choices.go, questions.go (new)
├── manager/      # alerts.go (seat_unready, seat-scoped alerts)
├── status/       # page.go, controller.go (seat table)
├── install/      # seatadd.go (new), launchprint.go (mismatch), autostart.go (new), controller_service.go, service_steps.go, skills/agent-bus/*.md
├── service/      # unit.go, render.go, name.go, record.go, manager.go, launchd.go (Kind)
├── cli/          # commands.go, grammar.go, seat.go (list, questions, restart, attach), seat_attempt.go (StartSeat, pins), seat_evidence.go, launch_child.go (attended), attempts.go (credential_missing next step), operator-profile rendering
├── launcher/     # backend.go (attended backend; capture-pane, send-keys), child.go (platform gate for attended)
└── wake/         # supervisor.go (pending-join choices; questions; repo pointers), confirm.go
docs/design/slice-1-contracts/   # catalogue.json, freeze.md, common.schema.json (backend, seat_view), store/membership-seats.schema.json, events/alert.schema.json, governance export, launch.print, cli vectors
docs/design/slice-4-contracts/   # seat CLI schemas and vectors, dispatch journal, fake provider modes
docs/design/slice-6-contracts/   # service-unit schema, service vectors
docs/                            # deployment.md, concepts.md, design/state-machines.md
```

**Structure Decision**: single Go module; changes stay in the existing packages above. No new package: questions live in membership, and the autostart runner lives in cli behind an injected handler, so no new buildgate edge is needed (survey 2, Q12). The attended backend lives in `launcher`, behind the existing `Child` seam.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Contracts
- **Purpose**: every new or changed surface has its schema, catalogue entry, vector and freeze row first.
- **Relevant requirements**: C-004; all FRs
- **Affected surfaces**: `docs/design/slice-1-contracts/`, `slice-4-contracts/`, `slice-6-contracts/`, `internal/contract/codes.go`
- **Sequencing/depends-on**: none
- **Risks**: freeze-row numbers follow main after missions A and B.

### IC-02 — Store format 6
- **Purpose**: carry the new seat and policy fields through one explicit migration with a tested restore.
- **Relevant requirements**: FR-001, FR-003, FR-012; C-004
- **Affected surfaces**: `internal/storage/format.go`, `internal/storage/migrate/`, seat and policy shapes
- **Sequencing/depends-on**: IC-01; mission B's format-5 step
- **Risks**: B's step must land first.

### IC-03 — Repos in project policy
- **Purpose**: project instructions carry repo pointers, authored by hand or from a file, and served at attach.
- **Relevant requirements**: FR-012
- **Affected surfaces**: `internal/governance/source.go`, `shapes.go`, `digest.go`, `inspect.go`; `internal/wake/confirm.go`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: the repo list must stay out of acknowledgement digests.

### IC-04 — Attended backend and unified start
- **Purpose**: every seat starts with `agent-bus start --seat S`, with a launch proof, on any OS.
- **Relevant requirements**: FR-001, FR-002, FR-003
- **Affected surfaces**: `internal/launcher/backend.go`, `child.go`; `internal/cli/launch_child.go`, `seat_attempt.go`, `seat_evidence.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: lifting the platform gate for the attended backend on Windows (private files, process evidence); Windows is checked in CI and M2.

### IC-05 — Seat record, approval and recorded conversation
- **Purpose**: a seat started from its record joins with its own conversation and approval, with no workspace or approval stop.
- **Relevant requirements**: FR-003, FR-004, FR-013; C-005
- **Affected surfaces**: `internal/membership/seats.go`, `shapes.go`, `seat_start.go`, `seat_join.go`, `intents.go`, `acknowledge.go` (seat-approval branch only)
- **Sequencing/depends-on**: IC-01, IC-02, IC-04
- **Risks**: `acknowledge.go` is also edited by mission B; C limits itself to the seat-approval branch and rebases on B.

### IC-06 — `seat add` and `launch print`
- **Purpose**: one command creates everything and prints one rendered launch line; `launch print` refuses a mismatched workspace.
- **Relevant requirements**: FR-001, FR-011, FR-013
- **Affected surfaces**: `internal/install/seatadd.go`, `launchprint.go`; operator-profile rendering; `internal/cli` command table
- **Sequencing/depends-on**: IC-03, IC-05
- **Risks**: interrupted provisioning; the checkpoint and staging marker make it resumable.

### IC-07 — Consent confirmation
- **Purpose**: the launcher clears the provider's consent screen in the tmux backend.
- **Relevant requirements**: FR-007
- **Affected surfaces**: `internal/launcher/backend.go`; dispatch journal; fake provider
- **Sequencing/depends-on**: IC-01
- **Risks**: the real exchange must be verified (M3); otherwise FR-007 is deferred.

### IC-08 — Autostart
- **Purpose**: seats are reconciled and started at boot or login on Linux and macOS through a Go unit.
- **Relevant requirements**: FR-006
- **Affected surfaces**: `internal/service/*` (Kind), `internal/install/autostart.go`, `controller_service.go`, `service_steps.go`; `internal/cli` (`autostart run`, `StartSeat`)
- **Sequencing/depends-on**: IC-04, IC-05, IC-06, IC-07
- **Risks**: unit process ownership (survival after the runner exits) needs native checks; existing controller units must be untouched.

### IC-09 — Alert, questions, rendering, seat list and status page
- **Purpose**: the bus shows where every seat is, alerts only when something is wrong, and serves exact, pinned, operator-rendered questions in both places.
- **Relevant requirements**: FR-004, FR-005, FR-009, FR-010
- **Affected surfaces**: `internal/manager/alerts.go`, `internal/membership/questions.go`, `internal/status/page.go`, `internal/cli/seat.go`, `attempts.go`, `internal/wake/supervisor.go`
- **Sequencing/depends-on**: IC-05; mission B for the exhausted-absence trigger
- **Risks**: duplicate questions for one condition; the stable ids and one kind per condition prevent that.

### IC-10 — Restart through mission B
- **Purpose**: a stopped seat comes back with its identity, or asks the operator.
- **Relevant requirements**: FR-008
- **Affected surfaces**: `internal/membership/seat_join.go` (`resumeSeat`), `internal/cli/seat.go` (`seat restart`)
- **Sequencing/depends-on**: IC-05, IC-09; mission B merged
- **Risks**: B's entry-point name and refusals are provisional until B's plan.

### IC-11 — Skill, docs and acceptance
- **Purpose**: nobody needs private notes to start an agent, and every quickstart row has an owning test.
- **Relevant requirements**: FR-014; NFR-001 to NFR-003; SC-001 to SC-006
- **Affected surfaces**: `internal/install/skills/agent-bus/*.md`, `docs/deployment.md`, `docs/concepts.md`, `docs/design/state-machines.md`
- **Sequencing/depends-on**: all others
- **Risks**: the reboot check needs a real Linux machine, and the attended check a real Windows machine.
