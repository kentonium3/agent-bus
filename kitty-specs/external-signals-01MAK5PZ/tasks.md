# Work Packages: External signals: a host service can tell the bus

**Inputs**: `spec.md`, `plan.md` (IC-01 to IC-08), `research.md`, `data-model.md`, `contracts/signals.md`, `quickstart.md`
**Planning base and merge target**: `feat/external-signals`
**Models**: Claude Fable 5.2 implements. A different Claude model reviews each package. Codex reviews the post-merge diff at high effort, with the producer credential named as the security topic.
**Tests**: required.

**On hold:** building starts only when the project lead says so. Kent's choice of the default policy changes one constant in WP03 and one line in the guide, so no package waits for it.

## Order

```mermaid
flowchart LR
  WP01[WP01 contracts] --> WP02[WP02 store and shapes]
  WP02 --> WP04[WP04 credential and limits]
  WP03[WP03 policy setting] --> WP05
  WP04 --> WP05[WP05 reports] --> WP06[WP06 timers and status] --> WP07[WP07 commands]
  WP02 --> WP08[WP08 wake, skill, guide]
  WP07 --> WP09[WP09 end to end]
  WP08 --> WP09
```

- **In parallel:** WP03 beside WP01, WP02 and WP04. WP08 beside WP04 to WP07.
- **Security core:** WP04, which lands before anything can use it.
- **Format number:** WP02 checks `main` first. Whichever of this mission and seat adoption lands first takes format 8.
- **Smallest useful result:** all nine. Without WP07 no producer can report, and without WP06 a silent lead would leave its seats uninformed.

No two packages own the same file. An edit outside a package's files is recorded with `spec-kitty agent tasks add-history`. Subtask rows are reference rows; completion goes through `spec-kitty agent tasks mark-status`.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Operation schemas | WP01 |  |
| T002 | Alert and stored shapes | WP01 |  |
| T003 | Closed lists in slice 5 | WP01 |  |
| T004 | Vectors | WP01 |  |
| T005 | Prose and row D128 | WP01 |  |
| T006 | Pins | WP01 |  |
| T007 | Take the format number | WP02 |  |
| T008 | The step | WP02 |  |
| T009 | Migration tests | WP02 |  |
| T010 | The signal record and shared names | WP02 |  |
| T011 | Publish a signal message | WP02 |  |
| T012 | The group | WP03 | [P] |
| T013 | Defaults and lookup | WP03 | [P] |
| T014 | Reach manager through governance | WP03 | [P] |
| T015 | Check command and guide | WP03 | [P] |
| T016 | The credential | WP04 |  |
| T017 | Who may call what | WP04 |  |
| T018 | Same host only | WP04 |  |
| T019 | Lockout class | WP04 |  |
| T020 | Security tests | WP04 |  |
| T021 | One reconcile function | WP05 |  |
| T022 | The emit operation | WP05 |  |
| T023 | Levels | WP05 |  |
| T024 | Who is told | WP05 |  |
| T025 | Sequences | WP05 |  |
| T026 | The three timers | WP06 |  |
| T027 | The lead step | WP06 |  |
| T028 | A lead arrives | WP06 |  |
| T029 | Start-up and restarts | WP06 |  |
| T030 | Expiry | WP06 |  |
| T031 | Status | WP06 |  |
| T032 | Issue and revoke | WP07 |  |
| T033 | Emit | WP07 |  |
| T034 | Bounded retry | WP07 |  |
| T035 | Status output | WP07 |  |
| T036 | Class and surfaces | WP07 |  |
| T037 | Name the signal | WP08 | [P] |
| T038 | Agent guidance | WP08 | [P] |
| T039 | Setup guide | WP08 | [P] |
| T040 | The main sequence | WP09 |  |
| T041 | Restore and policy | WP09 |  |
| T042 | Measure | WP09 |  |
| T043 | Close-out | WP09 |  |

## WP01: Contracts, vectors and decision row D128

**Prompt**: `tasks/WP01-contracts-and-row-d128.md`
**Goal**: The schemas, vectors, prose and row D128 describe the finished behaviour before any product code changes.
**Independent test**: `go run ./cmd/contract-test validate` passes for every slice package, the gates under `internal/contracttest/gates` pass, and the completion note lists each new vector as red with the package that turns it green.
**Dependencies**: none
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-022, FR-026, C-003, C-005

T001 Operation schemas (WP01)
T002 Alert and stored shapes (WP01)
T003 Closed lists in slice 5 (WP01)
T004 Vectors (WP01)
T005 Prose and row D128 (WP01)
T006 Pins (WP01)

## WP02: Store format step and stored shapes

**Prompt**: `tasks/WP02-store-format-and-stored-shapes.md`
**Goal**: The store can hold signals, producer credentials and signal alerts, and a store of the previous format migrates without losing anything.
**Independent test**: a store written by the previous format's last build migrates, reopens and keeps every row; the frozen and live shapes agree; and one signal message can be published to several sessions in one transaction.
**Dependencies**: Depends on WP01
**Requirement Refs**: FR-004, FR-013, FR-015, C-003, C-004, C-006, NFR-003

T007 Take the format number (WP02)
T008 The step (WP02)
T009 Migration tests (WP02)
T010 The signal record and shared names (WP02)
T011 Publish a signal message (WP02)

## WP03: Delivery policy in the admin settings

**Prompt**: `tasks/WP03-delivery-policy-setting.md`
**Goal**: The admin can turn a signal type on and choose who hears each level, and mistakes are reported like any other settings mistake.
**Independent test**: `"signal_delivery": {"power": {}}` resolves to the two defaults, each policy can be set, and every invalid form is reported with its place and reason.
**Dependencies**: none
**Requirement Refs**: FR-006, FR-007, C-007, NFR-005, SC-004

T012 The group (WP03)
T013 Defaults and lookup (WP03)
T014 Reach manager through governance (WP03)
T015 Check command and guide (WP03)

## WP04: Producer credential and its limits

**Prompt**: `tasks/WP04-producer-credential-and-limits.md`
**Goal**: A new kind of caller exists that can do one thing, from one host, and whose failures touch nobody else.
**Independent test**: all seven security tests below exist, each was seen to fail first, and they pass.
**Dependencies**: Depends on WP02
**Requirement Refs**: FR-018, FR-019, FR-020, FR-021, NFR-004, SC-005

T016 The credential (WP04)
T017 Who may call what (WP04)
T018 Same host only (WP04)
T019 Lockout class (WP04)
T020 Security tests (WP04)

## WP05: Reports: levels, order and who is told

**Prompt**: `tasks/WP05-reports-and-recipients.md`
**Goal**: A report changes the stored level correctly, and the right sessions are told in the same transaction.
**Independent test**: every rule in "Applying a report" and "Sending a level" has a test, and the contract vectors that need no timer pass.
**Dependencies**: Depends on WP02, Depends on WP03, Depends on WP04
**Requirement Refs**: FR-001, FR-002, FR-003, FR-005, FR-006, FR-008, FR-010, FR-011, FR-013, FR-023, NFR-002, C-001, C-002

T021 One reconcile function (WP05)
T022 The emit operation (WP05)
T023 Levels (WP05)
T024 Who is told (WP05)
T025 Sequences (WP05)

## WP06: Timers, lead arrival, start-up and status

**Prompt**: `tasks/WP06-timers-lead-arrival-status.md`
**Goal**: Seats are told when a lead doesn't take charge, lower levels settle, silence expires, and none of it is lost or repeated across a restart.
**Independent test**: every timed rule and start-up case has a test, `signal.status` matches the messages sent, and all vectors in `signals.json` pass.
**Dependencies**: Depends on WP05
**Requirement Refs**: FR-009, FR-012, FR-014, FR-015, FR-016, FR-022, NFR-001, NFR-003, SC-001, SC-002, SC-003

T026 The three timers (WP06)
T027 The lead step (WP06)
T028 A lead arrives (WP06)
T029 Start-up and restarts (WP06)
T030 Expiry (WP06)
T031 Status (WP06)

## WP07: Signal commands

**Prompt**: `tasks/WP07-signal-commands.md`
**Goal**: The admin can issue, revoke and inspect, and a host hook needs one line that works in an account holding nothing but its own secret.
**Independent test**: all four commands work against a scratch controller, `signal emit` works from a home directory with no stored credential, and none of the four appears on an everyday surface.
**Dependencies**: Depends on WP06
**Requirement Refs**: FR-001, FR-003, FR-005, FR-018, FR-022, NFR-004, NFR-005, SC-005

T032 Issue and revoke (WP07)
T033 Emit (WP07)
T034 Bounded retry (WP07)
T035 Status output (WP07)
T036 Class and surfaces (WP07)

## WP08: Wake event, agent guidance and setup guide

**Prompt**: `tasks/WP08-wake-event-skill-and-guide.md`
**Goal**: An agent can tell a power warning from routine mail before reading its inbox, knows what to do, and the admin can set the whole thing up from one page.
**Independent test**: a pending signal is named in the wake event, the skill explains each level without naming a setting or admin command, and the guide has been followed once on a scratch bus.
**Dependencies**: Depends on WP02
**Requirement Refs**: FR-017, FR-024, FR-025, NFR-005, C-001

T037 Name the signal (WP08)
T038 Agent guidance (WP08)
T039 Setup guide (WP08)

## WP09: End to end on a scratch bus, and close-out

**Prompt**: `tasks/WP09-end-to-end-and-closeout.md`
**Goal**: The quickstart runs on a real scratch bus, and the mission is ready for its pull request.
**Independent test**: the end-to-end test passes, the CI-faithful gates show zero product failures, and the measured wake delay is recorded.
**Dependencies**: Depends on WP07, Depends on WP08
**Requirement Refs**: NFR-001, NFR-003, NFR-006, SC-001, SC-002, SC-003, SC-004, C-010

T040 The main sequence (WP09)
T041 Restore and policy (WP09)
T042 Measure (WP09)
T043 Close-out (WP09)
