# Tasks: Slice 3: work lifecycle

**Mission**: `slice-3-work-lifecycle-01M9MWX3` · **Target**: `feat/slice-3-work-lifecycle` · **Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

All eight work packages form one dependency chain and run in a single lane (plan, "Lanes guidance"). Each WP raises only the size caps it grows, in the same commit as the growth.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Widen existing work requests | WP01 | |
| T002 | Message relation | WP01 | |
| T003 | Shared definitions | WP01 | |
| T004 | surfaces.md and the slice 3 freeze row | WP01 | |
| T005 | MCP bundles, then validate | WP01 | |
| T006 | Widen the format-3 shapes in place | WP02 | |
| T007 | Absent members on existing records (PP-1 known limitation) | WP02 | |
| T008 | Go record shapes accept the new members | WP02 | |
| T009 | Expiry key, default helper and rule constants | WP02 | |
| T010 | Prove the in-place widening | WP02 | |
| T038 | Store schemas, widened in place | WP02 | |
| T011 | relates_to validation and parties | WP03 | |
| T012 | Publish and store the relation | WP03 | |
| T013 | Activity stamp | WP03 | |
| T014 | CLI flag and owning vector | WP03 | |
| T015 | Cancel paths | WP04 | |
| T016 | Authority (PP-6) | WP04 | |
| T017 | Cancelled finish (O3) | WP04 | |
| T018 | CLI and owning vectors | WP04 | |
| T019 | Ratchet | WP04 | |
| T039 | Cancel response schemas | WP04 | |
| T020 | work.defer op | WP05 | |
| T021 | Defer effect | WP05 | |
| T022 | Not-begun guard (PP-7) | WP05 | |
| T023 | CLI and owning vector | WP05 | |
| T040 | Defer schemas and route | WP05 | |
| T024 | Inactive deadline | WP06 | |
| T025 | assignee_gone | WP06 | |
| T026 | Manager rules and rule-specific republication | WP06 | |
| T027 | Owning vectors | WP06 | |
| T029 | Proposal family and record | WP07 | |
| T030 | Ops | WP07 | |
| T031 | CLI rows | WP07 | |
| T032 | Owning vector | WP07 | |
| T041 | Capacity schemas and routes | WP07 | |
| T033 | obligation_view facts | WP08 | |
| T034 | Owning vector for read facts | WP08 | |
| T035 | MCP tool descriptors (FR-010) | WP08 | |
| T036 | CLI help and README | WP08 | |
| T037 | Final measurement | WP08 | |

## WP01 – Shared contract widening and normative text (IC-01)

**Prompt**: [tasks/WP01-contracts-and-freeze.md](tasks/WP01-contracts-and-freeze.md)
**Dependencies**: none
**Requirements**: NFR-001, NFR-003

**Summary**: Widen the shared contract for slice 3 where no new operation or store format is involved, write the full slice 3 normative text, and open freeze row D83.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T001 Widen existing work requests (WP01)
T002 Message relation (WP01)
T003 Shared definitions (WP01)
T004 surfaces.md and the slice 3 freeze row (WP01)
T005 MCP bundles, then validate (WP01)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP02 – Store widening in place and policy foundation (IC-01)

**Prompt**: [tasks/WP02-store-format-4-and-policy.md](tasks/WP02-store-format-4-and-policy.md)
**Dependencies**: Depends on WP01
**Requirements**: NFR-006, NFR-002, C-002

**Summary**: Widen the current format-3 store shapes in place with every slice 3 member and the capacity family (plan amendment, 2026-12-12), define absent-member defaults, and add the policy threshold and rule constants.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T006 Widen the format-3 shapes in place (WP02)
T007 Absent members on existing records (PP-1 known limitation) (WP02)
T008 Go record shapes accept the new members (WP02)
T009 Expiry key, default helper and rule constants (WP02)
T010 Prove the in-place widening (WP02)
T038 Store schemas, widened in place (WP02)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP03 – Request-related messages and activity stamp (IC-03)

**Prompt**: [tasks/WP03-request-relation-and-activity.md](tasks/WP03-request-relation-and-activity.md)
**Dependencies**: Depends on WP02
**Requirements**: FR-005, NFR-003

**Summary**: Implement request-related discussion: validation, two-party delivery, the uniform `not_found`, and successor-lead routing. Also implement the assignee-progress activity stamp.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T011 relates_to validation and parties (WP03)
T012 Publish and store the relation (WP03)
T013 Activity stamp (WP03)
T014 CLI flag and owning vector (WP03)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP04 – Cooperative cancellation and cancelled finish (IC-02)

**Prompt**: [tasks/WP04-cooperative-cancellation.md](tasks/WP04-cooperative-cancellation.md)
**Dependencies**: Depends on WP03
**Requirements**: FR-002, FR-003, FR-001, C-006

**Summary**: Implement cooperative cancellation of begun work (O5), the `cancelled` finish (O3), cancellation of deferred pending work (PP-4) and the authority rule (PP-6).

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T015 Cancel paths (WP04)
T016 Authority (PP-6) (WP04)
T017 Cancelled finish (O3) (WP04)
T018 CLI and owning vectors (WP04)
T019 Ratchet (WP04)
T039 Cancel response schemas (WP04)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP05 – Holder defer (IC-04)

**Prompt**: [tasks/WP05-holder-defer.md](tasks/WP05-holder-defer.md)
**Dependencies**: Depends on WP04
**Requirements**: FR-004

**Summary**: Implement the holder-only `work defer` (D5), with the not-begun re-arm and the PP-7 guard.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T020 work.defer op (WP05)
T021 Defer effect (WP05)
T022 Not-begun guard (PP-7) (WP05)
T023 CLI and owning vector (WP05)
T040 Defer schemas and route (WP05)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP06 – Stall rules inactive and assignee_gone (IC-05)

**Prompt**: [tasks/WP06-stall-rules.md](tasks/WP06-stall-rules.md)
**Dependencies**: Depends on WP05
**Requirements**: FR-007, FR-009, C-001

**Summary**: Implement the `inactive` and `assignee_gone` stall rules, with rule-specific episode republication, so that each episode gets exactly one alert and nothing happens automatically.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T024 Inactive deadline (WP06)
T025 assignee_gone (WP06)
T026 Manager rules and rule-specific republication (WP06)
T027 Owning vectors (WP06)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP07 – Capacity proposals (IC-06)

**Prompt**: [tasks/WP07-capacity-proposals.md](tasks/WP07-capacity-proposals.md)
**Dependencies**: Depends on WP06
**Requirements**: FR-006

**Summary**: Implement non-binding capacity proposals and their read.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T029 Proposal family and record (WP07)
T030 Ops (WP07)
T031 CLI rows (WP07)
T032 Owning vector (WP07)
T041 Capacity schemas and routes (WP07)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## WP08 – Work read facts, MCP tools, help and README (IC-07)

**Prompt**: [tasks/WP08-projections-tools-docs.md](tasks/WP08-projections-tools-docs.md)
**Dependencies**: Depends on WP07
**Requirements**: FR-008, FR-010, NFR-004, NFR-005

**Summary**: Make the new facts readable, update the agent-facing tool contracts and help, and close the mission's surfaces.

**Included subtasks** (tracked with `spec-kitty agent tasks mark-status`):

T033 obligation_view facts (WP08)
T034 Owning vector for read facts (WP08)
T035 MCP tool descriptors (FR-010) (WP08)
T036 CLI help and README (WP08)
T037 Final measurement (WP08)

**Independent test**: the owning vector(s) named in the prompt pass against the built binary; existing vectors stay green.

## Parallel opportunities

None by design: one chain, one lane, to keep the shared files (`work.go`, `messages.go`, `stall.go`, `gates_test.go`, `commands.go`) off parallel lanes.

## MVP

WP01–WP04 deliver the contract, the store format, related discussion and cooperative cancellation. That is the smallest set that closes the daily-use gap in cancelling live work.


## Amendment 2026-12-12: smaller cut for the 2026-12-13 cutover (lead ruling)

Per the lead ruling 2026-12-12 19:04Z (bus discussion lead-a-slice3-smaller-cut), under Kent's 2026-12-12 decisions D4 (cutover needs slice 3 stall detection) and D5 (cutover on 2026-12-13):
- **FR-006 (capacity proposals) is descoped** to a follow-up mission, and WP07 is cancelled. The `messaging/capacity` store family that WP02 registered stays as an additive, unused family; the follow-up mission builds on it.
- **FR-008 (inspection of new facts) is descoped** to the same follow-up: WP08's T033 and T034 are marked not applicable.
- **FR-010 is cut to its documentation part.** CLI help and README rows for what lands (cancel reason, defer, stall rules, relates-to) stay in WP08 (T036), as does the final measurement (T037). The MCP tool descriptors (T035), including the `message.send` `relates_to` input, go to the follow-up. Agents use the CLI for the new actions meanwhile.
- WP08 now depends on WP06 instead of WP07.
- Delivered by this mission: FR-001 to FR-005, FR-007 and FR-009, plus FR-010's documentation part.
