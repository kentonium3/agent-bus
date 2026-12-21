# Tasks: Go status line

**Mission**: go-statusline-01MAAR8K
**Planning/base branch**: feat/go-statusline
**Merge target**: feat/go-statusline, then a PR into main
**Scope**: FR-001 to FR-010, NFR-001 to NFR-005, C-001 to C-004, SC-001 to SC-003 (agent-bus#223).

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | `wake.self` operation, registered | WP01 | |
| T002 | Unit tests: own record and caller isolation | WP01 | |
| T003 | Pipeline tests: no renewal, write boundary, expiry, lapse on schedule | WP01 | |
| T004 | Route table and measured size budget | WP01 | |
| T005 | Verify; red and green evidence | WP01 | |
| T006 | slice-4a operation text and HTTP schemas | WP02 | |
| T007 | Vectors, contract-tests rows, frozen and active IDs | WP02 | |
| T008 | slice-5 enums and slice-4b pins | WP02 | |
| T009 | slice-1 command row, renewal exception, D94 and pin | WP02 | |
| T010 | target-design and roadmap | WP02 | |
| T011 | Verify contract gates and vectors | WP02 | |
| T012 | Private `wake.self` descriptor and public `statusline` command; table counts | WP03 | |
| T013 | Status-line handler: input, local state, back-off, one bounded call, rendering | WP03 | |
| T014 | Line tests | WP03 | |
| T015 | Timing, stdin and back-off tests | WP03 | |
| T016 | CLI schema, cli budget, verify, setting blocks for the PR | WP03 | |

## WP01 — Non-renewing self read `wake.self` (IC-01)

- **Goal**: the caller's presence and readiness with no renewal and no session or lease change, proven through the real pipeline, including lapse on schedule.
- **Priority**: P1.
- **Independent test**: `go test ./internal/status/ ./internal/api/ -count=1` passes, and `PureRead: false` fails the lease and lapse tests.
- **Prompt**: [tasks/WP01-wake-self-operation.md](tasks/WP01-wake-self-operation.md)
- **Dependencies**: none.

T001 `wake.self` operation (WP01)
T002 Unit tests (WP01)
T003 Pipeline lease and lapse tests (WP01)
T004 Route table and budget (WP01)
T005 Verify (WP01)

## WP02 — Contract package and design text (IC-01 contract, IC-03 docs)

- **Goal**: the frozen contract and design documents describe `wake.self` and `agent-bus statusline`, and every gate is green.
- **Priority**: P1.
- **Independent test**: `go test ./internal/contracttest/... -count=1` and the slice-4a vectors pass, and `TestFreezeRows` passes with D94.
- **Prompt**: [tasks/WP02-contract-and-design-text.md](tasks/WP02-contract-and-design-text.md)
- **Dependencies**: WP01.

T006 slice-4a text and schemas (WP02)
T007 Vectors and ID gates (WP02)
T008 slice-5 enums and slice-4b pins (WP02)
T009 slice-1 text and D94 (WP02)
T010 Design documents (WP02)
T011 Verify (WP02)

## WP03 — Status-line command (IC-02)

- **Goal**: `agent-bus statusline` prints one honest line within 2.5 s, sends at most one bounded request to the provisioned destination, and backs off after `unauthenticated`.
- **Priority**: P1.
- **Independent test**: `go test ./internal/cli/ -run 'Statusline|TestCommandTable' -count=1` passes, and removing the 2 s context fails the timing test.
- **Prompt**: [tasks/WP03-statusline-command.md](tasks/WP03-statusline-command.md)
- **Dependencies**: WP01, WP02 (the CLI schema sits beside the WP02 package files; the command text in slice-4a is WP02's).

T012 Definitions (WP03)
T013 Handler (WP03)
T014 Line tests (WP03)
T015 Bounds and back-off tests (WP03)
T016 Schema, budget, verify (WP03)

## Parallelism and risks

- The WPs run one after another (WP01, then WP02, then WP03), because each needs the one before it.
- D94's position depends on whether PR #235 (D93) has merged first.
- `internal/buildgate/gates_test.go` is owned by WP01. WP03 raises the cli cap there as a recorded out-of-map edit.
