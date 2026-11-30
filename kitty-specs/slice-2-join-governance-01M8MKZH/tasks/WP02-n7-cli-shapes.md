---
work_package_id: WP02
title: 'N7: CLI result shapes from schemas, honest cli re-measure, CLI code list'
dependencies:
- WP01
requirement_refs:
- FR-023
- FR-008
- NFR-001
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 43bb82b5ae4468835ee7dc4fb48db07586563524
created_at: '2026-11-30T00:11:16.962083+00:00'
subtasks:
- T011
- T012
- T013
- T014
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/shapes.go
- internal/cli/shapes_test.go
execution_mode: code_change
owned_files:
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/shapes.go
- internal/cli/shapes_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - N7: CLI result shapes from schemas, honest cli re-measure, CLI code list

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Replace the hand-copied CLI result shapes in `internal/cli/client.go` (the `resultShapes` map and
its `*Result` building blocks) with shapes generated from the unchanged schemas in
`docs/design/slice-1-contracts/schemas/cli/`, add `acknowledgement_required` to the CLI's own code
list so a refused write reports it with exit 2, and report an honest, gofmt-normalised `cli` size
figure to the lead before WP09 starts.

## Context

This is slice-1 judgment-review note N7 (plan.md "Engineering Alignment" item 14, IC-06). The
`cli` component sits at 3,655 of 3,700 lines under `TestSizeGate` at `main` 8df45d9f (the lead's
shared figure is about 3,697), and slice 2 wants roughly 350 more lines in `internal/cli`
(8 commands, renew replay; WP09). `cli` is a **shared budget with slice 5**: no cli growth without
the lead. WP02 runs first after WP01; its figure gates WP09.

Binding design decisions and folded review criteria (plan.md "WP criteria (folded findings)", WP02):

1. **WP02 criterion 1** - shapes are generated from `schemas/cli/`, and a test fails when a
   generated shape differs from its schema.
2. **WP02 criterion 2** - the gofmt-normalised cli figure goes to the lead before WP09 starts. If
   `cli` is still clearly over 3,700 after N7: STOP and send the figure; the lead takes it to Kent
   as a design recalibration.
3. **WP02 criterion 3 (N2-2, D4)** - `acknowledgement_required` is in the CLI's own code list
   (`responseCodes`, `internal/cli/client.go:113`), so a refused write reports the code with exit 2
   and never `outcome_unknown`. WP01 already adds the code to the shared envelope enum, the 10
   gated-write response schemas, `internal/contract/catalogue.json`, and the count pins (37 to 38);
   WP10 owns the real CLI write vector that proves it end to end.
4. **WP02 criterion 4** - if `go:embed` needs the schemas moved, STOP and ask the lead (a
   contract-location change). Open question 2 in plan.md; **not done in this plan**.
5. **Lead ruling Q3** - go:embed of the UNCHANGED schema files is the honest option (Option A).
   A generator that writes Go (Option B) is allowed; generated Go counts toward the size gate, and
   **copies count**. Pick per the lead's answer.
6. **Keep the existing result-shape rows.** `internal/cli/commands_test.go:65` pins
   `len(resultShapes) == 28`. That file is WP09's: do not edit it. The map name `resultShapes`, its
   key type (`map[string][]*contract.Shape`) and its 28 keys must survive.
7. Tests need only WP01's final `schemas/cli/` and catalogue (plan.md "What each WP's tests need").

Facts confirmed at 8df45d9f while writing this prompt (re-confirm at WP start, line numbers drift):

- `client.go` is 543 lines. `responseCodes` is at line 113; `envelopeShape` at 122; `acceptReply` at
  about 194; `validResult` (iterates `resultShapes[operation]`, accepts the first form that decodes)
  at about 224; the `*Result` building blocks (`intentViewResult`, `sessionViewResult`, ...,
  `obligationViewResult`) at about 235-345; `senderShape()` (the only shape with a `Check`
  closure) at about 347; `resultShapes` at about 390-543.
- `resultShapes` has 28 keys, including `health.live`, `health.ready` and `observation.report`,
  which have **no** file in `schemas/cli/` (30 files there, including `cli.unresolved`,
  `controller.*` and `install.configure`, which are not result-shape keys). So the mapping from
  schema file to row is not 1:1. Decide at WP start where each of those three rows gets its source
  (check `schemas/http/`), and say so in the completion note.
- Several rows have more than one wire form (`identity.revoke`, `project.configure`); a schema's
  `data` is a `oneOf`. Schemas reference shared `$defs` in `schemas/common.schema.json`
  (`session_view`, `delivery_detail`, `discard_result`, ...). Shapes are built with `open(...)`,
  `required`, `optional`, `nullable`, `array`, `object`, `str`, `integer`, `boolean` helpers over
  `contract.Shape` (`internal/contract`).
- `go:embed` precedent: `internal/contract/catalogue.go` embeds `catalogue.json` from its own
  package directory.

## Owned files

- `internal/cli/client.go`
- `internal/cli/client_test.go`
- `internal/cli/shapes.go` (new)
- `internal/cli/shapes_test.go` (new)

No sanctioned out-of-map edits. Nothing else. In particular: not `internal/cli/commands_test.go`,
not any schema or vector under `docs/design/slice-1-contracts/` (WP01 owns them and they are
unchanged here), not `internal/buildgate`. If a needed change is outside this list (for example a
new Go file beside the schemas to embed them, or moving them), say STOP and ask the orchestrator.

## Branch Strategy

Planning base `feat/slice-2-join-governance`; final merge target `feat/slice-2-join-governance`.
Execution worktrees are allocated per computed lane from `lanes.json`. Never move the mission
branch by hand. Never rebase a lane: on "rebase before review", merge the mission branch into the
lane (spec-kitty#7927).

Implement with:
`spec-kitty agent action implement WP02 --agent codex --mission slice-2-join-governance-01M8MKZH`

### Subtask T011: Generate the CLI result shapes from the schemas (N7)

**Purpose**: stop hand-copying the shapes. One source of truth (the schema), with the Go shapes
derived from it, and the size of the derived form honestly counted.

**Steps**:

1. Re-read `client.go` lines 224-543 and `docs/design/slice-1-contracts/schemas/cli/*.response.schema.json`
   plus `schemas/common.schema.json`. For each of the 28 `resultShapes` keys list its schema file
   (or the file you take it from, for `health.live`, `health.ready`, `observation.report`) and its
   wire forms (`data` `oneOf` branches).
2. Decide feasibility of Option A first. `go:embed` cannot use `..` and cannot reach
   `docs/design/slice-1-contracts/` from `internal/cli`. The ways to make the unchanged files
   embeddable are all outside WP02's files (moving the schemas under a Go package such as
   `internal/contract/schemas`, or adding an embed package inside `docs/design/slice-1-contracts/`).
   Either is a contract-location change or a new file outside the map.
   **STOP and ask the lead via the orchestrator** with that finding and your recommendation, and
   wait for the answer before writing code that depends on it. Do not move any schema.
3. Option A (if the lead approves a location): `shapes.go` embeds the schema files and interprets
   them into `*contract.Shape` at init. Measure the interpreter: it must handle `$ref` into
   `common.schema.json` `$defs`, `oneOf` (nullable and multi-form), `const`, `enum`, `pattern`,
   `minLength`/`maxLength`, `required`, `additionalProperties`. The `senderShape()` `Check` closure
   has no schema twin; keep it as a small hand hook keyed by `$defs` name, and note that in the
   completion note.
4. Option B (if the lead says generate): a generator that writes `internal/cli/shapes.go` (Go, gofmt
   output, a `// Code generated ... DO NOT EDIT.` header). Where the generator lives is a question
   for the lead: a generator under `cmd/` or `internal/` counts toward its component's gate, and a
   file outside WP02's list needs the lead's sanction. Generated Go counts toward `cli`, so compact
   output (shared `$defs` emitted once as named shapes, not inlined per row) is the point.
5. Whichever option: shapes must accept exactly what the hand-copied ones accept today
   (`open(...)` objects, null handling, the two-form rows), keep `resultShapes` as
   `map[string][]*contract.Shape` with the same 28 keys, and keep `validResult` working unchanged
   in behaviour.
6. Delete the hand-copied building blocks and rows from `client.go` only as each is replaced.
   Do not leave both (a copy counts).

**Files**: `internal/cli/shapes.go` (new), `internal/cli/client.go`.

**Validation**: `go build ./...`; `go test ./internal/cli/...` still green with no test edits other
than the owned ones; `resultShapes` still has 28 rows (`TestResultShapes`-style pin in
`commands_test.go:65` passes untouched).

### Subtask T012: Wire client.go to the generated shapes; add acknowledgement_required (N2-2, D4)

**Purpose**: `client.go` consumes the generated shapes, and the CLI's own code list matches the
catalogue so a refused write is reported as itself.

**Steps**:

1. In `client.go`, point `validResult` (and anything else that read the old building blocks) at the
   `resultShapes` now defined in `shapes.go`. Keep the exported/unexported names other files in
   `internal/cli` use; grep `internal/cli` for each removed identifier before deleting it
   (`intentViewResult`, `sessionViewResult`, `messageViewResult`, `deliveryDetailResult`,
   `candidateResult`, `presentedPolicyResult`, ... and `senderShape`). Files other than the four
   owned ones may reference them: if so, keep the identifier or STOP and ask; do not edit WP09's
   files.
2. Add `acknowledgement_required` to `responseCodes` (`client.go:113`). It is a whitespace-split
   string; keep the list's order consistent with the catalogue (read `internal/contract/catalogue.json`
   as updated by WP01) and keep `envelopeShape`'s code enum derived from it.
3. Confirm the refusal path: `acceptReply` rejects a body whose `code` is outside `responseCodes`
   as `response_invalid`; with the code missing, a gated write's refusal would fail there and be
   recorded as `outcome_unknown` by the attempts layer (`internal/cli/attempts.go`). After the
   change a refusal with `code: acknowledgement_required` must decode, render, and exit with
   `contract.ExitCode(reply.Code)` (`internal/cli/render.go:139`), which the catalogue (WP01) says
   is 2. Confirm the catalogue's exit value at WP start; do not hard-code a number.
4. Add a focused case in `client_test.go` (owned): a stub reply for a keyed write (for example
   `message.send`) carrying `acknowledgement_required` is accepted by `acceptReply` and yields
   `Reply.Code == contract.CodeAcknowledgementRequired` (the constant is WP01's, confirm its name in
   `internal/contract/codes.go`), not `response_invalid`. Reuse the existing `client_test.go`
   helpers; add no new helper file.
5. Do not add the real CLI write vector here: WP10 owns it (N2-2).

**Files**: `internal/cli/client.go`, `internal/cli/client_test.go`.

**Validation**: the new `client_test.go` case fails before the `responseCodes` change and passes
after (run it red first). `go test ./internal/cli/...` green.

### Subtask T013: shapes_test.go - drift and vector decode tests

**Purpose**: the schemas stay the authority; a shape that drifts fails a test, and every frozen CLI
result still decodes.

**Steps**:

1. Create `internal/cli/shapes_test.go`. Test 1 (drift): for each of the 28 `resultShapes` keys,
   compare the in-package shape with the schema it came from. Under Option A the shape is derived
   at init, so the test asserts the embedded bytes equal the files under
   `docs/design/slice-1-contracts/schemas/cli/` (read from disk relative to the module root, as the
   other tests do; see `internal/buildgate` `moduleRoot` for the pattern, but do not import it).
   Under Option B it re-runs the generator in memory and compares to the committed `shapes.go`.
   Either way a one-character change to a schema must fail the test. Prove it: temporarily alter a
   schema in a scratch copy or a test-local fixture and assert the failure (do not edit the real
   schema).
2. Test 2 (vectors): load the frozen CLI vectors in `docs/design/slice-1-contracts/vectors/cli*.json`
   (`cli.json`, `cli-local.json`, `cli-attach.json`, `cli-join.json`, `cli-recovery.json`; confirm
   the list at WP start). For every vector step whose expectation is an `ok` CLI result, decode its
   `data` through `resultShapes[operation]` using `validResult` (or `contract.Decode`) and require
   success. Use the existing vector loader in `internal/contracttest/load` if it can be imported
   without a cycle; otherwise decode the JSON with `encoding/json` and keep the test small.
3. Include the new WP01 vectors (join, acknowledge, controller.migrate and the like) by reading the
   directory, not a hard-coded list, so WP01's additions are covered.
4. Keep the test under about 80 lines. Tests are not counted by `TestSizeGate` but are read by the
   reviewer; no giant tables.

**Files**: `internal/cli/shapes_test.go` (new).

**Validation**: `go test -count=1 -run 'TestShapes|TestResultShape' ./internal/cli/` passes; the
drift test fails when you perturb a schema copy; the vector test fails when you delete a required
member from one shape (revert afterwards).

### Subtask T014: Honest re-measure of cli

**Purpose**: give the lead a figure that does not depend on how lines happen to be wrapped, before
WP09 adds roughly 350 lines to a shared budget.

**Steps**:

1. Measure at the base first for the baseline: from a clean checkout of `main` 8df45d9f (a scratch
   worktree, never `git stash`), `go test -count=1 -v -run TestSizeGate ./internal/buildgate` and
   record the `cli` line (3,655 expected; budget dirs are `internal/cli` and `cmd/agent-bus`,
   non-test `.go` lines, `internal/buildgate/gates_test.go:40`).
2. Measure after N7 with the same command and record the `cli` line.
3. Gofmt-normalised, normally wrapped figure: run `gofmt -l internal/cli cmd/agent-bus` (must list
   nothing), and count non-test `.go` lines of `internal/cli` and `cmd/agent-bus` after `gofmt -w` on
   a scratch copy, with no line deliberately joined or split to game the count (a wrapped call stays
   wrapped as gofmt and the file's existing style leave it). State the method in one sentence:
   which files, which command, which commit.
4. State the delta: N7 saving = base figure minus after figure, and the projected figure with WP09's
   estimated 350 lines (plan.md "Size budget": about 4,000 minus N7's saving against a 3,700 gate).
5. Write the figures and method into the WP's completion note (the mission-record note the
   orchestrator names at completion) and **send them to the lead via the orchestrator BEFORE WP09
   starts**. Do not wait for review to send them.
6. If `cli` is still clearly over 3,700 after N7 (the target cannot be met even before WP09's
   growth): STOP, send the figure, and do nothing further to `cli`. The lead takes it to Kent as a
   design recalibration. If the figure is under 3,700, also say how much headroom WP09 has.
7. Do not trim other cli files to buy headroom: they belong to WP09. Do not touch the gate.

**Files**: none beyond the owned set (the note is a mission-record note, not a file you add).

**Validation**: the completion note contains base figure, after figure, normalised figure, method,
projected figure and the lead's confirmation status.

## Acceptance commands

Run from the lane worktree root.

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
go test -count=1 -run 'Shapes|ResultShape|AcknowledgementRequired' ./internal/cli/
```

`gofmt -l .` must print nothing. `validate` runs offline. Run `go run ./cmd/hygiene` before push.
The full `go test ./...` may need `uv`-free plain Go only; no network.

## Size budget

Component `cli` (`internal/cli` and `cmd/agent-bus`): **3,655** at 8df45d9f by `TestSizeGate`
(the lead's shared figure is about 3,697); gate **3,700, shared with slice 5**. WP02 must not grow
`cli` net: N7 is a reduction. Generated Go counts. Copies count: do not keep the old hand-copied
building blocks beside the new shapes. Any growth, including a generator placed in `cli`, needs the
lead's answer first. Stop and report to the orchestrator before passing the gate.

## Definition of Done

- `resultShapes` is derived from `schemas/cli/` (or the lead-approved source); the hand-copied
  `*Result` blocks are gone; the map still has 28 rows and `commands_test.go:65` passes unedited.
- `acknowledgement_required` is in the CLI's `responseCodes`; the `client_test.go` case is green and
  was shown red first.
- `shapes_test.go` fails on schema drift and decodes every frozen CLI vector result.
- The honest cli figure and method are in the completion note and have been sent to the lead via the
  orchestrator, before WP09 starts. The lead has been told the answer to the location question.
- All acceptance commands pass; `cli` is at or under 3,700 with N7's saving, or the figure has been
  sent and work stopped.
- Per-subtask completion is recorded with
  `spec-kitty agent tasks mark-status T011 --status done` (and T012, T013, T014), event-sourced, not a
  checkbox. Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each
  path as a separate argument.
- Public-repo hygiene: placeholders only (`bus.example.test`), no secrets, tokens, tailnet names or
  IPs. No new Go module. No edits outside the owned files.

## Risks

- **Schema location (open question 2).** go:embed cannot reach `docs/design/`. Any fix moves or adds
  a file outside WP02. Mitigation: STOP and ask the lead; never move a schema on your own.
- **Interpreter bigger than the shapes it replaces.** A general JSON-schema reader in `cli` can cost
  more lines than the hand-copied rows save. Measure before committing to Option A; report the
  figure either way.
- **Non-1:1 mapping.** `health.live`, `health.ready` and `observation.report` have no `schemas/cli`
  file; two rows have multiple forms; the `senderShape` check has no schema twin. A loose shape
  would let a bad result pass. The vector-decode test is the guard.
- **Shared budget.** `cli` is shared with slice 5 and sits within 45 lines of the gate. Do not spend
  lines without the lead.
- **Identifier removal breaking other cli files.** Other files in `internal/cli` (WP09's) may use
  the building blocks. Grep first; do not edit them.
- **Silent same-wire drift.** A shape that accepts more than the schema is invisible until a vector
  with the extra member exists. The drift test compares sources, the vector test compares behaviour;
  keep both.

## Reviewer Guidance

The Claude Sonnet per-WP reviewer must check:

1. `resultShapes` really derives from the schema files (no surviving hand copy; copies count) and the
   drift test fails when a schema changes. Run it red yourself.
2. The 28 rows and `commands_test.go:65` are untouched and green; no file outside the four owned ones
   changed (`git diff --stat` against the lane base).
3. `acknowledgement_required` is in `responseCodes` and decodes to the code constant, not
   `response_invalid`; the test was red before the change.
4. Every frozen `cli*.json` vector result still decodes, including WP01's new vectors.
5. The cli figure in the completion note was measured on a gofmt-normalised tree with the stated
   method, matches `TestSizeGate`, was sent to the lead before WP09 and is not gamed by line
   joining; the location question was put to the lead rather than decided here.
6. The WP's tests need only WP01's final `schemas/cli/` and catalogue (its declared dependency): no
   test imports another slice-2 WP's code.
7. `go vet`, `go test ./...`, `gofmt -l .`, offline validate, `TestSizeGate` and `go run ./cmd/hygiene`
   are clean; no secrets or real hostnames.
