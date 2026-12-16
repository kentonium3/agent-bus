---
work_package_id: WP01
title: 'Contract: conversation_held code, vector step and vector (IC-01, IC-03)'
dependencies: []
requirement_refs:
- FR-008
- FR-001
- FR-002
planning_base_branch: feat/single-attach-per-conversation
merge_target_branch: feat/single-attach-per-conversation
branch_strategy: Planning artifacts for this mission were generated on feat/single-attach-per-conversation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/single-attach-per-conversation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-single-attach-per-conversation-01M9ZE2C
base_commit: 718ecd205be5fbc1cced35c978cc43eabb44a870
created_at: '2026-12-16T12:58:05.035608+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Contracts first
history:
- at: '2026-12-16T12:54:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/schemas/**
- docs/design/slice-1-contracts/vectors/cli-attach.json
- docs/design/slice-5-contracts/schemas/**
- internal/contract/**
- internal/contracttest/**
- internal/schemacheck/**
- internal/api/observe.go
- internal/status/counters.go
- internal/cli/client.go
- internal/wake/tools.go
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Contract: `conversation_held` code, vector step and vector

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Put the new refusal `conversation_held` into the frozen slice-1 contract, with a vector that proves it black-box, **before** any code emits it (charter P2; spec C-004, FR-008). After this WP the contract and registry tests pass, and the one new vector is present and schema-valid. That vector fails against the current client until WP02 lands, which is the expected red-first state.

Read first: `kitty-specs/single-attach-per-conversation-01M9ZE2C/{spec.md,plan.md,contracts/conversation-held.md}`, `docs/design/contract-standard.md` (around lines 708-718, the rule for a new code), and `freeze.md` rows D71 and D75 as templates.

## Branch Strategy

- Planning/base branch: `feat/single-attach-per-conversation`. Final merge target: `feat/single-attach-per-conversation`, then a PR into `main`.
- The execution worktree is allocated per computed lane from `lanes.json`.
- Implement with: `spec-kitty agent action implement WP01 --agent claude --mission single-attach-per-conversation-01M9ZE2C`

## Subtasks

### T001 Catalogue the code in the contract docs
- `docs/design/slice-1-contracts/catalogue.json`: add
  `{"code":"conversation_held","status":"refused","exit":2,"http":[...],"retry":false,"message":"Another live session on this machine already holds this conversation's listener.","next_step":"Close the duplicate session, or restart the seat.","owner":"lifecycle"}`.
  - For `http`, follow the form other local-only codes use (`unsafe_location`, `usage_invalid`). If the schema needs a status, use 409 as `busy` does, with a note.
- `schemas/envelope.schema.json`: add the code to the code enum.
- `coverage-delegation.json`: add an entry if other attach-only codes have one.
- `freeze.md`: add a new D-row in the D71/D75 shape. It names the code, the surface (`agent-bus attach`, before the MCP handshake), the stderr line form, exit 2, "no bus request", and cites #226 and #227 (context only).
- Per-operation response `code` enums in `schemas/cli/*.json` and `schemas/http/*.json`: add the code only where the registry tests demand it. The code is emitted only by attach.

### T002 Go code and mirrored enums
- `internal/contract/codes.go` (`CodeConversationHeld`), `catalogue.go`, and the expected list in `codes_test.go`.
- Mirrors that the bidirectional tests require: `internal/cli/client.go` enum strings, `internal/api/observe.go`, `internal/status/counters.go`, slice-5 `log-line` and `controller.status` enums (`docs/design/slice-5-contracts/schemas/**`), the wake tool schema mirror (`internal/wake/tools.go` embedded schemas, `internal/wake/testdata/tool-schema-bundles.json`), and pins in `internal/contracttest/gates/freeze_rows_test.go` and `internal/schemacheck/check_test.go`.
- Let the failing tests name what is missing rather than guessing. Add a code to a mirror only when a test requires it.

### T003 Vector schema: a declarative attach-refusal step
- Coverage counts codes only from expected response bodies, and literal CI coverage needs a CLI or HTTP step (`internal/contracttest/validate/coverage.go:22-25,122-130`). A code hard-coded inside a harness action will not count (post-plan F-2).
- Extend `schemas/vector.schema.json` with the smallest declarative form that coverage can see. Preferred: let a `cli` step for `argv[1]=="attach"` carry an `expect` with `exit`, `stdout_empty: true` and `stderr_code: "<code>"`, with no `schema` or `body`. A new step kind such as `attach_refusal` is the alternative.
- Choose the option with the smaller diff and say why in the commit message.

### T004 Runner and coverage
- `internal/contracttest/run/*`: execute the step.
  - Start `agent-bus attach --conversation <conv>` as the named actor, with the same client profile as that actor's holder, and with stdin open but sending nothing.
  - Wait for the process to exit, with a bound above the 10 s hold wait (for example 20 s).
  - Assert the exit code, empty stdout and a stderr line that starts with `agent-bus: <code>:`.
- `internal/contracttest/validate/coverage.go`: count `stderr_code` (or the new step) as covering that code, in both the logical and literal coverage modes.
- Unit-test the runner change with the existing stub-target pattern (`internal/contracttest/run/testdata/stubtarget`).

### T005 Vector and surfaces
- Add vector `attach-duplicate-refused` to `vectors/cli-attach.json`, modelled on `attach-restart`, with this sequence:
  1. Register and set up worker3, configure, join, start the fake provider, assert `mcp_initialized`, wait, and acknowledge governance, as `attach-restart` does.
  2. The new attach-refusal step for worker3 on `w3.conv`, expecting exit 2, empty stdout and `stderr_code: conversation_held`.
  3. Check that the duplicate made no bus request: the holder's session status is unchanged (lease and incarnation), compared with an HTTP `session/status` read before and after.
  4. The lead sends worker3 a message, then `fake_provider_assert notification_deliveries_include` that delivery: the holder still gets wakes.
- `surfaces.md`, attach section (around line 1934): one paragraph on the pre-handshake refusal.
- `cites`: the new freeze row.

### T006 Run the contract gates
- `go test ./internal/contract/... ./internal/contracttest/... ./internal/schemacheck/... ./internal/wake/...`
- `contract-test validate` for slices 1, 4, 4a, 5 and 6: errors=0.
- vectorgate (`--logical-time --select all-ci --require-zero-gaps`): only `attach-duplicate-refused` may fail at this point. Record the output in the WP evidence.

## Definition of Done
- The code is catalogued, with message, next step, owner, a freeze row and a vector. Every registry and coverage test passes.
- The vector is schema-valid and counted by coverage. Its only failure is the missing implementation, which is WP02's job.
- No other vector changes result.
- The size budget is unchanged. Contract docs and tests are not counted, but check `internal/contracttest` if it is.

## Risks
- Many mirrors: let the bidirectional test name them.
- Don't widen per-operation enums unnecessarily.

## Reviewer guidance
- The step is declarative and counted by coverage (F-2).
- The vector asserts empty stdout, no bus request, the holder unchanged and a wake after (F-4).
- The catalogue text matches `contracts/conversation-held.md`.
