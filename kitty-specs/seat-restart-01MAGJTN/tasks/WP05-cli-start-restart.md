---
work_package_id: WP05
title: 'CLI: one command restarts a seat, following the server''s disposition'
dependencies: [WP02, WP03, WP04]
requirement_refs: [FR-001, FR-002, FR-003, NFR-001, C-001, C-006]
planning_base_branch: feat/seat-restart
merge_target_branch: feat/seat-restart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-restart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-restart unless the human explicitly redirects the landing branch.
subtasks: [T021, T022, T023, T024, T025, T026]
phase: Phase 3 - CLI
agent: claude
model: fable
history:
- at: '2026-12-23T05:03:19Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
role: implementer
authoritative_surface: internal/cli/
create_intent: [internal/cli/seat_attempt_test.go]
execution_mode: code_change
owned_files: [internal/cli/start_decision.go, internal/cli/start_decision_test.go, internal/cli/seat_attempt.go, internal/cli/seat_attempt_test.go, internal/cli/help.go, internal/membership/windows_test.go]
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 - CLI: one command restarts a seat, following the server's disposition

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-restart-01MAGJTN`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP05 --note "..."`.

---
## Objective

`agent-bus start --seat S` is the restart (plan AD-1). It auto-stops a dead launch on proven absence (AD-2), then follows the server's `disposition` (AD-6, AD-7). It also deletes C's client-side window logic and B's named exception for it (lead m-gs43ljlcinhsk9kvinhak67mx4).

Read first:
- plan AD-1, AD-2, AD-6 and AD-7 (with round-2 notes) and KL-1;
- C `internal/cli/start_decision.go` (all of it), `seat_attempt.go:124-126, 189, 355-360` (the resume preflight) and `launch_child.go:142-174`;
- MAIN `internal/membership/windows_test.go`.

## Subtasks

### T021 - Red tests

Write these in `start_decision_test.go`:
- **Auto-stop.** A bound session that is `idle` or `working`, with two absent probes, a completed dispatch, the seat not held and matching pins, sends `session.stop` with absent evidence, then `seat.start`.
- **Live probe.** Gives `already_running`, unchanged.
- **Unknown probe.** Gives `could_not_check`, unchanged.
- **Each disposition.**
  - `resume`: a resume launch.
  - `fresh`: a new conversation recorded through `seat.configure` with `expected_conversation`, a `--new` start, and output saying the identity was not resumed (`identity_resumed: false`).
  - `recover`: exit with the recovery next step and no launch.

### T022 - Auto-stop for a bound idle or working session (AD-2)

- Extend `decideStart` and `planStart` (C `start_decision.go:46-74, 176-199`) so that a bound session that is `idle` or `working` is no longer refused `could_not_check` when two probes read `absent` and the other conditions hold.
- Probe semantics are unchanged (KL-1).
- The auto-stop's `session.stop` sends `release: "restart"` (WP01 T002), so the server makes the session away. The explicit `session stop` command never sends it (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis U1).

### T023 - Follow the disposition (AD-6)

(`internal/membership/windows_test.go` exists on the rebased tree and this WP edits it. It was in `create_intent` before the rebase; removed (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I6).)

- Replace the client-side window computation (`start_decision.go:245-347`, including `resumeStartsFresh`) with a call to `seat.start` that reads `disposition`.
- **Delete** `resumeWindow` and `resumeStartsFresh`.
- Delete the named exception in MAIN `internal/membership/windows_test.go` (`TestAwayWindowsStayConstants`) that cites seat-restart-01MAGJTN. The test must then pass with **no** exception.

### T024 - Recover and fresh after re-registration (AD-7)

- Call `seat.start` **before** C's local resume preflight (`seat_attempt.go`), so that a re-registered base gets `fresh` from the server instead of a local refusal.
- On `fresh`, use C's new-mode initialization: copy the new base and drop old session entries (`launch_child.go:142-174`).
- On `recover`, print the exact next step and exit with no launch.

### T025 - Help text

In `help.go`, add one line: `start --seat S` restarts a stopped seat. Don't add a `seat restart` command (AD-1).

### T026 - Markers and the CLI vectors

Remove the WP05 markers. Run `cli-start.json` and `seat-entry.json` vectorgate, and `go test ./internal/membership -run TestAwayWindowsStayConstants`.
- Add one subtest per `entry-mode` named case to `TestStartSeatModeDecision` (`start_decision_test.go`), including `removed-confirmed` and `removed-unknown-history`, so that the `entry-mode` driver passes (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I2).

## Risks

- The auto-stop ends a live launch if the tmux probe lies (KL-1, accepted). Don't widen it beyond the plan's conditions.
- The windows test must pass with zero exceptions once this WP lands.

## Reviewer guidance

- No duration constant remains in `internal/cli` (grep for `24 * time.Hour`).
- Every refusal prints a next step.

## Definition of Done

- One command restarts from killed, away, within-window, past-window, removed and revoked states as the vectors say.
- `resumeWindow`, `resumeStartsFresh` and the windows_test exception are deleted; TestAwayWindowsStayConstants passes.
- WP05 markers removed; cli-start and seat-entry vectors green.
- Targeted tests, `go test ./...` untagged and with `-tags hostedintegration,contractclock`, `gofmt -l` and `go vet ./...` are all clean, with two exceptions (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I12): the buildgate cap test may fail by exactly this WP's recorded delta (Caps rule), and vectors may fail only on cases whose note says "Expected red until WPnn." for a later WP.
- No file outside `owned_files` changed without an `add-history` rationale.

## Branch Strategy

- **Planning base**: `feat/seat-restart`. **Merge target**: `feat/seat-restart`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP05 --agent <name> --mission seat-restart-01MAGJTN`
- **Base precondition.** `feat/seat-restart` must first be rebased onto main **after** mission C (seat-entry-point-01MACZKV) lands there, so that mission B's `resume.go`, `windows_test.go` and C's `start_decision.go` all exist in one tree (research R-1). The lead says when (m-kb1rtrgku9000s60w5rmab65w9). Do not start before then.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`.
- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement.
- **Before calling it done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged and with `-tags hostedintegration,contractclock`;
  - run `gofmt -l` (it must be empty) and `go vet ./...`.
- **Freeze row D121.** Any WP that touches a surface covered by a freeze row runs `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commits the pin.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch a file owned elsewhere, make the smallest edit and record a one-line rationale: `spec-kitty agent tasks add-history WP05 --note "<path and reason>"`.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **Caps** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I3). Every line cap is at its limit. Only WP06 edits `internal/buildgate/gates_test.go`: one owner per cap line, so no two parallel lanes edit the same line. Record this WP's measured line delta per capped package with `add-history`. In this lane the buildgate cap test may fail by exactly that recorded delta, and that is the only red allowed in `go test ./...`. WP06 raises each cap once, by the sum of the recorded deltas.

## Review bar (paste into every reviewer brief)

Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b).

**Review routing**: Fable 5.2 builds and Codex gpt-6.2-astra reviews at medium effort. Never the same model on both sides. Record the reviewing model and effort in the review record.
