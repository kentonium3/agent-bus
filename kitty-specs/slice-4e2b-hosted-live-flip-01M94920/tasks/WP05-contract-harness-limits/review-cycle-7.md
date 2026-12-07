---
affected_files: []
cycle_number: 7
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-07T06:24:24Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 follow-up 4b: the two new cmd tests must skip without their env

Lead ruling 2026-12-07 06:23:57Z (discussion-bc435671), on A's v-WP05j report. B's notes are in discussion-6d32f974.

v-WP05j at 787c8e5 is green in every CI-mirrored step. It is red only in the lead's extra rule, 'hostedintegration ./... with no fixture env'. There, TestHostedSuiteAttachJoin and TestHostedUnredeemedUncertainCloseout FAIL at hosted_create_test.go:548 instead of skipping.

Fix (test-only, mechanical):
1. At the top of both tests, skip when their executables are missing: requireHostedExecutables(t), plus a local check for AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN, which both tests also need. Don't change the shared helper's meaning for TestHostedProviderSequence.
2. In ci.yml 'Test Slice-4 hosted integration', run each of the two selectors with -test.v and assert '--- PASS: <name>' (the grep -Fq pattern ci.yml:354-356 already uses), so a CI env slip can't hide them as a silent skip.

Checks: the targeted no-env run SKIPs both; the CI selectors with the env PASS (asserted); a full verify follows.
Implementer: Codex gpt-6.2-sol. Reviewer: worker B, a one-line check (third round allowed for this alone).
