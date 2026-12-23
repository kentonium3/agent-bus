---
affected_files: []
cycle_number: 2
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T05:55:43Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 review, round 2

Reviewer: Codex gpt-6.2-astra, high effort, static read-only review of `af537f56`. Verdict: changes requested. Four of six findings closed; behaviours 2a, 2b and 2c conform to D113. Two rounds are used, so the lead decides how this package closes.

## Orchestrator's directions

1. **High, fix.** Every lock probe counts as an observation, including one from a look that is repeated because the file changed. Pass each of them, in order and with its own real time, to `AckWaitState`, so a held lock or another record always restarts the count. Two looks still end the command: don't wait a third time. Test both sequences from the report: A free, then B, then A free; and A free, then A held with a changed deadline, then A free. Both give `saving`, the current deadline and no command.
2. **Medium, fix.** When the final target has another origin, an error found under the old origin must not be returned as it is. Check once more under the new origin: return an error that still applies there, otherwise `credential_missing`. No loop. Test the unsafe lock case, and that a corrupt wait file is still reported after an origin change.
3. **Low, fix.** Assert the number of pauses in the four first-look cases and their second-look counterparts.
4. **Low, fix.** Make the cancellation test deterministic: the gap ends with the context already cancelled, and the result is `interrupted` with no second probe.
5. **From 2a, add one test.** A valid wait file with no attach running that names a corrupt record gives the record's error.

Nothing else changes.

## Codex's report

CHANGES REQUESTED

| First-review finding | Status | Round-two result |
|---|---|---|
| 1. Wrong replay command | **Open** | A single switch to B is handled correctly, including B’s deadline. An observed A → B → A switch can still produce a premature replay command. |
| 2. Session saved during the first look | **Closed** | Status resolves the target again. The new tests require exactly one normal request and zero pauses, including when the record has been removed or its lock is held. |
| 3. Origin change and pending-join removal | **Open** | The origin check prevents an old-origin command, but an old-origin lock error can still escape. Declined pending-join half, wrong advice beyond the interval between reads? **No.** |
| 4. Behavior of other commands | **Closed** | Only the typed `wake status` command enables the local answer. The enrollment and supervisor regressions exercise their internal calls beside a corrupt wait file. I found no change to another command. |
| 5. Cancellation at timer delivery | **Closed** | Both select branches reach `ctx.Err()` before the second look. The implementation is correct. The new test has a coverage limitation below. |
| 6. Secret-fixture assertion | **Closed** | Each marker must appear in its designated fixture. A duplicated bearer can no longer mask a missing proof, nonce, or retry key. |

**2a. Conforms.** A valid stale wait file that names an unreadable acknowledgment gives the journal’s error even after attach exits. D113 explicitly makes an unreadable named record an error. The existing no-attach test corrupts the *wait file*. Add the corresponding case with a valid wait file and a corrupt *record* to pin this precedence. [Slice 4a D113:137](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/docs/design/slice-4a-contracts/surfaces.md:137) · [attach_wait_test.go:1057](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:1057)

**2b. Conforms.** When all four looks change underneath the reader, `busy` with a one-second retry hint is a valid answer to an indeterminate observation. Four is an implementation bound. The test checks the code, hint, exit status, exact look count, zero pauses, and zero bus requests. [Wake status response schema:26](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/docs/design/slice-4a-contracts/schemas/cli/wake.status.response.schema.json:26) · [attach_wait_test.go:889](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:889)

**2c. Conforms.** Once the first look restarts and observes B free, a second free observation of B a full second later justifies `needs_action` and B’s command. If B first appears during the confirming look, only one free observation of B exists and the answer is `saving`. [Slice 4a D113:125](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/docs/design/slice-4a-contracts/surfaces.md:125)

**High — A retry can erase an observed reset.** The first look sees A free. During the gap attach switches to B. The confirming look probes B, sees the file return to A as B finishes, and retries. Only the two successful A observations reach `AckWaitState`, so status prints A’s command after just one free observation since B. The same defect occurs if the confirming probe sees A **held**, a shorter deadline causes a retry, and the retry sees A free. Carry both kinds of reset across retries. In either case return `saving` with the current deadline and no command. Add a regression for each sequence. [attach_wait.go:176](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:176) · [Slice 1 D113:2503](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/docs/design/slice-1-contracts/surfaces.md:2503)

**Medium — An old origin’s lock error can reach the new profile.** During the gap, change the origin from X to Y and make X’s attempt lock unsafe. Both the wait file and the record remain readable. A lookup for Y rejects X’s record before touching its lock. The confirming look still uses X, gets `unsafe_location`, and skips the final origin comparison because `err != nil`. Y receives X’s lock error instead of `credential_missing`. When the origin changes, re-evaluate whether the error applies under the final origin. Preserve genuine wait-file and record-read errors. Add this case to the origin-change test. [attach_wait.go:234](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:234) · [unfinished_ack.go:127](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/unfinished_ack.go:127)

**Low — Four first-look tests can pass one second late.** The attach-exit, expiry, file-removal, and `waiting=false` cases assert only the eventual `credential_missing`. An implementation that misses the change on the first look, pauses, and catches it on the second still passes. Assert zero pauses for each first-look case and one for its second-look counterpart. [attach_wait_test.go:816](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:816)

**Low — The cancellation regression does not guarantee timer selection.** Forty trials with both channels ready can all select cancellation, allowing the old timer-branch bug to pass. Exercise timer completion deterministically with cancellation already effective before the second probe, and assert both `interrupted` and zero second probes. The other new test groups distinguish their expected outcomes from the original failures by static inspection. [attach_wait_test.go:1164](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:1164)

I reviewed `af537f56` statically. I did not run tests or contact a bus. The runtime exposes no more specific model identifier to me.

GPT-6