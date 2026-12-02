---
work_package_id: WP01
title: 'Harness, tooling and vectorgate: service actions, allocation marker, prefix injection, exact cleanup, capability outcomes, local selection, redaction'
dependencies: []
requirement_refs:
- FR-011
- FR-014
- C-004
- C-005
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 5d72b5b38dabd079ac09f8c10ab1b6c9820478e3
created_at: '2026-12-01T18:30:12.573762+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/
create_intent:
- internal/contracttest/run/service.go
- internal/contracttest/run/service_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/validate/**
- internal/contracttest/run/service.go
- internal/contracttest/run/service_test.go
- internal/contracttest/run/registry.go
- internal/contracttest/run/cli.go
- internal/buildgate/vectorgate/**
- docs/design/slice-6-contracts/schemas/vector.schema.json
role: implementer
tags: []
tracker_refs: []
---

# WP01: Harness, tooling and vectorgate: service actions, allocation marker, prefix injection, exact cleanup, capability outcomes, local selection, redaction

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-6b-service-01M8SBHG/spec.md` (including its dated amendments), `plan.md`, `research.md` and `data-model.md`.

**Precedence:** in plan.md, the "Post-plan review R3 revision (final)" governs where it differs from the "R2 revision", the R2 revision governs over the "R1 revision", and all three govern over the earlier text. The same order applies to the dated amendments in spec.md, research.md (R-6, R-7, R-8) and data-model.md. The lead's rulings E1 to E9 (17:40Z) and those of 18:01Z, 18:05Z, 18:10Z and 18:13Z are binding.

## Standing rules (binding for this WP)

- `GOTOOLCHAIN=go1.27.4` for every Go command.
- **Never print the process environment**: no `env`, `printenv`, `set`, `export -p`, full `go env`, or `os.Environ()` dumps, in commands, tests, logs or CI output. Check one named variable at a time, and only whether it is set. Service-manager output (for example `systemctl --user show-environment`) is treated as secret: parse what you need, never echo it.
- **Wait on background jobs by PID** (`wait $pid`); never `pgrep -f` loops. Verify that a killed process is gone by its PID.
- **Run `gofmt -l .` (empty output) before any push**; CI fails on it.
- **Any change to a row in `docs/design/slice-1-contracts/freeze.md`** must run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated pin. Only WP03 owns freeze.md and its pin.
- **File lists are literal.** In shell commands, list paths as separate literal arguments (for safe-commit too); never build them in zsh arrays.
- **Public repository.** Cite issues repo-qualified (kentonium3/agent-bus#88); never a bare number. No machine, host or account names, private repository names, personal paths, emails, IPs or secrets in code, tests, fixtures, commit messages or notes.
- **No live units, no live installs (E9, C-005).** Tests use temporary roots. A real service manager is touched only by the harness or the smoke under the CI opt-in, with a harness-injected test prefix and allocation marker; never on a developer's or the operator's machine.
- **Shared contract files:**
  - `docs/design/slice-6-contracts/schemas/vector.schema.json` belongs to WP01.
  - `docs/design/slice-6-contracts/surfaces.md` belongs to WP02.
  - The slice-1 catalogue, envelope and `coverage-delegation.json`, `freeze.md` and its pin, the frozen-id list and `contract-tests.md` belong to WP03.
  - `internal/buildgate/gates_test.go` belongs to WP04.

  If this WP needs a change in one of them, stop and report it; do not edit it.
- **Gates (lead rulings 18:01Z and 18:10Z), landed by WP04 as its first edit:**
  - new budget row `service` 1,300 for `internal/service`, reason `lead recalibration 2026-12-01 (8): 6b after the R1 fold`;
  - platform 1,550 and api 1,800, same reason;
  - install 5,800, reason `lead recalibration 2026-12-01 (7): 6b after plan`;
  - cli 4,450 (shared with 4a) and contract 1,200, unchanged.
- **Stay inside `owned_files`.** A small out-of-map edit needs a one-line rationale in the handoff.
- On any unexpected spec-kitty behaviour, stop and report the command, its output and `git status --short`.
- **Report the measured size per component** in the handoff. Run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for each component this WP changes, plus the total (tracking only), against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Objective

Give the contract harness and vectorgate what the slice-6b vectors need, so that real service units can be exercised only on CI, only with a test prefix the harness owns, and with no way for manager output or environment values to reach a log. No product code changes in this WP.

## Context

The plan places every real-manager step behind several independent guards:
- the CI opt-in (R1-10, the lead's ruling 18:05Z, which treats this as a secrets issue);
- the harness's own allocation (R2-6);
- a typed capability outcome (R1-12, R2-8).

Vectorgate needs a local selection that excludes real-manager vectors. `quickstart.md` already tells developers to run `--select all-ci-local --require-zero-gaps` (post-plan R3-3); this WP makes that command work. WP03 writes the vectors that use these actions. Product WPs (WP09 to WP11) run the per-id runner against them, and WP12 runs the aggregate gate in CI with `--require-opt-in`.

**Depends on:** none.

### Subtask T001: Vector schema extension and static bindings

**Purpose**: declare the slice-6b harness surface in the slice-6 vector schema, and validate its use statically.

**Steps**:
1. In `docs/design/slice-6-contracts/schemas/vector.schema.json` (this WP is its only owner), add:
   - action `unit_inspect` `{actor?, root, install_root, expect: {record?: object, state?: enum[absent, inactive, activating, active, failed, unknown], file_sha256?: string}}`. It reads the unit record under `<install_root>/units/`, asks the harness's manager probe for the unit's state, and hashes the unit file.
   - the supported reason `service:ci-only` on a step, beside the existing `os:<goos>` reasons;
   - the harness variables `unit.prefix` (the run's generated test prefix) and `service.runtime_dir` (the CI job's `XDG_RUNTIME_DIR` on Linux; empty elsewhere). Both may be used only in `env` and `subst`.
2. In `internal/contracttest/validate/**`, register the new action and the variables in the static binding check (as 6a did for `release_fixture`), so a vector that uses an unknown variable, or `unit.prefix` outside `env`/`subst`, fails validation.
3. Add negative tests: an unknown action field, a misplaced variable, an unknown supported reason.

**Files**: the schema (about 40-70 lines of JSON); `internal/contracttest/validate/` (+30-60 Go lines, plus tests).

**Validation**: `go test ./internal/contracttest/validate/...`; `go run ./cmd/contract-test validate docs/design/slice-6-contracts` still passes (no vectors use the actions yet).

### Subtask T002: Per-run prefix, allocation marker and explicit injection

**Purpose**: the product honours a test prefix only for roots the harness allocated (R2-6), and the prefix reaches the child only because the harness put it there (R1-10).

**Steps**:
1. In `internal/contracttest/run/service.go`, add a per-run allocation:
   - the prefix is `agent-bus-test-<10 lowercase hex from crypto/rand>-`, matching `^agent-bus-test-[a-z0-9]{6,16}-$`;
   - the allocation records the canonical (symlink-resolved) bus and install roots it creates for each vector;
   - it writes `.agent-bus-test-allocation`, owner-only (0600; protected DACL on Windows through the existing platform helper), holding exactly the prefix, into each of those roots.
2. Compute the expected unit names from the allocation: `<prefix>controller-<sha12 of the bus root's contract path>`. These names, and only these, may ever be cleaned up.
3. In `internal/contracttest/run/cli.go`, the existing filter drops inherited `AGENT_BUS_*` values from child environments. Keep it, and inject `AGENT_BUS_TEST_UNIT_PREFIX=<prefix>` explicitly only for steps of a real-manager vector, after the guards in T003. After building the child env, assert that the prefix entry is present. If it is missing, fail the step closed (a harness error) without starting the child.
4. Inject `XDG_RUNTIME_DIR` only from `service.runtime_dir` when a step declares it.

**Files**: `service.go` (+120-180), `cli.go` (+15-30).

**Validation**: unit tests for the prefix shape, the marker's content and mode, canonicalization, and the fail-closed injection.

### Subtask T003: Real-manager gating, prerequisite probe and exact cleanup

**Purpose**: real units are touched only on CI, and only after a verified capability check. Cleanup removes only what the run allocated.

**Steps**:
1. Gate: a step with the supported reason `service:ci-only` runs only when `AGENT_BUS_SERVICE_SMOKE` equals `1` **and** `GITHUB_ACTIONS` equals `true`. Read each named variable alone and never print either. Otherwise the vector's outcome is `capability_absent` with reason `opt-in`. No manager program is run.
2. Prerequisite probe, once per run, before any step of a real-manager vector:
   - Linux: `systemctl --user show-environment` must succeed, with its output discarded unread except for the exit status;
   - macOS: `launchctl print gui/<uid>` must succeed (output discarded); failure gives `capability_absent` with reason `gui_domain`;
   - Windows: `Get-ScheduledTask -TaskPath '\'` through a constant PowerShell script must succeed.

   The probe result is typed: `available`, `capability_absent{reason: opt-in|gui_domain|no_user_manager|scheduler_unavailable}`. Any failure after a successful probe is a vector failure, never a gap.
3. Register a `unit_inspect` handler in `internal/contracttest/run/registry.go` and implement it in `service.go`.
4. Cleanup at the end of each vector, and again at the end of the run:
   - remove only the unit names computed in T002, through the manager programs (stop, disable, delete the unit file or `Unregister-ScheduledTask`);
   - never take a name from a product result or from a directory listing;
   - before any removal, re-verify that the name has this run's prefix and that its bus root is one of this run's allocated canonical roots.

**Files**: `service.go` (+120-200), `registry.go` (+5-15).

**Validation**: tests with an injected fake command runner that counts invocations.

### Subtask T004: Vectorgate selection and capability allowance

**Purpose**: local runs pass with zero gaps, and CI cannot hide a configuration error as a capability gap (R1-12, R2-8, R3-3).

**Steps**:
1. In `internal/buildgate/vectorgate/main.go`, extend `--select` to accept `all-ci-local`. It is `all-ci` minus every vector that has a step with the supported reason `service:ci-only`. Excluded vectors are listed as `excluded (service:ci-only)` and are not gaps. Update the usage text and `README.md`.
2. Add `--require-opt-in`: with it, a `capability_absent` outcome with reason `opt-in` is a failure.
3. Add `--allow-capability service-manager`: with it, a `capability_absent` outcome whose reason is `gui_domain` on darwin is accepted, counted and printed as `capability_absent: gui_domain`. Every other reason, and any reason on linux or windows, still fails. Without the flag, every `capability_absent` is a gap.
4. Keep `--require-zero-gaps` semantics otherwise unchanged; existing selections behave as before.

**Files**: `internal/buildgate/vectorgate/main.go` (+40-80), `README.md`, `vectorgate_test.go`.

**Validation**: `go test ./internal/buildgate/vectorgate/...` with table tests for each selection and flag combination.

### Subtask T005: Redaction, secret-marker and zero-mutation self-tests

**Purpose**: prove the guards hold (R1-10, R2-6).

**Steps**:
1. Secret marker: the fake runner returns `AB_SECRET_MARKER_6b` in stdout and stderr for every manager call, including `show-environment`. Assert that the marker appears in no harness report, no step failure text, no captured log, and no vectorgate output.
2. Zero-mutation tests, using a fake runner that counts mutating calls (register, start, stop, enable, disable, remove, unregister):
   - (a) the smoke flag set without `GITHUB_ACTIONS`;
   - (b) a missing child prefix;
   - (c) a sibling fixture's roots (another allocation's marker);
   - (d) a forged cleanup name, taken from a product result, outside the allocation.

   Each must record **zero** mutations, and each must report the right typed outcome or harness error.
3. A test that `.agent-bus-test-allocation` is not written outside harness-created roots.

**Files**: `internal/contracttest/run/service_test.go` (+150-250, not gated).

**Validation**: `go test ./internal/contracttest/run -run Service -v`.

## Exact vector ids

None. This WP adds harness self-tests only; WP03 writes the vectors that use these actions.

## Definition of Done

- The vector schema declares `unit_inspect`, `service:ci-only`, `unit.prefix` and `service.runtime_dir`, and validate checks them statically.
- Allocation, marker, explicit injection, gating, the probe and exact cleanup are implemented, and the fail-closed paths are tested.
- Vectorgate supports `all-ci-local`, `--require-opt-in` and `--allow-capability service-manager` (darwin `gui_domain` only).
- The secret-marker and four zero-mutation tests pass on Linux, macOS and Windows (fake runner; no real manager).
- Slices 1, 5 and 6 still validate, and every earlier vectorgate selection behaves as before.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/... ./internal/buildgate/vectorgate/... -count=1
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-5-contracts
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-6-contracts
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1
```

## Size

Not gated: `internal/contracttest` and `internal/buildgate` are excluded or unbudgeted. Estimate 350-500 lines (harness 250-380, vectorgate 40-80, validate 30-60), plus tests. No gated component changes; quote the total from the size gate as tracking only.

## Risks

- The harness's own environment filter could silently drop the injected prefix. The post-build assertion in T002 is the guard; test it.
- A probe that echoes manager output on failure would leak environment values. Every manager call's output must go only to a parser or be discarded.
- On macOS runners, `gui/<uid>` may be missing. That is the only accepted gap, and only with `--allow-capability service-manager`.

## Reviewer Guidance

Check:
- that no path from a product result reaches the cleanup;
- that every manager mutation is preceded by the allocation check;
- that `capability_absent: opt-in` can never pass with `--require-opt-in`;
- that the secret-marker test covers stdout and stderr of every call kind.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: if asked to rebase, merge the mission branch into the lane instead.

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent <name> --mission slice-6b-service-01M8SBHG
```
