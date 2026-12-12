---
affected_files: []
cycle_number: 1
mission_slug: program-messaging-01M9MAJM
reproduction_command:
reviewed_at: '2026-12-12T11:54:41Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP06
---

# WP06 round 1: doc and grammar test approved on their own (Claude Opus 5.5, 2026-12-12); reopened for one lead-ruled addition

The lead's lean-audit ruling (2026-12-12): add an owning test for message.send with neither to nor program, in WP06, as a test-only file. Add internal/messaging/send_selector_test.go: the request_invalid refusal at /to (reason missing), plus positive controls for to-only and program-only.
Rare review notes, no action: the notice-command check is a prefix match; indented fenced commands are skipped; <D> is used for two meanings; kind_not_allowed is not listed.
