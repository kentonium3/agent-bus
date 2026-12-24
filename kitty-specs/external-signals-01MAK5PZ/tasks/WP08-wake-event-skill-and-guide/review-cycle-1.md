---
affected_files: []
cycle_number: 1
mission_slug: external-signals-01MAK5PZ
reproduction_command:
reviewed_at: '2026-12-24T07:33:09Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP08
---

# WP08 review, round 1: one change requested

Reviewer: Claude Opus 5.6, 2026-12-24. Implementer: Claude Fable 5.2. The wake code, its tests and the skill section are sound.

## 1. The daily test can end a real warning (blocking)

`docs/operator/external-signals.md`, step 5, says a `clear` is safe to run every day and tells the admin to schedule it. If the scheduled `clear` runs during a real outage, the bus settles for 120 seconds and then tells everyone that mains power is back. A UPS hook reports changes, so nothing would correct it. The advice came from the plan, which was wrong.

**Fix:** a scheduled check must ask the UPS for the real state and report that level, as the boot report does. Say plainly never to schedule a fixed `clear`. A one-off manual `clear` is fine as a setup test, once the admin has checked that the power is on and no warning is open. Repeating the current level is harmless.

## 2. Small, same edit

`chown` and `chmod` in step 3 need the right account: after `chown`, only root or the new owner can run `chmod`. Say to run both as root on Linux and macOS, and point to the existing Windows instructions for an owner-only file if there are any.
