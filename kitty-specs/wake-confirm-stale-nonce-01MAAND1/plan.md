# Implementation Plan: Stale wake confirmations no longer loop

**Branch**: `kitty/mission-wake-confirm-stale-nonce-01MAAND1` (merge target `feat/wake-confirm-stale-nonce`, then a PR into `main`) | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/wake-confirm-stale-nonce-01MAAND1/spec.md`

## Summary

The wake listener (`agent-bus attach`) compares each confirmation answer a seat writes against the handle of its most recent prompt. Today any answer that does not match, and any answer at all after confirmation, makes the listener issue a fresh prompt (and, after confirmation, withdraw readiness). A backlog of prompts answered oldest first therefore never drains (agent-bus#192). The fix keeps re-prompting only where a fresh prompt is required, on the listener's first check and when a launch-bound prompt expires, and otherwise discards a non-matching answer: the file is still removed, no readiness follows, no prompt is issued, and a confirmed listener stays confirmed. The frozen slice-1 wake-channel text that prescribes the old rule is amended under a new decision row (D93), and the Claude skill gains the newest-prompt-only rule (agent-bus#197).

Engineering alignment (lead, 2026-12-20, m-yzs0xaa8a4iqet3q3nhk2csoc1 and m-a51pjvuyltdr04aqe9kv58i1d8): discard on mismatch both before and after confirmation; re-challenge only on the initial check and on launch-bound expiry; reviewers check that a confirmed seat cannot be pushed back to unconfirmed by any answer it does not match, and that a new attach (restart, handover, rebind) still gets its own fresh prompt by its own path.

## Technical Context

**Language/Version**: Go 1.27.4 (the `go` line in go.mod)
**Primary Dependencies**: standard library only; no dependency is added, upgraded or removed
**Storage**: the owner-only local answer file `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` (unchanged); no bus store change
**Testing**: `go test ./internal/wake/` with the package's scaled-second harness (`attachWithTiming`, `supervisor.second`) and in-process fake bus; `go test ./internal/contracttest/gates/ -run 'TestFreezeRows'` for the D93 pin; `go test ./internal/cli/ -run TestAgentInstructionCommandsParse` for the skill text; one untagged `go test ./...` before the WP is called verified; `gofmt -l` clean
**Target Platform**: Linux, macOS and Windows clients (the listener code is platform-neutral)
**Project Type**: single Go module (`cmd/`, `internal/`, `docs/design/`)
**Performance Goals**: confirmation latency unchanged: one check tick (a quarter of the attach second) plus one bus round-trip (NFR-002)
**Constraints**: no CLI, HTTP, schema, store-format or vector change (C-001, C-002); one seam (C-003)
**Scale/Scope**: about 10 production lines in `internal/wake/supervisor.go`; three existing tests rewritten, one or two added; one surfaces paragraph, one freeze row and its pin; one skill paragraph

## Charter Check

| Principle | Check | Result |
|---|---|---|
| P1 Deterministic core | The listener alone decides match, discard or re-prompt by a fixed rule; the seat's only judgment is which prompt is newest, which the skill states. | Pass |
| P2 Contracts first | The surfaces amendment and the D93 row land in the same WP as the code, before or with the behaviour change; the frozen vector `attach-wrong-nonce` is unaffected and stays green. | Pass |
| P3 One writer per state | The listener remains the only consumer of the answer file and the only holder of the handle. | Pass |
| P4 Explicit state machines | The listener's confirmation state has three states (awaiting with handle H, confirmed, awaiting a fresh prompt after expiry); data-model.md lists every transition. | Pass |
| P5 Idempotent | Discarding is idempotent: the same answer compared twice is removed twice with no effect. | Pass |
| P6 Honest results | `attach --channel-nonce` keeps exiting 0 with no output because the writer cannot know staleness (C-001). Readiness is reported only after a match. The lack of a stale-answer signal is recorded as an accepted limit (FR-009) with a follow-up issue. | Pass (limit recorded) |
| P7 Nothing hidden; stale state expires by rule | The answer file is removed on every comparison. Readiness freshness, visible in `wake status`, remains the observable state. | Pass |
| P8 Small surfaces | No new flag, command, field or code. | Pass |
| Review rule | Implementer and reviewers are different models; judgment reviews at the author's tier or higher, cross-vendor first (C-004). | Pass |
| Lean rule | Rare cases (an answer overwritten within one check tick) are notes with a handling (FR-009, skill step), not blockers. | Pass |

## Design

```mermaid
stateDiagram-v2
    [*] --> Awaiting: initial check → issue prompt H
    Awaiting --> Confirmed: answer == H (and launch challenge held) → readiness starts
    Awaiting --> Awaiting: answer != H, H not expired → discard (no prompt)
    Awaiting --> Awaiting: launch-bound H expired → issue fresh prompt H'
    Confirmed --> Confirmed: any answer → discard (readiness continues)
    Confirmed --> [*]: listener exits (restart, handover, rebind start a new listener)
```

1. **The rule change.** In `live()`'s `check`, the branch that issues a fresh prompt is taken only for `initial || expired`. The `found` term is dropped from that condition. A found answer that does not confirm falls through: `TakeNonce` has already removed the file, nothing else happens. This covers both "awaiting with a live handle" and "confirmed" (handle empty), which is the lead's accepted design point. `check` runs only on the `live()` select loop, one goroutine, so no tick races a `challenge()` fetch; an answer that arrives during the fetch is compared at the next tick against the new handle.
2. **What does not change.** The match condition (constant-time comparison, not expired, launch challenge present for launch-bound sessions), `challenge()`, the instructions-notification path, expiry (`nonceDeadline`, launch-bound only), `TakeNonce`'s remove-on-read, and the readiness worker are all untouched. `expired` still requires a non-empty handle, so a confirmed listener never re-prompts on time alone, as today.
3. **Fresh prompts by their own path (lead's check).** Every listener start calls `check(true)`, which prompts unless it accepts its own outstanding enrollment answer (the acknowledgement-nonce path, where the listener started with the instructions nonce as its handle). A seated launch starts with no enrollment handle and always requires its launch-bound prompt. `TestAcknowledgeNonce` (matching, wrong, outside) is the owning test for this path and must pass unchanged. Restart, continuity rejoin, handover and rebind each start a new `live()` with a fresh handle or none, so none of them depends on a stale answer triggering a prompt. Existing tests `TestRestart`, `TestMutedReplacement`, `TestConfirmedAttachRejectsChangedBinding` and the launch-resume tests pin this and must pass unchanged.
4. **Tests** (post-plan fold-in, 2026-12-20). Every write uses `runCandidate`, and the test waits with a local deadline for the answer file to disappear before the next write, so each answer is really compared (one overwrite-on-write file). Every "no prompt" assertion uses a bounded quiet window (at least two check ticks plus one heartbeat plus the harness's scheduling allowance) through a small new helper in `fakes_test.go` that selects on `p.messages` against a timer and fails only if a message arrives; for tests on a bare `mcpPeer`, the same `select` on `peer.out`. No negative assertion reuses `nextEvent`, so a regression fails fast instead of hanging the package (the 2026-12-20 probe showed the old `TestLiveWorkersWhileReadIsHeld` hangs the package to the test timeout when no prompt comes). `assertCandidateAbsent` checks FR-006 in each test.
   - `TestWrongNonce` is extended to own the backlog case (no separate single-mismatch test): N = 5 outdated answers, each consumed, with 0 readiness reports and no prompt after the first; then the original handle confirms and the first readiness report follows.
   - A confirmed-stays-confirmed test: confirm; write an outdated answer and wait for it to be consumed; record the readiness-report count after that; require a later report (`f.await` with count + 1), no prompt, and no new `session.join` request (so a quietly failing `challenge()` cannot pass it).
   - `TestLiveWorkersWhileReadIsHeld` is rewritten to the new rule during a held inbox read.
   - `TestLaunchReadinessKeepsChallengePrivate` is rewritten in full, not just its final step, with controlled timing and a short reporting interval. It distinguishes three events: a wrong answer (the raw private challenge) consumed before expiry leaves the issued handle outstanding with no prompt; that handle echoed at or after its deadline cannot confirm even though its private challenge is held, and a replacement prompt follows; the replacement handle confirms, and re-echoing it afterwards causes no prompt while readiness continues under the same challenge.
5. **Contract amendment.** In `docs/design/slice-1-contracts/surfaces.md` ("The wake channel: agent-bus attach", step 3) replace only the sentence "A mismatch leaves readiness unreported and triggers a new confirmation request with a fresh nonce." with self-contained text: a mismatch is discarded; it never starts readiness, issues no new request, and does not withdraw a confirmation already made; the process requests confirmation at start unless it accepts its own outstanding enrollment answer, and again when a launch-bound handle expires. Keep the surrounding sentences ("It deletes the file on either outcome. Only equality confirms the channel ..." and "A provider restart requires a fresh comparison in the replacement attach process ...") unchanged. Append row D93 directly after D92 in the same table, in the D88/D90 shape (ID, change, location linked as `[Wake step 3](surfaces.md#the-wake-channel-agent-bus-attach)`, note), naming agent-bus#192, quoting the surviving restart rule as the S3 anchor, and stating that vector `attach-wrong-nonce`, R-21 and R-28 are unchanged. Regenerate the pin with `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and check the pin diff is the one added D93 line.
6. **Skill text.** Add one prose paragraph to `internal/install/skills/agent-bus/claude.md`, after the existing `wake status` block and before the `conversation_held` paragraph, in the file's register (short imperative sentences, no bullets, no new fenced command): answer only the newest "Confirm this wake channel" prompt, at once, with its own nonce, and skip older ones; allow a little time for reporting, then check wake status for a new ready observation; answer the newest prompt again only if none appears. Because the existing parse test passes with the paragraph absent, add one assertion that the rendered Claude skill contains the rule. Check `internal/install` for a golden or digest test of the rendered skill and update it if present. Installing the updated skill on each machine is a live host step and is left to the operator.

## Project Structure

### Documentation (this mission)

```
kitty-specs/wake-confirm-stale-nonce-01MAAND1/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── checklists/requirements.md
└── tasks.md            # created by /spec-kitty.tasks
```

### Source Code (repository root)

```
internal/wake/
├── supervisor.go                # live() → check: the rule change
├── confirm_test.go              # TestWrongNonce rewritten; backlog and confirmed-stays-confirmed tests
├── attach_test.go               # TestLiveWorkersWhileReadIsHeld rewritten
└── launch_attach_test.go        # final step of TestLaunchReadinessKeepsChallengePrivate rewritten
internal/install/skills/agent-bus/claude.md        # newest-prompt-only rule
docs/design/slice-1-contracts/surfaces.md          # wake-channel step 3 amended
docs/design/slice-1-contracts/freeze.md            # D93
internal/contracttest/gates/testdata/freeze-rows.txt  # regenerated pin
```

**Structure Decision**: existing single-module layout; every path above already exists.

## Implementation Concern Map

### IC-01 — Listener discards non-matching answers

- **Purpose**: stop the re-prompt loop and keep a confirmed listener confirmed.
- **Relevant requirements**: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-009, NFR-001, NFR-002, NFR-003
- **Affected surfaces**: `internal/wake/supervisor.go`, `internal/wake/confirm_test.go`, `internal/wake/attach_test.go`, `internal/wake/launch_attach_test.go`, `internal/wake/fakes_test.go`
- **Sequencing/depends-on**: IC-02, in the same work package and committed first (contract first, P2). The rule and its tests change atomically: each rewritten test fails or hangs against the other rule.
- **Risks**: a "no prompt" assertion written as an unbounded wait hangs the package; use bounded quiet windows. Timing flake on slow CI runners: size quiet windows from the harness's `transport` and heartbeat, as existing tests do.

### IC-02 — Frozen contract amendment

- **Purpose**: make the frozen wake-channel text match the product and record the change.
- **Relevant requirements**: FR-007
- **Affected surfaces**: `docs/design/slice-1-contracts/surfaces.md`, `docs/design/slice-1-contracts/freeze.md`, `internal/contracttest/gates/testdata/freeze-rows.txt`
- **Sequencing/depends-on**: none
- **Risks**: forgetting the freeze-row pin fails CI; editing R-21 or R-28 text would be scope creep.

### IC-03 — Skill guidance

- **Purpose**: tell seats to answer only the newest prompt and how to recover.
- **Relevant requirements**: FR-008, FR-009
- **Affected surfaces**: `internal/install/skills/agent-bus/claude.md`, plus the test that asserts the rendered rule
- **Sequencing/depends-on**: none; can run in parallel
- **Risks**: a command in the text that the CLI refuses fails `TestAgentInstructionCommandsParse`; use the existing `wake status` form.

## Known limitations (post-plan, 2026-12-20)

- If `challenge()` returns an empty confirmation with no code (secret generation failure, context cancellation, or a provider write failure), nothing re-prompts until the listener restarts. Cancellation and write failure end the process anyway, and secret generation failure is not expected in practice. Rare; documented, no guard.
- A stale answer written within one check tick after the current one overwrites it; the skill's wake-status step is the recovery (FR-009).
- A same-account process can overwrite or delete a pending answer and so delay confirmation. This is outside the trust boundary.

## Post-plan review record

2026-12-20, all three approve-with-changes, S1-S4 hold. Findings folded in above, in spec.md (NFR-001, NFR-002, FR-008, FR-009, SC-003, Assumptions) and in research.md R-3 and R-4.
- Codex `gpt-6.2-astra`, reasoning effort high, read-only sandbox: 2 blockers (NFR-001 wording against the MCP transport; the launch test could pass for the wrong reason) and 4 notes. Output: `~/agent-notes/agent-bus-go-p5/fix192/postplan-codex.out` (outside the repository).
- paula-patterns brief, general-purpose agent on Sonnet 5.5 (the named type is not installed on Office4): 1 blocker-level test-design point (bounded negative helper) and 9 notes.
- debugger-debbie brief, general-purpose agent on Sonnet 5.5: 5 notes; the challenge-failure dead end is accepted above as a known limitation.
- Planner and implementer: Opus 5.5. No reviewer shares that model.

## Complexity Tracking

No charter violations.
