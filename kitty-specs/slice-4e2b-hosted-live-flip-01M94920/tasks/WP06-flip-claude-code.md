---
work_package_id: WP06
title: Flip Claude Code (gated on the green live run and Kent's go)
dependencies:
- WP05
requirement_refs:
- FR-001
- FR-012
- C-001
- SC-002
- SC-005
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2b-hosted-live-flip-01M94920
base_commit: e50f5a6ec55f5e94a744701017c5b4c6bc856c11
created_at: '2026-12-10T17:51:07.143588+00:00'
subtasks:
- T022
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/core/
create_intent:
- internal/core/hosted_launch_claude.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/core/hosted_launch_claude.go
role: implementer
tags: []
tracker_refs: []
---

# WP06: Flip Claude Code (gated on the green live run and Kent's go)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Read first
- [plan](../plan.md): the Decisions table, the lead's PD rulings (23:47Z), the **post-plan review amendments (round 1)** with the P5 ruling, the test-budget table and the sizing table. Amendments win where they differ from earlier text.
- [research](../research.md): the grounding with file:line anchors at `81da9c7`.
- [spec](../spec.md) and [data-model](../data-model.md).

## Standing rules (binding)
- Run no Spec Kitty command yourself. The driver commits, moves the task and pushes.
- Offline only; no live T3 or provider call (the live run is a separate, gated step).
- Shipped (untagged) admission stays **closed** in every WP before WP06. Tests and the live harness exercise the open path through the `hostedintegration` tag.
- Caps: raise a budget in `internal/buildgate/gates_test.go` only by the **measured** delta, in the same commit, with the number in the budget comment. This is an out-of-map edit of WP01's file, rationale: the cap rule. Do not compress code to fit.
- Every test names the risk it guards: one owning test per behaviour, reusing the a2 lifecycle fixture and the 4e.1 harness.
- Secrets: synthetic only. No proof, handle, bearer or pairing code in output, logs, errors or stored results.
- Hygiene: `gofmt`, `go run ./cmd/hygiene`. Refer to findings as `R<n>-<k>`, P-numbers or IDs, never a bare `#N`; issues as `kentonium3/agent-bus#N`.
- Verification: the full untagged `./...`, the full tagged `./...`, the slice vectorgates.

## GATE
The driver claims this WP **only** after worker B's live-run record shows Claude Code green (Phases A–F, C1–C4, O1–O5, within 11 turns) **and** Kent's explicit go is recorded. A red run means this WP does not run (C-001). If R-PREALLOW is observed (the allow is shadowed), Kent's conditional gate decides first.

## Objective
Open shipped hosted admission for Claude Code only.

## Subtasks
### T022
- `internal/core/hosted_launch_claude.go`: `claudeCodeOpen = true` (shipped). This is the only product change.
- Expectations, all out-of-map with the rationale "flip expectations":
  - `hc-hosted-create-closed-control` is **narrowed to Codex closed** (P9);
  - the shipped refusal tests are updated so Claude Code is admitted and Codex is still refused;
  - pins are regenerated; the vector count is unchanged.
- Known limits: complete the Claude Code dispositions in the reconciliation section, citing the live-run record and Kent's rulings (KL6 and the copied-home limit inside D73 / Dec 3 option (2); KL19 under Dec 5 option (a)).
- Draft the one-line note to Kent for the PR.

## Definition of Done
- [ ] Shipped build admits Claude Code hosted starts (SC-002) and still refuses Codex and Windows; suites and vectorgates green.


## Implementation command

```bash
spec-kitty agent action implement WP06 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
