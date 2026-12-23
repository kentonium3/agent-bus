---
work_package_id: WP02
title: Keep and remove records on facts
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-006
- FR-007
- FR-009
- FR-013
- NFR-002
- NFR-003
- C-002
- C-004
planning_base_branch: feat/keep-join-recovery
merge_target_branch: feat/keep-join-recovery
branch_strategy: Planning artifacts for this mission were generated on feat/keep-join-recovery. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/keep-join-recovery unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-keep-join-recovery-01MAEFH1
base_commit: 448348b6858321172d777563b0904b30bea9d1cb
created_at: '2026-12-22T10:12:10.151008+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
- T012
history:
- at: '2026-12-22T09:55:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/join_over.go
- internal/cli/join_over_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/join_over.go
- internal/cli/join_over_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP02 – Keep and remove records on facts

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Make the shared writer remove a record and its credential copy together, and only when the bus has shown that they are no longer needed.

**Independent test**: `go test ./internal/cli/` passes, and each new test failed before its fix.

Read first, in `kitty-specs/keep-join-recovery-01MAEFH1/`: AD-1 to AD-6, AD-9 and AD-10 in `plan.md`, the whole of `data-model.md`, and R-1 to R-4 in `research.md`.

## Branch Strategy

- Planning base and merge target: `feat/keep-join-recovery`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP02 --agent claude --mission keep-join-recovery-01MAEFH1`
- Dependencies: WP01.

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

### T006 Read the facts from a reply (AD-1, AD-2)

- **Red first** (`join_over_test.go`): one table that drives real commands. A fresh `ok` for a new join removes the older join's record, copy and entry. On the same fixture, each of these removes nothing:
  - a reply about an older join that arrives after the newer record was made;
  - `session join --attempt` that gets a saved reply;
  - a first send with a reused `--retry-key-file` that gets a saved reply;
  - an older cancelled join, named while a newer join is open.
- Write one function in `join_over.go`. It takes the reply and returns the join that is over, and the join that is open. An unknown state gives neither. `Reply.Replayed` decides freshness.
- Call it from `finish`, for `session.join`, `session.cancel` and an acknowledgement without a journal session.

### T007 Remove another command's record safely (AD-3)

- Write one function that removes the records of given first joins of a conversation. It considers only records whose copy is in `run.store`.
- For each one except the caller's own: try its attempt lock once with `platform.LockWithin` and a zero timeout. If it's busy, leave it. Under the lock, read the record again, check that it is still unfinished, and call `settle(ref, true)`.
- Remove the lock file the way `lockAttempt` does with `removeWhenEmpty`.
- **Test**: the busy-lock row in T009.

### T008 Recognize the record by itself (AD-4)

- **Red first** (`secrets_test.go`): a record whose join entry is gone is still recognized as a first join's. A record with a proof file, or with a marked entry, still isn't (D111).
- Change `acknowledgementOwner` in `enroll_recover.go` (outside `owned_files`; #260 doesn't change this function). A first join's record has no journal session, no proof file and its own copy, and no entry for its intent has a D111 mark.
- Don't add a field to the copy. `replayRotation`, `prepareSecret` and `promote` would misread it. `TestContinuityStandingAcknowledgement` must pass unchanged.

### T009 Clean up joins that are over (AD-5, AD-6)

- **Red first**: one table over cancel, expiry, a new join in the same role, and `AdoptJoinCandidate`. After each, a record has its copy or both are gone. Add one row where the record's lock is busy: both stay.
- `dropCancelledJoin` takes the fact from T006 instead of reading the reply again. Order: remove the records, then change the entries in one store change by today's rules. That change skips every copy whose record still exists.
- For `session.cancel`, find the conversation and the credential from the entry or the record that names the intent. If there is neither, clean up nothing.
- In `finish`: if a replayed acknowledgement is refused and the reply names its own join as over, settle it and return the refusal without an attempt. Every other refused replay keeps the record, as today.
- D116's rules for expired joins must not change. Its tests pass unchanged.

### T010 Remove a replaced entry (AD-9)

- **Red first**: after a fresh `ok` that names an open join, an entry with another intent goes if its record is gone, and stays if its record remains. A refusal removes no entry.
- Do it in the same store change that saves the join's own entry in `promote`. Use only entries that are in `run.store`.
- `AdoptJoinCandidate` stays as it is.

### T011 Clean up after a saved session (AD-10)

- **Red first**: two records of one join. When one recovers the session, the other record and its copy are gone, and a later join of the conversation uses a new credential.
- Write one function with two uses:
  - `finish`, after an acknowledgement of a join returns `ok`: the other records of the same join.
  - Everything left from first joins of the conversation: acknowledgements, unanswered `session.join` records and their entries. It takes the store that was read before the request, and checks under the store lock that the same session is still saved. WP04 calls it from `enrollSession`.
- Keep the order "save the session, then remove the record". #260 depends on it.

### T012 Verify the shared writer

```sh
gofmt -l . && go vet ./... && GOOS=windows go vet ./... && go test ./...
```

If the size cap for `cli` in `internal/buildgate/gates_test.go` is reached, set it to the measured number and add a short reason, like the entries before it.

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

A wrong or stale fact deletes the only way to recover a session. If a reply or a state isn't covered by AD-1, it gives no fact. If you find a case that the plan doesn't have, stop and report it.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. If Codex stops on its safety filter or its usage limit, reviewer-renata on Opus reviews instead, and the review record says so.

**Two reviewers**: Codex and reviewer-renata on Opus. Look for a reply that removes a record or an entry too early. Check these by name:

1. Freshness comes from the bus's `replayed` mark, not from the client's own replay flag.
2. A fact never touches something that wasn't in the store before the request.
3. No attempt lock is waited for while another is held, and none is taken inside the store lock.
4. A record never stays without its copy because of a clean-up, and a copy never goes while its record exists.
5. A refusal removes no join entry because of an "open" fact.
