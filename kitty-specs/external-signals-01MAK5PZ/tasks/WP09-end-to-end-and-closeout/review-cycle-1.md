---
affected_files: []
cycle_number: 1
mission_slug: external-signals-01MAK5PZ
reproduction_command:
reviewed_at: '2026-12-24T12:19:37Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP09
---

# WP09 review, round 1: two small test changes

Reviewer: Claude Opus 5.6, 2026-12-24. Implementer: Claude Fable 5.2. No product defect. The guide was followed on a scratch bus and is right. All but two spec rows have evidence.

1. **`TestSignalWakeDelay` runs alone** (blocking). On Windows CI `internal/e2e` already takes 172 to 287 s, and Go stops a package at 10 minutes. The new tests bring it to a projected 460 to 530 s. Add `t.Parallel()` as the first line. The reviewer tried it: the whole package on 2 processors passed in 201 s, largest delay 217 ms.
2. **FR-023 has no test** (a signal changes no work, wait, commitment, lease or stall). Put a before-and-after comparison in `TestSignalRestoreAndPolicy`: begun work and a declared wait, `work read` in both views, `wait list` and `commitment read` identical before an `urgent` under policy `all`, after it, and after both sessions acknowledge.

NFR-006 (all three systems) waits for GitHub CI.
