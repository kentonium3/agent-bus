# Tasks: Commitments and the absence ladder

**Mission**: `commitments-01MAB60T` · **Target**: `feat/commitments` · **Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

All seven work packages form one dependency chain and run in a single lane (plan, "WP guidance"): every WP touches the shared contract files (the size-gate file, `README.md`, the slice-1 freeze row D95 and its pins, the vector index, `common.schema.json`, `frozen.go`, `wire.go`, the route and transport counts, the slice-5 status and log-line enums, `messaging/messages.go`). Each shared file is owned by the first WP that edits it; later WPs list it under "Sanctioned shared edits" with the reason. Each WP raises only the size caps it grows, by the measured delta, in the same commit as the growth. Claude implements; Codex at its most capable model reviews every WP (C-007).

Dependency chain: **WP01 → WP02 → WP03 → WP04 → WP05 → WP06 → WP07**. No WP can run in parallel with another.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Contracts first: expiry, program_floors, program schemas, D95 created, pins | WP01 | |
| T002 | Policy expiry members (core.Expiry, expiryShape, frozen policies) | WP01 | |
| T003 | Program floors and ProgramFloors read | WP01 | |
| T004 | Floors through program.status (fold 4) | WP01 | |
| T005 | Governance digest table rows | WP01 | |
| T006 | Owning vector program-floors | WP01 | |
| T007 | Size gate and validation | WP01 | |
| T008 | Contracts first: store, HTTP and common schemas; slice-5 family rows | WP02 | |
| T009 | Commitment record and the three additive manager families | WP02 | |
| T010 | membership OwnerSession; manager deps; wiring order | WP02 | |
| T011 | commitment.create with shared authorize and replay; operator actor | WP02 | |
| T012 | commitment.read with owner_session | WP02 | |
| T013 | Status family rows, route count, log exemptions | WP02 | |
| T014 | Owning vector commitment-create | WP02 | |
| T015 | Size gate and validation | WP02 | |
| T016 | Contracts first: HTTP and CLI schemas, rows, counts | WP03 | |
| T017 | Keep and withdraw | WP03 | |
| T018 | SetAway seam; pause and resume | WP03 | |
| T019 | CLI rows, shapes and help for six ops | WP03 | [P] |
| T020 | The --relates-to prefix rule | WP03 | [P] |
| T021 | Owning vectors commitment-end and commitment-cli | WP03 | |
| T022 | Size gate and validation | WP03 | |
| T023 | Contracts first: relates_to union, projections, MCP schema | WP04 | |
| T024 | Relation struct, shapes and the Commitments seam | WP04 | |
| T025 | Manager progress.go: WorkProgress and Tagged | WP04 | |
| T026 | Work-step call sites (assign, begin ok, defer, finish, cancel) | WP04 | [P] |
| T027 | Commitment branch of message.send with the recipients rule | WP04 | [P] |
| T028 | MCP message_send relates_to_id and argument row | WP04 | [P] |
| T029 | Owning vector commitment-progress | WP04 | |
| T030 | Size gate and validation | WP04 | |
| T031 | Contracts first: alert event oneOf, message alert, strings, enums | WP05 | |
| T032 | Core AlertEvent and rule constants; PublishAlert texts | WP05 | |
| T033 | Effective thresholds (policy, defaults, floors) | WP05 | |
| T034 | Due/Apply for quiet, unresponsive and abandoned; sweeper source | WP05 | |
| T035 | Operator steps and the OperatorChannel seam; TestOperatorChannelStep | WP05 | |
| T036 | Retention and delivery of retained alerts | WP05 | |
| T037 | Owning vectors commitment-quiet, -ladder, -pause, -restart | WP05 | |
| T038 | README limitations, size gate, validation | WP05 | |
| T039 | Contracts first: lead-absence surfaces and D95 clause | WP06 | |
| T040 | LeadHook.LeadDeparted in membership | WP06 | |
| T041 | Manager absence.go: opening and closing | WP06 | |
| T042 | Messaging OpenWork | WP06 | [P] |
| T043 | Due/Apply for lead_absent; retained step alert | WP06 | |
| T044 | Owning vector lead-absent | WP06 | |
| T045 | README limitation, size gate, validation | WP06 | |
| T046 | Contracts first: roster candidate commitments | WP07 | |
| T047 | Owned and the roster candidate | WP07 | |
| T048 | Owning vector roster-commitments | WP07 | |
| T049 | Skill text "Commitments" section | WP07 | [P] |
| T050 | collaboration.md and README | WP07 | [P] |
| T051 | Compatibility: CI mirror, cross-binary reopen, final measurement | WP07 | |

## WP01 – Thresholds and program floors (IC-01)

**Prompt**: [tasks/WP01-thresholds-and-floors.md](tasks/WP01-thresholds-and-floors.md)
**Dependencies**: none
**Requirements**: FR-011, NFR-001, NFR-004, NFR-006, C-001

**Summary**: Five optional policy `expiry` thresholds and program `floors` on the two operator-facing ones, with `ProgramFloors` for manager; floors visible through `program.status` (fold 4). Creates freeze row D95. Independent test: configure floors, read them back, digest unchanged when omitted.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):
T001 Contracts first: expiry, program_floors, program schemas, D95 created, pins (WP01)
T002 Policy expiry members (core.Expiry, expiryShape, frozen policies) (WP01)
T003 Program floors and ProgramFloors read (WP01)
T004 Floors through program.status (fold 4) (WP01)
T005 Governance digest table rows (WP01)
T006 Owning vector program-floors (WP01)
T007 Size gate and validation (WP01)

**Implementation sketch**: schemas and D95 → core/governance shapes → floors read → membership view and adapter → digest rows → vector → caps.
**Risks**: digest drift notifying every holder (`omitempty`, asserted twice).

## WP02 – Commitment record, create and read (IC-02)

**Prompt**: [tasks/WP02-commitment-record-create-read.md](tasks/WP02-commitment-record-create-read.md)
**Dependencies**: Depends on WP01
**Requirements**: FR-002, FR-012, NFR-001, NFR-003, NFR-004, NFR-006

**Summary**: `manager/commitments`, `manager/operator_steps`, `manager/lead_absence` (additive, final shapes); `commitment.create` (lead, operator, or a member for its own seat or limit-1 role; one authorize function for handler and replay; operator actor fold 3) and `commitment.read` with `owner_session`. Slice-5 family rows. Routes 54 → 56.

**Included subtasks**:
T008 Contracts first: store, HTTP and common schemas; slice-5 family rows (WP02)
T009 Commitment record and the three additive manager families (WP02)
T010 membership OwnerSession; manager deps; wiring order (WP02)
T011 commitment.create with shared authorize and replay; operator actor (WP02)
T012 commitment.read with owner_session (WP02)
T013 Status family rows, route count, log exemptions (WP02)
T014 Owning vector commitment-create (WP02)
T015 Size gate and validation (WP02)

**Implementation sketch**: schemas and slice-5 deltas → families and record → OwnerSession and deps → create → read → status and counts → vector → caps.
**Risks**: authority drift on replay; credential id in metadata; frozen slice-5 baselines (delta function, not edits).

## WP03 – Keep, withdraw, pause/resume, the away seam and the CLI (IC-03)

**Prompt**: [tasks/WP03-keep-withdraw-pause-cli.md](tasks/WP03-keep-withdraw-pause-cli.md)
**Dependencies**: Depends on WP02
**Requirements**: FR-004, FR-008, FR-009, FR-015, NFR-001, NFR-003, NFR-004

**Summary**: Keep (owner, evidence required), withdraw (lead or operator), pause/resume (operator only) through the single `SetAway` seam; CLI rows and response schemas for all six ops; the `--relates-to` `cm-` prefix rule. Routes 56 → 60.

**Included subtasks**:
T016 Contracts first: HTTP and CLI schemas, rows, counts (WP03)
T017 Keep and withdraw (WP03)
T018 SetAway seam; pause and resume (WP03)
T019 CLI rows, shapes and help for six ops (WP03)
T020 The --relates-to prefix rule (WP03)
T021 Owning vectors commitment-end and commitment-cli (WP03)
T022 Size gate and validation (WP03)

**Parallel opportunities**: T019 and T020 touch different CLI functions once T016 lands.
**Risks**: CLI cap at its limit; prefix rule must keep `m-` → `request` (`msg-work-related`).

## WP04 – Progress seams (IC-04)

**Prompt**: [tasks/WP04-progress-seams.md](tasks/WP04-progress-seams.md)
**Dependencies**: Depends on WP03
**Requirements**: FR-003, FR-004, NFR-001, NFR-003, NFR-004, C-003

**Summary**: Work steps on a tracked ref (equality only) and `relates_to {commitment}` messages are progress, nothing else; zero-recipient tagged messages are recorded honestly; both response projections widened (fold 2); MCP `relates_to_id`.

**Included subtasks**:
T023 Contracts first: relates_to union, projections, MCP schema (WP04)
T024 Relation struct, shapes and the Commitments seam (WP04)
T025 Manager progress.go: WorkProgress and Tagged (WP04)
T026 Work-step call sites (assign, begin ok, defer, finish, cancel) (WP04)
T027 Commitment branch of message.send with the recipients rule (WP04)
T028 MCP message_send relates_to_id and argument row (WP04)
T029 Owning vector commitment-progress (WP04)
T030 Size gate and validation (WP04)

**Parallel opportunities**: T026, T027 and T028 touch separate files once T024 and T025 land.
**Risks**: a missed call site; a reader indexing `deliveries[0]`.

## WP05 – Ladder engine (IC-05)

**Prompt**: [tasks/WP05-ladder-engine.md](tasks/WP05-ladder-engine.md)
**Dependencies**: Depends on WP04
**Requirements**: FR-005, FR-006, FR-007, FR-008, NFR-001, NFR-002, NFR-004, NFR-007, C-002, C-005, C-006, SC-001, SC-002, SC-003, SC-004

**Summary**: Manager becomes the sweeper's third rule source: quiet (owner prompt, lead told), unresponsive (operator step via `OperatorChannel`), abandoned (proposal only; also past the away limit). Exactly once per stage per recipient across restarts; later stages anchor to `entered_at` (fold 5); retained lead alerts held in the commitment and step records, not `manager/alerts`.

**Included subtasks**:
T031 Contracts first: alert event oneOf, message alert, strings, enums (WP05)
T032 Core AlertEvent and rule constants; PublishAlert texts (WP05)
T033 Effective thresholds (policy, defaults, floors) (WP05)
T034 Due/Apply for quiet, unresponsive and abandoned; sweeper source (WP05)
T035 Operator steps and the OperatorChannel seam; TestOperatorChannelStep (WP05)
T036 Retention and delivery of retained alerts (WP05)
T037 Owning vectors commitment-quiet, -ladder, -pause, -restart (WP05)
T038 README limitations, size gate, validation (WP05)

**Risks**: sweep loop (Apply always advances); duplicate alerts after restart; request-rule regression.

## WP06 – Lead absence (IC-06)

**Prompt**: [tasks/WP06-lead-absence.md](tasks/WP06-lead-absence.md)
**Dependencies**: Depends on WP05
**Requirements**: FR-010, FR-011, NFR-001, NFR-002, NFR-004, C-002, C-006

**Summary**: `LeadHook.LeadDeparted` and the create hook open one absence per continuous absence (fold 1); at `since + T` (floor applied) a project owing work is raised with one operator step and one retained alert for the next lead; a timely return raises nothing.

**Included subtasks**:
T039 Contracts first: lead-absence surfaces and D95 clause (WP06)
T040 LeadHook.LeadDeparted in membership (WP06)
T041 Manager absence.go: opening and closing (WP06)
T042 Messaging OpenWork (WP06)
T043 Due/Apply for lead_absent; retained step alert (WP06)
T044 Owning vector lead-absent (WP06)
T045 README limitation, size gate, validation (WP06)

**Parallel opportunities**: T042 is independent of T040–T041.
**Risks**: double raise in one absence; pre-upgrade absence (documented limit).

## WP07 – Roster fact, skill text, docs and compatibility (IC-07, IC-08, IC-09)

**Prompt**: [tasks/WP07-roster-skill-docs-compat.md](tasks/WP07-roster-skill-docs-compat.md)
**Dependencies**: Depends on WP06
**Requirements**: FR-001, FR-013, FR-014, NFR-001, NFR-004, NFR-005, NFR-006, C-004, C-007, SC-005

**Summary**: Roster candidates show owned active commitments as a fact; the agent skill gains a "Commitments" section; docs updated; full CI mirror, cross-binary store reopen from `main`, D95 completeness and the final size measurement for the lean audit.

**Included subtasks**:
T046 Contracts first: roster candidate commitments (WP07)
T047 Owned and the roster candidate (WP07)
T048 Owning vector roster-commitments (WP07)
T049 Skill text "Commitments" section (WP07)
T050 collaboration.md and README (WP07)
T051 Compatibility: CI mirror, cross-binary reopen, final measurement (WP07)

**Parallel opportunities**: T049 and T050 are documentation, independent of T046–T048.
**Risks**: roster body drift (`omitempty`); reopen claimed without evidence.

## Requirement coverage

| Requirement | WP(s) | Owning check |
|---|---|---|
| FR-001 Existing contract preserved | WP07 (every WP runs the ratchet) | all existing slice-1, 4a, 5, 6 suites |
| FR-002 Create a commitment | WP02 | `commitment-create` |
| FR-003 Progress only when tagged or tracked | WP04 | `commitment-progress` |
| FR-004 Tag a message (CLI, HTTP, MCP) | WP03 (CLI prefix), WP04 | `commitment-progress`, `TestToolArguments` row |
| FR-005 Quiet | WP05 | `commitment-quiet` |
| FR-006 Unresponsive | WP05 | `commitment-ladder` |
| FR-007 Presumed abandoned | WP05 | `commitment-ladder`, `commitment-pause` |
| FR-008 Operator pause | WP03 (record), WP05 (clock) | `commitment-end`, `commitment-pause` |
| FR-009 Keep and withdraw | WP03 | `commitment-end` |
| FR-010 Lead absent | WP06 | `lead-absent` |
| FR-011 Thresholds and floors | WP01, WP06 (floor effect) | `program-floors`, digest rows, `lead-absent` |
| FR-012 Read commitments | WP02 | `commitment-create` |
| FR-013 Roster fact | WP07 | `roster-commitments` |
| FR-014 Skill text | WP07 | `TestAgentInstructionCommandsParse` |
| FR-015 Away seam | WP03 | review check: pause/resume reach `SetAway` |
| NFR-001 Contracts first | every WP | schema + vector before implementation; D95 clauses |
| NFR-002 Exactly once per stage | WP05, WP06 | `commitment-restart`, `lead-absent` |
| NFR-003 Scoped authority, no secrets | WP02, WP03, WP04 | must-cover cases 1–5 in `commitment-create`, `commitment-end`, `commitment-progress` |
| NFR-004 Lean posture | every WP | measured cap raises; one owning check per behaviour |
| NFR-005 Cross-platform CI | WP07 | PR checks on Linux, macOS, Windows (lead) |
| NFR-006 Store compatibility | WP01, WP02, WP07 | additive families, optional members; cross-binary reopen evidence |
| NFR-007 Timing | WP05 | stage entry within one sweep + 1 s of `due_at` in the ladder vectors |
| C-001 Kent's rulings | WP01 (and all) | review |
| C-002 Never acts on work | WP05, WP06 | `commitment-ladder` unchanged-state step |
| C-003 Opaque refs | WP04 | substring step in `commitment-progress` |
| C-004 Inside the Go system | WP07 | review |
| C-005 Scope boundary | WP05 | `OperatorChannel` no-op default |
| C-006 Rare faults | WP05, WP06 | README known limitations |
| C-007 Vehicle | WP07 (and all) | Codex review per WP; no Actions changes |
| SC-001 – SC-004 | WP05 | `commitment-quiet`, `commitment-ladder`, `commitment-restart` |
| SC-005 | WP07 | full suites and PR CI |

## Shared-file ownership (first editor owns; later WPs edit as sanctioned shared edits)

| File | Owner | Later editors |
|---|---|---|
| `internal/buildgate/gates_test.go`, slice-1 `freeze.md`, `surfaces.md`, `contract-tests.md`, `schemas/common.schema.json`, `freeze-rows.txt`, `frozen-vector-ids.txt`, `internal/storage/migrate/frozen.go`, `internal/api/wire.go`, `internal/core/types.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json` | WP01 | WP02–WP07 as needed |
| `internal/api/routes_test.go`, `internal/contracttest/validate/validate_test.go`, `internal/contracttest/gates/frozen_fields_test.go`, `internal/api/logops_test.go`, slice-5 `controller.status.response` (HTTP, CLI) and `log-line.schema.json`, `internal/manager/api.go`, `internal/manager/commitments.go` | WP02 | WP03–WP07 as needed |
| `internal/messaging/messages.go`, `store/messaging-messages.schema.json` | WP04 | WP05 |
| `README.md`, `internal/manager/{ladder.go, publish.go, steps.go}` | WP05 | WP06, WP07 |

## Analysis folds (2026-12-21)

The cross-artifact analysis (analysis-report.md, verdict ready: 0 critical, 0 high, 3 medium, 7 low) was recorded at c234cf5. The orchestrator settles the three medium findings here; the low ones are left to the owning WP's judgment and the README limitations.

- **I1 (WP02):** role uniqueness is a validity check, after authority: a worker naming its own non-unique role gets `request_invalid` `/owner_role` `role_not_unique` (research F-04 amended).
- **C1 (WP02, WP03):** validator check 7 (`internal/contracttest/validate/coverage.go:70-105`) needs an owning vector step per operation for every response-schema code outside the shared list (`busy`, `acknowledgement_required`, `not_found`, `state_conflict` included). Follow the existing capacity and work.defer schemas: list a code only if the op can return it, and cover each listed code with a step or the validator's accepted coverage (run `go test ./internal/contracttest/...` to see). Drop a code rather than add an artificial step when the op cannot reach it. The vector budget grows by what this needs; record it.
- **U1 (WP06):** `LeadDeparted` always starts a new absence episode when no other lead is live, closing any `raised` record first: a lead departure proves a lead was present since the raise, so the earlier absence ended (this covers a lead that returned by continuity rejoin without acknowledging). Repeated observations of an already-gone session stay idempotent (fold 1), and `commitment.create` still opens one only when no record is `null` or `raised`.
