# Implementation Plan: Seat restart (vertical slice 2; adoption deferred to agent-bus#338)

**Branch**: `feat/seat-restart` (working branch `kitty/mission-seat-restart-01MAGJTN`) | **Date**: 2026-12-23 (revised after post-plan review round 1) | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-restart-01MAGJTN/spec.md`, including its 2026-12-23 amendments

## Summary

Restart is one command, `agent-bus start --seat S`. It brings a terminal seat whose provider stopped back on its recorded conversation, with the same session identity and its claims, through mission B's resume.

Main plus mission C has most of the pieces. This plan closes these gaps:
- `start` refuses while the dead provider's lease is still live.
- The release that ends a launch makes the session gone, which stalls its claims.
- An away provider's attach resumes in place with its old credential instead of the launch-bound join.
- The server's seat resume takes only `gone` sessions.
- The client recomputes B's window.
- A removed or revoked session's restart ends at a dead end.

Adoption of a hand-joined conversation is deferred to agent-bus#338 (lead ruling m-kb1rtrgku9000s60w5rmab65w9).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12). `tmux` runs as an external program, as today. No new modules.
**Storage**: the bus store (bbolt, `internal/storage`). There's no new record and no format step. Local files: the seat's launch profile `bearers.json`, with its existing layout.

**Testing**: `go test ./...` untagged and with `-tags hostedintegration,contractclock`. Contract vectors, schemas, catalogue and freeze row D121 in `docs/design/slice-4-contracts/` (seat entry) and `docs/design/slice-1-contracts/` (join and lease). CI-faithful vectorgate runs plus CI's Go test steps. A live Stage A-style acceptance on a scratch bus on Office4 (quickstart.md).
**Target Platform**: the `agent-bus` CLI, wake channel and controller on Linux, terminal backend (C-002)
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: restart to enrolled in under 60 s on Office4 (NFR-003). No hot paths change.
**Constraints**:
- contracts first (P2, C-004);
- B's resume decision is the only resume rule, decided on the server (C-001);
- review bar: reachable or destructive only.

**Scale/Scope**: restart about 230 non-test Go lines, across `internal/cli`, `internal/wake` and `internal/membership` (research R-6). Adoption is deferred to agent-bus#338.

**Base and order.** This plan is written against the behaviour of main (mission B, 94058895) plus mission C (land ref d542d516). The C ref doesn't contain B's landing, so implementation waits until C is on main and the branch is rebased (research R-1). Building also waits for a join-code slot. Restart only. Adoption was split into agent-bus#338 (lead, m-kb1rtrgku9000s60w5rmab65w9).

**Implementation host**: Office4 (Go 1.27.4, tmux, a live Claude Code for acceptance).

## Engineering Alignment (decisions)

The lead confirmed these on 2026-12-23: the requirement set (m-khueahl3rxdytmpgdrlv2cmeif), the alignment (m-dumnvqgipwzjopjoqoerjhej6e), the round-1 rulings (m-lhtnei6f0jfmt0xc2prjqetzwr) and freeze row D121 (m-owu6rqkhok1y6aye9a1hitnn0i).

### Restart (FR-001, FR-002, FR-003)

- **AD-1 One restart command.** `start --seat S` is the restart. No `seat restart` command is added, and the vectors that expected one are amended.
  - (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I5): the surfaces that still name `seat restart` (`seat.restart.response.schema.json`, its `surfaces.md` row and the parked `entry-live-adoption` vector) stay parked with adoption under agent-bus#338. No WP in this mission changes them.
- **AD-2 Auto-stop on proven absence.** The CLI start decision (`internal/cli/start_decision.go`, `decideStart`/`planStart`) releases the old launch itself when all of these hold:
  - two probes read `absent`;
  - the dispatch is `completed`;
  - the seat isn't held;
  - the seat's launch, epoch and session pins match.

  This now also covers a bound session that is `idle` or `working`. A live process still answers `already_running`. An unknown probe still refuses `could_not_check`.
- **AD-3 Restart release keeps claims (round 1, finding 1).** On `session.stop` with absent evidence, the server's `releaseLaunch` (`internal/membership/seat_evidence.go`) first applies due transitions (`advance`). It then makes a **live** session **away** through B's existing `lapse` (`expiry.go:155`). An away session is left away, and a gone or retired one is left as is. Nothing is made gone. B's claim hold therefore keeps every leased delivery on the same session, and the existing fences (launch, epoch, bound session) stay. The seat becomes `vacant` and keeps its conversation, with `session.seat` kept. Today's `stop` call (`seat_evidence.go:111-125`), which made a live session gone and stalled its deliveries, is replaced on this path only.
  - **Round 2, finding 1.** `lapse(at)` deletes the lease deadline key at `at`, so the release must not pass the evidence time as if it were the deadline. The fix: a restart-only release helper deletes the session's **stored** lease deadline key, then records away with `away_since` = evidence time, keeping B's `away_since == lease_deadline` invariant by setting the effective lease end to the evidence time. B's effects are kept unchanged: one away note, commitment pauses, stopped inactivity and not-begun clocks, and the 72-hour claim hold (`expiry.go:155-196`). C's launch, epoch and binding checks run before any change. Explicit `session stop`, reports and the hosted release keep today's `stop`, and MAIN's explicit-stop tests (`expiry_test.go:364-377, 411-421`) stay unchanged.
  - (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I8): the away release applies only to a `session.stop` that carries `release: "restart"` (WP01 T002, D121), which only the CLI's auto-stop sends. Any absent-evidence stop without it keeps today's `stop`.
- **AD-4 Probe limit (KL-1).** The terminal backend records no provider PID, so the probe reads tmux only (`launcher/backend.go:127-161`; boot id at `seat_evidence.go:167-169`). A deleted socket, a killed tmux server whose provider survives, or a renamed session or moved pane can read `absent` while the provider runs. A PID check would take about 30–40 lines across the launcher, the launch child and the journal. That is past the lead's threshold, and KL-1 is accepted (m-owu6rqkhok1y6aye9a1hitnn0i).
- **AD-5 Launch-bound join first (round 1, finding 2).** For a resume launch (attach started with `--launch-id`), attach performs the launch-bound `session.join` with its proof and the stored session bearer **before any other authenticated call**. Today it sends `session.refresh` first, which resumes an away session in place with its old credential and skips the binding (`wake/supervisor.go:99-147`, `wake/poller.go:31-38`). An ordinary reconnect with no launch id is unchanged.
  - **Round 2, finding 2.** C writes `--launch-id` into the persistent MCP configuration (`cli/launch_child.go:128-134`), so a restarted attach on the same live provider presents it again. Join-first applies only when the launch id names a **new reservation** that hasn't been redeemed. When the id is the seat's current verified binding, attach does an ordinary reconnect. Pending credential recovery is kept.
- **AD-6 Seat resume uses B's rule, decided on the server (round 1, finding 3).**
  - Server `resumeSeat` (`membership/seat_join.go`) selects the seat's session by `session.seat == seat` and the recorded conversation, whatever its state, after applying due transitions. B's `resumeDecision` (`resume.go:28-66`) then decides.
  - `seat.start` returns a **disposition** in its reply (`resume`, `fresh` or `recover`) with the exact next step. The CLI follows it and no longer recomputes the 7-day window (`start_decision.go:294-347` is replaced).
  - **Explicit task (lead, m-gs43ljlcinhsk9kvinhak67mx4).** Delete C's CLI constant `resumeWindow` and `resumeStartsFresh` (`internal/cli/start_decision.go`). Also delete the named exception in `TestAwayWindowsStayConstants` (B's NFR-001) that the lead granted for mission C's main merge, which cites this mission. That way the window exists only on the server.
  - **Round 2, finding 3.** B's in-window refusals keep their own codes and next steps and are never mapped to `fresh`: a temporary competing holder and role capacity (`resume.go:33-65`). Mapping them to fresh could discard a resumable conversation.
  - `joinLaunch` keeps its session-principal and binding checks. The resumed join presents the session bearer stored in the seat's launch profile by the previous launch.
- **AD-7 Fresh and recovery (A2; round 1, findings 3 and 10).**
  - **`fresh`** (removed, rule-retired past the window, or no resumable session): C's `freshStart` records a new conversation on the same seat and starts `--new`, with `identity_resumed: false` and no handover. The `seat.configure` that replaces the conversation carries `expected_conversation`, and the server refuses `state_conflict` unless the seat still records that conversation, in the same transaction. That way a newer conversation is never overwritten.
  - **`recover`** (the agent's base credential is revoked): the reply is `unauthenticated` with the credential-recovery next step (`identity issue` by the operator, then `identity register` on that machine, which makes a new agent). After registration the next `start --seat S` gets `fresh`: the launch profile is re-initialized on the new base, its old session entries are dropped (`launch_child.go:142-174`), and a new conversation is recorded.
    - **Round 2, finding 3.** C's local resume preflight rejects the new base **before** `seat.start` is sent (`cli/seat_attempt.go:124-126, 189, 355-360`). So the CLI calls `seat.start` first. The server verifies that the replacement base belongs to this seat's machine and provider, and returns `fresh` before any resume preflight. C's new-mode initialization then copies the base and clears the old entries.
      - (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I8): `seat.start` is operator-only and carries no base, so the server reads the identity registry instead. If the old session's agent is revoked and an unrevoked agent is registered for the seat's machine and provider, the disposition is `fresh`; if not, it is `recover` (WP03 T014).
  - **Round 2, finding 10 (rare, clause (b)).** The replacing `seat.configure` also rechecks, in the same transaction, that the exact old session is still fresh-eligible (removed, past the window, or with a revoked agent). It refuses `state_conflict` otherwise. The client GET is advisory only.

### Adoption: deferred to agent-bus#338

(lead ruling m-kb1rtrgku9000s60w5rmab65w9, 2026-12-23) Adoption is its own slice, agent-bus#338: a full mission with a client-generated credential, its own security post-plan, and an operator decision on the design. The round-1 adoption decisions AD-8 to AD-14 are kept in `research.md` R-10 as input for agent-bus#338. Round 2 found that the S1 design doesn't hold: the proof equals the credential lookup key, and the one-time return is replayed by receipts. Restart needs no new store format either.

## Directive 6 split by flow

| Flow | Deterministic: the bus owns it | Judgment: who owns it |
|---|---|---|
| Restart | Probe, release to away, disposition from B's rule on the server, launch-bound join first, every refusal with its next step (AD-2, AD-3, AD-5, AD-6) | The operator decides to restart |
| Fresh and recover | New conversation with the expected-conversation check, `identity_resumed: false`, no handover; the recovery commands (AD-7) | The lead decides what happens to the old identity's work. The operator runs recovery. |

The skill text doesn't change in this slice.

## Charter Check

*GATE: passes, re-checked after round 1.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | The resume, fresh or recover disposition is decided by the server and returned. The client follows it (AD-6). |
| P2 Contracts first | [contracts/contract-deltas.md](contracts/contract-deltas.md) lists every changed surface, its schema, codes, vectors and D121 coverage. The restart and adoption vectors are corrected before the code. |
| P3 One writer | Seats, sessions and credentials stay owned by membership and identity. The CLI writes only its local profile files and checkpoint. |
| P4 State machines | No new states. The restart release uses B's existing `lapse` (AD-3). |
| P5 Idempotent | Restart decides again after each step. The fresh start is pinned to the expected conversation (AD-7). |
| P6 Honest results | Every refusal is catalogued with a next step. `identity_resumed: false` and the recovery commands are returned. |
| P11 Least privilege | No new authority. A resume presents the seat's own stored session bearer through the launch-bound join (AD-5, AD-6). |
| P12 Few dependencies | Standard library only. |
| P16 Deletion | The client-side window calculation and the parked-vector exemptions are deleted. |
| Review rule | Fable builds. Codex gpt-6.2-astra reviews, high for post-plan and medium per WP. |
| Lean rule | KL-1 and KL-2 are one-line known limits. |

## Known limits

- **KL-1** A deleted tmux socket, a killed tmux server whose provider survives, or a renamed session or moved pane can read `absent` while the provider runs, and lead to a second provider on the same conversation. No PID is recorded for terminal launches (AD-4).
- **KL-2** A stop or start run with a different HOME from the launch's reads `unknown` and refuses (agent-bus#331). Acceptance uses one HOME.
- **KL-3** (deferred to agent-bus#338) Adoption into a launch account other than the operator's own account is refused.
- **KL-4** (deferred to agent-bus#338) A crash after the server rotated but before the seat profile was written leaves the session with no usable stored credential. The rerun refuses with an operator recovery step (AD-14). The bar's credential clause is met, because nothing is overwritten and nothing usable leaks.
- **KL-5** (deferred to agent-bus#338) A live adopted session keeps its old credential until its first start after the provider stops (AD-10).

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-restart-01MAGJTN/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
└── tasks.md             # /spec-kitty.tasks (not created here)
```

### Source Code (repository root)

```
# Restart
internal/cli/start_decision.go       # AD-2 auto-stop; AD-6 follow disposition; AD-7 fresh/recover
internal/wake/supervisor.go, poller.go, attach.go   # AD-5 launch-bound join first
internal/membership/seat_evidence.go # AD-3 release to away
internal/membership/seat_join.go     # AD-6 resumeSeat via resumeDecision
internal/membership/seat_start.go    # AD-6 disposition in the reply
internal/membership/seats.go         # AD-7 expected_conversation
# Adoption: deferred to agent-bus#338
# Contracts
docs/design/slice-4-contracts/{vectors/seat-entry.json,schemas/...}
internal/contracttest/run/seat_entry.go, internal/contracttest/gates/move_test.go
```

**Structure Decision**: single Go module. The changes sit in the packages that own each behaviour today.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — Restart contracts

- **Purpose**: pin restart before it is built.
- **Relevant requirements**: FR-005, FR-001, FR-002, FR-003
- **Affected surfaces**:
  - `entry-mode`, un-parked, with confirmed removal split from unknown history;
  - `entry-restart`'s restart cases (killed with lease live and claims kept, away, within window, past window, removed, revoked, stale pins). Its attended-adoption case moves to IC-05;
  - the `seat.start` HTTP and CLI schemas gain `disposition` and `not_member`;
  - `seat.configure` gains `expected_conversation`;
  - the runner `TestSeatRestartUsesMissionB`;
  - catalogue next steps;
  - D121 rows for these surfaces;
  - un-parking in `gates/move_test.go`.
- **Sequencing/depends-on**: none
- **Risks**: the runner requires every named case, so the attended-adoption case must leave `entry-restart` (into a parked vector under agent-bus#338) in the same change.

### IC-02 — Server restart

- **Purpose**: release to away (a restart-only helper), disposition, B-rule resume, the replacement-base check, and the expected-conversation and eligibility check.
- **Relevant requirements**: FR-001, FR-002, FR-003, C-001
- **Affected surfaces**: `membership/seat_evidence.go`, `seat_join.go`, `seat_start.go`, `seats.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: the release must keep the launch, epoch and binding fences, and must not resume another seat's or conversation's session.

### IC-03 — CLI and wake restart

- **Purpose**: one command from any dead-provider state, following the server's disposition, with the launch-bound join first.
- **Relevant requirements**: FR-001, FR-003
- **Affected surfaces**: `cli/start_decision.go` (including deleting `resumeWindow`, `resumeStartsFresh` and the `TestAwayWindowsStayConstants` exception that cites this mission), `cli/help.go`, `wake/supervisor.go`, `wake/poller.go`, `wake/attach.go`
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: the auto-stop ends a live launch on two absent probes (KL-1). The wake change must leave an ordinary reconnect, and a reconnect to the current binding, alone.

### IC-04 — Restart acceptance (shippable boundary)

- **Purpose**: prove restart live and green in CI. Restart ships from here.
- **Relevant requirements**: SC-001, SC-002, NFR-001, NFR-003
- **Affected surfaces**: quickstart rows R1–R5, the run record, caps raised by measured deltas, and the lean audit (NFR-002, with measured line counts)
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: the HOME split (KL-2) and the tmux pin (agent-bus#329) are handled in the run sheet.

### IC-05 to IC-07: dropped

Adoption contracts, adoption and adoption acceptance are deferred to agent-bus#338 (lead ruling m-kb1rtrgku9000s60w5rmab65w9). Restart's lean audit (measured cap deltas, recorded line counts) moves into IC-04.
