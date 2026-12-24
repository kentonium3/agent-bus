---
affected_files: []
cycle_number: 1
mission_slug: external-signals-01MAK5PZ
reproduction_command:
reviewed_at: '2026-12-24T08:42:27Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP05
---

# WP05 review, round 1: one change requested

Reviewer: Claude Opus 5.6, 2026-12-24. Implementer: Claude Fable 5.2. An independent model of data-model.md ran 60,000 random sequences against the code. Every mismatch examined came from finding 1.

## 1. An absent directing lead hides an earlier deadline from its seats (blocking)

`internal/manager/signals.go:196`, `case again && p.Stage == stageLeadDirecting:`. When an `urgent` is sent again with a deadline at least 60 s earlier, a project at `lead_directing` keeps that stage even with no live lead. Only `told[]` hears, usually just the absent lead, and no timer covers the project any more. The seats work to a deadline that is too late and can lose unsaved work.

Normal operation reaches it: the lead acknowledges, stops safely and leaves; then the UPS estimate drops.

data-model.md: `urgent` goes to `told[]` and to whoever the policy adds, and `leads_then_seats` without a live lead adds every live or away session.

**Fix:** keep `lead_directing` only while the project has a live lead. Without one, tell the seats and set `seats_told`. **Test:** a re-sent `urgent` at `lead_directing`, with a live lead (only the lead hears) and without one (every live or away session hears, stage `seats_told`). The guard has no test today.

## 2. Wording of short_warning (same round)

The code marks the episode when any rise to `urgent` leaves under 600 s. That is the better rule, and it stays. The contract sentence says "the episode's first `urgent`": correct it in surfaces.md. The orchestrator corrects data-model.md.
