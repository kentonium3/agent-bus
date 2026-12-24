---
work_package_id: WP04
title: 'Wake: launch-bound join first for an unredeemed reservation only'
dependencies: [WP01]
requirement_refs: [FR-001, FR-002]
planning_base_branch: feat/seat-restart
merge_target_branch: feat/seat-restart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-restart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-restart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-restart-01MAGJTN
base_commit: 0053759f0cd4664fcd01e57486c2e37e349b3aa5
created_at: '2026-12-23T15:25:19.391993+00:00'
subtasks: [T017, T018, T019, T020]
phase: Phase 2 - Server restart
agent: claude
history:
- at: '2026-12-23T05:03:19Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: [internal/wake/launch_first_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/wake/supervisor.go, internal/wake/poller.go, internal/wake/attach.go, internal/wake/launch_first_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 - Wake: launch-bound join first for an unredeemed reservation only

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-restart-01MAGJTN`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP04 --note "..."`.

---
## Objective

Today an away provider's attach sends `session.refresh` first. That resumes the session in place with its old credential and never does the launch-bound join, so the seat isn't bound (round-1 finding 2). Persistent MCP configuration also re-presents `--launch-id` on every attach restart (round-2 finding 2). The rule (plan AD-5):
- **Join first** when the launch id names a new, unredeemed reservation.
- **Ordinary reconnect** when it is the seat's current verified binding, or when there is no launch id.

Read first:
- plan AD-5 and its round-2 note;
- MAIN `internal/wake/supervisor.go:99-147`, `poller.go:23-38` and `launch_attach_test.go:410-434`;
- C `internal/cli/launch_child.go:128-134` (where `--launch-id` is written);
- MAIN `api/pipeline.go:346-367` (a live session's continuity join is refused).

## Subtasks

### T017 - Red tests

Write these in `launch_first_test.go`:
- **Away, new reservation.** An away session plus a new reservation sends `session.join` with launch proof as the **first** authenticated call. The seat ends bound and the incarnation goes up.
- **Current binding.** The same launch id when it is already the current binding gives refresh, then an ordinary reconnect with **no** join.
- **No launch id.** Unchanged.
- **Pending credential recovery.** Kept.

### T018 - Decide new versus current

- Before the first authenticated call, read the stored launch state that the attach path already has. The redeemed reservation or binding record in the launch profile is the expected source.
- Decide whether the launch id is unredeemed. If no local evidence can tell, prefer the join: a refused continuity join for a live binding falls back to the ordinary reconnect, and that fallback is tested.
- Do not add a stored field.

### T019 - Order the calls

Implement join-first in `supervisor.go` and `attach.go`, and keep `poller.go`'s refresh loop for after binding. No change to tool schemas (`tools.go` is out of scope).

### T020 - Vectors and markers

Run slice-1 `cli-attach.json` (`attach-resume-launch-first`, `attach-reconnect-current-binding`, `attach-restart-expired`) and remove the WP04 markers. Run the existing wake tests with `-race`.

## Risks

- Breaking ordinary reconnect is reachable on every provider. T017's second and third tests pin it.
- A live session's continuity join is refused by MAIN. The fallback must not loop. Bound it to one attempt.

## Reviewer guidance

The first authenticated call on a resume launch is the join, and on any other attach it is unchanged.

## Definition of Done

- Join first only for an unredeemed reservation; ordinary reconnect unchanged; bounded fallback.
- cli-attach vectors green, WP04 markers removed; wake tests pass with -race.
- Targeted tests, `go test ./...` untagged and with `-tags hostedintegration,contractclock`, `gofmt -l` and `go vet ./...` are all clean, with two exceptions (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I12): the buildgate cap test may fail by exactly this WP's recorded delta (Caps rule), and vectors may fail only on cases whose note says "Expected red until WPnn." for a later WP.
- No file outside `owned_files` changed without an `add-history` rationale.

## Branch Strategy

- **Planning base**: `feat/seat-restart`. **Merge target**: `feat/seat-restart`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP04 --agent <name> --mission seat-restart-01MAGJTN`
- **Base precondition.** `feat/seat-restart` must first be rebased onto main **after** mission C (seat-entry-point-01MACZKV) lands there, so that mission B's `resume.go`, `windows_test.go` and C's `start_decision.go` all exist in one tree (research R-1). The lead says when (m-kb1rtrgku9000s60w5rmab65w9). Do not start before then.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`.
- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement.
- **Before calling it done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged and with `-tags hostedintegration,contractclock`;
  - run `gofmt -l` (it must be empty) and `go vet ./...`.
- **Freeze row D121.** Any WP that touches a surface covered by a freeze row runs `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commits the pin.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch a file owned elsewhere, make the smallest edit and record a one-line rationale: `spec-kitty agent tasks add-history WP04 --note "<path and reason>"`.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **Caps** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I3). Every line cap is at its limit. Only WP06 edits `internal/buildgate/gates_test.go`: one owner per cap line, so no two parallel lanes edit the same line. Record this WP's measured line delta per capped package with `add-history`. In this lane the buildgate cap test may fail by exactly that recorded delta, and that is the only red allowed in `go test ./...`. WP06 raises each cap once, by the sum of the recorded deltas.

## Review bar (paste into every reviewer brief)

Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b).

**Review routing**: Fable 5.2 builds and Codex gpt-6.2-astra reviews at medium effort. Never the same model on both sides. Record the reviewing model and effort in the review record.
