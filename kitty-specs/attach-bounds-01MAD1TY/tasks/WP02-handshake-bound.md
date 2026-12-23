---
work_package_id: WP02
title: Bound the provider handshake wait
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- NFR-001
- NFR-004
- NFR-005
- C-001
- C-002
- SC-001
planning_base_branch: feat/attach-bounds
merge_target_branch: feat/attach-bounds
branch_strategy: Planning artifacts for this mission were generated on feat/attach-bounds. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-bounds unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-bounds-01MAD1TY
base_commit: d5aa4581f5dd235c8b4373dcb710b75a512b1586
created_at: '2026-12-21T20:33:06.217215+00:00'
subtasks:
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/attach_bound_test.go
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/wake/attach.go
- internal/wake/attach_bound_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Bound the provider handshake wait

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Objective

`agent-bus attach` waits at most 60 seconds, from when it holds the conversation lock, for `notifications/initialized`. When the bound passes it writes one `handshake_timeout` line to stderr, makes no bus request, exits 2 and frees the conversation (agent-bus#241).

## Context

Read `plan.md` IC-01, `contracts/attach-cli-delta.md` step 6, and spec FR-001 to FR-004 with the first dated Addition. WP01 has added `contract.CodeHandshakeTimeout` and the contract text.

Today, in `internal/wake/attach.go` (`attachWithTiming`):
- `holdConversation` takes the lock, and `defer release()` frees it on return.
- One worker selects on `peer.ready` or `ctx.Done()`. A provider that never sends `initialized` leaves it waiting for ever, holding the lock.
- `exitOnce` settles the exit. `peer.read` calls `exit(0)` on a stdin close.
- After the result, attach closes stdin if the reader is still in `Read`, waits for the workers, and gives the writer one second.

## Rules for this work package

- The spec (with its two dated Additions), plan and `contracts/attach-cli-delta.md` are ruled. Don't redesign; if one is wrong or unworkable, stop and report it.
- Lean (C-004): no new flags, no retries inside the writer, no machinery for rare cases.
- Test first: show each new test failing for the right reason before the fix, and quote that failure in your report.
- Stay within `owned_files`. The out-of-map edits named below are allowed; give each a one-line rationale in the commit body.
- `internal/buildgate/gates_test.go` budgets are measured, not guessed: run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note naming this mission and the delta. Don't golf code to fit.
- Don't edit anything under `kitty-specs/` or `.kittify/`.
- Never print a channel handle or a launch challenge in output, logs, test failure messages or your report.
- Out-of-map edit allowed: the `wake` budget row in `internal/buildgate/gates_test.go`.

## Subtasks

### T006: The bound

1. Add `const handshakeBoundSeconds = 60`, with a comment that it is fixed by the contract and is not a setting (C-001).
2. Start a timer for `handshakeBoundSeconds*second` immediately after the lock is held, before the reader and writer start. Stop it on return.
3. Add a third case to the worker's select, on the timer:
   - Check `peer.ready` first without blocking. If the handshake has completed, run the supervisor exactly as the ready case does. Go's `select` picks at random when both are ready, so this check is what makes a completed handshake win. Share the code rather than copying the block.
   - Otherwise, inside `exitOnce.Do`: write the stderr line, cancel, and send 2. Writing inside `exitOnce` means a stdin close that already won exits 0 and prints nothing.
4. The line is `agent-bus: handshake_timeout: <message> Next: <next step>`, built from the catalogue. `reportTerminal` already builds this shape, so extract a small helper that both use. **Don't** call `reportTerminal`: it sends a channel notification, which can't be sent before the handshake.
5. Make no bus request on this path (C-002).

### T007: In-process tests (`attach_bound_test.go`)

Use `startBus`, `startPeer` and a scaled second (about 10 ms makes the bound 600 ms). Name them so that `-run Bound` selects them.

- **Initialize answered, never initialized.** Send `initialize`, read the reply, send nothing more. Expect exit 2, exactly one stderr line with the exact text, stdout holding only the initialize reply, and no bus request (compare `f.snapshot()` lengths). Elapsed time is at least the bound and within a tolerance that is safe on slow CI runners.
- **Nothing sent at all.** The same result with empty stdout.
- **Prompt handshake (positive control, FR-004).** The same fixture with `initialized` sent inside the bound: attach outlives the bound, serves as normal, and exits 0 when stdin closes.
- **Stdin closed before the bound.** Exit 0 and empty stderr.
- **Boundary orderings.** Both are ready when the worker looks: a completed handshake beats an expired timer, and a stdin close that settled first leaves no diagnostic. Make these deterministic, not timing races. If that needs the arbitration in a small function that a test can call directly, extract it. Don't add a public seam.

### T008: Real-process test with a held stdin pipe

`stdin.Close()` on the return path has no bound of its own, and it behaves differently for a real inherited pipe than for the in-process pipe. Prove that the process exits and the lock is freed.

- Start attach as a child process whose stdin is a real OS pipe that the parent holds open and never closes. Use the re-exec pattern already in the tests (see the child-process hold test near `internal/cli/attach_hold_test.go:167`), with a scaled second passed through a test-only environment variable read in the test binary, never in production code.
- Expect exit 2 within the bound plus a safe tolerance, while the parent still holds the pipe open.
- Immediately afterwards, take the conversation with `HoldConversation(conversation, 0)` and expect success. As the control, the same call during the child's wait returns `conversation_held`.
- The test must run on Linux, macOS and Windows; don't skip Windows. If the close blocks on any platform, move it off the return path (close in a goroutine that attach doesn't wait for) and say so in the report. If you can't run Windows locally, at least `GOOS=windows go vet ./internal/wake/`, and say that Windows is left to CI.

## Test commands

```sh
go test ./internal/wake/ -run Bound -count=5 -race
go test ./internal/wake/ ./internal/cli/ ./internal/buildgate/ -count=1
go vet ./... && gofmt -l internal cmd
```

## Definition of Done

- [ ] Both stall cases exit 2 at the bound, with the exact line and no bus request.
- [ ] The positive control and the stdin-close case behave as today.
- [ ] The held-pipe child test passes, and the lock is free straight after exit.
- [ ] Each test finishes in under 10 seconds.
- [ ] The existing wake tests pass unmodified.

## Risks

- Flaky timing on loaded runners: assert a firm lower bound and a generous upper one.
- Deadlock: `reportTerminal` runs inside `exitOnce` today; keep the new path as simple as that one.

## Reviewer guidance

Check that the diagnostic can only print when the timeout wins, that a completed handshake always beats the timer, that the timer starts after the lock and not after `initialize`, that nothing on this path touches the bus client, and that the child test really holds the pipe open.

## Branch Strategy

Planning ran on `kitty/mission-attach-bounds-01MAD1TY`. Completed changes merge into `feat/attach-bounds`. The execution workspace comes from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP02 --agent codex --mission attach-bounds-01MAD1TY`
