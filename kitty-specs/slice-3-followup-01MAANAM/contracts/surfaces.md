# Surfaces: Slice 3 follow-up

Normative schemas are the files under `docs/design/`; this is the summary.

## New operations (HTTP and CLI)

| Operation | HTTP | Bearer / grant | Keyed | Request | ok data | Refusals |
|---|---|---|---|---|---|---|
| `capacity.request` | `POST /v1/capacity/request` | session, `send` | yes | `{schema_version, role, proposed_capacity (0–64), reason (1–2000)}` | `{proposal}` | `request_invalid` (`/role` unknown, bounds), `forbidden`, `not_member`, `acknowledgement_required`, `retry_key_reused`, `busy` |
| `capacity.read` | `GET /v1/capacity/read` | session | no | `{schema_version}` | `{proposals, effective: [{role, capacity}]}` | `forbidden`, `not_member`, `busy` |

CLI: `agent-bus capacity request --conversation C --role R --proposed-capacity N --reason T` and `agent-bus capacity read --conversation C`.

## Changed operations

- `work.read`: `obligation_view` now fills `cancellation`, `last_defer` and `stall` (schema unchanged; members were already optional).
- `controller.status`: the `messaging/capacity` family's `read` becomes `capacity.read`; the `read` enum gains it; the `last_change.name` enum and the log-line `operation` enum gain both ops. Dated note on freeze row D89.

## Store

- `messaging/deliveries`: optional `stall {rule, since}` (format 3, in place; D89 note).

## MCP tools (22)

| Tool | Class | Change |
|---|---|---|
| `work_read` | reads | description only |
| `work_begin` | begins | description only |
| `message_send` | discusses | `relates_to` (message ID), `to` optional when `relates_to` is given |
| `work_defer` | defers | new: `delivery`, `no_external_effect: true` |
| `work_finish` | finishes (closes) | outcome gains `cancelled` |
| `work_cancel` | cancels | `force` optional boolean, `reason` optional; without force, begun work gets a cooperative request and stays open |
| other tools | — | descriptions may be clarified; inputs unchanged |
