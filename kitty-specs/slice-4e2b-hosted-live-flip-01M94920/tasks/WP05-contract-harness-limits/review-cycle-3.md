---
affected_files: []
cycle_number: 3
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-07T03:37:19Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 follow-up 2: operator-read cap for the live harness

Lead ruling 2026-12-07 03:36Z (discussion-95896983, charter §4), on A's blocker discussion-7bfae54c.

Live run 1 (Claude Code) went red at 43587b3 with `hosted_live_test.go:90: setup_unconfirmed` (316.92 s); 0 provider turns. cli.ReadHostedTTY gives up after 6000 polls x 50 ms = 5 min (internal/cli/hosted_tty.go:48). The operator's setup between 'private-unrecorded' and 'ready' took longer. The same cap would end the run at the restart/observed prompt, which waits through the whole live procedure (about an hour).

Fix (a'): the harness's two operator reads, 'ready' and the restart/observed loop, wait up to the remaining run cap (bounded by the 120-min run cap). ReadHostedTTY's default stays as it is for shipped callers (hosted pair's no-echo reader). Pass the cap from the harness only, so the shipped binary is identical: no change to non-test files under cmd/ or internal/. If that can't be done without changing shipped behaviour, stop and report.

One test that fails before and passes after: an operator read past 5 min succeeds under the larger cap, using an injected poll count or clock, with no real wait.

Implementer: Codex gpt-6.2-sol. Reviewer: worker B (Claude). Test-only change.
