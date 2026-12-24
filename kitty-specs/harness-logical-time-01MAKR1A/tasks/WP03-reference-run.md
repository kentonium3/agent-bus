---
work_package_id: WP03
title: Reference runs and fault check
dependencies:
- WP02
requirement_refs:
- FR-002
- FR-003
- SC-002
- C-003
- C-006
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-harness-logical-time-01MAKR1A
base_commit: bf2bcd17705e799e04c8f5c55d1391e109d189dc
created_at: '2026-12-24T13:02:24.190518+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
phase: Phase 1 - Proof before change
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: debugger-debbie
authoritative_surface: internal/buildgate/harnessdiff/reference/
create_intent:
- internal/buildgate/harnessdiff/reference/reference.md
- internal/buildgate/harnessdiff/reference/faults.py
- internal/buildgate/harnessdiff/reference/expect-batch.json
- internal/buildgate/harnessdiff/reference/noise.json
execution_mode: code_change
model: opus
owned_files:
- internal/buildgate/harnessdiff/reference/**
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP03 – Reference runs and fault check

## ⚡ Do This First: Load Agent Profile

Load the profile `debugger-debbie` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Find out, before the batch exists, whether today's harness is steady enough to compare against and whether any vector with a long jump needs the controller's clean-up pass or its 30-second beat. **This is a gate: the result decides whether the mission goes on as planned.**

**Models:** built by Opus, reviewed by Fable.

## Context

Contract: [comparison](../contracts/comparison.md), sections The reference, Seeded faults and Runs. The sleep study's faults are described in [sleeps](../research/sleeps.md), section 3; its script is `/home/kgale/agent-bus-go/harness-320/data-sleeps/seeds.py`. The 20 vectors are listed in [heartbeats](../research/heartbeats.md), section 2.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP03 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T013 – Fix the reference

The reference commit R is the approved tip of WP02: today's harness plus recorder. Record in `reference.md`: R, its base on `main`, the old binaries' commits, Go version, machine. Work in scratch clones outside the repository. Check with `git diff` that product code (`internal/` without `contracttest` and `buildgate`, and `cmd/`) equals the base.

### T014 – List of vectors

Write `expect-batch.json`: the vectors that must batch and all active slice-1 vectors per system. Take the 20 from the study, then check them against the vectors on R by counting due beats per jump in the recording. Any vector over 1,000 beats that is not in the list, or the reverse, is a finding.

### T015 – Two reference runs

Record all of slice 1 twice on R, 8 processes, and compare the two. Fill `noise.json` only with rules that these runs prove (yours, in `internal/buildgate/harnessdiff/reference/`, like all files of this package). Report undecidable observations: in the 20 vectors each one is a stop. In others, list them.

### T016 – Fault script

Copy the script to `reference/faults.py` and keep only what is needed: `retain-live`, `retain-all`, `idle-count` and a new one, `beat-fails`: the existing 30-second beat reports a failure. It patches a scratch clone, never the checkout it is called from; make it refuse a path inside this repository. No fault may ever be committed as product code.

### T017 – Run the faults

For each fault: a clean control run, then the run with the fault over the 20 vectors, on R. Show that the fault really fired (a log line or marker written by the seed). `retain-live` must be caught in slice 5 by `ret-protected`, `ret-away-kept` and `ret-live-replay`: this is the positive control. Run the control **with and without recording**: the same faults must be caught. Table: fault, vector, caught or not, step, reason.

### T018 – Verdict

End `reference.md` with one of: go; go, but these vectors keep the replay, with reasons; stop. If a vector catches one of the faults today, it is named: WP06 keeps it on replay, and the orchestrator tells the project lead.

## Definition of done

- Two complete reference recordings and their comparison
- Every fault: control, proof that it fired, result per vector
- Positive control in slice 5 caught
- A clear verdict
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- The 30-second beat fires only in vectors that run longer than 30 s in real time. Report the real duration of each of the 20, slow machines included as a risk.
- Raw recordings stay outside the repository; only the report and small tables go in.

## For the reviewer

Repeat one fault and the positive control yourself. Check that 'not caught' never means 'did not fire'. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
