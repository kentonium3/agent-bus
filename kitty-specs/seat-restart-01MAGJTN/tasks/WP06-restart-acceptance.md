---
work_package_id: WP06
title: Restart acceptance on a scratch bus and the lean audit
dependencies: [WP05]
requirement_refs: [SC-001, SC-002, SC-004, NFR-001, NFR-002, NFR-003, C-002]
planning_base_branch: feat/seat-restart
merge_target_branch: feat/seat-restart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-restart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-restart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-restart-01MAGJTN
base_commit: 2346c0ff0beb8b116bdec335772c906c66e431af
created_at: '2026-12-23T21:30:56.322396+00:00'
subtasks: [T027, T028, T029, T030]
phase: Phase 4 - Acceptance
agent: claude
history:
- at: '2026-12-23T05:03:19Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/acceptance/
create_intent: [docs/acceptance/seat-restart-stage-a.md, internal/membership/seat_restart_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/buildgate/gates_test.go, docs/acceptance/seat-restart-stage-a.md, internal/membership/seat_restart_test.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP06 - Restart acceptance on a scratch bus and the lean audit

## Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-restart-01MAGJTN`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP06 --note "..."`.

---
## Objective

Prove restart live on a scratch bus on Office4 (`quickstart.md` rows R1 to R5) and record the measured line counts (NFR-002). Restart ships from here.

**Operator rules for the live run:**
- Use an **isolated scratch root, hat and port only.** Never the live controller, live bus root, `client.json`, systemd units or the live pointer.
- Open, print and copy no credential file by hand.
- Run load and repeat work with `nice -n 19`.
- One HOME for every command (KL-2).
- Pin `--terminal-program` to the absolute tmux (agent-bus#329).

## Subtasks

### T027 - Scratch bus setup

Follow the slice-1 Stage A sheet, steps 0-8 (baseline, build from this branch, scratch root, controller, profiles, project, lead enrol). Record the binary's commit SHA.

### T028 - Rows R1 to R5

Run each row exactly as `quickstart.md` says, three times for R1 and R2 (SC-001, NFR-003). Record for every row:
- the command;
- the session id before and after, and the incarnation;
- that the claimed delivery is still leased, by its id;
- the time to enrolled in seconds;
- pass or fail.

Teardown follows Stage A 13c-13f.

### T029 - Lean audit

- Measure the non-test Go lines added per package against the base, using `git diff --numstat` over non-`_test.go` files. Compare with plan R-6: restart about 230 in total (membership about 130, cli about 50, wake about 50).
- Raise the caps in `internal/buildgate/gates_test.go` by the measured deltas only.

### T030 - Run record

Write `docs/acceptance/seat-restart-stage-a.md` with:
- the rows table, times and SHA;
- the measured line counts against the estimate;
- known limits KL-1 and KL-2, one line each;
- the residual: the round-2 plan folds had no third plan review and are covered by the WP reviews (Codex medium).

No IP addresses, tailnet names, tokens or token paths.

### Driver test `TestSeatRestartUsesMissionB` (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I2)

- Create `internal/membership/seat_restart_test.go` with `TestSeatRestartUsesMissionB`: one subtest per `entry-restart` named case, each driving the real service through mission B's resume decision and rejoin (C-001), with no reimplementation. This is the native driver that `seatEntryDrivers` already maps.
- Remove the remaining "Expected red until WP06." notes. Vectorgate is green with zero failures.
- Scope (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis-2 I2): `internal/membership` cannot import `internal/cli`. So the driver asserts the server side of each case (session state, delivery lease, disposition, reply shape). The CLI side of `killed-lease-live` (probes, auto-stop) and `past-window` (configure, then `start --new`) is pinned by WP05's `start_decision_test.go` and the `cli-start.json`/`entry-mode` vectors.
- Part of T027's verification; no new subtask ID.

## Reviewer guidance

- Every row has evidence.
- The caps moved only by measured amounts.
- The record carries no secrets.

## Definition of Done

- R1 to R5 pass on the scratch bus (R1 and R2 three times each, each under 60 s).
- Caps raised by measured deltas only; line counts recorded against R-6.
- Run record committed; scratch bus torn down; nothing live touched.
- Targeted tests, `go test ./...` untagged and with `-tags hostedintegration,contractclock`, `gofmt -l` and `go vet ./...` are all clean.
- No file outside `owned_files` changed without an `add-history` rationale.

## Branch Strategy

- **Planning base**: `feat/seat-restart`. **Merge target**: `feat/seat-restart`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP06 --agent <name> --mission seat-restart-01MAGJTN`
- **Base precondition.** `feat/seat-restart` must first be rebased onto main **after** mission C (seat-entry-point-01MACZKV) lands there, so that mission B's `resume.go`, `windows_test.go` and C's `start_decision.go` all exist in one tree (research R-1). The lead says when (m-kb1rtrgku9000s60w5rmab65w9). Do not start before then.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`.
- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement.
- **Before calling it done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged and with `-tags hostedintegration,contractclock`;
  - run `gofmt -l` (it must be empty) and `go vet ./...`.
- **Freeze row D121.** Any WP that touches a surface covered by a freeze row runs `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows` and commits the pin.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch a file owned elsewhere, make the smallest edit and record a one-line rationale: `spec-kitty agent tasks add-history WP06 --note "<path and reason>"`.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **Caps** (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I3). This WP is the only owner of `internal/buildgate/gates_test.go`. It raises each cap once, by the sum of the deltas WP01 to WP05 recorded with `add-history`, re-measured on the consolidated tree.

## Review bar (paste into every reviewer brief)

Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b).

**Review routing**: Fable 5.2 builds and Codex gpt-6.2-astra reviews at medium effort. Never the same model on both sides. Record the reviewing model and effort in the review record.
