---
work_package_id: WP02
title: The hold and the refusal (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-007
- NFR-001
- NFR-002
- NFR-004
planning_base_branch: feat/single-attach-per-conversation
merge_target_branch: feat/single-attach-per-conversation
branch_strategy: Planning artifacts for this mission were generated on feat/single-attach-per-conversation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/single-attach-per-conversation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-single-attach-per-conversation-01M9ZE2C
base_commit: c1efcb4e832ac2d8838c2686657f7258b0b3677b
created_at: '2026-12-16T13:19:53.938672+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
phase: Phase 2 - The guard
history:
- at: '2026-12-16T12:54:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/attach_hold
create_intent:
- internal/cli/attach_hold.go
- internal/cli/attach_hold_test.go
- internal/wake/attach_hold_test.go
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- internal/cli/attach_hold.go
- internal/cli/attach_hold_test.go
- internal/wake/attach.go
- internal/wake/attach_hold_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – The hold and the refusal

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

`agent-bus attach` holds an exclusive OS lock for its conversation for its whole life:
- **Second attach:** a second attach for the same conversation and client profile waits up to 10 s, then refuses `conversation_held`. It writes one stderr line, exits 2, never answers MCP `initialize`, and makes no bus request.
- **Release:** a crash, kill or reboot releases the lock.
- **Restarts:** a restart whose old listener is exiting succeeds.

Read first: `plan.md` (Design 1-7 and IC-02, including the post-plan corrections F-1 and F-3), `data-model.md`, and `contracts/conversation-held.md`.

## Branch Strategy

- Planning/base branch: `feat/single-attach-per-conversation`. Final merge target: `feat/single-attach-per-conversation`, then a PR into `main`.
- The worktree comes from the computed lane in `lanes.json`.
- Implement with: `spec-kitty agent action implement WP02 --agent claude --mission single-attach-per-conversation-01M9ZE2C`

## Subtasks

### T007 `(*Local).HoldConversation(conversation string, wait time.Duration) (release func() error, err error)`
- New file `internal/cli/attach_hold.go`.
- Path: `l.stateFile("attach", conversation, ".lock", true)`. This validates the conversation reference, creates `<state>/attach/` owner-only, and checks the path.
- Run `checkProvisioningPath(path, "attach", false)` as `nonceCandidate` does for its `.lock`.
- `platform.LockWithin(path, false, wait)`:
  - `errors.Is(err, platform.ErrLockTimeout)` → `contract.Refuse(contract.CodeConversationHeld)`;
  - any other error → `unsafeLocation("attach")`.
- Return the platform release closure unchanged.
- Export a constant `AttachHoldWait = 10 * time.Second` (NFR-002).

### T008 attach takes and keeps the hold
- In `internal/wake/attach.go` `attachWithTiming`:
  - Call `local.HoldConversation(conversation, wait)` after `cli.DefaultLocal()` and after the one-shot `candidate` (channel-nonce) branch, which must **not** take the hold. Call it **before** creating `ctx`, the peer, and the reader and writer goroutines.
  - On `conversation_held`, write exactly one line, `agent-bus: conversation_held: conversation <C> is already held by another live session on this machine; close the duplicate session, or restart the seat`, and return 2.
  - On other errors, log the code as today and return 2.
  - On success, `defer release()` (post-plan F-1: never discard the closure).
- Plumb the wait through `attachWithTiming`, defaulting to `cli.AttachHoldWait`, so tests can shorten it (for example by adding a field to `AttachTiming`). Keep the production path at 10 s.
- `hosted attach` is untouched (a finite command).

### T009 [P] Helper tests (`internal/cli/attach_hold_test.go`), table-driven, portable
- The state dir is missing, so the hold creates it and acquires.
- The directory is not owner-only (or is a symlink where checks forbid it): refused `unsafe_location`.
- The lock file is unsafe: refused `unsafe_location`.
- Held by another opener: `conversation_held` after the (shortened) wait.
- The holder releases during the wait: acquired.
- The hold survives `runtime.GC()` twice while the release closure is kept (F-1).
- An invalid conversation ref: refused, with no file created.
- Reuse the existing platform lock tests; don't re-test `flock` mechanics.

### T010 [P] Subprocess tests (`internal/wake/attach_hold_test.go`)
- Use the test binary re-exec pattern already used in this package or in `internal/platform/lock_test.go`.
- **Duplicate refused:** start a holder attach subprocess with a temp profile (XDG vars) and the fake server the wake tests already use. Start a second attach with the same profile, and assert exit 2, empty stdout, and exactly one stderr line starting with `agent-bus: conversation_held: conversation <C>`. The holder is still running afterwards.
- **Crash release:** kill the holder (`Process.Kill`, which is SIGKILL or TerminateProcess), then a new attach acquires within the wait.
- **Overlap restart:** close the holder's stdin while a new attach is already waiting. The new one acquires (FR-004).
- **One-shot nonce:** `attach --conversation C --channel-nonce N` succeeds while a holder is live, and exits 0.
- All of these must run on the linux, macos and windows CI jobs. No build tags that exclude Windows; use `os/exec` and `Process.Kill`.

### T011 Suites, vectorgate and budget
- gofmt, `go vet ./...`, `go test -count=1 ./...`.
- `contractclock` and hostedintegration as CI runs them.
- vectorgate `--logical-time --select all-ci --require-zero-gaps`: all green, including `attach-duplicate-refused`. The existing `attach-restart*` vectors stay green unchanged (SC-003).
- Size gate: measure the `cli` and `wake` deltas. Raise the budget in `internal/buildgate/gates_test.go` by the measured amounts only, with a note in the same commit.

## Definition of Done
- FR-001 to FR-004 and FR-007 are demonstrated by tests that fail before and pass after (red first). The vector is green.
- No change in behaviour when the conversation is free.

## Risks
- Taking the hold after the reader starts would let a refused attach answer `initialize`, which must not happen.
- The Windows `LockFileEx` lock is mandatory per byte range. The lock file holds no data, and nothing reads it.

## Reviewer guidance
- The release closure is kept and deferred.
- The hold is taken before any goroutine or bus call.
- The nonce path is exempt.
- The tests run on every OS.
