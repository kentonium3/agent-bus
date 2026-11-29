# Decision Moment `01M8M6NSEGKW1XT0K564WCVX9J`

- **Mission:** `slice-2-join-governance-01M8M6G0`
- **Origin flow:** `specify`
- **Slot key:** `specify.contracts.package-location`
- **Input key:** `contract_package_location`
- **Status:** `resolved`
- **Created:** `2026-11-29T17:47:04.017029+00:00`
- **Resolved:** `2026-11-29T17:47:05.397533+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Do slice 2's schemas and vectors extend docs/design/slice-1-contracts in place, or go in a new slice-2 package?

## Options

_(none)_

## Final answer

In place. The runner, validate, the gates (frozen ids, freeze, links) and the CI vector job all read docs/design/slice-1-contracts; a separate package would need a snapshot of every shared schema and fixture (slice-4 precedent) plus new gates and CI steps. Slice 2 adds new vector suites and schemas there, records every change in a new freeze.md section, and retires each superseded vector id (removed from the frozen-id list, replaced by a new positive vector id) so the still-passing slice-1 count stays exact. Source: brief (freeze.md and the frozen-id list owned by one WP); runner layout.

## Rationale

_(none)_

## Change log

- `2026-11-29T17:47:04.017029+00:00` - opened
- `2026-11-29T17:47:05.397533+00:00` - resolved (final_answer="In place. The runner, validate, the gates (frozen ids, freeze, links) and the CI vector job all read docs/design/slice-1-contracts; a separate package would need a snapshot of every shared schema and fixture (slice-4 precedent) plus new gates and CI steps. Slice 2 adds new vector suites and schemas there, records every change in a new freeze.md section, and retires each superseded vector id (removed from the frozen-id list, replaced by a new positive vector id) so the still-passing slice-1 count stays exact. Source: brief (freeze.md and the frozen-id list owned by one WP); runner layout.")
