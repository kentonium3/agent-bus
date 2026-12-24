# Work Packages: Cheap logical time in the contract harness

**Mission** `harness-logical-time-01MAKR1A`. Planning base and merge target are `feat/harness-logical-time`. The completed feature goes into `main` through one PR. Scope: long clock jumps in slice 1 only.

**Inputs.** [Specification](spec.md), [plan](plan.md), [research](research.md), [data model](data-model.md), [catch-up](contracts/catch-up.md), [isolation](contracts/isolation.md), [comparison](contracts/comparison.md), [quickstart](quickstart.md).

**Order.** The proof comes before the change. WP03 is a gate: its verdict decides whether WP06 is built as planned.

**Hosted runs** belong to the orchestrator: a throwaway PR for Windows and macOS between WP06 and WP07, while the runner queue is quiet, and the runs for WP08. Implementers never push.

**Models.** Builder and reviewer are always different models, the reviewer the stronger one.

## Subtask Index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Red tests for the recording | WP01 |  |
| T002 | Recorder type and hooks | WP01 |  |
| T003 | Names for random values | WP01 |  |
| T004 | Say what is missing | WP01 |  |
| T005 | Gate flags | WP01 |  |
| T006 | Show that recording changes nothing | WP01 |  |
| T007 | Red tests with hand-made recordings | WP02 |  |
| T008 | Inventory first | WP02 |  |
| T009 | Noise per observation | WP02 |  |
| T010 | Order | WP02 |  |
| T011 | Paths | WP02 |  |
| T012 | Report and exit code | WP02 |  |
| T013 | Fix the reference | WP03 | [P] |
| T014 | List of vectors | WP03 | [P] |
| T015 | Two reference runs | WP03 | [P] |
| T016 | Fault script | WP03 | [P] |
| T017 | Run the faults | WP03 | [P] |
| T018 | Verdict | WP03 | [P] |
| T019 | Process clock that never goes back | WP04 | [P] |
| T020 | Delayed flush | WP04 | [P] |
| T021 | Pair of files in the api package | WP04 | [P] |
| T022 | Route: admission | WP04 | [P] |
| T023 | Route: replay | WP04 | [P] |
| T024 | Counting, logging and stopping | WP04 | [P] |
| T025 | Test over real TLS | WP04 | [P] |
| T026 | One list of items | WP05 |  |
| T027 | Files and imports | WP05 |  |
| T028 | Content of the program | WP05 |  |
| T029 | Behaviour | WP05 |  |
| T030 | Callers of the hook | WP05 |  |
| T031 | Show each check red | WP05 |  |
| T032 | Planner, tested against the loop | WP06 |  |
| T033 | Admission | WP06 |  |
| T034 | Executor | WP06 |  |
| T035 | Option and report | WP06 |  |
| T036 | Small permanent comparison | WP06 |  |
| T037 | Faults that must be caught | WP06 |  |
| T038 | Run slice 1 both ways | WP06 |  |
| T039 | Count of batches per shard | WP07 |  |
| T040 | Switch it on | WP07 |  |
| T041 | Tagged tests | WP07 |  |
| T042 | Workflow for the full comparison | WP07 |  |
| T043 | Weights | WP07 |  |
| T044 | README | WP07 |  |
| T045 | Commits | WP08 |  |
| T046 | Comparison on three systems | WP08 |  |
| T047 | Faults | WP08 |  |
| T048 | Times | WP08 |  |
| T049 | Isolation | WP08 |  |
| T050 | What was not shown | WP08 |  |

## Work Package WP01: Recorder (Priority: P1)

**Goal**: Write down everything a vector run shows, without changing the run.
**Independent Test**: A recorded run contains each step, log line and stored record; an unrecorded one is unchanged.
**Prompt**: [WP01-recorder.md](tasks/WP01-recorder.md)
**Requirement Refs**: FR-001, C-003, C-004

### Included Subtasks

T001 Red tests for the recording (WP01)
T002 Recorder type and hooks (WP01)
T003 Names for random values (WP01)
T004 Say what is missing (WP01)
T005 Gate flags (WP01)
T006 Show that recording changes nothing (WP01)

### Dependencies

None.

### Risks & Mitigations

- Reading the store while a controller still holds the lock. Hook in only after the process has ended.
- A step inside an inline schedule has its own pointer. Losing it would hide a missing assertion.

## Work Package WP02: Comparison tool (Priority: P1)

**Goal**: Say for each observation of a vector whether two runs agree.
**Independent Test**: Hand-made pairs with one difference each are all rejected at the right position.
**Prompt**: [WP02-comparison.md](tasks/WP02-comparison.md)
**Requirement Refs**: FR-001, FR-002, FR-003

### Included Subtasks

T007 Red tests with hand-made recordings (WP02)
T008 Inventory first (WP02)
T009 Noise per observation (WP02)
T010 Order (WP02)
T011 Paths (WP02)
T012 Report and exit code (WP02)

### Dependencies

Depends on WP01.

### Risks & Mitigations

- A tolerant tool makes the whole mission worthless. When in doubt, fail.
- A reason text can contain times or paths. Compare it after the same naming, never drop it.

## Work Package WP03: Reference runs and fault check (Priority: P1)

**Goal**: Check that today's harness is steady and whether a long-jump vector needs the clean-up pass.
**Independent Test**: The positive control in slice 5 is caught; every fault shows that it fired.
**Prompt**: [WP03-reference-run.md](tasks/WP03-reference-run.md)
**Requirement Refs**: FR-002, FR-003, SC-002, C-003, C-006

### Included Subtasks

T013 Fix the reference (WP03)
T014 List of vectors (WP03)
T015 Two reference runs (WP03)
T016 Fault script (WP03)
T017 Run the faults (WP03)
T018 Verdict (WP03)

### Dependencies

Depends on WP02.

### Risks & Mitigations

- The 30-second beat fires only in vectors that run longer than 30 s in real time. Report the real duration of each of the 20, slow machines included as a risk.
- Raw recordings stay outside the repository; only the report and small tables go in.

## Work Package WP04: Controller side of the batch (Priority: P1)

**Goal**: The test build replays a list of heartbeats through its ordinary handler.
**Independent Test**: 1,000 beats in one request leave the same records, log lines and counters as 1,000 single ones.
**Prompt**: [WP04-controller-seam.md](tasks/WP04-controller-seam.md)
**Requirement Refs**: FR-005, FR-008, FR-012, FR-013

### Included Subtasks

T019 Process clock that never goes back (WP04)
T020 Delayed flush (WP04)
T021 Pair of files in the api package (WP04)
T022 Route: admission (WP04)
T023 Route: replay (WP04)
T024 Counting, logging and stopping (WP04)
T025 Test over real TLS (WP04)

### Dependencies

Depends on WP02. WP03 can run at the same time.

### Risks & Mitigations

- The writer lock around the whole batch would deadlock.
- A panic in a beat must not leave the store without flush for the rest of the run.
- `ReadTimeout` is no problem once the body is read to its end; do not add code for it.

## Work Package WP05: Isolation check (Priority: P1)

**Goal**: Prove on every PR that the release program contains none of this.
**Independent Test**: The same search finds every item in the test build and none in the release build.
**Prompt**: [WP05-isolation.md](tasks/WP05-isolation.md)
**Requirement Refs**: FR-012, SC-006

### Included Subtasks

T026 One list of items (WP05)
T027 Files and imports (WP05)
T028 Content of the program (WP05)
T029 Behaviour (WP05)
T030 Callers of the hook (WP05)
T031 Show each check red (WP05)

### Dependencies

Depends on WP04.

### Risks & Mitigations

- A search for a text that does not exist anywhere passes forever. The tagged build is the control.
- Windows needs `.exe` and its own owner-only directory rights.

## Work Package WP06: Batch in the harness (Priority: P1)

**Goal**: Send long jumps as one request, replay everything else with today's loop.
**Independent Test**: A 72-hour jump takes at most 3 requests and leaves the same evidence as the replay.
**Prompt**: [WP06-batch-in-harness.md](tasks/WP06-batch-in-harness.md)
**Requirement Refs**: FR-003, FR-005, FR-006, FR-007, FR-008, FR-018, C-001, C-002, C-004

### Included Subtasks

T032 Planner, tested against the loop (WP06)
T033 Admission (WP06)
T034 Executor (WP06)
T035 Option and report (WP06)
T036 Small permanent comparison (WP06)
T037 Faults that must be caught (WP06)
T038 Run slice 1 both ways (WP06)

### Dependencies

Depends on WP03, WP05.

### Risks & Mitigations

- Beats are due while the controller is down. Today's loop then moves only the clock.
- An inline schedule asserts at the target before any sweep.
- Do not widen the list of step kinds to reach the 20 vectors without saying why the kind is harmless.

## Work Package WP07: CI wiring (Priority: P1)

**Goal**: Switch the fast path on for slice 1 and make sure it stays in use.
**Independent Test**: A set of shard results without any batch is refused for that operating system.
**Prompt**: [WP07-ci-wiring.md](tasks/WP07-ci-wiring.md)
**Requirement Refs**: FR-015, FR-019, NFR-005, SC-005

### Included Subtasks

T039 Count of batches per shard (WP07)
T040 Switch it on (WP07)
T041 Tagged tests (WP07)
T042 Workflow for the full comparison (WP07)
T043 Weights (WP07)
T044 README (WP07)

### Dependencies

Depends on WP06.

### Risks & Mitigations

- The branch `feat/ci-throughput` changes the same files and may or may not land. Do not take anything from it.
- The shard result has a limit of 15,000 bytes in the workflow. One more number fits; check it.

## Work Package WP08: Proof and receipt (Priority: P1)

**Goal**: File what was compared, on what, with which result, and what was not shown.
**Independent Test**: Every success criterion leads to a run or a table.
**Prompt**: [WP08-receipt.md](tasks/WP08-receipt.md)
**Requirement Refs**: FR-006, NFR-001, NFR-006, SC-001, SC-002, SC-003, SC-005, SC-006, C-007, C-009

### Included Subtasks

T045 Commits (WP08)
T046 Comparison on three systems (WP08)
T047 Faults (WP08)
T048 Times (WP08)
T049 Isolation (WP08)
T050 What was not shown (WP08)

### Dependencies

Depends on WP07.

### Risks & Mitigations

- Numbers from cancelled or partly repeated runs. GitHub copies finished jobs into the next attempt.
