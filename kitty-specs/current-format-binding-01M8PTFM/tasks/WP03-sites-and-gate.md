---
work_package_id: WP03
title: Move the 46 current-format sites; one frozen-field rule; freeze row and docs
dependencies:
- WP02
requirement_refs:
- FR-003
- FR-004
- FR-006
- NFR-002
- NFR-003
- C-003
- SC-001
- SC-002
planning_base_branch: fix/current-format-binding
merge_target_branch: fix/current-format-binding
branch_strategy: Planning artifacts for this mission were generated on fix/current-format-binding. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/current-format-binding unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-current-format-binding-01M8PTFM
base_commit: 8dd71b858592512797c11e4a8d2104a6eff95001
created_at: '2026-11-30T18:54:30.779590+00:00'
subtasks:
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-5-contracts/vectors/status.json
- docs/design/slice-5-contracts/vectors/retention.json
- docs/design/slice-5-contracts/vectors/logs.json
- docs/design/slice-1-contracts/vectors/cli-local.json
- internal/contracttest/gates/frozen_fields_test.go
- docs/design/slice-1-contracts/freeze.md
- docs/design/contract-standard.md
role: implementer
tags: []
tracker_refs: []
---

# WP03: Move the 46 current-format sites; one frozen-field rule; freeze row and docs

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Move every effective current-format literal to the `current_format` binding, replace the hand-listed D19 and D28 frozen-field rewrites with one exact per-site rule, and record the change.

## Context

- Read the mission's `research.md` **R-5** (Inventory, Frozen rule, Acceptance) and `plan.md` IC-03.
- WP02's validate advisories list the exact sites. Use them as the worklist; validate must report 0 advisories on both packages at the end (SC-001).
- Don't strengthen ignored fields; don't touch already-bound or captured sites, the compact fields, the snapshot names, restore's deliberate nonexistent name, or migrate-report's `live.format`.
- Named non-current exceptions that stay literal: `st-migrate-slice1`, `st-older-format`, `st-newer-format-3` and `rs-manifest-format`. 5b edits the first and third.

### Subtask T009: Move the sites

- Status 32 (including the 2 in the synthetic relay response, if they are effective comparisons), retention 10 (including the 2 stopped-store reads, which rely on WP01's materialization), logs 2, and `cl-migrate-current` 2.
- Use the recipes in WP01's Context.

### Subtask T010: Frozen-field rule

- In `internal/contracttest/gates/frozen_fields_test.go`, replace the D19 rewrite (near :679) and the D28 `sliceFiveFormatPaths` numeric rewrite (near :216 and :460) with one site list: vector, step, exact pointer, and form (`expect.vars`, `records[i].vars`, `step.subst`, or `expect.templates`).
- For each listed site, normalize the frozen baseline's literal (1, or 2 where the baseline already had 2) to the binding form at exactly that pointer, then apply the existing full diff unchanged.
- Keep a narrow historical allowance wherever equivalence can't be shown, and say which in the commit.
- Rejection tests, each of which must fail the gate: a wrong source variable, an adjacent index, an altered filename suffix, a removed capture, a refusal version, and an unrelated sibling change.

### Subtask T011: Record

- `freeze.md`: one new row at the end of the rows table, after D31; take the next free number. If #32's row lands first, whoever merges second renumbers. The row records the `current_format` binding (anchor = the store-meta `format_version` const; a probe check of the binary), the moved sites, and the retirement of the D19 and D28 gate rewrites. The D19 and D28 rows stay as history.
- `contract-standard.md`: document the binding, its anchor, the reserved name, the four recipes, and that literals keep their meaning.

### Subtask T012: Gates and numbers

- Run: gofmt -l . (empty); go vet ./...; go test ./... -count=1; cross-builds for windows and darwin; validate on both packages (0 advisories); both vectorgates with `--select all-ci --require-zero-gaps`, with counts unchanged (slice-1 259; slice-5 as on main). Report every number.

## Definition of Done

- T009 to T012 done and recorded with `mark-status`; every gate above is green, with numbers.
- 0 lines changed in gated components.

## Reviewer Guidance

- Each moved site keeps the same assertion strength: a literal becomes an equality to the binding, never a mask.
- Mutation: change one moved site's binding to a wrong variable, and the frozen rule must reject it.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP03 --agent codex --mission current-format-binding-01M8PTFM
```
