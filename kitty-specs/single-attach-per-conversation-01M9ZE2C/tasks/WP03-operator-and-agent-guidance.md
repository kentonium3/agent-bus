---
work_package_id: WP03
title: Operator and agent guidance (IC-04)
dependencies:
- WP01
requirement_refs:
- FR-009
planning_base_branch: feat/single-attach-per-conversation
merge_target_branch: feat/single-attach-per-conversation
branch_strategy: Planning artifacts for this mission were generated on feat/single-attach-per-conversation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/single-attach-per-conversation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-single-attach-per-conversation-01M9ZE2C
base_commit: f10a6e6c84c6c6f1584ab6f9b4e0766ad48f385e
created_at: '2026-12-16T13:33:47.986352+00:00'
subtasks:
- T012
- T013
- T014
- T015
phase: Phase 3 - Guidance
history:
- at: '2026-12-16T12:54:57Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills/agent-bus/
create_intent:
- docs/operator/attach-conflicts.md
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- internal/install/skills/agent-bus/shared.md
- internal/install/skills/agent-bus/claude.md
- internal/install/skills/agent-bus/codex.md
- docs/operator/attach-conflicts.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – Operator and agent guidance

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Operators and agents know four things:
- what `conversation_held` means;
- where they will see it;
- what to do about it;
- the remaining gap: a duplicate with no listener can still run CLI commands as the conversation (agent-bus#227).

This comes from FR-009 and lead requirements (a) and (c) of 2026-12-16.

## Branch Strategy

- Planning/base branch: `feat/single-attach-per-conversation`. Final merge target: `feat/single-attach-per-conversation`, then a PR into `main`.
- Implement with: `spec-kitty agent action implement WP03 --agent claude --mission single-attach-per-conversation-01M9ZE2C`

## Subtasks

### T012 Measure provider visibility (do not assume)
- In a scratch directory (never a seat's directory, never a live bus), write a stub MCP server script that prints `agent-bus: conversation_held: conversation X is already held …` to stderr and exits 2 without reading stdin.
- Run Claude Code non-interactively with `--strict-mcp-config --mcp-config <stub json>` and a one-line prompt asking it to list its MCP servers. Record:
  - the status it reports for the stub;
  - whether the stderr line appears in `~/.cache/claude-cli-nodejs/<scratch-slug>/mcp-logs-<name>/`;
  - what `claude mcp list` shows.
- Also run a stub that sleeps 10 s before serving `initialize`, and record whether Claude still connects. Its log line reads `Starting connection with timeout of 30000ms` (post-plan F-3).
- Codex: if `codex mcp` has a comparable check, record what it shows. Otherwise write "not verified".
- Keep the transcripts in the WP evidence. Delete the scratch directory afterwards.

### T013 [P] Skill text
- `internal/install/skills/agent-bus/shared.md`, in "Launch and resume" or a short new subsection: one paragraph saying that a listener refuses `conversation_held` when another live session on the same machine already holds the conversation. That usually means a duplicated session, such as a fork or background copy. The fix is to close the duplicate session, or restart the seat. Never start a second session for the same conversation.
- Add the remaining-gap sentence. Then the provider-specific line from T012 in `claude.md` and `codex.md`: where the refusal shows.
- Keep the skill's voice and the lean posture. Respect any size or lint checks on skills (`internal/install` tests).

### T014 [P] Operator guidance
- If agent-bus PR #224 (`docs/deployment.md`) has merged to the mission's base, add a short "Duplicate sessions" section there.
- Otherwise create `docs/operator/attach-conflicts.md`, at most about 40 lines, covering:
  - the symptom (the provider shows the agent-bus server as failed, and the stderr line);
  - where to see it (from T012);
  - the cause (a duplicate session in the same client profile);
  - the remedy;
  - the restart precondition: the old session closed or shutting down, with a wait of up to 10 s;
  - scope: same machine and profile only;
  - the remaining gap, linked to #227.

### T015 Checks
- `go test ./internal/install/...` (skill bundle and rendering tests).
- Hygiene scan on the changed paths.
- Every new paragraph names `conversation_held` and the remedy.

## Definition of Done
- The provider behaviour is measured and recorded, not assumed.
- The skill and operator text say what the refusal means, where it shows, what to do, and the gap.

## Reviewer guidance
- The text is accurate against the T012 evidence.
- No claim exceeds what was measured.
