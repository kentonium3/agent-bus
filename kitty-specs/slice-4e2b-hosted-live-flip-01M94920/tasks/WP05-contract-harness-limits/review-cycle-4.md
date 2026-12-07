---
affected_files: []
cycle_number: 4
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-07T04:13:55Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 follow-up 3: no 5-min reader on any operator prompt

Lead ruling 2026-12-07 03:57Z item (2), after live runs r2 and r3 (both red at pairing, 0 turns): no operator step may expire on Kent, teardown included. B's check of 04:13Z (O1) found that da65eb2 still uses the 5-min hostedLivePrompt (cli.ReadHostedTTY) for 'private-unrecorded' (hostedLivePrerequisite), every hostedPhaseRows row prompt (step 29, about 25 rows relayed from chat), and the teardown 'revoked' and 'removed' prompts.

Fix: route every Kent-facing read in TestHostedLive through hostedOperatorPrompt, which is bounded only by its context: the work context, or the verify context for teardown. Only the shipped hosted pair's hidden code prompt keeps its own 5-min reader. One owning test, red then green: extend TestHostedLiveGuardOperatorRead (or the phase-row test) so a row prompt, or the teardown read, survives a wait past 5 min with injected I/O. Test files only; the shipped source stays identical.

Implementer: Codex gpt-6.2-sol. Reviewer: worker B (Claude). One round.
