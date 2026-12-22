# Decision Moment `01MACXJNYZT2D4J8XD6TVYWEYQ`

- **Mission:** `declared-waits-01MACX25`
- **Origin flow:** `plan`
- **Slot key:** `plan.architecture.commitment-hold`
- **Input key:** `commitment_hold`
- **Status:** `resolved`
- **Created:** `2026-12-21T18:24:47.583286+00:00`
- **Resolved:** `2026-12-21T18:25:38.214466+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How does an open wait hold a commitment: (A) derived — the commitment record's pause field is unchanged and the ladder treats the commitment as held while any open wait names it (pause and waits can coexist); or (B) widen pause.source to operator|wait with a wait id, one hold at a time (a wait on an operator-paused commitment is refused)?

## Options

- A: derived from open waits (recommended)
- B: widen pause.source
- Other

## Final answer

A: derived from open waits; commitment record unchanged; wait and pause coexist; operator resume cannot clear a wait's hold. Alignment 1-8 accepted; event.report matches its ref exactly, never by prefix (lead 2026-12-21).

## Rationale

_(none)_

## Change log

- `2026-12-21T18:24:47.583286+00:00` - opened
- `2026-12-21T18:25:38.214466+00:00` - resolved (final_answer="A: derived from open waits; commitment record unchanged; wait and pause coexist; operator resume cannot clear a wait's hold. Alignment 1-8 accepted; event.report matches its ref exactly, never by prefix (lead 2026-12-21).")
