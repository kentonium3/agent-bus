# Implementation Plan: Seat lifecycle defects

**Branch**: `feat/seat-lifecycle-defects` (working branch `kitty/mission-seat-lifecycle-defects-01MAAT2P`) | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-lifecycle-defects-01MAAT2P/spec.md`

## Summary

Four defects can silently cut a seat off from its lead (agent-bus#231 defects 3, 4 and 5; #233 item 2), and the skill text causes false `inactive` alerts. The approach, from [research.md](research.md):

1. **Acknowledgement digest without timers.** Split the digest seats acknowledge from the digest the operator approves. The policy digest (approval and change detection) keeps covering everything. The role and effective digests that sessions acknowledge drop the `expiry` block. A one-time migration rewrites stored acknowledgements that were current under the old formula, so the change itself does not make every seat stale.
2. **Acknowledgement becomes advisory for project scope.** A stale project acknowledgement no longer refuses any of the caller's operations (`requireStanding`) and no longer excludes an assignee in `work assign`. Program deliveries addressed to a seat stay visible and acknowledgeable whatever its program acknowledgement. Every authenticated read by a stale session carries a warning that names the scope and the inspect command. Any refusal still tied to acknowledgement standing names whose standing it is.
3. **Terminal attach refusals reach the operator.** Before `attach` exits on a terminal refusal, it emits a final channel notification carrying the refusal code, message and next step, and writes the same text to stderr.
4. **`launch print` never guesses.** The workspace comes from an explicit `--workspace`, else the recorded workspace (bus seat record, then the wake config), else a catalogued refusal. The current directory is never a default.
5. **One confirm prompt per supervisor.** Confirmation state moves from one `live` call to the supervisor's lifetime, so a rejoin re-uses an outstanding challenge instead of issuing a new one.
6. **Skill text.** Progress on assigned work is sent with `--relates-to <request>`.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12); no new modules
**Storage**: the bus's own store (`internal/storage`) for acknowledgements and seats; the local wake-config file (`internal/install/wakeconfig.go`)
**Testing**: `go test ./...`; black-box contract vectors and freeze rows under `docs/design/slice-1-contracts/` (charter P2); CI on Linux, macOS and Windows
**Target Platform**: the `agent-bus` CLI, controller and wake channel on Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no new hot paths; the standing warning adds at most one acknowledgement lookup per authenticated read (the lookup already happens today for program reads)
**Constraints**: contracts first (P2); every refusal catalogued with a next step (P6); persisted semantic changes ship with a migration (contract-standard.md:682, P15); no backward-compatibility shims (P15)
**Scale/Scope**: six concerns across `internal/governance`, `internal/membership`, `internal/messaging`, `internal/roster`, `internal/wake`, `internal/install`, `internal/cli` and `docs/design/slice-1-contracts`

**Implementation host**: implementation and its tests run on a seat with Go 1.27.4. This plan was written on Office3, which has none; the lead moves implementation to an Office4 worker (option A, 2026-12-20).

## Engineering Alignment (decisions)

The lead asked that calls be made here where the record settles them (assignment m-u3k22afxpjuzo1jo3hxkne65xr). Each decision cites its source; the one the record does not fully settle is marked for the lead's confirmation at the plan-review report.

- **AD-1 Two digests.** The policy digest (`ProjectDigest`, used as `approved_digest` at `internal/governance/publish.go:89`) is unchanged: it still covers `expiry`, so an operator's approval still binds timers. Only the acknowledgement digests (`RoleDigests` and the effective role digest) exclude `expiry`. Source: #231 d3 asks that timers leave what agents acknowledge, not what the operator approves.
- **AD-2 What counts as a timer.** The whole `expiry` object (`internal/core/types.go:69`): lease, heartbeat, retirement, observation interval, handover lease, join intent, launch join and both stall windows. Role fields (`limit`, `capacity`, `needs_approval`, `instructions`, `grants`), exceptions and the project stay in. This narrows the spec's assumption to the fields the assignment names; non-timer role fields are left for a later decision.
- **AD-3 Migrate, don't re-acknowledge.** A store migration rewrites each acknowledgement whose stored digest equals the old-formula digest for its scope to the new-formula digest, and leaves the rest stale. Source: contract-standard.md:682 (persisted semantic changes need a migration) and P15.
- **AD-4 Project acknowledgement never gates.** `requireStanding` (`internal/messaging/gate.go:10`) stops refusing on a stale project acknowledgement for `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish` and `work.defer`, including receipt replay. The assignee's `acknowledgement_not_current` leaves assignment eligibility (`internal/roster/eligibility.go:82`). The roster still reports it as an informational reason on included entries, not an exclusion. Source: the 12-18 ruling ("must never pause a seat's processing of further instructions from its lead"). A stale seat that cannot reply or finish is paused, so the caller gate goes too. Grants are still enforced from the current policy, so nothing gains authority.
- **AD-5 Program scope.** Program eligibility stops requiring current project standing. Program deliveries addressed to a seat are listed, readable and acknowledgeable without a current program acknowledgement (`program_access.go:36`, `deliveries.go:135`, `ack.go:38`). Program send, reply and history reads still require a current program acknowledgement. Their refusal names the scope and session (FR-005). Source: the lead's 2026-12-20 answer covers messages addressed to the seat. Publishing into a program and reading others' history are participation, which the ruling does not address. If the lead wants those ungated too, it is a one-gate change.
- **AD-6 Reminder.** Every successful session-authenticated read (`message read`, `work read`, `session status`, `program read`) by a session with any stale acknowledgement carries an envelope warning, `acknowledgement_stale`. The warning lists each stale scope with its inspect command. The existing one-time `instruction_changed` notice is unchanged, so a wake still happens once per change. Source: FR-004; the envelope's `warnings` array already exists (P6).
- **AD-7 Attach terminal report.** On a terminal refusal, `attach` completes the MCP handshake if it has not yet done so, with a bounded wait. It then sends one final channel notification with code, message and next step, writes `agent-bus: <code>: <message> Next: <next step>` to stderr, and exits 2 as today. Source: the channel notification is the surface Claude shows in the conversation (observed in this session); stderr alone showed nothing on 2026-12-17.
- **AD-8 Workspace source (lead to confirm).** `launch print` takes the workspace in this order: explicit `--workspace` (recorded into the wake config); else the bus seat record's `workspace` when the conversation has a seat; else the wake config's recorded workspace; else refuse with `workspace_unknown` and a next step to pass `--workspace`. The current directory is never a default. A recorded workspace that no longer exists is refused with `workspace_missing`. The record does not settle this: the lead's wording is "from the seat record", but attended seats enrolled with `enroll advance` have no bus seat (`seat: null`). This order honours the seat record where one exists and still covers attended seats. Mission C may make the bus the only source.
- **AD-9 One outstanding challenge.** The confirmation handle and its challenge live in the supervisor, not in each `live` call (`internal/wake/supervisor.go:660-694`). A rejoin keeps an unanswered challenge. `check(true)` re-issues a prompt only when no challenge is outstanding, and a confirmed handle carries over to the rejoined session's readiness report. Source: #233 item 2; D93's stale-answer rules from #192 are kept.

## Charter Check

*GATE: passes. Re-checked after Phase 1: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | Standing, warnings, workspace choice and prompt issuance are decided by the system; agents only act on the warning. |
| P2 Contracts first | Every changed surface gets its schema, catalogue, vector or freeze-row update in the same work package, before or with its code (see [contracts/](contracts/)). |
| P3 One writer | Acknowledgements stay owned by membership; the migration runs through the store's migration path, not a side writer. |
| P4 State machines | No new states; acknowledgement standing remains `current`/`stale`, now advisory for project scope. |
| P5 Idempotent | The migration is idempotent (a rewritten digest no longer matches the old formula). No write loses its retry key. |
| P6 Honest results | New refusals (`workspace_unknown`, `workspace_missing`) and the `acknowledgement_stale` warning are catalogued with next steps; the attach exit stays 2. |
| P7 Nothing hidden | Roster keeps showing stale standing, now as information on an included entry. |
| P8, P16 | Removing gates and a duplicate challenge path shrinks code; no new components. |
| P11 Least privilege | Grants are still enforced from the current policy; dropping the acknowledgement gate grants nothing new. The approval digest still binds timers (AD-1). |
| P15 Fix forward | One migration, no compatibility shim. |
| Review rule | Claude implements; the counted review is Codex at its most capable model (C-003). |
| Lean rule | Rare faults (the provider dropping the final notification, a migration hitting an unparseable record) are notes with one-line handling in research.md. |

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-lifecycle-defects-01MAAT2P/
├── spec.md
├── plan.md              # this file
├── research.md          # Phase 0: code findings with citations, decisions
├── data-model.md        # Phase 1: digests, acknowledgement standing, warning, seat workspace, challenge lifetime
├── quickstart.md        # Phase 1: how to check each FR by hand and in tests
├── contracts/
│   └── contract-deltas.md   # every schema, catalogue, vector and freeze row to change
├── checklists/requirements.md
└── decisions/
```

### Source Code (repository root)

```
internal/
├── governance/      # digest.go, source.go, exceptions.go, publish.go (AD-1, AD-2)
├── membership/      # wiring.go, standing.go, seats.go, migration (AD-3, AD-6, AD-8)
├── messaging/       # gate.go, work.go, program_access.go, deliveries.go, ack.go, read.go, messages.go (AD-4, AD-5, AD-6)
├── roster/          # eligibility.go, roster.go (AD-4)
├── wake/            # supervisor.go, confirm.go, attach.go, mcp.go (AD-7, AD-9)
├── install/         # launchprint.go, render.go, wakeconfig.go, skills/agent-bus/*.md (AD-8, FR-009)
└── cli/             # launch print flags and refusal mapping (AD-8)
docs/design/slice-1-contracts/
├── schemas/         # common, http, cli, local, store schemas
├── catalogue.json   # refusal and warning codes with next steps
├── freeze.md        # D4, D9, D39, D83, D84, D85, D93 rows
└── contract-tests.md
```

**Structure Decision**: single Go module; changes stay inside the existing packages named above.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Acknowledgement digest without timers

- **Purpose**: a timer-only publish changes no acknowledgement digest, while the approval digest still binds timers.
- **Relevant requirements**: FR-001, SC-001
- **Affected surfaces**: `internal/governance/digest.go`, `source.go`, `exceptions.go`, `publish.go`; `internal/membership/wiring.go`; schemas and vectors `gov-export-v1-digest`, `gov-republish`; freeze D9, D39
- **Sequencing/depends-on**: none
- **Risks**: changing the published role digests changes every pinned digest vector; regenerate them deliberately. The policy digest must not change, or approvals break.

### IC-02 — Acknowledgement digest migration

- **Purpose**: the formula change in IC-01 does not leave every seat stale on upgrade.
- **Relevant requirements**: FR-001, NFR-002
- **Affected surfaces**: `internal/membership` acknowledgement store; the store migration registry (slice 5b); store schema
- **Sequencing/depends-on**: IC-01
- **Risks**: it must compute the old formula exactly once; it should leave an acknowledgement stale rather than guess.

### IC-03 — Stale standing never blocks or hides; refusals name whose

- **Purpose**: apply AD-4 and AD-5, and name the stale party in remaining refusals.
- **Relevant requirements**: FR-002, FR-003, FR-005, NFR-002
- **Affected surfaces**: `internal/messaging/gate.go`, `work.go`, `defer.go`, `program_access.go`, `deliveries.go`, `ack.go`, `messages.go`, `internal/api/retry.go`; `internal/roster/eligibility.go`, `roster.go`; catalogue, `work.assign.response`, common refusal data; freeze D4, D84, D85; vectors `msg-program-access`, `msg-program-inbox`, stale-caller vectors
- **Sequencing/depends-on**: none (independent of IC-01)
- **Risks**: the largest contract churn; existing vectors that expect `acknowledgement_required` must flip deliberately, one by one, with the reason recorded.

### IC-04 — Stale-acknowledgement reminder

- **Purpose**: each authenticated read by a stale session names the scopes to inspect and acknowledge (AD-6).
- **Relevant requirements**: FR-004
- **Affected surfaces**: envelope warnings in `internal/api`; the read handlers; catalogue warning entry; common envelope schema
- **Sequencing/depends-on**: IC-03 (shares the standing lookups)
- **Risks**: the warning must not change exit codes or stdout under `--json` beyond the documented `warnings` array.

### IC-05 — Terminal attach refusal reaches the operator

- **Purpose**: AD-7.
- **Relevant requirements**: FR-006, SC-003
- **Affected surfaces**: `internal/wake/attach.go`, `mcp.go`, `supervisor.go`; surfaces.md attach section; `TestSessionExitCodes`; a channel-notification payload schema for the terminal report
- **Sequencing/depends-on**: none
- **Risks**: whether Claude shows a notification sent just before the server exits is not provable in CI; quickstart.md carries a manual check on a real Claude session.

### IC-06 — `launch print` workspace

- **Purpose**: AD-8.
- **Relevant requirements**: FR-007, SC-004
- **Affected surfaces**: `internal/install/launchprint.go`, `render.go`, `wakeconfig.go`; `internal/cli` launch flags; `cli/launch.print.response` and `local/wake-config` schemas; catalogue `workspace_unknown`, `workspace_missing`; freeze D83; vectors `cl-launch-new/resume/unsafe`; surfaces.md launch section
- **Sequencing/depends-on**: none
- **Risks**: a bus lookup from `launch print` needs the session's credential; when it is unavailable, fall through to the wake config rather than fail. AD-8 awaits the lead's confirmation.

### IC-07 — One outstanding confirm prompt

- **Purpose**: AD-9.
- **Relevant requirements**: FR-008, FR-008a, NFR-001, SC-005
- **Affected surfaces**: `internal/wake/supervisor.go` (`run`, `live`, `check`), `confirm.go`; tests in `confirm_test.go` and `supervisor_test.go`; freeze D93
- **Sequencing/depends-on**: none
- **Risks**: the first test must reproduce more than one outstanding prompt over repeated `session_expired` → rejoin cycles before the fix (FR-008's verify-first condition).

### IC-08 — Skill text

- **Purpose**: progress on assigned work uses `--relates-to`.
- **Relevant requirements**: FR-009, SC-006
- **Affected surfaces**: `internal/install/skills/agent-bus/shared.md`, `claude.md`, `codex.md`, and any skill-text golden test
- **Sequencing/depends-on**: none
- **Risks**: none beyond keeping the provider variants consistent.
