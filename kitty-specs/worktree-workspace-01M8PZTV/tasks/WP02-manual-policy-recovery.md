---
work_package_id: WP02
title: Manual recovery after a policy change (standing-only acknowledgement, attach exit)
dependencies:
- WP01
requirement_refs:
- FR-006
- FR-006a
- FR-007
- NFR-002
- NFR-003
- C-002
- C-005
- SC-002
planning_base_branch: fix/worktree-workspace
merge_target_branch: fix/worktree-workspace
branch_strategy: Planning artifacts for this mission were generated on fix/worktree-workspace. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/worktree-workspace unless the human explicitly redirects the landing branch.
subtasks:
- T005
- T006
- T007
- T008
- T009
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/cli/continuity_ack_test.go
- internal/wake/policy_wait_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/attempts.go
- internal/cli/recovery.go
- internal/cli/secrets.go
- internal/cli/attempts_test.go
- internal/cli/recovery_test.go
- internal/cli/secrets_test.go
- internal/cli/continuity_ack_test.go
- internal/wake/supervisor.go
- internal/wake/attach.go
- internal/wake/supervisor_test.go
- internal/wake/fakes_test.go
- internal/wake/policy_wait_test.go
- docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Manual recovery after a policy change (standing-only acknowledgement, attach exit)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

When a project's policy changes while a session is gone, make the manual recovery work end to end: attach recognizes the waiting continuity reply, settles it, and exits with the exact acknowledge command; the acknowledgement's standing-only answer is a success (with replay after a lost reply); restarting attach completes continuity. Automatic resume is out of scope (#51).

## Context

Read `kitty-specs/worktree-workspace-01M8PZTV/spec.md` (User Story 2, FR-006, FR-006a, FR-007) and `plan.md` "Engineering Alignment" item 4 in full, plus the post-plan round-2 disposition. The Codex review reports behind it are at `/home/kgale/agent-bus-work/da71c6be/p1fix/29-postplan-codex.md` and `29-postplan-r2-codex.md` (read both: they contain the exact file:line trace of the continuity, acknowledgement and retry paths). These are ruled; do not redesign. If the code contradicts the plan in a way that forces a different design, STOP and report.

Server facts (internal/membership): a continuity intent carries a non-null `Session`; `governance.acknowledge` for it requires the intent's agent, the presented and current digest, a matching gone session within its retirement deadline, and answers with project standing only (`scope="project"`, `state="current"`, digest, `acknowledged_at`). The follow-up continuity join with the old session bearer and the same prospective hash rotates the bearer and returns the original session id.

`internal/cli/join.go` is WP01's file. If WP02 needs a change there (for example the continuity early return near line 163), that is a sanctioned out-of-map edit ONLY after the orchestrator posts it on the bus: STOP and report the exact change first.

Size: cli is gated at 4,100 after WP01; the lead's threshold for the mission total is 4,060. Report the measured number; if it would exceed 4,060, STOP and report before squeezing. wake is 943 of 1,900. No golf.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go`.

## Branch Strategy

- Planning base and merge target: `fix/worktree-workspace`; lane per `lanes.json` (after WP01). Never move the mission branch by hand; never rebase.
- Implementation command (orchestrator): `spec-kitty agent action implement WP02 --agent codex --mission worktree-workspace-01M8PZTV`

## Owned files

Only frontmatter `owned_files` (plus `join.go` only as described above). Anything else: STOP and report first.

### Subtask T005: Recognize and settle the waiting continuity reply (CLI)

Plan alignment 4, first bullet: an attach-replay allowance (separate from `run.continuity`) for an `ok` join with `awaiting_acknowledgement`, a null session, a valid intent id and policy digest, and project and role matching the predecessor; return it with no promoted session; keep the attempt and key while delivery is uncertain; once verified, persist the intent id and scope on the pending candidate (keep its bearer and `ReplacesSession`, keep the old session entry) and settle the join journal. Non-attach rotation recovery stays strict.

### Subtask T006: Supervisor exit at both entry points (wake)

Plan alignment 4, second bullet: before the startup rebind/refresh after `AttachRecover`, and before the expiry path decodes `Session.ID` after `AttachRejoin`, a waiting reply prints the policy-change message and `agent-bus governance acknowledge --conversation C --intent J --digest D` (validated values) and takes the terminal exit-2 path. A restarted live attach still requests fresh channel confirmation.

### Subtask T007: Standing-only acknowledgement with replay (CLI)

Plan alignment 4, third bullet: identify the continuity case by matching the request's conversation and intent to the pending candidate whose `ReplacesSession` names the stored predecessor (project and role match); record that evidence under the acknowledgement attempt BEFORE sending; accept the standing receipt (`scope="project"`, `state="current"`, the recorded digest, `acknowledged_at`) as success; publish any retained channel nonce, then settle the acknowledgement journal and its temporary copy; keep the original candidate and predecessor while rotation is pending; a late replay leaves a promoted session intact; the lost-reply retry is `governance acknowledge --attempt A`.

### Subtask T008: CLI schema

`docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json`: add the standing alternative (match the HTTP schema's standing shape) alongside mint and discard. `go run ./cmd/contract-test validate docs/design/slice-1-contracts` passes, and the T009 tests validate captured `--json` output against this schema.

### Subtask T009: Real-receipt tests

Plan alignment 4, last bullet, in `internal/cli/continuity_ack_test.go` and `internal/wake/policy_wait_test.go` (new) plus restated cases in the owned test files. Use the real retry handler or a test server keeping immutable receipts per key (NOT the existing fake that mints on acknowledgement and accepts any refresh bearer):
- a delivered wait on expiry, and a lost waiting-join reply recovered at startup: attach exits (bounded assertion) with the exact command;
- run the actually displayed command: success with the standing answer, no `outcome_unknown`;
- a dropped committed acknowledgement reply: one uncertain result, then the same standing and timestamp with `replayed: true` via `--attempt A`; also replay after an intervening rotation;
- restart attach: the old, base, old bearer sequence across join, acknowledgement and follow-up join; a different key on the final join; the same candidate hash; a live refresh authenticated by that candidate for the original session id;
- negative: the same waiting reply in non-attach rotation recovery stays strict;
- each positive test fails on the base code (the reviewer revert-tests).

## Definition of Done

- T005-T009 recorded done via `spec-kitty agent tasks mark-status`.
- `go test ./...` green (loopback tests run by the orchestrator), vet on 3 OSes, gofmt, hygiene, contract validate, both managed vectorgates zero gaps.
- cli measured; mission total ≤ 4,060 or reported.

## Risks

- Settling the wrong journal: a settled waiting join must never be replayed as the next poll.
- Replay after promotion: a late acknowledgement replay must not demote a promoted session.

## Reviewer Guidance

- Revert-test each positive test against the base files.
- Verify no `outcome_unknown` after a server commit in the delivered path; `outcome_unknown` only for a genuinely lost reply, followed by a successful `--attempt` replay.
