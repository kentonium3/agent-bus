---
affected_files: []
cycle_number: 4
mission_slug: slice1-gate-3os-01M8SJ76
reproduction_command:
reviewed_at: '2026-12-01T22:44:10Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP02
---

# WP02 reopened (cycle 4): Check-in B run 2, lease-timing flake; systematic sweep by lead ruling 2026-12-01 22:43Z

Run: PR #94, run 46760110945, head 48c8998. Windows slice-1: 317 passed, 3 excluded, 0 gaps, 1 failure. The DACL fixes worked.
- lx-lead-reads-renew (docs/design/slice-1-contracts/vectors/lease-expiry.json /vectors/6/steps/4): 401 session_expired where 200 was expected.
That's 4 distinct Windows timing flakes across 3 runs (msg-role, attach-restart, attach-restart-expired, lx-lead-reads-renew).

Lead ruling: a systematic lease-timing sweep. Inventory, classify, fix the harness class at the root, and stress-test locally under injected slowness. Hosted runs confirm; they don't discover. Include #85's Windows wake flakes if they share the cause. Lease-expiry-dependent vectors drive time through the harness clock or a configured lease, never wall-clock sleeps on the runner. If lx-lead-reads-renew is PRODUCT, stop and report before fixing.
