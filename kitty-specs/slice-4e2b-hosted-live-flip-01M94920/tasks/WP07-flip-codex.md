---
work_package_id: WP07
title: "Flip Codex (gated on Kent's carrier decision and go)"
dependencies:
- WP06
requirement_refs:
- FR-001
- FR-012
- C-001
- C-004
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
subtasks:
- T023
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/core/
create_intent:
- internal/core/hosted_launch_codex.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/core/hosted_launch_codex.go
role: implementer
tags: []
tracker_refs: []
---

# WP07: Flip Codex (gated on Kent's carrier decision and go)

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
The driver claims this WP **only** after the Codex live run is green, **Kent's Codex carrier decision** is recorded, and his go is recorded. It may land as a follow-up commit (FR-001). This mission designs no Codex pre-allow (C-004); implement only what Kent's recorded carrier decision requires, and stop and report if that needs design.

## Objective
Open shipped hosted admission for Codex.

## Subtasks
### T023
- `internal/core/hosted_launch_codex.go`: `codexOpen = true` (shipped).
- Expectations, out-of-map: `hc-hosted-create-closed-control` is **retargeted to Windows-closed, or retired** with the vector count adjusted and the reason recorded (P9). Update the shipped refusal tests and the pins.
- Complete the Codex known-limit dispositions; record Kent's carrier decision in the reconciliation section.

## Definition of Done
- [ ] Shipped build admits Codex hosted starts and still refuses Windows; suites and vectorgates green.


## Implementation command

```bash
spec-kitty agent action implement WP07 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
