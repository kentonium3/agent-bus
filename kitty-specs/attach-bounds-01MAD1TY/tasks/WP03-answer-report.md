---
work_package_id: WP03
title: Report what happened to a channel answer
dependencies:
- WP01
- WP02
requirement_refs:
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- FR-011
- NFR-002
- NFR-003
- NFR-004
- NFR-005
- C-004
- C-006
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/attach-bounds
merge_target_branch: feat/attach-bounds
branch_strategy: Planning artifacts for this mission were generated on feat/attach-bounds. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-bounds unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-bounds-01MAD1TY
base_commit: 5dacecbd4175d27cc091d01ce1d4cde0b257fe35
created_at: '2026-12-21T20:52:35.395361+00:00'
subtasks:
- T009
- T010
- T011
- T012
- T013
- T014
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/answer.go
- internal/wake/answer_test.go
- internal/cli/answer_test.go
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/wake/answer.go
- internal/wake/answer_test.go
- internal/wake/confirm.go
- internal/wake/confirm_test.go
- internal/wake/supervisor.go
- internal/wake/fakes_test.go
- internal/wake/launch_attach_test.go
- internal/cli/secrets.go
- internal/cli/answer_test.go
- internal/cli/agent_instructions_test.go
- internal/install/skills/agent-bus/claude.md
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Report what happened to a channel answer

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Objective

`agent-bus attach --conversation C --channel-nonce N` reports whether its answer was accepted, already confirmed, stale or not consumed, within 3 seconds (agent-bus#234). The installed skill tells the seat to act on that report.

## Context

Read `plan.md` IC-02 and IC-04 (with the sequence diagram), `data-model.md` ("Channel answer files" and "Listener states"), `contracts/attach-cli-delta.md` step 3, and `research.md` R-8 and R-9. WP01 has added the codes and the contract text.

Today:
- `attachWithTiming` calls `local.WriteNonce` and exits 0 in silence.
- `internal/cli/secrets.go`: `WriteNonce` and `TakeNonce` go through `nonceCandidate`, under `<C>.nonce.lock`. `governance acknowledge` calls `WriteNonce` from two places in the same file.
- `internal/wake/supervisor.go`: `check` calls `TakeNonce`, then `s.confirm.answer(candidate)`. It runs once when the session goes live, and then every `second/4`.

## Rules for this work package

- The spec (with its two dated Additions), plan and `contracts/attach-cli-delta.md` are ruled. Don't redesign; if one is wrong or unworkable, stop and report it.
- Lean (C-004): no new flags, no retries inside the writer, no machinery for rare cases.
- Test first: show each new test failing for the right reason before the fix, and quote that failure in your report.
- Stay within `owned_files`. The out-of-map edits named below are allowed; give each a one-line rationale in the commit body.
- `internal/buildgate/gates_test.go` budgets are measured, not guessed: run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note naming this mission and the delta. Don't golf code to fit.
- Don't edit anything under `kitty-specs/` or `.kittify/`.
- Never print a channel handle or a launch challenge in output, logs, test failure messages or your report.
- Out-of-map edits allowed: the `--channel-nonce` branch in `internal/wake/attach.go` (a call into `answer.go`, a few lines), the `wake` and `cli` budget rows in `internal/buildgate/gates_test.go`, and any existing test that calls `TakeNonce`, if its signature must change.

## The write order (named review item, lead ruling)

Every answer writer, holding `<C>.nonce.lock`, does this in this order:

1. **Remove** the old `<C>.submission`. If that fails, stop with the local-state error and change nothing else.
2. **Write** `<C>.nonce`.
3. **Publish** its own new id in `<C>.submission`. `governance acknowledge` stops after step 2.

A writer that dies at any point therefore never leaves its answer beside another writer's id. The wrong order would tell one command "accepted" for another command's answer. A test must cover a failure after each step.

## Subtasks

### T009: Local state (`internal/cli/secrets.go`)

- **Files**, all 0600, through the existing owner-only helpers, in the `channel` state directory: `<C>.nonce` (format unchanged), `<C>.submission` (the id and a newline) and `<C>.<id>.receipt` (one word and a newline: `accepted`, `stale` or `already_confirmed`).
- **The id** comes from `GenerateSecret`. It is random and never derived from the handle.
- **`WriteNonce`** (governance): step 1, then step 2. Its callers don't change.
- **Submit** (new; attach): steps 1 to 3 with a deadline. Use `platform.LockWithin` with the time left.
- **Take and compare** (new; the listener): in one lock scope, take the nonce and the submission id, call a comparison function passed in, and write the receipt if there was an id. Remove the nonce before the submission. A malformed or unreadable submission counts as no id. A failed receipt write must not undo or hide the comparison: return an error for the listener to log, and keep the confirmation.
- **Read receipt** (new; attach): under the lock, read and delete the receipt for its own id. A malformed receipt reads as absent.
- **Withdraw** (new; attach): in one lock scope, check for the receipt once more, then remove `<C>.submission` only if it still holds its own id. Leave `<C>.nonce`.
- **Negative waits.** `LockWithin` with a negative timeout blocks for ever, so clamp the time left to zero every time.
- Close every file handle before a replace or a delete (Windows).
- If production code no longer calls `TakeNonce`, remove it and move its tests to the new method. Leave no dead exported function.

### T010: The listener (`confirm.go`, `supervisor.go`)

- `channelConfirmation.answer` returns the outcome. Its rules don't change: already confirmed gives `already_confirmed`; equality gives `accepted`; anything else, including no outstanding handle, gives `stale`. Update the comment.
- `check` uses the take-and-compare method. Everything after it (readiness, the single prompt) stays as it is.
- The listener never reads a receipt.
- Diagnostics keep today's fixed text style and contain no candidate, handle or challenge.

### T011: The writer (`internal/wake/answer.go`)

- One deadline from command entry: 2 seconds, scaled by `second`. Poll every `second/8`. The whole command returns within 3 seconds, including when the lock is held by someone else.
- Submit, poll, then withdraw at the deadline. If the last lock isn't free, return not consumed at once.
- Results:

  | Receipt | Exit | stderr |
  |---|---|---|
  | `accepted` | 0 | nothing |
  | `already_confirmed` | 0 | `agent-bus: this wake channel is already confirmed; nothing to do.` |
  | `stale` | 2 | `agent-bus: channel_answer_stale: <message> Next: <next step>` |
  | none | 2 | `agent-bus: channel_answer_not_consumed: <message> Next: agent-bus wake status --conversation <the real conversation>` |

- stdout is always empty. Build the text from the catalogue with WP02's helper, and fill the `<conversation>` placeholder with the real conversation.
- Argument errors and local-state errors stay as they are today and come before any wait.

### T012: Existing tests that expect silence

- `runCandidate` (`internal/wake/fakes_test.go:606`) requires exit 0 and no output for every answer. Give it the expected outcome: exit code and exact stderr.
- `TestWrongNonce` and `TestConfirmedListenerIgnoresLaterAnswers`: state the expected outcome for each answer. Keep every assertion about candidate removal, prompt count and readiness.
- `TestCandidateCommand` has no listener: it now expects not consumed, and still checks the nonce file's mode and contents.
- `echo` in `internal/wake/launch_attach_test.go`: the first answer is silent, the replay gives the already-confirmed note.
- `internal/wake/attach_hold_test.go` calls `runCandidate` with no listener (out-of-map, one line).

### T013: New tests

**Write order (named item).** For attach and for governance, make each step fail in turn and check that an earlier submission never gets a receipt for the later answer:
- the removal fails: the nonce is unchanged;
- the writer stops after the removal;
- the writer stops after the nonce write: the listener takes the answer and publishes no receipt at all.

**Interleavings**
- A second writer submits after the first writer's receipt is published but not yet read: the first still reads its own.
- Two writers submit the identical correct handle: each gets only its own result, `accepted` then `already_confirmed`.
- Governance acknowledges between a submission and the take: the submitter gets not consumed.
- An answer that was not consumed is accepted later, when a listener goes live after a delayed rejoin, and no receipt is left behind.
- The lock is held past the deadline: the command still returns within 3 scaled seconds.

**Backlog (SC-003).** Several old answers each report stale, then the current one reports accepted, with one prompt in total.

**Security (NFR-003, named property)**
- Submit the raw launch challenge as an answer. It appears in no writer output, listener stderr or receipt.
- The submission and receipt files are owner-only and contain nothing derived from the handle.
- A planted receipt that says `accepted` starts no readiness and confirms nothing.
- Failure messages must not print the secret; follow the existing `t.Fatal` style.

Each test finishes in under 10 seconds and runs on all three platforms.

### T014: Skill text, then the full run

- `internal/install/skills/agent-bus/claude.md:14`: replace the "Allow a few seconds … check wake status … answer the newest prompt once more" text. The new text says: answer only the newest prompt, at once, with the command it gives, and skip older prompts; then follow what the command reports. Exit 0 means the channel is confirmed, with or without the "already confirmed" note. On exit 2, run the next step it prints. For `channel_answer_stale`, answer a different, newer prompt if one is visible; otherwise stop and report it to your lead, or to the operator if you have no lead. Never answer the same prompt again.
- Change the phrases and the comment in `TestAgentInstructionClaudeAnswersOnlyNewestConfirmPrompt` in the same commit. Regenerate any installed-skill golden file or digest that a test names.
- Run the vectors:

```sh
go test ./internal/wake/ -run 'Answer|Nonce|Confirm|Candidate' -count=3 -race
go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
GOOS=windows go vet ./internal/wake/ ./internal/cli/
```

  Then run the slice-1 vector gate as `quickstart.md` shows. All three new vectors and `attach-wrong-nonce` must pass. If your sandbox can't run it, say so; the orchestrator will.

## Addition (2026-12-21, from the WP01 review)

The WP01 review approved the contract with notes. Fold these in here, first, before the code. Out-of-map edits allowed for this: `docs/design/slice-1-contracts/{surfaces.md,freeze.md,vectors/cli-attach.json}` and the pins under `internal/contracttest/gates/testdata/`.

1. **`surfaces.md` step 3.** Add, briefly:
   - The channel lock is `<C>.nonce.lock`. The submission and receipt files are in the same directory as `<C>.nonce` and are owner-only.
   - Which listener state gives which receipt: equality with the outstanding nonce gives `accepted`; an already confirmed process gives `already_confirmed` for any answer; anything else, including no outstanding nonce, gives `stale`.
   - Only `<C>.nonce` holds a nonce, and the submission id is not derived from it.
   - The subject of "waits up to 2 seconds" is `attach --channel-nonce`, and the 2 seconds run from command entry.
2. **`freeze.md` D106.** Start the row with "2026-12-21, attach-bounds:", as D100 to D103 do.
3. **Vector `attach-answer-stale`.** Add a `wait` of 3 seconds between the stale answer and `server_stop`. Without it, a listener that wrongly starts readiness could pass, because its first report races the stop.
4. Regenerate the freeze-row and slice-4b pins, run `contract-test validate`, and check that only those rows and hashes moved.

## Addition (2026-12-21, orchestrator: more call sites)

`runCandidate` is also called from `internal/wake/{attach,timers,supervisor,notify}_test.go`, which T012 missed. Out-of-map edits are allowed there, and in any other existing test, but only to state the expected outcome of an answer or to follow a changed local-state method. Give every call its real expected outcome, with no silent default, and keep all other assertions.

## Definition of Done

- [ ] The four outcomes match the table exactly, within 3 seconds.
- [ ] The write order is implemented as named, with a test for a failure after each step.
- [ ] No handle or challenge appears in any output, log or new file.
- [ ] The comparison rules (D93, D102) are unchanged.
- [ ] The skill text and its phrase test change together.
- [ ] The commands above pass, and the vector gate result is reported honestly.

## Risks

- A receipt credited to the wrong command. The write order and the per-id receipt prevent it; the tests must prove it.
- A test that passes only because of timing. Prefer driving the local-state methods directly for interleavings.

## Reviewer guidance

- **Named item 1: the write order.** Remove the old id, write the answer, publish the new id, all under the lock, for attach and governance. Check the code, and check that a test fails if two steps are swapped.
- **Named item 2: NFR-003.** No handle or launch challenge on stdout, stderr, in logs or in the new files; a planted receipt confirms nothing.
- **Named item 3: Directive 6.** The CLI decides and reports; the seat only judges whether a different, newer prompt is visible.
- Check that the listener's behaviour after the comparison is unchanged, and that every wait is clamped at zero.

## Branch Strategy

Planning ran on `kitty/mission-attach-bounds-01MAD1TY`. Completed changes merge into `feat/attach-bounds`. The execution workspace comes from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP03 --agent codex --mission attach-bounds-01MAD1TY`
