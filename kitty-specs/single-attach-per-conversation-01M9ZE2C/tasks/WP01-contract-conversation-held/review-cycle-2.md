---
affected_files: []
cycle_number: 2
mission_slug: single-attach-per-conversation-01M9ZE2C
reproduction_command: spec-kitty agent tasks move-task WP01 --to approved --mission single-attach-per-conversation-01M9ZE2C --agent codex:gpt-6.1-sol:reviewer-renata
reviewed_at: '2026-12-16T13:19:45Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP01
---

Approved by codex:gpt-6.1-sol:reviewer-renata: approval:WP01

# WP01 review, round 2 — Codex gpt-6.1-sol (read-only), 2026-12-16

1. **RESOLVED — proof ownership accepted.** `docs/design/slice-1-contracts/vectors/cli-attach.json:1642` accurately limits the vector’s claim and assigns zero-request verification to WP02. Holding the lock in the test process isolates duplicate traffic; a request-recording server can detect even read-only requests. This is an acceptable single owning test and avoids interference from holder heartbeats. The WP02 test is absent from this checkout, so its implementation remains unverified.

2. **RESOLVED.** `internal/contracttest/validate/coverage.go:131` checks the absolute expectation pointer against accumulated substitutions before granting literal CI coverage. That includes substitutions from enclosing steps. The regression at `internal/contracttest/validate/validate_test.go:716` covers the reported false-credit case.

3. **RESOLVED.** `internal/contracttest/validate/semantic.go:61` validates `stderr_code` before the envelope-only early return, rejecting uncatalogued literals and directly substituted values. `internal/contracttest/validate/validate_test.go:710` covers the misspelled-code risk.

**New defects:** None identified in the fix.

Read-only inspection only; tests were not executed. No files edited or Spec Kitty commands run.
