---
work_package_id: WP01
title: Contract text, schema and freeze row
dependencies: []
requirement_refs:
- FR-007
- FR-008
- FR-009
- FR-011
- FR-012
- FR-014
- FR-015
- C-001
- C-004
planning_base_branch: fix/client-durability
merge_target_branch: fix/client-durability
branch_strategy: Planning artifacts for this mission were generated on fix/client-durability. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/client-durability unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-client-durability-01MADP9R
base_commit: faed79b92cb1ae2f63b5aa29e88b1a02d8cd3ca7
created_at: '2026-12-22T02:16:25.433936+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history:
- at: '2026-12-22T02:08:22Z'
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
- docs/design/state-machines.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP01 – Contract text, schema and freeze row

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

State the folder refusal, the clean-up rules, the discard marker and the locking rule in the contract before any product code changes.

**Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `go test ./internal/contracttest/... ./internal/wake/` pass.

Read first, in `kitty-specs/client-durability-01MADP9R/`: `contracts/contract-deltas.md` (every change in this package), AD-7 and AD-10 in `plan.md`, and the discard table in `data-model.md`.

## Branch Strategy

- Merge target: `fix/client-durability`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP01 --agent claude --mission client-durability-01MADP9R`
- Dependencies: none. Don't start until the lead has said that PR #281 is on `main` and the mission branch has been brought up to date with it.

## Rules

- Commit each failing test before its fix, and record both results in the hand-off.
- Stay within `owned_files`. The edits outside it that this prompt names are expected. Any other needs a one-line reason in the hand-off.
- Test through the real commands, with temporary folders and the test bus. Never use a live bus, a live profile or the installed client, and never read a real credential file.
- Never print a secret or its hash, in a test failure either.
- Never run `spec-kitty merge`. If a Spec Kitty command does something unexpected, stop and report it.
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

### T001 Change the attempt and secret passages in surfaces.md

Work through `contracts/contract-deltas.md`. Find each passage by its text, because line numbers move:

- **"Prospective secrets are durable before they are sent"**: a credential, secret file or proof counts as saved only when it is confirmed on disk. `--discard` keeps a pending entry that carries a join intent and is the only place its credential is kept, so change "`--discard` also removes the attempt's pending entry".
- **"Attempts (every keyed command)"**: an ordinary keyed write holds the attempt lock from before its record is visible until it ends, and another `--attempt` waits. Seat and hosted commands keep their own rules. Recovery confirms its record before it sends.
- **The first-send outcome table and the text after it**: a reply offers an attempt only while its record exists. If the result is saved and only clean-up failed, the command returns its own result.
- **"Local inputs on replay"**: the folder refusal on `--attempt`. The attempt is kept, the reply has its reference and command, and nothing is sent.
- **The `--attempt A --discard` paragraph**: confirm the credential store, save the record as `discarded`, remove the pending entry (with the exception above), delete the record. Say that a discard can give up the only copy of a credential that the bus already accepted. After a failure the same command can be run again. A record in that state is never sent.
- **A recovered join** returns the older receipt even if its own clean-up fails.
- **`--secret-out`**: add the refusal where local file checks are described: `unsafe_location`, exit 2, with `role` `output_file`, `path`, `reason` `client_directory` and `choices`, as in AD-7.

Write the behaviour, not the implementation. Don't name Go functions.

### T002 Add client_directory to the schema

In `schemas/common.schema.json`, add `client_directory` to `refusal_data.reason`. `role` already has `output_file`, and `path` and `choices` already exist. Keep `additionalProperties: false`. Change nothing else.

`internal/wake/testdata/tool-schema-bundles.json` holds the frozen tool bundles, which include this enum. See how `internal/wake/tools_test.go` compares them and how commit `fa287c96` changed the file, then make the same kind of change. The only difference must be the new enum value.

### T003 Change the attempt states

In `docs/design/state-machines.md`, in the diagram and the table:

- `recorded` and `sent` can also move to `discarded`, as the code allows today.
- `discarded` is saved before the record is deleted. A record in that state is only cleaned up, never sent.

### T004 Add freeze row D115

Append D115 to `freeze.md` with the same columns as D111: the date, `client-durability (agent-bus#277, agent-bus#278, agent-bus#283)`, what changed, and the affected files. The number is fixed, even if other rows have landed. Add only: don't edit another row.

Regenerate the pin with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`, and check that the diff adds only D115.

### T005 Verify

```sh
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test ./internal/contracttest/... ./internal/wake/
```

No vector changes. If a gate wants one, stop and report it.

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

Other missions add members to `refusal_data` and rows to the end of `freeze.md`. Keep each hunk small.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. Each contract delta is present, the schema diff is one enum value, and no text promises more than the plan (for example, a deletion that is always confirmed).
