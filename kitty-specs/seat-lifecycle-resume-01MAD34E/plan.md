# Implementation Plan: Seat lifecycle: resume instead of rejoin, and the away state

**Branch**: `feat/seat-lifecycle-resume` (working branch `kitty/mission-seat-lifecycle-resume-01MAD34E`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-lifecycle-resume-01MAD34E/spec.md`

## Summary

Today a lapsed lease is final within hours: claims stall, alarms blame the agent, and once the session is retired the seat comes back only as a new identity (agent-bus#231 defect 1; agent-bus#233 items 3 and 5). The approach, from [research.md](research.md):

1. **A lapse makes a session `away`, not `gone`.** Its claims stay leased and its work raises no alarm. The lead gets one note, and owned commitments pause through agent-bus#243's away seam. Today's gone effects move, unchanged, to the end of a 72-hour hold.
2. **An away session returns in place.** Its next session-authenticated call, read or write, within the hold makes it live again. It keeps the same id, claims, credential and incarnation, with no rejoin.
3. **Resume replaces new identities.** The existing continuity join, `agent-bus session join --conversation <C>`, is widened. It accepts away, gone and rule-retired sessions. A rule retirement older than 7 days goes through the existing join approval. A deliberate removal is refused with a fresh-join command.
4. **The lead keeps control.** Forced cancel and `session remove` work on an away session at once.
5. **Exact next steps.** The `session_expired` next step becomes the full join command, and attach reports carry the server's exact command (Directive 6 review findings 7 and 10).
6. **One store step (format 5)** carries the new state and fields. Mission C builds format 6 on it.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12); no new modules
**Storage**: the bus store (`internal/storage`, format 4 on `main` → 5); `membership/sessions`, the deadline index, `manager/alerts`, `manager/commitments`
**Testing**: `go test ./...`; contract vectors, freeze rows and schemas under `docs/design/slice-1-contracts/` (charter P2), run by `vectorgate --logical-time` against a `contractclock` build (research.md R-10); migration positive and negative vectors (contract-standard 9.15); CI on Linux, macOS and Windows
**Target Platform**: the `agent-bus` controller, CLI and wake channel on Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no new hot path. The lapse does the same work as today's `endLease`, split into two steps. A return adds one record write to a call that already renews.
**Constraints**: contracts first (P2); every refusal and alert catalogued (P6); one explicit migration with no dual reader (P15); admin constants with no flag (NFR-001); no new operation or refusal code where one fits (C-005)
**Scale/Scope**: seven concerns across `internal/membership`, `internal/messaging`, `internal/manager`, `internal/roster`, `internal/api`, `internal/storage`, `internal/contract`, `internal/wake`, `internal/install` and `docs/design/slice-1-contracts`

**Implementation host**: Office4 (Go 1.27.4). The lead assigns the implementers: Codex gpt-6.2-astra at high effort (xhigh for IC-02 and IC-05). The reviewers are Fable 5.2, falling back to Opus 5.5 (lead m-35m5ropkwk91cbcryjrauaewrb).

## Engineering Alignment (decisions)

Confirmed by the lead on 2026-12-21 (m-t5tucw3mouglnis36siwiwz7hm), with AD-2 corrected. Kent's decisions are recorded as Decision Moments (research.md R-13).

- **AD-1, the resume entry point.** No new operation: `session.join` continuity is widened (research.md R-3). This is the name given to mission C.
- **AD-2, an away return in place.** Any session-authenticated call with its own bearer within the hold resumes in place, reads included. There is no credential swap and no incarnation bump. A gone or retired resume swaps and bumps, as rejoin does today (R-4).
- **AD-3, the lapse and the hold's end.** `endLease` is split into lapse → `away` and rule `away_hold` → today's gone effects at the hold's end. `stopped=true` still goes straight to `gone` (R-1, R-5).
- **AD-4, the away note.** A manager alert rule `session_away`, one per episode, retained without a lead (R-6).
- **AD-5, the seat while away.** The seat is unchanged. It goes `uncertain` at the hold's end, as today for gone. This is agreed with mission C (m-wbn6ljjtocelxhkx3peimc6g21).
- **AD-6, store format 5.** One step with backfill. Mission C takes format 6 (R-9).
- **AD-7, D6 and D10.** Amended for away (R-8). One freeze row, D109.
- **AD-8, admin constants.** `AwayHold` and `ResumeWindow` live in one file, with a pointer to agent-bus#252.

## Charter Check

*GATE: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | The bus decides away, the hold's end, resumability, approval and the next step. Every agent-facing step is classified below |
| P2 Contracts first | Every changed surface is listed in [contracts/contract-deltas.md](contracts/contract-deltas.md) and lands before or with its code |
| P3 One writer | Sessions stay owned by membership. Commitments are written only through manager's `SetAway`. Alerts only through manager |
| P4 State machines | The session table in data-model.md is the single source. `away` is a named state, not a flag |
| P5 Idempotent | The lapse, the return and the hold's end are each one transaction. A repeated call after a return is an ordinary renewal |
| P6 Honest results | The new alert rule is catalogued. Existing refusals (`not_member`, `choice_required`, `session_expired`) carry exact commands |
| P7 Nothing hidden | Away, its since time and its held-until time are in session status, the session view and the roster |
| P11 Least privilege | A resume requires the session's own bearer and conversation. Past-window approval is operator-only. A deliberate removal can't be undone by the agent |
| P15, 9.15 | One explicit 4→5 migration, with a format-4 snapshot as the restore source. No shim |
| P16 Deletion | No transitional code. The `retirement` field replaces inference from `last_change` |
| Review rule | Codex implements; Fable 5.2 (or Opus 5.5) reviews each WP. The post-plan and post-merge reviews are Codex at top effort. No model reviews its own work |
| Lean rule | Rare cases are notes with one-line handling: a non-renewing read-only call, the hold-end race, retirement shorter than the hold |
| Directive 6 | See below |

## Directive 6 split and agent-facing token cost

Kent, 2026-12-21 (m-yjb36cutmjlf2h2i8qabr4g1ll). The transitions, sweeps, commitment pauses and note rendering are server work: mechanical, with zero model tokens.

| Agent-facing step | Classification | Estimated response | Follow-up |
|---|---|---:|---|
| After a sleep, the seat's next heartbeat or read | Mechanical; the bus resumes it | Unchanged envelope | 0, which saves today's rejoin, acknowledgement and prompt loop |
| `session_expired` on a read-only call (rare) | Mechanical; returns the exact command | 40–70 tokens | 1 `session join --conversation <C>` |
| Resume from gone or within the window | Mechanical | The existing join envelope | 0 |
| Past-window resume | Judgment, by the operator | `choice_required` with numbered choices, 80–140 tokens | 1 operator `project configure --approve-intent` |
| Deliberately removed session | Mechanical refusal | 40–70 tokens with a fresh-join command | 1 enrol |
| The lead reads the away note | Judgment: wait, or end the hold | 60–100 tokens | 0, or 1 forced cancel or `session remove` |
| Stalled claims after a gone resume | Judgment: evidence for `work begin` | Unchanged | 1 `work begin` per claim, as today |

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-lifecycle-resume-01MAD34E/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
├── checklists/requirements.md
└── decisions/
```

### Source Code (repository root)

```
internal/membership/   expiry.go (split endLease, away_hold rule), sessions.go (Authorize resume; expiredSession command),
                       join.go (continuity accepts away and rule-retired; approval past the window), rules.go, shapes.go,
                       api.go (record fields, hooks), presence and status views
internal/messaging/    stall.go and inactive.go (no stall at the lapse; re-arm on return), cancel.go (D10)
internal/manager/      alerts.go and publish.go (session_away), lifecycle.go and commitments.go (away source and hook)
internal/roster/       eligibility.go (away → lease_expired)
internal/api/          pipeline.go (join gate), wire.go (hook wiring)
internal/storage/      format.go, migrate/ (step 4→5, frozen shapes)
internal/contract/     catalogue (session_away), codes
internal/wake/         supervisor.go and attach.go (exact command in the terminal report; join path)
internal/install/skills/agent-bus/  shared.md, claude.md, codex.md
internal/membership/adminsettings.go   AwayHold, ResumeWindow (one file; agent-bus#252 moves it to the admin config)
docs/design/           state-machines.md, concepts.md, slice-1-contracts/ (schemas, catalogue, freeze D109, vectors)
```

**Structure Decision**: an existing single module. Changes stay inside the components that own each record (P3).

## Complexity Tracking

No violations.

## Implementation Concern Map

### IC-01 — Session state `away`, record fields and store format 5

- **Purpose**: the named state and the fields that the other concerns write, with the explicit migration.
- **Relevant requirements**: FR-001, FR-009, NFR-004, SC-002
- **Affected surfaces**: `internal/membership/api.go`, `shapes.go`; the views in `internal/core/types.go`; `internal/storage/format.go`, `migrate/`; store and common schemas; slice-5 status counters (K-1, K-2, K-12)
- **Sequencing/depends-on**: none
- **Risks**: mission C builds on this step. The backfill maps `last_change` once and never reads it again.

### IC-02 — The lapse, the hold's end and suppression of rules during away

- **Purpose**: split `endLease`. Hold claims and suppress `inactive` and `not_begun` while away. Apply today's gone effects at the hold's end. Amend D6 and D10.
- **Relevant requirements**: FR-001, FR-004, FR-010, NFR-005, SC-001, SC-005
- **Affected surfaces**: `internal/membership/expiry.go`, `rules.go`, `sessions.go` (`Authorize`); `internal/messaging/stall.go`, `inactive.go`, `cancel.go`; `state-machines.md`; vectors K-3, K-4, K-9
- **Sequencing/depends-on**: IC-01
- **Risks**: every reader of liveness must treat away as not live. The implementer greps `live()`, `"gone"` and `State ==` and lists each site in the WP. Many existing vectors change (K-3, K-4); each change is a deliberate flip.

### IC-03 — The away note

- **Purpose**: one `session_away` alert per episode, retained without a lead.
- **Relevant requirements**: FR-002, SC-001
- **Affected surfaces**: `internal/manager/alerts.go`, `publish.go`; alert enums and schemas; catalogue (K-5)
- **Sequencing/depends-on**: IC-02
- **Risks**: a restart must not republish a closed episode (NFR-005).

### IC-04 — Commitments pause while away

- **Purpose**: the membership→manager hook that calls `SetAway` with source `away`.
- **Relevant requirements**: FR-008
- **Affected surfaces**: `internal/manager/lifecycle.go`, `commitments.go`; `internal/api/wire.go`; the commitments schema (K-6)
- **Sequencing/depends-on**: IC-02
- **Risks**: never touch an operator pause. Pause a role-owned commitment only when no other live holder exists.

### IC-05 — Resume through the continuity join

- **Purpose**: accept away, gone and rule-retired bearers; approval past the window; refuse deliberate retirement; record the retirement cause.
- **Relevant requirements**: FR-005, FR-006, FR-007, SC-002, SC-003
- **Affected surfaces**: `internal/membership/join.go`, `acknowledge.go` (retirement check), `expiry.go` (`retire` sets the cause); `internal/api/pipeline.go:256-289`; vectors K-7, K-8. **Not** `seat_join.go` `resumeSeat`, which mission C owns (m-msnu5wx0mrhzcwjutun0cn18eh).
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: a retired record's conversation index must still resolve the session. The approval intent must bind to the same session id.

### IC-06 — Exact next steps

- **Purpose**: the `session_expired` command carries `--conversation`; the attach report passes the reply's command; a grammar test.
- **Relevant requirements**: FR-011, FR-012, FR-013, SC-004
- **Affected surfaces**: `internal/membership/sessions.go` `expiredSession`; `internal/messaging/program_read.go:43`; `internal/wake/supervisor.go`, `attach.go`; vectors K-10, K-11
- **Sequencing/depends-on**: IC-05 (the join command it names)
- **Risks**: the command needs the caller's conversation, which the refusal path must have to hand.

### IC-07 — Skill text and documentation

- **Purpose**: one line each for away and resume in the skill; concepts and state-machine prose; the rollback note.
- **Relevant requirements**: FR-014, NFR-001
- **Affected surfaces**: `internal/install/skills/agent-bus/*.md`; `docs/concepts.md`; `docs/design/state-machines.md`; `README.md` (K-13)
- **Sequencing/depends-on**: IC-02, IC-05
- **Risks**: the skill text must carry no rule.

## Seam with mission C

Mission C (`seat-entry-point-01MACZKV`, lab-worker-win) restarts and re-enrols through **`agent-bus session join --conversation <C>`**. It presents the past-window decision (the join intent in `awaiting_approval`) as a numbered question, answered only through `project configure --approve-intent`.

| Area | Mission B owns | Mission C owns |
|---|---|---|
| Session side | the continuity join, the pipeline gate, the retirement check, the away transitions | |
| Seat side | | `resumeSeat` (`internal/membership/seat_join.go`) and the seat guards |
| Store format | format 5 | format 6 on top of B |

Recorded in mission C's research R-14.
