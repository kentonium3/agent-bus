---
work_package_id: WP03
title: Running-attach acceptance tests against the real server over test TLS
dependencies:
- WP02
requirement_refs:
- FR-005
- C-001
- NFR-002
- SC-001
- SC-002
planning_base_branch: fix/attach-pinned-read
merge_target_branch: fix/attach-pinned-read
branch_strategy: Planning artifacts for this mission were generated on fix/attach-pinned-read. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/attach-pinned-read unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-pinned-read-01M8QGPS
base_commit: 02690e0403d2cbedc6491ae5e93a531b44b23718
created_at: '2026-12-01T01:56:24.103435+00:00'
subtasks:
- T009
- T010
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/attach_acceptance_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/attach_acceptance_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Running-attach acceptance tests against the real server over test TLS

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Prove the running-attach behaviour end to end against the real server (lead condition 1): serve the wired handler over test TLS, drive `wake.Main` through MCP with an isolated real CLI, and observe pins, presentations, mint and readiness.

## Context

Read `kitty-specs/attach-pinned-read-01M8QGPS/plan.md` alignment 3 (acceptance) and the round-2 notes in `/home/kgale/agent-bus-work/da71c6be/p1fix/p62/postplan-r2.md` (per-case decisive base failures, fixture details). Helpers to reuse (read-only): `internal/api/wiring_test.go` (wired handler, fixture), `internal/api/run_test.go` (TLS helper), `internal/wake/attach.go` (`wake.Main` with MCP streams), `internal/wake/fakes_test.go` (isolated CLI configuration and the MCP handshake pattern). If a helper must change, STOP and report (it is outside this WP's files).

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch Strategy

Target `fix/attach-pinned-read`; workspace per the implement command. Never rebase. Implementation command (orchestrator): `spec-kitty agent action implement WP03 --agent codex --mission attach-pinned-read-01M8QGPS`

## Owned files

`internal/api/attach_acceptance_test.go` only.

### Subtask T009: Harness
Serve the wired real handler over test TLS; run `wake.Main` through MCP with an isolated real CLI home; record every HTTP request (attach reads vs the agent's own commands), every MCP notification, and readiness. Fixture: advance the clock between creating A and B; a test role with `observe`; acknowledgement with the single displayed nonce; require the server to accept `wake_readiness=ready` for the minted session.

### Subtask T010: Cases and revert evidence
(a) approval after demotion (B1); (b) requirement drop while attach waits pinned (repeated pinned reads with fresh keys across republication, not just the mint); (c) attach started before the slot loss: menu and offer displayed, offer accepted on the original id, original grant consumed, no new intent; (d) role selection hands the pin to B (attach requests `from_intent=B`); (e) restart with a stored intent and a nonempty stale project and role: first read pinned. Each case: no unpinned attach read once an intent id is known; presentations exactly once per (intent, digest). Revert evidence: run each case against the base server (main 7e40c52 `join.go`) and against the base wake (`supervisor.go` at the WP02 claim base), on a loopback-enabled run where each case reaches its assertion; each case fails on at least one revert.

## Definition of Done

T009-T010 done; `go test ./...` with loopback green; revert evidence table per case.

## Reviewer Guidance

These tests must observe the real attach process, not a request replay; a green run with either revert applied is a false green.
