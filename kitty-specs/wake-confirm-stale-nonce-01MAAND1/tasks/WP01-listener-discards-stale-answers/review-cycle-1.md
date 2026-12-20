---
affected_files: []
cycle_number: 1
mission_slug: wake-confirm-stale-nonce-01MAAND1
reproduction_command:
reviewed_at: '2026-12-20T21:57:25Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1 (2026-12-20)

Reviewers: Codex gpt-6.2-astra, reasoning effort high, read-only (the review that counts; different vendor from the implementer, Claude Opus 5.5). reviewer-renata brief on a general-purpose Sonnet 5.5 agent (an extra review).

Verdicts: Codex reject; renata approve. Both: the production change is the only production change, and S1-S4 hold.

Blocker (Codex 1, likely): TestLaunchReadinessKeepsChallengePrivate reads the replacement prompt before echoing the first handle, so the echo is a plain mismatch. A regression that dropped the `!expired` term from the match condition would still pass. The sleep is not tied to the real deadline. Fix: run the test under testing/synctest, put the first handle in place after the last pre-expiry check, advance to the expiry check, and require it to consume the answer and issue a replacement before any readiness report.

Notes to fold in:
- Codex 2 / renata 3: the final replay select can accept an already-buffered report. Settle with the fake clock, assert no pending prompt, then advance one observation interval and require a new report carrying the current challenge.
- Codex 3: no session.join count in the confirmed-listener test. Not adopted: without a launch binding challenge() makes no bus request, so the count cannot change and the assertion would be vacuous. The prompt silence and continued readiness checks cover S2.
- Codex 4: add per-test timing evidence for TestWrongNonce under NFR-003 (0.80 s, 3 runs, already captured; re-captured in round 2).
- renata 1: synctest removes the timing flake risk in the launch test.
