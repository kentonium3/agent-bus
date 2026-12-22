---
work_package_id: WP02
title: Find an unfinished acknowledgement
dependencies: []
requirement_refs:
- FR-004
- FR-006
- C-002
planning_base_branch: feat/attach-adopt-race
merge_target_branch: feat/attach-adopt-race
branch_strategy: Planning artifacts for this mission were generated on feat/attach-adopt-race. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-adopt-race unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-adopt-race-01MADDFZ
base_commit: 6095bd0d785eb636237d54fc31a8a04775c2b267
created_at: '2026-12-22T03:28:54.074772+00:00'
subtasks:
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/unfinished_ack.go
- internal/cli/unfinished_ack_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/platform/lock.go
- internal/platform/lock_unix.go
- internal/platform/lock_windows.go
- internal/platform/lock_test.go
- internal/cli/enroll_recover.go
- internal/cli/enroll_recover_test.go
- internal/cli/unfinished_ack.go
- internal/cli/unfinished_ack_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Find an unfinished acknowledgement

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

One function that finds the unfinished acknowledgement for a conversation and intent, and one probe that says whether any process is working on it. `enroll advance` recovery must not change.

## Context

Read `plan.md` sections 1 and 2, `data-model.md`, and research R1 and R2.

- `enrollRecover` in `internal/cli/enroll_recover.go` already scans the journal and picks the newest match. It changed recently (see #270, freeze row D114). Its rules on when to delete a record are a security property: leave them exactly as they are.
- Every process that works on an attempt holds its lock from before the send until after the settle.

## Rules for this work package

- `spec.md`, `plan.md`, `data-model.md` and `contracts/wake-wait.md` are ruled. Don't redesign. If one is wrong or can't be built, stop and report it.
- Lean: no new flag, no new dependency, no machinery for rare cases beyond what the plan names.
- Test first. Show each new test failing for the intended reason before the change, and quote that failure in your report. Tests marked "guard" pass before and after.
- Order tests by events, not sleeps. No real sleep longer than 1 second (NFR-005).
- Stay within `owned_files`. The only out-of-map edits allowed are the ones named here; give each a one-line reason in the commit body.
- Size caps in `internal/buildgate/gates_test.go` are measured. Run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note. Don't golf code to fit.
- Don't edit `kitty-specs/` or `.kittify/`.
- Never put a bearer, nonce or proof in output, logs, test failure messages or your report.
- A live bus runs on this host. Never run the installed `agent-bus`, contact a live bus, or open real credential files. Tests use temporary fixtures.
- Judge a test run by its exit code and every package line in a full log, never by truncated output.

Out-of-map edit allowed: the `platform` and `cli` rows in `internal/buildgate/gates_test.go`.

## Subtasks

### T006: `LockHeld` in `internal/platform`

`LockHeld(path string) (bool, error)`:

- tries a shared, non-blocking lock on an existing file and releases it at once;
- **never creates the file**, even if it is removed while the probe runs. `lock` opens through `openLockFile`, which creates a missing file, so checking first and then calling `LockWithin` is not enough. Open with `openExistingLock` and lock that handle, in both `lock_unix.go` and `lock_windows.go`. A missing file means "not held" and no error;
- returns true only for contention. Any other failure is an error, never "not held".

An error on this path must reach users with the file role `attempts`, as `lockAttempt` reports it. The path helper on its own reports the directory name, `attempt-locks`, which the status schema rejects. Translate it where the lookup calls the probe.

Tests: held by another process (use the child-process pattern in the existing lock tests), held through another handle in this process, free, missing file and it is still missing afterwards, and an unsafe file gives an error. It must work on Windows, where the existing file is opened with share flags.

### T007: The shared scan

Move the scan loop out of `enrollRecover` into one function in `unfinished_ack.go` that takes a filter and returns the newest match. Keep these behaviours:

- a record that disappears between listing and reading is skipped;
- an unreadable record is an error, never "none";
- the filter runs inside the scan, so a newer record for another intent can't hide the right one;
- newest means `created_at`, then reference.

`enrollRecover` passes its current conditions as the filter, including the earlier-session check from D111. This is a move with no behaviour change: its existing tests must pass unmodified. Commit it on its own.

### T008: The two lookups

**Newest match, for `attach`.** An exported method on `Local`, for example `UnfinishedAcknowledgement(conversation, origin, intent string)`. It matches when all of these hold:

- operation is `governance.acknowledge`, and state is neither `settled` nor `discarded`;
- the conversation, the bus origin and `body.intent` match.

It returns the reference, the creation time, whether the attempt lock is held (T006), and the exact replay command, `agent-bus governance acknowledge --attempt <ref>`. Build the command the way `withAttempt` does, so the two can't drift. No match is a clear "none", separate from an error. It returns no record body, bearer or nonce.

**One exact record, for `wake status`.** The same checks and the same result for a given attempt reference, without scanning. The wait file names a record, and a newer record for the same intent must not stand in for it. Share the checks between the two. The result must carry the intent, so the caller can match it to a pending join.

Don't filter on `scope.session`: it is empty on every acknowledgement of a join, so it can't identify a first join. The caller checks that no session is saved.

Tests: a match; another operation with everything else equal; another conversation; another intent; another origin; both an old and a new intent on disk, where the older one is the right one; two matches of different ages; two with the same creation time, where the reference decides; the exact lookup returning the older of two matches; settled and discarded; corrupt record; the record vanishing between the listing and the read, forced in process; lock held and free; and the function writes nothing.

## Test commands

```sh
go test ./internal/platform/ ./internal/cli/ ./internal/buildgate/ -count=1
go test ./internal/cli/ -run 'EnrollRecover|Unfinished' -race -count=20
go test ./internal/platform/ -run 'LockHeld' -race -count=20
go vet ./... && GOOS=windows go vet ./internal/platform/ ./internal/cli/ && gofmt -l internal
```

## Definition of Done

- [ ] `enrollRecover`'s existing tests pass unmodified after the move.
- [ ] The probe never creates a file and never reports an error as "free".
- [ ] Removing any one filter condition makes a test fail.

## Risks

- Changing when a recovery record is deleted. Any diff in that part of `enrollRecover` is a defect here.

## Reviewer guidance

The lead requires these four points first in every review (plan, "Review brief"):

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

For this package: compare the moved scan line by line with the old one, and confirm that the delete rule, its lock and its replay call are untouched. Point 1 depends on the intent filter being exact.

## Branch Strategy

Planning ran on `kitty/mission-attach-adopt-race-01MADDFZ`. Completed changes merge into `feat/attach-adopt-race`. Each lane gets one worktree, allocated from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP02 --agent claude --mission attach-adopt-race-01MADDFZ`
