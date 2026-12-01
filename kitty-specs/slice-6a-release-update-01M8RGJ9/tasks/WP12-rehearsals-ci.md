---
work_package_id: WP12
title: XV-27 rehearsals (a), (b), negative (b); OI-56 apply timing; slice-6 CI job
dependencies:
- WP11
requirement_refs:
- FR-014
- FR-015
- NFR-001
- NFR-002
- NFR-004
- C-005
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 545771473402f0eadb4063d6ab80c8c918a038c1
created_at: '2026-12-01T13:48:02.902156+00:00'
subtasks:
- T051
- T052
- T053
- T054
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/e2e/
create_intent:
- internal/e2e/install_rollback_test.go
- internal/e2e/install_helpers_test.go
- internal/e2e/install_timing_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/e2e/install_rollback_test.go
- internal/e2e/install_helpers_test.go
- internal/e2e/install_timing_test.go
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# WP12: XV-27 rehearsals (a), (b), negative (b); OI-56 apply timing; slice-6 CI job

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

Prove XV-27 on three OSes with the pinned format-2 binary as the previous release, time a migrating apply at the OI-56 population, and add the slice-6 CI job.

## Context

Plan.md "XV-27 rehearsals" as amended by R1-9, R1-16 and R2-9: reuse `setupRehearsal`, `assign`, `delivery`, `assertRollbackObligation` from `internal/e2e`; `AGENT_BUS_FORMAT2_BIN` and `AGENT_BUS_FORMAT3_BIN` as in the slice-5 job.

**Depends on:** WP11.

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

### Subtask T051: Common setup

**Steps**:

Seed with the pinned binary: one pending delivery with an effect key, one open obligation, one keyed write whose retry key is kept for replay. Stop the server. HEAD's `install apply` installs the pinned binary as `0.4.0` (`store_format: 2`), scope `binary+store`.

**Files**: `install_helpers_test.go`.

### Subtask T052: TestInstallRollbackRehearsal/a, /b, /negative_b

**Steps**:

(a) a mispackaged `0.5.0` (HEAD, manifest `store_format: 2`): the check fails; flip; `post_switch_check_failed`. (b) the wrapper release (`store_format: 3`): the store migrates to 3, **then** the strict-open check fails; put-back; compare the restored digest with the snapshot **before** restart. Negative (b): a correct `0.5.0`; `restart_required`; start the server and send a message; stop; `install rollback`: `rollback_unverified` `store_written`; pointer, store digest, carry file and releases unchanged. In every case, read through the pinned release afterwards (negative (b): through HEAD): the delivery is pending, the obligation open, pre-update credentials authenticate, and the kept keyed write replays to the same result.

**Files**: `install_rollback_test.go`.

### Subtask T053: OI-56 timing

**Steps**:

Apply with a migration at the OI-56 population under 10 s on CI (NFR-004); log the measured time.

**Files**: `install_timing_test.go`.

### Subtask T054: CI job

**Steps**:

`vectors-slice6` (Linux, macOS, Windows) copied from `vectors-slice5`: build HEAD and the pinned binary (`FORMAT2_PIN`, `.exe` on Windows), run the slice-6 vectorgate with `--secondary-bin --select all-ci --require-zero-gaps`, run the rehearsals and timing, and **require** a `--- PASS:` line for each of `TestInstallRollbackRehearsal/a`, `/b` and `/negative_b` (absence of SKIP is not enough); a summary step. Add `Validate slice-6 contracts` to the `test` job.

**Files**: `.github/workflows/ci.yml`.

## Definition of Done

- The rehearsals pass locally with both binaries set (no SKIP), and CI is green on three OSes.
- Every earlier vectorgate still passes.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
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
AGENT_BUS_FORMAT2_BIN="$T/agent-bus-format2" AGENT_BUS_FORMAT3_BIN="$T/agent-bus" \
  go test -count=1 -v -run '^(TestInstallRollbackRehearsal|TestInstallApplyTiming)' ./internal/e2e
```
Then the PR's CI on three OSes.

## Risks

- A name filter that matches nothing passes silently; require the PASS lines.

## Reviewer Guidance

Check the R2-9 ordering in (b) and that every case reads the work through the right binary.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP12 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
