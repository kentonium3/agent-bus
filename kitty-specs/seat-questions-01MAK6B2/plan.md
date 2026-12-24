# Implementation Plan: Seat list and seat questions

**Branch**: `feat/seat-questions` (working branch `kitty/mission-seat-questions-01MAK6B2`, base main b00198d5) | **Date**: 2026-12-24 (revised after post-plan review round 1) | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-questions-01MAK6B2/spec.md`, with lead rulings Q1 to Q4 (m-ajdkq6vcw32nxdoxztrq77ueso) and Q5 (m-asif6kql1r8g4nru8ktl4uhccy), and the post-plan review (Codex high, 12 findings; disposition in research R-14)

## Summary

The operator gets four new things:
- `agent-bus seat questions --seat S`: each pending decision, with numbered choices the operator can run.
- `agent-bus seat list [--all]`: every seat's phase, session state, question count and reach.
- `agent-bus seat attach --seat S`: opens a terminal seat's running tmux target.
- A wake relay of the same questions to the seat's own agent.

Membership derives the questions on each read, from records it already keeps. There is no new store and no new record family.

The D126 contract amendment (Q1) covers a vacant seat whose session was retired with no recorded cause. It gets a `session_lost` question with id `<seat>:<retired session id>`, and its one operator choice is `agent-bus start --seat S --new`. Only that typed command, consumed once, reaches the replacement. The server accepts the replacement only for the operator, and only for that unknown-cause state with no live holder and an unrevoked base (Q5, F1–F4). This closes agent-bus#361.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12). `tmux` runs through the existing launch child, as today. No module is added, upgraded or removed, so DIRECTIVE_051's supply-chain controls have nothing to examine (research R-13).
**Storage**: the bus store (bbolt, `internal/storage`), unchanged. No new family, no new member and no format step (C-001, NFR-002). The client's launch journal is read, never written.
**Testing**:
- `go test ./...`, both untagged and with `-tags hostedintegration,contractclock`.
- Contract vectors, schemas and freeze row D126.
- CI-faithful vectorgate: slice 4 with `--select all-ci --require-zero-gaps --require-zero-exclusions` on Linux and macOS; slice 4a on Linux, macOS and Windows.
- A live Stage A-style acceptance on Office4 (quickstart.md).
- gofmt before every push.

**Target Platform**: the `agent-bus` controller, CLI and wake channel on Linux, terminal (tmux) backend, Office4 (C-002). Attended and hosted reach are rendered from records only.
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**:
- A questions read has a p95 under 200 ms, and at most 1.5 times the `seat.status` p95.
- `seat list --all` for 50 seats takes under 1 s (NFR-001).
- A menu read builds one intent index, not one per seat (F10).

**Constraints**:
- Contracts first: WP01 lands every contract edit and regenerates the pins last; vectors go red first, then green (P2, C-004).
- No new authority (C-005).
- Each WP raises its own caps by its measured delta in the commit that adds the lines (C-007, F12).
- Review bar: reachable or destructive only (C-003).

**Scale/Scope**: about 519 non-test Go lines (membership +236, api -2, cli +229, launcher +4, wake +52; research R-12). The budget with +20% is 623.

**Peers and inputs**:
- seat restart (D121, mission seat-restart-01MAGJTN, on main);
- the cancelled mission C WP10 (seat-entry-point-01MACZKV);
- D107 (agent-bus#256, agent-bus#257);
- agent-bus#361.

Context only: agent-bus#338, agent-bus#328, agent-bus#329 and agent-bus#331.

**Implementation host**: Office4 (Go 1.27.4, tmux, a live Claude Code for acceptance).

## Engineering Alignment (decisions)

The lead confirmed the requirement set and rulings Q1 to Q4 (m-ajdkq6vcw32nxdoxztrq77ueso) and Q5 with six conditions (m-asif6kql1r8g4nru8ktl4uhccy). The lead also accepted three calls: dropping the status-page read, adding no new warning code for agent-bus#257, and the CI OS coverage in C-002. The post-plan review's twelve findings are folded in (research R-14).

- **AD-1 Membership owns the questions (R-1, F10).**
  - `seat_questions.go` derives the questions.
  - One WP owns it together with `seats.go`, so the op, the menu loop, the projection and the fence are one owner's work.
  - The `seatEntryOps` and `seatEntryProjection` hooks become direct calls. The unused `wireSeatQuestions` is deleted.
- **AD-2 Derivation (R-2, F5, F6).**
  - An intent appears only when its launch matches the seat's reservation, or when it is `inConversation` with the agent of the seat's own session.
  - `late_launch` needs a missed deadline while the seat is unbound.
  - `session_lost` needs a bound session whose effective state is gone or retired. Its `since` is the `lease_deadline`, which stays stable from gone to rule-retired.
  - D126 adds the vacant seat with an unknown-cause retirement.
  - When both apply, late launch wins.
- **AD-3 Access and lockout mask (R-4, F9).**
  - Same mask as `seat.status`, so the same lockout.
  - The operator may read any seat. The bound session may read its own. Any other session gets `forbidden` with capability `session`.
  - `questions` and `reach` appear on operator status and menu reads only.
- **AD-4 Choice rendering (R-3, F4).**
  - Choices use D107's menu format. `agent` becomes `seat`, and "Wait" is dropped.
  - Operator choices carry the recorded profile prefix, and the shell is derived.
  - Seat mutations are pinned with `--launch L --epoch E`. Attach is navigation.
  - A remote CLI adds `local` only to portable choices: the server-only operator commands.
- **AD-5 Reach (R-5).**
  - Terminal with a running launch: `seat attach` on the seat's machine.
  - Attended and alive: a label with a null command.
  - Otherwise: the plain start command.
  - Hosted: an explicit `null`.
  - All reach is machine-bound.
- **AD-6 `seat list` (FR-004).** It reads the operator menu, with `all=true` to include retired seats.
- **AD-7 Thin attach (R-8, F11).**
  - It checks the machine and the target in the journal, then releases the journal lock.
  - It runs the launch child's interactive attach as an argv (a small launcher split), with the CLI's own terminal streams.
  - The CLI writes no input. No launch, epoch or record changes.
- **AD-8 Late launch evidence (R-7, Q4).** The server says the cause is unknown. Only a CLI on the seat's machine appends the journal's target and dispatch outcome.
- **AD-9 Q5, the unknown-history fresh path (R-6, F1–F4).**
  - **Typed entry.** `render.go` captures `--seat S --new` only when both were typed. `planStart` consumes the capture once, before any checkpoint exists.
  - **Client checks.** Before any write, the CLI checks the machine, the hold and the launch child's `--check` prerequisites. Only then does `freshStart` send `replace_unknown_history`.
  - **Server checks.** An exclusive branch in `freshFence` checks, in the writing transaction: an operator principal; a vacant, unheld seat; the expected conversation (else `conversation_changed`); a retired session with no cause; an unrevoked base (else D121 decides fresh or recover); and no live session holding the old conversation anywhere.
  - **What stays the same.** A plain start keeps D121's refusal. `freshEligible` is unchanged.
  - **Swap points.** `render.go:102-104`, `start_decision.go:170` and `:404`, and `seats.go:381` and `:391`.
  - **Named security property S4 for the post-merge Codex review.**
  - **Autostart note.** Autostart must never use `--new` or set `replace_unknown_history`.
- **AD-10 Wake relay (R-9, F7).**
  - The join menu and the continuity approval both use the numbered renderer with the `!` line.
  - Each live seated binding gets one questions reader. It passes `Conversation`, runs outside the readiness gate, and stops with the binding.
  - No answer tool is added.
- **AD-11 entry-credential (Q3): deferred.** It needs about 70 CLI lines plus three schema edits.

## Directive 6 split by flow

| Flow | Deterministic: the bus owns it | Judgment: who owns it | Agent token cost |
|---|---|---|---|
| Read questions | Derivation, ownership, ids, choices, commands, prefixes, access (AD-1 to AD-4) | The operator picks a choice | Wake relay: about 60–150 tokens per question, sent only on change |
| List and reach | Phase, count, reach (AD-5, AD-6) | The operator decides where to go | none (operator only) |
| Attach | Machine and target checks (AD-7) | The operator types in the pane | none |
| Unknown history | Refusal, question, typed-entry capture, client and server fences (AD-9) | The operator chooses to replace the conversation | none |

## Charter Check

*GATE: passes before Phase 0 and again after Phase 1 and the round-1 fold. No violations.*

| Principle | How this plan complies |
|---|---|
| P1 Deterministic core | The server derives every question and renders every command. Choices name their approver. |
| P2 Contracts first | WP01 lands D126, the schema member, the flips, the new cases and the updated expectations, then regenerates the pins ([contracts/contract-deltas.md](contracts/contract-deltas.md)). |
| P3 One writer | Membership owns and derives everything. The CLI only reads its journal. |
| P4 State machines | No new states. D126 reuses D121's fresh transitions (data-model.md). |
| P5 Idempotent | Reads are pure. The fresh start is keyed and fenced on the expected conversation. The typed capture is consumed before any checkpoint. |
| P6 Honest results | An unknown cause is reported as unknown. A failed scan is an error, never zero questions. Every refusal has its code and next step. |
| P7 Nothing hidden | The operator reads questions and reach through the API. |
| P8 Deep modules | One derivation serves status, menu, list and the relay. |
| P11 Least privilege | No new authority. A question shows only intents the seat owns. The unknown-history fresh path is operator-only on the server (S4). |
| P12 Few dependencies | Standard library only. |
| P16 Deletion | Two hook indirections, the unused API hook and the stale "deferred" line are removed. |
| P17 Self-contained | Everything ships in the binary (C-008). |
| P18 Admin off agent surfaces | The relay shows commands and the operator profile prefix only. |
| Review rule | Fable builds. Per-WP: reviewer-renata on Opus 5.5 (a different model, same vendor, recorded). Codex runs post-plan and post-merge (high), and on the security WPs (medium). |
| Lean rule | Known limits are one line each. Two rounds per checkpoint. |

## Read path

```mermaid
flowchart LR
    rec[seats, join_intents, sessions] --> idx[one intent index per read]
    idx --> q[membership: questionsFor seat]
    q --> op1[GET /v1/seat/questions]
    q --> proj[operator status and menu: questions, reach]
    proj --> list[CLI seat list]
    op1 --> cliq[CLI seat questions: portable local forms, journal sentence]
    op1 --> wake[wake reader per seated binding, session bearer]
```

## Known limits

- **KL-1** Attended "terminal" reach is a label naming the machine.
- **KL-2** Session reads of `seat.status` carry no `questions` or `reach`. The bound session reads its questions directly.
- **KL-3** A seat's session that runs an operator choice through the CLI gets a plain `credential_missing` (entry-credential deferred).
- **KL-4** `late_launch` evidence is only what the journal holds. Off the seat's machine it stays unknown.
- **KL-5** In an answer race, the target command's own check decides.
- **KL-6** Detached reach can name attach for a provider that just died. Attach then refuses with the start command.
- **KL-7** An inconclusive stop leaves an `uncertain` seat with no seat-condition question until the deadline passes or the session departs (F6).

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-questions-01MAK6B2/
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
internal/membership/seat_questions.go      # derivation, index, choices, reach, op (new)
internal/membership/seats.go               # direct projection, all=true, exclusive unknown-history fence
internal/api/seat_entry_wiring.go          # delete wireSeatQuestions
internal/api/seat_questions_test.go        # entry-questions owner (server + CLI in process)
internal/cli/render.go                     # dispatch, attach hook, typed --seat S --new capture
internal/cli/seat_questions.go, seat_list.go, seat.go, commands.go, help.go
internal/cli/seat_attach.go                # argv attach with terminal streams (new)
internal/cli/start_decision.go             # consume-once --new branch and pre-write checks
internal/launcher/child.go                 # argv builder split from interactiveCommand
internal/wake/seat_questions.go, supervisor.go
docs/design/... (contracts, freeze.md, state-machines.md)
internal/contracttest/run/seat_entry.go, internal/contracttest/gates/...
internal/buildgate/gates_test.go           # one cap line per WP (see the flag below)
```

**Structure Decision**: single Go module. Each change sits in the package that owns the behaviour. Each new behaviour goes in its own new file, so that owned paths stay disjoint.

## Complexity Tracking

None.

## Implementation Concern Map

### IC-01 — D126 contracts

- **Purpose**: pin every new or changed shape before any code. That covers the D126 row, `replace_unknown_history`, the five flips, the new and extended cases, the operator status and menu expectations, the `seated` fixture, the counts and the driver move. The pins are regenerated last.
- **Relevant requirements**: FR-010, FR-006, C-004, C-006
- **Affected surfaces**: slice-4 and slice-4a contract files (seven slice-4 vector files, plus the fixture); freeze.md; gates and their testdata; `contracttest/run/seat_entry.go`
- **Sequencing/depends-on**: none
- **Risks**:
  - The existing operator expectations go red until IC-02 lands. That is the intended red-first order.
  - The exact operator-read subset of the 39 measured views (38 by the review's count) must be enumerated.

### IC-02 — Server: questions, menu, projection and the unknown-history fence (S1, S4)

- **Purpose**: derive and serve the questions, fill count and reach on operator reads from one intent index, accept `all`, and add the exclusive, operator-only fence.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004 (server), FR-005, FR-006, NFR-001, NFR-002, NFR-004, C-005
- **Affected surfaces**: `internal/membership/seat_questions.go`, `seats.go`, `internal/api/seat_entry_wiring.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: intent ownership, deriving the conditions, the fence negatives (F2, F3, F4) and error propagation.

### IC-03 — CLI: questions, list and dispatch

- **Purpose**: the real CLI entry points, numbered plain output, portable local forms, the journal sentence, `seat list`, the attach dispatch hook and the typed `--seat S --new` capture.
- **Relevant requirements**: FR-001, FR-003, FR-004, FR-005, Q5 condition 1
- **Affected surfaces**: `internal/cli/render.go`, `seat_questions.go`, `seat_list.go`, `seat.go`, `commands.go`, `help.go`; the entry-questions owner test in `internal/api`
- **Sequencing/depends-on**: IC-02
- **Risks**: the capture must not fire for a menu-selected seat.

### IC-04 — CLI: attach and the consumed `--new` (S3, S4)

- **Purpose**: the argv attach with terminal streams, and the client half of Q5 with its pre-write checks.
- **Relevant requirements**: FR-008, FR-006, NFR-005, Q5 conditions 1, 3 and 4
- **Affected surfaces**: `internal/cli/seat_attach.go`, `start_decision.go`, `internal/launcher/child.go`
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: the journal lock must be released before tmux runs. No checkpoint may keep the capture.

### IC-05 — Wake relay

- **Purpose**: the `!` line on the join menu and the continuity approval, plus a per-binding questions reader that uses the session bearer.
- **Relevant requirements**: FR-007
- **Affected surfaces**: `internal/wake/seat_questions.go`, `supervisor.go`
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: the reader must stop with the binding. `supervisor_test.go` pins the menu text.

### IC-06 — Acceptance and design status

- **Purpose**: verify the integrated caps and all vectors, remove the FR-011 line, and run the live acceptance.
- **Relevant requirements**: SC-001 to SC-004, NFR-001, NFR-003, NFR-005, FR-011
- **Affected surfaces**: `docs/design/state-machines.md`, the run record `docs/acceptance/seat-questions-stage-a.md`
- **Sequencing/depends-on**: IC-02 to IC-05
- **Risks**: the Q5 live fixture needs a test store. The Q1a recipe is checked first.

## Proposed work packages

`/spec-kitty.tasks` decides the final split. Estimates are in non-test lines. **Each WP raises its own package caps in `internal/buildgate/gates_test.go` by its measured delta, with the reason, in the commit that adds the lines** (F12): one cap line per package. WP06 only verifies.

| WP | Title | Owned paths | Depends on | Red then green | Estimate |
|---|---|---|---|---|---|
| WP01 | D126 contracts | slice-4 `surfaces.md`, `contract-tests.md`, `README.md`, `schemas/http/seat.configure.request.schema.json`, `vectors/{seat-entry,cli-start,hosted,seat-acceptance,seat-ready,seat}.json`, `vectors/fixtures/seated.json`; slice-4a `surfaces.md`, `contract-tests.md`, `README.md`, `vectors/seat-entry.json`; slice-1 `freeze.md`; `internal/contracttest/gates/{move_test.go,active_ids_test.go,testdata/slice4b-contract-pins.txt,testdata/freeze-rows.txt}`; `internal/contracttest/run/seat_entry.go` | — | Green: `TestMoves`, `TestSlice4aActiveVectors`, `TestFreezeRows`, pins. Red: the five vectors, the new cases and the updated operator expectations. | contracttest +1 (uncapped) |
| WP02 | Server: questions, menu, projection, fence (S1, S4) | `internal/membership/seat_questions.go`, `seat_questions_test.go`, `seats.go`, `seats_test.go`, `seat_restart_test.go`; `internal/api/seat_entry_wiring.go`; the membership and api cap lines | WP01 | Membership unit tests red-first: every kind and its conditions (the F6 controls), a different-agent intent (F5), stable id and `since`, access, count = length, reach and hosted `null`, scan error propagates. `unknown-history-fence` and every negative (F2, F3, F4). Turns green: `entry-question-access`, `entry-question-busy` and the updated operator expectations. | membership +236, api -2 |
| WP03 | CLI: questions, list, dispatch | `internal/cli/render.go`, `seat_questions.go`, `seat_questions_test.go`, `seat_list.go`, `seat_list_test.go` (`TestSeatListAndStatusPhases`), `seat.go`, `commands.go`, `help.go`; `internal/api/seat_questions_test.go` (`TestSeatQuestionsKindsAndAuthority`); the cli cap line | WP02 | Red, then green: `entry-questions` (all cases), and `entry-list` `phases` and `reach`. The capture test checks that a typed `--seat S --new` sets the option and a menu-selected seat doesn't. `entry-list` `attach` stays red until WP04. | cli +134 |
| WP04 | CLI: attach and the consumed `--new` (S3, S4) | `internal/cli/seat_attach.go`, `seat_attach_test.go`, `start_decision.go`, `start_decision_test.go`; `internal/launcher/child.go`, `child_test.go`; the cli and launcher cap lines | WP02, WP03 | Red, then green: `entry-list` `attach`, through the normal CLI entry, with the lock released and nothing written to the child's stdin; `entry-mode` `unknown-history-new`, whose negatives (menu-selected, internal `new: true`, off-machine, held, prerequisite failure) each leave the reference intact. `removed-unknown-history` (`start_decision_test.go:166`) stays green: a plain start is refused with zero mutations. | cli +95, launcher +4 |
| WP05 | Wake relay | `internal/wake/seat_questions.go`, `seat_questions_test.go` (`TestWakeSeatQuestionsBeforeAndAfterEnroll`), `supervisor.go`, `supervisor_test.go`; the wake cap line | WP02, WP03 | Red, then green: `entry-wake-questions` `before` (the join menu and the continuity approval, each with the `!` line) and `after` (one reader per seated binding, `Conversation` passed, outside the readiness gate, stopped with the binding, nothing relayed after the answer). The tool list is unchanged. | wake +52 |
| WP06 | Acceptance and design status | `docs/design/state-machines.md`, the run record `docs/acceptance/seat-questions-stage-a.md` | WP02–WP05 | The integrated size gate is checked (no cap edits). The FR-011 line is removed. All five vectors are green in the CI-faithful gate (SC-001). Quickstart Q1a–Q7 pass. | 0 |

Lanes:
- WP02 runs after WP01.
- WP03 runs after WP02.
- WP04 runs after WP03, and WP05 after WP04. All of WP02 to WP05 are in lane-b, because they share the cap file (finalize ownership check, 2026-12-24).
- WP03 and WP04 both raise the cli cap line, one after the other.

**Security-property WPs** get a Codex medium per-WP review in addition to renata: WP02 (S1, S4), WP03 (the S4 capture) and WP04 (S3, S4).

## Risks

- **Cap-line ownership (F12)**: four WPs edit one line each in `gates_test.go`, so their owned files overlap. This is flagged for the lead (see the report).
- **The F9 expectation subset**: if WP01 misses an operator status or menu view, an existing active vector stays red after WP02. WP02's lane runs the full slice-4 vectorgate before review.
- **The entry-questions owner move** (QD-12): if the lead keeps the D110 owner in `internal/membership`, the remote case can't be checked there.
- **A Q5 regression**: a fence or capture bug could replace a resumable conversation. WP02's and WP04's negatives cover this, and it is S4 for the post-merge review.
- **The Q1a recipe**: it is checked against `entry-role-grant` before the live run. If it fails, WP06 asks the lead.

## Deferrals (one line each)

- entry-credential (deferred, spec Out of Scope): about 70 CLI lines plus three schema edits, so not small (ruling Q3). The vector stays parked.
- A probe-based late-launch cause, or a stored consent result (ruling Q4).
- The attended backend's attach and its terminal identity (agent-bus#328).
- Hosted reach beyond an explicit `null`.
- The `{seat_machine, local}` reach form: every reach in this slice is machine-bound.
- The status page and the `seat_unready` alert (mission seat-entry-point-01MACZKV#FR-005).
- Autostart, which must never use `--new` (Q5 condition 6).
- An MCP or agent tool that answers a question (slice-4a D110).
- Removing the stale `cli/seat.restart.response.schema.json`.
- macOS and Windows behaviour beyond the CI vector gates (C-002).
