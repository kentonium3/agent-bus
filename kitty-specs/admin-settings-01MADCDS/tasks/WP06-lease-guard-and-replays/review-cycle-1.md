---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T11:46:57Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

# WP06 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 0b0acc1b. Implementer: Claude Fable 5.2. No renewal writer can move a stored deadline earlier. All four blockers concern replays and are accepted.

1. **Rotated credential** (`sessions.go:355`, security). An old join attempt replayed with the base credential can keep extending a session after `identity.renew` rotated its credential, because that rotation keeps the incarnation. Before a base-authenticated renewal, check that the join's prospective bearer hash is still the session's active credential. Otherwise return the saved session and deadline, with current timers.
2. **Launch-channel confirmation** (`sessions.go:318`). Its first call reads readiness without renewing, but its exact retry now extends the lease. Exclude it from renewal and keep its existing expiry and readiness projections.
3. **Only the deadline changes** (`sessions.go:327`). A replay must return the original reply with only `lease_deadline` patched, plus the current `expiry` as today. It must not show later presence or `last_notified_at`. Test: change presence between the original and its retry.
4. **Clock at write time** (`sessions.go:359`). A base-authenticated replay can start before expiry and write after it. Sample the service clock just before the write, require the stored deadline to be later than the sample, and use the sample for the renewal. If it has passed, return the saved result.

Small item: `renew_test.go:428` calls `endLease`, which mission B removes. If the seat-evidence entry point that both versions share can drive the test, use it; otherwise leave it for the merge.
