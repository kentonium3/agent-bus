---
affected_files: []
cycle_number: 2
mission_slug: slice-5-status-operations-01M8MM1N
reproduction_command:
reviewed_at: '2026-11-30T00:46:21Z'
reviewer_agent: claude
wp_id: WP13
---

# WP13 round 3, narrow, by lead ruling at the cap (2026-11-30 00:46Z)

R2-1 (the astra re-check, R1-1 residual). messaging/stall.go:16 loads a leased delivery by inbox key during retirement and :60 saves it by its unchecked embedded id. Fix: abort the reset on a key-vs-embedded-id mismatch, or save by the loaded key. Test with a fixture row.

R2-2 (the astra re-check, R1-3 residual). The status read retry at status/controller.go:22 has no bound. Fix: at most 3 attempts, then the `busy` refusal. Add a test that forces repeated overtakes and gets busy.

R2-3 (the lead's CLASS SWEEP). Grep every internal/ package for the pattern "load a record by its storage key, then save or delete it using an id or tuple decoded from the value". For EACH site, record in the commit body and in /home/kgale/agent-notes/agent-bus-go-p5/wp13-idkey-sweep.md: file:line, whether it's reachable from api.Reset or restore, and fixed / not-applicable (with the reason). Fix every reset-reachable site in this round, the same way: abort on mismatch, or write by the loaded key.

No other change. api stays at or under 1,500. An Opus read of the diff is the check, then approve.
