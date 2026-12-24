---
work_package_id: WP02
title: Comparison tool
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-harness-logical-time-01MAKR1A
base_commit: 89384bac4ef3f52b6768509f3f1b7525b0f61041
created_at: '2026-12-24T12:10:36.611773+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
- T012
phase: Phase 1 - Proof before change
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/harnessdiff/
create_intent:
- internal/buildgate/harnessdiff/main.go
- internal/buildgate/harnessdiff/compare.go
- internal/buildgate/harnessdiff/compare_test.go
- internal/buildgate/harnessdiff/README.md
execution_mode: code_change
model: opus
owned_files:
- internal/buildgate/harnessdiff/main.go
- internal/buildgate/harnessdiff/compare.go
- internal/buildgate/harnessdiff/compare_test.go
- internal/buildgate/harnessdiff/README.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP02 – Comparison tool

## ⚡ Do This First: Load Agent Profile

Load the profile `implementer-ivan` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Compare two reference recordings and one candidate, and say for every single observation whether it is equal. The tool must be hard to satisfy: missing evidence, unused noise rules and differences that only the candidate shows all fail.

**Models:** built by Opus, reviewed by Fable.

## Context

Contract: [comparison](../contracts/comparison.md), section Comparing; classes in the [data model](../data-model.md). The existing `internal/buildgate/civerify/shards.go` shows the house style for strict JSON reading. The tool is a development program: standard library only, and no import of product packages.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP02 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T007 – Red tests with hand-made recordings

Build small recordings in the test: two references and a candidate. First the pairs that must fail, each alone: one log line missing; one beat 1 s late; a step missing; a nested step missing; a dump missing; a duplicate vector; an empty file; two credentials exchanged; a record under another actor's receipt; one counter in `counters.carry.json` one higher; two alerts with different class exchanged; another failure reason at the same step. Then the pairs that must pass: identical; random IDs with the same structure; two alerts that tie in class, rule and time, exchanged.

### T008 – Inventory first

Before any value is compared: same vectors, same steps with pointers, same controller starts, same dumps, same number of jumps and waits. Missing, double and empty evidence is an error with the position. `--expect FILE` gives the list of vectors that must be there and the list that must batch, both written by a person, not taken from the recording.

### T009 – Noise per observation

A difference between the two references makes **that observation** noisy, never the vector. It needs a rule in the file given by `--noise` (WP03 creates it as `reference/noise.json`; tests use their own) with field, reason and the vector that shows it; without a rule the result is `undecidable`. A rule that never matches fails the run. A rule that would only explain a difference between candidate and references fails. In a vector that batches, no difference in deletions, counters, log lines or status answers is excused.

### T010 – Order

Compare log lines and records in order. The only exception: alerts of one commit that tie in class, rule and time. Compare those as a set with multiplicity, and keep all references to them consistent. `internal/manager/publish_test.go:463` shows the order the product promises.

### T011 – Paths

For vectors on the batch list the candidate must show at least one batch, and none for all others. For the others also check: replay only, and every wait asked for the same time as in the references. Slept time is real time and not compared; asked time is.

### T012 – Report and exit code

Print a table: vector, number of observations, equal, undecidable, different, batches, first difference with position and both values. Exit 0 only as the contract says. The report must be free of credentials, because it is the only part that may be uploaded. Describe use and noise rules in a short README.

## Definition of done

- Every failing pair above fails with the right position
- Every passing pair passes
- A test proves that removing any single check lets one pair through
- Exit codes: 0 equal, 1 different or undecidable, 2 wrong use
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- A tolerant tool makes the whole mission worthless. When in doubt, fail.
- A reason text can contain times or paths. Compare it after the same naming, never drop it.

## For the reviewer

Try to get a real difference past the tool. For each noise rule ask what else it would hide. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
