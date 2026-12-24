# Work Packages: Admin settings file and admin role

**Inputs**: `spec.md`, `plan.md` (AD-1 to AD-13, IC-01 to IC-10), `research.md`, `data-model.md`, `contracts/surfaces.md`, `quickstart.md`
**Planning base and merge target**: `feat/admin-settings`
**Models**: Claude Fable 5.2 implements, with Opus 5.5 as fallback. Codex `gpt-6.2-astra` reviews each package at high and the post-merge diff at xhigh.
**Tests**: required.

## Order

- **Phase A, can start now:** WP01 and WP02. They touch little that the sibling missions change.
- **Phase B, on hold:** WP03 to WP12 start after mission C is on `main`, `main` is brought into this mission's branch, and the lead confirms the store format number (C-006).
- **Phase C:** WP13 closes the mission.
- **Parallel after WP04:** WP05, WP06 and WP08. WP07 and WP12 follow WP06, while WP09 needs WP05 and WP08.
- **Change from the plan:** IC-02 was to follow IC-01. WP01 carries its own schema instead, so the shared pins are regenerated once, after the rebase.
- **Conditions from the plan review:** the Codex briefs for WP07 (AD-2) and WP11 (AD-7) name their round 2 blocker as the first check. WP11 has a crash rehearsal for every row of the AD-7 recovery table.

No two packages own the same file. An edit outside a package's files is recorded with `spec-kitty agent tasks add-history`. Subtask rows are reference rows; completion goes through `spec-kitty agent tasks mark-status`.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Schema and types | WP01 | |
| T002 | Complete validation | WP01 | |
| T003 | Effective values | WP01 | |
| T004 | Warnings | WP01 | |
| T005 | One encoder | WP01 | |
| T006 | Class on every entry | WP02 | |
| T007 | Two help lists | WP02 | |
| T008 | Surface test | WP02 | |
| T009 | Prove the test can fail | WP02 | |
| T010 | Capacity help | WP02 | |
| T011 | Codes and refusals | WP03 | |
| T012 | Schemas | WP03 | |
| T013 | Fixture runner | WP03 | |
| T014 | Vectors | WP03 | |
| T015 | Row D112 | WP03 | |
| T016 | Pins and budgets | WP03 | |
| T017 | Load and inject | WP04 | |
| T018 | Serve from governance | WP04 | |
| T019 | Remove other sources | WP04 | |
| T020 | Presented timers | WP04 | |
| T021 | Tests | WP04 | |
| T022 | Export version 3 | WP05 | |
| T023 | Programs without floors | WP05 | |
| T024 | Refuse obsolete members | WP05 | |
| T025 | Converter | WP05 | |
| T026 | Commands in refusals | WP05 | |
| T027 | Guard | WP06 | |
| T028 | Restart floor | WP06 | |
| T029 | Replays | WP06 | |
| T030 | Hosted defaults | WP06 | |
| T031 | Tests | WP06 | |
| T032 | One calculation | WP07 | |
| T033 | Who is compared | WP07 | |
| T034 | Only the slot lapses | WP07 | |
| T035 | Refusal data | WP07 | |
| T036 | Role-owned commitments | WP07 | |
| T037 | Tests | WP07 | |
| T038 | Create the file | WP08 | |
| T039 | Check command | WP08 | |
| T040 | Require the file | WP08 | |
| T041 | Validate before stopping | WP08 | |
| T042 | Status | WP08 | |
| T043 | Test roots | WP08 | |
| T044 | Confirm the format | WP09 | |
| T045 | Extract | WP09 | |
| T046 | Publish once | WP09 | |
| T047 | Convert records | WP09 | |
| T048 | Carry acknowledgements | WP09 | |
| T049 | Refusals | WP09 | |
| T050 | Crash and equality tests | WP09 | |
| T051 | Manifest and bytes | WP10 | |
| T052 | Verify on read | WP10 | |
| T053 | Tests | WP10 | |
| T054 | The record | WP11 | |
| T055 | Resume | WP11 | |
| T056 | Finish | WP11 | |
| T057 | Damaged stage | WP11 | |
| T058 | Block other commands | WP11 | |
| T059 | Sources | WP11 | |
| T060 | Crash rehearsals | WP11 | |
| T061 | Next commands | WP12 | |
| T062 | Hosted re-read | WP12 | |
| T063 | Current timers | WP12 | |
| T064 | Tests | WP12 | |
| T065 | End-to-end test | WP13 | |
| T066 | Refusals repair themselves | WP13 | |
| T067 | Documentation | WP13 | |
| T068 | All gates | WP13 | |
| T069 | Lean audit | WP13 | |

## Phase A - before the rebase

### Work Package WP01: Settings file package

**Goal**: A new package, `internal/adminsettings`, parses, validates, encodes and resolves `<bus root>/admin-settings.json`. Nothing uses it yet.
**Independent test**: `go test ./internal/adminsettings` covers every bound, every failure reason, inheritance and byte-stable encoding.
**Prompt**: `tasks/WP01-settings-file-package.md`
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, NFR-005

T001 Schema and types (WP01)
T002 Complete validation (WP01)
T003 Effective values (WP01)
T004 Warnings (WP01)
T005 One encoder (WP01)

**Dependencies**: None.
**Risks**: The package may import only `contract`, `core` and `platform`. Add its entry to the import and size gates in `internal/buildgate/gates_test.go` (owned by WP03; record the edit).

### Work Package WP02: Surface classes and admin help

**Goal**: Every registered command has a surface class, admin commands appear only in the admin help, and a test keeps admin names off everyday surfaces.
**Independent test**: Adding an unclassed command, or an admin name to the skill text, fails the test.
**Prompt**: `tasks/WP02-surface-classes-and-help.md`
**Requirement Refs**: FR-026, FR-027, NFR-004, C-001, C-002, SC-003

T006 Class on every entry (WP02)
T007 Two help lists (WP02)
T008 Surface test (WP02)
T009 Prove the test can fail (WP02)
T010 Capacity help (WP02)

**Dependencies**: Depends on WP01.
**Risks**: Commands added later (`settings check`, `settings init`, `governance convert`, and those of missions B and C) each need a class. The test catches a missing one.

## Phase B - after the rebase

### Work Package WP03: Contracts, codes and decision row D112

**Goal**: Schemas, catalogue codes, vectors, the fixture runner and row D112 describe the finished behaviour before product code changes.
**Independent test**: `go run ./cmd/contract-test validate` passes for all five packages, `go test ./...` is green, and the completion note lists the vectors that stay red until a named package lands.
**Prompt**: `tasks/WP03-contracts-and-decision-row.md`
**Requirement Refs**: FR-028, C-004, C-005, C-007

T011 Codes and refusals (WP03)
T012 Schemas (WP03)
T013 Fixture runner (WP03)
T014 Vectors (WP03)
T015 Row D112 (WP03)
T016 Pins and budgets (WP03)

**Dependencies**: Depends on WP01, Depends on WP02.
**Risks**: This is the largest package. If a schema edit turns a mirrored Go test red, move that edit to the package that owns the mirror and record it. Never land a red suite.

### Work Package WP04: One source for every reader

**Goal**: Every timer, floor, limit and capacity comes from the settings value that the controller loads at start.
**Independent test**: A fixture with every value changed shows each reader using the new value, and an admin edit leaves acknowledgement digests unchanged.
**Prompt**: `tasks/WP04-one-source-for-every-reader.md`
**Requirement Refs**: FR-009, FR-010, FR-011, C-003, C-005

T017 Load and inject (WP04)
T018 Serve from governance (WP04)
T019 Remove other sources (WP04)
T020 Presented timers (WP04)
T021 Tests (WP04)

**Dependencies**: Depends on WP03.
**Risks**: Applying a limit before hashing would make every acknowledgement stale after an admin edit.

### Work Package WP05: Export version 3, program floors and the converter

**Goal**: Exports and program configuration no longer carry admin settings, and an operator can convert an old export locally.
**Independent test**: A version 2 export is refused with every obsolete member; the named command converts it; planning and publishing the result succeeds.
**Prompt**: `tasks/WP05-exports-floors-and-converter.md`
**Requirement Refs**: FR-019, FR-023, FR-024, FR-025

T022 Export version 3 (WP05)
T023 Programs without floors (WP05)
T024 Refuse obsolete members (WP05)
T025 Converter (WP05)
T026 Commands in refusals (WP05)

**Dependencies**: Depends on WP04.
**Risks**: The registry entry goes in `internal/cli/commands.go` (owned by WP02; record the edit).

### Work Package WP06: Lease guard and replay renewal

**Goal**: No renewal moves a stored deadline earlier, and a verified replay renews.
**Independent test**: One test per renewal path, each failing without the guard.
**Prompt**: `tasks/WP06-lease-guard-and-replays.md`
**Requirement Refs**: FR-011, FR-012

T027 Guard (WP06)
T028 Restart floor (WP06)
T029 Replays (WP06)
T030 Hosted defaults (WP06)
T031 Tests (WP06)

**Dependencies**: Depends on WP04.
**Risks**: Mission B rewrites the same paths. Work from the rebased code, not from line numbers in the plan.

### Work Package WP07: Admission and role-owned commitments

**Goal**: One occupancy calculation decides every admission. Limits stop additions, never holders, and role-owned commitments stay unambiguous.
**Independent test**: With a limit lowered below the number of holders, every holder can continue and no new session is admitted.
**Prompt**: `tasks/WP07-admission-and-role-ownership.md`
**Requirement Refs**: FR-014, FR-015, FR-016, SC-004

T032 One calculation (WP07)
T033 Who is compared (WP07)
T034 Only the slot lapses (WP07)
T035 Refusal data (WP07)
T036 Role-owned commitments (WP07)
T037 Tests (WP07)

**Dependencies**: Depends on WP06.
**Risks**: Missions B and C and D6 foundations also change these files. Keep D6's one menu function.

### Work Package WP08: Controller commands and status

**Goal**: An admin can create, check, load and see the settings file. From here on a missing file refuses the start.
**Independent test**: Quickstart steps 1 to 3 pass on a scratch root.
**Prompt**: `tasks/WP08-controller-commands-and-status.md`
**Requirement Refs**: FR-004, FR-005, FR-006, FR-007, FR-008, C-002, SC-001

T038 Create the file (WP08)
T039 Check command (WP08)
T040 Require the file (WP08)
T041 Validate before stopping (WP08)
T042 Status (WP08)
T043 Test roots (WP08)

**Dependencies**: Depends on WP04.
**Risks**: Both admin commands need a registry entry with class `admin` in `internal/cli/commands.go` (owned by WP02; record the edit).

### Work Package WP09: Migration to the settings file

**Goal**: `controller migrate` derives the settings file from the store and converts the store, with no change in behaviour.
**Independent test**: On a store with differing projects, exceptions, programs and a past restore, every effective value and every acknowledgement standing is equal before and after.
**Prompt**: `tasks/WP09-store-migration.md`
**Requirement Refs**: FR-017, FR-018, FR-019, FR-020, NFR-001, NFR-002, NFR-003, C-006, SC-002

T044 Confirm the format (WP09)
T045 Extract (WP09)
T046 Publish once (WP09)
T047 Convert records (WP09)
T048 Carry acknowledgements (WP09)
T049 Refusals (WP09)
T050 Crash and equality tests (WP09)

**Dependencies**: Depends on WP05, Depends on WP08.
**Risks**: This is the only one-way step. Restamping a generation could re-enable grants that a restore disabled.

### Work Package WP10: Snapshots carry the settings

**Goal**: A snapshot binds the store to the settings that were in use when it was taken.
**Independent test**: A snapshot taken after an unapplied file edit contains the loaded settings, not the edited ones.
**Prompt**: `tasks/WP10-snapshots-carry-settings.md`
**Requirement Refs**: FR-021

T051 Manifest and bytes (WP10)
T052 Verify on read (WP10)
T053 Tests (WP10)

**Dependencies**: Depends on WP09.
**Risks**: An offline snapshot has no loaded settings. Use the file on disk after validating it.

### Work Package WP11: Restore behind a durable record

**Goal**: A restore replaces store, settings and bearer as one set, and every interruption has a defined way forward.
**Independent test**: A crash rehearsal for every row of the recovery table ends in a bus that starts without manual edits.
**Prompt**: `tasks/WP11-restore-with-durable-record.md`
**Requirement Refs**: FR-021, FR-022, SC-006

T054 The record (WP11)
T055 Resume (WP11)
T056 Finish (WP11)
T057 Damaged stage (WP11)
T058 Block other commands (WP11)
T059 Sources (WP11)
T060 Crash rehearsals (WP11)

**Dependencies**: Depends on WP10.
**Risks**: The staged bearer is a secret. Keep it owner-only, and never print or log it.

### Work Package WP12: Usable next step on a changed digest

**Goal**: A join that meets changed instructions gets a working next step, and hosted attach reports readiness on current timers.
**Independent test**: Hosted attach finishes after the digest changes between its join and its acknowledgement.
**Prompt**: `tasks/WP12-hosted-attach-timers-and-reread.md`
**Requirement Refs**: FR-020

T061 Next commands (WP12)
T062 Hosted re-read (WP12)
T063 Current timers (WP12)
T064 Tests (WP12)

**Dependencies**: Depends on WP07.
**Risks**: These files build with the `hostedintegration` tag. Run the tagged suites.

## Phase C - close

### Work Package WP13: Acceptance, documentation and lean audit

**Goal**: The finished mission is shown to work end to end on scratch roots, and its documentation is current.
**Independent test**: All nine quickstart steps pass with the built binary, and CI is green on three systems.
**Prompt**: `tasks/WP13-acceptance-docs-and-lean-audit.md`
**Requirement Refs**: NFR-006, C-011, SC-003, SC-005

T065 End-to-end test (WP13)
T066 Refusals repair themselves (WP13)
T067 Documentation (WP13)
T068 All gates (WP13)
T069 Lean audit (WP13)

**Dependencies**: Depends on WP11, Depends on WP12.
**Risks**: Skill text and agent-facing docs must stay free of admin names. WP02's test covers the skill text.
