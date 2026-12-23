---
work_package_id: WP03
title: Attempt lock and honest offers
dependencies:
- WP02
requirement_refs:
- FR-011
- FR-013
- FR-015
- C-001
- C-003
- NFR-003
- NFR-004
planning_base_branch: fix/client-durability
merge_target_branch: fix/client-durability
branch_strategy: Planning artifacts for this mission were generated on fix/client-durability. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/client-durability unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-client-durability-01MADP9R
base_commit: 7bd194fb57a21dd010472271931b121d4945e157
created_at: '2026-12-22T03:57:57.761483+00:00'
subtasks:
- T012
- T013
- T014
- T015
history:
- at: '2026-12-22T02:08:22Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/attempts.go
- internal/cli/seat_attempt.go
- internal/cli/attempts_test.go
- internal/cli/seat_start_test.go
- internal/cli/join_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP03 – Attempt lock and honest offers

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Take the attempt lock before the record is visible, confirm a saved record before sending it again, and offer an attempt only while its record exists.

**Independent test**: `go test ./internal/cli/` passes, including the replaced concurrency test.

Read first, in `kitty-specs/client-durability-01MADP9R/`: AD-3, AD-9 and AD-11 in `plan.md`, and its known limits.

## Branch Strategy

- Merge target: `fix/client-durability`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP03 --agent claude --mission client-durability-01MADP9R`
- Dependencies: WP02. Don't start until the lead has said that PR #281 is on `main` and the mission branch has been brought up to date with it.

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

### T012 Lock before the record is visible (AD-11, agent-bus#283)

- **Red first** (`attempts_test.go`): replace `TestConcurrentJoinDiscardInterrupts`. At `recorded`, start a second client that runs `--attempt` on the same reference in a goroutine. It must still be waiting when the first command sends, and must run only after the first one ends. Don't call the second client in the same goroutine: it would wait for itself.
- In `executeWriteMode`, call `lockAttempt(a.Ref, true)` right after `newReference`, and defer the unlock. Then run `prepareSecret` or `recordIntent`.
- Remove the `readAttempt` block that followed the old lock. Nothing can change the record any more.
- *Added 2026-12-22:* PR #286 (D114) added a sentence to the enrolment section of `surfaces.md` that names agent-bus#283 as open. This subtask closes that gap for ordinary keyed writes, so remove that sentence and correct "Two cases stay open". Leave the freeze row D114 as it is: it records its own date. `surfaces.md` is outside `owned_files`.
- The order is attempt lock, then store lock. Nothing may take an attempt lock while it holds the store lock. Leave the seat and hosted paths alone: they release their lock on purpose.

### T013 Confirm a saved record before sending it again (AD-3)

- **Red first** (`durable_unix_test.go`, outside `owned_files`): one table, `--attempt` and `seat start` with a saved attempt. The attempts-folder flush fails: `unsafe_location` (`attempts`), 0 requests, record kept.
- Add one helper that reads a saved attempt and flushes the attempts folder. Use it in `seatWrite` and in `replay`, under the attempt lock. In `replay`, flush only after the discard branch, and before anything is sent.
- Passive readers (the enrolment scan, handover and hosted maintenance) keep using `readAttempt`.

The call in `replay` is an expected edit in `recovery.go`, which WP04 owns.

### T014 Offer an attempt only while its record exists (AD-9)

- **Red first** (`durable_unix_test.go`): a first-join acknowledgement deletes its record, then the store save fails. It must return `ok` with no attempt, the session must be saved, and a later sweep must drop only the copy.
- Add the one new seam: a package variable for the save in `withBearersLockedThen` (in `bearers.go`, outside `owned_files`), so that a test can make it fail.
- In `finish`, when `settle` fails after an `ok` reply, check the record with `os.Lstat`. If it is absent (`ErrNotExist`), return the command's own result, and still cache the policy. In every other case return `outcome_unknown` with the attempt, as today.
- `settle` keeps its order: delete the record, confirm, drop the entry (C-001). Change `TestAttemptUnlinkSyncsBeforeDroppingSecret` to settle without a discard, so that it still guards FR-013.

### T015 Verify

```sh
gofmt -l internal && go vet ./internal/cli/ && go test ./internal/cli/
go test -race -run 'Concurrent|Attempt|Join|Seat' ./internal/cli/
GOOS=windows go vet ./internal/cli/
```

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

Every write command uses this path, and a lock taken twice in one process hangs. If a test hangs, print the goroutine stacks and find the second lock; don't lengthen the time limit.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. Look for any path that takes a second attempt lock while holding the first, and for any reply that names a deleted record.
