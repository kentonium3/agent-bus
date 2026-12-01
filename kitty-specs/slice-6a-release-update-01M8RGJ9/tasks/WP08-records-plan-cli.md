---
work_package_id: WP08
title: 'Install: records, journal, canonical digest, plan and choices, retained installer, command rendering; CLI wiring'
dependencies:
- WP05
- WP06
- WP07
requirement_refs:
- FR-004
- FR-006
- FR-010
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: 34405e058d458d3731718a4fdcc1a68fe5a3156f
created_at: '2026-12-01T11:49:40.091016+00:00'
subtasks:
- T032
- T033
- T034
- T035
- T036
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/records.go
- internal/install/records_test.go
- internal/install/journal.go
- internal/install/journal_test.go
- internal/install/approval.go
- internal/install/approval_test.go
- internal/install/plan.go
- internal/install/plan_test.go
- internal/install/installer.go
- internal/install/installer_test.go
- internal/install/render.go
- internal/install/render_test.go
- internal/install/handlers.go
- internal/install/handlers_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/records.go
- internal/install/records_test.go
- internal/install/journal.go
- internal/install/journal_test.go
- internal/install/approval.go
- internal/install/approval_test.go
- internal/install/plan.go
- internal/install/plan_test.go
- internal/install/installer.go
- internal/install/installer_test.go
- internal/install/render.go
- internal/install/render_test.go
- internal/install/handlers.go
- internal/install/handlers_test.go
- internal/cli/commands.go
- internal/cli/render.go
- internal/cli/commands_test.go
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP08: Install: records, journal, canonical digest, plan and choices, retained installer, command rendering; CLI wiring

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

Make `install plan` work end to end, and lay down the records every later WP writes: the pointer record, the journal with intents, the canonical approval digest with numbered choices, the retained installer and the shell rendering of resume commands. Wire all five install operations into the CLI.

## Context

D7 (binding), R1-5, R1-6, R2-5, R2-6. Later WPs join through handler variables in `handlers.go` (`applyHandler`, `statusHandler`, `verifyHandler`, `rollbackHandler`), which return `contract.ErrNotBuilt` until assigned by their owners' files, so owned files stay disjoint.

Vector ids this WP must pass: `in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe`.

**Depends on:** WP05, WP06, WP07.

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
- **Report the measured size per component** in the handoff: run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for install, cli, plus the total, against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.

### Subtask T032: Records and journal

**Steps**:

`install-pointer.json` and `journal/<op>.json` per data-model.md and its R1/R2 amendments, written with `platform.WriteAtomicStrict`; intents (`switching`, `migrating`, `rolling_back`, `restoring_store`); at most one open operation under `install.lock` (`busy` otherwise).

**Files**: `records.go`, `journal.go`.

### Subtask T033: Canonical digest and choices

**Steps**:

RFC 8785 canonical JSON (contract package encoder) of `{operation, install_root, scope{kind, bus_root}, store{format, generation, hat, bus_origin} or null, release{id, version, store_format, manifest_sha256, artefact_sha256, source}, from, target_format, steps}`; numbered choices (`binary`, and `binary+store` with `--root`), each `{number, release, scope, digest, approver: "operator", command}`.

**Files**: `approval.go`.

### Subtask T034: install plan

**Steps**:

Reads the source (WP07), the pointer record and the store stamp (`migrate.ReadStamp`), writes nothing. `ok` with `data.plan` and `data.choices`; no pin: `approval_required`; unsafe install root: `unsafe_location` (role `install_root`). `in-install-root-unsafe` is an **`install plan`** vector (post-plan R3-4), so it belongs here.

**Files**: `plan.go`.

### Subtask T035: Retained installer and rendering

**Steps**:

Before the first effect (called by WP09), **always** copy the running executable (post-plan R3-2: no skip branch, even when it already runs from `releases/`) to `<install-root>/installer/<sha256[:12]>/agent-bus[.exe]` (owner-only, hash-verified, never deleted). Render `data.resume {executable, argv, command}`: POSIX `sh` single quotes (`'` as `'\''`), Windows PowerShell `& '<path>' ...` (`'` doubled); `next_step.command` only when ≤ 300 characters. Tests execute the rendered string with `sh -c` / `powershell -NoProfile -Command` from a fresh directory at 300 and 301 characters with spaces and metacharacters, and run status and resume through the retained copy **with `current` removed** (R3-2).

**Files**: `installer.go`, `render.go`.

### Subtask T036: CLI wiring

**Steps**:

Five `define` rows in `internal/cli/commands.go` (`install.plan`, `install.apply`, `install.status`, `install.verify`, `install.rollback`) with the options in surfaces.md; a handler hook in `cli.LocalHandlers` (`render.go`) taking the install handler map; `cmd/agent-bus/dispatch.go` passes `install.Handlers()`. Help text per the existing pattern.

**Files**: cli +25-50 lines.

## Definition of Done

- `go test ./internal/install ./internal/cli ./cmd/agent-bus` passes on three OSes.
- The per-id runner passes `in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe`.
- Size gate reported for install and cli (cli gate 4,450 is shared with another mission; report the spare).
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go test ./internal/install ./internal/cli ./cmd/agent-bus -count=1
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
  --only in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe docs/design/slice-6-contracts
```
```bash
go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
```

## Risks

- A digest that omits an effect-bearing fact; compare against the object in the R2 revision field by field.
- PowerShell quoting; execute, don't eyeball.

## Reviewer Guidance

Check the digest object, the 300-character rule, and that `install plan` writes nothing.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here.

- (post-plan R4, 2026-12-01) Keep the installer-copy, hash and shell-rendering tests here. The real status-and-resume test with `current` removed runs in WP11, once both handlers exist.
- (post-plan R4, 2026-12-01) Where the records cite only the R1 and R2 evidence, add R3's `chain`/`ambiguous` evidence field and the single-chain rollback rule.
- (WP02 review, 2026-12-01) `install status` exits 3 (update_incomplete) while an operation is open, with the resume command in data.resume. CLI wiring and tests must expect that.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP08 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
