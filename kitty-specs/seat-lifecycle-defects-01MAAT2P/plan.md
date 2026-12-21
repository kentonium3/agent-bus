# Implementation Plan: Seat lifecycle defects

**Branch**: `feat/seat-lifecycle-defects` (working branch `kitty/mission-seat-lifecycle-defects-01MAAT2P`) | **Date**: 2026-12-20 (revised the same day after post-plan review round 1) | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-lifecycle-defects-01MAAT2P/spec.md`

## Summary

Four defects can silently cut a seat off from its lead (agent-bus#231 defects 3, 4 and 5; #233 item 2), and the skill text causes false `inactive` alerts. The approach, from [research.md](research.md), revised after the post-plan review (research.md R-10):

1. **Acknowledgement digest without timers.** The digest seats acknowledge drops the `expiry` block. The policy digest the operator approves is unchanged. An explicit store migration (format 3 → 4) marks acknowledgements made under the old formula as stale, and nothing blocks on stale any more.
2. **Acknowledgement becomes advisory.** A stale project acknowledgement gates nothing: not the caller's own writes, not assignment, not continuity rejoin, not program delivery or program-change notices. For program scope, a stale acknowledgement still blocks only publishing into the program and reading its history; it never hides a program message addressed to the seat. Refusals that remain say whose acknowledgement is stale.
3. **The seat is reminded.** The one-time `instruction_changed` notice is unchanged. Each read by a stale session carries an `acknowledgement_stale` warning, and `attach` adds the reminder to the wake notifications it emits.
4. **Terminal attach refusals reach the operator.** `attach` sends a final channel notification with the refusal code, message and next step, and writes the same to stderr.
5. **`launch print` never guesses the workspace.** A bus seat's workspace is authoritative. Otherwise the workspace recorded in the wake config is used. Otherwise the command refuses. The current directory is never used.
6. **One confirm prompt per process.** The channel confirmation is held for the life of the supervisor and never re-prompted while one is outstanding. It is kept separate from the server's launch challenge, which is refreshed after every binding without prompting the operator.
7. **Skill text.** Progress on assigned work is sent with `--relates-to <request>`.
8. **Timers refresh on their own path.** Because timers leave the acknowledgement, heartbeat and rejoin responses carry the current timers, and the wake supervisor applies them (AD-10, added after round 2).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12); no new modules
**Storage**: the bus store (`internal/storage`, current format 3 at `internal/storage/format.go:11`) for acknowledgements and seats; the local wake-config file (`internal/install/wakeconfig.go`)
**Testing**: `go test ./...`; contract vectors, freeze rows and schemas under `docs/design/slice-1-contracts/` (charter P2); migration positive and negative vectors (contract-standard 9.15); CI on Linux, macOS and Windows
**Target Platform**: the `agent-bus` CLI, controller and wake channel on Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no new hot paths; the reminder adds one standing lookup per authenticated read
**Constraints**: contracts first (P2); every refusal and warning catalogued (P6); every persisted change ships with an explicit migration and no dual reader (contract-standard.md:66, :700); no compatibility shims (P15)
**Scale/Scope**: eight concerns across `internal/governance`, `internal/membership`, `internal/messaging`, `internal/roster`, `internal/storage`, `internal/contract`, `internal/cli`, `internal/wake`, `internal/install` and `docs/design/slice-1-contracts`

**Implementation host**: implementation runs on a seat with Go 1.27.4. This plan was written on Office3, which has none; the lead moves implementation to an Office4 worker (option A, 2026-12-20).

## Engineering Alignment (decisions)

The lead asked that calls be made here where the record settles them (assignment m-u3k22afxpjuzo1jo3hxkne65xr). Each decision cites its source. **AD-3 and AD-8 (accepted by the lead 2026-12-20; research.md R-12) were planner's calls that the lead confirms or amends at the plan-review report.**

- **AD-1 Two digests.** The policy digest (`ProjectDigest`, compared with `approved_digest` at `internal/governance/publish.go:89`) is unchanged and still covers `expiry`, so the operator's approval still binds timers. Only the acknowledgement digests (`RoleDigests` and the effective role digest at `internal/governance/source.go:23`, `internal/membership/wiring.go:32`) exclude `expiry`. Source: #231 d3.
- **AD-2 What counts as a timer.** The whole `expiry` object (`internal/core/types.go:69`). Role fields, exceptions and the project stay in. The program directive digest holds no timers and is unchanged. *(Citation correction 2026-12-20: the `Expiry` type is at `internal/core/types.go:77`.)*
- **AD-3 Migration: mark old acknowledgements stale (accepted 2026-12-20, research.md R-12; revised after round 2).** A store step from format 3 to 4 keeps each **project** acknowledgement's old, valid `digest`. An old-formula digest never equals a new-formula one, so standing reads stale through the existing comparison (`internal/membership/wiring.go:41`). The step sets the record's `state` to `stale` and clears `notified_digest`, so the next republish notifies. If the stored shape (`internal/membership/shapes.go:117-119`) does not allow an empty `notified_digest`, the step leaves the field as it is: the digest differs, so the notice deduplication at `internal/membership/standing.go:96` still lets a notice through. Program acknowledgements are untouched. The step is offline, adjacent (`internal/storage/migrate/step.go:43`), idempotent, and pinned by migrate → strict reopen → roster → snapshot/restore → acknowledge vectors. Source: contract-standard.md:700 requires an explicit migration for any persisted change of meaning, with no dual reader. *Why not translate the digests:* computing the old effective digest needs live inputs (authenticated base, evaluation time, policy and restore generations; `internal/governance/exceptions.go:32`, `internal/membership/wiring.go:12`) that an offline step does not have, and doing it at runtime would be a dual reader. *Cost:* after upgrade, every seat reads stale once and re-acknowledges on its own. Under AD-4 and AD-5 nothing blocks meanwhile, and AD-6 reminds it.
- **AD-4 Project acknowledgement never gates.** Remove project standing from:
  - the caller gate `requireStanding` (`internal/messaging/gate.go:10`) on `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish`, `work.defer` and their replay (`internal/api/retry.go:95`, `internal/messaging/defer.go:27`);
  - assignee eligibility (`internal/roster/eligibility.go:82`);
  - **continuity rejoin**: an existing session whose only difference is a stale acknowledgement resumes instead of entering acknowledgement wait (`internal/membership/join.go:522`, `internal/wake/supervisor.go:221`). Approval, workspace, role and credential checks still apply, and initial enrolment still requires acknowledgement;
  - program eligibility and program-change notices (`internal/messaging/program_access.go:54`, `internal/governance/programs.go:91` via `internal/api/wire.go:174`).

  Grants are still checked from the current policy (`internal/api/pipeline.go:304`, `:327`), and current-lead authority does not depend on acknowledgement (`internal/membership/lead.go:37`), so nothing gains authority. Source: the 12-18 ruling.
- **AD-5 Program scope.** Split program eligibility into two predicates.
  - **Admitted recipient** (live lease plus program admission; no acknowledgement): used for recipient resolution on send (direct, qualified role, broadcast; `internal/messaging/messages.go:398`, `:446`), delivery listing and reading (`deliveries.go:135`), delivery acknowledgement (`ack.go:38`, `:55`), and program-change notices.
  - **Participant** (admitted plus current program acknowledgement): used for the caller of program send, reply and history.

  The participant refusal carries the stale party (FR-005). The reply path keeps target concealment for inaccessible parents but returns the caller's own acknowledgement refusal unconcealed (`messages.go:547-550`). Source: the lead's answer, 2026-12-20: messages addressed to the seat are never hidden. Removing the participant gate is a one-predicate change if the lead wants it.
- **AD-6 Reminder (revised after round 2).** The `instruction_changed` notice stays once per digest. A new catalogued warning, `acknowledgement_stale`, has **fixed catalogue text** ("Some of your instructions changed. Run agent-bus session status to see which to inspect and acknowledge."), because warnings carry only catalogue messages (`internal/contract/envelope.go:42`, `internal/cli/client.go:243`, `:260`). It is added on every successful session-authenticated read by a stale session. The per-scope detail goes in the data:
  - `session status` gains `stale_acknowledgements: [{scope, next_step}]`, where `next_step` is the exact inspect command for that scope.
  - The CLI accepts and renders the new warning code (`internal/cli/client.go:182`, `:251`).
  - `attach`, on seeing the warning in its inbox poll (`internal/wake/poller.go:130`), reads `session status` and appends one reminder line per stale scope to the wake notification it emits.
- **AD-7 Attach terminal report.** On a terminal refusal, `attach` completes the MCP handshake if it has not yet done so (bounded wait). It then sends one final channel notification with `code`, `message` and `next_step`, writes `agent-bus: <code>: <message> Next: <next_step>` to stderr, and exits 2 as today. Source: channel notifications are what Claude shows in the conversation; stderr alone showed nothing on 2026-12-17.
- **AD-8 Workspace source (accepted 2026-12-20, research.md R-12).**
  - If the conversation has a bus seat with a workspace, that workspace is authoritative. An explicit `--workspace` must match it, or the command refuses with `workspace_mismatch`.
  - If there is no bus seat, an explicit `--workspace` is used and recorded in the wake config. Without one, the wake config's recorded workspace is used. Otherwise the command refuses with `workspace_unknown`.
  - If the bus cannot be asked (no credential, unreachable), the recorded wake-config workspace is used and the output carries a `workspace_unverified` warning.
  - A chosen path that no longer exists is refused with `workspace_missing`. The current directory is never a source.
  - **Amended 2026-12-20 (lead ruling m-260g0loit6brcmb0iiaslj71ih):** `workspace_mismatch` is dropped from this mission. Attended seats have `seat: null` until mission C creates seats, so the check could never fire, and mission C enforces it (agent-bus#238). An explicit `--workspace` is used as given. With the bus unreachable it carries no warning: `workspace_unverified` applies only to the fallback to the recorded workspace.

  The spec's FR-007 is amended to match (spec.md, Amendments). Source: the lead's wording "from the seat record". Attended seats enrolled with `enroll advance` have no bus seat (`seat: null`), so a local record is needed until mission C creates seats.
- **AD-9 One prompt per process.** The process-local channel confirmation and the server's launch challenge are two separate things. Transition table:

  | Local confirmation | Event | Result |
  |--------------------|-------|--------|
  | none | first check of the process | send one prompt → outstanding(handle) |
  | outstanding | matching answer | confirmed |
  | outstanding | non-matching answer | discarded, stays outstanding (D93) |
  | outstanding | launch deadline elapses | stays outstanding, **no new prompt** (amends D93's launch-bound expiry re-prompt, `internal/wake/supervisor.go:666-677`) |
  | outstanding or confirmed | continuity rejoin | unchanged; no prompt |
  | confirmed | any | stays confirmed for the life of the process |

  After every successful binding (join or continuity rejoin), the supervisor reads the session's current server launch challenge (`internal/membership/join.go:531`, `internal/membership/seat_join.go:233`). While the local confirmation is confirmed, it restarts the readiness reporter with the current session, credentials and challenge (`internal/wake/timers.go:171`, `internal/membership/seat_evidence.go:239`). A server challenge refresh never prompts the operator.
  - *Note (lean):* a prompt lost before the operator saw it is not re-sent. Recovery is to restart the seat, and `wake status` shows `fresh=false`.
- **AD-10 Timers refresh without acknowledgement (added after round 2).** Today a client learns new timers only through re-acknowledgement. The supervisor reads heartbeat and observation intervals from its policy cache (`internal/wake/timers.go:75`, `internal/cli/policycache.go:81`), which is filled only from join and acknowledgement responses. The continuity fast path returns `policy: null` (`internal/membership/join.go:586`). Once AD-1 stops timer changes from making acknowledgements stale, a running or rejoined seat would keep its old timers indefinitely.
  - The fix: the heartbeat (session refresh) response and the continuity rejoin response both carry the current `expiry`.
  - The supervisor updates its cache on any difference and restarts the heartbeat, observation and readiness workers that depend on it.
  - This is the operational path for timers; acknowledgement is the path for instructions.

### Smaller folds from round 2

- **AD-4**: the continuity fast path's unconditional "current" acknowledgement write (`internal/membership/join.go:540`) becomes conditional. A rejoin never marks a stale acknowledgement current; only an actual acknowledgement does.
- **AD-5**: the reply path checks the original author with the **admitted recipient** predicate (`internal/messaging/messages.go:559`). A current participant can reply to an author whose program acknowledgement went stale.
- **AD-8**:
  - The bus lookup uses the conversation's own local session bearer (`internal/cli/bearers.go:150`, `internal/cli/client.go:114`). An expired or missing session (`internal/api/pipeline.go:276`, `internal/membership/sessions.go:218`) means the lookup is unavailable, never that no seat exists. That leads to the `workspace_unverified` path, and no operator credential is assumed.
  - Plain `launch print` writes its output through `TextOutput()` (`internal/install/launchprint.go:21`, `internal/cli/render.go:50`), so `workspace_unverified` goes to stderr before the command line is printed.

## Charter Check

*GATE: passes. Re-checked after the round-1 revision: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | Standing, warnings, workspace choice and prompting are decided by the system. Every agent-facing step this mission adds or changes is classified, with its token cost, in "Agent-facing steps and token cost" below (added 2026-12-20, analyze C1). |
| P2 Contracts first | Every changed surface has its schema, catalogue, vector or freeze-row change listed in [contracts/contract-deltas.md](contracts/contract-deltas.md), made before or with its code. |
| P3 One writer | Acknowledgements stay owned by membership; the migration runs through the store's migration path. |
| P4 State machines | The confirmation transition table (AD-9) is the one place prompting is decided. |
| P5 Idempotent | The migration is idempotent (a marked record stays marked). |
| P6 Honest results | New refusals (`workspace_unknown`, `workspace_missing`, `workspace_mismatch`) and warnings (`acknowledgement_stale`, `workspace_unverified`) are catalogued with next steps. *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)* |
| P7 Nothing hidden | Stale standing stays visible in the roster, in warnings and in `session status`. |
| P11 Least privilege | Grants are still enforced from the current policy, and the approval digest still binds timers. |
| P15, 9.15 | One explicit migration, no dual reader, no shim. The cutover has a tested restore to the pre-cutover state: the 3 → 4 migration takes a format-3 snapshot, and WP03 T015 restores it and strictly reopens it as format 3 with acknowledgements and outstanding deliveries intact, after the pattern of `TestFormat2SnapshotRestoresToFormat1` (`internal/storage/migrate/step2_test.go:103`). After the first format-4 write, recovery is a forward fix (P15 amendment 2026-11-28). Added 2026-12-20, analyze C2. |
| P16 Deletion | No transitional code: no shim, flag or dual reader is added, so nothing needs a removal date. The mission deletes code: the project-standing checks in the caller gate, assignee eligibility and continuity rejoin (AD-4), and the launch-deadline re-prompt (AD-9). It adds nothing against the predecessor Python system's deletion budget. Added 2026-12-20, analyze C1. |
| Review rule | Claude implements; the counted review is Codex at the most capable model this account can use (C-003; research.md R-10 records which). |
| Lean rule | Rare faults are notes with one-line handling (AD-7, AD-9, R-2). |

## Agent-facing steps and token cost

Added 2026-12-20 (analyze C1, charter P1). The estimates cover the agent-visible response and any follow-up call. They are planning estimates for a JSON envelope and a short command; message bodies and instruction text are extra. Standing evaluation, digest comparison, the migration, workspace choice, confirmation state and timer refresh are server or supervisor work: mechanical, zero model tokens.

| Agent-facing step | Classification | Estimated response | Estimated follow-up |
|---|---|---:|---|
| Any authenticated read while stale (`message read`, `work read`, `session status`, …) gains `acknowledgement_stale` | Mechanical | +40–60 tokens for the warning on the existing page | 0 now; 1 `governance inspect` when the seat chooses to act on it (below) |
| `session status` lists `stale_acknowledgements` | Mechanical | +30–50 tokens per stale scope | As above |
| Wake notification reminder line per stale scope | Mechanical | +20–40 tokens per scope on the existing notification | As above |
| `governance inspect` then `governance acknowledge` after the one-time format-4 wave (AD-3) | Judgment (read the instructions); the calls are mechanical | 80–120 tokens plus the instruction text; acknowledge 50–80 | 0 |
| Stale caller sends, replies, assigns, begins, finishes or defers | Unchanged judgment step; the refusal it used to get is gone | Unchanged success envelope | Saves the 40–70 token `acknowledgement_required` refusal and the inspect/acknowledge detour it forced |
| Program send, reply or history with a stale participant | Mechanical refusal | 50–90 tokens; the message names whose acknowledgement is stale | 1 inspect and acknowledge by that party |
| Terminal attach refusal (AD-7) | Mechanical; the operator reads it | One channel notification of 40–80 tokens; stderr line | 0 for the agent; the operator acts |
| `launch print` workspace refusals and `workspace_unverified` (AD-8) | Mechanical; the operator reads it | 40–80 tokens | 1 rerun with the right `--workspace` |
| Confirm-prompt answer (AD-9) | Mechanical | Unchanged single `attach` call | At most one per supervisor process, instead of one per rejoin or deadline |
| Progress on assigned work with `--relates-to` (skill text) | Judgment (the progress text); the flag is mechanical | +5–10 tokens on the existing send | 0 |

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-lifecycle-defects-01MAAT2P/
├── spec.md
├── plan.md
├── research.md          # code findings, decisions, review round 1 dispositions (R-10)
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
├── checklists/requirements.md
└── decisions/
```

### Source Code (repository root)

```
internal/
├── governance/   # digest.go, source.go, exceptions.go, publish.go, programs.go
├── membership/   # wiring.go, standing.go, join.go, seats.go, seat_join.go
├── storage/      # format.go, migrate/ (format 3 → 4 step)
├── messaging/    # gate.go, work.go, defer.go, program_access.go, deliveries.go, ack.go, read.go, messages.go
├── roster/       # eligibility.go, roster.go
├── api/          # retry.go, wire.go, envelope warnings
├── contract/     # envelope.go (warning code registry)
├── cli/          # client.go (warning validation and rendering), launch print flags
├── wake/         # supervisor.go, confirm.go, attach.go, mcp.go, poller.go, timers.go, tools.go
└── install/      # launchprint.go, render.go, wakeconfig.go, skills/agent-bus/*.md
docs/design/slice-1-contracts/   # schemas, catalogue.json, freeze.md, contract-tests.md, surfaces.md
```

**Structure Decision**: single Go module; changes stay in the existing packages above.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Acknowledgement digest without timers

- **Purpose**: a timer-only publish changes no acknowledgement digest; the approval digest still binds timers.
- **Relevant requirements**: FR-001, SC-001
- **Affected surfaces**: `internal/governance/digest.go`, `source.go`, `exceptions.go`, `publish.go`; `internal/membership/wiring.go`; K-1
- **Sequencing/depends-on**: none
- **Risks**: pinned role-digest vectors change on purpose; the project digest must not.

### IC-02 — Store migration, format 3 → 4

- **Purpose**: the explicit migration AD-3 describes.
- **Relevant requirements**: FR-001, NFR-002
- **Affected surfaces**: `internal/storage/format.go`, `internal/storage/migrate/`; acknowledgement store schema; K-2
- **Sequencing/depends-on**: IC-01
- **Risks**: the cutover rehearsal (contract-standard.md:703) runs with outstanding deliveries intact.

### IC-03 — Project standing gates nothing

- **Purpose**: AD-4 for the caller gate, assignee eligibility and continuity rejoin.
- **Relevant requirements**: FR-002, FR-005, NFR-002
- **Affected surfaces**: `internal/messaging/gate.go`, `work.go`, `defer.go`, `messages.go`; `internal/api/retry.go`; `internal/roster/eligibility.go`, `roster.go`; `internal/membership/join.go`; `internal/wake/supervisor.go` (acknowledgement wait on continuity); K-3, K-4, K-11
- **Sequencing/depends-on**: none
- **Risks**: stale-caller vectors flip deliberately, one by one. Initial enrolment keeps its acknowledgement step.

### IC-04 — Program eligibility split

- **Purpose**: AD-5, plus program-change notices for stale-project seats.
- **Relevant requirements**: FR-003, FR-005
- **Affected surfaces**: `internal/messaging/program_access.go`, `messages.go`, `deliveries.go`, `ack.go`; `internal/governance/programs.go`; `internal/api/wire.go`; K-5
- **Sequencing/depends-on**: IC-03 (both edit standing checks in `internal/messaging`)
- **Risks**: the reproduction tests use messages sent after the recipient became stale, by direct, qualified-role and broadcast addressing.

### IC-05 — Stale-acknowledgement reminder

- **Purpose**: AD-6, end to end, from server to CLI to wake notification.
- **Relevant requirements**: FR-004
- **Affected surfaces**: `internal/api` read handlers; `internal/contract/envelope.go`; `internal/cli/client.go`; `internal/wake/poller.go`, `tools.go`; catalogue; MCP tool schema bundle golden (`internal/wake/tools_test.go:64`); K-6
- **Sequencing/depends-on**: IC-03
- **Risks**: exit codes and `--json` stdout change only by the documented warning.

### IC-06 — Terminal attach refusal reaches the operator

- **Purpose**: AD-7.
- **Relevant requirements**: FR-006, SC-003
- **Affected surfaces**: `internal/wake/attach.go`, `mcp.go`, `supervisor.go`; K-7
- **Sequencing/depends-on**: none
- **Risks**: rendering in Claude is checked manually (quickstart.md).

### IC-07 — `launch print` workspace

- **Purpose**: AD-8.
- **Relevant requirements**: FR-007, SC-004
- **Affected surfaces**: `internal/install/launchprint.go`, `render.go`, `wakeconfig.go`; `internal/cli` launch flags; K-8
- **Sequencing/depends-on**: none
- **Risks**: AD-8 awaits the lead's confirmation. *(Resolved 2026-12-20: AD-8 accepted in research.md R-12, then amended by the lead's ruling m-260g0loit6brcmb0iiaslj71ih.)*

### IC-08 — One prompt per process

- **Purpose**: AD-9.
- **Relevant requirements**: FR-008, FR-008a, NFR-001, SC-005
- **Affected surfaces**: `internal/wake/supervisor.go`, `confirm.go`, `timers.go`; tests in `confirm_test.go`, `supervisor_test.go`; K-9
- **Sequencing/depends-on**: IC-03 (both touch the supervisor's rejoin path)
- **Risks**: tests reproduce more than one outstanding prompt on the base commit before the fix: repeated `session_expired` → rejoin for attended seats, and repeated launch-deadline expiry for seated ones. Seated tests run against the server-enforced readiness check.

### IC-10 — Timers refresh without acknowledgement

- **Purpose**: AD-10.
- **Relevant requirements**: FR-001 (a timer change still takes effect without acknowledgement), NFR-001
- **Affected surfaces**: `internal/membership/join.go` (continuity response), the session refresh handler and response schema; `internal/cli/policycache.go`; `internal/wake/timers.go`, `supervisor.go`; K-13
- **Sequencing/depends-on**: IC-01 (must ship together, so no release drops the only timer refresh path)
- **Risks**: restarting workers mid-flight must not double a heartbeat or drop a readiness report. Test a timer-only publish followed by a heartbeat, and a timer-only publish followed by a rejoin.

### IC-09 — Skill text

- **Purpose**: progress on assigned work uses `--relates-to`.
- **Relevant requirements**: FR-009, SC-006
- **Affected surfaces**: `internal/install/skills/agent-bus/shared.md`, `claude.md`, `codex.md`; K-10
- **Sequencing/depends-on**: none
- **Risks**: none.
