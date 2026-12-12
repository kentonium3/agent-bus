# Decision Moment `01M9MB4F585ZX9CBKNS94FQ5PH`

- **Mission:** `windows-attended-participation-01M9MAJF`
- **Origin flow:** `plan`
- **Slot key:** `plan.architecture.first-join-order`
- **Input key:** `first_join_order`
- **Status:** `resolved`
- **Created:** `2026-12-12T05:20:41.128130+00:00`
- **Resolved:** `2026-12-12T05:31:59.703587+00:00`
- **Resolved by:** `lead`
- **Opened by:** `architect-alphonso`
- **Other answer:** `false`

## Question

The printed launch line starts attach (the wake MCP server) when Claude starts, so attach's existing first join normally runs before the agent can run enroll advance. Should (D1) attach keep its first join and enroll advance resume that same pending entry (either order converges on one join through the shared CLI writer), or (D2) should unseated attach defer its first join until enroll advance has written the pending entry, so the ruling's literal order holds?

## Options

- D1: either order, one shared writer (recommended)
- D2: attach defers its first join until enroll advance writes
- Other

## Final answer

D1: either order, one join, one shared first-join implementation (Client.EnrollJoin used by attach and enroll advance), attach contract unchanged. Lead ruling 2026-12-12 05:27Z: the earlier ruling was about one writer, not order, so the restated rule (one join per conversation, attach owns every rejoin) keeps its intent. The plan must show a test where attach and enroll advance race on the same conversation and the server ends with exactly one pending intent and one membership (same bearer hash path), not only the sequential order.

## Rationale

_(none)_

## Change log

- `2026-12-12T05:20:41.128130+00:00` - opened
- `2026-12-12T05:31:59.703587+00:00` - resolved (final_answer="D1: either order, one join, one shared first-join implementation (Client.EnrollJoin used by attach and enroll advance), attach contract unchanged. Lead ruling 2026-12-12 05:27Z: the earlier ruling was about one writer, not order, so the restated rule (one join per conversation, attach owns every rejoin) keeps its intent. The plan must show a test where attach and enroll advance race on the same conversation and the server ends with exactly one pending intent and one membership (same bearer hash path), not only the sequential order.")
