---
work_package_id: WP10
title: 'Rollback engine: case (a), case (b) with migration evidence, first-install compensation, scoped carry quarantine, strict restore call site'
dependencies:
- WP09
requirement_refs:
- FR-008
- FR-009
- FR-012
- C-001
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: bfcbce74bbe0152bcf846e567b905980bf26ba59
created_at: '2026-12-01T12:30:25.853745+00:00'
subtasks:
- T042
- T043
- T044
- T045
- T046
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/rollback.go
- internal/install/rollback_test.go
- internal/install/rollback_store.go
- internal/install/rollback_store_test.go
- internal/install/compensate.go
- internal/install/compensate_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/rollback.go
- internal/install/rollback_test.go
- internal/install/rollback_store.go
- internal/install/rollback_store_test.go
- internal/install/compensate.go
- internal/install/compensate_test.go
- internal/install/restore.go
role: implementer
tags: []
tracker_refs: []
---

# WP10: Rollback engine: case (a), case (b) with migration evidence, first-install compensation, scoped carry quarantine, strict restore call site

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

Implement D1 exactly: a pointer flip when nothing migrated, a snapshot put-back only while nothing was written since the migration, the first-install compensation, and the scoped carry quarantine; assign `autoRollback` so apply's failures produce the true failed-update results.

## Context

D1 (binding), R1-7, R1-8, R2-1, R2-2, R2-4, R2-7 (lean, accepted), R2-8. CR-5 (ruled): `post_switch_check_failed` now reads "The new release failed its check; the state before the update was restored and verified.", which is true for the compensation too.

Vector ids this WP must pass: `in-check-failed-flip,in-check-failed-restore,in-first-install-compensated`.

**Depends on:** WP09.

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

### Subtask T042: Case (a)

**Steps**:

Previous release complete (directory, manifest digest, artefact digest) else `previous_release_incomplete`; `rolling_back` intent with direction; swap the pointer back; write the record (`previous` null); verify with the previous release's check. Scoped: quarantine the carry file (T045) under the store lock held through the swap.

**Files**: `rollback.go`.

### Subtask T043: Case (b)

**Steps**:

Under the exclusive store lock held from the gate through carry quarantine, put-back, pointer flip and record publication: previous release complete; `Evidence()` identity (hat, bus_origin) and format equal the recorded ones; the generation equals the recorded `generation_after` (else `rollback_unverified` `store_written`, close the operation, change nothing); migration evidence recorded as exactly one chain (R3-1; `ambiguous` or missing evidence: `rollback_unverified`, forward fix, nothing changed); the exact snapshot that chain names, its manifest full sha256 equal to the recorded one, the database hashing to it (else `snapshot_unusable`, nothing changed). Put back with `backupMaintenanceDB` and `replaceMaintenanceDB` (now strict). Verify in process under the lock (stamp, digest); release; then the previous release's child probe; a failed probe is `rollback_unverified` (`interrupted`) and a re-run reconciles.

**Files**: `rollback_store.go`.

### Subtask T044: First-install compensation

**Steps**:

No previous release: if a scoped store migrated, apply case (b)'s store part (no previous-release probe; the restored digest is the check); then remove `current`, then remove `install-pointer.json`, journalling after each check; close only with both verified absent. Result `post_switch_check_failed`.

**Files**: `compensate.go`.

### Subtask T045: Scoped carry quarantine and the strict call site

**Steps**:

Only in a scoped rollback that changes something, after all refusal checks: move `counters.carry.json` to `counters.carry.json.rolled-back-<op>`; on retry keep it and move any newer carry to `...-<op>.<n>`. `internal/install/restore.go`: `replaceMaintenanceDB` uses `platform.WriteAtomicStrict` (kentonium3/agent-bus#24).

**Files**: `rollback.go`, `restore.go`.

### Subtask T046: Wire autoRollback and tests

**Steps**:

Assign `autoRollback`. Close every database read handle before the put-back while keeping the root lock (R3-6). Tests: **a second, separate migration that lands inside the original target after a lost reply (R3-1): refused, nothing changed**; equal generation on a wrong store; a damaged previous release; same-prefix snapshot candidates; a competing CLI `controller migrate` and `controller restore` at the post-put-back boundary (blocked by the held lock); death between link removal and record removal in compensation; a mixed carry batch read by the pinned format-2 binary after rollback.

**Files**: tests.

## Definition of Done

- `go test ./internal/install` passes on three OSes.
- The per-id runner passes `in-check-failed-flip,in-check-failed-restore,in-first-install-compensated`, and WP09's ids still pass.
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
  --only in-check-failed-flip,in-check-failed-restore,in-first-install-compensated,in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io docs/design/slice-6-contracts
```
```bash
go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
```

## Risks

- Releasing the lock before the pointer flip reopens R2-2.
- Any live byte change before every check passes violates D1.

## Reviewer Guidance

Confirm no path can put an older binary over a migrated store, and that `store_written` changes nothing but the journal.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.
- (WP03 review, 2026-12-01) Vector in-stage-io pins `data.reason` to the literal "cannot write staging". Use exactly that text. If you need different wording, STOP and report it, so the lead can route a vector change.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP10 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
