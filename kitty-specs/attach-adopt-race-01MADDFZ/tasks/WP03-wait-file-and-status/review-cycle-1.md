---
affected_files: []
cycle_number: 1
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T05:23:40Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03 review, round 1

Reviewer: Codex gpt-6.2-astra, high effort, static read-only review of `a2496b03`. Verdict: changes requested. The corrupt-file decision with no attach running is confirmed right.

## Orchestrator's directions

1. **Fix.** An observation must describe one moment. After the lock probe, check again that the wait file still names the same record, that the attach lock is held and that the deadline hasn't passed. If the file changed, observe again with a small bound, as WP02's lookup does. The shared decision then gives `saving` for a different record, with that record's own deadline and no command. Test the switch during the second pass, with different deadlines.
2. **Fix.** Before returning "no session" or `saving` after the first observation, resolve the target again. A session saved meanwhile sends the normal request, once. Test promotion before and after the record is removed.
3. **Fix the origin half only.** If the final target resolution reads a different origin from the one the record was checked against, there is no wait to report. Don't add a second pending-join check against the same store read: a session saved meanwhile is already caught by point 2, and what remains is a gap of microseconds that no check can close. Say so if you find a case where it gives wrong advice.
4. **Fix.** The local answer belongs only to the `wake status` command that a person or agent runs with a conversation. Internal calls (`enroll advance`, `readWakeStatus` in `internal/wake/notify.go`) keep `credential_missing`. Use the smallest existing distinction you can find. Add the enrolment regression test, and one for the supervisor's call.
5. **Fix.** Check the context after the gap, before the second pass, with a test where both are ready.
6. **Fix.** Assert each marker in its own fixture. Name the category in the failure, never the value.

## Codex's report

CHANGES REQUESTED

1. **High — Status can give the wrong record’s replay command.** The second pass reads wait file A before probing A’s lock. Attach can publish B while A remains unfinished, then A’s lock can become free. Status gives A’s command even though B was current at the confirming probe. The deadline and attach lock are also checked before that probe. Revalidate the file, attach lock, and deadline after the probe. If B is now the valid wait, report `saving` with B’s deadline and no command. Add a test that switches to B *during* the second pass, with a shorter deadline. The existing test switches during the timer gap and gives both records the same deadline. [attach_wait.go:222](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:222) · [attach_wait_test.go:718](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:718)

2. **High — A session saved during the first check can yield `credential_missing`.** Initial target resolution sees no session. Promotion then saves the session and removes its pending join. The first lookup finds either the finished record or the missing pending entry, skips the timer branch, and returns the original refusal. A normal status request was already possible. Recheck the target before returning from the first observation, including the held-lock path. Test promotion during that lookup, both before and after record removal, and assert one normal request. [attach_wait.go:212](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:212) · [secrets.go:473](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/secrets.go:473)

3. **Medium — The second check can use the old profile origin or a removed pending join.** If the configured origin changes from X to Y during the gap, `reportedWait` still looks up X’s record. The final `target()` reads Y, but `noSession` accepts any nonempty origin and discards the fresh store. Status can give X’s command under Y. Use the configuration and bearer store from the same final target resolution to verify both the record’s origin and its matching pending join. Test a configuration-origin change during the gap. [attach_wait.go:223](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:223)

4. **Medium — `enroll advance` can emit a refusal outside its contract.** It sees a saved session, then makes an unbound internal `wake.status` call. If the session disappears between those reads, a retained corrupt wait file now makes `enroll advance` return `record_corrupt` instead of `credential_missing`. Its response schema excludes that code. Scope the local wait answer to the explicit conversation-status command. Replace the test requiring generic `Client.Call` to produce it with a regression for enrollment losing its session. [client.go:122](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/client.go:122) · [enroll.go:297](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/enroll.go:297) · [attach_wait_test.go:933](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:933)

5. **Medium — Cancellation can lose to timer delivery.** If both channels are ready when the goroutine resumes, `select` may take the timer and return `needs_action` on a cancelled context. Check `ctx.Err()` after timer delivery and before the second pass. The existing test returns a timer channel that never fires, so it cannot catch this ordering. [attach_wait.go:213](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:213) · [attach_wait_test.go:912](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:912)

6. **Low — The secret-fixture assertion can pass with a missing marker.** It counts total occurrences across files. The bearer occurs more than once, so removing the proof or nonce can leave the count high enough to pass. Assert that each marker occurs in its intended fixture and identify failures by category. [attach_wait_test.go:984](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:984)

**Lead conditions.** With stable inputs, status requires the exact unfinished acknowledgement and a local pending join for its conversation and intent. It scans every pending entry. Reading status preserves the intent and deadline even after expiry or record removal. The file can therefore carry the same deadline through A → B → A. `WriteAttachWait` is a replacement primitive. Taking the earlier same-intent deadline, expiring immediately on restart, retaining the file while any same-intent acknowledgement remains, and replacing it for a different intent are WP04 responsibilities.

**Other checks.** The file uses atomic owner-only publication, strict six-field decoding, and filename/conversation matching. A reader racing replacement can read a complete old or new file. Removal during the path check or open is handled as missing. Malformed and unsafe files carry the `attach` role. **The implementer’s `record_corrupt` decision with no attach running is correct** under D113’s explicit unreadable-file rule. [Slice 4a contract:137](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/docs/design/slice-4a-contracts/surfaces.md:137)

`AckWaitState` correctly resets on an observed held lock or a change of record. WP04 must retain the uninterrupted run of free observations long enough to span a second. Keeping only the latest two quarter-second polls would leave the wait in `saving` indefinitely. Status uses real elapsed time for that gap and the client’s logical clock for expiry. I found no separate regression in project/operator status, saved-session status, the supervisor’s bound `readWakeStatus`, or the MCP tools’ live-session binding.

I reviewed commit `a2496b03` statically. I did not run tests, so runtime behavior, cross-platform results, and test-first failures remain unverified. I made no edits, ran no Spec Kitty command, contacted no bus, and opened no real credentials.

GPT-6