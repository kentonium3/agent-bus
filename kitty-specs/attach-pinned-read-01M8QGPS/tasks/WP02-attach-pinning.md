---
work_package_id: WP02
title: Attach pins every read, adopts the server's newest intent, reconciles concurrent mints
dependencies:
- WP01
requirement_refs:
- FR-003
- FR-004
- NFR-001
- NFR-003
planning_base_branch: fix/attach-pinned-read
merge_target_branch: fix/attach-pinned-read
branch_strategy: Planning artifacts for this mission were generated on fix/attach-pinned-read. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/attach-pinned-read unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-pinned-read-01M8QGPS
base_commit: 13ca8b815d220dbaaae8e7811858fec001c13192
created_at: '2026-12-01T01:39:52.652036+00:00'
subtasks:
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/wake/pin_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- internal/wake/fakes_test.go
- internal/wake/pin_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/bearers.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Attach pins every read, adopts the server's newest intent, reconciles concurrent mints

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make attach pin every read once an intent id is known, adopt the newer intent the server names (by exact local candidate), pin at startup, and reconcile concurrent mints, per plan alignment 2.

## Context

Read `kitty-specs/attach-pinned-read-01M8QGPS/{spec.md,plan.md}` (alignment 2 in full, including the round-2 B2 rule: the server's newest intent is authoritative) and both review reports in `/home/kgale/agent-bus-work/da71c6be/p1fix/p62/`. Background on why client-only guards failed: `/home/kgale/agent-bus-work/da71c6be/p1fix/s2/focused-review.md`. Gates: move the `cli` row 4,200 → 4,250 and the `membership` row 3,200 → 3,250 in `internal/buildgate/gates_test.go` with the lead's reason "lead recalibration 2026-12-01; #62 estimate after review: cli 4,163-4,183, membership 3,175-3,190". Report measured cli, wake and membership.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch Strategy

Target `fix/attach-pinned-read`; workspace per the implement command. Never rebase. Implementation command (orchestrator): `spec-kitty agent action implement WP02 --agent codex --mission attach-pinned-read-01M8QGPS`

## Owned files

Only frontmatter `owned_files`. Anything else: STOP and report first.

### Subtask T005: Always pinned once an intent is known
Alignment 2 bullets 1, 3 and 4: `pollJoin(id)` with a fresh key per heartbeat; `AttachJoin(scope)` only with no known intent, re-checking local intent and session before each fresh retry; startup pins the stored intent even with a nonempty stale project and role; presentation once per (intent id, digest) with the nonce kept; cadences; the frozen one-time fresh join after a startup-confirmed cancellation kept; stored session precedence and continuity unchanged; remove the S2 `menuReply` scoped re-entry.

### Subtask T006: Adopt the server's newest intent (B2)
Alignment 2 bullet 2: a CLI helper (in `secrets.go`/`bearers.go`) looks up an exact local candidate by conversation, intent id and predecessor; when a pinned read of A names a newer B, wake adopts B once B's candidate exists and never re-pins an older id; until then it keeps polling A pinned. Restart self-corrects via the server's answer. Retire a verified superseded candidate per surfaces ~1318, keeping candidates referenced by unresolved attempts.

### Subtask T007: Concurrent mint
Alignment 2 bullet 5: on `state_conflict`, `forbidden/base`, or `choice_required` with a `joined` intent view and no session, reconcile against the durable local session (bounded local re-reads), keep the displayed nonce, keep local mint detection independent of the network heartbeat.

### Subtask T008: Tests and gate rows
- `internal/wake/pin_test.go` (+ restated `supervisor_test.go`): fakes mirror the real server for every state used (pinned read of an own-newest waiting intent returns the WP01 result; other pins return today's answers). A recorder distinguishes attach reads from the agent's own role-selection command and fails on any unpinned attach read once an intent id is known.
- Cases: approval after demotion; requirement drop (repeated pinned reads with fresh keys); slot loss then offer on the original id; the two-poll role-selection test ending pinned to B with B's hash; the ordering test (selection response held after the server commits B, an A poll sees B first, every later read stays on B, including after restart with the older entry present); restart with a nonempty stale scope (first read pinned); the three concurrent-mint outcomes keep the nonce.
- `internal/cli/secrets_test.go`: the exact-candidate lookup.
- Revert-test each case against the base `supervisor.go`.
- Gate rows as above.

## Definition of Done

T005-T008 done; `go test ./...` with loopback, vet 3 OS, gofmt, hygiene; sizes measured; revert evidence listed.

## Reviewer Guidance

No unpinned attach read once an intent id is known (the recorder proves it); B is never abandoned for A; nonces are not churned by races.
