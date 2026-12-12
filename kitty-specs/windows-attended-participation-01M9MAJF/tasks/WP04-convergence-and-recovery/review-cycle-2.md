---
affected_files: []
cycle_number: 2
mission_slug: windows-attended-participation-01M9MAJF
reproduction_command:
reviewed_at: '2026-12-12T09:46:37Z'
reviewer_agent: claude:opus:reviewer
wp_id: WP04
---

# WP04 reopened for consolidation (not a code defect)

On 2026-12-12, `spec-kitty consolidate` refused lane-d as stale: "overlapping files ['internal/buildgate/gates_test.go']". WP04 (lane-d) and sibling lanes e, c, f each raised the `cli` size-budget line on their own.

This follows the printed remedy and the registry workaround (spec-kitty/spec-kitty#7754/#7755/#7780; follow-up #7800):
- reopen WP04;
- incorporate lane-e, lane-c and lane-f;
- resolve the budget line to the measured total;
- have it independently re-reviewed and re-approved;
- consolidate again.

No WP04 behaviour changes.
