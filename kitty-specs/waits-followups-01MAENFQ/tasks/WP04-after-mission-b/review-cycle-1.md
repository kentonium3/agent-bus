---
affected_files: []
cycle_number: 1
mission_slug: waits-followups-01MAENFQ
reproduction_command:
reviewed_at: '2026-12-23T05:33:10Z'
reviewer_agent: codex
wp_id: WP04
---

# WP04 review cycle 1: REQUEST CHANGES (Codex gpt-6.2-astra, medium, 2026-12-23)
Full review: /home/kgale/agent-bus-work/da71c6be/i301/wp04-review.md

Fix these two (doc wording only, in docs/collaboration.md):
1. The #295 line (about :204) overpromises. A live holder can keep an already-begun request waiting on successive new events: `not_begun` no longer applies, and an open wait suppresses `inactive`. Suggested: "Successive waits on new events can keep a subject held. Each open wait appears in the wait list and on the relevant roster entry. Other stall triggers still apply when their own conditions are met." Keep the scoping test's wording constraint: it flags a bare `wait list`, so check the guide-scoping test passes.
2. Limits 1-3 (about :205) need their conditions:
   - limit 1: "after clearing the last open wait on a delivery". Clearing one of two open waits doesn't restart the timer.
   - limit 2: "if the same stall episode is still current and the delivery is still leased".
   - limit 3: "a wait the holder declared from that seat" and "the next activity that arms the `inactive` timer". An operator-declared wait's end bypasses the declarer-seat check (waits.go:~520).

Not for the implementer: the slice-6 opt-in gate (18 capability_absent on Office4). The orchestrator handles it with CI as the gate, by the lead's standing ruling.
Verified, no action: FR-013, the FR-014 drop, limit 8 (the budget carries over; no doc line is correct), and the D107 waits.json edit.
