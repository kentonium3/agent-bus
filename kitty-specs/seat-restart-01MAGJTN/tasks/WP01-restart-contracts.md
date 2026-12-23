---
work_package_id: WP01
title: 'Restart contracts: schemas, vectors, catalogue, freeze row D121 and runner'
dependencies: []
requirement_refs: [FR-005, C-004, FR-001, FR-002, FR-003]
planning_base_branch: feat/seat-restart
merge_target_branch: feat/seat-restart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-restart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-restart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-restart-01MAGJTN
base_commit: ef47fc4efb2a81cc8a3aeb92c42332e890ba0704
created_at: '2026-12-23T13:45:18.437472+00:00'
subtasks: [T001, T002, T003, T004, T005, T006]
phase: Phase 1 - Contracts first
agent: claude
history:
- at: '2026-12-23T05:03:19Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4-contracts/
create_intent: []
execution_mode: code_change
model: fable
owned_files: [docs/design/slice-4-contracts/schemas/http/seat.start.response.schema.json, docs/design/slice-4-contracts/schemas/cli/seat.start.response.schema.json, docs/design/slice-4-contracts/schemas/http/seat.configure.request.schema.json, docs/design/slice-4-contracts/vectors/seat-entry.json, docs/design/slice-4-contracts/catalogue.json, docs/design/slice-4-contracts/contract-tests.md, docs/design/slice-1-contracts/vectors/cli-attach.json, docs/design/slice-1-contracts/vectors/session-away.json, docs/design/slice-1-contracts/freeze.md, internal/contracttest/run/seat_entry.go, internal/contracttest/gates/move_test.go, docs/design/slice-1-contracts/schemas/common.schema.json, docs/design/slice-4-contracts/schemas/http/session.stop.request.schema.json, docs/design/slice-4-contracts/README.md, internal/contracttest/gates/testdata/frozen-vector-ids.txt, internal/contracttest/gates/testdata/slice4b-contract-pins.txt, internal/contracttest/gates/testdata/freeze-rows.txt]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 - Restart contracts: schemas, vectors, catalogue, freeze row D121 and runner

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-restart-01MAGJTN`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP01 --note "..."`.

---
## Objective

Pin every restart surface before any behaviour changes (charter P2, spec C-004). This WP lands the schemas, catalogue entries, vectors, runner and freeze row D121 for contract deltas CD-1 to CD-7 (`contracts/contract-deltas.md`). Where a vector can only pass once a later WP lands, mark it pending with the sentence "Expected red until WPnn." in its `contract-tests.md` cell. That is mission B's mechanism, and the owning WP removes the marker.

Read first: `plan.md` (AD-1 to AD-7, IC-01), `contracts/contract-deltas.md`, `research.md` R-2, R-3, R-8 and R-9.

## Subtasks

### T001 - `seat.start` reply: `disposition` and `not_member` (CD-3)

- In both `schemas/http/seat.start.response.schema.json` and `schemas/cli/seat.start.response.schema.json`, add `disposition`:
  - an enum `resume` | `fresh` | `recover`;
  - required on an OK reply that starts a launch;
  - absent on a refusal.
- **Disposition on every path** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I1). This replaces the two bullets above.
  - Every OK `seat.start` reply carries `disposition`: `resume` for a resumed launch, `fresh` for the `--new` launch after a fresh decision.
  - A refusal carries `data.disposition` only when the server decided the next path: `fresh` on the resume refusal of a fresh-eligible seat (removed, past the window, or replaced agent), which the CLI follows with the fenced `seat.configure` and `start --new`; and `recover` on the `unauthenticated` refusal for a revoked base with no replacement.
  - Every other refusal, including B's in-window refusals and `retired-resume-slot-taken`, carries no `disposition`, so those expectations are unchanged.
  - `refusal_data` is closed in slice-1 `common.schema.json`, so add `disposition` (enum `fresh` | `recover`) there, allowed only on `seat.start`.
- Add `not_member` to the code enum. Today it is omitted; B's `session_retired` refusal passes through as `not_member` with reason `session_retired`.
- The refusal shape keeps `next_step` (exact command). For `recover` the next step names the credential-recovery commands: `identity issue` by the operator, then `identity register` on that machine.
- Validation: the schema tests under `internal/contracttest` still load. Vectors in T003 exercise every value.

### T002 - `seat.configure` `expected_conversation` (CD-4) and catalogue

- `schemas/http/seat.configure.request.schema.json` gains an optional `expected_conversation` (the conversation reference format already used by `conversation_ref`) (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I7).
- In `catalogue.json` (superseded for reasons by the amendment below; `catalogue.json` has `codes: []`, so add codes and next steps there only if its schema takes them) (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I9):
  - add `state_conflict` with reason `conversation_changed` (next step: rerun `agent-bus start --seat S`);
  - add reason `not_fresh_eligible` (same next step);
  - add the `recover` next-step text.
- Keep the catalogue's existing ordering and style.
- **Reasons live in slice-1** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis U2). `reason` is a closed enum in slice-1 `common.schema.json` (`refusal_data.reason`), and the slice-4 `catalogue.json` holds no reasons. Add `conversation_changed` and `not_fresh_eligible` to that enum. Put their next-step text wherever the existing `state_conflict` next steps are catalogued, and say where in `add-history`.
- **`session.stop` restart marker** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis U1). Add an optional `release` member to `docs/design/slice-4-contracts/schemas/http/session.stop.request.schema.json`: enum `restart`, allowed only with `process: absent`. The schema is closed, so this is a frozen request change recorded in D121 (T006). Without the member, a stop keeps today's behaviour. WP02 keys the away release on it, and WP05's auto-stop sends it.

### T003 - `entry-restart` cases (CD-1, CD-2, CD-3, CD-4)

In `vectors/seat-entry.json`, set `entry-restart` to `ci: true` with these named cases:
- `killed-lease-live`: provider killed while its lease is live; two absent probes; start releases; the session is **away**, not gone; the **same delivery is still leased to the same session**; the resumed join has the same session id and incarnation +1;
- `away`: resumes through the launch-bound join;
- `within-window`: rule-retired, under 7 days, resumes;
- `past-window`: `disposition: fresh`, new conversation, `identity_resumed: false`;
- `removed`: deliberate retirement, so `fresh`;
- `revoked`: `recover`, refused `unauthenticated` with the recovery next step;
- `stale-pins`: launch, epoch or session pin mismatch, so a refusal and no release;
- `fresh-no-overwrite`: `expected_conversation` differs, so `state_conflict` `conversation_changed`, and the seat keeps the newer conversation.
- `retired-resume-slot-taken` (added 2026-12-23, lead m-we5qsspwr7h2yupd04rrj2duv2): agent-bus#252 moves this case, with its Go test, from `entry-admission` into the parked `entry-restart`. It arrives at the rebase. Keep it as a named case with **its expectation unchanged**: `seat.start` resume answers `not_member`, reason `session_retired`, for a rule-retired session whose slot was taken. Mark it "Expected red until WP03." only if it fails before WP03.

**Move the attended-adoption subcase out of `entry-restart`** into a parked vector `entry-adopt-attended` with `ci: false` and a note citing agent-bus#338. The runner (T005) requires every named case, so the move must happen in this same change.

Then un-park `entry-mode` (CD-6) and split its removed case into `removed-confirmed` (`fresh`) and `removed-unknown-history` (a refusal with a next step).

### T004 - Attach and lease vectors (CD-2, CD-5)

- In slice-1 `vectors/cli-attach.json`:
  - add `attach-resume-launch-first`: a launch with an **unredeemed** reservation sends the launch-bound `session.join` before any other authenticated call;
  - add `attach-reconnect-current-binding`: the same `--launch-id` when it is already the seat's verified binding gives an ordinary reconnect with **no** join;
  - leave `attach-restart-expired` unchanged.
- For CD-2, add a slice-1 lease vector asserting that a restart release leaves the session `away` with claims held and **no stale lease-deadline key**. If no lease vector file exists, put it in `seat-entry.json` as `entry-restart` case `release-to-away` and say so in `add-history`.
- **Resolved** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I10): slice-1 `vectors/session-away.json` exists, so add the case `release-to-away` there. WP01 owns that file.
- Where an existing vector note names mission C's WP numbers, leave it. Only notes this WP adds name this mission's WPs (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I9).

### T005 - Runner `TestSeatRestartUsesMissionB` (CD-7)

- (Superseded by the driver-tests bullet below (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I9).) In `internal/contracttest/run/seat_entry.go`, add the runner for `entry-restart` and the un-parked `entry-mode`. It must use mission B's resume decision and rejoin through the real service, not a reimplementation (C-001).
- **Driver tests** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I2). `seatEntryDrivers` already maps `entry-restart` to `internal/membership` `TestSeatRestartUsesMissionB`, and `entry-mode` to `internal/cli` `TestStartSeatModeDecision`. The runner runs that test and needs one subtest per named case. Keep both mappings. WP06 writes `TestSeatRestartUsesMissionB` (`internal/membership/seat_restart_test.go`), and WP05 adds `entry-mode`'s case subtests to `TestStartSeatModeDecision`. Until then those vectors are red on the mission branch, with "Expected red until WPnn." notes, which is mission C's pattern. This WP writes no driver test.
- In `internal/contracttest/gates/move_test.go`, delete the parked exemptions for `entry-restart` and `entry-mode`, and add one for `entry-adopt-attended` citing agent-bus#338.
- Mark the cases that need later WPs as pending (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I2):
  - every `entry-restart` case: "Expected red until WP06.", because its driver `TestSeatRestartUsesMissionB` is written in WP06. WP02 and WP03 prove their cases with their own named unit tests;
  - `release-to-away` (in slice-1 `session-away.json`, see T004): WP02;
  - `entry-mode`'s split cases: WP05;
  - superseded, kept for history: `killed-lease-live` and `release-to-away`: WP02;
  - superseded, kept for history: `within-window`, `past-window`, `removed`, `revoked` and `fresh-no-overwrite`: WP03;
  - the attach vectors: WP04;
  - the CLI disposition path: WP05.

### T006 - Freeze row D121

- D121 also covers the `session.stop` request's `release` member and `refusal_data.disposition` and its reasons (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis U1, I1, U2).
- In `docs/design/slice-1-contracts/freeze.md`, add row **D121**: "Seat restart (2026-12-23, CD-1 to CD-7)". It covers the `seat.start` reply (`disposition`, `not_member`), `seat.configure` `expected_conversation`, the restart-release session transition, attach's launch-first rule, and `entry-restart` and `entry-mode`. Adoption surfaces are excluded and deferred to agent-bus#338.
- Run `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commit the pin.

## Risks

- The runner requires every named case. A half-moved adoption case leaves CI red.
- `disposition` must stay absent on every refusal except the two named in T001's amendment (fresh-eligible resume refusal and revoked base), or the existing `cli-start.json` vectors break. Run them (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I9).

## Reviewer guidance

- Every case in `contract-deltas.md` CD-1 to CD-7 has a vector, and every pending marker names a real later WP.
- The catalogue gives each new refusal an exact next step.
- D121 excludes adoption.

## Definition of Done

- Schemas, catalogue, vectors, runner and D121 landed; pending markers name WP02 to WP05.
- Vectorgate: every vector other than `entry-restart`, `entry-mode` and the new attach vectors passes. Those fail only on cases that carry an "Expected red until WPnn." note, with zero harness gaps (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I2).
- The pins are updated in this WP: `-update-freeze-rows`, `-update-slice4b-pins`, `frozen-vector-ids.txt` (for `entry-adopt-attended`) and the slice-4 README counts (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis C1).
- `entry-adopt-attended` parked with an agent-bus#338 note.
- Targeted tests, `go test ./...` untagged and with `-tags hostedintegration,contractclock`, `gofmt -l` and `go vet ./...` are all clean, with two exceptions (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I12): the buildgate cap test may fail by exactly this WP's recorded delta (Caps rule), and vectors may fail only on cases whose note says "Expected red until WPnn." for a later WP.
- No file outside `owned_files` changed without an `add-history` rationale.

## Branch Strategy

- **Planning base**: `feat/seat-restart`. **Merge target**: `feat/seat-restart`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent <name> --mission seat-restart-01MAGJTN`
- **Base precondition.** `feat/seat-restart` must first be rebased onto main **after** mission C (seat-entry-point-01MACZKV) lands there, so that mission B's `resume.go`, `windows_test.go` and C's `start_decision.go` all exist in one tree (research R-1). The lead says when (m-kb1rtrgku9000s60w5rmab65w9). Do not start before then.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`.
- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement.
- **Before calling it done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged and with `-tags hostedintegration,contractclock`;
  - run `gofmt -l` (it must be empty) and `go vet ./...`.
- **Freeze row D121.** Any WP that touches a surface covered by a freeze row runs `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commits the pin.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch a file owned elsewhere, make the smallest edit and record a one-line rationale: `spec-kitty agent tasks add-history WP01 --note "<path and reason>"`.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **Caps** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I3). Every line cap is at its limit. Only WP06 edits `internal/buildgate/gates_test.go`: one owner per cap line, so no two parallel lanes edit the same line. Record this WP's measured line delta per capped package with `add-history`. In this lane the buildgate cap test may fail by exactly that recorded delta, and that is the only red allowed in `go test ./...`. WP06 raises each cap once, by the sum of the recorded deltas.

## Review bar (paste into every reviewer brief)

Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b).

**Review routing**: Fable 5.2 builds and Codex gpt-6.2-astra reviews at medium effort. Never the same model on both sides. Record the reviewing model and effort in the review record.
