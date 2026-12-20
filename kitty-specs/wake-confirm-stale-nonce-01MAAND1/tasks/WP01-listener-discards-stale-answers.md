---
work_package_id: WP01
title: Listener discards non-matching answers, with the contract amendment (IC-01, IC-02)
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-009
- NFR-001
- NFR-002
- NFR-003
- SC-001
- SC-002
- SC-003
- C-001
- C-002
- C-003
planning_base_branch: feat/wake-confirm-stale-nonce
merge_target_branch: feat/wake-confirm-stale-nonce
branch_strategy: Planning artifacts for this mission were generated on feat/wake-confirm-stale-nonce. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/wake-confirm-stale-nonce unless the human explicitly redirects the landing branch.
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - Listener rule and contract
history:
- at: '2026-12-20T22:10:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- internal/wake/supervisor.go
- internal/wake/confirm_test.go
- internal/wake/attach_test.go
- internal/wake/launch_attach_test.go
- internal/wake/fakes_test.go
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Listener discards non-matching answers

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Fix agent-bus#192's prompt loop. In `internal/wake/supervisor.go`, `live()` → `check`, a compared answer that does not match must be discarded: the answer file is removed (already done by `TakeNonce`), no readiness starts, no new prompt is issued, and a confirmed listener stays confirmed with readiness continuing. Fresh prompts remain on the listener's initial check (unless it accepts its own outstanding enrollment answer) and on launch-bound expiry. Amend the frozen slice-1 contract text that prescribes the old rule and record the change as freeze row D93.

Read first: `kitty-specs/wake-confirm-stale-nonce-01MAAND1/spec.md`, `plan.md` (Design 1-5, Known limitations), `data-model.md`, `research.md` R-3 and R-4.

## Security property (name it in your hand-off)

- S1. Only an answer equal to the current outstanding handle confirms. A non-matching answer never starts readiness reporting.
- S2. A confirmed listener cannot be pushed back to unconfirmed by any answer; nothing lets an unconfirmed listener become confirmed except S1.
- S3. Every new listener (restart, continuity rejoin, handover, rebind, launch resume) prompts by its own `check(true)`, never by a stale answer.
- S4. Not rotating the handle after a wrong answer weakens nothing under the OS-account trust boundary (R-01, R-24, K-16).
- No handle or launch challenge in diagnostics or logs; no launch challenge in MCP output.

## Branch Strategy

- Planning/base branch: `feat/wake-confirm-stale-nonce`. Final merge target: `feat/wake-confirm-stale-nonce`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent claude --mission wake-confirm-stale-nonce-01MAAND1`

## Posture (lean-delivery@1, quoted verbatim)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

## Test budget (stated up front)

One layer: Go tests in `internal/wake` with the package's scaled-second harness. Must-cover security cases: S1 (no readiness from a non-matching answer, before and after confirmation), S2 (confirmed stays confirmed, readiness continues, no `session.join`), S3 (owned by the unchanged `TestAcknowledgeNonce`, `TestRestart`, `TestMutedReplacement`, `TestConfirmedAttachRejectsChangedBinding` and the launch-resume tests), expiry (launch-bound handle echoed after its deadline never confirms). No new vector (C-002).

---

## Subtask T001 — Contract amendment and D93

**Purpose**: P2, contracts first. The frozen text must state the new rule before or with the code.

**Steps**:
1. In `docs/design/slice-1-contracts/surfaces.md`, section "The wake channel: agent-bus attach", step 3, find the paragraph that begins "Once the session is live, the running attach process compares any candidate". Replace only the sentence "A mismatch leaves readiness unreported and triggers a new confirmation request with a fresh nonce." with self-contained text to this effect:
   > A mismatch is discarded. It never starts readiness, issues no new confirmation request, and does not withdraw a confirmation already made. The process requests confirmation when it starts, unless its first comparison accepts its own outstanding enrollment nonce, and again when a launch-bound handle expires.
   Keep "It deletes the file on either outcome. Only equality confirms the channel, and that confirmation exists only in this process." and "A provider restart requires a fresh comparison in the replacement attach process, so a muted replacement cannot report readiness (R-04, R-21, R-28)." unchanged.
2. In `docs/design/slice-1-contracts/freeze.md`, append row D93 directly after D92 in the same table (no blank line between). Follow the D88/D90 four-column shape: ID; change; location; note. Content:
   - Change: a non-matching confirmation answer is discarded without a new request, before and after confirmation, so a backlog of prompts answered oldest first drains (agent-bus#192). Requests stay at process start (unless the first comparison accepts the process's own enrollment nonce) and at launch-bound expiry.
   - Location: `[Wake step 3](surfaces.md#the-wake-channel-agent-bus-attach)`; `internal/wake` live-check tests.
   - Note: freeze delta. The surviving rule "A provider restart requires a fresh comparison in the replacement attach process" is unchanged. Vector `attach-wrong-nonce`, R-21 and R-28 are unchanged and stay true. No schema, vector or store change.
3. Regenerate the pin: `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows -count=1`, then run `go test ./internal/contracttest/gates/ -run 'TestFreezeRows' -count=1` without the flag. Check `git diff internal/contracttest/gates/testdata/freeze-rows.txt` shows only the added D93 line.

**Validation**: freeze gate tests pass; the pin diff is one line.

---

## Subtask T002 — Bounded "no further message" helper

**Purpose**: a negative assertion must fail fast, never hang. On 2026-12-20, a probe showed `TestLiveWorkersWhileReadIsHeld` hangs the whole package to the test timeout when a positive wait never completes, because `awaitEvent`'s fatal leaves cleanup blocked.

**Steps**:
1. In `internal/wake/fakes_test.go`, add a method on `*testPeer`, for example `quiet(window time.Duration)`, that does `select { case msg := <-p.messages: p.t.Fatalf("unexpected MCP message: %s", msg.Method); case <-time.After(window): }`. Handle a closed channel (zero message) as a failure too. Do not print nonces in the failure text.
2. Size windows from the harness: at least two check ticks (`second/4` each) plus one heartbeat plus a scheduling allowance comparable to existing tests (see `TestLiveWorkersWhileReadIsHeld`'s `schedulingAllowance`).
3. Add a small helper that waits, with a local deadline, until the candidate file `channel/<C>.nonce` under the fake's state dir is gone, failing with a clear message on timeout. Reuse the path logic of `assertCandidateAbsent`.

**Validation**: used by T003-T005; never call `nextEvent` with a short context for a negative.

---

## Subtask T003 — Backlog case in TestWrongNonce (red first)

**Purpose**: FR-001, FR-002, FR-004, FR-006, SC-001. One owning test for "outdated answers are discarded and the current one still confirms".

**Steps** (in `internal/wake/confirm_test.go`):
1. Keep the start: `startBus(t, true)`, `f.policy(2, 4)`, `startPeer`, `handshake`, `first := confirmation(t, p.next())`.
2. For i in 1..5: generate a fresh secret with `cli.GenerateSecret`, `runCandidate(t, wrong)`, wait for the candidate file to disappear (T002 helper), then `p.quiet(window)`. After the loop assert `len(f.requestsFor("observation.report", "wake_readiness")) == 0`.
3. `runCandidate(t, first)`; `f.await("observation.report", "wake_readiness", 1)`; `assertCandidateAbsent(t, f)`; `p.quiet(window)` (no prompt after confirmation).
4. Finish as today (`p.input.Close()`, `p.finish(0, f)`).
5. State the guarded risk in a one-line comment above the test.

**Red check**: with the current code this test fails at the first `p.quiet` (a new prompt arrives). Capture the failing output to `~/agent-notes/agent-bus-go-p5/fix192/red.txt` (outside the repository) with `go test ./internal/wake/ -run 'TestWrongNonce' -count=1 -timeout 120s`.

---

## Subtask T004 — Confirmed-stays-confirmed test (red first)

**Purpose**: FR-003, S2, SC-002.

**Steps** (in `internal/wake/confirm_test.go`):
1. Start as in T003, confirm with the first handle, `f.await("observation.report", "wake_readiness", 1)`.
2. Write an outdated answer (a fresh secret, and in a second step the consumed first handle), wait for each to be consumed.
3. After the last answer is consumed, record `n := len(f.requestsFor("observation.report", "wake_readiness"))` and `joins := len(f.requestsFor("session.join", ""))` (check how `requestsFor` treats the subject argument for non-observation operations and use the matching form).
4. Require `f.await("observation.report", "wake_readiness", n+1)` (readiness continues), `p.quiet(window)` (no prompt), and an unchanged `session.join` count (a quietly failing `challenge()` must not pass the test).
5. One-line risk comment.

**Red check**: fails against the current code (readiness stops and a prompt arrives). Append to `red.txt`.

---

## Subtask T005 — Rewrite the two remaining old-rule tests

**Purpose**: SC-003. These pin the old rule; rewrite them, do not delete coverage.

1. `TestLiveWorkersWhileReadIsHeld` (`internal/wake/attach_test.go`): keep the held-inbox-read setup and heartbeats. After `runCandidate(t, wrong)`, wait for the file to be consumed, then assert no line arrives on `peer.out` within a bounded window (`select` on `peer.out` against `time.After`; if a line arrives, close its `written` channel before failing so the sender is not left blocked), and `len(observations) == 0`. Then `runCandidate(t, nonce)` (the original handle) and require the two readiness reports as today.
2. `TestLaunchReadinessKeepsChallengePrivate` (`internal/wake/launch_attach_test.go`): rewrite in full with controlled timing and a short reporting interval (replace the one-minute observation interval so the final renewal check can see a later report). Distinguish three events:
   - a wrong answer (the raw private challenge) written and consumed before expiry leaves the issued handle outstanding: no prompt and no observation within a bounded window;
   - that handle echoed at or after its deadline cannot confirm even though its private challenge is held, and a replacement prompt follows (expiry path, S1);
   - the replacement handle confirms; the observation authenticates the current launch and nonce exactly as the existing assertions check; re-echoing the consumed handle afterwards causes no prompt, and a later readiness report still carries the same `launch_nonce`.
   Keep every existing privacy assertion (no challenge in MCP output, command arguments or diagnostics; retry key and expired candidate never reused as a handle). `s.second` and `nonceDeadline` are fields you can set; derive the waits from them.

**Validation**: each rewritten test passes against the new rule and fails, within a bounded time, against the old rule.

---

## Subtask T006 — The rule change (green)

**Steps**: in `internal/wake/supervisor.go`, `live()` → `check`, change `} else if initial || found || expired {` to `} else if initial || expired {`. Add a two-line comment above it: a non-matching answer is discarded (TakeNonce already removed it); prompts are issued only at start and on launch-bound expiry (agent-bus#192, D93). Change nothing else in production code. `found` is still used by the match condition, so no unused-variable change is needed.

**Validation**: T003-T005 tests go green.

---

## Subtask T007 — Verification and evidence

Run, from the WP worktree, and save output to `~/agent-notes/agent-bus-go-p5/fix192/green.txt` (outside the repository):
1. `gofmt -l internal/ cmd/` prints nothing.
2. `go vet ./internal/wake/`.
3. `go test ./internal/wake/ -count=1 -timeout 300s` (all pass, including `TestAcknowledgeNonce` unchanged).
4. `go test ./internal/contracttest/gates/ -count=1`.
5. One untagged `go test ./... -count=1 -timeout 20m`.
6. Mutation check: restore the `found` term temporarily and confirm the T003, T004 and T005 tests fail within their bounded windows (no hang); revert. Record the result in green.txt.
7. Confirm NFR-003: the T003 test's elapsed time is under 10 s.

## Definition of Done

- The rule change is the only production edit; S1-S4 hold.
- surfaces.md, freeze.md D93 and the pin are consistent; `attach-wrong-nonce` untouched.
- Red evidence before T006, green evidence after, mutation check recorded.
- `TestAcknowledgeNonce`, `TestRestart`, `TestMutedReplacement`, `TestConfirmedAttachRejectsChangedBinding` and the launch-resume tests unchanged and passing.
- gofmt clean.

## Risks

- A negative assertion written with `awaitEvent` or `nextEvent` hangs the package: use T002's helper.
- Writing an answer before the previous one is consumed collapses the backlog (single overwrite-on-write file): always wait for consumption.
- CI timing on slow runners: size windows from the harness, as existing tests do.

## Reviewer guidance

Check S1-S4 against the code path, not just the tests. Check that every negative assertion is bounded, that each new or rewritten test would fail against the old rule, that the launch test distinguishes the three events, that the D93 row sits directly after D92 with a one-line pin diff, and that no handle or challenge appears in any failure message or log.
