---
affected_files: []
cycle_number: 2
mission_slug: slice-5-status-operations-01M8MM1N
reproduction_command:
reviewed_at: '2026-11-29T23:50:16Z'
reviewer_agent: claude
wp_id: WP14
---

# WP14 round 3, narrow, by lead ruling at the cap (2026-11-29 23:49Z)

R2-1 (the astra re-check, R1-1 residual). A damaged bbolt page can panic inside bbolt (cursor.go:286) during the pre-restore inspection of the live store, before the sha256 fallback is reached, so a badly corrupt store still blocks restore.
Fix: recover a panic ONLY around the pre-restore READ-ONLY inspection of the live store. Treat it as unreadable and use the existing sha256-with-generation-0 fallback. NEVER recover panics around writes, the candidate, or the reset itself.
Test: a page-corrupted live store.db fixture (valid header, damaged tree page, so that inspection panics) is restored successfully, and a panic during the reset is NOT swallowed.
No other change. R1-3's remaining window is accepted as a NOTE and goes to a slice-6 follow-up (lead ruling).
