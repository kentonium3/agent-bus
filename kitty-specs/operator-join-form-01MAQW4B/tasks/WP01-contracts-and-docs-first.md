---
work_package_id: WP01
title: Contracts and docs first (IC-01)
dependencies: []
requirement_refs:
- FR-012
- NFR-001
- C-002
- C-005
- FR-001
- FR-004
- FR-007
- FR-008
- FR-009
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: 21df6b59c19e4ad49fd2757e4195128c6dd58ce3
created_at: '2026-12-26T01:19:55.821644+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - Contracts first
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-1-contracts/schemas/cli/join.choices.response.schema.json
- docs/design/slice-1-contracts/schemas/http/join.choices.request.schema.json
- docs/design/slice-1-contracts/schemas/http/join.choices.response.schema.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/join.choices.response.schema.json
- docs/design/slice-1-contracts/schemas/http/join.choices.request.schema.json
- docs/design/slice-1-contracts/schemas/http/join.choices.response.schema.json
- docs/design/slice-4a-contracts/surfaces.md
- docs/design/slice-4a-contracts/catalogue.json
- docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/testdata/tool-schema-bundles.json
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/help.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP01 - Contracts and docs first (IC-01)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.** In particular T-3: `data.codex_config` also has `readback` (`verified`, `could_not_check` or `mismatch`), and a mismatch is refused with reason `readback_mismatch`.

## Objective

Publish every contract this mission changes before any implementation (charter P2), together with the embedded Go mirrors and the Go contract tests that compare the mirrors with the published documents. After this WP, WP02 to WP07 implement against frozen text, not against a moving target.

This WP adds no vector. Vectors live with the WP whose code makes them pass (tasks.md, "Ownership"), so no WP inherits red vectors from this one.

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`, all of "Design decisions" and then "Round-2 folds". **Where the round-2 folds differ from D1 to D11, the folds govern.**
- `kitty-specs/operator-join-form-01MAQW4B/contracts/join-form-tool.md` (descriptors, frozen descriptions, identity, attach grammar, `join.choices`).
- `kitty-specs/operator-join-form-01MAQW4B/contracts/join-outcome-codes.md` (the ten codes).
- `kitty-specs/operator-join-form-01MAQW4B/data-model.md` (form request, answer table, `data.waits`).
- `kitty-specs/operator-join-form-01MAQW4B/spec.md` FR-009, FR-012, C-005, C-006.
- The prior mission's WP01 (`kitty-specs/join-from-session-01MAMWND/tasks/WP01-contract-deltas-d133.md`) shows the house style for freeze rows and pins.

Requirements: FR-012, NFR-001, C-002, C-005, and the contract side of FR-001, FR-004, FR-007, FR-008, FR-009.

## Context

- Today the attach MCP server advertises 22 tools (`internal/wake/tools.go`, `frozenToolDescriptors`), mirrored from `docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json`. `TestToolDescriptors` and `TestToolSchemaDefinitionsMatchContracts` compare the mirror with the document; `TestToolSchemaBundles` compares each advertised bundle with `testdata/tool-schema-bundles.json`.
- Catalogue codes come from `docs/design/slice-1-contracts/catalogue.json` (embedded through `docs/design/slice-1-contracts/embed.go`), with constants in `internal/contract/codes.go`. `catalogue_test.go` fails when the embedded catalogue differs from the contract.
- `common.schema.json` and `enroll.advance.response.schema.json` are listed in `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`. `common.schema.json` must not change in this mission. `enroll.advance` changes once, here (D5 `data.waits`).
- The `contract` cap row in `internal/buildgate/gates_test.go` is an EXACT row: the measured count must equal the cap.
- D133 (freeze row, 2026-12-24) and its surfaces text (`surfaces.md` near line 4151) say "No provider authentication or settings file is read or written". D7 (lead ruling, 2026-12-26) amends this to except exactly the `[mcp_servers.agent-bus]` entry of the selected `CODEX_HOME`'s `config.toml`. Note: the sentence itself lives in `surfaces.md`, not in the D133 freeze row; amend both the row reference and that sentence.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

See frontmatter. Three files are new (the `join.choices` schemas). Not yours, and not edited here: `schemas/common.schema.json`, every file under `vectors/`, `contract-tests.md` (WP02), `frozen-vector-ids.txt` (WP02), `internal/wake/mcp.go` (WP03), `internal/cli/enroll.go` (WP04), `internal/wake/attach.go` (WP06), the skill sources (WP07, WP08), README and `docs/concepts.md` (WP08). The one sanctioned out-of-map edit is your own cap rows in `internal/buildgate/gates_test.go` (owned by WP08).

## Tests this WP owns

| Test | Layer | Risk it guards |
|---|---|---|
| `TestFreezeRows` (pin moves) | L4 | A contract change without its row |
| `TestSlice4bContractPins` (one moved line) | L4 | `enroll.advance` changes silently, or `common.schema.json` moves |
| `TestToolDescriptors`, `TestToolSchemaDefinitionsMatchContracts`, `TestToolSchemaBundles` (24 tools) | L2 | The advertised descriptors drift from the published ones |
| `catalogue_test.go`, `codes_test.go` | L2 | A code without a catalogue entry, or the reverse |
| `TestCommandTable` (two rows) | L2 | The CLI grammar drifts from the contract |
| `TestEverydaySurfacesNameNoAdminCommandOrSetting`, `TestAdminSettingsCodesNameNoAdminCommandOrSetting` (existing) | L2 | A new message names an admin setting (P18) |

No security or data-loss case is guarded here, so nothing is red-first by rule. Still write the new rows and expectations first and watch them fail, then make them pass.

## Review posture

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

Review bar: Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.

---

## Subtask T001 - Freeze row D134 and the D133 amendment

**Purpose**: record this mission's contract change in `freeze.md`, in the table "Phase-5 contract changes (slice-2)", the table D133 is in.

**Steps**:
1. Confirm D134 is the next free number (`grep -c '| D134' docs/design/slice-1-contracts/freeze.md` is 0 at plan time). If main has moved and taken it, use the next free number and say so in the hand-off.
2. Add row D134, dated 2026-12-26, mission operator-join-form, "Amends D133." Cover, one bold lead-in each:
   - **Join choices.** `GET /v1/join/choices` and the CLI operation `join.choices`: agent credential, read-only (C-006), `data.pairs[]` `{project, role, accepting, reason?}`, `reason` one of `lead_taken`, `role_full`, `not_open`, computed from the admission occupancy (R2-new2), ordered as D1.
   - **Join tools.** `join_form` (no arguments) and `join_acknowledge` (`digest`), pre-bind, exempt from the unbound `not_member` rule. 24 advertised tools.
   - **Outcome codes.** The ten codes of `contracts/join-outcome-codes.md`.
   - **Enrol projection.** D4 (a fresh, wholly unscoped run returns `choice_required` even for one project) and D5 (command-less waits move to `data.waits` in the `enroll advance` projection only; the server's menu is unchanged).
   - **Attach.** The fifth form `attach --provider codex` (D8), with no conversation, nonce or launch id.
   - **Codex entry.** D7 cases 1 to 4, the entry's keys, R2-5 (the `env` table names only the variables the install resolved through), R2-6 (existing `approval_mode` kept; extra keys refused `unsupported_form`), and `data.codex_config` with the refusal role `codex_config` (R2-new4).
   - **Limit.** The form prevents accidents and is not a security boundary (C-005, FR-012).
3. Add "**Amended by D134**" to row D133, in the style other amended rows use.
4. Run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows`, and commit `testdata/freeze-rows.txt` in the same commit as the row change. Never hand-edit the pin.

**Files**: `freeze.md`, `testdata/freeze-rows.txt`.

**Validation**:
- [ ] The pin diff shows exactly two changed rows: D134 new, D133 changed.
- [ ] `<GO> test ./internal/contracttest/gates/` is green without the update flag.

## Subtask T002 - slice-1 `surfaces.md`

**Purpose**: the operator-facing contract text, so every implementing WP has one sentence to point at.

**Steps**:
1. **`join.choices`**: a new section next to "Enrollment: agent-bus enroll advance": route, credential, result shape, reasons, order (projects in the operator's project order; within a project lead first, then the other roles in the server's order, D1), and "writes nothing: no intent, no supersede, no waiting-pool entry" (C-006). Accepting is from the admission occupancy, which counts reservations and the reduced limit for roles with active commitments (R2-new2, `internal/membership/occupancy.go:90`, `roleOccupancy`).
2. **Help decision.** The contract leaves to WP01 whether `join.choices` is listed in help. Decide: it is internal (called by attach), class everyday, and NOT listed in operator help. State this in the section and match it in T006. If you find a test that requires every row in help, say which and follow the test.
3. **Enrolment, D4**: amend the fallback text: a run with neither `--project` nor `--role`, no `--digest` and no remembered request returns `choice_required` even for one project. Role-only commands, a remembered scope, digest continuations, retries and the project-only conditional worker default (D107, D133) are unchanged.
4. **Enrolment, D5**: `data.waits[]` `{message}` holds the command-less status entries; `data.choices` now holds only entries with a command. Renderers number only entries with a command, print waits as status lines, drop the `(agent)` and `(operator)` tags, and keep "The operator runs this with `!`" for commands only the operator may run (FR-009, agent-bus#430 items 1 and 2).
5. **`install configure --agents codex`**: D7 in full. Selected home: `$CODEX_HOME`, else `<home>/.codex`. Preflight finds every line of `mcp_servers.agent-bus` and its subtables. The four cases (absent: append; ours: replace if different, else no change; legacy Python-bus shape: whole-file backup to `<client state dir>/codex-config-backups/config.toml.<UTC stamp>` at 0600, replace the whole entry; anything else, including inline-table or dotted-key forms: `unsafe_location` with role `codex_config` and reason `foreign_entry`, `unsupported_form` or `readback_mismatch` (T-3), nothing changed). The entry's keys: `command`, `args = ["attach", "--provider", "codex"]`, `env` per R2-5, `tool_timeout_sec = 900`, and `[mcp_servers.agent-bus.tools.join_form]` and `[...tools.join_acknowledge]` with `approval_mode = "approve"`. R2-6: on reinstall existing `approval_mode` values are kept; an otherwise-ours entry with keys the installer does not write is refused `unsupported_form`. Atomic write, mode kept, every byte outside the entry kept. Readback through `codex mcp get agent-bus --json` when `codex` is on PATH, otherwise `could_not_check`. Output never shows a value of the old entry.
6. **Amend the D133 "Never" sentence** (near `surfaces.md:4151`): "No provider authentication or settings file is read or written, except the `[mcp_servers.agent-bus]` entry of the selected `CODEX_HOME`'s `config.toml` (D134)." Add the backup directory to the list of places written.
7. **Attach grammar**: the fifth form `agent-bus attach --provider codex` and what it takes (nothing else). The conversation comes from `_meta.threadId` on each call (D8); a missing id gets `request_invalid`, a different one `state_conflict`.
8. **CLI table rows**: the `attach` row and a `join.choices` row (internal).
9. **Limits (FR-012, C-005)**: one paragraph, plain: the join form prevents accidents; it is not a security boundary. A model with a shell could still run the join command or drive the server itself, and a Claude Code `Elicitation` hook can answer a form with no form shown.
10. **R2-8 and R2-new3** belong to the tool text (T004), but name them where the enrolment section lists who may continue a join: a matching pending offer is accepted with the pair; a conflicting pending intent is operator work (`join_choice_conflict`).

**Validation**:
- [ ] Every sentence matches the plan and its round-2 folds; nothing is invented.
- [ ] `TestLinks` and the other document gates are green.
- [ ] No everyday-class section names an admin setting.

## Subtask T003 - slice-1 schemas

**Purpose**: the machine shapes for `join.choices`, `data.waits` and `data.codex_config`.

**Steps**:
1. `schemas/http/join.choices.request.schema.json` and `.response.schema.json`, modelled on an existing agent-credential GET pair (read two neighbours, for example `session.status`). `schemas/cli/join.choices.response.schema.json`, modelled on an existing CLI response schema. `data.pairs[]` items: `project` and `role` (slug refs from `common.schema.json` by `$ref`, not copies), `accepting` boolean, `reason` enum `lead_taken`, `role_full`, `not_open`, present exactly when `accepting` is false. **Name**: the plan (D2) and `contracts/join-form-tool.md` say `not_open`; data-model.md says `no_open_role`. The plan governs: use `not_open`, and note the stale name in the hand-off.
2. `schemas/cli/enroll.advance.response.schema.json`: add `data.waits` (array of `{message}`, closed) and describe that `data.choices` holds only entries with a command. Then run `<GO> test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins` and commit the pin with the schema. Expect exactly one moved line, the `enroll.advance` line.
3. `schemas/cli/install.configure.response.schema.json` (R2-new4): add `data.codex_config` `{file, case, backup?, readback}` present when `--agents` includes `codex`; `backup` only for the legacy case. Add `codex_config` to this schema's own refusal `role` list, with a `reason` enum `foreign_entry`, `unsupported_form`.
4. **Decide the `case` enum.** D7 says the output reports `replaced_legacy: true`, and quickstart step 6 expects to see it. Use one closed enum `case`: `created`, `unchanged`, `replaced`, `replaced_legacy` (no separate boolean), so `replaced_legacy` appears literally and a second field cannot disagree with the first. Write the decision into the surfaces text (T002, step 5) and the hand-off so WP07 and WP08 follow it. If you find a reason to prefer a boolean, stop and ask the lead.
5. Do not edit `common.schema.json`. Define any shape it lacks inside the schema that needs it.

**Files**: the five schema files, `testdata/slice4b-contract-pins.txt`.

**Validation**:
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] Today's `install configure` vectors and enrol vectors still validate (the new members are optional where today's output lacks them).
- [ ] The slice-4b pin diff is exactly one line, `enroll.advance`. `TestSlice4bContractPins` is green without the flag. `TestShapesDrift` (in `internal/cli`) is green: the embedded set equals the disk set.

## Subtask T004 - slice-4a descriptors, surfaces and the wake mirror

**Purpose**: publish `join_form` and `join_acknowledge` and mirror them exactly.

**Steps**:
1. In `mcp-tools.schema.json`, append the two descriptors to the `tools` const:
   - `join_form`: operation `join.form`; `inputSchema` `{"type":"object","properties":{},"required":[],"additionalProperties":false}`; description frozen from `contracts/join-form-tool.md`, verbatim.
   - `join_acknowledge`: operation `join.acknowledge`; `inputSchema` with `digest` (the common digest `$ref`) required, `additionalProperties: false`; description verbatim.
   - `outputSchema` for both: the standard envelope (`urn:agent-bus:contract:envelope:1`) with `code` enumerating `ok`, the codes each tool can return (from `contracts/join-outcome-codes.md` and the enrol codes the scoped advance can return, including `outcome_unknown`), and `data` as the enrol data, or for `join_not_accepting` `data.pairs` (R2-new3: the fixed message stays short; the full list goes only in `data.pairs`). Success carries `data.next_command`; a refusal carries `next_step.command` or `next_step.text`. Put any new definition under a new `$id` you add to `toolSchemaDefinitions`, never into `common.schema.json`.
2. **Title and annotations (ambiguity, PR-10).** The contract says each descriptor carries `title` and `annotations` (`readOnlyHint: false`, `destructiveHint: false`, `idempotentHint: false`, `openWorldHint: false`) "as the loader requires". Today's `toolDescriptor` (`internal/wake/tools.go:27-33`) decodes only operation, name, description, inputSchema and outputSchema, and none of the 22 descriptors has a title or annotations. Do this: add optional `Title string` and `Annotations json.RawMessage` fields with `omitempty`, give them only to the two new descriptors, and keep the 22 existing descriptors byte-for-byte unchanged in both the document and the mirror. If `TestToolDescriptors` or the schema's own item shape refuses that, follow the test and report what it required.
3. Mirror both descriptors into `frozenToolDescriptors` and any referenced definitions into `toolSchemaDefinitions` in `internal/wake/tools.go`. Update `TestToolDescriptors` to 24 tools.
4. `testdata/tool-schema-bundles.json` has no update flag (`TestToolSchemaBundles`, `tools_test.go:65`): add the two baseline entries by generating them from `advertisedTools` in a throwaway test or `go run` snippet you do not commit, then check the 22 existing entries are byte-unchanged in `git diff`.
5. **The interim hold.** After this WP the server advertises two tools WP05 implements. Run `<GO> test ./internal/wake/`. If any test calls every advertised tool (look at `TestToolArguments`, `TestToolWireIdentityAndBoundReplay`), add the smallest hold in `channelTools.call` that refuses operations `join.form` and `join.acknowledge` with `join_form_unavailable` and record it in the hand-off; WP05 replaces it. If no test needs it, add nothing. (T-5: the interim refusal code is `join_form_unavailable`.)
6. slice-4a `surfaces.md`: a section for the two tools: pre-bind, exempt from the unbound `not_member` rule, the identity rules (Claude: the launcher's fixed conversation; Codex: `_meta.threadId`), the form request shape from data-model.md (one string property `scope`, `oneOf` of `{const: "<project>/<role>", title: "<project> U+00B7 <role>[ (vacant)]"}`, the not-accepting paragraph in the message), the answer-to-outcome table, D6's commit point, R2-3a (the accepted pair records project, role, intent and digest; `join_acknowledge` checks all four), R2-8, and that the model never chooses.
7. `slice-4a-contracts/catalogue.json`: edit only if its own tests require the new codes there; otherwise leave it and say so.

**Validation**:
- [ ] `TestToolDescriptors`, `TestToolSchemaDefinitionsMatchContracts`, `TestToolSchemaBundles`, `TestHandshake` green.
- [ ] `go run ./cmd/contract-test validate docs/design/slice-4a-contracts` green.
- [ ] `git diff` shows the 22 existing descriptors unchanged.

## Subtask T005 - Outcome codes and the catalogue

**Purpose**: ten catalogued codes, each with a fixed message and next step (P6, NFR-001).

**Steps**:
1. Add the constants to `internal/contract/codes.go` in the existing style: `join_form_unavailable`, `join_cancelled`, `join_declined`, `join_not_accepting`, `join_choice_invalid`, `join_choice_stale`, `join_choice_conflict`, `join_form_busy`, `join_already_joined`, `join_acknowledge_unexpected`.
2. Add catalogue entries in `docs/design/slice-1-contracts/catalogue.json`: status, exit, HTTP (none or the local convention other attach-local codes use; read neighbours), retry, message, `next_step`, owner. Wording from the contract table. The cancel and decline next steps include "If no form appeared, this session cannot show one: run it in an interactive session, or the operator runs `agent-bus enroll advance --conversation C --project P --role R`." (D9).
3. `join_not_accepting`: a fixed message under the envelope's 300-character limit ("No project is accepting more agents."), with the full ordered list only in `data.pairs` (R2-new3).
4. No message or next step names an admin setting or command (P18). Run `TestEverydaySurfacesNameNoAdminCommandOrSetting` and `TestAdminSettingsCodesNameNoAdminCommandOrSetting`.
5. `codes_test.go`: add the codes wherever the test lists them.
6. **Cap**: the `contract` row is exact. Measure with the size gate, raise the row by the measured delta in the same commit, with `// operator-join-form WP01: measured +N (A -> B, exact) for the ten join outcome codes` in the row's style.

**Validation**:
- [ ] `<GO> test ./internal/contract/` green (embedded catalogue equals the contract).
- [ ] The size gate shows `contract` equal to its cap.

## Subtask T006 - CLI command rows

**Purpose**: the grammar the plan's contract gates move with WP01 (`TestCommandTable`).

**Steps**:
1. `internal/cli/commands.go`: `define("join.choices", get, <the bearer class session.join uses>, 200, false, "", "")` (read `define` at `commands.go:66` and the `session.join` row for the bearer name). Add it to the `everyday` class list (`commands.go:164`) if every command must be classed; follow the help decision of T002 for `help.go`.
2. The `attach` row (`commands.go:241`) gains the fifth form: `provider:codex`, taking no conversation, nonce or launch id. Express it with the row's existing option grammar (and `oneOf` if that is how alternatives are written; read neighbours). Behaviour lands in WP06 (`attachArgs`, `internal/wake/attach.go:197`); until then a parsed but refused `attach --provider codex` is acceptable.
3. `TestCommandTable` (`commands_test.go:27`): the `attach` row becomes `attach conversation channel-nonce launch-id provider`, and add `join.choices` with a `// Risk:` comment naming what it guards (an option on a read that takes none).
4. Measure the `cli` row and raise it by the measured delta, with reason, in the same commit.

**Validation**:
- [ ] `<GO> test ./internal/cli/ -run 'TestCommandTable|TestShapes'` green.
- [ ] Help output names no `join.choices` line, if that is the decision.

## Subtask T007 - Gates

Run the gates below and report each result in the hand-off.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`; the gate counts non-test `.go` lines. `contract` must equal its cap exactly; every other package must not exceed its cap.
- Raise a cap only by the measured delta of this WP, in the same commit as the code, with the reason in the row's existing comment style. Never raise ahead of the code, never touch another WP's row.
- Your rows: `contract` (exact), `wake` (the descriptor mirror and any hold), `cli` (two rows). The edit is the sanctioned out-of-map edit; record the measured counts in the hand-off.

## Freeze pins (the freeze-pin rule)

- After any `freeze.md` row change, run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin in the same commit. Never hand-edit it.
- After the `enroll.advance` schema change, run `-run '^TestSlice4bContractPins$' -update-slice4b-pins` and commit the pin. Exactly one moved line. `common.schema.json` must not move; a second moved line is a finding: stop and report it.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump. Check one named variable, set or not.
- Never read credential, bearer, token or stage files. Tests make their own `example-` values.
- No live host change (C-004). Never touch the real `~/.claude`, `~/.agents`, `~/.codex`, `~/.codex-work` or rc files, and never the live bus.
- Cite issues as `agent-bus#N`, never a bare hash number.

## Gates before `for_review`

Toolchain prefix for every Go command (`<GO>`):

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/contract/... ./internal/wake/... ./internal/cli/... ./internal/contracttest/...` and `GOOS=windows <GO> vet ./internal/wake/... ./internal/cli/...` are clean.
2. Targeted tests: `<GO> test -p 16 -count=1 ./internal/contract/... ./internal/wake/... ./internal/cli/... ./internal/contracttest/... ./docs/design/...`.
3. Anything that counts the touched packages:
   - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `... docs/design/slice-4a-contracts`
   - `<GO> test -count=1 ./internal/contracttest/gates/` (freeze rows, frozen fields, frozen ids, links, slice-4b pins)
   - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`
   - the tagged runs of the touched packages: `<GO> test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` and `<GO> test -count=1 -tags hostedintegration,contractclock ./internal/wake/ ./internal/cli/ ./internal/contract/` (combined-tag files exist)
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit with a scoped `git add` of your files (never `git add -A`), record `spec-kitty agent tasks mark-status T001 T002 T003 T004 T005 T006 T007 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] Row D134 is in `freeze.md`; D133 says "Amended by D134"; the freeze-row pin is regenerated and committed (run TestFreezeRows -update-freeze-rows and commit the pin if a freeze.md row changes).
- [ ] slice-1 `surfaces.md` carries `join.choices`, D4, D5, D7 (with R2-5, R2-6, R2-new4), the amended D133 "Never" sentence, the attach fifth form, the CLI rows and the FR-012 limits paragraph.
- [ ] The five schemas validate; `reason` uses `not_open`; `case` is the closed enum with `replaced_legacy`; `common.schema.json` is untouched; the slice-4b pin moved exactly one line.
- [ ] 24 descriptors published and mirrored; the 22 existing ones byte-unchanged; bundle baselines added.
- [ ] Ten codes in `codes.go` and the catalogue; no message names an admin setting.
- [ ] `TestCommandTable` has the two rows; the help decision is applied and stated.
- [ ] `gofmt -l` clean; `go vet` and `GOOS=windows go vet` clean for wake and cli; targeted tests green with their tags; one untagged `go test ./...` green.
- [ ] Cap rows raised only by measured deltas, with reasons, in the same commit; `contract` exact.
- [ ] `mark-status` records exist for T001 to T007.
- [ ] The hand-off names: the D-row number used, the `case` decision, the title/annotations outcome, whether the interim hold was needed, and the measured cap deltas.

## Risks and reviewer guidance

- **Pinned files.** Reviewers check the slice-4b pin diff is one line and `common.schema.json` is unchanged.
- **Mirror drift.** The 22 existing descriptors must be byte-identical; only two are added.
- **Invented behaviour.** Every surfaces sentence must trace to a D-decision or R2 fold. Reviewers reject text that goes beyond them (C-001: join only; no leave, switch or status readout).
- **Interim state.** Between WP01 and WP05 two advertised tools have no behaviour; the hold, if added, must be the smallest possible and recorded.
- **Naming.** `not_open` (T-1, data-model.md agrees); `case: replaced_legacy` vs D7's `replaced_legacy: true`. Both decisions must appear in the hand-off so WP02, WP07 and WP08 follow them.
- **The limit sentence** (FR-012) must say plainly that the form is not a security boundary and name both bypasses.
