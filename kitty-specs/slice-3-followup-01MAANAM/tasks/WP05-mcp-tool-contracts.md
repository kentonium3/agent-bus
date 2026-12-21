---
work_package_id: WP05
title: MCP tool contracts for the slice 3 actions (IC-04)
dependencies:
- WP04
requirement_refs:
- FR-006
- FR-007
- FR-001
- NFR-004
- NFR-005
planning_base_branch: feat/slice-3-followup
merge_target_branch: feat/slice-3-followup
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-followup. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-followup unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-followup-01MAANAM
base_commit: b04905a11b76a0f7eb69c006adaf7c6555c47b1d
created_at: '2026-12-20T23:03:10.282532+00:00'
subtasks:
- T020
- T021
- T022
- T023
- T024
phase: Phase 3 - MCP
history:
- at: '2026-12-20T22:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/wake/tools.go
- internal/wake/testdata/tool-schema-bundles.json
- docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json
- docs/design/slice-4a-contracts/surfaces.md
- docs/collaboration.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – MCP tool contracts for the slice 3 actions (IC-04)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log. Address every item.]*

---

## Objectives & Success Criteria

Agents using MCP must be able to do everything slice 3 added on the CLI, and pick the right tool:

- new `work_defer` tool;
- `work_cancel`: cooperative by default, optional `force`, optional `reason`; old `force: true` callers unchanged;
- `work_finish`: outcome `cancelled`;
- `message_send`: `relates_to` (a message ID), with `to` optional when `relates_to` is given;
- descriptions that say what each work and message tool does: reads, begins, discusses, defers, finishes or cancels, and which close an obligation.

Done when the wake descriptor tests pass with 22 tools, `TestToolArguments` covers each new input, and the docs no longer say MCP lacks these actions.

## Context

- Research F-07 (required). The 2026-12-20 survey of `internal/wake/tools.go`:
  - `frozenToolDescriptors` (~521–543) is the JSON tool table; `loadTools()` (~70–90) builds `advertisedTools`, `toolsByName`, `toolInputs`.
  - `bundleSchema` (~102–147) inlines `$ref`s; non-common refs must be keys in `toolSchemaDefinitions` (~545–572) or init panics.
  - `call` (~412–442) → `callBound` (~444–463) → `toolArgv` (~465–501) rebuilds CLI argv; `cli.ToolRequest` parses it. No per-tool Go code.
  - `toolArgv`: keys → `--key` (`_`→`-`); `force`, `include_departed`, `allow_not_wake_ready` are bare flags emitted only when true (~484); map values are **silently dropped** (default branch ~489).
  - The in-process validator (`accepts`, ~151–254) supports `$ref`, `const`, `enum`, `type`, `oneOf`, `anyOf`, `required`, `additionalProperties`, `dependentRequired`, `minProperties`, bounds, `pattern`; **no** `allOf`, `not`, `if/then`.
- CLI side already complete (`internal/cli/commands.go`): `work.defer` (~253: `conversation:C delivery:D no-external-effect`), `work.cancel` (~255: `[force] [reason:R]`), `work.finish` (~254: outcome incl. `cancelled`), `message.send` (~228: `[to:A]... [program:P] [relates-to:M]`). Server rules for related sends: `internal/messaging/related.go` ~79–88 (kind must be question, progress or blocker; `to`, if given, must be exactly the other party).
- Pins (`internal/wake/tools_test.go`): `TestToolDescriptors` (~35–62, byte-equal to `properties.tools.const` of `docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json`, count 21), `TestToolSchemaBundles` (~64–100, `testdata/tool-schema-bundles.json`), `TestToolSchemaDefinitionsMatchContracts` (~102–181), `TestToolArguments` (~203–283; row ~230 expects `"force": false` invalid today). No generator exists: the three copies are edited by hand and must match.
- **Sanctioned out-of-map edits**: `internal/wake/tools_test.go` (WP01 owns it for the definition pin; you change the tool count and the argument rows), `README.md` (the MCP limitation lines), `internal/cli/help.go` only if a description must match help text.

## Subtasks & Detailed Guidance

### Subtask T020 – Descriptors

**Steps.** In `frozenToolDescriptors`:
1. `work_defer`: `{"operation":"work.defer","name":"work_defer",…}`; input `oneOf` [primary `{delivery ($ref delivery_id), no_external_effect: {const: true}}`, required both; `{attempt}`]; output `{"allOf":[{"$ref":"urn:agent-bus:contract:cli.work.defer.response:1"}]}`.
2. `work_cancel`: `force` becomes `{"type":"boolean","description":…}` (optional), add `reason` `{"type":"string","minLength":1,"maxLength":2000}`; mirror both in the primary `oneOf` branch.
3. `work_finish`: `outcome` enum `["completed","failed","cancelled"]` in both places.
4. `message_send`: add `relates_to` `{"$ref": message_id}` (a flat ID, not the HTTP object); in the primary branch, `to` stops being required and `anyOf: [{"required":["to"]},{"required":["relates_to"]}]` is added (the in-process validator has no `allOf`/`not`/`if`). Keep `kind` and `body` required.
5. Descriptions (one or two sentences each) for every work and message tool, stating the class: `work_read` reads (never closes), `work_begin` begins (takes the execution claim), `message_send`/`message_reply` discuss (never close work; with `relates_to`, only question, progress or blocker, delivered to the request's other party), `work_defer` defers (holder only; declare that no external effect started; work returns to waiting and stays open), `work_finish` finishes (closes the obligation; `cancelled` only after a cancellation request), `work_cancel` cancels (without `force`, pending work closes and begun work gets a cooperative request and stays open; `force` only when the assignee is gone or the delivery stalled). Other tools: leave inputs alone; clarify a description only where it misleads.

### Subtask T021 – Wiring

**Steps.**
1. `toolSchemaDefinitions` gains `"urn:agent-bus:contract:cli.work.defer.response:1"` whose text equals `docs/design/slice-1-contracts/schemas/cli/work.defer.response.schema.json` minus `$id`/`$schema` (`TestToolSchemaDefinitionsMatchContracts` checks it).
2. `toolArgv`: `no_external_effect` joins the bare-flag case (else the CLI refuses `--no-external-effect=true`); `relates_to` is a string so it maps to `--relates-to=M` automatically; confirm `force: false` emits nothing (cooperative).

### Subtask T022 – Pins

**Steps.**
1. Update `properties.tools.const` in `mcp-tools.schema.json` to the new table, byte-for-byte after compaction (`TestToolDescriptors`). Note it in the slice-4a freeze record if one exists (check `docs/design/slice-4a-contracts/` for a freeze table and follow it; if the schema is listed in slice-1 D89 instead, add the note there).
2. Regenerate `testdata/tool-schema-bundles.json` from `advertisedTools` (no generator exists: write a throwaway test or program locally to marshal it, run it, and delete it; do not commit it). Check the diff is limited to the changed tools.
3. `tools_test.go`: tool count 21→22; `TestToolArguments` rows: `force:false` becomes valid (cooperative); new rows for `reason`, `cancelled`, `work_defer` (valid, and missing `no_external_effect` invalid), `relates_to` without `to` (valid), neither `to` nor `relates_to` (invalid). Check each row's argv with `cli.ToolRequest` as the table already does.

### Subtask T023 – Docs

**Steps.**
1. `docs/collaboration.md`: ~L151 "exposes 21 MCP tools" → 22 and the list; remove or rewrite ~L98 and ~L152–157 that say MCP has no `relates_to` and no `work defer`.
2. `docs/design/slice-4a-contracts/surfaces.md` ~113–135: add one line on the new tool and the cooperative cancel.
3. `README.md` known limitations: remove the MCP `relates_to` line (~71) and the "capacity proposals and work-read facts are not in this release" line if WP03 left any of it.

### Subtask T024 – Final measurement

Run the full local CI mirror (common rules "Before handing in", plus `go test -count=1 -tags hostedintegration ./...` if that tag's tests run without external services in this environment). Record the measured component sizes against their budgets in the hand-in for the lean audit.

## Test Strategy

The existing wake tables own the descriptors; they are updated, not duplicated. No new vector: there is no black-box MCP vector suite, and the CLI behaviour each tool maps to is already owned by slice 3's vectors.

## Risks & Mitigations

- **Validator disagreement**: use `anyOf` inside `oneOf`, never `allOf`/`not`/`if`; `TestToolArguments` runs each row against both validators.
- **`relates_to` dropped silently**: it is a string, not an object.
- **Old clients**: `force: true` keeps forcing; covered by an argument row.

## Review Guidance

- 22 tools; the three pinned copies match.
- Each description names its class and whether it closes an obligation.
- No capacity tools (R-08).

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/slice-3-followup-01MAANAM/spec.md`, `plan.md`, `research.md` (the **"Post-plan review folds" section at the end overrides** any earlier decision it contradicts), `data-model.md` and `contracts/surfaces.md`. Slice 3's record (`kitty-specs/slice-3-work-lifecycle-01M9MWX3/`) is background; where it disagrees with this mission's research F-08 corrections, this mission wins. If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed (charter P12).
- **One lane, one chain.** WP01→WP02→WP03→WP04→WP05 run in order in a single lane; each builds on the previous one's merged code.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`. Run no Spec Kitty command; the orchestrator runs every spec-kitty and git-lifecycle command.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, NFR-003):** nothing you add may put a bearer, credential or secret into a result, projection, descriptor, notice, alert or log.
- **Contract discipline (P2, NFR-001):**
  - Publish the schemas of your own surface in the same commit as its code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector for every operation/result pair the response schema lists.
  - Freeze row for this mission's contract changes is **D89** in `docs/design/slice-1-contracts/freeze.md`: append your schema files and a dated one-line note ("2026-12-20, slice 3 follow-up WPnn: …"), then regenerate `internal/contracttest/gates/testdata/freeze-rows.txt` with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` (check the exact test name in `freeze_rows_test.go`).
  - Edit JSON in place: no reserialization churn. Unchanged lines stay byte-identical.
  - Use only catalogued result codes; no new codes.
  - Every new or changed behaviour has exactly one owning black-box vector. Index a new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, and add new vector IDs to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` by hand (there is no update flag; `frozen_ids_test.go` fails until they are listed).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -o /tmp/<dir>/agent-bus ./cmd/agent-bus` then `go run ./cmd/contract-test run --cli /tmp/<dir>/agent-bus --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Sanctioned shared-file edits for every WP** (out-of-map, record them in the commit message): your own row additions to `freeze.md` D89 and the regenerated `freeze-rows.txt`; `frozen-vector-ids.txt`; `contract-tests.md` index rows; budget lines in `internal/buildgate/gates_test.go` for components you grew; your own known-limitations or feature lines in `README.md`.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines (`contract` and `launcher` are exact). If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason naming this WP, in the same commit as the code. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
- **Test budget (lean posture):** owning checks are vectors. The mission adds **no new top-level Go `Test` function**; extend an existing table only where a vector cannot reach the behaviour. Every test or vector names the risk it guards.
- **Before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...`;
  - `go test -count=1 ./...` (the full suite; socket tests run in this environment);
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-5-contracts` if you touched it);
  - the full conformance run of every vector file you touched against the built binary.
- **Out-of-map edits:** stay inside `owned_files` plus the sanctioned edits above. Anything else needs a one-line rationale in the commit message.

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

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

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Branch Strategy

- **Planning base branch**: feat/slice-3-followup
- **Merge target branch**: feat/slice-3-followup
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not create branches or worktrees yourself.

## Progress & Status

Progress and status live in the status event log. The orchestrator records them.

```bash
spec-kitty agent action implement WP05 --agent claude --mission slice-3-followup-01MAANAM
```
