---
work_package_id: WP06
title: Batch in the harness
dependencies:
- WP03
- WP05
requirement_refs:
- FR-003
- FR-005
- FR-006
- FR-007
- FR-008
- FR-018
- C-001
- C-002
- C-004
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
subtasks:
- T032
- T033
- T034
- T035
- T036
- T037
- T038
phase: Phase 2 - Batch
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/catchup.go
- internal/contracttest/run/catchup_test.go
- internal/contracttest/run/catchup_diff_test.go
- internal/contracttest/run/testdata/catchuppkg/package.json
execution_mode: code_change
model: opus
owned_files:
- internal/contracttest/run/catchup.go
- internal/contracttest/run/catchup_test.go
- internal/contracttest/run/catchup_diff_test.go
- internal/contracttest/run/timing.go
- internal/contracttest/run/heartbeat.go
- internal/contracttest/run/testdata/catchuppkg/**
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP06 – Batch in the harness

## ⚡ Do This First: Load Agent Profile

Load the profile `implementer-ivan` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Use the controller's batch for jumps of 1,000 beats or more, and today's replay for everything else. **Today's loop in `advance` stays as it is.**

**Models:** built by Opus, reviewed by Fable.

## Context

Contract: [catch-up](../contracts/catch-up.md), sections When it is used and Harness side. Verdict and vector list of WP03: `reference.md` and `expect-batch.json` in `internal/buildgate/harnessdiff/reference/`. A vector that WP03 names keeps the replay.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP06 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T032 – Planner, tested against the loop

A pure function: heartbeats, current time, target in; beats and remaining schedule out. Test it against today's loop with a fake sender, on random schedules and on these cases: controller down during a jump and up again (overdue beats); two overdue actors, whose order follows the original due time although both take effect now; equal due times (actor name decides); two jumps in a row; a target between two beats. The clock clamps past times (`internal/contracttest/run/clock.go`, `move`); the next beat is due one interval after the **effective** time.

### T033 – Admission

One function that returns a reason or nothing, in the order of the contract's table. Decide `step kind` once per vector from its text: fixtures, vector and nested steps. Use a list of allowed kinds; everything else means replay. Test every reason, a controller without the marker, a marker left from an earlier start (remove it before each start, as `startServerBinaryLocked` does with `controller`), and an unknown future step kind.

### T034 – Executor

Inside `advance`, before the loop: if admitted, plan, send one request, check the answer, move the clock to the target, set the remaining schedule, return. Use a client of its own whose only limit is the vector's context; the shared one stops after 90 seconds. Anything but a complete success fails the vector with a clear reason. **No sweep here.** Retry keys and bodies are made as in `heartbeatRound`. Write the token once, owner-only, when the clock directory is created.

### T035 – Option and report

`run.Options.BatchJumps`, off by default, and `--batch-jumps` in `vectorgate/main.go` (noted out-of-map edit; WP01 owns the file). The flag is refused unless the package is `slice-1-contracts` and `--logical-time` is set. The report counts batches, beats in batches, beats replayed and each reason, and names every vector that used a batch. Fill the recorder's jump entry with the real path.

### T036 – Small permanent comparison

A synthetic package under `testdata/catchuppkg` (file names as the loader wants them): two beating sessions, one of them also reading, a third that lapses during the jump, two alerts with a required order, one jump just over the limit, an assertion in an inline schedule before the next sweep. Run it with replay twice and with the batch once, and compare with the code of WP02. It runs in the ordinary tests on every system.

### T037 – Faults that must be caught

Test-only switches in the test files, never in the harness code that ships with the gate: beat missing in the middle, last beat missing, one extra, all 1 s late, two actors exchanged, credentials exchanged, sweep skipped, alerts reordered, slow, oversized or cancelled answer. For each: control passes, the fault fired, and the expected first difference appears. A skipped flush is tested in WP04.

### T038 – Run slice 1 both ways

On this machine: slice 1 without and with `--batch-jumps`, recorded, and compared with the references of WP03. Then slices 4, 4a and 5 without the flag: same results as before. Report time spent in jumps for both.

## Definition of done

- The loop in `advance` is unchanged in the diff
- Every reason for a fallback is tested
- All 20 vectors (minus those WP03 names) batch, no other
- Comparison on Linux: exit 0
- Small comparison under 60 s, all faults caught
- Catch-up in slice 1 at most 100 s on Linux
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- Beats are due while the controller is down. Today's loop then moves only the clock.
- An inline schedule asserts at the target before any sweep.
- Do not widen the list of step kinds to reach the 20 vectors without saying why the kind is harmless.

## For the reviewer

Read the diff of `advance` first. Construct a schedule in which planner and loop could differ. Check that a fault test fails for the stated reason. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
