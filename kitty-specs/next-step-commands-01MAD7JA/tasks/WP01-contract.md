---
work_package_id: WP01
title: Contract text, schema and vectors
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-004
- FR-005
- FR-006
- FR-007
- FR-012
- FR-013
- FR-014
- C-001
planning_base_branch: feat/next-step-commands
merge_target_branch: feat/next-step-commands
branch_strategy: Planning artifacts for this mission were generated on feat/next-step-commands. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/next-step-commands unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-next-step-commands-01MAD7JA
base_commit: 2dec3b79bb2dcc58e85865558c1909ea91df34d1
created_at: '2026-12-21T21:39:03.552701+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
agent: claude
history:
- at: '2026-12-21T21:37:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/vectors/messaging.json
- docs/design/slice-1-contracts/vectors/program-messaging.json
- docs/design/slice-1-contracts/vectors/governance-republish.json
- docs/design/slice-1-contracts/vectors/cli.json
- docs/design/slice-1-contracts/vectors/session.json
- docs/design/slice-4a-contracts/surfaces.md
- docs/design/slice-4a-contracts/vectors/wake-notify.json
- docs/design/contract-standard.md
- docs/design/state-machines.md
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
---
# Work Package Prompt: WP01 – Contract text, schema and vectors

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

State every new command and the `membership_changed` result in the contract before any product code changes.

**Independent test**: `contract-test validate` passes for slices 1 and 4a, and `go test ./internal/contracttest/...` passes.

Read first, in `kitty-specs/next-step-commands-01MAD7JA/`: `spec.md`, `plan.md` (design decisions AD-1 to AD-11), `data-model.md` and `contracts/contract-deltas.md`. `research.md` has the reasons.

## Branch Strategy

- Planning branch and merge target: `feat/next-step-commands`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP01 --agent claude --mission next-step-commands-01MAD7JA`

## Rules

- Stay within `owned_files`. A small edit outside it needs a one-line reason in the hand-off.
- Mission B (seat-lifecycle-resume) owns `session_expired` and `authorize`. D6 foundations owns warnings and join menus. Don't change either.
- No live host changes. Don't run the installed bus, and never run `spec-kitty merge`.
- Record each finished subtask with `spec-kitty agent tasks mark-status`.

> **Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
> 1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
> 2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
> 3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
> 4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
> 5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
> 6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
> Project charters may tighten or relax this; say so explicitly.

## Subtasks

### T001 Contract passages

Work through `contracts/contract-deltas.md`. The exact command forms are in `data-model.md`. Find each passage by its text, because line numbers will move:

- slice-1 `surfaces.md`: "Kinds in a project conversation"; `message.reply`; `message.ack`; "Addresses" (and the program send of kind `request` above it); governance publish (the notice body); `session.remove` (`approval_stale`); enrolment algorithm step 2; "Membership binding"; the CLI output section; wake step 5.
- slice-4a `surfaces.md`: `reply_to_bus` and any copy of the pending-deliveries hint.
- `contract-standard.md`: vector case 1 ("offers only `--discard`") and the replay rules. Keep the paragraph that says `--discard` is a deliberate local operation.
- `state-machines.md`: the attempt rows that say every replay result renders `--attempt`; the bare `work begin` and `work finish` mentions.

State the program-address rule in full: null with `relates_to`; a program send for a kind or alias a program can publish; the wrong-kind command for `request`, `reply` and `response`; null otherwise.

### T002 Schema

Add `actor` to `refusal_data` in `common.schema.json`: optional, `enum: ["operator"]`. Keep `additionalProperties: false`. Don't touch other members. Mission B and D6 foundations add their own.

### T003 Vectors

Change only the fields that carry a changed command or body:

- `messaging.json`: wrong kind `request` and `reply`, `work begin`, `work finish`. Leave `message plan`'s `data.command` alone (A-2).
- `program-messaging.json`: kind `request` in a program send, the program address, and the **project** notice body. Leave the program notices alone.
- `governance-republish.json`: every project notice body, literal and template.
- `cli.json`: the `membership_changed` step. Command null, `data.actor` `operator`, and remove its `/next_step/command` template.
- `session.json`: the `approval_stale` command and its template, for a session caller.
- slice-4a `wake-notify.json`: both hint lines, with no closing full stop (K-6).

Where a command contains a value that is minted during the run, use `templates` as neighbouring steps do. Don't put a changed field under `ignore`.

### T004 Freeze row, pin and exceptions

Append D111 to `freeze.md`, with the same columns as D103 to D105. If other rows have landed, D111 is still this mission's number. Regenerate the pin with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`.

For frozen vectors, add one narrow exception function in `frozen_fields_test.go`, following `applyFrozenSeatLifecycle`. It names each vector and field. `gov-republish-key-reuse` has its own pinned copy under `testdata`; handle it through the exception, not by editing the pre-change copy.

### T005 Verify

```sh
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-4a-contracts
go test ./internal/contracttest/...
```

Expected red until later packages land: the `internal/wake` schema mirror test (WP04), and `vectorgate` against the binary. Record both in the hand-off.

## Definition of Done

- Every delta K-1 to K-10 is in the contract text.
- Only named fields changed in frozen vectors.
- D111 is present and pinned.
- The three T005 commands pass.
- Tests failed before the change and pass after it, with both results in the hand-off.
- `gofmt` and `go vet` are clean.

## Risks

- Peers edit `governance-republish.json`, `program-messaging.json`, `state-machines.md` and the end of `freeze.md`. Keep each hunk small.

## Reviewer guidance

Reviewer: Codex `gpt-6.2-astra`, high effort, read-only. The implementer never reviews its own work. At most two rounds. Quote the lean rule above word for word.

Compare each vector change with `data-model.md`. Reject any new `ignore` entry and any exception wider than the named fields.
