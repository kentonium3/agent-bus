# Decision Moment `01M8MGGGB4KR9Q1V1CMEMDWW3C`

- **Mission:** `slice-2-join-governance-01M8MGD3`
- **Origin flow:** `specify`
- **Slot key:** `specify.join.offered-cancel`
- **Input key:** `offered_cancel`
- **Status:** `resolved`
- **Created:** `2026-11-29T20:38:56.612083+00:00`
- **Resolved:** `2026-11-29T20:38:58.007940+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

The join-flow diagram has no offered to cancelled edge but the table says any non-terminal intent can be cancelled. Which holds?

## Options

_(none)_

## Final answer

The table rule holds: session cancel moves any non-terminal intent, offered included, to cancelled; the diagram gains the edge. Nothing is minted and no membership ends.

## Rationale

_(none)_

## Change log

- `2026-11-29T20:38:56.612083+00:00` - opened
- `2026-11-29T20:38:58.007940+00:00` - resolved (final_answer="The table rule holds: session cancel moves any non-terminal intent, offered included, to cancelled; the diagram gains the edge. Nothing is minted and no membership ends.")
