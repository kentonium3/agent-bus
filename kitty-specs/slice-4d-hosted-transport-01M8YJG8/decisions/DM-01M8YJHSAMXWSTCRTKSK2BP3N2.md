# Decision Moment `01M8YJHSAMXWSTCRTKSK2BP3N2`

- **Mission:** `slice-4d-hosted-transport-01M8YJG8`
- **Origin flow:** `specify`
- **Step id:** `specify.token_type`
- **Input key:** `token_type`
- **Status:** `resolved`
- **Created:** `2026-12-03T18:27:00.052412+00:00`
- **Resolved:** `2026-12-03T18:27:01.508291+00:00`
- **Resolved by:** `lead (office3) for Kent`
- **Opened by:** `claude:opus-5.5:orchestrator`
- **Other answer:** `false`

## Question

Bearer or DPoP for the pairing credential?

## Options

_(none)_

## Final answer

Bearer (30-day access token). Handle it exactly like the operator bearer: owner-only, never in output, logs, status, errors or the request log (tested); the same snapshot and restore treatment; re-pair on expiry or refusal via a symbolic refusal.

## Rationale

Lead rulings 2026-12-03 relaying Kent's authority; recorded in ~/agent-notes mission-input-4d.md

## Change log

- `2026-12-03T18:27:00.052412+00:00` - opened
- `2026-12-03T18:27:01.508291+00:00` - resolved (final_answer="Bearer (30-day access token). Handle it exactly like the operator bearer: owner-only, never in output, logs, status, errors or the request log (tested); the same snapshot and restore treatment; re-pair on expiry or refusal via a symbolic refusal.")
