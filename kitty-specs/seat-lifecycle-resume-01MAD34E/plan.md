# Implementation Plan: Seat lifecycle: resume instead of rejoin, and the away state

**Branch**: `feat/seat-lifecycle-resume` (working branch `kitty/mission-seat-lifecycle-resume-01MAD34E`) | **Date**: 2026-12-21 (revised the same day after post-plan review round 1) | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-lifecycle-resume-01MAD34E/spec.md`

## Summary

Today a lapsed lease is final within hours: claims stall, alarms blame the agent, and once the session is retired the seat comes back only as a new identity (agent-bus#231 defect 1; agent-bus#233 items 3 and 5). The approach, from [research.md](research.md), was revised after the post-plan review (research.md R-14) and the rulings recorded as spec amendments A-1 to A-4:

1. **A lapse makes a session `away`, not `gone`.** Its claims stay leased and its work raises no alarm. The lead gets one note, and owned commitments pause through agent-bus#243's away seam. Today's gone effects move, unchanged, to `held_until`, 72 hours later.
2. **An away session returns in place.** Its next session-authenticated call, read or write, before `held_until` makes it live again. It keeps the same id, claims, credential and incarnation, with no rejoin.
3. **Resume replaces new identities.** The existing continuity join, `agent-bus session join --conversation <C>`, is widened to accept away, gone and rule-retired sessions. It always rotates the credential (A-4). A rule-retired session resumes only within 7 days, and only if its role slot and conversation are still free. Otherwise, as after a deliberate removal, it is refused with the exact enrol command (Kent, A-1; A-2).
4. **The lead keeps control.** Forced cancel and `session remove` work on an away session at once.
5. **Exact next steps.** The `session_expired` next step becomes the full join command. Wake reports carry the server's exact command, from both attach and the running workers (Directive 6 review findings 7 and 10).
6. **One store step (format 5)** carries the new state and fields. Mission C builds format 6 on it.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12); no new modules
**Storage**: the bus store (`internal/storage`, format 4 on `main` → 5); `membership/sessions`, the deadline index, `manager/alerts`, `manager/commitments`
**Testing**: `go test ./...`; contract vectors, freeze rows and schemas under `docs/design/slice-1-contracts/` (charter P2), run by `vectorgate --logical-time` against a `contractclock` build. Multi-day crossings use inline logical schedules (research.md R-10). Migration positive and negative vectors (contract-standard 9.15). CI on Linux, macOS and Windows
**Target Platform**: the `agent-bus` controller, CLI and wake channel on Linux, macOS and Windows
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no new hot path. The lapse does the same work as today's `endLease`, split into two steps. The first call after a lapse reruns authorization once in a writable transaction.
**Constraints**: the public schema and black-box test land before implementation in each WP (charter lean-delivery tightening); every refusal and alert catalogued (P6); one explicit migration with no dual reader (P15); admin constants with no flag (NFR-001); no new operation or refusal code where one fits (C-005)
**Scale/Scope**: seven concerns across `internal/membership`, `internal/messaging`, `internal/manager`, `internal/roster`, `internal/api`, `internal/storage`, `internal/contract`, `internal/status`, `internal/cli`, `internal/wake`, `internal/install` and `docs/design`

**Implementation host**: Office4 (Go 1.27.4). The lead assigns the implementers: Codex gpt-6.2-astra at high effort, xhigh for IC-02 and IC-05. The reviewers are Fable 5.2, falling back to Opus 5.5 (lead m-35m5ropkwk91cbcryjrauaewrb). Kent's allowance for top models through 2026-12-26 overrides the charter's one-level-lower default (lead m-vz2ipemdb7sjcgzpzc26m2f3zq).

## Engineering Alignment (decisions)

Confirmed by the lead on 2026-12-21 (m-t5tucw3mouglnis36siwiwz7hm), with AD-2 corrected, then revised after review round 1 (m-a5hc9pdgtxko9vjgbhtmk7oko6; Kent, m-2gk2tvhs4937wdkq3b97idp7x0). Kent's decisions are recorded as Decision Moments (research.md R-13) and spec A-1.

- **AD-1, the resume entry point.** No new operation: `session.join` continuity is widened (research.md R-3). An omitted project, role and workspace are taken from the authenticated session. This is the name given to mission C.
- **AD-2, an away return in place.** Any session-authenticated call with its own bearer, before `held_until`, resumes in place, reads included. The pipeline reruns authorization in a writable transaction when the caller is away. Poll rescans and write-rollback re-auths never resume. There is no credential swap and no incarnation bump (R-4; R-14 finding 9).
- **AD-3, the lapse and the hold's end.** `endLease` is split into lapse → `away` and `held_until` → today's gone effects. One deadline function serves both the request path and the sweeper. `stopped=true` still goes straight to `gone`, from live or away (R-1, R-5; R-14 findings 7 and 12).
- **AD-4, the away note.** A manager alert rule `session_away` with its own session subject. It is retained until published, one per episode (R-6; R-14 finding 13).
- **AD-5, the seat while away.** The seat is unchanged, and away keeps role occupancy and the conversation index. It goes `uncertain` at `held_until`, as today for gone. Agreed with mission C (m-wbn6ljjtocelxhkx3peimc6g21).
- **AD-6, store format 5.** One step with backfill from the stored retire deadline. Mission C takes format 6 (R-9; R-14 finding 16).
- **AD-7, D6 and D10.** Amended for away (R-8). One freeze row, D109, which names the guarantees it supersedes.
- **AD-8, admin constants.** `AwayHold` and `ResumeWindow` live in `internal/membership/adminsettings.go`, with a pointer to agent-bus#252.
- **AD-9, an away join rotates** (lead, A-4). Only the ordinary-call return keeps the credential.
- **AD-10, no past-window resume** (Kent, A-1). Past 7 days, or when the slot or conversation has been taken (A-2), the bus refuses `not_member` with the exact enrol command.

## Charter Check

*GATE: passes. Re-checked after the round-1 revision: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | The bus decides away, the hold's end, resumability and the next step. Every agent-facing step is classified below |
| P2 Contracts first | Every changed surface is listed in [contracts/contract-deltas.md](contracts/contract-deltas.md). Its schema and black-box vector land before the code in each WP |
| P3 One writer | Sessions stay owned by membership. Commitments are written only through manager's `SetAway`. Alerts only through manager |
| P4 State machines | The session table in data-model.md is the single source. `away` is a named state, not a flag |
| P5 Idempotent | The lapse, the return and the hold's end are each one transaction. A repeated call after a return is an ordinary renewal. Lost-reply replay of a join is unchanged |
| P6 Honest results | The new alert rule is in the alert-rule table. Existing refusals (`not_member`, `session_expired`) carry exact commands |
| P7 Nothing hidden | Away, its since time and `held_until` appear in session status, the session view and the roster's excluded rows |
| P11 Least privilege | A resume requires the session's own bearer and conversation, and rechecks base revocation and the identity epoch. A deliberate removal, including one after a rule retirement, can't be undone by the agent |
| P15, 9.15 | One explicit 4→5 migration. The pre-upgrade format-4 snapshot reopens with a format-4 reader with outstanding work intact. No shim |
| P16 Deletion | No transitional code. The `retirement` field replaces inference from `last_change` |
| Review rule | Codex implements; Fable 5.2 (or Opus 5.5) reviews each WP. The post-plan and post-merge reviews are Codex at xhigh effort. No model reviews its own work |
| Lean rule | Rare cases are notes with one-line handling: handover expiry during away, retirement shorter than the hold, receipts lost to retention |
| Directive 6 | See below |

## Directive 6 split and agent-facing token cost

Kent, 2026-12-21 (m-yjb36cutmjlf2h2i8qabr4g1ll). The transitions, sweeps, commitment pauses and note rendering are server work: mechanical, with zero model tokens.

| Agent-facing step | Classification | Estimated response | Follow-up |
|---|---|---:|---|
| After a sleep, the seat's next heartbeat or read | Mechanical; the bus resumes it | Unchanged envelope | 0, which saves today's rejoin, acknowledgement and prompt loop |
| A gone or rule-retired seat's heartbeat | Mechanical; `session_expired` with the exact join command | 40–70 tokens | 1 `session join --conversation <C>`, which wake runs itself |
| Resume through join | Mechanical | The existing join envelope | 0 |
| Past the window, slot taken, or deliberately removed | Mechanical refusal, `not_member` with the exact enrol command | 40–70 tokens | 1 enrol, which the operator starts |
| The lead reads the away note | Judgment: wait, or end the hold | 60–100 tokens | 0, or 1 forced cancel or `session remove` (exact command in the note) |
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
internal/membership/   expiry.go (split endLease; away_hold rule; one deadline function), sessions.go (Authorize; expiredSession),
                       join.go (continuity: away, gone, rule-retired; scope from the session; capacity and conversation checks),
                       remove.go and presence.go (away exits; deliberate supersedes rule), reset.go, floor.go, choices.go (occupancy),
                       rules.go, shapes.go, api.go, summary.go, adminsettings.go (AwayHold, ResumeWindow; agent-bus#252)
internal/messaging/    stall.go and inactive.go (no stall at the lapse; close episodes; re-arm on return), cancel.go (D10), program_read.go
internal/manager/      alerts.go and publish.go (session_away subject), lifecycle.go and commitments.go (away source, hook, creation), catchup.go
internal/core/         due.go (away_hold before commitment_abandoned at equal times)
internal/roster/       eligibility.go (exclude away first; away detail on excluded rows)
internal/api/          pipeline.go (rerun writable for away; join gate), longpoll.go and renew.go (no resume on rescan or rollback), wire.go
internal/status/       page.go, wake.go (counters and enums)
internal/storage/      format.go, migrate/ (step 4→5, frozen shapes)
internal/cli/          join.go and remove.go (drop the binding on resume not_member; cause-aware reconciliation), client.go
internal/wake/         supervisor.go, attach.go, timers.go, poller.go (carry the reply's command), tools.go (MCP bundle)
internal/install/skills/agent-bus/  shared.md, claude.md, codex.md
docs/design/           state-machines.md, surfaces.md, slice-1-contracts/ (schemas, freeze D109, vectors), slice-4a and slice-5 schemas
```

**Structure Decision**: an existing single module. Changes stay inside the components that own each record (P3).

## Complexity Tracking

No violations.

## Implementation Concern Map

### IC-01 — Session state `away`, record fields, store format 5 and state consumers

- **Purpose**: the named state and the fields that the other concerns write, the explicit migration, and every enum, counter or allowlist that must accept `away`.
- **Relevant requirements**: FR-001, FR-009, NFR-004, SC-002
- **Affected surfaces**: `internal/membership/api.go`, `shapes.go`, `summary.go`; views in `internal/core/types.go`; `internal/storage/format.go`, `migrate/`; `internal/status`; `internal/cli/client.go`; `internal/wake/tools.go`; store, common, wake and log-line schemas (K-1, K-2, K-12)
- **Sequencing/depends-on**: none
- **Risks**: mission C builds on this step. The backfill reads `retire_deadline` once and never reads `last_change` again.

### IC-02 — The lapse, the hold's end, the return, and readers of liveness

- **Purpose**: split `endLease`; implement the one deadline function; the writable rerun for away callers; hold claims and close or re-arm alarm clocks; apply today's gone effects at `held_until`; the away exits; restart ordering; amend D6 and D10.
- **Relevant requirements**: FR-001, FR-003, FR-004, FR-010, NFR-005, SC-001, SC-005
- **Affected surfaces**: `internal/membership/expiry.go`, `rules.go`, `sessions.go`, `remove.go`, `presence.go`, `reset.go`, `floor.go`, `choices.go`; `internal/api/pipeline.go`, `longpoll.go`, `renew.go`; `internal/messaging/stall.go`, `inactive.go`, `cancel.go`; `internal/manager/catchup.go`; `internal/core/due.go`; `internal/roster/eligibility.go`; `state-machines.md`, `surfaces.md`, freeze D109 (K-3, K-4, K-9, K-14, K-15)
- **Sequencing/depends-on**: IC-01
- **Reader answers** (R-14 finding 22). The implementer confirms each one and adds any site found by grepping `live()`, `"gone"` and `State ==`:
  - **Authority, away = no:** program admission, current lead and lead standing, assignment eligibility, seat hold, verified readiness.
  - **Occupancy, away = yes:** role slots, the conversation index, hosted disable (a bound away seat blocks it).
  - **Historical standing, away = kept:** program standing, addressed project mail.
  - **Pending-work counts:** they count live assignees only.
  - **Retention:** an away session is treated as live. A WP note lists receipts a resumed session may have lost.
- **Risks**: many existing vectors change (K-15), and each change is a deliberate flip.

### IC-03 — The away note

- **Purpose**: one `session_away` alert per episode, with its own subject, retained until published.
- **Relevant requirements**: FR-002, SC-001
- **Affected surfaces**: `internal/manager/alerts.go`, `publish.go`, `absence.go`; `internal/messaging/messages.go` (enum and rendering); alert event, stored-message and manager-alert schemas; the alert-rule table (K-5)
- **Sequencing/depends-on**: IC-02
- **Risks**: lead absence opens once at the lapse and isn't reopened at `held_until`.

### IC-04 — Commitments pause while away

- **Purpose**: the membership→manager hook that calls `SetAway` with source `away`, and the starting-paused rule for commitments created while the owner is away.
- **Relevant requirements**: FR-008
- **Affected surfaces**: `internal/manager/lifecycle.go`, `commitments.go`; `internal/api/wire.go`; the commitments store and view schemas (K-6)
- **Sequencing/depends-on**: IC-02
- **Risks**: clear only an `away` pause, restart the ladder only when one was cleared, and let an operator pause always win.

### IC-05 — Resume through the continuity join

- **Purpose**: accept away, gone and rule-retired bearers; rotate on every continuity join; take scope from the session; check capacity and conversation; refuse past the window or after a deliberate removal with the enrol command; record the retirement cause, with deliberate superseding rule.
- **Relevant requirements**: FR-005, FR-006, FR-007, SC-002, SC-003
- **Affected surfaces**: `internal/membership/join.go`, `acknowledge.go`, `expiry.go` (`retire` sets the cause and `at`), `remove.go`; `internal/api/pipeline.go:256-289`; `internal/cli/join.go`, `remove.go`; the CLI join schema (K-7, K-8). **Not** `seat_join.go` `resumeSeat`, which mission C owns (m-msnu5wx0mrhzcwjutun0cn18eh).
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: resume rechecks base revocation and the identity epoch, and keeps D97 and D103.

### IC-06 — Exact next steps

- **Purpose**: the `session_expired` command carries `--conversation`; the resume `not_member` carries the enrol command; wake passes the reply's command from attach and the running workers; a grammar test.
- **Relevant requirements**: FR-011, FR-012, FR-013, SC-004
- **Affected surfaces**: `internal/membership/sessions.go` `expiredSession`; `internal/messaging/program_read.go:43`; `internal/wake/supervisor.go`, `attach.go`, `timers.go`, `poller.go` (K-10, K-11)
- **Sequencing/depends-on**: IC-05 (the commands it names)
- **Risks**: the refusal path must have the caller's conversation to hand.

### IC-07 — Skill text and documentation

- **Purpose**: one line each for away and resume in the skill, with the pause and enrolment lines pointing to the returned action; concepts and state-machine prose; the rollback note.
- **Relevant requirements**: FR-014, NFR-001
- **Affected surfaces**: `internal/install/skills/agent-bus/*.md`; `docs/concepts.md`; `docs/design/state-machines.md`; `README.md` (K-13, K-14)
- **Sequencing/depends-on**: IC-02, IC-05
- **Risks**: the skill text must carry no rule.

## Seam with mission C

Mission C (`seat-entry-point-01MACZKV`, lab-worker-win) restarts and re-enrols through **`agent-bus session join --conversation <C>`**, which rotates the credential. There is no past-window approval (Kent, A-1). When the bus refuses `not_member`, mission C runs the returned enrol command (`agent-bus enroll advance --conversation <C> --role <R>`). That happens past 7 days, when the slot or conversation is taken, or after a deliberate removal.

| Area | Mission B owns | Mission C owns |
|---|---|---|
| Session side | the continuity join, the pipeline gate, the retirement check, the away transitions, occupancy while away | |
| Seat side | | `resumeSeat` (`internal/membership/seat_join.go`) and the seat guards. They read "away or gone" where they read gone today |
| Store format | format 5 | format 6 on top of B |

Recorded in mission C's research R-14. Mission C is told of the A-1 change when this plan is pushed.
