# Work Packages: Seat restart (vertical slice 2)

**Inputs**: `kitty-specs/seat-restart-01MAGJTN/`:
- spec.md: FR-001, FR-002, FR-003 and FR-005, with the 2026-12-23 amendments and scope split. FR-004 is deferred to agent-bus#338.
- plan.md: AD-1 to AD-7, KL-1 and KL-2, IC-01 to IC-04.
- research.md: R-1 to R-9. R-10 is adoption history only.
- data-model.md.
- contracts/contract-deltas.md: CD-1 to CD-7, under freeze row D121.
- quickstart.md: rows R1 to R5.

**Prerequisites**: the plan after two post-plan review rounds (Codex gpt-6.2-astra, high; research R-8 and R-9), and the lead's go for tasks, restart only (m-kb1rtrgku9000s60w5rmab65w9).

**Residual, named at the lead's direction (m-kb1rtrgku9000s60w5rmab65w9).** The round-2 plan folds had no third plan review. Those are AD-3 (stored lease key and restart-only helper), AD-5 (new reservation versus current binding), AD-6 and AD-7 (server-first fresh after re-registration, B's in-window refusals kept, and the eligibility recheck). The lead accepted this. They are covered by the per-WP reviews (Codex medium): WP02, WP04, WP03 and WP05 respectively.

**Branches**: the planning base and merge target are `feat/seat-restart`. Execution worktrees come from the computed lanes in `lanes.json`.

**Build gate**: implementation waits for mission C (seat-entry-point-01MACZKV) on main, a rebase of `feat/seat-restart` onto it, and a join-code slot. The lead says when.

**Implementation host**: Office4 (Go 1.27.4).

**Routing**: Fable 5.2 builds (implementer-ivan). Codex gpt-6.2-astra reviews each WP at medium effort. The post-merge whole-diff review is Codex at high effort. Never the same model on both sides.

**Tests**: required.
- WP01 lands every schema and vector first (charter P2). A vector that a later WP makes pass is marked "Expected red until WPnn." in `contract-tests.md`, and the owning WP removes the marker.
- Each behaviour WP writes its own Go tests red-first.

**Ownership**: no two WPs share a file. A WP owns the `_test.go` files beside the files it owns. Any out-of-map edit is minimal and recorded with `spec-kitty agent tasks add-history`.

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | seat.start reply schema: disposition, not_member | WP01 | [P] |
| T002 | seat.configure expected_conversation; catalogue codes and next steps | WP01 | [P] |
| T003 | entry-restart cases; move the adoption case out; un-park entry-mode | WP01 | |
| T004 | cli-attach launch-first and reconnect vectors; release-to-away vector | WP01 | [P] |
| T005 | runner TestSeatRestartUsesMissionB; gates exemptions; pending markers | WP01 | |
| T006 | freeze row D121 and pin | WP01 | |
| T007 | red tests: claims kept, no stale key, B's away effects | WP02 | |
| T008 | restart-only release helper | WP02 | |
| T009 | wire it into releaseLaunch for absent-evidence stop only | WP02 | |
| T010 | MAIN explicit-stop tests unchanged; remove markers | WP02 | |
| T011 | red tests: disposition per state, B refusals kept | WP03 | |
| T012 | resumeSeat through resumeDecision | WP03 | |
| T013 | disposition in the seat.start reply | WP03 | |
| T014 | fresh for a re-registered base | WP03 | |
| T015 | expected_conversation and eligibility recheck in configureSeat | WP03 | |
| T016 | remove WP03 markers | WP03 | |
| T017 | red tests: join-first vs current binding vs plain reconnect | WP04 | |
| T018 | decide new reservation vs current binding | WP04 | |
| T019 | order the calls in supervisor and attach | WP04 | |
| T020 | cli-attach vectors; remove markers; -race | WP04 | |
| T021 | red tests: auto-stop, probes, each disposition | WP05 | |
| T022 | auto-stop for a bound idle or working session | WP05 | |
| T023 | follow disposition; delete resumeWindow and the windows_test exception | WP05 | |
| T024 | seat.start before local preflight; recover and fresh paths | WP05 | |
| T025 | help line | WP05 | [P] |
| T026 | markers and the CLI vectors | WP05 | |
| T027 | scratch bus setup | WP06 | |
| T028 | rows R1 to R5 | WP06 | |
| T029 | lean audit and caps | WP06 | |
| T030 | run record | WP06 | |

## Phase 1: Contracts first

### WP01 - Restart contracts (tasks/WP01-restart-contracts.md)

- **Goal**: pin CD-1 to CD-7 before the behaviour changes. **Priority**: P1.
- **Independent test**: vectorgate green with pending markers.
- **Dependencies**: none.
- **Subtasks**:
  - T001 seat.start reply schema (WP01)
  - T002 seat.configure field and catalogue (WP01)
  - T003 entry-restart cases, adoption case moved, entry-mode un-parked (WP01)
  - T004 attach and lease vectors (WP01)
  - T005 runner and gates (WP01)
  - T006 freeze row D121 (WP01)
- **Risks**: the runner requires every named case, so the adoption case must move in the same change.

## Phase 2: Server and wake (parallel after WP01)

### WP02 - The restart release makes a live session away (tasks/WP02-restart-release-to-away.md)

- **Goal**: AD-3, claims kept across a restart. **Priority**: P1.
- **Dependencies**: WP01.
- **Subtasks**:
  - T007 red tests (WP02)
  - T008 helper (WP02)
  - T009 wiring (WP02)
  - T010 explicit-stop tests unchanged (WP02)
- **Risks**: a stale lease key; the fences must run before any change.

### WP03 - seat.start disposition (tasks/WP03-seat-start-disposition.md)

- **Goal**: AD-6 and AD-7 on the server. **Priority**: P1.
- **Dependencies**: WP01.
- **Subtasks**:
  - T011 red tests (WP03)
  - T012 resumeSeat via B (WP03)
  - T013 disposition (WP03)
  - T014 re-registered base (WP03)
  - T015 no overwrite and eligibility (WP03)
  - T016 markers (WP03)
- **Risks**: mapping an in-window refusal to fresh; overwrite (clause b).
- **Added 2026-12-23** (lead m-6j7u2dxpz4sbw5l79tgegv6gzf, m-ypod9i55sr1wu7lk2fvtwcd2g1): T012's room check uses agent-bus#252's `roleOccupancy`, tested under T011; WP03 waits for agent-bus#252 on main if it has not landed.
- **Added 2026-12-23** (lead m-we5qsspwr7h2yupd04rrj2duv2): `retired-resume-slot-taken`, moved by agent-bus#252 into `entry-restart`, comes back green with its expectation unchanged (`not_member`, `session_retired`). WP01 keeps it as a named case; WP03 turns it green (T011, T016).

### WP04 - Wake: launch-bound join first (tasks/WP04-wake-launch-join-first.md)

- **Goal**: AD-5. **Priority**: P1.
- **Dependencies**: WP01.
- **Subtasks**:
  - T017 red tests (WP04)
  - T018 new vs current (WP04)
  - T019 call order (WP04)
  - T020 vectors (WP04)
- **Risks**: an ordinary reconnect must stay unchanged.

## Phase 3: CLI

### WP05 - CLI: one command restarts a seat (tasks/WP05-cli-start-restart.md)

- **Goal**: AD-1, AD-2, plus the CLI side of AD-6 and AD-7. Also deletes C's resumeWindow and its exception (lead m-gs43ljlcinhsk9kvinhak67mx4). **Priority**: P1.
- **Dependencies**: WP02, WP03, WP04.
- **Subtasks**:
  - T021 red tests (WP05)
  - T022 auto-stop (WP05)
  - T023 disposition and deletions (WP05)
  - T024 recover and fresh (WP05)
  - T025 help (WP05)
  - T026 vectors (WP05)
- **Risks**: KL-1 (the probe can lie); the windows test must pass with zero exceptions.

## Phase 4: Acceptance

### WP06 - Restart acceptance and lean audit (tasks/WP06-restart-acceptance.md)

- **Goal**: SC-001, SC-002, SC-004 and NFR-001 to NFR-003, live on a scratch bus. **Priority**: P1.
- **Dependencies**: WP05.
- **Subtasks**:
  - T027 setup (WP06)
  - T028 rows R1 to R5 (WP06)
  - T029 lean audit (WP06)
  - T030 run record (WP06)
- **Risks**: the HOME split (KL-2) and the tmux pin (agent-bus#329) are handled in the run sheet.

## Deferred

FR-004 (adoption), User Story 3, SC-003 and C-003 belong to agent-bus#338, a separate full mission. They have no WP here. C-005 (restart before adoption) is satisfied by the split.

## MVP

WP01 to WP05 is the whole restart. WP06 is its acceptance and the ship point.

## Analysis fold, 2026-12-23 (lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-report fe03f994)

- I1: `disposition` goes on every OK `seat.start` reply (`resume` or `fresh`), and on the fresh-eligible resume refusal (`fresh`) and the revoked-base refusal (`recover`) as `refusal_data.disposition`. No other refusal carries it. Owners: WP01 T001 and WP03 T013.
- U1: `session.stop` gains an optional `release: "restart"`, a frozen request change recorded in D121 (WP01 T002 and T006). WP02 T009 keys the away release on it, and WP05 T022 sends it. Explicit stops are unchanged.
- U2 and C1: WP01 owns slice-1 `common.schema.json` (the reason enum and `refusal_data`), the `session.stop` request schema, the slice-4 README and the three gate pin files.
- I2: the drivers keep their existing mappings. WP06 writes `TestSeatRestartUsesMissionB`, and WP05 adds `entry-mode`'s case subtests. The pending vectors stay red on the mission branch until their owner lands, as in mission C.
- U3: WP03 T014 decides fresh or recover from the identity registry, not a caller base.
- I3: WP06 is the only editor of `internal/buildgate/gates_test.go`. Every other WP records its measured delta, and only that delta may be red in its lane. This was chosen as the option with no lane conflicts: owned files must be disjoint, so a per-WP cap owner would need the same file in two WPs.
- I4: User Story 3 and the adoption edge cases moved to deferred.md. FR-005's adoption wording is deferred by a dated amendment in spec.md.
- I5: plan AD-1 amended. The `seat restart` surfaces stay parked with adoption under agent-bus#338.
- I6: `windows_test.go` removed from WP05's `create_intent`. I7: line drift only, no change.

## Analysis-2 fold, 2026-12-23 (lead m-gx98fuwuvmnb9n8vhszmrqnm8j; second analysis, 0 high)

- I2: every `entry-restart` case is "Expected red until WP06.". WP02 and WP03 prove their cases with named unit tests. `release-to-away` lives in slice-1 `session-away.json` (WP01-owned) and turns green in WP02. WP06's membership driver asserts the server side; the CLI side is pinned by WP05.
- I8: plan AD-3 and AD-7 amended to match the `release: "restart"` marker and the registry-based fresh-or-recover decision.
- I9, I10, I11 and I12: WP01's superseded lines marked; the lease vector placed; the closed Go request shapes named in WP02 and WP03; the Definitions of Done list the two allowed reds.
- I7: `conversation_ref` named; the other line drift is left as is.
