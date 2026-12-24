---
work_package_id: WP07
title: CI wiring
dependencies:
- WP06
requirement_refs:
- FR-015
- FR-019
- NFR-005
- SC-005
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
subtasks:
- T039
- T040
- T041
- T042
- T043
- T044
phase: Phase 3 - Switch over
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/
create_intent:
- .github/workflows/equivalence.yml
execution_mode: code_change
model: opus
owned_files:
- .github/workflows/ci.yml
- .github/workflows/slice1-shard.yml
- .github/workflows/equivalence.yml
- internal/buildgate/civerify/**
- internal/buildgate/vectorgate/shard.go
- internal/buildgate/vectorgate/shard_result.go
- internal/buildgate/vectorgate/shard_test.go
- internal/buildgate/vectorgate/vectorgate_test.go
- internal/buildgate/vectorgate/weights.json
- internal/buildgate/vectorgate/README.md
- internal/buildgate/ci_workflow_test.go
- internal/buildgate/ciroots.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP07 – CI wiring

## ⚡ Do This First: Load Agent Profile

Load the profile `implementer-ivan` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Switch the fast path on in the slice-1 gate, make sure it stays in use, run the new tagged tests, and give the full comparison a workflow that can be started by hand.

**Models:** built by Opus, reviewed by Fable.

## Context

Contract: [catch-up](../contracts/catch-up.md) and [comparison](../contracts/comparison.md), section Runs. The workflow test `internal/buildgate/ci_workflow_test.go` pins commands literally and compares them with `ciroots.json` in both directions.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP07 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T039 – Count of batches per shard

`shard_result.go`: the result gets version 2 with the field `batches`, a whole number, zero or more. `civerify` accepts only version 2, demands the field, adds it up per operating system and fails if the sum is zero. Test: one shard at zero passes; all at zero fails; field missing, negative or not whole fails; version 1 fails; a rerun of one shard counts only its latest result.

### T040 – Switch it on

Add `--batch-jumps` to the gate command in `slice1-shard.yml` and to the pinned text in the workflow test. Slices 4, 4a and 5 do not get it; a test asserts that. The time limit of 15 minutes stays in both slices.

### T041 – Tagged tests

Extend the step `controller_clock` in `ci.yml` by `./internal/storage`, and the roots list and workflow test with it. Show the workflow test red first.

### T042 – Workflow for the full comparison

`equivalence.yml`, only `workflow_dispatch`, read-only permissions, inputs for R and candidate commit (full SHA, checked by pattern before use, passed through the environment). One job per system: build both harnesses and controllers and the old binaries, record the 20 vectors plus five controls twice with R and once with the candidate **on the same machine**, compare there, upload only the report. Then the whole slice with the candidate to show that nobody else batches. No secrets. Extend the hygiene and workflow tests as they demand.

### T043 – Weights

`weights.json` gets new costs per system from **unrecorded** runs with the batch: Linux from this machine or CI, Windows and macOS from the orchestrator's measurement run. Until those numbers are there, keep the old ones and leave this step open in the hand-over; the orchestrator supplies a file. Weights change only the placement, never what runs.

### T044 – README

Describe `--batch-jumps`, `--record`, `--only`, the version 2 result and two review rules: rerun the full comparison when planner, batch, admission or comparison changes; whoever adds a vector with a jump of 1,000 beats runs `internal/buildgate/harnessdiff/reference/faults.py` against it first.

## Definition of done

- Workflow test and `civerify` tests were red and are green
- All-zero shards fail on each system
- No other gate uses the flag
- Number of vectors per slice unchanged
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- The branch `feat/ci-throughput` changes the same files and may or may not land. Do not take anything from it.
- The shard result has a limit of 15,000 bytes in the workflow. One more number fits; check it.

## For the reviewer

Check that a shard cannot report a batch that did not finish. Look for a way to a green check with the fast path off. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
