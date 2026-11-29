# Decision Moment `01M8MGGV3Y4P5RMEK2WJRN8J8X`

- **Mission:** `slice-2-join-governance-01M8MGD3`
- **Origin flow:** `specify`
- **Slot key:** `specify.contracts.package-location`
- **Input key:** `contract_package_location`
- **Status:** `resolved`
- **Created:** `2026-11-29T20:39:07.646185+00:00`
- **Resolved:** `2026-11-29T20:39:09.005351+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Do slice 2's schemas and vectors extend docs/design/slice-1-contracts in place, or go in a new package?

## Options

_(none)_

## Final answer

In place. The runner, validate, the gates and the CI vector job all read docs/design/slice-1-contracts. Slice 2 adds new suites and schemas there, appends only its own freeze.md section and its own index and frozen-id rows, and retires each superseded vector id with a positive replacement.

## Rationale

_(none)_

## Change log

- `2026-11-29T20:39:07.646185+00:00` - opened
- `2026-11-29T20:39:09.005351+00:00` - resolved (final_answer="In place. The runner, validate, the gates and the CI vector job all read docs/design/slice-1-contracts. Slice 2 adds new suites and schemas there, appends only its own freeze.md section and its own index and frozen-id rows, and retires each superseded vector id with a positive replacement.")
