---
work_package_id: WP04
title: 'Platform: pointer (symlink and junction), durable publication, kentonium3/agent-bus#24 strict replace; the gate rows'
dependencies:
- WP03
requirement_refs:
- FR-005
- FR-012
- NFR-002
- C-002
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 007ee5b317549181e283284bdd68bf73e866dfc0
created_at: '2026-12-01T11:23:44.060888+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/platform/
create_intent:
- internal/platform/pointer.go
- internal/platform/pointer_unix.go
- internal/platform/pointer_windows.go
- internal/platform/pointer_test.go
- internal/platform/pointer_windows_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/platform/pointer.go
- internal/platform/pointer_unix.go
- internal/platform/pointer_windows.go
- internal/platform/pointer_test.go
- internal/platform/pointer_windows_test.go
- internal/platform/atomic.go
- internal/platform/atomic_unix.go
- internal/platform/atomic_windows.go
- internal/platform/atomic_test.go
- internal/platform/atomic_windows_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Platform: pointer (symlink and junction), durable publication, kentonium3/agent-bus#24 strict replace; the gate rows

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

Give install the OS primitives it needs: a durably published release directory, one pointer (a symlink on Linux and macOS, a junction on Windows) swapped by one durable operation, and a fail-closed strict replace for kentonium3/agent-bus#24. Land the ruled gate rows first.

## Context

This is the first WP that crosses a gate (platform: 1,109 now, +190 to +300 estimated). `internal/buildgate/gates_test.go` has one owner, so this WP lands **all four ruled rows as its first edit**: platform 1,500 and storage 3,350 with `// lead recalibration 2026-12-01 (5): 6a after the R2 fold`; cli 4,450 and contract 1,200 with `// lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan`. Install stays 5,200. If another mission already landed the cli or contract row, keep its value and reason.

Design (plan.md "The pointer and the swap", R1-3 and R2-3): no two-rename fallback, and no interval without `current`.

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
- **Report the measured size per component** in the handoff: run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for platform, plus the total, against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.

### Subtask T014: Gate rows (first edit)

**Steps**:

Edit the four `budgets` rows exactly as above and run `go test ./internal/buildgate -run 'TestSizeGate$' -v`.

**Files**: `internal/buildgate/gates_test.go`, 4 lines.

### Subtask T015: Durable directory publication

**Steps**:

`platform.PublishDir(staging, final string) error`: fsync every file in `staging`, fsync `staging`, rename it to `final`, fsync the parent (POSIX). On Windows: flush each file, then a write-through `MoveFileEx` of the directory. Errors after the rename are returned as `*platform.PublishedUnconfirmed` (wrapping the cause) so callers treat the effect as having happened (R1-3).

**Files**: `pointer.go`, `pointer_unix.go`, `pointer_windows.go`.

### Subtask T016: SwapPointer and ReadPointer

**Steps**:

`SwapPointer(root, name, target string) error` and `ReadPointer(path string) (string, error)`.
- POSIX: a relative symlink at `<name>.new-<rand>`, renamed over `<name>`, then fsync of `root`.
- Windows: if `<name>` does not exist, build a junction at `<name>.new-<rand>` (create the directory, `FSCTL_SET_REPARSE_POINT` with an `IO_REPARSE_TAG_MOUNT_POINT` buffer to the absolute target, `FlushFileBuffers`), then publish it with a write-through `MoveFileEx` to `<name>`. If it exists, open it with `FILE_FLAG_OPEN_REPARSE_POINT | FILE_FLAG_BACKUP_SEMANTICS` and write access, `FSCTL_SET_REPARSE_POINT` in place, then `FlushFileBuffers` on that handle. A failure after the target changed returns `*PublishedUnconfirmed`.
- `RemoveStalePointerTemps(root, name)` deletes leftover `<name>.new-*`.
- If the Windows runner shows that in-place `FSCTL_SET_REPARSE_POINT` cannot replace an existing mount point, **stop and report**; do not add a rename fallback.

**Files**: `pointer*.go`; platform +150-230 lines.

### Subtask T017: kentonium3/agent-bus#24 strict replace

**Steps**:

`WriteAtomicStrict(path, data, perm)`: as `WriteAtomic`, but on Windows it retries write-through `MoveFileEx` for about 2 s and never takes the `Root.Rename` fallback; a persistent sharing violation is an error. Document on `WriteAtomic` that its fallback cannot confirm durability. (The restore call site switches to the strict path in WP10.)

**Files**: `atomic*.go`; +20-40 lines.

### Subtask T018: Tests on all three OSes

**Steps**:

- Pointer: first create, swap, read, swap while a process runs the old target's binary, stale temp cleanup, `PublishedUnconfirmed` through a test hook.
- Windows-only (`pointer_windows_test.go`): junction create via temp name, in-place retarget, flush-refused hook.
- Strict replace: hold the destination open on Windows and expect an error; `TestReplaceFileFallbackFlush` still passes.
- Note in the handoff that the Windows CI runner is an administrator token; ordinary-user acceptance is a separate manual check (R2-3).

**Files**: tests.

## Definition of Done

- `go test ./internal/platform` passes on Linux, macOS and Windows (PR CI).
- `GOOS=windows go vet ./internal/platform` and `GOOS=darwin go vet ./internal/platform` pass locally.
- The four gate rows are in place with the exact reason texts.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/platform -count=1
GOOS=windows go vet ./internal/platform && GOOS=darwin go vet ./internal/platform
go test ./internal/buildgate -run 'TestSizeGate$|TestLinkedModules$|TestImportGraph$' -v -count=1
```

## Risks

- Junction semantics differ on the runner; stop rather than improvise.
- Relative vs absolute targets: symlinks relative, junctions absolute.

## Reviewer Guidance

Look for any window in which `current` is absent or a plain directory, and for success reported before a durability barrier.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
