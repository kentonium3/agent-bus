---
affected_files: []
cycle_number: 1
mission_slug: slice-4e2a-hosted-lifecycle-01M919WP
reproduction_command:
reviewed_at: '2026-12-05T04:47:01Z'
reviewer_agent: claude:claude-sonnet-5-5:reviewer-renata
wp_id: WP05
---

WP05 review round 1 (Claude Sonnet 5.5, reviewer-renata): APPROVE WITH NOTES. Small pass, tests and docs only, ruled by the lead on 2026-12-05 at 04:46Z.
- L1: the exact-set test compares against a literal 7-string expectation, not against the product variable.
- L2 (provisional option (a), pending Kent): a known limit. Any file readable by the user can be sent to same-project bus peers without a prompt, via --body-file on message send, message reply and work finish. The audience is bounded by project membership. 4e.2b probes narrowing.
- P1/P2: the 4e.2b runbook note gains negative probes: an out-of-list command, a chained command, another argv0/PATH form, a pre-existing user-level allow, attach run exactly as the agent runs it, and the (b) question (can the matcher pin --body-file to "-"?).
- P3: the T3 getConfig launchArgs path is modelled in the double and unverified at the pin; it fails closed; a 4e.2b first-contact check.
- P4: operator escaping guidance, plus a known limit.
- Known limits 19+: L2, P4, R1 (TOCTOU, D73; the parent dir is not re-verified at check), R2 (only launchArgs compared), R3 (InstallHostedPreallow has no non-test caller; the 4e.2b runbook must list wiring it as a prerequisite), R4 (every write failure reports unsafe_location).
