---
work_package_id: WP05
title: Isolation check
dependencies:
- WP04
requirement_refs:
- FR-012
- SC-006
planning_base_branch: feat/harness-logical-time
merge_target_branch: feat/harness-logical-time
branch_strategy: Planning artifacts for this mission were generated on feat/harness-logical-time. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/harness-logical-time unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-harness-logical-time-01MAKR1A
base_commit: dd5e566021c5ff09b1d410eaf9782fb2782a4c33
created_at: '2026-12-24T13:44:59.832984+00:00'
subtasks:
- T026
- T027
- T028
- T029
- T030
- T031
phase: Phase 2 - Batch
history:
- at: '2026-12-24T12:00:00Z'
  actor: claude
  action: Wrote the prompt
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/
create_intent:
- internal/buildgate/catchup_isolation_test.go
execution_mode: code_change
model: sonnet
owned_files:
- internal/buildgate/catchup_isolation_test.go
- internal/buildgate/gates_test.go
- internal/storage/bolt_nosync_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---

# Work Package Prompt: WP05 – Isolation check

## ⚡ Do This First: Load Agent Profile

Load the profile `implementer-ivan` with the `/spk-charter-profile-load` skill, role `implementer`, before you read anything else. If this package came back from review, read the review file named in the status first and answer each point.

## Objective

Prove on every PR that the release program contains neither the route nor the test hook. **Hard requirement of the project lead.** The same search must find each item in the test build, otherwise it proves nothing.

**Models:** built by Sonnet, reviewed by Opus.

## Context

Contract: [isolation](../contracts/isolation.md). Models in the code: `TestHostedIntegrationIsolation` and `checkBuiltEdges` in `internal/buildgate/gates_test.go`, `TestSyncHookCallers` in `internal/storage/bolt_nosync_test.go:71`.

## Rules for every package

- Read the [spec](../spec.md), the [plan](../plan.md), the [research decisions](../research.md) and the contract named below. Where a study in `research/` differs from them, the study is out of date.
- **Red first.** Write the test, see it fail for the stated reason, then the code. Keep the red output for the hand-over. A guard that is green from the start is shown red once against a mutant, in a scratch copy.
- **No sleep, wait or sweep changes. No frozen contract file changes** (`docs/design/*-contracts/**`). If you think one is needed, stop and report.
- Go: put `/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin` first in `PATH` and set `GOTOOLCHAIN=local`. Run suites and gates with `nice -n 19 env GOMAXPROCS=8`, at most 8 vector processes at once on this machine.
- Before hand-over: `gofmt -l`, `go vet ./...`, `go build ./...`, `go test ./...`, `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire ./internal/storage`, `GOOS=windows go vet` and `GOOS=darwin go vet` of the changed packages, `go run ./cmd/hygiene`. Report exit codes and every package line, never cut output. No failure counts as "known".
- Never print a credential. Never touch a live agent-bus installation, a systemd unit or a scheduled task. Do not push, open PRs or merge: the orchestrator does that.
- Simple text: comments and messages in short, plain sentences.

## Branch strategy

Planning base and merge target are both `feat/harness-logical-time`. Work only in the worktree that Spec Kitty assigns from `lanes.json`. Claim command: `spec-kitty agent action implement WP05 --agent claude --mission harness-logical-time-01MAKR1A`.

## Subtasks

### T026 – One list of items

A table in the test: item, kind (file, text in the program, symbol, behaviour), where it lives. Take the items from WP04: route path, `catchup` marker name, token file name, the hook's symbol, the wrapper, each tagged file. All checks below run over this one table, for the release build and for the tagged build.

### T027 – Files and imports

With `go list -deps -json`: no tag and `hostedintegration` alone select none of the tagged files and do not link `clockwire`; `contractclock` selects all. Extend the existing edge check only if WP04 needs it, and no wider than that.

### T028 – Content of the program

Build `./cmd/agent-bus` three ways: no tag, `hostedintegration`, `contractclock`. Search the bytes for the texts and `go tool nm` for the symbols. Zero hits in the first two, at least one hit per item in the third. Names must be long enough to be unique; if one is not, change it in WP04's file as a noted out-of-map edit.

### T029 – Behaviour

Start each program with the clock variable set, a prepared clock directory and a **valid** token. The tagged one accepts a valid plan and writes its marker. The other two answer like any unknown path and write nothing. Use the existing helpers for a temporary controller; never a live one.

### T030 – Callers of the hook

A test lists the only files in the module that may name the delayed-flush hook, in the style of `TestSyncHookCallers`. Keep that test as strict as it is.

### T031 – Show each check red

For each item make a scratch copy that **compiles** and leaks it, for example with the two tags of a pair exchanged. The named check must fail, not the compiler. Save the output as a table for the hand-over; WP08 files it.

## Definition of done

- Release and `hostedintegration` builds: nothing found; tagged build: everything found
- Behaviour checked with a valid token
- A compiling leak for every item is caught by the named check
- Added time under 60 s per system
- All checks from the rules above, with exit codes, in the hand-over

## Risks

- A search for a text that does not exist anywhere passes forever. The tagged build is the control.
- Windows needs `.exe` and its own owner-only directory rights.

## For the reviewer

Leak one item yourself in a way the author did not list. A finding blocks only if it is likely in normal use, loses a check, leaks something into the release program or breaks a hard requirement. At most two rounds; then the project lead decides.
