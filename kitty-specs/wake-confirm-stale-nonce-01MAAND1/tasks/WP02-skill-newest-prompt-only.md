---
work_package_id: WP02
title: 'Skill guidance: answer only the newest prompt (IC-03)'
dependencies: []
requirement_refs:
- FR-008
- FR-009
- C-003
planning_base_branch: feat/wake-confirm-stale-nonce
merge_target_branch: feat/wake-confirm-stale-nonce
branch_strategy: Planning artifacts for this mission were generated on feat/wake-confirm-stale-nonce. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/wake-confirm-stale-nonce unless the human explicitly redirects the landing branch.
subtasks:
- T008
- T009
- T010
phase: Phase 1 - Guidance
history:
- at: '2026-12-20T22:10:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills/agent-bus/
create_intent: []
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- internal/install/skills/agent-bus/claude.md
- internal/cli/agent_instructions_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Skill guidance: answer only the newest prompt

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

agent-bus#197 asked for a skill rule for "Confirm this wake channel" prompts. The rule proposed there (one attach per prompt, each with its own nonce) fed the agent-bus#192 loop. The safer rule, which recovered the affected seats on 2026-12-20, is: answer only the newest prompt, at once, skip older ones; allow time for reporting, then check wake status for a new ready observation; answer the newest prompt again only if none appears (FR-008, FR-009).

## Branch Strategy

- Planning/base branch: `feat/wake-confirm-stale-nonce`. Final merge target: `feat/wake-confirm-stale-nonce`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`.
- Implement with: `spec-kitty agent action implement WP02 --agent claude --mission wake-confirm-stale-nonce-01MAAND1`

## Posture (lean-delivery@1, quoted verbatim)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

---

## Subtask T008 — Skill paragraph

**Steps**:
1. In `internal/install/skills/agent-bus/claude.md`, under `## Claude: attach channel`, add one prose paragraph after the existing fenced `wake status` block and before the `conversation_held` paragraph.
2. Match the file's register: short imperative sentences, no bullets, no new fenced command, no example nonce. Suggested text (adjust wording to fit, keep the meaning):
   > When the channel asks you to confirm it ("Confirm this wake channel by running: …"), answer only the newest such prompt, at once, using the command it gives. Skip older prompts; answering them does nothing. Allow a few seconds for reporting, then check wake status for a new ready observation. If none appears, answer the newest prompt again.
3. Do not edit `shared.md` or `codex.md` (Codex has no channel prompts).

---

## Subtask T009 — Rendered-rule assertion

**Purpose**: `TestAgentInstructionCommandsParse` passes with or without the paragraph, so it does not guard FR-008.

**Steps**:
1. Check `internal/install` and `internal/cli` for any golden, digest or rendered-bytes pin of the Claude skill (`grep -rn "claude.md\|skills/agent-bus" --include='*.go' internal`). If one exists, regenerate it with its documented flag and include it in this WP (record a one-line rationale for the out-of-map file).
2. Add one small test (in `internal/cli/agent_instructions_test.go`, next to the parse test) that reads `../install/skills/agent-bus/claude.md` and asserts it contains the newest-prompt rule (for example the phrases "only the newest" and "wake status"). One-line risk comment: the skill rule that prevents the agent-bus#192 loop must not be dropped silently.

---

## Subtask T010 — Verification

1. `go test ./internal/cli/ -run 'TestAgentInstruction' -count=1`.
2. `go test ./internal/install/... -count=1`.
3. `gofmt -l internal/`.

## Definition of Done

- One paragraph added, in the file's style; rendered-rule assertion present and passing; any skill pin updated.
- Installing the updated skill on machines is not part of this WP (live host step, operator).

## Reviewer guidance

Check that the paragraph matches the plan's rule (newest only, at once, wait, check for a new ready observation, re-answer newest only if none), that it adds no command a seat could misuse, and that the new assertion would fail if the paragraph were removed.
