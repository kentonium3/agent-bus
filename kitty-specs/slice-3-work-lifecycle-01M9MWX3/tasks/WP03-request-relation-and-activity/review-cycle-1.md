---
affected_files: []
cycle_number: 1
mission_slug: slice-3-work-lifecycle-01M9MWX3
reproduction_command:
reviewed_at: '2026-12-12T16:57:29Z'
reviewer_agent: claude:opus-5.5:reviewer-renata
wp_id: WP03
---

WP03 review round 1 (Claude Opus 5.5 / reviewer-renata, 2026-12-12; the full review is at s3/review/WP03-review-r1.md): CHANGES REQUESTED.

Required:
- F1 (likely). related.go:33-35 and :60 treat the assignee as a party only while its session is idle or working with a live lease. A gone assignee (lease lapsed) makes every related send return not_found. That also breaks WP04's cancellation notice, which goes through publishRelated. Fix: the assignee is a party whenever its session exists in the project and is not left or retired. Keep the liveness check on the requester side only. Add one vector step.

Folded (cheap):
- F2 (plausible). When the requester is gone and there is no current lead, the assignee's own related send returns role_vacant (a catalogued code), not not_found. Add one known-limitation line.

Carried forward, not in this round: F3 to WP04, F6 to WP08, F4 and F5 as known limitations.
