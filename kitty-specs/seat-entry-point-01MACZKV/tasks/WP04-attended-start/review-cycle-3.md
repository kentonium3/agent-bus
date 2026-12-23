---
affected_files: []
cycle_number: 3
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T00:43:58Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 round 3 confirmation: R2-2 incomplete (completion of R2-2, lead ruling m-xbf9vm1b4bjgz5yeuv6hb3v0gf)

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-21. R2-1, R2-3, R2-4 and R2-5 are resolved.

- R2-2 (launch authority): a receipt-only replay must never change a `settled` attempt to `sent`. That includes a lost reply and an owned `busy` reply, so that no later interactive retry can dispatch the provider. `internal/cli/seat_attempt.go:165` (send hook) and `:228` (replay return).
  - Extend `TestAttendedRetryKeepsAttemptWhenUnsent` (`attended_start_test.go:507`): after the `--json` replay, read back `settled`, then retry interactively against the same owned reservation and assert zero provider launches.
  - The test must fail on 923b7906.
