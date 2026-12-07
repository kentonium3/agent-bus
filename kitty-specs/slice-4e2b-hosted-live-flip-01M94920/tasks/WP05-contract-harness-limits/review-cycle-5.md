---
affected_files: []
cycle_number: 5
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-07T05:18:54Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 follow-up 4: live attach credential, uncertain-status skip, live join window

Lead rulings 2026-12-07 05:16Z, 05:17Z, 05:17:47Z and 05:18:35Z, on live runs r5 and r6.

r6 (Claude Code): pairing passed; the seat's clean config worked; the attach ran unprompted on the tagged build, then failed with `credential_missing`. r5 and r6 both showed the operator's `seat status` returning `state_conflict` about 30 s after dispatch.

1. **(c) Base credential in the live suite (harness, test-only).** A hosted join authenticates with the CLI home's Base credential, and the handle redeems on top: B confirmed this from contract-tests KL3, D79 and D64-D66. The live suite (cmd/agent-bus hostedSuite provision) installs only the operator credential. Provision a Base identity the production way, exactly as bootstrapHostedSeat does (internal/cli/hosted_shipped_refusal_integration_test.go:194-202): `identity issue --max-registrations 1 --expires-in-seconds 120 --secret-out <home>/registration`, then `identity register --registration-secret-file <home>/registration --provider <driver> --model <model>`, under the suite's machine label, with machine and provider labels matching the seat. Add the Base bearer to the live evidence scan's secrets. Add the lean-audit line: the offline gates never covered the live suite's attach credential path.
2. **(a) CLI status on an unredeemed `uncertain` hosted seat (product, WP05's W1 area).** At the join deadline, an unredeemed seat moves starting → uncertain (internal/membership/seat_evidence.go:153-161). W1's guard (internal/cli/seat_evidence.go:234) covers only `starting`, so status sends a report the hosted gate refuses (state_conflict). Guard: hosted && redeemed explicitly false && state in {starting, uncertain} → return the view, no report. An omitted field keeps the old behaviour. **D80 amendment (in-mission, lead 05:18:35Z):** widen D80's third-column text from 'starting' to 'starting or uncertain, unredeemed', as a dated addition citing the ruling and r5/r6; re-pin with the repo's own freeze and pin tooling. If re-pinning needs a hand edit to a spec-kitty-registered digest, stop and report.
3. **(b) Live join window.** The live suite's policy sets launch_join_seconds = 300 (production has no default; it's required policy). This is test policy, stated in a comment; offline suites keep 30.

Tests (red at 02923f5, green after): the live-suite attach join gets past credential selection; status on an unredeemed uncertain hosted seat returns ok/uncertain with no report sent, while a forced report is still refused and session stop still releases it; the live suite's join window is 300.

Implementer: Codex gpt-6.2-sol. Reviewer: worker B (Claude), two rounds.
