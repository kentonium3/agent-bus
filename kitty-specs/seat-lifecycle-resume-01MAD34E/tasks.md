# Work Packages: Seat lifecycle: resume instead of rejoin, and the away state

**Inputs**: `kitty-specs/seat-lifecycle-resume-01MAD34E/`
- spec.md (FR-001..FR-014, NFR-001..NFR-005, C-001..C-006, SC-001..SC-005, Amendments A-1..A-6)
- plan.md (AD-1..AD-12, IC-01..IC-07, the IC-02 reader table)
- research.md (R-1..R-17)
- data-model.md
- contracts/contract-deltas.md (K-1..K-16)
- quickstart.md

**Prerequisites**: the plan after three post-plan review rounds (research.md R-14, R-16, R-17), and the lead's go for tasks (m-qw6azvei4sj6285cz45w97ye67).

**Branches**: the planning base and merge target are `feat/seat-lifecycle-resume`. Execution worktrees come from the computed lanes in `lanes.json`.

**Implementation host**: Office4 (Go 1.27.4).
- **Implementer**: Codex `gpt-6.2-astra` at high effort; xhigh for WP04 and WP08.
- **Review**: every WP is reviewed by Fable 5.2, or Opus 5.5 if Fable is unavailable. The reviewer is never the implementing model. Record the reviewing model and effort in each review record.
- **Post-merge whole-diff review**: a model that wrote none of the code, with the resume admission rule (AD-11) as its first item (lead, m-qw6azvei4sj6285cz45w97ye67).

**Tests**: required.
- Contract vectors come first (charter P2). WP01 and WP02 land every schema and vector before the behaviour. A vector that a later WP makes pass is marked as pending for that WP, using the mechanism mission A's WP01 used, and the owning WP removes the marker.
- Each behaviour WP also writes its own Go tests red-first.
- Multi-day crossings use inline logical `schedule` steps, never a multi-day `wait` (research.md R-10).

**Ownership**: no two WPs share a file. Where a WP must touch a file another WP owns, it makes the smallest edit and records a one-line rationale with `spec-kitty agent tasks add-history`. The expected out-of-map edits are listed under each WP.

**Test files**: a WP owns the `_test.go` files that sit beside the source files it owns. Editing a test that pins old behaviour in another WP's file is an out-of-map edit and gets recorded. One example: the old `"agent-bus session join"` text pinned in `membership/sessions_test.go`, `choices_test.go`, `api/renew_test.go`, `longpoll_test.go`, `wiring_test.go` and `contracttest/run/provider_test.go`, which WP09 changes.

## Decisions at tasks time

These were made by the orchestrator when the WP prompts were written, from mission A's precedent and the plan. The lead may overturn any of them at the analyze step.
- **D-1, the format pin.** `storage-meta.schema.json` `format_version.const`, the runner's anchor, stays at 4 in WP01. WP03 raises it together with `storage.CurrentFormat` and every format pin, as mission A's 90bd31d7 did. Until WP03 lands, vectorgate runs against a format-4 candidate.
- **D-2, the return-time baseline.** The session record gains a nullable `returned_at`, set on every in-place return. `applyInactive` uses `max(LastActivityAt, holder.returned_at)`. Deliveries stay unchanged, as data-model.md says. WP01 adds the schema, WP03 the field, WP04 the write and WP05 the read.
- **D-3, the lifecycle diagram.** WP10 owns `docs/diagrams/e-a-sessions-life.svg` and redraws it with `away`.
- **D-4, the pending marker.** As in mission A, the marker is the sentence "Expected red until WPnn." in the vector's `contract-tests.md` cell. "Passes with pending markers" means zero harness gaps, with every product failure being a marked vector. The owning WP removes the marker.
- **D-5, hooks.** WP04 declares the membership→manager seams (`SessionAway`, `SessionBack`) and calls them through the already wired hooks. WP06 implements the away note and adds its own lapse call site in `expiry.go` (out-of-map). WP07 implements the commitment hooks and adds a compile-time assertion in `wire.go`.
- **D-6, analyze remediation (2026-12-21, lead m-uu656s921ouznn5o1yuj3u1hje).** WP03 depends on WP02 (F1). The NFR-001 constants check (F4) is one small Go test in WP04. WP09 adds a wake return test (F5). WP10's skill assertion is required (F6). WP08 adds an acknowledgement-continuity negative test (F7).

**Mission C** (`seat-entry-point-01MACZKV`, lab-worker-c) builds store format 6 on WP03, and calls WP04's `advance` and WP08's resume decision. It doesn't reimplement them.

**Task tracking**: the subtask rows below are reference rows. Record completion with `spec-kitty agent tasks mark-status T001 --status done`.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Session state, record and view schemas; store schemas (K-1, K-2; the format pin moves in WP03, D-1) | WP01 | |
| T002 | Alert, commitment, roster (closed exclusion and operator projection), controller.status, wake and log-line schemas; rule names (K-5, K-6, K-12, K-16) | WP01 | |
| T003 | Refusal data `session_retired` and `fresh_conversation`; the CLI join schema admits `not_member`; catalogue wording; alert-rule table (K-7, K-10) | WP01 | |
| T004 | Freeze row D109 at the end of the table; superseded guarantees; D6 and D10 and the session prose in state-machines.md and surfaces.md (K-9, K-14) | WP01 | |
| T005 | Code constants in `internal/contract`, the MCP schema bundle and golden, gate pins | WP01 | |
| T006 | Runner: a format-4 historical secondary executable; snapshot source format 4; future-format fixture now 6; migration step array and journal counts (K-2) | WP02 | |
| T007 | Lapse, return and admission vectors, including `msg-held-read` with a quiet timeout (K-3) | WP02 | [P] |
| T008 | Work, alarm and forced-cancel vectors (K-4, K-9) | WP02 | [P] |
| T009 | Away-note and commitment vectors (K-5, K-6) | WP02 | [P] |
| T010 | Resume, retirement and authority-rejection vectors (K-7, K-8, K-10) | WP02 | [P] |
| T011 | Migration vectors, including the A-5 legacy row; reclassify existing vectors (K-2, K-15) | WP02 | |
| T012 | Format 5 constant; session record fields; runtime shapes and views | WP03 | |
| T013 | The 4 → 5 migration step with the A-5 mapping; frozen shapes; format-4 snapshot | WP03 | |
| T014 | State consumers accept `away`: summary, status, CLI client counters | WP03 | [P] |
| T015 | Migration Go tests: migrate, strict reopen, rollback rehearsal with the format-4 reader | WP03 | |
| T016 | `adminsettings.go`; `advance(session, now)`; split `endLease`; rule `away_hold`; due ordering | WP04 | |
| T017 | Pipeline admission: writable rerun on due transitions; call kinds; return survives a business refusal; presence on return; join gate widened | WP04 | |
| T018 | Held polls and rollback re-auth are internal rechecks (round-3 fix 1) | WP04 | |
| T019 | Away exits: confirmed stop dated from evidence; remove, revoke, restore; occupancy while away | WP04 | |
| T020 | Restart: catch-up applies `away_hold` and `retirement` before readiness; the floor only for live rows | WP04 | |
| T021 | Retirement cause at every retire site; deliberate supersedes rule; removal readback shows the cause | WP04 | |
| T022 | No stall at the lapse; end the active inactive stall; re-arm with a return-time baseline and a new episode | WP05 | |
| T023 | Effective state of a target for assignment and forced cancel; D10 accepts away | WP05 | |
| T024 | Roster: exclude away first; away detail; operator away-only projection (round-3 fix 2) | WP05 | |
| T025 | Reader sweep per the IC-02 table | WP05 | |
| T026 | `session_away` record with its own subject, created at the lapse; alert enums | WP06 | |
| T027 | Publication-driven lifecycle: retained, published on lead arrival, closed on message commit, no restart duplicate | WP06 | |
| T028 | Past-tense text and a command rendered for the receiving lead | WP06 | [P] |
| T029 | Lead absence opens once at the lapse | WP06 | [P] |
| T030 | `SessionAway` and `SessionBack` hook wiring; owner matching on an actual away holder | WP07 | |
| T031 | `SetAway` source `away`; operator precedence; resume clears without re-pause; ladder restart only when cleared | WP07 | |
| T032 | A commitment created while its owner is away starts paused; a vacant owner keeps its ladder | WP07 | |
| T033 | Continuity join accepts away (rotate, bump), gone, and rule-retired within the window; scope from the session | WP08 | |
| T034 | Capacity, and conversation ownership per (agent, conversation) across scopes (round-3 fix 3) | WP08 | |
| T035 | The resume decision and the `session_retired` refusal; every call answers as the join would (round-3 fix 4) | WP08 | |
| T036 | CLI: workspace omitted with a saved session; tagged refusal handled before the join fallback; only the matching binding cleared (round-3 fix 5) | WP08 | |
| T037 | CLI removal reconciliation checks the cause | WP08 | [P] |
| T038 | `session_expired` next step carries `--conversation` (`expiredSession`, `program_read.go`) | WP09 | |
| T039 | Wake: attach and the running workers carry the reply's command; use the returned acknowledgement choice | WP09 | |
| T040 | CLI attempt replay keeps the prerequisite command | WP09 | [P] |
| T041 | Command-grammar test over every command this mission returns | WP09 | |
| T042 | Skill text: one line each for away and resume; pause and enrolment lines point to the returned action | WP10 | [P] |
| T043 | Concepts and README: away, resume, rollback note, the status-line consequence | WP10 | [P] |
| T044 | Full suite on three platforms, every vectorgate, the quickstart checklist, the M-1 handoff and rollout notes | WP10 | |

## Phase 1 — Contracts first

### WP01 — Schemas, catalogue, freeze row and prose (contract side of IC-01..IC-07)

**Goal**: every schema, catalogue entry, freeze row, prose rule and code constant this mission changes exists before its behaviour (charter P2). **Priority**: P1; it blocks all. **Independent test**: `go run ./cmd/contract-test validate` on slices 1, 4a and 5, and `go test ./internal/contracttest/gates/` with the D109 pin.
**Prompt**: `tasks/WP01-contract-schemas.md`

T001 Session state, record and view schemas; store schemas (K-1, K-2; the format pin moves in WP03, D-1) (WP01)
T002 Alert, commitment, roster (closed exclusion and operator projection), controller.status, wake and log-line schemas; rule names (K-5, K-6, K-12, K-16) (WP01)
T003 Refusal data `session_retired` and `fresh_conversation`; the CLI join schema admits `not_member`; catalogue wording; alert-rule table (K-7, K-10) (WP01)
T004 Freeze row D109 at the end of the table; superseded guarantees; D6 and D10 and the session prose in state-machines.md and surfaces.md (K-9, K-14) (WP01)
T005 Code constants in `internal/contract`, the MCP schema bundle and golden, gate pins (WP01)

**Owns**:
- `docs/design/slice-1-contracts/schemas/**`, `docs/design/slice-1-contracts/catalogue.json`, `docs/design/slice-1-contracts/freeze.md`, `docs/design/slice-1-contracts/surfaces.md`, `docs/design/slice-1-contracts/contract-tests.md`
- `docs/design/slice-4a-contracts/schemas/**`, `docs/design/slice-5-contracts/schemas/**`, `docs/design/state-machines.md`, `docs/design/contract-standard.md`
- `internal/contract/**`, `internal/contracttest/gates/testdata/**`
- `internal/wake/tools.go`, `internal/wake/tools_test.go`, `internal/wake/testdata/tool-schema-bundles.json`

**Expected out-of-map edit**: the `not_member` catalogue rewording (K-10) changes vector assertions in vector files that WP02 owns. WP01 makes those text-only edits and records them.

**Dependencies**: none.

**Review brief must name round-3 fixes 2 and 4**:
- the operator roster's away-only projection is in both the HTTP and CLI operator schemas;
- `session_retired` is in the shared `refusal_data.reason` enum, and `fresh_conversation` is defined.

**Risks**: D109 goes at the end of the table. If the gate objects to the sequence, tell the lead; don't renumber.

### WP02 — Contract vectors and the runner (K-2..K-10, K-15)

**Goal**: every new and changed vector exists, with multi-day crossings on logical schedules. **Priority**: P1. **Independent test**: `vectorgate --logical-time --select all-ci --require-zero-gaps` passes, with the pending markers.
**Prompt**: `tasks/WP02-contract-vectors.md`

T006 Runner: a format-4 historical secondary executable; snapshot source format 4; future-format fixture now 6; migration step array and journal counts (K-2) (WP02)
T007 Lapse, return and admission vectors, including `msg-held-read` with a quiet timeout (K-3) (WP02)
T008 Work, alarm and forced-cancel vectors (K-4, K-9) (WP02)
T009 Away-note and commitment vectors (K-5, K-6) (WP02)
T010 Resume, retirement and authority-rejection vectors (K-7, K-8, K-10) (WP02)
T011 Migration vectors, including the A-5 legacy row; reclassify existing vectors (K-2, K-15) (WP02)

**Owns**:
- `docs/design/slice-1-contracts/vectors/**`, `docs/design/slice-4-contracts/vectors/**`, `docs/design/slice-4a-contracts/vectors/**`, `docs/design/slice-5-contracts/vectors/**`
- `internal/contracttest/run/**`, `internal/buildgate/vectorgate/**`, `.github/workflows/ci.yml`
- `docs/design/slice-4-contracts/contract-tests.md`, `docs/design/slice-4a-contracts/contract-tests.md`, `docs/design/slice-5-contracts/contract-tests.md`

**Expected out-of-map edits** (in WP01's files): index rows in `docs/design/slice-1-contracts/contract-tests.md`; `internal/contracttest/gates/testdata/frozen-vector-ids.txt`; the `format_4` selector and snapshot source format 4 in `schemas/vector.schema.json`.

**Dependencies**: WP01.

**Review brief must name round-3 fixes 1, 3 and 5**, plus every round-3 note's vector sharpening (research.md R-17):
- the quiet-timeout case in `msg-held-read`;
- the conversation holder in another role;
- the direct-join and heartbeat-first cases;
- the revoked base using the still-resolvable session bearer;
- the removal readback;
- the force-cancel overdue target;
- the A-5 legacy row.

**Risks**:
- this is the largest JSON surface, so keep each vector minimal;
- every assertion against swept storage runs a sweep after its schedule;
- the 218db550 format-4 reader is built in CI from that pinned commit and never downloaded.

## Phase 2 — Foundation (mission C waits on WP03)

### WP03 — Store format 5, the `away` state and its consumers (IC-01)

**Goal**: the named state, the new record fields, the explicit 4 → 5 migration with the A-5 mapping, and every enum, counter and allowlist that must accept `away`. **Priority**: P1; mission C builds format 6 on it. **Independent test**: migrate → strict reopen → roster → snapshot, plus the format-4 rollback rehearsal.
**Prompt**: `tasks/WP03-store-format-5.md`

T012 Format 5 constant; session record fields; runtime shapes and views (WP03)
T013 The 4 → 5 migration step with the A-5 mapping; frozen shapes; format-4 snapshot (WP03)
T014 State consumers accept `away`: summary, status, CLI client counters (WP03)
T015 Migration Go tests: migrate, strict reopen, rollback rehearsal with the format-4 reader (WP03)

**Owns**:
- `internal/storage/format.go`, `internal/storage/migrate/**`
- `internal/membership/shapes.go`, `internal/membership/api.go`, `internal/membership/summary.go`
- `internal/core/types.go`
- `internal/status/page.go`, `internal/status/wake.go`, `internal/status/types.go`
- `internal/cli/client.go`

**Expected out-of-map edits**:
- enum-only additions to the live shapes, required by `TestFrozenCurrentFormatMatchesLiveFamilies`:
  - the `session_away` rule in `internal/manager/alerts.go` and `internal/messaging/messages.go:55-56` (WP06);
  - pause source `away` in `internal/manager/commitments.go:95` (WP07);
- `format_version.const` in `storage-meta.schema.json` (WP01; D-1);
- the counter projection in `internal/api/wire.go:47-49` (WP07), only if the struct conversion stops compiling.

The away view's `held_until` needs `AwayHold`, so WP03 adds the types and WP04 fills them in.

**Dependencies**: WP01, WP02 (analyze F1: its Definition of Done needs WP02's vectors and format-4 flag).

**Review brief**:
- every format-4 `retired` row becomes `deliberate` (A-5);
- `away_episode` is never null;
- runtime, migration-target and documented shapes agree;
- the pre-upgrade snapshot reopens under a format-4 reader with outstanding work intact.

### WP04 — The admission rule, the lapse, the hold's end and the away exits (IC-02 core)

**Goal**: one `advance(session, now)` for the request path and the sweeper; the split `endLease`; the writable rerun; internal rechecks that never return; away exits; restart; retirement cause. **Priority**: P1. **Effort**: xhigh. **Independent test**: the K-3 vectors and the removal and restart vectors.
**Prompt**: `tasks/WP04-admission-and-hold.md`

T016 `adminsettings.go`; `advance(session, now)`; split `endLease`; rule `away_hold`; due ordering (WP04)
T017 Pipeline admission: writable rerun on due transitions; call kinds; return survives a business refusal; presence on return; join gate widened (WP04)
T018 Held polls and rollback re-auth are internal rechecks (round-3 fix 1) (WP04)
T019 Away exits: confirmed stop dated from evidence; remove, revoke, restore; occupancy while away (WP04)
T020 Restart: catch-up applies `away_hold` and `retirement` before readiness; the floor only for live rows (WP04)
T021 Retirement cause at every retire site; deliberate supersedes rule; removal readback shows the cause (WP04)

**Owns**:
- `internal/membership/`: `expiry.go`, `rules.go`, `sessions.go`, `floor.go`, `choices.go`, `remove.go`, `presence.go`, `reset.go`, `seat_evidence.go`, `adminsettings.go` (new)
- `internal/api/`: `pipeline.go`, `renew.go`, `longpoll.go`, `api.go` (`SessionGate`), `observe.go` (the log rule allowlist)
- `internal/core/due.go`, `internal/manager/catchup.go`

**Join gate**: the widened join gate (`pipeline.go:266-301`) passes a `not_member` that carries `data.reason = "session_retired"` through unchanged. Today it turns `not_member` into `forbidden` `base` (`:293-294`), which would hide the tag WP08 adds.

**Dependencies**: WP03.

**Review brief must name round-3 fix 1**: a quiet held-poll timeout, and every post-wait snapshot, is an internal recheck. Also the R-17 note: the rerun fires on any due transition, not only for an away caller. **The post-merge reviewer starts here.**

**Risks**: a business refusal must not roll back the return, and rejected work must not commit.

## Phase 3 — Behaviour on the foundation (parallel after WP04)

### WP05 — Work while away, effective target state and the reader sweep (IC-02 messaging and roster)

**Goal**: claims held with no alarm, alarms closed or re-armed correctly, forced cancel and assignment judged on the target's effective state, roster exclusion and operator projection, and the IC-02 reader table applied. **Priority**: P1. **Independent test**: `work-away-no-alarm`, `work-force-cancel-away`, the roster vectors.
**Prompt**: `tasks/WP05-work-and-readers.md`

T022 No stall at the lapse; end the active inactive stall; re-arm with a return-time baseline and a new episode (WP05)
T023 Effective state of a target for assignment and forced cancel; D10 accepts away (WP05)
T024 Roster: exclude away first; away detail; operator away-only projection (round-3 fix 2) (WP05)
T025 Reader sweep per the IC-02 table (WP05)

**Owns**:
- `internal/messaging/`: `stall.go`, `inactive.go`, `obligations.go`, `cancel.go`, `work.go`, `program_access.go`, `related.go`, `pending.go`
- `internal/roster/**`
- `internal/cli/shapes.go`
- `internal/membership/`: `standing.go`, `lead.go`, `seats.go`
- `internal/install/hosted_feature.go`, `internal/messaging/api.go` (`Members`)

**Expected out-of-map edit**: away occupancy in `contract.HostedSeat` (WP01), if WP01 didn't add it.

**Dependencies**: WP04.

**Review brief must name round-3 fix 2**: the operator CLI accepts the away-only projection. Also the force-cancel note: the target's lease is unchanged by the lead's cancel.

### WP06 — The away note (IC-03)

**Goal**: exactly one `session_away` note per episode, retained until published, in past-tense text, with a command the receiving lead can run. **Priority**: P2. **Independent test**: the K-5 vectors.
**Prompt**: `tasks/WP06-away-note.md`

T026 `session_away` record with its own subject, created at the lapse; alert enums (WP06)
T027 Publication-driven lifecycle: retained, published on lead arrival, closed on message commit, no restart duplicate (WP06)
T028 Past-tense text and a command rendered for the receiving lead (WP06)
T029 Lead absence opens once at the lapse (WP06)

**Owns**: `internal/manager/alerts.go`, `internal/manager/publish.go`, `internal/manager/absence.go`, `internal/messaging/messages.go`.

**Expected out-of-map edit**: the lapse hook call site in `internal/membership/expiry.go`, which WP04 owns.

**Dependencies**: WP04.

### WP07 — Commitments pause while away (IC-04)

**Goal**: the membership→manager hook; `SetAway` source `away` with operator precedence; creation while away. **Priority**: P2. **Independent test**: `commitment-away`.
**Prompt**: `tasks/WP07-commitments-away.md`

T030 `SessionAway` and `SessionBack` hook wiring; owner matching on an actual away holder (WP07)
T031 `SetAway` source `away`; operator precedence; resume clears without re-pause; ladder restart only when cleared (WP07)
T032 A commitment created while its owner is away starts paused; a vacant owner keeps its ladder (WP07)

**Owns**: `internal/manager/lifecycle.go`, `internal/manager/commitments.go`, `internal/manager/ladder.go`, `internal/manager/api.go`, `internal/api/wire.go`, `internal/membership/owner.go`.

**Dependencies**: WP04.

**Risks**: never touch an operator pause.

### WP08 — Resume through the continuity join (IC-05)

**Goal**: a widened continuity join with rotation; capacity and conversation checks across scopes; the resume decision and the `session_retired` refusal for every call; CLI handling. **Priority**: P1. **Effort**: xhigh. **Independent test**: the K-7, K-8 and K-10 vectors.
**Prompt**: `tasks/WP08-resume-through-join.md`

T033 Continuity join accepts away (rotate, bump), gone, and rule-retired within the window; scope from the session (WP08)
T034 Capacity, and conversation ownership per (agent, conversation) across scopes (round-3 fix 3) (WP08)
T035 The resume decision and the `session_retired` refusal; every call answers as the join would (round-3 fix 4) (WP08)
T036 CLI: workspace omitted with a saved session; tagged refusal handled before the join fallback; only the matching binding cleared (round-3 fix 5) (WP08)
T037 CLI removal reconciliation checks the cause (WP08)

**Owns**:
- `internal/membership/join.go`, `internal/membership/acknowledge.go`, `internal/membership/resume.go` (new)
- `internal/cli/join.go`, `internal/cli/grammar.go`, `internal/cli/bearers.go`, `internal/cli/remove.go`, `internal/cli/enroll.go`

**Expected out-of-map edits**:
- `Authorize` in `internal/membership/sessions.go` (WP04) consults the resume decision.
- Base revocation is rechecked at redemption through a new `BaseRevoked` method on `membership.Credentials` (`internal/membership/api.go`, WP03) and its implementation in `internal/identity` (no other owner; the smallest edit).
- If keeping `workspace_ref` omitted needs it: `internal/cli/attempts.go` (WP09) and `callWithRotation` in `internal/cli/client.go` (WP03).

**Not touched**: `internal/membership/seat_join.go` and `seat_start.go`, which mission C owns.

**Dependencies**: WP04.

**Review brief must name round-3 fixes 3, 4 and 5**, and check the security property: no old, wrong, revoked or superseded credential, and no deliberately removed session, regains authority.

## Phase 4 — Next steps and polish

### WP09 — Exact next steps (IC-06)

**Goal**: every command this mission returns is complete and parseable, and reaches the agent unchanged. **Priority**: P2. **Independent test**: the grammar test and the wake supervisor tests.
**Prompt**: `tasks/WP09-exact-next-steps.md`

T038 `session_expired` next step carries `--conversation` (`expiredSession`, `program_read.go`) (WP09)
T039 Wake: attach and the running workers carry the reply's command; use the returned acknowledgement choice (WP09)
T040 CLI attempt replay keeps the prerequisite command (WP09)
T041 Command-grammar test over every command this mission returns (WP09)

**Owns**:
- `internal/messaging/program_read.go`
- `internal/wake/supervisor.go`, `internal/wake/attach.go`, `internal/wake/timers.go`, `internal/wake/poller.go`, `internal/wake/notify.go`
- `internal/cli/attempts.go`, `internal/cli/commandgrammar_test.go` (new)

**Expected out-of-map edit**: `expiredSession` in `internal/membership/sessions.go` (WP04).

**Dependencies**: WP08.

### WP10 — Skill text, documentation and acceptance

**Goal**: skill lines with no rule; the concepts and README prose; the full suite on three platforms and the quickstart checklist; the M-1 handoff. **Priority**: P3. **Independent test**: the skill golden test; CI green.
**Prompt**: `tasks/WP10-skill-docs-acceptance.md`

T042 Skill text: one line each for away and resume; pause and enrolment lines point to the returned action (WP10)
T043 Concepts and README: away, resume, rollback note, the status-line consequence (WP10)
T044 Full suite on three platforms, every vectorgate, the quickstart checklist, the M-1 handoff and rollout notes (WP10)

**Owns**: `internal/install/skills/agent-bus/**`, `docs/concepts.md`, `README.md`, `docs/diagrams/e-a-sessions-life.svg`.

The skill check is `TestAgentInstructionCommandsParse` (`internal/cli/agent_instructions_test.go:13`); there is no separate skill golden test. No WP owns that test file; WP10 adds the required no-rule assertion there (D-6) and records it as an out-of-map edit.

**Dependencies**: WP02, WP05, WP06, WP07, WP09.

## Dependency graph

```
WP01 ── WP02 ─┬───────────────────────────────────┐
              └─ WP03 ── WP04 ─┬─ WP05 ──────────┤
                               ├─ WP06 ──────────┤
                               ├─ WP07 ──────────┼── WP10
                               └─ WP08 ── WP09 ──┘
```

**Parallel**:
- WP03 waits for WP02 (analyze F1); WP01, WP02, WP03 and WP04 run in sequence.
- WP05, WP06, WP07 and WP08 run in parallel after WP04.

**MVP**: WP01 to WP04 make a lapse become `away` and return in place.
