---
work_package_id: WP03
title: Enrolment keeps the requested role (IC-03, command line)
dependencies:
- WP02
requirement_refs:
- FR-002
- FR-005
- FR-006
- FR-009
- NFR-001
- NFR-002
- SC-003
- SC-004
- C-006
planning_base_branch: feat/d6-foundations
merge_target_branch: feat/d6-foundations
branch_strategy: Planning artifacts for this mission were generated on feat/d6-foundations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/d6-foundations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-d6-foundations-01MAD2JM
base_commit: 6b02062e0ce09d2271f2fcb85cdb4351b7265a67
created_at: '2026-12-22T00:49:08.441018+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
- T018
- T019
phase: Phase 3 - Enrolment
history:
- at: '2026-12-21T20:33:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/enroll_request.go
- internal/cli/enroll_request_test.go
- docs/design/slice-1-contracts/schemas/local/enroll-request.schema.json
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/cli/enroll.go
- internal/cli/enroll_recover.go
- internal/cli/enroll_request.go
- internal/cli/enroll_request_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/api/enroll_advance_acceptance_test.go
- internal/api/enroll_join_acceptance_test.go
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
- docs/design/slice-1-contracts/schemas/local/enroll-request.schema.json
- docs/design/slice-1-contracts/vectors/cli-join.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 - Enrolment keeps the requested role (IC-03, command line)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`, model `gpt-6.2-astra`, reasoning effort `high`

---

## Review Feedback

Check `spec-kitty agent tasks status` for a `review_ref` on this work package. Address every item before finishing, and record what changed with `spec-kitty agent tasks add-history WP03 --note "..."`.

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

An agent that asked for one role is never moved to another by a command the bus supplied, whatever is interrupted, and enrolment explains a full or unpublished role.

Done when:

- [ ] No sequence in T019 starts a worker join for an agent that asked for lead.
- [ ] A conflicting request gets two labelled choices and no single command.
- [ ] Cancelling and then enrolling for the other role works in the same conversation.
- [ ] `enroll advance` shows full roles, the waiting choice and any warnings, in JSON and in text.

## Context & Constraints

- Read `spec.md`, `plan.md`, `research.md`, `data-model.md` and `contracts/contract-deltas.md` in `kitty-specs/d6-foundations-01MAD2JM/` first. Where they differ from this prompt, stop and report it.
- AD-8 and AD-9, K-9 and K-15 govern this WP. This is security-relevant: the role decides an agent's authority (spec User Story 3).
- **Unreviewed folds:** R2-1 to R2-4 were folded after the last plan review. The WP reviewer must check each by name.
- `enrollMenu` picks `worker` when no role is given (`internal/cli/enroll.go:363`). That default stays only for a caller that never named a role.
- A reset copies a null scope into the local entry (`internal/cli/secrets.go:447`).
- **Do not change `bearers.json` or its shape.** Every seat on the machine shares it and it is closed, so a new member would break listeners still on the old version.
- Enrol and attach must still converge: the first request on the wire stays unscoped (surfaces.md, convergence rule).
- Line numbers were read before `main` was last merged. Find the named function if a line has moved.
- Go 1.27.4 and the standard library only. No compatibility layer, no new dependency.
- **Out-of-map rule:** stay inside `owned_files`. If a shared file must change (for example `contract-tests.md`, `frozen-vector-ids.txt`, the gate exceptions, the MCP mirror, or an existing test that pins old behaviour), make the smallest edit and record one line of reason with `spec-kitty agent tasks add-history`.
- Use throwaway bus roots. Never read or change a live bus, its credentials or its configuration. Never print a credential.
- Do not push, open a pull request or edit files under `kitty-specs/`.

## Branch Strategy

- Planning base and merge target: `feat/d6-foundations`.
- Work in the workspace that the implement command gives you. Do not choose a base branch or create another worktree.

```bash
spec-kitty agent action implement WP03 --agent codex --mission d6-foundations-01MAD2JM
```

## Subtasks & Detailed Guidance

### Subtask T013 - Contracts for enrolment

**Purpose**: K-9 and K-15 before the code.

**Steps**

1. Add optional `full_roles` to the `enroll.advance` data. Allow the `scope_not_found` and `acknowledgement_stale` warnings.
2. Create `enroll-request.schema.json` as in data-model.md.
3. Update `cli-join.json` for the waiting choice, `full_roles`, the scoped `next_command` and the conflict refusal.

**Validation**

- [ ] The contract package validates.

### Subtask T014 - Remember the requested scope

**Purpose**: R2-1.

**Steps**

1. Add `enroll_request.go`: read, write and remove one owner-only file per conversation through `Local.stateFile` (`internal/cli/policycache.go:13`), with a closed shape.
2. Record the flags the caller gave before the first request. Fill in a missing flag from the remembered value.
3. Remove it when a session exists for the conversation, and on `session leave` and `session cancel`. Replace it when a different scope is named and no join is pending.
4. With only `--digest`, nothing remembered and a menu in reply, stop at the role choice.

**Validation**

- [ ] The file holds no credential and only its owner can read or write it, on POSIX and Windows.
- [ ] No file remains after a completed join, a leave or a cancel.
- [ ] A file for another conversation, or a malformed one, is refused and not used.

### Subtask T015 - Scope on every generated command

**Purpose**: R2-2.

**Steps**

1. Build one helper for the enrol command from the requested scope. Use it for the project, role, approval, workspace, restart and `outcome_unknown` commands.
2. Restart keeps `--wait` and drops the used digest.
3. Keep the acknowledgement command as `--digest` alone.

**Validation**

- [ ] Ask for a full lead role, let the menu expire, follow the restart command: it still asks for lead.
- [ ] A lost reply to the first unscoped join returns a command that asks for lead.

### Subtask T016 - Conflicts and offers

**Purpose**: R2-3.

**Steps**

1. Compare the returned intent's scope with the requested scope before passing on any success or refusal.
2. On a conflict with a pending join, refuse with `state_conflict`, `next_step.command` null, and numbered choices: continue the pending join, naming its project and role; cancel it with `agent-bus session cancel --intent <J>`. Offer cancel only when the intent ID is known.
3. On a conflict with a live session, give no command.
4. Update acceptance case `h_wrong_scope_is_refused_without_a_request` to the new rule. It must still send no request.

**Validation**

- [ ] The continue command cannot join a scope other than the one it names.

### Subtask T017 - Cancel clears the local entry

**Purpose**: R2-4.

**Steps**

1. On a verified `session cancel` success or replay, remove the matching intent's pending entry and the remembered scope, under the bearer-store lock.
2. Leave newer entries and unfinished acknowledgements alone.

**Validation**

- [ ] Cancel, then enrol at once for the other role in the same conversation: it reaches the role's acknowledgement step.

### Subtask T018 - Complete enrol output

**Purpose**: AD-9.

**Steps**

1. Carry `full_roles`, limited to the requested project and role when given, and keep "Wait to be assigned".
2. If the server sent the list and the request is neither open nor full, add the `scope_not_found` warning. If an old server sent no list, add nothing (R2-8).
3. Pass on warnings from the joined session's status read, with their received text.
4. Print full roles and warnings in text output.

**Validation**

- [ ] An unpublished role is reported as not available, never as full.

### Subtask T019 - Lead never becomes worker

**Purpose**: One acceptance test per sequence, through the real command line with a shared store.

**Steps**

1. Lead full from the start: follow `next_command` three times.
2. Lead slot lost after the instructions are shown: run the shown `--digest` command, then the next command.
3. The same, with the run killed after the reset is saved and before output, then a new process.
4. Attach processes the reset before enrol runs.
5. An offer of lead is declined; a bare enrol follows.
6. In each case free the lead slot at the end and assert that the same conversation joins as lead.

**Validation**

- [ ] Each case asserts zero worker join requests and exactly one lead session.
- [ ] Removing the remembered scope makes the killed-run and attach cases fail.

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
