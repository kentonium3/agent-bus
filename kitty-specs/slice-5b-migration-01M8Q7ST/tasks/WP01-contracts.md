---
work_package_id: WP01
title: 'Contracts first: format-3 schemas, surfaces, runbook, freeze, and every new or changed vector'
dependencies: []
requirement_refs:
- FR-001
- FR-006
- C-003
- C-005
planning_base_branch: feat/slice-5b-migration
merge_target_branch: feat/slice-5b-migration
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5b-migration. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5b-migration unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5b-migration-01M8Q7ST
base_commit: 1ba58d8a17d1d578135dcb80da85a0656a641ee7
created_at: '2026-11-30T22:13:55.500169+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/**
- docs/design/slice-5-contracts/**
- internal/contracttest/gates/**
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contracts first: format-3 schemas, surfaces, runbook, freeze, and every new or changed vector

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
Land every contract change for format 3, and every vector definition with its expected outcomes, before any product code (contract-standard's contracts-first rule; R-4 item 13). The vectors will fail until WP02-WP05 land. That's expected: mark the not-yet-runnable ones exactly as the contract standard allows for vectors that precede their implementation, and say how in your report.

### T001: Store schemas
- In `slice-1-contracts/schemas/store/`:
  - `storage-meta`: `format_version` const 3 (the `current_format` anchor, D33), plus a required `identity_epoch` (a positive integer);
  - `identity-credentials`: a required `epoch`;
  - `identity-registration_keys`: a required `epoch`.
- Governance approvals are unchanged (legacy form only, R3).

### T002: Surfaces and runbook
- Slice-1 surfaces:
  - a stale-epoch credential or key is a known hash: opaque `unauthenticated` with `WWW-Authenticate: Bearer`, not counted toward lockout, and a locked peer still gets `busy` first (D32; item 5);
  - the restore epoch is max(readable live, snapshot)+1, the fallback is reported, and overflow is refused; the spec explains why the fallback is safe (R2);
  - the source-format rollback rule (item 7);
  - `record_corrupt` from a failed step (item 2);
  - `--journal` uses a strict current-format open (item 13);
  - fix the text that calls format 3 "newer" (~:1529).
- Slice-5 restore and rollback runbook: the rollback restores the source-format snapshot with a binary of that format, and open work after a rollback is stalled (R1).

### T003: Freeze
- A 5b section: CR-S5-7 approved; the format-3 members.
- Frozen-field allowances for the sites that gain required members: identity.json's registration-key expectation (~:490), identity-lockout.json's stopped-store credential write (~:3658), retention.json's two meta records (~:2318), and anything else validate flags. Keep them in internal/contracttest/gates; make them exact and narrow.
- `store-slice1.db` keeps its digest.

### T004: Migration vectors (slice-1)
- store-migrate.json:
  - `st-migrate-slice1`: the chain grows to 1 to 2 to 3 (two steps);
  - new: 2 to 3; 3 to 3 `unchanged`; a corrupt identity row AFTER a valid rewrite (`record_corrupt` with bucket and family; the original bytes, format, generation, no journal row, and the snapshot intact: item 2);
  - `migrate --plan` on stores at 1, 2 and 3 gives 2, 1 and 0 steps with unchanged bytes;
  - a legacy intent-approval store survives byte-identical;
  - a no-ci placeholder for the scoped form (R3).
- store-reopen.json:
  - the newer-format refusal at format 4: keep the id `st-newer-format-3` with a note, OR retire it and add `st-newer-format-4`; decide and record it in the freeze section;
  - `st-older-format` adds `migrate` at 0.
- The format-2-binary refusal: the old binary (secondary executable) runs `controller run` on a valid format-3 store and gets exit 2, `migration_required` with from_version 3, and an unchanged database digest (item 10). WP05 supplies the runner support; define the vector shape here, using a clearly named field for the secondary executable, and coordinate the name in your report.

### T005: Epoch vectors (slice-1 or slice-5, wherever the surface lives)
- A stale-epoch bearer: a non-zero, sub-threshold registration- or agent-class counter stays EXACTLY unchanged; an opaque 401 with WWW-Authenticate.
- A stale registration key with a previously successful retry key: 401, key uses unchanged, no new base credential.
- A stale renew; a stale bearer on a wrong-kind route.
- Restore increments the epoch (two restores of the same snapshot are monotonic); pre-restore bearers are refused.

### T006: Index and gates
- contract-tests.md rows and frozen IDs for every new vector.
- `go run ./cmd/contract-test validate` on both packages: 0 errors and 0 current-format advisories.
- `go test ./internal/contracttest/...` passes, with the not-yet-runnable vectors marked as the standard allows.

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
spec-kitty agent action implement WP01 --agent codex --mission slice-5b-migration-01M8Q7ST
```
