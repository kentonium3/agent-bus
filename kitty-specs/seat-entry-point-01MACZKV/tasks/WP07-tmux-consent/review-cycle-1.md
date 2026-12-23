---
affected_files: []
cycle_number: 1
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-21T23:21:46Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

# WP07 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-21. Implementer: Claude Fable 5.2.

## Blockers
- R1-1 (security): `internal/launcher/consent.go:55`. Target the launched provider's stable tmux pane ID for capture, send and verify, not `=ab-<launch>:`, which resolves the active pane each time. If the pane is gone, return an error. Add an active-pane switch case to the private-tmux test.
- R1-2 (security and correctness): `consent.go:63`. Use two predicates.
  - Before sending, require the complete selected-choice row (the whole line, not a substring).
  - After sending, require the prompt text to disappear from that same pane.
  - Add a quoted-line case and a changed-selection-after-Enter case to TestConsentVisiblePaneOnly.
- R1-3 (timing): `consent.go:58`.
  - Apply one 30-second deadline to the whole operation, including tmux command runtime, and spend the remaining budget on post-send verification.
  - If a sent key cannot be verified, keep the error.
  - A first match on the last poll must still verify.

## Notes (cheap; fold)
- R1-4: pin the expected poll count to 30 in the owning test, rather than reading `consentPolls`, and exercise the production deadline and cancellation path.
- R1-5: drop the fake-provider unit test's ready-file checks for `none` and `scrollback`, which the handshake test already owns. Keep its wrong-input and bare-Enter assertions.

## Not a WP07 defect
- The recorded review range `b7919f75..5bf67b12` includes merge `717158fb` (spec-kitty status files from the mission branch). The implementation commit `717158fb..5bf67b12` alone passes the file allowance.
