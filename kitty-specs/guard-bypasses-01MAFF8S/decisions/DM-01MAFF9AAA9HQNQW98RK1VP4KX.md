# Decision Moment `01MAFF9AAA9HQNQW98RK1VP4KX`

- **Mission:** `guard-bypasses-01MAFF8S`
- **Origin flow:** `specify`
- **Slot key:** `specify.intent.confirm-summary`
- **Input key:** `intent_summary_confirmed`
- **Status:** `resolved`
- **Created:** `2026-12-22T18:12:43.978905+00:00`
- **Resolved:** `2026-12-22T18:13:58.089455+00:00`
- **Opened by:** `cli`
- **Other answer:** `true`

## Question

Does the lead confirm the guard-bypasses intent summary, including the #303 auto-pick rule, where the launch-bound check lives, and the request-file rename?

## Options

- Confirmed as proposed
- Confirmed with changes
- Other

## Final answer

Confirmed with changes (lead, m-09pigml3o0r4tsvf6zn1cccd1l, 2026-12-22): intent and scope as written. R1: auto-pick a project only when open choices, waits and full_roles together name exactly one project; with no full_roles never auto-pick, stop at the project boundary naming the scoped command. R2: client-only, seat_join.go unchanged; the launch-bound first join carries the last named scope and the server's existing reservation check refuses a mismatch. R3: hash file name, no fallback (no-backward-compatibility ruling); rollout note; confirm an old-name file is ignored, not a conflict.

## Rationale

_(none)_

## Change log

- `2026-12-22T18:12:43.978905+00:00` - opened
- `2026-12-22T18:13:58.089455+00:00` - resolved (final_answer="Confirmed with changes (lead, m-09pigml3o0r4tsvf6zn1cccd1l, 2026-12-22): intent and scope as written. R1: auto-pick a project only when open choices, waits and full_roles together name exactly one project; with no full_roles never auto-pick, stop at the project boundary naming the scoped command. R2: client-only, seat_join.go unchanged; the launch-bound first join carries the last named scope and the server's existing reservation check refuses a mismatch. R3: hash file name, no fallback (no-backward-compatibility ruling); rollout note; confirm an old-name file is ignored, not a conflict.")
