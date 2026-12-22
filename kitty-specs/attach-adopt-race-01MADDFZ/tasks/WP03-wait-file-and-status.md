---
work_package_id: WP03
title: Wait file and local wake status
dependencies:
- WP01
- WP02
requirement_refs:
- FR-008
- FR-009
- NFR-004
- C-002
- C-003
- C-004
planning_base_branch: feat/attach-adopt-race
merge_target_branch: feat/attach-adopt-race
branch_strategy: Planning artifacts for this mission were generated on feat/attach-adopt-race. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-adopt-race unless the human explicitly redirects the landing branch.
subtasks:
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/attach_wait.go
- internal/cli/attach_wait_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/attach_wait.go
- internal/cli/attach_wait_test.go
- internal/cli/client.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Wait file and local wake status

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

A small owner-only file records a wait, and `agent-bus wake status --conversation C` reports it. A wait that has ended is never reported.

## Context

Read `plan.md` section 3 ("Wait file life") and section 4, `data-model.md` and `contracts/wake-wait.md`. WP01 added the code and schemas. WP02 added the lookup and `LockHeld`. WP04 will write the file from `attach`; nothing writes it yet.

Today, `wake status --conversation C` refuses with `credential_missing` when the conversation has no saved session. That refusal is made locally, in the `callUnkeyed` path of `internal/cli/client.go`, before anything is sent.

## Settled by WP01 and WP02 (added 2026-12-22)

- The lookups are `(*cli.Local).UnfinishedAcknowledgement(conversation, origin, intent)` (newest match) and `(*cli.Local).UnfinishedAcknowledgementAttempt(ref, conversation, origin)` (one exact record; compare its `Intent` yourself). Both return `UnfinishedAck{Attempt, Intent, Created, LockHeld, Command}`, found, and an error. `LockHeld` false means the record was read as unfinished both before and after the probe.
- The newest-match lookup can refuse with `busy` when records keep finishing under it. That means "look again", never "no record" and never the end of the wait.
- **Changed (lead, 2026-12-22, reply to m-zq9trttjixg0ilcvc9cjw7j30q):** a `saving` answer carries `agent-bus wake status --conversation <C>` as its next command, never null. This replaces every earlier line that says `saving` has no command. `needs_action` keeps the replay command. If the wait file changes at all during the second check of `wake status`, the answer is `saving`.
- A malformed wait file is `record_corrupt` with `data.role` `attach`; an unsafe one is `unsafe_location` with the same role.
- The second between the two lock checks is real elapsed time. The contract harness runs with a logical clock that doesn't advance by itself, so don't measure it with the clock used for deadlines.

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

Out-of-map edit allowed: the `cli` row in `internal/buildgate/gates_test.go`.

## Subtasks

### T009: The file

In `attach_wait.go`, add functions on `Local` to read, write and delete `attach/<C>.wait`, through `stateFile("attach", conversation, ".wait", ...)`.

- Write atomically, owner-only, with the existing platform helpers. **Before the writer exists**, write a test that validates the bytes it puts on disk against WP01's published schema (P2). WP05 repeats this on the file a running `attach` wrote.
- Read strictly against the schema shape. The conversation in the file must match its name. The file has six fields; `intent` names the join the wait and its deadline belong to. A wrong shape is `record_corrupt`; an unsafe path or mode is `unsafe_location`. Neither may be read as "no wait".
- The decision between `saving` and `needs_action` is one shared function (P4, plan section 3), used here and by `attach` in WP04. It takes a series of observations, each a record reference, whether its lock is held, and when. It answers `needs_action` only after two free observations **of the same record** at least 1 second apart. A held lock or a different record restarts the count. Export it with the file functions.
- Missing is "no wait". Deleting a missing file is not an error.

### T010: The status answer

Only when `wake.status` was asked for with a conversation, the profile is configured, and the request fails because this conversation has no saved session. A missing or unreadable configuration keeps its own refusal. Every other command keeps `credential_missing`.

Report the wait only if **all** of these hold:

1. the conversation's attach lock is held (`LockHeld`), and the wait file exists with `waiting` true;
2. the deadline has not passed;
3. **the exact record named in the file** is still unfinished, for this conversation, and has the file's intent and this profile's bus origin. Use WP02's exact lookup, not the newest match;
4. this profile's credential store has a pending join for the same conversation and that record's intent. Look at every pending entry: `ReadConversation` returns only one intent. This keeps out another profile that shares the state directory.

If any fails, return today's `credential_missing`. A read error is returned as itself.

If the attempt lock is held, answer `saving`. If it is free, wait 1 second, then **repeat every condition**, reading the file again. Answer `needs_action` only if they all still hold and the shared function says so. If the lock is now held, or the file now names a different record, answer `saving`: the new record has been seen free only once. If a session was saved meanwhile, make the normal request. The wait must stop at once when the context is cancelled, and tests need a way to shorten it that adds no flag or environment variable.

### T011: Rendering

The refusal carries the `data` and `next_step.command` in `contracts/wake-wait.md`: the replay command for `needs_action`, null for `saving`. Validate the JSON for both states against the WP01 schema in a test. Check the human-readable output separately: its text, whether a command is shown, and the exit code. The renderer should already support this shape.

### T012: Tests

Build the live wait by hand: hold the conversation lock, write the file, write the record and the pending join. Then change one thing at a time and expect today's `credential_missing`: no attach lock; `waiting` false; deadline passed; record gone; record settled; another origin; no pending join in this profile; a pending join for another intent. Each is paired with the live case on the same fixture (FR-009).

Also:

- change each of the conditions above **between the two checks**, not only before the first. A second check that repeats only the lock must fail a test;
- lock held; free twice; free then held; free, and a session saved between the checks, which must send the normal request;
- the record replaced between the checks: no command is given for the new one;
- two unfinished records for the same intent, with different lock states: the one named in the file decides;
- an unsafe attempt-lock path, with the refusal validated against the WP01 schema;
- a missing and an unreadable configuration, on an otherwise live wait: each keeps its own refusal;
- the context cancelled during the 1-second gap;
- corrupt and unsafe wait file; corrupt record;
- the file is owner-only on Unix;
- no request reaches the bus for any local answer;
- plant distinct bearer, nonce and proof values, and assert that none appears in the file, stdout or stderr (NFR-004).

## Test commands

```sh
go test ./internal/cli/ ./internal/buildgate/ -count=1
go test ./internal/cli/ -run 'AttachWait|WakeStatus' -race -count=20
go vet ./... && GOOS=windows go vet ./internal/cli/ && gofmt -l internal
```

## Definition of Done

- [ ] Both states match the contract exactly, with exit 2.
- [ ] Removing any one of the four conditions, from either check, makes a test fail.
- [ ] `wake status` with a saved session, by project, or as operator is unchanged.

## Risks

- Reporting a stale file as a live wait. The lock check and `waiting` are both needed: the lock proves an `attach` runs, and the field proves it is waiting.

## Reviewer guidance

The lead requires these four points first in every review (plan, "Review brief"):

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

For this package: point 2 depends on the file keeping its deadline, so check that no read path deletes or rewrites it. Then try to make `wake status` report a wait that has ended, belongs to another profile, or has expired.

## Branch Strategy

Planning ran on `kitty/mission-attach-adopt-race-01MADDFZ`. Completed changes merge into `feat/attach-adopt-race`. Each lane gets one worktree, allocated from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP03 --agent claude --mission attach-adopt-race-01MADDFZ`
