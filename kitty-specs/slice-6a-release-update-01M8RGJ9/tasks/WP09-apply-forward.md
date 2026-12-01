---
work_package_id: WP09
title: 'Apply forward path: preflight, intents, staging, switch, migrate, evidence reconciliation, post-switch check, restart seam'
dependencies:
- WP08
requirement_refs:
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-011
- C-006
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 75567c5d6ce8cbe9afea904b4328fc84e01413cf
created_at: '2026-12-01T12:09:48.170163+00:00'
subtasks:
- T037
- T038
- T039
- T040
- T041
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/apply.go
- internal/install/apply_test.go
- internal/install/health.go
- internal/install/health_test.go
- internal/install/restart.go
- internal/install/restart_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/apply.go
- internal/install/apply_test.go
- internal/install/health.go
- internal/install/health_test.go
- internal/install/restart.go
- internal/install/restart_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP09: Apply forward path: preflight, intents, staging, switch, migrate, evidence reconciliation, post-switch check, restart seam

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

Make `install apply` do its forward path correctly and recoverably: preflight and approval, staging, the switch, the store migration by the new release, reconciliation from the store's own evidence, the post-switch check, and the restart seam.

## Context

Plan.md step table as amended by R1-1 to R1-5 and R2-1, R2-2, R2-5. The rollback paths are WP10: until then a post-switch failure calls the `autoRollback` handler variable. This WP asserts **no** post-switch failure vector; those belong to WP10.

Vector ids this WP must pass: `in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io`.

**Depends on:** WP08.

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

### Subtask T037: Preflight and approval

**Steps**:

Install lock; recompute the plan; `approval_required` without `--approve` or `--yes`; `approval_stale` when the recomputed digest differs; `unchanged` when the release and scope are already active; `downgrade_refused` (`data.floor`); a migrating scope whose store lock is held: `busy` before any effect. Resume: an open operation whose recorded arguments match (including `--yes`) resumes; any other apply while one is open: `update_incomplete` with `data.effects` from observed state and `data.resume`.

**Files**: `apply.go`.

### Subtask T038: Effects with intents

**Steps**:

`approved` (journal created; retained installer ensured), `staged` (WP07), `switching` intent then `platform.SwapPointer`; a `PublishedUnconfirmed` counts as switched; completion checked by reading the pointer. First install creates the pointer. Recovery removes stale pointer temps.

**Files**: `apply.go`.

### Subtask T039: Migrate and reconcile

**Steps**:

Write the `migrating` intent with the pre-update stamp, run `<install-root>/current/agent-bus controller migrate --root R --json`, then **ignore the reply for the case decision**: take the store lock (wait up to 30 s; still busy: `rollback_unverified` `store_busy`, operation open) and reconcile from `Evidence()` rows. **Lead ruling 10:29Z (post-plan R3-1):** rollback (b) evidence exists only when the rows written since the intent (`generation_before` ≥ the intent's generation) form **exactly one chain from this one invocation**: the first row starts at the recorded pre-format; every row names the **same snapshot path**; each row's `generation_before` equals the previous row's `generation_after`; and no other row exists in that range. Then record `snapshot`, its full sha256 (read from the manifest that the row names; its 12-hex name prefix must match), and `generation_after` (the chain's last row, frozen as the ceiling). Anything else is recorded as `ambiguous` and any later rollback (b) refuses with `rollback_unverified` and the forward-fix next step. Do **not** build disambiguation.

**Files**: `apply.go`.

### Subtask T040: Post-switch check and restart seam

**Steps**:

`health.go`: the migrate postcondition (store format = declared `store_format`), then `controller migrate --journal --root R --json` (strict read-only open) and `--plan` returning `unchanged` at the declared format, both through the pointer, 60 s each; binary-only scope: pointer and digests agree and `agent-bus --help` exits 0. `restart.go`: `restartCommand(root)` returns `agent-bus controller run --root <root>`; `restart_required` when a root is scoped, `ok` otherwise.

**Files**: `health.go`, `restart.go`.

### Subtask T041: Crash tests

**Steps**:

Checkpoint hooks (package-level test variables, as in restore.go) on both sides of each publication and before journal close; a migrate child killed after a commit and before its reply; a previous-server write between the intent and the migration (R2-1); a second, separate migration inside the original target after a lost reply is recorded as `ambiguous` (R3-1).

**Files**: tests.

## Definition of Done

- `go test ./internal/install` passes on three OSes.
- The per-id runner passes `in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io`.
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
  --only in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io docs/design/slice-6-contracts
```
```bash
go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
```

## Risks

- Trusting the child's reply; the case comes from the rows.
- A `busy` child is not case (a).

## Reviewer Guidance

Walk each crash point and check that a re-run reaches a correct state from the observed pointer and store, not from the journal alone.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.
- (WP03 review, 2026-12-01) Vector in-stage-io pins `data.reason` to the literal "cannot write staging". Use exactly that text. If you need different wording, STOP and report it, so the lead can route a vector change.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP09 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
