---
work_package_id: WP05
title: Contract text, skill, freeze row and final acceptance (IC-04)
dependencies:
- WP01
- WP02
- WP03
- WP04
requirement_refs:
- FR-012
- SC-001
- SC-002
- C-002
- C-003
- C-005
planning_base_branch: feat/d6-foundations
merge_target_branch: feat/d6-foundations
branch_strategy: Planning artifacts for this mission were generated on feat/d6-foundations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/d6-foundations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-d6-foundations-01MAD2JM
base_commit: 1dd3376b5dd717c4d5c438a4a20b8bc9566df77b
created_at: '2026-12-22T09:03:16.216159+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
phase: Phase 5 - Close out
history:
- at: '2026-12-21T20:33:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills/agent-bus/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/install/skills/agent-bus/shared.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-4a-contracts/surfaces.md
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 - Contract text, skill, freeze row and final acceptance (IC-04)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`, model `gpt-6.2-astra`, reasoning effort `high`

---

## Review Feedback

Check `spec-kitty agent tasks status` for a `review_ref` on this work package. Address every item before finishing, and record what changed with `spec-kitty agent tasks add-history WP05 --note "..."`.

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

The frozen text, its decision row and the installed skill say what the product does, and the quickstart passes on a throwaway bus.

Done when:

- [ ] Row D107 is appended at the end of the table and the gates pass without update flags.
- [ ] The skill tells agents to run supplied commands, and no longer tells them to assemble these ones.
- [ ] Every quickstart step was run and its result recorded.

## Context & Constraints

- Read `spec.md`, `plan.md`, `research.md`, `data-model.md` and `contracts/contract-deltas.md` in `kitty-specs/d6-foundations-01MAD2JM/` first. Where they differ from this prompt, stop and report it.
- K-10 to K-12 govern this WP.
- The lead allocated D107. Append it last even if a higher number is above it. If the row gate objects to the order, stop and tell the orchestrator; do not renumber.
- Call a role limit an "admin setting" and keep "operator" for the person who decides.
- The skill text ships to every seat, so keep it short and imperative.
- Line numbers were read before `main` was last merged. Find the named function if a line has moved.
- Go 1.27.4 and the standard library only. No compatibility layer, no new dependency.
- **Out-of-map rule:** stay inside `owned_files`. If a shared file must change (for example `contract-tests.md`, `frozen-vector-ids.txt`, the gate exceptions, the MCP mirror, or an existing test that pins old behaviour), make the smallest edit and record one line of reason with `spec-kitty agent tasks add-history`.
- Use throwaway bus roots. Never read or change a live bus, its credentials or its configuration. Never print a credential.
- Do not push, open a pull request or edit files under `kitty-specs/`.

## Branch Strategy

- Planning base and merge target: `feat/d6-foundations`.
- Work in the workspace that the implement command gives you. Do not choose a base branch or create another worktree.

```bash
spec-kitty agent action implement WP05 --agent codex --mission d6-foundations-01MAD2JM
```

## Subtasks & Detailed Guidance

### Subtask T024 - Contract text

**Purpose**: K-10.

**Steps**

1. Update `surfaces.md`: warning commands and the stale text; the inspect reply; the menu computed on each return and `full_roles`; offer answers; the requested scope and the conflict choices (step 0 and the result table); cancel clearing the local entry; the client not comparing warning text; the wake menu.
2. Add the exception to the slice-4a sentence that freezes join and acknowledge result shapes.

**Validation**

- [ ] Links and references resolve. No sentence still describes the old behaviour.

### Subtask T025 - Freeze row D107

**Purpose**: K-11.

**Steps**

1. Write one row that covers agent-bus#256, #257 and #248, amends D99, and lists the breaking vector outcomes and the changed frozen enrol rule.
2. Regenerate the row pins with the gate's flag, review the diff, then run the gate without it.

**Validation**

- [ ] Only D107 is added; no other pin changes.

### Subtask T026 - Skill text

**Purpose**: K-12.

**Steps**

1. Run a warning's `command` as given. Read the instructions, then run the reply's `acknowledge_command`.
2. On `full_roles`, relay the message and command to the operator and wait.
3. Replace the rule against looping on `next_command` with: pick the choice that matches the role you were given.
4. On a role conflict, never choose cancel unless you were told to change role.

**Validation**

- [ ] The rendered Claude and Codex skills contain the rules, and the existing skill tests pass.

### Subtask T027 - Final acceptance

**Purpose**: Prove the whole path.

**Steps**

1. Run every quickstart step against a throwaway root, using only commands the bus returns. Never touch a live bus root.
2. Run `go test ./...`, `go vet ./...`, all five contract validations and hygiene. Record results in the commit message.

**Validation**

- [ ] The record states what was run and on which platform.

### Subtask T028 - Rollout notes

**Purpose**: C-001.

**Steps**

1. Add a "Rollout notes for D107" paragraph to the row or its surfaces section: update clients and restart listeners before the server; an old client rejects a warning that carries a command.

**Validation**

- [ ] The order is stated once, and the lead can plan from it.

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

## Added 2026-12-22 (carried from WP01-WP03 rulings)

Carry these into the contract text and skill (owned: `shared.md`, slice-1 `surfaces.md`, `freeze.md`, slice-4a `surfaces.md`, freeze rows); `README.md` and `docs/design/fresh-start.md` are out-of-map edits, one line of reason each.
- **WP01 review F2/F4:** slice-1 `surfaces.md` CLI acceptance text (~1937) and the single-warning wording (`surfaces.md` ~691-693, `state-machines.md` ~128).
- **Enrolment fallback (lead m-fz97oeubtaseadmoygdtk8sk0m; option A m-42g98yyumnst35syip40586fsl; Kent decided #292 to keep the worker default, relayed m-lbbbot1bwscfukh8yvil9tzs2k):** the first-ever bare `enroll advance` defaults to worker and that default is now named (`--role worker` on every handed command). Once a join has started, a role-less call asks instead of defaulting (a lost role costs one question). A join is never sent or completed in a role other than the last named one unless the command names it (lead m-o0r0prfx47e0d6ihvu2y8nwh4m).
- **Acknowledgement command is now scoped:** `enroll advance --project P --role R --digest D`. Update `README.md` ~125, `shared.md` ~55 and `fresh-start.md` ~103, which show `--digest` alone.
- **First-call wording when attach started first** (WP03 review R4-3/N2): `shared.md` ~36-46 and `README.md` ~118-130. The first bare call then asks for the role; run the `data.choices` entry for the authorized role.
- **Known limitations to state in the contract** (and D107): the WP03 final review record (G-1 `--attempt` replay skips the guard, unless the post-merge fix pass closes it; G-2; G-3; G-4); R3-3 and R3-4; the A-3 lost-file variant; accepting an offer through `session join --choice accept_offer` does not update the last named role; `session join --role` neither checks nor records it; a same-owner rewrite of the request file is undetected; a failed marker write leaves the cancelled scope readable.
- **D107 records:** the WP03 review history (two-round cap, the lead's three further rulings, Kent's #292 decision) and the model routing.
- **No admin setting name** may appear in the skill text (project instructions r5).
