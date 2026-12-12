# Tasks: Program messaging parity

Mission: `program-messaging-01M9MAJM`. Planning base and merge target: `feat/program-messaging` (mission branch `kitty/mission-program-messaging-01M9MAJM`; PR into `main` after the mission review, merge before 2026-12-18).

Sources:
- `plan.md` revision 4 (analyze r1 remediation; revision 3 plus the folded tasks-time deviations): Decisions PD-1..PD-18 (rulings recorded), the WP table, owned files, sanctioned out-of-map edits, test budget, risks and known limitations.
- `spec.md` incl. the Amendments (they win where they differ), `research.md`, `data-model.md`, `contracts/contracts-plan.md`, `quickstart.md`.

Routing:
- Codex gpt-6.2-sol (profile `implementer-ivan`) implements every WP, non-interactively; each prompt is self-contained.
- Claude Opus reviews every WP (judgment review): top Claude tier and a different vendor from the implementer, so the reviewer is at the author's tier or higher (charter review clause; mission owner ruling 2026-12-12, analyze r1 D2; the 2026-12-03 Sonnet routing does not apply to this mission). Two rounds per checkpoint for code, one for test-only or tooling fixes.
- Every prompt carries the lean-delivery@1 posture block verbatim.
- Caps rise only by measured deltas, with the reason, in the same commit.
- Every WP: `gofmt -l .` empty, targeted tests, pin regenerations it triggers, one untagged `go test ./...` before done; the real-binary vectorgates where scheduled (WP02, WP03 early run, WP04 full slice-1/4/5, WP05 slice-4a on a joined WP02+WP03+WP05 candidate, WP06 every CI slice gate 1/4/4a/5/6 plus tagged suites on the joined candidate).

Lanes: "lane A/B" below are the **plan lanes**. `lanes.json` computes six lanes, one per WP: plan lane A = `lane-a` (WP01) → `lane-b` (WP02) → `lane-c` (WP03) → `lane-d` (WP04); plan lane B = `lane-e` (WP05, after `lane-a`) and `lane-f` (WP06, after `lane-d` and `lane-e`). Worktrees and branches (`kitty/mission-program-messaging-01M9MAJM-lane-<x>`) follow the computed lanes.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Common `$defs` (`message_conversation`, `message_to_entry`, `program_to_entry`, `role_filter`, `program_history_item`), `message_view`/`message_header` widening, refusal reasons, send `not_found`, program `role_filter` projections, sanctioned wake mirrors | WP01 | |
| T002 | New `program.read` HTTP request/response and CLI response schemas; `vector.schema.json` `notifications_mark`/`notifications_exact` | WP01 | [P] |
| T003 | Slice-1 surfaces text (program messages, route and CLI rows, role filter, stored records) and freeze rows D83-D86 with the pin | WP01 | |
| T004 | `program_team` fixture and the eight flow vectors (three-projects, send-addressed, room-wide, address-refused, kinds, history, listen, held-revoked) | WP01 | |
| T005 | The seven security vectors (reply, replay, delivery-view, access, role-filter, isolation, inbox) | WP01 | |
| T006 | Amended `identity-lockout-all-routes` and any `program.json` stale-notice deltas | WP01 | [P] |
| T007 | Slice-4 exclusion text, `ho-program-excluded`, move list, CI count, slice-4b pins | WP01 | [P] |
| T008 | Slice-4a wake text, `wake-program-channel` fixture, `wake-program-event`, active ids | WP01 | [P] |
| T009 | Frozen ids, contract-tests indexes and counts, full offline check | WP01 | |
| T010 | `role_filter` in `program.configure`, record, digest (`omitempty`), store shape, schema and frozen override | WP02 | |
| T011 | Filter carried to membership; inspect, acknowledge and status gates | WP02 | |
| T012 | Replay recheck hook on program `governance.acknowledge` | WP02 | |
| T013 | Messaging `Programs` port, `eligible()`, `access()`, `Members.LiveInProject`, wiring | WP02 | |
| T014 | Program stale `instruction_changed` notice and its body | WP02 | |
| T015 | WP02 caps, the five existing program vectors on the real binary, full check | WP02 | |
| T016 | Address grammar: `message.send` request schema and the mode `Check` | WP03 | |
| T017 | Program send path, recipient resolution, snapshot, `messaging/messages` store widening | WP03 | |
| T018 | Program reply rule (any eligible member, reply to the author) | WP03 | |
| T019 | Retry `Scope` and `Replay` hooks on send and reply | WP03 | |
| T020 | Inbox, delivery-view and ack (fresh and replay) gates; `deliveries.go:157` scope fix | WP03 | |
| T021 | Hosted handover and reconcile exclusion of program deliveries | WP03 | |
| T022 | `TestProgramSendRollback`, messaging cap, early real-binary run of WP03's vectors | WP03 | |
| T023 | `Bucket.ScanFrom` and its test | WP04 | [P] |
| T024 | `program.read` op, handler, registration, transport-table row, shape test | WP04 | |
| T025 | Slice-5 operation enums and slice-4b pin regeneration | WP04 | |
| T026 | CLI `program read`, `message send --program` with optional `--to`, socket deadline and `TestLongPollDeadline` case | WP04 | [P] |
| T027 | Harness hold for `/v1/program/read` (`msg-program-listen`, `msg-program-held-revoked`) | WP04 | [P] |
| T028 | WP04 caps and the full slice-1, slice-4 and slice-5 vectorgates | WP04 | |
| T029 | `reply_to_bus` descriptor, frozen copy, tool count 21, bundle | WP05 | |
| T030 | Poller program candidates, exact program event, handover skip | WP05 | |
| T031 | `reply_to_bus` registration (armed on written output) and handler | WP05 | |
| T032 | `TestReplyToBus` | WP05 | |
| T033 | Provider harness `notifications_mark` / `notifications_exact` | WP05 | [P] |
| T034 | Wake cap, existing slice-4a vectors, gated `wake-program-event` run | WP05 | |
| T035 | `docs/agents/program-messaging.md` | WP06 | |
| T036 | `internal/cli/program_messaging_doc_test.go` grammar test | WP06 | |
| T037 | Baseline upgrade run from a `98388b5` store (NFR-005 owner), evidence archived | WP06 | [P] |
| T038 | Known limitations and the lean audit | WP06 | |
| T039 | Joined-candidate gate: every CI slice vectorgate (1, 4, 4a, 5, 6) plus untagged and tagged suites on all six WPs merged | WP06 | |

## Phase 1 - Contracts (lane A, day 1)

### WP01 - Contracts first: surfaces, freeze rows, schemas, fixtures and vectors

**Prompt**: `tasks/WP01-contracts-first.md`. **Dependencies**: none. **Lane**: plan A, computed `lane-a`, day 1. **Size**: JSON-heavy; 0 product lines.

**Summary**: every behaviour text, schema, fixture and vector before product code (C-002). The 15 slice-1 vectors, `ho-program-excluded` and `wake-program-event` validate and stay red on the binary; the untagged suite stays green. Independent test: `go run ./cmd/contract-test validate` on slices 1, 4 and 4a plus `go test ./internal/contracttest/...` and `go test ./...`.

T001 Common `$defs`, `message_view`/`message_header` widening, refusal reasons, send `not_found`, program `role_filter` projections, sanctioned wake mirrors (WP01)
T002 New `program.read` HTTP request/response and CLI response schemas; `vector.schema.json` `notifications_mark`/`notifications_exact` (WP01)
T003 Slice-1 surfaces text and freeze rows D83-D86 with the pin (WP01)
T004 `program_team` fixture and the eight flow vectors (WP01)
T005 The seven security vectors (WP01)
T006 Amended `identity-lockout-all-routes` and any `program.json` stale-notice deltas (WP01)
T007 Slice-4 exclusion text, `ho-program-excluded`, move list, CI count, slice-4b pins (WP01)
T008 Slice-4a wake text, `wake-program-channel` fixture, `wake-program-event`, active ids (WP01)
T009 Frozen ids, contract-tests indexes and counts, full offline check (WP01)

**Implementation sketch**: common definitions first (T001-T002), then text and freeze rows (T003), fixture and vectors (T004-T006), the slice-4 and slice-4a packages (T007-T008), bookkeeping (T009).
**Parallel**: T002, T006, T007, T008 touch disjoint files once T001 is in.
**Risks**: vector volume (fixture first, reuse existing step shapes); a schema edit turning a mirrored Go test red (staging rule: sanctioned mirrors or move the edit and record it); slice-4b pins (regenerated as a sanctioned edit).

## Phase 2 - Server (lane A, days 2-4)

### WP02 - Role filter, eligibility predicate, program access and the stale notice

**Prompt**: `tasks/WP02-role-filter-eligibility-access.md`. **Depends on WP01**. **Lane**: plan A, computed `lane-b`, day 2. **Size**: +100 to +150.

**Summary**: `program.configure role_filter`; inspect, acknowledge (fresh and replayed) and status gated; the one `eligible()` predicate (lease-deadline aware) and `access()` with the frozen refusal order; the program `instruction_changed` notice. Independent test: the five existing `program-*` vectors green on the real binary; `program_access_test.go` unit rows per clause.

T010 `role_filter` in `program.configure`, record, digest (`omitempty`), store shape, schema and frozen override (WP02)
T011 Filter carried to membership; inspect, acknowledge and status gates (WP02)
T012 Replay recheck hook on program `governance.acknowledge` (WP02)
T013 Messaging `Programs` port, `eligible()`, `access()`, `Members.LiveInProject`, wiring (WP02)
T014 Program stale `instruction_changed` notice and its body (WP02)
T015 WP02 caps, the five existing program vectors on the real binary, full check (WP02)

**Risks**: membership cap (5,228/5,232); a filter change not forcing re-acknowledgement (filter in the digest); the notice changing an existing program vector (WP01 delta).

### WP03 - Program send and reply, delivery-operation gates, handover exclusion and retry scope

**Prompt**: `tasks/WP03-program-send-reply-gates-retry.md`. **Depends on WP02**. **Lane**: plan A, computed `lane-c`, day 3. **Size**: +210 to +270.

**Summary**: program send and reply through the existing publish path with `conversation = program:<P>`; R-d grammar; grant-first authority order; inbox, delivery-view and ack (fresh and replay) gates; hosted handover and reconcile exclusion; retry scope per sender per program with replay recheck; `TestProgramSendRollback`. Independent test: the early real-binary run of `msg-program-send-addressed`, `-room-wide`, `-kinds`, `-reply`, `-replay`, `-delivery-view`, `-inbox` and slice-4 `ho-program-excluded`.

T016 Address grammar: `message.send` request schema and the mode `Check` (WP03)
T017 Program send path, recipient resolution, snapshot, `messaging/messages` store widening (WP03)
T018 Program reply rule (WP03)
T019 Retry `Scope` and `Replay` hooks on send and reply (WP03)
T020 Inbox, delivery-view and ack gates; `deliveries.go:157` scope fix (WP03)
T021 Hosted handover and reconcile exclusion (WP03)
T022 `TestProgramSendRollback`, messaging cap, early real-binary run (WP03)

**Risks**: a reused path projecting `program:` as a project; a historical party reading or replaying after revocation; messaging cap.

### WP04 - Program history and listen, route, CLI and harness hold; full slice gates

**Prompt**: `tasks/WP04-history-listen-route-cli.md`. **Depends on WP03**. **Lane**: plan A, computed `lane-d`, day 4. **Size**: +80 to +130.

**Summary**: `program.read` (access per snapshot, held reads included), `Bucket.ScanFrom`, route and slice-5 enums with the slice-4b pin regeneration, CLI `program read` and `message send --program`, the CLI socket deadline, the harness hold; then the full slice-1, slice-4 and slice-5 vectorgates green. Independent test: those three gates exit 0 with zero harness gaps.

T023 `Bucket.ScanFrom` and its test (WP04)
T024 `program.read` op, handler, registration, transport-table row, shape test (WP04)
T025 Slice-5 operation enums and slice-4b pin regeneration (WP04)
T026 CLI `program read`, `message send --program` with optional `--to`, socket deadline and `TestLongPollDeadline` case (WP04)
T027 Harness hold for `/v1/program/read` (WP04)
T028 WP04 caps and the full slice-1, slice-4 and slice-5 vectorgates (WP04)

**Risks**: route missing from slice-5 enums; a held read releasing content after revocation; the CLI spec parser lacking an optional repeated option.

## Phase 3 - Wake (lane B, days 2-4)

### WP05 - Program wake event, handover skip and reply_to_bus on the attach channel

**Prompt**: `tasks/WP05-program-wake-reply-to-bus.md`. **Depends on WP01** (claim gate). Its end-to-end `wake-program-event` run additionally waits for WP03 (and WP02 for the notice), per the plan's "WP01 (claim); WP03 (vector, binding at review)": the reviewer refuses approval without a pass log from a WP02+WP03+WP05 candidate, which the implementer builds in a throwaway worktree outside its lane (plan r4, analyze r1 C2). **Lane**: plan B, computed `lane-e`, days 2-4. **Size**: +180 to +260.

**Summary**: the attach poller emits one exact program event per program delivery and skips handover for program candidates; `reply_to_bus` replies to the author once its event line was written, with a deterministic retry key; the provider harness compares exact notification sequences. Independent test: `TestReplyToBus` with `-race`; existing slice-4a vectors green; `wake-program-event` green on a WP02+WP03+WP05 candidate.

T029 `reply_to_bus` descriptor, frozen copy, tool count 21, bundle (WP05)
T030 Poller program candidates, exact program event, handover skip (WP05)
T031 `reply_to_bus` registration and handler (WP05)
T032 `TestReplyToBus` (WP05)
T033 Provider harness `notifications_mark` / `notifications_exact` (WP05)
T034 Wake cap, existing slice-4a vectors, gated `wake-program-event` run (WP05)

**Parallel**: lane B runs beside WP02-WP04; its only shared file is the `wake` cap row (sanctioned; a different line from lane A's rows).
**Risks**: wake cap; missed wake or extra field; a reply accepted for an unwritten event; concurrent tool calls racing the registration map.

## Phase 4 - Polish (lane B, day 5)

### WP06 - Agent instructions with a grammar test, baseline upgrade run, known limitations and lean audit

**Prompt**: `tasks/WP06-agent-instructions-upgrade-audit.md`. **Depends on WP04, WP05**. **Lane**: plan B, computed `lane-f`, day 5. **Size**: +0 product.

**Summary**: `docs/agents/program-messaging.md` and a Go test that parses every command in it with the CLI grammar (PD-9); the one-time baseline upgrade run on an isolated root with archived evidence (PD-14); the joined-candidate run of every slice gate CI runs and the tagged suites (analyze r1 C1); known limitations; the lean audit. Independent test: `TestProgramMessagingDocCommandsParse`; the upgrade evidence README; the joined gate logs.

T035 `docs/agents/program-messaging.md` (WP06)
T036 `internal/cli/program_messaging_doc_test.go` grammar test (WP06)
T037 Baseline upgrade run from a `98388b5` store, evidence archived (WP06)
T038 Known limitations and the lean audit (WP06)
T039 Joined-candidate gate: every CI slice vectorgate (1, 4, 4a, 5, 6) plus untagged and tagged suites; red blocks WP06 (WP06)

**Risks**: doc drift (the test); the baseline not building offline (stop and report); touching a live root (fresh root, hat and port under `~/agent-notes`); a cross-WP regression no single WP ran (the joined gate; slice-6 uses the local selector `all-ci-local`, see quickstart).

Then: mission review (Claude), post-merge Codex review, fixes, PR into `main` (days 5-6).

## Dependencies

- WP01 → WP02 → WP03 → WP04 (lane A, serial).
- WP01 → WP05 (lane B); WP05's `wake-program-event` run waits for WP03 and is binding at review (C2).
- WP04 + WP05 → WP06.

Depends on WP01: WP02, WP05. Depends on WP02: WP03. Depends on WP03: WP04. Depends on WP04, WP05: WP06.

## Ownership and sanctioned edits

Owned files are disjoint (see each prompt's frontmatter). Sanctioned out-of-map edits are exactly the plan's table, repeated in each prompt.

Deviations from `plan.md` made at tasks time — **all six folded into plan r4** (owned files, sanctioned edits, vectorgate commands) and `contracts/contracts-plan.md` (slice-4b pins); kept here for the record:
1. **Slice-4b pins in WP01.** The contracts plan says WP01 edits no slice-4b-pinned file, but `docs/design/slice-4-contracts/surfaces.md`, `contract-tests.md` and `vectors/handover.json` are pinned in `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`. WP01 gets a sanctioned regeneration of that file (owner WP04).
2. **Two unowned files assigned to WP01.** `internal/contracttest/gates/move_test.go` (`sliceFourVectors["handover.json"]` pins the exact slice-4 ids) and `.github/workflows/ci.yml` (the slice-4 gate asserts `passed (81)`, which becomes 82) must change when `ho-program-excluded` is added; neither was in any owned list.
3. **"CLI export-file input schema" has no file.** `internal/cli/grammar.go:230-235` sends the `program.configure` export file verbatim as the request body, so the HTTP request schema is the only schema; WP02's sanctioned `internal/cli/slice2.go` edit is expected to be unused.
4. **"And their tests" resolved to existing files only.** WP02: `governance/{programs,shapes,inspect}_test.go`, `membership/{standing,sessions,join}_test.go` (there is no `governance/api_test.go`). WP03: `messaging/{messages,deliveries,read,ack}_test.go` (the handover and reconcile tests live in `internal/api` and stay unowned; the vectors own those behaviours).
5. **Vectorgate command shape.** The prompts use `quickstart.md`'s command plus `--logical-time` (as CI runs it, `.github/workflows/ci.yml:144,308,404,521`) and `--require-zero-exclusions` for slice-4: the harness hold for the two listen vectors needs the contract-clock wire.
6. **WP05 dependency encoding.** Frontmatter `dependencies: [WP01]` so lane B can start on day 2. Ruled by the mission owner (2026-12-12, analyze r1 C2): keep `[WP01]` as a soft claim gate, but the gate is binding for the reviewer, who refuses approval without a `wake-program-event` pass log from a WP02+WP03+WP05 candidate; the implementer builds that candidate in a throwaway `git worktree` outside its lane with `git merge --no-commit`, then discards it (supersedes "no worktree or merge by the implementer").
7. **Analyze r1 (plan r4).** `internal/cli/commands_test.go` and `grammar_test.go` were unowned; both are now WP04's (the new command and option change the exhaustive list in `commands_test.go`). The expired-but-unswept lease has one owner, WP02's `program_access_test.go` row. WP06 gains T039 (joined gate).

## Requirement coverage

| WP | Requirements |
|---|---|
| WP01 | C-002, C-004, NFR-002, NFR-006, SC-004 |
| WP02 | FR-013, FR-014, NFR-005 |
| WP03 | FR-001, FR-002, FR-003, FR-004, FR-007, FR-010, FR-011, FR-012, FR-015, NFR-001, NFR-003, C-001, SC-003 |
| WP04 | FR-005, FR-006, FR-013, NFR-001, NFR-004, NFR-006, SC-001, SC-002, SC-004 |
| WP05 | FR-008, FR-009, FR-010, NFR-001, NFR-002, SC-002 |
| WP06 | FR-016, NFR-005, C-003, C-005 |

Every FR-001..FR-016, NFR-001..NFR-006, SC-001..SC-004 and C-001..C-005 has at least one owning WP. C-003 (no live host changes) and C-005 (lean delivery) bind every WP through the standing rules and posture block; WP06 owns their recorded evidence (isolated-root upgrade run, lean audit).
