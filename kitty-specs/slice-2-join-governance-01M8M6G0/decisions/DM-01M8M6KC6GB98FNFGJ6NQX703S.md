# Decision Moment `01M8M6KC6GB98FNFGJ6NQX703S`

- **Mission:** `slice-2-join-governance-01M8M6G0`
- **Origin flow:** `specify`
- **Slot key:** `specify.join.offered-cancel`
- **Input key:** `offered_cancel`
- **Status:** `resolved`
- **Created:** `2026-11-29T17:45:44.913024+00:00`
- **Resolved:** `2026-11-29T17:46:22.250813+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

The join-flow diagram has no offered to cancelled edge but the table says any non-terminal intent can be cancelled. Which holds?

## Options

_(none)_

## Final answer

The table rule holds: session cancel moves any non-terminal intent, offered included, to cancelled; the diagram gains the edge. Nothing is minted and no membership ends. Source: state-machines.md Join flow Choices table.

## Rationale

_(none)_

## Change log

- `2026-11-29T17:45:44.913024+00:00` - opened
- `2026-11-29T17:46:22.250813+00:00` - resolved (final_answer="The table rule holds: session cancel moves any non-terminal intent, offered included, to cancelled; the diagram gains the edge. Nothing is minted and no membership ends. Source: state-machines.md Join flow Choices table.")
