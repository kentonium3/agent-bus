---
work_package_id: WP04
title: The wake menu shows everything the command line shows (IC-03, wake channel)
dependencies:
- WP03
requirement_refs:
- FR-010
- FR-011
- FR-006
- SC-005
- NFR-003
planning_base_branch: feat/d6-foundations
merge_target_branch: feat/d6-foundations
branch_strategy: Planning artifacts for this mission were generated on feat/d6-foundations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/d6-foundations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-d6-foundations-01MAD2JM
base_commit: 74249f1e82bd2bd14a3fb380d717c9a570ec8384
created_at: '2026-12-22T08:10:02.915137+00:00'
subtasks:
- T020
- T021
- T022
- T023
phase: Phase 4 - Wake menu
history:
- at: '2026-12-21T20:33:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 - The wake menu shows everything the command line shows (IC-03, wake channel)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`, model `gpt-6.2-astra`, reasoning effort `high`

---

## Review Feedback

Check `spec-kitty agent tasks status` for a `review_ref` on this work package. Address every item before finishing, and record what changed with `spec-kitty agent tasks add-history WP04 --note "..."`.

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objective

A seat joining through its wake channel sees numbers, labels, approvers, commands and full-role reasons, and is notified again only when its choices change.

Done when:

- [ ] Every menu state shows all its choices, including those with no command.
- [ ] The approval state is shown once, with the operator's command.
- [ ] A change in holder count alone sends nothing.

## Context & Constraints

- Read `spec.md`, `plan.md`, `research.md`, `data-model.md` and `contracts/contract-deltas.md` in `kitty-specs/d6-foundations-01MAD2JM/` first. Where they differ from this prompt, stop and report it.
- AD-10 governs this WP.
- `joinMenu` prints bare commands and skips choices without one (`internal/wake/supervisor.go:577-592`).
- The approval state sends nothing today (`supervisor.go:523`).
- `isJoinMenu` decides both the polling interval and when the comparison state is cleared (`supervisor.go:448`, `:491`, `:532`). Keep the approval polling interval as it is (R2-9).
- Compare with the raw `session join` reply, not with `enroll advance`, which shows only operator commands at approval and workspace.
- Line numbers were read before `main` was last merged. Find the named function if a line has moved.
- Go 1.27.4 and the standard library only. No compatibility layer, no new dependency.
- **Out-of-map rule:** stay inside `owned_files`. If a shared file must change (for example `contract-tests.md`, `frozen-vector-ids.txt`, the gate exceptions, the MCP mirror, or an existing test that pins old behaviour), make the smallest edit and record one line of reason with `spec-kitty agent tasks add-history`.
- Use throwaway bus roots. Never read or change a live bus, its credentials or its configuration. Never print a credential.
- Do not push, open a pull request or edit files under `kitty-specs/`.

## Branch Strategy

- Planning base and merge target: `feat/d6-foundations`.
- Work in the workspace that the implement command gives you. Do not choose a base branch or create another worktree.

```bash
spec-kitty agent action implement WP04 --agent codex --mission d6-foundations-01MAD2JM
```

## Subtasks & Detailed Guidance

### Subtask T020 - Render the complete menu

**Purpose**: FR-010.

**Steps**

1. Decode number, label, approver and command for each choice, and `full_roles`.
2. Print `<number>. <label> (<approver>)`, then the command on the next line if there is one. Print each full role's message, command and approver after the choices.
3. Name the offered project and role in the title of an offer.
4. Treat a missing `full_roles` list as empty.

**Validation**

- [ ] A workspace menu marks its first choice for the operator and the others for the agent.

### Subtask T021 - Show the approval state

**Purpose**: R2-9 and review B7.

**Steps**

1. Send the approval choices once each time the join enters that state.
2. Leave the acknowledgement notification, with its digest and nonce, unchanged.

**Validation**

- [ ] Several approval polls send one notification.
- [ ] The approval polling interval is unchanged.

### Subtask T022 - Repeat only on a real change

**Purpose**: FR-011.

**Steps**

1. Decide on the intent ID, state, scope and ordered choices. Leave out full-role counts.
2. Keep this apart from the choice of polling interval.

**Validation**

- [ ] A slot that opens sends a new menu; on the same fixture, a changed holder count sends nothing.

### Subtask T023 - Parity test

**Purpose**: SC-005.

**Steps**

1. For the open, all-full, offered, workspace and approval states, compare the notification with the raw join reply.

**Validation**

- [ ] Dropping a label, a number, an approver or a reason makes the test fail.

## Test Strategy

- Write the behaviour test first and see it fail for the stated reason. Record the failing output in the commit message.
- One owning test per behaviour, named for the risk it guards. Test through the real command line or HTTP entry point where the behaviour is visible there.
- Run the focused packages while working, then `go test ./...`, `go vet ./...`, `go run ./cmd/hygiene` and the contract validations before handing over.

## Definition of Done

- [ ] Every item under Objective holds and every validation box is met.
- [ ] Contracts changed before or with the code, and gates pass without update flags.
- [ ] Changes are committed with a clear message, and the tree is clean.

## Reviewer Guidance

- The reviewer is a Claude model, never the implementer. Quote the lean rule above in the review brief.
- Name NFR-002 (commands grant nothing) and User Story 3 (the requested role is kept) as security properties.
- Revert one independent part of the change at a time and confirm that its test fails.
- Check every item marked "Unreviewed fold" by name.

## Added 2026-12-22 (in-mission rulings)

- **WP03 touched `internal/wake/supervisor.go`.** The lead granted it (bus m-o0r0prfx47e0d6ihvu2y8nwh4m, 2026-12-22): a 7-line call to `cli.Local.NamedRoleConflict` at attach's first join, so attach never sends a join in a role other than the last one the agent named with `enroll advance --role`. WP04 keeps that guard intact and leaves its refusal (two numbered commands) unchanged. WP03 review finding G-3 (attach prints the two commands unnumbered) is a known limitation, not WP04 scope.
- **Model routing (Kent's decision, relayed by the lead, 2026-12-21):** WP04 is built by Claude Fable 5.2 and reviewed by Codex gpt-6.2-astra at high effort, with reviewer-renata on Claude Opus 5.5 where the lead asks for it. This supersedes "The reviewer is a Claude model" under Reviewer Guidance.
