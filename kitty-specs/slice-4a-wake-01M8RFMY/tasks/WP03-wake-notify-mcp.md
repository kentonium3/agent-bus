---
work_package_id: WP03
title: 'wake: notify gating with last-known preferences, MCP tools (advertised, listed, called; enrollment-only acknowledge rules; bound replay), cli ToolRequest, readiness wakes_for; activate notify vectors and the runnable-id assertion'
dependencies:
- WP02
requirement_refs:
- FR-005
- FR-007
- FR-008
- C-001
- C-003
planning_base_branch: feat/slice-4a-wake
merge_target_branch: feat/slice-4a-wake
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4a-wake. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4a-wake unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4a-wake-01M8RFMY
base_commit: 8580dc6b97915cab19ce50600d401a9ff48afae0
created_at: '2026-12-01T11:32:08.848794+00:00'
subtasks:
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/notify.go
- internal/wake/notify_test.go
- internal/cli/tools.go
- internal/cli/tools_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/wake/mcp.go
- internal/wake/mcp_test.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/notify.go
- internal/wake/notify_test.go
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/confirm.go
- internal/wake/confirm_test.go
- internal/cli/client.go
- internal/cli/tools.go
- internal/cli/tools_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - wake: notify gating with last-known preferences, MCP tools (advertised, listed, called; enrollment-only acknowledge rules; bound replay), cli ToolRequest, readiness wakes_for; activate notify vectors and the runnable-id assertion

## ⚡ Do This First: Load Agent Profile

Use `/spk-charter-profile-load` to load profile `implementer-ivan` (role `implementer`, agent/tool `codex`).

## Objective

Implement wake's notify gating and the MCP tools.

### T009: Notify gating

- Fetch own preferences once per candidate batch, using the last-known preferences per R4.
- Keep `to` and kind for each candidate. An explicit self address wins. Group question, request and blocker always notify; group progress only when opted in, in both directions.
- Mark only emitted ids. A suppressed-only batch waits.
- Tests per the B4 fold: completed decisions, a forced failure with cache, no cache with recovery, bounded counts, one log per episode.

### T010: MCP surface

- `initialize` advertises `tools`.
- `tools/list` publishes the descriptors and schemas.
- `tools/call` dispatches through the CLI invocation path (`cli.ToolRequest` in `internal/cli/tools.go`), so requests are byte-identical. Test this on real traffic: a GET, an uncertain write and its replay, and a refused grant.
- `isError` is set when the envelope status is not `ok`.

### T011: Acknowledge and replay rules

- `governance_acknowledge` is for enrollment only, with the caller-supplied `channel_nonce` and the current presentation. The presentation is armed only on successful output, and in-flight or post-success duplicates are refused locally.
- No `attempt` argument; an uncertain outcome returns the CLI `--attempt` command.
- Other tools' replays are bound to tool, conversation and membership under the attempt lock.
- Zero-write negatives: wrong tool, another channel, a stale digest, no or wrong nonce, and continuity (CLI-only).
- Genuine-journal replay controls.

### T012: Readiness and activation

- Attach prints `wakes_for` once on stderr at readiness, from an own-status read. Test it on a quiet, confirmed attach with non-default preferences.
- Flip the notify vector ids (post first).
- Add the final runnable-id set and OS-exclusion assertion (post first, if it lives in a WP01 file).

## Context

Read `kitty-specs/slice-4a-wake-01M8RFMY/{spec.md,plan.md}`. **The two "Post-plan review ... fold" sections at the end of plan.md are ruled and supersede everything above them**: D-1 (B), R1–R4, the continuity limit, the staged gates and the revised WPs. Also read the review reports: `/home/kgale/agent-bus-work/da71c6be/p1fix/s4a/postplan-r1.md` and `postplan-r2.md`. The rulings log is `/home/kgale/agent-bus-work/da71c6be/s2-rulings.md` (the "SLICE 4", "4a" and "4a POST-PLAN" sections).

The base is main fa4bdf7d (includes #73). The freeze row is **D43**, and its pins are regenerated with `-update-freeze-rows`.

Gates set in WP01's D43:
- membership 3,550;
- cli 4,450, shared with 6a;
- contract 1,200, shared;
- status 1,700.

If 6a has already merged the shared rows, keep them.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch strategy

The target is `feat/slice-4a-wake`. The implement command prints the workspace. Never rebase.

## Owned files

Only the frontmatter `owned_files`. The orchestrator must post any out-of-map file to the lead before it is edited, for example a vector's `ci` flag in another WP's file. STOP and report first.

## Gates (per WP)

- `go test -count=1 ./...` with loopback.
- vet on linux, darwin and windows; gofmt and hygiene.
- `contract-test validate` for slices 1, 4a and 5, plus slice 4 with `--deferred`.
- The managed vectorgates as staged: slices 1 and 5 always; 4a from WP02 on.
- `--secondary-bin`, built from FORMAT2_PIN.
- TestSizeGate.
- Revert evidence: each new test fails with its product change reverted.
