---
work_package_id: WP03
title: "Server: seat.start disposition by B's rule, fresh with no overwrite, and recover"
dependencies: [WP01]
requirement_refs: [FR-002, FR-003, C-001]
planning_base_branch: feat/seat-restart
merge_target_branch: feat/seat-restart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-restart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-restart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-restart-01MAGJTN
base_commit: 2f188dbbb82894eba43f4bdc411280260589c93d
created_at: '2026-12-23T15:25:10.007897+00:00'
subtasks: [T011, T012, T013, T014, T015, T016]
phase: Phase 2 - Server restart
agent: claude
history:
- at: '2026-12-23T05:03:19Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: [internal/membership/seat_join_test.go, internal/membership/seat_start_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/membership/seat_join.go, internal/membership/seat_join_test.go, internal/membership/seat_start.go, internal/membership/seat_start_test.go, internal/membership/seats.go, internal/membership/seats_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 - Server: seat.start disposition by B's rule, fresh with no overwrite, and recover

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-restart-01MAGJTN`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP03 --note "..."`.

---
## Objective

The server decides how a seat restarts, so the client never recomputes B's window (plan AD-6, AD-7; spec FR-002 and FR-003 amendments).
- `seat.start` returns `disposition` ∈ {`resume`, `fresh`, `recover`} with the exact next step.
- `resumeSeat` selects the seat's session in any state and asks B's `resumeDecision`.
- A fresh start's `seat.configure` refuses to overwrite a newer conversation, and rechecks fresh-eligibility, in the same transaction.

Read first:
- plan AD-6 and AD-7 with their round-2 notes;
- MAIN `internal/membership/resume.go:28-66` (`resumeDecision`) and `seat_join.go:18-65` (today's `resumeSeat` takes only `gone`);
- C `internal/membership/seats.go:324-359` (`configureSeat`), `seat_start.go`, and `internal/cli/start_decision.go:245-347` (the client logic this replaces).

## Subtasks

### T011 - Red tests first

Write tests in `seat_start_test.go` and `seat_join_test.go`:
- **Disposition by session state.** Each case asserts its disposition, and its code where it refuses:
  - live then away: `resume`;
  - gone: `resume`;
  - rule-retired at 6 days: `resume`;
  - rule-retired at 8 days: `fresh`;
  - deliberate retirement (removed): `fresh`;
  - agent base revoked: `recover`, refused `unauthenticated` with the recovery next step;
  - competing holder in the window: B's refusal code, **not** `fresh`;
  - **slot taken** (added 2026-12-23, lead m-we5qsspwr7h2yupd04rrj2duv2): a rule-retired session whose slot was taken answers `not_member`, reason `session_retired`, the expectation of agent-bus#252's `retired-resume-slot-taken` case, unchanged;
  - role at capacity in the window: B's refusal code, **not** `fresh`.
  - **resume into a full role** (added 2026-12-23, lead m-6j7u2dxpz4sbw5l79tgegv6gzf): a rule-retired session in the window whose role is full, counting reservations as well as holders, is refused with the limit, the occupancy and its source.
- **Other-seat sessions.** `resumeSeat` never selects a session whose `seat` is a different seat, or one on a different conversation.

### T012 - `resumeSeat` uses B's rule

- Select the session where `session.seat == seat` and its conversation equals the seat's `conversation_ref`, **in any state**. Apply due transitions (`advance`) first.
- Call `resumeDecision`.
- Keep `joinLaunch`'s session-principal and binding checks.
- A rule-retired session in the window must now resume instead of getting `state_conflict` (research R-2).
- **Room check by `roleOccupancy`** (added 2026-12-23, lead m-6j7u2dxpz4sbw5l79tgegv6gzf and m-ypod9i55sr1wu7lk2fvtwcd2g1). When `resumeSeat` admits a rule-retired session inside the window, its room check uses agent-bus#252's `roleOccupancy` (`internal/membership/occupancy.go`), which counts reservations as well as holders. Do not write a second occupancy count. If agent-bus#252 is not on main when this WP starts, wait for it or rebase onto it before building this check.

### T013 - The disposition in the `seat.start` reply

- Map the outcome: resume allowed gives `resume`; no resumable session (removed, past the window, none) gives `fresh`; the agent's base revoked gives `recover`.
- B's other refusals pass through with their own codes and next steps.
- Use the catalogue next steps from WP01.
- **Where `disposition` goes** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I1). Follow WP01 T001's amended shape: `disposition` on every OK reply (`resume` or `fresh` for a `--new` launch); `data.disposition` `fresh` on the resume refusal of a fresh-eligible seat; `data.disposition` `recover` on the `unauthenticated` refusal; none on any other refusal.

### T014 - Replacement base after re-registration

- After `identity register` makes a **new agent** for the same machine and provider, the next `seat.start` for the seat must return `fresh`, not a refusal.
- The server checks that the caller's base belongs to the seat's machine and provider and is not revoked. It then returns `fresh` before any resume logic looks at the old, revoked agent's session.
- **Replaced** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis U3). `seat.start` is operator-only and carries no base or agent id, so there is no caller base to check. Instead, the server reads the identity registry: if the old session's agent is revoked and an unrevoked agent is registered for the seat's machine and provider, the disposition is `fresh`. If none is registered, it is `recover`. If the registry links no machine and provider to an agent, stop and ask the orchestrator. Don't add a link.
- Test: register again, then `seat.start` gives `fresh`.
- (C's local resume preflight that would reject the new base is handled in WP05, which calls `seat.start` first.)

### T015 - `expected_conversation` and the eligibility recheck in `configureSeat`

- Add `expected_conversation` to the closed Go request shape for `seat.configure` (`seats.go`, at about line 48) (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I11).
- When `expected_conversation` is present and differs from the seat's current `conversation_ref`, refuse `state_conflict` with reason `conversation_changed`.
- In the **same transaction**, recheck that the old session is still fresh-eligible (removed, past the window, or its agent revoked). Otherwise refuse `state_conflict` with reason `not_fresh_eligible`.
- Write a test for each refusal and one for the success path.

### T016 - Remove pending markers

Remove the WP03 markers from WP01's vectors (`within-window`, `past-window`, `removed`, `revoked`, `fresh-no-overwrite`). Vectorgate green.
- **Amended** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I2): those `entry-restart` cases stay "Expected red until WP06.", because the driver is written in WP06. Here, prove each by a unit test in `seat_start_test.go` or `seat_join_test.go` named after the case. No marker is removed by this WP.
- Bring `retired-resume-slot-taken` (from agent-bus#252) back green in `entry-restart`, with its expectation unchanged, together with its Go test (added 2026-12-23, lead m-we5qsspwr7h2yupd04rrj2duv2).

## Risks

- Mapping an in-window B refusal to `fresh` would discard a resumable conversation. T011 pins both cases.
- Clause (b): an unconditional configure overwrote a newer conversation. T015 closes it.

## Reviewer guidance

- The window and holder rules come only from `resumeDecision`, and no constant is duplicated.
- The disposition never leaks another agent's session.

## Definition of Done

- seat.start returns the disposition for every case above; B's in-window refusals pass through.
- Fresh after re-registration works on the server; configure refuses overwrite and non-eligible replacement.
- Each WP03 `entry-restart` case has a named unit test; the vector markers stay until WP06 (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I2).
- Targeted tests, `go test ./...` untagged and with `-tags hostedintegration,contractclock`, `gofmt -l` and `go vet ./...` are all clean, with two exceptions (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I12): the buildgate cap test may fail by exactly this WP's recorded delta (Caps rule), and vectors may fail only on cases whose note says "Expected red until WPnn." for a later WP.
- No file outside `owned_files` changed without an `add-history` rationale.

## Branch Strategy

- **Planning base**: `feat/seat-restart`. **Merge target**: `feat/seat-restart`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP03 --agent <name> --mission seat-restart-01MAGJTN`
- **Base precondition.** `feat/seat-restart` must first be rebased onto main **after** mission C (seat-entry-point-01MACZKV) lands there, so that mission B's `resume.go`, `windows_test.go` and C's `start_decision.go` all exist in one tree (research R-1). The lead says when (m-kb1rtrgku9000s60w5rmab65w9). Do not start before then.
- **Second precondition for T012's room check** (2026-12-23, m-ypod9i55sr1wu7lk2fvtwcd2g1): agent-bus#252 on main (merge order C, then agent-bus#252).

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`.
- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement.
- **Before calling it done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged and with `-tags hostedintegration,contractclock`;
  - run `gofmt -l` (it must be empty) and `go vet ./...`.
- **Freeze row D121.** Any WP that touches a surface covered by a freeze row runs `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commits the pin.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch a file owned elsewhere, make the smallest edit and record a one-line rationale: `spec-kitty agent tasks add-history WP03 --note "<path and reason>"`.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **Caps** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I3). Every line cap is at its limit. Only WP06 edits `internal/buildgate/gates_test.go`: one owner per cap line, so no two parallel lanes edit the same line. Record this WP's measured line delta per capped package with `add-history`. In this lane the buildgate cap test may fail by exactly that recorded delta, and that is the only red allowed in `go test ./...`. WP06 raises each cap once, by the sum of the recorded deltas.

## Review bar (paste into every reviewer brief)

Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b).

**Review routing**: Fable 5.2 builds and Codex gpt-6.2-astra reviews at medium effort. Never the same model on both sides. Record the reviewing model and effort in the review record.
