# Work Packages: Seat lifecycle defects

**Inputs**: `kitty-specs/seat-lifecycle-defects-01MAAT2P/` — spec.md, plan.md (AD-1..AD-10, IC-01..IC-10), research.md (R-1..R-12), data-model.md, contracts/contract-deltas.md (K-1..K-13), quickstart.md
**Prerequisites**: plan.md and the lead's rulings at the plan-review point (research.md R-12)
**Branches**: planning base and merge target `feat/seat-lifecycle-defects`; execution worktrees come from the computed lanes in `lanes.json`
**Implementation host**: a seat with Go 1.27.4 (Office4). Implementer: Claude. Counted review: Codex `gpt-6.2-astra` (R-12 ruling 6). A cheaper-model review alone is never counted; if Codex cannot review, park the WP and tell the lead.

**Tests**: required. The spec demands reproduce-first tests (quickstart.md "reproduce first"): each such test is written and seen failing on the base commit `1e2e6f27` before the fix. Contract vectors come first (charter P2).

**Ownership**: no two WPs share a file. Where a WP must touch a file another WP owns (for example an existing test that pins old behaviour), it makes the smallest edit and records a one-line rationale with `spec-kitty agent tasks add-history`.

**Task tracking**: subtask rows below are reference rows. Record completion with `spec-kitty agent tasks mark-status T001 --status done`.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Digest and republish contracts (K-1) | WP01 | |
| T002 | Store format 4 and migration contracts (K-2) | WP01 | |
| T003 | Standing, assignee, roster and continuity contracts (K-3, K-4, K-11, K-12) | WP01 | |
| T004 | Program access contracts (K-5) | WP01 | |
| T005 | Warning, session status and timer-refresh contracts (K-6, K-13) | WP01 | |
| T006 | Attach terminal, launch print and confirm-prompt contracts (K-7, K-8, K-9) | WP01 | |
| T007 | Code constants, MCP schema mirror, freeze change log and gate pins | WP01 | |
| T008 | Reproduce: timer-only republish changes role digests and notifies | WP02 | [P] |
| T009 | Drop `expiry` from role and effective digests; keep the project digest | WP02 | |
| T010 | Republication compares the new digests; regenerate pinned digests | WP02 | |
| T011 | Program digest ratchet test | WP02 | [P] |
| T012 | Format 4 constant and acknowledgement shapes | WP03 | |
| T013 | The 3 → 4 migration step | WP03 | |
| T014 | Migration vectors: migrate, reopen, roster, restore, acknowledge; negative | WP03 | |
| T015 | Cutover rehearsal with outstanding deliveries | WP03 | |
| T016 | Reproduce: stale caller and stale assignee refusals | WP04 | [P] |
| T017 | `requireStanding` stops checking project standing (incl. replay, defer) | WP04 | |
| T018 | Assignee eligibility and roster: informational `notes`, no exclusion | WP04 | |
| T019 | Flip the pinned stale-caller and stale-assignee tests | WP04 | |
| T020 | Reproduce: program messages to a stale recipient and program-change notices | WP05 | [P] |
| T021 | Split admitted-recipient and participant predicates | WP05 | |
| T022 | Send, delivery, read and acknowledge use admitted recipient | WP05 | |
| T023 | Participant refusal names the stale party; reply concealment exception | WP05 | |
| T024 | Program-change notices without project standing | WP05 | |
| T025 | Reproduce: continuity rejoin waits on stale acknowledgement | WP06 | [P] |
| T026 | Continuity rejoin resumes; no unconditional "current" write | WP06 | |
| T027 | Heartbeat and continuity responses carry current `expiry` | WP06 | |
| T028 | `session status` lists `stale_acknowledgements` | WP06 | |
| T029 | `acknowledgement_stale` warning on authenticated reads | WP06 | |
| T030 | Reproduce: prompts accumulate (attended rejoins; launch-bound deadlines) | WP07 | [P] |
| T031 | Confirmation state at supervisor scope; AD-9 transition table | WP07 | |
| T032 | Re-read the server launch challenge after each binding; restart the reporter | WP07 | |
| T033 | Client continuity path: no acknowledgement wait on stale | WP07 | |
| T034 | Apply refreshed timers; restart dependent workers | WP07 | |
| T035 | Reproduce: terminal refusal leaves only a bare code on stderr | WP08 | [P] |
| T036 | Final channel notification and full stderr on terminal refusal | WP08 | |
| T037 | CLI accepts and renders the new warnings | WP08 | |
| T038 | Wake notifications carry per-scope reminder lines | WP08 | |
| T039 | Reproduce: `launch print` binds the current directory | WP09 | [P] |
| T040 | Workspace source order (AD-8) and wake-config `workspace` | WP09 | |
| T041 | Refusals `workspace_unknown`/`missing`/`mismatch`, warning `workspace_unverified` | WP09 | *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)* |
| T042 | Skill text: progress on assigned work uses `--relates-to` | WP09 | [P] |
| T043 | Concepts and state-machine docs | WP10 | [P] |
| T044 | Full suite on three platforms and the quickstart checklist | WP10 | |
| T045 | Manual attach-refusal check in a real Claude session | WP10 | |
| T046 | Rollout notes for the PR and the lean audit | WP10 | |

## Phase 1 — Contracts first

### WP01 — Contracts for every changed surface (IC-01..IC-10, contract side)

**Goal**: every schema, catalogue entry, vector, freeze row and code constant this mission changes exists before its implementation (charter P2, C-002, NFR-003). **Priority**: P1, blocks all. **Independent test**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and the gate tests in `./internal/contracttest/gates` pass; behaviour vectors that the later WPs make pass are marked as such.
**Prompt**: `tasks/WP01-contracts.md`

T001 Digest and republish contracts (K-1) (WP01)
T002 Store format 4 and migration contracts (K-2) (WP01)
T003 Standing, assignee, roster and continuity contracts (K-3, K-4, K-11, K-12) (WP01)
T004 Program access contracts (K-5) (WP01)
T005 Warning, session status and timer-refresh contracts (K-6, K-13) (WP01)
T006 Attach terminal, launch print and confirm-prompt contracts (K-7, K-8, K-9) (WP01)
T007 Code constants, MCP schema mirror, freeze change log and gate pins (WP01)

**Owns**: `docs/design/slice-1-contracts/**`, `internal/contract/**`, `internal/contracttest/gates/testdata/**`, `internal/contracttest/run/**`, `internal/wake/tools.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json`.
**Dependencies**: none. **Risks**: largest WP by surface but mostly JSON and prose; keep each vector minimal. The contract size budget counts `.go` files under `internal/contract`.

## Phase 2 — Server behaviour (parallel after WP01)

### WP02 — Acknowledgement digest without timers (IC-01)

**Goal**: a timer-only publish changes no acknowledgement digest and sends no notice; the approval digest still covers timers (FR-001, SC-001; AD-1, AD-2). **Priority**: P1. **Independent test**: quickstart rows for FR-001 and the program ratchet.
**Prompt**: `tasks/WP02-ack-digest-without-timers.md`

T008 Reproduce: timer-only republish changes role digests and notifies (WP02)
T009 Drop `expiry` from role and effective digests; keep the project digest (WP02)
T010 Republication compares the new digests; regenerate pinned digests (WP02)
T011 Program digest ratchet test (WP02)

**Owns**: `internal/governance/digest.go`, `internal/governance/source.go`, `internal/governance/exceptions.go`, `internal/governance/publish.go`, `internal/membership/wiring.go`, `internal/governance/digest_test.go`, `internal/governance/publish_test.go`.
**Dependencies**: WP01. **Risks**: the project digest must not change, or every publish approval breaks.

### WP03 — Store format 4 migration (IC-02)

**Goal**: an explicit 3 → 4 step keeps old digests, marks project acknowledgements stale and clears `notified_digest` where the shape allows (AD-3, accepted by the lead). **Priority**: P1. **Independent test**: migrate → strict reopen → roster → snapshot/restore → acknowledge.
**Prompt**: `tasks/WP03-store-format-4-migration.md`

T012 Format 4 constant and acknowledgement shapes (WP03)
T013 The 3 → 4 migration step (WP03)
T014 Migration vectors: migrate, reopen, roster, restore, acknowledge; negative (WP03)
T015 Cutover rehearsal with outstanding deliveries (WP03)

**Owns**: `internal/storage/format.go`, `internal/storage/migrate/**`, `internal/membership/shapes.go`.
**Dependencies**: WP01. **Review brief must name B1** (R-11, R-12 ruling 1): the reviewer checks that no new digest value form enters the stored shapes, that runtime, migration-target and documented shapes agree, and that an upgraded store reopens strictly.

### WP04 — Project standing gates nothing (IC-03, gates and roster)

**Goal**: a stale project acknowledgement never refuses the caller's writes or excludes an assignee (FR-002, FR-005, NFR-002, SC-002; AD-4). **Priority**: P1. **Independent test**: stale lead assigns to stale worker; stale worker sends, replies, begins, finishes, defers.
**Prompt**: `tasks/WP04-project-standing-gates-nothing.md`

T016 Reproduce: stale caller and stale assignee refusals (WP04)
T017 `requireStanding` stops checking project standing (incl. replay, defer) (WP04)
T018 Assignee eligibility and roster: informational `notes`, no exclusion (WP04)
T019 Flip the pinned stale-caller and stale-assignee tests (WP04)

**Owns**: `internal/messaging/gate.go`, `internal/messaging/work.go`, `internal/messaging/defer.go`, `internal/api/retry.go`, `internal/roster/eligibility.go`, `internal/roster/roster.go`, `internal/messaging/work_test.go`, `internal/roster/roster_test.go`, `internal/messaging/stale_standing_test.go` (new).
**Dependencies**: WP01. **Risks**: grants must still be enforced from the current policy (`internal/api/pipeline.go:304`, `:327`); a test proves a revoked grant still refuses.

### WP05 — Program eligibility split (IC-04)

**Goal**: program messages addressed to a seat are never hidden; send, reply and history still need a current program acknowledgement, and that refusal names whose (FR-003, FR-005; AD-5). **Priority**: P1. **Independent test**: messages sent after the recipient went stale, by direct, qualified-role and broadcast addressing.
**Prompt**: `tasks/WP05-program-eligibility-split.md`

T020 Reproduce: program messages to a stale recipient and program-change notices (WP05)
T021 Split admitted-recipient and participant predicates (WP05)
T022 Send, delivery, read and acknowledge use admitted recipient (WP05)
T023 Participant refusal names the stale party; reply concealment exception (WP05)
T024 Program-change notices without project standing (WP05)

**Owns**: `internal/messaging/program_access.go`, `internal/messaging/messages.go`, `internal/messaging/deliveries.go`, `internal/messaging/ack.go`, `internal/messaging/read.go`, `internal/governance/programs.go`, `internal/api/wire.go`, `internal/messaging/program_stale_test.go` (new), `internal/governance/programs_test.go`.
**Dependencies**: WP01. Runs in parallel with WP04 (disjoint files; both edit standing checks in `internal/messaging`, so re-run the package tests after consolidation).

### WP06 — Membership server: continuity, timer refresh, stale list, warning (IC-03 continuity, IC-05 server, IC-10 server)

**Goal**: continuity rejoin resumes with a stale acknowledgement; heartbeat and continuity responses carry current timers; `session status` lists stale scopes; authenticated reads warn (FR-002, FR-004, FR-001; AD-4, AD-6, AD-10). **Priority**: P1. **Independent test**: quickstart rows for continuity, timer refresh, `stale_acknowledgements` and the warning, with a current-session positive control.
**Prompt**: `tasks/WP06-membership-server.md`

T025 Reproduce: continuity rejoin waits on stale acknowledgement (WP06)
T026 Continuity rejoin resumes; no unconditional "current" write (WP06)
T027 Heartbeat and continuity responses carry current `expiry` (WP06)
T028 `session status` lists `stale_acknowledgements` (WP06)
T029 `acknowledgement_stale` warning on authenticated reads (WP06)

**Owns**: `internal/membership/join.go`, `internal/membership/sessions.go`, `internal/membership/standing.go`, `internal/api/pipeline.go`, `internal/membership/continuity_stale_test.go` (new).
**Dependencies**: WP01. **Review brief must name B2, server half** (R-11, R-12 ruling 1): the reviewer checks that a timer-only publish reaches a live session through the heartbeat response and a rejoining session through the continuity response, with no acknowledgement.

## Phase 3 — Wake client and local surfaces

### WP07 — Wake supervisor: one prompt per process, timers, continuity (IC-08, IC-10 client, IC-03 client)

**Goal**: at most one outstanding confirm prompt per supervisor process; the server launch challenge is re-read after each binding; refreshed timers are applied; no acknowledgement wait on stale continuity (FR-008, FR-008a, NFR-001, SC-005, FR-001; AD-9, AD-10). **Priority**: P1. **Independent test**: 10 attended rejoin cycles and 3 launch-bound deadlines with no answer give exactly one prompt; answering gives server-accepted readiness.
**Prompt**: `tasks/WP07-wake-supervisor.md`

T030 Reproduce: prompts accumulate (attended rejoins; launch-bound deadlines) (WP07)
T031 Confirmation state at supervisor scope; AD-9 transition table (WP07)
T032 Re-read the server launch challenge after each binding; restart the reporter (WP07)
T033 Client continuity path: no acknowledgement wait on stale (WP07)
T034 Apply refreshed timers; restart dependent workers (WP07)

**Owns**: `internal/wake/supervisor.go`, `internal/wake/confirm.go`, `internal/wake/timers.go`, `internal/cli/policycache.go`, `internal/wake/confirm_test.go`, `internal/wake/supervisor_test.go`, `internal/cli/policycache_test.go`.
**Dependencies**: WP01. Client code is written against WP01's contracts and tested with the fake bus; end-to-end runs after WP06 consolidates. **Review brief must name B2, client half**: the reviewer checks that a changed `expiry` restarts heartbeat, observation and readiness workers without a doubled heartbeat or a dropped readiness report.

### WP08 — Operator-visible attach failures and wake reminders (IC-06, IC-05 client)

**Goal**: a terminal attach refusal reaches the operator as a final channel notification and full stderr; the CLI renders the new warnings; wake notifications carry per-scope reminder lines (FR-006, SC-003, FR-004; AD-6, AD-7). **Priority**: P2. **Independent test**: fake bus returns `not_member` at start; a stale session's wake notification carries the reminder.
**Prompt**: `tasks/WP08-attach-failures-and-reminders.md`

T035 Reproduce: terminal refusal leaves only a bare code on stderr (WP08)
T036 Final channel notification and full stderr on terminal refusal (WP08)
T037 CLI accepts and renders the new warnings (WP08)
T038 Wake notifications carry per-scope reminder lines (WP08)

**Owns**: `internal/wake/attach.go`, `internal/wake/mcp.go`, `internal/wake/poller.go`, `internal/cli/client.go`, `internal/wake/attach_terminal_test.go` (new), `internal/wake/poller_test.go`, `internal/cli/client_test.go`.
**Dependencies**: WP01, WP07 (WP07 owns `supervisor_test.go`, which pins the attach exit code and stderr at line 482; WP08 updates that one assertion as a recorded out-of-map edit).

### WP09 — `launch print` workspace and skill text (IC-07, IC-09)

**Goal**: `launch print` never binds the current directory (FR-007, SC-004; AD-8 as accepted); the skill tags progress on assigned work (FR-009, SC-006). **Priority**: P2. **Independent test**: quickstart rows for FR-007 and FR-009.
**Prompt**: `tasks/WP09-launch-print-and-skill.md`

T039 Reproduce: `launch print` binds the current directory (WP09)
T040 Workspace source order (AD-8) and wake-config `workspace` (WP09)
T041 Refusals `workspace_unknown`/`missing`/`mismatch`, warning `workspace_unverified` (WP09) *(Superseded 2026-12-20, lead ruling m-260g0loit6brcmb0iiaslj71ih: `workspace_mismatch` is dropped from this mission; agent-bus#238.)*
T042 Skill text: progress on assigned work uses `--relates-to` (WP09)

**Owns**: `internal/install/launchprint.go`, `internal/install/render.go`, `internal/install/wakeconfig.go`, `internal/install/launchprint_test.go`, `internal/install/skills/agent-bus/shared.md`, `internal/install/skills/agent-bus/claude.md`, `internal/install/skills/agent-bus/codex.md`.
**Dependencies**: WP01. IC-09 is folded in here because it is two lines in the same package; it gets its own subtask and test.

## Phase 4 — Docs, acceptance and rollout

### WP10 — Docs, cross-platform acceptance and rollout notes

**Goal**: the general docs describe acknowledgement as advisory and timers as operational; the full suite passes on Linux, macOS and Windows; the manual attach check is recorded; the PR carries the rollout notes the lead asked for (NFR-004, C-005; R-12 ruling 2). **Priority**: P2. **Independent test**: CI green on the three platforms; quickstart checklist complete.
**Prompt**: `tasks/WP10-docs-acceptance-rollout.md`

T043 Concepts and state-machine docs (WP10)
T044 Full suite on three platforms and the quickstart checklist (WP10)
T045 Manual attach-refusal check in a real Claude session (WP10)
T046 Rollout notes for the PR and the lean audit (WP10)

**Owns**: `docs/concepts.md`, `docs/architecture.md`, `docs/collaboration.md`, `docs/design/state-machines.md`.
**Dependencies**: WP02, WP03, WP04, WP05, WP06, WP07, WP08, WP09. **Execution mode**: code_change. It was authored as planning_artifact; `finalize-tasks` normalised it because its files are outside `kitty-specs/` (lane topology, `kind_normalised`; 2026-12-20). It gets its own lane.

## Dependency graph

```
WP01 ─┬─ WP02
      ├─ WP03
      ├─ WP04
      ├─ WP05
      ├─ WP06
      ├─ WP07 ── WP08
      └─ WP09
WP02..WP09 ── WP10
```

**MVP**: WP01 + WP02 + WP04 (the 12-18 harm: timer changes and stale standing cutting a seat off).

## Requirement mapping

| WP | Requirements |
|----|--------------|
| WP01 | NFR-003, C-002 |
| WP02 | FR-001, SC-001 |
| WP03 | FR-001, NFR-002 |
| WP04 | FR-002, FR-005, NFR-002, SC-002 |
| WP05 | FR-003, FR-005 |
| WP06 | FR-001, FR-002, FR-004 |
| WP07 | FR-001, FR-008, FR-008a, NFR-001, SC-005 |
| WP08 | FR-004, FR-006, SC-003 |
| WP09 | FR-007, FR-009, SC-004, SC-006 |
| WP10 | NFR-004, C-004, C-005 |
