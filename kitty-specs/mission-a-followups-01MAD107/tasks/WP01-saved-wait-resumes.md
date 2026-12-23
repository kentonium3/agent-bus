---
work_package_id: WP01
title: A replayed saved wait resumes the session (IC-01)
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- SC-001
- C-001
- C-005
planning_base_branch: feat/mission-a-followups
merge_target_branch: feat/mission-a-followups
branch_strategy: Planning artifacts for this mission were generated on feat/mission-a-followups. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/mission-a-followups unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
phase: Phase 1 - Listener rule and contract
history:
- at: '2026-12-21T19:50:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/wake/supervisor.go
- internal/wake/policy_wait_test.go
- internal/wake/attach_terminal_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-4a-contracts/surfaces.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – A replayed saved wait resumes the session

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Fix agent-bus#247. When `agent-bus attach` replays a saved `awaiting_acknowledgement` receipt, it must continue into its ordinary refresh and rejoin. Today it notifies the seat with the saved digest, prints an acknowledge command that the bus refuses, and exits 2.

Read first, in `kitty-specs/mission-a-followups-01MAD107/`: `spec.md` (User Story 1), `plan.md` (D-1, Test plan), `data-model.md`, `research.md` R-01 and R-04.

## Why this is right

Since freeze row D97, a rejoin whose only difference is a stale acknowledgement resumes at once. A seat in this state has nothing to acknowledge first. Restarting attach by hand already completes the resume; this package makes attach do that itself.

## Security property (name it in your hand-off)

- S1. Resuming never records an acknowledgement. An acknowledged digest that differs from the current one stays stale.
- S2. The digest of a receipt saved before the listener started, or returned by the rejoin's recovery step, never reaches a notification, its metadata, a diagnostic or a request.

## Current code

`internal/wake/supervisor.go`:

- `run` calls `resumeContinuity` twice: at startup after `AttachRecover`, and in the main loop after `AttachRejoin`.
- `resumeContinuity` has a branch for `reply.Replayed && joined.Intent.State == "awaiting_acknowledgement"` that calls `continuityWait`, logs, and returns `acknowledgement_required`.
- By that point the CLI has settled the saved attempt and kept the pending bearer (`internal/cli/recovery.go` `replayRotation`; `internal/cli/secrets.go` `prepareSecret`). The next `AttachRejoin` is a fresh request with a new retry key and the same pending bearer.

### T001 End-to-end startup test (red first)

Rewrite `TestAttachPolicyWait/startup_replay` in `internal/wake/policy_wait_test.go` to the new rule.

1. The saved receipt carries digest A. The bus's current digest is B. Give the two distinct values.
2. Start **one** attach process. Do not run any acknowledge command.
3. Expect, in order: one replay of the saved join with its original key; one refresh with the old bearer, answered `session_expired`; one fresh join with a new key, the predecessor bearer and the same `bearer_sha256`, answered `joined`; then a refresh of the original session authenticated with the promoted bearer.
4. Assert that live refresh **before** closing stdin. A stranded listener stays alive while stdin is open, so exit 0 proves nothing.
5. Then serve a pending delivery that may wake, preferences with wake on, and `session.status` with a stale project scope, as `TestStaleWakeReminder` in `poller_test.go` does. The inbox read carries `acknowledgement_stale`. Expect the ordinary reminder on that delivery (FR-003).
6. Assert no `governance.acknowledge` request, and that digest A appears in no notification content or metadata, no diagnostic, and no request body after the replay.

Keep the `expiry` case of the same test unchanged; it pins the live wait (FR-004). If the shared body no longer fits both cases, split the test instead of adding branches.

Run it on the old code and keep the failure output.

### T002 Remaining tests

- **Loop caller.** Drive `supervisor.run` with `continuityTestClient`: the session expires, `rejoin` returns a replayed saved wait once, then a `joined` result. Expect a completed live refresh of the original session and exactly two rejoin calls.
- **Live wait after a saved one.** Saved digest A at startup, then the fresh rejoin answers a live (not replayed) wait with digest B. Expect the live notice and command with B only.
- **No spin.** `rejoin` returns a genuine `session_expired`. Expect the same end code and the same number of rejoin calls as on the old code. This is a ratchet: it passes before and after.
- Delete `TestSavedReceiptStalledNotice` in `attach_terminal_test.go`: the notice it bounds no longer exists. The loop-caller test takes its place. Keep the `continuityCommand` helper only if something still uses it.

### T003 The rule change

1. In `resumeContinuity`, replace the replayed-wait branch. After the reply passes `validContinuityWait` (otherwise `response_invalid`, as today through `continuityWait`), return an empty reply and an empty code: the receipt is settled and there is no usable reply. Comment why, citing D97 and the new row as "the mission-a-followups freeze row"; WP02 fills in the number.
2. **Startup caller**: an empty reply already falls through to the ordinary refresh. Change it only if a test shows it does not.
3. **Loop caller**: an empty reply with a live context means one more rejoin. Go round the loop again so that `AttachRejoin` runs. It must not reach the `session.ID == ""` check.
4. A genuine `session_expired` returned by the rejoin keeps its present handling. Distinguish the two by the empty reply, never by `session_expired`.
5. Remove what is now unused. The file should get shorter.

### T004 Contract paragraphs

Amend only the saved-receipt sentences, in the file's own register:

- slice-1 `surfaces.md`, "Attach also accepts a verified saved `awaiting_acknowledgement` continuity reply…" (about line 1083).
- slice-1 `surfaces.md`, wake step 4, "A saved `awaiting_acknowledgement` result with a null session…" (about line 2047).
- slice-4a `surfaces.md`, "When a saved `awaiting_acknowledgement` receipt is replayed…" (about line 229).

Each must say: attach settles the saved receipt, keeps the stored session and pending bearer, shows and sends nothing from it, and continues with the ordinary refresh and rejoin. A stale acknowledgement stays stale and gets the ordinary reminder. Leave the live-wait, approval and initial-enrolment sentences alone.

### T005 Verification

- `gofmt -l` clean; `go vet ./internal/wake`.
- `go test -count=1 ./internal/wake ./internal/membership ./internal/cli`.
- `go run ./cmd/contract-test validate` on slices 1 and 4a.
- `go test -count=1 ./internal/buildgate -run TestSizeGate`: the wake count must not rise.
- `go test ./...` once.
- The contract pin gate in `internal/contracttest/gates` fails here if it pins an edited `surfaces.md`. That is expected until WP02 regenerates the pins (T009). Report it; do not update pins in this package. Nothing else may fail.

## Definition of Done

- The startup and loop tests fail on the old code for the stated reason and pass now.
- S1 and S2 are asserted by tests.
- No other behaviour of attach changes.

## Risks for the reviewer

- An endless rejoin loop, or a supervisor that stops while attach stays alive.
- Launch-bound and seated sessions: `useCurrentChallenge`, `WithLaunch` and `WithSeatedReconnect` must behave as on a manual restart.
- Any path that still shows digest A.

## Working rules

- Work only in the checkout you are given. This mission uses the single-branch topology: both packages are built one after the other on the mission branch. Stay inside `owned_files`; record any small edit outside them with a one-line reason.
- Do not run any `spec-kitty` command, do not push, and do not change installs, services or bus configuration. The orchestrator records lanes and verdicts.
- Commit with plain `git commit` on the mission branch. Write the red evidence before the fix.
- Directive 6: the bus or the listener owns every step that can be checked mechanically. Do not add prose that asks an agent to infer state or pick a next step.
- Keep it small. All three issues are P3. Add no new abstraction, flag, code or field.
- Split slow test commands into independent parts and run those at the same time. Do not skip any.

## Branch Strategy

Planning happened on `kitty/mission-mission-a-followups-01MAD107`. `lanes.json` puts both packages in one lane on that branch, with no separate worktree. Completed work merges into `feat/mission-a-followups`, then a PR goes into `main`.
