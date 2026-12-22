# Decision Moment `01MAD357KCXE7EEZP1QCD8N3YA`

- **Mission:** `seat-lifecycle-resume-01MAD34E`
- **Origin flow:** `specify`
- **Slot key:** `specify.away.hold-trigger`
- **Input key:** `away_hold_trigger`
- **Status:** `resolved`
- **Created:** `2026-12-21T20:02:18.348085+00:00`
- **Resolved:** `2026-12-21T20:02:31.075791+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What starts the 72 h claim hold: (a) every lease lapse makes the session away; (b) only an OS pre-sleep announcement; (c) a short grace, then gone, with sleep reported on wake?

## Options

- (a) every lease lapse makes the session away
- (b) away only on an OS pre-sleep announcement
- (c) short grace then gone; report sleep on wake
- Other

## Final answer

(a) every lease lapse makes the session away. Claims are held 72 h (an admin setting, a code constant pending agent-bus#252); commitments pause through SetAway; no assignee_gone alarm; the lead gets ONE informational note when the lapse happens; the session resumes with the same id and claims on its next heartbeat; after 72 h the gone effects apply as today. Kent's decision, relayed by the lead in m-1bazyotqrn5d0kuitb8zg7mtlq, 2026-12-21.

## Rationale

_(none)_

## Change log

- `2026-12-21T20:02:18.348085+00:00` - opened
- `2026-12-21T20:02:31.075791+00:00` - resolved (final_answer="(a) every lease lapse makes the session away. Claims are held 72 h (an admin setting, a code constant pending agent-bus#252); commitments pause through SetAway; no assignee_gone alarm; the lead gets ONE informational note when the lapse happens; the session resumes with the same id and claims on its next heartbeat; after 72 h the gone effects apply as today. Kent's decision, relayed by the lead in m-1bazyotqrn5d0kuitb8zg7mtlq, 2026-12-21.")
