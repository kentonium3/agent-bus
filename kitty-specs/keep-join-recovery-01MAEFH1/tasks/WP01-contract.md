---
work_package_id: WP01
title: Contract text, schema and freeze row
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-005
- FR-009
- FR-013
- FR-015
- C-001
- C-002
planning_base_branch: feat/keep-join-recovery
merge_target_branch: feat/keep-join-recovery
branch_strategy: Planning artifacts for this mission were generated on feat/keep-join-recovery. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/keep-join-recovery unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-keep-join-recovery-01MAEFH1
base_commit: 9b2d0ae359f0d4f7b3f71687577c4be64c964d63
created_at: '2026-12-22T09:39:40.026328+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history:
- at: '2026-12-22T09:55:00Z'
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
- docs/design/contract-standard.md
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

State in the contract when a record is kept, when it goes, and when a discard is refused, before any product code changes.

**Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `go test ./internal/contracttest/... ./internal/wake/` pass.

Read first, in `kitty-specs/keep-join-recovery-01MAEFH1/`: `contracts/contract-deltas.md` (every change in this package), AD-1 to AD-13 in `plan.md`, and the invariants in `data-model.md`.

## Branch Strategy

- Planning base and merge target: `feat/keep-join-recovery`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP01 --agent claude --mission keep-join-recovery-01MAEFH1`
- Dependencies: none.

## Rules

- Commit each failing test before its fix, and record both results in the hand-off. A row that checks that nothing is removed already passes, so it shares its fixture with a row where the removal must happen.
- Stay within `owned_files`. The edits outside it that this prompt names are expected. Any other needs a one-line reason in the hand-off.
- Test through the real commands, with temporary folders and the test bus. Never use a live bus, a live profile or the installed client, and never read a real credential file.
- Never print a credential, nonce, retry key or hash, in a test failure either.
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

### T001 Change the join, enrolment and attempt passages in surfaces.md

Find each passage by its text, because line numbers move. Write the behaviour and don't name Go functions.

- **Join flow** (near the D116 text): when a join is over. The bus names it as cancelled, expired or superseded, or a reply that isn't marked `replayed` names a different open join. The five open states are `offered`, `available`, `choosing_workspace`, `awaiting_approval` and `awaiting_acknowledgement`. Only what was in the client's store before the request is affected.
- **What goes when a join is over**: its unfinished acknowledgement together with its credential copy. A successful `session cancel` does the same for the join it names. A refused one names `enroll advance`.
- **Enrolment steps 2 to 4**: replay the unfinished acknowledgements of the join that this client acknowledged last, newest first. `choice_required` and `state_conflict` keep the record and the run goes on. Every other reply ends the run, as D114 says. If a poll names another open join, check that it is ours and follow it. A live session removes everything left from first joins of the conversation.
- **Prospective secrets**: a verified newer join removes the replaced join's entry in every command. Delete the note "Only attach does this today (agent-bus#291)".
- **Attempts**: a refused replay keeps the record. If the refusal names the record's own join as over, the record goes and the reply has no attempt.
- **Discard**: the refusal in `contract-deltas.md`, for an unfinished acknowledgement of a first join whose session isn't saved. Every other discard is unchanged.

### T002 Add unfinished_join to the schema

In `schemas/common.schema.json`, add `unfinished_join` to `refusal_data.reason`. `choices` already exists. Change nothing else.

`internal/wake/testdata/tool-schema-bundles.json` holds the frozen tool bundles, which include this enum. See how `internal/wake/tools_test.go` compares them and how the commit that added `client_directory` changed the file, then make the same kind of change. The only difference must be the new enum value.

### T003 Change the attempt states

In `docs/design/state-machines.md`, change the attempt rows for a refused replay and for discard, so that they match I-1 to I-5 in `data-model.md`. No state is added. In `docs/design/contract-standard.md`, add one sentence to the replay rules, with a link to D117.

### T004 Add freeze row D117

Append D117 to `freeze.md` with the same columns as D115: the date, `keep-join-recovery (agent-bus#273, agent-bus#291, agent-bus#298)`, what changed, and the affected files. Say that it amends D111, D114 and D115, by the lead's ruling of 2026-12-22 (`m-uy4pkmhxq87i0fevmuvq4o0n41`). The number is fixed: D113 belongs to #260. Don't edit another row.

Regenerate the pin with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`, and check that the diff adds only D117.

### T005 Verify the contract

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

#260 changes `surfaces.md`, `freeze.md`, the schema and the tool bundles too, and may land in the middle of this mission. Keep each hunk small and add at the end where the format allows.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. If Codex stops on its safety filter or its usage limit, reviewer-renata on Opus reviews instead, and the review record says so.

Check each sentence against AD-1 to AD-13 and against today's code: a rule that the plan doesn't have, or a sentence that still describes the old behaviour, is a finding.
