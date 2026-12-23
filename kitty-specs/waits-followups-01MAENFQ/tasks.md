# Tasks: Declared waits follow-ups (#301)

**Mission**: `waits-followups-01MAENFQ` | **Planning/base branch**: `feat/waits-followups` | **Merge target**: `feat/waits-followups`, then a PR into `main`
**Inputs**: [spec.md](spec.md), [plan.md](plan.md) (with the 2026-12-22 amendments after the post-plan review), [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md)

Context-only reference: this mission works issue #301; "item N" is a row of the #301 triage.

**Models (C-007)**: every WP is implemented by Fable 5.2 and reviewed by Codex gpt-6.2-astra at high, so the implementer never reviews its own work. The post-merge review is Codex at xhigh.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Fail-first renewal steps in `wait-end.json` (FR-001), including the two changed spent-budget steps | WP01 | |
| T002 | Fail-first replay steps in `wait-end.json` (FR-002, option A) | WP01 | |
| T003 | Non-extending renewal in `renewWait` (FR-001) | WP01 | |
| T004 | Authority-only replay of a saved declaration, lease kept (FR-002) | WP01 | |
| T005 | Renew refusal command chosen by reason (FR-003) | WP01 | |
| T006 | Mutant runs for FR-001, FR-002, FR-003 | WP01 | |
| T007 | `surfaces.md`, `contract-tests.md`, D108 clause after the lead's go, freeze-row pin | WP01 | |
| T008 | Full CI-flag validation, size caps, repo total (WP01) | WP01 | |
| T009 | Widen the session-scoping test, red first (FR-011) | WP02 | [P] |
| T010 | Scoped `event report` example (FR-006) | WP02 | [P] |
| T011 | Retry-key reuse vs `--attempt` line in help and docs (FR-005) | WP02 | [P] |
| T012 | Known-limit lines for items 6, 7, 13 (FR-007) | WP02 | [P] |
| T013 | Remove `membership.Service.Current` (FR-004) | WP02 | [P] |
| T014 | Full CI-flag validation, size caps, repo total (WP02) | WP02 | |
| T015 | Assignee step for the ended-request read (FR-008) | WP03 | [P] |
| T016 | Stale renew and clear, departed `not_member` steps; credit the existing operator step (FR-010) | WP03 | [P] |
| T017 | Cross-project assertion in `roster-waits` (FR-009) | WP03 | [P] |
| T018 | Seated-lead `declared_by.seat` step in slice 4, if cheap (FR-009) | WP03 | [P] |
| T019 | Mutant checks, contract-test rows, gates (WP03) | WP03 | |
| T020 | Precondition: mission B merged; take `main` into the mission | WP04 | |
| T021 | `Requests.Holder` drops the seat return (FR-013) | WP04 | |
| T022 | Holder-is-live-lead step, if cheap (FR-014) | WP04 | |
| T023 | Recheck and document known limits 1, 2, 3, 8 (FR-015) | WP04 | |
| T024 | Full CI-flag validation, size caps, repo total (WP04) | WP04 | |

## Phase 1 - Behaviour fixes and contract

### WP01 - Renewal and replay fixes with the D108 clause

- **Prompt**: [tasks/WP01-renewal-replay-fixes.md](tasks/WP01-renewal-replay-fixes.md)
- **Goal**: a fresh, authorized session renewal of an open wait that does not extend its deadline returns the wait uncharged; a replayed declaration rechecks authority (lease kept for request subjects) but not a commitment's state or the awaited event; the renew refusal command is chosen by reason; D108 gains clauses (10) and (11) after the lead's go.
- **Priority**: P1. **Independent test**: the `wait-end` vector, run whole on a `contractclock` build.
- **Requirements**: FR-001, FR-002, FR-003, FR-012; NFR-001 to NFR-005; C-001, C-002, C-003, C-005, C-007.
- **Dependencies**: none.
- **Subtasks**:
  T001 Fail-first renewal steps in `wait-end.json` (WP01)
  T002 Fail-first replay steps in `wait-end.json` (WP01)
  T003 Non-extending renewal in `renewWait` (WP01)
  T004 Authority-only replay of a saved declaration, lease kept (WP01)
  T005 Renew refusal command chosen by reason (WP01)
  T006 Mutant runs for FR-001, FR-002, FR-003 (WP01)
  T007 `surfaces.md`, `contract-tests.md`, D108 clause, freeze-row pin (WP01)
  T008 Full CI-flag validation, size caps, repo total (WP01)
- **Sketch**: steps first (red on main) -> code -> mutants -> docs -> clause to lead -> clause commit -> gates.
- **Risks**: check order in `renewWait`; replay must still refuse a caller who lost the lease or the owner or lead role; the freeze-row pin must change only for D108.

## Phase 2 - Docs, cleanup and coverage (parallel with Phase 1)

### WP02 - Docs, help, dead method and scoping test

- **Prompt**: [tasks/WP02-docs-help-scoping.md](tasks/WP02-docs-help-scoping.md)
- **Goal**: fix the `event report` example, add the retry-key line and three known-limit lines, remove `membership.Service.Current`, and make the scoping test read every skill file and the collaboration doc.
- **Priority**: P2. **Independent test**: `go test ./internal/cli ./internal/membership`.
- **Requirements**: FR-004, FR-005, FR-006, FR-007, FR-011; NFR-001, NFR-004, NFR-005; C-007.
- **Dependencies**: none.
- **Subtasks**:
  T009 Widen the session-scoping test, red first (WP02)
  T010 Scoped `event report` example (WP02)
  T011 Retry-key reuse vs `--attempt` line in help and docs (WP02)
  T012 Known-limit lines for items 6, 7, 13 (WP02)
  T013 Remove `membership.Service.Current` (WP02)
  T014 Full CI-flag validation, size caps, repo total (WP02)
- **Risks**: the widened test must exempt documented operator forms only.

### WP03 - Cheap vector coverage

- **Prompt**: [tasks/WP03-vector-coverage.md](tasks/WP03-vector-coverage.md)
- **Goal**: pin the assignee ended-request read, stale renew and clear, departed `not_member`, the roster cross-project boundary and (if cheap) the seated-lead roster clause. The existing operator-on-request step (`waits.json` ~:829) is credited to FR-010.
- **Priority**: P3. **Independent test**: the slice-1 `waits` and `roster` vectors and the slice-4 gate.
- **Requirements**: FR-008, FR-009, FR-010; NFR-001, NFR-005; C-006, C-007; SC-004.
- **Dependencies**: none (amended 2026-12-22: WP03 tests behaviour already on main). It owns `waits.json`, not `wait-end.json`, so it does not collide with WP01's vector file.
- **Subtasks**:
  T015 Assignee step for the ended-request read (WP03)
  T016 Stale renew and clear, departed `not_member` steps (WP03)
  T017 Cross-project assertion in `roster-waits` (WP03)
  T018 Seated-lead step in slice 4, if cheap (WP03)
  T019 Mutant checks, contract-test rows, gates (WP03)
- **Risks**: slice-4 vector contents are pinned; drop T018 under C-006 if the pin or gate makes it more than a step.

## Phase 3 - After mission B

### WP04 - Holder seat, live-lead step and known limits after mission B

- **Prompt**: [tasks/WP04-after-mission-b.md](tasks/WP04-after-mission-b.md)
- **Goal**: drop the unused seat return of `Requests.Holder`, add the holder-is-live-lead step, and recheck then document (or record as moot) known limits 1, 2, 3 and 8.
- **Priority**: P3.
- **Requirements**: FR-013, FR-014, FR-015; NFR-001, NFR-004, NFR-005; C-004, C-006, C-007.
- **Dependencies**: WP01, WP02, WP03. **External dependency (outside this mission):** mission B, branch `feat/seat-lifecycle-resume`, must be merged into `main` before WP04 starts; the mission branch then takes `main`. Do not claim WP04 until the lead confirms B's merge.
- **Subtasks**:
  T020 Precondition: B merged; take `main` into the mission (WP04)
  T021 `Requests.Holder` drops the seat return (WP04)
  T022 Holder-is-live-lead step, if cheap (WP04)
  T023 Recheck and document known limits 1, 2, 3, 8 (WP04)
  T024 Full CI-flag validation, size caps, repo total (WP04)
- **Risks**: B may change `inactive.go`, lease release and `messaging/api.go`; a limit B made moot is recorded, not documented.

## Parallelization

WP01, WP02 and WP03 can run at once: their owned files do not overlap. WP01 owns `internal/buildgate/gates_test.go`, slice-1 `contract-tests.md` and the freeze-row pin; WP02 and WP03 edit `gates_test.go` or `contract-tests.md` only as a recorded out-of-map edit and rebase onto WP01 if it lands first. WP04 waits for all three and for mission B.

## MVP

WP01 delivers the two behaviour fixes.
