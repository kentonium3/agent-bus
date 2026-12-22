---
work_package_id: WP04
title: Safe discard and enrolment recovery
dependencies:
- WP03
requirement_refs:
- FR-012
- FR-014
- FR-016
- C-001
- C-005
- C-006
- NFR-002
- NFR-003
- NFR-004
planning_base_branch: fix/client-durability
merge_target_branch: fix/client-durability
branch_strategy: Planning artifacts for this mission were generated on fix/client-durability. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/client-durability unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-client-durability-01MADP9R
base_commit: 8b52c94577c1d10ec0fb4f759cb316e3d92d5a20
created_at: '2026-12-22T04:20:33.196170+00:00'
subtasks:
- T016
- T017
- T018
- T019
- T020
- T021
- T022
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
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/enroll_recover.go
- internal/cli/enroll_recover_test.go
- internal/cli/help.go
- internal/cli/help_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP04 – Safe discard and enrolment recovery

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Make a discard safe and repeatable at every step, and settle an enrolment recovery under one lock.

**Independent test**: `go test ./...` passes, and every discard failure can be finished with the same command.

Read first, in `kitty-specs/client-durability-01MADP9R/`: AD-10 and AD-12 in `plan.md`, the discard table in `data-model.md`, and R-6 and R-10 in `research.md`.

## Branch Strategy

- Merge target: `fix/client-durability`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP04 --agent claude --mission client-durability-01MADP9R`
- Dependencies: WP03. Don't start until the lead has said that PR #281 is on `main` and the mission branch has been brought up to date with it.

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

### T016 Discard in four steps (AD-10)

- **Red first** (`durable_unix_test.go`, outside `owned_files`), one table through the public `--discard`: fail each step in turn, then run the same command again. Check the record, the pending entry and the reply against the table in `data-model.md`. Add the discard row to the WP02 flush table.
- **Red first**: restart from each of the two store images that a power loss can leave after an unconfirmed renewal. With an unmarked record, recovery still works. With a marked record, the store must already hold the new credential.
- Write one routine in `recovery.go`, called while the attempt lock is held: confirm the store, save the record as `discarded` (with `writeRecord`), drop the pending entry unless AD-10 keeps it, delete the record. It reports whether the record was marked. If only the last confirmation fails, it succeeds.
- Use it for `--discard` in `replay`. `settle` then no longer needs its `discard` parameter.

### T017 Never send a marked record

- **Red first** (`recovery_test.go`): `--attempt` on a marked record sends 0 requests, finishes the clean-up and answers as for an unknown attempt (`usage_invalid`).
- In `replay`, handle the marked state after the tool-binding and operation checks, and before anything else. Rotation gets the empty reply that it gets for a missing record, and changes nothing. The enrolment and handover scans already skip the state, so leave them.

### T018 Keep the only entry of a waiting join

- **Red first** (`recovery_test.go`): poll a waiting join, lose the reply, discard the poll, then acknowledge the same intent. The acknowledgement must work.
- **Red first**: discard a scoped choice whose reply was lost. Its menu entry stays, and the scoped entry goes.
- The entry stays only if it has an intent and nothing else holds its credential. Something else is another entry with an intent and the same credential, or the conversation's stored session. A copy without an intent, such as an acknowledgement's, doesn't count.
- Leave `dropCancelledJoin` alone: its defect is filed separately.

### T019 Use the same routine for a recovered join

- **Red first** (`recovery_test.go`), one table: marking the record fails, and the store clean-up fails. Each returns the older receipt unchanged, including `unchanged` and `replayed`, and the next join sends a new hash.
- In `finish` (in `attempts.go`, outside `owned_files`), when `recoveredJoin` is set, call the discard routine instead of `settle`, and return the older receipt whatever it reports. If the record couldn't be marked, write one line to `run.stderr` with the `--attempt <ref> --discard` command. Never offer the plain `--attempt`.
- In `prepareSecret` (in `secrets.go`, outside `owned_files`), skip a join candidate whose credential equals the conversation's stored session credential.

### T020 Settle enrolment under one lock (AD-12)

*Corrected 2026-12-22: PR #286 (7796d25c, D114) already takes the lock, reads the record again, checks the owner and settles under that lock. Don't split `replay` again, and don't change D114's rules.*

- **Red first** (`enroll_recover_test.go`): while enrolment waits for the lock, another caller marks the record `discarded` and stops before deleting it. Enrolment must send nothing for it and stop with `busy` and the same `enroll advance` command, as D114 says for a settled record.
- In `replayThen`, the T017 check for a marked record returns `errAttemptGone` to a caller that passed a step.
- Check that the tests of PR #286 still pass unchanged. If one has to change, stop and report it.

### T021 Say in the help what a discard gives up

- **Red first** (`help_test.go`): the help of `identity issue`, `identity register`, `identity renew`, `session join` and `governance acknowledge` has the warning. `message read --help` doesn't.
- In `help.go`, print it after the options, for those five commands only:
  "--discard gives up the attempt named by --attempt and sends nothing. If the bus already accepted the request, this can delete the only copy of the new credential. To try to recover it, run --attempt without --discard first."
- Leave the option list as it is.

### T022 Run everything and record the results

```sh
gofmt -l . && go vet ./... && go test ./...
GOOS=windows go vet ./...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/hygiene
```

List in the hand-off what ran here and what only CI can show: the Windows open-file tests and macOS.

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

This package handles the only copy of a credential. If a case isn't in the plan or the discard table, stop and report it.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. At each step, assume a failure and then a power loss. No discarded write may be sent, and no credential may be lost except the one that the discard gives up on purpose.

**Two reviewers, by lead ruling**: Codex `gpt-6.2-astra` and reviewer-renata on Opus. Both briefs must list these five findings from the last plan review, and ask for a verdict on each fix, with the test that proves it:

1. A marked record must not supply its credential to a later join, even if its entry is still in the store.
2. A discard keeps an entry only if it has an intent and nothing else holds its credential. It must not pin an outdated menu id, and must not end a waiting join.
3. `dropCancelledJoin` can delete a newer join's entry. This is agent-bus issue 285 and out of scope. Check only that this package doesn't make it worse.
4. No entry that a live record still needs is removed because its credential is already installed. A new join skips an installed credential.
5. A recovered join returns the older receipt and never offers to send the refused request again, also when its clean-up fails.

Also check that the contract and the help both say what a discard gives up.
