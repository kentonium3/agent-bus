---
work_package_id: WP01
title: 'Contract tooling: delegated-coverage exemption, repo-level delegation gate, slice-6 action bindings'
dependencies: []
requirement_refs:
- FR-001
- NFR-003
- C-007
planning_base_branch: feat/slice-6a-release-update
merge_target_branch: feat/slice-6a-release-update
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6a-release-update. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6a-release-update unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6a-release-update-01M8RGJ9
base_commit: c66a258a5e5cfec535418443fe2d40636ab2acae
created_at: '2026-12-01T10:35:33.970072+00:00'
subtasks:
- T001
- T002
- T003
- T004
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/
create_intent:
- internal/contracttest/gates/delegation_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/validate/**
- internal/contracttest/load/**
- internal/contracttest/gates/delegation_test.go
- internal/contracttest/gates/testdata/delegation/**
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contract tooling: delegated-coverage exemption, repo-level delegation gate, slice-6 action bindings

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

Give the contract tooling what slice 6 needs before any contract file changes: a delegated-coverage exemption that keeps every package validating on its own, a repository-level gate that proves each delegated code has exactly one owner package and a literal CI vector there, and static validation of the slice-6 harness actions' variable bindings.

## Context

The lead ruled (2026-12-01 10:22Z, R2-11, superseding `covered_in`): the 13 new install codes live in the **slice-1** catalogue (one runtime catalogue), and their vector coverage is **delegated** to the slice-6 package by test metadata. Package validation must stay independent: a copy of slice 1 alone still validates (`internal/contracttest/validate/validate_test.go:329`). Today coverage is per package (`validate/coverage.go:42-49`, `load.DeclaredCodes`), so without this WP slice 1 would report 13 uncovered codes.

The metadata file is `docs/design/slice-1-contracts/coverage-delegation.json` (written by WP02): a JSON array of `{"code": "<code>", "owner": "<package id>"}`, where the package id is the package's directory name under `docs/design/` (for example `slice-6-contracts`).

This WP also adds the static bindings for the slice-6 harness actions (`release_fixture`, `install_inspect`, `store_stamp`, `run_until_marker`) so that `contract-test validate` accepts vectors that use the variables they bind. The actions themselves execute in WP06.

**Depends on:** none.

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

### Subtask T001: Delegation exemption in package validation

**Steps**:

1. In `internal/contracttest/load`, read an optional `coverage-delegation.json` beside a package's `catalogue.json`. Strict decoding: an array of objects with exactly `code` and `owner`, both non-empty strings; a duplicate code is a load error; an owner that is not a portable directory name (`^[a-z0-9][a-z0-9-]{0,62}$`) is a load error.
2. In `validate/coverage.go`, exempt a declared code from the package's own coverage check when it appears in that package's delegation list. Do not open any other package. A delegated code that is not in the package's own catalogue is a finding (misspelled code).
3. Keep every existing finding unchanged for codes that are not delegated.
4. Tests: a package with a delegated code and no vector validates; the same package without the delegation reports the code uncovered; a delegation naming a code missing from the catalogue fails; the existing standalone-copy test (`validate_test.go:329`) still passes unchanged.

**Files**: `internal/contracttest/load/*.go`, `internal/contracttest/validate/coverage.go` and tests; about 40-70 lines.

### Subtask T002: Repo-level delegated-coverage gate

**Steps**:

1. Add `internal/contracttest/gates/delegation_test.go`. It walks every package under `docs/design/*-contracts/` that has a `coverage-delegation.json`.
2. For each delegated code it requires: the code exists in the declaring package's catalogue; the owner names an existing package directory whose `package.json` base chain includes the declaring package; and the owner package has **at least one literal CI vector** (not `ci: false`, not a placeholder `/code`) whose expected envelope `code` equals the delegated code.
3. Exactly one owner per code across the repository.
4. Failure messages name the declaring package, the code and the owner.

**Files**: `internal/contracttest/gates/delegation_test.go`; about 60-100 lines.

### Subtask T003: Negative tests for the delegation gate

**Steps**:

1. Fixtures under `internal/contracttest/gates/testdata/delegation/` (small synthetic packages, not copies of real ones): (a) unknown owner; (b) owner exists but has no vector for the code; (c) the only vector is `ci: false`; (d) a misspelled code; (e) two owners for one code; (f) a good case.
2. The gate's core is a function over a root directory so the tests run it against the fixtures; the real test runs it against `docs/design`.
3. Until WP02/WP03 land, the real repository has no delegation file; the gate must pass vacuously then.

**Files**: testdata fixtures and test cases; about 60-90 lines.

### Subtask T004: Static bindings for the slice-6 harness actions

**Steps**:

1. Extend the variable-binding validation (`validate/vars.go` and its model) so these actions are known, with the variables they bind:
   - `release_fixture` binds `<into>.dir`, `<into>.manifest_sha256`, `<into>.release_id`;
   - `install_inspect` binds the optional `into` object;
   - `store_stamp` binds `<into>.format`, `<into>.generation`;
   - `run_until_marker` binds `<into>.pid` and `<into>.marker`.
2. Use the slice-5 pattern for extension actions (the package-local vector schema extension declares the step shapes; the validator only needs the bindings).
3. Tests: a vector that uses a bound variable validates; one that uses an unbound variable is a finding.

**Files**: `internal/contracttest/validate/vars.go` (+ tests); about 30-60 lines.

## Definition of Done

- `go test ./internal/contracttest/...` passes, including the new negative tests.
- `go run ./cmd/contract-test validate docs/design/slice-1-contracts`, `.../slice-5-contracts` and `--deferred .../slice-4-contracts` produce exactly the findings they produced before this WP (none).
- The real delegation gate passes on the current repository.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.
- The handoff lists the measured size per component (or states that no gated component changed).

## Acceptance commands

```bash
gofmt -l .
go vet ./internal/contracttest/...
go test ./internal/contracttest/... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts
```

## Risks

- Recursive validation creeping in: the package validator must never read a sibling package. Only the gate does.
- A placeholder or `ci: false` vector must not satisfy the gate.

## Reviewer Guidance

Check that slice-1 validation stays standalone, that each negative fixture fails for the stated reason, and that the gate cannot be satisfied by a fixture-group or no-CI vector.

## Review notes

Notes from the post-plan round-4 review and later reviews that are not high-severity data-loss or security findings are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6a-release-update-01M8RGJ9`. They consolidate into `feat/slice-6a-release-update`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`; never choose a base branch by hand, and never rebase a lane (merge the mission branch into the lane if asked to rebase).

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent <name> --mission slice-6a-release-update-01M8RGJ9
```
