# Work Packages: Seat list and seat questions

**Inputs** (`kitty-specs/seat-questions-01MAK6B2/`):
- spec.md: FR-001 to FR-011, NFR-001 to NFR-005, C-001 to C-008 and SC-001 to SC-004, with the dated FR-006 correction.
- plan.md: AD-1 to AD-11, KL-1 to KL-7, IC-01 to IC-06.
- research.md: R-1 to R-14. R-14 is the post-plan findings disposition.
- data-model.md.
- contracts/contract-deltas.md: QD-1 to QD-12, under freeze row D126.
- quickstart.md: rows Q1a to Q7.

**Prerequisites**: the plan after the Codex high post-plan review, with F1–F12 folded in (research R-14). Lead answers of 2026-12-24:
- each WP raises its own cap line, and lane computation handles the shared `gates_test.go`;
- the `entry-questions` owner moves to `internal/api`, recorded in D126;
- WP01 lists every expectation it updates;
- WP06 asks for a fixture if Q1a fails;
- KL-3 stays a known limit.

**Branches**: the planning base and the merge target are both `feat/seat-questions`. Execution worktrees come from the lanes computed in `lanes.json`. Push the lane branch at every WP boundary.

**Implementation host**: Office4. Go 1.27.4 through `PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`. Run tests under `nice -n 19` with `-p 16`.

**Routing**:
- The implementer is claude on Fable 5.2 (implementer-ivan).
- The per-WP reviewer is reviewer-renata on Opus 5.5: a different model, same vendor, recorded as such.
- Codex gpt-6.2-astra also reviews WP02, WP03 and WP04 at medium effort.
- Codex post-merge (high) covers the whole diff, with **S4** named as a security property.
- Never the same model on both sides.

**Tests**: required.
- WP01 lands every schema, vector, expectation and freeze row first (charter P2), and regenerates the pins last.
- Each behaviour WP writes its own Go tests red-first.

**Red-until record**: kept here, not in pinned files.

| Red after WP01 | Turned green by |
|---|---|
| `entry-question-access`, `entry-question-busy`, `entry-restart` `unknown-history-fence`, and the updated operator status/menu expectations | WP02 |
| `entry-questions` (all cases), `entry-list` `phases` and `reach` | WP03 |
| `entry-mode` `unknown-history-new`, `entry-list` `attach` | WP04 |
| `entry-wake-questions` | WP05 |

**Ownership**:
- A WP owns the `_test.go` files beside the files it owns.
- `internal/buildgate/gates_test.go` is shared by WP02, WP03, WP04 and WP05. Each WP edits only its own package's cap line, in the commit that adds the lines (lead, 2026-12-24).
- Any other out-of-map edit is minimal and recorded with `spec-kitty agent tasks add-history`.

**Security properties**:
- S1: only the operator or the bound session reads a seat's questions.
- S2: no choice is executed on read or relay.
- S3: attach sends no input and adds no authority.
- S4: the unknown-history fresh path is operator-only, typed, consumed once, and fenced on the server (Q5 conditions 1 to 6).

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Slice-4 surfaces text: CLI rows, D126 read/reach/restart, D121 paragraph | WP01 | |
| T002 | `seat.configure` request schema: `replace_unknown_history` | WP01 | [P] |
| T003 | Slice-4 vector flips and new or extended cases | WP01 | |
| T004 | Operator status/menu expectations and the `seated` fixture, listed one by one | WP01 | |
| T005 | Slice-4a surfaces, vector flip and counts | WP01 | [P] |
| T006 | D126 freeze row, counts, owner column, driver move | WP01 | |
| T007 | Gates un-parked, then pins and freeze rows regenerated last | WP01 | |
| T008 | Red tests: kinds, ownership, controls, stability, choices, access, projection, fence | WP02 | |
| T009 | Intent index, ownership and derivation | WP02 | |
| T010 | Choices and reach | WP02 | |
| T011 | The `seat.questions` op and access | WP02 | |
| T012 | Operator-only projection, menu `all`, single index, hooks removed | WP02 | |
| T013 | Exclusive unknown-history fence (S4) | WP02 | |
| T014 | Membership and api caps in the same commit | WP02 | |
| T015 | Red tests: api owner test, list test, capture test | WP03 | |
| T016 | Command definitions, classes, help | WP03 | |
| T017 | `render.go` dispatch, attach hook, typed capture | WP03 | |
| T018 | `seat questions`: portable local forms, journal sentence, plain output | WP03 | |
| T019 | `seat list [--all]` | WP03 | |
| T020 | CLI cap in the same commit | WP03 | |
| T021 | Red tests: `unknown-history-new` and negatives, attach | WP04 | |
| T022 | Launcher argv split | WP04 | |
| T023 | `seat attach` | WP04 | |
| T024 | Consumed `--new` branch with pre-write checks | WP04 | |
| T025 | CLI and launcher caps in the same commit | WP04 | |
| T026 | Red tests: `before` and `after` | WP05 | |
| T027 | The `!` line and one renderer, including continuity approval | WP05 | |
| T028 | Per-binding questions reader | WP05 | |
| T029 | Wake cap in the same commit | WP05 | |
| T030 | Design status line | WP06 | |
| T031 | Integrated verification | WP06 | |
| T032 | Live acceptance, Q1a to Q7 | WP06 | |
| T033 | Lean audit | WP06 | |

## Phase 1: Contracts first

### WP01 - D126 contracts (tasks/WP01-d126-contracts.md)

**Summary**: every D126 contract edit before code: surfaces, schema, vector flips and cases, the operator expectations, slice 4a, the freeze row, the driver move, the gates, and the pins last. Priority P1. Independent test: the contract gates are green.

T001 Slice-4 surfaces text (WP01)
T002 seat.configure request schema (WP01)
T003 Slice-4 vector flips and cases (WP01)
T004 Operator expectations and seated fixture, listed one by one (WP01)
T005 Slice 4a (WP01)
T006 Freeze row, counts, owner, driver (WP01)
T007 Gates, then pins last (WP01)

**Implementation sketch**: write the text (T001, T002, T005), then the vectors (T003, T004), then the row and the counts (T006), then the gates and the pins (T007).
**Dependencies**: none.
**Risks**: a missed operator expectation; pins regenerated too early.
**Estimate**: about 1 non-test line (contracttest, uncapped).

## Phase 2: Server

### WP02 - Server: questions, menu, projection and fence (tasks/WP02-server-questions-and-fence.md)

**Summary**: membership derives and serves seat questions, adds count and reach to operator reads from one intent index, accepts `all`, and holds the exclusive, operator-only unknown-history fence. Priority P1. Independent test: membership unit tests plus `entry-question-access`, `entry-question-busy` and `entry-restart`.

T008 Red tests (WP02)
T009 Intent index, ownership, derivation (WP02)
T010 Choices and reach (WP02)
T011 seat.questions op (WP02)
T012 Projection, menu, hooks (WP02)
T013 Unknown-history fence (WP02)
T014 Caps (WP02)

**Dependencies**: Depends on WP01.
**Risks**: intent leakage (F5); fence fall-through (F2).
**Estimate**: membership +236, api -2.

## Phase 3: CLI and wake

### WP03 - CLI: questions, list, dispatch and capture (tasks/WP03-cli-questions-list-dispatch.md)

**Summary**: the real CLI entry points for `seat questions` and `seat list`, plain output, portable local forms, the journal sentence, the attach dispatch hook and the typed `--seat S --new` capture. Priority P1. Independent test: `entry-questions`, and `entry-list` `phases` and `reach`.

T015 Red tests (WP03)
T016 Definitions, classes, help (WP03)
T017 Dispatch, hook, capture (WP03)
T018 seat questions (WP03)
T019 seat list (WP03)
T020 Cap (WP03)

**Dependencies**: Depends on WP02.
**Risks**: the capture firing for a menu-selected seat (F1).
**Estimate**: cli +134.

### WP04 - CLI: attach and the consumed --new (tasks/WP04-cli-attach-and-new.md)

**Summary**: a thin argv attach with terminal streams, and the client half of Q5: consume the capture once, check the machine, hold and prerequisites, then `freshStart` with `replace_unknown_history`. Priority P2. Independent test: `entry-mode` `unknown-history-new` and `entry-list` `attach`.

T021 Red tests (WP04)
T022 Launcher argv split (WP04)
T023 seat attach (WP04)
T024 Consumed --new branch (WP04)
T025 Caps (WP04)

**Dependencies**: Depends on WP02 and WP03.
**Parallel**: no; WP05 follows it (shared cap file, ownership check, 2026-12-24).
**Risks**: the capture surviving into a checkpoint; holding the journal lock during tmux.
**Estimate**: cli +95, launcher +4.

### WP05 - Wake: relay seat questions (tasks/WP05-wake-question-relay.md)

**Summary**: the `!` line and one renderer for the join menu and the continuity approval; one questions reader per seated binding using the session bearer. Priority P2. Independent test: `entry-wake-questions`.

T026 Red tests (WP05)
T027 The ! line and one renderer (WP05)
T028 Per-binding reader (WP05)
T029 Cap (WP05)

**Dependencies**: Depends on WP02, WP03 and WP04.
**Parallel**: no; follows WP04 (shared cap file, ownership check, 2026-12-24).
**Risks**: a reader outliving its binding; operator bearer use.
**Estimate**: wake +52.

## Phase 4: Acceptance

### WP06 - Acceptance, integrated verification and design status (tasks/WP06-acceptance-and-status.md)

**Summary**: the state-machines line, integrated gates and vectors, the live Q1a to Q7 run and the lean audit. No cap edits. Priority P1. Independent test: `docs/acceptance/seat-questions-stage-a.md`.

T030 Design status (WP06)
T031 Integrated verification (WP06)
T032 Live acceptance (WP06)
T033 Lean audit (WP06)

**Dependencies**: Depends on WP02, WP03, WP04 and WP05.
**Risks**: the Q1a recipe (ask the lead if it fails).
**Estimate**: 0.

## Deferred

- entry-credential (deferred, spec Out of Scope): about 70 CLI lines plus three schema edits, so not small (ruling Q3). The vector stays parked.

## MVP

WP01 to WP03 give `seat questions`, `seat list` and the D126 question. WP04 makes the D126 choice runnable (agent-bus#361 done-when) and adds attach. WP05 adds the relay.
