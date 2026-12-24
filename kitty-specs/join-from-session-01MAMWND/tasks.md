# Tasks: Join from a session: installer, launcher and project-then-role menu

**Mission**: `join-from-session-01MAMWND` | **Planning/base branch**: `feat/join-from-session` | **Merge target**: `feat/join-from-session`, then a PR into `main`
**Inputs**: [spec.md](spec.md) (with the FR-003 correction of 2026-12-24), [plan.md](plan.md) (revision 1, after the post-plan review), [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md), [contracts/](contracts/)

Seven work packages, following the plan's decomposition sketch (packages A to G) with no merge and no split. They are numbered in execution order, so the plan's F (enrol menu) is WP05 and E (installer) is WP06.

**Models**: every WP is implemented by Fable 5.2 and reviewed by a different model that the lead assigns. WP04 and WP06 are security and credential work packages.

**Ownership**: `owned_files` are disjoint across work packages. Two shared edits are sanctioned and recorded in the hand-off of the WP that makes them:
- each WP that grows a package edits its own cap row in `internal/buildgate/gates_test.go` (the file is owned by WP07, which only re-measures);
- WP06 edits the `install.configure` option string in `internal/cli/commands.go` and its one row in `internal/cli/commands_test.go`, both owned by WP04, which is finished by then (the plan's ownership note).

**Order of shared cap rows** (plan): `install` is raised by WP02, then WP06. `cli` is raised by WP04, then WP05, then WP06. `launcher` is raised by WP03 only. The dependencies below enforce this order.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Freeze row D133; "Amended by D133" on D107 and D91; freeze-row pin | WP01 |  |
| T002 | `surfaces.md`: the enrolment sentence, the Fallback paragraph and step 5 | WP01 |  |
| T003 | `surfaces.md`: `install configure`, the CLI table rows, the new `claude` section | WP01 |  |
| T004 | `install.configure` response schema delta; the D107 sentences in the enrol schema description; slice-4b pin | WP01 | [P] |
| T005 | Vectors `cl-install-agents`, `cl-enroll-lead-vacant`, `cl-enroll-lead-held`; `cl-enroll-boundary` step 5; frozen ids; `contract-tests.md`; fail-first run | WP01 |  |
| T006 | Gates (WP01) | WP01 |  |
| T007 | Wording tests for ask-before-lead and the numbered exchange, written first | WP02 | [P] |
| T008 | `shared.md`: numbered exchange (D3) and lead (D1) | WP02 |  |
| T009 | `claude.md` and `codex.md`: where the conversation reference comes from | WP02 | [P] |
| T010 | `skills.go`: embed and render; `TestSkillRender` | WP02 | [P] |
| T011 | `install` cap and gates (WP02) | WP02 |  |
| T012 | `TestPlainArgs` table, written first | WP03 |  |
| T013 | Planner: reading `head`, the value table, pass-through | WP03 |  |
| T014 | Planner: conversation choice, attached argv, environment rule | WP03 |  |
| T015 | Process replace (Unix) and spawn-and-wait (Windows) | WP03 | [P] |
| T016 | `launcher` cap (exact) and gates (WP03) | WP03 |  |
| T017 | `TestClaudeStart` with a fake `claude`, security and prune assertions first | WP04 |  |
| T018 | The `claude` entry: pass-through and unattached paths | WP04 |  |
| T019 | Attached path: client config, per-run MCP config, prune | WP04 |  |
| T020 | Starting the provider; the not-found message | WP04 |  |
| T021 | Registry row, class, help and the `main` pre-dispatch | WP04 | [P] |
| T022 | `cli` cap and gates (WP04) | WP04 |  |
| T023 | `TestEnrollMenuLeadVacancy` with the recovery row, written first | WP05 |  |
| T024 | Project boundary: labels and commands | WP05 |  |
| T025 | Role boundary: `Lead P (vacant)` first, no default while vacant | WP05 |  |
| T026 | The worker-shortcut guard | WP05 |  |
| T027 | Go acceptance tests updated; enrol vectors green on a real binary | WP05 |  |
| T028 | `cli` cap and gates (WP05) | WP05 |  |
| T029 | The five must-cover tests and the three-sentinel scan, written first | WP06 |  |
| T030 | Options, grammar and the checks before any write | WP06 |  |
| T031 | `agentskills.go`: targets, containment, compare, owner-only atomic write | WP06 |  |
| T032 | Verified backups outside every skills tree | WP06 |  |
| T033 | `alias.go`: the line, the rc file, the marked block; `TestAliasBlock` | WP06 | [P] |
| T034 | Registration handoff through `identity.register` | WP06 |  |
| T035 | Output: data fields, codes and text | WP06 |  |
| T036 | `cl-install-agents` green on a real binary | WP06 |  |
| T037 | `install` and `cli` caps and gates (WP06) | WP06 |  |
| T038 | Re-measure every cap on the integrated branch | WP07 |  |
| T039 | The full gate set, mirroring CI | WP07 |  |
| T040 | Quickstart sections 1 and 2 in a scratch HOME | WP07 |  |
| T041 | Quickstart section 3: checklist for the operator, results recorded | WP07 |  |
| T042 | Lean audit and the PR report | WP07 |  |

## Phase 1 - Contracts and foundations (three work packages in parallel)

### WP01 - Contract deltas and freeze row D133

- **Prompt**: [tasks/WP01-contract-deltas-d133.md](tasks/WP01-contract-deltas-d133.md)
- **Plan package**: A, IC-01
- **Goal**: freeze row D133, the amended `surfaces.md` text, the `install.configure` schema, the CLI table rows and three new vectors are published before the code.
- **Priority**: P1. **Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `go test ./internal/contracttest/gates/`.
- **Requirements**: FR-010; the contract side of FR-002, FR-004, FR-005, FR-007, FR-008.
- **Dependencies**: none.
- **Cap rows it edits**: none (no Go code).
- **Subtasks**:
  T001 Freeze row D133; "Amended by D133" on D107 and D91; freeze-row pin (WP01)
  T002 `surfaces.md`: the enrolment sentence, the Fallback paragraph and step 5 (WP01)
  T003 `surfaces.md`: `install configure`, the CLI table rows, the new `claude` section (WP01)
  T004 `install.configure` response schema delta; the D107 sentences in the enrol schema description; slice-4b pin (WP01)
  T005 Vectors `cl-install-agents`, `cl-enroll-lead-vacant`, `cl-enroll-lead-held`; `cl-enroll-boundary` step 5; frozen ids; `contract-tests.md`; fail-first run (WP01)
  T006 Gates (WP01) (WP01)
- **Sketch**: row D133 and the pin -> enrolment text -> installer and launcher text -> schema -> vectors and frozen ids -> fail-first run -> gates.
- **Risks**: the three new vectors are red until WP05 and WP06 land, by design; vector output differs by platform; the pinned enrol schema (`enroll.advance.response.schema.json`) is edited by WP01 only, and only its description (the D107 default and fallback sentences); the shape is unchanged, `common.schema.json` stays untouched, and WP01 regenerates the slice-4b pin (amended 2026-12-24, orchestrator ruling, 2026-12-24).

### WP02 - Skill sources and renderer

- **Prompt**: [tasks/WP02-skill-sources-renderer.md](tasks/WP02-skill-sources-renderer.md)
- **Plan package**: B, IC-02
- **Goal**: the three skill sources are embedded and rendered byte-stably in D91's order from four inputs, and the skill says: numbered exchange, ask before lead, where the reference comes from.
- **Priority**: P1. **Independent test**: `go test ./internal/install/ -run TestSkillRender` and `go test ./internal/cli/ -run TestAgentInstructions`.
- **Requirements**: FR-001, FR-009, NFR-002, C-003.
- **Dependencies**: none.
- **Cap rows it edits**: `install` (first raise).
- **Subtasks**:
  T007 Wording tests for ask-before-lead and the numbered exchange, written first (WP02)
  T008 `shared.md`: numbered exchange (D3) and lead (D1) (WP02)
  T009 `claude.md` and `codex.md`: where the conversation reference comes from (WP02)
  T010 `skills.go`: embed and render; `TestSkillRender` (WP02)
  T011 `install` cap and gates (WP02) (WP02)
- **Sketch**: wording tests (red) -> `shared.md` -> provider sections -> embed and render -> cap and gates.
- **Risks**: the renderer must not resolve the executable; skill text must name no admin command.

### WP03 - Launcher argv planner and process replace

- **Prompt**: [tasks/WP03-launcher-argv-planner.md](tasks/WP03-launcher-argv-planner.md)
- **Plan package**: C, IC-03
- **Goal**: a pure planner turns the operator's args and the terminal state into pass-through, attached or unattached, with the final argv and the environment rule; one process-start function per platform.
- **Priority**: P1. **Independent test**: `go test ./internal/launcher/ -run TestPlainArgs`.
- **Requirements**: FR-004, FR-011, C-004.
- **Dependencies**: none.
- **Cap rows it edits**: `launcher` (only raise, exact).
- **Subtasks**:
  T012 `TestPlainArgs` table, written first (WP03)
  T013 Planner: reading `head`, the value table, pass-through (WP03)
  T014 Planner: conversation choice, attached argv, environment rule (WP03)
  T015 Process replace (Unix) and spawn-and-wait (Windows) (WP03)
  T016 `launcher` cap (exact) and gates (WP03) (WP03)
- **Sketch**: table test (red) -> head walk and pass-through -> conversation and argv -> process start -> cap and gates.
- **Risks**: any doubt must resolve to pass-through; bus flags go after the operator's args; `launcher` is an exact cap row.

## Phase 2 - Launcher and menu (in sequence: both raise the `cli` cap row)

### WP04 - The agent-bus claude command

- **Prompt**: [tasks/WP04-claude-command.md](tasks/WP04-claude-command.md)
- **Plan package**: D, IC-04
- **Goal**: `agent-bus claude` starts Claude with the bus channel for a plain interactive start and passes every other use through; the command is registered as operator class and pre-dispatched.
- **Priority**: P1. **Independent test**: `go test ./internal/cli/ -run TestClaudeStart` and `go test ./cmd/agent-bus/`.
- **Requirements**: FR-004, FR-006, FR-011, NFR-001.
- **Dependencies**: WP03.
- **Cap rows it edits**: `cli` (first raise).
- **Subtasks**:
  T017 `TestClaudeStart` with a fake `claude`, security and prune assertions first (WP04)
  T018 The `claude` entry: pass-through and unattached paths (WP04)
  T019 Attached path: client config, per-run MCP config, prune (WP04)
  T020 Starting the provider; the not-found message (WP04)
  T021 Registry row, class, help and the `main` pre-dispatch (WP04)
  T022 `cli` cap and gates (WP04) (WP04)
- **Sketch**: start test with security assertions (red) -> silent paths -> attached path -> provider start -> registry and dispatch -> cap and gates.
- **Risks**: a pass-through start must be silent and need no config; the prune must touch only the launcher's own files; no credential in the MCP config.

### WP05 - Enrol menu with a vacant lead

- **Prompt**: [tasks/WP05-enrol-menu-lead-vacancy.md](tasks/WP05-enrol-menu-lead-vacancy.md)
- **Plan package**: F, IC-06
- **Goal**: `enroll advance` labels a project whose lead is vacant, lists `Lead P (vacant)` first with no default, and hands back the worker command only for a fresh or demonstrably unscoped join.
- **Priority**: P1. **Independent test**: `go test ./internal/cli/ -run TestEnrollMenuLeadVacancy` and the three enrol vectors on a real binary.
- **Requirements**: FR-007, FR-008; SC-003.
- **Dependencies**: WP01 (vectors and surfaces), WP04 (order of the `cli` cap row).
- **Cap rows it edits**: `cli` (second raise).
- **Subtasks**:
  T023 `TestEnrollMenuLeadVacancy` with the recovery row, written first (WP05)
  T024 Project boundary: labels and commands (WP05)
  T025 Role boundary: `Lead P (vacant)` first, no default while vacant (WP05)
  T026 The worker-shortcut guard (WP05)
  T027 Go acceptance tests updated; enrol vectors green on a real binary (WP05)
  T028 `cli` cap and gates (WP05) (WP05)
- **Sketch**: menu table with the recovery row (red) -> project boundary -> role boundary -> shortcut guard -> acceptance tests and vectors -> cap and gates.
- **Risks**: a shortcut that is too broad overwrites a role the operator authorised; the server's menu and the wake menu must not change.

## Phase 3 - Installer

### WP06 - Installer agents, alias and registration handoff

- **Prompt**: [tasks/WP06-installer-agents-alias.md](tasks/WP06-installer-agents-alias.md)
- **Plan package**: E, IC-05
- **Goal**: `install configure --agents` registers a blank profile through the existing operation, writes each provider's skill safely with verified backups outside every skills tree, reports every file, and writes the alias only under `--alias`.
- **Priority**: P1. **Independent test**: `go test ./internal/install/ -run 'TestConfigureAgents|TestAlias'` and `cl-install-agents` on a real binary.
- **Requirements**: FR-002, FR-003 (as corrected 2026-12-24), FR-005, FR-006, NFR-001, NFR-002, C-004; SC-005, SC-006.
- **Dependencies**: WP01 (schema and vector), WP02 (renderer), WP05 (order of the `cli` cap row).
- **Cap rows it edits**: `install` (second raise), `cli` (third raise).
- **Subtasks**:
  T029 The five must-cover tests and the three-sentinel scan, written first (WP06)
  T030 Options, grammar and the checks before any write (WP06)
  T031 `agentskills.go`: targets, containment, compare, owner-only atomic write (WP06)
  T032 Verified backups outside every skills tree (WP06)
  T033 `alias.go`: the line, the rc file, the marked block; `TestAliasBlock` (WP06)
  T034 Registration handoff through `identity.register` (WP06)
  T035 Output: data fields, codes and text (WP06)
  T036 `cl-install-agents` green on a real binary (WP06)
  T037 `install` and `cli` caps and gates (WP06) (WP06)
- **Sketch**: five must-cover tests (red) -> options and checks -> targets, containment, write -> backups -> alias -> registration -> output -> vector -> caps and gates.
- **Risks**: every check before the first write; the registration secret and the operator bearer never mix; no write through a link; the rc file changes only under `--alias`.

## Phase 4 - Integration

### WP07 - Integration, caps and the PR report

- **Prompt**: [tasks/WP07-integration-report.md](tasks/WP07-integration-report.md)
- **Plan package**: G, IC-07
- **Goal**: every cap is re-measured on the integrated branch, all gates and vectors run, the quickstart runs in a scratch HOME, and the PR report carries the required notes.
- **Priority**: P2. **Independent test**: the full CI-mirroring gate set and quickstart sections 1 and 2.
- **Requirements**: FR-010; C-001, C-002, C-005, C-006, C-007; SC-001, SC-002, SC-004, SC-007.
- **Dependencies**: WP01, WP02, WP03, WP04, WP05, WP06.
- **Cap rows it edits**: re-measure only.
- **Subtasks**:
  T038 Re-measure every cap on the integrated branch (WP07)
  T039 The full gate set, mirroring CI (WP07)
  T040 Quickstart sections 1 and 2 in a scratch HOME (WP07)
  T041 Quickstart section 3: checklist for the operator, results recorded (WP07)
  T042 Lean audit and the PR report (WP07)
- **Sketch**: caps -> gates -> quickstart 1 and 2 -> operator checklist for section 3 -> lean audit and report.
- **Risks**: quickstart section 3 needs a signed-in provider and the operator; nothing may reach the real profile.

## Dependency graph

```text
WP01 ----------------------------+
WP02 --------------------------+ |
WP03 -> WP04 -> WP05 (needs WP01) -> WP06 (needs WP01, WP02) -> WP07 (needs all)
```

WP01, WP02 and WP03 can start together. WP04, WP05 and WP06 run in sequence because all three edit files in `internal/cli` and raise its cap row.

## Requirement coverage

| Requirement | Work packages |
|---|---|
| FR-001 | WP02 |
| FR-002 | WP06 (contract side: WP01) |
| FR-003 | WP06 |
| FR-004 | WP03, WP04 |
| FR-005 | WP06 |
| FR-006 | WP04, WP06 |
| FR-007 | WP05 |
| FR-008 | WP05 |
| FR-009 | WP02 |
| FR-010 | WP01, WP07 |
| FR-011 | WP03, WP04 |
| NFR-001 | WP04, WP06 |
| NFR-002 | WP02, WP06 |
| C-001, C-002, C-005, C-006, C-007 | WP07 (the safety rules in every prompt carry C-002) |
| C-003 | WP02 |
| C-004 | WP03, WP06 |
| SC-001, SC-002, SC-004, SC-007 | WP07 |
| SC-003 | WP05 |
| SC-005, SC-006 | WP06 |

## Must-cover security cases and their owners

| Case | Test | Owner |
|---|---|---|
| No credential in any written file or output | `TestConfigureAgentsHasNoSecrets`; the same assertion inside `TestClaudeStart` (three sentinels) | WP06; WP04 |
| Backup before replacing a differing file | `TestConfigureAgentsBacksUp` | WP06 |
| Owner-only modes | `TestConfigureAgentsModes`; the mode assertion in `TestClaudeStart` | WP06; WP04 |
| Nothing outside the target directories | `TestConfigureAgentsWritesOnlyTargets` | WP06 |
| The alias is written only with `--alias` | `TestAliasOnlyWithFlag` | WP06 |

Each is written before the code it guards and seen to fail first.
