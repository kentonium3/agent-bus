---
affected_files: []
cycle_number: 2
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T00:28:59Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review, round 2: changes requested (narrow third round, lead ruling m-vjn8o9r7e0vxi2j2tu4kx8u1fp)

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-21. Implementer: Claude Fable 5.2. Full review: c-wp04-review2-out.md.

Resolved: R1-1 (safe default), R1-2, R1-3, R1-8 and N1-N3. Fix exactly these five, each with a test that fails before the fix:
- R2-1 (R1-4 on retry): `start --attempt REF` must run the machine check against the saved intent's seat before the retry POST. `internal/cli/seat_attempt.go:144`.
- R2-2 (R1-5): a pre-send failure, such as the bus being offline, must keep the attempt's prior state rather than mark it settled. Receipt-only replay must be unable to reserve or dispatch; a later `--attempt REF --json` must not skip preflight and spawn. `seat_attempt.go:144`, `:210`.
- R2-3 (R1-6): write the completed journal with `WriteAtomicStrict`, so a durability failure on Windows reaches the abort path. `seat_attempt.go:484`.
- R2-4 (R1-7 regression): on a joined attended seat, reject `--new` with the frozen `state_conflict` before acting on the shared decision (no already_running, no stop first). `start_decision.go:135`, surfaces.md:414.
- R2-5 (test): the survival test's cleanup must not kill a numeric pid after the provider has been reaped. Give the fixture a controlled exit (close its input) and wait for `done` before teardown. `attended_start_test.go:278`.

Anything new that Codex raises in the confirmation is a note, not a blocker, unless it is a security or identity defect.
