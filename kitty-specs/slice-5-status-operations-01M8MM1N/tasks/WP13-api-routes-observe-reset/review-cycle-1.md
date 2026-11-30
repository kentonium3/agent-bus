---
affected_files: []
cycle_number: 1
mission_slug: slice-5-status-operations-01M8MM1N
reproduction_command:
reviewed_at: '2026-11-30T00:31:01Z'
reviewer_agent: claude
wp_id: WP13
---

# WP13 review round 1: REJECTED (orchestrator decision folding the Sonnet review, which recommended approve, with the Codex gpt-6.2-astra review, which gave REVISE; 2026-11-30)

The full astra text is in /home/kgale/agent-notes/agent-bus-go-p5/astra-wp13.answer.md. Fix these three. Keep api at or under 1,500: put every fix in messaging, manager or status, or free api lines by deriving serverLogger's Operations from the route table (the Sonnet note, about 4 lines).

R1-1 (astra 1). Restore can overwrite a different delivery or session. messaging/work.go:285 checks the loaded delivery's message and recipient but never compares its EMBEDDED id with the key it was loaded by; messaging/reset.go:56 then saves by the embedded id. Fix, the same rule as astra-2: in the reset path, refuse (abort the reset, so the candidate is never published) when a loaded record's embedded id differs from its storage key, for deliveries AND sessions; or always write back by the loaded key. Test with a mismatched fixture row.

R1-2 (astra 2). A previously stalled delivery can still lose its restore notice. manager/api.go:65 loads the alert by the expected (rule, delivery, episode), and manager/alerts.go:118 writes it back using the tuple decoded from the value. Fix: on a tuple mismatch, abort the reset; or write by the loaded key. Test it. (manager/alerts.go is outside WP13's owned files: a SANCTIONED edit, named in the commit body.)

R1-3 (astra 3). Status counters can go backwards under an ordinary concurrent write. api/pipeline.go:45 opens a read snapshot; status/controller.go:144 later adds the CURRENT in-memory pending counts. A flush and batch removal between those two steps makes the response see neither copy. Fix in status: make the pending counts and the persisted counts consistent for one read, e.g. capture the in-memory pending counts together with the flush-batch marker the read transaction can see, or count a batch as pending until its removal is visible to the reader. Add a deterministic test that interleaves a flush between the read and the add.

Also, cheaply if possible: astra NOTE 8 (shutdown can wait indefinitely: bound it), and the Sonnet note on per-step failure injection (add injection at each of the four reset steps). Neither is required.

ASTRA-4 EVIDENCE (no code fix in this round; the lead decides): the driver's Codex probe said the new operator's replay returned ok, but the committed integration test shows the new operator replaying the old issue key getting state_conflict, after which the old key fails to register. Settle it with a precise test in reset_integration_test.go: a retained, unsettled identity.issue attempt made AFTER the snapshot is replayed with the new operator credential; assert exactly what happens (ok and the key active, or a refusal), and report the outcome verbatim.
