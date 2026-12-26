# Tasks: Operator join form

**Mission**: `operator-join-form-01MAQW4B` | **Planning/base branch**: `feat/operator-join-form` | **Merge target**: `feat/operator-join-form`, then a PR into `main`
**Inputs**: [spec.md](spec.md), [plan.md](plan.md) (with its "Round-2 folds" section, which governs where it differs from D1 to D11), [research.md](research.md), [data-model.md](data-model.md), [contracts/join-form-tool.md](contracts/join-form-tool.md), [contracts/join-outcome-codes.md](contracts/join-outcome-codes.md), [quickstart.md](quickstart.md)

Eight work packages, one per implementation concern IC-01 to IC-08 of the plan. The plan's decomposition sketch is kept, with one change of order: WP04 now waits for WP02 and WP03, and WP05 waits for WP04, because WP02 and WP04 both raise the `cli` cap row and WP03, WP04, WP05 and WP06 all raise the `wake` cap row (see "Order of shared cap rows").

**Models**: every WP is implemented by Fable 5.2 (`claude-fable-5-2`) and reviewed by a different model that the lead assigns. WP05, WP06 and WP07 are credential or identity work packages (WP05 and WP06 bind a conversation to a session; WP07 writes another program's configuration and must never read or print values of a legacy entry).

**Lead conditions (2026-12-26, accepting the round-2 folds)**:
- WP07's first subtask (T035) pins BOTH `CODEX_HOME` and `HOME` in the shared installer test fixture, shows it red-then-green with a guard test, and is committed on its own BEFORE any subtask that writes Codex config. No other WP writes Codex config before T035 is approved; WP08, the only other WP that runs the Codex install path, depends on WP07.
- The pre-merge Codex review (WP08, T047) is told in its brief that the post-plan round-2 folds (plan.md "Round-2 folds") were never re-reviewed.

## Ownership

`owned_files` are disjoint across work packages. These shared edits are sanctioned, each recorded in the hand-off of the WP that makes it, with a one-line reason:
- Each WP that grows a Go package edits its own cap row in `internal/buildgate/gates_test.go`. The file is owned by WP08, which only re-measures.
- WP05 edits `internal/wake/tools.go` (owned by WP01, finished by then) to dispatch `join.form` and `join.acknowledge` and to exempt them from the unbound `not_member` rule, and `internal/wake/attach.go` (owned by WP06, which starts after WP05) to hand the peer and the client capabilities to the join tools in the Claude path.
- WP04 and WP07 may amend a row of `docs/design/slice-1-contracts/contract-tests.md` (owned by WP02) when the text of a vector they change names the old behaviour.
- WP04 may add rows to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (owned by WP02) only if it adds a vector id; changing an existing vector needs no row.

**Vectors live with the WP whose code makes them pass.** Each such WP writes or changes the vector first, records the fail-first run on its base, then makes it pass. WP01 freezes schemas, descriptors, codes and freeze rows, and the Go contract tests that compare the embedded mirrors with them (charter P2); it adds no vector, so no WP hands red vectors to another.

## Order of shared cap rows

| Row | Raised by, in order |
| --- | --- |
| `contract` (exact row) | WP01 |
| `wake` | WP01 (descriptor mirror), WP03, WP04, WP05, WP06 |
| `cli` | WP01 (command rows), WP02, WP04 |
| `membership` | WP02 |
| `api` | WP02 |
| `install` | WP07 |

The dependencies below enforce this order. WP08 re-measures every row on the integrated branch.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Freeze row D134 and "Amended by D134" on D133; freeze-row pin | WP01 |  |
| T002 | slice-1 `surfaces.md`: `join.choices`, enrolment D4 and D5, `install configure` Codex entry, `attach --provider codex`, the FR-012 limits, CLI table rows | WP01 |  |
| T003 | slice-1 schemas: `join.choices` (HTTP and CLI), `enroll.advance` `data.waits` (slice-4b pin), `install.configure` `codex_config` (R2-new4) | WP01 | [P] |
| T004 | slice-4a: `mcp-tools.schema.json` descriptors and `surfaces.md`; the embedded mirror in `internal/wake/tools.go`; `TestToolDescriptors` at 24 | WP01 |  |
| T005 | Outcome codes: `codes.go` constants and catalogue entries; `contract` cap (exact) | WP01 | [P] |
| T006 | CLI command rows for `join.choices` and `attach --provider codex`; help; `TestCommandTable` | WP01 |  |
| T007 | Gates (WP01) | WP01 |  |
| T008 | Membership owning test for `join.choices`, written first (C-006, R2-new2) | WP02 |  |
| T009 | `internal/membership/joinchoices.go`: the read-only operation and its registration | WP02 |  |
| T010 | The `GET /v1/join/choices` route and `TestTransportTable` | WP02 |  |
| T011 | CLI client method `internal/cli/joinchoices.go`; vector `join-choices.json`, fail-first | WP02 | [P] |
| T012 | `membership`, `api` and `cli` caps and gates (WP02) | WP02 |  |
| T013 | Transport tests for outbound requests, responses, cancel and capabilities, written first | WP03 |  |
| T014 | The shared outbound registry on `mcpPeer` | WP03 |  |
| T015 | The reader: response branch and `notifications/cancelled` | WP03 |  |
| T016 | `initialize` records `capabilities.elicitation.form`; the request API for tools | WP03 |  |
| T017 | `wake` cap and gates (WP03) | WP03 |  |
| T018 | `TestEnrollMenuLeadVacancy` amended and the D4 and D5 rows, written first | WP04 |  |
| T019 | D4: the fresh, wholly unscoped run returns `choice_required` | WP04 |  |
| T020 | D5: command-less waits move to `data.waits` in the `enroll advance` projection | WP04 |  |
| T021 | Renderers: `renderEnroll`, wake `choiceLines` and `joinMenu` (FR-009) | WP04 | [P] |
| T022 | Enrol vectors changed by D4 and D5, fail-first on the base | WP04 |  |
| T023 | `cli` and `wake` caps and gates (WP04) | WP04 |  |
| T024 | `joinform_test.go`: outcome table, choice and cancel tests, written first | WP05 |  |
| T025 | Building the form: choices, schema, message; the no-form outcomes | WP05 |  |
| T026 | The answer and the commit point; the scoped advance and boundary mapping | WP05 |  |
| T027 | `join_acknowledge` (D3a, R2-3a) | WP05 |  |
| T028 | Wiring into the Claude attach path; the pre-bind exemption | WP05 |  |
| T029 | `wake` cap and gates (WP05) | WP05 |  |
| T030 | `codex_test.go`: thread-id identity tests, written first | WP06 |  |
| T031 | `attachArgs`: the fifth form `--provider codex` | WP06 |  |
| T032 | `internal/wake/codex.go`: thread fixation, hold, binding and `hand_polling` | WP06 |  |
| T033 | Workspace, cancel and sandbox checks in Codex mode | WP06 |  |
| T034 | `wake` cap and gates (WP06) | WP06 |  |
| T035 | FIRST, own commit: pin `CODEX_HOME` and `HOME` in the installer fixture; guard test red then green (R2-new1, lead condition) | WP07 |  |
| T036 | The D7 owning test and the R2-5, R2-6 rows, written first | WP07 |  |
| T037 | Preflight: locate the whole `mcp_servers.agent-bus` entry and classify it | WP07 |  |
| T038 | The writer: entry text, atomic write, backup, R2-6 reinstall | WP07 |  |
| T039 | `install configure --agents codex`: `data.codex_config`, refusals, readback; vector `cl-install-agents` | WP07 |  |
| T040 | `codex.md` skill text | WP07 | [P] |
| T041 | `install` cap and gates (WP07) | WP07 |  |
| T042 | `shared.md` and `claude.md` skill text; `agent_instructions_test.go` | WP08 |  |
| T043 | e2e rehearsal, Claude: `attach --wait-for-join` through `join_form` to ready | WP08 | [P] |
| T044 | e2e rehearsal, Codex: `attach --provider codex` in a split XDG profile to a bound `message_read` | WP08 | [P] |
| T045 | README and `docs/concepts.md`: the FR-012 limits | WP08 | [P] |
| T046 | Re-measure every cap; the full CI-faithful gate set and every vector set | WP08 |  |
| T047 | Quickstart checklist for the operator, lean audit, PR report and the pre-merge review brief | WP08 |  |

## Phase 1 - Contracts first

### WP01 - Contracts and docs first (IC-01)

- **Prompt**: [tasks/WP01-contracts-and-docs-first.md](tasks/WP01-contracts-and-docs-first.md)
- **Goal**: every contract this mission changes is published, with the embedded Go mirrors and the contract tests that compare them, before any implementation: freeze row D134 and the D133 amendment, the `join.choices` schemas, the two tool descriptors, the outcome codes and catalogue entries, `data.waits`, `data.codex_config` and the `codex_config` refusal role, the `attach --provider codex` grammar, and the FR-012 limits in the surfaces text.
- **Priority**: P1. **Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts`, `go test ./internal/contracttest/gates/ ./internal/contract/ ./internal/wake/ -run 'TestToolDescriptors|TestToolSchemaBundles|TestToolSchemaDefinitionsMatchContracts|TestFreezeRows|TestCatalogue'` and `go test ./internal/cli/ -run TestCommandTable`.
- **Requirements**: FR-012, NFR-001, C-002, C-005 (contract side of FR-001, FR-004, FR-007, FR-008, FR-009).
- **Dependencies**: none.
- **Cap rows it edits**: `contract` (exact), `wake`, `cli`.
- **Owned files**: `docs/design/slice-1-contracts/{freeze.md, surfaces.md, catalogue.json}`, `docs/design/slice-1-contracts/schemas/cli/{enroll.advance,install.configure,join.choices}.response.schema.json`, `docs/design/slice-1-contracts/schemas/http/join.choices.{request,response}.schema.json`, `docs/design/slice-4a-contracts/{surfaces.md, catalogue.json, schemas/local/mcp-tools.schema.json}`, `internal/contract/{codes.go, codes_test.go}`, `internal/wake/{tools.go, tools_test.go, testdata/tool-schema-bundles.json}`, `internal/cli/{commands.go, commands_test.go, help.go}`, `internal/contracttest/gates/testdata/{freeze-rows.txt, slice4b-contract-pins.txt}`.
- **Subtasks**:
  T001 Freeze row D134 and "Amended by D134" on D133; freeze-row pin (WP01)
  T002 slice-1 `surfaces.md` text (WP01)
  T003 slice-1 schemas (WP01)
  T004 slice-4a descriptors, surfaces and the wake mirror (WP01)
  T005 Outcome codes and catalogue; `contract` cap (WP01)
  T006 CLI command rows and `TestCommandTable` (WP01)
  T007 Gates (WP01)
- **Sketch**: freeze row and pin -> surfaces text -> schemas and slice-4b pin -> descriptors and mirror -> codes and catalogue -> command rows -> gates.
- **Risks**: `common.schema.json` is slice-4b pinned and must not change (define new shapes inside the specific schemas); the advertised tools grow to 24 before WP05 implements them (if a wake test calls every advertised tool, add the smallest hold that refuses the two new operations and record it; WP05 replaces it); `title` and `annotations` are not decoded by today's `toolDescriptor` (see the prompt).

## Phase 2 - Foundations (WP02, WP03 and WP07 in parallel after WP01)

### WP02 - Read-only join choices, server and client (IC-02)

- **Prompt**: [tasks/WP02-read-only-join-choices.md](tasks/WP02-read-only-join-choices.md)
- **Goal**: `join.choices` returns every published role of every project the agent may see, with `accepting` and a reason, computed from the admission occupancy, and writes nothing.
- **Priority**: P1. **Independent test**: `go test ./internal/membership/ -run TestJoinChoices` and `go test ./internal/api/ -run TestTransportTable`.
- **Requirements**: FR-004, C-006.
- **Dependencies**: WP01.
- **Cap rows it edits**: `membership`, `api`, `cli`.
- **Owned files**: `internal/membership/{joinchoices.go (new), joinchoices_test.go (new), api.go}`, `internal/api/routes_test.go`, `internal/cli/{joinchoices.go (new), joinchoices_test.go (new)}`, `docs/design/slice-1-contracts/vectors/join-choices.json (new)`, `docs/design/slice-1-contracts/contract-tests.md`, `internal/contracttest/gates/testdata/frozen-vector-ids.txt`.
- **Subtasks**: T008, T009, T010, T011, T012.
- **Sketch**: owning test (red) -> operation -> route -> client method and vector -> caps and gates.
- **Risks**: computing `accepting` from the menu's holder count instead of `roleOccupancy` (R2-new2); any write (C-006); the `not_open` reason name (data-model.md also says `not_open`).

### WP03 - MCP outbound requests and cancellation (IC-03)

- **Prompt**: [tasks/WP03-mcp-outbound-and-cancel.md](tasks/WP03-mcp-outbound-and-cancel.md)
- **Goal**: the attach MCP server can send a request to the client and wait for its reply, records the client's form capability, routes responses, drops unknown ids, and cancels an in-flight tool call on `notifications/cancelled`.
- **Priority**: P1. **Independent test**: `go test ./internal/wake/ -run 'TestHandshake|TestOutbound'`.
- **Requirements**: NFR-002 (transport side).
- **Dependencies**: WP01.
- **Cap rows it edits**: `wake`.
- **Owned files**: `internal/wake/{mcp.go, mcp_test.go, mcp_outbound_test.go (new)}`.
- **Subtasks**: T013, T014, T015, T016, T017.
- **Sketch**: transport tests (red) -> registry -> reader branches -> capability capture and request API -> cap and gates.
- **Risks**: `mcpPeer` is passed by value, so the registry must be pointer-held; a call must be registered before its worker starts; `initialize`'s result must not change (`TestHandshake`).

### WP07 - Codex installer entry writer (IC-07)

- **Prompt**: [tasks/WP07-codex-installer-entry.md](tasks/WP07-codex-installer-entry.md)
- **Goal**: `install configure --agents codex` writes exactly the `[mcp_servers.agent-bus]` entry of the selected `CODEX_HOME`, replaces the legacy Python-bus entry with a backup, refuses anything else, keeps every other byte, and never shows a value of the old entry. The test fixture can never reach a real Codex home.
- **Priority**: P1. **Independent test**: `go test ./internal/install/ -run 'TestCodexHomePinned|TestCodexConfig'`.
- **Requirements**: FR-001 (Codex install), C-003, C-004.
- **Dependencies**: WP01.
- **Cap rows it edits**: `install`.
- **Owned files**: `internal/install/{codexconfig.go (new), codexconfig_test.go (new), agentskills.go, agentskills_test.go}`, `internal/install/skills/agent-bus/codex.md`, `docs/design/slice-1-contracts/vectors/install-agents.json`.
- **Subtasks**: T035 (first, own commit), T036, T037, T038, T039, T040, T041.
- **Sketch**: fixture pin and guard test (red, then green, committed alone) -> D7 owning test (red) -> preflight -> writer -> configure integration and vector -> codex skill text -> cap and gates.
- **Risks**: a test touching a real Codex home (`~/.codex`, `~/.codex-work`); a legacy env value or path in output or test logs; damaging bytes outside the entry; an inline-table or dotted-key form mistaken for ours.

## Phase 3 - Projection, join tools, Codex mode (in sequence: shared `cli` and `wake` cap rows)

### WP04 - Enrolment projection and renderers (IC-04)

- **Prompt**: [tasks/WP04-enrolment-projection-renderers.md](tasks/WP04-enrolment-projection-renderers.md)
- **Goal**: a fresh, wholly unscoped `enroll advance` asks even for one project (D4); command-less waits move to `data.waits` and are printed as status lines, never numbered or tagged (D5, FR-009); explicit commands keep their outcomes (FR-010).
- **Priority**: P1. **Independent test**: `go test ./internal/cli/ -run TestEnrollMenuLeadVacancy` and `go test ./internal/wake/ -run 'TestChoiceLines|TestJoinMenu'`.
- **Requirements**: FR-003, FR-009, FR-010.
- **Dependencies**: WP01, WP02, WP03.
- **Cap rows it edits**: `cli`, `wake`.
- **Owned files**: `internal/cli/{enroll.go, enroll_menu_test.go}`, `internal/api/enroll_advance_acceptance_test.go`, `internal/wake/{seat_questions.go, seat_questions_test.go, supervisor.go, supervisor_test.go}`, `docs/design/slice-1-contracts/vectors/{cli-local.json, cli-join.json, enroll-lead.json}`.
- **Subtasks**: T018, T019, T020, T021, T022, T023.
- **Sketch**: amended menu test (red) -> D4 -> D5 projection -> renderers and goldens -> vectors -> caps and gates.
- **Risks**: changing the server's menu or the supervisor's all-full detection (both stay); losing the "The operator runs this with `!`" line; breaking role-only, remembered, `--digest` or `--project --role` runs.

### WP05 - join_form and join_acknowledge, Claude path (IC-05)

- **Prompt**: [tasks/WP05-join-form-claude-path.md](tasks/WP05-join-form-claude-path.md)
- **Goal**: `join_form` shows the operator one form of accepting pairs, joins only an accepted listed pair through the scoped advance, and returns a catalogued outcome for every other answer; `join_acknowledge` acknowledges the presented digest for the accepted pair; the Claude launcher session then reaches ready as today.
- **Priority**: P1. **Independent test**: `go test ./internal/wake/ -run 'TestJoinForm|TestJoinAcknowledge|TestWaitForJoin'`.
- **Requirements**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-011, NFR-001, NFR-002, NFR-003.
- **Dependencies**: WP01, WP02, WP03, WP04.
- **Cap rows it edits**: `wake`.
- **Owned files**: `internal/wake/{joinform.go (new), joinform_test.go (new)}`.
- **Subtasks**: T024, T025, T026, T027, T028, T029.
- **Sketch**: outcome and cancel tests (red) -> form build -> answer and commit point -> acknowledge -> wiring -> cap and gates.
- **Risks**: any scoped advance before accept; a cancel that loses the race still joining; handing a command for another scope to the model; reporting "nothing joined" after an accepted advance whose reply was lost.

### WP06 - Codex server mode (IC-06)

- **Prompt**: [tasks/WP06-codex-server-mode.md](tasks/WP06-codex-server-mode.md)
- **Goal**: `attach --provider codex` starts unbound, takes its conversation from `_meta.threadId`, refuses a missing or changed id before any credential lookup, binds after `join_acknowledge` (or at once for a saved session) and serves the existing tools with readiness `hand_polling`.
- **Priority**: P1. **Independent test**: `go test ./internal/wake/ -run 'TestCodexMode|TestAttachArgs'`.
- **Requirements**: FR-001, FR-006, C-003.
- **Dependencies**: WP05.
- **Cap rows it edits**: `wake`.
- **Owned files**: `internal/wake/{codex.go (new), codex_test.go (new), attach.go, attach_test.go}`.
- **Subtasks**: T030, T031, T032, T033, T034.
- **Sketch**: identity tests (red) -> fifth attach form -> codex mode -> workspace and cancel checks -> cap and gates.
- **Risks**: a model-named or foreign identity binding; a Claude channel command handed to Codex; a cancelled form leaving the server bound; loosening any sandbox path check.

## Phase 4 - Integration

### WP08 - Skill text, rehearsals, docs, caps and quickstart (IC-08)

- **Prompt**: [tasks/WP08-skills-rehearsals-quickstart.md](tasks/WP08-skills-rehearsals-quickstart.md)
- **Goal**: the shared and Claude skill texts call `join_form` on invocation and never before; both e2e rehearsals pass; README and concepts state the FR-012 limits; every cap is re-measured; the full gate set is green; the operator has a scratch-profile checklist; the PR report and the pre-merge review brief are ready.
- **Priority**: P1. **Independent test**: `go test ./internal/api/ -run 'TestJoinFormClaudeRehearsal|TestJoinFormCodexRehearsal'` and `go test ./internal/cli/ -run TestAgentInstructions`.
- **Requirements**: FR-011, FR-012, SC-001, SC-002, SC-003, SC-004, C-001, C-004.
- **Dependencies**: WP01, WP02, WP03, WP04, WP05, WP06, WP07.
- **Cap rows it edits**: none (re-measures all).
- **Owned files**: `internal/install/skills/agent-bus/{shared.md, claude.md}`, `internal/cli/agent_instructions_test.go`, `internal/api/{joinform_claude_acceptance_test.go (new), joinform_codex_acceptance_test.go (new)}`, `README.md`, `docs/concepts.md`, `internal/buildgate/gates_test.go`.
- **Subtasks**: T042, T043, T044, T045, T046, T047.
- **Sketch**: skill text and its tests -> two rehearsals -> docs -> caps and full gates -> operator checklist, lean audit, report and review brief.
- **Risks**: a rehearsal reaching the real profile; skill text naming an admin command; the pre-merge review not told that the round-2 folds were never re-reviewed.

## Dependency graph

```text
WP01 -+-> WP02 -+
      +-> WP03 -+-> WP04 -> WP05 -> WP06 -+
      +-> WP07 ---------------------------+-> WP08
```

WP02, WP03 and WP07 start together after WP01. WP04, WP05 and WP06 run in sequence (shared `cli` and `wake` cap rows, and each consumes the one before). WP07 runs alongside them. WP08 needs all.

## Requirement coverage

| Requirement | Work packages |
|---|---|
| FR-001 | WP05 (Claude), WP06 (Codex mode), WP07 (Codex install); contract side WP01 |
| FR-002 | WP05 |
| FR-003 | WP04 (CLI), WP05 (form) |
| FR-004 | WP02 (data), WP05 (form) |
| FR-005 | WP05 |
| FR-006 | WP05, WP06 |
| FR-007 | WP05 |
| FR-008 | WP05; skill side WP07, WP08 |
| FR-009 | WP04; skill side WP08 |
| FR-010 | WP04 |
| FR-011 | WP05, WP08 |
| FR-012 | WP01 (surfaces), WP08 (README, concepts) |
| NFR-001 | WP01 (catalogue), WP05 (outcome table) |
| NFR-002 | WP03 (transport), WP05 (owning test) |
| NFR-003 | WP05 |
| C-001, C-004 | WP08 (safety rules in every prompt carry C-004) |
| C-002, C-005 | WP01 |
| C-003 | WP06, WP07 |
| C-006 | WP02 |
| SC-001 to SC-004 | WP08 |

## Test budget owners (plan.md "Test budget")

| Risk | Owning test | Owner |
|---|---|---|
| Reading choices writes something (C-006) | `TestJoinChoicesWritesNothing` (membership) | WP02 |
| A cancel or late reply joins anyway (NFR-002) | `TestJoinFormCancelThenLateAccept` (wake; the transport mechanics under it in `TestOutbound*`, WP03) | WP05 |
| A model-named or foreign identity binds (D8) | `TestCodexModeThreadIdentity` (wake codex mode) | WP06 |
| The Codex config is damaged or legacy values leak (D7) | `TestCodexConfigEntry` (install) | WP07 |
| The model can choose (FR-002, FR-003) | `TestJoinFormOperatorChooses` (wake joinform) | WP05 |
| Each outcome code is right (NFR-001) | `TestJoinFormOutcomes` (wake joinform) | WP05 |
| Status lines numbered or tagged (FR-009) | `renderEnroll` golden (cli); `choiceLines` golden (wake); skill assertions in `agent_instructions_test.go` | WP04; WP08 |
| Auto-pick ends, explicit commands unchanged (D4, FR-010) | `TestEnrollMenuLeadVacancy` (amended) | WP04 |
| Nothing before `/agent-bus` (FR-011) | `wait_for_join_test.go`, unchanged | WP05 (runs it), WP08 |
| No test can reach a real Codex home (R2-new1, lead) | `TestCodexHomePinned` (install guard) | WP07 (T035) |
| End to end, Claude (FR-006, SC-003) | `TestJoinFormClaudeRehearsal` | WP08 |
| End to end, Codex (FR-006, SC-001) | `TestJoinFormCodexRehearsal` (split XDG profile) | WP08 |

Each owning test is written before the code it guards and seen to fail first.


## Analysis folds (2026-12-26)

C1 (P18): the skills name no admin command, so the Codex no-server text asks the operator to set up Codex for the bus (see plan D9). I1: `readback_mismatch` (T-3). I2: an empty `elicitation: {}` is form support (T-11). I3: `not_open` (T-1). I4: the interim refusal is `join_form_unavailable` (T-5). I5: no heartbeat (T-9). I6: the WP08 rehearsal checks the Codex server's working directory (T-10). I7: quickstart. I8: the spec states one question. I9: WP07 has a sanctioned out-of-map edit to the Codex rows of `internal/cli/agent_instructions_test.go`.
