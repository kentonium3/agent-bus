---
work_package_id: WP03
title: 'Storage format 3: CurrentFormat, epoch at create, step 2 to 3 rewrite, record_corrupt surfacing'
dependencies:
- WP02
requirement_refs:
- FR-003
- NFR-001
- NFR-004
planning_base_branch: feat/slice-5b-migration
merge_target_branch: feat/slice-5b-migration
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5b-migration. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5b-migration unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5b-migration-01M8Q7ST
base_commit: b7eaf4e7463a67808edde6e789da1d50fe24296a
created_at: '2026-11-30T22:53:08.136278+00:00'
subtasks:
- T011
- T012
- T013
- T014
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/migrate/step3.go
- internal/storage/migrate/step3_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/storage/format.go
- internal/storage/store.go
- internal/storage/migrate/step3.go
- internal/storage/migrate/step3_test.go
- internal/storage/migrate/migrate.go
- internal/storage/migrate/migrate_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Storage format 3: CurrentFormat, epoch at create, step 2 to 3 rewrite, record_corrupt surfacing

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
Make format 3 real: `CurrentFormat = 3`, epoch 1 at a fresh create, a cursor-safe 2-to-3 rewrite, and `record_corrupt` surfaced (R-4 items 2, 4 (the create half), 7 and 8).

### T011: CurrentFormat and create
- `CurrentFormat = 3`. `Store.create` writes `identity_epoch: 1` beside the format, BEFORE the first callback (store.go ~:67).

### T012: step3
- Register the 2-to-3 step. Create the epoch at 1.
- For each credential and registration key: collect the keys first, then fetch, decode with the frozen format-2 shape, add `epoch: 1`, encode with the format-3 shape, and put. Don't write while scanning (scan.go ~:35).
- Verify the source and target shapes explicitly.
- Preserve IDs, hashes, revoked and expired rows, renewed_at, and every index entry, including the dangling `credential_by_hash` retired markers.
- Say whether PutRecord's revision and generation stamping applies, and test it.

### T013: record_corrupt
- A verified row corruption in a step surfaces as `record_corrupt` with bucket and family, not via StepError as state_conflict (migrate.go ~:35, ~:125).
- An unverified commit keeps its distinct outcome.
- Test: a corrupt row after a valid rewrite gives the CLI error, the original bytes, the unchanged format and generation, no new journal row, and an intact snapshot.

### T014: Tests and timing
- The journal keys and the source-format snapshot for 1-to-3 (one format-1 snapshot; keys 1 and 2), and a native 2-to-3 (key 2).
- A failure in 2-to-3 after 1-to-2 committed leaves format 2, and a retry snapshots format 2.
- A multi-page identity fixture verifying every key.
- Snapshot through strict reopen at the OI-56 population under 5 s, and strict reopen alone under 1 s, measured and reported.
- Report storage lines.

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
spec-kitty agent action implement WP03 --agent codex --mission slice-5b-migration-01M8Q7ST
```
