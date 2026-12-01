---
work_package_id: WP06
title: 'Harness: slice-6 actions, wrapper and one-shot stall helper releases, PID reaping'
dependencies:
- WP01
- WP03
requirement_refs:
- FR-008
- FR-014
- C-005
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 007ee5b317549181e283284bdd68bf73e866dfc0
created_at: '2026-12-01T11:23:44.542875+00:00'
subtasks:
- T023
- T024
- T025
- T026
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/
create_intent:
- internal/contracttest/run/install.go
- internal/contracttest/run/install_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/install.go
- internal/contracttest/run/install_test.go
- internal/contracttest/releasefixture/**
role: implementer
tags: []
tracker_refs: []
---

# WP06: Harness: slice-6 actions, wrapper and one-shot stall helper releases, PID reaping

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

Execute the slice-6 harness actions and provide the helper release binaries the vectors and rehearsals need, so failures and interruptions are deterministic with no fault hook in the product.

## Context

R1-9, R1-12, R2-12. Helper releases are small Go programs under `internal/contracttest/releasefixture/` (like `internal/contracttest/fakeprovider`), built by the harness into a temporary directory:
- **wrapper**: forwards every command to a real agent-bus binary (path from a file beside it), except that the strict-open probe (`controller migrate --journal`) exits with a refusal. A real migration therefore happens, then the post-switch check fails.
- **stall** (one-shot, **armed**): it forwards to the real binary until the harness creates `stall.arm` beside it, which the harness does **after setup** (post-plan R3-3, so a first-install health check cannot consume the barrier). Once armed, its first `controller migrate` (or, in "probe" mode, its first `--journal`/`--plan`) removes `stall.arm`, connects to a loopback listener whose address the harness wrote to `stall.addr`, writes `stall.pid` and `stall.ready`, and blocks while holding that connection open; later invocations forward to the real binary.

Must not import product packages beyond what the existing harness already does.

**Depends on:** WP01, WP03.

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
- This WP changes no gated product component. Still run the size gate and report that the totals are unchanged.

### Subtask T023: release_fixture

**Steps**:

Build a source directory: copy the primary, secondary, wrapper or stall binary as the artefact for this OS and architecture, write `release.json` with requested overrides (version, store_format, artefact digest alteration), bind `<into>.dir`, `<into>.manifest_sha256`, `<into>.release_id`.

**Files**: `install.go`.

### Subtask T024: install_inspect and store_stamp

**Steps**:

`install_inspect`: read the pointer target (`os.Readlink`), `install-pointer.json`, the journal of an operation, file digests; compare with expectations. `store_stamp`: format and generation of a bus root through a read-only open-shape read.

**Files**: `install.go`.

### Subtask T025: run_until_marker and PID reaping

**Steps**:

Start a CLI step, poll for the marker file, kill the installer (the harness's own child) and `Wait` on it; then signal the helper by the PID in `stall.pid` and confirm its termination by **EOF on the loopback connection the helper holds**, within a bounded timeout (post-plan R3-3; the helper is not the harness's child). Linux, macOS, Windows. Never `pgrep`.

**Files**: `install.go`.

### Subtask T026: Helper programs and tests

**Steps**:

`releasefixture/wrapper` and `releasefixture/stall` mains; harness self-tests for each action, including one-shot behaviour (the second invocation forwards) and reaping.

**Files**: `releasefixture/**`, `install_test.go`.

## Definition of Done

- `go test ./internal/contracttest/...` passes on three OSes.
- The slice-6 vectorgate reports harness gaps only where product code is missing.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/contracttest/... -count=1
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
go run ./internal/buildgate/vectorgate --bin "$T/agent-bus" --secondary-bin "$T/agent-bus-format2" --select all-ci docs/design/slice-6-contracts   # product gaps expected
```

## Risks

- Orphaned helper processes on Windows; always reap by PID.
- One-shot state must live beside the helper, not in global temp.

## Reviewer Guidance

Check determinism: no sleeps as synchronisation, markers only; and that no product hook was needed.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here.

- (post-plan R4, 2026-12-01) Align the remaining "always reap by PID" risk note with T025: the harness waits on its own installer child by PID, and confirms the helper's termination by EOF on its connection within a bounded timeout.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP06 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
