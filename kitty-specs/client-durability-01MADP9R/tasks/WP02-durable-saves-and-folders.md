---
work_package_id: WP02
title: Durable saves and protected folders
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-010
- FR-017
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- C-002
- C-003
planning_base_branch: fix/client-durability
merge_target_branch: fix/client-durability
branch_strategy: Planning artifacts for this mission were generated on fix/client-durability. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/client-durability unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-client-durability-01MADP9R
base_commit: d73e286076d4eb88c73f4558cc72129309188413
created_at: '2026-12-22T02:41:47.839162+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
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
- internal/cli/secrets.go
- internal/cli/bearers.go
- internal/cli/secrets_test.go
- internal/cli/durable_unix_test.go
- internal/cli/durable_windows_test.go
- internal/cli/renew_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP02 – Durable saves and protected folders

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Save the secret file and the proofs durably, accept a credential already in place only after a flush, and refuse the client's own folders for `--secret-out`.

**Independent test**: `go test ./internal/cli/` passes, and each new test failed before its fix.

Read first, in `kitty-specs/client-durability-01MADP9R/`: AD-1, AD-2 and AD-4 to AD-8 in `plan.md`, its test budget, and R-3 and R-4 in `research.md`.

## Branch Strategy

- Merge target: `fix/client-durability`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP02 --agent claude --mission client-durability-01MADP9R`
- Dependencies: WP01. Don't start until the lead has said that PR #281 is on `main` and the mission branch has been brought up to date with it.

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

### T006 Save the secret file and the proofs durably (AD-1)

- **Red first (Windows only)**: add two rows to `durableSaves` in `durable_windows_test.go`: a real issuance, and `retainAcknowledgement`. Each has an existing destination that is held open. The save must fail, the old contents and the secret must stay recoverable, and the wait must end within 3 seconds. These can't run here, so say so in the hand-off. The Windows CI job proves them.
- `promote` (`identity.issue`): use `platform.WriteAtomicStrict` for the secret file.
- Add `Local.savePredecessor(ref, value string) error`. It saves with `WriteAtomicStrict` and returns `unsafeLocation("attempts")` on failure. Use it for the three proof writes: register and renew in `prepareSecret`, and `retainAcknowledgement`.
- Leave the nonce file on `WriteAtomic` (C-006).

### T007 Flush before accepting an unchanged store (AD-2)

- **Red first** (`durable_unix_test.go`): stop at `promoted`, then make the config-folder flush fail through `syncAttemptDirectory`, and recover. Rows: base renewal, session renewal, registration, joined session, and first-join acknowledgement (arm the failure after the reply). Each keeps its record while the flush fails, then succeeds. Keep the pending list otherwise empty, or a sweep writes the store and hides the defect. Add one case for `InstallOperator`. WP04 adds the discard row.
- In `withBearersLockedThen`, when the callback returns no error and no change, call `syncAttemptDirectory(l.configDir)`. A failure returns `unsafeLocation("bearer_store")`. A callback error returns as it does today, without a flush.
- Check each caller in R-3 for what a new error does. A recovery must keep its record.

### T008 Retire a candidate only when its record is confirmed gone (AD-4)

- **Red first** (`durable_unix_test.go`): one table with both callers, `AdoptJoinCandidate` and `prepareSecret`. The record is absent and the attempts-folder flush fails: the old candidate stays.
- Add `Local.attemptGone(ref string) bool`: true only if the record is absent (`ErrNotExist`) or its state is `discarded`, and `syncAttemptDirectory` on the attempts folder succeeds. A record that can't be read isn't gone. `sweepPending` already does this inline; make it use the helper too.

### T009 Keep a pending renewal when registering again (AD-5)

- **Red first** (`renew_test.go`): a session renewal loses its reply, the base is registered again, and then the renewal is recovered with `--attempt`. Before the fix the new credential is gone.
- In `promote` (`identity.register`, when it replaces a base), delete only `session` entries with a non-nil `ConversationRef`. A renewal's entry has none. This is a lead ruling, so don't widen it.

### T010 Refuse the client's own folders (AD-6, AD-7, AD-8)

- **Red first** (`secrets_test.go`), one table through the real `identity issue`: `bearers.json`; an attempt record; a new file in each folder; a link to a subfolder with a missing part below it; another letter case, skipped where the file system is case-sensitive; and an outside path that must still work. Each refusal sends 0 requests and changes no client file. Validate the replies, before sending and on recovery, against the `identity.issue` schema.
- **Red first**: the folder becomes a link into the config folder after the attempt is recorded. `--attempt` refuses, sends nothing and keeps the attempt, and `--discard` still works.
- Add `Local.checkSecretOutput(path string) error`. First compare the file's folder with the config and state folders, then call `checkProvisioningPath(path, "output_file", false)`. Compare with `os.Stat` and `os.SameFile` along two chains of parents: the path as given, and the deepest existing folder with links resolved. Skip missing parts. Compare a client folder that doesn't exist yet by its cleaned path. Treat any other error as a refusal.
- Return the `data` that AD-7 describes, with the choices that fit the call. Leave `path` out if it is over 4096 characters. Don't write custom next-step text, because the envelope schema fixes it.
- Call it in three places: in `executeWriteMode` before `newReference`, for `identity.issue` only; in `replay` after the discard branch and before anything is sent; and in `promote` just before the save. A recovery refusal carries the attempt and its command.

`executeWriteMode` and `replay` are in files that later packages own. Those two calls are expected edits outside `owned_files`: name them in the hand-off.

### T011 Verify

```sh
gofmt -l internal && go vet ./internal/cli/ && go test ./internal/cli/ ./internal/contract/ ./internal/platform/
GOOS=windows go vet ./internal/cli/
```

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

The flush in T007 is on a path that every store access uses, so a new error can reach any caller. On Windows `syncAttemptDirectory` is a function that does nothing, so tests that replace it must be in the Unix-only file.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. No accepted credential skips a save or a flush. No refusal, reply or test log contains a secret or its hash. The folder check runs before anything is sent on both the first run and recovery.
