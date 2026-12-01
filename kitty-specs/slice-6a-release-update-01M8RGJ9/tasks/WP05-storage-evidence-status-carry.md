---
work_package_id: WP05
title: Storage evidence seam under a held lock; status carry tolerance; CR-3 log event registry
dependencies:
- WP03
requirement_refs:
- FR-009
- FR-013
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 007ee5b317549181e283284bdd68bf73e866dfc0
created_at: '2026-12-01T11:23:44.541181+00:00'
subtasks:
- T019
- T020
- T021
- T022
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/evidence.go
- internal/storage/evidence_test.go
- internal/storage/migrate/stamp.go
- internal/storage/migrate/stamp_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/storage/format.go
- internal/storage/evidence.go
- internal/storage/evidence_test.go
- internal/storage/migrate/stamp.go
- internal/storage/migrate/stamp_test.go
- internal/status/counters.go
- internal/status/counters_test.go
- internal/api/observe.go
- internal/api/observe_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: Storage evidence seam under a held lock; status carry tolerance; CR-3 log event registry

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-6a-release-update-01M8RGJ9/spec.md` (including its dated amendments), `plan.md`, `research.md` and `data-model.md`.

**Precedence:** in plan.md, the section "Post-plan review R2 revision (2026-12-01)" governs where it differs from the "Post-plan review R1 revision", and both govern where they differ from the earlier text. The same applies to the dated amendments in spec.md, research.md and data-model.md. The lead's rulings D1, D2, D5, D6 and D7 are binding.

## Objective

Add the storage seam rollback needs (a store stamp and the committed migration rows, readable at any format, under a lock the caller already holds), make an older server tolerate unknown carry counters (kentonium3/agent-bus#38 item 1), and register the CR-3 log event.

## Context

R2-1, R2-7 and R2-15: install must read `storage/meta` (format, generation, hat, bus_origin) and the raw `storage/migrations` rows (including the `snapshot` name the public view omits) without retaking the store lock it holds through put-back and pointer flip. The existing shared probe (`storage.WithMigrationStore`) takes the lock itself and returns a nil store handle.

**Depends on:** WP03.

## Standing rules (binding for this WP)

- `GOTOOLCHAIN=go1.27.4` for every Go command.
- **Never print the process environment**: no `env`, `printenv`, `set`, `export -p`, full `go env`, or `os.Environ()` dumps, in commands, tests or logs. Check one named variable at a time, and only whether it is set.
- **Wait on background jobs by PID** (`wait $pid`); never `pgrep -f` loops. Verify that a killed process is gone by its PID.
- **Run `gofmt -l .` (empty output) before any push**; CI fails on it.
- **Any change to a row in `docs/design/slice-1-contracts/freeze.md`** must run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated pin. Only WP03 owns freeze.md and its pin in this mission.
- **Public repository.** Cite issues repo-qualified (kentonium3/agent-bus#24); never a bare number. No machine, host or account names, private repository names, personal paths, emails, IPs or secrets in code, tests, fixtures, commit messages or notes.
- **No live installs (D5).** Every test and vector uses temporary roots.
- **Shared contract files** (freeze.md and its pin, the frozen-id list, surfaces.md, the contract-tests.md vector index) belong to **WP03** alone. If this WP needs a change there, stop and report it; do not edit them.
- **Gate rows** (`internal/buildgate/gates_test.go`) belong to **WP04**, the first WP that crosses a gate. It lands all four ruled rows as its first edit: platform 1,500 and storage 3,350 with reason `lead recalibration 2026-12-01 (5): 6a after the R2 fold`; cli 4,450 and contract 1,200 with reason `lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan`. Install stays 5,200.
- **Stay inside `owned_files`.** A small out-of-map edit needs a one-line rationale in the handoff.
- On any unexpected spec-kitty behaviour, stop and report the command, its output and `git status --short`.
- **Report the measured size per component** in the handoff: run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for storage, status, api, plus the total, against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.

### Subtask T019: LockRootForEvidence and Evidence

**Steps**:

**Keep the existing `storage.LockRoot` signature unchanged** (its callers, including `internal/install/restore.go`, belong to other WPs; post-plan R3-6). Add a distinct function `storage.LockRootForEvidence(root string) (*LockedRoot, error)` that takes the exclusive store lock (busy on timeout, as today) and returns a handle with `Unlock() error`. `(*LockedRoot).Evidence() (Evidence, error)` opens the database read-only without taking the lock again, **closes that read handle before returning** (so a put-back can replace the file while the root lock is still held), and returns `{Format, Generation, Hat, BusOrigin, Rows []MigrationRow}`, decoding meta and each row with an open shape so any format reads. `(*LockedRoot).Path()` gives the store file path for in-process digests and for install's put-back.

**Files**: `internal/storage/evidence.go`, `format.go`; storage +35-60.

### Subtask T020: ReadStamp

**Steps**:

`migrate.ReadStamp(root) (Stamp, error)`: the same stamp through the existing shared probe, for unlocked reads (plan, status).

**Files**: `internal/storage/migrate/stamp.go`; +10-20.

### Subtask T021: Status carry tolerance (count only)

**Steps**:

`LoadCounters`: unknown names are dropped and counted, known names load, the batch is still marked applied. Emit one `warn` line, event `carry_unknown_counters`, component `status`, with `count`; never the names.

**Files**: `internal/status/counters.go`; status +10-20.

### Subtask T022: CR-3 registry and tests

**Steps**:

Add `carry_unknown_counters` to the production event registry in `internal/api/observe.go` (so it is not logged as `unregistered`). Tests: evidence at formats 2 and 3 and at an intermediate format during a multi-step fixture; evidence while the lock is held (no deadlock); a mixed known and unknown carry batch starts the server and logs the count through the production registry.

**Files**: tests; api +1-3.

## Definition of Done

- `go test ./internal/storage/... ./internal/status ./internal/api` passes.
- Size gate reported for storage, status and api (storage gate 3,350).
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/storage/... ./internal/status ./internal/api -count=1
go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
```

## Risks

- A second lock acquisition in Evidence would deadlock; test it.
- The open-shape decode must not relax strict decoding anywhere else.

## Reviewer Guidance

Verify Evidence never takes the lock, works at any format, and that the carry log line contains no counter names.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP05 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
