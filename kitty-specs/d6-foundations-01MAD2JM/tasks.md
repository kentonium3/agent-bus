# Work Packages: Directive 6 foundations

**Inputs**: `kitty-specs/d6-foundations-01MAD2JM/` - spec.md, plan.md (AD-1 to AD-10), research.md, data-model.md, contracts/contract-deltas.md (K-1 to K-16), quickstart.md
**Branches**: planning base and merge target `feat/d6-foundations`
**Implementer**: Codex gpt-6.2-astra. **Reviewer**: Claude Fable 5.2, with Opus 5.5 as fallback.

**Tests**: required. Each behaviour test is seen failing first. Contracts change before or with the code (charter P2).

**Order**: the packages run one after another. They share the common schema, the vector gates and the MCP mirror, so running them in parallel would only create conflicts.

**Task tracking**: the rows below are reference rows. Record completion with `spec-kitty agent tasks mark-status T001 --status done`.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Contracts for warnings, stale text and inspect | WP01 | |
| T002 | Warning type and envelope | WP01 | |
| T003 | Client accepts and keeps warnings | WP01 | |
| T004 | Stale warnings per scope and the acknowledge command | WP01 | |
| T005 | Text output | WP01 | |
| T006 | Wake reminder | WP01 | |
| T007 | MCP mirror and round trip | WP01 | |
| T008 | Contracts for the menu | WP02 | |
| T009 | One menu function | WP02 | |
| T010 | Use it on every path | WP02 | |
| T011 | Offer answers name their role | WP02 | |
| T012 | Behaviour tests | WP02 | |
| T013 | Contracts for enrolment | WP03 | |
| T014 | Remember the requested scope | WP03 | |
| T015 | Scope on every generated command | WP03 | |
| T016 | Conflicts and offers | WP03 | |
| T017 | Cancel clears the local entry | WP03 | |
| T018 | Complete enrol output | WP03 | |
| T019 | Lead never becomes worker | WP03 | |
| T020 | Render the complete menu | WP04 | |
| T021 | Show the approval state | WP04 | |
| T022 | Repeat only on a real change | WP04 | |
| T023 | Parity test | WP04 | |
| T024 | Contract text | WP05 | |
| T025 | Freeze row D107 | WP05 | |
| T026 | Skill text | WP05 | |
| T027 | Final acceptance | WP05 | |
| T028 | Rollout notes | WP05 | |

## Work packages

### WP01 - Warnings carry an exact command (IC-01)

**Goal**: A stale session gets one warning per stale scope, each with the exact inspect command. The inspect reply carries the finished acknowledge command. Text output, JSON and the wake reminder show the same command.
**Priority**: P1. **Prompt**: `tasks/WP01-warnings-with-commands.md`
**Requirement Refs**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-013, NFR-001, NFR-002, NFR-003, C-001, C-004
**Dependencies**: None
**Independent test**: A session stale in its project and one program reads two warnings, project first, each with its own inspect command.

T001 Contracts for warnings, stale text and inspect (WP01)
T002 Warning type and envelope (WP01)
T003 Client accepts and keeps warnings (WP01)
T004 Stale warnings per scope and the acknowledge command (WP01)
T005 Text output (WP01)
T006 Wake reminder (WP01)
T007 MCP mirror and round trip (WP01)

**Implementer**: Codex gpt-6.2-astra, xhigh effort.

### WP02 - Join menu is computed on every read and explains full roles (IC-02)

**Goal**: Every reply that returns a join menu computes it at that moment and lists each full role with its limit, holders, message and the command that shows who holds the slots.
**Priority**: P1. **Prompt**: `tasks/WP02-server-join-menu.md`
**Requirement Refs**: FR-006, FR-007, FR-008, NFR-001, NFR-002, C-002
**Dependencies**: WP01
**Independent test**: A full role is reported with limit and holders on a new join, a pinned read, an outdated answer, a declined offer and a slot lost during acknowledgement.

T008 Contracts for the menu (WP02)
T009 One menu function (WP02)
T010 Use it on every path (WP02)
T011 Offer answers name their role (WP02)
T012 Behaviour tests (WP02)

**Implementer**: Codex gpt-6.2-astra, high effort.

### WP03 - Enrolment keeps the requested role (IC-03, command line)

**Goal**: An agent that asked for one role is never moved to another by a command the bus supplied, whatever is interrupted, and enrolment explains a full or unpublished role.
**Priority**: P1. **Prompt**: `tasks/WP03-enrol-keeps-requested-role.md`
**Requirement Refs**: FR-002, FR-005, FR-006, FR-009, NFR-001, NFR-002, SC-003, SC-004, C-006
**Dependencies**: WP02
**Independent test**: No sequence in T019 starts a worker join for an agent that asked for lead.

T013 Contracts for enrolment (WP03)
T014 Remember the requested scope (WP03)
T015 Scope on every generated command (WP03)
T016 Conflicts and offers (WP03)
T017 Cancel clears the local entry (WP03)
T018 Complete enrol output (WP03)
T019 Lead never becomes worker (WP03)

**Implementer**: Codex gpt-6.2-astra, high effort.

### WP04 - The wake menu shows everything the command line shows (IC-03, wake channel)

**Goal**: A seat joining through its wake channel sees numbers, labels, approvers, commands and full-role reasons, and is notified again only when its choices change.
**Priority**: P2. **Prompt**: `tasks/WP04-complete-wake-menu.md`
**Requirement Refs**: FR-010, FR-011, FR-006, SC-005, NFR-003
**Dependencies**: WP03
**Independent test**: Every menu state shows all its choices, including those with no command.

T020 Render the complete menu (WP04)
T021 Show the approval state (WP04)
T022 Repeat only on a real change (WP04)
T023 Parity test (WP04)

**Implementer**: Codex gpt-6.2-astra, high effort.

### WP05 - Contract text, skill, freeze row and final acceptance (IC-04)

**Goal**: The frozen text, its decision row and the installed skill say what the product does, and the quickstart passes on a throwaway bus.
**Priority**: P1. **Prompt**: `tasks/WP05-contract-text-skill-acceptance.md`
**Requirement Refs**: FR-012, SC-001, SC-002, C-002, C-003, C-005
**Dependencies**: WP01, WP02, WP03, WP04
**Independent test**: Row D107 is appended at the end of the table and the gates pass without update flags.

T024 Contract text (WP05)
T025 Freeze row D107 (WP05)
T026 Skill text (WP05)
T027 Final acceptance (WP05)
T028 Rollout notes (WP05)

**Implementer**: Codex gpt-6.2-astra, high effort.
