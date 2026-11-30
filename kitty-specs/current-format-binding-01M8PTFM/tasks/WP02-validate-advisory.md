---
work_package_id: WP02
title: 'Validate: the built-in current_format and current-format advisories'
dependencies:
- WP01
requirement_refs:
- FR-005
- NFR-001
planning_base_branch: fix/current-format-binding
merge_target_branch: fix/current-format-binding
branch_strategy: Planning artifacts for this mission were generated on fix/current-format-binding. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/current-format-binding unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-current-format-binding-01M8PTFM
base_commit: 7b0d41264f77f9475ac5740e86e0284c52740087
created_at: '2026-11-30T18:44:14.809406+00:00'
subtasks:
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/validate/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/validate/**
- cmd/contract-test/validate.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Validate: the built-in current_format and current-format advisories

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make `contract-test validate` accept the reserved `current_format` binding, and report, as advisories that don't affect the exit status, literals that hardcode the current format where the binding belongs.

## Context

- Read the mission's `research.md` **R-5** (Validate) and `plan.md` IC-02. WP01 added the anchor reader in `internal/contracttest/load` and the reserved runtime variable. Reuse the anchor reader; don't duplicate it.

### Subtask T006: Built-in and reserved name

- Register `current_format` as a built-in variable in validate's variable checks (vars.go, check 8), so vectors referencing it pass validation.
- Refuse any vector that binds, captures or overwrites it: a validation error naming the vector and step.
- Apply the same expected-instance materialization as WP01's T004 before validate schema-checks an expected body (schema.go), using the package anchor.

### Subtask T007: Advisory channel

- Add advisories to validate's result: a separate list, printed after the errors, which honours `--files` and leaves the exit status alone.
- One advisory kind: a literal equal to the package anchor at an effective current-format field, classified by operation and role:
  - fresh-store and synthetic `controller.status` `data.store.format` and `data.store.binary_format`;
  - snapshot manifest and snapshot inspection `format_version`;
  - `storage/meta` record bodies and meta writes, `format_version`;
  - current-root `controller migrate` endpoints (`to_version`, and `from_version` when the root is current).
- Exclude:
  - historical migration steps (`st-migrate-slice1`'s step list and `from_version` 1);
  - refusal evidence (`from_version` in `migration_required` data);
  - deliberately older or newer literals that don't equal the anchor;
  - fields already masked by `ignore` or already bound or substituted.

### Subtask T008: Tests

- Unit tests for each included field kind (an advisory) and each exclusion (none).
- `--files` filtering is honoured; the exit status is unchanged with advisories present.
- Running validate on the real slice-1 and slice-5 packages on this branch reports the classified inventory (expected about 46; report the exact number and list).

## Definition of Done

- T006 to T008 done and recorded with `mark-status`.
- gofmt is clean; `go vet ./...` and `go test ./... -count=1` pass.
- Validate on both packages passes, with the advisory count reported.
- 0 lines changed in gated components.

## Reviewer Guidance

- No false positives on historical steps or refusal evidence. The advisory must never fail validate.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission current-format-binding-01M8PTFM
```
