---
work_package_id: WP03
title: Refuse a risky discard and guide the way out
dependencies:
- WP02
requirement_refs:
- FR-009
- FR-010
- FR-015
- NFR-003
planning_base_branch: feat/keep-join-recovery
merge_target_branch: feat/keep-join-recovery
branch_strategy: Planning artifacts for this mission were generated on feat/keep-join-recovery. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/keep-join-recovery unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-keep-join-recovery-01MAEFH1
base_commit: 914ed4fe05c5449d81c40bb154014c38ceb99da2
created_at: '2026-12-22T12:56:32.633279+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
history:
- at: '2026-12-22T09:55:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- docs/operator/unreachable-bus.md
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- docs/operator/unreachable-bus.md
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP03 – Refuse a risky discard and guide the way out

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Refuse the discard that can lose a session, and give the exact command for each way out.

**Independent test**: `go test ./internal/cli/` passes. The refused discard sends 0 requests and changes no file.

Read first, in `kitty-specs/keep-join-recovery-01MAEFH1/`: `contracts/contract-deltas.md` (the discard refusal), AD-11 and AD-13 in `plan.md`.

## Branch Strategy

- Planning base and merge target: `feat/keep-join-recovery`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP03 --agent claude --mission keep-join-recovery-01MAEFH1`
- Dependencies: WP02.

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

### T013 Refuse the discard (AD-11)

- **Red first** (`recovery_test.go`), one table on one fixture: the record of a first join without a saved session is refused. These are discarded as today: the session is saved; the record belongs to an earlier session; the copy is gone; another operation; a record already marked `discarded`.
- The refused row checks 0 requests, unchanged files, exit 2, and the reply in `contract-deltas.md` against the schema.
- Put the check in the discard branch of `replayThen`, under the attempt lock and before `discardAttempt`. Use the recognition from WP02.
- `discardAttempt` for a recovered join isn't affected.

### T014 Name the way on when a cancel is refused (AD-13)

- **Red first**: `session cancel` refused with a bare `state_conflict` names `enroll advance --conversation C`, when an entry or a record on this machine names the intent. Otherwise the refusal is unchanged.
- Add a row for the accepted cancel: the record, the copy and the entry are gone (built in WP02).

### T015 Change the help

- **Red first** (`help_test.go`): the help of `governance acknowledge` says that `--discard` is refused while the acknowledgement can still recover a session, and names `enroll advance` and `session cancel`. The help of the other commands with the warning is unchanged.
- Keep it to two sentences.

### T016 Write the operator page

Write `docs/operator/unreachable-bus.md`, in the style of `attach-conflicts.md`: symptom, cause, remedy.

- **When**: the bus is gone for good or was reset, so `enroll advance` and `session cancel` can't settle an unfinished acknowledgement, and `--discard` is refused.
- **Remedy**: stop the client's commands for that conversation, then delete the one attempt file by its reference. Give the path relative to the client's state folder, for Linux, macOS and Windows. Take the folders from the code, don't guess them.
- **Warning**: this gives up the session if the bus still exists. Never do it because a command failed once.
- Say that the credential copy is removed by the client's next write.
- Don't put this in the agent skill.

### T017 Verify the discard

```sh
gofmt -l . && go vet ./... && GOOS=windows go vet ./... && go test ./...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/hygiene
```

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

Other discards must not change. Only an acknowledgement of a first join without a saved session is refused.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. If Codex stops on its safety filter or its usage limit, reviewer-renata on Opus reviews instead, and the review record says so.

**Two reviewers**: Codex and reviewer-renata on Opus. Check that no other discard changed, that the refusal is decided under the attempt lock, that it shows no credential, nonce or key, and that each command it prints works when it is copied and run.
