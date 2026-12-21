# Implementation Plan: Slice 3 follow-up: capacity proposals, work-read facts and MCP tool contracts

**Branch**: `kitty/mission-slice-3-followup-01MAANAM` → `feat/slice-3-followup` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-3-followup-01MAANAM/spec.md`

## Summary

This plan finishes the surfaces slice 3 descoped (agent-bus#182):

- **capacity proposals**: two new messaging ops, `capacity.request` and `capacity.read`, on the already-registered `messaging/capacity` family, plus the controller-status read-op switch;
- **work-read facts**: `work.read` fills the already-published `cancellation`, `last_defer` and `stall` members of `obligation_view`;
- **MCP tools**: a new `work_defer` tool, a cooperative `work_cancel`, `cancelled` on `work_finish`, `relates_to` on `message_send`, and descriptions that tell the actions apart;
- **retained `not_begun` alert**: a stale alert from a pending period that the assignee's departure ended is no longer delivered after the assignee returns.

The one design addition is an optional delivery member, `stall {rule, since}`, which messaging stamps when a work stall rule applies and clears when the episode ends. It gives the read an honest `since` and lets the manager tell a retained `not_begun` alert from a stale one. Decisions are in [research.md](research.md), records in [data-model.md](data-model.md), surfaces in [contracts/surfaces.md](contracts/surfaces.md).

## Planning alignment

Discovery and planning questions were answered from the record (lead, 2026-12-20: "make the call yourself where the record settles it"). The engineering alignment:

| Question | Answer | Source |
|---|---|---|
| Who may read proposals? | Any ready, acknowledged member of the project. | slice 3 R-06; P7 |
| Which grant writes a proposal? | `send`, the least grant both workers and leads hold. | research F-02 |
| Capacity over MCP? | No. | slice 3 R-08 |
| How is a stall's `since` known? | A new optional delivery member stamped by messaging when the rule applies. | research F-04 |
| Does the not_begun fix fit? | Yes for the retained (never published) case; the already-published dedupe stays a documented limit. | research F-06 |
| Store format? | Stays 3, widened in place, as slice 3 did. | slice 3 plan amendment; C-003 |

## Technical Context

**Language/Version**: Go (version per `go.mod`, Go 1.27.4), the standard library only.
**Primary Dependencies**: none new. Touched packages: messaging, manager, governance, status, cli, wake, api (route table), storage/migrate (frozen shapes), contracttest gates.
**Storage**: the embedded bus store, format 3 widened in place by one optional delivery member (`stall`). No migration step; an older binary refuses a store holding the new member with `record_corrupt`, and `install apply` snapshots first (slice 3 precedent).
**Testing**:
- Black-box contract vectors against the built binary (`cmd/contract-test`) are the owning checks, one per behaviour.
- Existing Go table tests are extended only where no vector can reach the behaviour (the wake descriptor pins and tool-argument rows).
- The local CI mirror: gofmt; go vet for linux, windows and darwin; `go test ./...`; `-tags contractclock`; `-tags hostedintegration`; buildgate; `contract-test validate`; hygiene.
**Target Platform**: Linux, macOS and Windows (one binary per OS and architecture).
**Project Type**: a single Go module (`cmd/`, `internal/`, `docs/design/`).
**Performance Goals**: no new hot path. `capacity.read` scans one project's proposals (bounded by roles × members). The work read adds no store reads beyond the delivery it already loads.
**Constraints**: no secret in any proposal, projection or descriptor; every write keyed and replayable; size caps raised only by measured deltas; no live-bus changes; no metered Actions changes.
**Scale/Scope**: about 400–700 production lines, plus schemas, vectors and pin updates, in three WPs.

## Charter Check

| Principle | Status |
|---|---|
| P2 Contracts first | New ops get request/response schemas and owning vectors in the same WP as their code; the controller-status change updates its frozen schemas with a dated D89 note. |
| P3 One writer | messaging owns proposals, deliveries (including `stall`) and the work read; manager owns alerts and reads delivery facts only through `WorkStallState`; governance stays read-only to messaging. |
| P4 Explicit state machines | No new transitions. `stall` is a fact recorded at existing transitions in `messaging`. |
| P5 Idempotent | `capacity.request` is a keyed write with replay. Reads take no key. |
| P6 Honest results | `stall.since` is the recorded start, not an estimate. `handover_uncertain` stays visible as `delivery.handover`, not as a guessed `stall`. |
| P7 Nothing hidden | Proposals, cancellation requests, defers and stalls become readable. |
| P11 Least privilege | Proposal write needs `send`; reads are project-scoped. |
| P15 Fix forward | In-place widening, with the cross-binary reopen check as evidence (NFR-006). |
| Lean rule | One owning vector per behaviour, two review rounds, caps by measured delta. The already-published not_begun dedupe stays a known limit rather than an alert-record change. |
| Boundary | Nothing touches mission state; nothing assigns, reassigns or re-executes work. |

No violations, so Complexity Tracking is empty.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-3-followup-01MAANAM/
├── spec.md  plan.md  research.md  data-model.md  quickstart.md
├── contracts/surfaces.md
├── checklists/requirements.md
└── tasks.md, tasks/  (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/messaging/   (new) capacity.go; api.go (Ops, Policy interface, delivery stall member); obligations.go;
                      stall.go, inactive.go, related.go, defer.go, work.go (stamp and clear stall)
internal/manager/     alerts.go, publish.go, api.go (retained not_begun check and refresh)
internal/governance/  policies.go (project role list with capacity)
internal/status/      controller.go, types_test.go (capacity family read op)
internal/storage/     migrate/frozen.go (format-3 delivery shape widened in place)
internal/cli/         commands.go, commands_test.go, shapes.go, help.go
internal/wake/        tools.go, tools_test.go, testdata/tool-schema-bundles.json
internal/api/         routes_test.go (route count)
internal/contracttest/  validate tests (transport rows), gates (frozen fields, freeze rows, frozen vector ids)
internal/buildgate/   gates_test.go (caps by measured delta)
docs/design/slice-1-contracts/  schemas/{http,cli,store}, common.schema.json, vectors/{capacity,work-read-facts,work-stall}.json, surfaces.md, freeze.md, contract-tests.md
docs/design/slice-5-contracts/  controller.status schemas (HTTP, CLI), log-line operation enum, surfaces.md, vectors
docs/design/slice-4a-contracts/ schemas/local/mcp-tools.schema.json
docs/collaboration.md, README.md
```

**Structure Decision**: the existing single-module layout; no new package.

## Implementation Concern Map

### IC-01 — Capacity proposals and the controller-status read op

- **Purpose**: let a project member record a non-binding proposal and any member read proposals with effective capacity; point controller status at the real read.
- **Relevant requirements**: FR-002, FR-003, FR-004, NFR-002, NFR-003, C-002.
- **Affected surfaces**: `internal/messaging/capacity.go` (new) and the `Ops()` aggregation; the messaging `Policy` interface and a governance method returning a project's roles with capacity; CLI rows, result shapes, option-list test rows and help; `capacity.request`/`capacity.read` HTTP request/response and CLI response schemas; a `capacity_proposal` common definition (the wake common-definition pin goes 68→69; it counts every definition, PP-5); a replay hook and `requireStanding` on both ops (PP-2, PP-3); surfaces.md transport rows (38→40) and the route-count test (51→53); freeze row D89; a new vectors file with `capacity-proposal` and its CLI vector; `internal/status/controller.go` and the slice-5 controller.status schemas and vectors (`read` const/enum gains `capacity.read`; the capacity family row changes); `frozen_fields_test.go`'s frozen capacity insert; the slice-5 `last_change.name` and log-line `operation` enums gain the two ops.
- **Sequencing/depends-on**: none.
- **Risks**: the controller-status change touches many frozen slice-5 vector lines; do it mechanically in one commit with a dated note. ID minting: `cp-` is a two-character prefix the contract helper cannot mint; mint it inside messaging from the helper's random part so the exact `contract` budget is untouched.

### IC-02 — Work-read facts and the delivery stall record

- **Purpose**: show cancellation requests, the last defer and the current stall in `work.read`, with an honest `since`.
- **Relevant requirements**: FR-005, FR-001, NFR-006.
- **Affected surfaces**: delivery record and its format-3 shape (`stall {rule, since}`, optional) in `messaging/api.go`, the runtime `deliveryStoreShape` in `messaging/deliveries.go` (PP-4), `storage/migrate/frozen.go` and the store schema; stamping in `stall.go` (not_begun Apply, StallHeldBy), `inactive.go` (inactive Apply, NoteAssigneeGone) and `reset.go` (`StallOpenWork`, PP-6); clearing inside the existing episode-reset points (begin, defer, related activity, assignee return, restore from stalled, obligation close), with replayed begins not clearing (PP-7); `obligations.go` `obligationView`; a new `work-read-facts` vector.
- **Sequencing/depends-on**: IC-01 (single lane; shared gates and README files).
- **Risks**: a missed clear would show a stale stall, and the read guard does not catch it (PP-7). Mitigation: clear inside the episode-reset points, and the owning vectors exercise clearing after progress and after a return. Pre-upgrade stalls show no `stall` until their next episode (PP-8, README limitation).

### IC-03 — Retained not_begun alert after an assignee returns

- **Purpose**: stop delivering a `not_begun` alert retained from a pending period that ended with the assignee's departure, and still deliver exactly one alert when the restarted deadline fires.
- **Relevant requirements**: FR-008.
- **Affected surfaces**: `messaging` `WorkStallState`, which returns membership and stall currency separately so the not_begun check (current only while the delivery's `stall.rule` is `not_begun`) applies to `not_begun` alone (PP-1); `manager/alerts.go` `stall()` refreshes an existing never-published record (`Message == nil`) instead of deduping it, as `RestoreStalled` already does; a vector step added to `work-assignee-gone` in `work-stall.json`; README known-limitations line rewritten to the remaining case.
- **Sequencing/depends-on**: IC-02 (uses the `stall` member).
- **Risks**: the refresh must not republish an alert that was already published; it applies only when `Message == nil`. The already-published dedupe stays a documented limit (research F-06).

### IC-04 — MCP tool contracts

- **Purpose**: make every slice 3 work action reachable over MCP and make the descriptions tell the actions apart.
- **Relevant requirements**: FR-006, FR-007, FR-001.
- **Affected surfaces**: `internal/wake/tools.go` (`frozenToolDescriptors`, `toolSchemaDefinitions` gains the `cli.work.defer.response` entry, `toolArgv` bare-flag case for `no_external_effect` and a flat `relates_to` → `--relates-to`); `docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json`; `internal/wake/testdata/tool-schema-bundles.json`; `tools_test.go` (tool count 21→22, argument rows); `docs/collaboration.md` and README rows that say MCP lacks these actions.
- **Sequencing/depends-on**: IC-02 (single lane).
- **Risks**: the in-process validator ignores `allOf`/`not`/`if`; encode "`to` or `relates_to`" with `anyOf` inside the primary `oneOf` branch so both validators agree. `relates_to` on MCP is a flat message ID, because `toolArgv` drops object values.

## Test layers (budgeted up front)

- **Owning checks (vectors):** `capacity-proposal` (HTTP) and `capacity-proposal-cli`; `work-read-facts`; a new step sequence in `work-assignee-gone` for the retained not_begun; slice-5 status vectors updated, not added.
- **Go tests:** only the existing wake tables (`TestToolDescriptors`, `TestToolSchemaBundles`, `TestToolArguments`) gain rows. No new top-level `Test` function in the mission.
- **Must-cover security cases:** a session outside the project cannot propose or read (`capacity-proposal`); a worker cannot see another project's proposals; replay with the same key repeats no write; no bearer appears in descriptors or reads.

## Lanes guidance for tasks

One lane, one chain: IC-01 → IC-02 → IC-03 → IC-04. The shared files are `gates_test.go`, `README.md`, `surfaces.md`, `freeze.md`, `freeze-rows.txt`, `frozen-vector-ids.txt` and `contract-tests.md`; parallel lanes would collide on consolidation, as in slice 3. IC-02 and IC-03 share `stall.go`/`inactive.go` and may be one WP.

> **Correction (2026-12-21, post-merge Codex review):** the Storage line above is wrong that `install apply` snapshots first. A same-format update (3→3) takes no automatic snapshot; recovery to an older binary uses a `controller snapshot` taken before the first candidate write, as freeze row D85. A requested rollback does not yet probe the older binary first; tracked in kentonium3/agent-bus#82.
