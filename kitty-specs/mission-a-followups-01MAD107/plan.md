# Implementation Plan: Mission A follow-ups

**Branch**: `kitty/mission-mission-a-followups-01MAD107` (merge target `feat/mission-a-followups`, then a PR into `main`) | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/mission-a-followups-01MAD107/spec.md`

## Summary

**Amended 2026-12-21** (m-z034cd3iyiuf79fvqgpumhjeag): fix (2) is withdrawn; see the spec's Amendments. Fixes (1) and (3) stay.

Three small fixes. (1) agent-bus#247: when `attach` replays a saved `awaiting_acknowledgement` receipt, it continues into its ordinary refresh and rejoin instead of printing the saved digest and exiting 2. (2) agent-bus#248: the fixed `acknowledgement_stale` text names the full `session status` command. (3) agent-bus#246: the `wake-notify-no-cache` vector gets a wider timing margin through its own numbers.

Engineering alignment (lead, 2026-12-21): m-y6ms5w5y9qpddn1pys8d8nnpds confirms items 2 and 3 and the row numbers; m-a3qrkf5b0k15govxf6j6o92ueq rules option A for item 1, under the freeze row, with an end-to-end test through attach first.

## Technical Context

**Language/Version**: Go 1.27.4 (the `go` line in go.mod)
**Primary Dependencies**: standard library only; no dependency is added, upgraded or removed
**Storage**: no store or local file format change; the bearer store's pending entry is read and promoted exactly as today
**Testing**: `go test ./internal/wake/`, `./internal/contract/`, `./internal/cli/`, `./internal/contracttest/...`, `./internal/buildgate`; `contract-test validate` on slices 1, 4, 4a, 5 and 6; the slice-1 and slice-4a vector gates with a `-tags contractclock` binary; one `go test ./...` before each WP is called verified
**Target Platform**: Linux, macOS and Windows clients
**Project Type**: single Go module (`cmd/`, `internal/`, `docs/design/`)
**Performance Goals**: none beyond NFR-001 and NFR-002
**Constraints**: C-001 to C-007 in the spec
**Scale/Scope**: a net reduction in `internal/wake/supervisor.go`; one fixed string and its copies; three numbers in one vector; two contract paragraphs in slice 1 and one in slice 4a; one freeze row

## Charter Check

| Principle | Check | Result |
|---|---|---|
| P1 Deterministic core | A mechanical step (restart after a saved wait) moves from the agent into the listener. | Pass |
| P2 Contracts first | Contract text, row and code land in the same mission; vectors and schemas change with the string. | Pass |
| P3 One writer per state | Unchanged. | Pass |
| P4 Explicit state machines | No new state. One transition changes: saved wait → ordinary rejoin, instead of saved wait → exit. | Pass |
| P5 Idempotent | The replay settles the saved attempt once, so the continuation cannot replay it again. The rejoin reuses the pending credential. | Pass |
| P6 Honest results | The acknowledgement stays stale and the ordinary reminder says so. | Pass |
| P7 Nothing hidden | Stale scopes stay visible through `session status`. | Pass |
| P8 Small surfaces | One special case is removed; nothing is added. | Pass |
| Review and lean rules | C-006, C-007. | Pass |

## Design

### D-1 A replayed saved wait continues (FR-001 to FR-004)

`resumeContinuity` (`internal/wake/supervisor.go`) has a branch for `reply.Replayed && state == awaiting_acknowledgement` that notifies, prints and exits. Replace it: the replay has already settled the saved attempt and kept the pending bearer, so report "no usable reply" to the caller.

- **Startup caller** (after `AttachRecover`): an empty reply already falls through to the ordinary refresh; the refresh answers `session_expired`, and the main loop rejoins with the pending bearer. This is the sequence a manual restart performs today.
- **Loop caller** (after `AttachRejoin`): an empty reply must start one more ordinary rejoin. It must not reach the `session.ID == ""` check, which would return an empty code: the supervisor would stop while attach stayed alive holding the conversation lock. The continuation is bounded, because a settled receipt cannot be replayed a second time. A genuine `session_expired` from the rejoin must keep its present handling and must never loop.
- The validity check stays: a saved wait that fails `validContinuityWait` is still `response_invalid`.
- The live wait path, `continuityWait` and `continuityCommand` stay for bus replies that are not replays (FR-004).

Contract text to amend: slice-1 `surfaces.md`, the paragraph after "A fresh continuity rejoin on expiry" (about line 1083) and wake step 4 (about line 2047); slice-4a `surfaces.md`, "Continuity acknowledgement stays CLI-only in 4a" (about line 229).

### D-2 The warning text (withdrawn)

**Withdrawn 2026-12-21** by the lead's ruling m-z034cd3iyiuf79fvqgpumhjeag: agent-bus#248 moves to the "D6 foundations" mission. Nothing in this section is built here.

New text: `Some of your instructions changed. Run agent-bus session status --project <project> --conversation <conversation> to see which to inspect and acknowledge.`

It is one constant in the embedded catalogue. The copies are classified in [occurrence_map.yaml](occurrence_map.yaml) and counted in research R-02. `applyFrozenSeatLifecycle` in the frozen-fields gate carries the text for the frozen vector it covers and changes with it.

Clients compare each warning's text with their own copy (`internal/cli/client.go`, `acceptReply`), so a client and a bus from different builds reject each other's stale-session reads as `response_invalid`. That is the existing same-release rule (contract-standard, `response_invalid`). The build installed on Office4 today, `0.1.0-cutover.20261216-81e669b3e384`, does not contain this warning at all, so the old text has not been deployed there. The PR body states the rule for rollout.

### D-3 The wake vector (FR-008, FR-009)

`wake-notify-no-cache` in slice 4a: scripted `wake.status` failures 4 → 7, step 6 stays at 4 s, step 8 goes from 8 s to 14 s. With a 2 s heartbeat:

| | Hint after send, usual | With one extra read before the send | Assertion at | Smallest margin |
|---|---|---|---|---|
| Today (4 failures) | 6 s | 4 s | 4 s | 2 s, or 0 s |
| New (7 failures) | 12 s | 10 s | 4 s | 8 s, or 6 s |

The latest scheduled hint is 14 s after the send, when no failure was used up before it; the positive assertion runs at 18 s. The vector takes 6 s longer. Measured in research R-03.

### D-4 One freeze row (FR-007)

One row after the last row on `main`, taking the next free number when the PR opens (D104, or D105 if agent-bus PR #243 has merged). It records the resume rule (amends D97 and D100's saved-receipt wording where they state it) and the vector's numbers. (The D99 text left with agent-bus#248 on 2026-12-21.) Regenerate the freeze-row pin with `-update-freeze-rows`, and review the diff: only the rows and files this mission changed may move.

## Test plan (each fails before, passes after)

| Requirement | Test | Before |
|---|---|---|
| FR-001, FR-002, SC-001 | **First test in WP01**: `TestAttachPolicyWait/startup_replay` rewritten end to end through attach. The saved receipt carries an outdated digest. One attach process replays it once, refreshes, rejoins with the same pending bearer and completes a refresh of the original session with the promoted bearer **before** the test closes stdin. No `governance.acknowledge` request, no exit, and the saved digest appears in no notification, diagnostic or request. | exits 2 |
| FR-001 (loop caller) | A replayed saved wait returned by the rejoin after expiry continues to one more rejoin and completes a live refresh before stdin closes. | exits 2 |
| FR-003 | After the resume, the fixture serves a pending delivery that may wake, preferences with wake on, and the stale scope in `session.status`, as `poller_test.go` does. The reminder appears on that delivery. The server side is already pinned by `TestContinuityResumesOnStaleAcknowledgement` and `TestRejoinWithRestoredDigest`. | ratchet |
| FR-004 | `TestAttachPolicyWait/expiry` passes unchanged. New case: saved digest A, then a live wait with digest B. Only B appears. | ratchet |
| Edge: no spin | A genuine `session_expired` from the rejoin ends attach as today, after the same number of requests. | ratchet |
| FR-008, SC-003 | The scheduled margin in D-3, and the final file run as is and with +4 s. `notify_test.go` already pins suppression on every failed read. | margin 0 to 2 s |

`TestSavedReceiptStalledNotice` pins a notice that no longer exists. It is replaced by the loop-caller test.

## Implementation Concern Map

| Concern | Files | Requirements |
|---|---|---|
| IC-01 Saved wait resumes | `internal/wake/supervisor.go`, `internal/wake/policy_wait_test.go`, `internal/wake/attach_terminal_test.go`, slice-1 `surfaces.md`, slice-4a `surfaces.md` | FR-001 to FR-004 |
| IC-02 Vector and row | slice-4a `vectors/wake-notify.json`; slice-1 `freeze.md`; the freeze-row pin | FR-007 to FR-009 |

IC-02 follows IC-01, because the row describes both and the pins cover files IC-01 edits.

## Directive 6: who decides what

Kent's direction of 2026-12-21, relayed by the lead (m-0qmnlez1saks0afd2b5hhgah9n): the bus owns every step that can be checked mechanically; an agent calls a command and interprets the result.

| Flow | Bus or listener decides | Agent does | Agent cost (estimate) |
|---|---|---|---|
| Saved wait at startup | that the receipt is a saved wait, that it is settled, and that the next step is refresh and rejoin | nothing. Today the agent runs a command and someone restarts the listener | 0 |
| Stale scopes | that an acknowledgement is stale, which scopes, and the exact inspect command for each (`stale_acknowledgements`, and the wake reminder) | runs the command | about 100 tokens a scope |
| Stale warning | when it appears, and its text | **fills in its own project and conversation** (gap 1) | about 100 tokens |
| Inspect, then acknowledge | the current digest and scope, in the inspect reply | judgment: reads the instructions and decides to acknowledge. Mechanical: **builds the acknowledge command from the digest and scope** (gap 2) | the length of the instructions, plus about 150 tokens |
| Wake vector | all of it; numbers only | nothing | 0 |

**Two steps still lean on the agent. Both exist today, and this mission changes neither.**

1. The warning is fixed catalogue text, so the agent substitutes two values that its stored session already holds. The CLI's text output could print the filled-in command without a contract change. A field in the JSON output would need one.
2. The inspect reply gives the digest and scope but not the finished acknowledge command. On a program reminder, leaving out `--scope` acknowledges the project instead and leaves the program stale. The bus refuses a wrong digest, so the cost is a retry.

The lead has routed both to the "D6 foundations" mission (m-9wif13xr3wnpa9s72bewoctbiq, m-z034cd3iyiuf79fvqgpumhjeag). No skill or instruction text grows here.

## Risks

- **A retry loop** if the loop caller treats a genuine expiry as a settled wait. Handled by D-1's rule and the no-spin test.
- **agent-bus PR #243** edits `freeze.md`, pins and vectors too. Whoever merges second regenerates pins and takes the next row number.
- (Withdrawn with agent-bus#248.) **Raw JSON shows `\u003cproject\u003e`** for the placeholders, because the encoder escapes angle brackets. Existing output with placeholders already does this. Not changed here.

## Project Structure

```
kitty-specs/mission-a-followups-01MAD107/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── occurrence_map.yaml
├── checklists/requirements.md
├── decisions/
└── tasks.md            # created by /spec-kitty.tasks
```
