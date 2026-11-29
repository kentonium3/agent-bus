# Slice-5 surfaces (planning summary)

The authoritative contract package is `docs/design/slice-5-contracts/`, written by WP01 to WP04 before any
product WP (charter 9.2). This file summarizes what that package defines, so the plan's WPs can be checked
against it. It changes nothing in `docs/design/slice-1-contracts/`.

| Surface | Kind | Auth | Schemas (slice-5 package) | Vectors |
|---|---|---|---|---|
| `controller.status` | HTTP `GET /v1/controller/status`; CLI `controller status [--family F --after ID --limit N]` | operator bearer | `http/controller.status.{request,response}`, `cli/controller.status.response` | `vectors/status.json` (WP02) |
| status page | HTTP `GET /` (HTML) | operator bearer; 401 opaque, 403 `capability` `operator` | same result as `controller.status` | `vectors/status.json` (WP02) |
| log line | `controller run` stderr, one JSON object per line (CR-S5-5) | none | `local/log-line` | `vectors/logs.json` (WP02) |
| counters carry file | `<root>/counters.carry.json` | owner-only file | `local/counters-carry` | `vectors/status.json` (WP02) |
| `controller.snapshot` | HTTP `POST /v1/controller/snapshot` (unkeyed); CLI `controller snapshot` | operator bearer | `http/controller.snapshot.{request,response}`, `cli/controller.snapshot.response`, `local/snapshot-manifest` | `vectors/snapshot.json` (WP03) |
| `controller.restore` | CLI, local, server stopped | none (holds `LockRoot`) | `cli/controller.restore.response` | `vectors/restore.json` (WP03) |
| `controller.compact` | CLI, local, server stopped | none (holds `LockRoot`) | `cli/controller.compact.response` | `vectors/compact.json` (WP03) |
| `controller.migrate` (extended) | CLI, local: `--plan`, `--journal`, the seam's run | none | `cli/controller.migrate.response` (slice-5 superset of the seam's) | `vectors/migrate-report.json` (WP03) |
| retention | server maintenance | n/a | counters `retention.<rule>` | `vectors/retention.json` (WP04) |

Refusals use existing catalogue codes only (plan.md "The refusal and result types"); slice-5 schemas carry
their own refusal-data superset and never edit `common.schema.json` or `envelope.schema.json`.
