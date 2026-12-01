---
work_package_id: WP11
title: 'Operator surfaces: install status, install verify, install rollback; interrupted-operation vectors'
dependencies:
- WP10
requirement_refs:
- FR-006
- FR-009
- FR-010
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 48aa27cf4bb44c79ab80834a15e432efd6da9ef0
created_at: '2026-12-01T12:54:23.872026+00:00'
subtasks:
- T047
- T048
- T049
- T050
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/status.go
- internal/install/status_test.go
- internal/install/verify.go
- internal/install/verify_test.go
- internal/install/rollback_cmd.go
- internal/install/rollback_cmd_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/status.go
- internal/install/status_test.go
- internal/install/verify.go
- internal/install/verify_test.go
- internal/install/rollback_cmd.go
- internal/install/rollback_cmd_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP11: Operator surfaces: install status, install verify, install rollback; interrupted-operation vectors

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

Give the operator the read and recovery commands: `install status` with the original resume command, `install verify`, and `install rollback` with its own approval; prove interrupted operations resume through the command status returns.

## Context

D7 (status returns the original resume command, never `install repair`). Vector ids this WP must pass: `in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted,in-apply-interrupted,in-status-ok,in-verify-ok,in-verify-altered`; then the full slice-6 vectorgate with zero gaps.

**Depends on:** WP10.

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
- **Report the measured size per component** in the handoff: run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for install, plus the total, against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.

### Subtask T047: install status

**Steps**:

Active and previous releases, the retained installer path, the recorded root and migration, any open operation with `data.resume` (full command always, `next_step.command` when ≤ 300 characters). Reads only.

**Files**: `status.go`.

### Subtask T048: install verify

**Steps**:

Pointer, record, manifest and artefact digests agree (`release_invalid` otherwise); for a recorded root, the strict-open and `--plan` probes.

**Files**: `verify.go`.

### Subtask T049: install rollback

**Steps**:

Rollback digest `{operation: "install.rollback", install_root, from, to, case, bus_root, snapshot}`; `approval_required` with one numbered choice without `--approve`/`--yes`; `no_previous_release`; then the WP10 engine. Result `restart_required` with a root, else `ok`.

**Files**: `rollback_cmd.go`.

### Subtask T050: Interrupted operations end to end

**Steps**:

`in-apply-interrupted` (stall after `switched`; a different apply gives `update_incomplete`; status returns the command; the identical command resumes) and `in-rollback-interrupted` (stall in the previous release's probe after put-back; re-run finishes). Then run the full vectorgate.

**Files**: vectors run, tests.

## Definition of Done

- The per-id runner passes `in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted,in-apply-interrupted,in-status-ok,in-verify-ok,in-verify-altered`.
- `vectorgate --select all-ci --require-zero-gaps docs/design/slice-6-contracts` passes, and the slice-1 and slice-5 vectorgates still pass.
- Size gate reported for install.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/install -count=1
```
Build the binaries for vector runs (outside the repository, in a temporary directory):

```bash
T=$(mktemp -d)
go build -o "$T/agent-bus" ./cmd/agent-bus
mkdir -p "$T/format2" && git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$T/format2"
(cd "$T/format2" && go build -o "$T/agent-bus-format2" ./cmd/agent-bus)
```

On Windows add the `.exe` suffix to both outputs.
```bash
go run ./cmd/contract-test run --cli "$T/agent-bus" --secondary-bin "$T/agent-bus-format2" \
  --only in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted,in-apply-interrupted,in-status-ok,in-verify-ok,in-verify-altered docs/design/slice-6-contracts
```
```bash
for p in slice-1-contracts slice-5-contracts slice-6-contracts; do
  go run ./internal/buildgate/vectorgate --bin "$T/agent-bus" --secondary-bin "$T/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/$p || exit 1
done
go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
```

## Risks

- Status resolving through `current`: it must name the retained installer.

## Reviewer Guidance

Run the returned resume command yourself in a fresh shell.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here.

- (post-plan R4, 2026-12-01) This WP owns the real status-and-resume test with `current` removed, run from the retained installer copy (moved from WP08, R3-2).

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP11 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
