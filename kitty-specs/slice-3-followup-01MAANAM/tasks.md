# Tasks: Slice 3 follow-up: capacity proposals, work-read facts and MCP tool contracts

**Mission**: `slice-3-followup-01MAANAM` · **Target**: `feat/slice-3-followup` · **Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

All five work packages form one dependency chain and run in a single lane (plan, "Lanes guidance"): they share the size-gate file, the README, the slice-1 freeze row D89 and its pins, and the vector index. Each WP raises only the size caps it grows, in the same commit as the growth. Claude implements; every review is cross-vendor (Codex, or a different Claude model if Codex is rate-limited, with the models named in the review record).

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Governance: a project's role entries | WP01 | |
| T002 | capacity.request and capacity.read ops | WP01 | |
| T003 | Capacity schemas, definition pin, D89 | WP01 | |
| T004 | CLI rows, shapes and help | WP01 | |
| T005 | Route and transport counts | WP01 | |
| T006 | Owning vectors capacity-proposal(-cli) | WP01 | |
| T007 | familyReads and status tests | WP02 | |
| T008 | Slice-5 schemas and text | WP02 | |
| T009 | Slice-5 vectors | WP02 | |
| T010 | Delivery stall member in every shape | WP03 | |
| T011 | Stamp where each rule applies | WP03 | |
| T012 | Clear at the episode-reset points | WP03 | |
| T013 | Fill obligation_view | WP03 | |
| T014 | Owning vector work-read-facts | WP03 | |
| T015 | Known limitation for pre-upgrade stalls | WP03 | |
| T016 | Rule-specific currency in WorkStallState | WP04 | |
| T017 | Refresh a never-published not_begun record | WP04 | |
| T018 | Owning steps in work-assignee-gone | WP04 | |
| T019 | README limitation | WP04 | |
| T020 | MCP descriptors | WP05 | |
| T021 | Tool wiring (definitions, argv) | WP05 | |
| T022 | Descriptor pins and argument rows | WP05 | |
| T023 | Docs that said MCP lacks these actions | WP05 | |
| T024 | Final measurement | WP05 | |

## WP01 – Capacity proposals (IC-01)

**Prompt**: [tasks/WP01-capacity-proposals.md](tasks/WP01-capacity-proposals.md)
**Dependencies**: none
**Requirements**: FR-002, FR-003, NFR-002, NFR-003

**Summary**: Add `capacity.request` and `capacity.read` on the registered `messaging/capacity` family. Advisory only; standing checked on request, replay and read. Independent test: propose, read back, and see roster eligibility unchanged.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):
T001 Governance: a project's role entries (WP01)
T002 capacity.request and capacity.read ops (WP01)
T003 Capacity schemas, definition pin, D89 (WP01)
T004 CLI rows, shapes and help (WP01)
T005 Route and transport counts (WP01)
T006 Owning vectors capacity-proposal(-cli) (WP01)

**Implementation sketch**: governance read → ops and replay hook → schemas and pins → CLI → counts → vectors.
**Risks**: a proposal changing capacity (vector step b); stale standing on replay (PP-2).

## WP02 – Controller status names capacity.read (IC-01)

**Prompt**: [tasks/WP02-controller-status-capacity-read.md](tasks/WP02-controller-status-capacity-read.md)
**Dependencies**: Depends on WP01
**Requirements**: FR-004

**Summary**: Point the capacity family's read op at `capacity.read` in controller status and the slice-5 contracts; add the two op names to the slice-5 enums. Mechanical, one dated note.

**Included subtasks**:
T007 familyReads and status tests (WP02)
T008 Slice-5 schemas and text (WP02)
T009 Slice-5 vectors (WP02)

**Risks**: an over-broad edit touching other families; read the whole diff.

## WP03 – Delivery stall record and work-read facts (IC-02)

**Prompt**: [tasks/WP03-delivery-stall-and-read-facts.md](tasks/WP03-delivery-stall-and-read-facts.md)
**Dependencies**: Depends on WP02
**Requirements**: FR-005, FR-001, NFR-006

**Summary**: Add the optional delivery member `stall {rule, since}`, stamped where each work rule applies and cleared at the episode-reset points, and fill `cancellation`, `last_defer` and `stall` in `work.read`.

**Included subtasks**:
T010 Delivery stall member in every shape (WP03)
T011 Stamp where each rule applies (WP03)
T012 Clear at the episode-reset points (WP03)
T013 Fill obligation_view (WP03)
T014 Owning vector work-read-facts (WP03)
T015 Known limitation for pre-upgrade stalls (WP03)

**Risks**: a missed clear shows a stale stall (vector exercises progress and return).

## WP04 – Retained not_begun alert after an assignee returns (IC-03)

**Prompt**: [tasks/WP04-retained-not-begun.md](tasks/WP04-retained-not-begun.md)
**Dependencies**: Depends on WP03
**Requirements**: FR-008

**Summary**: `not_begun` currency comes from the delivery's `stall` member (PP-1, not_begun only); a never-published record is refreshed instead of deduped. The already-published dedupe stays a README limit.

**Included subtasks**:
T016 Rule-specific currency in WorkStallState (WP04)
T017 Refresh a never-published not_begun record (WP04)
T018 Owning steps in work-assignee-gone (WP04)
T019 README limitation (WP04)

**Risks**: changing `assignee_gone` currency by accident (existing steps guard it).

## WP05 – MCP tool contracts (IC-04)

**Prompt**: [tasks/WP05-mcp-tool-contracts.md](tasks/WP05-mcp-tool-contracts.md)
**Dependencies**: Depends on WP04
**Requirements**: FR-006, FR-007, FR-001, NFR-004, NFR-005

**Summary**: 22 tools: `work_defer`, cooperative `work_cancel`, `cancelled` finish, `relates_to` on `message_send`, and descriptions that name each action's class. Docs updated; final measurement for the lean audit.

**Included subtasks**:
T020 MCP descriptors (WP05)
T021 Tool wiring (definitions, argv) (WP05)
T022 Descriptor pins and argument rows (WP05)
T023 Docs that said MCP lacks these actions (WP05)
T024 Final measurement (WP05)

**Risks**: validator disagreement (`anyOf` inside `oneOf`); `relates_to` dropped if sent as an object.
