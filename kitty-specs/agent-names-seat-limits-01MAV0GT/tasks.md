# Tasks: Agent names and seat limits

**Mission**: `agent-names-seat-limits-01MAV0GT` | **Planning/base branch**: `feat/agent-names-seat-limits` | **Merge target**: `feat/agent-names-seat-limits`, then a PR into `main`
**Inputs**: [spec.md](spec.md), [plan.md](plan.md) (authoritative, approved), [research.md](research.md) (its "Post-plan review round 1 folds" and "round 2 folds" sections at the end govern where they differ), [data-model.md](data-model.md), [contracts/contract-changes.md](contracts/contract-changes.md) (also with its r1 and r2 fold sections), [quickstart.md](quickstart.md), [research-postplan-r1.md](research-postplan-r1.md), [research-postplan-r2.md](research-postplan-r2.md).

Eight work packages, one per implementation concern IC-01 to IC-08 of the plan, following the plan's decomposition sketch. Two placement changes keep every WP green on its own (see "Deviations from the sketch"):
- WP04 waits for WP02, because both raise the `membership` cap row (WP02 declares the two new families in `shapes.go`).
- The store schemas of the two new families, `storage-meta` format 9 and the two slice-5 `controller.status` response schemas move from WP01 to WP02. Go tests tie each of them to live code that WP02 writes (`TestSchemaLayouts`, `TestStatusDataContract`, `TestFrozenCurrentFormatMatchesLiveFamilies`).

**Models and review routing**: every WP is implemented by Fable 5.2 (`claude-fable-5-2`, profile `implementer-ivan`). Every WP gets a per-WP review by Claude Opus 5.5 (reviewer-renata; a same-vendor review, recorded as such). WP03 (operator authentication) and WP05 (seat binding and state release) also get a Codex review at medium effort (lead routing m-xd936c1b06omojocyku5tb7ydq, under the 12-23 Codex budget ruling).

## Ownership

`owned_files` are disjoint across work packages. These shared edits are sanctioned, each recorded in the hand-off of the WP that makes it, with a one-line reason:
- Each WP that grows a Go package edits its own cap row in `internal/buildgate/gates_test.go`. The file is owned by WP08, which only re-measures.
- WP04 edits the body of `joinRoleOpen` in `internal/membership/join.go` (owned by WP05, which starts after WP04 is approved) so the menu and admission share one predicate.
- WP02 regenerates `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` (owned by WP01, finished by then), because the slice-5 `controller.status` response schemas it edits are pinned.
- WP02 applies class M of the vector amendment (the slice-5 `controller.status` `families` arrays) by adding its rule to WP01's script and running it, with the matching `frozen_fields_test.go` allowance, the D135 class list entry and any pin it moves, all in WP01's finished files (analysis A1 fold, 2026-12-27).
- WP03 may add a row to a per-route test table in `internal/api` (for example `lockout_test.go`) if one needs it for green (analysis U2 fold).
- WP05 may amend an existing test outside its owned files only when it breaks because every ordinary join now carries a seat (the FR-001 effect). The edit is minimal, never weakens an assertion, and is listed in the hand-off.
- A gate run (G1, G2, G3) that shows a frozen vector needs a further amendment goes to the lead first. If the lead rules it in, the WP whose code makes it pass edits the vector as a sanctioned out-of-map edit (the vectors are owned by WP01) and records it in D135's class list through the lead.

**Vectors and contracts first (charter P2).** WP01 lands every schema, catalogue, freeze-row and vector change, the scripted vector amendment and the new vectors, except the four schemas that WP02 owns (above). The new and amended vectors are expected red until the WP that makes them pass; that is why G1 and G2 are scoped.

## Order of shared cap rows

| Row | Raised by, in order |
| --- | --- |
| `contract` (exact row) | WP01 (+2) |
| `wake` | WP01 (embedded copies in `tools.go`, only if lines move), WP06 |
| `membership` | WP02 (families in `shapes.go`), WP04, WP05 |
| `storage` | WP02 |
| `status` | WP02 (`familyReads`) |
| `adminsettings`, `governance` | WP03 |
| `cli` | WP06 |
| `install` | WP07 |

The dependencies below enforce this order. WP08 re-measures every row on the integrated branch.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Freeze row D135 (amends D107, D110, D112, D134) and its pin | WP01 |  |
| T002 | Catalogue code `seat_name_too_long`, `codes.go` constant, envelope enum and its copies; `contract` cap (exact) | WP01 |  |
| T003 | slice-1 schemas: common `refusal_data` and `full_role`, `session.join` (http, cli), `enroll.advance` `seat`, `join.choices` reasons, admin-settings `seat_maximum` | WP01 | [P] |
| T004 | `project.limits` schemas (http request and response, cli response) and the surfaces text | WP01 | [P] |
| T005 | slice-4a `mcp-tools.schema.json` (`join_pair`, envelope, `enroll_data`), the wake embedded copies, the tool-schema bundles; slice-5 `controller.settings.check` enum | WP01 |  |
| T006 | The amendment script with classes A to L and per-class counts (class M is added in WP02); fails on anything outside the classes | WP01 |  |
| T007 | Companion changes: `notMinted` for seat variables, the reviewer machine `example-m-reviewer`, the per-vector machine table | WP01 |  |
| T008 | New vectors `names.json` and `project-limits.json`; `contract-tests.md`, `frozen-vector-ids.txt` | WP01 | [P] |
| T009 | `frozen_fields_test.go` D135 allowance, slice-4b pins, frozen digests | WP01 |  |
| T010 | Gates (WP01) | WP01 |  |
| T011 | `step9_test.go`: lossless, suffix seeding with hyphen cases, rerun `unchanged`, strict reopen, written first | WP02 |  |
| T012 | The two families: live declarations in `shapes.go` (`Additive`), key layouts | WP02 |  |
| T013 | `step9.go` and `frozen.go` `namesFormat`; the seeding rule | WP02 |  |
| T014 | `CurrentFormat = 9`; store schemas for the two families; `storage-meta` format 9 | WP02 |  |
| T015 | `controller.status`: `familyReads`, both response schemas (`minItems` 38), `types_test.go`, slice-4b pins | WP02 |  |
| T016 | `families_test.go`: explicit formats 8 and 9 | WP02 |  |
| T017 | `storage`, `status` and `membership` caps and gates (WP02) | WP02 |  |
| T018 | Settings tests for `seat_maximum`, written first | WP03 |  |
| T019 | adminsettings: `Project.SeatMaximum`, bounds, names, parse, encode, copy, accessor, check row | WP03 |  |
| T020 | governance `SeatMaximum` (the `ProjectLimits` method) | WP03 |  |
| T021 | `governance/limits.go`: the `project.limits` operator `PureRead` and its registration | WP03 |  |
| T022 | `TestProjectLimitsOperatorOnly` and the route table row | WP03 |  |
| T023 | `adminsettings` and `governance` caps and gates (WP03) | WP03 |  |
| T024 | `TestAdmissionAgreesWithMenu` (NFR-004 table), written first | WP04 |  |
| T025 | `occupancy`: `ProjectLimit`, `ProjectCount`, `open`, `data`, the `ProjectLimits` interface, `roomIn` | WP04 |  |
| T026 | The server menu and `joinRoleOpen` on the admission count; the project-full message | WP04 |  |
| T027 | `seat_join.go:264`: keep the reason from `data()` | WP04 |  |
| T028 | `membership` cap and gates (WP04) | WP04 |  |
| T029 | `names_test.go` owning tests, written first | WP05 |  |
| T030 | `names.go`: the allocator (read-only and committing) and the counter | WP05 |  |
| T031 | `nameSeat`, `bindJoinSeat`, `operatorSeatOwns`; the mint integration; the `wake_not_observed` key | WP05 |  |
| T032 | `seat_name_too_long` in `newJoin` and at mint | WP05 |  |
| T033 | `endJoinSeat` from `seatSessionEnded` and `supersedeRule` | WP05 |  |
| T034 | The continuity rejoin rebinds its own join seat | WP05 |  |
| T035 | `ReadinessAllowed`: a bound seat with no reservation follows the unseated rule | WP05 |  |
| T036 | `join.choices` reasons `project_full` and `name_too_long`; one count per read | WP05 |  |
| T037 | `seats.go`: the configure bump, the codex remove, the default seat menu filter (D-12) | WP05 |  |
| T038 | `membership` cap, amended existing tests and gates (WP05) | WP05 |  |
| T039 | wake: an unlaunched bound seat (`Reservation` pointer); supervisor launch and nonce | WP06 |  |
| T040 | Form words "project full" and "name too long" | WP06 | [P] |
| T041 | `enroll advance` result `seat` from the bearer entry; `Agent name:` line | WP06 |  |
| T042 | `agent-bus project limits`: command, result shape, command table | WP06 | [P] |
| T043 | `seat_name_too_long` in `responseCodes` | WP06 |  |
| T044 | `wake` and `cli` caps and gates (WP06) | WP06 |  |
| T045 | Seat add tests, written first | WP07 |  |
| T046 | Resume an unfinished checkpoint with the same recipe before numbering | WP07 |  |
| T047 | The numbered default from `seat list --all` | WP07 |  |
| T048 | Hosted disable accepts `attended` | WP07 | [P] |
| T049 | `install` cap and gates (WP07) | WP07 |  |
| T050 | `docs/design/admin-settings.md`: `seat_maximum`, restarts, name rules, the 48-character limit | WP08 | [P] |
| T051 | `docs/concepts.md`: names, the gone-seat note with the agent-bus#438 limit, not a security boundary | WP08 | [P] |
| T052 | `docs/deployment.md`: the restart and upgrade order, the `seat add` default | WP08 |  |
| T053 | Re-measure every cap; the full gate set | WP08 |  |
| T054 | Lean audit and the PR report notes | WP08 |  |

## Phase 1 - Contracts first

### WP01 - Contracts, D135 and the scripted vector amendment (IC-01)

- **Prompt**: [tasks/WP01-contracts-d135-vector-amendment.md](tasks/WP01-contracts-d135-vector-amendment.md)
- **Goal**: every contract this mission changes is published before the product WPs: freeze row D135, the catalogue code and its envelope copies, the `refusal_data`, `full_role`, `session.join`, `enroll.advance`, `join.choices`, admin-settings and `controller.settings.check` changes, the `project.limits` schemas, the MCP copies, the new vectors, and the committed script that amends the frozen vectors by class A to L with its companion changes (class M lands in WP02 with the status schemas).
- **Priority**: P1. **Independent test**: `go run ./cmd/contract-test validate` on each changed slice, `go test ./internal/contracttest/gates/ ./internal/contract/ ./internal/wake/ ./internal/schemacheck/`, and the script's `-check` run reproducing the vector diff from the base.
- **Requirements**: FR-012, NFR-001, SC-005, C-002, C-005 (contract side of FR-001, FR-007, FR-008, FR-009).
- **Dependencies**: none.
- **Cap rows it edits**: `contract` (exact), `wake` (only if lines move).
- **Subtasks**: T001 to T010.
- **Sketch**: freeze row -> code and envelopes -> slice-1 schemas -> `project.limits` -> slice-4a and slice-5 copies -> script -> companion changes -> new vectors -> gate allowances and pins -> gates.
- **Risks**: the amendment changes anything outside its classes; a frozen expectation outside the 488 counted is missed; a schema edit that a Go parity test ties to code that a later WP writes (stop and tell the lead).

## Phase 2 - Foundations (WP02 and WP03 in parallel after WP01; WP04 after WP02)

### WP02 - Store format 9 (IC-02)

- **Prompt**: [tasks/WP02-store-format-9.md](tasks/WP02-store-format-9.md)
- **Goal**: the store moves to format 9 with two additive families, `membership/seat_numbers` and `membership/join_seats`, their key layouts, an offline step that rewrites no row and seeds counters by seat-id suffix, and a `controller.status` inventory that lists both.
- **Priority**: P1. **Independent test**: `go test ./internal/storage/... ./internal/status/ -run 'TestStep9|TestFamilies|TestFrozenCurrentFormatMatchesLiveFamilies|TestSchemaLayouts|TestStatusDataContract'`.
- **Requirements**: FR-002 (storage), FR-010, NFR-003.
- **Dependencies**: WP01.
- **Cap rows it edits**: `storage`, `status`, `membership`.
- **Subtasks**: T011 to T017.
- **Sketch**: step test (red) -> families and layouts -> step and frozen format -> current format and store schemas -> status inventory -> family matrix -> caps and gates.
- **Risks**: a family without a layout (registration refuses it); a non-additive family failing strict reopen; seeding by parsing machine names; `familyReads` missing a family (`buildStatus` errors).

### WP03 - Admin seat maximum and the operator limits read (IC-03)

- **Prompt**: [tasks/WP03-seat-maximum-and-limits-read.md](tasks/WP03-seat-maximum-and-limits-read.md)
- **Goal**: `projects.<P>.seat_maximum` (1 to 64, unset means no limit) parses, encodes and shows in `controller settings check`; governance hands it to membership through `SeatMaximum`; `project.limits` is an operator-only `PureRead` that returns each project's maximum and role limits with their source.
- **Priority**: P1. **Independent test**: `go test ./internal/adminsettings/ ./internal/governance/ ./internal/api/ -run 'SeatMaximum|ProjectLimits|TestTransportTable|TestSchemaAndWalkerAgree'`.
- **Requirements**: FR-005, FR-009, NFR-005.
- **Dependencies**: WP01.
- **Cap rows it edits**: `adminsettings`, `governance`.
- **Subtasks**: T018 to T023.
- **Review**: Opus, plus Codex at medium (operator authentication).
- **Risks**: a non-operator bearer reaching the handler; a domain write in the read; the maximum leaking into the presented policy or its digest.

### WP04 - The admission count and the project maximum (IC-04)

- **Prompt**: [tasks/WP04-admission-count-project-full.md](tasks/WP04-admission-count-project-full.md)
- **Goal**: `roleOccupancy` also compares the project's occupancy across all roles with its maximum, so every admission site refuses with `reason: project_full` (which wins over a full role); the server menu and `joinRoleOpen` move to the same count.
- **Priority**: P1. **Independent test**: `go test ./internal/membership/ -run 'TestAdmissionAgreesWithMenu|TestOccupancy|TestJoinMenu'`.
- **Requirements**: FR-006, FR-007 (server menu), NFR-004, SC-004.
- **Dependencies**: WP01, WP02 (shared `membership` cap row).
- **Cap rows it edits**: `membership`.
- **Subtasks**: T024 to T028.
- **Risks**: the menu and admission disagreeing; a lowered maximum removing an agent; `project_full` losing to `role_full`; touching `RoleEntry.Limit` (in the presented digest).

### G1 - Format-9 vectorgate (orchestrator step, after WP01 and WP02)

A real-binary vectorgate run, CI-faithful, scoped to the format-9 vectors: slice-1 `store-migrate.json` and `store-reopen.json`, slice-5 `migrate-report.json`, plus the schema and pin gates (`go run ./cmd/contract-test validate` on every slice; `go test ./internal/contracttest/gates/`). Zero product failures. Named-join vectors are expected red until WP05; they are not in G1's scope.

## Phase 3 - Names

### WP05 - Names, the join-seat lifecycle and readiness (IC-05)

- **Prompt**: [tasks/WP05-names-join-seat-lifecycle.md](tasks/WP05-names-join-seat-lifecycle.md)
- **Goal**: an unlaunched mint creates an attended join seat `<machine>-<project>-<role>-<N>` in the same transaction, from a counter that never reuses a number; the seat follows its session (vacant at gone, retired at leave or remove) and is rebound by its own conversation; a named worker becomes wake-ready; `seat_name_too_long` by command; `join.choices` reasons; the configure bump, the codex remove and the seat-menu filter.
- **Priority**: P1. **Independent test**: `go test ./internal/membership/ ./internal/api/ -run 'TestNames|TestJoinNumbersRace|TestEndJoinSeat|TestContinuityRebindsOwnJoinSeat|TestJoinSeatReadiness|TestSeatNameTooLong|TestJoinChoices'`.
- **Requirements**: FR-001, FR-002, FR-003, FR-008, FR-011 (server bump), FR-012, NFR-001, NFR-002, NFR-004, SC-001, SC-002, SC-003.
- **Dependencies**: WP02, WP04.
- **Cap rows it edits**: `membership`.
- **Subtasks**: T029 to T038.
- **Review**: Opus, plus Codex at medium (seat binding, state release).
- **Risks**: binding an operator seat without a launch; reusing a number; a vacant join seat never released; `conversationUnowned` at mint breaking `join-conversation-per-agent`; filtering `HostedSeatSnapshot` by mistake.

### G2 - HTTP vectorgate (orchestrator step, after WP03, WP04 and WP05)

A real-binary vectorgate run scoped to the HTTP vectors of slices 1, 4 and 5 (the new `names.json` and `project-limits.json`, the amended join, roster, wait and status vectors, and `join-conversation-per-agent` and `join-resume-retired-past-window` unchanged). CLI, attach and slice-4a wake vectors are expected red until WP06. Zero product failures in scope. An outcome change that no class covers goes to the lead.

## Phase 4 - Clients (WP06 and WP07 in parallel after G2)

### WP06 - Client surfaces (IC-06)

- **Prompt**: [tasks/WP06-client-surfaces.md](tasks/WP06-client-surfaces.md)
- **Goal**: attach stays bound on a seat with no reservation and reports ordinary readiness; the form shows "project full" and "name too long"; `enroll advance` and `join_acknowledge` carry `seat` from the saved bearer entry and print `Agent name: <seat>`; `agent-bus project limits` prints the read; the CLI accepts `seat_name_too_long`.
- **Priority**: P1. **Independent test**: `go test ./internal/wake/ ./internal/cli/ -run 'TestReadSeatUnlaunched|TestJoinFormReasons|TestEnrollAgentName|TestCommandTable|TestProjectLimitsCommand'`.
- **Requirements**: FR-001 (result), FR-004 (traceability: the form offers no resume choice), FR-007 (form), FR-009 (CLI), C-003, SC-001.
- **Dependencies**: WP03, WP05.
- **Cap rows it edits**: `wake`, `cli`.
- **Subtasks**: T039 to T044.
- **Risks**: an old-attach `state_conflict` path left for join seats; reading the seat from `wake.status`, which has none; a type-array schema panicking the CLI loader.

### WP07 - Seat add numbering, checkpoint resume and hosted disable (IC-07)

- **Prompt**: [tasks/WP07-seat-add-numbering.md](tasks/WP07-seat-add-numbering.md)
- **Goal**: `install seat add` without `--seat` names the seat `<machine>-<project>-<role>-<N>` from `seat list --all`; a rerun first resumes an unfinished checkpoint with the same recipe; the hosted-disable check accepts attended seats.
- **Priority**: P2. **Independent test**: `go test ./internal/install/ -run 'TestSeatAddNumberedDefault|TestSeatAddResumesCheckpoint|TestCheckDisableAcceptsAttended'`.
- **Requirements**: FR-011.
- **Dependencies**: WP05.
- **Cap rows it edits**: `install`.
- **Subtasks**: T045 to T049.
- **Risks**: an interrupted add stranding its checkpoint under a new number; the disable check refusing every bus with a join.

### G3 - Full CI-faithful vectorgate (orchestrator step, after WP06 and WP07, before WP08)

The full CI-faithful gate set (`~/agent-bus-go/ci-faithful`) with the slice-1 vectorgate in 8 network-namespace shards and every other slice, at `nice -n 19`. Zero product failures.

## Phase 5 - Docs and audit

### WP08 - Docs, upgrade order and lean audit (IC-08)

- **Prompt**: [tasks/WP08-docs-upgrade-order-lean-audit.md](tasks/WP08-docs-upgrade-order-lean-audit.md)
- **Goal**: FR-013 in the admin and operator docs: which changes need a restart, the upgrade order (every client and attach before the controller, then the offline migrate), the name rules and the 48-character limit, the gone-seat note with `session remove` and, beside it, the agent-bus#438 limit, and "the form prevents accidents, not a security boundary"; every cap re-measured; the lean audit.
- **Priority**: P2. **Independent test**: `go test ./internal/contracttest/gates/ -run TestLinks` and `go test ./internal/buildgate/ -run TestSizeGate`.
- **Requirements**: FR-008 (docs), FR-013, C-001, C-004, C-006.
- **Dependencies**: WP03, WP05, WP06, WP07.
- **Cap rows it edits**: none (re-measures all; owns `gates_test.go`).
- **Subtasks**: T050 to T054.
- **Risks**: docs that promise a live reload; docs that call the form a boundary; an undocumented upgrade order.

## Dependency graph

```text
WP01 -> WP02 -> WP04 -> WP05 -> WP06 -> WP08
WP01 -> WP03 ---------------->  WP06
                        WP05 -> WP07 -> WP08
                        WP03 ---------> WP08

G1 after WP01 + WP02.  G2 after WP03 + WP04 + WP05.  G3 after WP06 + WP07, before WP08.
```

WP02 and WP03 start together after WP01. WP04 follows WP02 (shared `membership` row). WP05 needs WP02 (families) and WP04 (occupancy). WP06 and WP07 start together after G2. WP08 needs all.

## Requirement coverage

| Requirement | Work packages |
|---|---|
| FR-001 | WP05 (seat at mint), WP06 (result and `Agent name:`); contract side WP01 |
| FR-002 | WP02 (counter family), WP05 (allocation) |
| FR-003 | WP05 |
| FR-004 (withdrawn) | WP06, for traceability only: it owns the form text, which gains no resume choice |
| FR-005 | WP03 |
| FR-006 | WP04 |
| FR-007 | WP01 (contract), WP04 (menu), WP05 (`join.choices`), WP06 (form words) |
| FR-008 | WP01 (code), WP05 (refusal), WP08 (docs) |
| FR-009 | WP01 (schema), WP03 (read), WP06 (CLI) |
| FR-010 | WP02 |
| FR-011 | WP05 (configure bump), WP07 (client numbering) |
| FR-012 | WP01 (scripted amendment), WP05 (existing tests unchanged) |
| FR-013 | WP08 |
| NFR-001 | WP01 (catalogue), WP05 |
| NFR-002 | WP05 |
| NFR-003 | WP02 |
| NFR-004 | WP04, WP05 |
| NFR-005 | WP03 |
| SC-001 | WP05, WP06 |
| SC-002, SC-003 | WP05 |
| SC-004 | WP04 |
| SC-005 | WP01 |
| C-001, C-004, C-006 | WP08 (C-004 is also a standing rule in every prompt) |
| C-002, C-005 | WP01 |
| C-003 | WP06 |

### Proposed requirement mapping (for `map-requirements --batch`)

```json
{"WP01":["FR-001","FR-007","FR-008","FR-009","FR-012","NFR-001","SC-005","C-002","C-005"],
 "WP02":["FR-002","FR-010","NFR-003"],
 "WP03":["FR-005","FR-009","NFR-005"],
 "WP04":["FR-006","FR-007","NFR-004","SC-004"],
 "WP05":["FR-001","FR-002","FR-003","FR-008","FR-011","FR-012","NFR-001","NFR-002","NFR-004","SC-001","SC-002","SC-003"],
 "WP06":["FR-001","FR-004","FR-007","FR-009","C-003","SC-001"],
 "WP07":["FR-011"],
 "WP08":["FR-008","FR-013","C-001","C-004","C-006"]}
```

## Test budget owners (plan.md "Test budget")

| Risk | Owning test | Owner |
|---|---|---|
| `project.limits` reaches a non-operator bearer, or writes (NFR-005) | `TestProjectLimitsOperatorOnly` (api: base, session, registration, producer) | WP03 |
| A named worker never becomes wake-ready (r1 finding 3) | `TestJoinSeatReadiness` (membership); roster vectors at G2 | WP05 |
| `session remove` of a gone or rule-retired session leaves its join seat vacant (r1 finding 6) | `TestEndJoinSeat` | WP05 |
| Two joins get one number (NFR-002) | `TestJoinNumbersRace` (api, 20 goroutines, worker limit 20) | WP05 |
| The mint's conversation check breaks valid joins (r2 finding 1) | vectors `join-conversation-per-agent`, `join-resume-retired-past-window`, unchanged | WP05 (G2) |
| `controller.status` fails on a format-9 store; the family matrix skips a format (r2 finding 2) | `TestStatusDataContract`, `TestFamilies` (formats 8 and 9 explicit) | WP02 |
| The hosted disable is blocked by an attended seat (r2 finding 7) | `TestCheckDisableAcceptsAttended` | WP07 |
| The upgrade loses or rewrites a row, seeds wrongly, or is not repeatable (NFR-003) | `TestStep9` | WP02 |
| A continuity rejoin binds an operator seat without a launch, or another conversation's seat | `TestContinuityRebindsOwnJoinSeat` | WP05 |
| A retire or reconfigure frees a number (FR-002) | `TestNamesNeverReused` | WP05 |
| The form and admission disagree (NFR-004) | `TestAdmissionAgreesWithMenu` (WP04); reasons in `TestJoinChoices` (WP05) | WP04, WP05 |
| The setting parses, bounds or encodes wrongly (FR-005) | `TestSeatMaximumSetting`, a `TestSchemaAndWalkerAgree` case | WP03 |
| An old-style attach ends a join seat's binding (D-9) | `TestReadSeatUnlaunched` | WP06 |
| The operator never sees the name (r1 finding 2, r2 finding 3) | `TestEnrollAgentName` | WP06 |
| An interrupted seat add moves to a new number (r1 finding 11) | `TestSeatAddResumesCheckpoint` | WP07 |
| The vector diff holds anything outside the classes (SC-005) | the script's `-check` run and `frozen_fields_test.go` D135 allowance | WP01 |

Each owning test is written before the code it guards and seen to fail first.

## Deviations from the sketch (for the lead)

1. WP04 depends on WP02, not only WP01: both raise the `membership` cap row, and a parallel edit of one row in `gates_test.go` conflicts at consolidation. This adds WP02 to WP04's path; WP05 needed both anyway.
2. Four schemas move from WP01 to WP02: `schemas/store/membership-seat_numbers.schema.json`, `schemas/store/membership-join_seats.schema.json`, `schemas/store/storage-meta.schema.json` (format 9), and slice-5 `controller.status.response` (http and cli). `TestSchemaLayouts` (keylayout), `TestFrozenCurrentFormatMatchesLiveFamilies` and `TestStatusDataContract` (a hard-coded family list in `status/types_test.go`) tie them to live code, so WP01 alone would leave `go test ./...` red.
3. `internal/wake/tools.go` (the embedded `join_pair`, envelope and `enroll_data` copies) is in WP01, not WP06: WP01 changes the published copies, and the existing copy tests compare them, so the earlier WP owns it.
4. The `status` cap row (not in the plan's cap table) is raised by WP02 for the two `familyReads` lines, and WP02 also raises `membership` for the family declarations in `shapes.go` (research 9 estimates +15).
5. The operator restart and rollout text goes in `docs/deployment.md` ("Install, update and rollback", "Adding a seat with one command"), not in `docs/design/slice-1-contracts/README.md` as research 9 listed: that README is the contract-harness guide and has no operator section.
