---
work_package_id: WP04
title: 'Identity epoch: stamps, early checks, OperatorID, and the restore increment'
dependencies:
- WP03
requirement_refs:
- FR-004
- FR-005
planning_base_branch: feat/slice-5b-migration
merge_target_branch: feat/slice-5b-migration
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5b-migration. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5b-migration unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5b-migration-01M8Q7ST
base_commit: a770ce4331eaf3d025183f1f57bc7efa35d3b820
created_at: '2026-11-30T23:20:55.964049+00:00'
subtasks:
- T015
- T016
- T017
- T018
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/identity/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/identity/**
- internal/install/restore.go
- internal/install/restore_test.go
- internal/api/reset.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Identity epoch: stamps, early checks, OperatorID, and the restore increment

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
Enforce the epoch on every credential and registration-key path, and increment it on restore (R-4 items 4, 5 and 6; R2).

### T015: Stamps
- `newCredential` stamps the current meta epoch. That covers the operator, base, session (initial and replacement) and the reset's operator.
- `issue` stamps the stored `registrationKey`, not the public view.
- Revoke and key-use updates preserve the epoch.
- Renew checks the predecessor's epoch before rotating.

### T016: Early checks
- In credential `Lookup`, before yielding a principal, and in `lookupRegistration`, after finding the key: an epoch mismatch returns `knownRefusal{unauthenticated()}`.
- This must happen before authorization clears failures or retry processing returns a cached receipt.
- No api pipeline change (api stays within 1,750).

### T017: OperatorID and restore
- OperatorID filters by the current epoch inside its scan predicate.
- Restore sets the epoch to max(readable live epoch, snapshot epoch)+1. If the live store is unreadable, use the snapshot epoch+1 and report it in the restore report. Refuse on overflow.
- Keep the baseline through the corrupt-join-intent retry (restore.go ~:142, ~:185).
- Compact preserves a non-default epoch byte for byte.

### T018: Tests
- Fresh configure; repeat configure; registration; session replacement; renewal; the post-reset operator.
- A stale bearer, key and renew, with a sub-threshold counter exactly unchanged.
- The lost-revocation security test: clear `revoked_at` on an existing indexed old credential after a restore; it must still be refused.
- Two restores of one snapshot are monotonic.
- Report identity, install and api lines.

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
spec-kitty agent action implement WP04 --agent codex --mission slice-5b-migration-01M8Q7ST
```
