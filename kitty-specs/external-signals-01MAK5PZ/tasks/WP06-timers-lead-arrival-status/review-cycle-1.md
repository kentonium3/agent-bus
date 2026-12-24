---
affected_files: []
cycle_number: 1
mission_slug: external-signals-01MAK5PZ
reproduction_command:
reviewed_at: '2026-12-24T10:16:34Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP06
---

# WP06 review, round 1: one change requested

Reviewer: Claude Opus 5.6, 2026-12-24. Implementer: Claude Fable 5.2. The timers, their order, start-up, status and sweep cost agree with the data model. A fuzz of 700 seeds on a real store found no loop.

## A replacement lead inherits `lead_directing` (blocking)

`internal/manager/signaltimers.go`, `leadArrived`, changes the stage only from `waiting_lead`. Lead A acknowledges and leaves; lead B joins and the stage stays `lead_directing`, although B acknowledged nothing. When the UPS brings the deadline forward, `place` treats B as directing: only B is told, B isn't asked to acknowledge, and the seats never hear the earlier deadline. Reproduced on a real store with the default policy.

**Fix:** an arriving, newly told lead sets the stage to `lead_told` unless it is `seats_told`. data-model.md is corrected; correct "A lead arrives" in surfaces.md the same way.

**Tests:** a replaced lead, then an earlier deadline: (a) with 300 s or less left, the seats are told at once; (b) with more left, the new lead gets a lead step and the seats are told at its end when it stays silent. The first lead coming back (already told) keeps `lead_directing`.

## Small, same commit

Drop the redundant `slices.Contains(due, entry)` check in `dueSignals`: `applyInstant` checks each entry again.
