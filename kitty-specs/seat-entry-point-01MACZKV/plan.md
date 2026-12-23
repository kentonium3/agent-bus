# Implementation Plan: Seat entry point

**Branch**: `feat/seat-entry-point` (working branch `kitty/mission-seat-entry-point-01MACZKV`) | **Date**: 2026-12-21 (revised the same day after post-plan review rounds 1 and 2) | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-entry-point-01MACZKV/spec.md`

## Summary

Adding a seat takes nine manual steps today, and the functions behind them live in host scripts (#225, #237). The bus already has most of the machinery: a seat registry; a managed start whose attach joins with a launch proof and enrols over the channel with no pasted prompt; launch-bound readiness; and launch deadlines ([research.md](research.md) R-1). This mission connects that machinery into one flow.

The revision after round 1 makes the flow simpler and stronger (research.md R-16). **Every seat, on every OS, starts with the same command, `agent-bus start --seat S`.** The command reserves a launch and writes the launch proof. It then runs the provider in one of two ways:
- detached in tmux, the existing `terminal` backend, on Linux and macOS;
- in the operator's own terminal, a new `attended` backend, on any OS including Windows.

So every seat joins with a launch proof, and no proof-free binding exists. The existing readiness, deadline and process-evidence rules cover both backends.

1. **`seat add`.** One operator command, run on the seat's machine:
   - resolves its inputs, then checkpoints them locally;
   - records the requested seat (conversation, backend, autostart mark, role approval) with no workspace;
   - clones the workspace from the project's repo list, then approves the workspace on the seat;
   - prints one launch line, `agent-bus start --seat S`, rendered for that machine's operator profile (AD-4).
2. **Approval up front.** For roles that need it, the operator's `seat add` is the role approval for that seat's conversations, issued per join as an ordinary governance grant. The workspace approval follows a verified clone (AD-3, AD-4).
3. **Phases.** requested, launched and enrolled are names for vacant, starting and ready (AD-1).
4. **A server alert, `seat_unready`.** It fires for a launch that never enrolled, and for an enrolled seat whose session has gone beyond mission B's away hold (AD-8).
5. **Autostart.** A one-shot unit reconciles and starts the machine's autostart seats from seat state and local process evidence, on Linux and macOS (AD-6). The launcher confirms the dev-channels consent screen for detached seats (AD-7).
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
**Scale/Scope**: about 3,460 non-test Go lines across `storage`, `governance`, `membership`, `manager`, `status`, `install`, `cli`, `launcher`, `service` and `wake`, plus contracts and docs (research.md R-15, revised)

**Implementation host**: Office4 for most work packages (Go 1.27.4, tmux, a live Claude Code). The `attended` backend on Windows needs a Windows check (Office3 has no Go toolchain, so the Windows CI job is the build and test host, plus manual check M2).

**Order with other missions**: PR #251 (mission A) lands first. Mission B's format-5 step and its resume contract must be frozen before the format-6 step. The format step comes before every work package that touches seats or policy, which is most of this mission (review round 1, note 19). Only the contracts, the launcher consent work and the service `Kind` can proceed before B lands.

## Engineering Alignment (decisions)

The lead asked that calls be made here where the record settles them (assignment m-nszg37cmxon7ah3ly5us34azyf). Each decision cites its source. Several were planner's calls. **The lead confirmed AD-2, AD-3, AD-6, AD-7 and AD-8 on 2026-12-21 (m-2kmng21i8tyx2piimou66u3u1m)**:
- **AD-2**, the unified start with an `attended` backend;
- **AD-3**, approval recorded at `seat add`;
- **AD-6**, the one-shot reconciling autostart;
- **AD-8**, the health check on the server.

The spec carries dated amendments for both changes: FR-006 for AD-8, and FR-007 for AD-7, which excludes attended seats.

- **AD-1 Phases are names (R-3).**
  - `seat.status`, the menu read and the status page add a derived `phase`: requested = `vacant`, launched = `starting`, enrolled = `ready`; `paused`, `uncertain` and `retired` keep their names.
  - The stored `state` and its transitions are unchanged.
  - `seat list --all` includes retired seats.
  - Source: FR-004; charter P4.
- **AD-2 One start command, two backends (R-4, R-16; round 2 B2, B3). Planner's call.**
  - The seat's existing `backend` enum (`terminal` | `hosted`, `docs/design/slice-1-contracts/schemas/common.schema.json:135`) gains `attended`.
  - **`agent-bus start --seat S` is the launch line for every seat.** With no `--new` or `--resume`, it decides the mode itself (round 2, B3), with the same decision function `autostart run` uses (AD-6):
    - never-joined conversation: new;
    - resumable session: resume;
    - session past the 7-day window: a fresh conversation recorded on the same seat, then new, with output saying the old identity could not resume (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4);
    - a live local process for the current launch: no launch, exit 0 with `already_running` and the exact reach command;
    - anything else: a typed refusal or a seat question.

    Explicit `--new` or `--resume` is still accepted and checked against that decision.
  - **Attended foreground protocol** (round 2, B2). The existing `Child` seam stays for the terminal backend only. It is JSON over stdin/stdout with a 45 s limit and the launch lock held across the call (`internal/launcher/child.go:59`, `internal/cli/seat_attempt.go:286`). The attended path is a separate launcher function, `Foreground`:
    1. Under the launch lock, as today: reserve, write the proof and private MCP config, and write the dispatch journal entry `outstanding`. Release the lock.
    2. Spawn the provider with the terminal's own handles inherited: stdin, stdout and stderr, or the Windows console. There is no control data on those streams.
    3. On successful spawn, write the journal entry `completed` with the provider's process id, its start time and the boot id. This is durable evidence that can be probed and stopped without the launcher.
    4. Wait for the provider. On a known exit, report `process: absent` with dispatch `completed` and `stop: true`, pinned to the launch id and epoch. This is the existing explicit-stop path (`internal/membership/seat_evidence.go:86`), so the seat returns to requested at once, even with a current lease.
    5. If the launcher itself is killed, the provider keeps running. The journal still identifies it, and the next `start`, `seat list` or `autostart run` probes it.
  - **Output and terminal** (round 3, B3). The provider owns the inherited stdout, so attended `start` refuses before any reservation in two cases:
    - **`--json`:** refused with `usage_invalid`, as a JSON refusal whose next step is the exact plain command;
    - **no interactive terminal on stdin and stdout:** refused with `unsupported` (reason `terminal_required`), naming the same command to run in a terminal.

    The plain output is the reservation line and the consent reminder before hand-over, and one result line after the provider exits.
  - **Evidence rules.** Process evidence identifies the **provider**, not the launcher, by the journal's process id plus start time plus boot id. Terminal journals gain the boot id too. On Windows the probe is `OpenProcess` plus `GetProcessTimes` creation time, the boot id is boot time derived from `GetTickCount64` (through `syscall`, standard library only), and stop is `TerminateProcess` on that verified process. Together they make the identity exact, so a reused process id or a different boot reads as `absent`. A failed probe reads as `unknown`. Unknown evidence never releases a launch; it raises a seat question with the exact inspection command.
  - **Windows.** Launcher trust checks use the existing owner-only primitives (`internal/platform/owner_windows.go:67`, `atomic_windows.go:16`) instead of the Unix owner check (`internal/launcher/owner_other.go:7`). Provider lookup and environment building get Windows forms (`child.go:141`, `backend.go:184`).
  - **Where the files live.** Launch material stays where it is today: the proof and MCP config under the profile's config directory (`internal/cli/launch_child.go:85`, `internal/cli/join.go:82`), the journal under state.
  - **Choosing the backend.** `seat add` chooses `terminal` when the machine supports tmux dispatch, otherwise `attended`. `--attended` forces attended.
  - **Effect.** Every join is launch-bound. It bypasses workspace resolution (`internal/membership/join.go:318`) and gets launch-bound readiness, challenge and reconnect handling (`internal/wake/supervisor.go:187`, `internal/membership/seat_join.go:260`), plus the policy join deadline (`internal/membership/seat_start.go:132`).
  - Source: FR-001, FR-002; lead decision Q1; review round 1, blocker 3; round 2, blockers 2 and 3.
- **AD-3 Approval recorded at `seat add`, issued as a real grant (round 1 blocker 1; round 2 B1). Planner's call.**
  - **Workspace approval.** The operator's `seat add` is the workspace approval. A launch-bound join never reaches the workspace boundary.
  - **Role approval: recording it.** For a role whose policy requires approval, the operator's `seat.configure` records `role_approval: {by: <operator credential id>, at}` on the seat. `start --new` stops refusing such roles when the seat carries it (`internal/membership/seat_start.go:91`).
  - **Role approval: issuing the grant.**
    1. The approval reference keeps its existing shape (`p-…`, `internal/membership/shapes.go:88`), so the grant checks at join, poll and acknowledgement work unchanged (`intents.go:207`, `core/types.go:41`, `acknowledge.go:213`).
    2. When a launch-bound join is admitted for a seat with `role_approval`, membership calls a new governance operation, `IssueSeatGrant`. Governance writes an approved, intent-bound grant record for that project and role. Its top-level `approved_by` is the operator credential id that wrote the seat's `role_approval` (the existing shape, `internal/governance/shapes.go:155`), and `basis: {seat, launch_id, approved_at}`. Governance remains the one writer of grants.
    3. Before issuing, governance checks the current seat, its project and role, the reservation's launch id and conversation, and the seat's `role_approval`.
    4. The join stores the returned `p-…` reference, and acknowledgement consumes the grant as it consumes any other.
  - **Limits.**
    - **Seat-scoped.** The standing approval covers only new joins and in-window resumes for that seat's own conversation.
    - **No past-window resume exists** (Kent's decision, relayed by the lead, 2026-12-21 (m-8ofdavaz5zp03r2ieemhz1ed69)). Past the 7-day window the seat enrols fresh (AD-10), and the grant covers that new conversation as it covers any new join for the seat.
    - **Cleared** when the seat's project or role changes.
  - The join-intent store schema (`schemas/store/membership-join_intents.schema.json:128`) is unchanged. The grant store schema gains `basis`.
  - Source: FR-003; round 1, blocker 1; round 2, blocker 1.
- **AD-4 `seat add` (R-7; round 2 B4–B6).** Client-side orchestration in `internal/install`, on the seat's machine, with the operator credential:

  `seat add --project P --role R [--seat S] [--repo owner/name | --workspace DIR] [--attended] [--no-autostart] [--conversation C]`

  1. **Resolve before freezing** (round 2, B5). With no effects yet, the command:
     - resolves the seat id (default `<project>-<role>-<machine>`);
     - reads the project's repos (refusing `choice_required` with numbered choices, or `repo_unknown`);
     - checks the target directory (`workspace_exists`);
     - checks for a separate launch account (`unsupported`, next step `--workspace`).

     A refusal here writes nothing, so the prescribed retry with `--repo` or `--workspace` is a fresh run.
  2. **Checkpoint.** Once every input is resolved, it takes an exclusive local lock `<client state>/seats/<S>/provision.lock` and writes `provision.json`, holding the resolved recipe, the bus origin, the minted conversation and two retry keys.
     - An identical re-run resumes from the checkpoint.
     - A different recipe for the same seat refuses `state_conflict`, naming the checkpoint and the exact command to discard it (`seat add --seat S --discard`). The discard is allowed only while the seat is requested and was never launched.
  3. **Requested seat first** (round 2, B6; spec.md:153). The command runs `seat.configure` (retry key 1) with the project, role, machine, backend, conversation, autostart and role approval, and **no workspace**. The seat is now requested, with nothing approved for a workspace.
  4. **Clone** (round 2, B5).
     - It creates an owned staging parent, `<seats root>/<project>/.<S>.staging/`, holding a marker file. It clones into an empty child directory, `repo/`, verifies the clone (`git rev-parse HEAD`, the remote URL), writes `.agent-bus-seat` into the verified child, then atomically renames it to `<seats root>/<project>/<S>` (round 3, note 6). Under the provisioning lock, a run with a checkpoint revalidates from the checkpoint, accepting a final directory that carries this seat's marker. Path validation for a new directory applies only to a run without a checkpoint.
     - An incomplete owned staging directory is deleted and re-cloned. Git can't resume a clone.
     - A failed clone leaves the seat requested with no workspace, and reports the next step.
  5. **Approve the workspace.** It runs `seat.configure` (retry key 2) with the workspace. Filling an absent workspace is already allowed (`internal/membership/seats.go:160-165`).
  6. **Output.** It prints one launch line: `agent-bus start --seat <S>`, run on `<machine>`, with the profile prefix when the operator profile isn't the default (AD-9). Under `--json` this is `data.launch_line` and `data.machine`.
  - **Conversation uniqueness** (round 2, B4).
    - Inside the membership transaction, `seat.configure` refuses `state_conflict` when a `conversation_ref` is already recorded on another non-retired seat or held by an outstanding reservation.
    - A session that already exists for it is allowed only for adoption.
    - The reservation write rechecks the same conditions.
    - `--new` against a conversation that has joined refuses `state_conflict`, with next step `start --seat S` (mode decided). It never mints a replacement.
  - **Adoption** (`--conversation C`, FR-013; round 2, B3) records that conversation on an `attended` seat, and the seat stays requested. Then `start --seat S` decides the mode from the session's state:
    - away, gone or rule-retired: resume through mission B;
    - live (`idle` or `working`): refuse `session_live`, with the next step to close that provider. The session goes `away` when its lease lapses, and `start --seat S` then resumes it, so two providers never share the conversation.
    - The invoking profile must hold that session's credential, or the command refuses `credential_missing` and names the profile.
  - **Constants** (C-001): the seats root and the clone settings.
  - Source: FR-001, FR-013; lead decisions Q3 and Q4; round 2, blockers 4–6.
- **AD-5 Store format 6.**
  - **Seat records gain:** `autostart`, `role_approval`, and `operator_profile` (a non-secret profile path used only to render commands, or null for the default profile). `backend` may be `attended`. `conversation_ref` may be set before any binding, and new starts use it (AD-10).
  - **Policy documents** may carry `repos`.
  - **The step from 5 to 6** fills existing seats with `autostart: false`, `role_approval: null`, `operator_profile: null`. It takes a format-5 snapshot. Its vectors: migrate, strict reopen, seat status, snapshot restore, and a corrupt-record negative.
  - **Numbering.** Format 5 belongs to mission B (m-mdqc074flwnearqyq67nxrd3j3). If B needs no step, this step is 4 to 5.
  - Source: contract standard 9.15; charter P15.
- **AD-6 Autostart: a one-shot reconciling unit (R-9; round 1 blockers 11–12; round 2 B7). Planner's call.**
  - **Service kind.** `internal/service` gains a closed `Kind` (`controller` | `autostart`). Names, argv, ownership comparison, records and installer steps become kind-aware. Controller names are unchanged.
  - **`autostart enable`** registers:
    - a systemd user unit with `Type=oneshot`, `RemainAfterExit=yes` and `KillMode=process`; it needs user lingering, which the command checks and names;
    - a launchd agent with `RunAtLoad` and `AbandonProcessGroup`.

    `autostart disable` removes the unit and leaves running seats alone. On Windows both refuse `unsupported`, naming #254.
  - **`autostart run`** waits for the bus endpoint for up to a constant (5 minutes, at 5 s intervals), so a controller that starts later isn't missed. Then, for each autostart seat on this machine, it applies the shared start decision (AD-2). The decision reads the seat state, the hold, the lease, the dispatch journal (with its boot id) and the local process probe:

    | Seat condition | Action |
    |---|---|
    | Held (`hold` true, in any state; `pauseSeat` can leave a held seat `starting` or `uncertain`) | leave |
    | `vacant`, conversation never joined | start new |
    | `vacant`, its session away, gone or rule-retired within the window | resume |
    | `vacant`, its session past the 7-day window | record a fresh conversation on the same seat, start new, and report that the old identity could not resume (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4) |
    | `starting`, `ready` or `uncertain`, process alive | leave |
    | `starting`, `ready` or `uncertain`; journal dispatch `completed` with an earlier boot id, or the same boot id and the process absent | report `absent` plus `completed` with `stop: true`, pinned to the launch and epoch (the explicit-stop path, so a current lease doesn't block it); then reread the seat and apply this table again, so a never-joined conversation starts new and an eligible session resumes (round 3, B1) |
    | Process evidence `unknown`, or dispatch `outstanding` or `unknown` (missing or corrupt journal, launcher crash) | leave; the seat's `late_launch` or `session_lost` question names the exact inspection command |
    | Session retired by removal or revocation | leave; the `session_lost` question asks the operator (AD-10) |
    *Amendment (lead ruling, 2026-12-22, m-rmfn07trkg87jtos3naq4np1sl):* the `stop: true` report in the row above is sent only when the seat's bound session is not live. With a live bound session, start sends no stop and refuses with the seat-status command. Reason: the frozen terminal probe reads a missing tmux socket as `absent`, so an explicit stop could end a live provider's lease (WP04 round-6 Codex finding). The explicit-stop exit path in the attended launcher (vector entry-attended `exit`) is unchanged.

    A different boot id is local proof that the process died (round 2, B7). The boot id is `/proc/sys/kernel/random/boot_id` on Linux and `kern.boottime` on macOS.
  - **Exit.** `autostart run` dispatches without waiting for readiness; the server's deadline and `seat_unready` cover a seat that never enrols. Then it exits.
  - **Separation from the controller.** The unit uses client calls only. It never takes the controller's store lock, run record or `WaitReady` (`internal/service/wait.go:100`).
  - Source: FR-006; #237.
- **AD-7 Consent confirmation (R-10, round 1 note 18).**
  - After `Terminal.Start`, the tmux backend polls `capture-pane` on the exact target for a bounded time. It looks for the consent screen in the **current visible pane**, not in scrollback. It sends the confirming keys once with `send-keys`, records `consent: confirmed` in the dispatch journal, and checks that the screen has gone.
  - The screen text and keys are pinned from the real exchange: the first task reads the Office4 host helper and checks it against the supported Claude Code version (manual check M3).
  - The fake provider gains a mode that prints the screen and waits for the keys. Tests cover a stale-screen negative and a no-screen negative.
  - **Attended backend: excluded from FR-007** (round 2, B8; lead ruling 2026-12-21, m-2kmng21i8tyx2piimou66u3u1m; spec amendment). The provider owns the operator's terminal handles (AD-2), so the launcher can't read or type into the screen. The operator is at that terminal, and before handing over, the start command prints one line: "confirm the dev-channels prompt if the provider shows it".
  - If the exchange cannot be verified, FR-007 is reported as deferred, not done.
  - The journal's `consent` value (`confirmed` | `not_seen`) feeds the `late_launch` question (AD-9).
  - Source: FR-007.
- **AD-8 Seat alert on the server (R-8, round 1 blocker 13). Planner's call; amends FR-006 only.**
  - **The rule.** A manager alert rule, `seat_unready`, fires once per launch on either of these:
    - **A launch that never enrolled.** `starting` → `uncertain` on its join deadline.
    - **An enrolled seat whose absence is exhausted.** The seat is bound and not held, and its session leaves mission B's `away` hold for `gone` or rule retirement. A normal lapse (`away`) and a closed lid don't alert.
  - **Never alerts.** A requested seat has no launch, so it can't fire.
  - **Routing.** Alerts go to the project lead like existing alerts. Main's alert contract (`docs/design/slice-1-contracts/schemas/events/alert.schema.json`) is already conditional, with delivery, commitment and project scopes (delivery is conditional at `:70`). This mission adds a seat branch and keeps the others.
  - **Three subjects, not duplicates** (round 3, note 7). Session absence is mission B's `away` (`internal/membership/expiry.go:69` still ends a lease as `gone`). Commitment pause is #243's absence ladder (`internal/manager/lifecycle.go:196`, `ladder.go:56`). Seat readiness is this mission. C adds no commitment clock, and alerts about different subjects may both fire.
  - **Autostart.** The autostart component holds no health logic.
  - **Spec wording.** FR-005's coverage is kept in full. FR-006 is amended to put the health check on the server (lead ruling 2026-12-21, m-2kmng21i8tyx2piimou66u3u1m; spec.md amendments).
  - **Before mission B.** A lapse goes straight to `gone`, so the second trigger would fire on a closed lid. This work package therefore lands after B (it depends on the format step anyway).
- **AD-9 Questions, rendering and the seat list (R-11; round 1 blockers 9–10, notes 15 and 20).**
  - **What `seat questions` derives** (operator; a session may read its own seat), from records membership owns:
    - **`approval` and `workspace`.** A join intent for the seat's conversation in `awaiting_approval` or `choosing_workspace`. There is no past-window resume approval (seam change, 2026-12-21).
    - **`late_launch`.** A seat `uncertain` after a missed join deadline. The prompt states the observed cause from the journal and probe: consent confirmed, consent not seen, process absent, or cause unknown. It never guesses that a consent screen exists (round 2, Directive 6 note). Choices:
      - inspect (navigation, not an answer), by backend (round 3, note 5): for `terminal`, the exact `seat attach` command on its machine; for `attended`, "look at the terminal running `agent-bus start --seat S` on <machine>", plus the pinned `session stop` if that terminal is gone;
      - restart;
      - stop.
    - **`session_lost`.** A seat `uncertain` whose session is away, gone or retired, or a seat whose session was removed. Choices: restart (resume, or a fresh conversation after removal); or stop.
  - **Pinned commands.** Every mutating choice carries the expected launch id and hold epoch (`--launch L --epoch E`). The target operation refuses `state_conflict` when the current launch or epoch differs, so an old "stop" can't affect a newer launch. `session stop`, `start --resume` and `seat restart` gain these optional pins. An idempotent approval may still answer `unchanged`, as `project configure` does today (`internal/governance/project.go:76`).
  - **Rendering for the operator** (Directive 6; #225 step 8). Every operator choice and every printed operator command is rendered with the profile that holds the operator credential on that machine:
    - the seat's `operator_profile`, recorded by `seat add`, gives the exact prefix: `XDG_CONFIG_HOME=… XDG_STATE_HOME=…` on POSIX, `$env:XDG_CONFIG_HOME='…'; $env:XDG_STATE_HOME='…';` in PowerShell, or nothing for the default profile;
    - **Rendered on the server** (round 3, B2). The seat's own session can read its seat, so its wake notifications carry the operator command fully prefixed with the seat's `operator_profile` in the seat machine's shell form. Nothing is bare. The question contract carries `runs_on` (machine), `shell` and `profile_prefix` for each command.
    - `credential_missing` on an operator operation gains the exact next step, naming the profile it looked in. Inside a seat's launch profile, the client reads its own seat's `operator_profile` with the seat session credential (no operator credential needed), then names the prefixed command. Elsewhere it names the searched profile only. The provisioning checkpoint is not used for discovery.

    **Execution context** (round 2 note). Every command a question or list row carries is labelled with where it runs:
    - **on the seat's machine:** start, attach, restart and stop with local evidence. These are rendered in that machine's shell form (POSIX for Linux and macOS, PowerShell for Windows) with the recorded profile.
    - **from any operator machine:** `seat list` and `seat questions`. These render each operator choice in two forms: the seat-machine form, as above, and the local form, prefixed with the profile the local client just authenticated with. Neither is bare.

    No one reconstructs environment variables.
  - **Formatting and envelope (lead direction, 2026-12-21, m-5a5jup3wnrmsphmqvnc57cee7x).**
    - Questions use #256's menu formatter for choices (labels, numbers, approvers), so the enrolment menu and seat questions read the same.
    - Where a question surfaces as a warning on another command's envelope, it uses #257's envelope `command` field.
    - #256 and #257 are therefore dependencies of IC-09.
  - **In the seat's session.** `attach` relays questions read-only, through two paths:
    - **Before enrolment:** from the pending-join response, whose choices already ride the `choice_required` refusal. Today the supervisor's `awaiting_approval` branch emits nothing (`internal/wake/supervisor.go:499`); it will emit them.
    - **After enrolment:** from `seat questions` on its own seat.

    Operator choices show the rendered command and "the operator runs this with `!`". The `!` text is not an authorization mechanism. Authority stays with the target operation (C-005). There is no MCP tool or other answer path.
  - **`seat list`** (operator) extends the menu read with `--all`. Each row shows the phase, the bound session's state (including `away`), the number of pending questions and an exact reach line for that machine:
    - `terminal` backend: `agent-bus seat attach --seat <S>`, a new local wrapper over the existing `launch-child --attach`;
    - `attended` backend: the reach line comes from the condition (round 2, B3). For a live process it names the machine and says the provider is in a terminal there, with no command, since a foreground terminal can't be attached from elsewhere. Otherwise it is `agent-bus start --seat <S>` on that machine, which decides the mode itself.

    The status page gains the same table.
  - Source: FR-009, FR-010; lead decision Q2; ruling #225 card 2.
- **AD-10 Restart through mission B (R-14). Built after B.**
  - **New starts use the recorded conversation** (round 1, blocker 5). `start --new` on a seat whose recorded `conversation_ref` has never joined uses it, instead of minting one (`internal/membership/seat_start.go:128`). Binding no longer overwrites it.
  - **`start --resume`** (`resumeSeat`, `internal/membership/seat_join.go:18`) accepts a seat whose recorded conversation has a session that mission B's resume entry point accepts: away, gone, or rule-retired within the 7-day window. That replaces today's "prior launch-bound joined intent" guard. **Past the window there is no approval question** (Kent's decision, relayed by the lead, 2026-12-21 (m-8ofdavaz5zp03r2ieemhz1ed69)): the session can't resume, and the shared mode decision treats the seat as needing a fresh enrolment.
  - **`seat restart --seat S [--launch L --epoch E]`** is `start --resume`. For a session retired by removal or revocation, or one past the resume window, it records a fresh conversation on the same seat (`seat.configure`) and runs `start --new`. The output says the old identity could not resume.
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
- **AD-13 Channel boundary, skill and docs (lead direction, 2026-12-21, m-5a5jup3wnrmsphmqvnc57cee7x; Directive 6 review #255, finding 11).**
  - **Channel boundary.** `enroll advance` and attach (the placeholder at `internal/cli/enroll.go:324`; the real prompt at `internal/wake/confirm.go:111`) stop returning a command containing `<from the prompt>`. Instead:
    - **Seats that poll by hand** (Codex, no wake channel) get a separate terminal boundary that says enrolment is complete and no channel is expected.
    - **Seats with a wake channel** that haven't been prompted yet get `awaiting_prompt`, with no command.
  - **The predicate** (round 3, note 8). The input is the provider recorded on the join:
    - for a launch-bound join, the seat's `provider`;
    - otherwise, the `provider` in the wake configuration passed at enrolment.

    `codex` means "polls by hand", and `claude_code` means "channel". Missing or stale readiness never turns a channel provider into a hand-polling one. Mission A's one-prompt rule (`internal/wake/confirm.go:39`) and its stale-acknowledgement resume (`internal/membership/join.go:552`) are kept.
  - **Not in this mission.**
    - The result of an attach answer is #234's.
    - #197 is recorded as superseded by D102 (one prompt per attach process). Closing it is the lead's call.
  - **Skill text.** The shared skill text says only two things: seat questions arrive in wake notifications, and agents never run operator choices. The "wait, check, answer once more" rule is removed (`shared.md:59`, `claude.md:14`, `codex.md:8`).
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
| Channel boundary | Which boundary a seat gets (polls by hand, awaiting a prompt, or channel confirmed), with no placeholder command (AD-13) | The agent answers a real prompt with one attach |
| Restart | Resumable, or fresh enrolment (past the window, removed or revoked): decided by `resumeSeat` and mission B's entry point, and returned as a result (AD-10) | The operator chooses restart or stop |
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
- **Risks**: the foreground protocol (handles, journal, probes by process id plus start time plus boot id) and its Windows forms (owner-only files, provider lookup). Windows is checked in CI and M2.

### IC-05 — Seat record, approval and recorded conversation
- **Purpose**: a seat started from its record joins with its own conversation and approval, with no workspace or approval stop.
- **Relevant requirements**: FR-003, FR-004, FR-013; C-005
- **Affected surfaces**: `internal/membership/seats.go`, `shapes.go`, `seat_start.go`, `seat_join.go` (conversation uniqueness at reservation), `intents.go`; `internal/governance` (`IssueSeatGrant`, grant `basis`)
- **Sequencing/depends-on**: IC-01, IC-02, IC-04
- **Risks**: the seat grant must stay scoped to the seat's own conversations (AD-3 limits). `acknowledge.go` is left unchanged because the grant is an ordinary one.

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
- **Sequencing/depends-on**: IC-05; mission B for the exhausted-absence trigger; #256 (menu formatter) and #257 (envelope command field)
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
- **Affected surfaces**: `internal/cli/enroll.go`, `internal/wake/attach.go` (channel boundary), `internal/install/skills/agent-bus/*.md`, `docs/deployment.md`, `docs/concepts.md`, `docs/design/state-machines.md`
- **Sequencing/depends-on**: all others
- **Risks**: the reboot check needs a real Linux machine, and the attended check a real Windows machine.
