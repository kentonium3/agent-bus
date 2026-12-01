# Decision Moment `01M8SJ7JZ7AMKM2TRBHXTJAYMK`

- **Mission:** `slice1-gate-3os-01M8SJ76`
- **Origin flow:** `specify`
- **Slot key:** `specify.scope.discovery-shape`
- **Input key:** `discovery_shape`
- **Status:** `resolved`
- **Created:** `2026-12-01T19:45:13.703136+00:00`
- **Resolved:** `2026-12-01T19:45:15.160581+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How is #89 scoped when the Windows/macOS slice-1 failure set is unknown until CI runs?

## Options

- Discovery built into WP01 (continue-on-error) then fix WPs scoped from data
- Separate spike PR first
- Other

## Final answer

Discovery built into WP01 (continue-on-error) then fix WPs scoped from data. Lead ruling 2026-12-01 19:44Z (relaying the agreed approach; lead relays count as Kent's per rev-4): WP01 turns on the 3-OS slice-1 vector gate with continue-on-error; the mission PR's CI (the lead opens it) gives the real failure lists; fix WPs are 'scope TBD from WP01 data' with a lead check-in after WP01; the final WP removes continue-on-error. The separate spike PR was dropped.

## Rationale

_(none)_

## Change log

- `2026-12-01T19:45:13.703136+00:00` - opened
- `2026-12-01T19:45:15.160581+00:00` - resolved (final_answer="Discovery built into WP01 (continue-on-error) then fix WPs scoped from data. Lead ruling 2026-12-01 19:44Z (relaying the agreed approach; lead relays count as Kent's per rev-4): WP01 turns on the 3-OS slice-1 vector gate with continue-on-error; the mission PR's CI (the lead opens it) gives the real failure lists; fix WPs are 'scope TBD from WP01 data' with a lead check-in after WP01; the final WP removes continue-on-error. The separate spike PR was dropped.")
