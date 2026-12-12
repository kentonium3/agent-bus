# Contract summary: slice 3 surfaces

The normative schemas land under `docs/design/slice-1-contracts/schemas/` (http/, cli/, common, events, store) with owning vectors. This file is the plan-level summary those schemas must match.

## work.cancel (changed)

Request: `{schema_version, request, force?: bool, reason?: text 1–2000}`. Without `force`, or with `force: false`:

| Delivery state | Result |
|---|---|
| pending (never begun, or deferred) | `ok`, withdrawn, obligation `cancelled` |
| leased or stalled, no prior request | `ok`, `data.cancellation_requested: true`; a notice reaches the assignee; obligation `open` |
| leased or stalled, already requested | `unchanged` |
| obligation terminal | `state_conflict` |

- `force: true` is unchanged (O6).
- Refusals: `forbidden` (neither the project's current lead nor the current requesting session; the `assign` grant alone is not enough); `not_found`.
- The notice to the assignee is a `question` that `work.cancel` composes, related to the request.

## work.finish (changed)

The outcome enum is `completed | failed | cancelled`. `cancelled` without a prior cancellation request gives `state_conflict` with `data.reason: cancel_not_requested`. All other guards are as for `failed`.

## work.defer (new)

- Request: `{schema_version, delivery: d-…, no_external_effect: true}`.
- Result: `ok`, with `data {delivery, state: "pending"}`, and the replay is the same.
- Refusals:
  - `state_conflict`: not the holder, not leased, or stalled.
  - `request_invalid`: `no_external_effect` missing or not `true`.
  - `not_found`.
- CLI: `agent-bus work defer --delivery D --no-external-effect`.

## message.send (changed)

- Adds optional `relates_to: {request: m-…}`, for kinds question, progress or blocker.
- With `relates_to`:
  - `to` is optional; if present it must name exactly the other party, otherwise `request_invalid` with pointer `/to` and reason `relates_to_recipients`.
  - An unknown or out-of-scope request, or a caller that is not a party, gets `not_found`.
  - The kind `request` with `relates_to` gets `request_invalid`.
- CLI: `--relates-to M`.

## capacity.request (new)

- Request: `{schema_version, role, proposed_capacity: 0–64, reason}`.
- Result: `ok`, with `data {proposal: {id, role, proposer, proposed_capacity, reason, at}}`.
- Refusals: `forbidden` (not a ready project member); `request_invalid` (unknown role or bounds).

## capacity.read (new)

- Request: `{schema_version}`.
- Result: `ok`, with `data {proposals: [...], effective: [{role, capacity}]}` for the caller's project.

## work.read (changed projection)

`obligation_view` gains optional `cancellation`, `last_defer` and `stall {rule, since}`.

## Alerts (changed)

The rule enum adds `inactive` and `assignee_gone`. The subject stays the delivery id. The episode is `episode_seq` for the new rules, and is unchanged for the existing rules.

## Expiry policy (changed)

Optional `stall_inactive_seconds`, default 3600.

## MCP tools (changed)

- Changed: `work_cancel` (force bool, reason), `work_finish` (cancelled) and `message_send` (relates_to).
- New: `work_defer`.
- The tool count goes from 20 to 21.
