---
work_package_id: WP08
title: Proof and receipt
dependencies:
- WP07
requirement_refs:
- FR-006
- NFR-001
- NFR-006
- SC-001
- SC-002
- SC-003
- SC-005
- SC-006
- C-007
- C-009
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
subtasks:
- T045
- T046
- T047
- T048
- T049
- T050
phase: Phase 3 - Switch over
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: scribe-sally
authoritative_surface: kitty-specs/harness-logical-time-01MAKR1A/research/receipt.md
create_intent:
- kitty-specs/harness-logical-time-01MAKR1A/research/receipt.md
execution_mode: planning_artifact
model: sonnet
owned_files:
- kitty-specs/harness-logical-time-01MAKR1A/research/receipt.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP08 – Proof and receipt

## ⚡ Do This First: Load Agent Profile

Load the profile `scribe-sally` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

File the proof in `research/receipt.md`: what was compared, on which commits and systems, what was found, and what was not shown. The orchestrator starts the hosted runs and supplies their links and data; you check and write.

**Models:** built by Sonnet, reviewed by Opus.

## Context

Contract: [comparison](../contracts/comparison.md), sections The reference and Runs. Gate result of WP03 in `internal/buildgate/harnessdiff/reference/reference.md`.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP08 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T045 – Commits

Record R, final commit, base on `main`, old binaries. Check product code between R and the final commit: only the tagged files, the empty pair and the reviewed lines in `internal/api/run.go`. Put those lines into the receipt.

### T046 – Comparison on three systems

From the orchestrator's hosted runs: per system the table of the tool, vectors that batched, observations, noise rules in use, undecidable ones, excluded vectors by name. Every one of the 20 must be there or be listed as excluded or kept on replay, with the reason.

### T047 – Faults

Heartbeat faults of WP06 and the four product faults of WP03, repeated with the batch over the 20 vectors on Linux. Same vector and step as with R. A fault that did not fire is an open point, not a pass.

### T048 – Times

Catch-up time before and after on Linux; hosted times per shard and system from three full runs, unrecorded; the longest shard. Compare with the limits in the spec. Say plainly which gain is measured and which is not.

### T049 – Isolation

Table of WP05: each item, release, `hostedintegration`, tagged, leak caught by which check.

### T050 – What was not shown

Empty clean-up passes are not visible. The plan changes after the second Codex round were not reviewed. Anything else that is missing. Then the list for the last review: test hook, those plan changes, admission list, lines in `run.go`.

## Definition of done

- Every success criterion has a link or a table, or is marked open
- No claim without a source
- Links to runs with commit and attempt
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- Numbers from cancelled or partly repeated runs. GitHub copies finished jobs into the next attempt.

## For the reviewer

Pick three claims and follow them to the raw data. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
