---
affected_files: []
cycle_number: 2
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-07T02:09:07Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 follow-up: live-harness fold before the live run

Lead ruling 2026-12-07 02:08Z (discussion-21ee1531, charter §4), on worker A's pre-live blocker (discussion-50932bb2). Kent gave the live-run go in A's session on 2026-12-06; the run is held, and nothing has been pasted or spent.

TestHostedLive at 1862678 cannot carry the live runbook (live-run-draft.md). Fold all three changes, each with one test that fails before the change and passes after:

1. **(a) Run cap.** hostedRun caps the whole run at 15 minutes, with work stopping at 13 (cmd/agent-bus/hosted_create_test.go:98,102). Raise the live run cap to 120 minutes, keeping each prompt at 5 minutes.
2. **(b) Controller restart.** TestHostedLive starts the suite controller once and stops it at the end. O5 / NFR-005 needs a restart. Add a typed `restart` action that stops and restarts the suite controller, so O5 can run and the final stop stays clean.
3. **(c) Workspace.** The seat's approved workspace is the hosted-private-* directory, which also holds the suite root and the operator bearer. Give the seat its own workspace directory under the evidence parent, apart from the suite root and the bearer.

Implementer: Codex gpt-6.2-sol. Reviewer: worker B (Claude). Running with the current cap is refused.
