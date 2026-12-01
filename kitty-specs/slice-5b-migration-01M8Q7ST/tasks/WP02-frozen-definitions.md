---
work_package_id: WP02
title: Frozen per-format definitions and format-aware meta and snapshot I/O; measure storage
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-008
- C-001
planning_base_branch: feat/slice-5b-migration
merge_target_branch: feat/slice-5b-migration
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5b-migration. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5b-migration unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5b-migration-01M8Q7ST
base_commit: 1ed706551585fa2362ec3e17d1b1ee30caf67345
created_at: '2026-11-30T22:34:30.453407+00:00'
subtasks:
- T007
- T008
- T009
- T010
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/migrate/frozen.go
- internal/storage/migrate/frozen_test.go
- internal/storage/migrate/families_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/storage/migrate/families.go
- internal/storage/migrate/families_test.go
- internal/storage/migrate/frozen*.go
- internal/storage/migrate/snapshot.go
- internal/storage/migrate/snapshot_read.go
- internal/storage/migrate/snapshot_test.go
- internal/storage/migrate/step.go
- internal/storage/migrate/step2.go
- internal/storage/migrate/step2_test.go
- internal/storage/migration.go
- internal/storage/tx.go
- internal/storage/api.go
- internal/storage/families.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Frozen per-format definitions and format-aware meta and snapshot I/O; measure storage

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-5b-migration-01M8Q7ST/spec.md`, `plan.md` (the "Work package shape" table), and `research.md`. **R-4, the post-plan review and the lead's rulings R1-R4, is authoritative.** Item numbers below refer to R-4.

## Objective
Every migrate step reads and writes through frozen, complete per-format definitions. Snapshot and meta I/O select the source format's definitions right after the format probe (R-4 items 1 and 3). Then MEASURE storage and report it before WP03 (R4).

### T007: Frozen definitions
- Frozen complete family sets (names, kinds, shapes, key layouts) for formats 1, 2 and 3. Share identical definitions and express each difference once. Don't import the live `identity.Families()` for historical shapes.
- The pinned format-1 producer is the reference (vectors/fixtures/store-slice1.README).
- The meta field `IdentityEpoch` (with JSON `identity_epoch`, required at format 3) and its accessors go in storage api.go and tx.go, so WP03 can use them.

### T008: Format-aware snapshot and meta I/O
- Snapshot validation (migration.go ~:277), meta encoding (tx.go ~:89, ~:147) and final validation (~:226) use the definitions for the store's current format.
- A step transaction switches from the source definitions to the target definitions for stamping and final validation.

### T009: Tests (R1-21, R1-24)
- step2 uses its frozen format-2 target, not the live registry.
- A rollback check uses the frozen format-1 reader, and a format-2-only field (for example a join offer) in a format-1 fixture is rejected.
- The v2-policy preservation test moves to 2-to-3 (or waits for WP03; say which).
- Explicit target 2 and the full chain to the current format.

### T010: Measure and report
- Report storage production lines (from the size gate test) BEFORE any WP03 work.
- If storage exceeds 2,600 in this WP, make the FIRST edit the storage gate row in gates_test.go plus the freeze.md recalibration line, with the reason "lead recalibration 2026-11-30 (Kent: 5b, recalibrate)". Use 2,900 as the ruled value, and say so in the report; the lead may revise it from your number.

## Definition of Done

- Every subtask is done and recorded with `spec-kitty agent tasks mark-status`.
- `gofmt -l .` is empty.
- `go vet ./...` and `go test ./... -count=1` pass.
- Production lines per component are reported (from the size gate test).
- Only owned files change, plus any recorded, sanctioned out-of-map edit.
- Public-repo hygiene: no secrets, tokens, token paths, tailnet names or IPs.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission slice-5b-migration-01M8Q7ST
```
