# Decision Moment `01MAK6TRAZYBZKX59JGV0VEBXG`

- **Mission:** `seat-questions-01MAK6B2`
- **Origin flow:** `plan`
- **Slot key:** `plan.design.retired-seat-fresh-path`
- **Input key:** `retired_seat_fresh_path`
- **Status:** `resolved`
- **Created:** `2026-12-24T05:01:55.935969+00:00`
- **Resolved:** `2026-12-24T05:01:57.572994+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Q5: the vacant unknown-cause retired seat's session_lost choice: start --seat S --new treated as fresh-eligible (A), seat configure (B), or known limit (C)?

## Options

- A
- B
- C
- Other

## Final answer

A with conditions (lead m-asif6kql1r8g4nru8ktl4uhccy): only an explicit operator start --seat S --new (never implicit, autostart, or a seat's own credential); server requires operator authority for the unknown-cause fresh path; question text says the recorded conversation is replaced and the old one is not resumed; red-first tests for each, incl. plain start still gets D121's refusal (WP03 r1 blocker stays fixed); named security property in post-merge review; autostart must not use --new.

## Rationale

_(none)_

## Change log

- `2026-12-24T05:01:55.935969+00:00` - opened
- `2026-12-24T05:01:57.572994+00:00` - resolved (final_answer="A with conditions (lead m-asif6kql1r8g4nru8ktl4uhccy): only an explicit operator start --seat S --new (never implicit, autostart, or a seat's own credential); server requires operator authority for the unknown-cause fresh path; question text says the recorded conversation is replaced and the old one is not resumed; red-first tests for each, incl. plain start still gets D121's refusal (WP03 r1 blocker stays fixed); named security property in post-merge review; autostart must not use --new.")
