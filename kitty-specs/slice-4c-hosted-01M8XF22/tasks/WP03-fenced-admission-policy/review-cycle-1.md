---
affected_files: []
cycle_number: 1
mission_slug: slice-4c-hosted-01M8XF22
reproduction_command:
reviewed_at: '2026-12-03T11:06:05Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

## Blocking finding

**Likely — disabling hosting fails while the controller is running.** At [internal/api/run.go:104](internal/api/run.go:104), `HostedSeatSnapshot` opens a second store handle. The running controller holds the exclusive store lock, so the snapshot returns `ErrServerRunning` even when no hosted seat blocks disable. The `hc-switch-disabled` vector exercises this case. Expose one authenticated snapshot from the running controller’s existing store, retain the stopped-suite path, and verify that disable succeeds with an empty snapshot and returns seat-specific guidance for a live blocker.

## Notes

- **Plausible — acknowledgement can change a retained hosted intent.** At [internal/membership/acknowledge.go:121](internal/membership/acknowledge.go:121), a seeded continuity intent with no launch ID can commit a refreshed policy digest before the retained-seat check. The later guard protects credentials and session binding. Check the retained seat before saving the intent and cover policy drift in the regression test.
- **Plausible — the evidence test can miss a partial mutation.** At [internal/api/hosted_admission_test.go:495](internal/api/hosted_admission_test.go:495), the first full seat snapshot follows the report, stop, and readiness requests. Compare the persisted seat and pending receipt before and after each request so a changed dispatch state or hold epoch is visible.

All 17 changed files are owned by WP03. I found no real OS service access in the changed tests, no path from manager output or environment values into the new responses or logs, and no public-hygiene violation under the project charter. I used the orchestrator’s recorded checks. The reported size overages are 99 lines for API and 29 for membership. The carry notes assign recalibration and integrated vector execution to WP04.

REJECT
