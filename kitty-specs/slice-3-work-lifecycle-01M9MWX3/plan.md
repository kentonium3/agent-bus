# Implementation Plan: Slice 3: work lifecycle

**Branch**: `kitty/mission-slice-3-work-lifecycle-01M9MWX3` → `feat/slice-3-work-lifecycle` | **Date**: 2026-12-12 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-3-work-lifecycle-01M9MWX3/spec.md`

## Summary

This plan completes the Go bus's work lifecycle with these additions:

- cooperative cancellation of begun work (O5);
- a `cancelled` finish (O3);
- holder defer (D5);
- request-related discussion (M5 `relates_to`);
- non-binding capacity proposals;
- two new manager stall rules, `inactive` and `assignee_gone`;
- read projections for all of these;
- updated MCP descriptors and help.

Everything persisted moves to store format 4 with a widening `3→4` migration. The existing assignment, recovery and alert machinery is reused; there is no new state machine and no new service. Decisions R-01..R-10 are in [research.md](research.md); entities and transitions are in [data-model.md](data-model.md); the surface summary is in [contracts/work-lifecycle.md](contracts/work-lifecycle.md).

## Planning alignment

The lead's rulings at the head of the brief (2026-12-12) answer the planning questions:

| Question | Answer |
|---|---|
| Stall scope and activity evidence | Assigned work only. Activity is related progress from the assignee, not heartbeats, reads or unrelated traffic. |
| Cancellation authority | Current requester or current lead, with successor behaviour documented. |
| Capacity | Non-binding, inspectable proposals only. |
| Inspection UX | The two-read flow stays. |

The remaining design choices are made in research.md and go to the post-plan Codex review.

## Technical Context

**Language/Version**: Go (version per `go.mod`), the standard library only.
**Primary Dependencies**: none new. The existing internal packages are messaging, manager, membership, roster, governance, storage/migrate, contract, api, cli and wake.
**Storage**: the embedded bus store, moving from format 3 to format 4. The format-4 changes add optional members and one new family (`messaging/capacity`). A registered `3→4` migration step carries the existing data forward.
**Testing**:
- Black-box contract vectors run against the built binary (`cmd/contract-test`). These are the owning checks, one per behaviour.
- Existing Go unit and acceptance tests in the touched packages.
- The local CI mirror: gofmt; go vet for linux, windows and darwin; `go test ./...`; `-tags contractclock`; `-tags hostedintegration`; buildgate; `contract-test validate`; hygiene.
**Target Platform**: Linux, macOS and Windows (one binary per OS and architecture).
**Project Type**: a single Go module (`cmd/`, `internal/`, `docs/design/`).
**Performance Goals**: no new hot path. A new deadline-index entry costs one index write per begin, related progress or defer.
**Constraints**:
- No secret appears in projections, notices or alerts.
- Every write carries a retry key and replays without repeating its effect.
- Size caps are raised only by measured deltas.
- No live-bus changes.
**Scale/Scope**: about 1–2k production lines, plus contracts and vectors, in about 7–9 WPs.

## Charter Check

| Principle | Status |
|---|---|
| P2 Contracts first | Every new or changed surface gets its schema and an owning vector before its implementation is approved (NFR-001). |
| P3 One writer | messaging owns obligations, deliveries, messages, capacity proposals and the deadline index. manager owns alerts. Work read computes `stall` from messaging facts rather than reading manager records. |
| P4 Explicit state machines | O3, O5 and D5 are enforced in `messaging/work.go`, the existing single place. |
| P5 Idempotent | All new writes carry retry keys. A repeated cancellation request returns `unchanged`. |
| P6 Honest results | `cancelled` requires a recorded request. Status reports the actual outcome. |
| P7 Nothing hidden | Cancellation, defer, stall and capacity proposals are all readable. |
| P15 Fix forward | Format 4 ships with a migration and an upgrade vector, and keeps the snapshot-restore behaviour. |
| Lean rule | One owning vector per behaviour. Two review rounds. Caps raised by measured deltas. |
| Boundary | No stall rule touches mission state, and nothing assigns or re-executes work. |

No violations, so Complexity Tracking is empty.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-3-work-lifecycle-01M9MWX3/
├── spec.md  plan.md  research.md  data-model.md  quickstart.md
├── contracts/work-lifecycle.md
├── checklists/requirements.md
└── tasks.md, tasks/  (from /spec-kitty.tasks)
```

### Source Code (repository root)

```
internal/messaging/   work.go, stall.go, obligations.go, messages.go, api.go, (new) capacity.go
internal/manager/     alerts.go, publish.go
internal/membership/  expiry.go, remove.go (assignee-gone hook call sites)
internal/core/        due.go, types.go
internal/governance/  shapes.go, policies.go, digest.go, source.go (stall_inactive_seconds)
internal/storage/     format.go, migrate/ (step4.go, frozen.go format4Changes)
internal/cli/         commands.go, help.go
internal/wake/        tools.go (+ tools_test pins, testdata bundles)
internal/buildgate/   gates_test.go (caps; each WP raises the caps it grows, all in one chain)
docs/design/slice-1-contracts/   schemas/{http,cli,events,store}, common.schema.json, vectors/{work,messages,store-migrate,...}.json, surfaces.md, freeze.md
docs/design/slice-4a-contracts/  schemas/local/mcp-tools.schema.json
internal/contracttest/gates/testdata/  freeze-rows.txt, frozen-vector-ids.txt
README.md (work actions table)
```

## Implementation Concern Map

### IC-01 — Store format 4 and contracts

- **Purpose**: define every new or changed schema, the freeze rows and the format-4 shapes and migration first, so that behaviour work has fixed contracts to target.
- **Relevant requirements**: NFR-001, NFR-006, C-002, FR-001.
- **Affected surfaces**: `storage/format.go`; `storage/migrate/` (a new step, format4Changes); `docs/design/slice-1-contracts/schemas/**`; `common.schema.json`; freeze.md; freeze-rows.txt; frozen-vector-ids.txt; surfaces.md (the format text).
- **Sequencing/depends-on**: none. Everything else depends on it.
- **Risks**: `st-newer-format-3` and the surfaces.md format text must move to format 4 consistently. The governance export shape changes with the expiry key.
- **Cross-mission risk (lead, 2026-12-12):** worker B's program-messaging mission widens format 3 in place (no format step), adding program `role_filter` and program deliveries. It will likely merge to `main` before this mission. So the `3→4` step must accept a format-3 store written by `main` after B's merge, including B's members. Mitigation:
  - build `frozen.go`'s format-4 shapes by widening the *current* format-3 shapes, never a copy;
  - before the PR, merge `main` into `feat/slice-3-work-lifecycle` (merge, never rebase);
  - rerun `st-migrate-format-3-to-4` on a store produced by the merged `main` binary, with at least one program delivery present.

### IC-02 — Cooperative cancellation and cancelled finish

- **Purpose**: implement O5 and O3, plus the related note to the assignee.
- **Relevant requirements**: FR-002, FR-003, FR-001.
- **Affected surfaces**: `messaging/work.go` (cancelShape, finishShape, cancel, finish); the `work-cancel-begun` vector, which becomes positive; a new vector, `work-cancel-cooperative-finish`.
- **Sequencing/depends-on**: IC-01, and IC-03 for the related-note delivery.
- **Risks**: serialization with finish; authority for a successor lead; the replay or `unchanged` path must not send a second notice.

### IC-03 — Request relation on messages and activity

- **Purpose**: add `relates_to`, two-party delivery and the assignee-progress activity stamp.
- **Relevant requirements**: FR-005, part of FR-007.
- **Affected surfaces**: `messaging/messages.go` (sendShape, send, resolveRecipients); the delivery activity fields; a new vector, `msg-work-related`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: leaking whether a request exists (use `not_found` uniformly); the requester side after a lead succession.

### IC-04 — Holder defer

- **Purpose**: implement D5 and the not-begun guard change.
- **Relevant requirements**: FR-004.
- **Affected surfaces**: `messaging/work.go` (the new op); `stall.go` (the Apply guard); a new vector, `work-defer`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: the episode math after a defer; capacity must stay reserved.

### IC-05 — Stall rules inactive and assignee_gone

- **Purpose**: detect silent begun work and gone assignees, with one alert per episode and no automatic action.
- **Relevant requirements**: FR-007, FR-009.
- **Affected surfaces**: `core/due.go`; `messaging/stall.go`; `manager/alerts.go`; `manager/publish.go`; `membership/expiry.go` and `remove.go` (the hook); the governance expiry key; new vectors `work-inactive` and `work-assignee-gone`.
- **Sequencing/depends-on**: IC-01 and IC-03 (activity stamp); IC-04 (deadline handling on defer).
- **Risks**: double alerts with `delivery_stalled` and `not_begun`; catch-up after a restart (existing sweeper).

### IC-06 — Capacity proposals

- **Purpose**: add the `capacity.request` and `capacity.read` ops and the bounded proposal family.
- **Relevant requirements**: FR-006.
- **Affected surfaces**: a new `messaging/capacity.go`; the op table; CLI rows; a new vector, `capacity-proposal`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: none significant; it is independent.

### IC-07 — Projections, tool descriptors, help and size caps

- **Purpose**: show the new facts in work read; update the MCP descriptors, CLI help, README and surfaces; raise only the caps this concern grows.
- **Relevant requirements**: FR-008, FR-010, NFR-004, NFR-005.
- **Affected surfaces**: `messaging/obligations.go`; `common.schema.json` obligation_view (shape fixed in IC-01); `wake/tools.go` and its pins; `cli/help.go`; README; `buildgate/gates_test.go`.
- **Sequencing/depends-on**: all of the above. It is the last concern.
- **Risks**: the MCP descriptor byte-pin; the 20→21 tool count.

## Test layers (budgeted up front)

- **Owning checks:** black-box contract vectors, one per behaviour, as listed above and in the brief's section 6. Existing work vectors are the FR-001 ratchet.
- **Go unit tests:** only where a vector cannot reach the behaviour, such as migration-step internals and the deadline-guard edge after a defer.
- **Must-cover security cases:**
  - third-party exclusion for related messages;
  - out-of-scope `not_found` that reveals nothing;
  - cancellation authority (`forbidden` for anyone who is not the current lead or the current requester);
  - no secret appearing in notices, projections or alerts;
  - replay under the same retry key repeating no effect.

## Lanes guidance for tasks

The shared files are `work.go`, `messages.go`, `stall.go`, `common.schema.json`, the vectors files and `gates_test.go`. They make parallel lanes collide on consolidation, as in the Windows mission. So the WPs run as one dependency chain in a single lane. Each WP raises the caps it grows, in the same commit as the growth. Capacity (IC-06) also grows `messaging`, so it joins the chain rather than running in parallel.

## Amendment 2026-12-12: widen store format 3 in place (lead ruling)

**Ruling.** Lead discussion `discussion-57391517…` ("Ruling: option B, widen format 3 in place"), 2026-12-12 13:35Z. This amendment overrides every earlier mention of store format 4, the `3→4` step and PP-1 migration initialization in this plan, `research.md`, `data-model.md` and the WP prompts.

**Why.** WP02's first implementation showed that a format bump ripples through frozen slice-5 and slice-6 contracts that this plan never counted:
- the slice-6 installer and rollback vectors, which treat the candidate binary as the "format-3 release";
- the slice-5 migration-plan lengths;
- the e2e rollback and apply-timing rehearsals;
- the contract-test stub self-tests.

The Go store starts empty at cutover (drain-and-fresh-start), so a bump buys nothing before then.

**What changes.**
- **Store format stays 3.** Slice 3 adds its members to the current format-3 shapes in place: obligation `cancel_requested_by/at`, `cancel_reason`; delivery `last_activity_at`, `episode_seq`, `last_defer`; message `relates_to`; alert rules `inactive` and `assignee_gone`; expiry `stall_inactive_seconds`. It also adds the new family `messaging/capacity`.
- **Optional and disjoint.** Every new member is optional and disjoint from worker B's program-messaging in-place widenings (program `role_filter`, program deliveries), so the two merge cleanly.
- **No migration step.** There is no `step4.go`, no format-text vector change and no `st-migrate-format-3-to-4`. `TestStep4` and `TestMigratedBegunGoesInactive` are dropped.
- **Upgrade check (NFR-006).** A format-3 store written by `main` (at or after `f9caba8`, and after merging main, by the merged main) reopens under the slice 3 binary with every open obligation and pending or leased delivery intact. The orchestrator runs this cross-binary check before the PR and records it as evidence. In-repo, the existing reopen vectors keep proving that format-3 records without the new members stay valid.
- **Older binaries (downgrade).** `storage.Open` validates every stored record against the registered shapes (`internal/storage/store.go` `validateFamilies`). An older format-3 binary that meets a record carrying a slice 3 member therefore **refuses to open the store** with `record_corrupt`. It never silently drops members or runs on partial data. `install apply` snapshots the store before applying, so rolling back to an older release restores that snapshot. Refusal is the safe outcome, and it is the stated behaviour.
- **Absent members on existing records.** A delivery written before slice 3 has no `episode_seq`, and it reads as 1. A leased delivery with no `last_activity_at` has no inactive deadline until its next begin or related progress.
- **PP-1 becomes a known limitation**, with no startup backfill (lead ruling): work begun before an upgrade is watched for inactivity from its next begin or related progress. This is rare, and no production Go store exists before cutover.
- **Constitution P15:** fix forward is unchanged. The plan no longer ships a format step.


## Amendment 2026-12-12: smaller cut for the 2026-12-13 cutover (lead ruling)

Per the lead ruling 2026-12-12 19:04Z (bus discussion lead-a-slice3-smaller-cut), under Kent's 2026-12-12 decisions D4 (cutover needs slice 3 stall detection) and D5 (cutover on 2026-12-13):
- **FR-006 (capacity proposals) is descoped** to a follow-up mission, and WP07 is cancelled. The `messaging/capacity` store family that WP02 registered stays as an additive, unused family; the follow-up mission builds on it.
- **FR-008 (inspection of new facts) is descoped** to the same follow-up: WP08's T033 and T034 are marked not applicable.
- **FR-010 is cut to its documentation part.** CLI help and README rows for what lands (cancel reason, defer, stall rules, relates-to) stay in WP08 (T036), as does the final measurement (T037). The MCP tool descriptors (T035), including the `message.send` `relates_to` input, go to the follow-up. Agents use the CLI for the new actions meanwhile.
- WP08 now depends on WP06 instead of WP07.
- Delivered by this mission: FR-001 to FR-005, FR-007 and FR-009, plus FR-010's documentation part.
