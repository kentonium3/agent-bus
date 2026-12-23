---
work_package_id: WP04
title: Recover from every record and follow the current join
dependencies:
- WP03
requirement_refs:
- FR-001
- FR-005
- FR-008
- FR-011
- FR-012
- NFR-004
- C-003
- C-006
planning_base_branch: feat/keep-join-recovery
merge_target_branch: feat/keep-join-recovery
branch_strategy: Planning artifacts for this mission were generated on feat/keep-join-recovery. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/keep-join-recovery unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-keep-join-recovery-01MAEFH1
base_commit: ef786b6b19f6cc0968d52509779d99dee6417a57
created_at: '2026-12-22T13:34:30.884344+00:00'
subtasks:
- T018
- T019
- T020
- T021
- T022
history:
- at: '2026-12-22T09:55:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/enroll.go
- internal/cli/enroll_recover.go
- internal/cli/enroll_recover_test.go
- internal/cli/join.go
- internal/cli/join_test.go
- internal/api/enroll_recover_acceptance_test.go
- internal/api/enroll_join_acceptance_test.go
- internal/api/enroll_advance_acceptance_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP04 – Recover from every record and follow the current join

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

`enroll advance` recovers the session from whichever record created it, and continues with the join that is current on the bus.

**Independent test**: The three losses in R-3 of `research.md` recover with one `enroll advance`, against the real server code.

Read first, in `kitty-specs/keep-join-recovery-01MAEFH1/`: AD-7, AD-8 and AD-10 in `plan.md`, and R-3 to R-6 in `research.md`.

**#260**: build without it (lead ruling `m-ij161lrf768wlrzw4nc8upil2b`). It moves the same journal scan into a function `newestAttempt(keep func(attemptRecord) bool)` in a new file. `main` is merged after consolidate, and the two are joined there. Don't take code from that branch.

## Branch Strategy

- Planning base and merge target: `feat/keep-join-recovery`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP04 --agent claude --mission keep-join-recovery-01MAEFH1`
- Dependencies: WP03.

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

### T018 Keep the record when a replay is refused

- **Red first** (`internal/api`, real server code): hold the original acknowledgement, let `enroll advance` get a refusal, then release the original. One more `enroll advance` saves the session. Rows: refused for approval, with the same digest afterwards; refused for a conflict, with the instructions changed and changed back.
- Remove the settlement from `enrollRecover`. `choice_required` and `state_conflict` keep the record, unless WP02's rule in `finish` removed it. The run goes on to the pending-join step.
- Every other reply still ends the run with it (D114).
- **Keep the way out after a cancelled credential** *(added 2026-12-22, from WP02's last check)*. Red first: an acknowledgement is lost and its join expires, a rejoin with a lost reply reuses the credential, and that join is cancelled. Today `enroll advance` gets out only because it settles the refused record. Without that, every command is refused, and the discard is refused too.
  - Fix: a `session.join` refusal that names a cancelled join without `choices` shows that the sent credential is dead. Then an unfinished acknowledgement of a first join goes too, if its copy holds that credential and was in the store before the request: the record first, under its lock, like the others. This is in `dropCancelledJoin` in `secrets.go` and in `join_over.go` (outside `owned_files`, expected).
  - Check in the server code that a credential which a session uses never gets this refusal.
  - In D117, replace the known limit about this sequence with the rule, and regenerate the pin.
  - In the same D117 edit, correct the known limit about a saved session of an older join, so that it names the cause *(lead ruling 2026-12-22, `m-d4ir6lcisl10ohk3g2i2cod8b5`)*: a retired session that is still saved for the conversation blocks the recovery of a newer join, `session leave` doesn't clear it, and the discard of the newer record is then allowed (agent-bus#305).
  - The row proves that `session join` and `enroll advance` both get out. If the fix takes more than a few lines, stop and report.

### T019 Replay every record of one join (AD-7)

- **Red first**: two records of one join, and the older one created the session. One `enroll advance` saves it.
- **Red first**: a record of an older join and one of a newer join. The older one is never replayed.
- Move the journal scan in `enroll_recover.go` into a function that returns every record that a `keep` function accepts, newest first: the latest `created_at`, then the greater reference. Its error rules stay: a record that can't be read is an error, and one that is gone between listing and reading is skipped.
- Take the join of the newest record, and replay that join's records, newest first, through `replayThen`. Read the list again after each replay, and never try a reference twice.
- A record that is gone when its lock is free gives `busy`, as today, unless this run removed it. Keep that bookkeeping in `enrollRecover`, not in `replayThen`.

### T020 Follow the current join (AD-8, agent-bus#298)

- **Red first** (`internal/api`), one table: a rejoin whose reply was lost, a role choice whose reply was lost, and a join in the workspace step. One `enroll advance` reaches the right boundary.
- On the same fixture, two rows must stay refused with the first refusal: the current join was made with another credential, and the join was replaced between the refusal and the check. **Every row compares the number of joins on the server and the state of the other client's join before and after.**
- Read the store again. If an entry names the current join, poll that. Otherwise poll the current join with the credential of the polled entry.
- Add an internal option on the shared join writer that names the entry, like `attach-intent`. It isn't a user option. The candidate selection stays in `prepareSecret` in `secrets.go` (outside `owned_files`).
- In the workspace step, add `choice: use_approved_clone` to the same request.
- On `ok`, the entry gets the intent from the reply. A poll attempt that ends must not leave an extra entry.
- Once per run, within the limit of 5 requests.

### T021 Clean up when the session is live (AD-10)

- **Red first**, one case with two halves: with a live session, a leftover acknowledgement of another join and an unanswered `session.join` with its entry are removed. With a lapsed session, nothing is removed.
- In `enrollSession`, read the store before `wake.status`. After `ok` with this session's own row, call WP02's function. Do nothing when nothing is left.

### T022 Verify enrolment

```sh
gofmt -l . && go vet ./... && GOOS=windows go vet ./... && go test ./...
```

Count the requests of one run for: no record, one record, two records, and a followed join. Record the numbers in the hand-off and compare them with NFR-004.

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

A join of another client must never be continued, replaced or cancelled. The same check must work in every open state.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. If Codex stops on its safety filter or its usage limit, reviewer-renata on Opus reviews instead, and the review record says so.

**Two reviewers**: Codex and reviewer-renata on Opus. Check these by name:

1. Every request of AD-8 names the join in `from_intent`.
2. The intent that is saved comes from the reply.
3. The clean-up for a live session runs only after `wake.status` returned `ok` with this session's own row.
4. The run stays within 5 requests and within NFR-004.
5. D114's other rules are unchanged.
