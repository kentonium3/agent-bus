# Decision Moment `01M9MB4F585ZX9CBKNS94FQ5PH`

- **Mission:** `windows-attended-participation-01M9MAJF`
- **Origin flow:** `plan`
- **Slot key:** `plan.architecture.first-join-order`
- **Input key:** `first_join_order`
- **Status:** `deferred`
- **Created:** `2026-12-12T05:20:41.128130+00:00`
- **Resolved:** `2026-12-12T05:20:45.286023+00:00`
- **Opened by:** `architect-alphonso`
- **Other answer:** `false`

## Question

The printed launch line starts attach (the wake MCP server) when Claude starts, so attach's existing first join normally runs before the agent can run enroll advance. Should (D1) attach keep its first join and enroll advance resume that same pending entry (either order converges on one join through the shared CLI writer), or (D2) should unseated attach defer its first join until enroll advance has written the pending entry, so the ruling's literal order holds?

## Options

- D1: either order, one shared writer (recommended)
- D2: attach defers its first join until enroll advance writes
- Other

## Final answer

_(none)_

## Rationale

Raised to the lead: the 2026-12-12 ruling (enroll advance performs the first join) cannot hold literally under the print-launch topology without changing attach. The plan carries D1 as the recommended baseline and the D2 delta; tasks wait on the lead's ruling.

## Change log

- `2026-12-12T05:20:41.128130+00:00` - opened
- `2026-12-12T05:20:45.286023+00:00` - deferred
