---
affected_files: []
cycle_number: 5
mission_slug: slice1-gate-3os-01M8SJ76
reproduction_command:
reviewed_at: '2026-12-02T00:34:15Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP02
---

# WP02 reopened (cycle 5): lx-* lease margins (lead ruling 2026-12-02 00:33Z)

Check-in C stage A (PR #94, head ced75ae): besides the intended seed failure, Windows failed lx-begin-before-expiry (docs/design/slice-1-contracts/vectors/lease-expiry.json /vectors/4/steps/3), 401 session_expired where 200 was expected. Earlier, lx-lead-reads-renew (/vectors/6/steps/4) failed the same way. These are deliberate-expiry vectors that wait on the wall clock. Now that the gate blocks, they make Windows CI intermittently red.

Lead ruling: lengthen the configured leases AND the matching waits in lease-expiry.json for the lx-* deliberate-expiry vectors ONLY, keeping every before-expiry and after-expiry assertion semantically exact. Size the "before" margin at least 5x the slowest observed Windows step latency. Record it in freeze row D53 (docs/design/slice-1-contracts/freeze.md, after D52) and regenerate the pins. Re-verify with the local 3x stress run, then 3 consecutive green Windows runs at Check-in C.
