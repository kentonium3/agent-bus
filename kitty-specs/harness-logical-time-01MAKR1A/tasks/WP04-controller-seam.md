---
work_package_id: WP04
title: Controller side of the batch
dependencies:
- WP02
requirement_refs:
- FR-005
- FR-008
- FR-012
- FR-013
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-harness-logical-time-01MAKR1A
base_commit: c361df4c650c4fdcadd08b1937afdb8f8bda97f4
created_at: '2026-12-24T13:02:33.799513+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
- T024
- T025
phase: Phase 2 - Batch
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/clockwire/
create_intent:
- internal/api/catchup_contractclock.go
- internal/api/catchup_shipped.go
- internal/api/catchup_contractclock_test.go
- internal/storage/defersync_contractclock.go
- internal/storage/defersync_contractclock_test.go
- internal/contracttest/clockwire/catchup.go
- internal/contracttest/clockwire/catchup_test.go
execution_mode: code_change
model: opus
owned_files:
- internal/contracttest/clockwire/**
- internal/api/run.go
- internal/api/catchup_contractclock.go
- internal/api/catchup_shipped.go
- internal/api/catchup_contractclock_test.go
- internal/storage/defersync_contractclock.go
- internal/storage/defersync_contractclock_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP04 – Controller side of the batch

## ⚡ Do This First: Load Agent Profile

Load the profile `implementer-ivan` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Teach the test build of the controller to replay a list of heartbeats through its own handler, each at its own simulated time, and to flush the disk once at the end. The release build gets nothing.

**Models:** built by Opus, reviewed by Fable.

## Context

Contract: [catch-up](../contracts/catch-up.md), section Controller side, and [isolation](../contracts/isolation.md). Prototype for orientation only: `/home/kgale/agent-bus-go/harness-320/data-catchup/prototype.diff`. **Do not copy its shortcuts:** it adds a field to `api.Config`, sets `NoSync` without the writer lock, uses `httptest` in the controller, has no token, returns statuses only, and lets the clock jump back.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP04 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T019 – Process clock that never goes back

In `clockwire` add a clock that returns the later of the clock file and the last beat. Everything in the tagged controller uses it: `api.Config.Clock`, the sweeper and the poll clock. Red first against the prototype's behaviour: after a batch and before the harness moves the file, `Now()` must still be the last beat, not the time before the jump. Attach children and commands keep reading the file.

### T020 – Delayed flush

New file `internal/storage/defersync_contractclock.go`, tagged. Suggested shape: a method on `*Store` that runs a function with the flush switched off. Take the store's writer lock (`internal/storage/tx.go:18`) only to change bbolt's `NoSync`, and again to restore it and call `Sync`. **Never hold it while the function runs:** every beat needs it. Restore the former value, not `false`. Flush also after an error, a panic and a cancel. Return a failed flush.

Tests: writes inside are readable and flushed exactly once before it returns; a failing flush is reported; a clean-up write in between is flushed too; a normal write afterwards flushes again; a second call at the same time is refused.

### T021 – Pair of files in the api package

`catchup_contractclock.go` and `catchup_shipped.go` give `Config` an embedded unexported type. Tagged: it carries the wrapper that `clockwire` sets. Untagged: empty type, and a method that returns the handler unchanged. `run.go` calls that method **after** `newServer`, which looks at the original handler for its logger (`internal/api/server.go:32`). These few lines in `run.go` are the only change in untagged product code; WP08 checks them line by line. `clockwire` imports `api`, never the reverse (`internal/buildgate/gates_test.go:268`).

### T022 – Route: admission

`POST /_contract/catch-up`. Read the body to its end, at most 8 MiB. Token from `catchup-token`, compared in constant time. Without a valid token, or without the clock variable, pass the request on to the ordinary handler, which answers `not_found`. Admit one batch at a time. With the batch admitted, check the whole plan against the process clock before the first beat: 1 to 20,000 beats, times never going back, known actor, key exactly with `refresh`. A bad plan changes nothing and answers 400.

### T023 – Route: replay

For each beat set the clock, then call the ordinary handler with the request the harness sends today: compare field by field with `heartbeatRound` in `internal/contracttest/run/heartbeat.go:161-206` and `sendHTTP`. Keep the order of the plan. Write a small response writer of your own; it must notice a handler that returned without any answer (`internal/api/server.go:87`, after a cancel).

Per inner request: 30 seconds, at most 16 MiB, completed answer. Stop at the first failure: status 500 or higher, timeout, too large, no answer. No later request of this beat, no later beat. 4xx goes on, as today. Then flush, then answer with one result per request.

### T024 – Counting, logging and stopping

Every inner request is counted and logged once, exactly as over the network; the route itself never. Test it against the counters in controller status and the log. A stop request or shutdown during a batch ends it, flushes and answers with a failure. The capability marker `catchup` is written when the controller is ready to take a batch, next to `controller`.

### T025 – Test over real TLS

Start the tagged controller as the existing tests in `internal/api` do, and send a plan with two sessions and at least 1,000 beats. Compare records, log and counters with the same beats sent one by one. Seed: slow renewal, answer over 16 MiB, cancel, 500 followed by a write. Each must stop the plan at the right request.

## Definition of done

- All rules 1 to 8 of the contract have a test that was red
- Untagged build: only the call in `run.go` and the empty pair
- Same records, log lines and counters as single requests for the same beats
- No use of `httptest` outside tests
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- The writer lock around the whole batch would deadlock.
- A panic in a beat must not leave the store without flush for the rest of the run.
- `ReadTimeout` is no problem once the body is read to its end; do not add code for it.

## For the reviewer

Compare the inner request with the real one byte by byte. Walk through panic, cancel, failed flush and shutdown. Look for a clock reader that still uses the file directly. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
