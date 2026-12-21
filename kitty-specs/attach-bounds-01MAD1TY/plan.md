# Implementation Plan: Attach handshake bound and channel-answer report

**Branch**: `kitty/mission-attach-bounds-01MAD1TY` → lands on `feat/attach-bounds` → PR into `main` | **Date**: 2026-12-21 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/attach-bounds-01MAD1TY/spec.md`. Engineering alignment confirmed by the lead (DM-01MAD28TF4TY0J2W4HGQBNYFXH, m-n9sxjqvtrfoj7yarzpdakivxsd).

## Summary

Two fixes to `agent-bus attach`, both changing the frozen slice-1 wake contract.

- **Handshake bound (#241).** Attach waits at most 60 s, a fixed constant timed from when it holds the conversation lock, for the provider's `notifications/initialized`. When the bound passes it writes one stderr line with the new catalogue code `handshake_timeout` and exits 2. It makes no bus request, and the existing exit path releases the conversation lock (D92).
- **Answer report (#234).** When the listener takes an answer from the owner-only answer file, it records the outcome in a result file next to it: accepted, stale or already confirmed, plus a SHA-256 fingerprint of the answer. `attach --channel-nonce N` writes N as before, then waits up to 2 s for a result carrying its own fingerprint. It reports:
  - accepted: exit 0, silent;
  - stale: new code `channel_answer_stale`, exit 2;
  - already confirmed: exit 0, with one fixed stderr note;
  - not consumed: the reused code `channel_not_ready`, exit 2.

One freeze row records both changes. It takes the next free D-number at PR time; D104 is taken by agent-bus#243.

## Technical Context

**Language/Version**: Go 1.27 (module `github.com/kentonium3/agent-bus`; Go 1.27.4 on the Mac)
**Primary Dependencies**: standard library only. Uses the existing `internal/platform` (owner-only files, file locks) and `internal/contract` (catalogue).
**Storage**: local client state under `$XDG_STATE_HOME/agent-bus/channel/`: the existing `<C>.nonce` answer file and its `.lock`, plus one new `<C>.result` file, all owner-only (0600). No store format change.
**Testing**: `go test ./...` with scaled attach seconds (the existing `attachWithTiming` seam); contract validation `go run ./cmd/contract-test validate docs/design/slice-1-contracts`; vector gate `go run ./internal/buildgate/vectorgate --logical-time … --select all-ci --require-zero-gaps docs/design/slice-1-contracts`; pin tests `TestFreezeRows`, `TestSlice4bContractPins`, `TestFrozenVectorIDs`, `TestCatalogueCodes`, `TestToolSchemaBundles`.
**Target Platform**: the agent-bus client binary on Linux, macOS and Windows (CI runs all three).
**Project Type**: single Go module (CLI plus server in one binary); this mission touches the client side only.
**Performance Goals**: handshake bound exits within 60–62 s; every `attach --channel-nonce` returns within 3 s (2 s wait plus file I/O).
**Constraints**: no server, HTTP route or store change; no new flags; lean (no machinery for rare cases); no handle or challenge text in any output.
**Scale/Scope**: about 4 Go files of product code, 2 new catalogue codes, 1 freeze row, 3 new vectors, one fake-provider mode, skill text.

## Charter Check

*GATE: passed before Phase 0; re-checked after Phase 1 design: still passes, no new gaps.*

| Principle | Check | Result |
|---|---|---|
| P1 Deterministic core | The outcome, code, exit status and next step are decided in Go. The seat only runs the next step. Directive 6 split below. | Pass |
| P2 Contracts first | `surfaces.md` steps 3 and 6, the catalogue, the envelope enum and the freeze row change before the code (IC-03 first). Vectors pin the new codes. | Pass |
| P3 One writer per piece of state | The answer file has two writers (attach `--channel-nonce`, `governance acknowledge`) and one taker (the listener), all under the existing `.lock`, as today. The result file has one writer (the listener). The answer writer only removes an old result before writing, under the same lock. That is the reset half of the handoff. | Pass, with that note |
| P6 Honest results | Exit 0 only for accepted and already-confirmed. Every other outcome has a catalogued code and a next step. Not-consumed claims only what is known: nobody took the answer within the bound. | Pass |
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
| Record the outcome and fingerprint | listener | Deterministic (new) |
| Classify the writer's outcome: accepted, stale, already confirmed or not consumed | `attach --channel-nonce` | Deterministic (new) |
| Map the outcome to exit status, code and next step | `attach --channel-nonce` | Deterministic (catalogue) |
| Choose which prompt is the newest in the seat's own context | seat | Judgment (only the seat sees its conversation) |
| Run the named next step | seat | Judgment, reduced to reading one code. The skill no longer asks the seat to infer state from `wake status` timing. |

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
- **Mechanism.** The `workers.Go` select at `attach.go:107-116` gets a third case on a timer. On expiry it writes the stderr line through `log.write` and calls `exit(2)`. `exitOnce` settles the race against a stdin close: whichever exit runs first wins, so a provider that closes stdin first still exits 0.
- **No notification.** No channel notification is possible before `initialized`, and none is attempted. This is the stated exception to D100's final notification.
- **Lock.** The existing `defer release()` frees it. The stdin close and the writer grace already bound the exit.

### IC-02 Answer report

```mermaid
sequenceDiagram
    participant W as attach --channel-nonce N
    participant F as channel/<C>.nonce and <C>.result
    participant L as listener check (every second/4, while live)
    W->>F: lock; remove <C>.result; write <C>.nonce = N; unlock
    L->>F: lock; take <C>.nonce; compare; unlock
    L->>F: lock; write <C>.result = outcome + sha256(N); unlock
    loop every second/8, up to 2 s
        W->>F: lock; read <C>.result; unlock
    end
    W->>W: own fingerprint → report that outcome; otherwise not consumed
```

- **Listener.** `channelConfirmation.answer` returns `accepted`, `stale` or `already_confirmed`. The decision rules are unchanged: only equality with the outstanding handle while unconfirmed confirms, and a confirmed listener ignores later answers. `check` hands the outcome to a new `Local.RecordAnswer(conversation, outcome, fingerprint)`, which writes `<C>.result` under the channel lock. A writer polling between the take and the record sees no result yet and polls again.
- **Writer.** `attach --channel-nonce N`:
  1. `Local.WriteNonce` (existing) also removes `<C>.result` under the same lock, so an old result can never be taken for this answer.
  2. The writer polls `Local.ReadAnswerResult(conversation)` every `second/8` for at most 2 seconds.
  3. A result whose fingerprint equals `sha256(N)` gives that outcome. Otherwise, when the bound ends, the outcome is not consumed.

  On not consumed the answer file stays in place, so a listener that becomes live later can still take it (spec edge case).
- **Outcomes.**

  | Outcome | Exit | stderr | Code |
  |---|---|---|---|
  | accepted | 0 | none | – |
  | already confirmed | 0 | `agent-bus: this wake channel is already confirmed; nothing to do.` | – |
  | stale | 2 | `agent-bus: channel_answer_stale: <message> Next: <next_step>` | `channel_answer_stale` (new) |
  | not consumed | 2 | `agent-bus: channel_not_ready: <message> Next: <next_step>` | `channel_not_ready` (reused) |

- **`governance acknowledge --channel-nonce`.** Unchanged. It writes through `WriteNonce`, so it also clears an old result, which is harmless. It does not wait for a result; the listener records one anyway, and the next writer clears it.
- **Fingerprint.** Lowercase hex SHA-256 of the answer bytes. The result file never holds the answer (NFR-003).

### IC-03 Contract and coverage

- **`surfaces.md`, wake channel step 3:** the writer's wait, the four outcomes, the result file and fingerprint, and the listener's record step.
- **`surfaces.md`, wake channel step 6:** "the provider handshake bound" becomes 60 seconds from when attach holds the conversation lock. Add the timeout exit: stderr only, no notification, no bus request.
- **`freeze.md`:** one row, `D<next>`, dated, citing #241 and #234 and amending D92, D93, D100 and D102.
- **`catalogue.json`:** two codes.
  - `handshake_timeout`: refused, exit 2, no HTTP, retry true, owner lifecycle. Message: "The provider did not complete the MCP handshake within 60 seconds." Next step: "Restart the agent session; if it recurs, check the provider."
  - `channel_answer_stale`: refused, exit 2, no HTTP, retry false, owner lifecycle. Message: "The listener compared this answer and it is not the current confirmation prompt." Next step: "Answer only the newest confirm prompt, at once."
- **The rest of the code chain (research R-3):**
  - `internal/contract/codes.go`, `catalogue.go`, `codes_test.go`;
  - `schemas/envelope.schema.json` (enum);
  - the MCP mirror `internal/wake/testdata/tool-schema-bundles.json`;
  - `internal/schemacheck/check_test.go` (count 63 → 65);
  - the `internal/buildgate/gates_test.go` budgets;
  - pins `slice4b-contract-pins.txt`, `freeze-rows.txt` and `frozen-vector-ids.txt`.
- **Vectors** in `vectors/cli-attach.json`, each with an index row in `contract-tests.md`. They run in the slice-1 vector gate job, not in `internal/api`.
  - `attach-handshake-timeout`: a fake provider in the new mode `initialize_only`. A cli step expects exit 2, `stderr_code: handshake_timeout`, and only the initialize result on stdout. A second attach then gets the conversation.
  - `attach-answer-stale`: a consented fake provider. Once the listener is live, an `attach --channel-nonce` cli step with a well-formed wrong handle expects exit 2 and `stderr_code: channel_answer_stale`.
  - `attach-answer-not-consumed`: no listener. An `attach --channel-nonce` cli step expects exit 2 and `stderr_code: channel_not_ready`.

  `attach-wrong-nonce` is unchanged.
- **Fake provider.** `internal/contracttest/fakeprovider` gains the mode `initialize_only`: it answers `initialize`, never sends `initialized` and keeps stdin open. The mode list in `run/provider.go` and the README action table gain it.
- **Time budget (lead, item 4).** The vector gate job sets no `timeout-minutes`, so GitHub's 360-minute default applies. The last green `main` run (50876549457) took 27–34 minutes across the three OSes, so the 60 s vector adds about 3%.

### IC-04 Skill text

`internal/install/skills/agent-bus/claude.md:14` becomes: answer only the newest prompt, at once, with the command it gives, then act on what the command reports.
- Exit 0 with no output means confirmed.
- An "already confirmed" note means nothing more to do.
- `channel_answer_stale` means a newer prompt exists, so answer that one instead.
- `channel_not_ready` means follow its next step.
- If the outcome repeats, stop and tell the operator.

The "check wake status … answer the newest prompt once more" loop is removed (Directive 6). The phrase test `TestAgentInstructionClaudeAnswersOnlyNewestConfirmPrompt` changes with it.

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
├── confirm_test.go                   # IC-02 Go tests (extended)
└── testdata/tool-schema-bundles.json # IC-03 MCP mirror
internal/cli/secrets.go               # IC-02 WriteNonce clears the result; RecordAnswer; ReadAnswerResult
internal/contract/{codes.go,catalogue.go,codes_test.go}            # IC-03
internal/contracttest/fakeprovider/mcp.go, run/provider.go         # IC-03 initialize_only mode
internal/contracttest/gates/testdata/*.txt                         # IC-03 pins
internal/schemacheck/check_test.go, internal/buildgate/gates_test.go   # IC-03 counts and budgets
internal/install/skills/agent-bus/claude.md, internal/cli/agent_instructions_test.go   # IC-04
docs/design/slice-1-contracts/{surfaces.md,freeze.md,catalogue.json,schemas/envelope.schema.json,vectors/cli-attach.json,contract-tests.md,README.md}   # IC-03
```

**Structure Decision**: single Go module, as in the repository today. No new packages.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

### IC-01 — Handshake bound

- **Purpose**: Stop attach waiting forever for `notifications/initialized`.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004; NFR-001, NFR-004; C-001, C-002.
- **Affected surfaces**: `internal/wake/attach.go`; new `internal/wake/attach_bound_test.go`.
- **Sequencing/depends-on**: IC-03 (the catalogue code `handshake_timeout`).
- **Risks**: a racing stdin close must still exit 0, and `exitOnce` covers it. The test must prove the lock is free by running a second attach, not only by reading the exit code.

### IC-02 — Answer report

- **Purpose**: Tell the seat what happened to its channel answer.
- **Relevant requirements**: FR-005, FR-006, FR-007, FR-008, FR-009; NFR-002, NFR-003, NFR-004.
- **Affected surfaces**: `internal/wake/confirm.go`, `supervisor.go` (`check`) and `attach.go` (the writer path); `internal/cli/secrets.go`.
- **Sequencing/depends-on**: IC-03 (the code `channel_answer_stale`).
- **Risks**:
  - The listener's comparison rules (#192, D93/D102) must not change; the existing confirm tests stay green.
  - The result file must never hold the answer.
  - On Windows, use `platform.Lock` and `WriteAtomic` exactly as `nonceCandidate` does.

### IC-03 — Contract and coverage

- **Purpose**: Contracts first: the text, codes, freeze row, pins, fake-provider mode and vectors that make both behaviours frozen and covered.
- **Relevant requirements**: FR-010; SC-004; C-003.
- **Affected surfaces**: `docs/design/slice-1-contracts/*`; `internal/contract/*`; the pins, counts and budgets listed above; `internal/contracttest/fakeprovider`, `run/provider.go`.
- **Sequencing/depends-on**: none. It comes first.
- **Risks**:
  - Each code touches about 12 places; a miss fails a pin test, which is the intended guard.
  - The freeze-row number collides with #243 and other follow-ups. Use a placeholder label in the mission and set the number at PR time, after merging `main`.
  - `attach-handshake-timeout` costs a real 60 s in the vector run.

### IC-04 — Skill text

- **Purpose**: Seats act on the reported outcome, not on inferred wake status.
- **Relevant requirements**: FR-011.
- **Affected surfaces**: `internal/install/skills/agent-bus/claude.md`; `internal/cli/agent_instructions_test.go`.
- **Sequencing/depends-on**: IC-02 (the outcomes it names).
- **Risks**: the phrase test must change in the same commit as the text.
