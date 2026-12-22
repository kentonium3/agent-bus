---
affected_files: []
cycle_number: 1
mission_slug: waits-followups-01MAENFQ
reproduction_command:
reviewed_at: '2026-12-22T13:05:29Z'
reviewer_agent: codex
wp_id: WP01
---

# WP01 review cycle 1: changes requested (Codex gpt-6.2-astra high, 2026-12-22)

1. (likely) The surviving `waitCaller` replay mutant is reachable through an operator's lost-reply retry. Add a step to wait-end.json that replays the existing successful operator declaration (key `example-key-wait-end-pm-09`, ~:5646) with the same body and key. Assert 201, `replayed: true`, and the bound `wait.op` / `wait.op.at`. Confirm the mutant now fails.
2. (likely, contract wording) Clause (10)'s "nothing is stored" is literally false: a successful call still renews the session lease and stores the retry receipt. The pending lead ruling is to replace "returns 200 with the wait unchanged: no renewal is charged and nothing is stored" with "returns 200: no renewal is charged and the stored wait is unchanged". Apply this only once the orchestrator confirms the ruling. Change nothing else, then re-pin freeze-rows. If surfaces.md repeats the phrase, align it too.
