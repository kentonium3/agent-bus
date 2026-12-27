---
affected_files: []
cycle_number: 1
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T12:16:58Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP07
---

# WP07 review round 1 (2026-12-27)

Verdict: APPROVE from reviewer-renata (Claude Opus 5.5, a same-vendor review; the implementer was Fable 5.2), with one cheap test fold. Full notes are in reviews/wp07-review-1.md. This is a test-only round.

1. **Plausible.** internal/install/seatadd_test.go:711: the over-48-character case checks only the code `usage_invalid`. The generic input refusal returns the same code with null data, so the test can pass for the wrong reason.
   - Fix: one assertion that the refusal's data is `{pointer: "/seat", reason: "format"}`.

Known limits, with no change:
- seatadd.go:144: with a long workspace path, a choice command could exceed maxLength 400.
- seatadd.go:150: `choice_required` would word the two-checkpoint refusal better than `state_conflict`.
- Two concurrent no-seat adds with the same recipe end up as one seat; no data is lost.

Run ./internal/install/ and gofmt -l, then move to for_review.
