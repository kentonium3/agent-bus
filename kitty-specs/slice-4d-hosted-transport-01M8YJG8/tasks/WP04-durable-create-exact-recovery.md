---
work_package_id: WP04
title: Durable create and exact recovery
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-009
- NFR-001
- NFR-002
- C-001
- C-003
- C-004
- C-005
planning_base_branch: feat/slice-4d-hosted-transport
merge_target_branch: feat/slice-4d-hosted-transport
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4d-hosted-transport. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4d-hosted-transport unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4d-hosted-transport-01M8YJG8
base_commit: ed1ca0c41874332e6184d2dfa47292611764e2b6
created_at: '2026-12-04T04:56:17.727282+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
- T022
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/hosted_create_integration.go
- internal/cli/hosted_create_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/seat_attempt.go
- internal/cli/seat_evidence.go
- internal/cli/hosted_create_integration.go
- internal/cli/hosted_create_integration_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Durable create and exact recovery

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Read the mission's [specification](../spec.md), [plan](../plan.md), [data model](../data-model.md), [research](../research.md) and [quickstart](../quickstart.md). Follow the 19:03Z scope and the post-plan review's owned-hook and open-attempt amendments. WP01 supplies the frozen D74 contract, WP02 supplies the tagged T3 client and double, and WP03 supplies the install fence and pairing loader.

## Standing rules (binding for this WP)

- **Lean rule.** Implement only the plan. Treat its Go line budgets as ceilings. Reuse 4b locking, retry-key handling, owner-file helpers, atomic publication and checkpoints. Avoid speculative abstractions.
- Use WP02's existing double in focused tests. The double covers only the RPCs actually used, with JSON literals, one fault hook and one command-ID map. Add no fault framework or second double.
- Keep C-001 and C-004 bounds. Hosted admission remains closed in shipped entry points. Attach, readiness, resume, stop, lost-reply closeout, queueing and the policy flip are outside 4d.
- Use the staged toolchain and cached modules offline against disposable suites. Keep the NFR-001 pairing bearer private and scoped to authenticated I/O. Never persist it in attempts, D74 or bbolt, pass it through child arguments or environment, or expose it in output, logs, status, errors or the request log.
- Never print the process environment. Report symbols, counts and matches only. Keep credentials, local paths, raw RPC payloads and machine endpoints private (C-003).
- Run `gofmt` on touched Go files before finishing and check that `gofmt -l` lists none of them. Use `kentonium3/agent-bus#N` in commit text for issue references. Never use a bare `#N`.
- WP01 alone owns contract and freeze-row changes. For any freeze update WP01 runs `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows` and `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`, then reruns both tests without the update flags. Route changes there and keep this WP within its `owned_files`.
- Codex implements, Sonnet reviews, with at most two rounds and a lean slice-end audit (C-005). Rank findings likely, plausible or rare and apply likely findings and any involving security or data loss.

## Objective

Create one T3 thread from a genuine owned hosted start intent through the tagged test seam. Persist the original caller IDs and equality guards before the first launch. Explicit reopen may send only the identical create and must verify exact thread identity. After confirmation or uncertainty, keep the local attempt and server reservation open for 4e.

## Context

`prepareSeatWrite` writes the hosted placeholder digest `hostedStartDigest`, the original mode and retry-keyed body. The existing `recovery.go` branch routes that saved body back into `seatWrite`, which reacquires the attempt lock. `dispatchSeat` is the terminal path. Keep it outside hosted execution.

The ordinary command, including a `hostedintegration` build, leaves the callback nil. WP05 alone installs it in the tagged command-test `TestMain` and adapts WP03's helpers into two CLI closures. Keep package dependencies flowing from install to CLI.

## Detailed Subtasks

### Subtask T017: Run the callback at the owned hosted exits (FR-006, FR-009)

- In `seat_attempt.go`, retain the stable attempt lock, original keyed request and authenticated controller transmit. Keep the explicit attempt-reference and same retry-key paths on that same saved intent.
- Require the genuine hosted digest. Invoke the configured callback after `ownedReservation` and before both the retained hosted `busy` return and the hosted settlement block. Gate on the owned receipt in both fresh and retained cases. Unowned, untrusted and failed receipt paths send zero creates.
- Persist the top-level attempt state `pending_reconciliation` on entry to the hook, before D74. A persistence failure prevents launch. Once D74 exists or the hook ran, return the hook result or a fixed refusal without `settledStartReply` or `record("settled")`. Keep the state open for confirmed and uncertain returns.
- Preserve the open state during a subsequent controller retransmission, including the early sent/request-outcome-unknown branch. Test the journal-only crash followed by an inconclusive receipt: the earlier persisted `pending_reconciliation` must survive with zero T3 creates. Missing ownership or a nil hook with D74 likewise preserves the fence.
- Keep the existing 4c hosted exits and historical replay for attempts without D74 or a hook invocation. Read `recovery.go` to verify its existing routing. No edit there is in this WP.
- Put the bridge and any setter in `hosted_create_integration.go` with `hostedintegration` on Linux/macOS. The common path defaults to nil and adds no flag, environment override, init installation, shipped command or route. WP05 installs the production-style test callback. WP04 focused tests can exercise the bridge and the hook with isolated fixtures.

### Subtask T018: Read the optional D74 journal at the existing v1 surface (FR-006, FR-008, NFR-001)

- In `seat_evidence.go`, keep existing v1 journal identity, attempt and epoch checks. Read both original D63 forms, with and without a terminal `target`, using the existing owner-file path and dispatch-end validation.
- Validate `hosted_create` when present. Require a closed, non-null object with exactly `command_id`, `thread_id`, `environment_id`, `target_fingerprint` and `request_sha256`. The first three are nonempty T3 identifier strings. The last two are lowercase 64-hex SHA-256 strings. Reject duplicate keys in the hosted object, unknown keys, wrong types, missing members and invalid values.
- A hosted journal is v1 with the original launch ID, attempt reference and hold epoch, with `dispatch_end` null and `target` omitted. It contains no raw payload or credential and remains owner-only. D74 amends D63 without changing journal or store version.
- Treat a terminal or legacy journal occupying the launch path as a fence, including the legacy form with no terminal target. Keep existing journal bytes after refusal. A missing journal with a dispatch marker, unsafe file, corrupt record or wrong attempt, launch or epoch cannot authorize a write.
- Cover both legacy examples, a valid D74 reopen and malformed or unsafe D74. Check symbolic `record_corrupt` and `unsafe_location` without leaking data from the path or record.

### Subtask T019: Enforce the original owner, target and pairing under the fences (FR-004, FR-006, NFR-001)

- Under the attempt lock, acquire the existing per-launch lock directly. Read the journal first, then read current authenticated seat status under lock. Unavailable status preserves the journal and prevents launch.
- Derive authority from the original owned receipt plus current seat view. Check suite tuple, seat, hosted backend and provider, original launch ID and mode, original hold epoch, absent operator hold and absent bound session. First publication requires `starting`. Matching D74 can also use the original unheld `uncertain` reservation after its join deadline.
- Take the shared 4c hosted-feature fence via the injected adapter. Then load the private pairing through the second injected closure and hold the fence through validation, durable writes, launch and lookup. No CLI import of install and no maintenance root lock in the dispatch path.
- Use the existing non-blocking shared fence behavior. `LockWithin(..., 0)` contention produces `installBusy` in the adapter. The bridge returns `busy`, the existing one-second retry hint and zero launch calls. Pairing and restore take the exclusive form in WP03. Release locks in reverse order.
- Use WP02's validated target binding and provider selection. Check the bound environment before using the credential, require matching config environment, and choose the unique eligible instance/model for the seat. Revalidate the current reservation, normalized approved launch account/UID and bound T3 selection before publication and immediately before the launch write.

### Subtask T020: Pin exact bytes and publish D74 before dispatch (FR-005, FR-006)

- Use WP02's fixed typed create encoder. The wire object has `commandId`, `threadId`, `projectId`, `title`, `modelSelection:{instanceId,model}`, `runtimeMode:"approval-required"`, `interactionMode:"default"` and `workspaceStrategy:{type:"root"}`. Leave `initialMessage`, `reuseExistingThread` and other optional launch members absent.
- On first dispatch mint unique caller IDs once. On reopen reconstruct the fixed-order typed payload from the current permitted inputs and the saved caller IDs. Never overwrite saved IDs with candidate or response values.
- Hash the stable typed JSON of the normalized approved launch account/UID alone to produce `target_fingerprint`. Executable, home, environment and provider/model identity are excluded from this fingerprint. The environment field and request digest independently guard the latter two.
- Marshal the fixed create struct and compute `request_sha256` over those exact bytes, including both caller IDs and both model selection fields. Insert those same bytes as raw payload JSON into the RPC envelope. Keep credentials, headers and request-correlation ID outside the digest and the journal.
- Before replay compare saved environment, target fingerprint and request digest in that order. Environment, target or ownership mismatch yields `state_conflict`. Changed request bytes yield `retry_key_reused`. Refusals preserve the fence and send zero launches.
- Atomically and durably publish mode-0600 D74, then persist the existing nested `dispatch.state: dispatching` marker with top-level `pending_reconciliation`, then send. Keep checkpoint observation at the durable journal and marker boundaries for WP05. Failed publication sends zero creates. If only D74 survived, validate and repair the missing marker under both locks with the original IDs. A marker alone authorizes no write.

### Subtask T021: Replay once and prove exact identity (FR-005, FR-007, C-001, C-004)

- Send at most one `orchestration.launchThread` per invocation under WP02's finite per-RPC deadlines. On explicit reopen, send the saved request before lookup. `resumed: false` is valid when the first execution never committed. `resumed: true` is valid on the accepted dedup replay.
- Require a valid create-only reply with the saved caller's `threadId`, projection and `resumed`, with `sequence` absent. After valid fresh or replayed launch, invoke `orchestration.getThreadProjection({threadId})` for the persisted ID. Require its direct projection's nested `thread.id` to match the saved caller ID.
- Use fixed symbolic diagnostics at the bridge. Map refused, missing or expired pairing and upgrade 401 to `re_pair_required` with “Re-pair with T3.” Map upgrade 426 to `version_unsupported` with fixed protocol-2 guidance. Map invalid exchange success/config to `response_invalid` before a possible launch write. Map discovery exhaustion, pre-create I/O timeout, unavailable or unhealthy provider and unknown auth to `could_not_check`.
- Map missing driver/model to `not_found`, disabled-only matches to `disabled`, selected-provider sign-in to `unauthenticated`, and eligible selection ambiguity to `state_conflict`. Keep WP02 errors transport-owned and typed. Keep integration-local result symbols out of shipped response/catalogue enums.
- A stalled or failed launch after a possible write, an incorrect create reply identity, and an exact lookup miss or mismatch return `outcome_unknown`. Use only the fixed timeout reason where applicable. A projection verification failure keeps the original pending keyed receipt, pending deliveries and D74, with zero replacements, releases or advance to readiness. The existing 4b join deadline can persist `uncertain` with the same reservation.
- Own the validated-reply-before-lookup checkpoint (analysis run 2 U2, 2026-12-04). Invoke a nil-by-default tagged checkpoint callback after the create reply validates and before `getThreadProjection`, using the same install rule as WP02's write-before-read checkpoint. Test offline that it fires once, after validation and before lookup, and that nil changes nothing.
- A confirmed identity also leaves the journal, open attempt and dispatch marker in place. Keep projection in memory. Do not report terminal dispatch completion, settle the start receipt, poll for recovery, search by title, launch a replacement, or gain any attach, readiness, stop or release authority.

### Subtask T022: Run focused coordinator and reopen checks (FR-006–FR-009, NFR-001, NFR-002)

- In `hosted_create_integration_test.go` exercise the real hosted `seatWrite` exits with owned, unowned and failed receipt controls and both providers through the shared WP02 double. Verify the hosted backend and digest, original intent and reused retry key and zero child or launch effects under nil hook.
- Verify both durable-write interruption points. After journal publication alone, reopen the same attempt and prove marker repair with saved IDs. After marker publication, replay the same IDs and bytes. Require 0 → 1 committed threads at both interruption points and after a pre-commit drop. Test failure to publish each record before wire I/O, and serialize two concurrent reopens under the same intent and original reservation.
- Cover post-hook reopen after a normal confirmed return and after an uncertain post-commit return. Read `pending_reconciliation` and `dispatching` from disk before reopening. Exercise both explicit attempt replay via `recovery.go` and retry-key reuse. Require 1 → 1 committed threads on post-commit reopen, including after a dropped reply or kill after valid reply in the WP05 vector. Round 3 (lead size ruling round 3, 2026-12-04; analysis run 9 I10): the post-commit dropped reply and both post-hook reopens are proven here in T022; the WP05 vector covers only the kill after valid reply and one pre-commit drop. In both pre- and post-commit cases, verify replay with the saved IDs and exact payload bytes before exact projection, ending with exactly one thread and zero messages.
- Check changed environment, launch account/UID, provider instance, model and candidate payload with zero additional launch calls. Include original reservation replacement, hold/epoch change, bound session, stale status, invalid journal and shared-fence contention. Verify changed executable identity still reopens. The double deliberately deduplicates by command ID without checking bus request equality.
- Cover direct projection success, correlated T3 projection Failure and wrong nested ID without replacement. Keep both D63 reopen forms, D74 parsing, busy-fence and typed-error symbolic assertions in the focused tests. Report only expected codes, counts and boolean comparisons. WP05 owns the integrated canary scanner and its self-test.
- Moved from WP02 (lead size ruling round 2, 2026-12-04): focused coverage through the shared double of pre-commit and post-commit launch loss, command-ID dedup, exact create encoding, direct projection and correlated Failure, and WP02's write-before-read checkpoint (fires once after the complete write and before any reply read; nil changes nothing). Add these as rows of the T022 tables, not new test functions. Measure before starting whether WP04 still fits its caps with them and report the number to the driver.
- Hand off the nil-by-default seam, the two closure inputs, publication boundaries and focused evidence to WP05. Use the managed offline harness for process kill/reopen, persisted uncertain state after the logical deadline, and same-fixture positive and closed controls there. Keep build-gate edits with WP05.

- **Acceptance amendment (lead ruling 2026-12-04, representative coverage for permutation families).** This supersedes the bullets above where they conflict. Representative rows: one changed-input row per refusal code (`state_conflict`: changed environment; `retry_key_reused`: changed payload); the launch account/UID change keeps its own row (identity binding for the hosted bearer); one malformed-D74 row and one unsafe-D74 row; each D63 form keeps a row; one interruption point per committed-thread transition (0 → 1 and 1 → 1). Provider instance and model changes are covered by the representative rows. Full rows stay, table-driven, for the shared fence across pairing load and every bearer use, terminal 426 with zero further requests, the three epoch-pin rows (hold then release fences, missing pin fences with zero creates, matching epoch publishes), the typed lookup miss (`outcome_unknown`, zero replacements or releases, no readiness advance), and the rows moved from WP02 (pre- and post-commit loss, dedup, create encoding, projection and correlated Failure, write-before-read checkpoint). Focused tests at most 315 lines.

- **Size amendment, step 3 (lead ruling 2026-12-04).** Focused tests at most 375 lines (mission tests at most 1,460, overall at most 2,380). Rows cut under one layer per behaviour, with where each stays proven: nil-hook, unowned and failed receipt controls → WP05 T026 `hc-hosted-create-closed-control` (shipped-path refusal table and the ordinary tagged command case); the retry-key dedup entry → existing `TestHostedStartUsesAdmissionAndKeepsReceipts` (`internal/cli/seat_start_test.go`, same-key reuse into `seatWrite` with the saved body resent). The explicit attempt-replay dedup row with two concurrent reopens, `nil-hook-with-journal` and every security row stay.

## Exact vector ids

- `hc-launch-lost-reply` and `hc-launch-lookup-reopen` exercise this coordinator end to end in WP05. WP04 supplies focused wired and direct coordinator evidence for those behaviors.
- `hc-hosted-create-closed-control` uses the nil-hook and installed-hook cases in WP05. All contract/vector definitions stay with WP01.

## Definition of Done

- An original owned hosted intent reaches the callback at the genuine `seatWrite` exits and remains replayable after each callback outcome. Closed and historical behavior stays intact.
- An owner-only D74 survives both local-write boundaries, preserves v1 legacy compatibility and fences the original attempt when evidence is unavailable or invalid.
- Exact replay sends only saved IDs and bytes, then verifies the nested thread ID. Changed inputs, busy fence and missing authority make zero additional launch calls.
- Focused tests pass offline on WP01–WP04, with fixed-symbol output and measured Go deltas ready for WP05.

## Acceptance commands

Run in the allocated worktree using the cached local Go toolchain. Use the planned `hostedintegration` focused selector and verify that it runs the new tests. WP05 runs the managed `contractclock` and `vectorgate --logical-time` acceptance with the real candidate and tagged command test executable.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
gofmt -w internal/cli/seat_attempt.go internal/cli/seat_evidence.go \
  internal/cli/hosted_create_integration.go internal/cli/hosted_create_integration_test.go
test -z "$(gofmt -l internal/cli/seat_attempt.go internal/cli/seat_evidence.go \
  internal/cli/hosted_create_integration.go internal/cli/hosted_create_integration_test.go)"
go test -mod=readonly -count=1 -tags hostedintegration ./internal/cli \
  -run '^(TestHostedCreate.*|Test.*DispatchJournal.*)$'
go test -mod=readonly -count=1 ./internal/cli
```

Record passing focused subcases for both legacy forms, both post-hook reopen results, journal-only recovery, non-blocking fence refusal, exact launch and projection, and changed-target and changed-payload controls. No live acceptance belongs to this WP.

## Known limits

- Lead ruling 2026-12-04 (epoch pin): a hosted receipt reopened from another machine or another CLI home has no epoch pin and is fenced with zero creates.
- WP04 review (Sonnet, 2026-12-04): a hold and release landing between the second pre-launch validation and the WebSocket write cannot be fenced atomically against T3; the window is bounded by the launch deadline. A crash between `recordIntent` and the epoch-pin write leaves no pin, which fences with zero creates.

## Size

Superseded (lead size ruling round 3, 2026-12-04): WP04 product at most 230 added lines (target 210) using the plan's round-3 reuse cuts; WP04 focused tests at most 275, as tables (raised to 315 by the T022 acceptance amendment, 2026-12-04). Come back to the driver before crossing either share.

Plan ceiling is 205 added CLI product Go lines and 20 added test Go lines. The baseline CLI size/gate is 5,732 / 5,920, with 5,937 projected and 6,116 illustrative. Report actual production and test deltas. WP05 owns measurement-based ceilings of approximately 3% headroom.

## Risks

- Falling through either hosted exit or downgrading an open attempt during an inconclusive controller retransmission loses the only safe reopen path.
- Reusing a T3 command ID without a byte-equality guard allows a changed request to appear successful. Independently assert zero additional launch calls on all refusals.
- An unguarded test installer or dependency cycle breaks isolation. Keep the CLI closure types on the CLI side and hand installation to WP05.

## Reviewer Guidance

- Trace both genuine hosted exits and `recovery.go` back to the same locked attempt. Inspect the durable order and absence of settlement on both hook results.
- Inspect the scope of the three equality guards and the immediate pre-write validation. Confirm nil-hook or unavailable evidence fences D74 without affecting ordinary legacy replay.
- Check focused evidence for both providers and scope the diff to the four owned CLI files. Confirm that the double and integration bridge cannot enter the default release graph.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on `kitty/mission-slice-4d-hosted-transport-01M8YJG8` and consolidate into `feat/slice-4d-hosted-transport`, which lands on `main` by PR. Execution worktrees are allocated per computed lane from `lanes.json`. Use the allocated worktree and follow the workflow's branch strategy.

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission slice-4d-hosted-transport-01M8YJG8
```
