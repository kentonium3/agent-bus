# Implementation Plan: Attach handshake bound and channel-answer report

**Branch**: `kitty/mission-attach-bounds-01MAD1TY` → lands on `feat/attach-bounds` → PR into `main` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/attach-bounds-01MAD1TY/spec.md`. Engineering alignment confirmed by the lead (DM-01MAD28TF4TY0J2W4HGQBNYFXH, m-n9sxjqvtrfoj7yarzpdakivxsd).

## Summary

Two fixes to `agent-bus attach`, both changing the frozen slice-1 wake contract.

- **Handshake bound (#241).** Attach waits at most 60 s, a fixed constant timed from when it holds the conversation lock, for the provider's `notifications/initialized`. When the bound passes it writes one stderr line with the new catalogue code `handshake_timeout` and exits 2. It makes no bus request, and the existing exit path releases the conversation lock (D92).
- **Answer report (#234).** Each `attach --channel-nonce N` run submits its answer with a random submission id. When the listener takes the answer it compares it and publishes a receipt for that id, all under one lock. The command waits up to 2 s for its own receipt, then reports:
  - accepted: exit 0, silent;
  - already confirmed: exit 0, with one fixed stderr note;
  - stale: new code `channel_answer_stale`, exit 2;
  - not consumed: new code `channel_answer_not_consumed`, exit 2.

One freeze row records both changes. It takes the next free D-number at PR time; D104 is taken by agent-bus#243.

## Technical Context

**Language/Version**: Go 1.27 (module `github.com/kentonium3/agent-bus`; Go 1.27.4 on the Mac)
**Primary Dependencies**: standard library only. Uses the existing `internal/platform` (owner-only files, file locks) and `internal/contract` (catalogue).
**Storage**: local client state under `$XDG_STATE_HOME/agent-bus/channel/`: the existing `<C>.nonce` answer file and its `.lock`, plus a new `<C>.submission` file and short-lived `<C>.<id>.receipt` files, all owner-only (0600). No store format change.
**Testing**: `go test ./...` with scaled attach seconds (the existing `attachWithTiming` seam); contract validation `go run ./cmd/contract-test validate docs/design/slice-1-contracts`; vector gate `go run ./internal/buildgate/vectorgate --logical-time … --select all-ci --require-zero-gaps docs/design/slice-1-contracts`; pin tests `TestFreezeRows`, `TestSlice4bContractPins`, `TestFrozenVectorIDs`, `TestCatalogueCodes`, `TestToolSchemaBundles`.
**Target Platform**: the agent-bus client binary on Linux, macOS and Windows (CI runs all three).
**Project Type**: single Go module (CLI plus server in one binary); this mission touches the client side only.
**Performance Goals**: handshake bound exits within 60–62 s; every `attach --channel-nonce` returns within 3 s (one deadline from command entry, covering lock waits, the 2 s receipt wait and file I/O).
**Constraints**: no server, HTTP route or store change; no new flags; lean (no machinery for rare cases); no handle or challenge text in any output.
**Scale/Scope**: about 4 Go files of product code, 3 new catalogue codes, 1 freeze row, 3 new vectors, skill text.

## Charter Check

*GATE: passed before Phase 0; re-checked after Phase 1 design: still passes, no new gaps.*

| Principle | Check | Result |
|---|---|---|
| P1 Deterministic core | The outcome, code, exit status and next step are decided in Go. The seat only runs the next step. Directive 6 split below. | Pass |
| P2 Contracts first | `surfaces.md` steps 3 and 6, the catalogue, the envelope enum and the freeze row change before the code (IC-03 first). Vectors pin the new codes. | Pass |
| P3 One writer per piece of state | The answer and submission files are written by answer writers and taken by the listener, all under the existing `.nonce.lock`. Each receipt has one writer (the listener) and one reader (the submission it names), which deletes it. | Pass |
| P6 Honest results | Exit 0 only for accepted and already-confirmed. Every other outcome has a catalogued code and a next step. Not-consumed claims only what is known: no comparison was reported within the bound. | Pass |
| P7 Nothing hidden | Both files are plain local state, inspectable. | Pass |
| P8 Small surfaces | No new flags or commands. | Pass |
| P15 Velocity over compatibility | `attach --channel-nonce` now exits 2 on a stale or unconsumed answer. The only caller in this repository, the harness `echoProviderNonce`, sends a matching answer to a live listener and still sees exit 0. | Pass |
| Review rule | Codex gpt-6.2-astra implements at high effort; Fable 5.2 reviews (Opus 5.5 fallback). Codex runs the post-plan review at top effort. The reviewers are a different vendor from the implementer. | Pass |
| Lean rule | No `--wait` flag, no separate overwrite-race outcome, no retry loop in the writer, no membership check on bound expiry. | Pass |
| Public-repo hygiene | Docs and tests use placeholders. The hygiene gate runs before every push. | Pass |

### Directive 6 split (Kent, 2026-12-21)

| Flow step | Owner | Classification |
|---|---|---|
| Start the handshake bound when attach holds the conversation lock | attach | Deterministic |
| Cancel the bound on `notifications/initialized` | attach | Deterministic |
| On expiry: stderr line `agent-bus: handshake_timeout: <message> Next: <next_step>`, exit 2, no bus request | attach | Deterministic |
| Decide what to do about a broken provider | operator | Judgment, guided by the catalogue next step |
| Compare an answer with the outstanding handle | listener | Deterministic (unchanged, D93/D102) |
| Publish a receipt for the submission | listener | Deterministic (new) |
| Classify the writer's outcome: accepted, stale, already confirmed or not consumed | `attach --channel-nonce` | Deterministic (new) |
| Map the outcome to exit status, code and next step | `attach --channel-nonce` | Deterministic (catalogue) |
| See whether a different, newer prompt is visible in the seat's own conversation | seat | Judgment (only the seat sees its conversation) |
| Run the printed next step | seat | Execution, no judgment. The skill no longer asks the seat to infer state from `wake status` timing. |

## Design

### IC-01 Handshake bound

```mermaid
sequenceDiagram
    participant P as Provider
    participant A as attach
    A->>A: hold conversation lock (D92), start the 60 s bound
    P->>A: initialize
    A->>P: initialize result
    alt initialized within the bound
        P->>A: notifications/initialized
        A->>A: supervisor runs (unchanged)
    else bound passes
        A->>A: stderr "agent-bus: handshake_timeout: …", exit 2
        A->>A: lock released by the deferred release
    end
```

- **Constant.** `handshakeBoundSeconds = 60` in `internal/wake/attach.go`, multiplied by the attach `second`, so tests scale it as they scale `cli.AttachHoldWait`.
- **Start point.** The bound starts once attach holds the conversation lock, just before the MCP reader starts. It covers a provider that sends `initialize` late or never, with one timer and no reader signal (lead alignment, item 3).
- **Mechanism.** The `workers.Go` select at `attach.go:107-116` gets a third case on the bound's timer. One arbiter settles handshake, stdin close and timeout:
  - when the timer fires, `peer.ready` is checked first, and a completed handshake wins;
  - the diagnostic is written only if the timeout wins `exitOnce`, so a stdin close that wins exits 0 and prints nothing.
- **No notification.** No channel notification is possible before `initialized`, and none is attempted. This is the stated exception to D100's final notification.
- **Lock.** The existing `defer release()` frees it when attach returns. The one step on that path with no bound is `stdin.Close()`. The Go subprocess test holds a real inherited stdin pipe open and has a second attach take the conversation at once, on all three platforms. If the close blocks on any of them, move it off the return path.

### IC-02 Answer report

```mermaid
sequenceDiagram
    participant W as attach --channel-nonce N
    participant F as channel state for C
    participant L as listener check (every second/4, while live)
    W->>F: lock; remove old submission; write nonce = N; write submission = id; unlock
    L->>F: lock; take nonce and submission; compare; write receipt(id) = outcome; unlock
    loop every second/8, until 2 s
        W->>F: lock; read and delete receipt(id); unlock
    end
    W->>F: at the deadline, one lock: last receipt check, else withdraw own submission id
```

- **Files.** `<C>.nonce` keeps its exact format, so a listener still running an older binary takes the answer as before, and the writer reports not consumed. `<C>.submission` holds the random id. `<C>.<id>.receipt` holds one word: `accepted`, `stale` or `already_confirmed`. No file but `<C>.nonce` holds the handle or anything derived from it.
- **Listener.** Take, compare and publish happen in one lock scope, through a new `Local` method that takes the comparison as a function. `channelConfirmation.answer` returns the outcome; its decision rules are unchanged. With no submission file there is no receipt. The listener never reads a receipt, so a planted one cannot confirm a channel.
- **Writer.** One deadline runs from command entry. Every lock wait uses `platform.LockWithin` with the time left.
  1. Under the lock, in this order: remove any old `<C>.submission`, and stop with the local-state error if that fails; write the nonce; write its own submission id. A writer that dies part-way leaves an answer with no id, never an answer beside another writer's id.
  2. Poll for its own receipt every `second/8`, and delete the receipt when it reads it.
  3. At the deadline, take the lock once more with the time left, clamped to zero because a negative wait blocks for ever. Check for the receipt again, then remove `<C>.submission` if it still holds its own id. The answer stays on disk, so a listener that becomes live later can still accept it, and then leaves no orphan receipt. If that last lock isn't free, the writer returns not consumed at once and leaves its id in place, at worst leaving one orphan receipt.
- **Concurrent writers.** A later writer replaces the nonce and the submission together. The replaced writer never gets a receipt and reports not consumed. A receipt already published for the earlier writer is untouched. Identical handles stay distinct because the ids differ.
- **`governance acknowledge --channel-nonce`.** `WriteNonce` removes `<C>.submission` under the lock before it writes the nonce, and stops if that fails, so its answer is never attributed to an earlier submission. It leaves receipts alone, gets none and does not wait.
- **When no check runs.** Nothing is compared before `live`, during a continuity rejoin, or while a launch-bound seat reads its server challenge. An answer sent then reports not consumed and may be accepted later (data-model table).
- **Accepted limit.** A writer killed between submission and receipt can leave one tiny receipt file behind. It is harmless, and no cleanup is built for it (lean rule).
- **Outcomes.**

  | Outcome | Exit | stderr | Code |
  |---|---|---|---|
  | accepted | 0 | none | – |
  | already confirmed | 0 | `agent-bus: this wake channel is already confirmed; nothing to do.` | – (fixed note, lead ruling (b)) |
  | stale | 2 | `agent-bus: channel_answer_stale: <message> Next: <next_step>` | `channel_answer_stale` (new) |
  | not consumed | 2 | `agent-bus: channel_answer_not_consumed: <message> Next: <next_step>` | `channel_answer_not_consumed` (new) |

### IC-03 Contract and coverage

- **`surfaces.md`, wake channel step 3:** the writer's wait, the four outcomes, the submission and receipt files, and the listener's take-compare-publish step.
- **`surfaces.md`, wake channel step 6:** "the provider handshake bound" becomes 60 seconds from when attach holds the conversation lock. Add the timeout exit: stderr only, no notification, no bus request.
- **`freeze.md`:** one row, D106 (allocated by the lead), dated, citing #241 and #234 and amending D92, D93, D100 and D102.
- **`catalogue.json`:** three local-only codes, each refused, exit 2, no HTTP, owner lifecycle.

  | Code | Retry | Message | Next step |
  |---|---|---|---|
  | `handshake_timeout` | true | The provider did not complete the MCP handshake within 60 seconds. | Restart the agent session; if it recurs, check the provider. |
  | `channel_answer_stale` | false | This answer does not match the listener's outstanding confirmation prompt. | If a different, newer confirm prompt is visible, answer that one; otherwise stop and report it. |
  | `channel_answer_not_consumed` | false | No listener reported on this answer within 2 seconds; it may still be processed. | agent-bus wake status --conversation <conversation>. Attach prints it with the real conversation filled in. |

- **The rest of the code chain, for each code (research R-3):**
  - `internal/contract/codes.go`, `catalogue.go`, `codes_test.go`;
  - `schemas/envelope.schema.json` (enum);
  - both MCP copies: the production schema at `internal/wake/tools.go:568` and the fixture `internal/wake/testdata/tool-schema-bundles.json`;
  - `internal/schemacheck/check_test.go` (count 63 → 66, and its named-code list);
  - the `internal/buildgate/gates_test.go` budgets, measured for contract, cli and wake;
  - pins `slice4b-contract-pins.txt`, `freeze-rows.txt` and `frozen-vector-ids.txt`;
  - the pending snapshot and histogram in `internal/contracttest/run/registry_test.go`, for provider-backed vectors.
- **Vectors** in `vectors/cli-attach.json`, each with an index row in `contract-tests.md`. They run in the slice-1 vector gate job, not in `internal/api`.
  - `attach-handshake-timeout`: a direct cli step runs `attach --conversation C` with `stdin_hold: true` and no input. It expects exit 2, `stdout_empty` and `stderr_code: handshake_timeout` after the real 60 s.
  - `attach-answer-stale`: a consented fake provider. After a bounded wait, a cli step with a well-formed wrong handle expects exit 2 and `stderr_code: channel_answer_stale`.
  - `attach-answer-not-consumed`: no listener. A cli step expects exit 2 and `stderr_code: channel_answer_not_consumed`.

  `attach-wrong-nonce` stays unchanged as the governance regression.
- **Handshake after `initialize`.** A scaled Go subprocess test covers the case in #241: `initialize` answered, stdin held open, `initialized` never sent. It asserts the exact stdout frame, one stderr line, no bus request, the elapsed time and immediate reacquisition by a second attach. No fake-provider mode is added, because the harness cannot observe the attach process a fake provider owns.
- **Time budget (lead, item 4).** The vector gate job sets no `timeout-minutes`, so GitHub's 360-minute default applies. The last green `main` run (50876549457) took 27–34 minutes across the three OSes, so the 60 s vector adds about 3%. NFR-004's 10 s limit exempts this one vector (dated spec addition).

### IC-04 Skill text

`internal/install/skills/agent-bus/claude.md:14` becomes: answer only the newest prompt, at once, with the command it gives, then follow what the command reports.
- Exit 0 means the channel is confirmed, with or without the "already confirmed" note.
- On exit 2, run the next step the command prints. For `channel_answer_stale`: if a different, newer prompt is visible, answer that one; otherwise stop and report it (a worker reports to its lead). Never answer the same prompt again.

The "allow a few seconds … check wake status … answer the newest prompt once more" loop is removed (Directive 6). The phrase test `TestAgentInstructionClaudeAnswersOnlyNewestConfirmPrompt` changes with it.

## Project Structure

### Documentation (this mission)

```
kitty-specs/attach-bounds-01MAD1TY/
├── spec.md
├── plan.md                        # this file
├── research.md                    # Phase 0
├── data-model.md                  # Phase 1
├── quickstart.md                  # Phase 1
├── contracts/attach-cli-delta.md  # Phase 1: the CLI and file contract delta
└── tasks.md                       # /spec-kitty.tasks
```

### Source Code (repository root)

```
internal/wake/
├── attach.go                         # IC-01 bound; IC-02 writer wait and report
├── confirm.go                        # IC-02 answer() returns an outcome
├── supervisor.go                     # IC-02 check() records the outcome
├── attach_bound_test.go              # IC-01 Go tests (new)
├── confirm_test.go, fakes_test.go, launch_attach_test.go   # IC-02 changed expectations and new tests
├── tools.go                          # IC-03 production MCP schema
└── testdata/tool-schema-bundles.json # IC-03 MCP mirror
internal/cli/secrets.go               # IC-02 submission, take-compare-publish, receipt read and withdraw
internal/contract/{codes.go,catalogue.go,codes_test.go}            # IC-03
internal/contracttest/run/registry_test.go                         # IC-03 pending snapshot and histogram
internal/contracttest/gates/testdata/*.txt                         # IC-03 pins
internal/schemacheck/check_test.go, internal/buildgate/gates_test.go   # IC-03 counts and budgets
internal/install/skills/agent-bus/claude.md, internal/cli/agent_instructions_test.go   # IC-04
docs/design/slice-1-contracts/{surfaces.md,freeze.md,catalogue.json,schemas/envelope.schema.json,vectors/cli-attach.json,contract-tests.md}   # IC-03
```

**Structure Decision**: single Go module, as in the repository today. No new packages.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Handshake bound

- **Purpose**: Stop attach waiting forever for `notifications/initialized`.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004; NFR-001, NFR-004, NFR-005; C-001, C-002; SC-001.
- **Affected surfaces**: `internal/wake/attach.go`; new `internal/wake/attach_bound_test.go`.
- **Sequencing/depends-on**: IC-03 (the code `handshake_timeout`).
- **Risks**:
  - Ordering of handshake, stdin close and timeout. Test both boundary orderings.
  - The test must prove the lock is free by running a second attach against a really held stdin pipe.

### IC-02 — Answer report

- **Purpose**: Tell the seat what happened to its channel answer.
- **Relevant requirements**: FR-005, FR-006, FR-007, FR-008, FR-009; NFR-002, NFR-003, NFR-004, NFR-005; C-004; SC-002, SC-003.
- **Affected surfaces**: `internal/wake/confirm.go`, `supervisor.go` (`check`), `attach.go` (the writer path); `internal/cli/secrets.go`; the wake tests that expect silence.
- **Sequencing/depends-on**: IC-03 (the two answer codes).
- **Risks**:
  - Comparison rules (#192, D93/D102) must not change. `runCandidate` (`fakes_test.go:606`) and the launch replay test (`launch_attach_test.go:171`) currently require exit 0 and silence for stale, replayed and no-listener answers. They take the expected outcome instead, and keep their assertions on candidate removal, prompt count and readiness.
  - Interleavings to test: a second writer after a receipt is published but unread; a second writer with an identical handle; governance acknowledge between submission and take; late consumption after a delayed rejoin; a writer (attach or governance) that fails after each of its file steps, where the earlier submission must never get a receipt for the later answer; the last lock still held at the deadline.
  - NFR-003 tests: exact output for each outcome, owner-only receipt, a submitted raw launch challenge that appears in no writer output, listener log or receipt, and a planted `accepted` receipt that starts no readiness.
  - The backlog scenario (SC-003): N old answers each report stale, then the current one reports accepted.
  - On Windows, close data handles before replacing or deleting a file.

### IC-03 — Contract and coverage

- **Purpose**: Contracts first: the text, codes, freeze row, pins and vectors that make both behaviours frozen and covered.
- **Relevant requirements**: FR-010; NFR-005; SC-004; C-003.
- **Affected surfaces**: `docs/design/slice-1-contracts/*`; `internal/contract/*`; `internal/wake/tools.go`; the pins, counts and budgets listed above.
- **Sequencing/depends-on**: none for the text and codes, which come first. The vectors pass only once IC-01 and IC-02 are in.
- **Risks**:
  - A missed place in the code chain fails a pin test, which is the intended guard.
  - The freeze-row number collides with other PRs. The lead allocated D106; append the row at the end of the table.

### IC-04 — Skill text

- **Purpose**: Seats act on the reported outcome, not on inferred wake status.
- **Relevant requirements**: FR-011; C-006.
- **Affected surfaces**: `internal/install/skills/agent-bus/claude.md`; `internal/cli/agent_instructions_test.go`.
- **Sequencing/depends-on**: IC-02 (the outcomes it names).
- **Risks**: the phrase test must change in the same commit as the text.

C-005 (independent review) and C-006 (Directive 6) apply to every work package's review brief.

## Amendment (2026-12-21, lead ruling)

Lead ruling after the whole-diff review (message m-lsu8of3j7klh8rl6spd2sophok). It adds a fifth answer outcome:

- **When:** another process holds the channel lock until the 2 s deadline, so the answer is never written.
- **Report:** exit 2 with the existing code `busy`. The next step is to run the same command once more, and to stop and report it if it is still busy.
- **Why:** `channel_answer_not_consumed` says the answer may still be processed, which is untrue here.
- **Where:** slice-1 wake channel step 3, freeze row D106, the skill text, and `TestAnswerLockDeadline`, which holds the lock past the full 2 s.
