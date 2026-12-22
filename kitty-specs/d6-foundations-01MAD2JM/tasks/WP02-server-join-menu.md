---
work_package_id: WP02
title: Join menu is computed on every read and explains full roles (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-006
- FR-007
- FR-008
- NFR-001
- NFR-002
- C-002
planning_base_branch: feat/d6-foundations
merge_target_branch: feat/d6-foundations
branch_strategy: Planning artifacts for this mission were generated on feat/d6-foundations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/d6-foundations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-d6-foundations-01MAD2JM
base_commit: d867e61cba6c5892bb4a02617119d435593f15ae
created_at: '2026-12-21T22:31:21.601170+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
phase: Phase 2 - Join menu
history:
- at: '2026-12-21T20:33:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/membership/choices.go
- internal/membership/choices_test.go
- internal/membership/join.go
- internal/membership/join_test.go
- internal/membership/acknowledge.go
- internal/membership/acknowledge_test.go
- internal/membership/offer.go
- internal/membership/offer_test.go
- internal/membership/api.go
- internal/membership/pinned_read_test.go
- internal/membership/cancel.go
- internal/membership/cancel_test.go
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/schemas/http/session.join.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.offer.response.schema.json
- docs/design/slice-1-contracts/schemas/http/session.cancel.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.join.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.offer.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.cancel.response.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/vectors/join.json
- docs/design/slice-1-contracts/vectors/project.json
- docs/design/slice-1-contracts/vectors/roster.json
- docs/design/slice-1-contracts/vectors/identity.json
- docs/design/slice-1-contracts/vectors/session-offer.json
- docs/design/slice-1-contracts/vectors/cli-attach.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 - Join menu is computed on every read and explains full roles (IC-02)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`, model `gpt-6.2-astra`, reasoning effort `high`

---

## Review Feedback

Check `spec-kitty agent tasks status` for a `review_ref` on this work package. Address every item before finishing, and record what changed with `spec-kitty agent tasks add-history WP02 --note "..."`.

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

Every reply that returns a join menu computes it at that moment and lists each full role with its limit, holders, message and the command that shows who holds the slots.

Done when:

- [ ] A full role is reported with limit and holders on a new join, a pinned read, an outdated answer, a declined offer and a slot lost during acknowledgement.
- [ ] When a slot opens, the next read of the same intent offers it.
- [ ] A fresh registered agent sees full roles in a completely full project.
- [ ] An old accept command cannot accept a different offer.

## Context & Constraints

- Read `spec.md`, `plan.md`, `research.md`, `data-model.md` and `contracts/contract-deltas.md` in `kitty-specs/d6-foundations-01MAD2JM/` first. Where they differ from this prompt, stop and report it.
- AD-6 and AD-7, K-6 to K-8 and K-16 govern this WP.
- Stored menus are returned today by `pendingJoinResult` (`internal/membership/join.go:367-369`) and `staleChoices` (`internal/membership/choices.go:75-81`).
- `resetToMenu` (`internal/membership/acknowledge.go:172`) and `newJoin` (`join.go:337`) compute choices once and save them.
- **Unreviewed fold:** K-16 (offer answers name their project and role, R2-3) was added after the last plan review. The WP reviewer must check it by name.
- Lead rulings: any registered agent may see full roles, with names, limits and holder counts only. A role limit is an admin setting; no command that changes it is offered.
- Managed seat start and seated rejoin are out of scope.
- Line numbers were read before `main` was last merged. Find the named function if a line has moved.
- Go 1.27.4 and the standard library only. No compatibility layer, no new dependency.
- **Out-of-map rule:** stay inside `owned_files`. If a shared file must change (for example `contract-tests.md`, `frozen-vector-ids.txt`, the gate exceptions, the MCP mirror, or an existing test that pins old behaviour), make the smallest edit and record one line of reason with `spec-kitty agent tasks add-history`.
- Use throwaway bus roots. Never read or change a live bus, its credentials or its configuration. Never print a credential.
- Do not push, open a pull request or edit files under `kitty-specs/`.

## Branch Strategy

- Planning base and merge target: `feat/d6-foundations`.
- Work in the workspace that the implement command gives you. Do not choose a base branch or create another worktree.

```bash
spec-kitty agent action implement WP02 --agent codex --mission d6-foundations-01MAD2JM
```

## Subtasks & Detailed Guidance

### Subtask T008 - Contracts for the menu

**Purpose**: K-6, K-7, K-8 and K-16 before the code.

**Steps**

1. Add a closed `full_role` definition to `common.schema.json` as in data-model.md, and optional `full_roles` to `refusal_data`.
2. Declare `full_roles` on the existing data object of each response that can return an `available` intent. Put the rule "only when `available`" at envelope level, separate from the `expiry` condition, and never as the first `allOf` inside `data` (R2-6).
3. Add `full_roles` to every menu in the owned vectors. Add vectors: full role with its reason; slot opens on the same intent; outdated answer returns the current menu.
4. Add new IDs to `contract-tests.md` and `frozen-vector-ids.txt`. For `prj-approve-stale-role-http`, allow exactly the added lists and keep the whole-vector pin.

**Validation**

- [ ] All contract packages validate and the gates pass without update flags.
- [ ] The Go result shapes still build at start-up.

### Subtask T009 - One menu function

**Purpose**: AD-6 and AD-7.

**Steps**

1. Make one function return choices and full roles for an open intent. A published role appears in exactly one of the two lists, in the same order.
2. A role is full when its holders (idle, working or gone) are at or above its limit.
3. Fill `message` with: "All slots for <role> in <P> are held (<holders> of <limit>). The limit is an admin setting." Fill `command` with `agent-bus session status --project <P>` and `approver` with `operator`.

**Validation**

- [ ] Limit 0 with no holders is full and reads "0 of 0".

### Subtask T010 - Use it on every path

**Purpose**: A stored menu is never returned (AD-7).

**Steps**

1. Call it from the pinned read, new join, `staleChoices`, `choiceConflict`, a declined offer and `returnToMenu`.
2. Return `full_roles` beside `choices` in results and in refusal data, only for an `available` intent. Send an empty list rather than omitting it.
3. Do not save computed choices on a read. Keep writing the stored field where it is written today.

**Validation**

- [ ] No remaining reader returns `r.Choices` for an `available` intent.

### Subtask T011 - Offer answers name their role

**Purpose**: K-16.

**Steps**

1. Add `--project` and `--role` to the accept and decline commands in `offerChoices`.
2. Rely on the existing server comparison in `checkMenuAnswer`; add no second check.

**Validation**

- [ ] Offer lead, decline, re-offer worker on the same intent, then run the first accept command: it is refused and nothing is accepted.

### Subtask T012 - Behaviour tests

**Purpose**: Prove the menu is live and correct.

**Steps**

1. Change capacity between two reads of one intent and assert both menus.
2. On a two-role project, compare the session IDs that count toward a full role with the entries of that role in `session.status`, through lease expiry, leave and retirement.
3. Test three retry cases separately: identical key replays the recorded reply; a fresh key is current; a retried committing refusal is current (R2-7).
4. Read as a newly registered agent in a project where every role is full.

**Validation**

- [ ] Returning the stored menu again makes the capacity test fail.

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
