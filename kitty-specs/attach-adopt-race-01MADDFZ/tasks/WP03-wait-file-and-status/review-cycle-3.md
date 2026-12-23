---
affected_files: []
cycle_number: 3
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T06:14:02Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP03
---

# WP03, limited check of the two round 2 fixes

Reviewer: Codex gpt-6.2-astra, high effort, static read-only check of `f72e8e23`. The medium finding is closed. The high finding is still open: the reread after a probe can see another record, and that sighting isn't counted.

## Orchestrator's direction

My round 2 direction (count every probe) was the wrong shape: it needs every sighting to be listed, and one was missed again. Replace it with a rule that doesn't depend on a list:

- `needs_action` requires that the second pass was clean: its first look was not repeated, because the reread found the file unchanged. If any look of the second pass had to be repeated, for whatever reason, the answer is `saving` with the current deadline and no command (or no wait, or `busy`, as today). The next `wake status` starts afresh.
- The two observations given to `AckWaitState` are then the last look of the first pass, whose file was unchanged at its reread, and the only look of the second pass. Keep the times as they are now: the earlier look counts from its end, the later one from its start.
- A lookup that found no unfinished record is never an observation of a free lock.
- Remove the list of looks and anything else this makes unnecessary. The code should get shorter.

Tests: keep the existing sequences. Add A free, then in the second pass A free with the reread seeing B, then A again: `saving`, no command. Add the case where the lookup of B finds nothing, and B then appears unfinished. Both must fail on `f72e8e23`, or say why one can't. Nothing else changes.

## Codex's report

**High — OPEN.** The confirming look can still lose a record change. The first pass sees A free. A second later, the confirming pass probes A free, then rereads the wait file and sees B. That triggers a retry. If the file names A again before the retry starts, the retry probes A free. The history contains three A observations and omits B, so status gives A’s replay command after only one free check since it saw B. A held lock observed by an actual probe does survive the retry. [attach_wait.go:181](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:181) · [attach_wait.go:187](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:187)

The timing calculation is conservative. It measures from the end of an earlier lookup to the start of the final lookup using real time, so a slow lookup cannot inflate the gap. A gone B correctly breaks a run of A observations. However, the code also records B as free when `found` is false, even if the lookup returned before probing B’s lock. If B later appears unfinished under that reference, the missing lookup can count toward replay. [attach_wait.go:175](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:175) · [attach_wait.go:265](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:265) · [unfinished_ack.go:105](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/unfinished_ack.go:105)

**Medium — CLOSED.** When the final target names a different origin, status checks once under that origin and replaces the old lookup error with the result. A genuine new-origin error is returned. A clean lookup gives `credential_missing`. The origin check precedes the attempt-lock probe, so the old origin’s unsafe lock cannot supply the new origin’s error. [attach_wait.go:247](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait.go:247) · [unfinished_ack.go:127](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/unfinished_ack.go:127)

**Tests without the fix.** I compared `f72e8e23` with its parent by static inspection only.

- **High.** Both B-switch cases, the held-lock case, and the slow-first-lookup case would fail against the parent. The slow-second-lookup case would pass. Neither B-switch case puts B solely in the validating reread, which is the sequence still open. [attach_wait_test.go:895](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:895) · [attach_wait_test.go:919](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:919) · [attach_wait_test.go:946](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:946)
- **Medium.** The old-origin unsafe-lock case would fail where it runs on non-root Unix. Corruption introduced only on the new-origin read would also fail. The already-corrupt wait-file case would pass because the old lookup sees the same corruption. [attach_wait_test.go:1061](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:1061) · [attach_wait_test.go:1076](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:1076) · [attach_wait_test.go:1084](/home/kgale/src/agent-bus-w6/.worktrees/attach-adopt-race-01MADDFZ-lane-c/internal/cli/attach_wait_test.go:1084)

gpt-6.2-astra