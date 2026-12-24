---
work_package_id: WP01
title: Recorder
dependencies: []
requirement_refs:
- FR-001
- C-003
- C-004
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-harness-logical-time-01MAKR1A
base_commit: a68f048c5fad9c4c763059e2dcac52c9defb22f2
created_at: '2026-12-24T10:28:53.534542+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Proof before change
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/record.go
- internal/contracttest/run/record_test.go
- internal/buildgate/vectorgate/record_test.go
execution_mode: code_change
model: opus
owned_files:
- internal/contracttest/run/record.go
- internal/contracttest/run/record_test.go
- internal/contracttest/run/run.go
- internal/contracttest/run/server.go
- internal/buildgate/vectorgate/main.go
- internal/buildgate/vectorgate/record_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP01 – Recorder

## ⚡ Do This First: Load Agent Profile

Load the profile `implementer-ivan` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Write down everything a vector run shows, without changing the run. Two such recordings are the input of the comparison in WP02. This package changes **no behaviour**: with recording off, not one request, wait or file differs; with recording on, only the files in the recording directory are new.

**Models:** built by Opus, reviewed by Fable.

## Context

Contract: [comparison](../contracts/comparison.md), section Recording, and [data model](../data-model.md), section Recording of one vector. The prototype's dump code shows where records can be read: see `research/heartbeats.md`, section 5. Store access exists already in `internal/contracttest/run/storeseam.go` and `storeseam_bbolt.go`; use it, do not open bbolt a second way.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP01 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T001 – Red tests for the recording

Start in `record_test.go` with a self-test package from `testdata` that has a server double. Expect these parts for one vector, as one JSON document per line or per file:

- outcome, failing step and reason;
- each step with its JSON pointer (fixture steps and nested steps too), the request after substitution, the full answer with status, headers and body, or exit code and both outputs of a command;
- what an assertion used beyond the answer: elapsed time, killed process, closed output;
- each controller start with its complete log;
- the store and `counters.carry.json` at each controller stop and at the end;
- each clock jump: start, target, number of beats, path taken (`replay`), reason;
- each wait: asked and slept time.

The first test fails because `Options` has no recorder.

### T002 – Recorder type and hooks

Add one small interface or struct in `record.go` and call it from the places that already know the facts: `runSteps` and `runStep` (steps), `stopServerLocked` (log and store, **after** the process has ended and before the next start), `advance` and `waitLogical` (jumps and waits), the end of `runVector`. A nil recorder must cost one comparison. `timing.go` belongs to WP06; the few lines you need there are an allowed out-of-map edit, note them in the hand-over.

The controller may be stopped by a step, a restart, a failure or the teardown. Test all four. Reading the store must never hold the lock when the next controller starts.

### T003 – Names for random values

Nothing secret is written. Before writing, replace each credential by a typed name bound to the fixture's actor, for example `bearer:lead`. Session IDs, message IDs, nonces and retry keys get `kind:number` in order of first appearance in the steps. **One value, one name; two values never share a name.** Check relationships before the replacement: a receipt whose key derives from scope and retry key is written as such, see `internal/storage/retry.go:29`. A deterministic hash stays as it is. An unknown random-looking value stays visible and is reported, so that WP02 can treat it openly.

Times are written as milliseconds since the vector's clock began.

### T004 – Say what is missing

An empty clean-up pass writes nothing and logs nothing. The product shows it only in controller status. Do not add a hook for it. The recording contains the fields `not_recorded` with exactly this gap, so that nobody reads silence as proof.

### T005 – Gate flags

In `vectorgate/main.go` add `--record DIR` and `--only ID[,ID…]`. The directory must not exist or must be empty; create it owner-only (`platform.CreateOwnerOnlyDir`). **`--only` works only together with `--record`,** and the gate then prints `recording run: not a gate result`. Otherwise somebody could narrow a gate by accident. An unknown ID is an error. Neither flag may be combined with `--result-file`.

### T006 – Show that recording changes nothing

Run slice 1 with and without `--record` for these vectors and compare outcome and step results: `lx-restart-floor`, `work-assignee-gone`, `lx-wake-stale`, `attach-readiness-timing`, `cli-restart-in-flight`. Then run the whole slice once with recording. All active vectors must pass. Report time and size of the recording.

## Definition of done

- Recording off: no difference in requests, waits or files
- Recording on: every part of the data model is there, for a passing and a failing vector
- No credential in any recording: a test searches for the raw values
- Slice 1 passes with recording
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- Reading the store while a controller still holds the lock. Hook in only after the process has ended.
- A step inside an inline schedule has its own pointer. Losing it would hide a missing assertion.

## For the reviewer

Look for evidence that could be lost silently: nested steps, a second controller start, the store after a failure. Check that two different values can never get the same name. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
